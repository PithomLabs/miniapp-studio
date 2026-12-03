# Independent Security and Correctness Review — WU-FS1A (F1–F7)

## Role

Act as an independent senior security engineer, Go systems engineer, and adversarial code reviewer.

You are conducting the final independent review of WU-FS1A Root-Cause Remediation, covering findings F1–F7 in the Fly Secrets Sync implementation.

**This is a review assignment, not an implementation assignment.**

The implementer reports that all seven findings have been remediated and that the relevant tests and verification commands pass.

Do not accept those claims without independent verification.

Your responsibility is to determine whether the original vulnerabilities have actually been eliminated, whether the fixes preserve all existing invariants, and whether the evidence supports closure.

**WU-FS1A is NOT declared closed by this assignment. Only the human owner can authorize closure.**

## 1. Authoritative materials

Read the complete contents of these materials, not summaries:

1. `plans/prompt70.md` — original authorization, requirements, acceptance criteria, and preserved invariants.
2. `plans/fly-secrets-sync-plan-v3.md` — design authority.
3. `plans/prompt70_plan.md` — approved implementation plan, including its F1, F3, and F4 corrections. Use the attached copy if necessary.
4. `plans/evidence/fly-secrets/fs1a-adversarial-review.md` — original adversarial review.
5. `plans/evidence/fly-secrets/remediation-f1-f7.md` — implementer's remediation report.

Then independently inspect:

- `cmd/studio/devsecrets.go`
- `cmd/studio/devsecrets_sync_test.go`
- Relevant dispatch and Taskfile changes, if any.
- Supporting approval, terminal, secrets, receipt, and subprocess code referenced by the implementation.

The original adversarial review is immutable. Do not modify, rename, regenerate, or reformat it.

## 2. Review constraints

These restrictions are mandatory:

- No source-code modifications.
- No test modifications.
- No automatic fixes or formatting changes.
- No commits, pushes, deployments, or destructive Git operations.
- No live Fly mutations.
- No live Fly reads against real applications.
- No changes to the original adversarial review.
- No unrelated refactoring or scope expansion.

You may execute local tests, builds, static analysis, inspect Git history and diffs, and use read-only CLI help/documentation checks.

You may create exactly one new review artifact:

`plans/evidence/fly-secrets/independent-review-f1-f7.md`

Preserve all existing worktree changes and unrelated files.

Before doing anything, record:

- Repository path.
- Branch and HEAD SHA.
- Git status, including untracked files.
- Go and flyctl versions.
- Relevant baseline commit.
- Current implementation diff statistics.

Recheck Git status at the end. Explain every change, if any, caused by test execution.

## 3. Establish independent provenance

Before reviewing the fixes:

1. Independently calculate SHA-256 of `fs1a-adversarial-review.md`.
2. Compare it against the hash recorded in the remediation report.
3. Establish whether the original review remains byte-identical.
4. Inspect the complete FS1A diff against the appropriate baseline.
5. Identify any changes outside the approved file scope.
6. Verify that the implementation did not weaken, remove, or bypass existing invariants to obtain passing tests.

Do not rely exclusively on the implementer's remediation report or test transcripts.

## 4. Finding-by-finding adversarial review

Review every finding against the original vulnerability, the approved remediation design, the actual code, and independently reproducible tests.

### F1 — Activation confirmation and authorization binding

Verify:

- The literal challenge remains exactly `ACTIVATE <app>`.
- The application name is derived from the validated requested `--app` argument.
- The confirmation requires a real interactive TTY.
- No environment variable, flag, or alternate execution path bypasses the TTY requirement.
- Input matching rejects case differences, whitespace variations, partial input, unrelated input, EOF, and empty input.
- Only the documented CR/LF trimming is performed.
- Confirmation binds AppID, operation, consequences, and staged-set digest.
- The requested AppID is explicitly rechecked after confirmation.
- Confirmation happens before creation of the pending intent.
- Reused, stale, changed, or tampered identities cannot authorize a different application.

Independently examine the ordering of operations.

Try to establish whether any refusal, including a refusal after partial validation, can trigger a Fly invocation or create an activation receipt.

The negative tests must inspect actual stub invocation records and filesystem state, not merely assert returned errors.

**Critical question:** Can an attacker, stale execution context, or changed application identity cause an operator to confirm one application while the implementation operates on another?

### F2 — Fly secrets value validation and encoding

Verify that the validator and encoder share exactly one acceptance predicate.

Inspect the actual predicate, not just the test names.

Check:

- UTF-8 validity.
- Printable-character restrictions.
- Control characters, including CR, LF, TAB, NUL, C0, DEL, and C1.
- Quotes and backslashes.
- Empty values.
- Unicode and ordinary punctuation.
- Boundary and large-value behavior.

Verify that:

`accepted by validator ⇔ accepted by encoder predicate`

Independently reproduce the reported 13-value agreement battery.

For accepted values, prove byte-exact encoding and round-trip preservation.

For rejected values, verify that secret contents cannot escape through errors, stdout, stderr, or receipts.

**Critical question:** Is there any input that passes validation but is interpreted differently by the actual Fly import payload encoder?

