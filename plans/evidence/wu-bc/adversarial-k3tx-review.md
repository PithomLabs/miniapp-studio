# Independent Adversarial Review — K3-tx (ADR-Kernel-0001 v6), Flake Fix, M5 Closeout

Brief: `plans/prompt75.md`. Design authority: `docs/adr/kernel/
0001-txpolicy-cancel-authz.md` v6 + `plans/evidence/wu-bc/decision.md`.
Read-only review; one new artifact (this file). No live operations
beyond the disposable test databases.

## A. Verdict — BLOCKED

One Medium correctness/parity defect blocks approval: fenced
handler outcomes are recorded as terminal item/tick failures
instead of redriving, and batch Memory/PG diverge under outer
cancellation (F1, three deterministic repros). Three Lows are
non-blocking observations. Everything else — TxPolicy
atomicity, Decision 7 serialization, lifecycle/K6 bundles,
absent-row arbitration, migration 7, the flake fix, Row-16
re-proof, and 24 of 26 M5 rows — verifies independently.

## B. Reviewed baseline

Repo `/home/chaschel/Documents/go/miniapp-studio`, branch `main`,
HEAD `0a2edca` ("prompt73"); K3-tx = uncommitted delta (22 kernel
files, +1666/−204; new: `minirun/cancel.go`, `authzops.go`,
`cancel_test.go`, `pgstore/lifecycle.go`, migration `000007`,
`kerneltest/cancel.go`). Evidence revision: `plans/evidence/wu-bc/`
as found (implementation.md, decision.md, row16-reproof.md,
reverify docs, k3tx/flake logs). Containers `kernel-pg16/18`
used in place for T2, never stopped/modified (still Up).

## C. Findings

### F1 [Medium] — Fenced handler outcomes convert to terminal failures; Memory/PG diverge on outer cancel

- Location: `kernel/minirun/batch.go` `runItem` + `RunBatch`
  Continue branch; `kernel/minirun/tick.go` `runWinner`
  failure branch; `runItem` final `Renew(ctx, …)` (outer ctx).
