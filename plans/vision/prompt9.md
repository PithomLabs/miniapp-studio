# Prompt: NF-03 — Make Approval/Flow Binding Order-Independent

## Objective

Implement the smallest correct fix for NF-03 identified in:

`plans/evidence/vision/ap1-remediation-adversarial-review.md`

The defect is that forced-mark admission is currently binding-order-dependent:

- `BindApproval` invokes `requireApplyingTx` against flows already bound.
- `BindFlow` does not perform the reciprocal validation.
- Therefore, binding approval first and then binding an unmarked flow can admit a flow that bypasses the mandatory apply-time subject-revision check.

The review found no affected production wiring in the repository, but this is a public API correctness defect and must be fixed before AP1 remediation acceptance is restored.

**Required invariant: Binding order must never change whether an invalid approval/flow combination is accepted.**

## Authorization and scope

You are authorized to investigate, implement, test, and document this NF-03 correction.

This is a narrowly scoped implementation task, not an invitation to redesign AP1.

You may modify only the implementation and tests necessary to establish the invariant, plus one focused evidence log:

`plans/evidence/vision/ap1-nf03-fast-follow.log`

Do not modify unrelated findings NF-01, NF-02, or NF-04. Do not reopen F-01–F-05, other M-items, or accepted architecture decisions unless the NF-03 implementation exposes a concrete dependency that makes the correction impossible or unsafe.

## Phase 1 — Investigate the binding lifecycle

Inspect the actual current implementation, including:

- `BindApproval`
- `BindFlow`
- `requireApplyingTx`
- Flow registry and synchronization (`flowsMu` and its helpers)
- Approval/flow metadata and forced-mark semantics
- Translator validation and runtime enforcement
- All production and test call sites of the binding APIs

Establish precisely how a flow is classified as requiring apply-time approval revalidation and how that requirement is represented.

Determine whether both binding APIs can enforce the same invariant using existing state and synchronization, without adding a new authority or changing the public contract.

Do not assume the previous review's line numbers remain current. Inspect the current source.

## Phase 2 — Implement the minimal root-cause correction

Make the binding invariant symmetric and order-independent.

At minimum, prove both sequences behave correctly:

**Sequence A — Flow first**

1. Bind an unmarked flow.
2. Bind approval.
3. The combination must be rejected.

4. Bind a correctly marked flow.
5. Bind approval.
6. The combination must be accepted.

**Sequence B — Approval first**

1. Bind approval.
2. Attempt to bind an unmarked flow.
3. The combination must be rejected.

4. Bind approval.
5. Bind a correctly marked flow.
6. The combination must be accepted.

Implement the reciprocal validation in `BindFlow`, or an equivalent shared validation mechanism, so neither API can admit an invalid combination based on call order.

Additional requirements:

- Preserve existing flow and approval semantics for valid configurations.
- Reject invalid configurations at binding/admission time, rather than relying solely on a later runtime failure.
- Fail closed if required metadata is missing, inconsistent, or ambiguous.
- Ensure failed binding does not leave partially registered state or poison subsequent valid binding attempts.
- Preserve the existing mandatory apply-time subject-revision check. This fix must not weaken, remove, or relocate that safety guarantee.
- Respect the existing registry synchronization and lock-order rules. Avoid introducing deadlocks or data races.
- If concurrent calls to `BindFlow` and `BindApproval` are supported, prove their interaction is safe. There must be no intermediate state in which an invalid combination becomes usable.
- Do not introduce another registry, policy authority, approval authority, or parallel state store.

Prefer the smallest implementation that establishes the invariant. Do not create a general-purpose binding framework for this single defect.

## Phase 3 — Regression tests

Add focused regression coverage that would fail against the defective implementation.

Required tests:

1. Flow-first binding rejects an unmarked approval flow.
2. Flow-first binding accepts a correctly marked approval flow.
3. Approval-first binding rejects an unmarked flow.
4. Approval-first binding accepts a correctly marked flow.
5. A failed binding leaves no partially registered or poisoned state.
6. A valid binding can succeed after a preceding invalid binding attempt.
7. Existing forced-mark translation and runtime checks remain effective.

If concurrent binding is supported, add a race-oriented test that exercises concurrent `BindFlow` and `BindApproval` and proves that an invalid combination cannot be admitted.

Tests must inspect observable binding results and relevant registry state. Do not merely test a helper in isolation.

Use the existing test conventions and synchronization patterns. Tests must be deterministic; avoid sleep-based race tests.

For each regression test, explain briefly why it would fail against the pre-fix behavior.

## Phase 4 — Verification

Run the focused NF-03 tests first, including the approval/flow binding and translator/runtime suites.

Then run the relevant broader gates:

- Focused approval and signal tests.
- Focused flow registry tests under `-race`.
- Relevant `flowtranslate` tests.
- `task runtime:test`.
- `task runtime:test:db` if the changed code is on its execution path or the existing gate requires it.
- `task policy:check`.
- `./scripts/release/ci-parity.sh` if the affected package or its CI coverage warrants it.

Use actual exit codes. Do not rely on piped output that can mask command failures.

Verify that:

- The existing F-03 race tests still pass.
- Both original race orderings remain protected.
- Apply-time revalidation remains mandatory.
- No new race, deadlock, or registry inconsistency is introduced.
- The v3 contract digest is unchanged.
- `kernel/` and `t1/` remain untouched.
- No new Kernel primitive or parallel authority is introduced.

Do not rerun unrelated expensive work merely for ceremony. Explain any gate that is genuinely unnecessary or cannot be run.

## Repository safety

The repository already contains substantial uncommitted work.

- Preserve all tracked modifications and untracked files.
- Do not use `git stash`, `git reset`, `git clean`, destructive checkout, or other worktree-altering recovery operations.
- Do not overwrite existing files without inspecting their current contents.
- Do not stage unrelated changes.
- Do not commit, push, merge, tag, release, deploy, or run production migrations.
- Do not update the previous adversarial report; retain it as the historical review record.

## Deliverables

1. Minimal implementation fix.
2. Deterministic regression tests.
3. `plans/evidence/vision/ap1-nf03-fast-follow.log`, containing:
   - Root cause.
   - Files changed.
   - Invariant established.
   - Both binding-order test results.
   - Concurrency findings, if applicable.
   - Exact commands and true exit codes.
   - Race-test results.
   - Contract digest and frozen-boundary checks.
   - Any remaining limitations.
4. A final concise implementation report.

The final report must include:

- Exact changed-file list.
- Explanation of why the fix closes NF-03 at the invariant level.
- Test evidence and commands.
- Confirmation that the worktree's pre-existing changes were preserved.
- A clear `PASS`, `FAIL`, or `BLOCKED` verdict for NF-03.
- A push-readiness note listing the AP1 changes that would need to be included in a reviewed Git commit, without staging or committing anything.

## Completion criterion

NF-03 is complete only when both binding orders enforce the same invariant, invalid combinations cannot become usable, the existing apply-time revalidation remains mandatory, and the relevant regression and race tests pass.

Stop after delivering the implementation and evidence. Do not begin NF-01, NF-02, NF-04, or Git publication work.