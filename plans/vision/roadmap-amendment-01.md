# Roadmap Amendment 01: Mom n Pop A–D Demonstration North Star

**Status:** Approved (prompt3 execution, owner GO 2026-12-06).
**Baseline preserved:** `plans/vision/plan2.md` remains the
frozen, approved implementation baseline. This amendment
supplements its roadmap; it does not rewrite its history,
reopen its phases, or change frozen `vision2.2.md`, API v3,
T1, or K1–K8.

## North star

> Build Miniapp Studio as a domain-agnostic, secure, API v3
> development framework. Prove its completeness by
> continuing Mom n Pop as the reference Miniapp,
> progressively demonstrating real Class A, B, C, and D
> capabilities under the same universal contracts and
> guardrails.

## Deliberate direction changes (vs plan2 MVP boundary)

| Existing direction | Revised direction |
|---|---|
| Class A/B Studio MVP | A/B as the first usable milestone |
| Class C/D deferred | Actively implement their readiness gates (SG-1, OD-1/OD-2) |
| Summarizer + Slack as golden examples | Retained as generic-intent tests |
| Mom n Pop as reference input | Primary A–D integration demonstration |
| API v3 enforcement developed alongside generation | API v3 + security enforcement FIRST — templates and generated code never get ahead of the mechanisms that judge them |

## Execution sequence

1. **Finish Phase 0.** V2P0-14 (corpus v2 semantic
   approval) GRANTED 2026-12-06; V2P0-13 (owner MCP
   config + live-connection proof) remains the sole
   outstanding Phase 0 gate. Phase 0 exits when V2P0-13
   closes — no earlier.
2. **Implement API v3 + security enforcement.**
   Generic admission, derived-contract verification,
   snapshot-bound validation, T0 authorization,
   required T1/K1–K8 enforcement. (Separate
   authorization required; not started here.)
3. **Mom n Pop Classes A and B** through the real API
   v3 framework with independent Studio validation.
4. **Unlock Class C** by implementing and proving SG-1,
   then demonstrate functioning, conformant batch
   execution — a refusal test is not a substitute.
5. **Unlock Class D** by resolving and proving OD-1 and
   OD-2, then demonstrate functioning durable
   workflows — again, no refusal-test substitution.
6. **Complete the A–D demonstration** with reproducible
   evidence across contracts, security, validators,
   and lifecycle.

## Prohibitions (binding)

1. No Mom n Pop business entities, rules, or domain
   logic in Studio Core (ADR-0017).
2. One authoritative API v3 execution contract — no
   separate Class A–D implementations in Studio vs
   Mom n Pop.
3. No bypassing SG-1, OD-1, or OD-2 for demo optics.
4. No new workflow engine or effect journal for
   Class D — preserve existing authority and K1–K8.

## Notes

- The golden corpus tests generic intent
  understanding; Mom n Pop tests real-application
  governance. Both are needed; neither replaces the
  other.
- Each sequence step needs its own implementation
  authorization. This amendment authorizes direction,
  not engineering work.