### F3 — Atomic, durable, no-replace receipt publication

This finding requires particularly rigorous review.

Verify that both intent and final records use the approved link-based publication mechanism:

1. Create a temporary file in the destination directory.
2. Write the complete record.
3. Set restrictive permissions.
4. fsync the file.
5. Publish using `link()`.
6. Ensure an existing destination produces EEXIST rather than replacement.
7. Unlink the temporary name.
8. fsync the containing directory.
9. Reverify file permissions and inode identity.

Verify:

- Symlinks and non-regular destinations are rejected.
- Path substitution cannot trick the implementation into accepting an unexpected inode.
- The final destination cannot be overwritten.
- Concurrent writers result in exactly one winner.
- Losing writers cannot alter the winner's bytes.
- Intent and final records are separate.
- Existing pending records require explicit operator reconciliation.
- No automatic resume or overwrite occurs.
- Failures before mutation remain distinguishable from failures after mutation.
- Timeout, cancellation, and ambiguous verification produce `outcome_unknown`.
- Directory fsync failures are not silently ignored.

Pay special attention to TOCTOU behavior, parent-directory handling, path traversal, cleanup failures, and crash consistency.

Independently execute or reproduce the concurrency and failure-injection tests.

**Critical question:** Can any interleaving, crash, or filesystem race overwrite an existing receipt or produce a false final status?

### F4 — Complete Fly Machine inventory and rollout verification

Verify that the complete App machine inventory is the coverage universe.

There must be:

- No status-view-only scoping.
- No out-of-scope machine category.
- No implicit assumption that missing machines are healthy.
- No assumption that unknown states are healthy.
- No false `rollout_complete` when even one inventoried machine cannot be verified.

Inspect the actual JSON parsing and classification code.

Verify handling of:

- Missing machines.
- Machines absent after deployment.
- Unknown status strings.
- Missing fields.
- Malformed JSON.
- Empty inventories.
- Unhealthy machines.
- Incomplete or unavailable inventory data.

Reproduce the complete nine-case classification matrix where possible.

Verify that the dedicated test proving that one unverifiable machine blocks `rollout_complete` actually exercises the intended condition.

Check that the implementation never reads secret values back to establish rollout success.

**Critical question:** Can the system report complete rollout while any machine in the App inventory remains unverified?

### F5 — Failure matrix and state-transition correctness

Do not accept the implementer's reported seven-test matrix at face value.

Compare the original `prompt70.md` acceptance requirements and approved implementation plan against the actual test scenarios.

The plan specifies separate coverage for:

- Sync failure scenarios.
- Activation failure scenarios.
- Parsing and validation failure scenarios.

Determine whether every required scenario is implemented, independently exercised, and sufficiently asserted.

A single table-driven test may cover multiple scenarios, so count actual scenario coverage rather than merely counting test functions.

Inspect each scenario for:

- Exact subprocess invocation sequence.
- Whether an operation was attempted.
- Exact stdin bytes.
- Whether a mutation occurred.
- Receipt existence or absence.
- Correct receipt state.
- Secret-value absence.
- No false success.
- Correct recovery instructions.

Pay special attention to:

- Pre-mutation failure.
- Post-mutation ambiguity.
- Fly deploy failure.
- Timeout.
- Cancellation.
- Unreadable verification.
- Missing secret name.
- Oversized subprocess output.
- Invalid and malformed input.
- Receipt publication failures.

Verify that all unknown outcomes are represented honestly and cannot become success through a fallback path.

Produce an explicit requirement-to-test mapping.

**Critical question:** Does every failure mode preserve an accurate, recoverable account of whether mutation was attempted and whether its outcome is known?

### F6 — Subprocess output and cancellation safety

Verify:

- Combined stdout/stderr is bounded at 1 MiB.
- The bound is enforced while output is being produced, not only after the subprocess exits.
- Exceeding the bound terminates the subprocess.
- The implementation does not merely truncate output and allow execution to continue.
- Errors remain bounded.
- Timeout and cancellation are represented using the intended typed errors.
- Expired-context-wins normalization is implemented correctly.
- The cancellation race previously discovered cannot return an untyped error.
- The Fly execution path does not use `CombinedOutput`.
- The bounded subprocess runner is safe under concurrent use.
- No subprocess can continue running indefinitely after the limit or timeout is reached.

Inspect goroutine lifecycle, pipe closure, process termination, wait behavior, and error precedence.

Verify the stale `--apply-now` reference correction across live source, tests, Taskfiles, and documentation. Do not modify immutable evidence logs.

**Critical question:** Can a hostile or defective subprocess bypass the output bound, continue executing after cancellation, or cause unbounded resource consumption?

### F7 — Canonical manifest digest and staging/activation consistency

Verify the shared manifest loader and canonicalization implementation.

Compare the implementation directly against:

- Original prompt70 requirements.
- Approved plan.
- Staging receipt format.
- Activation behavior.

Inspect the canonicalization rules carefully.

The approved plan specifies semantic JSON decoding and canonical re-encoding with deterministically sorted object keys. The implementation summary additionally mentions sorted mounts and fixed key ordering.

