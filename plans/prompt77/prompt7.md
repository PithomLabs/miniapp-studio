This prompt gives the coding agent authority to implement the overhaul, not merely write another plan. It explicitly directs the agent to solve the underlying architectural problems, preserve every important proof, and demonstrate that the new approach is materially faster without weakening guarantees.

# Implementation Directive: Testing Strategy Overhaul — Root-Cause Remediation

You are the senior engineer responsible for overhauling the testing architecture of this repository.

This is an implementation assignment, not a request for another proposal. Investigate the existing implementation, identify the actual causes of excessive testing time and unreliable results, and implement a durable solution.

You have authority to implement the testing-strategy overhaul described below within the stated boundaries. Do not stop after producing a plan or documentation. Do not ask for approval at every stage. Make sound engineering decisions within scope and report genuine structural blockers.

## 1. The objective

Our testing process is consuming an unacceptable amount of engineering time. The recent S5/R10 Neon testing experience exposed structural problems:

- Ordinary PostgreSQL integration tests are unnecessarily dependent on a slow hosted Neon endpoint.
- The test pyramid is inverted: expensive hosted testing is doing work that can be proven locally.
- Timing-sensitive tests are coupled to real wall-clock behavior and database latency.
- Fixed timeout budgets conceal the actual source of delays.
- Database provisioning repeatedly replays migrations.
- Schema-dependent test helpers are manually maintained and drift.
- Failure output does not reliably distinguish product defects, test defects, infrastructure failures, and harness failures.
- Hosted proof is duplicated rather than limited to hosted-specific properties.

The objective is to preserve the same guarantees and rigor while dramatically reducing unnecessary execution time.

**Core principle: Prove each invariant at the cheapest environment that can genuinely establish it. Use Neon only for behavior that requires Neon or the real hosted connection path.**

Do not optimize by deleting tests, reducing assertions, hiding failures, widening timeouts indiscriminately, substituting mocks for PostgreSQL, or moving difficult tests into indefinite quarantine.

The desired result is a trustworthy, repeatable, efficient local testing gate that engineers can run routinely.

## 2. Source material and incident evidence

Read the DB testing postmortem supplied with this assignment (`devtest.md`). Also inspect the existing repository evidence referenced there, including:

- `plans/evidence/v0-impl/sb5-*`
- `plans/prompt77/devtest.log`
- `plans/prompt77/devtest2.log`, if present
- `plans/prompt77/todo.md`
- Existing Taskfiles, database helpers, test runners, CI configuration and database environment policy.

The postmortem is an incident record, not a complete specification. Verify its conclusions against the implementation. Do not assume an interpretation is correct merely because it appears in the document.

Important findings to investigate:

1. Neon package execution was approximately 10–50 times slower than comparable Docker execution.
2. R4 readiness initially failed because the probe used a fixed 30-second readiness loop, not because the product failed.
3. Kernel timing-sensitive tests failed repeatedly against Neon while corresponding Docker tests passed.
4. The `dev:test` package timeouts concealed accumulated execution time in earlier tests.
5. A manually maintained TRUNCATE list drifted from the actual migration-defined foreign-key relationships.
6. The PG16/PG18 endpoint filenames did not guarantee distinct PostgreSQL versions; two DSN files were accidentally identical.
7. `migratedb/ops.go:SetVersion` contains a potentially unbounded `database/sql` transaction commit that can outlive the advertised operation deadline.
8. The testing process has already established useful self-capturing transcript and safe interruption practices. Preserve and improve them.

Do not conclude that every Neon failure was harmless. A test that times out before reaching its assertion has not established that the assertion is correct. Preserve uncertainty honestly.

## 3. First: protect the current repository and running tests

Before making changes:

1. Inspect the current branch, HEAD, staged and unstaged changes, untracked files and relevant ignored files.
2. Identify the active `dev:test` process and any Docker containers, PostgreSQL instances and databases it owns.
3. If the run is still active, do not kill, restart, alter, or interfere with it. Do not modify files or shared infrastructure in a way that can contaminate its results.
4. Capture its process state and available progress/evidence. Once it naturally finishes or exits, preserve its complete transcript, exit status and final test summary.
5. Do not overwrite `devtest.log`, `devtest2.log`, previous evidence or tracker history.
6. Preserve all existing dirty and uncommitted work. Never reset, clean, stash, rebase, discard or overwrite unrelated changes.

