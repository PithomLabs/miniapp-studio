# F1 Remediation Plan — Fenced Outcomes Recorded as Terminal Failures + Memory/PG Outer-Cancel Divergence

Assignment: `plans/prompt75.1.md` (plan only — no source, migration,
ADR, or tracker modifications were made). Adversarial review:
`plans/evidence/wu-bc/adversarial-k3tx-review.md` (verdict BLOCKED on
F1; F2–F4 Low).

## 1. Executive summary

F1 is confirmed independently with three deterministic reproductions
(`f1-repro-v1/`, outputs below). Two distinct defects share one root
theme — the tick/batch runners mishandle fencing and caller
cancellation at the recording boundary:

1. **Error misclassification (repros 1–2, both backends).** A handler
   returning `idempotency.ErrFenced` (e.g. an inner `DoEffect` that
   stood down) is recorded as a terminal business failure: Continue
   batches certify `Failed:1` + K6 Failed and "complete"; ticks record
   K6 failed + control `failed`. A redriveable ownership event becomes
   permanent, and the report diverges from the still-adoptable op.
2. **Caller-cancel ctx plumbing (repro 3, divergence).** Outer ctx
   canceled mid-item with healthy renewals: Memory records the
   handler's outcome (its `Renew` ignores ctx); PG returns
   `DriverConflictError` (its `Renew` fails on the canceled ctx).
   Same input, different durable outcomes. Ticks don't diverge
   (detached `recordCtx`); batch `runItem` uses the outer ctx.

The correction is runner-local and narrow: map fenced/redriveable
handler outcomes to redrive (`DriverConflictError` for items,
record-less stand-down for ticks); record through a detached bounded
ctx mirroring ticks; add explicit Canceled-only gates so no new item
starts after the caller withdraws. No ADR change, no new primitive
or terminal state, no TxPolicy widening, no K5/K6 vocabulary change.
Row 16 is preserved by arm order (proven below) and re-pinned by the
regression matrix.

Verdict: **READY FOR IMPLEMENTATION** (see §13).

## 2. Verified baseline and source SHA

- Branch `main`, HEAD `0a2edcaaffec1127e1178e7ae5f311dba347175a`
  ("prompt73"); worktree has 89 uncommitted entries (K3-tx delta +
  prior session work, preserved untouched — matches the review's
  baseline: same HEAD + uncommitted kernel delta).
- Containers `kernel-pg16`/`kernel-pg18` Up, used in place, never
  stopped/modified/cleaned.
- Findings reproduce against this exact tree (commands in §3).
- No source, migration, ADR, tracker, or evidence-log file was
  modified; no commit/reset/stash/rebase/clean; PG probe rows use
  tenant `f1` + per-process namespaces (disjoint from all suite
  keys; scratch-DB rotation handles cleanup).

## 3. Exact deterministic reproductions of F1

Probe: `plans/evidence/wu-bc/f1-repro-v1/` (out-of-repo module with
a `replace` directive; zero repo modification). Deterministic by
construction: direct fenced returns (R1/R2) and barrier-channeled
mid-item cancel (R3) — no sleeps, no timing luck.

Commands (from `f1-repro-v1/`):

```
go mod tidy
F1_PG16="postgres://postgres:kernel@localhost:5546/kernel?sslmode=disable" \
F1_PG18="postgres://postgres:kernel@localhost:5547/kernel?sslmode=disable" \
  go run .
```

Observed output (run 912006, all legs):

