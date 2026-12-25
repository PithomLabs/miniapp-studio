# Todo Tracker — Miniapp Studio v0.2.10 (Go-Native Agent Runtime)

- **Baseline:** v0.2.9 tag commit `37ac905` (published; immutable)
- **Branch:** `feat/agent-runtime-v0.2.10` (base `6934183`, post-v0.2.9 mainline)
- **Worktree:** `/home/chaschel/Documents/go/worktrees/miniapp-studio-agent-runtime`
- **Evidence:** `plans/evidence/agent-runtime/` (live transcripts + index),
  `plans/evidence/v0-impl/` (release gate logs)

## Owner decisions (binding)

- OV-10-01 Agent Runtime via an established Go framework (Eino v0.9.24),
  Studio-owned replaceable boundary; no from-scratch engine.
- OV-10-02 Voice abstraction provider-agnostic; Deepgram first,
  ElevenLabs REST accepted, ElevenLabs streaming deferred.
- OV-10-03 Zero-CLI: credentials only through `task` invocations;
  one-time per-provider binds, never chat/files.
- OV-10-04 No live-rerun repeats once accepted; hosted Fly/Neon
  acceptance remains NOT RUN.
- OV-10-05 Release by R/E commits + PR + annotated tag + GitHub
  Release; no deployment authorization.

## Phase 0 — Foundation

- [x] Worktree + branch + contract map + ownership table
- [x] Frozen mandate copies under `plans/evidence/agent-runtime/mandate/`

## Phase 1 — Framework selection

- [x] Eino v0.9.24 vs Google ADK proof + ADR-0024

## Phase 2 — Agent Runtime implementation

- [x] sdk agent/voice verbs (stdlib-only) + execb hook bindings
- [x] Engine, six-provider catalog, tools, fakes
- [x] SubQ live model gate green (`live-model-v7`)

## Phase 3 — Live voice proof

- [x] Voice contract, Deepgram/ElevenLabs adapters, fakes
- [x] Deepgram 5/5 green (`live-voice-v14`); cross-provider both ways
- [x] ElevenLabs streaming deferred with evidence (empty transcript)

## Phase 4 — Admission and release

- [x] Evidence README, voice guide, runnable example, release notes
- [x] prompt4 remediation (F-001–F-004, session trace) + review packet
- [x] prompt5 follow-up (lossless finals, reader lifecycle, identity)
- [x] Full battery green; R/E commits; PR; tag; GitHub Release
