package backend

import (
	"context"
	"errors"
	"testing"

	"github.com/autom8edIT/SREBrain/internal/core"
)

func TestCatalogIsSortedAndDefensive(t *testing.T) {
	commands := []Command{
		{ID: "z", Description: "last", Executable: "go", Arguments: []string{"version"}},
		{ID: "a", Description: "first", Executable: "go", Arguments: []string{"version"}},
	}
	b, err := NewReadOnly("test", commands)
	if err != nil {
		t.Fatal(err)
	}

	commands[0].Arguments[0] = "changed"
	diagnostics := b.Diagnostics()
	if diagnostics[0].ID != "a" || diagnostics[1].ID != "z" {
		t.Fatalf("diagnostics are not sorted: %#v", diagnostics)
	}
}

func TestDiagnosticProducesHashedEvidence(t *testing.T) {
	b, err := NewReadOnly("test", []Command{{
		ID: "toolchain", Description: "Go toolchain", Executable: "go", Arguments: []string{"version"},
	}})
	if err != nil {
		t.Fatal(err)
	}

	evidence, err := b.Diagnose(context.Background(), "toolchain")
	if err != nil {
		t.Fatal(err)
	}
	if evidence.ExitCode != 0 || evidence.Output == "" || len(evidence.SHA256) != 64 {
		t.Fatalf("invalid evidence: %#v", evidence)
	}
}

func TestMutationFailsClosed(t *testing.T) {
	b, err := NewReadOnly("test", nil)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := b.Plan(context.Background(), core.ChangeRequest{}); !errors.Is(err, core.ErrMutationUnsupported) {
		t.Fatalf("Plan error = %v", err)
	}
	if _, err := b.Apply(context.Background(), core.Plan{}); !errors.Is(err, core.ErrMutationUnsupported) {
		t.Fatalf("Apply error = %v", err)
	}
	if err := b.Rollback(context.Background(), core.Plan{}); !errors.Is(err, core.ErrMutationUnsupported) {
		t.Fatalf("Rollback error = %v", err)
	}
}

func TestRejectsInvalidCatalog(t *testing.T) {
	if _, err := NewReadOnly("", nil); err == nil {
		t.Fatal("expected empty backend name to fail")
	}
	if _, err := NewReadOnly("test", []Command{{ID: "broken"}}); err == nil {
		t.Fatal("expected incomplete diagnostic to fail")
	}
	if _, err := NewReadOnly("test", []Command{
		{ID: "same", Description: "one", Executable: "go"},
		{ID: "same", Description: "two", Executable: "go"},
	}); err == nil {
		t.Fatal("expected duplicate diagnostic id to fail")
	}
}
