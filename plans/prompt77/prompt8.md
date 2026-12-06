# Autonomous Engineering Mandate: v0.1.0 Release Closure

**Project:** PithomLabs/miniapp-studio  
**Release:** v0.1.0  
**Current integration branch:** `testing-overhaul-p7`  
**Current integration commit:** `fb9bbb6`  
**Existing pull request:** #3 — `testing-overhaul-p7` → `main` (Draft)  
**Canonical release tracker:** `plans/prompt77/todo.md`

## 1. Mission

You are the senior engineer and release-closure owner for Miniapp Studio v0.1.0.

The engineering foundation and testing overhaul have been completed and published. The testing overhaul is accepted, P7-0 through P7-6 are complete, and PR #3 contains the seven verified foundation commits.

Three outstanding issues prevent v0.1.0 release approval:

1. Kernel hosted-timing tolerance.
2. `migratedb/ops.go:SetVersion` unbounded commit and ambiguous-outcome handling.
3. R10 closure, particularly the outstanding MCP T2 acceptance leg and final release verdict.

Your assignment is to investigate, resolve, implement, test, and document these issues autonomously.

**Do not merely write another implementation plan. Execute the engineering work.**

The objective is to bring v0.1.0 to a genuinely release-ready state, with evidence for every required invariant.

Do not ask the owner for routine engineering decisions. Exercise judgment, inspect the existing architecture, follow established project policies, and make progress autonomously.

Stop only for a genuine structural blocker, a decision that changes a frozen authority, or an external authorization requirement that cannot be satisfied through the already-approved owner-terminal workflow.

## 2. Starting state and repository protection

Before doing anything:

1. Inspect the repository, current branch, HEAD, staged and unstaged changes, untracked files, remote refs and existing PR state.
2. Verify that `origin/testing-overhaul-p7` points to `fb9bbb6e14c5d59ec8ec16aee3dd433f60fe64b9` or record the actual newer owner-approved head.
3. Verify `main` and the existing PR #3 state.
4. Read `plans/prompt77/todo.md` and the latest R10 activity/evidence before deciding which obligations remain.
5. Read the P7 final report and SetVersion specification.

Important references:

- `plans/evidence/test-overhaul/p76-report-v1.md`
- `plans/evidence/test-overhaul/p74-setversion-item-v1.md`
- `plans/evidence/test-overhaul/p75-hosted-v1.log`
- `plans/prompt77/todo.md`
- `plans/evidence/v0-impl/`
- Existing R10 owner-terminal transcripts and task definitions.
- Existing release-gate and CI configuration.

### Git isolation

Create a dedicated branch:

`release-v0.1.0-closeout`

Base it on the verified current `testing-overhaul-p7` head.

Do not modify existing commits or rewrite PR #3. Do not work directly on `main`.

The owner authorizes you to create commits and push this dedicated closeout branch after verification. A separate draft PR targeting `testing-overhaul-p7` may be created once the work is complete.

This authorization does NOT include:

- Merging PR #3 or the closeout PR.
- Pushing to `main`.
- Creating a release tag.
- Deploying to production.
- Executing production migrations.
- Promoting v0.1.0.
- Changing the release verdict without satisfying every gate below.

Preserve all existing repository work. Never reset, clean, stash, discard, overwrite or rebase away existing changes.

## 3. Non-negotiable architecture and safety boundaries

The following are frozen:

- Kernel K1–K8 contracts.
- T1 package catalogue and existing authority boundaries.
- PostgreSQL as the database.
- Neon as the hosted/production PostgreSQL provider.
- PG18 as the repository-wide Studio PostgreSQL standard.
- `sslmode=verify-full` and endpoint verification.
- River's delivery responsibility.
- Kernel/minirun/K5–K8 execution-safety responsibility.
- Class D PostgreSQL-native durable workflow authority.
- The Docker-first testing architecture implemented by P7.

Do not add a new Kernel primitive, a second durable workflow engine, a second effect journal, a competing scheduler, or a new T1 package.

