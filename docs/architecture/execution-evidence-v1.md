# Execution Evidence Record (PH4-01)

Status: implemented 2026-12-21 in `runtime/operator` as a READ MODEL.
Nothing here writes execution state; the operator holds the only database
handle and every query is a `SELECT` inside one read-only
`REPEATABLE READ` transaction.

- Model: `runtime/operator/evidence.go` (`Evidence`, `Operator.Evidence`).
- Report: `runtime/operator/report.go` (`Report`), CLI
  `studio-op report` / `task op:report`.
- Tests: `runtime/operator/evidence_test.go`,
  `runtime/operator/report_test.go` (DB legs need
  `TEST_MINIAPP_DATABASE_URL`; the golden is hermetic).

## Trusted identity

The tenant is an explicit trusted parameter of the operator API (the CLI
passes the authenticated tenant). It is never read from a payload, and every
row query is keyed by it. A locator is either an engine-issued execution ref
(`v1:...`, resolved through `miniapp_exec_refs` with a row-tenant equality
check) or a literal `operation/logical_key` that must exist for that tenant
in `miniapp_job_intake` or `miniapp_command_results`. Foreign and unknown
locators are indistinguishable refusals.

## Correlation keys (explicit, never inferred from "same tenant")

| Record | Correlation key | Strength |
|---|---|---|
| Operation | `(tenant, operation, logical_key)` | exact |
| Flow / durable steps / signals / expiry | `(tenant, workflow_id = logical_key)` | exact |
| River jobs | `args->>'tenant'`, `args->>'operation'`, `args->>'key'` | exact |
| Flow approvals | `(tenant, flow_key = logical_key, signal)` | exact |
| Class A approvals | `(tenant, subject_id = operation:logical_key)` | exact |
| Delivery identities | `(tenant, flow_key = logical_key)` | exact |
| Kernel effects / attempt authz / audit | `(tenant, namespace = operation, effect_id)` | **namespace-only** |

The effect id is a one-way hash of `(tenant, operation, key, site, record)`
(`runtime/internal/ids`), so its link to the logical key cannot be
recomputed without the deployed definition source. Effects are listed with
their exact ids under the operation namespace and labelled
`correlation: namespace-only`; the record never presents them as exact. This
is recorded in `Gaps` too.

## Field mapping and disclosure

| Evidence field | Source | Disclosure |
|---|---|---|
| `operation.*` | `miniapp_job_intake`, `miniapp_command_results`, `miniapp_exec_refs` | identities and fingerprints only |
| `flow.*` | `durable_workflows`, `durable_steps`, `durable_signals`, `miniapp_wait_expiries`, `miniapp_version_adoptions` | step result is a byte count; errors are `safeText` |
| `events[]` | `kernel_audit_events` | detail map is allowlisted by key (`op`, `outcome`, `http_calls`, `class`), values `safeLine` |
| `decisions[]` | `miniapp_effect_attempt_authz` | principal/version/digest only |
| `approvals.flow[]` | `miniapp_approval_bindings`, `miniapp_approval_accepts` | binding metadata, no view payload |
| `approvals.class_a[]` | `miniapp_approval_records` | one-time-use metadata |
| `approvals.studio[]` | `studio.approval_requests` | only when reachable; today not correlated (gap) |
| `deliveries[]` | `miniapp_delivery_identities` | event identity + decision |
| `effects[]` | `kernel_effects`, `kernel_attempts`, `kernel_receipts` | state/version; evidence as byte count + SHA-256 |
| `revision.*` | the above | each revision meaning kept separate |
| `retries.*` | attempts, River jobs, durable attempts | counts only |
| `readback[]` | attempt close evidence, receipts, durable steps | byte count + SHA-256 + framed capability/schema fingerprint; never data |
| `gaps[]` | collector | explicit unavailable/inferred facts |

Free text passes through `safeLine`/`safeText`: `secretspan.RedactSpans`
then a stdlib printability filter (`unicode.IsPrint`; non-printable runes
become U+FFFD). The root `spec` display package is deliberately not imported
by the runtime module (it is a governed MiniappSpec import surface).
Payload-bearing columns are never selected into the record; the response
envelope is parsed only for capability id and schema fingerprint via
`fx.SummarizeRecordedResponse`.

## Verdict vocabulary

`completed` · `failed` · `denied` · `unknown` · `incomplete` · `absent`.
They are distinct: a missing response is never success, an UNKNOWN effect or
attempt is `unknown`, a non-terminal workflow is `incomplete`, and an
unresolved locator is `absent`.

## Revision meanings (kept separate)

- operation pinned version (`miniapp_job_intake.callee_version`),
- effect fencing version (`kernel_effects.version`),
- approval subject revision (Flow binding / Class A record),
- durable pointer and turn attempts (`durable_workflows`).

## Known limits (recorded, not hidden)

1. Namespace-only effect correlation without the deployed source.
2. "Capability version" has no durable column; the record carries the
   operation pinned version and the grant version (the only real versions).
3. Kernel receipts carry no attempt column in their Go type; the record reads
   the table directly.
- Studio approvals and `app.audit_events` are only reachable when the
  operator's single database handle reaches that schema; otherwise the
  sections are empty and `Gaps` says so.
- Readback is metadata only; an excerpt mode is deliberately not provided.
