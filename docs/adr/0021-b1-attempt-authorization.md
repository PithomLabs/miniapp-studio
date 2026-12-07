# ADR-0021: B1 Effect-Attempt Authorization Linearization

**Status:** DECIDED 2026-12-07 under prompt2 owner delegation
(item D6). No signature is fabricated — this records the
delegated decision with its proof pointers; the owner may still
amend (amendment reopens AP1-B1 §16.3 rows).

## Context

v3 §16.3 requires authorization AND creation of the effect-attempt
claim to have a DEFINED transaction/linearization point, with
revocation preventing NEW attempts while already-authorized
in-flight attempts may complete once. The ap1-b1gate-v1.log
investigation established no approved-authority mapping exists
today: `DoEffect` checks-then-claims in separate steps, K6 `Claim`
takes no tx (frozen), and a Miniapp-side claim table would be a
parallel claim authority.

## Decision (proposed): durable attempt-authorization record as the
linearization point (no frozen change)

**Protocol** (fx driver, `runtime/fx/`):

1. BEFORE every provider call, the fx `AttemptFunc` wrapper runs
   an authorization transaction on its own connection: BEGIN →
   `CheckTx` (grant rows `SELECT … FOR UPDATE`; deny unless a
   live grant row exists) → INSERT write-once
   `effect_attempt_authz(key triple, attempt_seq, principal,
   policy_version)` (`ON CONFLICT DO NOTHING` + re-read for
   idempotent convergence) → COMMIT. Denial returns
   `(FAILED, "denied: <reason>; provider_calls=0", nil)` —
   journal FAILED with denied evidence, ZERO provider calls.
   The row key INCLUDES principal (UNIQUE over the full
   5-tuple): an adopted worker authorizes under its OWN
   principal and can never ride another principal's recorded
   authorization (added during test review).
2. The linearization point is THIS tx's commit order against
   revocation txs (revocation = row UPDATE on the same grant
   rows, taking row locks by construction). Authorized-first ⇒
   the call may complete once; revoked-first ⇒ no call, ever.
   `DoEffect`'s own entry check + decide-time re-check remain
   as conservative conjunctions (either may additionally deny
   ⇒ held; neither can authorize beyond the authz-tx).
3. Denied-FAILED is HELD by the driver (never blind-retried;
   never auto-`DoRetry`). Restore path: re-invocation converges
   by `UNIQUE(key, attempt)` → `DoEffect` → journal shows
   denied-FAILED → driver calls `DoRetry` with noEffectEvidence
   citing the zero-call journal record → new attempt → fresh
   authz-tx (passes post-restore) → call proceeds. All steps
   use frozen `DoEffect`/`DoRetry`/journal primitives.
4. Attempt numbering: `len(journal.Attempts)+1` at authorize
   time. Adopt paths may misalign numbering vs the journal
   attempt actually executed (documented: authz_seq ≠ journal#
   on adopt); safety is unaffected (UNIQUE convergence +
   K6 fencing serialize execution; rows are evidence, ordered
   by commit).

**Why this is NOT a parallel claim authority** (hard invariant,
reviewed + source-gated): the row carries NO lease, NO adopt,
NO fence, NO result, and is NEVER consulted for execution
gating — K6/journal gate everything. It answers "was this
attempt authorized, by whom, under what policy version" —
durable authorization EVIDENCE (K3 answers transiently, K4
best-effort; neither is transactional). A test asserts the
table is never SELECTed on any decide path (write + audit +
test reads only).

**K7 driver loop** (same unit): `retry.Runner` with engine
policy (MaxAttempts 4, base 1s, cap 30s — provisional, decided
here, flagged for owner visibility); adapter maps errors via
`Classify`; retryability rides an `fx.RetryableError` wrapper
(no v3 interface change); Ambiguous stops the loop into the
reconcile-or-hold path (`DoReconcile` via `Capability.Reconcile`
evidence; unresolvable ⇒ held with reason).

## Rejected alternatives (investigated, file:line grounded)

- Narrowed-claim (decide-time recheck only): decide FOLLOWS the
  provider call — cannot prevent post-revocation calls; redefining
  authorization to excuse it weakens §16.3 (forbidden).
- Advisory-lock serialization: owner pre-rejected (prompt2 §4);
  independently insufficient (revocation path takes no lock).
- Hold-tx-across-call: operationally unacceptable (pool
  exhaustion, wedged revocations) + still needs the durable
  record for crash cases.
- Frozen change (K6 ClaimAuth / kernel grant tables): sufficient
  but crosses frozen K1–K8 → escalation path only (T1/kernel
  process), not AP1.

## Revocation-path requirement (HARD, tested)

Revocation MUST UPDATE the same grant rows (row locks do the
serializing). Lease/time-based expiry does NOT linearize (async)
— supported only as defense-in-depth (short TTL narrows, never
closes). TTL-only revocation stays explicitly UNPROVEN.

## Consequences

- AP1-B1 §16.3/§20.12 pre-attempt rows UNBLOCK on this decision
  + green proofs (deterministic dual-tx interleavings, denied→
  held, restore→resume-same-EffectID, no-call-on-deny).
- Reference grant store ships in `runtime/fx/grantstore.go`
  (Miniapp userland pattern — Minipps MAY substitute any
  TxPolicy with row-locked grants + same revocation semantics;
  substitution re-proves §20.12).
- If proofs fail, this ADR is REJECTED (not weakened) and the
  structural blocker stands with options 1–3 from ap1-b1gate.

## Ratification checklist (delegated D6 — decided on proof)

- [x] Design accepted as stated (no frozen touch verified —
  kernel/t1 untouched; change inventory diffed clean).
- [x] Proof legs green: 6 authz linearization tests (incl. 2
  live-race interleavings) + 20 fx driver tests + 5 execb
  tests (see ap1-b1-v1.log §B1-GATE-PROOF).
- [x] No-parallel-authority invariant holds
  (TestNoAuthzReadsOnDecidePaths source gate green).
- [x] §16.3 pre-attempt rows PASS with pointers (ap1-b1-v1.log);
  TTL/lease revocation stays explicitly UNPROVEN (residual).

Design evolutions during implementation (all within the decided
direction, recorded here): (1) authz row key includes principal
(adopted workers authorize independently); (2) K7 loop moved
INSIDE the journal attempt (K6 leases pace redrives — back-to-
back DoEffect calls hit InProgress by kernel design, proven by
test); (3) reconcile-safe resolves+reopens then holds for
redelivery (lease-paced); (4) restore path reuses DoRetry with
fresh policy checks; (5) engine numerics fixed provisionally
(K7 4×1s×2/30s, fx lease 5s, worker snooze 30s — flagged).

## Amendment (P7-REM-M-01/F-02, 2026-12-07 — appended, original
above preserved verbatim)

The "never SELECTed on any decide path" sentence is refined
(not weakened): the table is read in exactly TWO enumerated
places, both inside `runtime/fx/authorize.go`, neither of
which claims, adopts, fences, or records results (K6/journal
remain the sole gating authorities for ownership/lifecycle):
(1) the convergence re-read (same tx, same principal —
incapable of denying); (2) the F-02 possibly-sent replay
gate (`PriorAttemptAuth` — existence check only: a row means
a previous try reached pre-send, so the provider may have
been called; the gate HOLDS on re-entry, never claims).
The structural gate (`TestNoAuthzReadsOnDecidePaths`) now
walks the whole repo (M-01 widening): any reference outside
`fx/authorize.go` (+ DDL + tests) fails closed. A future read
for lease/adopt/fence/result purposes would still violate
this ADR and require a new amendment + review.
