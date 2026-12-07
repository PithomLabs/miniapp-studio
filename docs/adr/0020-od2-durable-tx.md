# ADR-0020: OD-2 Durable Tx — Split-Commit with Business-Marker Truth

**Status:** DECIDED 2026-12-07 under prompt2 owner delegation
(item D4). No signature is fabricated — this records the
delegated decision with its re-verified evidence, exact
intent-vs-letter accounting, and proof conditions; the owner
may still amend (amendment reopens AP1-D-02 proofs).
Supersedes draft-0020 (DRAFT 2026-12-06): direction KEPT,
evidence re-verified, §24.4 reading made explicit (§Reading),
labeling rule hardened (§Labeling).

**Target:** branch `vision-v2.2`. **Sources:** `plans/api/
v3_implementation_plan.md` §6 (OD-2 investigation), v3
§§6.3/7.1/24.4, `t1/durable` (re-inspected, citations below).

## Context

v3 §6.3/§7.1 require (D scope) the business mutation + durable
step completion marker to commit atomically in ONE PostgreSQL
transaction. v3 §24.4 requires the durable path to participate
in that transaction OR "another explicitly proven design that
preserves the same atomicity"; non-atomic dual-write WITHOUT a
complete recovery/reconciliation proof BLOCKS the implementation.

## Interface evidence (re-inspected 2026-12-07)

- `t1/durable.Store` (`types.go:120-187`) takes NO transaction
  handle on any method (all signatures read: ctx/tenant/id
  only — no `pgx.Tx` anywhere on the interface).
- `Checkpoint` (`pgstore.go:185`) begins its OWN tx
  (`pgstore.go:186`: `s.pool.Begin`) and is conditional on
  fence + expected pointer (`fence_generation = $6 AND
  next_step = $7`); repeat with the same (expected, next)
  after success matches zero rows → `ErrStaleTurn` (NOT
  idempotent-success — resume must reconcile, never blindly
  retry). Wait retirement rides the same tx.
- `InstallFence` (`pgstore.go:126`) installs monotonically
  (`fence_generation <= $1`: same-generation reinstall
  succeeds; older never overwrites newer).
- One tx-participation precedent EXISTS: `InsertSignalTx(ctx,
  tx, …)` (`pgstore.go:298`, doc: "atomic composition").
  But ADDING `CheckpointTx` is still a frozen-T1 semantic
  change → ADR-0010 STOP (verified: ADR-0010 bars `t1/`
  edits; changes need stop + owner + authority process).
- `ParkWait` arrival paths are non-destructive ("crashes
  retry against original wait state", `types.go:140-141`;
  stored-deadline-wins, `types.go:152-172`).
- Runtime structure is Run-then-Checkpoint (`runtime.go:380`
  loop → step.Run → `completeStep` → `Checkpoint(idx+1,
  idx)` at `runtime.go:515-517`): the business tx (inside
  step.Run) and the durable tx (Checkpoint) are INHERENTLY
  two transactions in the frozen path. The split is not
  introduced by this ADR — it is observed in the engine.

## Reading (§24.4 — made explicit)

Two readings were weighed. R1 (strict): "preserves the same
atomicity" means literal one-tx; split-commit is therefore
blocked; only OD-2a (T1 process) proceeds. R2: the gate's own
structure ("another explicitly proven design" + blocked ONLY
"without a complete recovery/reconciliation proof") contemplates
recovery-based designs; split-commit WITH a complete proof
satisfies the gate.

