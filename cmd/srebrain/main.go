package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/autom8edIT/SREBrain/internal/platform"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "srebrain:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		return usageError()
	}

	current, err := platform.Current()
	if err != nil {
		return err
	}

	switch args[0] {
	case "list":
		if len(args) != 1 {
			return usageError()
		}
		return writeJSON(struct {
			Backend     string      `json:"backend"`
			Diagnostics interface{} `json:"diagnostics"`
		}{
			Backend:     current.Name(),
			Diagnostics: current.Diagnostics(),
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
		if diagnoseErr != nil {
			return diagnoseErr
		}
		return nil
	case "plan", "apply", "rollback":
		return errors.New("mutation is disabled in the current release")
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
	return errors.New("usage: srebrain list | srebrain diagnose [-timeout 30s] <check>")
}
