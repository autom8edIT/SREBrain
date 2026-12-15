# SREBrain

## Building the ultimate SRE agent

SREBrain is built to become the ultimate SRE agent: a system that can move from
an observable infrastructure failure to a verified correction across platforms
without making a language model, paid CLI, or graphical interface the security
boundary.

Here, **ultimate** is not a claim of present completeness. It is a public,
testable engineering contract:

| Criterion | Definition | Current status |
|---|---|---|
| Platform-agnostic core | Policy, evidence, and verification do not depend on one operating system | Implemented |
| Model-agnostic operation | Diagnosis and authorization work without an LLM | Implemented |
| Diagnose before repair | Layered `X + Y = Z` read-only checks isolate the failed layer first | 11 Windows & 10 Linux checks |
| Allowlisted execution | Every action must be a named, checked-in operation with strict target validation | Implemented (`dns-flush`, `service-recover`) |
| Postcondition verification | An action cannot succeed without checking the intended outcome | Implemented (fail-closed) |
| Rollback on failed verification | A failed or missing verifier restores the previous state | Implemented (`service-recover`) |
| Scoped execution leases | Wall-clock and max-run capped leases bound every mutating call | Implemented (`lease grant/revoke`) |
| Immutable hash-chained audit | Every diagnostic and execution produces SHA-256 receipts & tamper-evident JSONL chain | Implemented (`audit verify`) |
| Windows and Linux backends | Both implement the same operational contract and pass CI | Implemented |
| No paid CLI or GUI dependency | Single static binary built from Go stdlib (`v*` GitHub Releases) | Implemented |

See [METHODOLOGY.md](METHODOLOGY.md) for the `X + Y = Z` layer-isolation workflow.

## Why

Traditional repair tools execute isolated commands. Generic AI assistants can
produce plausible instructions, but plausibility is not operational evidence.
SREBrain is designed around a stricter loop:

```text
detect -> diagnose -> plan -> authorize -> apply -> verify -> record
```

The verifier is part of the operation. A successful process exit is not enough
if the original incident remains.

## Current release (v0.2)

- **Layered `X + Y = Z` diagnostics** across hardware/RF (`wifi-bt-radio`), TCP/IP & NIC bindings (`icmp-loopback`, `nic-tcpip`, `routes`), DNS (`dns`, `dns-self`), and OS/provider health (`failed-services`, `wmi-health` / `systemd-health`, `listeners`, `os`);
- **No shell construction** from user or model text; targets are strictly regex-validated;
- **Allowlisted verified actions** (`dns-flush`, `service-recover`) with fail-closed postcondition checks and automatic rollback on failed verification;
- **Scoped execution leases** (`minutes` + `max-runs` caps) and a **SHA-256 hash-chained audit ledger** (`srebrain audit verify`);
- **Cross-platform CI & GitHub Releases** (`windows-amd64` + `linux-amd64` + `SHA256SUMS.txt`).

## Quick start

Requires Go 1.26.5 or later (or download prebuilt binaries from GitHub Releases).

```powershell
go test ./...
go build ./cmd/srebrain
.\srebrain.exe list
.\srebrain.exe diagnose icmp-loopback
.\srebrain.exe diagnose nic-tcpip
.\srebrain.exe plan -action dns-flush -reasoning "dns-self failed while icmp-loopback passed"
.\srebrain.exe lease grant -actions dns-flush -minutes 5 -max-runs 1 -reasoning "scoped dns flush"
.\srebrain.exe apply -action dns-flush -reasoning "dns-self failed while icmp-loopback passed" -lease <lease-id>
.\srebrain.exe audit verify
```

On Linux:

```bash
go test ./...
go build ./cmd/srebrain
./srebrain list
./srebrain diagnose os
```

Available checks depend on the current backend. Run `srebrain list` for the
authoritative catalog.

## Security boundary

Diagnostic names select fixed executable-and-argument definitions compiled into
the backend. Arbitrary command strings are not accepted. The current
implementation exposes no mutating operation.

Future mutation support must require all of the following:

1. a checked-in allowlist entry;
2. explicit operator reasoning;
3. an authenticated authorization decision;
4. a previewable plan;
5. a bounded apply operation;
6. a postcondition verifier;
7. a rollback path;
8. an append-only receipt.

See [SECURITY.md](SECURITY.md) and [ARCHITECTURE.md](ARCHITECTURE.md).

## Platform status

| Backend | Diagnose (`X + Y = Z`) | Plan & Lease | Allowlisted Apply | Verify & Rollback |
|---|---|---|---|---|
| Windows | 11 read-only probes | Implemented | `dns-flush`, `service-recover` | Fail-closed + SHA-256 audit |
| Linux | 10 read-only probes | Implemented | `dns-flush`, `service-recover` | Fail-closed + SHA-256 audit |

Every mutating action is added one named operation at a time with strict target
validation, a mandatory postcondition check, rollback support, and offline
unit fixtures.

## Origin

SREBrain is a clean-history, recruiter-safe evolution of the verifier-first
architecture developed in [GodBrain](https://github.com/usrname1git/GodBrain).
GodBrain remains the Windows research lab. SREBrain generalizes the operational
contract for enterprise Windows and Linux environments without copying the
private-host orchestration, model experiments, market tooling, or product
language from that repository.

## License

Licensed under [Apache-2.0](LICENSE). The initial implementation has no vendored
runtime dependencies. Provenance is recorded in [NOTICE](NOTICE).
