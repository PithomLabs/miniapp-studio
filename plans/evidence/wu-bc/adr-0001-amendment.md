# ADR-Kernel-0001 amendment record (v2)

Date: 2026-12-03. Target: `main` @ `0a2edca`. No implementation,
migration, or T2 changes made under this amendment (owner order).

## Trigger

Owner review of `docs/adr/kernel/0001-txpolicy-cancel-authz.md`:
overall Option B direction + direct `pgx.Tx` approved; four closures
required before ratification. Userland K3 grant ownership, the K1–K8
boundary, the existing Policy contract, and the narrow cancellation
scope (only `RequestTickCancel`/`CancelBatch`) are preserved. No new
grant table, no new authority.

## What changed (ADR decisions 7–10 appended; header notes v2)

1. Memory sync primitive → decision 7: one shared bundle mutex across
   grant-check + grant-revoke + lifecycle transition (extends the
   `memoryDecider` pattern; per-store mutexes alone do not
   serialize). Reference fake's `Revoke` takes the same mutex.
   Conformance: deterministic N-goroutine revoke-vs-cancel race with
   exact single-outcome acceptance.
2. Static-wrapper reconciliation → decision 8: static permitted ONLY
   under (a) single process, (b) no runtime revocation, (c) no hot
   reload; all else requires PG-backed. Pairing failures fail closed
   via decision 4. `StaticPolicy` still does not implement TxPolicy.
3. Cancel Permission shape → decision 9: authenticated-actor Subject
   (minirun trust boundary), canonical `TickObject`/`BatchObject`
   Object (existing renderers), new `tick.cancel`/`batch.cancel`
   Operation constants. Cross-tenant + cross-namespace denial tests
   on Memory and PG.
4. Global lock order → decision 10: grant → lifecycle → K6 governs
   every multi-row path in that space. Grounded in a code audit:
   completions are single-statement (one lock max, lose cleanly),
   `DecideAtomic` is K6→K5 over disjoint rows — so the cancel bundle
   is the only multi-row tx there and no cycle exists. Future
   multi-row paths MUST join the order (normative). Conformance:
   cancel-vs-complete race, cancel-vs-recovery race, rollback proofs
   (denial and mid-bundle tx failure both leave zero writes).

## Amendment v3 (same date, owner-ordered, no implementation)

Owner accepted v2 in principle; required three clarifications:

1. Decision 7 expanded: shared Memory bundle mutex now covers
   grant-check + grant-revoke + lifecycle transition + K6
   terminalization (typed `Fail` close inside the bundle); competing
   Memory completion/recovery paths join the same mutex (coarse is
   acceptable — Memory is test/CLI-only). Legal terminal pairs
   defined; conformance proves no partial pair + single winner.
2. Decision 8 corrected: the three static predicates are explicit
   userland deployment requirements (review/checklist-enforced), NOT
   auto-detected — a type assertion cannot see topology, reload, or
   revocation APIs. Decision 4 scoped to tx-polarity pairing only.
   Safe shape aided by immutable construction (no setters/reload);
   no new interface added.
3. Decision 9 clarified: Subject populated by the trusted Miniapp
   server boundary from its authenticated principal; Kernel
   actor/audit string is not authentication; caller-controlled data
   must never determine Subject (future endpoint resolution code is
   in boundary review scope). Added empty/wrong-subject denials +
   no-substitution proof to conformance.
4. Decision 10 tied to decision 7's race criteria for the PG leg.

## Amendment v4 (same date, owner-ordered, no implementation)

Owner accepted v3 in principle; found decision 10 incomplete on
atomic completion/recovery semantics. Required: transition map vs
K6/cursor, common linearization point, recovery-first-cancel-check,
decided-ahead definition, failure pairs, crash/rollback proofs on
Memory/PG16/PG18 — grounded in `tick.go`, `batch.go`, `pgstore.go`,
`cursors.go` (all read in full).

Resolution (decision 10 rewritten, (a)–(g)):

- (a) Transition map: tick-control absent→running→
  completed|failed|cancel_requested→canceled with terminal
  replay/stand-down rules; cursor gains cancel_requested/canceled
  with direct aborted→canceled close and canceled→ErrTerminalCursor;
  every transition conditional; K6 coordinated per transition
  (cancel pairs Fail iff undecided; decided rows never touched).
- (b) Linearization point: the conditional lifecycle-row
  transition; all losers observe and write nothing. Implementation
  consequence recorded: tick completion MUST join the lifecycle
  record (today K6-only); batch saves MUST refuse
  cancel_requested/canceled; cancel_requested is terminal-for-new-work.
