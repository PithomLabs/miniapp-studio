# Voice developer guide (Agent Runtime voice layer)

Miniapps speak through the `sdk` verbs; providers adapt media transport
only. Reasoning and tool execution stay in the agent engine
(`runtime/agent`, Eino-backed per [ADR-0024](adr/0024-agent-runtime-foundation.md)).
Miniapp code never imports Eino or provider SDKs.

Runnable loop: `go run ./examples/voice-lookup` (scripted hooks, no
keys, no network). Live proof and per-provider claims:
`plans/evidence/agent-runtime/README.md`.

## Verbs

| Verb | Shape |
|---|---|
| `sdk.VoiceTranscribe` | PCM16 mono 16kHz bytes → `[]VoiceSegment` |
| `sdk.VoiceTranscribeStream` | same, emitting partials then finals |
| `sdk.VoiceSynthesize` | text → `VoiceAudio{Audio, Format}` |
| `sdk.VoiceSynthesizeStream` | same, emitting audio chunks |
| `sdk.AgentTurn` | bounded turn → text + tool calls |
| `sdk.AgentTurnStream` | same, emitting chunks |

All verbs require an executor-bound `Task`/`Item`/`Run` plus a site;
unhosted calls panic. `Provider` is `sdk.VoiceDeepgram` or
`sdk.VoiceElevenLabs`; anything else panics.

## Providers and configuration

Keys are deployment env, memory-only, never logged:

- `DEEPGRAM_API_KEY`, `ELEVENLABS_API_KEY`, `MODEL_API_KEY`.
- `MODEL_PROVIDER` selects `openai` (default) `anthropic` `google`
  `openrouter` `meta` `subq`; `MODEL_MODEL` / `MODEL_BASE_URL`
  override the built-in endpoint and cost-conscious default model.
- `VOICE_STT_MODEL` / `VOICE_TTS_MODEL` override voice models
  (Deepgram `nova-3` / `aura-asteria-en`, ElevenLabs `scribe_v2` /
  `eleven_multilingual_v2`).
- `ELEVENLABS_VOICE_ID` overrides the premade default voice; empty
  selects it. ElevenLabs free tier cannot use library voices via the
  API (402) — use a premade voice.
- `DEEPGRAM_HOST` overrides the Deepgram host (`ws://` targets a local
  fake for streaming tests).

`runtime/execb` binds the verbs (`voiceHookFuncs`, `agentHookFuncs`):
missing keys refuse the turn, audio payloads are bounded both ways
(`voice.MaxAudioBytes`, 8 MiB), and provider errors propagate verbatim.
Tests override construction with `SetVoiceFactory` /
`SetAgentModelFactory`; agent tools resolve `connector.Descriptor`
entries bound via `BindAgentToolDescriptors` (unknown tools fail
closed; durable effects route Layer 3).

Session boundary: there is no standalone voice session. Voice verbs
execute only inside an authorized operation — `Invoke` verifies the
tenant/principal (worker: from the intake row, confused-deputy
refused) and installs it into the operation context, and voice hooks
are populated solely on that operation's carrier (batch items alike;
Flow explicitly refuses voice turns). Provider API keys authenticate
our application to the provider for media egress; tenant authority is
the operation identity, and voice-originated tool calls flow through
the same engine authorization as text-originated ones.

## Audio interchange

- STT input is always linear PCM16 mono 16kHz bytes.
- TTS output is provider-encoded bytes with a format label: `mp3`
  (default) or `pcm16` for bytes that feed `Transcribe` directly
  (request `Format: sdk.VoiceFormatPCM16`).
- Streams are interruptible: closing a TTS stream stops synthesis;
  context cancel aborts STT sessions (writes after cancel refuse).

## Testing your Miniapp

- Script hooks like `examples/voice-lookup/main.go` for pure-local
  loops, or inject `voice.FakeVoice` / `agent.NewFakeModel` through
  the factories.
- Live legs (`runtime:test:live`, `runtime:test:live:voice`) are
  owner-terminal tasks with one-time per-provider key binds (0600),
  remembered answers, `FORCE=1` rotation, and self-capturing
  leak-checked transcripts. Without a key, legs skip loudly
  (`NOT RUN`, never PASS).

## Limitations (honest)

- ElevenLabs streaming is deferred and unproven; REST STT+TTS is
  accepted (see evidence README). Do not claim streaming parity.
- One model key serves all providers; per-turn model client pooling is
  a future optimization, not a correctness gap.
