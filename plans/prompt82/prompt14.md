# Scoped Adversarial Review — Forced RLS Implementation (G2-06 Steps 0–5)

## 1. Review role

You are an independent senior PostgreSQL security reviewer.

Conduct a skeptical, evidence-driven, **read-only** adversarial review of the Forced RLS implementation delivered in the commits after the prompt13 checkpoint. This is a **focused security-boundary review** — actual PostgreSQL policies, role privileges, bypass paths, transaction behavior, and coverage. It is not a broad architecture review and not a design re-review.

Assume all completion claims may be inaccurate. Verify from source, migrations, catalog state on a live PG18 instance you provision disposable yourself, and test execution — never from reports.

Do not modify source, tests, plans, ADRs, Taskfiles, trackers, or evidence. Do not fix findings. Do not commit or push. You may run tests and disposable-database probes (external probe dirs in `/tmp`, removed after use). Preserve the worktree exactly as found.

---

## 2. Review baseline (establish independently)

Reported (verify; do not trust):

- Repo `PithomLabs/miniapp-studio`, worktree `/home/chaschel/Documents/go/worktrees/studio-v02-impl`, branch `vision/v02-impl`, reported HEAD `4ddf0ef`.
- Review range `38df079..4ddf0ef` — 13 reported commits:

| Commit | Reported scope |
|---|---|
| `9d7fd19` | P13-01 credentialed-reconcile fail-closed guard |
| `3efb76f` | P13-02/03/05 ride-alongs |
| `b1e41e6` | G2-06 slice 1: Managed suffix deny + grants RLS ENABLE |
| `31bb4e4` | G2-06 slice 2: admit Managed rule + pool TLS unification |
| `112d4ed` | G2-06 slice 3: R-TB7-1 OpenWithPool + lint |
| `148a0c8` | Forced-RLS design note |
| `034033d` | Design-note corrections (owner mandate) |
| `97e7196` | Step 0: catalog pin + app-role harness foundation |
| `b0cd0c9` | Step 1: kernel pilot (000008 + GUC rewiring) |
| `f925dee` | Step 2: runtime/fx RLS |
| `43a8c95` | Step 3: execa+execb RLS |
| `d2ffdb2` | Step 4: t1 RLS + sweep definers + approvals threading |
| `4ddf0ef` | Step 5: role hardening asserts |

Independently establish: HEAD/ancestry, exact diff scope, worktree cleanliness (expected pre-existing dirt only: `localgate-*` evidence dirs, untracked `plans/prompt82/*` inputs), and that no other agent diverged the range.

Read: all `AGENTS*.md`; the design note `plans/prompt82/g206-forced-rls-design.md` (as corrected); `adv_review_prompt13.md` (prior verdict — do not re-litigate, but P13-01 guard behavior is in-range code); evidence logs `g206-slice1-v1.log`, `g206-slice2-v1.log`, `g206-slice3-v1.log`, `g206-step0-v1.log`, `g206-step1-kernel-v1.log`, `g206-step2-fx-v1.log`, `g206-step3-exec-v1.log`, `g206-step4-t1-v1.log`, `g206-step5-roles-v1.log`, `p1301-reconcile-guard-v1.log`, `p13-ridealong-v1.log`.

The canonical tracker is in the main worktree, untracked there — inspect read-only if needed, never modify.

---

## 3. Scope and boundaries

Review ONLY:

