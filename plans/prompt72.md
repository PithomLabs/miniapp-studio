# Prompt72 — WU-FS1A Residual Remediation (R1–R5)

## Mission

Implement the bounded corrections identified in:

`plans/evidence/fly-secrets/independent-review-f1-f7.md`

WU-FS1A remains OPEN following the independent review.

The objective is to eliminate the underlying R1 failure-classification defect and address the four documented Low-severity residuals (R2–R5), without redesigning the already-verified F1–F7 architecture.

**R1 is mandatory for closure. R2–R5 are included as bounded hardening in this task.**

Do not treat this as a request to make the existing tests pass by changing expected statuses. Investigate the actual state transitions, subprocess lifecycle, mutation boundaries, and receipt semantics. Correct the underlying behavior and pin the resulting invariants with regression tests.

You are authorized to implement these five corrections within the scope below.

## 1. Authoritative documents

Read the complete contents of:

1. `plans/prompt70.md` — original requirements and acceptance criteria.
2. `plans/prompt70_plan.md` — approved implementation plan.
3. `plans/fly-secrets-sync-plan-v3.md` — original design authority.
4. `plans/evidence/fly-secrets/remediation-f1-f7.md` — original remediation report.
5. `plans/evidence/fly-secrets/fs1a-adversarial-review.md` — original adversarial findings.
6. `plans/evidence/fly-secrets/independent-review-f1-f7.md` — independent review, especially §§7, 11 and 12.

The independent review is the immediate source of R1–R5. The original requirements and approved plan remain authoritative when resolving their details.

Do not rely exclusively on summaries in this prompt.

## 2. Non-negotiable constraints

- Preserve F1–F7 behavior already independently verified.
- Preserve all 14 original invariants.
- Do not weaken or delete existing tests.
- Do not modify either adversarial review.
- Do not modify the independent review.
- Do not perform live Fly reads or mutations.
- Do not deploy, commit, or push.
- Do not touch FS1B, FS2, MCP, Kernel, broker, releaser, rotation, or deletion code.
- Do not introduce unrelated refactoring.
- Do not add new source files unless an actual requirement cannot be satisfied within the existing approved structure. Explain and obtain authorization before doing so.

Primary source/test locations:

- `cmd/studio/devsecrets.go`
- `cmd/studio/devsecrets_sync_test.go`

Documentation changes must be restricted to the relevant FS1A T3 runbook section.

Preserve unrelated worktree changes, including MCP and Miniapp Studio work.

## 3. Phase 0 — Establish baseline and ownership

Before editing:

1. Record repository path, branch, HEAD SHA, Go version, Taskfile version, and complete `git status --porcelain`.
2. Record the current F1–F7 remediation diff.
3. Establish the exact current implementation of:
   - `runFlyCtx`
   - `cappedBuffer`
   - `isAmbiguous`
   - Sync mutation call sites
   - Activation mutation call sites
   - Receipt and intent finalization
   - `loadManifest`
   - `classifyRollout`
   - `publishFileNoReplace`
   - `activationIntent`
4. Read the complete relevant tests and their assertions.
5. Identify the exact original prompt70 §5B intent-record requirements.
6. Locate the FS1A T3 runbook section.

Do not assume line numbers in the review remain current.

Record the starting state in the new evidence report.

## 4. R1 — Correct output-cap ambiguity at the root

<text>Severity: Medium — mandatory closure blocker.</text>

### Observed failure

The independent reviewer reproduced this scenario:

1. A mutating Fly command is started.
2. The subprocess emits more than the combined 1 MiB output limit.
3. The subprocess is killed by the output bound.
4. The resulting receipt says `status: failed`.
5. The diagnostic note is empty.

The reproduced command emitted approximately 2 MiB and otherwise exited successfully.

The independent review identifies two interacting defects:

- Output-cap errors are untyped, so `isAmbiguous` does not recognize them.
- The sync/activation error-reporting paths use captured output (`out`), which is nil on this error path, instead of rendering the relevant error.

This causes a potentially successful remote mutation to be represented as a definite failure.

### Required root-cause investigation

Trace the entire subprocess lifecycle:

- Process creation.
- Stdin delivery.
- Concurrent stdout/stderr collection.
- Combined output-bound enforcement.
- Process termination.
- Process reaping.
- Returned error.
- Mutation classification.
- Receipt finalization.
- Operator-facing diagnostics.

