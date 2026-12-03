# Final Independent Re-Verification — Miniapp Studio Remediation Clearance

## 1. Role and objective

Act as an independent senior security and systems reviewer for `PithomLabs/miniapp-studio`.

The implementation agent has completed N1, M4, and N2 under the approved Prompt67 authorization and has stopped without declaring clearance.

Your task is to inspect the actual implementation, independently verify the remaining findings, assess regression risk to previously cleared remediation, and issue the final clearance verdict.

This is the final targeted verification pass—not another architecture review or remediation-planning exercise.

The previous independent review is:

`plans/adv_review_prompt64_clearance.md`

The approved implementation plan is:

`plans/prompt67_plan.md`

The implementation report and gate transcript should be supplied with the implementation archive or available in the current repository workspace. Verify the actual files rather than relying solely on the report.

## 2. Review scope

Review only:

- N1 — empty-glob coverage bypass.
- M4 — swallowed audit errors in `DoRetry` and `DoReconcile`.
- N2 — effective GOFLAGS consistency between coverage enumeration and H1 digest.
- Regression protection for previously cleared findings.
- N3 — prerequisite recording, without implementation.

Do not reopen the original review wholesale. Do not expand the scope without concrete evidence of a new material defect.

## 3. N1 — Empty-glob coverage bypass [HIGH]

Inspect:

- `admit/admit.go`
- `admit/coverage_test.go`
- `admit/testdata/fail-coverage-empty-files/`
- `admit/testdata/fail-coverage-no-workflows/`

Verify both previously reproduced cases:

**Case A:** A manifest with `files: []` and an applicable compiled Go handler must not pass admission.

**Case B:** A manifest with `workflows: []` and an applicable compiled Go handler must not pass admission.

The handlers should retain the violation-carrying shape used in the original reproduction, including relevant `net/http` and `time.Now` behavior.

Acceptance requirements:

1. Neither configuration silently passes.
2. Each produces the expected non-passing `coverage/uncovered` finding.
3. Existing H2 coverage behavior remains correct:
   - Nested files excluded by narrow globs produce coverage findings.
   - Widened globs expose the underlying determinism, transport, or kernel finding.
   - Multiclass workflow union continues to work.
   - Enumeration failures remain fail-closed.
4. Existing glob-scoped check behavior and scan sets remain unchanged.
5. Coverage preemption remains acceptable under the four previously established invariants.

Inspect the actual early-return removal and ensure no alternate admission path or empty-workflow path can bypass coverage.

## 4. M4 — Denial audit-error propagation [MEDIUM]

Inspect:

- `kernel/minirun/lifecycle.go`
- `kernel/kerneltest/evidence.go`
- `kernel/kerneltest/evidence_test.go`

Verify that both `DoRetry` and `DoReconcile` propagate the error returned by `denyEffect`, instead of discarding it.

Inspect the Adopt-switch restructure to ensure it preserves existing behavior and does not introduce a changed state-transition or evidence-handling path.

Verify the structural `TestNoSilentEvidence` sweep now includes `lifecycle.go` and actually detects silent evidence-error discards.

Verify the new conformance subtests:

- `retry-denied-dead-sink`
- `reconcile-denied-dead-sink`

For both paths, confirm:

1. The operation is denied.
2. The audit sink failure remains observable to the caller.
3. The returned error preserves both denial and audit failure information.
4. The operation does not transition unexpectedly.
5. Both Memory and PostgreSQL conformance legs exercise the behavior.

Do not accept tests that merely assert a non-nil error. Confirm that both the denial marker and audit failure marker are present or correctly unwrap through the error chain.

## 5. N2 — Effective GOFLAGS consistency [LOW]

Inspect:

- `admit/admit.go`
- `admit/closure.go`
- `admit/coverage_test.go`

The implementation report makes an important correction: the pre-fix reproduction showed that digest and coverage already agreed in the tested GOENV scenario because the child `go list` command inherited Go environment-file behavior when raw GOFLAGS was empty.

Therefore, do not misrepresent N2 as a demonstrated pre-existing behavioral failure.

Treat it as configuration-consistency hardening.

Verify:

1. Coverage obtains its effective GOFLAGS through the canonical `probeConfig` mechanism used by H1 digest calculation.
2. Coverage does not create a separate GOFLAGS interpretation.
3. Configuration probe failures remain fail-closed.
4. The GOENV-file regression test proves digest and coverage agree with and without an environment-file-supplied build tag.
5. Relevant tags, environment settings, and closure enumeration are passed consistently.

The N2 disposition should distinguish:
- Whether the implementation now enforces the same canonical configuration path.
- Whether the reported regression demonstrates a prior observable mismatch.
- Whether the added test adequately locks the intended invariant.