Do not launch competing tests against the same Neon branch or run-owned database while the existing execution is active.

Once safe to proceed, implement in bounded, verifiable stages. Do not wait indefinitely for a process; report an actual blocker if it prevents safe implementation.

## 4. Non-negotiable architectural boundaries

The overhaul must preserve these boundaries:

- PostgreSQL remains the database.
- Neon remains the hosted/production PostgreSQL provider.
- Docker PostgreSQL is local test infrastructure, not a replacement production provider.
- Production TLS and endpoint verification remain strict: `sslmode=verify-full`.
- The established repository-wide PostgreSQL 18 standard is the ordinary Studio test baseline. Do not reintroduce PG16 into the Studio matrix without identifying a current, explicit compatibility requirement.
- Do not automatically expand this work into the separate root `api/` module or its implementation plan.
- Do not introduce new Kernel primitives or alter frozen K1–K8 contracts.
- Do not expand the frozen T1 package catalogue.
- Do not change unrelated Studio or Miniapp functionality.
- Do not change release, deployment, migration or credential authority as a side effect of testing improvements.
- Do not commit, tag, push, deploy or publish anything.

Testing internals and package-private testability may be improved where justified, without changing frozen public contracts.

The existing Docker-first requirement is mandatory:

**Do not connect to Neon, inspect/use Neon DSNs, create branches, run hosted migrations or execute Neon tests until every required feasible local Docker PostgreSQL gate is green for the exact source state being tested.**

If Docker is unavailable, or the local gate has a genuine failure or unexpected skip, stop before Neon. Do not substitute Neon as a fallback.

After local gates pass, prepare the narrow Neon proof stage and its owner-execution instructions. Do not silently perform owner-authorized hosted actions without the required separate authorization.

## 5. Build the correct test architecture

Implement a four-tier testing model.

### T0 — Hermetic tests

No external database or service.

Cover:

- Pure business logic.
- Validation and parsing.
- State transitions.
- Deterministic error classification.
- Logical time calculations.
- Retry and backoff decisions.
- Pure security and authorization decisions where database integration is not required.

These should be fast and routinely executed.

### T1 — Local PostgreSQL integration

Use disposable Docker PostgreSQL 18.

This is the main database testing tier. Preserve actual SQL execution and real PostgreSQL behavior.

Cover:

- Actual migrations and supported upgrades.
- SQL semantics and transaction boundaries.
- Foreign-key behavior.
- Constraints and uniqueness.
- RLS and restricted-role behavior.
- Advisory-lock arbitration.
- Multiple-connection contention.
- Atomicity and idempotency.
- Lease ownership and fencing.
- Durable effects and UNKNOWN outcome reconciliation.
- Crash/restart recovery.
- Schema-dependent test infrastructure.

These tests must exercise real PostgreSQL. Do not replace them with SQLite, mocks or an in-memory imitation.

### T2 — Hosted Neon proof

Keep this small and intentional.

Only include tests that prove something unavailable or materially different in the Docker tier, such as:

- Required TLS and `verify-full` behavior.
- Actual Neon endpoint and branch identity.
- Real hosted connection establishment and lifecycle.
- Neon-specific compute suspension/resumption behavior where relevant.
- Hosted database role and permission verification.
- Representative real application connection/read/write behavior.
- Other demonstrably hosted-specific contracts.

For every test retained in this tier, record what additional property Neon establishes that the Docker suite cannot establish.

"Production parity" by itself is not an adequate reason to run an entire ordinary SQL suite on Neon.

Do not make the percentage of tests running on Neon a fixed target. The proof purpose determines placement.

### T3 — Application and release acceptance

Preserve required end-to-end checks such as:

- MCP T2.
- Independent probes.
- Real application integration.
- Deployment-related acceptance.
- Release-specific checks.

Do not remove an acceptance test simply because lower tiers are green.

## 6. Implement a reliable local test command

Inspect the existing Taskfiles and naming conventions before changing them. Preserve compatible interfaces where practical.

The desired task responsibilities are:

- `dev:check`: formatting, vet, build and fast hermetic checks.
- `dev:test`: complete ordinary local gate, including Docker PostgreSQL integration.
- `dev:test:focused`: selected package/component tests for fast feedback.
- `dev:test:neon`: only the narrow hosted proof suite.
- `dev:test:release`: the explicitly required full release acceptance sequence.

