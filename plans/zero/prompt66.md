# Independent Adversarial Re-Review — Miniapp Studio Remediation Clearance

## Role

Act as an independent senior security and systems reviewer for `PithomLabs/miniapp-studio`.

You must be independent of the agent that implemented the remediation. Review the actual repository state, implementation, tests, and available evidence. Do not accept implementation summaries or passing test reports as proof without examining the underlying code and test behavior.

Your assignment is to determine whether the remediation is now clear of the original BLOCKED findings and whether the H2 partial-tree coverage gap has been properly closed.

This is a **verification and clearance review only**. Do not implement fixes, modify files, create commits, push, deploy, or perform live-provider operations.

## Governing documents

Read and use the actual repository versions of:

- `plans/adv_review_prompt64.md` — original independent adversarial review and finding definitions.
- `plans/prompt64-remediation-plan-v3.2.md` — approved remediation architecture and acceptance requirements.
- The implementation and test changes for all remediation work units.
- The additional H2 coverage work unit implemented after the original 21 units.

The approved architecture and v3.2 decisions remain binding. Do not redesign admission, expand the Kernel, introduce a ninth primitive, or reopen closed findings without concrete contradictory evidence.

## Review scope

Review the complete remediation implementation:

1. All 21 original remediation work units, including recovered RU-C3.
2. The additional H2 partial-tree coverage work unit.
3. The four binding v3.2 acceptance requirements:
   - H1 source/build/test closure integrity.
   - Immutable, instrumented transport boundary.
   - Precisely bounded owner-attested duplicate-risk authorization.
   - Durable evidence and independent verification requirements.
4. The original HIGH and MEDIUM findings and the specifically identified LOW findings.

The implementation report states that RU-C3 was omitted from the original wave plan and subsequently implemented under the existing remediation authorization. Treat this as recovered work that requires verification, not as a reason to reopen planning.

### A. Original remediation findings

Verify the actual implementation and regression evidence for the original findings, including:

- H1: admission binding to the exact source snapshot and rejection of manifest omission or post-validation mutation.
- H2: glob handling, nested source coverage, and fail-closed behavior.
- H3: determinism bypasses, including method calls and dot imports.
- H4: full K7 retry contract.
- H5: tick crash recovery, fencing, and wedge prevention.
- H6: concurrent batch-driver safety.
- H7: batch resume integrity and rejection of reordered, substituted, or shifted items.
- H8: collision-safe batch key composition.
- H9: K3 authorization enforcement across retries, resume, and reconciliation, including correct decision/receipt/audit composition.
- H10: preservation of K5 resolution evidence.
- M1–M14 and L1–L6, including the specific remediation commitments in v3.2.

Do not merely check that tests with the expected names exist. Inspect whether the tests exercise the original failure modes and whether the implementation actually enforces the intended invariant.

### B. Recovered RU-C3

Verify the recovered M3 divergence work independently.

The reported changes include:

- TrimSpace evidence normalization on PostgreSQL Retry and Resolve.
- Deep-copy behavior on all five Memory read paths and the cursor Save write direction.
- Non-nil-empty normalization on PostgreSQL Attempts/List.
- Six conformance pins across CheckJournal, CheckAuditSink, CheckReceipts, CheckCursor, and CheckIdempotencyStore.
- Memory and PostgreSQL coverage.
- A red-then-green regression demonstration for the headline aliasing defect.

Verify these behaviors against the original M3 findings. Confirm that the tests detect the corresponding regressions rather than merely exercising the happy paths.

Do not reopen RU-C3 without specific contrary evidence.

### C. Final H2 partial-tree coverage work unit

This is the final outstanding implementation change and deserves focused scrutiny.

The reported implementation is in:

- `admit/admit.go`
- `admit/coverage_test.go`
- Four fixtures:
  - `fail-coverage-determinism`
  - `fail-coverage-transport`
  - `fail-coverage-kernel`
  - `pass-coverage-multiclass`

The reported behavior is:

1. After the existing checks run clean, `CheckEx` enumerates the build closure using the same `go list -deps -test -e -json ./...` query bound by the H1 digest.
2. The coverage set contains main-module compiled `.go` files only.
3. Dependencies, nested modules, vendor, GOROOT, synthetic test mains, test-only files, and non-Go inputs are excluded as described; verify these exclusions are consistent with the H1 closure and the responsibility of other gates.
4. Every applicable file must be matched by at least one workflow's `Files` glob.
5. Coverage is computed using the union of workflows across all execution classes. Per-check class scoping and the existing scan sets remain unchanged.
6. Any applicable file matched by no workflow produces a `coverage/uncovered` finding.
7. Enumeration failure produces a non-passing `coverage/unverifiable` result.
8. A passing verdict cannot bypass coverage.

Verify the following regression behaviors directly:

- **Exact H2 probe 3:** a nested `sub/flow.go` containing `time.Now()` under `files: ["*.go"]` must not pass silently.
- Narrow-glob fixtures for determinism, transport, and kernel each produce the expected coverage finding.
- When the relevant workflow glob is widened to `**/*.go`, the original domain-specific finding becomes visible and coverage is silent.
- A multiclass workspace passes when the union of workflows covers all applicable files.
- The set-difference logic handles relevant edge cases correctly.
- Enumeration failure is fail-closed.
- No-module behavior is correct.
- Symlink and dead/unimported source behavior match the documented source-closure contract.

