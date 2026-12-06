# ADR-0013: Verify Authority Home — `admit/` (D7 Verdict)

**Status:** Decided (v2.2 `plan2.md` V2P0-02). **Date:** 2026-12-06.
**Target:** branch `vision-v2.2`, pre-implementation.

## Context

v2.2 needs a single `Verify(snapshot, class, contract) → verdict
+ evidence` acceptance authority bound to snapshot digests and
validator versions. `t1/evalkit` (the name-similar package)
holds test helpers (clocks, failers, adversarial strings) and
is frozen with the T1 catalogue — it cannot host the authority.

## Decisions

1. **Home: `admit/`** (existing admission authority with proven
   Go-workspace mechanism). Rejected alternative (new
   `validate/` package): more topology for no functional gain;
   revisit only if `admit/` scope genuinely overflows.
2. **Single entry, snapshot-bound:** no verdict without a
   registered immutable snapshot digest; validator versions
   pinned in every run record.
3. **WARN/FAIL disposition:** FAIL blocks, always; WARN never
   blocks alone but must appear in evidence with emitter +
   version; gate green iff zero FAILs.
4. **Mutation negatives:** every gate ships deliberately broken
   fixtures rejected by the CORRECT gate (misattribution fails).

## Consequences

- `t1/evalkit` untouched (T1 freeze holds); `admit/` scope
  grows by the v3 §3.3 checklist in Phase 2 (V2P2-01/03).
