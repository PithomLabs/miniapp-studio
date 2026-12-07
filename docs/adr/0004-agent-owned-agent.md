# ADR-0004: Agent-Owned Agent — Studio Never Invokes User Agents

**Status:** Decided (v2.2 `plan2.md` V2P0-02). **Date:** 2026-12-06.
**Target:** branch `vision-v2.2`, pre-implementation.

## Context

`vision2.2.md` §2.2 freezes the agent-driven model: the user owns
and operates their coding agent (OpenCode primary per plan2 D1);
Studio supplies the MCP framework and authority. Legacy code
contains agent-spawn paths (`studio agent-launch` → opencode via
systemd spool; Sprite-side `gateway/` supervisor + OpenCode
adapter) reachable only through explicit owner-operated
entrypoints — verified: `mcp/`, `tools/`, `server/` neither
spawn processes nor import `control/`/`agentlaunch/`.

## Decisions

1. **Framework paths never invoke agents.** No MCP tool, SOS
   lifecycle transition, validator, or deploy operator may
   start, schedule, select, supervise, or resume any coding
   agent process. Tested by the V2P0-12 probe (import-graph +
   runtime), a hard Phase 0 gate.
2. **Owner-operated entrypoints are outside the invariant.**
   An owner explicitly running a legacy CLI command or
   installing a systemd unit is owner operation (same category
   as running any command), not framework dispatch.
3. **Builder execution is not agent invocation.** Deterministic
   validation workloads may run in sandboxes/Sprites; open-ended
   agent sessions are never Studio-driven in the v2.2 workflow.
4. **MCP dispatch tools stay green but confer nothing.** The
   retained `agent.*` tools are inbound-only state recorders;
   removal happens only in a deliberate post-MVP window (D2).

## Consequences

- V2P0-12 probe + Phase 0 exit gate enforce (1); any new
  framework-reachable spawn path is a frozen-architecture
  conflict (stop + escalate, plan2 E3).
- Full compatibility boundary recorded in ADR-0015.