Determine precisely where execution becomes potentially side-effecting.

Do not assume that killing the local subprocess proves that the remote operation failed.

Distinguish:

1. Failure before any mutation-capable command was launched.
2. Failure during a read-only prerequisite.
3. Failure during a mutation-capable command after execution began.
4. Failure during post-mutation verification.

The classification must reflect the actual state of the operation, not merely the process exit code.

### Required implementation

Introduce a typed, identifiable output-limit error.

The error must:

- Identify that the combined output bound was exceeded.
- Preserve error-chain inspection using the appropriate Go error-wrapping conventions.
- Have a bounded, useful, value-free diagnostic.
- Never include captured secret values.
- Remain distinguishable from timeout, cancellation, and ordinary nonzero process exit.

Correct ambiguity classification so that an output-cap trip during a mutation-capable operation, after execution has started, produces `outcome_unknown`.

Do not indiscriminately classify every output-cap error as post-mutation ambiguity.

For example, an output-cap failure during a read-only preflight must not falsely imply that a mutation occurred.

Preserve the existing timeout/cancellation precedence and expired-context-wins normalization.

### Receipt and diagnostic correction

Ensure sync and activation callers consume the typed error correctly.

For a cap-triggered ambiguous mutation:

- Final status: `outcome_unknown`.
- Diagnostic: non-empty.
- Diagnostic: identifies the output-limit condition and its configured bound.
- Diagnostic: does not disclose secret values.
- Intent: remains available for operator reconciliation.
- No false assertion of successful or definite failed mutation.

The error message must come from the safe typed error or a deliberately sanitized diagnostic, not arbitrary raw subprocess output.

Do not merely append unrestricted `err.Error()` to an existing message if doing so could leak sensitive information.

### Mandatory regression tests

Add end-to-end stub-based tests for:

1. Secrets import exceeds 1 MiB.
2. Deploy exceeds 1 MiB.

Both must assert:

- The mutation-capable subprocess was invoked.
- The output cap terminated the child.
- A final receipt exists when finalization is successful.
- Receipt status is `outcome_unknown`.
- The note is non-empty.
- The note identifies the configured output bound.
- The note is value-free.
- The intent/final receipt lifecycle remains correct.
- The operation is never reported as definitely successful or definitely failed.

Also test the distinction between:

- Output-cap failure during read-only preflight.
- Output-cap failure during mutation.
- Output-cap failure during post-mutation verification.

Each must have the correct state transition.

Retain and rerun existing unit tests for the bounded subprocess runner, timeout, cancellation, concurrency, and process reaping.

**Acceptance criterion:** Reproduce the reviewer's exact 2 MiB failure scenario and demonstrate that it no longer produces `failed` with an empty note.

## 5. R2 — Strict and bounded manifest loading

<text>Severity: Low — required hardening.</text>

The independent review demonstrated that `loadManifest` accepts trailing data because it performs only a single JSON decode. It also reads the entire file without a size bound.

Fix the underlying loader contract.

### Required implementation

- Introduce an explicit, documented maximum manifest size.
- Reject oversized files before unbounded allocation.
- Preserve existing schema validation and version checks.
- Reject malformed JSON.
- Reject a second JSON value or any non-whitespace trailing data.
- Continue accepting legitimate JSON trailing whitespace.
- Use the same shared loader for every existing staging, sync, and activation path.
- Preserve the existing canonicalization and digest contract.

Use a strict decoder that proves the document contains exactly one complete JSON value.

Do not introduce a second manifest parser for activation.

### Mandatory tests

- Valid manifest accepted.
- Valid manifest with trailing whitespace accepted.
- Valid manifest followed by a second JSON object rejected.
- Valid manifest followed by garbage rejected.
- Truncated JSON rejected.
- Oversized manifest rejected.
- Invalid manifest rejected before any mutation.
- Secret-mapping changes affect the digest.
- Guest-path changes affect the digest.
- Activation records the independently validated digest.
- Existing canonicalization and format-insensitivity tests remain green.

Verify all rejection paths are value-free.

## 6. R3 — Make rollout semantics explicit

<text>Severity: Low — documentation and contract clarity.</text>

The independent reviewer established that `rollout_complete` currently means:

**Every machine in the complete post-deploy inventory has been classified into an accepted healthy/started or stable-stop state.**

