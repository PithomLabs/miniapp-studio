# Scoped Adversarial Review — Forced RLS Implementation, G2-06 Steps 0–5 (prompt14)

**Role:** independent senior PostgreSQL security reviewer, read-only. **Date:** 2026-12-11.

## Review identity

- Repo: `/home/chaschel/Documents/go/worktrees/studio-v02-impl`, origin `https://github.com/PithomLabs/miniapp-studio`
- Branch: `vision/v02-impl`; verified HEAD `25b45be` (reported `4ddf0ef` + prompt14 checkpoint commit, docs-only).
- Range: `38df079..4ddf0ef` — 13 linear commits, all ancestors verified; exact diff 88 files, +3503/−328 (matches reported scope incl. pins/manifests/goldens).
- Worktree condition: pre-existing dirt only (`localgate-latest.txt` modified; untracked `localgate-*/` dirs; untracked `plans/prompt82/*` inputs incl. prior reviews and milestone files). No other-agent divergence. Reviewer artifacts: this report + repo-convention gate transcripts under `plans/evidence/test-overhaul/localgate-20261211T07*`. Disposable probe containers (`p14probe`, `p14gate`, `p14gate2`) and `/tmp/kilo/p14` created for probes and **removed**; worktree sources untouched (verified clean).
- Method: all 13 diffs read (P13 fixes, slices 1–3, design note + corrections, steps 0–5 migrations/rewiring/tests); catalog/migration/GUC paths traced at HEAD; live PG18 probes on reviewer-provisioned disposable instances (PG 18.7 alpine + digest-pinned `postgres@sha256:0115267…` gate lane); required gates freshly executed. Tracker inspected read-only only via evidence logs (not needed beyond).

## Verdict

**PASS WITH REMEDIATIONS — fixes must land before G2-07 relies on RLS.**

Tenant isolation itself holds under the production privilege shape (see Coverage): ENABLE+FORCE+tenant_isolation on all 32 tenant tables, tx-local GUC armed before protected statements/locks at every production site traced, literal predicates retained, definer functions correctly owned/scoped, default-deny when policies absent, app-role TRUNCATE/DDL/`SET ROLE` denied (probed live). Two bounded implementation defects in range must be fixed before G2-07 builds on this foundation: **(F-01)** the durable RLS migration fails outright on any database where `studio_app` has not been pre-created (fresh-DB provisioning broken; full-lane pass is package-order-masked), and **(F-02)** the execb approval/signal suite is red at HEAD (step-4 arm-verification vs. stale bare-tx tests; one test hangs to the suite timeout), with the full `runtime:test:db` lane consequently not green as claimed. Neither defect weakens isolation in production wiring; both are small, local fixes.

## Findings

| ID | Severity | Area | Finding |
|---|---|---|---|
| F-01 | MAJOR | Migration portability | `t1/durable/migrations/000004_rls.up.sql:114-117` grants `TO studio_app` unguarded — migration fails (`role "studio_app" does not exist`, SQLSTATE 42704) on fresh DBs; 83 execb tests fail standalone, masked in full lane by root-package role creation ordering |
| F-02 | MAJOR | Regression (step 4) | `InsertSignalTx` arm verification (`t1/durable/pgstore.go:371-377`, step 4) breaks execb deliver tests using bare caller txs (`approval_enforce_test.go`): `tx armed for "", want "ten1"`; `TestApprovalCrashAtomic` hangs to suite timeout; `task runtime:test:db` does not complete green at HEAD |
| F-03 | MINOR | Catalog gate (§4.8) | `TestRLSCatalogPins` pins flags only for the 25 public-schema tables — policy-body weakening (`USING (true)`) passes undetected (probed); studio-schema 7 are body-pinned by pgutil golden. `studio_app` EXECUTE assert is conditional on role presence (skipped silently if absent) |
| F-04 | MINOR | Empty-tenant (§4.3) | No `CHECK (tenant <> '')` on most tenant columns (only `kernel_audit_events` has one, `000001_core.up.sql:15`): a `''`-tenant row is insertable by any session armed `''`; post-`RESET` pooled conns carry GUC `''` and would see such rows (probed). Production arming refuses `''` everywhere traced, so unreachable today — defense-in-depth gap only |
| F-05 | OBSERVATION | Owner bypass (§4.1) | `studio-op`/`studio-migrate` remain raw `pgxpool.New` audited CLIs (operator-supplied DSN, no checked endpoint/TenantResetHook). Verbs are tenant-scoped, authorized, audited; a superuser DSN would bypass RLS but not authz/audit. Acceptable documented exception; harden at G6 |
| F-06 | OBSERVATION | Sweep definers (§4.4) | `due_wakeups` returns full `input bytea` cross-tenant to any EXECUTE holder; enumeration unbounded except caller `p_limit`. Accepted by design §3 (system-wide sweep worker in trusted host process; workload code has no SQL reach). No widening beyond mis-armed-Go reach |

