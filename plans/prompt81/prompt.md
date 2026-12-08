# Scoped Adversarial Code Review — Local Test Lifecycle and Container-Sprawl Prevention

## Role

Act as a senior Go infrastructure engineer and adversarial test-architecture reviewer. Review the container-sprawl remediation committed as `936354b` on `vision-v2.2`.

Your task is to establish whether the implementation provides a robust, bounded container lifecycle for **all local testing workflows**, and whether the local testing strategy adequately verifies the complete lifecycle—not merely whether the new tests pass.

This is a **read-only review**. Do not modify code, commit, push, rebase, clean, stash, reset, or overwrite anyone's work.

## Context and intended outcomes

The remediation reports:

- PID + `/proc` start-time identity for orphan detection and reaping.
- Preflight orphan sweep on local test runs.
- Managed-container labels and `--rm`.
- `task dev:test:prune`, safe by default; `--force` required for live or legacy containers.
- Digest-pinned PG18 shared between local and CI, plus a digest-pinned Go sandbox image.
- A real SIGKILL regression test that verifies an orphan is reaped and a live marker is retained.
- Evidence of exactly one container during a server gate and zero after normal completion.
- Focused results: `cmd/studio` 339/0/4, `server` 145/0/0, and a standalone `testdb` run passing 20 tests.
- The hermetic unit-root is currently **blocked by peer-owned changes** in `devseedui.go` and eight unallowlisted peer-test skips.

Treat these as claims to verify, not conclusions to assume.

## Review boundaries and safeguards

1. Verify the actual branch, remote SHA, parent, and commit diff before reviewing. The remote branch was recreated; do not assume prior local references are authoritative.
2. Preserve all uncommitted and peer-owned changes. In particular, do not edit `devseedui.go`, seed-UI Taskfile hunks, or peer-owned tests.
3. Do not stop or remove foreign containers such as `bmark-pg` or sandbox leftovers. Do not run `docker system prune`, remove shared images, or use force-prune against the current daemon.
4. Do not modify CI provisioning or weaken the existing T1 notice.
5. PG16 remains a documented, on-demand refusal-test exception. Do not mistake it for an accidental image-drift defect.
6. Do not expand into unrelated architecture or roadmap review. Review only local test execution, container lifecycle, image identity, and the testing strategy that supports them.

## Review objective A — Prove the container lifecycle

Trace every local test entry point and every code path capable of creating, starting, stopping, or removing a container. Do not restrict the investigation to `devtestlocal.go`.

Establish whether all database-backed local test workflows use the intended lifecycle manager or whether any Taskfile, CLI command, script, Go test, Testcontainers path, Compose path, or sandbox workflow bypasses it.

Adversarially examine these states:

1. Before a run: discovery and reaping of stale Studio-owned containers.
2. Container creation: correct labels, owner PID, process-start identity, naming, and image.
3. Normal execution: ownership remains valid; concurrent runs cannot confuse each other's containers.
4. Successful exit: containers are removed.
5. Test failure, setup failure, Docker command failure, timeout, cancellation, panic, and early return: no avoidable leak.
6. SIGINT and SIGTERM: shutdown is bounded and cleanup is reliable.
7. SIGKILL or abrupt owner death: stale containers are identified and reaped at the next supported reconciliation point.
8. Manual prune: safe defaults preserve live owners and foreign containers; force behavior is explicit and properly bounded.
9. Repeated runs: stale containers do not accumulate across retries, failed runs, or interrupted sessions.

Pay particular attention to:

- PID reuse and correctness of `/proc/<pid>/stat` parsing, including process names containing spaces or closing parentheses.
- The distinction between a confirmed dead owner, a live owner, and an unknown/unreadable identity. Unknown identity must fail safely.
- PID namespace and host-platform assumptions, including environments where `/proc` is unavailable.
- Races between preflight sweeping, container creation, concurrent test runs, and manual pruning.
- Whether the PID recorded in the Docker labels is the actual long-lived owner process—not a `go run` wrapper or transient launcher.
- Whether `--rm` is sufficient for each invocation mode, and what cleanup responsibility remains after the host-side owner dies.
- Docker daemon errors, partial creation, interrupted CLI calls, and cleanup failures.

**Important lifecycle distinction:** a process cannot run its own cleanup after SIGKILL. Establish exactly when an orphan is guaranteed to be removed: immediately by an independent supervisor, at the next test invocation, or only after manual prune. State this contract plainly. Do not present next-run reconciliation as immediate cleanup. Decide whether the actual contract meets the stated container-sprawl objective or leaves a material operational gap.

## Review objective B — Establish a complete local testing strategy

Build an inventory of local testing entry points and classify each one:

- Hermetic/unit tests that must not require or contact Docker or external databases.
- Local integration tests that intentionally require Docker-managed services.
- Database-backed suites and their supported database versions.
- Sandbox/build tests that use container images.
- Tests requiring external credentials, hosted services, or owner-provided infrastructure.
- Tests intentionally skipped, and the precise reason for each skip.

For each category, establish:

- The canonical Taskfile/CLI command.
- Dependencies and prerequisites.
- Which process owns each container or external resource.
- How success and failure are detected.
- How cleanup is guaranteed or reconciled.
- How results and evidence are recorded.
- Whether the command can be safely repeated and run concurrently.

Identify test suites or commands that bypass the canonical local test runner, use mutable image tags, leave resources behind, or silently skip meaningful coverage.

Assess whether the local testing strategy has sufficient layers and gates to catch:
- Product regressions.
- Resource lifecycle regressions.
- Container leaks and stale-owner handling.
- Image drift.
- Incorrect skip classification.
- Tests that accidentally reach production/shared databases or external services.
- Integration paths that pass individually but fail when executed through the complete local workflow.

Do not conflate a successful focused test with proof that the entire local testing lifecycle is covered.

## Required adversarial test matrix

Verify existing tests and identify missing tests for at least:

| Scenario | Required invariant |
|---|---|
| Normal successful run | Owned containers are gone after exit |
| Test assertion failure | No avoidable container remains |
| Setup/creation failure | Partial resources are cleaned or reconciled |
| SIGINT / SIGTERM | Bounded shutdown and cleanup |
| SIGKILL | Orphan is reaped at the documented reconciliation point |
| Live owner | Its container is never reaped |
| PID reuse | Stale owner is not mistaken for a live owner |
| Unknown identity | Fail-safe behavior; no foreign deletion |
| Concurrent runs | Owners and containers remain isolated |
| Repeated interrupted runs | No accumulating Studio-owned orphans |
| Safe prune | Only confirmed stale managed containers are removed |
| Force prune | Explicitly scoped behavior; live/legacy removal cannot happen accidentally |
| Docker unavailable | Clear failure, no misleading success |
| Image verification | Required local and CI digests remain identical |

For missing cases, distinguish between a genuine product defect and a test-coverage gap. Where safe and practical, run focused, non-destructive reproductions. Never use foreign containers as test fixtures.

## Evidence review

Inspect `plans/evidence/vision/container-sprawl-evidence-v1.md` and independently verify the source code and relevant test output.

Check whether the evidence actually proves:
- One container per active gate run (or a documented count if a workflow requires more).
- Zero owned containers after normal completion.
- Correct orphan cleanup after the SIGKILL scenario.
- Preservation of a live-owner marker.
- Safe prune behavior.
- Identical PG18 digest in local configuration, CI service configuration, and the resolved Docker image identity.
- Digest pinning of the Go sandbox image.
- Correct treatment of the PG16 refusal-test exception.

Do not claim the whole local test strategy is green while the peer-blocked hermetic unit-root remains unresolved. Record that blocker separately and leave peer-owned files untouched.

## Deliverables

Create a review report under:

`plans/evidence/vision/local-test-lifecycle-adversarial-review-v1.md`

The report must contain:

1. **Verdict:** PASS, APPROVE WITH CONDITIONS, or BLOCKED.
2. **Commit identity and reviewed scope:** exact SHA and diff boundary.
3. **Lifecycle ownership map:** every local testing path and its container/resource owner.
4. **Lifecycle state analysis:** normal, failed, cancelled, interrupted, and orphan-recovery paths.
5. **Local testing strategy assessment:** inventory, categories, canonical commands, gaps, and unresolved dependencies.
6. **Adversarial test matrix:** PASS / FAIL / NOT TESTED, with evidence.
7. **Findings:** severity, exact file/line, invariant violated, concrete failure scenario, and reproduction or supporting evidence.
8. **Evidence assessment:** what is proven, what is only asserted, and what remains unverified.
9. **Minimal remediation recommendations:** only changes necessary to close genuine defects or material coverage gaps.

Use these severity levels:
- **Critical / High:** unsafe deletion, production/shared resource risk, unbounded resource leakage, or a lifecycle failure that invalidates the local testing process.
- **Medium:** a material lifecycle or testing-strategy gap that can produce misleading green results or recurring operational problems.
- **Low:** localized hardening or documentation gaps that do not undermine the core guarantees.

Do not generate findings for style preferences, speculative redesigns, or unrelated architecture concerns.

## Review discipline

- No code changes during this review.
- Do not fix peer-owned blockers.
- Do not repeat already-proven tests merely to produce more runs.
- Do not reopen previously accepted work without concrete contradictory evidence.
- Prefer deterministic regression tests over stress tests alone.
- Do not call the strategy complete merely because the new SIGKILL test passes.
- Do not call it blocked merely because the known peer-owned hermetic gate is blocked; isolate that dependency from findings against this commit.

End with a direct answer to these two questions:

**A. Does the implementation prevent Studio-owned container accumulation across the complete local testing lifecycle, including abnormal termination and repeated runs? What exact residual cleanup window remains?**

**B. Is the local testing strategy sufficiently complete, deterministic, repeatable, and safe to validate the whole product lifecycle locally? If not, what is the smallest set of structural changes and regression tests required?**

Only structural blockers should prevent approval. A bounded list of medium/low follow-ups may be recorded without turning the review into an endless review cycle.