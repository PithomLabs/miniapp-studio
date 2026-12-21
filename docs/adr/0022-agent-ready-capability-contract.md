# ADR-0022: Agent-Ready Capability Contract (Descriptive)

**Status:** Approved by the Owner for implementation on 2026-12-20 as
part of the Agent-Ready and Durable Miniapps plan. Implementation
evidence is recorded in `plans/agent-ready-durable-miniapps/todo.md`;
this ADR claims no test result.

**Date:** 2026-12-20.

**Target:** `planning/agent-ready-durable-miniapps` (base
`87aa301`).

## Context

Agents (coding agents, MCP clients, Neuro SAN peers, front ends) need a
machine-readable description of what a Miniapp can do, what each
operation costs in risk, and how to invoke it safely. Today the
information exists in several authoritative places: the MCP framework
tool registry, the API v3 authoring SDK and its AST-derived contract,
provider capability declarations, the skills catalog and the validator
catalogue. There is no single generated description, and capability
declaration values (kind, idempotency, limits) were previously visible
only at runtime bind time. A second, hand-maintained registry would
drift from API v3 and could be mistaken for an authorization source.

## Decision

1. Generate ONE agent-facing capability contract from the existing
   declarations. The schema and builders live in `admit/`
   (`admit/agentcontract.go`); composition and emission live in the
   existing `cmd/studio contract` verb. No stored copy is consulted for
   authorization.
2. Extend the existing AST extraction to capture capability declaration
   literals, and expose a read-only runtime accessor
   (`runtime/execb.Host.DeclaredCapabilities`) so static and runtime
   views can be checked against each other. The accessor is descriptive
   and must not appear on any decide path (source-gated test).
3. The contract carries identity, version, API version, class, effect,
   approval, authorization scope, idempotency, revision, readback,
   budget, projection and source for each capability, plus skills and
   validator identities.
4. Compatibility is explicit: additions are additive; removals,
   identity changes, effect changes, and relaxation of approval /
   idempotency / revision / readback are breaking.
5. The contract digest is recorded in the toolkit file manifest, so the
   existing tamper-detecting verify path covers it.

## Consequences

- Agents get one description without a second authority.
- A mutating capability with no declared `Limits` now fails admission
  (`v3/declared-budget`).
- The `api/` module remains free to build a typed developer face later;
  this ADR does not depend on it.
- Any future field that is consulted for authorization would violate
  this ADR and must be rejected in review.
