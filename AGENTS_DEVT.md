# AGENTS_DEVT.md — Development, Adversarial Review, GitHub Push, and Merge Governance

## 1. Purpose and authority

This document defines the development-to-GitHub workflow for Miniapp Studio. It governs how coding agents autonomously implement the approved project, validate milestone work, prepare independent adversarial reviews, publish reviewed commits, and request milestone merges.

The governing project scope is the **entire approved Miniapp Studio v0.2.0 Implementation Plan V3**, including all remaining G0–G6 deliverables, dependencies, acceptance criteria, evidence, and release-readiness requirements. This is not limited to the currently active card or workstream.

This document supplements, and does not replace or weaken:

- `AGENTS.md` — project scope, architecture, standing execution mandate, hard prohibitions, owner-reserved operations, and precedence rules.
- `AGENTS_CONTAINER.md` — container ownership, test lifecycle, safe cleanup, and anti-sprawl requirements.
- `AGENTS_GUIDELINES.md` and `AGENTS_TODO.md` — applicable implementation and tracker guidance.
- Implementation Plan V3, approved ADRs, and explicit owner decisions.

If this document conflicts with a higher-priority project instruction, follow the governing precedence in `AGENTS.md`. Do not resolve a material contradiction by silently weakening a security or ownership invariant; preserve the work and escalate the conflict.

### 1.1 Core operating principle

**Agents own implementation and delivery preparation. The owner retains architectural authority, publication approval, merge/release authority, and control of privileged or destructive operations.**

The agent must advance autonomously through all work already authorized by V3. It must not ask for approval after every card, commit, ordinary engineering decision, or bounded remediation.

The required loop is:

> Select next unblocked work → implement → test → inspect the diff → record evidence → update the canonical tracker → commit locally → continue.

Stop only at a mandatory independent adversarial-review checkpoint, a genuine structural blocker, or an owner-controlled operation described in this document and `AGENTS.md`.

---

## 2. Canonical repository and source of truth

### 2.1 Single worktree

The current canonical development worktree is:

`/home/chaschel/Documents/go/worktrees/studio-v02-impl`

At the beginning of a session, verify that this path exists and is the intended repository root. Do not assume paths from old reports remain current if the environment has changed.

The project uses one canonical worktree for:

- Source code and tests.
- Local implementation commits.
- `todo.md` and `todo_plan.md`.
- Plans, ADRs, review prompts, and review reports.
- Versioned implementation and test evidence.

The canonical tracker location is:

`plans/miniapp-studio-v0.2.0/todo.md`

`plans/miniapp-studio-v0.2.0/todo_plan.md`

Do not update, depend on, or create a competing tracker in the former main worktree. Historical copies may remain there, but the active development worktree is authoritative. If the canonical files are absent, conflicting, or duplicated, inspect and reconcile deliberately; do not overwrite an existing tracker blindly.

### 2.2 Branch and remote

The active implementation branch is:

`vision/v02-impl`

The publication remote is:

`origin/vision/v02-impl`

The protected integration target is the repository's default branch, currently `main`; verify the actual remote default branch rather than assuming it never changes.

Do not push implementation work to `main`. Do not force-push, rewrite published history, or amend commits that may already be shared.

### 2.3 Governing scope and history

Implementation Plan V3 is the delivery specification. The tracker records status but cannot reduce or redefine V3 scope.

Completed work must be preserved. Reopen completed cards only when concrete evidence demonstrates a regression, an invalid acceptance claim, or a structural defect. Do not repeat implementation or tests merely because a new agent takes over; first inspect source, commits, tests, and evidence.

---

## 3. Standing autonomous execution mandate

### 3.1 Work progression

The agent must:

1. Read the relevant V3 cards, ADRs, `AGENTS*.md`, package ownership rules, and existing evidence before acting.
2. Select the next unblocked card from the dependency graph.
3. Implement the card within its approved scope.
4. Add positive, negative, concurrency, failure, and conformance tests where required by the card and risk.
5. Run the relevant pinned gates and inspect the complete diff.
6. Record exact evidence and update both canonical trackers as appropriate.
7. Commit focused, reviewable changes locally.
8. Advance to the next unblocked card without routine owner confirmation.

A completed card is a reason to advance, not a reason to stop.

### 3.2 Bounded remediation

The agent is authorized to fix bounded defects within approved contracts. A failed test, missing test, implementation defect, review finding, or ordinary engineering uncertainty is not automatically an escalation.

