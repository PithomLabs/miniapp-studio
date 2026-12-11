# Plan — Prompt18 F-01 remediation (plan only; no changes made)

Execution requires switching out of plan mode. Below is the complete plan, verified read-only against source and the review.

## Verified current state

- HEAD `a21bbe2` on `vision/v02-impl`, ahead of `origin` by 19 commits; verdict **PASS WITH REMEDIATIONS** recorded in `plans/prompt82/adv_review_prompt18.md:23`, F-01 at `:35-44`.
- Root cause confirmed in `runtime/execb/lifecycle_compose_test.go`: test-local `mu` (`:53`) vs `fakeRunner.mu` (`:24`) guard the same `events` slice (`:31`, `:58`); the polling loop (`:93-103`) reads under the wrong mutex; expected order assumes the spawned goroutine (`:66`) records `runner-start` after the parent records `runner-start-launched` (`:67`), which Go does not guarantee.
- O-06 confirmed: unstaged deletion of `plans/prompt82/conversation-2026-12-11-030429.txt` (not staged). Review outputs `adv_review_prompt18.md` / `prompt18_subq.md` are untracked. Localgate artifacts remain excluded.

## Step 1 — Test-only fix in `runtime/execb/lifecycle_compose_test.go`

No production code changes. Replace the two-mutex + slice-pointer design with one shared recorder:

- `eventRecorder{mu sync.Mutex; events []string}` with `record()` and `snapshot()` methods; the test hooks and `fakeRunner` both use the same recorder instance (delete `fakeRunner.mu` and `events *[]string`).
- Deterministic barrier, replacing the poll loop entirely:
  - `fakeRunner` gains `release chan struct{}` and `started chan struct{}`.
  - `Start`: block on `<-release`, then `record("runner-start")`, close `started`, then block on `ctx.Done()`.
  - Start hook: record `start-hook` → launch goroutine → record `runner-start-launched` → close `release` → return. This makes the current exact expected order `[start-hook, runner-start-launched, runner-start, stop-intake, runner-stop, pool-close]` (`:113`) genuinely deterministic — assertion strength unchanged; delete the 5s sleep-poll (`:93-103`); after `mgr.Start`, wait on `<-started` with a timeout only as a fail-fast guard against hangs (select/time.After → `t.Fatal`, not a retry/poll).
- Final event read uses `snapshot()` under the shared mutex. Pool-closed Ping assertion (`:122-127`) unchanged.

## Step 2 — Gates, in order

1. `gofmt -l` clean + `go vet ./execb/...` in `runtime/`.
2. Focused race leg: `TestLifecycleCompositionOrder` under `-race` against disposable PG18 using the runtime lane's own provisioner (`scripts/runtime/test-db.sh` pattern; it hardcodes `./...`, so if no single-package forwarding exists at execution, the focused evidence is the execb package line from the full-lane transcript — mechanism confirmed against `AGENTS_CONTAINER.md` before running, no hand-rolled containers).
3. Full `task runtime:test:db` to completion — must be green (this is the lane that failed). Report exact counts and transcript; verify container inventory empty afterward (`label=studio.devtest.managed=true`).
4. No `-count` inflation, no timeout increases, no skipped/weakened assertions. Runtime hermetic pin (63/261/6) should be unchanged since the test already exists; any shift gets curated deliberately and noted.

## Step 3 — Evidence, tracker, focused commit

- New evidence: `plans/evidence/v0-2-0-impl/g2-f01-lifecycle-race-v1.log` — base SHA, root cause, test-only diff summary, exact commands with exit codes/counts/transcripts, explicit "O-06 preserved unstaged" line. Corrects the earlier `g209d` PASS claim honestly.
- Tracker (`plans/miniapp-studio-v0.2.0/todo.md` + synced copies, byte-identical via diff): append activity entry — Prompt18 PASS WITH REMEDIATIONS, F-01 fixed, full lane green (counts), checkpoint now pending narrow re-review; add a carried-observations line mapping O-01 (broker hardening), O-02 (taxonomy decision), O-04 (G5-03/G5-07), O-05 (G3-08/G6), O-07 (G3-09 manifest); O-06 recorded as preserved-pending-intent. No card reopens.
- Commit with explicit pathspecs only: `runtime/execb/lifecycle_compose_test.go`, the evidence log, both in-repo tracker copies. Verify staged list excludes: O-06 deletion (stays unstaged, never restored), localgate artifacts, untracked review files. Message style: `fix(g2-09): deterministic lifecycle composition test (Prompt18 F-01)`.

## Step 4 — Narrow re-review, then stop

- Author `plans/prompt82/prompt19.md` scoped to F-01 only: verify fix diff is test-only, assertions unweakened, exact order now barrier-proven, reviewer freshly runs `task runtime:test:db` green, O-06 still preserved. Deliverable `adv_review_prompt19.md`. No repeat of Prompt18.
- Stop at that checkpoint (§6.4.4). If re-review APPROVE + lane green: integrated G2 stands approved under Prompt18 findings → submit exact range `ad00da3..HEAD` for owner publication assessment. Push only on explicit owner range approval; merge only on separate authorization; G3 starts after per owner sequence (note: this ordering — G3 after merge authorization — differs from §6.3 auto-resume; follow owner sequence unless owner says otherwise).
- Open item for owner decision before range freeze: intent for O-06 deletion, and whether untracked review docs (`adv_review_prompt18.md`, `prompt18_subq.md`) join the range.

**Assumption flagged:** focused-leg mechanics (Step 2.2) depend on lane tooling discovered at execution; everything else is fully determined. Switch to build mode and execute Steps 1–4.
