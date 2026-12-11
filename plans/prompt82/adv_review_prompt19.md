# Scoped Adversarial Re-Review — Prompt18 F-01 (Prompt19)

## Review identity

| Field | Value |
|---|---|
| Repository | `PithomLabs/miniapp-studio` |
| Worktree | `/home/chaschel/Documents/go/worktrees/studio-v02-impl` |
| Branch | `vision/v02-impl` |
| Verified HEAD | `1d13bfe` (verified 2026-12-11T11:50Z and 11:58Z, unchanged). The prompt's reported HEAD `804b08c` is three commits back: `7693523` docs preservation, `804b08c` F-01 fix, `1d13bfe` Prompt19 commission (docs-only). |
| Review range | `a21bbe2..1d13bfe`; fix commit `804b08c` |
| Published baseline | `origin/vision/v02-impl` = `ad00da3` |
| Worktree condition | O-06 preserved: unstaged deletion of `plans/prompt82/conversation-2026-12-11-030429.txt` is still present and was not touched or committed (verified `git status` and `git show --name-only 804b08c`). Untracked review documents and gate-generated `localgate-*` evidence are the only other non-HEAD state. |
| Date | 2026-12-11 |
| Method | Read-only narrow re-review of F-01 only: read `adv_review_prompt18.md` §F-01 verbatim, `prompt18_plan_fix.md`, the `804b08c` diff and full post-fix test file, and `g2-f01-lifecycle-race-v1.log`; then freshly executed the required gates. No fixes, commits, pushes or tracker edits. |

**Tracker divergence (noted, not flagged):** the canonical `plans/miniapp-studio-v0.2.0/todo.md` (md5 `d8649f3b…`) carries the F-01 entry while `plans/prompt82/todo.md` and the main-worktree mirror remain at `4236d1f7…`. This is intentional per the owner amendment recorded in the fix evidence; no drift finding.

---

## Verdict

**APPROVE.**

F-01 is closed: the fix is test-only, the events slice now has exactly one synchronization point, the composition order is established by a channel barrier rather than scheduler timing, assertion strength was preserved (and slightly increased), O-06 is untouched, and the mandatory `runtime:test:db` lane now passes to completion under `-race` with `runtime/execb` green.

The integrated-G2 checkpoint may be accepted under the Prompt18 findings and this verdict, **pending the owner's separate publication decision**. This APPROVE does **not** authorize a push or merge; publication requires explicit owner approval of the exact range (`AGENTS_DEVT.md` §6), and G3 starts per the owner's sequence after merge authorization.

---

## Per-check disposition (Prompt19 §3)

### 1. Test-only diff — CLOSED

`git diff --name-only a21bbe2..804b08c` yields only:
`plans/evidence/v0-2-0-impl/g2-f01-lifecycle-race-v1.log`, `plans/miniapp-studio-v0.2.0/todo.md`, `plans/prompt82/adv_review_prompt18.md`, `plans/prompt82/prompt18_plan_fix.md`, `plans/prompt82/prompt18_subq.md`, `runtime/execb/lifecycle_compose_test.go`.
No production file (`t1/lifecycle`, `t1/httpbound`, non-test `runtime/execb`) changed. The docs/prompt files belong to `7693523`; the fix commit itself is the `_test.go` + evidence + tracker.

### 2. Single-mutex discipline — CLOSED

`runtime/execb/lifecycle_compose_test.go:31-46`: one `eventRecorder{mu sync.Mutex; events []string}` with `record()` (:36) and `snapshot()` (:42). `fakeRunner` (:55-72) holds only `rec *eventRecorder`, `release`, `started`; its `Start`/`Stop` go through `f.rec.record` (:63, :70). The old second mutex and `events *[]string` pointer are deleted. Final read is `rec.snapshot()` (:139); the pre-drain prefix read is also `rec.snapshot()` (:130). `grep` shows exactly one `sync.Mutex` in the file and no direct slice access outside the recorder.

### 3. Barrier correctness — CLOSED (read + executed)