DECIDED: R2, for three reasons. (1) R1 renders "another
explicitly proven design" dead text (literal one-tx needs no
"design" — it needs a T1 edit); R2 gives every clause work.
(2) v3 §6.3's final paragraph anticipates non-participation
("Whether the frozen T1/Kernel implementation can participate
… is an explicit implementation gate … the contract does not
pretend it is already solved") and points at §24 — the
contract contemplates the frozen path NOT participating and
still provides the proven-design path. (3) Non-atomic
dual-write WITH a complete proof is precisely what the gate's
blocking clause exempts. R1 is recorded as the rejected
stricter reading: had R2 failed (no complete proof possible),
R1's STOP would have applied.

## Decision: split-commit with business-marker truth

Two transactions, ONE closed crash window (sequence enforced
by the runtime's Run-then-Checkpoint structure):

1. Business tx commits: app writes + SG-1 step marker
   (the RATIFIED + PROVEN SG-1 design — ADR-0018, checkbox
   checked 2026-12-07 on ap1-bmark + ap1-cfull; marker reuse
   is composition, not new authority).
2. Durable tx commits: `Checkpoint` advances pointer/status
   and retires the wait (runtime-owned).
3. Crash between (1) and (2): resume re-runs the step from
   the unadvanced pointer; the marker-guarded step Run reads
   the marker FIRST (present → skip re-execution, return the
   recorded result — the business write NEVER repeats), then
   the runtime Checkpoints with the STILL-expected pointer
   (it never moved — no special reconcile call needed in
   this case; the protocol IS the runtime's normal path).
4. Ambiguous Checkpoint commit (client timeout, response
   lost — NEVER assume rollback): resume reads marker
   (skip execution) then pointer: already advanced → step
   done (durable_steps has the result; the pointer-driven
   loop skips it); unadvanced → normal Checkpoint. A racing
   blind Checkpoint meets `ErrStaleTurn` → stale-turn
   backoff → redrive → pointer-driven resume (EXISTING
   mechanics converge; nothing new is assumed).
5. Fence ownership (single turn owns the row; InstallFence
   before any execution; every mutation verifies) makes
   read-then-checkpoint safe — no TOCTOU.
6. Wait-retirement split is safe under the same rule
   (non-destructive arrivals; resume re-Checkpoints).

## Intent-vs-letter accounting (EXACT — the mandate's
correctness condition; misrepresentation is a defect)

- v3 §6.3's same-transaction LETTER is NOT satisfied: two
  PostgreSQL transactions commit (business, then durable).
  No frozen interface permits one tx (Store takes none;
  Checkpoint owns its own; adding participation = T1 edit).
- v3 §6.3's INTENT — no duplicate business write,
  reconciled ambiguity, recorded-result replay — IS
  preserved, window-by-window (§Windows), conditional on
  the AP1-D-02 proofs passing. The preservation is by
  RECOVERY (marker-first resume), not by atomicity.
- RESIDUAL (bounded, stated, kill-proven): within one fenced
  turn, a business-committed/pointer-stale skew window is
  OBSERVABLE (concurrent readers may see the effect landed
  while the step is uncheckpointed). Bounded by turn
  duration (same-process back-to-back txs); no second turn
  can interleave (fence); crash inside it is THE kill-at-
  seam proof (maximal skew → resume converges). Status
  queries may lag by the window — documented, not hidden.

## Labeling rule (hard)

Evidence, code comments, and any conformance claim MUST say
"split-commit (intent)" and MUST NEVER say "atomic",
"single-transaction", or "one-tx" about D-Tx. A claim of
cross-store atomicity is forbidden by §24.4 and voids this
decision's proofs (reopen, do not relabel).

## Crash-window proof obligations (AP1-D-02 — the COMPLETE
proof §24.4 demands; every leg needs a red-then-green test)

- Business-tx crash (before commit): no marker → re-execute
  whole site. Prove: no partial business state (tx atomicity).
- Between-tx crash (marker committed, pointer stale): skip
  execution, runtime Checkpoints with still-expected pointer.
  Prove: exactly-once business effect + eventual pointer
  advance (KILL AT THIS EXACT SEAM, independent restart).
- Checkpoint-tx crash (process death → durable rollback):
  same as between-tx. Prove: resume converges.
- Ambiguous Checkpoint (timeout, response lost): fresh READ
  (marker, then pointer) on a new connection decides; NEVER
  assume rollback. Prove each timeout leg, both outcomes
  (committed-advanced AND rolled-back-stale).
- Fence loss mid-protocol: `ErrStaleTurn` → back off and
  redeliver (never silent success — the stranding rule).
  Prove: stale turn's writes rejected; live turn completes.
- Wait-retirement split: crash after business commit, before
  wait-retiring Checkpoint. Prove: resume retires; arrival
  in the window is non-destructive (no lost/double wake).

## Rejected/priced alternatives

- OD-2a literal one-tx via new `CheckpointTx`: the ONLY path
  to the LETTER of §6.3. PRICED (not rejected): requires the
  T1-authority change process + migration review, NOT just
  this track's owner. If the owner requires literal one-tx,
  this ADR stops here and that process starts. Not chosen:
  delegation cannot authorize T1 edits, and split-commit
  satisfies R2 with a complete proof.
- Non-atomic dual-write WITHOUT the marker protocol: BLOCKED
  by v3 §24.4 (no complete recovery proof possible — the
  marker IS the load-bearing element; SG-1's ratification +
  proof batteries are what make this decision available).

## Consequences

- AP1-D Tx sites UNBLOCKED (design decided; proofs confirm).
- SG-1 prerequisite SATISFIED (ADR-0018 closed 2026-12-07).
- Any failed window leg, any observed duplicate business
  write, or any labeling violation REOPENS this ADR (never
  weakens it, never relabels it).

## Ratification checklist (delegated D4 — decided)

- [x] Split-commit accepted WITH the intent-vs-letter
  distinction as stated (§Accounting; R2 reading recorded,
  R1 recorded as rejected).
- [x] Window-by-window proof plan accepted (§Windows).
- [x] D Tx implementation UNBLOCKED (SG-1 satisfied).
