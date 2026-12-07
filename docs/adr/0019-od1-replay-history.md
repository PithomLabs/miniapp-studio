# ADR-0019: OD-1 Class D Replay — Verified-Straight-Line Translation with Replay Cursors

**Status:** DECIDED 2026-12-07 under prompt2 owner delegation
(item D3). No signature is fabricated — this records the
delegated decision with its re-verified evidence, exact
amendment, and proof conditions; the owner may still amend
(amendment reopens AP1-D-01 proofs). Supersedes draft-0019
(DRAFT 2026-12-06): the draft's option-(a) direction is KEPT
but its mechanism ("step-graph edges or separate definitions")
is CORRECTED (§Evidence, §Corrections) and its §20.5 vacation
claim is NARROWED (sequence rows CAN run — §Coverage).

**Target:** branch `vision-v2.2`. **Sources:** `plans/api/
v3_implementation_plan.md` §6 (OD-1 investigation), v3
§§8/20.4/20.5/24.3/24.5, `t1/durable` (re-inspected, citations
below — no claim below is taken on the draft's word).

## Context

v3 §8 requires function-replay: re-invoke the Flow handler,
return recorded results for completed verb-sites, enforce
site-sequence determinism, fail closed on divergence. v3 §24.3
requires the replay host/history mechanism to be identified in
the EXISTING PostgreSQL-native Class D path (site order,
result schemas, replay version, failure/divergence state),
with a named ADR + proof before facade work. v3 §24.5 forbids
facade-over-claim and silent weakening.

## Interface evidence (re-inspected 2026-12-07)

`t1/durable` is a FORWARD-ONLY STEP-INDEX engine, not a replay
host (draft's core claim CONFIRMED):

- Linear `Definition{Steps []Step}` (`runtime.go:83-87`),
  executed by index (`runtime.go:380`: `for idx :=
  w.NextStep; idx < len(def.Steps); idx++`). NO branches,
  edges, goto, conditional dispatch, or cross-definition
  calls exist anywhere in the engine.
- Per-step latest `StepRecord` (name/status/result/error/
  attempts; `types.go:50-58`); `ListSteps` is documented
  "unordered set; pointer drives execution" (`types.go:186`).
  Order lives ONLY in the registered Definition + pointer.
- Results are bare `[]byte` (no schemas on the row);
  divergence has NO record (hold reasons go to audit
  narrative only); no function re-invocation exists.
- Version string + skew→hold (`runtime.go:310`), pointer-range
  + step-name compat gate on AdoptVersion, fenced turns
  (`InstallFence`, `pgstore.go:126`, monotonic `<=` install),
  `Checkpoint` requiring fence + expected pointer
  (`pgstore.go:185`), signals with `ConsumedAtStep`,
  non-destructive ParkWait arrival, timers/sweeps/Cancel.

## Decision: (a′) verified translation + replay cursors

Flow handlers are restricted to a translator-verified
STRAIGHT-LINE subset (exact accept/reject rules = AP1-D-01
deliverable, default-deny: anything not explicitly accepted
is rejected with a diagnostic — no silent acceptance, never
a guess). A build-time Studio tool verifies the subset and
extracts the ordered site list into a checked-in order
manifest (byte-reproducible: re-running the tool in CI must
reproduce it exactly, protobuf-style). Registration builds
the `Definition` from the manifest: one step per verb-site,
EACH step's Run re-invoking THE handler under a replay cursor:

- Verbs at completed sites return recorded results (Load/Tx/
  Effect via the PROVEN SG-1 marker/journal machinery —
  markers do the short-circuiting; the cursor adds no second
  journal); Wait/Sleep re-observe durable wait state
  (ParkWait arrived-path; RTD6 recovery covers
  consumed-but-uncheckpointed).
- Pure code re-runs deterministically (inputs: immutable
  handler input + recorded verb returns — locals rebind
  identically; untracked side effects are out-of-contract
  per §7.2, same as B/C).
- The cursor counts encountered sites and compares EACH
  against definition order: mismatch = replay divergence →
  fail closed BEFORE executing the unexpected verb (no new
  mutation). The comparison basis is the PINNED DEFINITION,
  not a code-history journal (none exists — honestly so).
- Divergence handling (record + terminal/held transition via
  the facade-owned Store handle; NO redrive loop) is an
  AP1-D-01 design point with proof conditions below.

This IS function replay in §8's four-part form
(re-invoke ✓, recorded results ✓, sequence enforcement ✓,
divergence fail-closed ✓). Mechanism identification for
§24.3: order = pinned Definition; schemas = translated code
+ contract fingerprint; version = string + skew-hold +
AdoptVersion gate; failure = StepRecords + statuses;
divergence = runtime check + recorded terminal/hold.

## Amendment record (EXACT — this ADR is the instrument §24.3
calls for; the v3 .md file itself is untouched per ADR-0010)

1. §8 mechanism: the sequence-comparison basis is the pinned
   translated Definition, not a persisted code-execution
   history (no such history exists in the frozen path).
2. Handler language: straight-line subset ONLY in AP1 (all
   control flow — if/for/switch/select/goto/range/go/defer,
   closures over mutable state, map iteration, unallowlisted
   calls — diagnosed at build time). The exact subset rules
   are an AP1-D-01 deliverable with mutation fixtures.
3. §20.5: branch-CHANGE sub-rows VACATED (branches are
   inexpressible — nothing to change); ALL other §20.5 rows
   MUST prove (listed in §Coverage). The vacation register
   names each vacated sub-row with this rationale.
4. Branch verb (`Branch` with recorded-arm divergence rule)
   is DESIGNED but DEFERRED (named future extension, not
   AP1 — the minimal subset is more likely correct).

## Corrections to draft-0019 (superseded text)

- "Branches become explicit step-graph edges or separate
  definitions": WRONG — no edges or cross-definition
  dispatch exist in the engine (verified above). The subset
  needs neither (branches are rejected, not represented).
- "§20.5 sequence-compare rows cannot run (no history)":
  SUPERSEDED — they run against definition order (see
  §Coverage). Only branch-change sub-rows vacate.

## Coverage (§20.5 under (a′))

- Same input + recorded results → same site/verb sequence:
  PROVE (re-invoke, assert encountered == definition order).
- Nondeterministic site generation rejected statically:
  PROVE (translator rejects all control flow; mutation
  fixtures per construct).
- Changed site order/verb/schema detected as divergence:
  PROVE (backdoor fixtures that defeat static checks —
  e.g., package-var-flipped order between turns — must
  trip the runtime check).
- Divergence fails closed without new mutation: PROVE (same
  fixtures; assert no provider hit + recorded + terminal/
  held + no redrive loop).
- New Version required for semantic change: PROVE
  (skew-hold + AdoptVersion + routing registry; §20.7(D)).
- Branch-change detection: VACATED (inexpressible in the
  subset — register entry per sub-row).

§20.4 (11 rows incl. never-driverless) MUST ALL PROVE via
the kill-between-every-pair battery with independent
restart (same harness discipline as B/C kills).

## Rejected alternatives

- (b) Extend history (order/schemas/divergence/fingerprint on
  the durable row): needs T1 edits → ADR-0010 STOP. PRICED,
  not chosen: T1-authority process + migration review. The
  ONLY path to code-history comparison; delegation cannot
  authorize it.
- (c) Adapter-side site journal: second journal — forbidden
  by v3 §2.4 ("no second workflow journal or runtime").
- Pretending step-index IS replay: facade-over-claim —
  forbidden by v3 §24.5.
- (d) Replay without a comparison basis (re-invoke but
  compare against nothing): incoherent — re-invocation
  without a divergence oracle adds no safety over markers.
- (e) Defer Class D entirely: rejected — straight-line
  durable flows (multi-step sagas with waits/signals/
  effects/timers) are genuinely useful, and this design is
  honest (explicit subset, diagnosed rejections, fidelity
  proofs, no facade).

## P-3 verification item (accepted as interface evidence;
race proof is a D-03 condition, NOT claimed here)

