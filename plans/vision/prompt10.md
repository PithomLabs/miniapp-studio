# Prompt: Final Scoped Adversarial Review — NF-03 Closure and AP1 GitHub Publication

## Role

Act as an independent principal engineer conducting a read-only adversarial review of:

1. The completed NF-03 implementation.
2. The published AP1 commit `aa439e8` on `origin/vision-v2.2`.
3. The publication audit and the integrity of the changes deliberately held out of that publication.

The implementation and publication report are claims to verify, not evidence to accept at face value.

This is a narrowly scoped verification review. It is not another full AP1 architecture review, remediation exercise, or Git publication task.

## Review question

Determine whether the evidence justifies this conclusion:

**PASS — NF-03 CLOSED AND AP1 PUBLICATION VERIFIED.**

Independently establish that:

- Binding-order-independent approval admission is enforced throughout the actual registration and execution paths.
- The synchronization changes are correct, race-free, and deadlock-safe.
- The published commit contains the intended AP1 changes and no unintended work.
- The exact published commit is present on `origin/vision-v2.2`.
- The isolated commit is independently reproducible under the claimed test gates.
- The 215 deliberately held-out worktree entries remain intact and were not accidentally included or modified by publication.
- The publication audit accurately explains the exclusions and the pre-push corrections.

Do not assume that a successful push, matching local/remote commit IDs, or green CI commands automatically proves the code and publication are correct.

## Hard constraints

This is a READ-ONLY review.

- Do not modify, create, delete, format, stage, unstage, commit, push, merge, tag, release, deploy, or migrate anything.
- The only permitted new deliverable is the final review report specified below.
- Do not use `git stash`, `reset`, `clean`, destructive checkout, or any operation that might discard, overwrite, or rearrange existing work.
- Do not alter the current branch, index, HEAD, refs, or remote branches.
- Do not fetch or otherwise mutate Git references. Use read-only remote inspection such as `git ls-remote`.
- Do not run production or shared-system tests. Use disposable local test resources only.
- Preserve all tracked modifications and untracked files, including the 215 deliberately held-out entries.
- Do not assume the worktree is clean.
- If an operation would modify the original checkout or its Git metadata, use an independent disposable copy instead.
- Do not repair findings. Report concrete findings and their minimal remediation direction.
- Do not reopen NF-01, NF-02, NF-04, F-01–F-05, or the general AP1 architecture unless concrete evidence shows a regression or material dependency within this review's scope.
- Do not treat production readiness as part of this publication verdict.

## Phase 0 — Establish the actual publication baseline

Capture the current repository state before investigating.

Record:

1. Current branch and full HEAD SHA.
2. `git status --short --untracked-files=all`.
3. Staged, unstaged, and untracked paths separately.
4. Current local branch and upstream configuration.
5. Exact parent and tree of the publication commit.
6. Exact full commit SHA corresponding to abbreviated commit `aa439e8`.
7. The remote branch's current SHA using read-only remote inspection.
8. Whether local `vision-v2.2` and `origin/vision-v2.2` resolve to the same commit.
9. Current counts and identities of the held-out worktree entries.

Do not rely on the reported counts alone. Recompute them.

Inspect the local, possibly uncommitted:

`plans/evidence/vision/ap1-publication-audit-v1.log`

Also inspect:

`plans/evidence/vision/ap1-nf03-fast-follow.log`

And the committed NF-03 implementation and regression tests.

Treat the logs as claims and navigation aids. Code, tests, commit objects, actual command results, and the current remote ref are authoritative.

If the publication audit log contains a pre-publication inventory, compare it with the current state. If it does not contain enough information to establish historical preservation, state that limitation rather than inventing an equivalence proof.

## Phase 1 — NF-03 invariant verification

Inspect the published implementation, not the dirty working-tree version.

Relevant files include:

- `runtime/execb/flow.go`
- `runtime/execb/signals.go`
- `runtime/execb/taskverbs.go`
- `runtime/execb/wait.go`
- `runtime/execb/execb.go`
- `runtime/execb/bind_order_test.go`

Re-establish the original defect:

- `requireApplyingTx` previously ran only from `BindApproval`.
- Approval-first registration could admit an unmarked flow.
- That could bypass mandatory apply-time subject-revision revalidation.

Verify the final implementation establishes this invariant:

**Every flow/approval pair is validated regardless of which binding operation occurs first.**

Inspect and prove:

### A. BindFlow

- The operation acquires the appropriate `flowsMu` write lock.
- It checks the new bound flow against all relevant already-bound approval registrations.
- It invokes the shared `requireApplyingTx` predicate.
- Validation occurs before registry insertion.
- Rejection does not leave partial or poisoned registry state.

