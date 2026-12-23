# Framework Growth Gate proposal GG-25-2 — Class A invocation identity

- **Title:** SDK Class A execution contexts carry the runtime's verified invocation identity
- **Proposer / date:** Studio implementation agent, 2026-12-23
- **Status:** APPROVED (Owner decision 2026-12-23) — see §A
- **Target release / card:** Miniapp Studio v0.2.6; unblocks Oz R2

## Criterion 1 — Generic framework responsibility

A Miniapp handler must be able to read the tenant and principal of its own
invocation without importing runtime internals or copying claims into a second
context. Today the runtime installs `t1/identity` at every trusted boundary,
but the SDK exposes identity accessors only for `Task`/`Item` (Class B/C).
`Reader`/`Writer` (Class A) carry no identity, so a Query or Command cannot
read it through a sanctioned API.

What leaves Miniapps: identity propagation into the SDK execution contexts.
What stays: tenant isolation, grants, approvals and every business rule.

ADR-0017 filter: framework execution-context mechanics, not a business
entity, rule, workflow or approval.

## Criterion 2 — Evidence of repeated need

- Oz's `identity.whoami` reads `kernel/tenant`/`kernel/identity`, which the
  runtime never installs; the runtime installs `t1/identity`
  (`runtime/internal/tenantctx`). It would report empty identity live.
- The SDK already treats identity as part of an execution context for
  `Task`/`Item` (`sdk.TenantOf`, `sdk.PrincipalOf`); Class A is the
  inconsistency, not the absence of the concept.
- Every Miniapp doing tenant-scoped Class A work needs the same accessor.

## Criterion 3 — Existing-mechanism search

| Searched | Result |
|---|---|
| `t1/identity` (`WithIdentity`, `FromContext`, `RequireTenant`) | Canonical runtime identity channel; not importable under the Miniapp handoff allowlist (`sdk`/`kernel`). |
| `kernel/tenant`, `kernel/identity` | K2/K1 propagation with their own context keys; K2 states it is not an authorization boundary; the runtime never installs them. |
| `sdk.TenantOf`/`PrincipalOf` | Task-only type assertion. |
| `sdk.Reader`/`Writer` (`sdk/db.go`) | Only `db`, `now`, `ctx` fields. |
| `runtime/ingress` resolver | Returns `(tenant, principal)` to the executor; no handler accessor. |

No existing mechanism serves; the missing piece is a read-only SDK projection.

## Criterion 4 — Minimal public surface and explicit exclusions

Public surface (additive):

- `sdk.InvocationIdentity{Tenant, Principal}` with `Present()`.
- `Identity() InvocationIdentity` on `Reader`, `Writer`, `Task`, `Item`.
- `sdk.NewReaderWithIdentity`, `sdk.NewWriterWithIdentity`.
- `TenantOf(any)` / `PrincipalOf(any)` generalized (source-compatible for
  existing `Task` callers).

Explicit exclusions: no setter, no second identity store, no authorization
method, no kernel change, no change to `t1/identity`, no widening of the
Miniapp handoff allowlist. Existing constructors are preserved and produce an
empty (distinguishable) identity.

## Criterion 5 — Authority, enforcement and proof

- **Authority:** the runtime is the sole supplier, from `t1/identity` values it
  already verified at ingress/intake. `grants` remains the authorization
  authority; `app.tenant_id` + forced RLS remain independently enforced.
- **Affected EX policies:** none. No role/target, capability or boundary
  change; this is execution context.
- **Proof (red/green where a defect existed, then positive/negative):**
  - SDK: identity on all four contexts, absence distinguishable, partial
    identity refused, context cannot override, accessor returns a copy.
  - Runtime: Query handler observes the trusted tenant/principal; ambient
    mismatch denies and the handler never runs; authorization revocation
    between calls denies; app-role read under forced RLS sees only its tenant.
  - Membership revocation is an Oz/grants adapter responsibility; the
    executor-level revocation test covers the runtime boundary.

## Criterion 6 — Correct placement

The read-only accessor belongs to `sdk` (the Miniapp-facing context contract);
construction belongs to `runtime/execa` and `runtime/execb`; `kernel` is
unchanged. No business-domain content.

## Criterion 7 — Versioning, compatibility and rollback

- Additive API; existing constructors and `TenantOf(Task)` call sites still
  compile. The SDK export golden is regenerated deliberately and reviewed.
  Compatibility caveat: `TenantOf`/`PrincipalOf` changed from `Task` to `any`;
  ordinary calls are source-compatible, but a function-value use such as
  `var f func(sdk.Task) string = sdk.TenantOf` would break. No in-repo caller
  does this.
- Tightening class: none; empty identity fails closed only in handlers that
  require identity.
- Rollback: revert the change; handlers fall back to no identity accessor.

## Criterion 8 — Complete implementation plan

| Item | Location / status |
|---|---|
| Canonical implementation | `sdk/db.go`, `sdk/sdk.go`, `sdk/task.go` — DONE |
| Runtime construction | `runtime/execa/execa.go` (Query + Command), `runtime/execb/taskverbs.go` (Task Tx Writer) — DONE |
| Tests | `sdk/identity_ctx_test.go`; `runtime/execa/identity_test.go` (PG18) — DONE |
| Export golden | `sdk/testdata/exports.txt` regenerated deliberately (additive hunks reviewed) |
| Docs | this proposal; release notes at v0.2.6 |
| Manifest | sdk is not a framework-manifest digest input; regenerate the contract deliberately at the v0.2.6 release commit |
| Conformance registration | not a Capability; no `policy/conformance.json` row |
| Evidence | `plans/evidence/v0-2-6/gg-25-2-identity-v1.log` |

## §A Approval path

1. Proposal submitted UNDER-REVIEW (this document).
2. ADR: no new ADR required; this is an additive SDK context projection under
   the existing API v3 model.
3. Owner approval: **APPROVED** 2026-12-23 with binding requirements
   (immutable read-only identity on all four contexts; runtime sole supplier;
   existing constructors preserved; no new identity authority; identity is
   attribution, not authorization; durable workflows recheck authorization).
4. Implementation: `sdk` + runtime wiring + tests; affected gates must pass.
5. Post-merge: export golden updated; v0.2.6 manifest regenerated; Oz consumes
   v0.2.6 through the approved contract.
