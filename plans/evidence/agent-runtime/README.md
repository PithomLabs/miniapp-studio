# Agent Runtime live-proof evidence (ADR-0024, Phases 2–3)

Self-capturing, leak-checked owner-terminal transcripts. Every file below
is a `task runtime:test:live*` artifact: header (date, sha, cmd, key
handling) plus verbatim `go test -tags live` output. Skips are loud
(`NOT RUN`, never PASS).

Key handling: per-provider one-time binds under
`~/.config/miniapp-studio/agent-live-{model,deepgram,elevenlabs}.key`
(0600) plus remembered non-secret answers; `FORCE=1` rotates,
`runtime:test:live:forget` wipes. Stored keys load on interactive
terminals only, so automation can never spend. No key material appears
in any transcript (leak-scan enforced, refusal deletes the artifact).

## Accepted results (carried into v0.2.10)

Model gate (`runtime:test:live`, SubQ `subq-savant-latest`):

- `live-model-v7.log` — PASS: plain turn + tool turn (`demo.lookup`,
  routed inline). Earlier versions triaged a Meta-key-to-OpenAI 401
  (v4), the Llama-preview sunset correction to Muse (v5), and a SubQ
  tool-schema 400 fixed with a regression test (v6).

Voice gate (`runtime:test:live:voice`):

- `live-voice-v14.log` — **Deepgram 5/5 PASS**, the accepted Phase 3
  result (no repeat runs required):
  - RoundTrip: 92924 bytes → "The quick brown fox jumps over the
    sleepy dog." (REST STT+TTS)
  - Streaming: **67 TTS chunks → 3 STT segments** → fox transcript.
    Proven over the fixed shutdown path: `Finalize`, wait for the
    server goodbye / final+grace / 15s cap, then `Stop()` sends
    `CloseStream`. The pre-fix failure (v10, NET-0001 idle kill after
    ~15s of post-finalize silence) is documented, not re-run.
  - Cancel: writes refused after cancel, no hang.
  - CrossProvider: interchange ok **in both directions**
    (Deepgram audio → ElevenLabs ears, ElevenLabs audio → Deepgram
    ears), which also accepts the ElevenLabs REST paths below.
  - AgentScenario: voice in → scripted brain → `demo.lookup` tool →
    voice out (82892 bytes).

## Precise ElevenLabs claims (read carefully)

- **Accepted: ElevenLabs REST STT+TTS.** Proven live inside
  `live-voice-v9.log` (round trip, cancel, scenario heard "Look up
  Acme Corporation") and every cross-provider leg since, including
  v14. Account notes from triage: free tier cannot use library voices
  via the API (402), resolved with premade voices
  (`live-voices-v4.log` lists 21 premade + 1 professional; gate
  remembered Roger, code default is Adam); the key needed the
  `voices_read` permission for listing only (v3 401).
- **Deferred: ElevenLabs streaming.** `live-voice-v9.log` streaming leg
  returned an empty transcript; the realtime-socket flush/commit path
  is unproven. The code stays in place and is **not** represented as
  streaming parity with Deepgram.

## Transcript inventory

- `live-model-v1..v9.log` — model gate history (v7 accepted; v9 is a
  key-free mechanics check, all SKIP).
- `live-voice-v1..v2.log` — voice mechanics (key-free SKIP).
- `live-voice-v3.log` — first Deepgram run: REST PASS; streaming failed
  on SDK retry-count-0 (fixed); scenario assertion hardened.
- `live-voice-v4.log` — all SKIP (elevenlabs selected, no voice id).
- `live-voice-v5.log`, `v11.log`, `v12.log` — aborted runs
  (header only).
- `live-voice-v6..v8.log` — ElevenLabs triage: 402 library voice, 422
  STT upload (fixed with hand-rolled multipart), stale Rachel default
  (fixed to Adam).
- `live-voice-v9.log` — ElevenLabs 4/5 (streaming deferred, see above).
- `live-voice-v10.log` — Deepgram 4/5 (streaming NET-0001, fixed).
- `live-voice-v13.log` — key-free mechanics check, all SKIP.
- `live-voice-v14.log` — **Deepgram 5/5, accepted.**
- `live-voices-v1..v4.log` — voice-listing task history (v1 key-free
  refusal; v2 swallowed curl error, hardened; v3 voices_read 401;
  v4 the accepted 22-voice list).
- `p0-devcheck-v1.log`, `p1-adapter-compat-v1.log` — Phase 0/1 gates.
- `mandate/` — frozen copies of the planning prompts.