Do not block clearance merely because the pre-fix reproduction did not demonstrate a behavioral divergence, provided the canonical configuration consistency change is correct and effective.

## 6. Regression protection

The earlier independent review verified the original remediation findings, RU-C3, RU-A8, and the original H2 coverage work, subject to N1 and M4.

Do a bounded regression check rather than rerunning the entire original review.

At minimum, inspect whether the new changes could affect:

- H1 digest/source closure binding.
- H2 nested-file coverage and multiclass behavior.
- H3 determinism checks.
- Transport and Kernel admission checks.
- K3 denial enforcement and lifecycle behavior.
- RU-C3 Memory/PostgreSQL conformance.
- K5/K6/K8 atomicity, leases, receipts, and evidence behavior.
- The eight-primitive Kernel boundary and single PostgreSQL adapter.

Run relevant targeted tests and gates independently where practical.

Do not reopen already-closed findings based on stylistic preferences or speculative concerns. A previously cleared finding should be reopened only where an actual regression, invariant violation, or reproducible failure is established.

## 7. N3 prerequisite

Verify that N3 (`HasGoFiles` error propagation) is recorded in:

`miniapp-studio/go-plane-prereqs.md`

Confirm it is explicitly identified as a prerequisite before enabling the Go plane.

Do not implement N3, expand it into this clearance pass, or require it to be fixed for the current remediation clearance unless the inspected implementation reveals that it invalidates a current security invariant.

## 8. Independent verification procedure

- Inspect actual changed files and diffs.
- Check the complete patch inventory, including new fixtures and tests.
- Inspect relevant implementation branches and error paths.
- Run the targeted admission tests.
- Run the Kernel T1 race suite.
- Run the Kernel T2 database suite on PostgreSQL 16 and 18, where the environment permits.
- Run relevant root package suites.
- Run `gofmt` and `go vet` on affected packages.
- Distinguish fresh executions from previously supplied gate evidence.
- Report anything not run explicitly as NOT RUN.

Do not claim a test passed unless you executed it or independently verified reliable recorded evidence for that exact result.

Preserve the worktree. Do not use destructive Git commands. Do not modify implementation or test files, create commits, push, deploy, or perform live-provider operations. Temporary probes must remain outside the repository and be removed afterward.

## 9. Strict scope boundaries

This is a verification-only assignment.

Not authorized:

- New implementation or remediation work.
- Admission redesign.
- A §5 amendment.
- Reopening closed findings without concrete contradictory evidence.
- WU-RTD or Class-D runtime implementation.
- A ninth Kernel primitive.
- A second PostgreSQL adapter.
- Business application implementation.
- Commits, pushes, deployments, or live-provider operations.
- N3 implementation.

If a genuine blocker is found, describe the smallest bounded correction and stop. Do not implement it or create another broad remediation plan.

## 10. Required report

Create:

`plans/adv_review_prompt67_clearance.md`

Use this structure:

### A. Executive verdict

Choose exactly one:

- **CLEARED** — N1 and M4 are independently verified closed, N2 is correctly aligned, and no material regression or other clearance blocker remains.
- **BLOCKED** — a material requirement remains violated or unverified.

State whether the original BLOCKED verdict is superseded.

### B. N1 disposition

Describe the actual implementation, both empty-glob regression results, and H2 regression results.

### C. M4 disposition

Describe both denial paths, the structural sweep, error-chain preservation, unchanged operation state, and Memory/PostgreSQL results.

### D. N2 disposition

Explicitly classify N2 as configuration-consistency hardening if the evidence supports that interpretation. Explain the canonical configuration path and GOENV regression result. Do not overstate the pre-fix behavior.

### E. Regression assessment

List previously cleared invariants inspected and any genuine regression found. State explicitly when no regression was found.

### F. Gate transcript

List commands independently executed, results, and anything NOT RUN. Separate fresh execution from inherited evidence.

### G. N3

Confirm the prerequisite record exists and that N3 was not implemented.

### H. Remaining blockers

List only actual blockers. If none, state **None**.

### I. Final clearance decision

If all requirements pass, use this exact statement:

**The remediation is independently verified and cleared. The original BLOCKED verdict is superseded.**

If blocked, identify the precise invariant, evidence, and smallest correction required.

## 11. Decision standard

Be strict about security and correctness, but do not manufacture further review cycles.

N1 and M4 are the remaining material blockers. N2 is a consistency-hardening requirement, not a proven behavioral defect in the original implementation. N3 is a recorded future prerequisite, not authorized implementation work.

If N1 and M4 are fixed, N2 is correctly aligned, regression protection is adequate, and no material defect remains, issue **CLEARED** decisively.

Do not recommend additional planning or speculative hardening after a successful review.

Stop after delivering the consolidated independent review report.