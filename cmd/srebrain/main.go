package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/autom8edIT/SREBrain/internal/audit"
	"github.com/autom8edIT/SREBrain/internal/core"
	"github.com/autom8edIT/SREBrain/internal/platform"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "srebrain:", err)
		os.Exit(1)
	}
}

func stateDir() string {
	if dir := strings.TrimSpace(os.Getenv("SRE_STATE_DIR")); dir != "" {
		return dir
	}
	if cfg, err := os.UserConfigDir(); err == nil && cfg != "" {
		return filepath.Join(cfg, "srebrain")
	}
	return filepath.Join(os.TempDir(), "srebrain")
}

func run(args []string) error {
	if len(args) == 0 {
		return usageError()
	}

	current, err := platform.Current()
	if err != nil {
		return err
	}

	dir := stateDir()
	leases := audit.NewLeaseStore(filepath.Join(dir, "lease.json"))
	ledger := audit.NewLedger(filepath.Join(dir, "audit.jsonl"))

	switch args[0] {
	case "list":
		if len(args) != 1 {
			return usageError()
		}
		return writeJSON(struct {
			Backend     string            `json:"backend"`
			Diagnostics []core.Diagnostic `json:"diagnostics"`
			Actions     []core.Action     `json:"actions"`
		}{
			Backend:     current.Name(),
			Diagnostics: current.Diagnostics(),
			Actions:     current.Actions(),
		})

	case "diagnose":
		flags := flag.NewFlagSet("diagnose", flag.ContinueOnError)
		flags.SetOutput(os.Stderr)
		timeout := flags.Duration("timeout", 30*time.Second, "maximum diagnostic runtime")
		if err := flags.Parse(args[1:]); err != nil {
			return err
		}
		if flags.NArg() != 1 {
			return fmt.Errorf("diagnose requires exactly one check name")
		}
		ctx, cancel := context.WithTimeout(context.Background(), *timeout)
		defer cancel()
		evidence, diagnoseErr := current.Diagnose(ctx, flags.Arg(0))
		if evidence.Check != "" {
			if err := writeJSON(evidence); err != nil {
				return err
			}
		}
		return diagnoseErr

	case "plan":
		flags := flag.NewFlagSet("plan", flag.ContinueOnError)
		flags.SetOutput(os.Stderr)
		action := flags.String("action", "", "allowlisted action ID")
		target := flags.String("target", "", "optional action target (e.g. service name)")
		reasoning := flags.String("reasoning", "", "operator reasoning backed by prior diagnostic evidence")
		if err := flags.Parse(args[1:]); err != nil {
			return err
		}
		plan, err := current.Plan(context.Background(), core.ChangeRequest{
			Action: *action, Target: *target, Reasoning: *reasoning,
		})
		if err != nil {
			return err
		}
		return writeJSON(plan)

	case "lease":
		if len(args) < 2 {
			return errors.New("usage: srebrain lease <grant|status|revoke> [flags]")
		}
		switch args[1] {
		case "grant":
			flags := flag.NewFlagSet("lease grant", flag.ContinueOnError)
			flags.SetOutput(os.Stderr)
			actionsCSV := flags.String("actions", "", "comma-separated allowlisted action IDs")
			minutes := flags.Int("minutes", 10, "lease lifetime in minutes (1..240)")
			maxRuns := flags.Int("max-runs", 3, "maximum action executions allowed (1..50)")
			reasoning := flags.String("reasoning", "", "operator reasoning for granting the lease")
			if err := flags.Parse(args[2:]); err != nil {
				return err
			}
			var allowed []string
			known := make(map[string]bool)
			for _, a := range current.Actions() {
				known[a.ID] = true
			}
			for _, raw := range strings.Split(*actionsCSV, ",") {
				a := strings.TrimSpace(raw)
				if a == "" {
					continue
				}
				if !known[a] {
					return fmt.Errorf("%w: %q", core.ErrActionNotAllowlisted, a)
				}
				allowed = append(allowed, a)
			}
			lease, err := leases.Grant(allowed, time.Duration(*minutes)*time.Minute, *maxRuns, *reasoning)
			if err != nil {
				return err
			}
			return writeJSON(lease)
		case "status":
			lease, err := leases.Current()
			if err != nil {
				return err
			}
			return writeJSON(lease)
		case "revoke":
			if err := leases.Revoke(); err != nil {
				return err
			}
			return writeJSON(map[string]any{"revoked": true})
		default:
			return errors.New("usage: srebrain lease <grant|status|revoke> [flags]")
		}

	case "apply":
		flags := flag.NewFlagSet("apply", flag.ContinueOnError)
		flags.SetOutput(os.Stderr)
		action := flags.String("action", "", "allowlisted action ID")
		target := flags.String("target", "", "optional action target")
		reasoning := flags.String("reasoning", "", "operator reasoning")
		leaseID := flags.String("lease", "", "active scoped execution lease ID")
		timeout := flags.Duration("timeout", 45*time.Second, "maximum apply+verify runtime")
		if err := flags.Parse(args[1:]); err != nil {
			return err
		}

		plan, err := current.Plan(context.Background(), core.ChangeRequest{
			Action: *action, Target: *target, Reasoning: *reasoning,
		})
		if err != nil {
			return err
		}
		consumed, err := leases.Consume(*leaseID, plan.Action)
		if err != nil {
			return err
		}

		ctx, cancel := context.WithTimeout(context.Background(), *timeout)
		defer cancel()
		res, applyErr := current.Apply(ctx, plan)
		res.LeaseID = consumed.ID

		entry, auditErr := ledger.Append(audit.Entry{
			Event:      "apply",
			Backend:    current.Name(),
			Action:     plan.Action,
			Target:     plan.Target,
			Reasoning:  plan.Reasoning,
			LeaseID:    consumed.ID,
			PlanSHA256: plan.PlanSHA256,
			Result:     res,
		})
		if auditErr != nil {
			return fmt.Errorf("audit write failed: %w", auditErr)
		}
		res.AuditSHA256 = entry.EntrySHA256
		if err := writeJSON(res); err != nil {
			return err
		}
		return applyErr

	case "audit":
		if len(args) == 2 && args[1] == "verify" {
			count, err := ledger.VerifyChain()
			if err != nil {
				return err
			}
			return writeJSON(map[string]any{
				"path":    ledger.Path(),
				"entries": count,
				"valid":   true,
			})
		}
		return errors.New("usage: srebrain audit verify")

	default:
		return usageError()
	}
}

func writeJSON(value interface{}) error {
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	return encoder.Encode(value)
}

func usageError() error {
	return errors.New("usage: srebrain <list|diagnose|plan|lease|apply|audit> [flags]")
}