Adapt task names to existing conventions rather than blindly introducing duplicates.

`dev:test` must no longer implicitly require Neon.

It must:

1. Verify Docker is available.
2. Start or acquire its own disposable PostgreSQL 18 test infrastructure.
3. Verify the actual running PostgreSQL version.
4. Provision isolated test databases.
5. Execute all required local tests.
6. Collect structured results and diagnostics.
7. Reap run-owned resources even on failure or interruption.
8. Exit nonzero on genuine failures or unexpected required-test skips.

If Docker is unavailable, fail with an actionable error. Never silently fall back to Neon or a different database.

### Database endpoint policy

Investigate the current `dbenv` implementation carefully.

Do not globally relax production endpoint restrictions just to make tests work.

Provide a clearly explicit, test-only way for authorized test code to use the disposable local PostgreSQL endpoint. It must be impossible for ordinary production application initialization to accidentally select the local-test policy.

Prove both sides:

- The explicit local test mode accepts its intended disposable Docker endpoint.
- The normal production/deployment path continues to reject local or unapproved endpoints and enforces the required hosted endpoint and TLS contract.

Add negative tests. A comment or naming convention is insufficient.

Do not weaken the fail-closed behavior of the production database policy.

## 7. Machine-verifiable Docker-first proof

A successful local run must create a machine-readable evidence record.

At minimum record:

- HEAD commit.
- Branch.
- Whether the worktree was dirty.
- A reproducible source fingerprint covering relevant tracked and untracked source, migrations, test code, database configuration, Taskfiles and dependency/image pins.
- Actual PostgreSQL version and image identity.
- Exact executed tasks.
- Per-package and total test counts.
- Passes, failures and skips, with reasons.
- Exit statuses.
- Start/end timestamps and durations.
- Relevant non-secret diagnostics.

Never record raw DSNs, passwords, credentials, tokens or secret values. Use metadata and safe fingerprints.

The Neon gate must verify that the Docker proof exists and corresponds to the exact source/test configuration being hosted-tested.

A source or migration change after the Docker run invalidates the proof.

A stale green record must never authorize Neon execution.

The gate must also verify the endpoint actually in use, not trust environment-variable filenames. Detect duplicate endpoints and mismatched PostgreSQL versions. Never claim a PG16/PG18 matrix was tested merely because two files have those names.

## 8. Solve database provisioning at its source

Investigate the current per-package migration cost.

Implement verified PostgreSQL template-based provisioning where appropriate.

Preferred sequence:

1. Start the disposable test PostgreSQL cluster.
2. Create a genuinely fresh database.
3. Execute the real migration chain through the actual production migration path.
4. Apply only documented baseline fixtures.
5. Verify migration version, schema identity, extensions, required configuration and roles.
6. Close all sessions to the template database.
7. Create disposable databases from the verified template for independent package/worker execution.
8. Reap all run-owned databases after execution.

The template identity must include at least:

- PostgreSQL image/version identity.
- Migration-chain/content fingerprint.
- Required extensions and database configuration.
- Baseline fixture identity.

Important restrictions:

- A template is a provisioning optimization, not a substitute for migration testing.
- Keep dedicated fresh-database migration tests.
- Keep supported upgrade/downgrade and round-trip tests.
- Do not maintain an independently hand-written schema dump that becomes a second source of truth.
- Account for cluster-global roles and permissions, which are not copied as database contents.
- Respect PostgreSQL's restrictions on connections to a template during cloning.
- Never run broad cascading cleanup against a database that is not a disposable, run-owned test database.

Measure the provisioning time before and after implementation.

Choose database isolation based on the existing test architecture. Prefer one database per package or isolated worker where it prevents cross-package contamination. Reuse transactions only where rollback semantics are genuinely sufficient.

Do not introduce excessive database creation overhead for every individual test unless isolation requires it.

## 9. Fix timing-sensitive tests without weakening their proofs

Inventory timing-dependent tests, particularly Kernel fencing, renewal, redrive and single-charge scenarios.

Identify which assertions are testing:

- Logical time.
- PostgreSQL's own clock.
- Actual lock arbitration.
- Worker scheduling.
- Network behavior.
- Process liveness.

