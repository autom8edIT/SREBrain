package backend

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os/exec"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/autom8edIT/SREBrain/internal/core"
)

var safeTargetPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._@-]{0,63}$`)

func ValidateSafeTarget(target string) error {
	if !safeTargetPattern.MatchString(target) {
		return core.ErrInvalidTarget
	}
	return nil
}

type Runner func(ctx context.Context, executable string, args ...string) ([]byte, error)

func execRunner(ctx context.Context, executable string, args ...string) ([]byte, error) {
	return exec.CommandContext(ctx, executable, args...).CombinedOutput()
}

type ActionSpec struct {
	ID             string
	Description    string
	RequiresTarget bool
	VerifyCheck    string
	BuildApply     func(target string) (string, []string, error)
	BuildVerify    func(target string) (string, []string, error)
	BuildRollback  func(target string) (string, []string, error)
}

type Verified struct {
	*ReadOnly
	actions map[string]ActionSpec
	runner  Runner
}

func NewVerified(name string, diagnostics []Command, actions []ActionSpec) (*Verified, error) {
	return NewVerifiedWithRunner(name, diagnostics, actions, execRunner)
}

func NewVerifiedWithRunner(name string, diagnostics []Command, actions []ActionSpec, runner Runner) (*Verified, error) {
	ro, err := NewReadOnly(name, diagnostics)
	if err != nil {
		return nil, err
	}
	if runner == nil {
		runner = execRunner
	}

	catalog := make(map[string]ActionSpec, len(actions))
	for _, spec := range actions {
		if spec.ID == "" || spec.Description == "" || spec.BuildApply == nil || spec.BuildVerify == nil {
			return nil, fmt.Errorf("action %q requires id, description, apply builder, and postcondition verifier", spec.ID)
		}
		if _, exists := catalog[spec.ID]; exists {
			return nil, fmt.Errorf("duplicate action id %q", spec.ID)
		}
		catalog[spec.ID] = spec
	}
	return &Verified{ReadOnly: ro, actions: catalog, runner: runner}, nil
}

func (b *Verified) Actions() []core.Action {
	out := make([]core.Action, 0, len(b.actions))
	for _, spec := range b.actions {
		out = append(out, core.Action{
			ID:             spec.ID,
			Description:    spec.Description,
			RequiresTarget: spec.RequiresTarget,
			VerifyCheck:    spec.VerifyCheck,
			HasRollback:    spec.BuildRollback != nil,
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

func (b *Verified) Plan(_ context.Context, req core.ChangeRequest) (core.Plan, error) {
	spec, ok := b.actions[req.Action]
	if !ok {
		return core.Plan{}, fmt.Errorf("%w: %q", core.ErrActionNotAllowlisted, req.Action)
	}
	reasoning := strings.TrimSpace(req.Reasoning)
	if reasoning == "" {
		return core.Plan{}, core.ErrReasoningRequired
	}
	target := strings.TrimSpace(req.Target)
	if spec.RequiresTarget {
		if err := ValidateSafeTarget(target); err != nil {
			return core.Plan{}, fmt.Errorf("%w: %q", err, target)
		}
	} else if target != "" {
		return core.Plan{}, fmt.Errorf("%w: action %q does not accept a target", core.ErrInvalidTarget, spec.ID)
	}

	var rnd [6]byte
	if _, err := rand.Read(rnd[:]); err != nil {
		return core.Plan{}, err
	}
	plan := core.Plan{
		ID:          hex.EncodeToString(rnd[:]),
		Backend:     b.Name(),
		Action:      spec.ID,
		Target:      target,
		Reasoning:   reasoning,
		VerifyCheck: spec.VerifyCheck,
		HasRollback: spec.BuildRollback != nil,
		CreatedAt:   time.Now().UTC(),
	}
	raw, err := json.Marshal(plan)
	if err != nil {
		return core.Plan{}, err
	}
	sum := sha256.Sum256(raw)
	plan.PlanSHA256 = hex.EncodeToString(sum[:])
	return plan, nil
}

func (b *Verified) Apply(ctx context.Context, plan core.Plan) (core.Result, error) {
	res := core.Result{PlanID: plan.ID, Action: plan.Action, Target: plan.Target}
	spec, ok := b.actions[plan.Action]
	if !ok {
		return res, fmt.Errorf("%w: %q", core.ErrActionNotAllowlisted, plan.Action)
	}
	if strings.TrimSpace(plan.Reasoning) == "" {
		return res, core.ErrReasoningRequired
	}
	if spec.RequiresTarget {
		if err := ValidateSafeTarget(plan.Target); err != nil {
			return res, fmt.Errorf("%w: %q", err, plan.Target)
		}
	}

	applyExe, applyArgs, err := spec.BuildApply(plan.Target)
	if err != nil {
		return res, err
	}
	applyOut, applyErr := b.runner(ctx, applyExe, applyArgs...)
	res.ApplyOutput = strings.TrimSpace(string(applyOut))
	if applyErr != nil {
		return res, fmt.Errorf("apply %q failed: %w", spec.ID, applyErr)
	}
	res.Applied = true

	// Fail-closed postcondition verifier: Apply is never considered successful without Verify passing.
	verifyExe, verifyArgs, err := spec.BuildVerify(plan.Target)
	if err != nil {
		b.tryRollback(ctx, spec, plan.Target, &res)
		return res, fmt.Errorf("%w: could not build verifier: %v", core.ErrVerificationFailed, err)
	}
	res.CheckRan = true
	verifyOut, verifyErr := b.runner(ctx, verifyExe, verifyArgs...)
	verifySum := sha256.Sum256(verifyOut)
	res.VerifyOutput = strings.TrimSpace(string(verifyOut))
	res.VerifySHA256 = hex.EncodeToString(verifySum[:])
	if verifyErr != nil {
		b.tryRollback(ctx, spec, plan.Target, &res)
		return res, fmt.Errorf("%w: %v", core.ErrVerificationFailed, verifyErr)
	}
	res.CheckOK = true
	return res, nil
}

func (b *Verified) Rollback(ctx context.Context, plan core.Plan) error {
	spec, ok := b.actions[plan.Action]
	if !ok {
		return fmt.Errorf("%w: %q", core.ErrActionNotAllowlisted, plan.Action)
	}
	if spec.BuildRollback == nil {
		return fmt.Errorf("action %q has no rollback command", spec.ID)
	}
	if spec.RequiresTarget {
		if err := ValidateSafeTarget(plan.Target); err != nil {
			return err
		}
	}
	exe, args, err := spec.BuildRollback(plan.Target)
	if err != nil {
		return err
	}
	_, runErr := b.runner(ctx, exe, args...)
	return runErr
}

func (b *Verified) tryRollback(ctx context.Context, spec ActionSpec, target string, res *core.Result) {
	if spec.BuildRollback == nil {
		return
	}
	rbExe, rbArgs, err := spec.BuildRollback(target)
	if err != nil {
		res.RollbackOutput = fmt.Sprintf("rollback build error: %v", err)
		return
	}
	rbOut, rbErr := b.runner(ctx, rbExe, rbArgs...)
	res.RollbackOutput = strings.TrimSpace(string(rbOut))
	if rbErr == nil {
		res.RolledBack = true
	} else {
		res.RollbackOutput = fmt.Sprintf("%s (rollback error: %v)", res.RollbackOutput, rbErr)
	}
}