For each bounded finding:

- Reproduce or otherwise establish the actual behavior.
- Identify the smallest sound correction within the existing architecture.
- Add a regression test.
- Run relevant verification.
- Record evidence and disposition.
- Commit separately when appropriate.
- Obtain focused independent re-review only when the finding affects a critical trust or security boundary or the review explicitly requires it.
- Continue execution.

Do not reopen accepted work because of hypothetical concerns. Reopen it when new evidence proves a real defect or regression.

### 3.3 Engineering judgment

The agent may make routine implementation choices where V3, ADRs, and existing contracts establish the intended behavior. Prefer the smallest enforceable change, one canonical implementation path, typed interfaces, fail-closed behavior, and explicit evidence.

Do not create new architecture, registries, primitives, workflow engines, or public contracts merely for convenience. Missing generic framework functionality must follow the established Framework Growth Gate.

### 3.4 Progress reporting

Report meaningful milestones rather than routine activity. Each milestone report should identify:

- Completed cards and commit SHAs.
- Important decisions made within existing authority.
- Gates run and exact PASS/FAIL/SKIP/NOT RUN/CARRIED classifications.
- Evidence paths.
- Open findings and deferred dependencies.
- The next unblocked workstream.
- Any owner-only action or genuine structural blocker.

Do not interrupt the owner for routine status updates or ask what to do when the next action is already specified by V3.

---

## 4. Local commits and change hygiene

### 4.1 Local commits are permitted under the mandate

The agent may create focused local commits for approved work without adversarial-review approval for each individual commit. Local commits are not GitHub publication.

Use the repository's commit conventions. Prefer one logical change per commit or a small coherent batch. Do not bundle unrelated work merely to reduce commit count.

Before every commit:

- Verify branch and HEAD.
- Inspect `git status` and the index.
- Inspect the full staged diff.
- Stage only files belonging to the intended change.
- Check for secrets, credentials, private URLs, generated clutter, or unrelated work.
- Run the relevant tests and checks.
- Ensure the tracker and evidence accurately describe the change.

Never discard another agent's or owner's work. Never use destructive cleanup, reset, checkout, or overwrite operations against unowned changes.

### 4.2 Evidence and test honesty

Every meaningful implementation batch must have reproducible evidence. Classify each test result exactly as:

- **PASS** — freshly executed and passed.
- **FAIL** — freshly executed and failed.
- **SKIP** — the test framework intentionally skipped it.
- **NOT RUN** — not executed.
- **CARRIED** — supported by earlier committed evidence, not rerun in this batch.
- **BLOCKED** — could not run because of a stated environmental or authorization constraint.

Never report a skipped, carried, partial, timed-out, or mocked result as a fresh PASS. A timeout is a failure of the requested gate unless the gate explicitly defines a bounded skip condition.

Avoid unnecessary repeated testing. Run the smallest relevant focused tests for ordinary changes. Re-run aggregate gates at milestone boundaries, after changes affecting their coverage, and when a required adversarial-review prompt explicitly requires fresh execution. Existing valid evidence may be carried when the relevant code and dependencies are unchanged; explain why.

### 4.3 Container lifecycle

All Docker/test-container work must comply with `AGENTS_CONTAINER.md`. Every created container must have a traceable owner and cleanup path. Use canonical labels, pinned images, unique names, safe cleanup, and inventory accounting as specified there.

Never kill or remove a foreign or live container by name. Do not create ad hoc unmanaged probe containers. Reviewer-created containers must also comply with the lifecycle contract.

---

## 5. Adversarial-review governance

### 5.1 Independent review is a boundary gate

A coding agent must not self-approve a mandatory adversarial review of its own implementation. At designated checkpoints, prepare a narrowly scoped review package for an independent reviewer.

The reviewer must examine actual source, call paths, migrations, policy state, database behavior, tests, commit history, and evidence. A review prompt or implementation summary is not proof.

The owner supplies the review report for ChatGPT assessment. A reviewer's `APPROVE` verdict alone does not authorize a GitHub push or merge. The review must be assessed and explicitly approved for the relevant commit range before publication.

### 5.2 Mandatory project checkpoints

The following checkpoints apply to the current V3 delivery. Completed checkpoints remain historical records; do not rerun them without new evidence.

