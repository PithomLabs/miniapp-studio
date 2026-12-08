# Execution Mandate: Push Miniapp Studio v0.1.0 Release Candidate to GitHub

**Authorization: GO — GitHub branch push only.**

## 1. Objective

Push the existing, verified Miniapp Studio v0.1.0 release-candidate commits to the appropriate GitHub remote branch.

This is an authorized GitHub push. It is NOT authorization to merge, tag, publish a GitHub Release, deploy, or declare v0.1.0 released.

Use the existing release-candidate history. Do not create new implementation commits or modify source code.

## 2. Establish the exact candidate before pushing

Inspect the actual repository state and establish:

- Current repository, branch and remote.
- Working-tree and index status.
- The canonical v0.1.0 release-closeout branch.
- The exact local commit intended for pushing.
- Its relationship to the integrated-gates candidate `1bad563`.
- The evidence-ledger commit `a239996`, which was reported as docs-only.
- Whether the local branch contains all required release evidence and whether the corresponding remote branch already exists.

Verify the actual commit ancestry and file changes. Do not assume that the reported commit hashes are sufficient evidence that the correct branch has been selected.

The qualifying evidence includes:

- T2-tools hosted: 25/25, fingerprint `7e11444`.
- T2-MCP hosted: 7/7, fingerprint `c2bb9f7`, with an empty code delta to the candidate.
- BUG-C: three sequential hosted greens, fingerprint `8750215`.
- Integrated release gates: eight PASS categories on candidate `1bad563`.
- Release ledger: `plans/evidence/v0.1-closeout/ledger-v1.md`.
- Integrated gate log: `plans/evidence/v0.1-closeout/v4-gates-v1.log`.

Confirm that the ledger and gate evidence are included in the branch being pushed.

## 3. Preserve user-owned working-tree changes

The following are explicitly protected:

- My `t2-run.sh` edits.
- `strix/vision` files.
- `version.txt`.
- All other unrelated dirty, staged, unstaged or untracked user-owned files.

Do not modify, overwrite, stage, commit, stash, reset, clean, discard or otherwise disturb these changes.

Never use `git add -A` or `git add .`.

If the working tree is dirty, do not attempt to make it clean. Use an isolated Git worktree or another safe method to inspect and push the already-committed candidate.

Only previously committed and verified candidate changes may be pushed.

## 4. Verify the GitHub destination

Identify the existing GitHub repository and the correct release-candidate branch.

Use the dedicated v0.1.0 closeout branch if repository history and release records confirm it is the canonical candidate branch.

If an existing PR corresponds to that branch, preserve its existing identity and configuration.

Do not push to `main` or another PR branch merely because it is available.

Before pushing:

1. Fetch remote references.
2. Compare the intended local branch with its remote counterpart.
3. Verify that the push is a normal fast-forward.
4. Inspect the complete commit range that would be introduced.
5. Confirm that no protected or unrelated changes are included.
6. Confirm that the candidate and evidence are the ones described above.

If the branch is divergent, the candidate cannot be established, unexpected commits are present, or the intended destination is ambiguous, STOP and report the blocker. Do not force-push or improvise another destination.

## 5. Perform the push

Once all checks pass:

- Push the existing candidate branch to its corresponding GitHub remote branch.
- Use a normal, non-force push.
- Push only the intended branch reference.
- Do not push tags.

Do not amend, rebase, reset, cherry-pick, squash or create commits to make the push succeed.

If GitHub authentication or authorization prevents the operation, report the exact blocker. Do not ask for credentials to be pasted into prompts, logs or source files.

## 6. Strictly prohibited actions

This authorization does NOT permit:

- Merging any pull request.
- Changing a PR from Draft to Ready.
- Changing PR base branches or protection settings.
- Creating or pushing release tags.
- Creating or publishing a GitHub Release.
- Deploying applications or infrastructure.
- Publishing packages or binaries.
- Changing version files.
- Modifying source code or release evidence.
- Resolving outstanding qualifications by editing the ledger.
- Triggering unrelated workflows or performing unrelated cleanup.

Do not broaden the scope of this mandate.

## 7. Preserve the release qualifications

The release candidate must continue to report these qualifications accurately:

- GitHub Actions CI result: UNPROVEN because repository-wide Actions activity has been silent since November 27 and cannot currently be triggered through workflow dispatch.
- Mom-n-Pop/T1 hosted Neon legs: stale; re-proof remains owner-terminal.
- Standalone shared-branch `dev:migrate`: UNRUN; owner-terminal due to shared-state mutation.

Do not turn these into PASS results or remove the qualifications.

## 8. Verify and report

After pushing:

1. Verify the remote branch's exact SHA using GitHub/remote-reference inspection.
2. Confirm that the pushed history contains the intended candidate and evidence-ledger commit.
3. Confirm that the push was fast-forward and did not rewrite remote history.
4. Confirm that no protected working-tree changes were modified or included.
5. Report the existing PR status without changing it.

Return a factual execution report containing:

- GitHub repository.
- Local source branch.
- Remote destination branch.
- Previous and resulting remote SHA.
- Exact pushed commit range.
- Confirmation of candidate `1bad563` and evidence-ledger inclusion.
- Push result and remote verification.
- Confirmation that protected user changes remain untouched.
- Existing PR status.
- All remaining release qualifications.

**Final boundary:** Report `RELEASE CANDIDATE PUSHED — AWAITING OWNER RELEASE DECISION`. Do not report `RELEASED`, `PUBLISHED`, `MERGED` or `DEPLOYED`.

The owner retains the separate decisions to merge, tag, publish and declare v0.1.0 released.

Proceed with the push only after the pre-push verification succeeds.