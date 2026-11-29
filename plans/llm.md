# Hearth LLM Model Configuration & Integration — Technical Writeup

Goal: everything Miniapp Studio needs to adopt Hearth's LLM
integration approach on Fly Sprites. Source tree:
`/home/chaschel/Documents/go/Hearth-main`.

## 1. Core design: the app never touches model credentials

All LLM traffic flows through the **Sprites connectors
gateway**. The app stores only `{provider, connection_id,
model}` triples; API keys live with Fly on org-level
connections configured out-of-band (dashboard/`sprite` CLI)
and are injected by the gateway. Gateway requests carry **no
Authorization header from the app** — authentication to
`https://api.sprites.dev/v1/gateway` is ambient Sprite
egress identity. Nothing credential-shaped may enter model
payloads, logs, or error surfaces (see §7).

## 2. Configuration layers

**Shipped defaults** (`config/connectors.json`):
- `brain: {provider, model}` — primary chat brain;
  `"auto"` defers to routing.
- `brain_pool: []` — ordered failover candidates.
- `llm[]` — 14 provider entries `{provider,
  connection_id, model}` (meta, openrouter, openai,
  anthropic, gemini, ollama, huggingface, digitalocean,
  fireworks, nscale, parasail, zerogpu, echo, mock),
  each with a default model ID; empty `connection_id`
  until the operator connects it.
- `brain_tags{}` — per-model capability hints (speed,
  cost, tools, context, multilingual) used by routing.
- Non-LLM sections: `pinecone` (embeddings), `tavily`,
  `agentmail`, `memory`, `parallel_workers`.

**Local override:** `HEARTH_CONNECTOR_CONFIG` env (or
`config/connectors.local.json`, git-ignored) replaces the
shipped file entirely — this is where real `connection_id`
values and model choices live (`read_config`).

**Provider catalog** (`config/catalog.json`): per-slug
display data, auth kind, `test_path` (cheap connectivity
probe per provider), docs URL, and `paid_api_calls`
(method+path patterns flagging billable operations for
approval policy).

## 3. Connection and credential model

- Org-level connections, referenced by `connection_id`;
  `CORE_PROVIDERS = (meta, pinecone, tavily, agentmail)`.
- Connection setup/verification happens in Settings UI
  against each provider's `test_path`; failures surface
  `missing_connection` distinctly from other errors.
- OAuth providers (Box, GitHub, Link, Codex) complete
  OAuth out-of-band; the app only ever sees the ID.
- Custom API preset (`custom_api`, incl. the
  `fly_machines` preset for `api.machines.dev`) routes
  arbitrary HTTPS through the same gateway with identical
  guards.

## 4. Request path (`hearth/connectors.py` + `model_protocols.py`)

`Gateway.completion(config, messages, tools, emit)`:
1. Resolves `MODEL_PATHS[provider]` (per-provider chat
   endpoint: OpenAI-shape for most, `v1/messages` for
   Anthropic, `:streamGenerateContent?alt=sse` for
   Gemini, provider-specific variants) and a `protocol()`
   adapter (payload builder + SSE stream parser).
2. Special cases: `echo` (persona injection),
   Hugging Face JSON-tool fallback (retries 400/422/501
   with textual tool calling).
3. `stream_completion` POSTs SSE (`Accept:
   text/event-stream`, 25 s default timeout), parses the
   stream incrementally, and returns a normalized
   assistant message `{role, content, tool_calls?}`.
4. Transport guards: redirects **disabled**
   (`NoRedirect`); path segments strictly validated
   (`[a-zA-Z0-9_-]+`); request headers allowlisted to
   seven safe names; provider extras only for pinecone /
   anthropic / notion versions. 404 with the gateway's
   "no \<provider> connection" body maps to
   `missing_connection`; errors collapse to generic
   "gateway rejected / timed out / stream interrupted"
   messages — provider internals never leak to the UI.

`with_model` resolves a blank model by listing the
provider's chat models (`MODELS_PATHS`) and taking the
first, else raises "Choose a model ID in Settings."

## 5. Brain selection, routing, failover (`hearth/agent.py`)

