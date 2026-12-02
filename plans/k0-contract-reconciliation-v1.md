# K0 Contract Reconciliation Record v1

Workstream B, card K0 (foundational plan §5). Planning artifact —
no code. Purpose: map every v4 contract to an owning package,
propose the two genuinely-new designs (workload identity, grant
model) from proven in-tree precedent, and present the package-home
decision for owner sign-off. K1/K2 start only after ratification.

## 1. Reconciliation map (verified 2026-12-02)

| v4 contract | Verdict | Anchor / proposal |
|---|---|---|
| HTTP session identity | Existing | `server/middleware.go:TenantOf` |
| Tx tenant scope | Existing | `store/tenant.go:TenantOf`, RLS `app.tenant_id`, FORCE |
| Operator identities | Existing | `studio.operators` (owner-provisioned, app has zero grants) |
| Operator sessions | Existing | `studio.sessions` + definer fns (`session_lookup/create/revoke`), `studio_lookup` owner |
| Service credentials | Existing | Framework keys files + service bindings (complementary actor class) |
| Approval ceremony | Existing pattern | `approve/` (`Ceremony`/`Verify`/`Record`/`Owner`; file records) |
| Spec admission | Existing pattern | `runner/admission.go:Admit` (server-derived tenant, owner match) |
| Credential revocation | Existing pattern | `broker/store.go:Revoke`, versioned `markRevoked`, `Mint`/`Consume` leases |
| Server audit emission | Existing | `receipts.Emitter.Emit/EmitTx` |
| Journal/lease spine | Existing | `orch/` (Acquire/Verify, Append, outbox, dedup) |
| Lifecycle precedent | Existing | `fly/lifecycle.go` transitions + G13 single controller |
| Budget primitive | Existing | `orch.TryConsume` (scope/unit keyed) |
| RLS + grant parity | Existing (extend) | Migrations + `store/privilege_parity_test.go` |
| Miniapp registry | Existing | `studio.apps/app_specs/deployments` (`owner_identity` binding precedent) |
| Capability grant table | **New (K2)** | No Miniapp grant table exists; snapshots grant nothing by design |
| Workload identity issuance | **New (K1)** | No Miniapp-as-principal issuance exists |
| Grant admission checks | **New (K3)** | Extend `Admit` pattern, do not fork |
| Duplicate kernel authz path | **None found** | Single session path + complementary service creds; no sunset to write |

## 2. Package-home decision (proposed for ratification)

**Proposed: no new `kernel/` meta-package.** The repo organizes by
flat domain packages (`broker`, `approve`, `receipts`, `store`,
`server`); a `kernel/` dir would become either a god-package or an
empty re-export shell. Instead the kernel is a **documented set**:

- `store/` — grant + workload-identity schema, RLS, definer
  functions, parity rows (owns the data contracts).
- `server/` — identity issuance/verification endpoints,
  admission call sites (owns the enforcement points).
- `approve/` — ceremony binding for grant/deny decisions
  (owns the human-authorization proof).
- `broker/` — revocation mechanics precedent (owns nothing new).
- `receipts/` — audit event types for kernel decisions
  (owns the audit record shape).
- **NEW `grants/`** — the one new package: grant lifecycle
  (state machine, transitions), `Evaluate` decision function,
  expiry semantics. Follows `broker/store.go` structure
  (pool-backed service, tx-scoped methods, receipt emission).

Boundary enforcement is by import discipline + the v4 grep gate
(no provider identifiers in these packages), reviewed at K6 —
not by directory. Rationale recorded; alternatives (god-package
`kernel/`, scattering without an owner list) rejected as worse.

## 3. Grant schema sketch (K2 implements; columns + events fixed here)

`studio.capability_grants`: `tenant_id`, `id` (opaque),
`subject_type` (`operator|service|workload`), `subject_id`
(opaque platform identity), `object` (opaque capability
reference), `operations TEXT[]` (opaque names — kernel attaches
NO provider semantics), `state` (`pending|active|revoking|
revoked`, CHECK), `expires_at` (nullable),
`ceremony_ref` (opaque approval-record reference, nullable —
exact binding shape ratified in K2 per director caution),
`created_by/at`, `updated_at`, `revoked_at`, `version BIGINT`
(optimistic concurrency). PK `(tenant_id, id)`; RLS tenant
policy; app grants per least-privilege + parity rows (K2/K6).

State events: `request` → pending; `approve` (ceremony-bound) →
active; `revoke` → revoking (denies at once) → revoked
(terminal, irreversible); expiry evaluated lazily (expired denies
without a state rewrite; no sweeper required for correctness).
Transitions are claim-once (`UPDATE ... WHERE state = expected
AND version = $n`); concurrent double-transitions fail closed.

## 4. Workload identity sketch (K1 implements)

Mirror the operator sessions precedent, do not overload it: new
`studio.workload_bindings` (owner-provisioned (tenant, binding)
pairs, app zero grants) + `studio.workload_identities`
(id/token_hash/expiry/revoked_at) with `studio_lookup`-owned
definer functions for lookup/issue/revoke. Tokens are opaque
bearers, hashed at rest, single-tenant by construction
(issuance binds exactly one tenant; cross-tenant presentation
refused). Service-credential file flow stays as-is for services.

## 5. Unresolved list (explicit)

1. Package home for `grants/` vs alternatives (this record
   proposes `grants/`; needs the ratification below).
2. Evidence retention windows (carried open since v1).
3. Grant administration surface (CLI-only vs console).
4. Ceremony-binding exactness (opaque ref proposed; K2 finalizes
   per director caution — no assumption that every grant op uses
   the full interactive ceremony).

## 6. Ratification requested

Owner sign-off required on: (a) the §2 package set (no `kernel/`
dir, new `grants/` package); (b) the §3 schema/events shape;
(c) the §4 precedent-mirror approach. On sign-off, K0 exits and
K1 may start. K1+ code needs no further planning turn — the
foundational plan cards govern — but each card's Neon evidence
and the K6 gate still apply.

**RATIFIED 2026-12-02** (owner one-word decision, this session).
K0 exits; K1 authorized under §7 guardrails, unbundled from K2.

## 7. Director ratification guardrails (recorded, binding on K1/K2)

Senior Director verdict: APPROVE all three proposals with:

- **Single canonical evaluation:** `grants/` is the only grant
  evaluation implementation. Import discipline is necessary but
  insufficient — enforce with tests (no second evaluator) and
  static checks (grep/import audit in gates).
- **K2 must prove:** subject exists + same tenant; all non-active
  states deny; concurrent transitions cannot overwrite; revoking
  denies at once, revoked terminal; DB-time expiry boundary;
  opaque object/operations; audited decisions/transitions without
  credentials. Ceremony exactness defers to K2 (evidence per
  transition; no assumed full ceremony per op).
- **K1 must prove:** exactly-one-tenant binding at issuance;
  owner-controlled binding creation; high-entropy opaque tokens,
  hashed at rest, never logged; definer-only lookup/issuance/
  revocation; PUBLIC revoked + explicit function grants; no app-
  role access to identity tables; revocation + cross-tenant
  presentation tests. Principal-vs-bearer distinction is load-
  bearing: the workload identity is the platform principal; the
  token merely authenticates it. Service credentials stay
  separate — do not overload them.
- **Deferred:** audit retention set before K5 (no invented
  periods); grant admin = internal authenticated CLI/Taskfile-
  first initially, no customer console yet.
- **Sequencing:** K1 then K2, never bundled in one patch.
