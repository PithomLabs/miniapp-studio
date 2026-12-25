# Miniapp Studio v0.2.10 — release documentation

Status: release preparation on `feat/agent-runtime-v0.2.10` (base
`6934183`, post-v0.2.9 mainline). Framework contract frozen at
**v0.2.10** (owner-approved plan; the final manifest digest is recorded
in the tagged release record).
Baseline: v0.2.9 (`37ac905`, published).

Previous public release: [v0.2.9](https://github.com/PithomLabs/miniapp-studio/releases/tag/v0.2.9).

## Release notes (what v0.2.10 ships)

Agent Runtime (ADR-0024), Phases 0–4:

- **Eino-backed agent engine** (`runtime/agent`). Bounded turns,
  descriptor-mediated tool dispatch (unknown tools fail closed,
  durable effects route Layer 3), streaming and cancel. Eino v0.9.24
  stays behind a Studio-owned replaceable boundary; Miniapp code never
  imports it.
- **Six-provider model catalog** with built-in endpoints and
  cost-conscious default models, all overridable: openai, anthropic
  (native), google (native), openrouter, meta (Muse), subq (default
  `subq-savant-latest`). Selected via `MODEL_PROVIDER`; one
  `MODEL_API_KEY` serves all.
- **Provider-agnostic voice layer** (`runtime/voice` + `sdk` verbs):
  Deepgram and ElevenLabs each implement both slots (STT/TTS, REST and
  streaming shapes) behind one contract, so either provider proves a
  swappable option for the same voice slot.
- **Live proof, not just wiring.** SubQ model gate green (plain + tool
  turns); Deepgram voice gate **5/5 green**, including
  cross-provider interchange in both directions and a voice→agent→tool→voice
  scenario. Evidence index: `plans/evidence/agent-runtime/README.md`.
- **Operator surface:** owner-terminal live tasks with one-time
  per-provider key binds, remembered answers, `FORCE=1` rotation, and
  self-capturing leak-checked transcripts.
- **Docs and example:** `docs/voice-developer-guide.md` plus runnable
  `go run ./examples/voice-lookup` (scripted hooks, key-free).

## Module family

Five modules release together at v0.2.10: `v0.2.10`,
`kernel/v0.2.10`, `runtime/v0.2.10`, `sdk/v0.2.10`, `t1/v0.2.10`.

`modules.lock` is generated (`task release:modules-lock -- --release v0.2.10`)
and verified (`task release:modules-lock:verify -- --release v0.2.10`).

## Operations pointers

- Full framework gate: `task framework:check`
- Hermetic release umbrella: `task release:gates:hermetic`
- Database gate: `task release:gates:db`
- Module lock: `task release:modules-lock -- --release v0.2.10`
- Framework manifest: `go run ./cmd/frameworkgen -root . -check`
- Live model proof (owner terminal): `task runtime:test:live`
- Live voice proof (owner terminal): `task runtime:test:live:voice`
- Voice listing: `task runtime:test:live:voices`
- Bind rotation/wipe: `FORCE=1 task runtime:test:live:voice`,
  `task runtime:test:live:forget[:voice]`

## Migration guide (v0.2.9 → v0.2.10)

- **No module path changes.**
- **No migrations.** The agent runtime adds no schema; Miniapp and
  shared databases upgrade with the existing chain.
- **Additive API only:** `runtime/agent` (engine, providers, fakes),
  `runtime/voice` (contract, Deepgram/ElevenLabs adapters, fakes),
  `sdk` agent + voice verbs, `runtime/execb` hook bindings
  (`BindAgentToolDescriptors`, `SetAgentModelFactory`,
  `SetVoiceFactory`), `runtime/cmd/agent-defaults`.
- **Framework contract file:** `framework-contract/v0.2.10.json`
  supersedes `v0.2.9.json` at tag time; earlier manifests stay as
  history.
- **New runtime dependencies** (Eino, eino-ext providers, Deepgram and
  ElevenLabs SDKs) are confined to `runtime/agent` and `runtime/voice`
  by boundary tests and recorded in `policy/boundary.go`.

## Known limitations (honest)

- **Hosted Fly/Neon acceptance is NOT RUN for v0.2.10.**
- **ElevenLabs streaming is deferred and unproven;** REST STT+TTS is
  accepted. Do not represent streaming parity with Deepgram.
- **Tags: NONE created.** v0.2.10 tags/publication require separate
  owner authorization.
- Per-turn model client pooling is a future optimization; Flow
  record-once for agent/voice turns and pure-local Miniapp-function
  tools remain residuals.
- Best-effort provider/model defaults not yet proven live stay
  overridable; the live gates arbitrate them per run.

## Verification

The v0.2.10 evidence package records the exact runs: `task
framework:check`, `task release:gates:hermetic`, `task release:gates:db`,
module-lock and manifest checks, and the Phase 2–3 live transcripts.
See `plans/v0.2.10/release-report.md` for the gate table and evidence
paths. A check that was not executed is reported as NOT RUN or SKIP,
never as PASS.