### B. BindApproval

- The operation acquires the same `flowsMu` write lock.
- Bound-flow inspection and approval insertion happen in one atomic critical section.
- It validates every relevant already-bound flow version.
- It uses direct map access while holding the lock rather than calling helpers that reacquire `flowsMu`.
- Rejection occurs before approval insertion.

### C. BindSignal

- General signal registration participates in the synchronization discipline required by the `h.signals` map.
- No writer bypasses the guard.
- Registration semantics have not changed unintentionally.

### D. Worker and delivery readers

Verify every relevant worker/delivery reader of `h.signals`.

The report claims four readers now use `lookupSignal` with `RLock`.

Prove:

- Every applicable read is synchronized.
- No direct unsynchronized map access remains.
- Returned values remain safe after the lock is released.
- No caller relies on mutating a returned map entry or pointer unsafely.
- The helper does not introduce lock nesting or an unexpected lifetime assumption.

Run an exhaustive source search for all `h.signals` reads and writes. Reconcile every occurrence with the lock discipline.

### E. Lock safety and concurrency

Independently audit:

- Every `flowsMu.Lock` and `flowsMu.RLock` holder.
- Every call made while the lock is held.
- Every path involving `lookupSignal`.
- Lock acquisition order and cross-package lock edges.
- Whether callbacks, database operations, or potentially blocking work occur under the lock.
- Whether `DefinitionFor` and flow registry operations introduce a lock cycle.
- Whether any read/write path can race with binding.

Verify the claimed conclusions:

- No helper-under-lock self-deadlock.
- No cross-package lock-order cycle.
- No concurrent map access outside the synchronization discipline.
- No interval in which an invalid approval/flow pair becomes registered or usable.

Do not accept comments or a lock-audit log as proof without inspecting the implementation.

## Phase 2 — Regression test quality

Inspect `runtime/execb/bind_order_test.go` and the relevant pre-existing tests.

Verify all seven claimed regression legs and their assertions.

Required cases include:

1. Flow-first unmarked configuration is rejected.
2. Flow-first marked configuration is accepted.
3. Approval-first unmarked configuration is rejected.
4. Approval-first marked configuration is accepted.
5. Rejection leaves no partial registration.
6. A valid bind succeeds after an invalid attempt.
7. Existing forced-mark translation and apply-time revalidation remain effective.

Inspect the barrier-based concurrency test. Confirm that it tests observable registration results and not merely an internal helper.

Verify the TDD evidence:

- The approval-first regression actually failed against the pre-fix implementation.
- The four claimed approval-first red legs are identifiable.
- The post-fix tests pass under `-race`.
- The test cannot pass merely because all operations were rejected, silently skipped, or never reached the relevant branch.
- The valid configurations are demonstrably admitted.

Re-run the focused test battery under `-race` where feasible.

Then independently inspect the previous F-03 race proofs, particularly both subject-mutation/approval-delivery commit orderings, and verify that the existing apply-time subject-revision check remains in the published source.

The binding fix must not weaken F-03's previously established safety guarantee.

## Phase 3 — Audit the published commit

Inspect the actual commit object and its complete parent-to-commit diff.

Verify:

- The full SHA corresponding to `aa439e8`.
- Its parent and intended branch ancestry.
- The exact changed path list.
- The number of changed files, independently recomputed.
- Whether the commit contains only the intended AP1 publication scope.
- Whether any unrelated dirty work, held-out track, generated artifact, secret, binary, or accidental file was included.
- Whether files were removed or renamed in ways not explained by the publication audit.
- Whether the commit includes the NF-03 implementation and its regression evidence.
- Whether the commit contains the intended AP1 source, tests, migrations, documentation, and supporting material.

Compare the actual commit tree with the report's claim that 346 files were individually triaged.

Do not accept the count without independently establishing what it measures.

Review the publication audit's path inventory and classification. Where an individual path was classified as included or excluded, verify that classification against the actual commit.

For suspicious or ambiguous paths, inspect their content and dependency relationship to AP1.

The goal is not to require a pristine worktree. It is to prove that the published commit contains the intended reviewed scope and that unrelated work remained outside it.

## Phase 4 — Verify local and remote publication

Use read-only Git inspection to verify:

- Local branch `vision-v2.2` points to the intended publication commit.
- `origin/vision-v2.2` points to the same full SHA.
- The publication commit is reachable from the intended remote branch.
- No unexpected commit appears in the published branch ancestry.
- The branch was not silently replaced by an unrelated or rewritten history.

Do not push, fetch, alter refs, or change the branch.