It does not establish per-machine byte-delivery proof.

The implementation cannot establish byte-level delivery without reading back secret values, which remains prohibited.

The review also identified the intentionally pinned empty-inventory behavior:

`empty inventory → rollout_complete`

This represents zero-detail inventory coverage, not proof of delivery to an existing machine.

### Required changes

Update only the relevant FS1A T3 runbook section.

Document:

- Exact meaning of `rollout_complete`.
- Distinction between deployment command success and rollout coverage.
- Accepted machine states.
- Meaning of stable-stop classification.
- Treatment of unknown, missing, unhealthy, and uncorrelated machines.
- Empty-inventory semantics.
- The limitation that no per-machine byte-delivery proof is claimed.
- Why secret readback is not performed.

Make the receipt's human-readable rollout note adequately explicit, using the existing receipt structure where possible.

Do not expand the receipt schema unnecessarily.

Add or extend tests proving that receipt semantics remain consistent with classification behavior.

Document that the eventual Owner-terminal T3 acceptance must characterize the actual development application's machine inventory.

**Do not execute T3 or perform live Fly operations in this task.**

## 7. R4 — Close the remaining test-coverage gaps

<text>Severity: Low — evidence hardening.</text>

The independent review found that several scenarios share tested code paths but lack direct end-to-end pins.

Add focused tests for the gaps listed below.

Do not inflate test counts with duplicate cases. Every test must establish a distinct requirement or regression boundary.

### F2 coverage

Add explicit cases for:

- Invalid UTF-8.
- Additional C0 control characters.
- C1 control characters.
- `=` punctuation.
- Relevant zero, one-byte, and large-value boundaries.

Prove the same validator/encoder predicate governs all cases.

### Sync coverage

Add:

- End-to-end cancellation during import.
- End-to-end output-cap behavior during import.
- Intent publication failure.
- Final receipt publication failure.

Assert actual subprocess invocation sequence and receipt state.

### Activation coverage

Add:

- End-to-end deploy timeout.
- End-to-end deploy cancellation.
- End-to-end output-cap behavior during deploy.
- Secrets-list preflight failure.
- Intent publication failure.
- Final receipt publication failure.

Each case must assert whether mutation was attempted and whether the final outcome is known.

### Parsing and manifest coverage

Add explicit tests for:

- Malformed manifest.
- Unknown manifest version.
- Incomplete manifest.
- Relative-path rejection.
- Trailing data and size boundaries from R2.
- Lowercase fallback behavior for the relevant secrets JSON parsing path.
- Secret-mapping sensitivity.
- Activation-side digest recording.

### Receipt destinations

Add end-to-end tests covering:

- Pre-existing intent destination.
- Pre-existing final receipt destination.
- Symlink destination.
- Directory destination.
- Missing parent directory.
- Symlinked parent directory.
- Concurrent publication where exactly one writer wins.

Where an existing unit test already proves a scenario, avoid duplicating it without reason. Instead, ensure that the missing caller-level state transition is independently exercised.

### Assertion requirements

Tests must inspect:

- Exact Fly stub invocation sequence.
- Whether the operation was attempted.
- Stdin bytes.
- Whether a mutation-capable command started.
- Receipt presence or absence.
- Receipt state.
- Failure-note quality.
- Secret absence from output and evidence.
- Recovery semantics.

Every new test must fail when the underlying invariant is deliberately violated.

## 8. R5 — Complete sync intent and correct receipt-parent semantics

<text>Severity: Low — contract and filesystem hardening.</text>

The review identified two deviations:

1. Sync intent records omit operation ID and managed-name scope required by original prompt70 §5B.
2. `publishFileNoReplace` uses `MkdirAll`, whereas the approved implementation plan requires the receipt parent to exist.

### A. Sync intent schema

Read original prompt70 §5B.

Update sync intent records to include the required operation ID and managed-name scope, matching the original contract.

Requirements:

- An operation ID must uniquely identify the invocation according to the original contract.
- Managed-name scope must accurately identify the operation's intended managed set.
- Do not include secret values.
- Preserve the existing intent/final distinction.
- Preserve existing receipt identities and no-replace behavior.
- Ensure operation identity and scope are stable across finalization.
- Test serialization and consistency between intent and final receipt.

Do not invent a weaker substitute for the required fields.

