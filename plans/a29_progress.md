# A-29 progress — pinned Miniapps checkout + local test integration

Scope: prompt_a29 (Studio working tree only; NO commit/push/PR/merge).
Base: `distance/a29-miniapps-pin` stacked on `distance/p1-golden-compat` @ `1eda474`
(PR #10 head, verified). Return path: `git checkout vision-v2.2`.
Owner dirty/untracked state preserved (AGENTS.md hunk hash identical pre/post switch).

## Phases

| Phase | State | Evidence |
|---|---|---|
| P0 branch + preservation proof | done | hunk sha `b8f3dd39…64b1` pre/post identical |
| P1 pin file + tree verification | done | `.miniapps-pin`; fetch-by-SHA + tree listing verified |
| P2 scripts (lib/sync/resolve) + gates | done | `scripts/miniapps/`; bash -n, +x, smoke transcripts in report |
| P3 Taskfile wiring + failure-semantics probe | done | fail-closed 0.05s pre-Docker probe (in L4 log) |
| P4 regression tests (hermetic) | done | `scripts/miniapps_test.go`; `unit-tests-v1.log` 17+8 green |
| P5 docs + evidence transcripts | done | `docs/miniapps-pin.md`; `plans/evidence/a29/*.log` |
| P6 verification battery | done | static L1–L5 legs (see gate verdicts) |
| P7 review package | done | this file + final report; branch local-only (see below) |

## Gate verdicts

- Static (`task dev:check`): PASS — `static-gates-v1.log`.
- Hermetic suite (`TestMiniapps*`, no network/Docker): 17 tests + 8 subtests PASS.
- L1 cache auto-resolve via `dev:test`: 145/0/0, golden 3/3 PASS.
- L2 cache auto-resolve via `dev:test:focused`: 145/0/0, golden 3/3 PASS.
- L3 absent cache: golden 3/3 SKIP, gate exit 0 (honest-skip preserved).
- L4 corrupt cache: task aborts 0.05s pre-Docker, exit 1 (fail closed).
- L5 explicit `MINIAPPS_DIR` (cache hidden): golden 3/3 PASS (precedence proven).
- PR #10 compat: L1/L2 re-prove the full server package on the PR-B tree.
- Leak scan over `plans/evidence/a29/`: clean.

## Stops / blockers / owner decisions

- No-commit/no-push/no-PR/no-merge constraint honored: branch verified absent on
  origin (`ls-remote` empty); all work uncommitted in the working tree.
- Miniapps-side prep doc NOT touched (cross-repo, out of scope).
- localgate-latest.txt runner side effect restored (untracked run dirs kept as
  referenced transcripts).

## Activity log

- Stacked branch; pin+scripts+tasks+tests implemented; docs written.
- Full battery green; evidence filed; ready for owner review.
- Recommended sequence: review PR #10 → review A-29 diff → (later, authorized)
  PR #10 merge, then A-29 PR targeting main.

## Post-merge verification (prompt3, 2026-12-08/09)

- Branch ff `1eda474` → `origin/main` `7b14d5c` (merge PR #10;
  parents `3b92290` + `1eda474` verified). Merge tree identical
  to pre-ff HEAD: zero affected paths, collision impossible;
  all 15 dirty/untracked entries checksummed byte-identical
  before/after (modes + staged/unstaged state likewise).
- Pin `69ea316…b535d8` confirmed; tree contains golden.
  Fresh install + idempotent re-runs + 3/5-way and barrier
  races all exit 0 (mv-collision loser branch proven live).
- Integrity: wrong-SHA, foreign-remote, dirty-tree, non-git
  fixtures all refuse fail-closed, stores preserved.
- Task legs: explicit PASS 3/3; explicit-over-cache + absent
  cache honest SKIP; corrupt cache aborts pre-runner exit 1.
- Full `task dev:test`: 1189/0/22, exit 0, golden 7/7 PASS.
  Focused server package: 145/0/0. Hermetic suite 17/17.
  Static (bash/exec/xtrace/gofmt/vet/build/Taskfile): clean.
- Diff review: A-29 = Taskfile wiring + new files only, no
  duplication/undo/conflict with PR #10; the five retained
  design decisions all hold behaviorally. No structural
  blockers → no fixes made.
- Evidence: `plans/evidence/a29/*-v2.log` (11 transcripts).
  Miniapps checkout read-only (HEAD + status unchanged).
  No commits/pushes/merges; A-29 still local-only, uncommitted.
- Verdict: PASS — READY FOR OWNER PUBLICATION (pending owner
  commit/PR; no push performed).
