# Miniapp Studio v0.2.10 — release report

- **Release:** v0.2.10 (Agent Runtime, ADR-0024)
- **Branch:** `feat/agent-runtime-v0.2.10` (base `6934183`, post-v0.2.9
  mainline).
- **R (verified source):** `ba8ac50224bcecdd7b479519f5c05d560f7b7b1b`
  (implementation + evidence; full battery green on this tree).
- **E (this record):** release-record commit (contract with
  `source_commit=R`, refreshed lock, final gate logs).
- **Baseline:** v0.2.9 tag `37ac905` (published; immutable).
- **Worktree:** `/home/chaschel/Documents/go/worktrees/miniapp-studio-agent-runtime`
- **Date:** 2026-12-25
- **Status:** locally verified release candidate; **not tagged, not
  published**; hosted Fly/Neon acceptance NOT RUN.

## 1. Mandatory gate results (final tree)

| Gate | Result | Evidence |
|---|---|---|
| `task framework:check` | **PASS (exit 0)** | this run, runtime lane `481/0/5` |
| `task release:gates:hermetic` | **all green** | `plans/evidence/v0-impl/gates-20261225T053815Z.log` |
| `task release:gates:db` | **PASS** (root `328/0/3`, runtime `489/0/5`) | localgate proof `plans/evidence/test-overhaul/localgate-20261225T054616Z-p2870781/proof.json` + runtime lane |
| `release:modules-lock:verify --release v0.2.10` | PASS | `modules.lock` current (5 modules) |
| `release:gates:ci-parity` | PASS | ci-mirror + ci-note |
| `release:catalogue-lock` | PASS | 15/15 intact |
| `release:frozen-diff` | PASS | kernel/t1/v3 contract untouched |
| `task policy:check` | PASS | deps+boundary+endpoint gates |
| `task sdk:test` | PASS | `42/0/0` exact pins |
| `task runtime:test` | PASS | `150/323/5` exact pins |
| `task runtime:test:db` | PASS | `481/0/5` exact pins |

Two earlier hermetic runs failed then got fixed during development
(`gates-20261225T022803Z`: new `examples/` area unclassified, fixed by
deliberate denied-area registration + example smoke test;
`gates-20261225T023533Z`: gofmt on the registration edit, fixed);
per release convention only green runs are preserved below.
`release:gates:db` had a pre-existing broken cross-file task reference
(`task: runtime:test:db` resolved as `release:runtime:test:db`); fixed
to the shell form per framework convention, then green.

## 2. Agent Runtime delivery (Phases 0–4)

- Engine, six-provider catalog, voice layer, sdk verbs, execb hooks,
  live tasks — see `docs/release-v0.2.10.md`.
- Live proof accepted without reruns: `live-model-v7` (SubQ tool
  turn), `live-voice-v14` (Deepgram 5/5: round trip, 67-chunk
  streaming, cancel, cross-provider both directions, agent scenario).
  Full inventory and per-transcript verdicts:
  `plans/evidence/agent-runtime/README.md`.
- ElevenLabs: REST STT+TTS accepted (v9 round trip/cancel/scenario +
  every cross leg); streaming deferred, not parity.
- No migrations; no kernel/t1 source changes (frozen-diff PASS).

## 3. Migration compatibility

None required: no schema changes, additive API only, no module path
changes. See the migration guide in `docs/release-v0.2.10.md`.

## 4. Known limitations

Hosted acceptance NOT RUN; ElevenLabs streaming deferred; no tags
without owner authorization; per-turn model pooling, Flow record-once,
and pure-local Miniapp-function tools are residuals. Full list in
`docs/release-v0.2.10.md`.
