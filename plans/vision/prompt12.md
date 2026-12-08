The prompt below authorizes the agent to finish the remaining autonomous verification, reconcile the canonical tracker, publish any missing evidence, and leave every credential-, approval-, or production-dependent action explicitly assigned to you.

# Miniapp Studio v2.2 — Post-G3B/G4 Closeout and Owner-Gate Reconciliation

## Role and mandate

Act as the senior implementation engineer and release-evidence custodian for `PithomLabs/miniapp-studio`.

Proceed autonomously. Do not ask for confirmation or repeat questions already answered. Complete all work within existing authorization. Preserve the architecture and frozen contracts.

Execution branch: `vision-v2.2`.

Known remote head: `164d962` (G3B/G4 delivery). Verify the actual remote HEAD before acting.

The objective is to close the remaining agent-owned verification and evidence-linkage work, reconcile `plans/vision/todo.md`, and make every genuinely owner-dependent action explicit in the tracker.

## 1. Preserve and establish the baseline

Inspect the current branch, worktree, remote, latest commits, and all relevant changes.

Do not stash, reset, clean, overwrite, or otherwise disturb pre-existing owner or peer work.

Use an isolated clean checkout/worktree at the verified remote HEAD for clean-checkout verification. Do not modify peer-owned or owner-owned files to make a gate pass.

Preserve all existing evidence. Evidence logs are append-only; create new versioned evidence where necessary.

## 2. Complete G3B/G4 verification

Inspect and verify:

- `scripts/ci/hermetic-gate.sh`
- Its exact skip allowlist and `skipcheck.py`
- `Taskfile.release.yml`
- `scripts/release/gates.sh`
- `scripts/release/ci-parity.sh`
- `.github/workflows/ci.yml`
- `plans/evidence/vision/g3b-g4-gate-v1.log`

Run the following in the clean checkout:

1. `task release:gates:hermetic`
2. `task release:gates:ci-parity`
3. `task release:gates:db` using the approved local PostgreSQL 18 gate.

Capture complete transcripts, machine-readable counts, endpoint identity, commit SHA, and exit codes.

Verify the exact skip allowlist in both directions: every observed skip is classified and no stale allowlist entry remains.

A database test that skips is never a database PASS. A hermetic PASS is not a DB PASS.

The previously reported dirty-worktree failure in `store TestNoProdDbenvImport` must be investigated by comparing the clean checkout with the peer's uncommitted `cmd/studio/devseedui.go`. Do not edit that peer-owned file. If the clean checkout passes, document the distinction and retain the original failure as historical evidence.

If a clean-checkout gate fails, investigate and fix only agent-owned, authorized causes. Do not weaken tests, broaden skip allowances, or suppress failures.

Do not add PostgreSQL provisioning to GitHub Actions. Preserve the T1 notice and Fly-native CI direction under T2/ADR-007. Do not claim hosted CI is green without a real successful hosted run.

## 3. Close W4 evidence linkage

The owner has accepted the W4 evidence linkage.

Verify that the following six remote bundles are present and internally consistent:

- `localgate-20261207T154100Z-p511351`
- `localgate-20261207T154121Z-p512268`
- `localgate-20261207T154131Z-p513046`
- `localgate-20261207T154141Z-p513812`
- `localgate-20261207T154151Z-p514586`
- `localgate-20261207T154252Z-p515391`

Each bundle must retain its `proof.json` and `go-test.jsonl`.

Preserve the recorded provenance: base `d8dc089`, dirty worktree, and the shared source fingerprint. Do not represent these historical runs as clean-checkout runs.

Update the W4 item in `plans/vision/todo.md` to reflect accepted evidence linkage and completed authorized implementation. Explicitly record that F5 canonicalization was skipped under the existing owner condition; do not claim it was implemented.

Link the W4 report and all six evidence bundles. Record the owner's acceptance dated 2026-12-08 in the append-only activity log.

## 4. Reconcile G3B/G4 tracker status

Update the canonical tracker based on observed results, not the supplied implementation summary alone.

