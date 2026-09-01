# Architecture

## Objective

SREBrain separates reasoning from authority. A model may help interpret
evidence or propose a plan, but deterministic code owns the diagnostic catalog,
authorization policy, execution boundary, verification, rollback, and receipt.

## Operational loop

```text
operator or model
       |
       v
platform-agnostic core
       |-- evidence model
       |-- policy and allowlist
       |-- plan lifecycle
       |-- verification contract
       |
       +--> Windows backend
       |
       +--> Linux backend
```

The core consumes a `Backend` interface:

```go
type Backend interface {
    Name() string
    Diagnostics() []Diagnostic
    Diagnose(context.Context, string) (Evidence, error)
    Plan(context.Context, ChangeRequest) (Plan, error)
    Apply(context.Context, Plan) (Result, error)
    Rollback(context.Context, Plan) error
}
```

Both initial backends implement diagnosis and reject mutation with
`ErrMutationUnsupported`.

## Trust model

The following inputs are untrusted:

- operator-supplied targets and descriptions;
- model output;
- logs and command output;
- retrieved documentation;
- browser or API content;
- persisted evidence.

Diagnostic identifiers are matched against a fixed catalog. They are never
concatenated into a shell command. Each catalog item defines one executable and
an immutable argument list.

## Evidence

Every completed diagnostic returns:

- backend and check identifiers;
- start and completion timestamps;
- exit code;
- exact standard output and standard error;
- SHA-256 of the captured bytes.

Hashing does not make evidence true. It proves which bytes a later claim or
verification used.

## Mutation roadmap

A backend may implement mutation only after the action has:

1. a stable identifier;
2. deterministic fixtures;
3. a typed plan;
4. an authorization rule;
5. bounded execution;
6. a postcondition check;
7. rollback;
8. failure-path tests.

Linux starts read-only by design. Windows mutation is also excluded from this
initial clean implementation rather than copied from a host-specific research
environment without its full safety context.

## Source lineage

The design derives from the diagnose-first, policy-gated, verifier-driven
architecture demonstrated in GodBrain. SREBrain reimplements the portable
contract instead of claiming that GodBrain's Win32 kernel is cross-platform.
The source revision is recorded in `NOTICE`.
