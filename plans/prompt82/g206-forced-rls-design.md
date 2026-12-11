# G2-06 forced-RLS design note — kernel/runtime/t1 chains

**Status:** DESIGN RECORD (no schema change in this commit).
Implementation slices follow per §4 sequence.
**Baseline:** `vision/v02-impl` @ `112d4ed`.
**Corrections (2026-12-11, owner mandate execution):**
kernel `cursors`/`tick_controls` DO carry `tenant` columns
and are INSIDE the pilot (§4.1); all 53 kernel tenant sites
are tenant-scoped (zero cross-tenant sweeps in-kernel);
the restricted-role test harness (§4.0) is foundational —
superuser/owner-run tests prove nothing about RLS and every
step's legs run under the actual app role.
**Acceptance invariants (binding):** every tx arms its
transaction-local tenant GUC before any protected query or
row lock; missing/mismatched tenant context fails closed;
ENABLE+FORCE verified in catalog; production pools use the
restricted app role, migrator separate; wrong-tenant reads
return zero rows and wrong-tenant writes modify nothing,
both proven PG18 under the app role; literal tenant
predicates retained as defense-in-depth (RLS never
replaces them); catalog detects policy/role/privilege drift.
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

## 2. Interim exception (CLOSED for framework chains, 2026-12-11)

Steps 0–5 have landed: every tenant-bearing framework table
(kernel 7, fx 3, execa 4, execb 6, t1 durable/approvals/
evidence 5, studio schema 7) is ENABLE+FORCE with
tenant_isolation, all runtime paths arm the tenant GUC in-tx,
and the catalog gate pins flags + role hardening
(`rolbypassrls=false AND rolsuper=false`, sweep-owner
NOLOGIN, app roles hold EXECUTE-only on definer functions,
no membership in the sweep owner). The interim exception
below no longer applies to framework chains:

~~Until §4 lands chain-by-chain, the accepted interim state is:
single-app database per Miniapp + Go tenant predicates +
least-privilege pool roles as provisioned by dbenv.~~
Retained rule: no new tenant table may be added to these
chains without RLS ENABLE+FORCE+policy from the first
migration (catalog meta-test pins flags so any drift fails).

Remaining production-side wiring (not schema): composition
roots connect app pools as the restricted app role via
NEON_* metadata DSNs (dbenv-provisioned); migrator role
only in migrate paths. Hosted Neon verification is
owner-terminal (G6).

## 3. Target architecture

- **Roles:** migrator/owner role (DDL, bypasses via ownership
  only for migrations) vs app role `LOGIN NOBYPASSRLS`
  NOSUPERUSER (all runtime statements), following the
  broker/grants precedent (`dbenv/provision.go` studio_app).
  FORCE RLS makes even the owner subject to policies.
- **Tenant context:** every runtime tx sets
  `app.tenant_id` via `set_config(..., true)` (SET LOCAL
  pattern, cf. pgutil.InTenantTx) **before any protected
  query or row lock**; missing/mismatched context fails
  closed. Kernel pgstore statements today run on bare pool
  conns with literal tenant predicates — migration to
  tx-scoped GUC is the bulk of the work (53 tenant sites,
  all tenant-scoped, verified by audit; 21 bare-pool sites
  need tx wrapping, 32 in-tx sites need one arming each).
  Literal predicates are retained defense-in-depth.
- **Policies:** `tenant_isolation USING/WITH CHECK
  (tenant_id = current_setting('app.tenant_id', true))` per
  tenant table. Scope-only/global tables (cursors, tick
  controls, rate/conc/slots, schema history): documented
  per-table exemption with rationale in migration header
  (no tenant column → no tenant policy possible; access
  bounded by app-role grants instead).
- **Cross-tenant sweeps:** cursor/tick/dispatch sweeps that
  legitimately span tenants run through SECURITY DEFINER
  functions owned by a **dedicated least-privilege
  function-owner role** (`NOLOGIN NOSUPERUSER NOBYPASSRLS`,
  narrow table privileges, fixed safe `search_path`,
  explicit tenant-scoped predicates, no dynamic SQL); the
  app role receives `EXECUTE` on specifically approved
  functions only — never broad table privileges or BYPASSRLS,
  and never a superuser/owner function as hidden substitute
  for tenant authorization. Sites today: t1 durable
  `DueWakeups`/`StuckWorkflows` sweeps + execb `dueExpiries`
  (kernel itself has none — all 53 sites tenant-scoped).
- **Test DSN derivation:** test-only app-role DSNs are
  derived by verifying the disposable target (loopback +
  explicit sslmode=disable lane contract, database
  destination unchanged) and rewriting credentials only —
  never by bypassing `testdb.AppDSN`'s safety gate or
  altering the destination.

## 4. Implementation sequence (each step = own commit + PG18 legs)

0. **Catalog meta-test + harness foundation (foundational):**
   pin current relrowsecurity/force flags + role flags for
   kernel/runtime/t1 tenant tables (local PG18 catalog dump,
   modeled on pgutil schema_golden_test) so enabling is
   deliberate and drift fails; safe test-only app-role DSN
   derivation + `studio_app_test` provisioning/grants
   plumbing. Nothing later counts as proven without this:
   superuser/owner test pools bypass RLS silently.
1. **Kernel pilot (all 7 tenant tables incl. cursors +
   tick_controls — both carry `tenant`):** migration 000008
   (ENABLE+FORCE+policies), pgstore GUC rewiring (local
   beginTenantTx helper per op; 53 sites, zero sweeps),
   PG18 cross-tenant legs under the app role (wrong-tenant
   GUC → zero rows; wrong-tenant write → no modification).
   Kernel export surface unchanged (no new exports).
2. **runtime/fx** tables (grants/attempt_authz/dispatch):
   same pattern; fx already threads tenantctx — GUC from
   installed identity, never from Call fields beyond the
   verified tenant.
3. **runtime/execa + execb** tables.
4. **t1 durable/approvals/evidence:** reverse the explicit
   anti-RLS stance deliberately (migration + test updates
   reversing migrate_test assertions, with rationale).
   Approvals: thread the trusted tenant through
   Get/Decide/Cancel/Wait with ownership validation at each
   entry (preferred); a SECURITY DEFINER lookup-by-id only
   with a demonstrated tenant-safe contract + IDOR tests.
   Sweeps via dedicated-owner definer functions (§3).
5. **Role hardening:** assert studio_app/studio_lookup
   `rolbypassrls=false AND rolsuper=false` in catalog test;
   production pools connect as app role (dbenv-provisioned),
   migrator only in migrate paths.

## 5. Non-goals

No change to broker/grants/receipts chains (already
compliant). No hosted Neon role operations (owner-terminal,
G6). No template DB-boot changes beyond OpenWithPool seam
already landed (slice 3).
