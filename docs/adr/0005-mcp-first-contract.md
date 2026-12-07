# ADR-0005: MCP-First Framework Integration Contract

**Status:** Decided (v2.2 `plan2.md` V2P0-02). **Date:** 2026-12-06.
**Target:** branch `vision-v2.2`, pre-implementation.

## Context

All agent↔Studio integration in v2.2 flows through MCP tools
(`vision2.2.md` §2.3, §8). The repo owns a proven stdio MCP
server with key auth (`mcp/server.go`, `mcp/auth.go`) and T2
evidence, currently serving the dispatch-model surface.

## Decisions

1. **One frozen v2.2 framework contract** (`framework.get`,
   `skill.list/get`, `project.state`, `intent/plan.submit`,
   `approval.request/status`, `code.register`, `validate.run/
   details`, `pr.prepare`, `deploy.request`, `handoff.get`,
   `audit.events`, `budget.status`) with versioned schemas,
   typed error codes, and the read/write matrix (plan2 §7).
2. **Transport stdio, auth unchanged** (disjoint owner/worker key
   classes). No new auth mechanism in MVP.
3. **Versioning:** contract version in every `framework.get`;
   breaking changes bump major, keep exactly one deprecated
   major during migration.
4. **Coexistence:** new tools land beside dispatch tools; the
   existing T2 suite stays green throughout; no flag day (D2).

## Consequences

- Phase 0 freezes the contract + conformance harness; every
  later phase integrates against it.
- Unknown skill/contract/permission/evidence states deny (§10.2
  rule 6); agent-supplied approval fields rejected at schema.
