# Implementation Prompt — Unified Local Test Resource Lifecycle and Testing Strategy

## Role

Act as the senior infrastructure architect and implementation engineer for Miniapp Studio.

Implement the structural corrections identified in:

`plans/evidence/vision/local-test-lifecycle-adversarial-review-v1.md`

The objective is twofold:

1. Prevent Studio-owned containers from accumulating across the complete active local-testing lifecycle, including test failures, cancellation, process crashes, SIGKILL, and repeated runs.
2. Establish a deterministic, repeatable, safe local testing strategy that gives us reliable evidence for the entire product—not just the primary `dev test` command.

Solve the underlying lifecycle and ownership problems. Do not apply isolated patches that make individual findings disappear while leaving the same failure modes elsewhere.

You are authorized to investigate, design, implement, test, and document the necessary changes within the scope below.

## 1. Preserve repository and ownership boundaries

Before doing anything:

- Verify the current branch, local HEAD, remote HEAD, and working-tree state.
- Verify whether `936354b` is still the applicable base. Do not assume the branch or commit has remained unchanged.
- Identify dirty files, peer-owned work, and unrelated changes.
- Preserve all existing uncommitted work. Never reset, clean, stash, rebase, or overwrite peer changes.
- Do not touch peer-owned seed-UI implementation, `devseedui.go`, or its Taskfile hunks.
- Do not stop or remove foreign containers, delete shared images, or run global Docker prune.
- Do not alter the T1 CI provisioning restriction or introduce shared/production database mutations.
- Keep the PG16 refusal-test exception and the existing digest-pinned PG18/Go decisions.

Do not let the known peer-blocked hermetic unit-root prevent implementation of this work. Record that dependency separately.

## 2. Establish one lifecycle contract for local test resources

The fundamental problem is that multiple test paths independently create containers and depend on different cleanup mechanisms. Defers, shell traps, `TestMain`, `--rm`, and individual signal handlers do not collectively provide a reliable lifecycle.

Establish one coherent resource-ownership contract for every active local testing path that creates Docker containers.

The contract must establish:

- A unique test-run identity.
- Explicit resource ownership.
- A consistent Studio-managed resource label schema.
- Owner identity that cannot be confused by PID reuse.
- A documented relationship between the owner process and its container.
- Safe behavior for dead, live, malformed, unreadable, or unknown owner identity.
- A defined cleanup and reconciliation policy.
- A documented debugging/keep policy.
- Bounded cleanup and observable cleanup failures.

Use the existing implementation where sound. Introduce a shared lifecycle primitive only where it removes genuine duplication and makes the ownership contract enforceable.

Do not introduce a large framework or an unnecessary daemon.

### Owner identity and recovery

The ownership identity must distinguish a genuinely live owner from a recycled PID. Evaluate whether the current PID + process-start-time identity also needs a host boot identity to prevent stale identity collisions across reboots.

Unknown or unverifiable ownership must never be interpreted as confirmed-dead ownership in safe mode.

Explicitly establish the supported operating-system and Docker-daemon assumptions. Where reliable owner verification is unavailable, fail safely and document the limitation rather than claiming unsupported portability.

All active local test container paths must participate in the same recovery contract. A future invocation or explicit prune operation must be able to discover and safely reconcile abandoned Studio-owned resources, regardless of which active test lane created them.

SIGKILL cannot run in-process cleanup. Do not pretend otherwise. The supported guarantee must state precisely that abnormal-death recovery occurs at the next reconciliation point unless an actual independent supervisor is implemented.

## 3. Correct the primary dev-test command architecture

Fix the underlying control-flow defect in `cmd/studio/devtestlocal.go`.

The lifecycle-owning operation must not call `os.Exit` before its cleanup responsibility has completed.

Refactor command execution so that:

- The operation returns an exit result/error through normal control flow.
- Resource cleanup belongs to a lifecycle boundary that always executes.
- The outermost process boundary performs the final exit only after cleanup has completed or its bounded deadline has expired.
- A failing test, failed gate, setup error, and ordinary return all follow the same cleanup contract.

Do not merely add another manual `reap()` call immediately before the existing `os.Exit`. That would duplicate cleanup logic and leave future early exits vulnerable to the same defect.