```
R1-mem: runErr=<nil> dup=false rep={Total:1 Completed:0 Failed:1 ... Errors:map[i-0:kernel: idempotency generation fenced]} k6={completed:false failed:true}
R1-r1-pg16-...: runErr=<nil> dup=false rep.Completed=0 rep.Failed=1 k6={completed:false failed:true}
R1-r1-pg18-...: runErr=<nil> dup=false rep.Completed=0 rep.Failed=1 k6={completed:false failed:true}
R2-mem: runErr=kernel: idempotency generation fenced dup=false k6={completed:false failed:true} control={State:failed Version:2 Actor:op Reason:}
R2-r2-pg16-...: runErr=kernel: idempotency generation fenced dup=false k6={completed:false failed:true} control={State:failed Version:2 Actor:op Reason:}
R2-r2-pg18-...: runErr=kernel: idempotency generation fenced dup=false k6={completed:false failed:true} control={State:failed Version:2 Actor:op Reason:}
R3-mem: runErr=<nil> rep={Total:1 Completed:0 Failed:1 ... Errors:map[i-0:boom]} k6={completed:false failed:true}
R3-r3-pg16-...: runErr=kernel: batch "b-1" item "i-0" held by another driver (redrive) rep.Completed=0 rep.Failed=0 k6={completed:false failed:false}
R3-r3-pg18-...: runErr=kernel: batch "b-1" item "i-0" held by another driver (redrive) rep.Completed=0 rep.Failed=0 k6={completed:false failed:false}
```

Reading: R1/R2 confirm the poison on all three backends (fenced →
terminal failure, batch "completes" with `runErr=nil`). R3 confirms
the divergence (Memory records `Failed:1`; PG conflicts with zero
writes). R3-PG's conflict was traced to `runItem`'s final
`Renew(ctx, …)` (`kernel/minirun/batch.go:581-582`): pool ops on a
canceled ctx fail fast (isolated probe: `renew-on-canceled: err=
context canceled`), while Memory `Renew(_ context.Context, …)`
(`kernel/idempotency/idempotency.go:492`) ignores ctx by signature.

## 4. Root-cause explanation with file/symbol references

Two defects, one boundary (the runner recording boundary). Neither
is in the K3-tx bundles (which faithfully record what they are
given) nor in K6 (fencing works as specified).

**Defect A — fenced handler outcomes certified as business failure
(incorrect error classification).**

- Batch: `runItem` (`kernel/minirun/batch.go:599-600`) returns the
  handler error raw. `RunBatch`'s Continue branch records any
  non-conflict error via `RecordItemStep{Failed: true}` — including
  `idempotency.ErrFenced`. Result: K6 terminally Failed + cursor
  advanced + `Failed:1`, while the op stays ATTEMPTING/adoptable
  (the inner `DoEffect` correctly stood down). The item never
  redrives though recovery is possible and required.
- Tick: `runWinner` (`kernel/minirun/tick.go:196-206`, failure
  branch) records any non-nil handler error via
  `RecordTickOutcome{Failed}` — including `ErrFenced`. Result: K6
  failed + control `failed`, terminal replay forever.
- The existing fence arms (`runItem` Lost/Renew,
  `batch.go:576-583`; `runWinner` Lost/Renew, `tick.go:157-179`)
  only observe the runner's OWN lease. A handler that discovers
  fencing below it (op-level `DoEffect` stand-down, adopted op,
  or — since the Row 16 fix — ancestor cancellation) reports
  `ErrFenced` upward, and the runner has no arm for it
  (grep-verified: no `ErrFenced` handling in `batch.go` runner
  paths; `bundle.go` merely delegates, so the fix covers Bundle
  methods automatically).
- Mechanism predates the flake fix (op-renewal stand-down always
  returned raw `ErrFenced`); the Row 16 ancestor-cancel arm added a
  second, more frequent source. No test pins the mapping (verified
  grep-clean), and no existing test has a handler returning
  `ErrFenced`, so no test asserts the poison behavior.

**Defect B — outer-cancel ctx sensitivity (incorrect parity: store
ctx leaks into control flow).**

- `runItem`'s final ownership proof (`batch.go:581`) and the whole
  `RunBatch` record section (`RecordItemStep` calls, `save()`
  closure, completion emits) run on the caller's ctx. On PG every
  pool op honors ctx, so a mid-item outer cancel fails the Renew
  proof → `DriverConflictError`, zero writes. On Memory every op
  ignores ctx, so the same sequence records the handler's outcome.
  Ticks never diverged: `runWinner` records through `recordCtx`
  (`tick.go:155`, detached + 30s bound).