Do not confuse successful remote equality with a merge or deployment approval.

## Phase 5 — Independently verify the isolated commit

The reported publication gate was run against an isolated worktree materialized from the exact index.

Independently establish that the published commit—not the current dirty working tree—is what is being tested.

Use a disposable copy or isolated environment without changing the original checkout or its Git metadata.

Run the applicable gates against the exact commit:

- Build.
- Vet.
- Relevant module test suites.
- Full runtime database race suite.
- SDK suites and offline checks where included in the published scope.
- Mom-n-Pop host tests where included.
- Admission and runtime tests.
- Policy checks.
- Release CI parity — expected 15/15.
- Kernel tests.
- T1 tests.

At minimum, independently rerun:

- NF-03 focused tests under `-race`.
- The complete `task runtime:test`.
- The complete `task runtime:test:db`.
- `task policy:check`.
- `./scripts/release/ci-parity.sh`.
- `task kernel:test`.
- `task t1:test`.

Use actual exit codes. Avoid pipelines that can mask failures.

Capture exact commands and results.

If a test is not applicable to the published commit, explain why. If a check cannot be run, classify it as UNRUN or BLOCKED. Do not treat a historical log as an independent rerun.

Verify that the isolated environment has no unintended dependency on uncommitted files from the original checkout.

## Phase 6 — Adversarial examination of publication corrections

The report lists several issues fixed before publication. Independently review each correction.

### A. Server/MCP entanglement

Inspect why `server/` and the `approve/envelope/grants` closure were held out pending MCP2 types.

Verify:

- The published commit does not accidentally include incomplete MCP-dependent work.
- The published source compiles and tests without relying on those held-out types.
- The exclusion is technically coherent rather than concealing a broken dependency in the published AP1 code.
- The held-out work is still present in the original working tree.

Do not attempt to finish the MCP2 track.

### B. MCP/orch/skills/store tracks

Verify that these tracks were excluded as reported and that no unintended partial subset was published.

Inspect the exact changed-path list and dependency graph for accidental inclusion.

### C. M-18 drift gate relocation

The report says the M-18 drift gate was relocated to `admit/` with identical assertions so the commit is self-verifying.

Verify:

- The original assertions and their intent.
- The relocated test and its execution path.
- Semantic equivalence of the assertions.
- That both relevant vendor trees remain covered.
- That the reverse-drift and rogue-extra detection behavior remains intact.
- That the test actually runs in the published CI/task gates.

Do not accept equivalent-looking test names as proof of equivalent behavior.

### D. Wireschema vet split

The report says an intentional duplicate-tag fixture was changed from a static declaration to a `reflect.StructOf` test fixture to avoid vet failure.

Verify:

- The old fixture genuinely caused the vet issue.
- The new test still exercises the same duplicate-tag encoding/json behavior.
- The assertions retain equivalent or stronger discriminatory power.
- The test runs in the published gates.
- The change did not simply remove the problematic case or weaken validation.

### E. Canary literal split

Verify:

- The original canary's semantic content is preserved.
- The split representation reconstructs the exact intended test input.
- The redaction/push-protection tests still detect the original exposure condition.
- No secret or sensitive literal was inadvertently introduced into the commit.
- The split is not a workaround that suppresses push protection or weakens scanning.

### F. Tech-boundary redaction inclusion

Inspect the inclusion identified by the publication audit.

Verify that:

- It is genuinely required for the published AP1 dependency or safety boundary.
- It does not introduce an unrelated subsystem or authority.
- It does not expose credentials or sensitive material.
- Its inclusion is accurately described in the audit.

Do not infer the rationale from the filename alone.

## Phase 7 — Verify the 215 held-out worktree entries

The report claims 215 worktree entries were deliberately held out and verified intact.

Establish the current exact set of staged, unstaged, and untracked entries.

Verify:

- The excluded `mcp/orch/skills/store` tracks remain present.
- The `server/` and `approve/envelope/grants` closure remains present and unmodified by publication.
- The governance bundle remains present.
- Binaries remain outside the published commit.
- Non-AP1 plans remain outside the published commit.
- The uncommitted publication audit remains present.
- Other previously classified held-out files remain accounted for.

Where pre-publication hashes, status snapshots, or tree fingerprints exist, compare them.

Distinguish carefully between:

- Present now.
- Unchanged from the pre-publication state.
- Excluded from the published commit.
- Proven not to have been overwritten or deleted.

If historical evidence is insufficient to prove unchanged state, report that exact limitation. Do not claim preservation based solely on current presence.

Do not edit, stage, or clean any of these entries.