Add a deterministic regression test that causes a gate failure and proves that no avoidable managed container remains afterward.

## 4. Make shutdown and cleanup bounded

Correct the signal and Docker-removal lifecycle.

Required behavior:

- First SIGINT/SIGTERM initiates graceful cancellation of the test operation.
- Cleanup runs with a bounded deadline independent of an already-cancelled test context.
- A second termination signal provides a documented, effective escape from a stuck shutdown.
- Docker removal cannot hang indefinitely.
- Cleanup attempts all eligible resources even if one removal fails.
- Final output reports removed, kept, and failed resources.
- A nonzero result is returned when cleanup fails; failures must not be silently swallowed.

Do not turn cleanup into an uninterruptible operation. Do not let a failed removal silently become a green test result.

Add deterministic tests for:
- A Docker removal operation that hangs.
- A second signal during shutdown.
- Several orphan containers where one removal fails.
- Partial setup failure.
- Cleanup after a test assertion failure.

Use injected command runners or equivalent deterministic seams. Avoid tests that depend on timing luck or stress alone.

## 5. Remove unsafe naming and ownership assumptions

Correct the current pre-remove behavior.

A process must never remove a same-named container merely because its name matches the current PID.

Prefer collision-resistant per-run names and fail-closed creation over deleting a potentially live container. If any pre-existing resource must be removed, verify its ownership before removal.

Test a deliberate name collision with a live, differently owned container and prove that it is preserved.

Correct the `--keep` semantic. A container deliberately retained for debugging must not be silently removed by the next preflight sweep. Represent that intent explicitly in resource metadata, define how the resource is eventually released, and ensure normal safe-mode reconciliation respects it.

Reconcile the malformed-PID behavior and header documentation. A malformed or unverifiable identity must follow one consistent fail-safe rule.

Correct the non-`/proc` behavior: implement a real supported-platform mechanism or explicitly degrade safely. Comments and documentation must describe actual behavior.

## 6. Cover every active container-producing test lane

Use the review's B1–B8 inventory as the starting point. Revalidate it against the current tree.

| Lane | Required treatment |
|---|---|
| B1 — server `dockerSandbox` | Give its containers discoverable ownership and abnormal-exit recovery. |
| B2 — `sandbox.Runner` | Integrate its run containers into the lifecycle contract; preserve its existing execution semantics. |
| B3 — migratedb `pgproxy_test.go` | Eliminate fixed-name ownership ambiguity and make abandoned resources reconcilable. |
| B4 — PG16 refusal probe | Preserve its on-demand exception while making its lifecycle discoverable and safe. |
| B5 — runtime test scripts | Replace trap-only lifecycle guarantees with shared ownership metadata and recoverability. |
| B6 — SOS bootstrap | Apply the same contract without broadening cleanup scope. |
| B7 — parked miniapp1 DB tasks | Explicitly classify as parked/manual infrastructure or bring them under the contract before activating them. |
| B8 — hostexec broker | Verify whether its existing manager already satisfies the common contract; integrate only where a real gap exists. |

Do not force all paths into an identical implementation if their execution models genuinely differ. They must, however, satisfy the same ownership, safety, recovery, and evidence invariants.

Do not leave active local testing lanes with unbounded orphan accumulation simply because they are outside `devtestlocal.go`.

Never remove unlabeled or foreign resources using broad name matching in ordinary safe mode. Legacy cleanup must remain explicit and narrowly scoped.

## 7. Make the testing strategy enforceable

Produce a canonical local testing strategy that distinguishes:

1. Hermetic/unit tests.
2. Docker-backed local integration tests.
3. Database-backed suites.
4. Sandbox/build tests.
5. Owner-infrastructure-only and hosted tests.
6. Parked/manual workflows.

For each category, document the canonical Taskfile command, prerequisites, allowed external dependencies, resource owner, cleanup contract, skip rules, and expected evidence.

Ensure the testing strategy cannot accidentally validate production or shared databases through a raw DSN. Investigate the existing `kernel:test:db` path specifically: its raw environment DSN and destructive `TRUNCATE` behavior require an enforceable endpoint guard, not merely an owner-only convention.

Use the existing database endpoint policy and test infrastructure where applicable. Refuse production/shared endpoints and fail closed when endpoint identity cannot be established.

