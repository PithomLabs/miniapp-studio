# ADR-0018: SG-1 Step-Result Authority — K6 Fencing + Business-Tx-Embedded Markers

**Status:** DECIDED 2026-12-07 under prompt2 owner delegation
(item D2). No signature is fabricated. Design accepted as
specified; AP1-B/AP1-C proofs below confirm it (any proof
failure reopens this ADR — never weakens it).
**Target:** branch `vision-v2.2`. **Source:** `plans/api/
v3_implementation_plan.md` §6 (SG-1 investigation, verified
against the interfaces cited below).

## Context

v3 §7.1 requires B/C step semantics: a `Tx` business write and
its step-completion marker commit atomically in one PostgreSQL
transaction; re-entry returns recorded results and never repeats
a committed write; ambiguous commits reconcile before retry.
v3 §24.2 gates the representation on existing approved
authorities and names "a K6-composed per-step claim/result in
the canonical `kernel/pgstore` path" as a candidate ONLY if
proven. A new primitive/package/journal/parallel claim system
requires STOP + this decision.

## Interface evidence (inspected, not assumed)

1. K6 gives stable identity + fencing with zero frozen changes:
   `Key{Tenant,Namespace,Key}` + `Claim/Adopt/Renew/Fence`
   (`kernel/idempotency/idempotency.go:38–125`); `Complete`
   is write-once with immutable result bytes — as a STANDALONE
   op only.
2. NO K6/K5 operation joins a caller transaction: both `Store`
   interfaces take no `pgx.Tx`; every pgstore tx helper
   (`k6claimTx`, … — `kernel/pgstore/lifecycle.go:140–189`)
   is unexported; `DecideAtomic`
   (`kernel/pgstore/atomic.go:37`) opens its OWN tx. Hence K6
   `Complete` CANNOT be the §7.1 atomic business+marker commit
   (the v3 candidate is half-right: claim yes, result-via-
   Complete no).
3. K5 `Attempt.CloseEvidence` as a result store is rejected as
   contract abuse: evidence strings carry decisions, not result
   schemas, and `Effect` (`kernel/journal/journal.go:76`) has
   no result field.

## Decision (proposed)

**K6-claims-for-fencing + step-marker-embedded-in-the-business-Tx:**

1. Derive StepID per v3 §4.3 (`sdk/internal/ids`, AP1-0-01).
2. K6 `Claim(StepKey)` — winner executes; loser awaits past
   expiry, then `Adopt`s (decided claims are never adopted:
   `ErrAlreadyDecided` → read the marker).
3. The winner runs ONE PostgreSQL transaction: business writes
   + `step_markers` row (StepID, result bytes, result-schema
   id). Atomic by construction — no dual-write exists.
4. Re-entry reads the marker FIRST on a fresh connection:
   present → return the recorded result, never re-execute;
   absent → enter the claim path. Ambiguous commit resolves
   by this read (a single PG tx is either committed or not).
5. `step_markers` is Miniapp-owned schema (like any app table),
   created by Miniapp versioned migrations via release
   tooling. It has NO lifecycle, NO claims, NO fencing of its
   own — all three stay K6/K5. Classification: result record
   under engine-defined rules (proven by conformance), NOT a
   framework authority and NOT a second journal.

## Rejected alternatives

- K6-`Complete`-as-marker: disproven (no tx join, evidence 2).
- K5-evidence-as-result: contract abuse (evidence 3).
- Adapter-owned journal with own claim/lifecycle/fencing:
  second journal — forbidden by v3 §24.2/STOP.
- Post-commit marker write: crash duplicates the write —
  explicitly rejected by v3 §7.1.

## Consequences

- AP1-B/AP1-C multi-site journaling may proceed ONLY after
  ratification (this ADR is their entry gate).
- AP1-B1 single-effect slice is UNAFFECTED (one site, no
  marker table — `DoEffect`'s own journal is the record).
- OD-2's business-marker half reuses this design (dependency
  recorded; OD-2 proof work follows SG-1 ratification).

## Proof plan (runs after ratification, AP1-B-01)

Kill-between-every-pair + independent-restart battery (v3
§20.3): no-Tx-repeat, recorded-result return, ambiguity-first
reconciliation, Adopt/expiry recovery, MaxKeyLen fit (StepID
hex ≤ 256 incl. Batch record form), marker/migration
idempotence. Any failure reopens this ADR — never weakens it.

## Ratification checklist (delegated D2 — decided; proofs confirm)

- [x] Protocol accepted as stated (K6-claim fencing + business-
  tx marker; no amendment needed).
- [x] No-second-authority classification accepted: marker table
  is Miniapp-owned result storage under engine-defined rules
  (no lifecycle/claims/fencing of its own — all three stay
  K6/K5); K6 remains the sole claim/fencing authority.
- [x] AP1-B/AP1-C journaling proofs UNBLOCKED (this decision).
- [x] Confirmation proofs green: ap1-bmark-v1.log (kill-restart
  battery, adopt/expiry races, MaxKeyLen fit) + ap1-cfull-v1.log
  (crash-mid-batch resume). Checked 2026-12-07 (AP1-B/C landed,
  both batteries green incl. -race); any LATER failure reopens
  this ADR instead of weakening it.

Implementation notes (within the decided direction): step K6
leases use the fx 5s default (fast redrive; fencing — not lease
length — is the safety mechanism); losers hold + timed-redeliver
(same pattern as fx InProgress); Effect steps consult the
journal (not markers) — disjoint record homes per verb class,
documented in ap1-bmark-v1.log.
