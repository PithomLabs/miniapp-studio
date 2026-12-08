# Scoped Adversarial Code Review — Unified Local Test Lifecycle (prompt81/prompt2)

## Role and objective

Act as a senior Go infrastructure architect and adversarial code reviewer.

Review the implementation of prompt81/prompt2, reported COMPLETE and published on `vision-v2.2`.

Your objective is to determine whether the implementation genuinely establishes a safe, bounded, unified container/resource lifecycle across local testing, and whether its testing strategy and evidence substantiate the completion claims.

This is an independent verification, not a redesign. Challenge the implementation's invariants and evidence. Do not accept claims merely because the implementation plan or evidence report says they passed.

## 1. Establish the exact review target

The reported commit sequence is:

- `5cab22a` — G1–G7 implementation.
- `bba8d67` — fixup (gofmt and allowlist section counts).
- `2738680` — evidence publication commit, reported to contain no code changes.

The reported remote is `origin/vision-v2.2` at `2738680`.

Independently verify:
- Current branch, local HEAD, remote HEAD, and ancestry.
- Exact parent relationships and changed paths for all three commits.
- Whether `2738680` truly introduces evidence only and leaves implementation files unchanged.
- The exact implementation SHA whose tree the test evidence proves.
- Whether all proof bundles identify `bba8d67` and whether their tree/worktree claims are internally consistent.

Review the implementation diff from `936354b` through `bba8d67`, together with the evidence-only publication commit.

Do not assume the reported branch state remains current.

## 2. Strict review boundaries

Read-only review. Do not modify code, tests, plans, evidence, Taskfiles, or configuration. Do not commit, push, rebase, reset, clean, or stash.

Preserve all peer-owned work. In particular:
- Do not touch seed-UI implementation, `devseedui.go`, peer Taskfile hunks, or peer tests.
- Do not attempt to resolve the known shared-worktree hermetic blocker.
- Do not stop, remove, rename, or modify foreign containers.
- Do not run Docker global prune or remove shared images.
- Never run force-prune against the shared Docker daemon.
- Do not mutate production/shared Neon or execute destructive tests against unverified endpoints.
- Do not change CI provisioning or the T1 restriction.

Use source inspection, existing transcripts, deterministic fakes, and isolated disposable test resources. Any live Docker test must be explicitly scoped to resources created by that test.

Do not reopen previously accepted work without concrete contradictory evidence.

## 3. Review the shared lifecycle contract

Inspect `internal/testlifecycle` and every call site.

Verify the actual invariant:

**Only a positively verified dead owner may be reaped in safe mode. Live or unverifiable ownership must be preserved.**

Adversarially examine:

- PID, process-start-time, and boot-ID identity construction and comparison.
- `/proc/<pid>/stat` parsing, including process names containing spaces and closing parentheses.
- Boot-ID unavailable or unreadable behavior.
- Non-Linux and non-/proc degradation.
- PID reuse, reboot, PID namespaces, and host/container namespace assumptions.
- Empty, malformed, unknown, unreadable, EPERM, and ESRCH cases.
- Whether owner identity refers to the actual long-lived resource owner.
- Label schema consistency across Go and shell implementations.
- Whether sweep discovery is label-based and independent of resource naming.
- Races between creation, preflight sweep, prune, concurrent runs, and owner exit.
- Whether a resource can be created but never become discoverable by reconciliation.

Verify that comments, documentation, and implementation agree. In particular, do not describe a platform as supported when the implementation merely keeps every resource indefinitely.

## 4. Red-exit, shutdown, and cleanup correctness

Review the typed exit plumbing and lifecycle ownership in `cmd/studio`.

Verify:
- No lifecycle-owning path invokes `os.Exit` before cleanup.
- Errors and typed exit codes propagate without losing the original test failure.
- Cleanup executes after normal success, assertion failure, setup failure, cancellation, and partial creation.
- Cleanup uses a deadline independent of the cancelled test context.
- Individual Docker removals, sweep operations, and total cleanup are bounded.
- Removal errors do not prevent attempts on remaining eligible resources.
- Removed/kept/failed accounting is truthful and complete.
- Cleanup failure cannot produce a misleading green exit.
- First and second signal behavior is correct under actual process control flow.
- The second-signal escape cannot be swallowed, deadlock, or race with successful cleanup.
- Cancellation and cleanup do not accidentally kill another concurrent run's resource.

Pay particular attention to whether tests prove actual process behavior or only exercise an injected watcher seam.

