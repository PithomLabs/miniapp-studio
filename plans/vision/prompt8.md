# Prompt: Scoped Adversarial Code Review — AP1 Remediation Closeout

## Role

Act as an independent principal engineer conducting a skeptical, evidence-driven review of the completed AP1 remediation.

Your task is to determine whether the reported remediation genuinely resolves the previously identified defects and whether restoring **AP1 COMPLETE (remediation-verified)** is justified.

This is a **scoped verification review, not a redesign, implementation task, or fresh review of the entire AP1 architecture**. The implementation report is a set of claims to verify, not evidence to accept at face value.

Be adversarial toward the code and proofs. Do not manufacture concerns merely to appear thorough.

## Review objective

Independently establish whether:

1. F-01 through F-05 are actually resolved at their underlying invariant level.
2. M-01 through M-18 are closed, with the claimed regression tests and evidence.
3. R-ACC1 through R-ACC10 and OQ-1 through OQ-6 are accurately reconciled.
4. The reported gates are genuinely green and reproducible where locally executable.
5. The original AP1 authority boundaries and frozen contracts remain intact.
6. The remaining owner-terminal production gates are correctly classified as production prerequisites, not silently represented as completed.

The final verdict must answer one question:

**Does the current code and independently verified evidence justify AP1 COMPLETE (remediation-verified), with only the explicitly acknowledged owner-terminal production gates remaining?**

## Hard review constraints

- Review only. Do not modify, create, delete, format, or rewrite repository files.
- Do not fix findings. Report them with evidence and a minimal remediation direction.
- Do not commit, push, merge, tag, release, deploy, or run production migrations.
- Do not use `git stash`, reset, clean, checkout, or any operation that could discard, overwrite, or rearrange existing work.
- Preserve every tracked and untracked file, including unrelated dirty work.
- Do not assume the worktree is clean. Capture its actual state before review.
- Do not use the previous review's baseline as a substitute for inspecting the current repository.
- Do not change or weaken tests, gates, policies, or acceptance criteria to make a result pass.
- Do not claim a test passed merely because a log says so. Inspect the test, its assertions, and the relevant implementation. Re-run focused tests where practical.
- Use disposable databases and isolated test resources. Do not connect to or mutate production systems.
- If an environment limitation prevents verification, report **UNRUN** or **BLOCKED**, with the precise reason. Never convert an unrun check into PASS.
- Do not reopen accepted architectural decisions or previously reconciled residuals unless you find concrete evidence of a regression, contradiction, or material misclassification.

## Phase 0 — Establish the review baseline

Before examining implementation claims:

1. Record the current branch and HEAD commit.
2. Capture `git status --short --untracked-files=all`.
3. Record tracked modifications, staged changes, and untracked files separately.
4. Identify the remediation files and evidence logs.
5. Establish the current AP1 implementation delta without altering the worktree.
6. Confirm the actual presence and contents of:
   - `plans/evidence/vision/ap1-remediation-minor.log`
   - `plans/evidence/vision/ap1-remediation-reconcile.log`
   - `plans/evidence/vision/ap1-remediation-reassess.log`
   - The current AP1 tracker and acceptance records.
7. Identify any discrepancy between implementation state, tracker state, ADR state, and evidence records.

Treat evidence logs as navigation aids. The source code, tests, actual command output, and recorded state are authoritative.

## Phase 1 — Reverify the five major findings

### F-01 — Tenant-scoped authorization

Verify that tenant identity is an actual authorization boundary throughout the grant lifecycle.

Inspect the grant schema, primary and unique keys, GrantStore API, grant creation, authorization checks, revocation, trusted tenant resolution, ingress paths, and system-principal handling.

Prove these invariants:

- Grant identity is tenant-scoped: `(tenant, subject, object, operation)`.
- Tenant context comes from a trusted source, not caller-controlled input.
- Grant, check, and revoke operations require the relevant tenant.
- The same subject name in two tenants cannot share authorization.
- A grant or revocation in tenant A cannot affect tenant B.
- Missing or unresolved tenant identity fails closed.
- System principals are tenant-scoped or have an explicitly justified, constrained system-level model.
- Legacy unscoped grants cannot silently become cross-tenant grants through migration, fan-out, fallback, or compatibility behavior.
- The prior test that asserted tenant-blind authorization has been replaced with tests proving tenant isolation.

Do not accept application-side filtering after a global authorization check as a substitute for tenant-scoped grant identity.

Check whether the implementation and evidence accurately acknowledge the remaining runtime RLS and production-role limitations. Do not mistake a tenant-scoped authorization store for database-level tenant isolation.