- Violated: brief §4 (ErrFenced "without being converted into
  an operation failure"; "without leaving misleading durable
  state") and §3.4 parity (failure propagation, recovery).
- Repro 1 (deterministic, both backends): Continue batch,
  healthy renewal, handler returns `idempotency.ErrFenced` →
  item K6 terminally Failed, report `Failed:1`, batch
  "completes". A contention event (winner may have completed
  the work) is certified as item failure; the item never
  redrives though its op stays adoptable.
- Repro 2 (deterministic): same shape on ticks — handler
  `ErrFenced` → K6 failed + control `failed`, terminal replay.
- Repro 3 (deterministic divergence): outer ctx canceled
  mid-item (renewals healthy, Background ctx) → Memory
  records item Failed (Renew ignores ctx); PG returns
  DriverConflict via Renew-on-canceled-ctx (nothing recorded).
  Same input, different durable outcomes. (Tick path uses
  detached `recordCtx` — consistent; batch `runItem` uses
  outer `ctx` — the inconsistency.)
- Impact: report/op divergence (failed item + confirmed op
  induces wrong operator compensation); transient contention
  kills redrive under Continue; backend-dependent durable
  state. Single-charge unaffected (no double execution).
  Pre-existing mechanism, extended by the flake fix's new
  ancestor-cancel ErrFenced source; no test pins the mapping
  (grep-clean for ErrFenced handling in runners).
- Fix: map handler `ErrFenced` to redrive (`DriverConflictError`
  in `runItem`; stand-down without record in `runWinner`);
  align `runItem` final-Renew ctx with tick's detached bounded
  ctx. Regression: Continue + fenced handler → conflict (both
  legs); outer-cancel mid-item → identical outcomes both legs.

### F2 [Low] — Batch cursor creation deviates from ADR 10(h) mechanism

- `cancel.go:838-843` + `pgstore/lifecycle.go:777-786` proceed
  ungated on absent cursor (creation deferred to first save)
  instead of the ADR's claim-time conditional-INSERT. End-state
  contract holds in every interleaving I constructed (cancel
  converges via record-gate refusal; orphans inert — verified
  no raw Adopt/Complete path can revive them); both orders are
  pinned (`batch-cancel-mid-run` asserts the orphan + refusal;
  preemptive tests assert zero-K6). Deviation is mechanism,
  not behavior. Fix: one-paragraph ADR text alignment
  (record-gate convergence for items; claim-time creation
  remains true for ticks).

### F3 [Low] — M5 rows 9/12 cite retired tests

- Tracker rows 9, 12 cite `TestSelectiveRetryPostgres` /
  `TestCrashMidChunkPostgres`, which do not exist (retired per
  the documented rationale: K3-tx atomicity makes PG decided-
  ahead unproducible; Memory legs + rollback twins are the real
  evidence). Retirement itself is sound. Fix: repoint both rows
  to `TestLifecycleDeniedRollbackPostgres` +
  `TestLifecycleCommitFailureRollbackPostgres` + Memory legs.

### F4 [Low] — ADR header stale

- ADR header still reads PROPOSED / "no implementation
  authorized" while `decision.md` records Option-B
  ratification and the implementation exists. Fix: status line.

No findings in: TxPolicy contract, grant serialization,
lifecycle/K6 atomicity, absent-row races, migration 7/rollback,
audit/rollback, lease fencing, flake root-cause/fix, Row-16
proof, or evidence integrity. One candidate (infra/denial audit
aliasing) was disproven by probe: both backends branch on
`ErrDenied` and surface infra raw — separation holds at error
and audit layers.

## D. Required invariant assessment

- TxPolicy authorization atomicity — PASS (grant→lifecycle→K6
  order both backends; single-statement conditional writes;
  deny rollback + fresh-statement audit).
- Denial versus infrastructure-error separation — PASS (error
  channel: `ErrDenied` matrix pinned; audit channel: denial-
  only branch verified in code + probe).
- Trusted subject and tenant binding — PASS (server-supplied
  actor; tenant/namespace in key + permission object;
  cross-tenant/namespace denial pinned).
- Grant/revocation serialization — PASS (Memory: shared bundle
  mutex; PG: advisory xact/session lock pair — both genuine,
  deterministic ParkCheck proof executed on both legs).
- Tick and batch cancellation correctness — PASS (pre-emptive,
  mid-run record-gate + renewal-hook quiescence, terminal
  replay, direct-close, settle convergence — all executed).
- Lifecycle/K6 claim-adopt-complete coordination — PASS
  (claim/adopt/record gated; version fences; quiescence
  rules; orphan-inertness verified by caller audit).
- Absent-row arbitration and pre-emptive cancellation — PASS
  (conditional create + lock-and-follow; zero-K6 refusals
  pinned; legacy replay creates nothing). Mechanism note: F2.
- Memory/PostgreSQL semantic parity — FAIL (F1 outer-cancel
  divergence; all K3-tx/cancel paths otherwise parity-clean).
- PG16 and PG18 migration and transaction behavior — PASS
  (migration 7 + widened constraint verified; full T2 `-race`
  green both versions; down-migration cancel-row hazard
  documented + fails loudly).
- Audit and rollback correctness — PASS (denial evidence
  survives rollback; commit-failure twins assert zero rows +
  red-then-green; M4 joins hold).
- Lease fencing and stale-owner protection — PASS (K6 fence
  + renewal-hook quiescence + version fences; stale renewals
  stand down, executed).
- Ancestor-cancellation stand-down — PASS (causality sound:
  fence-caused outcomes imply check-fires; genuine outcomes
  journal truthfully; quarantine exception correct).
- Deadline-exceeded semantics — PASS (timeout arms decide
  terminally; Canceled-only stand-down; first-cause
  consistency verified).
- Adopt-after-expiry provider-key deduplication — PASS
  (Row-16: 2 calls, 1 charge, executed mem + pg16 + pg18).
- Single-charge invariant — PASS (charge-once across fence
  loss + redrive; loops below).
- Row 16 re-proof — PASS (root cause eliminated by
  construction; deterministic regression test + independent
  loops: mem 100×, pg16/pg18 25×, all green).
- Full M5 §10.5 acceptance — FAIL (blocked solely by F1 +
  rows 9/12 citation staleness (F3); 24/26 rows independently
  accepted with file+line evidence).

## E. Evidence-backed M5 verdict

M5 is NOT YET COMPLETE. 24 of 26 functional rows accepted
(conformance suites executed green on all legs with `-race`:
T1 + T2 pg16/pg18 — commands and results in review notes;
Row-16 loops: `TestItemSingleChargeMemory -count=100`,
`TestItemSingleChargePostgres -count=25` per version, all
green; cancel suite 13/13 both legs). Rows 9/12 evidence
citations are stale (cite retired tests — F3). Recording M5
COMPLETE additionally requires the F1 correction + its
regression pins re-executed. No evidence was missing,
altered, or untied except the two stale citations; all
other tracker claims match executed tests. T1/T2 evidence
logs are consistent with my independent runs (never cited
as proof).

## F. Remaining actions

1. F1: redrive mapping for handler-ErrFenced (batch + tick)
   + runItem Renew ctx alignment + regression tests both
   legs; re-run T1/T2.
2. F3: repoint tracker rows 9/12 to the rollback twins.
3. F2/F4: one-paragraph ADR touch-ups (mechanism text,
   header status).