Do not treat these as interchangeable.

### Logical time

Introduce controllable clocks only where package-owned logic genuinely depends on time.

Use the existing `evalkit` precedent where appropriate.

Examples include:

- Expiration calculations.
- Retry/backoff scheduling.
- Lease deadline calculations.
- Logical timeout decisions.

Do not introduce a new Kernel primitive or alter frozen Kernel interfaces to accomplish this.

### Real PostgreSQL concurrency

Keep real multiple-connection PostgreSQL tests.

Replace fragile sleep-based orchestration with deterministic barriers, channels, explicit test coordination and persisted-outcome assertions wherever possible.

A strong fencing test should establish a known sequence:

1. Worker A obtains ownership.
2. Worker A pauses at a known synchronization point.
3. The test causes or establishes the expiration/ownership transition.
4. Worker B acquires ownership.
5. Worker A resumes.
6. The stale operation is rejected.
7. The persisted result proves that the stale worker did not complete the protected action.

The exact sequence must match the real implementation's semantics.

Do not use a fake clock to pretend PostgreSQL's own clock has advanced. Do not replace real advisory-lock arbitration with mocks.

Use real wall-clock bounds only for operations that genuinely require them. Make the bounds generous enough for supported local environments but finite, diagnosed and justified.

No timeout widening without root-cause analysis.

## 10. Every wait must be bounded and diagnosable

Establish a common pattern for process readiness, endpoint readiness, migrations, locks and other blocking operations:

- Explicit finite deadline.
- Active liveness or progress probe.
- Immediate detection of process death or connection failure.
- Elapsed-time reporting.
- Current state and last-progress information.
- Relevant process/log/lock diagnostics on failure.
- Correct cancellation and cleanup.

Reuse the proven R4 readiness approach where appropriate.

Do not turn a slow service into a false product failure. Do not wait indefinitely for a dead service.

Distinguish:

- Alive but slow.
- Not ready yet.
- Dead.
- Unreachable.
- Stuck with no progress.
- Deadline exceeded.
- Genuine product assertion failure.

### Critical production correctness finding

Investigate `migratedb/ops.go:SetVersion`.

The reported issue is that a `database/sql` transaction commit can escape the operation's advertised deadline. Do not patch this by merely adding another timer around the call.

Determine the actual transaction and driver behavior. Implement a correct bounded operation with explicit reconciliation of ambiguous commit outcomes, or create a separately tracked, precisely specified production correctness work item if a safe fix requires separate authority or scope.

A client-side timeout does not prove that PostgreSQL rolled back.

Tests must demonstrate:

- Normal commit.
- Commit failure before persistence.
- Ambiguous outcome where commit may have landed but the client loses confirmation.
- Reconciliation through an independent connection.
- Safe subsequent retry without corrupting or duplicating state.

Never report a definite rollback when the outcome is UNKNOWN.

## 11. Eliminate duplicated schema contracts

Generalize the TRUNCATE incident.

For each test helper or runtime inventory that must track schema changes, investigate whether the contract can be derived from PostgreSQL catalogs instead of maintained manually.

Prioritize:

- Test cleanup/TRUNCATE relationships.
- Foreign-key dependencies.
- Seed inventories.
- RLS policy expectations.
- Role/grant inventories where appropriate.

Preferred approach:

1. Derive runtime facts from the actual database catalog where reliable.
2. Keep one canonical implementation of each contract.
3. Add static migration-closure guards where runtime derivation cannot establish the required invariant.
4. Add negative controls demonstrating that omissions are caught.
5. Document intentional exceptions explicitly.

A simplistic SQL text scanner must not be treated as infallible. Investigate conditional SQL, CREATE/ALTER forms and dynamic migration constructs.

Avoid replacing one manually maintained list with a fragile second parser.

## 12. Structured test evidence and failure classification

Use `go test -json` or an equivalent structured event stream as the primary test-event source.

Produce a useful summary containing:

- Total duration.
- Per-package duration.
- Individual slow tests.
- Pass/fail/skip counts.
- The earliest causal failure.
- Error and stack trace.
- Last recorded progress.
- Active process and database state for timeouts.
- Infrastructure and harness errors.

Classify failures explicitly:

- Product assertion failure.
- Product deadlock or safety invariant violation.
- Test setup/fixture failure.
- Database provisioning failure.
- Docker/infrastructure failure.
- Hosted endpoint/readiness failure.
- Test harness/runner failure.
- Timeout/deadline.
- Cancellation/interruption.
- Explicitly approved skip.

Do not interpret the test named in an outer timeout as automatically being the root cause.

Keep self-capturing transcripts as the zero-CLI owner workflow. Scripts should allocate unique log paths, protect credentials, print the evidence path, and preserve complete exit status. Humans should not need to assemble transcripts manually.

Preserve clean Ctrl-C behavior and verify that interrupted runs leave no run-owned database or infrastructure residue.

## 13. Slow and flaky tests: classify without hiding them

Track per-test duration over actual runs.

Use three explicit statuses:

**Normal gate:** Required for routine local and CI confidence.

**Extended gate:** Expensive but required before the relevant release.

**Quarantined investigation:** Temporarily excluded from the normal gate only with a documented owner, reason, issue/evidence reference, expiry and required release treatment.

Critical authorization, tenancy, fencing, idempotency, effects, recovery and migration invariants cannot disappear into an indefinite quarantine.

Do not label a test flaky solely because it failed. Reproduce, diagnose and determine whether the problem is product, test orchestration or environment.

A quarantine is not a passing result.

## 14. Release trains: do not mix this project with unrelated architecture changes

The postmortem's independent Kernel/T1/Studio release-train proposal is worth a separate architecture decision, but it is not required to achieve the immediate testing-time improvement.

Do not undertake a broad release-module redesign as part of this implementation.

Preserve current release and dependency verification requirements. A test failure must not stop gating a release merely because its source lives in another Go module.

Do not convert the current release verdict to GO or weaken any outstanding release gate as a side effect of this work.

## 15. Required implementation stages

Execute these stages in order, but do not turn this into endless planning or review.

### Stage 0 — Baseline and inventory

Capture the current run and inspect the real task/test/database architecture.

Produce a concise baseline:

- Existing `dev:test` behavior and duration.
- Package-level duration and test counts.
- Which packages require a database.
- Which tests genuinely require hosted behavior.
- Current database provisioning and cleanup.
- Current timing-sensitive tests.
- Relevant task and environment policy dependencies.

### Stage 1 — Test classification

Classify all relevant tests T0–T3.

Create an invariant-to-test matrix showing:

- The guarantee being tested.
- The test(s) that establish it.
- Execution tier.
- Why that tier is necessary.
- Any existing gaps or duplicates.

Do not leave entire packages unclassified.

### Stage 2 — Reliable Docker-first execution

Implement the local PostgreSQL 18 runner and the correct local test endpoint policy.

Refactor `dev:test` to run the complete local gate without Neon.

Add structured evidence and source-state tracking.

### Stage 3 — Efficient test database provisioning

Implement the verified migrated-template approach and isolated run-owned package/worker databases.

Retain real migration validation.

### Stage 4 — Test determinism and bounded operations

Fix timing-dependent test orchestration. Introduce internal clock control only where appropriate. Standardize liveness, failure diagnosis, timeout and cleanup behavior.

Handle or separately track the `SetVersion` commit/reconciliation issue honestly.

### Stage 5 — Hosted proof

Reduce the Neon suite to hosted-specific contracts.

Add endpoint identity, PostgreSQL version, branch, role and TLS preflight.

Require a matching green Docker proof.

Prepare the self-capturing owner-terminal sequence. Do not use Neon before the Docker-first gate passes and any required owner authorization is present.

### Stage 6 — Full verification and documentation

Run the complete local gate from a clean, accurately described test source state.

Repeat sensitive tests to establish stability.

Update the task documentation, runbooks, testing architecture documentation and tracking records.

Perform one focused adversarial review of the implemented architecture. Address structural blockers, not cosmetic or speculative preferences.

## 16. Required evidence and acceptance gates

This implementation is not complete merely because a few local tests pass.

### A. Local gate

Demonstrate that:

- `dev:check` passes.
- `dev:test` passes completely using Docker PostgreSQL 18.
- No Neon DSN, credentials, branch or endpoint is accessed.
- Required tests do not silently skip.
- The actual PostgreSQL version is verified at runtime.
- Migration tests run through the real migrator.
- Database cleanup is complete.
- `-race` coverage is retained where currently required.

