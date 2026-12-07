# Phase 2 boundary report (v1) — 2026-12-06

## Status: AGENT-COMPLETE, owner-gated

All agent-owned Phase 2 items (V2P2-01–V2P2-07) are
complete with evidence. V2P2-08 (owner skill-review
activation) is owner-pending, as are the carried
V2P0-13 (owner MCP config) and V2P1-10 (Phase 1
skill activation). Per the binding execution rule,
agent-owned P3 work may proceed; live agent loops
stay gated on the owner actions.

## Exit criteria (v2.2 §15 Phase 2, verbatim)

1. Class A golden builds + passes admission,
   contract, applicable conformance, isolation and
   acceptance on real PG — PROVEN (p2-golden-v1.log:
   golden 4/4 incl. real sandbox go-build/go-test,
   app-role RLS isolation, determinism; full local
   gate 1031/0, proof localgate-20261206T085050Z).
2. Mutated implementations rejected by the correct
   gate — PROVEN (p2-admit-v1.log: 14/14 fixtures
   fire the target rule; continuity v2 version-reuse
   genuinely fails, v3 bump passes; stored-contract
   vacuity guard blocks empty-contract passes).
3. Evidence durable, bound to snapshot + validator
   versions — PROVEN (content-addressed immutable
   snapshots; runs/checks rows keyed to snapshot
   digest; check rows carry validator versions;
   old-evidence-reuse refused by digest match).
4. Re-register changed source → new digest; old
   evidence unusable — PROVEN (mutation→new digest
   + old bytes preserved; identical→same digest;
   Matches() drift refusal).

## FUI-2 (generate→validate→iterate Class A)

Agent-side TECH-PROVEN: template + SDK + validators
+ golden loop are green with digest-bound evidence.
Live agent execution awaits owner activation
(V2P2-08) and owner MCP config (V2P0-13). NOT
claimed as live-proven.

## Notable finding closed in P2

The V2P2-06 SDK tightening (qualifier-agnostic →
real-SDK-path-only) silently vacated the validate
fixtures, which imported `fixture.local/miniapp`:
every check passed on empty derived contracts.
Repaired in V2P2-07 with real-path fixtures,
class-parameterized worlds, corrected check-count
pins, and a stored-contract vacuity guard. Lesson
recorded: admission-tightening work units must
re-run ALL downstream consumer suites, not just
their own package.

## Deferred to owner (visible, not waived)

- V2P2-08: review/activate six Phase 2 skills.
- V2P1-10: review/activate six Phase 1 skills.
- V2P0-13: owner MCP configuration + live proof.
- V2P3-07: Sprite credentials (P3 deploy leg).