- Secondary instances of the same class (same fix shape, included
  in §7): no gate stops NEW items from starting after withdrawal
  (per-item `Check` + `acquireItem` keep the outer ctx), and the
  resume-entry `Load` + fresh `batch.started` emit run on the outer
  ctx. These are required for the §6.3 equivalence test with >1
  item to converge through identical arms on both backends.

**What it is not:** not a bundle defect (bundles record exactly
what the runner classifies); not a K6 defect (generation/lease
fencing held in every probe); not a TxPolicy defect (cancel paths
uninvolved); not an ADR violation (ADR-Kernel-0001 v6 pins
lifecycle/K6 coordination, not runner error classification — no
conflict, no re-ratification needed).

## 5. Canonical outcome and lifecycle contract

**Definitions.**

- **Business failure:** the handler executed under a live execution
  fence and produced a genuine business-level failure. Durably
  recorded (item Failed + cursor advance under Continue; tick K6
  failed + control `failed`; abort parks for policy-level retry).
- **Fencing/ownership loss:** the handler's execution ownership is
  no longer valid (own lease lost, generation adopted, op-level
  stand-down observed, or ancestor canceled). The owner must stand
  down and record NOTHING — never manufacture a terminal business
  decision from an interrupted execution. Redriveable by
  construction (K6 undecided + lifecycle running + op ATTEMPTING).
- **Caller cancellation:** the caller withdrew the current
  execution. It is NOT ownership loss (lease/generation intact).
  Consequences: (a) in-flight work with healthy ownership completes
  its RECORD on a detached ctx (durable truth for redrive — tick
  precedent); (b) NO new item starts after withdrawal (explicit
  Canceled-only gate); (c) a handler observing the cancel through
  its own `DoEffect` stands down with `ErrFenced` (Row 16, kept),
  which the runner maps to redrive per this plan.
- **Deadline exceeded:** UNCHANGED. Timeout arms keep precedence
  and record terminal timeout outcomes (`TickTimeoutError`,
  `ItemTimeoutError`, `BatchTimeoutError` + aborted park). A
  Canceled-only stand-down must never swallow a timeout, and
  timeout mapping must never journal an ancestor-cancel error as
  the outcome (it journals its own timeout text — verified in
  `runItem`/`runWinner` arm order).

**Contract answers (§3 Q1–Q7).**

1. A fenced or canceled owner may durably record NOTHING — not
   success, not failure, not timeout. (Unknown-caller-bug
   quarantine via `quarantineAbandoned` is the deliberate exception:
   a caller bug must quarantine as UNKNOWN with bug evidence rather
   than redrive a bug forever. Untouched by this plan.)
2. Fencing loss, caller cancel (pre-record), record refusal
   (stale/cancel/terminal), and store/commit failure all leave the
   item/tick eligible for recovery: K6 undecided, lifecycle running,
   cursor unmoved, op ATTEMPTING.
3. Only the live holder at record time records terminal business
   outcomes — proven inside the bundle (control/cursor lock +
   version match; K6 conditional writes). Stale owners fail the
   proof and stand down (existing arms, untouched).
4. Handler produced a result but lost its lease before recording:
   the result is DISCARDED (Lost/Renew arms), never recorded;
   redrive re-executes; provider idempotency keys dedupe external
   effects (Row 16 mechanism, kept).
5. Memory and PG arbitrate identically: same runner arm order, same
   detached record ctx, same explicit Canceled gates; backend
   differences (mutex vs tx) stay below the observable contract.
   Target table in §6.
6. Subsequent adoption observes: undecided K6 + running lifecycle +
   ATTEMPTING op → single-winner adopt (past expiry) or live-lease
   conflict (redrive later); never a poisoned terminal.
7. Confirmed external effects are protected by three independent
   layers (all untouched): K6 write-once conditional decisions,
   journal terminal replay (CONFIRMED replays, never re-fires),
   provider-key dedup on re-fire from ATTEMPTING. The new mapping
   arms return before any write, so they cannot overwrite a
   decision, mint a key, or convert UNKNOWN.

