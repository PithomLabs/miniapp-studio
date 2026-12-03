# F1 Remediation — Completion Report

Date: 2026-12-03. Authority: owner GO on
`plans/evidence/wu-bc/f1-remediation-plan.md` (implement as
written). HEAD `0a2edca` (main); no reset/stash/clean; PG16/PG18
containers retained and running; all pre-existing uncommitted work
preserved.

## Implementation (plan §7, as written)

All in `kernel/minirun` runners; no bundle, store, migration, ADR
(decisions), API, or vocabulary change:

- **C1** (`batch.go`, `runItem`): handler `ErrFenced` /
  `EffectInProgressError` → bare `DriverConflictError`, placed
  after the Lost/Renew/deadline/Row-18 arms (timeout precedence
  and swallowed-effect rule untouched).
- **C2** (`tick.go`, `runWinner` failure branch): same predicates
  → `(nil, false, idempotency.ErrFenced)`, no record, no audit.
- **C3** (detached record ctx): per-item proof ctx in `runItem`
  (no signature change); run-scoped `recordCtx` (run budget +
  30s margin) in `RunBatch` for entry `Load`, both
  `RecordItemStep` calls, `save()` closure (+ its reload), and
  the started/timeout/item-failed/completed emits. Handler
  execution keeps the outer ctx.
- **C4** (Canceled-only gates): after the resume-entry block
  (fresh runs: zero audits/writes on withdrawal) and at loop top
  before the per-item `Check` (mid-run withdrawal stops before
  the next item; current `rep` returned, resumable).
  Completed-replay and cancel-refusal returns sit above the
  gates (read-only, tick parity for reads).

## Regression tests (plan §10)

New shared subtests (Memory + PG16 + PG18, existing wiring, no
skips), in `kernel/kerneltest/runners.go`:

- `CheckTick/fenced-handler-stands-down` (matrix #1; redrive leg
  covers #7).
- `CheckBatch/fenced-handler-conflicts` (#2; `runs==1` redrive
  covers #7–#8), `in-progress-handler-conflicts` (#2 variant).
- `CheckBatch/outer-cancel-records-plain-outcome`,
  `outer-cancel-fenced-handler-conflicts`,
  `outer-cancel-stops-before-next-item` (#3, all three parity
  rows).

Red-then-green per subtest (TDD order — tests landed first):

- Pre-fix RED, Memory: 5 red (`fenced-handler-stands-down`,
  `fenced-handler-conflicts`, `in-progress-handler-conflicts`,
  `outer-cancel-fenced-handler-conflicts`,
  `outer-cancel-stops-before-next-item`);
  `outer-cancel-records-plain-outcome` green (pins fixed
  behavior; its red is on PG).
- Pre-fix RED, PG16: mirror image —
  `outer-cancel-records-plain-outcome` red (conflict instead of
  record); `outer-cancel-fenced-handler-conflicts` green via the
  accidental Renew arm.
- Post-fix GREEN: all 6 subtests, Memory + PG16 (PG18 via gates).
- Same-arm proof: C1-only revert → PG
  `outer-cancel-fenced-handler-conflicts` goes RED (records the
  poison through the detached path), proving PG converges through
  the mapping arm, not Renew luck. Restore checksummed.

## Verification (plan §11–12)

- `task kernel:test` exit 0 → `f1-t1-v1.log`.
- `task kernel:test:db` exit 0 (PG16 + PG18, `-race`) →
  `f1-db-v1.log`.
- `task kernel:check` exit 0 (incl. module boundary).
- `TestItemSingleChargeMemory -count=100 -race`: ok (Row 16
  holds under the new arms).
- New subtests `-count=10 -race`: ok.
- Matrix #4–#12 carried suites green inside the gates (no test
  pins poison behavior — verified pre-change; the pre-canceled
  `DoEffect` surface test still passes with the stand-down
  return).
- F2: ADR 10(h) alignment paragraph added (mechanism text only).
- F4: ADR header → Ratified + trailer cleanup (history kept).
- F3: re-verified no-op (only the review itself names the
  retired tests; historical log stays byte-identical).

## M5 recalculation: COMPLETE (restored)

- §10.5 functional rows: 26/26 (F1 rows re-verified by the
  matrix; all other rows carried green).
- T1/T2 stable green with `-race`; flake suite stable.
- The review's sole Medium is closed with deterministic pins on
  all legs; Lows closed (F2/F4 applied, F3 verified no-op).
- No blockers remain. M5 — B/C RUNTIME COMPLETE is met
  (independently re-verifiable via §11 commands). WU-RTD still
  needs its own authorization.
