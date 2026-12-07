# ADR-0011: Exact-Artifact Release Chain

**Status:** Decided (v2.2 `plan2.md` V2P0-02). **Date:** 2026-12-06.
**Target:** branch `vision-v2.2`, pre-implementation.

## Context

v2.2 §6.7/§10.5 require that what is validated is exactly what
ships: snapshot → PR head → merge SHA → deployed artifact, with
evidence bound at every link.

## Decisions

1. **One digest chain:** immutable source snapshot digest →
   PR branch per snapshot digest → verified merge SHA →
   deployment pinned to that SHA. Any mutation re-runs the
   chain from registration; old evidence never re-points.
2. **Merge checks verify:** expected repo + PR, merge
   actor/policy, exact merge SHA, evidence currentness, and
   approval-envelope digest — all must pass before deploy.
3. **Deploy gates:** human merge verified, exact SHA, current
   evidence, current approval + budget, capability allowlist.
   Deploy IDs are per (merge SHA, env) — redelivery returns
   the existing deployment, never duplicates.
4. **Handoff packet** (URL, repo+rev, env, ownership, ops,
   cost, evidence refs) closes the chain; the Miniapp runs
   independently afterwards (proven by stopping Studio).

## Consequences

- Human GitHub merge stays mandatory; Studio never merges or
  self-approves; branch protection stays on.
