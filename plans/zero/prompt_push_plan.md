# Implementation plan: push v0.1.0 release candidate (prompt_push.md)

PLAN ONLY — no push performed under this plan. Execution needs owner GO.

## Grounded preconditions (read-only, verified at plan time)

- Repo: `PithomLabs/miniapp-studio`, branch `release-v0.1.0-closeout`.
- Local HEAD = remote HEAD = `a239996` (ledger filing). Remote already
  contains every cited commit; expect the push step to verify in-sync
  (a no-op `git push` confirms, never force).
- Candidate `1bad563` is an ancestor of HEAD; evidence-ledger commit
  `a239996` is HEAD itself. Docs-only delta between them (verified
  during V4 filing).
- Worktree dirty, all protected: `scripts/mcp/t2-run.sh` (modified,
  owner's), untracked `strix.md`, `strix_review.md`, `vision.md`,
  `version.txt`, one stale localgate dir, plus `prompt_push.md` itself.
- No PR corresponds to `release-v0.1.0-closeout`. PR #3
  (`testing-overhaul-p7`, Draft) is the only open PR — unrelated to
  this push; the V5 follow-on draft PR is a separate future item.

## Phase P0 — Establish the candidate (read-only)

1. Reconfirm repo/remote/branch (`git remote -v`, `branch
   --show-current`).
2. Snapshot worktree status (`git status --short`, full output —
   untracked included) as the before-state for the §4 protected
   comparison.
3. Verify ancestry: `1bad563` ancestor of HEAD; `a239996` == HEAD;
   list `1bad563..HEAD` (expect docs/evidence-only).
4. Verify cited evidence files exist on the branch at HEAD:
   `t2-tools-hosted-v2.log`, `t2-mcp-hosted-v1.log`,
   `sb5-r10-kernel-v24/25/26.log`, `ledger-v1.md`,
   `v4-gates-v1.log` (via `git show HEAD:<path>`, never worktree).
5. STOP if: HEAD moved unexpectedly, ancestry fails, or any cited
   file is missing at HEAD.

## Phase P1 — Verify the destination (read-only)

1. `git fetch -q origin release-v0.1.0-closeout` (+ prune check).
2. `git ls-remote origin release-v0.1.0-closeout`; compare with
   local HEAD. EXPECTED: equal (`a239996`).
3. If equal: no new commits to introduce — record "already in
   sync", skip to P3 verification (a confirmatory no-op push is
   still executed in P2 for the record).
4. If remote behind: verify fast-forward (`merge-base
   --is-ancestor <remote> HEAD`), inspect the full
   `<remote>..HEAD` range (log + diffstat), confirm zero
   protected/unrelated content and zero non-fast-forward need.
5. If remote ahead/divergent/ambiguous: STOP, report blocker. No
   force-push, no alternate destination, no history surgery.

## Phase P2 — Push (single state-changing step)

Preconditions: P0+P1 green, worktree before-state preserved
(re-check `git status` — the peer/owner may have touched the tree
since P0; any NEW dirt does not block but must be recorded as
still-untouched afterwards).

1. `git push origin release-v0.1.0-closeout` (bare branch push —
   no `--force`, no `--tags`, no `--all`, single ref).
2. If in-sync (expected): push reports up-to-date; record output.
3. If auth fails: STOP, report exact error; never handle
   credentials beyond the existing `gh`/credential-helper setup.

## Phase P3 — Verify and report (read-only + report)

1. Re-read remote SHA via `git ls-remote`; must equal local HEAD.
2. Confirm pushed history contains `1bad563` and `a239996`
   (`git branch -r --contains`, or `merge-base --is-ancestor`
   against the fetched remote ref).
3. Confirm fast-forward-only (before-SHA ancestor of after-SHA;
   in the in-sync case both equal `a239996` — trivially holds).
4. Re-run full `git status`; diff against the P0 before-state —
   must be IDENTICAL (protected files untouched, nothing staged).
5. `gh pr list` status (expect: no PR for the closeout branch;
   PR #3 Draft untouched) — read-only, change nothing.
6. Deliver the §8 factual report (repo, branches, before/after
   SHAs, pushed range — possibly empty, candidate + ledger
   confirmation, push result, untouched-confirmation, PR status,
   all three §7 qualifications restated verbatim).
7. Final line: `RELEASE CANDIDATE PUSHED — AWAITING OWNER
   RELEASE DECISION`. Never `RELEASED`/`PUBLISHED`/`MERGED`/
   `DEPLOYED`.

## Boundaries (hard stops, any phase)

- Never `git add` anything (no `-A`/`.`/paths), never stash/reset/
  clean/checkout/amend/rebase/cherry-pick; never touch `t2-run.sh`,
  strix/vision/version.txt, or any dirty/untracked file.
- Never push `main`, tags, or any other ref. Never force-push.
- Never merge PRs, change PR state/base, create tags/releases,
  deploy, or edit code/evidence/ledger/plan files.
- Qualifications (§7) restated, never upgraded: CI result
  UNPROVEN, mom-n-pop/T1 Neon stale (owner-terminal), shared
  `dev:migrate` UNRUN.
- Any divergence, unexpected commit, auth failure, or ambiguity:
  STOP and report. No improvisation.

## Worktree note

The mandate's isolated-worktree option is unnecessary here: every
step above is read-only except the single bare push, which does
not consult or alter the worktree. If the owner prefers physical
isolation regardless, P0–P3 can run from a `/tmp` clone at the
verified HEAD instead — same checks, same report.