Do not weaken any test assertions or production security policies.

Do not solve timing problems by indiscriminately increasing timeouts.

Do not classify a timed-out suite as passed.

Do not treat an ambiguous commit as a rollback.

Do not bypass an authorization check merely to make a release gate green.

## 4. Workstream A — Kernel hosted-timing closure

### A.1 Investigate the original failures

Reconstruct the original R10 Kernel failures using their preserved evidence.

The affected tests included:

- Renewal/fencing behavior.
- Zero-observed-charge/single-effect behavior.
- Redrive/reconciliation behavior that became stuck in network I/O beyond the test budget.

These failures reproduced on the slow Neon endpoint, while the corresponding Docker PostgreSQL tests were green.

Do not blindly accept either interpretation:

- "Neon is slow, therefore the test is wrong."
- "The hosted test failed, therefore the Kernel is incorrect."

Determine the actual failure mechanism.

Inspect:

- Kernel test orchestration.
- Lease and renewal implementation.
- Fencing decisions.
- Effect ledger and retry behavior.
- Advisory-lock acquisition and contention.
- Redrive and reconciliation transitions.
- Context/deadline propagation.
- Network operations and driver cancellation.
- Test deadlines and assertion timing.
- PostgreSQL server behavior versus Go-process timing.

### A.2 Identify the invariant behind each test

For every affected test, explicitly identify what it must prove.

Examples:

**Fencing:** once another worker has acquired ownership, the stale worker cannot commit a protected operation.

**Single effect:** competing or retried executions of the same logical effect must not produce multiple accepted effects.

**Redrive:** an unresolved outcome must be reconciled or held, never blindly resent under a new identity.

The essential proof is the persisted outcome and ownership/effect identity, not a particular arbitrary millisecond interval.

### A.3 Fix the underlying cause

Choose the correct fix after investigation.

Potential areas include:

- Deterministic synchronization and barrier-based test orchestration.
- Correct liveness/progress observation.
- Proper cancellation and context propagation.
- Database arbitration that does not depend on fragile application sleeps.
- Test deadlines separated from semantic deadlines.
- Improved hosted-environment diagnostics.
- Correction of a genuine production defect, if demonstrated.

Use logical clock control only for package-owned logical time. Preserve actual PostgreSQL clock behavior and real multi-connection database arbitration.

Do not use a fake clock to simulate database time.

Do not replace real PostgreSQL contention with mocks.

Do not weaken the fencing or single-effect assertions.

If a genuine Kernel implementation defect is found, fix it without changing the frozen K1–K8 public contract or adding a new primitive. If correctness requires changing a frozen authority, stop that specific change and produce an explicit ADR and owner decision rather than smuggling in a new design.

### A.4 Local proof first

Before any hosted run:

1. `task dev:check`
2. `task dev:test`
3. Relevant Kernel tests.
4. Kernel race tests.
5. Repeated sensitive tests in fresh processes.

The Docker PG18 tests must establish the underlying invariants.

### A.5 Hosted proof

After local gates are green:

- Use the existing approved Neon endpoint bindings and owner-terminal workflow.
- Verify endpoint identity, branch, TLS, PostgreSQL version, roles and readiness.
- Measure cold/warm behavior.
- Use the prescribed self-capturing transcript mechanism.
- Never expose DSNs or credentials.
- Do not run a broad duplicate suite merely to produce more logs.

Demonstrate the necessary hosted behavior under a healthy, correctly identified endpoint.

The result must distinguish:

- A genuine product failure.
- A test-orchestration defect.
- Infrastructure/network failure.
- A bounded wait that made no progress.
- An assertion that actually executed and failed.

The final Kernel track decision must be supported by repeatable evidence.

## 5. Workstream B — SetVersion production correctness fix

This is a production correctness item, not merely a testing issue.

Canonical specification:

`plans/evidence/test-overhaul/p74-setversion-item-v1.md`

The reported defect:

`migratedb/ops.go:SetVersion` claims that the operation is bounded by its 60-second deadline, but the final `database/sql.Tx.Commit()` has no context argument.

The previous Neon incident demonstrated that the commit could remain blocked beyond the operation deadline.

### B.1 Investigate the actual driver semantics

Before coding, inspect:

- The actual transaction implementation.
- The driver and connection ownership.
- How `BeginTx` context is propagated.
- What happens to the driver connection after cancellation.
- Whether connection closure interrupts an in-flight commit.
- Existing poisoned-driver behavior.
- Existing version-marker schema.
- Concurrent SetVersion callers.
- Migration bootstrap and caller boundaries.

Do not assume that wrapping `Commit()` in a goroutine automatically solves cancellation.

Do not assume that a context-aware commit eliminates ambiguous outcomes.

Do not assume that an immediate read from a fresh connection proves non-commit.

**A critical soundness condition:** the reconciliation mechanism must establish that the original transaction has definitively finished before interpreting an absent marker as a failed commit. A still-running or disconnected transaction may otherwise commit after the reconciler has read the old state.

Investigate whether transaction-scoped advisory arbitration, an immutable operation receipt or another existing PostgreSQL mechanism is required to make this determination reliable.

If an operation-specific durable receipt is needed, use the existing approved migration/database authority. Do not create a second execution authority.

### B.2 Required behavior

The completed implementation must guarantee:

1. The advertised operation deadline includes the commit attempt.
2. Normal commits behave unchanged.
3. An interrupted/ambiguous transaction cannot return its connection to normal reuse.
4. Reconciliation uses an independent fresh connection.
5. The outcome is reported as committed, definitely not committed, or UNKNOWN only when the evidence justifies that classification.
6. UNKNOWN is never reported as rollback.
7. No blind retry occurs while the original outcome is unresolved.
8. Retry after definite non-commit is safe and bounded.
9. Concurrent SetVersion callers cannot interleave marker updates or produce misleading reconciliation results.
10. Every wait is bounded and diagnostic.

Business callers must not have to infer commit outcomes from arbitrary low-level driver errors.

### B.3 Required adversarial tests

At minimum:

- Normal commit.
- Failure before persistence.
- Client loses confirmation after server commit.
- Client loses connection before server persistence.
- Reconciliation through an independent connection.
- Reconciliation cannot establish the outcome and must return UNKNOWN.
- Original transaction is still in progress while reconciliation begins.
- Concurrent SetVersion callers.
- Safe retry after definite non-commit.
- No reuse of a poisoned or ambiguous connection.
- Deadline/cancellation cleanup.
- Recovery after process interruption where applicable.

Use actual Docker PostgreSQL 18 and real independent connections.

Use fault injection or a controlled proxy for lost acknowledgements and transport interruption. Do not simulate an ambiguous outcome by simply returning a mocked error.

### B.4 Migration and deployment boundaries

If a schema change is needed:

- Add the migration and its rollback where appropriate.
- Test the full migration path locally.
- Verify compatibility with existing migration tooling.
- Do not apply it to a production Neon database.
- Document the required production rollout order.

Do not silently claim production rollout completion.

### B.5 Separate commit and evidence

Keep this production fix separately reviewable from Kernel timing remediation and MCP T2.

The goal is to fix the actual commit-outcome problem, not just make the previous test stop hanging.

## 6. Workstream C — R10 MCP T2 closure

MCP T2 was explicitly outstanding when the testing overhaul completed.

Inspect the canonical R10 tracker and MCP T2 runbook to determine its exact acceptance contract.

Do not invent substitute tests.

### C.1 Establish its proof scope

Inspect:

- MCP T2 task definitions.
- Required capabilities and credentials.
- Existing integration tests.
- Existing release gate references.
- The original R10 requirements and evidence.
- Relevant dependencies from the T1 module extraction and gateway changes.

Identify the precise behaviors MCP T2 must establish, which are already proven locally, and which require a real external integration.

### C.2 Execute local prerequisites

Before any hosted or external integration:

1. `task dev:check`
2. `task dev:test`
3. Relevant MCP module tests.
4. Required race tests.
5. Relevant gateway and integration tests.
6. Build and policy gates.

Use actual local Docker PG18 according to the P7 contract.

### C.3 Execute MCP T2

Use existing approved connections, credential bindings and owner-terminal workflows.

- Do not expose credentials.
- Do not use production customer data.
- Do not invent substitute credentials or scopes.
- Do not weaken authentication or authorization.
- Do not silently skip required assertions.
- Capture a self-contained transcript and machine-readable result.
- If a dependency is unavailable, distinguish that from a product failure.

If the MCP integration requires an external permission not already granted, exhaust the existing approved connection path first. Report only the exact remaining owner action if genuinely unavoidable.

### C.4 Close the R10 tracker

Update the canonical R10 tracker based on actual evidence.

Do not change historical R10 records to suggest that the old timed-out suites passed.

Reference the newer Docker-first proofs where applicable, with their exact fingerprints and results.

Preserve the historical failure record and state what the new proofs replace or supersede.

## 7. Cross-workstream integration

The three workstreams must be independently verifiable but must integrate into one release candidate.

Do not allow one workstream's success to obscure another workstream's failure.

Required sequence:

1. Complete investigation and local remediation for Kernel timing.
2. Complete SetVersion production fix and adversarial tests.
3. Complete MCP T2.
4. Run the full release verification sequence against the integrated source state.

You may work in parallel only where worktree and infrastructure isolation are proven. Do not run competing Neon workloads against the same endpoint or database resources.

After every material source change, invalidate prior source-bound proof records and rerun the required local gates.

The final release evidence must match the exact integrated commit.

## 8. Full v0.1.0 release verification

Once all three workstreams are individually complete, execute the full release acceptance required by the current repository.

Inspect actual Taskfile and release gate definitions before executing commands. Do not invent task names.

At minimum, verify the applicable existing gates:

- `task dev:check`
- `task dev:test`
- Race detector and module-specific race gates.
- `task release:gates`
- MCP T2 acceptance.
- Kernel hosted-timing acceptance.
- SetVersion migration/commit/reconciliation acceptance.
- Existing admission and catalogue-lock gates.
- Existing CI parity or CI dry-run requirement.
- Migration compatibility and release prerequisites.
- Release evidence completeness.
- Required security/policy checks.

The final verification must occur against the exact candidate HEAD.

Use the Docker-first rule. Hosted verification requires matching green local source-bound proof.

Do not treat an earlier passing gate as current evidence if the source changes afterward.

### Required release ledger

Create a final table with:

| Requirement | Status | Evidence | Commit/source fingerprint | Notes |
|---|---|---|---|---|
| Kernel hosted timing | | | | |
| SetVersion bounded commit | | | | |
| MCP T2 | | | | |
| Local Docker gate | | | | |
| Race gates | | | | |
| Release umbrella | | | | |
| CI parity/dry-run | | | | |
| Migration compatibility | | | | |
| Security/policy | | | | |

Statuses must be one of:

- PASS
- FAIL
- UNPROVEN
- UNRUN
- BLOCKED
- NOT APPLICABLE with justification

No inferred passes.

## 9. Adversarial engineering standard

You must solve root causes.

For every defect:

1. State the violated invariant.
2. Establish the root cause from code and runtime evidence.
3. Identify why the existing architecture allowed it.
4. Fix the underlying mechanism.
5. Write a deterministic regression test.
6. Add negative/adversarial controls.
7. Demonstrate behavior against the real substrate.
8. Verify stability with repeated runs.
9. Record the evidence.

Unacceptable shortcuts include:

- Increasing timeout values without root-cause investigation.
- Removing or skipping failing tests.
- Relaxing assertion windows until tests turn green.
- Using fake clocks for PostgreSQL's own clock.
- Mocking away transaction arbitration.
- Treating a disconnected client as proof of rollback.
- Retrying an unknown external effect blindly.
- Marking an unrun MCP test as successful.
- Waiving a failure because its package belongs to another module.
- Changing frozen contracts to avoid a local implementation problem.