- `fakeRunner.Start` (:61-67): `<-release` → `record("runner-start")` → `close(started)` → `<-ctx.Done()`. The record happens-before the close in the same goroutine, so a receiver of `started` observes it.
- Start hook (:91-97): `record("start-hook")` → spawn `Start` → `record("runner-start-launched")` → `close(release)` → return. `release` is closed after the launched record, so `runner-start` can never precede it.
- The test receives from `started` (:125-129) before asserting the prefix; the 5 s `time.After` branch is `t.Fatal` only (fail-fast, no retry).
- `release` and `started` are each closed exactly once (hook runs once; `Start` called once). No deadlock: `Drain` runs `stop-intake`, which cancels `intakeCtx`, so `Start` returns from `<-ctx.Done()`; `runner-stop` and `pool-close` hooks follow. The full lane executed the test green, confirming no hang.

### 4. Assertion strength unchanged — CLOSED

Exact expected order `[start-hook runner-start-launched runner-start stop-intake runner-stop pool-close]` is retained verbatim (:140) with the element-by-element check (:144-148). No `Sleep` or poll loop remains (`grep` clean). The `started` timeout is a fail-fast guard only. Race detection is the lane's own `-race` (not removed). The pool-closed `Ping` assertion is retained (:149-154). The new pre-drain prefix assertion (:130-132) is additive and cannot substitute for the full-order assertion.

### 5. O-06 preserved — CLOSED

`git status` still shows ` D plans/prompt82/conversation-2026-12-11-030429.txt`, and `git show --name-only 804b08c` does not include it. Untouched by this review.

### 6. Evidence honesty — CLOSED

`g2-f01-lifecycle-race-v1.log` states the full-lane `runtime:test:db` PASS and explicitly labels the focused-invocation limitation. Verified against source: `scripts/runtime/test-db.sh:57` hardcodes `go test -p 1 ./... -race -count=1` (the script takes only module-dir + DSN-env), `Taskfile.runtime.yml:17-20` is the only runtime PG18 entry, and root `dev:test:focused` runs the root module where `runtime/` packages do not resolve. The log presents the `runtime/execb` package result from the full-lane transcript as the approved fallback and does **not** claim a separate focused run. The log also corrects the earlier `g209d` PASS claim honestly.

---

## Gate results (freshly executed at `1d13bfe`)

| Gate | Exact command | Result | Detail / transcript |
|---|---|---|---|
| Format | `gofmt -l execb/lifecycle_compose_test.go` (runtime module) | **PASS** | no output (clean) |
| Vet | `go vet ./execb/...` (runtime module) | **PASS** | exit 0, clean |
| Runtime full PG18 lane | `task runtime:test:db` | **PASS** | exit 0; all packages `ok`: runtime 3.293s, acc 4.303s, execa 3.918s, **execb 179.247s**, fx 16.884s, ingress 1.519s, internal/ids 1.014s, migrate 1.469s, operator 3.236s; no `DATA RACE`, no `TestLifecycleCompositionOrder` failure. Transcript: shell session `sh_264f1f3250014OkYm8ylhQhc8O` (this session). |
| Container inventory | `docker ps -a --filter label=studio.devtest.managed=true` | **PASS** | zero managed containers remaining after the lane. Created by this review: the runtime-lane PG18 container (lane `runtime-sh`, digest-pinned `postgres@sha256:0115267a…`); removed by the script's trap. Kept/failed: none. Foreign pre-existing containers: none observed with the managed label. |

Nothing required by this review is NOT RUN. Hosted/provider legs remain out of scope (owner-terminal).

## Residual notes

- The `runtime:test:db` PASS above is a fresh observation at `1d13bfe`; the implementation log's PASS at the fix base (`7693523` worktree) is now corroborated rather than merely carried.
- Carried observations O-01, O-02, O-04, O-05, O-07 and the O-06 intent question remain as recorded in `adv_review_prompt18.md`; none is reopened or re-dispositioned here.
- The exact publication range (`ad00da3..HEAD`) and the inclusion of untracked review documents remain owner decisions before any push.