Separate:

- Implementation complete and pushed.
- Clean-checkout hermetic verification.
- Local PostgreSQL DB verification.
- Hosted Fly-native CI verification.

Do not close a verification item until its evidence exists and supports the exact claim.

Record commits `8426440` and `164d962`, the G3B/G4 evidence log, and the actual gate results.

Keep the following statuses distinct:

- PASS
- BLOCKED
- NOT RUN
- OWNER TODO

## 5. Create an explicit owner-action register

Inspect the current plans, ADRs, migration headers, and runbooks. Add or reconcile owner-tagged TODO items in the canonical tracker for every action that cannot be performed without human authorization, credentials, or production access.

At minimum, account for:

**OD-2 — Tier-2 credential exposure decision.** Owner must explicitly accept or decline the documented exposure risks. Do not infer consent.

**OD-5 — Fly Machines live proof.** Owner-terminal execution of the existing `task od5:prove` procedure. No live Fly provisioning by the agent.

**Migration 000062 on shared Neon.** Still UNVERIFIED. Record the safe pre-application sequence from the 000065 migration header: verify migration state, apply 000064 where required, inspect existing tenant chains, then apply 000065 only after successful checks. Stop on any fork or ambiguity. Do not touch shared Neon.

**W9 audit continuity.** Record the unresolved owner acceptance decision: how hash-chained audit events and their continuity are handled across future promotion. The promotion allowlist currently excludes `app.audit_events`. Do not invent a transfer or anchoring policy.

**W10 deployment.** Remain dependency-gated. Do not implement, provision, or deploy until every existing prerequisite is proven and the required owner decisions are satisfied.

**Hosted CI.** Record Fly-native CI proof as NOT RUN. Identify any genuine owner-controlled prerequisite from the existing T2/ADR-007 plan. Do not invent a credential requirement or enable a different hosting posture.

Preserve all existing unrelated owner TODOs. Each new owner item must state the exact decision/action, why the agent cannot perform it, and the existing runbook or evidence path.

## 6. Evidence and publication

Create a versioned closeout evidence report under `plans/evidence/vision/`.

Include:

- Target commit SHA and worktree provenance.
- Commands executed and their exit codes.
- PASS/FAIL/SKIP counts.
- Exact allowed skip reasons.
- Links to transcripts and machine-readable proof.
- Clean-checkout comparison for the `devseedui.go` incident.
- W4 evidence-linkage acceptance.
- Every outstanding owner TODO and its dependency.
- Honest NOT RUN / UNPROVEN statuses.

Update `plans/vision/todo.md` in the same change.

Commit and push only these authorized closeout changes to `vision-v2.2`. Verify the resulting remote HEAD and fetch the committed tracker/report back to confirm they are present.

If GitHub write access is unavailable, preserve changes in the existing checkout without disturbing other work, and report the exact blocker. Never claim a push succeeded without remote verification.

## 7. Hard boundaries

- No shared-Neon or production mutations.
- No OD-5 live Fly proof on the agent's authority.
- No OD-2 risk acceptance.
- No W10 deployment.
- No weakening of audit-chain verification or DB tests.
- No expansion of skip allowances to make gates green.
- No changes to peer-owned files.
- No reopening frozen architecture or settled W8/W9 mechanics.
- No hosted PostgreSQL provisioning in GitHub Actions.
- No false PASS or implied completion from skipped tests.

## 8. Completion criteria

Finish all authorized autonomous work in this execution.

The final response must state:

1. What was verified and what passed.
2. What was fixed, committed, and remotely confirmed.
3. Whether W4 evidence linkage and its tracker checkbox are closed.
4. Exact clean-checkout hermetic and local DB gate outcomes.
5. Every remaining owner TODO, with its reason and evidence/runbook reference.
6. Any structural blocker that genuinely prevents further authorized work.

Do not ask the owner to perform work that the agent can complete autonomously. Leave only genuinely human-dependent actions assigned to the owner.

Separate agent actions from owner TODOsAdd explicit no-commit decision rules