#### Specific judgment: coverage preemption

The implementation deliberately runs coverage only after existing checks produce an otherwise-clean result. Existing findings therefore preempt coverage enumeration.

The prior architecture review accepted this layering as sufficient, subject to these invariants. Verify them rather than demanding always-run coverage merely for diagnostic completeness:

1. Every existing blocking finding produces a non-passing admission result.
2. Coverage enumeration failure produces a non-passing result.
3. No successful admission path can bypass coverage.
4. Every otherwise-passing verdict has completed coverage across all applicable files in the canonical H1 closure.

Always-running coverage might provide additional diagnostics, but it is not independently required if these security invariants are demonstrably satisfied.

Inspect every relevant early return and error path. Pay particular attention to whether any warning, non-blocking finding, alternate validation path, or error-handling branch could accidentally produce a passing verdict without completed coverage.

Also verify that the H1 closure used for coverage is genuinely the same canonical closure used for digest binding, rather than a superficially similar command with material differences.

Do not require an admission redesign or §5 amendment. The accepted solution is a bounded coverage-completeness fix.

## Verification method

Use an adversarial approach:

- Inspect actual diffs and relevant implementation code.
- Trace security-sensitive operations through their callers and error paths.
- Inspect the regression tests and establish which original failure each test would catch.
- Run the relevant tests and gates independently where the environment permits.
- Check both Memory and PostgreSQL behavior where required.
- Verify PostgreSQL 16 and 18 evidence for database-specific invariants.
- Review concurrency and race-test evidence.
- Confirm that test gates actually execute the intended tests and do not silently skip required checks.
- Distinguish executed tests from inspected reports or previously supplied transcripts.

Do not claim a test passed unless you executed it or have clearly identified and independently assessed reliable recorded evidence for that exact result.

The implementation report says the H2 unit ran `go vet`, `gofmt`, and the admission-related/root package gates, but did not rerun Kernel suites because they were untouched. Independently assess whether the existing Kernel evidence remains sufficient. Do not demand redundant reruns without a technical reason; equally, do not treat an earlier result as current verification if the reviewed changes could affect it.

Preserve the worktree. Do not use destructive Git commands. Do not modify source files or tests. Temporary probes, if absolutely necessary, must be outside the repository and removed after the review.

## Scope boundaries — strictly enforced

This review does not authorize:

- WU-RTD or Class-D runtime implementation.
- A ninth Kernel primitive.
- A change to the frozen eight-primitive Kernel contract.
- A second PostgreSQL adapter.
- An admission architecture redesign.
- A §5 owner-acceptance amendment for the H2 residual.
- Business application implementation.
- Commits, pushes, deployments, or live-provider/database operations.
- Reopening closed findings without concrete contradictory evidence.

Do not convert minor style preferences, hypothetical concerns without an exploit path, or diagnostic improvements into new blockers.

If a genuine new structural defect is found, explain the reproducible failure, affected invariant, severity, and smallest bounded correction. Do not expand the review into unrelated architecture changes.

## Required deliverable

Produce one consolidated independent review report in the repository, preferably:

`plans/adv_review_prompt64_clearance.md`

Do not overwrite the original review or remediation plan.

Structure the report as follows:

### 1. Executive verdict

Choose exactly one:

- **CLEARED** — no structural blockers remain; remediation requirements are independently verified.
- **BLOCKED** — one or more material security or correctness requirements remain unverified or violated.

State clearly whether the original BLOCKED verdict is cleared.

### 2. Finding-by-finding disposition

Provide a table covering:

- Original finding/unit.
- Required invariant.
- Implementation location.
- Regression test/evidence.
- Independent verification performed.
- Result: CLOSED, OPEN, or NOT VERIFIED.

Include RU-C3 explicitly and the additional H2 coverage unit explicitly.

### 3. H2 coverage deep review

Document:

- Exact nested-file probe result.
- Determinism, transport, and kernel coverage results.
- Canonical H1 closure comparison.
- File-set/exclusion assessment.
- Enumeration-failure behavior.
- Multiclass behavior.
- Early-return and preemption analysis.
- Whether any passing path can bypass coverage.

Give a definite judgment on whether preemption is acceptable under the four invariants above.

### 4. Gate evidence

List each independently executed command, its outcome, and any not-run checks. Separate fresh execution from previously reported evidence.

### 5. Remaining blockers

List only genuine blockers. If none remain, say **None**.

For each blocker, give the smallest bounded corrective action. Do not request a new planning cycle.

### 6. Clearance decision

If the requirements are satisfied, state:

**The remediation is independently verified and cleared. The original BLOCKED verdict is superseded.**

If not, state precisely what remains unverified or violated and why it prevents clearance.

## Decision standard

Be strict about security invariants and practical about review efficiency.

The objective is to establish whether the remediation actually closes the original findings—not to achieve theoretical perfection or manufacture another review cycle.

Do not reopen already-closed work without concrete contradictory evidence. Do not require always-running coverage if the four preemption invariants are proven. Do not authorize WU-RTD.

If all requirements pass, issue **CLEARED** decisively. Do not append speculative concerns or recommend additional planning. Stop after the consolidated independent review report.