`InsertSignalTx(ctx, tx, …)` (`pgstore.go:298`) accepts a
caller tx (doc: "atomic composition"), so the approval
delivery path CAN run inside a caller-owned lock-capable tx.
D-03 must construct that tx and prove the §20.2
linearizability race on the real mutation path. If a later
finding shows the intake path forces READ ONLY, this ADR
reopens. (Verified by reading; the RACE ITSELF is unproven
until D-03 — never cited as green before then.)

## Consequences

- AP1-D-01 host work UNBLOCKED (Tx sites additionally wait
  for OD-2's design, decided in ADR-0020; proofs compose).
- Translator spec + tool + fidelity gate are AP1-D-01
  deliverables (not pre-work — the DECISION fixes the shape;
  the SHAPE's exact rules are implementation with proof
  conditions, SG-1-style).
- Any translator acceptance beyond the stated subset, any
  §20.5 row neither proven nor registered-vacated, or any
  divergence redrive loop REOPENS this ADR (never weakens it).

## Proof conditions (AP1-D-01/D-04; failure reopens)

Translator rules + per-rule accept/reject mutation fixtures;
manifest byte-reproducibility gate; fidelity (every verb-site
⇔ exactly one step, order preserved — mechanically checked);
§20.4 11-row kill battery; §20.5 4.5-row battery + vacation
register; divergence legs (closed, recorded, no new mutation,
no loop); skew-hold + AdoptVersion + routing registry +
unavailable-handler hold (§20.7(D)); Sleep-duration-change
divergence; duplicate-site diagnostics.

## Ratification checklist (delegated D3 — decided)

- [x] Decision (a′) accepted WITH the §8 amendment as stated
  (§Mechanism + §Amendment + §Corrections above).
- [x] §20.5 coverage accepted as listed (§Coverage; branch-
  change sub-rows vacated, all others must prove).
- [x] P-3 interface evidence accepted; race proof gated on D-03.
- [x] AP1-D host work UNBLOCKED (Tx sites per ADR-0020).