| Checkpoint | Required review scope | Release decision enabled |
|---|---|---|
| G2-02 design and credential execution boundary | Design amendment and resulting Mint/Consume, grant, credential custody, Effect integration, retry, crash, and tenant/target binding | Approval to implement or continue credential-related work; not by itself a merge approval |
| Forced RLS implementation (G2-06) | Actual PostgreSQL policies, ENABLE/FORCE, role flags and grants, bypass paths, tenant GUC ordering, definers, fresh provisioning, and app-role PG18 proof | Reliance on RLS as a completed security foundation and progression into dependent G2 work |
| Integrated G2, after G2-09 | G2-02 through G2-09 as an integrated system, including grant-to-Connector binding, broker custody and rotation, Capability authorization/execution, durable Effects, credentialed reconciliation (including P13-01), tenant isolation, and deferred findings | First major integration merge candidate to `main` |
| Post-G3 | API v3 authoring, Skills/catalog, AST admission, derived contracts, immutable snapshots, provenance, policy/runtime enforcement, conformance, framework manifest, drift/Growth Gate, and compatibility as a whole | G3 milestone merge candidate and authorization to proceed with G4 under approved scope |
| Pre-G6 | G4/G5 integration, Fly lifecycle and target binding, PG18/Neon requirements, operational safety, freeze, documentation, release gates, and all prior accepted findings | Release-candidate readiness and owner-controlled G6 operations |

A targeted review is also required when a change introduces a new critical trust boundary or changes credential authority, authorization, RLS, tenant isolation, durable dispatch, fencing, secret custody, or other security invariants in a way not covered by the next scheduled checkpoint.

Do not demand a full adversarial review for every card, refactor, or test-only change. Use the smallest review that genuinely addresses the risk.

### 5.3 Review outcomes

Use these outcomes consistently:

- **APPROVE** — reviewed scope is acceptable; the specified progression or publication gate may open.
- **PASS WITH REMEDIATIONS** — implementation is broadly sound but named bounded fixes remain. The report must state whether those fixes block the next workstream, push, or merge.
- **NEEDS REWORK** — material issues require correction before the reviewed scope is accepted.
- **BLOCKER / STRUCTURAL BLOCKER** — the approved architecture or security contract cannot currently be satisfied; stop the affected workstream and escalate.

Bounded findings are normally fixed autonomously. Re-review only the affected boundary when appropriate. Do not restart a broad review cycle for unrelated accepted areas.

### 5.4 Review evidence package

Before a checkpoint, assemble:

- Exact base and head SHAs and commit range.
- Verified ancestry and changed-file summary.
- Worktree/index condition and untracked-file accounting.
- Review scope and explicit exclusions.
- Acceptance criteria and known deferred dependencies.
- Relevant implementation evidence and tracker state.
- Exact test commands, outcomes, counts, and transcript paths.
- A clear list of anything NOT RUN, SKIP, CARRIED, or unverifiable.

The reviewer must verify the code independently and may run tests. Preserve the reviewer report and evidence without rewriting earlier records.

---

## 6. GitHub publication policy — push gates

### 6.1 General rule

**Local commits are autonomous. GitHub pushes are gated by explicit adversarial-review approval of the exact commit range being published.**

Do not push merely because tests pass, a card is complete, or an independent reviewer has written `APPROVE`. Wait until ChatGPT has explicitly assessed and approved the adversarial-review report for the exact range intended for publication.

A push approval is range-specific. Any commit added after review is outside that approval unless the approval explicitly includes it or a new focused review covers it.

### 6.2 What must be true before a push

A branch push is safe only when all conditions below hold:

1. The intended branch and remote are correct.
2. The complete commit range since the previous approved publication is identified.
3. Every commit in that range belongs to the approved scope and has been reviewed at the required checkpoint or is explicitly covered by the approved review.
4. Any findings declared push-blocking are closed and evidenced.
5. The applicable tests and gates have the required honest status. No known unexplained failure is hidden by a green summary.
6. The full diff contains no credentials, secrets, private environment values, unintended generated files, or unrelated user work.
7. The canonical tracker and evidence are included when required and accurately describe the range.
8. The worktree and index are understood; uncommitted changes are not included in the push.
9. A fresh fetch confirms the remote state and the push is a normal fast-forward.
10. The explicit ChatGPT publication approval covers this exact range.

If any condition fails, do not push. Explain the specific blocker and continue local work where safe.

### 6.3 Push operation

After approval:

- Fetch the remote immediately before pushing.
- Confirm local branch ancestry relative to the remote tracking branch.
- Push only the approved branch and commit range.
- Use a normal fast-forward push; never force-push or rewrite history.
- If the remote branch does not exist, create it by pushing the approved local branch.
- If the remote has unexpected commits or has diverged, stop and report. Do not merge or rebase remote work without authorization and review of the resulting range.
- Verify the resulting remote HEAD and report the old and new SHAs.

Pushing a branch does not merge it, create a release, or authorize deployment.

### 6.4 Publication cadence

Do not push every small commit. Group work into meaningful, reviewed milestone ranges. The preferred cadence is:

- A focused security or infrastructure checkpoint when it is independently reviewed and approved (for example, Forced RLS).
- The integrated-G2 checkpoint after G2-09.
- The post-G3 checkpoint.
- The pre-G6 readiness checkpoint.
- Additional focused publication only when explicitly approved for a separate critical fix or owner-directed purpose.

A milestone may be locally complete before its push gate is approved. Continue local work only when doing so does not make the unresolved review boundary unsafe or obscure the exact range to be published.

---

## 7. Pull requests and merge policy

### 7.1 Push approval is not merge approval

A GitHub push and a merge to `main` are separate decisions.

An approved push means only that the reviewed commits may be published to the designated feature branch. It does not authorize:

- Merging to `main`.
- Squashing, rebasing, or rewriting reviewed history.
- Tagging or releasing.
- Deploying or changing hosted infrastructure.
- Performing destructive database or production operations.

### 7.2 When a milestone is merge-ready

A milestone is eligible to be proposed for merge only when:

1. Its full planned scope and acceptance criteria are complete, not merely the first implementation slices.
2. All required milestone adversarial reviews have passed or have only explicitly accepted non-blocking observations.
3. All merge-blocking findings are closed and their fixes have been reviewed.
4. Required integration, regression, concurrency, failure, and security gates have been freshly run where relevant.
5. The tracker and evidence accurately represent completed, deferred, and owner-controlled work.
6. The proposed merge range contains no unreviewed commits.
7. The feature branch is published and its remote HEAD matches the reviewed local HEAD.
8. The default branch has been fetched and the proposed merge has no unreviewed divergence or unresolved conflict.
9. The owner has explicitly authorized the merge after reviewing the milestone report and adversarial-review result.

The agent may prepare a draft PR and assemble merge evidence when permitted, but must not merge without explicit owner authorization.

### 7.3 Milestone merge strategy

Use milestone boundaries rather than waiting until the entire V3 plan is finished. The intended first major integration merge is:

**After G2-09 and the integrated-G2 adversarial checkpoint pass**, prepare the G2 milestone for merge into `main`. This avoids carrying the entire remaining G3–G6 program in one unmerged branch.

Subsequent merge candidates should be considered at these boundaries:

- **G3:** after the post-G3 adversarial review passes and G3 acceptance criteria are complete.
- **G4/G5:** after infrastructure, database, documentation, freeze, and pre-G6 readiness checks pass.
- **G6/release:** only after all release gates and owner-controlled hosted operations are satisfied; release remains a separate explicit owner decision.

Do not merge an incomplete milestone simply because a calendar date or push checkpoint has arrived. Conversely, do not hold a fully reviewed G2 milestone until G3–G6 are completed unless a concrete dependency or owner decision requires it.

### 7.4 Merge execution

When the owner explicitly authorizes a merge:

- Verify the exact PR, base branch, head branch, commit range, and review approval.
- Confirm required CI/status checks are green and no new commits have appeared outside the reviewed range.
- Confirm the merge method is permitted by repository policy; do not invent a preferred strategy that rewrites or obscures reviewed history.
- Merge only the approved PR/range.
- Verify the resulting `main` SHA and PR state.
- Record the merge SHA, source range, review report, test evidence, and tracker state.
- Do not release, tag, deploy, or mutate live infrastructure unless separately authorized.

If the PR changes after approval, or new commits are added, the prior merge approval does not automatically cover them. Obtain the necessary focused review and owner authorization.

---

## 8. Milestone readiness matrix

Use this matrix to decide whether a milestone is ready for local completion, adversarial review, push, or merge. These are separate states and must not be conflated.