Review the collision correction carefully: refused creation must never trigger a reap of a container owned by someone else. Verify created-gated cleanup and all ownership checks at every removal site.

## 5. Verify keep, prune, and collision semantics

Review the complete lifecycle of a keep-labeled resource:

- Creation under keep mode.
- Exemption from preflight and safe prune.
- Persistence after owner exit.
- Explicit release.
- Force-prune behavior.

Determine whether keep semantics are genuinely persistent and consistently enforced across every lane.

Verify that:
- Randomized names have appropriate collision resistance.
- A same-name foreign/live container is never removed.
- Pre-remove behavior cannot delete resources based on name alone.
- Safe prune does not remove unknown or unverifiable identities.
- Legacy cleanup is narrowly scoped and force-only.
- Force mode cannot accidentally broaden its matching scope.
- Partial removal failures still produce complete accounting.

## 6. Revalidate every container-producing lane

Independently re-inventory the current codebase. Use the original B1–B8 inventory as a baseline, not a closed list.

| Lane | Review target |
|---|---|
| B1 — server dockerSandbox | Naming, labels, owner identity, timeout behavior, orphan discovery and cleanup |
| B2 — sandbox.Runner | Shared ownership contract, run isolation, cancellation, reconciliation |
| B3 — migratedb | Unique names, labels, digest pinning, absence of blind pre-removal |
| B4 — PG16 refusal probe | On-demand exception, ownership, digest and reconciliation |
| B5 — runtime test-db shell | Label correctness, PID/starttime/boot identity, shell portability, cleanup and recovery |
| B6 — SOS bootstrap | Same checks as B5 |
| B7 — miniapp1 | Parked status and enforceable activation precondition |
| B8 — hostexec | Whether the verified latent implementation actually satisfies the contract before activation |

Also inspect the `mom estimator:db` manual-only classification and search for newly introduced or previously missed Docker/container creation paths.

For each active lane, establish:
- Exact resource creation point.
- Resource owner.
- Discoverability by the common reconciler.
- Cleanup on normal and abnormal termination.
- Regression tests and actual evidence.
- Residual orphan window.

Do not treat shared labels or flag-pin tests as proof of full lifecycle correctness.

B5/B6 live runs were reported NOT RUN. Determine whether static syntax/field-math tests adequately establish their safety, and state what remains unproven. Do not run them against shared or foreign infrastructure.

B7 and B8 must remain explicitly classified; do not quietly activate them.

## 7. Review the database endpoint guard

Inspect the `kernel:test:db` implementation and its actual invocation boundaries.

Verify that the guard:
- Runs before any destructive or TRUNCATE-capable test.
- Rejects production/shared or unverifiable endpoints.
- Correctly handles DSN parsing, host normalization, ports, IPv4, IPv6, sockets, malformed URLs, credentials, and keyword DSNs.
- Does not trust a caller-provided marker without verifying endpoint identity.
- Requires the intended Neon marker handshake before Neon-backed destructive tests.
- Cannot be bypassed by direct package test invocation or an alternate Taskfile target.
- Cannot be bypassed through environment-variable precedence or a second DSN variable.
- Preserves the intended loopback PG18 local testing path.

The evidence proves the guard's live drill on disposable loopback PG18, but the k18 Neon stamp and Neon test run were NOT RUN. Verify the code contract independently and classify the Neon live path as externally unverified until owner-terminal evidence exists.

Check that count expectations and skip accounting are mechanically enforced rather than merely described.

## 8. Review the testing strategy as a whole

Verify that local test categories and canonical commands are complete and accurate:

- Hermetic/unit.
- Docker-backed integration.
- Database-backed.
- Sandbox/build.
- Hosted/owner-infrastructure.
- Parked/manual-only.

Search for resource-producing paths missing from the strategy document, raw database DSNs, mutable image tags, hidden skips, and commands that bypass the canonical runner or endpoint guard.

Verify that each category clearly identifies prerequisites, resource ownership, permitted dependencies, cleanup/reconciliation, skip conditions, and expected evidence.

Distinguish carefully between:
- The isolated clean-tree hermetic gate passing.
- The shared worktree remaining peer-blocked.
- The local Docker-backed tests passing.
- The hosted/Neon owner-terminal work not yet executed.

Do not conflate these separate environments or claim broader coverage than the evidence supports.

## 9. Independently verify the evidence

Inspect:

`plans/evidence/vision/local-test-lifecycle-evidence-v2.md`

`plans/evidence/vision/local-test-lifecycle-transcripts-v1.log`

Also inspect the referenced machine-readable proof bundles and test output where available.