**Transition table** (owner state × event → runner action; identical
both backends after the fix):

| # | Situation | Durable writes | Runner returns | Recovery |
|---|---|---|---|---|
| 1 | Normal success, healthy owner | K6 Complete + lifecycle terminal + audit (one bundle) | result, nil | decided replay |
| 2 | Genuine handler failure, healthy owner | K6 Failed + lifecycle terminal + audit (one bundle); batch-Continue also folds report | outcome error | decided replay; Abort parks resumable |
| 3 | Caller canceled, healthy owner, handler completed | SAME as 1/2 (record on detached ctx) | outcome (+ nothing extra) | decided replay |
| 4 | Caller canceled before next item starts | none (gate) | `(rep, ctx.Err())`, no new work | resume from cursor |
| 5 | Deadline exceeded (item/tick/run) | terminal timeout outcome + audit (existing arms keep precedence) | `*TimeoutError` | timeout replay / abort-resume |
| 6 | Lease renewal failure (own) | none | conflict (`DriverConflict`) / `ErrFenced` | adopt past expiry, re-run |
| 7 | Stale generation at record | none (proof/bundle refuses) | conflict / `ErrFenced` | adopt past expiry, re-run |
| 8 | Handler reports `ErrFenced`, owner healthy | none (NEW mapping arm) | conflict / `ErrFenced`, no terminal audit | adopt past expiry, re-run |
| 9 | Handler reports op in-progress elsewhere | none (NEW mapping arm, same invariant) | conflict / `ErrFenced` | redrive later; op replays or adopts |
| 10 | Cancel concurrent with record | winner's bundle commits; loser observes (refusal → typed cancel; record → cancel replays terminal) | typed cancel or outcome | converge on durable state |
| 11 | Recovery/adoption after stand-down | adopter records under its own fence | outcome or redriveable wait | single-winner; losers await/fail-bounded |
| 12 | External effect confirmed before local cancel | op CONFIRMED already journaled; item/tick stands down or records per fence state | redriveable or outcome | op replays CONFIRMED; never re-fired |
| 13 | External effect ambiguous (UNKNOWN) | UNKNOWN journaled + quarantined (existing; runner records handler's mapping, never invents) | `EffectUnknownError` path | `DoReconcile` only; never blind retry |

No new terminal state, no new primitive (K1–K8 intact).

## 6. Memory/PostgreSQL behavior comparison

Pre-fix (probed, §3) vs post-fix (contract, §5):

| Sequence | Memory pre-fix | PG pre-fix | Both post-fix |
|---|---|---|---|
| Continue + handler `ErrFenced` | `Failed:1`, K6 Failed, batch "completes" | same poison | conflict, K6 undecided, cursor unmoved; redrive recovers |
| Tick + handler `ErrFenced` | K6 failed + control `failed`, terminal | same poison | `ErrFenced`, nothing recorded; redrive adopts |
| Outer cancel + plain handler outcome | recorded (Failed/Completed) | `DriverConflict`, zero writes | recorded on detached ctx (tick parity) |
| Outer cancel + fenced handler | recorded Failed (poison) | conflict via Renew arm | conflict via the SAME mapping arm |
| Outer cancel before next item | runs item 2 (Memory-stores) | raw pool error, loud zero | gate: `(rep, ctx.Err())`, item 2 never starts |
| Outer cancel, completed batch replay | replays | replays | replays (reads unaffected — gate sits past replay) |

Convergence mechanism: identical runner arm order + detached
record ctx + explicit Canceled gates. Backend differences remain
strictly below the observable surface (mutex vs tx, as today).

## 7. Recommended minimal correction

Four edits, all in `kernel/minirun` runners (`batch.go`,
`tick.go`). No bundle, store, migration, ADR, or API change.

**C1 — Map fenced handler outcomes to redrive (batch).**
`runItem` (`batch.go:599-600`): inside `if herr != nil`, first
branch `errors.Is(herr, idempotency.ErrFenced)` (plus
`errors.As(herr, &EffectInProgressError{})` — same invariant, see
below) → return bare `&DriverConflictError{}`. Placement is after
the Lost/Renew/deadline/Row-18 arms, so timeout precedence and the
swallowed-effect rule are untouched. `RunBatch`'s existing
conflict arm attributes the item; cursor untouched, K6 undecided,
op adoptable. (`EffectInProgressError` — `effect.go:319`, doc:
"Redrivable: the caller retries later" — is the same defect
through a second door: op live elsewhere recorded as item FAILED
poisons identically. One extra `errors.As` branch, own test case.
Flagged explicitly: the review named `ErrFenced`; this extends by
stated invariant, not by new design.)

**C2 — Map fenced handler outcomes to stand-down (tick).**
`runWinner` failure branch (`tick.go:196`): first line inside
`if err != nil`, same two predicates → return
`(nil, false, idempotency.ErrFenced)` with NO record and NO audit
(the tick is not fenced — its op is; `tick.fenced` would be a lie,
and brief §4 forbids misleading durable state). Mirrors the
`r.Lost()` arm's return shape. Timeout arm above keeps precedence.

**C3 — Detached record ctx (batch, tick parity).**
(a) `runItem` final Renew proof (`batch.go:581`): build a per-item
detached bounded ctx (`context.WithTimeout(context.WithoutCancel
(ctx), 30*time.Second)`, mirroring `tick.go:155`) instead of the
outer ctx — no signature change. (b) `RunBatch`: one detached
`recordCtx` (same shape) created beside `runDeadline`; use it for
both `RecordItemStep` calls, the `save()` closure, and the
completion/timeout/item-failed emits. Handler execution keeps the
outer ctx (deadlines + cancel must propagate INTO the handler for
the Row 16 stand-down and timeout arms). Resume-entry `Load` also
uses `recordCtx` (reads are side-effect-free; keeps replay working
under cancel on both backends).

**C4 — Explicit Canceled-only gates (no new work after
withdrawal).** Two one-liners,
`if errors.Is(ctx.Err(), context.Canceled) { return rep, false,
ctx.Err() }`: (a) after the resume-entry block, before the `save`
closure (withdrawn-never-started leaves zero audits/writes); (b)
at loop top before the per-item `Check` (withdrawn mid-run stops
before the next item; current `rep` returned, resumable).
Canceled-only (mirroring Row 16): caller-deadline still flows to
the `BatchTimeoutError` arm (park + audit, established).
Completed-replay and cancel-refusal returns sit above the gates
(read-only, unaffected — tick parity for reads).

Effect on backends: Memory behavior changes exactly where it was
poison/divergent; PG behavior changes from ctx-accidental to
arm-identical. No lock, tx, migration, or fence change; no new
TOCTOU (gates are checked-before-act on local ctx state; the
gate-vs-acquire micro-window is residual R2 — both outcomes legal,
zero partial state either way); recovery unchanged in shape
(conflict/undecided converge through existing redrive).

## 8. Alternatives considered and rejected

- **B1 — Classify inside the bundles** (`RecordItemStep`/
  `RecordTickOutcome` detect fenced outcomes). Rejected: records
  carry pre-classified kinds + strings — the fence nature is
  already erased at the bundle boundary (`ErrText`). Correct
  classification must happen at the error-typed boundary (runner).
  Would also split runner/bundle responsibility and complicate the
  PG tx SQL for zero benefit.
- **B2 — Make PG ignore ctx (match Memory).** Rejected: masks real
  pool outages as success paths and inverts the tick precedent
  (ticks detach deliberately). Weakens PG instead of fixing the
  contract — explicitly forbidden (§8 of the assignment).
- **B3 — Make both conflict on outer cancel (Memory ctx checks).**
  Rejected: discards valid outcomes from healthy owners and breaks
  tick parity (ticks record on outer cancel by design). Loses
  durable truth for redrive.
- **B4 — Detach the ENTIRE `RunBatch` (incl. Check/acquire).**
  Rejected: starts doomed work after withdrawal (wasted provider
  calls) and is less deterministic than the explicit gate (a
  canceled caller should get its cancellation echoed, not airmiles).
- **B5 — Status quo + document the divergence.** Rejected: violates
  §3.4 parity and brief §4 (misleading durable state is a
  correctness defect, not a documentation topic).
- **B6 — Extend to `UnconfirmedEffectError`-from-fenced
  (Row-18 laundering).** Deferred as residual R6, not rejected on
  merit: distinguishing requires tracker shape change (record the
  error alongside the op key). No repro names it; the review
  doesn't scope it. Sketched in §13.

None of the above changes the verdict: the recommended correction
is the only one that is runner-local, backend-uniform, ADR-clean,
and fully pinned by deterministic tests.

## 9. Row 16 and single-charge compatibility analysis

The Row 16 guarantees (§4 of the assignment) are preserved — by
arm order, not by luck:

- Row 16 run 1 takes `runItem`'s `r.Lost()` arm (`batch.go:576`,
  item renewal genuinely failed) — the new mapping arm sits below
  it and is unreachable there. The existing test's expectations
  (conflict, undecided K6, charge 1, resume confirms) are
  unaffected; it re-runs in §11.
