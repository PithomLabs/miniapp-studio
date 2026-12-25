# v0.2.10 remediation — focused review packet (prompt4)

Scope: F-001–F-003 fixes, voice session-authorization verification,
F-004 improvement. No architecture change, no new features, no live
reruns. Branch `feat/agent-runtime-v0.2.10`; verified at R
`ba8ac50224bcecdd7b479519f5c05d560f7b7b1b`.

## 0. Review-identity integrity (prompt4 §evidence-integrity)

Independently verified against git; the review's full SHAs are
fabricated (correct 7-char prefixes, invented rest):

- HEAD `693418341a7504010fdee16259ba4c892c0d8992` — matches.
- HEAD/worktree tree `6c07ed5fa829c7d92c3661cad101aee9a761c1f4`
  (review claimed `628c4e3e…`, sequential-looking tail).
- Tag v0.2.9 `37ac90566358995d0303c92461e6df10768269a3`
  (review claimed `37ac905ef4b…`, sequential-looking tail).

All finding citations below were re-verified against the tree; two
review claims did not survive (F-002's cited code is absent; F-003's
"policy backstop" is false for eino-contrib).

Addendum (prompt5 identity reconciliation — actual git output,
2026-12-25, no invented SHAs):

- HEAD commit: `6934183` = `693418341a7504010fdee16259ba4c892c0d8992`
  (`git rev-parse HEAD`).
- Committed tree: `6c07ed5fa829c7d92c3661cad101aee9a761c1f4`
  (`git rev-parse 'HEAD^{tree}'`). The review's `628c4e3e…` matches
  nothing in this repository.
- Index tree: `6c07ed5fa829c7d92c3661cad101aee9a761c1f4`
  (`git write-tree`) — identical to HEAD: nothing is staged.
- Tag v0.2.9: `37ac90566358995d0303c92461e6df10768269a3`
  (`git rev-parse v0.2.9`); the review's `37ac905ef4b…` matches
  nothing (both fabrications keep a correct 7-char prefix).
- Working tree = committed tree PLUS uncommitted changes: 18
  modified tracked files (`git status`, no untracked-noise
  redaction) and the untracked set (new `runtime/agent`,
  `runtime/voice`, `sdk/agent.go`, `sdk/voice.go`, `examples/`,
  docs, scripts, evidence). There is no single "worktree tree SHA"
  without staging, which the owner forbade; reviewers must evaluate
  HEAD tree + the listed diff, never a bare SHA.

## 1. F-001 — stream teardown race (fixed, widened)

Review found the race in ElevenLabs `Close`. Re-verification showed
the identical unguarded-send shape in Deepgram listen AND Deepgram
speak callbacks — one underlying defect, three sites. Fakes were
audited and are single-goroutine (clean).

Fix: new shared `streamSender[T]` (`runtime/voice/stream.go`) —
mutex-guarded closed flag, non-blocking emit (never blocks, never
panics), exactly-once shutdown, 256 buffer for the drain-after-close
pattern. All three sites converted; ElevenLabs `Close` additionally
reordered to cancel → socket → channel. Cancel no longer poisons the
terminal error (cancellation is clean shutdown, asserted by test).

Tests: `TestStreamSenderConcurrentShutdown` (8×500 racing emits vs
shutdown, -race green); existing fake-server test still proves
delivery end to end.

## 2. F-002 — Deepgram cleanup (proved, not patched)

The cited early-return (`if s.ctx.Err() … return` skipping
Stop/Finish) does not exist in this tree; `Stop()`/`Finish()` run
unconditionally. Per prompt4's "fix or prove" branch: proved with a
targeted fake-server subtest (`cancelClose` in
`deepgram_local_test.go`) — cancel, then `Close` returns nil
promptly with `Segments` closed. No production-code change was
warranted; editing working code to match a stale citation would have
been the band-aid.

## 3. F-003 — Eino boundary gap (fixed, widened)

