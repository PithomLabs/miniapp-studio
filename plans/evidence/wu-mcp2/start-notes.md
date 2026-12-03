# WU-MCP2 start notes (Outcome A, gate M3)

Worktree: /home/chaschel/Documents/go/miniapp-studio/.muse/worktrees/subagent-v2-01a22fe5-a765-73c2-b392-638253d9e599-01a23b44-d50e-7741-b233-03ec27c37949 (ISOLATED, HEAD 0a2edcaa main)
Baseline: prior result 1 (BASELINE COMPLETE) read; untracked baseline.md NOT visible here (expected).
Entry gate: task mcp:test re-run (see evidence log).

## Step 1 resolution — canonical authorization path + K2/K3 (from source)

- Control-plane tool authz = framework `auth.Policy.Authorize` (credential→binding→tenant+trust
  at Invoke; `server/invoke.go` RunTool resolves the tenant's operator credential server-side)
  + handler `tenantOf`/tenant-scoped queries + RLS + state machines. Verified: no tool calls
  grants.Evaluate; only production-adjacent reference is a comment in tools/question.go.
- `grants.Store.Evaluate` (`grants/grant.go:470`) IS the canonical K2 capability-grant decision
  (existential authorizing-first order, DB-time expiry, subject re-gate, deny-on-error) with
  lifecycle Request→Activate(ceremony)→Evaluate→Revoke→Settle. Acceptance state: complete + tested
  but ZERO production callers (K3 production binding still gated — `Request` comment: "A future
  production adapter must supply authenticated identity (binding K3 gate)").
- Consequence: MCP2 authorization = §4.7 key-class matrix (MCP layer, server-derived identity) +
  framework policy auth + tenant scoping + orch lease fencing. Wiring grants.Evaluate into Studio
  control-plane ops would INVENT the still-gated K3 binding — out of scope. Fail-closed everywhere:
  unknown class denied, caller-supplied tenant/agent/build-ownership never trusted.

## Step 2 resolution — owner-control tools

All four canonical owner ops EXIST: conversation.create, message.send, build.create, build.cancel
(`tools/tools.go` consts + `tools/register.go` defs + handlers). owner-control key allowed for
exactly these four. tenant-read: reads only. agent-worker: agent.* + assignment-scoped reads.
Fail-closed deviations recorded: agent-worker DENIED conversation_list + activity_list (tenant-wide
enumeration, unscopable to an assignment — matrix-consistent: "no tenant-wide enumeration").

## Declared canonical service additions (outside mcp/**)

tools/ is NOT in the forbidden list; these are the declared additions (no server/**, no store/**,
no SQL in mcp/, no migration):
- NEW tools/agent.go: 6 canonical Class A tools (agent.claim_next/heartbeat/report_progress/
  submit_result/ack_cancel/assignment_status) over existing studio.builds + studio.orch_leases
  (epoch fencing) + studio.events/stream (evidence). No new tables, no new queue.
- tools/tools.go: 6 ToolAgent* constants (additive).
- tools/register.go: 6 toolDefs + 6 NewImplementation entries (additive; no digest pins exist).
- tools/ingest.go: NOT touched (plan revised during implementation). submit_result reuses the
  EXISTING authenticated intake by delegating to d.buildIngestEvent with a synthetic ToolCall
  in the same tx after lease/generation/digest verification — zero ingest diff, exact reuse.
- scripts/mcp_test.go (shared file, one-line additive hunk): TestMcpExecutable += the three
  new t3-agent-*.sh scripts. Baseline ownership notes shared files as MCP2-only this phase.
- tools/tools_test.go: allTools += 6 (required by TestAllHandlersRequireTenant parity check).
- NEW tools/agent_test.go: T1 pure tests (no DB) + T2 DB tests via testdb.RunDSN (honest skip here).
- skills/catalog/studio-agent-worker/{skill.json,SKILL.md}: worker-loop contract (read-only addition).

No hunks needed in cmd/studio/main.go, cmd/studio/dev.go, Taskfile.yml, go.mod.
cmd/studio/mcp.go: comment-only touch. server/**: untouched (RunTool suffices). store/**: untouched.

## Key design decisions (frozen-design-conformant)

1. Claim = SELECT one assigned/unprovisioned/unclaimed build FOR UPDATE SKIP LOCKED +
   agent_kind='local-mcp' + orch.Acquire(agent-assignment) + assigned→running, one tx (atomic
   single-winner). Gateway-owned (sprite/gateway_url set) unclaimable by filter; provision race
   resolved by status (provision requires assigned). Sender holds queued assign w/o URL w/o burn
   (server/sender.go) — harmless; terminal submit settles it.
2. Redelivery = framework idempotency (verified in miniapp runtime service.go/store.go): same
   (tenant,tool,key)+same input replays WITHOUT re-execution (post-expiry exact replay OK);
   same key + different input = terminal KeyConflict (audited key-reuse). Handler checks
   (build,generation,digest) apply to FIRST execution only. agent_id is server-injected into
   Invoke input; client-visible MCP schemas EXCLUDE agent_id (unknown-field rejected) + drift test.
3. submit_result delegates to the extracted ingest tx path (scrub→event→applyEvent→artifacts):
   evidence append + canonical transition inside canonical code, never MCP-side.
4. Heartbeat renew = orch.Acquire same-owner (epoch kept; post-expiry renew bumps epoch → caller
   adopts new generation; stale-gen submits rejected). Cancel signal = build terminal/cancelled read.
5. Denials auditable: MCP denial JSON lines to a configurable writer (default stderr, never the
   protocol stream); no secret/input excerpts. Framework audits key-reuse/forbidden server-side.
