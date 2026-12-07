# ADR-0006: CLI Boundary — Thin Ops Surface, No Lifecycle Duplicate

**Status:** Decided (v2.2 `plan2.md` V2P0-02). **Date:** 2026-12-06.
**Target:** branch `vision-v2.2`, pre-implementation.

## Context

v2.2 §16 demotes the CLI to setup/status/doctor/db while the repo
owns an extensive ops CLI (`serve`, `migrate`, `provision`,
`gateway`, `dev`, `app`, `agent-launch`, `config`, `mcp`) plus
Taskfile workflows. Both must coexist without forking workflows.

## Decisions

1. **New thin CLI** (`studio setup|status|doctor|mcp|db`) wraps
   existing task logic (`dev:bootstrap/doctor/serve-init`,
   health checks); it adds a surface, never a parallel workflow.
2. **CLI owns:** initial setup, system status, diagnostics,
   recovery, admin. CLI never duplicates MCP framework flows
   (submit/approve/register/validate/deploy stay MCP-only).
3. **Zero-CLI acceptance:** routine/repeatable terminal commands
   target zero; one-time owner setup actions (MCP config edit,
   credential grants) are enumerated and counted, never
   eliminated (plan2 §14 reconciliation).

## Consequences

- Phase 0 ships the CLI; Phase 4 asserts the acceptance tally.
- Legacy `app`/dispatch CLI paths stay owner-operated (ADR-0015);
  no new lifecycle features land in CLI-only form.