### F-01 — MAJOR: durable migration requires pre-existing `studio_app` role

- **Claim (evidence):** step 3/4 logs: `runtime:test:db PASS all packages`; catalog test creates roles via `EnsureLiveRole` before migrating durable.
- **Verified source:** `t1/durable/migrations/000004_rls.up.sql:114-117` bare `GRANT … TO studio_app` (contrast the guarded `studio_app_test` DO-block at lines 119-127, and guards elsewhere). PG errors on grants to nonexistent roles.
- **Reproduction (this review):** fresh disposable PG18, `go test ./execb/` standalone → 83 failures, all `durable migrate: … 000004_rls.up.sql: ERROR: role "studio_app" does not exist (SQLSTATE 42704)` (first: `TestApprovalAdmissionRequiresApplyingTx`, `approval_enforce_test.go:158`). Creating the role makes migrations pass (suite then fails differently — F-02).
- **Scenario:** any fresh-database boot that applies durable migrations before dbenv role provisioning (new Miniapp DB bring-up, execb-style embedded worlds, restored backups into new clusters) fails migration and cannot start. Full-lane green was ordering luck: root `runtime` package catalog setup (`EnsureLiveRole`, `rls_catalog_test.go:102-104`) runs before `runtime/execb` under `-p 1` and creates the role in the shared DB.
- **Minimal correction:** guard the four grants in a `DO $$ … IF EXISTS (pg_roles studio_app) … $$` block (same pattern as the existing `studio_app_test` guard), **or** `CREATE ROLE IF NOT EXISTS` is not PG syntax — use the DO-block; plus ensure test worlds provision roles (they partly do). **Must land before G2-07 relies on RLS/fresh provisioning.**

### F-02 — MAJOR: execb approval/signal suite red at HEAD (step-4 arm contract vs stale tests)

