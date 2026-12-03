# Prompt73 — Final Closure-Gate Review: WU-FS1A

## Mission

Conduct the final independent review of WU-FS1A following remediation of F1–F7 and residual findings R1–R5.

The objective is to answer one question:

**Does any structural security, correctness, reliability, or invariant-preservation defect remain that prevents closing WU-FS1A?**

This is a closure-gate review, not another implementation or architecture-design cycle.

The previous independent review already evaluated F1–F7. The latest remediation addresses the five remaining findings. Do not restart the entire review process or invent new requirements.

Be rigorous about actual defects, but disciplined about scope.

**Default disposition: CLOSE if no structural blocker is independently established.**

Do not require perfection, speculative hardening, or additional tests merely because they might be desirable.

## 1. Authoritative materials

Read:

1. `plans/prompt70.md` — original authorization and preserved invariants.
2. `plans/prompt70_plan.md` — approved implementation plan.
3. `plans/prompt72_plan.md` — approved residual remediation plan.
4. `plans/fly-secrets-sync-plan-v3.md` — original design authority.
5. `plans/evidence/fly-secrets/fs1a-adversarial-review.md` — original adversarial review.
6. `plans/evidence/fly-secrets/independent-review-f1-f7.md` — previous independent review.
7. `plans/evidence/fly-secrets/remediation-f1-f7.md` — original remediation evidence.
8. `plans/evidence/fly-secrets/remediation-r1-r5.md` — latest remediation evidence.

Inspect the actual implementation and tests:

- `cmd/studio/devsecrets.go`
- `cmd/studio/devsecrets_sync_test.go`
- `plans/evidence/fly-secrets/report-fs1a.md` — relevant FS1A T3 runbook section.

Do not accept the remediation report as proof. It is an evidence index and implementation account, not a substitute for independent verification.

## 2. Review boundaries

This assignment authorizes review only.

- No source modifications.
- No test modifications.
- No implementation changes.
- No commits, pushes, or deployments.
- No live Fly reads or mutations.
- No modification of the original or previous independent reviews.
- No unrelated investigation or refactoring.
- Preserve all existing worktree changes.

Create exactly one new review artifact:

`plans/evidence/fly-secrets/final-closure-review.md`

Record the initial and final Git status. Verify the three frozen historical reviews/reports remain byte-identical against their recorded hashes.

Review the delta introduced by Prompt72 against the previous independent-review baseline. Do not re-audit unrelated MCP, Kernel, or Miniapp Studio work.

## 3. What qualifies as a structural blocker?

A finding is a structural blocker only when there is concrete evidence of at least one of the following:

1. An original security vulnerability remains exploitable.
2. A remote mutation can be incorrectly represented as definitely failed or successful when its outcome is unknown.
3. An authorization or application-identity mismatch can cause an unintended operation.
4. Secret values can leak into diagnostics, receipts, subprocess output, or evidence.
5. Receipt publication can silently overwrite, redirect, corrupt, or falsely finalize an existing record.
6. A machine can remain unverifiable while rollout is reported complete contrary to the defined contract.
7. Manifest validation or digest consistency can be bypassed.
8. Subprocess output, timeout, cancellation, or process lifecycle handling can violate an established safety guarantee.
9. One of the 14 preserved invariants has regressed.
10. A critical remediation claim is materially contradicted by the actual code or reproducible behavior.

A finding must identify:

- The concrete failure scenario.
- The affected security or correctness invariant.
- The relevant code path.
- Reproducible evidence or a demonstrable logical failure.

Do not classify the following as blockers on their own:

- Stylistic preferences.
- Opportunities for refactoring.
- Requests to reduce file length.
- Alternative architectural preferences.
- Additional defensive checks without an identified failure mode.
- More tests for already structurally guaranteed behavior.
- Cosmetic documentation improvements.
- Speculative concerns without a credible exploit or failure scenario.
- Platform support outside the explicitly approved runtime scope.
- Previously documented and accepted limitations.

When uncertain, distinguish a demonstrated defect from a hypothetical improvement.

## 4. Focused verification of R1–R5

### R1 — Output-cap ambiguity

Verify the actual behavior of:

- `flyOutputCapError`.
- `runFlyCtx`.
- `isAmbiguous`.
- `flyFailureNote`.
- Sync and activation mutation callers.

Confirm:

- Both output-cap branches return the typed error.
- Error identification uses correct error-chain inspection.
- Diagnostics are bounded and value-free.
- Cap trips during mutation produce `outcome_unknown`.
- Read-only preflight cap trips do not become false post-mutation ambiguity.
- Post-verification failures remain honestly classified.
- Timeout/cancellation precedence remains correct.
- The original 2 MiB reproduction is corrected.

Inspect the before/after evidence and independently run the focused regression tests.

**Closure criterion:** A cap-triggered mutation cannot be represented as a definite failure merely because the local subprocess was killed.

### R2 — Manifest loading

Verify:

- The 1 MiB size limit is enforced before unbounded allocation.
- Stat/read races cannot bypass the limit.
- A second JSON document is rejected.
- Trailing garbage is rejected.
- Legitimate trailing whitespace is accepted.
- All relevant paths use the same loader.
- Staging and activation use consistent canonicalization and digest behavior.
- Rejections occur before mutation.
- Manifest values cannot leak.

Do not demand a different arbitrary size limit unless the current limit creates a demonstrated correctness problem.

### R5 — Intent identity and atomic publication

This is the highest-priority filesystem review.

Verify:

- `op_id` is generated once and remains consistent between intent and final receipt.
- Sync intent includes the required managed-name scope and environment.
- New metadata contains no secret values.
- The original operation semantics remain intact.

For publication, independently inspect the actual component-wise directory walk:

- Root or current-directory anchoring.
- Each parent component opened relative to an already-open directory descriptor.
- `O_NOFOLLOW` and `O_DIRECTORY` enforced for each component.
- Intermediate symlinks rejected.
- Final parent symlinks rejected.
- No `MkdirAll`.
- Temporary creation, linking, unlinking, fsync, and final verification remain directory-FD anchored.
- `linkat` remains the atomic no-replace publication mechanism.
- Inode identity and 0600 permissions are reverified.
- Existing receipt bytes cannot be overwritten.
- Parent-directory replacement cannot redirect an in-progress publication.

Pay particular attention to the intermediate-symlink defect identified in the previous planning review. Establish that the approved correction actually eliminates it.

Inspect the parent-swap tests and run the focused filesystem tests.

**Closure criterion:** Neither symlink traversal nor parent-path races can silently redirect or overwrite receipt publication.

### R3 — Rollout semantics

Verify that the T3 runbook accurately documents:

- The meaning of `rollout_complete`.
- The distinction between deploy status and rollout coverage.
- Accepted machine states.
- Unknown, missing, unhealthy, and uncorrelated machines.
- Empty-inventory semantics.
- The absence of per-machine byte-delivery proof.

Confirm that the receipt coverage note remains consistent with the machine details.

Do not require secret readback or change the accepted rollout contract.

### R4 — Regression coverage

Check the new tests against the previous review's specific coverage gaps.

Focus on the following boundaries:

- F2 validator/encoder agreement.
- Sync and activation cancellation.
- Deploy timeout.
- Intent-publication failure.
- Finalization failure after mutation.
- Lowercase JSON fallback.
- Receipt destination refusals.
- Manifest strictness and digest sensitivity.
- Parent directory and intermediate symlink behavior.

Inspect whether the tests assert meaningful state transitions, not just error strings.

Run the tests most relevant to these boundaries.

Do not demand additional redundant tests when an existing test or shared structural invariant already establishes the behavior.

## 5. Cross-cutting checks

Check only the interactions that could invalidate the completed remediation:

1. Can cap-trip, cancellation, or timeout produce an incorrect final status?
2. Can a failure after mutation lose the pending intent or falsely finalize?
3. Can a diagnostic disclose a secret value?
4. Can sync and activation disagree about manifest identity?
5. Can concurrent receipt publication overwrite an existing record?
6. Can a symlinked intermediate directory redirect publication?
7. Can `op_id` or managed scope become inconsistent between intent and final receipt?
8. Can any of the 14 preserved invariants regress?

Do not expand this into another general architecture review.

## 6. Independent verification

Independently run the focused tests and gates required to establish confidence in the final remediation.

At minimum:

- Relevant FS1A tests with `-race`.
- Full `go test ./cmd/studio/`.
- `go test ./secrets/`.
- `go build ./...`.
- `go vet ./cmd/studio/ ./secrets/`.
- Formatting inspection of changed Go files.

Use existing Taskfile targets where applicable.

Record exact commands and results.

No live Fly operations.

If an environment limitation prevents verification, state it accurately. Do not claim an unexecuted check passed.

## 7. Original invariants

Recheck all 14 preserved invariants from the previous independent review.

Produce a concise table:

| Invariant | Current implementation | Regression test | Verdict |
|---|---|---|---|

Use PASS or FAIL.

Do not invent additional invariants.

## 8. Final decision rules — no endless review cycle

There are only two acceptable outcomes.

### PASS — NO STRUCTURAL BLOCKERS — READY FOR CLOSURE

Use this verdict when:

- R1–R5 are independently verified to the extent material to their requirements.
- No structural security or correctness defect remains.
- The 14 original invariants remain intact.
- Critical verification gates pass.
- Remaining observations, if any, are non-blocking and do not justify reopening implementation.

Under PASS:

- Recommend closing the WU-FS1A implementation/remediation workstream.
- List any minor observations separately as accepted limitations.
- Do not request another implementation round.
- Do not create a new hardening backlog.
- Do not recommend another independent review cycle.

### FAIL — STRUCTURAL BLOCKER FOUND — WU-FS1A REMAINS OPEN

Use this verdict only when a concrete structural defect is demonstrated.

For each blocker provide:

- Exact failure scenario.
- Affected invariant.
- File, function, and relevant lines.
- Evidence or reproducible test.
- Smallest sufficient corrective action.

Do not include cosmetic or speculative items as blockers.

If a defect is found, do not fix it. Leave the repository untouched and report the evidence.

## 9. Separate Owner-terminal T3 requirement

The previous review and remediation report explicitly preserve Owner-terminal T3 live acceptance as a separate operational requirement.

Do not execute T3.

Do not treat the absence of live Fly operations in this review as an implementation defect.

Report T3 separately as an outstanding owner-authorized operational acceptance step, with no code changes required by this review unless an actual structural defect is independently established.

## 10. Deliverable

Create:

`plans/evidence/fly-secrets/final-closure-review.md`

Include:

1. Executive verdict.
2. Review scope and baseline.
3. Diff and worktree integrity.
4. Focused R1–R5 verification.
5. Intermediate-symlink and parent-race assessment.
6. Test and build results.
7. Fourteen-invariant verification table.
8. Remaining accepted limitations.
9. Separate T3 operational acceptance status.
10. Final closure recommendation.

End with exactly one verdict:

**PASS — NO STRUCTURAL BLOCKERS — READY FOR CLOSURE**

or

**FAIL — STRUCTURAL BLOCKER FOUND — WU-FS1A REMAINS OPEN**

## Final instruction

This is the final independent closure gate.

Do not create another review cycle to pursue theoretical perfection.

If the actual implementation satisfies the approved requirements and preserves the existing invariants, recommend closure.

**We are looking for a reason not to close, not for reasons to keep improving an already completed implementation.**