- (c) Recovery checks cancellation FIRST (adopt/run barred under
  cancel_requested/canceled); redrive may settle quiescent
  cancel_requested→canceled with zero handler calls; pre-emptive
  cancel creates never-started ticks directly as canceled.
- (d) Decided-ahead (K6 decided, cursor behind) defined as LEGAL
  transient: resume skips, cancel preserves into the report;
  reverse direction stays impossible (Row-18 refusal).
- (e) Failure pairs enumerated (tick + batch families) with the
  illegal set (terminal×undecided, cross-family pairs, K6
  overwrites).
- (f) Crash/rollback proofs on all three legs: denial byte-identical
  (audit appended, not state); mid-bundle failure zero-write (PG tx
  rollback, Memory validate-then-apply); decided-ahead resume,
  single-winner races, adopter-never-invokes — same criteria as
  decision 7.
- (g) v2 deadlock-freedom analysis preserved verbatim in substance.

Decisions 1–9 unchanged. No new interface, grant table, primitive,
or engine. Interface stays narrow.

## Amendment v5 (same date, owner-ordered, no implementation)

Owner accepted v4 in principle; one final gap: cancel racing
first-claim/adopt between lifecycle read/create and the separate K6
Claim/Adopt. Required atomic lifecycle gating of all four ops
(first-tick claim, tick adopt, first-item claim, item adopt).

Resolution (decision 10 gains (h); (g) updated for consistency;
1–9 and 10(a)–(f) unchanged):

- Each op checks/locks lifecycle AND establishes K6 claim/adopt as
  ONE serialized operation; preliminary read-then-claim explicitly
  insufficient. PG: one tx, lifecycle → K6 (consistent with
  cancel's grant → lifecycle → K6 prefix — no cycle). Memory joins
  the decision-7 bundle mutex.
- Gate rule: tick running (absent → create-if-absent in-bundle) and
  cursor running|aborted proceed; cancel_requested|canceled refuse
  with zero K6 writes (no row/version/lease change) and zero
  handler invocation; completed routes to existing replay.
- Both directions pinned: execution-wins → cancel observes live
  claim and quiesces via the fence path before terminalizing;
  cancellation-wins → later claim/adopt refuses.
- K3 re-checks stay pre-bundle per the accepted check-then-act
  precedent (gap §4); TxPolicy required ONLY at cancel (decision 5
  scope preserved); revocation-vs-claim remains the documented
  residual.
- Conformance: deterministic race per op × direction on Memory,
  PG16, PG18 (pause between lifecycle lock and K6 write via a
  beforeDecide-style seam; single winner, legal pair per (e)).

## Amendment v6 (same date, owner-ordered, no implementation)

Owner accepted v5 in principle; one structural omission: the
absent-cursor case for first-item claim and pre-emptive batch
cancellation. Required atomic create-if-absent with unique-key
conditional-insert serialization (SELECT FOR UPDATE on missing
rows explicitly rejected as protection), both win directions,
and race tests on Memory/PG16/PG18.

Resolution (decision 10(h) extended; everything else unchanged):

- Serialization point: the cursor identity
  `(tenant, namespace, batch)` via PK conditional insert
  (`INSERT .. ON CONFLICT DO NOTHING RETURNING`); on conflict,
  lock-then-follow the existing row; winner-abort resolves by
  bounded in-bundle retry or redrive conflict. Memory: same
  check-create-or-follow under the decision-7 bundle mutex.
- Execution-wins: running cursor + K6 claim in one bundle; later
  cancel observes and quiesces via the fence path. No orphaned
  holder, no overwritten outcome.
- Cancellation-wins: terminal canceled cursor created; later
  claims refuse with zero K6 writes and zero handler invocation.
- Tick-control creation follows the identical mechanism
  (extends v4 §(c) pre-emptive cancel with its race rule).
- Conformance: first-claim-vs-preemptive-cancel both directions,
  concurrent double-create, crash-between-create-and-K6 rollback
  (no cursor + no K6 row; clean recreate after) — all on Memory,
  PG16, PG18.

No new interface, grant table, primitive, or engine. Interface
stays narrow (one interface + one helper, unchanged since v2).

## Status

ADR remains PROPOSED (v6). Returned to owner for final
ratification; step 2 (implementation) still gated. No code,
migration, or T2 changes made under any amendment. Per owner
instruction, no further review items will be raised unless
implementation reveals a genuine structural violation.
