# RPA Platform Consolidated Review Disposition

Companion to `plans/rpa-platform-implementation-plan.md` (§2).
Source reviews: `roadmap7_deepseek.md` (independent critique + plan
review), `roadmap7_z.md` ≡ `roadmap7_claude.md` (identical content —
counted once), `roadmap7_consolidated.md` (owner consolidation with
qualifications). One row per distinct finding; duplicates merged, not
multiplied. "Plan §X" refers to the implementation plan.

## DeepSeek roadmap critique (Part 1)

| ID | Finding | Disposition | Rationale / plan home |
|---|---|---|---|
| S1 | Primitive/capability confusion in minimum-RPA list | ACCEPTED | Anti-bloat boundary is load-bearing; Plan §5, §9 |
| S2 | W1 must pull primitives, not wait for them | ACCEPTED | Sequencing doctrine S0–S6; Plan §3, §19 |
| S3 | Skills absent from roadmap | ACCEPTED | Authoring track WS-SKILLS; Plan §17-equivalent packages |
| S4 | Webhooks absent/under-specified | ACCEPTED | First-class ingress track; Plan §8 |
| S5 | Roadmap A critical path unstated (B1/B2 only) | ACCEPTED | Plan §13 A-mapping; B3–B5 parallel |
| S6 | No falsifiable agnosticism test | ACCEPTED | W2 zero-change test; Plan §12 |
| S7 | Increment 3 necessity for W1 unstated | ACCEPTED with note | W1 needs one provisioned tenant, not invitation UX; invitations stay F0 foundation; Plan §10 |

## DeepSeek plan review (Part 2, Artifact B)

| ID | Finding | Disposition | Rationale / plan home |
|---|---|---|---|
| B1 | Mixed-class Automation composition underspecified | ACCEPTED, resolved from first principles | Orchestration boundary classified by its own failure/recovery promise (§4.2 of plan); max-class rule explicitly rejected per prompt38 |
| B2 | Agent-step authority boundary missing | ACCEPTED | Constrained agent-step contract; Plan §6 |
| B3 | Webhook idempotency identity underspecified | ACCEPTED, resolved from first principles | Provider-guaranteed ID primary; connector-declared provider-specific fallback only — no universal fallback; Plan §8 |
| S1 | Skill versioning mechanism missing | ACCEPTED | Version/provenance in R0 freeze; Markdown-first; Plan §17-equivalent |
| S2 | Registration vs tenant-readiness conflation | ACCEPTED | Typed availability states; Plan §8-equivalent |
| S3 | Control-flow composition rules missing | ACCEPTED | Composition + fail-closed error semantics in R0 freeze |
| m1 | Capability deprecation unstated | ACCEPTED | Deprecation policy in versioning packages; future tooling TODO |
| m2 | Automation testing boundary unstated | ACCEPTED | MVP/future boundary: pre-activation validation MVP; synthetic-test fixtures TODO |
| m3 | Post-ack dispatch retry unstated | ACCEPTED | Durable dispatch + recovery in ingress packages |
| m4 | Agent-authored provenance missing | ACCEPTED | Provenance record in authoring packages |

## Z/Claude architecture review (single review, R1–R12)

| ID | Finding | Disposition | Rationale / plan home |
|---|---|---|---|
| R1 | Contradictory orderings (primitives-first vs W1-first) | ACCEPTED (duplicates S2) | Single S0–S6 sequence; thin R0 freeze; Plan §3 |
| R2 | Unbounded control flow risks second engine | ACCEPTED | Bounded subset + composition rules frozen; ADR gate beyond; Plan §4.2/§5 |
| R3 | Durable waits unnamed though W1 needs them | ACCEPTED | Durable-wait contract + ADR-001 gate before first long-lived wait; Plan §4.2/§10 |
| R4 | No Automation↔capability version binding | ACCEPTED | Pin + lock + run-lifetime binding + drift tests; Plan §8-equivalent |
| R5 | Agent interaction layer has no contract | ACCEPTED (duplicates B2) | Same disposition as B2 |
| R6 | Webhooks declared but unscheduled/under-contracted | ACCEPTED (duplicates S4) | Scheduled ingress track with full contract; Plan §8 |
| R7 | W1 minimum tenancy undefined vs R1 hierarchy | ACCEPTED | Real RLS + one org/tenant minimum; hierarchy later; Plan §10 |
| R8 | Evidence increment misclassifiable as business Miniapp | ACCEPTED | Evidence/receipts declared framework scope; reuse audit first; Plan §9 |
| R9 | Vocabulary drift (three abstraction sets) | ACCEPTED | One glossary (§3 of plan); P1–P14 marked superseded |
| R10 | W1 approval needs surface Roadmap B lacks | ACCEPTED | W1 uses existing B0 handlers; R4 inbox later; Plan §9/§13 |
| R11 | No declared-unavailable handling | ACCEPTED (duplicates S2) | Same disposition as S2 |
| R12 | Quota enforcement without usage-event contract | ACCEPTED | Future usage-event requirements recorded; billing stays deferred; TODO register |

## Owner consolidation (`roadmap7_consolidated.md`) deltas

Adopted as governing qualifications: W1-driven thin slices; bounded
control flow + durable waits; no canonical business ontology;
deterministic activation-approval rendering; taint/provenance;
webhook + generic polling triggers; version locks; effect/sandbox
rules; causality/stops; tenancy/evidence semantics; stable A/B
contracts. Rejections honored: no universal delivery-ID fallback,
no mandatory four-eyes, no full kill-switch hierarchy for MVP,
no premature metering build. These are folded into the
dispositions above, not tracked separately.

## Rejected / amended (nothing silently dropped)

- Generic webhook-ID fallback (DeepSeek B3's suggested fix):
  AMENDED to provider-specific declared strategies per owner
  consolidation.
- "Automation class = max capability class" (DeepSeek §8):
  REJECTED per prompt38; replaced by orchestration-boundary
  classification (plan §4.2).
- Skills content in Evidence DB as default (DeepSeek S1's fix):
  AMENDED to Markdown-first with version references; DB catalog
  is a later TODO.
- Full R1/R2/R3/R4 before W1: REJECTED; thin-freeze + W1-pull
  sequencing adopted.

## Addendum note (Prompt 38 addendum, 2026-11-28)

No prior disposition changed. The dual-surface deployment
decision (Machine control plane + Sprite MCP workspaces) is
additive: it introduces WP-R0.10/R14/R15, T-BRIDGE/
T-BOOTSTRAP/T-REMOTEMCP/T-SPRITENET, 16 deployment
acceptance scenarios, and four new superseded ideas (second
backend per Sprite, Sprite-held privileged credentials,
universal plugin assumption, unverified private
Sprite↔Machine path). No new finding required beyond these
tracked items.

## Addendum note 2 — CLI-first + security-first (2026-11-28)

No prior disposition changed. Additive: CLI frozen as the
canonical agent operational interface (MCP complementary),
four-adapter transport invariant, security-first
cross-cutting invariant, WP-R0.11/R16, T-CLIFULL, CLI/API/
MCP parity and per-boundary security scenarios. Prior
MCP-bridge dispositions stand unchanged.
