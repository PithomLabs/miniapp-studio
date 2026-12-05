# T1 application-support catalogue (v0.1.0, LOCKED)

T1 (`t1/`, own Go module `miniapp-t1`) is the Miniapp
application-support layer: everything a Miniapp needs beyond the
frozen kernel (K1–K8) and the language standard library. T1 owns
mechanics, never meaning: decision content, authorization truth,
and business logic stay in the app.

Change control: the catalogue is LOCKED from RC onward.
Additions, removals, or responsibility changes need an explicit
ADR plus need and cross-Miniapp reuse justification. See
[release notes](release-notes.md) and the freeze rules in the
v0.1.0 plan.

Deferred with promotion conditions: `aillib` + `toolbound`
(first AI-enabled Miniapp), `blobkit` (first
document-ingesting Miniapp).

## Packages

| package | purpose |
|---|---|
| `approvals` | Approval lifecycle mechanics (request/wait/resume/decide). App-local only; never Studio ceremony logic. |
| `config` | Typed, env-driven deploy configuration (Factor III): validation, fail-fast startup, secret references + redaction, immutable snapshots. |
| `durable` | Durable workflow runtime: versioned definitions, fenced turns, waits/signals, crash recovery over memory or Postgres stores. Sequential steps only. |
| `evalkit` | App-side conformance, fault-injection, and adversarial harness. `kerneltest` is its pattern reference, never an import. |
| `evidence` | Run/decision/refusal records preserving the K4-vs-K8 layering: telemetry must never satisfy an audit query. |
| `httpbound` | Secure HTTP ingress: routing, validation, middleware, limits, TLS/plain serving. Zero business logic. |
| `identity` | Workload/principal/tenant/delegation context across ingress and workers. K1-anchored; never a second K1–K3. |
| `lifecycle` | Startup/init ordering, readiness, drain, telemetry flush. Never a process supervisor. |
| `observe` | OpenTelemetry logs, metrics, traces, correlation. Sanitized attributes; telemetry failure never changes outcomes. |
| `policy` | Deterministic decision mechanics plus verdict aggregation. Never a second authorization authority. |
| `providerkit` | Outbound HTTP boundary: error normalization, response validation, timeouts, webhook verification. |
| `resilience` | Deadlines, timeouts, breakers, bulkheads, shedding. Owns NO retry authority (K7 + River own retries). |
| `river` | Centralized River adapter: tenant-fenced workers, durable resume/sweep, version-pinned migrations. |
| `runlib` | Bounded execution helpers and shared runtime conventions. |
| `webauth` | Session management and web security for human-facing auth. App-local mechanics only; never a second K3. |

## Satisfied without a package

- `minirun` slot: frozen `kernel/minirun` directly (no
  `t1/minirun` wrapper — a wrapper would be pure indirection and
  a second-authority risk). Callable surface:
  [`t1/MINIRUN.md`](../../t1/MINIRUN.md).

## Golden Path coverage

The reference Miniapp ([Golden Path](golden-path.md)) exercises:
`approvals` (Memory + PG stores, atomic Decide), `config`
(boot), `durable` (workflows), `evalkit` (clocks, failers),
`evidence` (Memory + PG stores), `httpbound` (serve + TLS),
`identity` (request identity), `observe` (serve lifecycle +
request spans, sanitized), `policy` (approval rules),
`providerkit` (unified Sender contract + classification),
`river` (workers), `webauth` (sessions). `lifecycle` and
`resilience`/`runlib` are tested libraries with no reference-app
call sites yet (kept for genuine need; no contrived usage).
The boundary test suite asserts the no-second-authority rules
per package.
