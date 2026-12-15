package backend

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os/exec"
	"sort"
	"time"

	"github.com/autom8edIT/SREBrain/internal/core"
)

type Command struct {
	ID          string
	Description string
	Executable  string
	Arguments   []string
}

type ReadOnly struct {
	name     string
	commands map[string]Command
}

func NewReadOnly(name string, commands []Command) (*ReadOnly, error) {
	if name == "" {
		return nil, fmt.Errorf("backend name is required")
	}

	catalog := make(map[string]Command, len(commands))
	for _, command := range commands {
		if command.ID == "" || command.Description == "" || command.Executable == "" {
			return nil, fmt.Errorf("diagnostic entries require id, description, and executable")
		}
		if _, exists := catalog[command.ID]; exists {
			return nil, fmt.Errorf("duplicate diagnostic id %q", command.ID)
		}
		command.Arguments = append([]string(nil), command.Arguments...)
		catalog[command.ID] = command
	}

	return &ReadOnly{name: name, commands: catalog}, nil
}

func (b *ReadOnly) Name() string {
	return b.name
}

func (b *ReadOnly) Diagnostics() []core.Diagnostic {
	diagnostics := make([]core.Diagnostic, 0, len(b.commands))
	for _, command := range b.commands {
		diagnostics = append(diagnostics, core.Diagnostic{
			ID:          command.ID,
			Description: command.Description,
		})
	}
	sort.Slice(diagnostics, func(i, j int) bool {
		return diagnostics[i].ID < diagnostics[j].ID
	})
	return diagnostics
}

func (b *ReadOnly) Actions() []core.Action {
	return nil
}

func (b *ReadOnly) Diagnose(ctx context.Context, check string) (core.Evidence, error) {
	command, ok := b.commands[check]
	if !ok {
		return core.Evidence{}, fmt.Errorf("unknown diagnostic %q for backend %q", check, b.name)
	}

	started := time.Now().UTC()
	process := exec.CommandContext(ctx, command.Executable, command.Arguments...)
	output, runErr := process.CombinedOutput()
	completed := time.Now().UTC()
	sum := sha256.Sum256(output)

	evidence := core.Evidence{
		Backend:     b.name,
		Check:       check,
		StartedAt:   started,
		CompletedAt: completed,
		ExitCode:    exitCode(runErr),
		Output:      string(output),
		SHA256:      hex.EncodeToString(sum[:]),
	}
	if runErr != nil {
		return evidence, fmt.Errorf("diagnostic %q failed: %w", check, runErr)
	}
	return evidence, nil
}

func (b *ReadOnly) Plan(context.Context, core.ChangeRequest) (core.Plan, error) {
	return core.Plan{}, core.ErrMutationUnsupported
}

func (b *ReadOnly) Apply(context.Context, core.Plan) (core.Result, error) {
	return core.Result{}, core.ErrMutationUnsupported
}

func (b *ReadOnly) Rollback(context.Context, core.Plan) error {
	return core.ErrMutationUnsupported
}

func exitCode(runErr error) int {
	if runErr == nil {
		return 0
	}
	var exitErr *exec.ExitError
	if errors.As(runErr, &exitErr) {
		return exitErr.ExitCode()
	}
	return -1
}
