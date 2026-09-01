package core

import (
	"context"
	"errors"
	"time"
)

var ErrMutationUnsupported = errors.New("mutating actions are not supported by this backend")

type Diagnostic struct {
	ID          string `json:"id"`
	Description string `json:"description"`
}

type Evidence struct {
	Backend     string    `json:"backend"`
	Check       string    `json:"check"`
	StartedAt   time.Time `json:"started_at"`
	CompletedAt time.Time `json:"completed_at"`
	ExitCode    int       `json:"exit_code"`
	Output      string    `json:"output"`
	SHA256      string    `json:"sha256"`
}

type ChangeRequest struct {
	Action    string `json:"action"`
	Target    string `json:"target"`
	Reasoning string `json:"reasoning"`
}

type Plan struct {
	ID        string    `json:"id"`
	Backend   string    `json:"backend"`
	Action    string    `json:"action"`
	Target    string    `json:"target"`
	Reasoning string    `json:"reasoning"`
	CreatedAt time.Time `json:"created_at"`
}

type Result struct {
	Applied    bool `json:"applied"`
	CheckRan   bool `json:"check_ran"`
	CheckOK    bool `json:"check_ok"`
	RolledBack bool `json:"rolled_back"`
}

type Backend interface {
	Name() string
	Diagnostics() []Diagnostic
	Diagnose(context.Context, string) (Evidence, error)
	Plan(context.Context, ChangeRequest) (Plan, error)
	Apply(context.Context, Plan) (Result, error)
	Rollback(context.Context, Plan) error
}
