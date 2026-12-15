package audit

import (
	"bufio"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/autom8edIT/SREBrain/internal/core"
)

const GenesisHash = "0000000000000000000000000000000000000000000000000000000000000000"

type Entry struct {
	Timestamp   time.Time   `json:"timestamp"`
	Event       string      `json:"event"`
	Backend     string      `json:"backend"`
	Action      string      `json:"action"`
	Target      string      `json:"target,omitempty"`
	Reasoning   string      `json:"reasoning,omitempty"`
	LeaseID     string      `json:"lease_id,omitempty"`
	PlanSHA256  string      `json:"plan_sha256,omitempty"`
	Result      core.Result `json:"result"`
	PrevSHA256  string      `json:"prev_sha256"`
	EntrySHA256 string      `json:"entry_sha256"`
}

func computeEntryHash(e Entry) (string, error) {
	e.EntrySHA256 = ""
	raw, err := json.Marshal(e)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:]), nil
}

type Ledger struct {
	path string
}

func NewLedger(path string) *Ledger {
	return &Ledger{path: path}
}

func (l *Ledger) Path() string {
	return l.path
}

func (l *Ledger) lastHash() (string, error) {
	f, err := os.Open(l.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return GenesisHash, nil
		}
		return "", err
	}
	defer f.Close()

	prev := GenesisHash
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var e Entry
		if err := json.Unmarshal([]byte(line), &e); err != nil {
			return "", fmt.Errorf("corrupt audit ledger entry: %w", err)
		}
		prev = e.EntrySHA256
	}
	if err := scanner.Err(); err != nil {
		return "", err
	}
	return prev, nil
}

func (l *Ledger) Append(e Entry) (Entry, error) {
	if err := os.MkdirAll(filepath.Dir(l.path), 0o700); err != nil {
		return Entry{}, err
	}
	prev, err := l.lastHash()
	if err != nil {
		return Entry{}, err
	}
	if e.Timestamp.IsZero() {
		e.Timestamp = time.Now().UTC()
	}
	e.PrevSHA256 = prev
	hash, err := computeEntryHash(e)
	if err != nil {
		return Entry{}, err
	}
	e.EntrySHA256 = hash

	raw, err := json.Marshal(e)
	if err != nil {
		return Entry{}, err
	}

	f, err := os.OpenFile(l.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return Entry{}, err
	}
	defer f.Close()

	if _, err := f.Write(append(raw, '\n')); err != nil {
		return Entry{}, err
	}
	if err := f.Sync(); err != nil {
		return Entry{}, err
	}
	return e, nil
}

func (l *Ledger) VerifyChain() (int, error) {
	f, err := os.Open(l.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return 0, nil
		}
		return 0, err
	}
	defer f.Close()

	prev := GenesisHash
	count := 0
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		count++
		var e Entry
		if err := json.Unmarshal([]byte(line), &e); err != nil {
			return count, fmt.Errorf("line %d: invalid JSON: %w", count, err)
		}
		if e.PrevSHA256 != prev {
			return count, fmt.Errorf("line %d: broken chain (expected prev %s, got %s)", count, prev, e.PrevSHA256)
		}
		want, err := computeEntryHash(e)
		if err != nil {
			return count, err
		}
		if e.EntrySHA256 != want {
			return count, fmt.Errorf("line %d: hash mismatch (tampered entry)", count)
		}
		prev = e.EntrySHA256
	}
	if err := scanner.Err(); err != nil {
		return count, err
	}
	return count, nil
}

// Lease bounds mutating actions by both wall-clock expiry and maximum run count.
type Lease struct {
	ID        string    `json:"id"`
	Actions   []string  `json:"actions"`
	Reasoning string    `json:"reasoning"`
	CreatedAt time.Time `json:"created_at"`
	ExpiresAt time.Time `json:"expires_at"`
	MaxRuns   int       `json:"max_runs"`
	UsedRuns  int       `json:"used_runs"`
}

type LeaseStore struct {
	path string
	now  func() time.Time
}

func NewLeaseStore(path string) *LeaseStore {
	return &LeaseStore{path: path, now: func() time.Time { return time.Now().UTC() }}
}

func (s *LeaseStore) Grant(actions []string, duration time.Duration, maxRuns int, reasoning string) (Lease, error) {
	if strings.TrimSpace(reasoning) == "" {
		return Lease{}, core.ErrReasoningRequired
	}
	if len(actions) == 0 {
		return Lease{}, fmt.Errorf("at least one allowlisted action is required")
	}
	if duration <= 0 || duration > 4*time.Hour {
		return Lease{}, fmt.Errorf("lease duration must be between 1s and 4h")
	}
	if maxRuns < 1 || maxRuns > 50 {
		return Lease{}, fmt.Errorf("lease max_runs must be between 1 and 50")
	}

	var rnd [8]byte
	if _, err := rand.Read(rnd[:]); err != nil {
		return Lease{}, err
	}
	now := s.now()
	cleanActions := make([]string, 0, len(actions))
	for _, a := range actions {
		a = strings.TrimSpace(a)
		if a != "" {
			cleanActions = append(cleanActions, a)
		}
	}
	if len(cleanActions) == 0 {
		return Lease{}, fmt.Errorf("at least one non-empty action is required")
	}

	lease := Lease{
		ID:        hex.EncodeToString(rnd[:]),
		Actions:   cleanActions,
		Reasoning: strings.TrimSpace(reasoning),
		CreatedAt: now,
		ExpiresAt: now.Add(duration),
		MaxRuns:   maxRuns,
		UsedRuns:  0,
	}
	if err := s.save(lease); err != nil {
		return Lease{}, err
	}
	return lease, nil
}

func (s *LeaseStore) Current() (Lease, error) {
	raw, err := os.ReadFile(s.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Lease{}, core.ErrLeaseRequired
		}
		return Lease{}, err
	}
	var lease Lease
	if err := json.Unmarshal(raw, &lease); err != nil {
		return Lease{}, fmt.Errorf("corrupt lease state: %w", err)
	}
	return lease, nil
}

func (s *LeaseStore) Consume(leaseID, action string) (Lease, error) {
	if strings.TrimSpace(leaseID) == "" {
		return Lease{}, core.ErrLeaseRequired
	}
	lease, err := s.Current()
	if err != nil {
		return Lease{}, err
	}
	if lease.ID != strings.TrimSpace(leaseID) {
		return Lease{}, core.ErrLeaseRequired
	}
	if !s.now().Before(lease.ExpiresAt) {
		return Lease{}, core.ErrLeaseExpired
	}
	if lease.UsedRuns >= lease.MaxRuns {
		return Lease{}, core.ErrLeaseExhausted
	}
	allowed := false
	for _, a := range lease.Actions {
		if a == action {
			allowed = true
			break
		}
	}
	if !allowed {
		return Lease{}, core.ErrLeaseActionDenied
	}
	lease.UsedRuns++
	if err := s.save(lease); err != nil {
		return Lease{}, err
	}
	return lease, nil
}

func (s *LeaseStore) Revoke() error {
	if err := os.Remove(s.path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

func (s *LeaseStore) save(lease Lease) error {
	if err := os.MkdirAll(filepath.Dir(s.path), 0o700); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(lease, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, append(raw, '\n'), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}