### B. Test integrity

Demonstrate that:

- The same critical invariants remain covered.
- SQL and database behavior still use real PostgreSQL.
- Concurrency tests still use independent connections where required.
- Negative controls prove schema and endpoint guards work.
- No assertions were deleted, relaxed or converted to informational logging merely to obtain green results.
- The outcome of a timed-out transaction is not misrepresented.

### C. Failure behavior

Demonstrate that:

- Missing Docker fails clearly and does not fall back to Neon.
- Incorrect PostgreSQL versions are rejected.
- Duplicate endpoint configuration is detected.
- Invalid production/local endpoint combinations are rejected.
- A failed readiness process aborts promptly and diagnostically.
- A slow but progressing process is distinguished from a dead process.
- Ctrl-C leaves no run-owned resources.
- Stale Docker proof cannot authorize Neon.

### D. Performance

Measure and compare before/after:

- Total `dev:test` runtime.
- Database provisioning time.
- Slowest packages and tests.
- Total migration execution time.
- Number and duration of hosted test legs.
- Diagnostic time required to identify a failure.

Do not invent improvement percentages. Report measured values, test counts and environmental conditions.

The local gate must be materially more efficient and routinely usable. If it is not, continue investigating the actual bottleneck rather than declaring success after rearranging task names.

### E. Final evidence

Produce an implementation report containing:

1. Root causes confirmed.
2. Architectural changes implemented.
3. Files and modules changed.
4. Invariant-to-test mapping.
5. Before/after execution measurements.
6. Exact commands and results.
7. Test counts, skips and explanations.
8. Race and repetition results.
9. Cleanup and interruption proof.
10. Remaining hosted-only proofs and owner actions.
11. Remaining genuine blockers or production correctness follow-ups.
12. Explicit confirmation that frozen Kernel/T1 and release boundaries were preserved.

Use existing repository evidence conventions and allocate new, non-overwriting evidence filenames. Keep credentials out of reports.

Do not commit, push, tag, deploy or promote a release.

## 17. Advice to the implementing agent — solve the cause, not the symptom

This is the most important instruction in the entire assignment.

**I do not want a collection of patches that makes today's red tests green. I want the underlying testing system fixed so that this category of waste does not recur.**

Examples of unacceptable superficial solutions:

- Increasing 30-minute timeouts to 60 minutes without understanding what consumed the original budget.
- Raising a readiness loop from 30 to 150 seconds without making it distinguish alive, slow and dead.
- Excluding the three failing Kernel timing tests.
- Running fewer tests on Neon without establishing where their guarantees are now proven.
- Adding another table to a manually maintained TRUNCATE list without eliminating the schema drift mechanism.
- Making `dbenv` accept loopback globally.
- Replacing a PostgreSQL race with a mocked test.
- Replacing real migrations with a static schema dump.
- Reporting zero failures when a suite timed out before its assertions ran.
- Adding another helper or Taskfile wrapper while retaining duplicate sources of truth.

For every proposed fix:

1. Identify the underlying invariant.
2. Identify the actual source of complexity or failure.
3. Determine why the existing architecture permits the failure.
4. Fix that cause at the correct architectural boundary.
5. Add a regression test that demonstrates the old failure and the repaired invariant.
6. Verify the negative case, not only the happy path.
7. Run the relevant test against the real substrate.
8. Demonstrate that the solution will remain correct as the schema, test inventory or environment evolves.

Prefer deleting accidental complexity and duplicate authorities over adding more configuration, lists, wrappers and special cases.

**Do not weaken the guarantees to achieve speed. Reduce the cost of proving them.**

Use engineering judgment and proceed autonomously within these boundaries. Do not seek repeated approval for ordinary implementation choices. Stop and report only when you encounter a genuine structural blocker or a decision that would change a frozen authority, production boundary or release policy.

The final standard is:

**Same guarantees. Real proofs. Fewer redundant executions. Deterministic tests. Fast local feedback. Small, honest hosted verification. No band-aids.**

One particular point I would hold the agent to: **the end result must be a genuinely self-contained&#x20;**`task dev:test`**&#x20;that runs locally on Docker PostgreSQL without Neon credentials.** A new task name, an extra script, or documentation saying "use Docker first" is not enough. The architecture and gates must enforce it.