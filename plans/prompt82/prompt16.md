# Prompt16 — Fix R15-01 and Publish Reviewed Work to GitHub

## 1. Authorization

The owner explicitly authorizes:

1. Fixing R15-01 from the approved Prompt15 adversarial review.
2. Adding a regression test proving that the catalog gate rejects an improperly widened `sweep_select` policy.
3. Updating the canonical tracker and versioned evidence.
4. Committing the fix.
5. Pushing the complete approved implementation history to `origin/vision/v02-impl`.

This is a narrowly authorized publication operation following the independently approved Prompt15 review. No additional broad adversarial review is required.

Do not interpret this authorization as permission to merge, release, deploy, force-push, or modify live infrastructure.

## 2. Canonical worktree

Use only:

`/home/chaschel/Documents/go/worktrees/studio-v02-impl`

The canonical tracker is now inside this worktree:

`plans/miniapp-studio-v0.2.0/todo.md`

`plans/miniapp-studio-v0.2.0/todo_plan.md`

Do not access or update the former main worktree. Do not create a second tracker.

First verify both tracker files exist and inspect their current state.

## 3. Establish the publication baseline

Before changing anything, independently establish:

- Repository root and origin URL.
- Current branch; expected `vision/v02-impl`.
- Current HEAD and ancestry.
- Whether the Prompt15-reviewed commit history is present.
- Current index and worktree state.
- Existing remote branch `origin/vision/v02-impl`, if it exists.
- Whether the remote is behind, equal to, or ahead of the local branch.

The Prompt15 independent review approved the implementation through the reviewed range ending at `dd58506`, with review evidence committed at `7fe1450`.

Preserve unrelated dirty files and untracked inputs. Do not discard or overwrite existing work.

If additional unreviewed implementation commits exist beyond the approved range, do not silently include them in the push. Report the exact divergence and stop before publication.

## 4. Fix R15-01 — exact sweep-owner policy pin

The Prompt15 reviewer identified this issue in `runtime/rls_catalog_test.go`:

The `sweep_select` policy role assertion currently uses a substring check for `miniapp_sweep_owner`. This could allow a widened role list containing both `miniapp_sweep_owner` and `studio_app` to pass the catalog test.

### Required correction

Make the catalog assertion require exactly the intended sweep-owner role.

Prefer inspecting the normalized PostgreSQL policy role set using catalog data rather than relying on textual ordering or fragile string formatting.

The required invariant is:

- Exactly one intended role: `miniapp_sweep_owner`.
- No `studio_app`.
- No PUBLIC role.
- No additional unexpected role.
- Any missing or widened role set fails the catalog gate.

Preserve the intended `SELECT` command and all existing policy-body requirements.

### Regression tests

Extend the catalog mutation tests to prove that:

1. The canonical policy passes.
2. Removing `miniapp_sweep_owner` fails.
3. Adding `studio_app` to the role list fails.
4. Adding an unexpected role fails.
5. Any PUBLIC widening fails.
6. Existing tenant-policy weakening tests remain green.

Use an isolated disposable PG18 test database or transaction-safe mutation setup. Never mutate a shared or hosted database.

Do not weaken RLS policies or the production role contract to accommodate tests.

## 5. Verification

Run the focused catalog tests and the relevant pinned gates.

At minimum:

- `task runtime:test:db`
- Relevant catalog mutation tests, including the new role-widening case.
- `task dev:test` if required by the repository's gate dependencies or test-count changes.
- `git diff --check`

Record exact commands, results, counts and transcript paths.

Use honest classifications: PASS, FAIL, SKIP, NOT RUN, or CARRIED.

The previous Prompt15 review's successful results remain valid for its reviewed commit range, but do not represent the new R15-01 fix as tested until the new tests execute.

## 6. Tracker and evidence

Update the canonical tracker:

- R15-01: CLOSED after the regression tests pass.
- Prompt15 checkpoint: retain its approved disposition.
- Forced RLS review: APPROVED, with R15-01 now closed.
- G2-06 status: reflect its actual remaining policy-v2 documentation and owner-controlled hosted work.
- G2-07: preserve its existing autonomous progression status.

Create a versioned evidence log under:

`plans/evidence/v0-2-0-impl/`

Record:
- R15-01 root cause.
- Exact source changes.
- Regression cases.
- Test commands and results.
- Commit SHA.

Do not rewrite previous evidence or historical review reports.

## 7. Commit

Create one focused commit for R15-01 and its tests, tracker update, and evidence.

Use the repository's commit conventions.

Before committing:
- Review the complete staged diff.
- Confirm no secrets or credentials are staged.
- Confirm no unrelated dirty files are included.
- Confirm only intended files are staged.

Do not amend previous commits or rewrite history.

## 8. Push to GitHub — explicitly authorized

After the R15-01 commit and verification succeed:

1. Fetch the current remote branch state.
2. Confirm local `vision/v02-impl` contains the full Prompt15-approved history plus the R15-01 fix.
3. Confirm that pushing is a normal fast-forward.
4. Confirm no unexpected commits would be published.
5. Push to exactly:

`origin/vision/v02-impl`

If the remote branch does not exist, create it using the same branch name.

If the remote contains commits absent locally, or the push would require force, STOP and report the divergence. Never force-push or rewrite remote history.

Do not push to `main` or any other branch.

Do not merge a PR, create a release tag, deploy, or perform hosted Neon/Fly operations.

## 9. Final report

Report:

- Canonical worktree and branch.
- Initial and final HEAD.
- R15-01 source changes and regression evidence.
- Commit SHA.
- All gates executed with honest results.
- Remote branch and pushed commit range.
- Whether the push succeeded.
- Confirmation that unrelated worktree files remained untouched.
- Remaining G2-06 owner-controlled work and the next V3 implementation card.

## 10. Continue autonomous execution

After successful publication, resume the standing V3 execution mandate.

Proceed with G2-07, G2-08, G2-09 and subsequent approved work according to dependencies.

Future commits remain local until their designated adversarial reviews are approved by the owner through ChatGPT. Push authorization in this prompt is limited to the current approved history and the R15-01 fix.

**Execute now. Do not stop for another routine confirmation.**