- **Claim:** step-4 log gates list `t1:test`, hermetic `runtime:test`, `dev:test` — `runtime:test:db` conspicuously absent; step-3 log claims full-lane PASS (pre-arm-verification).
- **Verified source:** `t1/durable/pgstore.go:371-377` `InsertSignalTx` now requires caller tx armed for the same tenant. Production caller is compliant: `taskverbs.go:306` `setupTaskTx` arms (`taskverbs.go:471` `set_config`) before `DeliverHookFor(tx,…)` (`:330`) → `deliver.go:118`. Tests are not: `TestApprovalCrashAtomic` begins a bare tx (`approval_enforce_test.go:430`) and deliver tests (`TestApprovalApplyClean:394`, `TestSignalRace202DeliveryFirst:194`, `TestApprovalApplyVoid:353`) fail `deliver insert: durable: pg signal: tx armed for "", want "ten1" (fail-closed)` — reproduced live this review (3 FAILs at 0.24s, then `TestApprovalCrashAtomic` runs to the 8m go-test timeout; `task runtime:test:db` killed at this review's 600s cap — consistent with hang, not mere slowness).
- **Scenario:** the mandated full PG18 lane cannot complete green at HEAD; CI (if it runs the lane) is red/hung; the arm contract's protection is unproven on the deliver path by its own suite. Production isolation unaffected (production txs armed).
- **Minimal correction:** arm the test txs (one `set_config` after `Begin` in the deliver tests, or a world helper) and bound `TestApprovalCrashAtomic`'s park polling; re-run full `runtime:test:db` to green and record transcript. **Must land before G2-07 relies on RLS. Does not indicate isolation failure.**

### F-03 — MINOR: catalog pin is flags-only for 25 tables; conditional studio_app branch

- **Verified:** `runtime/rls_catalog_test.go` query selects `relrowsecurity, relforcerowsecurity` only; map covers exactly 25 tables (7+3+4+6+3+1+1 ✓) in `studio`/`public`. Probe on replica: after `DROP POLICY`, flags stay `t/t` (catalog test still passes) — but PG default-deny then blocks all app reads (fail-closed, availability-only impact); after replacing policy body with `USING (true)`, flags stay `t/t` and app reads all rows — **undetected**. Studio-schema bodies are pinned (`pgutil/schema_golden_test.go:103` selects `polname/polcmd/polqual/polwithcheck`).
- **Conditional branch:** EXECUTE-to-`studio_app` count assert runs only `if seen["studio_app"]` — absence silently skips (test role presence *is* asserted). In-lane `EnsureLiveRole` makes it present; the hole is latent.
- **Minimal correction:** extend catalog query per table: exactly one `tenant_isolation` policy with qual/check containing `current_setting('app.tenant_id'`; assert `studio_app` seen (fail if absent in lane). Ride-along with F-01/F-02 fixes.

### F-04 — MINOR: `''`-tenant rows reachable in principle (probed)

- **Probe (disposable PG18, replica of shipped policy shape):** fresh-session unarmed app read = 0 rows even with a `''` row present (`current_setting(...,true)` is **NULL** when never set on PG18 — note design/log wording "returns ''" is imprecise but errs safe); after session `SET` + `RESET` (what `TenantResetHook`, `pgutil/pool.go:42-46`, does on release) GUC = `''` (non-NULL) and the `''` row **is** visible; `set_config('app.tenant_id','',true)` session can INSERT a `''` row (WITH CHECK `'' = ''` passes).
- **Production reachability:** nil — every arming helper refuses empty tenant before touching the pool (`pgutil/tx.go:22-24`, `kernel/pgstore/pgstore.go:86`, `t1/durable/pgstore.go:48`, `t1/approvals/pgstore.go:37`, `t1/evidence/pgstore.go:27`, `runtime/fx/grantstore.go:68`); literal predicates add a second wall. Only a superuser/owner direct insert could plant a `''` row.
- **Minimal correction:** add `CHECK (tenant <> '')` (per column name) to the RLS migrations for all tenant columns, matching the `kernel_audit_events` precedent. Cheap DB-level backstop; ride-along.

### F-05 — OBSERVATION: audited CLI pools (§4.1/§4.2)

`runtime/cmd/studio-op/main.go:59` and `studio-migrate/main.go:56` are the only remaining raw `pgxpool.New` production constructions (grep-verified; kernel `Open` DSN path is lint-flagged audited-only, operator now uses `OpenWithPool(cfg.Pool)`, `operator.go:113`). Operator verbs take trusted tenant params, authorize, and audit (`operator.go:144-157`); sessions arm per-tenant via store methods (FORCE binds owner-conns; only a superuser DSN bypasses, and authz+audit still gate). No session-level `SET app.tenant_id` anywhere in production code (grep: only `set_config(...,true)` in-tx + `RESET` in hook). Judgment: acceptable interim exception for operator-trusted CLIs; route through checked construction at G6 hardening. Tenant-data production paths otherwise connect via caller-validated pools (`dbenv.Pool`/`NewPoolChecked`/`NewPool`, all with `TenantResetHook`).

### F-06 — OBSERVATION: sweep definer enumeration accepted by design (§4.4, design §3)

Probed live on replica: app role via `miniapp_sweep.due_wakeups` sees candidates across tenants (by contract); `SET ROLE miniapp_sweep_owner` denied; non-granted role EXECUTE + direct read denied; direct armed read tenant-scoped. `p_limit` is caller-bounded only; `due_wakeups` returns `input bytea`. The EXECUTE holder is the trusted host process (workload code has no DB reach), so enumeration does not exceed what the sweep worker legitimately processes. Bodies carry explicit predicates, no dynamic SQL (verified in migration text); `search_path = miniapp_sweep, public` pinned, functions live in owner schema, app role lacks CREATE on `public` (probed: `permission denied for schema public`). Downstream per-candidate arming verified (`versionServable` InTenantTx per candidate; `EnqueueResume` threads `due[i].Tenant`). Accept; optionally drop `input` from definer returns in a later slice.

## Coverage statement (per chain, verified at HEAD under app role)

- **kernel (7):** `000008_rls` ENABLE+FORCE+policy on audit/idempotency/effects/attempts/receipts/cursors/tick_controls (`tenant` col); pgstore `beginTenantTx` arming precedes statements/locks, empty-tenant refusal, literal predicates retained; `TestKernelRLSAppRoleIsolation` + catalog PASS (this review via kernel:test pin + catalog leg). **Holds.**
- **runtime/fx (3):** `000006_rls` on grants/attempt_authz/dispatch; `InTenantTx` wraps, `AuthorizeAttempt` arms post-Begin pre-lock; `TestFxRLSAppRoleIsolation` PASS this review. **Holds.**
- **runtime/execa (4):** `000007_rls`; `setupTx` arming incl. `StartDetached` fix; suite PASS this review. **Holds.**
- **runtime/execb (6):** `000007_rls` on markers/identities/bindings/adoptions/wait_expiries/approval_accepts; intake gate armed+literal → JobCancel on wrong tenant (`execb.go:533-540`, verified); `readMarker` tenant-threaded. Isolation holds in code; **suite red per F-01/F-02 (provisioning/test defects, not isolation)**.
- **t1 durable (3) + definers:** `000004_rls` policies + `sweep_select` role-scoped; definers owner/minimal/`EXECUTE`-only verified by catalog + replica probes; `TestT1RLSAppRoleIsolation` PASS this review. **Holds** (modulo F-01 migration guard).
- **t1 approvals (1):** tenant threaded through interface; Memory `getLocked` wrong-tenant = `ErrNotFound` indistinguishable (`approvals.go:305-314`); PG arms + predicates; `DecideTx`/`InsertSignalTx`-style arm verification fail-closed (`pgstore.go:235`). **Holds.** (IDOR: no existence oracle found in code — same error for absent/wrong-tenant on all four ops; timing equality not asserted, acceptable.)
- **t1 evidence (1):** `000002_rls`, tenant txs. **Holds.**
- **studio schema (7):** broker/grants ENABLE+FORCE (slices 1–3, accepted scope) + pgutil golden body-pins; grants `000002` closes the FORCE-without-ENABLE asymmetry. **Holds.**

## Gate results (this review, HEAD 25b45be / code at 4ddf0ef)

| Command | Result | Label |
|---|---|---|
| `task dev:test` (P7) | pass=246 fail=0 skip=3 pkgs=5, exit 0 — transcript `localgate-20261211T071757Z-p1948752` | **PASS** (fresh) |
| `task runtime:test:db` | exceeded 600s cap (hang — see F-02); per-package PG18 on digest-pinned disposable: root catalog+`TestT1RLSAppRoleIsolation` PASS, `fx` full suite PASS (15.8s), `execa` PASS (4.1s), credential/R-01 legs PASS; `execb` standalone FAIL (F-01: 83 tests; with role created: F-02 fails + `TestApprovalCrashAtomic` timeout at 480s) | **FAIL** (as a lane at HEAD; sub-legs labeled individually) |
| `task t1:test` | clean 215/22/0 | **PASS** |
| `task kernel:test` + `kernel:check` | clean 203/54/7; MODULE-BOUNDARY-OK | **PASS** |
| `sdk:test` | not run (untouched in range, diff-verified) | **CARRIED** |
| Hosted Neon/Fly role provisioning | owner-terminal (G6) | **NOT RUN** |
| Reviewer PG18 probes (missing-GUC/RESET semantics, `''`-row, cross-tenant UPDATE 0 rows, TRUNCATE/DDL/`SET ROLE`/EXECUTE denials, catalog drift) | outputs in Method/findings; containers removed | **PASS** (probe evidence; replica shapes mirror shipped migrations) |

## Unverifiable list

- Hosted Neon role/policy state (owner-terminal G6) — NOT RUN, no inference.
- Whether CI runs `runtime:test:db` and its current status (no CI run inspected).
- `TestApprovalCrashAtomic` hang inner loop (park polling vs Fatalf timing) — root cause class established (arm-check), exact wait site not isolated; fix per F-02 then re-observe.
- Approval timing-oracle equality (wrong-tenant vs absent latency) — code-level indistinguishability verified; timing not measured.
- Multi-Miniapp production pool wiring (no composition root constructs Miniapp-boot pools in-repo yet — step-5 log states this; judged on constructors that exist).

**Disposition: PASS WITH REMEDIATIONS. Land F-01 (guarded grants) and F-02 (arm execb deliver tests; full lane green with transcript) before G2-07 relies on RLS. F-03/F-04 ride along. Isolation holds; G2-07 may then auto-continue under the mandate.**