Verify:
- Exact tested SHA and clean worktree identity.
- Proof bundles match `bba8d67`.
- Test results and pass/fail/skip counts by recounting source artifacts.
- The 22/22 lifecycle test claim.
- `cmd/studio` 360/0/4 and `server` 139/0/0.
- Standalone `testdb` 21/0/3 and its exact head.
- `migratedb` standalone success.
- `kernel:test` 200/53/8 countcheck.
- Policy and endpoint guard results.
- PG18 digest consistency across shared primitive, CI, both shell scripts, and resolved RepoDigest.
- Go sandbox and PG16 digest pins.
- DURING=1 and AFTER=0 container observations.
- The prune result of removed=1, kept=0, failed=0.
- Whether the removed B1 `studio-validate-*` resource was genuinely an orphan owned by the completed test process.
- Whether the transcript and the evidence report describe the same runs.

Be precise: AFTER=0 for the `studio-devtest-*` prefix does not establish zero containers across every Studio lane. The prune transcript separately demonstrates recovery of a B1 resource. Do not collapse those two observations into one claim.

Treat B5/B6 live runs, k18 Neon verification, and owner dependencies as NOT RUN unless new evidence is present in the target tree.

## 10. Required adversarial test matrix

Report PASS / FAIL / NOT TESTED with source/test/evidence references:

1. Normal success cleanup.
2. Red-exit cleanup.
3. Setup/partial-creation cleanup.
4. First signal cleanup.
5. Second-signal escape during stuck cleanup.
6. Docker removal timeout.
7. Continue-on-error sweep accounting.
8. SIGKILL orphan recovery at next reconciliation.
9. Live-owner preservation.
10. PID reuse and boot identity.
11. Unknown/malformed identity fail-safe.
12. Cross-lane orphan discovery.
13. Collision refusal without collateral deletion.
14. Concurrent-run isolation.
15. Persistent keep across subsequent preflight and prune.
16. Safe versus force prune boundaries.
17. Docker unavailable behavior.
18. Non-/proc safe degradation.
19. B5/B6 shell lifecycle and identity.
20. Database endpoint guard before destructive tests.
21. Neon marker handshake.
22. Image pin and identity consistency.
23. Evidence provenance and exact-tree reproduction.

Distinguish code defects from missing coverage and environment-dependent proof.

## 11. Findings and verdict

Create:

`plans/evidence/vision/local-test-lifecycle-adversarial-review-v2.md`

Use severity:
- **Critical / High:** risk of foreign or shared-resource deletion, unsafe DB mutation, unbounded active-lane leakage, or false-green testing.
- **Medium:** material lifecycle or test-strategy gap affecting repeatability, cleanup, or correctness.
- **Low:** documentation, portability, or localized hardening that does not undermine the core contract.

Every finding must include:
- Severity.
- Exact file and line.
- Violated invariant.
- Concrete failure scenario.
- Supporting source or test evidence.
- Whether reproducible and how.
- Minimal structural correction, if needed.

Choose one verdict:

- **PASS:** no structural blockers; residuals are bounded, explicitly documented, and do not undermine the local testing guarantees.
- **APPROVE WITH CONDITIONS:** core contract is sound, but a finite set of material follow-ups or owner-terminal proofs remain.
- **BLOCKED:** a structural defect undermines safe ownership, cleanup/reconciliation, database protection, or trustworthy test results.

Do not block solely because the shared worktree has the known peer-owned hermetic issue, B5/B6 have not had live runs, or the k18 Neon run remains owner-terminal. Assess whether the underlying implementation is structurally safe and report those proof gaps separately.

Do not approve solely because the reported test counts are green.

## 12. Direct questions the report must answer

**A.** Does the implementation now provide one coherent, safe ownership and recovery contract across every active local container-producing lane? Identify any bypass or inconsistent behavior.

**B.** Are red exits, bounded cleanup, two-stage signals, PID reuse, reboot identity, unknown ownership, collision handling, keep semantics, and cross-lane reconciliation structurally correct?

**C.** Can local database-backed testing accidentally mutate production/shared infrastructure through an unguarded path?

**D.** Does the evidence substantiate the COMPLETE claim at the exact implementation SHA? Separate proven behavior, source-only confidence, untested live lanes, and owner dependencies.

**E.** What is the exact residual cleanup guarantee, including SIGKILL, second-signal escape, non-recurring runs, keep-labeled resources, legacy resources, and non-/proc platforms?

End with the smallest defensible set of required actions. No endless review cycle: only structural blockers should prevent approval.