# ADR-0002: MCP Interface — Interoperability Without Authority Duplication

**Status:** Decided (WU-MCP0, `plans/prompt68.2_plan.md` §13). Defines the
boundary for WU-MCP1/WU-MCP2 implementation; authorizes no code by itself.

**Date:** 2026-12-03. **Target commit:** `b06bf98` (`main`).

## Context

Miniapp Studio needs local coding agents to interoperate with it
(context reads, task claims, progress/result submission) without
becoming dependent on one agent vendor and without creating a second
authority system. `plans/roadmap_mcp.md` and parent plan §§4–5, 13
fix the shape; this ADR records the binding boundary decisions.

## Decisions

1. **MCP is an adapter, not an authority.** Every MCP tool/resource
   handler delegates to a canonical Studio service/tool method
   (`server/invoke.go` choke point and existing state machines). MCP
   handlers never touch Neon/SQL directly, never write build lifecycle
   state directly, and never implement their own queue, lease table,
   or approval logic.
2. **Direction split is structural.** Agent→Studio flows through MCP
   tools (reads, claims, progress, result submission via authenticated
   ingest). Studio→local-agent dispatch is pull/claim (`agent.claim_next`
   + heartbeat + fenced leases), never server-initiated MCP push.
   Gateway-owned remote builds stay on the existing HMAC gateway path
   and are not claimable through MCP.
3. **Key classes are disjoint by construction** (`tenant-read`,
   `owner-control`, `agent-worker` per §4.7 matrix). No key crosses its
   class: agents cannot create/cancel builds, send Owner messages,
   answer Owner questions, approve, merge, or deploy; the owner-control
   key cannot act as a worker; approval/`artifact.decide`/merge/deploy
   have no MCP surface at all.
4. **Transport: stdio first.** Proven 2026-12-03 against opencode 1.19.6
   (`connected`) and claude 2.1.233 (`Connected`) with the official Go
   MCP SDK (`github.com/modelcontextprotocol/go-sdk` v1.8.0), no model
   spend, handshake-level proof. Streamable HTTP is protocol-proven
   (SDK tests + curl initialize→list→call cycle + one claude-over-HTTP
   health check) and remains available if a future client requires it,
   but is NOT the default: stdio is the smallest proven intersection
   and carries no listener/auth surface. See `docs/local-mcp-clients.md`.
5. **Local auth without OAuth.** Loopback-bound endpoints only; per-request
   actor/tenant/client resolution from operators/keys files; credentials
   never in argv/logs; remote OAuth explicitly deferred.
6. **Secrets never cross MCP.** No secret values in tools, resources,
   logs, artifacts, prompts, or result payloads; redaction on read paths.

## Consequences

- WU-MCP1/WU-MCP2 implement handlers against this boundary; any tool
  needing direct Neon access, a new queue, or an approval path is a
  design violation, not a gap to fill.
- Adding Streamable HTTP as a served Studio transport later requires
  only the handler-reuse + loopback/origin/auth work already scoped in
  §4.5; no re-decision on authority.
- If a future client supports neither stdio nor Streamable HTTP, that
  client is recorded as non-supported (cf. `amp`, which is not an
  agent client at all) rather than accommodated with a bespoke protocol.