Perform one focused adversarial review for each substantial workstream or a combined review if the shared architecture makes that more effective. Fix structural blockers. Do not spend time on cosmetic review loops or speculative refactoring.

## 10. Autonomy and authorization

You are authorized to:

- Investigate and implement the three outstanding workstreams.
- Modify existing production code within the frozen contract boundaries.
- Add regression and adversarial tests.
- Add necessary migrations, provided they are only tested locally and not applied to production.
- Update task definitions and documentation when required.
- Use existing approved owner-terminal credential bindings for authorized hosted testing.
- Create commits and push to `release-v0.1.0-closeout`.
- Create a draft follow-on PR targeting `testing-overhaul-p7` after all relevant evidence is complete.

Do not require owner approval for normal engineering decisions.

If the existing authorized credentials or integrations are available, use them rather than asking the owner to repeat setup.

If a hosted action requires a new permission or a production action, do not bypass the boundary. Complete everything possible and report the single exact owner action needed.

### Explicitly not authorized

- Merge PR #3.
- Merge the follow-on PR.
- Push to `main`.
- Create a v0.1.0 tag or release.
- Deploy.
- Apply production migrations.
- Change production data.
- Promote the release.
- Introduce a new Kernel primitive or second execution authority.

## 11. Required Git workflow

Use a dedicated branch based on the verified `testing-overhaul-p7` head.

Suggested commit separation:

1. Kernel hosted-timing remediation and evidence.
2. SetVersion production correctness fix, migrations if needed, and tests.
3. MCP T2 remediation and evidence.
4. Integrated release-gate and documentation updates.

Use more commits where necessary, but keep each logical change reviewable.

For every commit:

- Run its relevant tests.
- Run formatting and static checks.
- Keep source-bound evidence.
- Do not amend over a failure.
- Preserve the existing seven commits and PR #3 unchanged.

After the complete branch passes:

- Push the dedicated branch.
- Create a draft PR targeting `testing-overhaul-p7`.
- Include the final release ledger and evidence references.
- Leave both PRs unmerged.

## 12. Final report and release recommendation

Deliver:

`plans/evidence/v0.1-closeout/final-report-v1.md`

Include:

1. Final verdict: RELEASE-READY or BLOCKED.
2. Root cause of each original blocker.
3. Actual code changes.
4. Files changed and commit hashes.
5. Kernel timing proof and hosted evidence.
6. SetVersion commit/UNKNOWN/reconciliation proof.
7. MCP T2 transcript and results.
8. Full release gate results.
9. Exact source fingerprint.
10. Race and repetition results.
11. Migrations added and compatibility results.
12. Security/policy results.
13. Remaining defects or accepted residuals.
14. Updated R10 canonical tracker.
15. Follow-on PR URL.
16. Exact remaining owner actions, if any.

### Final release decision

If every release criterion passes, report:

**RELEASE-READY — awaiting explicit owner release authorization.**

Do not create a tag, release, deploy or promote.

If any required criterion remains unresolved, report:

**BLOCKED — with the exact evidence and remaining action.**

Do not manufacture a GO by relaxing the criteria.

## 13. Standing engineering directive

This mandate is not a request to make the dashboard green.

It is a request to make the product genuinely ready.

The most dangerous outcome would be to silence the Kernel timing failures, put a timer around SetVersion, skip MCP T2, and report success.

Do the opposite:

- Prove the Kernel safety invariants under a real hosted database.
- Make transaction commit deadlines and ambiguous outcomes correct.
- Complete the actual MCP integration acceptance.
- Verify the whole release candidate from a reproducible source state.

**Root causes, not symptoms. Real proofs, not green-looking logs. Minimal changes that close the actual defects.**

Autonomously complete the work, publish the evidence, and return one defensible release verdict.

No endless reviews. No band-aids. No release promotion without owner authorization.