## Phase 8 — Frozen-boundary and production-scope audit

Confirm the publication did not alter frozen Kernel or T1 boundaries.

Verify:

- `kernel/` has no unauthorized changes.
- `t1/` has no unauthorized changes.
- No new Kernel primitive or K1–K8 contract change was introduced.
- No unauthorized T1 catalogue expansion occurred.
- No second scheduler, lease/fencing authority, effect ledger, idempotency authority, workflow engine, continuation/outbox authority, cursor store, receipt authority, or equivalent authority was introduced.
- Existing K5–K8/minirun ownership remains intact.
- River remains delivery infrastructure, not a second effect-safety authority.
- `minirun.RunBatch` and `CursorStore` remain the Batch cursor authority.
- The v3 contract digest is unchanged.
- No production migrations or deployments occurred.

The AP1 GitHub publication must not be represented as production approval.

Explicitly preserve these outstanding prerequisites:

- Neon/live-role validation.
- Live T1 validation.
- Production least-privilege role design and restricted-role validation.
- A real hosted GitHub Actions run of the nested database job.
- R-ACC1 held-work drain/migration obligation.

These do not automatically invalidate source publication or NF-03 closure.

## Phase 9 — Evidence and verdict discipline

For every material claim, use one of these statuses:

- **PASS** — independently verified with sufficient source and test evidence.
- **FAIL** — a concrete counterexample or reproducible defect exists.
- **UNPROVEN** — the claim might be true, but available evidence is insufficient.
- **UNRUN** — the required test or command was not executed.
- **STALE** — evidence does not match the current commit or source.
- **BLOCKED** — an environmental or authorization constraint prevents verification.

Do not infer correctness from green tests without inspecting what the tests assert.

For every finding, record:

- Exact file and line references.
- Relevant commit path.
- Violated invariant or publication rule.
- Reproducible counterexample or specific missing evidence.
- Minimal remediation direction.

Do not report hypothetical risks without a concrete code path, interleaving, test gap, or publication discrepancy.

## Required deliverable

Create exactly one report:

`plans/evidence/vision/ap1-nf03-publication-adversarial-review-v1.md`

Do not modify the source, tests, tracker, previous review reports, remediation logs, publication audit, or Git metadata.

The report must contain:

1. Executive verdict.
2. Repository and remote baseline.
3. NF-03 invariant verification.
4. Lock and concurrency audit.
5. Regression test quality and TDD evidence.
6. Published commit and path-scope audit.
7. Remote publication verification.
8. Isolated commit gate results.
9. Publication-correction audit:
   - Server/MCP entanglement.
   - MCP tracks.
   - M-18 drift relocation.
   - Wireschema vet split.
   - Canary literal split.
   - Tech-boundary redaction inclusion.
10. Held-out worktree preservation audit.
11. Frozen-boundary audit.
12. Material findings, if any.
13. Explicit production prerequisites.
14. Final acceptance rationale.

## Verdict rules

Return:

**PASS — NF-03 CLOSED AND AP1 PUBLICATION VERIFIED**

Only if:

- Both binding orders enforce the same admission invariant.
- `BindFlow`, `BindApproval`, `BindSignal`, and all relevant readers follow a correct synchronization discipline.
- No deadlock, data race, or partial-registration path remains.
- The regression tests genuinely prove the fix.
- Apply-time subject-revision revalidation remains mandatory.
- The exact intended commit is present on `origin/vision-v2.2`.
- The commit contents match the audited AP1 publication scope.
- Isolated commit gates pass or any non-applicable gate has a sound, documented reason.
- The publication corrections retain their original test/security strength.
- Held-out worktree content is not accidentally included or destroyed.
- Frozen boundaries remain intact.
- Production prerequisites are still honestly disclosed.

Return **BLOCKED** if a concrete material safety defect, synchronization defect, accidental publication, or broken invariant exists.

Return **INCONCLUSIVE** if a material claim cannot be established with available evidence. Do not use INCONCLUSIVE simply because production-only prerequisites remain outstanding.

Minor findings may be recorded without blocking, but do not reclassify a correctness or publication-scope defect as Minor merely because the code compiles.

## Review discipline

This is the final scoped adversarial verification of NF-03 and the AP1 publication.

Do not initiate a fresh review of AP1 as a whole. Do not create a new backlog or propose unrelated refactoring. Do not modify the repository beyond the single review report.

The published commit and remote branch are the object of review, not a target for further changes.

Finish with a direct verdict and the smallest set of evidence-backed reasons supporting it.

A PASS verifies NF-03 and the source publication only. It does not approve merge, deployment, production migrations, or production operation.