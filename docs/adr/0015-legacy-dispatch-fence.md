# ADR-0015: Legacy-Dispatch Disposition and Compatibility Fence

**Status:** Decided (v2.2 `plan2.md` V2P0-02, records plan2 D2
verbatim). **Date:** 2026-12-06.
**Target:** branch `vision-v2.2`, pre-implementation.

## Context

v2.2 forbids Studio-driven dispatch of the user's coding agent
(frozen §2.2), while v0.1.0 ships dispatch-model MCP tools
(T2-pinned) and owner-operated agent-spawn paths. Blanket
removal would destroy proven evidence; silent retention would
risk conductor-model resurrection. Verified by code inspection
during plan2 (R1): `mcp/`, `tools/`, `server/` contain no
process spawn and import neither `control/` nor `agentlaunch/`.

## Decisions (plan2 D2a–D2d, binding)

(a) Retained MCP dispatch tools are inbound-only state
recorders; safe to retain green; confer no invocation
capability.
(b) Agent-spawn paths (`studio agent-launch` via systemd
spool; Sprite-side `gateway/` supervisor + OpenCode adapter
via `generate/`/`wizard`/`app` CLI) are reachable ONLY via
explicit owner-operated entrypoints — never from MCP tools
or v2.2 lifecycle transitions.
(c) FENCE (normative): no new framework MCP tool, SOS
lifecycle path, validator, or deploy operator may import,
call, write spool jobs for, or otherwise reach the (b)
paths. Owner explicitly running legacy CLI is owner
operation, not framework dispatch.
(d) Deprecation of dispatch tools happens only in a deliberate
post-MVP window with its own owner GO — never opportunistically.

## Scope and limitations

- This ADR fences; it does not remove. Removal needs a future
  decision with T2-suite migration evidence.
- If implementation discovers ANY framework-reachable spawn
  path outside (b), that is a frozen-architecture conflict:
  STOP and escalate (plan2 E3). Never reinterpret.

## Consequences

- V2P0-12 probe enforces (c) statically (import graph) and at
  runtime (no spawn, no spool write); failure blocks Phase 0.
