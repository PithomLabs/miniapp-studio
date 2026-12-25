# ADR-0024: Agent Runtime Foundation (Framework Selection + Placement)

**Status:** Decided under owner GO memo
(`plans/evidence/agent-runtime/mandate/plan.md`) on 2026-12-25; effective
on merge. Implementation evidence is recorded in
`plans/agent-runtime/todo.md`; this ADR claims no test result of its own
beyond the cited proof logs. The independent reviewer verifies it.

**Date:** 2026-12-25.

**Target:** `feat/agent-runtime-v0.2.10` (base `6934183`).

## Context

The v0.2.10 mandate requires an optional, reusable Go-native Agent Runtime
adopting an established agent framework behind a narrow Studio-owned
boundary. Phase 1 evaluated two candidates against the mandate's criteria
using pinned code, not marketing:

- CloudWeGo Eino `v0.9.24` (latest fetchable stable; `v0.9.25` lists but
  does not resolve) + eino-ext provider set (Apache-2.0).
- Google ADK for Go `v2.11.0` (`google.golang.org/adk/v2`, Apache-2.0,
  requires Go 1.26.12).

Evidence: `plans/evidence/agent-runtime/p1-eino-proof-v1.log` (11/11 key-free
mechanics checks: agent run, descriptor-mediated tool call, repeat runs,
model streaming, cancel with zero tool runs, unknown-capability denial,
durable-effect routing) and interface-level ADK inspection (agent/tool/
runner/session/model packages, `Runner.Run` iterator, model registry).

## Decision

1. **Adopt Eino as the agent foundation.** Eino's component seams
   (`ToolCallingChatModel.WithTools`, `InvokableTool`, `StreamReader`,
   `ToolsNodeConfig` with unknown-tool handler, Runner) map directly onto
   a Studio-owned boundary with minimal wrapping, and the mechanics are
   proven in our harness. ADK is rejected for v0.2.10: its Runner bundles
   session/artifact/memory services that overlap Studio's durability
   ownership, and its `cloud.google.com/go/*` dependency graph is heavier
   than Eino's core. ADK's advantages (stable v2 line, Google backing,
   built-in confirmation predicates) are recorded; Eino's 0.x velocity is
   contained by pinning plus the replaceable boundary.
2. **First live model adapter: OpenAI-compatible via eino-ext
   (`components/model/openai v0.1.13`).** The owner may substitute another
   eino-ext provider at key-provisioning time; the live gate reads provider
   + key from env-only secrets, so substitution needs no code change.
3. **Placement: `runtime/` (non-core) + `sdk/` opt-in surface.** Eino,
   eino-ext, and voice SDKs live outside the `policy/boundary.go` core
   prefixes; `SDKPrefixes` is extended to cover the new provider prefixes
   and `task policy:check` gates the change. No new Go module, no
   migrations unless proven necessary. Tool dispatch resolves Layer 2
   `connector.Descriptor` entries (role + `EffectClass` routing); durable
   effects stay on the Layer 3 fx protocol.
4. **ADR-0017 A–E filter:** (A) generic — agent execution is
   cross-Miniapp infrastructure; (B) not Miniapp logic — no single
   Miniapp should own the loop; (C) necessary — voice + assistant
   Miniapps are committed consumers; (D) no existing mechanism — the
   turn transport (`agentchannel`) carries turns but does not reason;
   (E) minimal — loop + dispatch + bounds + adapters only, no memory
   platform, no second workflow engine.

## Amendment 2026-12-25 (provider catalog)

Decision 2 is concretized: the engine ships a six-provider catalog
(`runtime/agent/providers.go`) — openai, anthropic (native), google
(native), openrouter (OpenAI-compat), meta (OpenAI-compat), subq
(OpenAI-compat, default `subq-savant-latest`: the chat-completions model per docs.subq.ai; snap is the Decisions-API model) — each with a
built-in base URL and cost-conscious default model, all overridable via
`MODEL_BASE_URL` / `MODEL_MODEL`. `MODEL_PROVIDER` selects (default
openai); one `MODEL_API_KEY` serves all. Owner-terminal task
`runtime:test:live` prompts provider → prefilled endpoint/model →
silent memory-only key. New requires: eino-ext claude `v0.1.26`,
gemini `v0.1.37`; boundary prefixes extended (anthropics, genai).

## Consequences

- Pinned versions (`eino v0.9.24`, eino-ext openai `v0.1.13`) are recorded
  with checksums at `go.mod` time; upgrades need policy re-check.
- The Studio-owned boundary (model/tool/voice interfaces) keeps Eino
  replaceable; Miniapp code never imports Eino or provider SDKs (admission
  transport rules continue to deny direct provider access).
- Residuals: structured-output depth and provider failure matrices are
  proven in Phase 2/3 live gates, not at selection time; ADK remains the
  documented fallback if Eino gaps emerge.