- `router.order_models(models, turn_type, mode, stats)`
  orders the pool per classified turn (tool/file-task
  turns route differently); `smart` mode feeds recorded
  latency/success stats, otherwise stats are ignored.
- The chat loop tries models in order; every attempt is
  recorded (`record_brain_attempt`: ok + latency_ms,
  write-failures swallowed so stats never break a turn).
- A malformed-tool-call triggers one targeted retry on a
  pinned strong model (KIMI constant) with an appended
  instruction, then failover continues.
- Routing decisions are persisted per turn for inspection.
- `test_brain` health-checks any candidate with a fixed
  prompt (`BRAIN_TEST_PROMPT`), reporting reply excerpt +
  latency (wired to a server route).
- `mock` provider serves scripted completions for demo
  and offline tests — no network required.

## 6. Tool use and prompts

- OpenAI-style `function` tool schemas generated from
  `TOOL_DEFINITIONS`; native tool-call streams where
  supported, JSON-text fallback otherwise.
- System prompts live in `agent_definitions.py`
  (main `SYSTEM`, worker, browsing, test prompt):
  tool-use policy, approval rules, untrusted-data
  doctrine, memory/provenance conventions.

## 7. Security properties (as built)

- No API keys in repo, config, logs, prompts, or errors;
  connection IDs are opaque references.
- `redact_text`/`scrub` (secret-span regexes, private-key
  blocks, credential assignments) applied to untrusted
  content before it reaches prompts or logs.
- Gateway URL shape enforced (`https://api.sprites.dev`
  only, no query/fragment); segment allowlist blocks
  path injection; no redirects; bounded timeouts.
- Paid-call patterns per provider feed approval policy.
- Single-user trust model: no per-tenant scoping
  anywhere — tenant isolation is out of scope for Hearth
  and is the main gap for Studio adoption (see §8).

## 8. Adoption mapping for Miniapp Studio

What transfers directly:
- Gateway-first credential posture (IDs in config, keys
  with Fly, ambient Sprite auth) — matches Studio's
  broker direction; keep broker as the tenant-aware
  enforcement point Hearth lacks.
- `llm[]`-style provider/model/connection config +
  local-override file pattern (adapt to Studio secrets:
  `_FILE` refs, 0600, registry-tracked names).
- Per-provider endpoint map + protocol adapters + SSE
  streaming + transport guards (allowlist, no-redirect,
  header allowlist, timeouts) — port to Go behind small
  interfaces with fake-gateway tests.
- Brain pool + stats-driven routing + failover loop +
  health-check probe — adopt the shape; scope stats and
  routing per tenant.
- Catalog `test_path` connectivity probes +
  `paid_api_calls` approval hooks — feed Studio's Gate
  and approval machinery.
- Mock provider for hermetic tests and evidence runs.

What Studio must add (Hearth gaps):
1. **Tenant binding everywhere**: resolve
   tenant→connection server-side; never accept a
   connection ID from tenant input; prove cross-tenant
   denial with negative tests (Studio's broker +
   attestations already provide the primitives).