- Ancestor-cancel stand-down (`effect.go:176,306`) is untouched.
  New interaction, now correct: ancestor cancel with HEALTHY item
  renewal (outer cancel, not fence loss) → handler's `DoEffect`
  stands down → runner maps to conflict (was: terminal failure on
  Memory). Op stays ATTEMPTING; redrive adopts; same provider key.
- `DeadlineExceeded` semantics untouched (timeout arms keep
  precedence over the new mapping arms in both runners).
- Single-charge invariant: the mapping arms return BEFORE any
  write, so they cannot cause double execution (conflict never runs
  twice concurrently — K6 claims serialize), mint keys, overwrite
  decisions (K6 write-once + conditional bundle writes intact), or
  convert UNKNOWN (mapping predicates are `ErrFenced`/
  `EffectInProgress` only — never `EffectUnknownError`, never
  `EffectFailedError`). Stale owners still cannot commit
  (generation/version fences untouched).
- Brief §4's hardest question (effect confirmed before local
  cancel): answered by layering, verified in code — a CONFIRMED op
  replays from the journal on redrive and is never re-fired; the
  runner mapping only affects undecided work. "No decision was
  recorded" (our stand-down) vs "the effect did not happen" remain
  distinguished exactly where they must be: the journal, not the
  process lifetime.

