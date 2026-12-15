package audit

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/autom8edIT/SREBrain/internal/core"
)

func TestLedgerHashChainDetectsTampering(t *testing.T) {
	path := filepath.Join(t.TempDir(), "audit.jsonl")
	ledger := NewLedger(path)

	e1, err := ledger.Append(Entry{
		Event: "apply", Backend: "windows", Action: "dns-flush", Reasoning: "dns probe failed",
		Result: core.Result{Applied: true, CheckRan: true, CheckOK: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	if e1.PrevSHA256 != GenesisHash || len(e1.EntrySHA256) != 64 {
		t.Fatalf("unexpected first entry: %#v", e1)
	}

	e2, err := ledger.Append(Entry{
		Event: "apply", Backend: "windows", Action: "service-recover", Target: "winmgmt", Reasoning: "wmi stopped",
		Result: core.Result{Applied: true, CheckRan: true, CheckOK: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	if e2.PrevSHA256 != e1.EntrySHA256 {
		t.Fatalf("expected chained prev hash %s, got %s", e1.EntrySHA256, e2.PrevSHA256)
	}

	count, err := ledger.VerifyChain()
	if err != nil || count != 2 {
		t.Fatalf("VerifyChain() = (%d, %v), want (2, nil)", count, err)
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	raw[10] = 'X'
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := ledger.VerifyChain(); err == nil {
		t.Fatal("expected VerifyChain to fail on tampered ledger")
	}
}

func TestLeaseBoundsByActionRunsAndExpiry(t *testing.T) {
	now := time.Date(2026, 12, 15, 3, 0, 0, 0, time.UTC)
	store := NewLeaseStore(filepath.Join(t.TempDir(), "lease.json"))
	store.now = func() time.Time { return now }

	if _, err := store.Grant([]string{"dns-flush"}, 5*time.Minute, 2, ""); !errors.Is(err, core.ErrReasoningRequired) {
		t.Fatalf("expected ErrReasoningRequired, got %v", err)
	}

	lease, err := store.Grant([]string{"dns-flush"}, 5*time.Minute, 2, "isolated dns_self failure")
	if err != nil {
		t.Fatal(err)
	}

	if _, err := store.Consume(lease.ID, "service-recover"); !errors.Is(err, core.ErrLeaseActionDenied) {
		t.Fatalf("expected ErrLeaseActionDenied, got %v", err)
	}
	if _, err := store.Consume("wrong-id", "dns-flush"); !errors.Is(err, core.ErrLeaseRequired) {
		t.Fatalf("expected ErrLeaseRequired, got %v", err)
	}
	if _, err := store.Consume(lease.ID, "dns-flush"); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Consume(lease.ID, "dns-flush"); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Consume(lease.ID, "dns-flush"); !errors.Is(err, core.ErrLeaseExhausted) {
		t.Fatalf("expected ErrLeaseExhausted, got %v", err)
	}

	lease2, err := store.Grant([]string{"dns-flush"}, 1*time.Minute, 5, "fresh lease")
	if err != nil {
		t.Fatal(err)
	}
	now = now.Add(2 * time.Minute)
	if _, err := store.Consume(lease2.ID, "dns-flush"); !errors.Is(err, core.ErrLeaseExpired) {
		t.Fatalf("expected ErrLeaseExpired, got %v", err)
	}
}