2. **Version pinning**: Hearth floats on provider
   defaults; Studio's automation pins must record
   exact model versions (extend the availability
   resolver's version rule to LLM pins).
3. **Approvals for paid calls**: wire catalog
   `paid_api_calls` patterns into Studio approval Gates
   with material-hash revalidation.
4. **Evidence**: persist per-turn model, latency,
   routing reason, and redacted usage receipt (Hearth
   logs routing locally; Studio needs queryable,
   tenant-scoped evidence).
5. **Secret hygiene**: reuse Studio's existing
   redaction + canary-test discipline on prompts,
   payloads, and stored transcripts.

## 9. Suggested adoption order

1. Port gateway client + guards + mock provider (Go,
   fake-gateway tests, no live calls).
2. Port provider endpoint/protocol table for the W1
   provider set only (Stripe-adjacent N/A; messaging
   model + backup), leaving the long tail as TODO.
3. Add tenant-bound connection resolution on top of
   broker enrollment + attestations, with negative tests.
4. Add brain pool config + routing + failover + health
   probe, tenant-scoped, feeding availability states.
5. Wire paid-call patterns to Gates; add usage receipts
   to evidence; run the Neon live gate (connectivity
   probes + one redacted completion per provider).

## 10. Open owner decisions

- Which providers/models are in the W1 set (sandbox
  availability gates this).
- Whether Studio adopts Hearth's `brain_tags` hint
  schema as-is or a stricter versioned variant.
- Budget/rate-limit policy per tenant for paid calls
  (post-MVP metering boundary).

## 11. Appendix: OpenCode + OpenRouter and built-in Sprite coding agents

Sources inspected 2026-11-29: `opencode.ai/docs/providers/`,
OpenRouter OpenCode cookbook, `fly.io/sprites/claude-code/`,
`docs.fly.io/sprites/integrations`. Unverified claims are
marked as such.

### 11.1 OpenCode with OpenRouter (recommended automation path)

- Install: `curl -fsSL https://opencode.ai/install | bash`
  (npm/Homebrew also documented). Runs headless-capable;
  no desktop needed on a Sprite.
- Config: `opencode.json` at project root or
  `~/.config/opencode/`. Providers block keyed by
  provider ID; OpenRouter is a **built-in provider**.
- Auth options: interactive `/connect` → OpenRouter →
  paste `sk-or-v1-…` key; or **non-interactive** via the
  `env` field naming credential env vars
  (`OPENROUTER_API_KEY` conventional) — this is the
  automation path for scripted Sprite provisioning.
  (Community sources also cite stored credentials at
  `~/.local/share/opencode/auth.json`; unverified here —
  prefer env + config file, which is in the official
  schema.)
- Model selection: `provider_id/model_id` strings;
  OpenRouter models by slug in the `models` block
  (many preloaded; add any slug explicitly).
- Custom providers: same file supports OpenAI-compatible
  endpoints (`package:
  "@opencode/ai/providers/openai-compatible"`, `env`,
  `settings.baseURL`) — the hook for routing OpenCode
  through a Studio-controlled proxy later, plus
  per-request `headers`/`body` overrides (tenant
  tagging belongs here).

### 11.2 Built-in coding agents on Sprites

- **Claude Code**: preinstalled in every Sprite (`claude`
  runs fully inside the microVM). Two modes: (a) inside
  the Sprite for unattended/untrusted work; (b) local
  Claude + Sprites plugin over hosted MCP at
  `mcp.fly.io` (OAuth; Fly recommends restricted
  name-prefix access, e.g. `mcp-*`, with creation caps).
- **Codex**: runs in-Sprite (`codex`); plugin + hosted
  MCP integration; authenticates with ChatGPT
  subscription OAuth or OpenAI API key (OpenCode also
  supports ChatGPT-sign-in models with Codex-matched
  context caps).
- **Gemini**: Gemini CLI available in-Sprite per Fly's
  own guidance ("type `claude` (or `gemini` or
  `codex`)"); authenticates via standard Google
  credentials flow (exact Sprite bootstrap unverified —
  confirm at implementation).
- **Meta (Muse Spark)**: no Sprite preinstall or Fly
  plugin verified. Access pattern is API-key provider:
  Hearth's own catalog already lists `meta`
  (`v1/models`, API key auth) through the Sprites
  gateway; equivalently an OpenCode custom provider or
  an OpenRouter slug if listed.
- Cross-cutting: agents are single-user tools with
  local config/credential stores; none of them is
  tenant-aware. Any multi-tenant Studio use must wrap
  them (one workspace/identity per tenant, Studio-side
  authz) rather than share one agent runtime.

### 11.3 Studio adoption deltas (agents)

1. Standardize OpenCode + OpenRouter as the default
   automated coding agent on Sprites (one key, many
   models, file-driven config, no interactive auth in
   the provisioned path).
2. Keep API keys in Studio secrets (0600 files/env),
   exported only into the agent process environment;
   never in `opencode.json` or the repo.
3. Use `headers`/`body` overrides to tag tenant/run
   identity on every model call; record agent +
   provider + model + usage per run in evidence.
4. For Claude Code driven externally, require the
   restricted name-prefix OAuth pattern; never grant
   full-org Sprite access to an agent identity.
5. Defer Gemini/Meta specifics to implementation-time
   verification (sandbox probes before any tenant use).