Maintain the existing separation between hermetic and database-backed gates. Do not weaken skip classification, introduce silent skips, or provision databases in GitHub Actions.

## 8. Regression coverage

Add deterministic regression tests for the actual invariants, not merely implementation details.

At minimum, cover:

- Successful run leaves no managed resources.
- Failing test leaves no avoidable managed resources.
- Setup failure leaves no avoidable partial resources.
- SIGINT/SIGTERM performs bounded cleanup.
- Second signal escapes stuck cleanup.
- SIGKILL leaves a discoverable orphan that the next reconciliation removes.
- Live owner survives reconciliation.
- PID reuse does not preserve a stale resource.
- Unknown or malformed owner identity is preserved in safe mode.
- Name collision never removes another owner's resource.
- Concurrent runs do not interfere with each other.
- Repeated interrupted runs do not accumulate active-lane orphans.
- `--keep` survives subsequent preflight.
- Prune continues after individual removal failures and reports the complete result.
- Force behavior is explicit and narrowly scoped.
- Docker unavailability is a clear failure, never a false green.
- All active container-producing lanes are discoverable by reconciliation.
- Image identity remains pinned and verified.

Where practical, use subprocess-based tests for signal and process-death behavior. Use fakes for deterministic error injection. Keep a small number of true Docker-backed lifecycle tests to verify the real daemon interaction.

Tests must verify the resource state before and after execution, not just assert that a cleanup function was called.

## 9. Evidence and verification

After implementation, produce a new evidence report:

`plans/evidence/vision/local-test-lifecycle-evidence-v2.md`

The report must identify:

- Exact tested commit SHA.
- Clean/dirty worktree state and any preserved peer changes.
- Canonical commands executed.
- Every active local container lane and its coverage status.
- Test results, pass/fail/skip counts, and exit statuses.
- Resource counts during and after representative runs.
- Red-exit, signal, and SIGKILL regression evidence.
- Prune output, including removed/kept/failed counts.
- Image digests and local/CI identity verification.
- Database endpoint-guard results.
- Every untested or externally blocked dependency.

The fresh proof must be generated from the exact final target tree—not copied from its parent or a dirty predecessor.

At minimum, execute:
- The new lifecycle regression suite.
- Focused tests for every changed package.
- The hermetic gate.
- The canonical local Docker-backed gate.
- The standalone database-backed test path.
- The policy and endpoint-guard checks.

Capture actual DURING and AFTER container-state transcripts. Capture the prune invocation's real output. Do not report an asserted result as proven evidence.

The peer-blocked hermetic unit-root must be reported as a separate dependency, with the exact failure and unresolved skip count. Do not touch peer files or fabricate a green result.

## 10. Execution discipline and completion criteria

Implement in small, logically grouped changes. After each group, run its focused tests before proceeding.

Do not redesign unrelated systems, reopen accepted architecture decisions without contradictory evidence, or add layers of abstraction without a demonstrated need.

Do not stop after fixing R1 and R7 if active bypass lanes still violate the stated lifecycle objective.

Do not expand the scope into shared Docker image cleanup, CI database provisioning, production databases, or peer-owned UI implementation.

Completion requires:

1. Red-exit cleanup is structurally guaranteed.
2. Shutdown and cleanup are bounded and observable.
3. Every active local test container lane participates in the documented ownership and recovery contract.
4. Safe reconciliation cannot delete live, foreign, or unverifiable resources.
5. Debug-retained containers have persistent, explicit semantics.
6. Local testing commands and coverage form a documented, enforceable strategy.
7. Deterministic regression coverage verifies the lifecycle invariants.
8. Fresh evidence is captured from the exact final clean target tree.

Commit the completed implementation and evidence on the authorized branch. Do not overwrite or absorb unrelated peer work. Push only the intended branch and verify the remote SHA matches the final implementation commit.

## Final response

Provide a direct verdict: COMPLETE, PARTIALLY COMPLETE, or BLOCKED.

List only:
- Structural changes implemented.
- Tests and evidence actually verified.
- Remaining owner/peer dependencies.
- Any active local testing lane that still has a documented residual cleanup window.

Do not claim immediate SIGKILL cleanup. State the exact next-reconciliation guarantee.

The goal is a reliable local testing system, not a green report produced by fixing only the currently visible failure.