`github.com/eino-contrib/jsonschema` (in `runtime/go.mod`) evades the
`cloudwego/eino` substring — but it ALSO evades the policy
`SDKPrefixes` entry, so no backstop existed (review's suggested
`HasPrefix`-on-joined-string fix would itself have been buggy).
Fixed both layers: `eino-contrib` matching in
`eino_boundary_test.go`, `github.com/eino-contrib` entry in
`policy/boundary.go`. Proven with a temporary negative control
(rogue import → boundary FAIL; reverted byte-exact → green).

## 4. Voice session authorization (verified, no gap)

Trace with code cites: `sdk` verbs panic unless carrier-bound
(`hooksOf`); voice hooks are populated ONLY on operation carriers
(`execb.go` Invoke, `batch.go` item) whose tenant/principal comes
from the verified intake row via `tenantctx.VerifyInstallIdentity`
(confused-deputy refusal) + `Install` into the operation ctx; voice
adapters are constructed only in `voiceBundle` on that path; Flow
hooks explicitly refuse voice turns (record-once pending). There is
no standalone voice session and no ingress path reaching voice
outside an authorized operation. Provider keys are app→provider
egress credentials; tenant authority is the operation identity.
Deliverable is this proof plus the session-boundary paragraph in
`docs/voice-developer-guide.md`. No code change required; none made.

## 5. F-004 — honest turns (fixed)

`Turns` was `len(calls)+1`. Root-cause fix: per-turn `countingModel`
decorator counts actual `Generate`/`Stream` calls (preserved across
`WithTools`); `result()` reports the counter — the unit `MaxTurns`
budgets. New `TestTurnsCountsGenerations` distinguishes (one
generation, two calls → Turns==2; old formula said 3). Pre-existing
`Turns` assertions re-verified consistent (sdk stub, live log-only).

## 6. Gates on the remediated tree

- `task runtime:test` — 153/323/5 clean (pins curated: +sender race,
  +cancel-close subtest, +honest turns).
- `task runtime:test:db` (-race) — 484/0/5 clean.
- `task policy:check` — green (post-F-003).
- `task framework:check` — green (final tree; see §7 note).
- `task release:gates:hermetic` — green (final tree).
- `task release:modules-lock:verify --release v0.2.10` — current.

## 7. Reviewer attention

- Confirm `streamSender`'s shed-past-256 semantics is acceptable for
  STT partials (utterances are seconds; observed max 3 units).
- Confirm no-gap verdict on session authorization (§4 trace).
- Confirm F-002's prove-don't-patch handling given the absent cited code.

## 8. prompt5 follow-up (lossless delivery + reader lifecycle)

- **Lossless finals (N-002):** `streamSender` split by item kind —
  `emit` sheds STT partials; new `emitReliable` delivers STT finals
  and TTS chunks or returns an explicit timeout error (5s bound,
  test-shrinkable). Shutdown/cancel unblock pending sends quietly
  (nothing downstream runs there); Add/Wait coordination is
  mutex-serialized so no send ever touches a closed channel. A
  failed final lands in the stream error, `Close` reports it, and
  the STT hook returns before draining — the turn fails before any
  agent execution. TTS hook now propagates `Close` errors instead
  of swallowing them, so failed synthesis never reports success.
  Tests: reliable-timeout (loud), reliable-unblocked by shutdown
  and cancel (quiet), all `-race` green.
- **ElevenLabs reader lifecycle (N-001):** verified reachable via
  `VoiceSynthesizeStream(provider=elevenlabs)` — deferral is a
  claim, not an enforcement — so resolved, not gated. Root cause:
  the SDK's HTTP response body was never closed and the pump never
  joined. Fix retains the body as `io.Closer`, closes it in
  `Close()`, joins the pump, and records genuine read failures
  (cancel-induced noise stays quiet; EOF stays clean). Tests:
  blocking-reader join on shutdown and on cancel (prompt,
  body closed, channel closed), plus loud read-error reporting.
- **Gates on the prompt5 tree:** runtime 158/323/5 and 489/0/5
  (`-race`) clean with curated pins; policy, modules lock,
  framework umbrella, hermetic umbrella all green (final tree).
  Prior live evidence untouched (no reruns).
