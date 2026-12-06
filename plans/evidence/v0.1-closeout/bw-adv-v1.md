# BW-ADV: adversarial review of the BUG-C adopt path (v1)

Scope: `kernel/minirun/effect.go` (`doEffectOwned` extraction,
`adoptPendingOrInProgress`, Attempts:0 gate) + 14 new tests (7
memory, 7 PG). Method: line-level reads of the diff,
`effect.go`/`lifecycle.go` dispatch, `pgstore/atomic.go` bundle,
`pgstore.go` Claim/Adopt/Renew, memory idempotency/journal,
`Fence.Check`, renewal loop, instrumented client. Mandate condition
3's six properties are the verdict spine.

## Verdict: ACCEPT (no corrections required)

## The six properties (each: argument + pinning test)

1. Expired owner replaced: Adopt on expired+undecided K6 wins on
   both backends (atomic conditional: PG single-statement, memory
   mutex); winner proceeds through the shared Open→Begin→attempt→
   decide body; journal lands Confirmed. Pinned:
   TestPendingAdoptExpired, TestNoRowAdoptExpired (+ PG mirrors),
   RED pre-fix / GREEN post-fix.
2. Live owner undisplaced: Adopt on a live lease returns
   ErrLeaseHeld → InProgress; no writes (Adopt is conditional;
   the branch returns before Open). Pinned: live-lease negatives
   both backends (green pre- AND post-fix — behavior preserved).
3. Single adopter wins: K6 Adopt serializes (PG row predicate,
   memory mutex) — exactly one gen bump; losers see the winner's
   live lease → InProgress, or replay nil post-decide. Pinned:
   concurrent-adopters counts both backends (attempts==1 AND
   gen==2 AND errs ⊆ {nil, InProgress} AND Confirmed).
4. Stale cannot invoke the provider post-fence: three layers.
   (a) The zombie's renewal is dead by construction (else the K6
   would be live and Adopt refuses) → its leaseCtx is canceled →
   the instrumented transport refuses the send (dead ctx; pinned
   by VF-B fence-before-start calls==0). (b) fence.Check rejects
   gen mismatch post-adopt. (c) DecideAtomic re-verifies gen
   in-tx. Pinned: zombie-fence tests both backends (gen-1 Check
   rejected after gen-2 adopt).
5. No duplicate attempt: exactly-once execution pinned by the
   attempt counter (==1) in the concurrent tests both backends;
   safety rests on Attempts:0 (Begin strictly precedes the call,
   so zero attempts ⟹ the fn never executed) plus K6 mutual
   exclusion (only the adopter holds a live claim at Begin).
6. Authz rechecked: the adopted path threads the caller's explicit
   policy into `recordDecision` (same parameter shape as
   AdoptAndDecide); mid-run revocation denies with zero writes
   (journal non-terminal, K6 undecided). Pinned: flip tests both
   backends (deterministic Begin-hook flip, no timing).

## Adversarial probes (all cleared)

- Extraction identity: `doEffectOwned` is byte-identical logic to
  the old inline winner body; DoEffect passes `s.Authz` (same
  values at all three use sites). Only behavioral delta in the
  tree is the two adopt branches. Full memory + PG + local gates
  green unchanged suites prove no drift.
- Attempts-gate races: the gate classifies; predicates protect.
  Lookup(PENDING/0) → Adopt-wins → Open-rechecks: any interleaved
  Begin flips state first (atomic both backends), routing the
  adopter into the ATTEMPTING recovery branch dynamically. A live
  winner's K6 defeats Adopt outright. Zombie-Begin-then-adopter:
  zombie dies at fence.Check (gen) or transport (dead ctx).
- ErrNoClaim recursion terminates: no kernel path deletes K6 rows
  (grep-verified); without external writers the re-Claim holds on
  first try (≤2 levels). Same shape as AdoptAndDecide's existing
  branch (precedent, not novel).
- Zombie double provider-call: IMPOSSIBLE within the enforced
  path (dead ctx kills instrumented sends — the exact property
  VF-B pins with calls==0); journal-single regardless (loser's
  decide dies at the in-tx gen check). The residual (same-key
  double-presentation when a zombie POST is mid-flight during
  adopt) is byte-identical to the pre-existing ATTEMPTING-adopt
  exposure — key-honoring providers dedupe; keyless falls under
  the already-scoped provider-capability/UNKNOWN regime. NOT new
  with this change; no new acceptance owed.
- PENDING+Attempts>0 fail-closed: verified unreachable via API
  (PG Begin is one tx: lock + version-guarded flip + append;
  memory under one mutex; single caller holding K6). The gate
  returns InProgress (current behavior for that shape — zero
  regression surface) and writes nothing (gen stays 1, row
  untouched — pinned by the SQL-constructed PG test).
- PG Begin's unchecked RowsAffected (conditional UPDATE without
  row-count assert): noted latent sloppiness; unreachable (single
  K6-holder caller) — out of scope, not introduced here.
- Interface stability: zero exported-signature changes; no K1–K8,
  Atomic, Journal, or Idempotency contract touched. Production
  diff: one file, +59/−5.

## Residuals (out of scope, documented)

- S1: Same-key double-presentation residual shared with
  ATTEMPTING-adopt (above) — pre-existing K6 semantics, not owed
  by this change.
- S2: Renewal-RPC-vs-ttl/3 assumption (VF-ADV R1) unchanged.

## Evidence pointers

- RED→GREEN: all adopt-path tests RED on HEAD effect.go
  (/tmp/kprefix runs), GREEN post-fix (memory 7/7 ×3 race; PG
  7/7 race); live-lease + nonzero controls green both sides.
- Gates: `task kernel:test` race green; full pgstore Docker race
  green (151s); `dev:test` exit 0 (19 pkgs, 980 pass-actions, 0
  fail); `dev:check` green.