## 10. Deterministic regression-test matrix

New shared subtests (Memory + PG16 + PG18 via existing wiring; no
new suites, no skips). Determinism via direct fenced returns and
barrier-channeled cancel; short-lease expiry uses the existing
bounded poll-to-condition helper (condition-gated, not sleep-gated
— expiry is time-based by nature and `Adopt` requires it).

| # | Matrix item | Test (home) | Mechanism & what it proves |
|---|---|---|---|
| 1 | Fenced tick ≠ terminal failure | `CheckTick` += `fenced-handler-stands-down` (`kerneltest/runners.go`) | Handler returns `ErrFenced`, healthy lease → assert `ErrFenced`, K6 undecided, control running, no terminal audit; redrive past expiry completes (proves recoverability, not just non-record) |
| 2 | Fenced batch item ≠ terminal failure | `CheckBatch` += `fenced-handler-conflicts` (+ `in-progress-handler-conflicts` case) | Continue + fenced handler → conflict (not `Failed:1`), K6 undecided, cursor unmoved; redrive completes exactly once (`runs==1` also covers #8) |
| 3 | Outer-cancel equivalence | `CheckBatch` += three subtests: `outer-cancel-records-plain-outcome` (barrier cancel, plain error → identical recorded Failed both legs), `outer-cancel-fenced-handler-conflicts` (barrier cancel, `ErrFenced` → identical conflict both legs, same arm), `outer-cancel-stops-before-next-item` (2 items, cancel during item 1 → item 1 recorded, `(rep, Canceled)`, `runs==1` both legs — pins the C4 gate) | Proves §6 parity row by row through identical arms |
| 4 | Business failures stay terminal | Carried: continue-partial/abort suites + tick failure replay; re-run named in §11 | Proves the new arms (fenced-only predicates) don't swallow genuine failures |
| 5 | Deadline semantics unchanged | Carried: `TestTickTimeout*`, batch timeout/bounds suites; re-run | Proves timeout-arm precedence over the new mapping arms |
| 6 | Stale generations can't write | Carried: `CheckFencedLeases`, `CheckDoEffectFences` (incl. `ancestor-cancel-stands-down`); re-run | Proves fences untouched (new arms return before any write) |
| 7 | Adopt-and-recover | Inside #1–#3 redrive legs (adopt past expiry → decide/complete; assert outcomes + counts) | Proves conflicts converge instead of wedging |
| 8 | Completed never replayed | Inside #2 redrive (`runs==1`) + carried replay suites | Proves conflict path doesn't touch `Done` |
| 9 | Single-charge preserved | Carried: `CheckItemSingleCharge` + loops (Memory 100×, PG 25× each); re-run | Proves charge-once across the new arms |
| 10 | Cancel/record races legal-only | Carried: `cancel-vs-complete-race` hammer + full cancel suite; re-run | Proves no new illegal terminal pair |
| 11 | Storage/commit failures honest | Carried: rollback twins, M4 twin, evidence suites; re-run | Proves mapping arms return raw errors (no Join masking: conflict/`ErrFenced` unadorned) |
| 12 | K3-tx + Row 16 green | Full gates (§11) | Proves no regression in settled guarantees |

Merely raising `-count` proves nothing; every new subtest above is
barrier- or return-deterministic (fails pre-fix on first run by
construction — the implementer must demonstrate red-then-green per
subtest as was done for the Row 16 regression).

## 11. Exact verification commands

Focused (deterministic; `-count=10` is a stability signal, not the
proof — barriers are):

```
cd kernel
go test ./kerneltest/ -run 'TestTickMemory/fenced-handler-stands-down' -count=10 -race
go test ./kerneltest/ -run 'TestBatchMemory/fenced-handler-conflicts' -count=10 -race
go test ./kerneltest/ -run 'TestBatchMemory/outer-cancel' -count=10 -race
go test ./kerneltest/ -run 'TestItemSingleChargeMemory' -count=100 -race
go test ./kerneltest/ -run 'TestDoEffectFencesMemory' -count=1 -race
KERNEL_TEST_DATABASE_URL="postgres://postgres:kernel@localhost:5546/kernel?sslmode=disable" \
  go test ./pgstore/ -run 'TestCancelLifecyclePostgres|TestItemSingleChargePostgres|TestDoEffectFencesPostgres|TestTickPostgres|TestBatchPostgres' -count=1 -race
# same with :5547 (PG18)
```

Gates (acceptance):

```
task kernel:test        # T1: gofmt + vet + full -race suite
task kernel:test:db     # T2: PG16 + PG18 -race pgstore
task kernel:check       # format + vet + module boundary
```

Acceptance also requires: red-then-green transcript per new
subtest (stash-free: implementer demonstrates via targeted revert
as in `row16-reproof.md`), and versioned logs under
`plans/evidence/wu-bc/` (never overwrite existing `*-v1.log`).

## 12. F2–F4 documentation correction list

- **F2** (`docs/adr/kernel/0001-txpolicy-cancel-authz.md`,
  Decision 10(h), ~lines 277–315): one-paragraph alignment — item
  absent-cursor claims proceed ungated with creation deferred to
  first record; convergence via the record-gate refusal +
  orphan-inertness (pinned: `batch-cancel-mid-run` asserts orphan +
  refusal; preemptive tests assert zero-K6); claim-time
  conditional-INSERT remains the mechanism for ticks. No behavior
  change, no decision reopened (reviewer verified end-state
  conformance in every interleaving).
- **F3**: NO correction — premise unverified. Exhaustive search
  (`grep -rln "TestCrashMidChunk\|TestSelectiveRetry" --include=
  '*.md' .` plus `Check*`/Memory-leg variants) finds the retired
  names in NO tracker file: only the review itself and the
  historical versioned log `int-kernel-t2-v1.log` (which must stay
  byte-identical as run evidence). The actual crash-mid-chunk /
  selective-retry rows (Rows 14/15, not 9/12) cite only extant
  `Check*` suites. Recommended action: none; IF the owner locates
  such rows, repoint to `TestLifecycleDeniedRollbackPostgres` +
  `TestLifecycleCommitFailureRollbackPostgres` + Memory legs per
  the review. (Flagged transparently since the brief asked for an
  exact file and none exists.)
- **F4** (same ADR file, header lines 3–34): status
  `Proposed (awaiting Owner ratification…)` → `Ratified` with the
  v6 ratification record; drop the per-amendment "Still PROPOSED;
  no implementation authorized" trailers (or convert to a version
  history — implementer's choice, owner to confirm).

All three are doc-only, post-implementation, and must not trigger
redesign (explicitly out of F1's critical path).

## 13. Risks, residuals, and explicit acceptance criteria

**Residuals (documented, out of F1 scope, no state corruption in
any of them):**

- R1: resume-entry/fresh-call behavior under a PRE-canceled ctx
  (entry `Check` is policy-defined; PG SQL policies fail where map
  fakes proceed — error-shape only, zero state delta either way
  since `Check` precedes all writes). Follow-up: entry-gate-vs-
  replay decision (tick replays decided outcomes under cancel
  today; batch should match deliberately, not accidentally).
- R2: gate-vs-acquire micro-window (cancel lands between the C4
  gate and `acquireItem`): PG fails loud/zero-state, Memory
  proceeds-and-records-valid — both legal, error-shape-only
  divergence. Closing needs an in-loop test seam; not F1.
- R3: tick-entry `Claim` on canceled ctx (same class as R1).
- R4: op orphan on item timeout (Continue+timeout records item
  Failed while the op stays ATTEMPTING — pre-existing; needs a
  product-level op/item lifecycle decision, untouched by F1).
- R5: stand-down audit silence (fenced attempts emit started-but-no-
  terminal — inferable, but an explicit `*.stood_down` evidence
  event is a possible follow-up; deliberately NOT added here to
  avoid inventing vocabulary mid-remediation).
- R6: Row-18 laundering of swallowed fenced errors into
  `UnconfirmedEffectError` → terminal failure (same invariant,
  different mechanism — needs tracker shape change; sketched fix:
  record error alongside op key, map fenced-caused to conflict).

**Risks:** the mapping arms change error VALUES in previously
corrupt situations (conflict/`ErrFenced` where terminal failure
was) — no in-repo caller consumes those values (verified: no
non-kernel references to the runner error types; no test pins the
poison). No deadlock (no new locks), no lock-order change, no new
TOCTOU beyond R2 (both outcomes legal), no stale-write path (arms
return before any write; fences untouched).

**Acceptance criteria:** (a) all 12 matrix items green on Memory +
PG16 + PG18 with `-race`; (b) red-then-green transcript per new
subtest; (c) `task kernel:test`, `task kernel:test:db`, `task
kernel:check` all exit 0; (d) versioned evidence logs added (no
existing log touched); (e) F2–F4 doc touch-ups applied
post-implementation (F3 as no-op with this verification cited);
(f) M5 recalculated from the resulting evidence only.

**READY FOR IMPLEMENTATION** — root cause established by
independent deterministic reproduction, contract unambiguous
(§5 table), correction narrowly scoped to four runner edits (§7),
regression tests specified per matrix item (§10), Row 16
compatibility proven by arm order (§9). No structural conflict
with ADR-Kernel-0001 v6 or frozen K1–K8 contracts was found.
