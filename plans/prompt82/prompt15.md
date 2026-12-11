# Scoped Adversarial Review — Prompt14 Remediations F-01/F-02/F-03 (narrow re-review)

## 1. Review role

You are an independent senior PostgreSQL security reviewer. Conduct a skeptical, evidence-driven, **read-only** re-review of ONLY the three remediation fixes from `adv_review_prompt14.md` (F-01 fresh-DB migration, F-02 execb test arms + lane green, F-03 catalog policy-body pins). Do not re-open the Forced RLS design or re-review unmodified implementation areas beyond checking the fixes didn't regress them.

Assume the fix claims may be inaccurate. Verify from source, diffs, and fresh execution. Do not modify anything; do not fix findings; do not commit or push. Disposable probe containers must follow `AGENTS_CONTAINER.md` (canonical labels or canonical lanes, recorded IDs, verified removal). Preserve the worktree exactly.

## 2. Baseline (establish independently)

- Repo `PithomLabs/miniapp-studio`, worktree `/home/chaschel/Documents/go/worktrees/studio-v02-impl`, branch `vision/v02-impl`.
- Reported HEAD `dd58506`; fix range `25b45be..dd58506` (the prompt14-reviewed HEAD plus four commits):

| Commit | Reported scope |
|---|---|
| `4ca27b9` | Tracker consolidation into this worktree (docs only) |
| `6166b02` | F-01: durable migration guards + default privileges + fresh lifecycle test |
| `9d6cc4d` | F-02: execb/acc test tx arms (production verification unchanged) |
| `dd58506` | F-03: catalog policy-body pins + weakened-policy mutation proof |

Independently establish HEAD/ancestry, exact diff scope, and worktree cleanliness (expected pre-existing dirt only). Read `adv_review_prompt14.md` findings F-01/F-02/F-03 verbatim, the fix commits' diffs, and evidence logs `f01-freshdb-lifecycle-v1.log`, `f02-execb-arms-v1.log`, `f03-catalog-bodies-v1.log`. The canonical tracker now lives in this worktree at `plans/miniapp-studio-v0.2.0/todo.md` — read-only if consulted.

## 3. Scope (exactly three findings)

1. **F-01 — fresh-DB migration + canonical provisioning order.** Verify: (a) `t1/durable/migrations/000004_rls.up.sql` grants are existence-guarded and default privileges set only when the role exists — apply the migration on a PG18 database with **no** `studio_app` (drop it first on your disposable cluster) and confirm success; (b) the documented canonical order (provision roles → migrate → provisioning grant step) is actually enforced/possible end-to-end: provision after migrate, verify LOGIN configuration, grants on existing tables, grants on a subsequently created table (default privileges), and app-role CRUD under RLS; (c) no broad-privilege weakening introduced by the fix (role created by migration must not exist — migration must not CREATE the app role itself).
2. **F-02 — execb test arms.** Verify: (a) production arm verification (`InsertSignalTx`, `DecideTx`) is byte-unchanged in strength (diff check — test-only changes); (b) every previously failing bare-tx deliver site is armed (`approval_enforce_test.go`, `signals_test.go` incl. goroutine sites, `acc/acc_test.go` deliver closure); (c) `TestApprovalCrashAtomic` completes promptly (no hang) — run it targeted with a timeout; (d) no test was weakened (assertions intact, polling bounds unchanged).
3. **F-03 — catalog policy-body pins.** Verify: (a) pins check USING + WITH CHECK bodies, cmd, and role targeting — not mere `current_setting` substring presence; (b) `true OR <correct>` and `USING(true)` weakenings are rejected (run the mutation test; optionally craft your own variant, e.g. swapped qual/check or SELECT-only policy); (c) `studio_app` EXECUTE assert is unconditional (absence fails); (d) sweep_select allowances cannot be abused to widen tenant_isolation (extra-policy rule).

Out of scope: re-auditing all RLS implementation (prompt14 coverage stands), design questions, G2-07+ work, hosted Neon/Fly (NOT RUN — owner-terminal).

## 4. Required gates (freshly executed by you; label exactly)

- `task dev:test` (P7) — **must run**; report counts + transcript.
- `task runtime:test:db` — **must run to completion** (the lane that hung at prompt14); report per-package results. A timeout is a FAIL, not a skip.
- Targeted fresh-DB lifecycle (`TestFreshDBDurableLifecycle`) and catalog (`TestRLSCatalogPins`, `TestCatalogCatchesWeakenedPolicy`) runs on your disposable PG18.
- `task t1:test`, `task kernel:test` — run or label CARRIED with reason (diff-verified untouched modules only).
- Container inventory after your runs: created/removed/kept accounting per `AGENTS_CONTAINER.md` §8.3; no newly orphaned managed containers from your probes.

No carried result may be presented as newly observed.

## 5. Deliverable

File `plans/prompt82/adv_review_prompt15.md` containing:

- **Review identity:** repo, branch, verified HEAD, range, worktree condition, date, method.
- **Verdict:** `APPROVE` (F-01/F-02/F-03 closed; G2-07 may auto-proceed under the mandate) / `PASS WITH REMEDIATIONS` (bounded, enumerated) / `NEEDS REWORK` / `BLOCKER`.
- **Per-finding disposition:** F-01/F-02/F-03 each CLOSED or OPEN with `file:line` evidence and, for OPEN, the concrete failure you reproduced.
- **Gate results:** exact commands with PASS/FAIL/SKIP/NOT RUN/CARRIED labels, counts, transcript paths.
- **Unverifiable list.**

Judge by reproduced behavior, not by log claims. If all three fixes are real and the full lane is green under your own execution, approve plainly.
