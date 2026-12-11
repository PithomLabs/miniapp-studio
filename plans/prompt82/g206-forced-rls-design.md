# G2-06 forced-RLS design note — kernel/runtime/t1 chains

**Status:** DESIGN RECORD (no schema change in this commit).
Implementation slices follow per §4 sequence.
**Baseline:** `vision/v02-impl` @ `112d4ed`.
**Authority:** AGENTS.md invariant "Tenant-owned tables require
RLS enabled and forced"; V3 §11 "per-app least-privilege 2b
roles + forced RLS (TB8 no-superuser rule kept as CI)".

## 1. Current state (audit-verified)

Compliant (ENABLE+FORCE+tenant_isolation): broker (3 tables),
grants capability_grants (+ registries/ceremonies since
000002 slice-1, role-scoped policies by design).

Non-compliant (zero RLS; Go tenant predicates only; pool user
is table owner, so even a policy would be bypassed by owner
unless FORCE + non-owner app role):

- kernel/pgstore: kernel_audit_events, kernel_idempotency,
  kernel_effects, kernel_attempts, kernel_receipts,
  kernel_cursors, kernel_tick_controls.
- runtime/fx: miniapp_effect_grants, miniapp_effect_attempt_authz,
  miniapp_fx_dispatch (+ scope-only rate/conc/slots, quarantine).
- runtime/execa: miniapp_command_results, miniapp_job_intake,
  miniapp_start_attribution, miniapp_exec_refs.
- runtime/execb: miniapp_step_markers, delivery/approval
  bindings, adoptions, wait_expiries, approval_accepts.
- t1 durable/approvals/evidence: explicitly anti-RLS today
  (`t1/durable/migrate_test.go` asserts no RLS; "tenant
  predicate is the boundary").

## 2. Interim exception (explicit, time-boxed)

Until §4 lands chain-by-chain, the accepted interim state is:
**single-app database per Miniapp + Go tenant predicates +
least-privilege pool roles as provisioned by dbenv**, exactly
as shipped today. This is a documented exception to the
AGENTS.md invariant, not a silent one: no new tenant table
may be added to these chains without RLS ENABLE+FORCE+policy
from the first migration (admit/catalog meta-test in §4.0
pins current flags so any drift is deliberate).

Risk accepted in the interim: a predicate bug in Go becomes
a cross-tenant leak within the app DB (bounded by single-app
deployment; no cross-app DB sharing exists in v0.2.0).

## 3. Target architecture

- **Roles:** migrator/owner role (DDL, bypasses via ownership
  only for migrations) vs app role `LOGIN NOBYPASSRLS`
  NOSUPERUSER (all runtime statements), following the
  broker/grants precedent (`dbenv/provision.go` studio_app).
  FORCE RLS makes even the owner subject to policies.
- **Tenant context:** every runtime tx sets
  `app.tenant_id` via `set_config(..., true)` (SET LOCAL
  pattern, cf. pgutil.InTenantTx). Kernel pgstore statements
  today run on bare pool conns with literal tenant predicates
  — migration to tx-scoped GUC is the bulk of the work.
- **Policies:** `tenant_isolation USING/WITH CHECK
  (tenant_id = current_setting('app.tenant_id', true))` per
  tenant table. Scope-only/global tables (cursors, tick
  controls, rate/conc/slots, schema history): documented
  per-table exemption with rationale in migration header
  (no tenant column → no tenant policy possible; access
  bounded by app-role grants instead).
- **Cross-tenant sweeps:** cursor/tick/dispatch sweeps that
  legitimately span tenants run through SECURITY DEFINER
  functions owned by the migrator role (precedent:
  grants `grant_subject_check`), or a dedicated sweeper role
  with BYPASSRLS granted row-level via policy-only access.
  Decision per sweep site at implementation time; blanket
  BYPASSRLS for the app role is forbidden.

## 4. Implementation sequence (each step = own commit + PG18 legs)

0. **Catalog meta-test:** pin current relrowsecurity/force
   flags for kernel/runtime/t1 tenant tables (local PG18
   catalog dump, modeled on pgutil schema_golden_test) so
   enabling is deliberate and drift fails.
1. **Kernel pilot:** kernel_effects/attempts/receipts +
   idempotency + audit: migrations (ENABLE+FORCE+policies),
   pgstore GUC rewiring (InTenantTx-pattern per op),
   PG18 cross-tenant legs (wrong-tenant GUC → zero rows).
   Kernel export surface unchanged (no new exports).
2. **runtime/fx** tables (grants/attempt_authz/dispatch):
   same pattern; fx already threads tenantctx — GUC from
   installed identity, never from Call fields beyond the
   verified tenant.
3. **runtime/execa + execb** tables.
4. **t1 durable/approvals/evidence:** reverse the explicit
   anti-RLS stance deliberately (migration + test updates
   reversing migrate_test assertions, with rationale).
5. **Role hardening:** assert studio_app/studio_lookup
   `rolbypassrls=false AND rolsuper=false` in catalog test;
   production pools connect as app role (dbenv-provisioned),
   migrator only in migrate paths.

## 5. Non-goals

No change to broker/grants/receipts chains (already
compliant). No hosted Neon role operations (owner-terminal,
G6). No template DB-boot changes beyond OpenWithPool seam
already landed (slice 3).
