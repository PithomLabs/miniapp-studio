# Scoped Adversarial Re-Review — Prompt14 Remediations F-01/F-02/F-03 (prompt15)

**Role:** independent senior PostgreSQL security reviewer, read-only. **Date:** 2026-12-11.

## Review identity

- Repo: `/home/chaschel/Documents/go/worktrees/studio-v02-impl`, origin `https://github.com/PithomLabs/miniapp-studio`
- Branch: `vision/v02-impl`; verified HEAD `7fe1450` (reported `dd58506` + prompt15 checkpoint commit, docs-only).
- Range: `25b45be..dd58506` — 4 linear commits, all ancestors verified; exact diff 12 files, +824/−6 (tracker consolidation docs + 3 fix commits + evidence logs; matches report).
- Worktree condition: pre-existing dirt only (`localgate-latest.txt` modified; untracked `localgate-*/` dirs; untracked `plans/prompt82/*` inputs incl. prior reviews). No other-agent divergence. Reviewer artifacts: this report + canonical gate transcripts under `plans/evidence/test-overhaul/` (repo convention). No source/test/plan files modified.
- Method: fix diffs read in full; F-01 verified by manual psql sequence on a disposable PG18 **and** the in-repo lifecycle test; F-02 verified by diff (production untouched) + targeted/full execution; F-03 by code reading + mutation test execution. All reviewer containers per `AGENTS_CONTAINER.md` §3.6: canonical labels (`studio.devtest.managed/pid/startns/boot/lane=review-p15`), unique names (`review-p15-<pid>-<rand>`), digest-pinned PG18 image (`postgres@sha256:0115267…`), recorded container IDs, trap cleanup by ID within the creating invocation, inventory verified after. Container accounting in Gate results.

## Verdict

**APPROVE — F-01/F-02/F-03 closed; G2-07 may auto-proceed under the mandate.**

All three fixes are real under independent reproduction: fresh-DB migration succeeds without `studio_app` and the full provision-after-migrate lifecycle works; the execb suite is green including the previously hanging `TestApprovalCrashAtomic` (0.25s targeted; 185.8s in lane); catalog pins now check exact policy bodies and reject weakenings. One MINOR ride-along (R15-01, sweep_select role-superset pin looseness) does not block G2-07.

## Per-finding disposition

### F-01 — CLOSED

- **(a) Guarded grants, fresh migrate:** `t1/durable/migrations/000004_rls.up.sql:114-131` (post-fix): all four `studio_app` grants + default privileges inside `IF EXISTS (pg_roles studio_app)` DO-block; `studio_app_test` similarly guarded. Reproduced manually this review on disposable PG18: fresh DB **without** `studio_app` (verified count=0), applied `000001`→`000004` — all OK (pre-fix 000004 failed SQLSTATE 42704 at prompt14). Durable tables report `relrowsecurity=t, relforcerowsecurity=t`.
- **(b) Canonical order end-to-end:** provision-after-migrate reproduced manually: `CREATE ROLE studio_app LOGIN NOBYPASSRLS NOSUPERUSER` (flags t/f/f verified) → provisioning grants (table DML + schema USAGE + 3 EXECUTE + default privileges + sequences) OK → future table `has_table_privilege(studio_app, INSERT)=t` ✓ → app-role CRUD: armed `ten1` insert+select returns row, unarmed read = 0 rows ✓. In-repo `TestFreshDBDurableLifecycle` PASS (0.43s, this review). Note: `EnsureLiveRole` (`dbenv/provision.go:146+`) creates the role only; the grant step is the documented provisioning SQL (migration header) — both orders converge (provision-first gets in-migration grants; migrate-first gets provisioning grants), demonstrated by test + manual sequence.
- **(c) No weakening / no self-provision:** migration creates **no** `studio_app` (verified: count still 0 after migrate; only `CREATE ROLE` in file is `miniapp_sweep_owner … NOLOGIN NOSUPERUSER NOBYPASSRLS` at line 15). Default privileges grant DML to the app role on future public tables of the migrating owner — bounded to the per-app DB app role (observation, acceptable; flagged here for tracker awareness, not a finding against closure).

### F-02 — CLOSED

- **(a) Production unchanged:** commit `9d6cc4d` touches only `runtime/acc/acc_test.go`, `runtime/execb/approval_enforce_test.go`, `runtime/execb/signals_test.go` (+evidence log): **94 insertions, 0 deletions**. `InsertSignalTx` (`t1/durable/pgstore.go:371-377`) and `DecideTx` arm verification byte-unchanged (no production files in diff — range name-only verified).
- **(b) Sites armed:** `armTestTx` helper + inline goroutine arms at deliver sites incl. `deliverInTx`, mallory deliver, subject-bump holders, race delivers (txA + goroutine tx), crash-atomic (both txs), kill-child deliver, acc deliver closure — verified in diff (`approval_enforce_test.go:248,268,436,464` hunks) and by green suite execution (signals/acc tests included in lane).
- **(c) CrashAtomic prompt:** targeted PASS **0.25s** (was: 7m58s hang to timeout at prompt14). Full execb suite 185.8s in lane (was: never completing).
- **(d) No weakening:** zero deletions in the commit — assertions and poll bounds untouched; changes are pure `set_config` arming insertions mirroring production `setupTaskTx` (`taskverbs.go:471`).