1. **Forced RLS correctness** — policies (ENABLE+FORCE+tenant_isolation) actually present and correct on every tenant table (kernel 7, fx 3, execa 4, execb 6, durable 3, approvals 1, evidence 1, studio schema 7); GUC arming precedes protected statements/locks everywhere; literal predicates retained.
2. **Role separation & privileges** — app role vs migrator/owner vs sweep owner: login/bypass/super flags, table grants, membership, `search_path` on definer functions, EXECUTE scoping. Any path where the app role can bypass (BYPASSRLS, membership, owner-connected pools in production wiring, SECURITY DEFINER owned by superuser/owner instead of the dedicated role).
3. **Bypass paths** — superuser/owner connections in production code paths, `SET ROLE` hazards, session-level GUC leaks (pool reuse without reset), `current_setting(...,true)` empty-string semantics, TRUNCATE/DDL privileges of the app role, sequence grants.
4. **Sweep definers** — `due_wakeups`/`stuck_workflows`/`due_expiries`: owner role correctness, `sweep_select` policies scoping, function bodies (explicit predicates, no dynamic SQL injection via args), app-role EXECUTE-only access, and whether sweep callers can be tricked into cross-tenant processing without per-tenant arming downstream.
5. **Approvals threading** — tenant param enforced in Memory + PG (wrong tenant = ErrNotFound, no existence leak), `DecideTx` arm verification fail-closed, Wait polling under RLS.
6. **Catalog gate honesty** — `TestRLSCatalogPins` actually pins flags/roles/functions (not vacuous), and would catch drift (e.g., a dropped policy or re-flagged role). Probe: after migrations on your disposable PG18, mutate one flag/policy copy-side and confirm the catalog query logic *would* detect it (reason from the query, don't mutate shared state destructively — use your own scratch DB).
7. **Regression surface in range** — P13-01 guard (reconcile bypass closed without breaking legacy reconcile), P13-02 classification, P13-03 bind equality (incl. execb erasure-cap convention), P13-05 header validation — verify in code, bounded by the diff.

Out of scope: design re-review (settled at prompt12 + owner corrections); broker/grants/studio-schema RLS internals beyond catalog confirmation (accepted since slices 1–3); hosted Neon role provisioning (owner-terminal — label NOT RUN); G2-07+ work (not implemented); broad architecture.

---

## 4. Adversarial questions (load-bearing)

1. **Owner bypass:** FORCE RLS subjects owners — but production pools built by composition roots: trace every production pool construction (`dbenv.Pool`, `pgutil.NewPoolChecked`, operator `cfg.Pool` provenance, `studio-op`/`studio-migrate` audited exceptions). Is there any production path still connecting as table owner/superuser for tenant data? (Audited CLI exceptions are documented — judge whether they can reach tenant tables with unarmed sessions.)
2. **Session GUC leakage:** `set_config(...,true)` is tx-local — verify no production path uses session-level `SET app.tenant_id` on pooled conns without reset. `TenantResetHook` coverage on checked pools vs raw pools.
3. **Missing-GUC default:** `current_setting('app.tenant_id', true)` returns `''` when unset — confirm no tenant row with `tenant=''` can exist (NOT NULL + non-empty enforcement at each write path? a CHECK constraint? — if a `''` tenant row were insertable via any path, missing-GUC would *see* it).
4. **Sweep definer abuse:** can the app role call `due_wakeups` with crafted args to enumerate other tenants' workflows beyond legitimate sweep candidates (limit/now manipulation)? Is enumeration itself a leak the design accepts (sweep worker is system-wide by contract) — judge against design §3.
5. **Approvals IDOR:** IDs are 16-byte random hex; tenant threading must make cross-tenant IDOR indistinguishable from absent (ErrNotFound everywhere incl. Decide/Cancel/Wait timing-ish behavior). Any oracle (error text/timing/terminal-state distinction) leaking existence?
6. **execb intake gates:** armed with *claimed* tenant from job args — a forged args.Tenant yields zero rows → JobCancel path. Confirm no fallback reads unarmed.
7. **Marker reads:** `readMarker` threads tenant from step key — a forged stepID under attacker's tenant cannot read another tenant's marker even knowing the stepID (stepID is a hash including tenant — verify hash binding makes cross-tenant collision infeasible, and RLS is the second wall).
8. **Catalog gate vacuity:** does `TestRLSCatalogPins` query the right schemas (public vs studio), cover exactly the 25+7 tables, and assert role flags for roles that actually exist in its lane (`studio_app` presence is conditional in the test — is the conditional branch a hole)?
9. **Migration safety:** policies created with `DROP POLICY IF EXISTS` guards (idempotent re-apply on shared test DBs) — any window in production migration flow where policies are absent while tables serve traffic (expand/contract ordering: policies+FORCE in same tx as enable — verify migration tx atomicity in each chain's migrator)?
10. **Definer search_path:** functions pin `search_path = miniapp_sweep, public` — can app-role-created objects in public (if app role had CREATE — verify it does not) hijack resolution? Function bodies reference unqualified table names.

## 5. Required gates (run them; label exactly)

- `task dev:test` (P7) — **must run fresh**; report counts + transcript path.
- `task runtime:test:db` (PG18 legs incl. catalog + app-role isolation tests) — must run.
- `task t1:test` and `task kernel:test` — must run (pins).
- Disposable-PG18 probes of your own for §4 questions where in-repo tests don't reach (e.g., missing-GUC read, cross-tenant UPDATE rowcount, sweep EXECUTE denial for non-granted role, app-role TRUNCATE attempt) — your probes, your labels.
- Hosted Neon/Fly: NOT RUN (owner-terminal) — state explicitly. `kernel:test`/`sdk:test` if run, label observed; if not, CARRIED with reason.

## 6. Deliverable

File `plans/prompt82/adv_review_prompt14.md` containing:

- **Review identity:** repo, branch, verified HEAD, range, worktree condition, date, method (diffs read, disposable probes used/removed).
- **Verdict:** `APPROVE` (Forced RLS may stand as completed security foundation; auto-continue to G2-07) / `PASS WITH REMEDIATIONS` (bounded findings; state whether fixes must land before G2-07 relies on RLS) / `NEEDS REWORK` / `BLOCKER` (structural — isolation does not hold; state precise conflict). Judge by whether tenant isolation actually holds under the production privilege shape — not by test counts.
- **Findings table:** ID, severity (BLOCKER/MAJOR/MINOR/OBSERVATION), area, one-line finding.
- **Detail per finding:** claim vs verified source/catalog (`file:line` or probe output), concrete bypass/failure scenario, minimal correction.
- **Coverage statement:** per-chain (kernel/fx/execa/execb/durable/approvals/evidence) verified-isolation summary.
- **Gate results:** exact commands, PASS/FAIL/SKIP/NOT RUN/CARRIED labels with counts and transcript paths.
- **Unverifiable list.**

Do not demand more design. If isolation holds in code and on PG18 under the app role, approve plainly.
