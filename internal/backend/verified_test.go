package backend

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/autom8edIT/SREBrain/internal/core"
)

func TestVerifiedActionApplyVerifyAndRollback(t *testing.T) {
	var calls []string
	verifyFails := false

	fakeRunner := func(_ context.Context, exe string, args ...string) ([]byte, error) {
		call := fmt.Sprintf("%s %v", exe, args)
		calls = append(calls, call)
		if exe == "verify-cmd" && verifyFails {
			return []byte("still unhealthy"), errors.New("exit 1")
		}
		return []byte("ok:" + exe), nil
	}

	b, err := NewVerifiedWithRunner("test", nil, []ActionSpec{
		{
			ID:             "service-recover",
			Description:    "Start a stopped service and verify health",
			RequiresTarget: true,
			VerifyCheck:    "service-running",
			BuildApply:     func(target string) (string, []string, error) { return "apply-cmd", []string{target}, nil },
			BuildVerify:    func(target string) (string, []string, error) { return "verify-cmd", []string{target}, nil },
			BuildRollback:  func(target string) (string, []string, error) { return "rollback-cmd", []string{target}, nil },
		},
	}, fakeRunner)
	if err != nil {
		t.Fatal(err)
	}

	// Reject shell-injection target.
	if _, err := b.Plan(context.Background(), core.ChangeRequest{
		Action: "service-recover", Target: "winmgmt; calc.exe", Reasoning: "test",
	}); !errors.Is(err, core.ErrInvalidTarget) {
		t.Fatalf("expected ErrInvalidTarget, got %v", err)
	}

	// Reject missing reasoning.
	if _, err := b.Plan(context.Background(), core.ChangeRequest{
		Action: "service-recover", Target: "winmgmt", Reasoning: "   ",
	}); !errors.Is(err, core.ErrReasoningRequired) {
		t.Fatalf("expected ErrReasoningRequired, got %v", err)
	}

	// Reject non-allowlisted action.
	if _, err := b.Plan(context.Background(), core.ChangeRequest{
		Action: "format-disk", Reasoning: "test",
	}); !errors.Is(err, core.ErrActionNotAllowlisted) {
		t.Fatalf("expected ErrActionNotAllowlisted, got %v", err)
	}

	// Happy path: apply + verify pass, no rollback.
	plan, err := b.Plan(context.Background(), core.ChangeRequest{
		Action: "service-recover", Target: "winmgmt", Reasoning: "wmi-health failed",
	})
	if err != nil {
		t.Fatal(err)
	}
	res, err := b.Apply(context.Background(), plan)
	if err != nil {
		t.Fatalf("unexpected Apply error: %v", err)
	}
	if !res.Applied || !res.CheckRan || !res.CheckOK || res.RolledBack || len(res.VerifySHA256) != 64 {
		t.Fatalf("unexpected happy Result: %#v", res)
	}

	// Failed verifier MUST trigger automatic rollback and return ErrVerificationFailed.
	calls = nil
	verifyFails = true
	res2, err := b.Apply(context.Background(), plan)
	if !errors.Is(err, core.ErrVerificationFailed) {
		t.Fatalf("expected ErrVerificationFailed, got %v", err)
	}
	if !res2.Applied || !res2.CheckRan || res2.CheckOK || !res2.RolledBack {
		t.Fatalf("expected automatic rollback on verify failure, got %#v", res2)
	}
	if len(calls) != 3 {
		t.Fatalf("expected apply+verify+rollback (3 calls), got %v", calls)
	}
}