### F-03 — CLOSED (one MINOR ride-along)

- **(a) Body pins, not substring:** `runtime/rls_catalog_test.go` `checkTenantPolicies`: per table, exactly one `tenant_isolation` with `cmd="ALL"` and USING **and** WITH CHECK each string-equal (space-normalized) to one of 4 exact acceptable forms for the mapped tenant column (`tenantColumnOf`); extra policies flagged by default case. Verified in source (`dd58506` diff).
- **(b) Weakenings rejected:** `TestCatalogCatchesWeakenedPolicy` PASS this review (0.04s): `USING(true)/WITH CHECK(true)` detected, `true OR <correct>` detected (both sides), dropped policy detected, correct shipped body passes. Swapped qual/check variants fail by construction (each side checked independently against same exact forms; a one-sided weakening fails its side). SELECT-only policy fails `cmd=ALL`.
- **(c) Unconditional studio_app assert:** presence hard-fails if absent (`if !seen["studio_app"] { t.Error(...) }`); EXECUTE-count assert now unconditional block. Catalog PASS this review with pins live.
- **(d) Extra-policy rule:** unknown policy names = violation; `sweep_select` must be `SELECT` with sweep-owner role present.
- **R15-01 MINOR (ride-along):** sweep_select role assert is `strings.Contains(roles, "miniapp_sweep_owner")` — a policy widened to `{miniapp_sweep_owner, studio_app}` would pass the pin while granting the app role a permissive cross-tenant SELECT path (OR-combined with tenant_isolation; app holds table SELECT grants). Drift-only risk (requires a malicious migration edit, which code review would catch), but exact-match (`roles == "{miniapp_sweep_owner}"`) is a one-line hardening. Does not block G2-07.

## Gate results (this review, HEAD 7fe1450 / code at dd58506)

| Command | Result | Label |
|---|---|---|
| `task dev:test` (P7) | pass=246 fail=0 skip=3 pkgs=5, exit 0 — transcript `localgate-20261211T082906Z-p1997641` | **PASS** (fresh) |
| `task runtime:test:db` | exit 0, all packages ok (root 3.1s, acc 4.2s, execa 3.9s, **execb 185.8s**, fx 15.7s, ingress/migrate/operator ok) — completed to term this review (prompt14: hung past cap) | **PASS** (fresh, full lane) |
| Targeted: `TestFreshDBDurableLifecycle` / `TestRLSCatalogPins` / `TestCatalogCatchesWeakenedPolicy` | PASS 0.43s / 0.62s / 0.04s on labeled disposable PG18 | **PASS** |
| Targeted: `TestApprovalCrashAtomic` (+ApplyClean/Void, SignalRace202DeliveryFirst) | PASS 0.25s / 1.3s / 0.8s | **PASS** |
| Manual psql fresh-DB sequence (drop-role migrate → provision → default-privilege → RLS CRUD) | all steps reproduced (see F-01) | **PASS** (probe) |
| `task t1:test` | clean 215/22/0 | **PASS** |
| `task kernel:test` | clean 203/54/7 (kernel untouched in range; run anyway) | **PASS** |
| Hosted Neon/Fly | owner-terminal (G6) | **NOT RUN** |

### Container inventory accounting (AGENTS_CONTAINER.md §8.3)

- **Baseline (start):** 1 container — `bmark-pg` (foreign, unlabeled, up 4 days). **Kept/untouched throughout.**
- **Reviewer probes:** 2 labeled containers created (`review-p15-1996184-0ce521`, `review-p15-1996960-27cee5`; digest-pinned PG18, canonical labels, recorded IDs `7b1a4f54…`, `fee006ee…`), each removed by recorded ID in its creating invocation's trap and verified in inventory prints. **Removed=2, failed=0.**
- **Canonical lanes:** `dev:test` and `runtime:test:db` containers created/labeled/removed by their own lifecycles (post-run inventory clean).
- **Final inventory:** `bmark-pg` only — identical to baseline. **Kept=1 (foreign, pre-existing), newly orphaned managed=0.**

## Unverifiable list

- Hosted Neon role provisioning / production pool wiring as app role (owner-terminal G6) — NOT RUN.
- Production provisioning grant step as an automated code path (currently documented manual SQL + `EnsureLiveRole` creation; end-to-end *possible* proven, automation is a hosting concern).
- CI lane status (not inspected; local full-lane execution is the evidence here).
- Timing-oracle equality on approvals (code-level only, carried from prompt14).

**Disposition: APPROVE. F-01/F-02/F-03 closed with reproduced evidence; full `runtime:test:db` lane green under independent execution. R15-01 rides along. G2-07 may auto-proceed under the mandate.**