| State | Minimum criteria | Agent action |
|---|---|---|
| **Implementation complete locally** | Card acceptance criteria met; required focused tests pass; diff inspected; evidence and tracker updated; focused commits created | Continue to next unblocked card unless this is a mandatory review boundary |
| **Review-ready** | Exact range identified; evidence packet complete; required gates run; open findings disclosed; no unrelated work in scope | Stop at the mandatory checkpoint and request independent review |
| **Review-approved** | Independent verdict assessed and explicitly approved by ChatGPT for the exact range | Continue autonomous work; prepare push only if publication is intended and approved |
| **Push-ready** | All §6.2 conditions satisfied, including exact-range approval | Fetch and perform normal fast-forward push after authorization |
| **Milestone merge-ready** | Full milestone acceptance; required adversarial review passed; merge blockers closed; remote branch matches reviewed range; CI and evidence complete | Present merge packet to owner; do not merge yet |
| **Merged** | Explicit owner merge authorization; verified PR and merge operation | Record merge SHA and continue next milestone |
| **Release-ready** | V3 G6 criteria, hosted owner actions, freeze, security and operational gates complete | Present release decision to owner; do not release autonomously |

A single test suite passing does not make an entire milestone complete. A review-approved design does not prove its implementation. A pushed branch is not a merged milestone. A merged milestone is not a release.

---

## 9. Required milestone evidence

For each milestone, maintain a concise evidence index that links:

- V3 cards and acceptance criteria.
- Implementation commits.
- Relevant ADRs and approved decisions.
- Positive and negative test evidence.
- Integration, race, failure, and PG18 evidence as applicable.
- Independent adversarial-review prompt and report.
- Finding dispositions and remediation commits.
- Exact local and remote commit SHAs.
- Push approval and push result.
- PR and merge authorization/result, if applicable.
- Remaining deferred dependencies and owner-only actions.

Do not rewrite historical evidence. Add versioned follow-up evidence and keep old results classified as historical or CARRIED where appropriate.

### 9.1 Review finding lifecycle

Every finding must have a stable identifier and one explicit disposition:

- **CLOSED** — fix implemented and required regression evidence observed.
- **CLOSED WITH OBSERVATION** — required invariant is met; residual limitation is documented and accepted.
- **TRACKED ACCEPTABLY** — a non-blocking issue is assigned to a later card or boundary with a clear owner and acceptance gate.
- **REMEDIATION OPEN** — bounded fix remains; state whether it blocks implementation, push, or merge.
- **BLOCKER** — structural or security defect prevents progression.

Do not silently convert an open finding into an observation. Do not mark an entire card complete while its required acceptance criteria remain open.

---

## 10. Human intervention and stop conditions

Only escalate when one of these conditions applies:

1. **Structural blocker:** the approved architecture cannot safely satisfy a required guarantee; an authority, tenancy, or trust boundary is contradictory or undefined; or the only viable correction requires changing a locked ADR or V3 scope.
2. **Owner-reserved decision:** a product, architecture, scope, compatibility, or release decision is explicitly reserved for the owner.
3. **Privileged or destructive operation:** credentials, permissions, production database changes, live Neon/Fly operations, destructive cleanup, deployment, or another protected action requires owner involvement.
4. **Mandatory adversarial-review checkpoint:** an independent review must assess a critical boundary before the agent relies on it or publishes the affected range.

Before escalating, inspect the repository, V3 plan, ADRs, current code, and historical decisions. Do not ask the owner to repeat information already available or decide routine engineering details.

When blocked:

- Stop only the affected operation or workstream.
- Preserve the worktree and all uncommitted changes.
- Do not reset, delete, or publish uncertain work.
- Provide exact evidence, paths, commits, tests, and the decision that is needed.
- Continue unrelated work that does not depend on the blocker and remains within the mandate.

A bounded review finding is not automatically a structural blocker. Fix it autonomously when the correction fits approved scope.

---

## 11. Owner-controlled actions

Unless a later explicit owner instruction grants a specific operation, the following remain owner-controlled:

- GitHub push approval for each exact reviewed commit range.
- Merge to `main` or another protected integration branch.
- Release tags, releases, and version publication.
- Deployment and production rollout.
- Hosted Neon/Fly provisioning or mutation.
- Production credentials, secret access, and privileged permissions.
- Destructive or irreversible database, infrastructure, or repository operations.
- Changes to locked product direction, architecture, ADRs, or V3 scope.

A standing mandate to implement V3 does not itself grant these privileges. Each push approval and merge authorization must be explicit and traceable to the applicable commit range or PR.

