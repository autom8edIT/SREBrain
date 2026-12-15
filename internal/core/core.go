package core

import (
	"context"
	"errors"
	"time"
)

var (
	ErrMutationUnsupported  = errors.New("mutating actions are not supported by this backend")
	ErrActionNotAllowlisted = errors.New("action is not in the checked-in allowlist")
	ErrReasoningRequired    = errors.New("non-blank operator reasoning is required")
	ErrInvalidTarget        = errors.New("target is missing or violates the strict allowlist pattern")
	ErrVerificationFailed   = errors.New("postcondition verification failed")
	ErrLeaseRequired        = errors.New("valid scoped execution lease is required")
	ErrLeaseExpired         = errors.New("execution lease has expired")
	ErrLeaseExhausted       = errors.New("execution lease run budget is exhausted")
	ErrLeaseActionDenied    = errors.New("execution lease does not authorize this action")
)

type Diagnostic struct {
	ID          string `json:"id"`
	Description string `json:"description"`
}

type Action struct {
	ID             string `json:"id"`
	Description    string `json:"description"`
	RequiresTarget bool   `json:"requires_target"`
	VerifyCheck    string `json:"verify_check"`
	HasRollback    bool   `json:"has_rollback"`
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
	ID          string    `json:"id"`
	Backend     string    `json:"backend"`
	Action      string    `json:"action"`
	Target      string    `json:"target"`
	Reasoning   string    `json:"reasoning"`
	VerifyCheck string    `json:"verify_check"`
	HasRollback bool      `json:"has_rollback"`
	PlanSHA256  string    `json:"plan_sha256"`
	CreatedAt   time.Time `json:"created_at"`
}

type Result struct {
	PlanID         string `json:"plan_id"`
	Action         string `json:"action"`
	Target         string `json:"target,omitempty"`
	Applied        bool   `json:"applied"`
	ApplyOutput    string `json:"apply_output,omitempty"`
	CheckRan       bool   `json:"check_ran"`
	CheckOK        bool   `json:"check_ok"`
	VerifyOutput   string `json:"verify_output,omitempty"`
	VerifySHA256   string `json:"verify_sha256,omitempty"`
	RolledBack     bool   `json:"rolled_back"`
	RollbackOutput string `json:"rollback_output,omitempty"`
	LeaseID        string `json:"lease_id,omitempty"`
	AuditSHA256    string `json:"audit_sha256,omitempty"`
}

type Backend interface {
	Name() string
	Diagnostics() []Diagnostic
	Actions() []Action
	Diagnose(context.Context, string) (Evidence, error)
	Plan(context.Context, ChangeRequest) (Plan, error)
	Apply(context.Context, Plan) (Result, error)
	Rollback(context.Context, Plan) error
}
