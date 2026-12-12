# Scoped Adversarial Re-Review — PR16 P1-a..d Remediation (Prompt35)

## 1. Review role

You are an independent senior reviewer. Conduct a skeptical, evidence-driven, **read-only** narrow re-review of ONLY the four PR #16 pre-merge corrections (P1-a target verification, P1-b typed not-found/fail-closed current-state reads, P1-c teardown listing/removal propagation, P1-d epoch-token fencing + atomic gate/swap). Accepted G3/G4/G5 work stands unless these commits regress it. Do not modify, fix, commit, or push. Follow `AGENTS_CONTAINER.md`. Preserve the worktree exactly, including preserved dirt (`AGENTS_CONTAINER.md`, `cmd/studio/devtestreap*`, `scripts/runtime/test-db.sh` modified; untracked owner artifacts incl. reviews/prompts/posts; localgate artifacts excluded).

## 2. Baseline (establish independently)

- Repo `PithomLabs/miniapp-studio`, worktree `/home/chaschel/Documents/go/worktrees/studio-v02-impl`, branch `vision/v02-impl` (local ahead of PR #16 head `1aed13e` by the remediation commits; establish exact HEAD/range yourself).
- Range `1aed13e..HEAD`: `0fe90c0` P1-a, `b134e61` P1-b, `9cb3659` P1-c, `87e7d4e` P1-d, + evidence/tracker + this prompt's commission commit.
- Read the PR #16 review findings (owner message: P1-a/b/c + fencing proof), `plans/evidence/v0-2-0-impl/g4-pr16-remediation-v1.log`, and the four diffs.

## 3. Scope (exactly the four corrections — try to break each)

1. **P1-a target:** `verifyRecordAt` must refuse on target mismatch alone (all other fields equal), in both directions (want-side and on-disk tamper). Probe: empty target on either side, whitespace/case variants — must not pass by accident.
2. **P1-b not-found discipline:** only positively-established `fs.ErrNotExist` counts as absence. Probe: generic ReadLink error, permission error, transient error, dangling link (record missing), malformed record — rollout must fail closed with current untouched in every case; first-deploy (positively absent) still proceeds. Scrutinize the SpriteBackend stderr classifier for over/under-matching and the SpriteDouble wrapping fidelity.
3. **P1-c teardown proof:** injected listing failures at releases root AND nested directories must propagate (no `destruction-proven` event, no receipt); removal failures (incl. empty-dir removal) propagate unless not-found. A proof after successful teardown must still pass. Try to construct a false-proof path (deleted-between-list-and-remove races are out of scope unless deterministically demonstrable in-process).
4. **P1-d fencing invariants:** (i) epoch monotonic — rollback to the same release must NOT resurrect pre-switch tokens (ABA probe); (ii) commit-boundary enforcement — admitted-then-paused work cannot commit after Switch, deterministically (barrier-based, no sleeps); (iii) nil gate refused in Rollout and Rollback before writes; (iv) drain-timeout with outstanding tokens fences via epoch switch and proceeds only then; drain-timeout with naked inflight (no tokens) fails closed unswitched; (v) gate/symlink transition: swap failure restores gate+link verified (healthy error, not unhealthy); corrupted-link/restore-verification failure yields errDeploymentUnhealthy and gate left fenced — never a false clean rollback. Probe ordering windows (switch-before-swap gap) for callback admission during transition.

Out of scope: repeating Prompt25/27/30/32/34, G6 readiness, charter/TB approvals, hosted ops.

## 4. Required gates (freshly executed by you; label exactly)

- `go test ./deploy/ -count=1` — must pass.
- `task framework:check` — must run to completion EXIT 0 (author's run at remediation tree claimed EXIT 0, transcript `localgate-20261212T025505Z-p2862010`; reproduce, do not carry).
- Container inventory afterward: empty or accounted.
- Anything not run is NOT RUN with reason.

## 5. Deliverable

File `plans/prompt82/adv_review_prompt35.md` containing:

- **Review identity:** verified HEAD, range, worktree condition, date, method.
- **Verdict:** `APPROVE` (P1-a..d closed; PR #16 mergeable pending owner decision) / `PASS WITH REMEDIATIONS` (bounded, enumerated) / `OPEN` (with reproduced evasion).
- **Per-finding disposition:** P1-a, P1-b, P1-c, P1-d each CLOSED or OPEN with `file:line` evidence and, for OPEN, the concrete evasion reproduced.
- **Gate results:** exact commands, labels, counts, transcripts.

Judge by reproduced behavior, not log claims. APPROVE does not authorize merging PR #16, pushing, charter/TB-v2 approval, hosted operations, or release.
