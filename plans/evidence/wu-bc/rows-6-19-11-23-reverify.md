# WU-BC rows 6/19 + 11/23 sub-parts — K3-tx re-verification (M5 recalc input)

Date: 2026-12-03. Authority: ADR-Kernel-0001 v6 (RATIFIED) + K3-tx
implementation phases A–D. Method: re-derive each blocked row from
current source + test bodies + fresh gate runs (no carried claims
for the four rows themselves; the other 22 rows are carried greens
per standing rule).

Blocked-row verdicts flip on this evidence; M5 is recalculated at
the end. Frozen inputs (`rows-rereeived.md`, `k3-tx-gap.md`, the
ratified ADR) are untouched — this file records the new verification.

## Row 6 — B: timeout/cancellation — COMPLETE (was MISSING)

The rereeived STOP listed four missing pieces; all four now exist:

1. `RequestTickCancel`: `kernel/minirun/cancel.go` (package entrypoint)
   + `Bundle.RequestTickCancel` (`kernel/minirun/bundle.go`) +
   `SettleTickCancel` janitorial convergence (both levels).
2. Tick-control record/table: `MemoryTickControl`
   (`kernel/minirun/cancel.go`) + `kernel_tick_controls`
   (`kernel/pgstore/migrations/000007_tick_controls.up.sql`) + PG
   `TickControlStore` (`kernel/pgstore/lifecycle.go`).
3. States `cancel_requested`/`canceled` (+`completed`/`failed`):
   `TickControl*` consts (`cancel.go`), `kernel_tick_controls_state`
   CHECK (000007), version-fenced transitions in both bundles.
4. `tick.cancel` K3 action: `OpTickCancel` + `TickCancelPermission`
   (`kernel/minirun/authzops.go`), evaluated in-tx via
   `authz.TxPolicy`/`CheckTx` (`kernel/authz/authz.go`) — the exact
   mechanism the STOP demanded (`k3-tx-gap.md` closed by
   implementation, not by waiver).

Timeout half: carried (Row 2 is in the 22 complete; `TickTimeoutError`
+ `tick.timeout` predate K3-tx and are exercised by the record bundle
`TickOutcomeTimeout` on all legs).

Tests (all legs — Memory/PG16/PG18, `-race`):
`CheckCancelLifecycle` tick subtests (`kernel/kerneltest/cancel.go`):
tick-preemptive (zero-K6 proof), tick-request-refuses-record
(record-gate quiescence, K6-undecided proof), tick-settle-quiesces-
holder (renewal-hook quiescence → `ErrFenced` stand-down),
tick-terminal-replay (zero-write replay), tick-failed-then-cancel-
replays-generic (K6-truth preservation + `ErrCancelNotRequested`),
tick-deny-and-tenant (cross-tenant/namespace denial +
`tick.cancel_denied`), gated-claim-adopt-determinism (legacy replay
with zero control creation), cancel-vs-complete-race (25-iteration
legal-terminal-pair hammer), revoke-vs-cancel-serialized
(deterministic Decision 7 proof — mutex park on Memory, advisory-
xact-lock park on PG). Plus white-box `kernel/minirun/cancel_test.go`
(transition/ensure/idempotency/deny-vs-infra/validation) and PG
twins `TestLifecycleDeniedRollbackPostgres` (denial rolls back, denial
audits persist) + `TestLifecycleCommitFailureRollbackPostgres`
(seam-injected crash → zero rows, red-then-green).

## Row 19 — C: cancellation — COMPLETE (was MISSING)

1. `CancelBatch` + `SettleBatchCancel`: `kernel/minirun/cancel.go` +
   Bundle methods (`bundle.go`).
2. Cursor cancel states: `CursorCancelRequested`/`CursorCanceled`
   (`kernel/minirun/minirun.go`); Memory `Save` refuses them except
   via the bundle + refuses saves over them (`ErrTerminalCursor`);
   PG `Save` mirrors exactly (`kernel/pgstore/cursors.go`);
   `kernel_cursors_status` CHECK widened (000007).
