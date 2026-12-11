# Scoped Adversarial Re-Review — Prompt18 F-01 Only (Prompt19)

## 1. Review role

You are an independent senior Go reviewer. Conduct a skeptical, evidence-driven, **read-only** narrow re-review of ONLY the Prompt18 F-01 remediation (`adv_review_prompt18.md` §F-01: data race + scheduling-dependent ordering in `TestLifecycleCompositionOrder`). Do **not** repeat the integrated Prompt18 review; its ten closed areas and scoped dispositions stand unless the F-01 fix diff regresses them. Do not modify, fix, commit, or push anything. Follow `AGENTS_CONTAINER.md` for any containers (canonical lanes/labels, verified removal). Preserve the worktree exactly — including the unstaged O-06 deletion, which is not yours to touch.

## 2. Baseline (establish independently)

- Repo `PithomLabs/miniapp-studio`, worktree `/home/chaschel/Documents/go/worktrees/studio-v02-impl`, branch `vision/v02-impl`.
- Reported HEAD `804b08c`; fix range `a21bbe2..804b08c`:
  - `7693523` docs only: preserves `prompt18_subq.md`, `adv_review_prompt18.md`, `prompt18_plan_fix.md`.
  - `804b08c` fix: `runtime/execb/lifecycle_compose_test.go` (test-only), `plans/evidence/v0-2-0-impl/g2-f01-lifecycle-race-v1.log`, canonical tracker `plans/miniapp-studio-v0.2.0/todo.md`.
- Read `adv_review_prompt18.md` F-01 verbatim, `prompt18_plan_fix.md` (+ owner amendments recorded there/in the fix evidence), the `804b08c` diff, and `g2-f01-lifecycle-race-v1.log`. Note the tracker divergence is **intentional per owner amendment** (canonical tracker updated only; `plans/prompt82/todo.md` copy and main-worktree mirror not synced this commit) — do not flag it as drift, but do note it.

## 3. Scope (exactly F-01)

1. **Test-only diff:** `git diff a21bbe2..804b08c --name-only` must show no production-code changes (only the one `_test.go` plus docs/evidence/tracker). Any production lifecycle change (`t1/lifecycle`, `t1/httpbound`, `runtime/execb` non-test) reopens scope — call it out.
2. **Single-mutex discipline:** every access to the events slice (test hooks, `fakeRunner.Start/Stop`, test snapshots/prefix reads) goes through the one shared recorder mutex. No second mutex, no unsynchronized read (grep the file; check the pre-drain prefix snapshot path too).
3. **Barrier correctness:** `release` closed exactly once after `runner-start-launched` is recorded; `runner-start` recorded before `close(started)` in the same goroutine; test receives from `started` before asserting the prefix; no double-close or deadlock path (Start called once; Drain cancels intake ctx so Start returns). Verify the happens-before chain by reading, then by execution (§4).
4. **Assertion strength unchanged:** exact expected order `[start-hook runner-start-launched runner-start stop-intake runner-stop pool-close]` retained verbatim; no sleep-poll remains (grep `Sleep`); timeouts not inflated to conceal (the `started` wait timeout is fail-fast only); race detection not removed; pool-closed Ping assertion retained. The added pre-drain prefix assertion must not substitute for the full-order assertion.
5. **O-06 preserved:** `git status` still shows the unstaged deletion of `plans/prompt82/conversation-2026-12-11-030429.txt`, and `git show --name-only 804b08c` does not include it. Confirm untouched.
6. **Evidence honesty:** `g2-f01-lifecycle-race-v1.log` claims full-lane PASS at fix base `7693523` and explicitly labels the focused-invocation limitation (provisioner `scripts/runtime/test-db.sh:57` hardcodes `./...`; no supported single-test PG18 entry). Verify the limitation claim against the script/Taskfiles; the full-lane `runtime/execb` package result is the approved fallback — reject any presentation of it as a separate focused run.

Out of scope: re-auditing G2 broadly, O-01..O-07 dispositions (carried, non-blocking), hosted legs (owner-terminal).

## 4. Required gates (freshly executed by you; label exactly)

- `task runtime:test:db` — **must run to completion** under `-race`; report exit code, per-package results (especially `runtime/execb`), and confirm no `DATA RACE` / `TestLifecycleCompositionOrder` failure. A timeout is FAIL, not skip.
- `gofmt -l` on the test file + `go vet ./execb/...` (runtime module) — run fresh.
- Container inventory afterward per `AGENTS_CONTAINER.md` §8.3 (`label=studio.devtest.managed=true`): created/removed accounting, nothing newly orphaned.
- No carried result may be presented as newly observed; anything you do not run is NOT RUN with reason.

## 5. Deliverable

File `plans/prompt82/adv_review_prompt19.md` containing:

- **Review identity:** repo, branch, verified HEAD, range, worktree condition (incl. O-06), date, method.
- **Verdict:** `APPROVE` (F-01 closed; integrated-G2 may be accepted under Prompt18 findings, pending owner publication decision) / `PASS WITH REMEDIATIONS` (bounded, enumerated) / `F-01 OPEN`.
- **Per-check disposition:** §3 items 1–6 each CLOSED or OPEN with `file:line` evidence and, for OPEN, the concrete race/failure reproduced.
- **Gate results:** exact commands, PASS/FAIL/SKIP/NOT RUN/CARRIED labels, counts, transcript paths.

Judge by reproduced behavior, not log claims. Note: APPROVE here does **not** authorize push or merge — publication requires separate explicit owner approval of the exact range (AGENTS_DEVT.md §6), and the G3 start follows the owner's sequence after merge authorization.