### B. Parent-directory handling

Remove implicit parent creation from receipt publication.

The approved design requires that the parent directory already exist.

Required behavior:

- Missing parent directory: refuse publication.
- Symlinked parent directory: refuse publication.
- Unexpected parent identity or path substitution: fail closed.
- Existing destination semantics remain unchanged.
- No destination overwrite.
- No automatic parent creation.

Investigate the actual filesystem race and path-substitution risks instead of treating a simple preflight `Lstat` as sufficient protection.

Use directory-anchored or otherwise race-resistant filesystem operations appropriate to the supported runtime and existing dependencies. Document any remaining trust assumptions.

Test missing parents, symlinked parents, and parent-substitution attempts.

Do not weaken F3's existing link-based atomic no-replace publication.

## 9. Cross-cutting review

After implementing R1–R5, inspect interactions among all five corrections.

In particular:

1. Can an output-cap failure after mutation began still become `failed`?
2. Can an output-cap failure before mutation incorrectly become `outcome_unknown`?
3. Can a timeout or cancellation be accidentally reclassified as an output-cap error?
4. Can the new diagnostic reveal a secret value?
5. Can manifest size or trailing-data rejection be bypassed through a different loader?
6. Can sync and activation compute inconsistent manifest identities?
7. Does the new intent operation ID remain consistent through finalization?
8. Can parent path substitution redirect receipt publication?
9. Can any new failure prevent accurate preservation of a pending intent?
10. Are all 14 original invariants still preserved?

Investigate root causes, not just the five reported symptoms.

## 10. Verification requirements

Run independently:

- Targeted FS1A tests with `-race`.
- Full `go test ./cmd/studio/`.
- `go test ./secrets/`.
- `go build ./...`.
- `go vet ./cmd/studio/ ./secrets/`.
- `gofmt -l` for changed Go files.
- Relevant Taskfile parsing checks.
- Full diff and worktree review.

Reproduce the original independent review's R1 probe:

A stub mutation command emits approximately 2 MiB and would otherwise exit successfully.

Verify that the final result is `outcome_unknown` with a non-empty, bounded, value-free diagnostic.

Also rerun the original F1–F7 regression suite to prove no existing guarantees were weakened.

No live Fly operations.

## 11. Evidence and deliverables

Create:

`plans/evidence/fly-secrets/remediation-r1-r5.md`

Include:

1. Starting repository state and baseline.
2. Root-cause analysis of R1.
3. Explanation of the typed error and ambiguity classification.
4. Before/after reproduction of the R1 scenario.
5. R2 strict decoding and size policy.
6. R3 documented rollout semantics.
7. R4 requirement-to-test coverage matrix.
8. R5 intent schema and filesystem changes.
9. Files/functions changed.
10. Commands executed and exact results.
11. Mapping of all 14 preserved invariants to implementation and regression tests.
12. Remaining limitations and assumptions.
13. Final per-finding status for R1–R5.

The original adversarial review, independent review, and F1–F7 remediation report must remain byte-identical.

Do not rewrite historical evidence logs.

Recheck Git status and report all changes against the original baseline.

## 12. Completion criteria

R1–R5 must each be classified as:

- FIXED
- PARTIALLY FIXED
- NOT FIXED
- NOT VERIFIED

Do not claim completion solely because tests pass.

R1 requires a reproduced end-to-end correction.

R2 requires strict single-document parsing and bounded reads.

R3 requires explicit, accurate rollout semantics.

R4 requires a traceable requirement-to-test mapping and the missing direct coverage pins.

R5 requires complete intent identity/scope and safe parent-directory handling.

F1–F7 must remain intact.

All 14 original invariants must remain intact.

No unrelated source changes are permitted.

### Final status

Use exactly one:

**REMEDIATION COMPLETE — READY FOR INDEPENDENT RE-REVIEW**

All five residual findings are fixed, evidence is complete, and independent review can begin.

**REMEDIATION INCOMPLETE — WU-FS1A REMAINS OPEN**

One or more required corrections, tests, invariants, or evidence items remain outstanding.

Do not declare WU-FS1A closed.

Do not perform the Owner-terminal T3 acceptance. That remains a separate human-authorized closure requirement.

The purpose of this task is to repair the underlying defects and provide reproducible evidence—not to manufacture a passing verdict.