3. `batch.cancel` K3 action: `OpBatchCancel` +
   `BatchCancelPermission`, in-tx via `TxPolicy` (same bundle as
   ticks). Quiescent-aborted direct close per §10.2; item K6 rows
   deliberately untouched (inert-by-gate, pinned).
4. Pre-emptive cancel (absent cursor → terminal canceled, zero K6
   reads/writes) on both backends with lost-race re-read-and-follow
   on PG.

Tests: `CheckCancelLifecycle` batch subtests (batch-preemptive incl.
`BatchReport` typed mapping, batch-cancel-mid-run with committed-
item persistence + undecided-item proof, batch-aborted-direct-close
with exact 0-requested/1-canceled audit count, batch-completed-
replay with zero-write proof) × 3 legs + rollback twins above.

## Row 11 — B: status/audit/evidence — COMPLETE (was PARTIAL)

Blocked sub-part was cancel events (timeout/revocation events came
with the carried Rows 2/7). Now proven on all legs:
`tick.cancel_requested` (request path), `tick.canceled` (settle +
pre-emptive + direct paths, with `requested_by` provenance),
`tick.cancel_denied` (denial-only — infra failures surface raw via
`authz.ErrDenied`, pinned by `TestErrDeniedDistinguishesDenyFromInfra`
+ white-box deny/infra tests). Typed `TickCanceledError` replay via
`failedTickError` (control + K6-text double proof) asserted in
redrive subtests; M4 Join shape for in-tx audit failure pinned
natively on PG (`TestEvidenceFailureTickFailedPostgres`, DDL-real)
and by wrapper on Memory (shared subtest, PG-skipped by the
quarantine precedent).

## Row 23 — C: status/report/audit — COMPLETE (was PARTIAL)

Blocked sub-part was cancel evidence (timeout/revocation/retry-
exhaustion came with carried Rows 13/20; per-item failure evidence
was already proven). Now proven on all legs:
`batch.cancel_requested`/`batch.canceled`/`batch.cancel_denied`
(same deny/infra split), `BatchReport` reporting typed
`BatchCanceledError` for canceled/requested cursors (never a zero
report masquerading as success), terminal-save cause distinction
(cancel vs peer-completion) in `RunBatch`.

## Gate runs (this verification)

- T1: `task kernel:test` exit 0 — `k3tx-t1-v1.log` (gofmt + vet +
  `go test ./... -race -count=1`: authz/dryrun/kerneltest/minirun/
  pgstore all ok).
- T2: `task kernel:test:db` exit 0 — `k3tx-db-v1.log` (PG16 +
  PG18, `-race`, full pgstore suite incl. `TestCancelLifecycle-
  Postgres`, rollback twins, M4 twin, down-migrate converge).
- Race focus: `k3tx-race-v1.log` (kerneltest/minirun/authz `-race`).

Retirements made during this work (all documented in-tree):
2 PG wrapper-injection legs (crash-between semantics removed by
atomicity — PG-native rollback twins are stronger), 1 PG wrapper
audit subtest (DDL-native twin), all with Memory legs kept.

## M5 recalculation

- §10.5 functional rows: 26/26 COMPLETE (27/28 N/A, non-blocking).
  Rows 6, 19, 11, 23 flip on this file; the other 22 are carried.
- T2: GREEN (both versions, `-race`).
- T1: GREEN on these runs — but the §4.1 `TestItemSingleChargeMemory`
  flake (~12% per roll-up; reproduced once in-suite during this very
  work, then 5/5 isolated + green re-runs) is NOT fixed by K3-tx. It
  has its own pending work item (flake fix + row-16 re-proof).

Verdict: M5 — B/C RUNTIME COMPLETE is still NOT met. Rows are 26/26,
but the gate requires stable green and the flake breaks the "all
green" premise. Sole remaining M5 blocker: the single-charge flake
fix. No row work remains; nothing moves to WU-RTD.