### F-02 — Keyless provider retry and adopt safety

Verify every path that can repeat a provider call, including ordinary retry, adoption, restoration, and recovery from a crashed OPEN attempt.

The invariant is:

**A keyless mutating provider operation must never be blindly resent when the previous attempt may already have applied.**

Verify that repeating a keyless call requires either:

- Definitive evidence that the previous attempt was NotApplied; or
- Independent reconciliation evidence that makes the retry safe.

An unresolved outcome must reconcile or remain held. An internal EffectID alone does not make a keyless external provider idempotent.

Inspect the actual provider-attempt state transitions and prove the regression scenario:

1. Provider applies the external mutation.
2. Provider response is lost.
3. Worker dies before the journal decision is recorded.
4. Another worker adopts or restores the attempt.
5. The system does not perform a second external mutation without the required safety evidence.

Check that the test provider does not deduplicate requests on behalf of the engine. The test must prove the engine's behavior, not rely on a fake provider's idempotency.

Verify all relevant retry and recovery paths, not only the primary execution path.

### F-03 — Approval serialization and stale-approval protection

Verify that approval correctness does not depend on a Miniapp author voluntarily implementing a locking `BindTo`.

Inspect both race windows:

1. Subject state changes between approval revalidation and signal acceptance.
2. Subject state changes after signal acceptance but before the approved operation is applied.

Verify the actual transaction isolation, serialization behavior, conflict handling, redelivery or reshow behavior, and mandatory apply-time subject-revision validation.

Specifically establish:

- A stale approval cannot be accepted as valid for an obsolete subject revision.
- A transaction serialization failure, including PostgreSQL `40001`, cannot silently produce acceptance.
- Retry, redelivery, or reshow behavior is correct and bounded.
- Applying an accepted approval against a changed subject revision is rejected.
- The engine enforces its safety contract even with a non-locking binder.
- The tests exercise actual database interleavings rather than only a test binder that supplies the missing lock.

Do not treat SERIALIZABLE isolation by itself as proof. Verify the relevant read/write dependencies and both possible commit orderings. If the claimed invariant cannot be mechanically enforced under the supported API contract, report that as a structural blocker.

### F-04 — B/C wire-contract compatibility

Verify that derived and persisted contract identity captures the actual wire shapes required to safely execute queued or in-flight B/C work.

Inspect how the implementation derives, stores, compares, and enforces schema identities for:

- Input and request shapes.
- Result and response shapes.
- Sites.
- Effect request and response shapes.
- Any other serialized capability shape required to interpret in-flight work safely.

Prove that compatibility is checked before the affected handler executes.

Test or inspect evidence for:

- Same-version field removal.
- Field rename.
- Field type change.
- Nested shape change.
- Pointer/optional-field changes.
- JSON tag changes.
- Compatible additive changes.
- Custom marshal/unmarshal or otherwise opaque serialization behavior.

Opaque or unsupported schema derivation must fail closed rather than silently claim compatibility.

Verify that queued or in-flight work cannot be silently reinterpreted under a breaking contract change.

### F-05 — Versioned release migration ownership

Verify that the release migration mechanism is real and authoritative, not merely a test database helper or an unused schema checksum abstraction.

Inspect:

- Ordered, immutable migration versions.
- Durable applied-migration history.
- Checksums and checksum-drift detection.
- Concurrency control for migration execution.
- Transactional execution where PostgreSQL permits it.
- Behavior for unknown, malformed, missing, or inconsistent migration history.
- Fresh-install and supported-upgrade behavior.
- Startup behavior and the boundary between test setup and release migration ownership.
- The migration of legacy F-01 authorization data.

Prove that ordinary Miniapp construction or application startup does not silently perform release migrations. Verify that the Mom-n-Pop host consumes a prepared schema and that test-only migration paths are not represented as release migration ownership.

Check the regression coverage for fresh install, upgrade, multiple versions, concurrent execution, checksum tampering, malformed history, rollback or partial-application behavior, and stale-schema refusal.

Also verify that previously identified misleading schema-checksum and migration-precedent claims have been corrected.

## Phase 2 — Verify M-01 through M-18

Create a complete finding-to-proof matrix for all eighteen minor findings.

For every M-item, record:

- Original defect.
- Current implementation location.
- Exact remediation.
- Regression test or other proof.
- Test command and result, where independently rerun.
- Verdict: PASS, FAIL, UNPROVEN, UNRUN, or STALE.

Pay particular attention to these reported closeouts:

- **M-03:** Verify that `ErrNoEffect` means authoritative empty history and that sequence 1 is therefore valid, while genuine history-read failures still fail closed. Do not accept the previous overcorrection or a blanket fallback.
- **M-13:** Verify the corrected comment against the actual admission dependency graph, including the spec and `x/mod` dependency.
- **M-14:** Verify the `sdk:offline` task, nested database CI job, and `ci-parity.sh` coverage. Distinguish local/parity validation from a real hosted GitHub Actions execution.
- **M-15:** Verify the `flowsMu` synchronization and inspect the actual race regression inside `BindFlow`. Confirm the test would fail without the synchronization.
- **M-18:** Verify the reverse vendor-drift direction, both vendor trees, and removal of the discovered leftover `profile_test.go` files. Confirm the drift gate detects the regression rather than merely passing against the current tree.

Independently inspect the claimed consolidated **14/14 race-targeted legs**. Reconcile that count with the eighteen M-items; do not imply that 14/14 race legs means eighteen independent race tests.

For the remaining M-items, do not merely repeat the closeout log. Inspect the corresponding code and tests sufficiently to determine whether the original defect is genuinely closed.

Do not turn stylistic preferences, naming preferences, or unrelated cleanup into new findings.

## Phase 3 — Verify residuals R-ACC1 through R-ACC10

Review every residual against its actual disposition and current implementation.

Give particular scrutiny to:

### R-ACC1 — Held work and accumulation bounds

Verify the amended description and its exact bounds:

- River rows are 24-hour bounded as reported.
- Miniapp-held rows do not have a row-count bound.
- Held Miniapp work is O(held), and may accumulate.
- The drain/migrate obligation remains an operational responsibility.

Do not describe the system as having a universal accumulation bound. Do not silently upgrade this acknowledged limitation into a resolved capacity guarantee.

### R-ACC3 — Tenant isolation and production database roles

Verify that the revised record accurately states:

- F-01's tenant-scoped grant defect has been lifted.
- Runtime RLS is not implemented.
- A production least-privilege role model has not been defined.
- Superuser-backed tests do not prove production least-privilege behavior.
- This remains an owner-terminal production gate.

Ensure the AP1 completion verdict does not imply that runtime RLS or production role provisioning is complete.

### R-ACC10 — Owner-terminal production gates

Confirm that Neon/live-role validation and live T1 validation remain explicitly unrun owner-terminal gates.

They must remain production prerequisites, but they are not failures of locally verifiable AP1 remediation unless the repository now falsely claims they have been completed.

Review all other R-ACC items for consistency, explicit bounds, ownership, and no contradiction with the current code.

## Phase 4 — Verify OQ-1 through OQ-6

Independently verify the reported closure of each open question.

Pay particular attention to:

- **OQ-2:** Inspect the mid-flight adoption test and prove the claimed version/adoption behavior under the actual race, not only the happy path.
- **OQ-4:** Verify nanosecond occurrence minting, the regression test for lost wall-second occurrences, and the forgery/rejection legs. Confirm the test proves the old defect would be observable and that the reported fire/execution discrepancy is addressed.
- **OQ-6:** Verify the sampling gaps were actually closed. Inspect the real §20.6 CLI re-execution, including the expected `MATCH` and subsequent `MISMATCH: source changed` behavior. Independently check the LiveRace tenant-scoping correction.

For OQ-1, OQ-3, and OQ-5, verify that the reported disposition is accurate and that no unclosed production or API safety obligation has been relabeled as resolved.

## Phase 5 — Acceptance gates and frozen boundaries

Verify the reported gate results against the current Taskfiles, CI configuration, tests, and evidence.

The reported gate set includes:

- `runtime:test:db` — 8/8 under `-race`, including execution/kill tests.
- `runtime:test`.
- `sdk:test` and `sdk:offline`.
- `mompop:host:test`.
- Admit, server, deploy, command, and policy tests.
- `policy:check`.
- Kernel and T1 hermetic suites with zero failures.
- `ci-parity.sh` — 15/15.
- Identical v3 contract digest.
- Clean Kernel and T1 worktrees.

Rerun focused checks where feasible. For expensive database or race suites, prioritize the tests directly associated with F-01 through F-05 and M-01 through M-18, then use existing complete-run evidence as supporting material. Clearly distinguish firsthand reruns from inspected historical logs.

Also inspect the relevant diff and repository state to verify:

- The frozen Kernel and T1 trees have not been modified.
- No new Kernel primitive or K1–K8 contract change was introduced.
- No unauthorized T1 catalogue expansion occurred.
- No second scheduler, lease/fencing authority, effect ledger, idempotency authority, workflow engine, continuation/outbox authority, cursor store, receipt authority, or equivalent parallel authority was introduced.
- Existing K5–K8/minirun ownership remains intact.
- River remains delivery infrastructure rather than a second effect-safety authority.
- `minirun.RunBatch` and `CursorStore` remain the Batch cursor authority.
- The v3 contract digest is genuinely identical to the frozen contract.
- No unapproved commit, push, merge, tag, release, deployment, or production migration occurred.

Do not infer that an unchanged digest alone proves implementation correctness. It only helps establish that the frozen contract was not changed.

## Phase 6 — Evidence quality

For every material claim, distinguish:

- **PASS** — independently verified with code inspection and sufficient proof.
- **FAIL** — a concrete counterexample or reproducible defect exists.
- **UNPROVEN** — the code may be correct, but available evidence does not establish the invariant.
- **UNRUN** — the required check was not executed.
- **STALE** — evidence does not describe the current source or environment.
- **BLOCKED** — an environmental or authorization constraint prevents the check.

A test passing is not automatically proof of the invariant. Assess whether the test actually exercises the failure mode, whether its assertions would catch the old defect, and whether the test could pass for the wrong reason.

For every failure or unproven safety claim, provide exact file and line references, the violated invariant, the concrete attack or interleaving, and the smallest remediation direction.

## Required deliverable

Write one review report under:

`plans/evidence/vision/ap1-remediation-adversarial-review.md`

The report must contain:

1. **Executive verdict** — `PASS — AP1 COMPLETE REMEDIATION-VERIFIED`, `BLOCKED`, or `INCONCLUSIVE`.
2. **Scope and baseline** — branch, HEAD, worktree state, review boundaries, and commands used.
3. **F-01 through F-05 matrix** — invariant, implementation, tests, independent evidence, verdict.
4. **M-01 through M-18 matrix** — all items accounted for; no omissions.
5. **R-ACC1 through R-ACC10 reconciliation** — accurate disposition and ownership.
6. **OQ-1 through OQ-6 reconciliation** — proof and remaining limitations.
7. **Gate verification** — command, result, whether independently rerun, and any environmental limitations.
8. **Frozen-boundary audit** — Kernel, T1, v3 digest, authority ownership, and repository changes.
9. **Findings** — only concrete, material findings within this review scope.
10. **Remaining owner-terminal obligations** — explicitly separate production prerequisites from AP1 remediation defects.
11. **Final acceptance rationale** — why the evidence does or does not justify restoring AP1 COMPLETE.

Do not modify the tracker, ADRs, plans, source, tests, or other evidence files. The review report is the only deliverable.

## Verdict rules

Return **PASS — AP1 COMPLETE REMEDIATION-VERIFIED** only if:

- F-01 through F-05 are independently verified as resolved.
- Every M-item is accounted for and its closure is supported.
- R-ACC and OQ dispositions are accurate.
- No structural blocker or material safety defect remains in the reviewed scope.
- Frozen boundaries and authority ownership remain intact.
- Acceptance claims do not overstate owner-terminal production readiness.

Return **BLOCKED** if a concrete structural or material safety defect remains, including a regression in any previously repaired invariant.

Return **INCONCLUSIVE** when a material claim cannot be proved or disproved with available evidence. Do not use INCONCLUSIVE merely because a separately acknowledged owner-terminal production gate has not been run.

### Explicitly accepted limitations — do not misclassify

The following are already disclosed standing obligations, not automatic AP1 blockers:

- R-ACC1: Miniapp-held rows have no row-count bound; River rows are 24-hour bounded.
- R-ACC3: Runtime RLS and a production least-privilege role model remain undefined; existing superuser tests do not prove production role safety.
- R-ACC10: Live Neon/role validation and live T1 validation remain owner-terminal production gates.
- A real hosted GitHub Actions run of the new nested database job remains outstanding; local execution and parity validation are not equivalent to that hosted run.

Verify that these statements remain accurate. Do not conceal them, expand their scope, or turn them into false claims of completion.

## Review discipline

This is the final scoped adversarial verification of the remediation.

Do not initiate another general architecture review. Do not produce speculative future work, cosmetic recommendations, or a new planning backlog. Reopen a previously accepted decision only when concrete code or test evidence demonstrates a material defect.

The standard is not perfection or the absence of every imaginable concern. The standard is whether the reported defects are actually fixed, their invariants are demonstrated, the remaining limitations are honestly bounded, and AP1's frozen architecture remains intact.

Finish with a direct verdict and the smallest set of evidence-backed reasons supporting it.