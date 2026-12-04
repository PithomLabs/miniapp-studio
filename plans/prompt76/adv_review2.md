# Adversarial Review 2 — Remediation of 2 MAJOR + 11 MINOR (prompt76)

Brief: `plans/prompt76/prompt2.md`. Target: HEAD `2b5ce5f` + worktree.
Read-only; this file is the sole artifact. No live Neon executed.

## 1. Verdict: NEEDS-REWORK (one MINOR documentation item)

F1 and F2 fixes verified correct and complete in code, tests, and
gates. Ten of eleven MINORs verified closed. The single gap:
pending-first-drive has no driver and no explicit unverified-status
record anywhere (M1 below) — a five-minute documentation addition
that does not need a re-review cycle. Everything else passes.

## 2. Findings table

| SEV | file:line | title | trigger | consequence | evidence |
|---|---|---|---|---|---|
| MINOR | (no file — missing record) | Pending-first-drive unverified status unreported | Owner/host looks for first-turn trigger contract | Silent assumption; future host may assume sweep covers pending (it covers waiting/running only) | Exhaustive grep: zero mentions in review-fixes log, todo, code |
| OBS | durable/memory.go:231 vs pgstore.go:391 | Timer due-compare differs sub-µs (raw vs truncated) | Fake-clock now inside (tr, timerAt) | Backends disagree deterministically in tests; unobservable in prod | Code read; d4 test pins storage only |
| OBS | river/resume.go:needsDriver | `pending` job state skips redrive | Pending resume job (unreachable in-tree; insert-only state nothing sets) | Would strand if ever created; redrive would be the safe default | Code read; no in-tree producer |
| OBS | durable/runtime.go:AdoptVersion | Adopt during live turn not fenced | Operator/host adopts mid-turn (no host exists) | Old-version turn keeps writing post-adopt; version-mixed history | Pre-existing residual, unchanged |

No BLOCKER. No MAJOR. No other MINOR.

## 3. Detailed F1 assessment — PASS

InstallFence is the linearization point: K6 claim/adopt elects a
candidate; zero execution or mutation precedes successful install
(proven by `TestFence_AdoptInstallPause`: adopted gen visible in
K6 while fence stays old, zero runs/steps/attempt-burn). Monotonic
both backends (Memory `<=` guard; PG conditional UPDATE, losers
→ ErrStaleTurn); same-generation reinstall idempotent. Every
mutation verifies atomically: CAS (predicate), Checkpoint
(fence + expected-pointer predicate), ParkWait (under row
lock/mutex before consume/park), IncrementAttempts (predicate),
signal consumption (inside ParkWait tx). All seven stale sites
map to BusyError (redelivery, never silent completion).
Renewal verified liveness-only (per-step, safety independent).
Crash at every handoff converges (adopt→install→reconcile→execute
traced). Memory/PG equivalent orderings. Killers probed:
delayed install, competing installs, adopt-before-write,
crash windows — all hold.

## 4. Detailed F2 assessment — PASS

MaxAttempts=50 explicit (`2 * durable.DefaultMaxAttempts`) wired
in `buildRiverConfig`; `TestBuildRiverConfig_MaxAttempts` asserts
the effective built value + inequality + passthrough (not the
constant alone). Headroom justified: 1:1 error turns bounded by
durable 25 + 25 River-only burns, sweep backstop beyond that.
Recovery sweep redrives stuck RUNNING with no live driver;
`needsDriver` matrix complete over all 8 River states + default→
redrive; tenant-scoped exact-args lookup; per-row-tenant fanout;
concurrent/crash cases converge via fencing + re-detection.
Terminal states never resurrected (short-circuit dominates all
orders). durable/ scheduler-free verified (no timers/sleeps/
queues outside tests). Pending-first-drive: no driver exists
(sweep covers RUNNING only) — true gap is §6-M1 (unreported),
not mechanism.

## 5. MINOR dispositions (11/11 verified fixed)

1. EffectKey length-prefix framing — PASS (injectivity incl.
   hostile parts, max-size Validate, legacy-divergence pinned
   safe direction; greenfield verified by claim).
2. Timer truncate both backends — PASS (+ sub-µs compare
   observation above; storage proven by d4 nanos test).
3. Non-destructive arrival + Checkpoint clears — PASS
   (crash-then-original-deadline test green).
4. ADRRef EvalSymlinks + 1MiB cap — PASS (test pins both).
5. MigrateDown (lock, per-file tx, 42P01) + up→down→up live
   cycle — PASS (Neon log green).
6. Dot-import Tick/RunBatch detection — PASS (test green).
7. DBOS positive markers symmetric — PASS (test green).
8. Misconfig → JobCancel table — PASS (both workers).
9. Audit narrowed (completions-only cross-detection) +
   cancel-under-outage pin — PASS (comment + test + zero
   consumers re-verified).
10. AdoptVersion compat gate — PASS (registered-version +
    pointer-range + step-subset + test). Residual: reorder
    human-reviewed (accurately documented).
11. ADR header Ratified — PASS (verified `Ratified (v6…)`,
    zero PROPOSED; not reproducible per brief instruction).

## 6. Gates and admit baseline

- `go test ./durable/ ./river/ -race -count=1` — PASS (6.1s/1.0s).
- `task policy:check` — PASS (deps+boundary+endpoint).
- `go build ./...` — PASS.
- Admit: observed failures EXACTLY equal tb6-v1.log baseline-7
  names (verified by diff, not count): TestAdmitMinirunUse,
  TestAdmitRawStores, TestClassBindAWithRunner, TestClassBindPass,
  TestClassBindSkippedWithoutSpec, TestClassBindSpecMismatch,
  TestCoverageKernelProbe — all `modules/unverified` env cause.
  Provenance: tb6 artifact present; pristine-worktree claim
  trusted (recreation outside permitted actions).
- Live legs NOT re-run (brief instruction); review-fixes-live
  log shows durable ok + river ok, 33 PASS / 0 FAIL. PG16: NOT RUN.

## 7. Frozen boundaries and residuals

- kernel/: package set identical to HEAD; zero references to
  durable/river remediation symbols; diffs present belong to the
  separate K3-tx track (out of scope, previously reviewed).
- w1pilot/: zero diffs. No new primitives, no fork, D1 intact.
- No credentials/DSNs generated; /tmp probes removed (none
  written this session — all verification via gates + logs).
- Residuals: reorder-human-reviewed ✓ documented; ADR TOCTOU ✓
  documented in code; pending-first-drive ✗ UNDOCUMENTED (M1).

## 8. Commit-decision readiness

NOT YET — sole blocker is MINOR M1 (pending-first-drive record).
After that one-paragraph addition (review-fixes log + code
comment at `StuckWorkflows` or `Resume`), no re-review needed;
the work is then ready for the Owner's commit decision.