---

## 12. Prohibitions

Agents must not:

- Push commits that have not been covered by approved adversarial review.
- Push unrelated or uncommitted work.
- Force-push, rewrite published history, or silently resolve remote divergence.
- Push directly to `main`.
- Merge without explicit owner authorization.
- Tag, release, deploy, or mutate live infrastructure without explicit authorization.
- Claim a milestone is complete when only an initial slice is implemented.
- Treat an adversarial reviewer verdict as a substitute for ChatGPT's assessment and publication approval.
- Re-run large test suites unnecessarily when valid evidence exists and relevant code is unchanged; equally, do not omit required fresh gates at mandatory review checkpoints.
- Weaken production checks to make tests pass; repair test setup to honor production contracts.
- Kill foreign or unverifiable test containers.
- Leak credentials or secrets into logs, evidence, commits, or PRs.
- Reduce approved V3 scope without an owner-approved amendment.

---

## 13. Session-start and session-end checklists

### 13.1 Session start

- [ ] Confirm canonical worktree and repository root.
- [ ] Read applicable `AGENTS*.md` instructions and identify precedence.
- [ ] Confirm branch, HEAD, origin, and remote state if publication is near.
- [ ] Inspect `git status`; preserve pre-existing dirty and untracked files.
- [ ] Read the canonical trackers and identify the next unblocked V3 card.
- [ ] Check recent review findings, accepted decisions, and deferred dependencies.
- [ ] Verify no outstanding mandatory checkpoint blocks the intended work.

### 13.2 Before a milestone review

- [ ] Identify exact base/head SHAs and ancestry.
- [ ] Confirm the review range includes all relevant unreviewed commits.
- [ ] Inspect complete diffs and changed-file list.
- [ ] Run required gates or honestly classify them as SKIP/NOT RUN/CARRIED/BLOCKED.
- [ ] Preserve test/container lifecycle requirements.
- [ ] Update tracker and versioned evidence.
- [ ] List unresolved findings and their progression/push/merge impact.
- [ ] Provide the independent reviewer with scope and exclusions.

### 13.3 Before a push

- [ ] Explicit ChatGPT adversarial-review publication approval covers the exact range.
- [ ] No later unreviewed commits are included.
- [ ] `git status` and staged state are understood; no uncommitted files are pushed.
- [ ] No secrets or unrelated changes are included.
- [ ] Remote fetched and fast-forward confirmed.
- [ ] Target is exactly `origin/vision/v02-impl` or another explicitly approved feature branch.
- [ ] No force-push or history rewrite required.
- [ ] Post-push remote SHA will be verified and recorded.

### 13.4 Before a merge

- [ ] Full milestone acceptance criteria are satisfied.
- [ ] Required adversarial review is approved for the complete merge range.
- [ ] All merge-blocking findings are closed.
- [ ] Required CI/status checks are green.
- [ ] PR base/head and commit range match the reviewed range.
- [ ] No post-review commits or unexplained divergence exist.
- [ ] Owner has explicitly authorized this merge.
- [ ] Merge result and resulting `main` SHA will be verified and recorded.
- [ ] Release/deployment/live operations remain separate decisions.

### 13.5 Session or milestone closeout

- [ ] Record commits and current HEAD.
- [ ] Update canonical `todo.md` and `todo_plan.md`.
- [ ] Record evidence and test classifications.
- [ ] Record open findings and deferred dependencies.
- [ ] Record whether the milestone is local-only, review-ready, review-approved, pushed, merge-ready, or merged.
- [ ] Identify the next unblocked card or exact owner-only action.

---

## 14. Final operating rule

The agent's default is to **continue autonomous implementation of the entire approved V3 plan**. It should not interrupt the owner for routine engineering decisions or completed cards.

The publication boundary is deliberate:

> Implement and commit locally under the standing mandate. Independently adversarially review critical milestones. Obtain ChatGPT's explicit approval for the exact commit range. Then push the reviewed branch. Merge only after full milestone acceptance, the required review, and explicit owner authorization.

The first major integration merge target is the completed G2 milestone after the integrated-G2 adversarial checkpoint. Do not wait until G3–G6 are complete to merge an accepted G2 milestone. Continue subsequent milestones through their own review and publication boundaries.

**Deliver the entire approved V3 plan, preserve the security and architecture invariants, publish only reviewed history, and escalate only when human authority is genuinely required.**