Determine whether these approaches are equivalent to the intended contract. Do not silently assume equivalence.

Verify:

- Object-key ordering does not affect the digest.
- Formatting and whitespace do not affect the digest.
- Semantically meaningful array ordering is preserved unless the contract explicitly declares it irrelevant.
- Mount ordering is deterministic where required.
- Guest-path changes affect the digest.
- Secret-mapping changes affect the digest.
- Invalid manifests are rejected before mutation.
- Staging and activation use the same loader and canonicalization rules.
- Receipts capture the correct manifest path, version, and digest.
- Absence of a manifest is represented explicitly and consistently.
- No secret values leak into evidence or errors.

Independently reproduce format-insensitivity and semantic-sensitivity tests.

**Critical question:** Can staging and activation compute different identities for the same intended manifest, or the same identity for materially different manifests?

## 5. Cross-cutting security review

Do not stop after reviewing F1–F7 individually.

Look for interactions and emergent failures.

In particular:

1. Can a valid F1 confirmation authorize an F3 receipt for the wrong application?
2. Can a changed manifest invalidate the assumptions used during confirmation?
3. Can F2 validation errors leak through F5 failure reporting?
4. Can F6 timeout or cancellation produce an incorrect F3 final receipt?
5. Can F4 incomplete inventory produce a falsely successful final receipt?
6. Can receipt publication failure obscure whether an actual Fly mutation occurred?
7. Can concurrent sync and activation operations interfere with each other's state or receipts?
8. Can retries, stale pending files, or previously generated receipts cause duplicate or unauthorized activation?
9. Can any shared helper introduce a regression into the sync path while fixing activation?

Review the full state machine, trust boundaries, subprocess interface, and failure semantics.

Search for untested alternate execution paths rather than limiting the review to the documented happy path.

## 6. Independent verification

Run the relevant verification independently.

At minimum:

- Targeted secrets tests with `-race`.
- Full `cmd/studio` package tests.
- Relevant `secrets` package tests.
- `go build`.
- `go vet`.
- `gofmt -l` inspection.
- Relevant static and diff checks.

Record exact commands, exit codes, and meaningful outputs.

Do not rely on earlier test output in the remediation report.

Do not run commands that perform live operations against Fly applications.

If a verification cannot be executed because of an environmental limitation, report it as unverified, not passed.

## 7. Preserved invariants

Return to the 14 preserved invariants in the original requirements.

For every invariant:

- Identify its authoritative definition.
- Identify the implementation responsible for preserving it.
- Identify the regression test that pins it.
- Independently assess whether the test actually proves the invariant.

Produce an invariant-to-code-to-test mapping.

A test existing is not proof that the invariant is preserved. Inspect the assertion and determine whether it would fail under a realistic regression.

## 8. Evidence quality

Distinguish three categories:

1. **Independently reproduced:** directly executed or verified during this review.
2. **Code-inspected:** supported by source inspection but not independently executed.
3. **Not verified:** unavailable, inconclusive, or dependent on evidence that could not be reproduced.

Do not promote category 2 or 3 into category 1.

Every substantive finding must include:

- Finding ID.
- Severity.
- Relevant file and function.
- Line references.
- Original vulnerability or requirement.
- Evidence.
- Reproduction procedure, where applicable.
- Impact.
- Required corrective action.

Avoid generic statements such as "looks good" or "tests pass."

## 9. Deliverable

Create:

`plans/evidence/fly-secrets/independent-review-f1-f7.md`

Structure the report as follows:

1. Executive verdict.
2. Review scope and environment.
3. Provenance and original-review hash verification.
4. Worktree and diff integrity.
5. F1–F7 independent findings.
6. Cross-cutting security analysis.
7. Failure matrix requirement-to-test mapping.
8. Fourteen preserved invariant-to-code-to-test mapping.
9. Independent verification commands and results.
10. Confirmed limitations and unverified assumptions.
11. Findings requiring remediation, if any.
12. Final recommendation.

Classify every F1–F7 finding independently as:

- FIXED
- PARTIALLY FIXED
- NOT FIXED
- NOT VERIFIED

Use severity levels Critical, High, Medium, and Low for newly identified issues.

## 10. Final verdict

Choose exactly one:

**PASS — READY FOR HUMAN CLOSURE REVIEW**

All seven findings independently satisfy the original requirements, preserved invariants remain intact, and no unresolved material blocker remains.

**CONDITIONAL PASS — HUMAN REVIEW REQUIRED**

The fundamental remediations appear sound, but specific limitations or non-critical evidence gaps require explicit human acceptance.

**FAIL — WU-FS1A REMAINS OPEN**

At least one material vulnerability, regression, unmet acceptance criterion, or unacceptable evidence gap remains.

Do not declare WU-FS1A closed under any circumstances.

Do not modify the implementation to obtain a PASS.

If a defect is discovered, document its root cause, concrete exploit or failure scenario, affected invariant, and required corrective action. Leave remediation to a separately authorized task.

The goal is not to validate the implementer's work or reward passing tests.

**The goal is to establish, independently and adversarially, whether the original vulnerabilities have actually been eliminated without weakening any existing security or reliability guarantees.**