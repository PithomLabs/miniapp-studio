Testing strategy overhaul: adversarial assessment and proposed architecture
My verdict: the postmortem identifies the right problem. The testing system has accumulated too much expensive, duplicated proof, and it is running too much of that proof against the slowest environment. I would approve a substantial overhaul—but I would not implement suggestions A–G literally.

The target should be:
- Preserve the same security, concurrency, durability, migration and recovery guarantees.
- Prove most of them quickly and deterministically against local PostgreSQL.
- Use Neon only to prove behaviors that genuinely depend on Neon or the hosted connection path.
- Make failures diagnosable without interpreting hours of logs.
- Stop allowing one slow environment, one unrelated module, or one test harness defect to consume the entire release process.
The most important architectural change is this:
Test each invariant at the cheapest environment that can genuinely prove it, and reserve expensive environments for the properties unique to those environments.

That is not a reduction in test coverage. It is a reallocation of proof.
1. What the postmortem actually establishes
The incident gives us strong evidence for changing the strategy:
- Estimator and T1 passed their Neon legs, but package times were measured in tens or hundreds of seconds. 
  devtest.md
- R4's initial failures were readiness-instrument failures, not product assertion failures. A proper wait with liveness and death detection resolved them. 
  devtest.md
- Kernel timing failures reproduced on Neon, while Docker PG16/PG18 runs passed. This points to an important environment sensitivity, but it does not by itself prove that every Neon failure is harmless. 
  devtest.md
- The dev:test timeouts included accumulated time from earlier tests. The tests named at timeout were not necessarily the tests that consumed the budget. 
  devtest.md
- A duplicate, hand-maintained TRUNCATE contract drifted from the migration schema. The centralized helper and schema-closure test fixed the underlying duplication. 
  devtest.md
- The incident also found a real unbounded tx.Commit() in migratedb/ops.go:SetVersion. This is an important warning against treating every timeout as merely a test problem. 
  devtest.md
There is one claim I would weaken: zero assertion failures is not the same as zero product risk. A suite that hangs before reaching an assertion has not proved that assertion. Docker greens are valuable counterfactual evidence, but they cannot prove hosted-network behavior or every contention scenario under a different timing profile.

The goal should be to preserve the assertions and improve the conditions under which we execute them—not to reinterpret every red run as infrastructure noise.
2. Adversarial review of the seven proposals
My assessment is that four proposals are directionally right but need guardrails, two should be staged rather than treated as immediate fixes, and one needs a more substantial redesign.
Proposal	Verdict	Adversarial finding
A. Hermetic-first, hosted-proof-second	Approve	Correct test pyramid, but Docker cannot prove Neon-specific behavior
B. Inject clocks and calibrate budgets	Modify	Fake clocks help; they cannot replace real multi-connection database races
C. Decouple release trains	Stage	Sound modularity goal, but dangerous if used to waive an unresolved compatibility failure
D. Static schema closure guards	Approve	Strong principle; runtime catalog inspection is preferable where feasible
E. Template-based test provisioning	Approve with limits	Promising optimization; migration tests must still execute the real migration path
F. Bound every wait and detect death	Approve	Essential, but timeout cancellation must not be mistaken for rollback
G. Quarantine slow/flaky tests	Modify	Prevents one flaky test from wasting hours, but can become a graveyard for important failures

A. Hermetic-first, hosted-proof-second
This is the biggest win and should become the foundation.

The postmortem correctly identifies the inversion: most SQL behavior was repeatedly tested on Neon even though its correctness could be established with ordinary PostgreSQL locally. 
devtest.md

However, I would reject a simplistic interpretation of “95% on Docker, 5% on Neon.”

Docker PostgreSQL and Neon share the PostgreSQL engine, but they do not reproduce every hosted behavior. Docker will not prove:
- Neon endpoint activation and cold-start behavior.
- The actual TLS and verify-full connection path.
- The specific branch and endpoint identity used by a test.
- Neon-specific connection and session lifecycle behavior.
- Hosted networking, connection interruption and latency behavior.
Neon documents that compute can suspend and that session-scoped state, including advisory locks and temporary tables, disappears when a compute suspends. Those are precisely the kinds of behaviors a hosted-proof suite may need to cover. 

GitHub

The better rule is: Docker proves PostgreSQL behavior; Neon proves the hosted contract.

I would make every database test belong to one of these categories:
Test tier	Environment	What it proves
T0	No external DB	Pure business logic, validation, state transitions, error classification
T1	Disposable Docker PostgreSQL	SQL semantics, transactions, RLS, advisory locking, concurrency, migrations, recovery
T2	Neon	TLS, endpoint identity, hosted connection lifecycle, branch-specific behavior and hosted integration
T3	Real application/deployment	Studio-to-Miniapp integration, MCP T2, Fly deployment and end-to-end release behavior

A test should have one primary reason for being in a tier. If its reason for needing Neon is simply “we want production parity,” that is not sufficient.

One important version decision: the postmortem records the subsequent repo-wide PG18 retirement decision. I would therefore make Docker PG18 the normal Studio integration baseline, not keep PG16 running everywhere out of habit. A second version belongs only where a supported compatibility contract explicitly requires it. The separately planned API module's version matrix should remain its own decision, not automatically expand Studio's test matrix.
B. Inject clocks and calibrate budgets
The postmortem is right that time is an uncontrolled dependency in the current tests. 
devtest.md

But I would separate two things it combines:

1. Deterministic time-dependent logic.

Inject a clock into package-owned logic where time drives decisions: expiration, backoff, retry schedules, deadlines and lease calculations.

Use a controllable clock to test sequences such as:
1. Worker A claims an item.
2. Worker A pauses at a deterministic barrier.
3. The test advances the relevant logical clock.
4. Worker B acquires the expired item.
5. Worker A resumes.
6. Its stale effect attempt is rejected.
7. Exactly one effect is accepted.
That is much stronger than asserting that a race must finish within a 200-millisecond window.

However, I would not introduce a new Kernel time abstraction or alter frozen K1–K8 contracts to achieve this. Implement internal testability at the appropriate package/T1 boundary.

2. Real database contention and timing.

A fake clock cannot prove that PostgreSQL actually arbitrates competing transactions correctly. Nor can it simulate the real behavior of a database lock manager.

Keep real multi-connection tests, but orchestrate them with barriers, channels and explicit process coordination. Make the ordering deterministic where possible, then assert the persisted result—not an arbitrary elapsed-time window.

Where the production implementation uses PostgreSQL's own clock, the test must still exercise that behavior against PostgreSQL. Do not advance a Go clock and pretend the database clock advanced too.

My adjustment: virtual time for logical time; real PostgreSQL for actual database concurrency; generous bounded wall time for the integration harness.

For budgets, calibration should help detect an unhealthy endpoint and choose whether to proceed or fail fast. It must not keep increasing test timeouts until a broken suite eventually passes. A slow endpoint should be reported as slow, not granted an unlimited budget.
C. Decouple release trains
I agree with the architectural direction: Kernel, T1 and Studio should have independently understandable release identities.

But the proposed conclusion that v0.1.0 could have been “GO-with-known-kernel-flake” is too aggressive. 
devtest.md

A separate module is not automatically an independently releasable product.

I would require:
- Independently versioned immutable Kernel and T1 artifacts.
- Studio pins exact versions rather than depending on an ambiguous moving source state.
- Compatibility and conformance tests run against the exact pinned versions.
- A changed Kernel cannot be promoted without passing its own required invariants.
- A Studio release cannot consume an unverified Kernel or T1 change.
- Security and compatibility defects still propagate across release gates when they affect the pinned dependency.
This is a good longer-term release architecture, but it is not necessary to get immediate test-time savings. I would not combine it with the initial test overhaul.

Also, a failed test should not be reclassified as non-blocking merely because its package belongs to another module. First establish that the dependency consumed by the release is independently verified.
D. Static schema closure guards
Approve the principle. The hand-maintained TRUNCATE list was an avoidable source of drift. 
devtest.md

But a migration-file scanner can itself become another fragile contract. SQL can be conditional, generated dynamically or expressed through constructs a simple text scanner does not understand.

My preferred hierarchy:
1. Derive runtime relationships from PostgreSQL catalogs where possible, especially foreign-key relationships and schema dependencies.
2. Use a centralized helper as the only mechanism for test database cleanup.
3. Keep static migration-closure tests as defense in depth, not as the only source of truth.
4. Add explicit exceptions for intentionally retained reference or fixture tables.
5. Test the helper against negative controls that prove it actually catches omitted relationships.
For a disposable test database, dynamically determining the FK closure is usually better than maintaining a list of tables by hand. But don't use broad TRUNCATE CASCADE indiscriminately in shared or non-disposable databases.

The objective is not merely to make the current test pass. It is to eliminate the class of drift.
E. Template-snapshot test provisioning
This is a good optimization, with one major condition: never let the template replace migration testing.

I would split database setup into two paths:
- Migration verification: create a genuinely fresh database and run the actual migration chain. Also preserve the targeted upgrade/downgrade tests that matter.
- Ordinary database integration tests: use a previously migrated, verified template and clone it for each isolated test database.
PostgreSQL supports creating a database from another database in the same cluster. However, it requires no other sessions to be connected to the source during cloning. 

postgresql.org+1

A template should be keyed by at least:
- PostgreSQL major version and exact image identity.
- Migration-chain/content hash.
- Required extensions and database configuration.
- Any schema-level fixtures installed as part of the baseline.
Do not assume a cloned database also gives you a fresh set of cluster-global roles and permissions. Re-establish or verify those separately.

My implementation preference: build the migrated template once per test run or cache key, then create disposable test databases from it. This removes repeated migration work from ordinary tests while preserving a separate test that proves the migrations themselves.

The important invariant is that all test databases start from a schema produced by the real migrator, not an independently maintained schema dump that can silently diverge.
F. Bound every wait and detect death
Approve. This should become a universal harness and production-code standard. 
devtest.md

Every wait should have:
- A deadline.
- A liveness or progress probe appropriate to the operation.
- Explicit detection of process death or connection failure.
- A useful diagnostic dump.
- Cleanup on interruption.
But the SetVersion finding needs special treatment.

A timeout while waiting for a readiness response is not the same as a timeout while committing a transaction. The latter can have an ambiguous outcome: the server might have committed even though the client never received the response.

The fix must therefore establish a bounded commit attempt and a way to reconcile whether the version-marker write landed. It must not report a definite rollback merely because the client timed out.

The API surface matters here. For example, pgx exposes a context-aware Tx.Commit(ctx), unlike database/sql's Tx.Commit() signature. But using a context-aware method still does not make an interrupted commit outcome unambiguous. 

go.pact.im

Treat that latent production defect as a separately tracked correctness fix, not an incidental test-harness cleanup.
G. Quarantine slow/flaky tests
I agree with recording per-test durations and explicitly separating slow suites. But quarantine is dangerous if it silently turns critical invariants into optional tests.

I would use three classifications:
- Normal gate: deterministic tests required for routine local/CI confidence.
- Extended gate: expensive but still required before the relevant release.
- Quarantined investigation: a known flaky or broken test excluded from the normal gate temporarily, with an owner, reason, issue, evidence and expiry.
A quarantined test must never be represented as passing. Critical security, tenancy, fencing, idempotency and recovery proofs cannot disappear into an indefinite slow lane.

Most importantly, don't put the same test in a different lane just because it fails. Fix the test or explain precisely why it is not a valid proof of the invariant.
3. The testing architecture I would actually build
I would make the normal development path Docker-first, and make Neon an explicit, smaller hosted-proof stage.
Proposed execution pipeline
1. Static and hermetic checks

Formatting, vet, build, pure unit tests, deterministic logic and state-machine tests. No database required.


2. Local PostgreSQL integration

Disposable Docker PG18, actual migrations, isolated databases, SQL behavior, RLS, locks, transaction boundaries, concurrency, fencing and recovery.


3. Hosted Neon proof

Only after the local gate is green. Verify TLS, endpoint/branch identity, hosted connection behavior and the small set of Neon-specific contracts.


4. Release acceptance

MCP T2, independent probe, deployment-related acceptance and other required end-to-end evidence.


A. Make the task interface reflect the testing tiers
I would preserve existing task names where possible and refactor their implementation, rather than inventing an entirely new CLI.

Conceptually:
Task	Responsibility
dev:check	Format, vet, build and fast hermetic checks
dev:test	Complete ordinary local gate: hermetic tests plus Docker PostgreSQL integration
dev:test:focused	Fast feedback on explicitly selected packages or affected components
dev:test:neon	Hosted-only proof, permitted only after Docker gates pass on the same source state
dev:test:release	Full release acceptance, including explicit external integration legs

The key is that dev:test should no longer implicitly mean “put the entire repository through an expensive hosted database run.”

The hosted task must have a real prerequisite, not just a comment saying to run Docker first. I would make the local gate produce a machine-readable proof record containing:
- Git commit and working-tree identity.
- Docker PostgreSQL image/version identity.
- Migration and relevant test-source hashes.
- Exact tasks executed and their exit status.
- Test counts, skips and failure classification.
The Neon task verifies that record and confirms the source tree has not changed since the Docker run. A code change after a green Docker run invalidates the proof.

That mechanically enforces the Docker-first rule and prevents a stale green run from authorizing a later hosted test.
B. Isolate database tests instead of making them share a fragile database
I would have one migrated template per PostgreSQL test-run identity.

The provisioning sequence would be:
1. Start disposable Docker PostgreSQL.
2. Create a clean database.
3. Run the real migration chain through the production migration path.
4. Apply required baseline test fixtures and verify schema state.
5. Close connections to the template.
6. Create isolated test databases from it.
7. Run test packages against separate databases, with bounded parallelism.
8. Reap all run-owned databases and resources, including after interruption.
The template is a performance optimization for ordinary integration tests. The migration chain is still exercised directly by dedicated tests from an empty database and from the supported prior schema states.

For isolation, I would prefer one database per test package or worker, with transaction rollback for tests where that is genuinely sufficient. This is safer than several packages mutating the same schema and then trying to coordinate cleanup.

The test database manager should own creation, naming, cleanup and stale-resource reaping. Tests should not invent their own database lifecycle.
C. Replace timing-window assertions with controlled concurrency
This is probably the most important test-quality improvement after moving to Docker.

For the Kernel guarantees, I would organize tests into three layers:
Layer	Purpose
Deterministic logic tests	State transitions, time-dependent decisions, fencing decisions, retry classification
Real PostgreSQL contention tests	Multiple connections, transaction arbitration, advisory locks, uniqueness, atomicity
Crash/restart tests	Process termination, lost responses, recovery, redrive and reconciliation

For example, a renewal-fencing proof should not depend primarily on a worker finishing within a narrow time window.

It should arrange the ordering explicitly and verify the persisted invariant: the stale worker cannot successfully complete the protected operation after another worker has taken ownership.

The test still needs real PostgreSQL arbitration, and the test must still prove the actual database outcome. We are changing the orchestration, not weakening the guarantee.

This can be done within the existing package boundaries. I would not change frozen Kernel contracts or introduce new T0 primitives merely to make the test suite easier to control.
D. Treat failures as structured evidence
I would stop relying on a long text transcript as the primary way to understand a test run.

Every test execution should produce:
- Machine-readable test events, including individual test duration.
- Per-package duration and result.
- The first failure with its actual error and stack.
- The last observed progress event.
- The active process and database state when a timeout occurs.
- Whether the test failed an assertion, setup, infrastructure, timeout, harness, cancellation or explicit skip.
I would standardize on go test -json as the event stream and build the existing self-capturing transcript approach around it. The summary should be readable without manually inspecting hundreds of lines.

Most importantly, identify the first causal failure, not merely the test named when an outer package timeout expires.

A slow test should be visible as a slow test. A timeout should show where the process was stuck. A failed assertion should remain a failed assertion. These should not all collapse into one red status.
E. Establish hosted preflight as a separate gate
Before a Neon leg starts, the runner should verify:
- The endpoint is reachable and the configured TLS policy is actually enforced.
- The PostgreSQL major version is what the test expects.
- The database, endpoint and branch are the intended ones.
- The role and permissions are correct.
- The endpoint is not accidentally identical to another leg's endpoint.
- A bounded readiness probe completes, with cold/warm latency recorded.
- No stale run-owned databases or conflicting sessions are likely to affect the test.
This directly addresses the k16/k18 same-endpoint incident: validate the actual endpoint, not a filename or environment variable name. 
devtest.md

The preflight should perform enough work to classify the environment, but it should not mutate production data or attempt to "prove" application invariants.

A cold endpoint should be reported as cold, warmed where appropriate, and then tested. A dead endpoint should abort before the runner spends hours waiting.
4. Preserve the actual guarantees: test-to-invariant mapping
This is the most important acceptance criterion for the overhaul. I would require an explicit mapping before implementation changes begin.
Product guarantee	Primary proof	Additional proof
Tenant isolation and authorization	Docker PostgreSQL with real roles and RLS	Small Neon role/connection sanity test
Transaction atomicity	Docker multi-connection integration	Hosted smoke where relevant
Idempotency and single-charge safety	Deterministic logic + Docker contention tests	Targeted recovery scenario
Lease ownership and fencing	Deterministic orchestration + Docker concurrency	Targeted hosted lifecycle scenario if needed
Advisory-lock arbitration	Docker PostgreSQL	Neon only for hosted session/lifecycle differences
Durable effects and UNKNOWN reconciliation	Docker crash/restart and fault-injection tests	Hosted smoke of the actual production connection path
Migration correctness	Fresh database and upgrade tests using real migrator	Small hosted migration/branch verification
TLS and endpoint identity	Actual Neon connection	Not replaceable by Docker
MCP and application integration	Real integration environment	Existing MCP T2 and release acceptance

The subtle but important distinction is that we should not remove tests from the Neon path merely because their SQL works locally. We should move their exhaustive behavioral coverage to Docker and retain a small hosted test where it establishes additional confidence.

For example, testing a durable evidence store 100 times on Docker is useful. Proving that the real application can connect to its Neon branch with the required TLS settings and successfully perform a representative write/read is also useful. Running the entire evidence-store suite repeatedly over the same slow hosted endpoint is usually not.

This is how we maintain the same aims without paying the hosted-execution cost for every proof.
5. Implementation order
I would implement this in six bounded stages, rather than attempt a giant testing-system rewrite.
1. Stage 0 — Capture the current run
   
   Do not modify or restart the currently running dev:test process just to begin the redesign. Let its evidence stand as the final measurement of the old strategy. Capture its exact source state, command, exit status, transcript and per-test timing.
   
   Avoid starting another test run against the same Neon resources concurrently.
2. Stage 1 — Testing contract and classification
   
   Inventory existing tests and assign their actual guarantee and tier. Record why each hosted test needs Neon. Identify duplicated suites, tests with no meaningful additional coverage and tests with timing-dependent assertions.
   
   Deliverable: a concise testing strategy and invariant-to-test matrix. No product code changes at this stage.
3. Stage 2 — Rebuild local test execution
   
   Establish Docker PG18 as the ordinary integration environment. Split the task execution paths, make the test runner emit structured evidence, and enforce the Docker-first prerequisite for Neon.
   
   Deliverable: a reliable local gate that runs without Neon.
4. Stage 3 — Optimize database provisioning
   
   Introduce the migrated template, isolated package databases, centralized cleanup and reliable reaping. Retain genuine fresh-database migration tests and supported upgrade tests.
   
   Deliverable: fast database provisioning without sacrificing migration proof.
5. Stage 4 — Fix deterministic testing and wait behavior
   
   Replace inappropriate timing-window assertions with controlled concurrency. Add internal clock injection where appropriate, real PostgreSQL contention tests, universal liveness/death diagnostics and per-test performance reporting.
   
   Track the SetVersion unbounded commit as a separate production correctness fix, including ambiguous-outcome reconciliation.
   
   Deliverable: adversarial tests that are repeatable without weakening their assertions.
6. Stage 5 — Reduce and harden hosted verification
   
   Create the narrow Neon suite, enforce endpoint preflight and identity verification, and retain the genuinely hosted-specific acceptance tests.
   
   Validate the complete sequence: Docker green, hosted preflight green, Neon proof green, release acceptance green.
   
   Deliverable: a small, meaningful hosted gate rather than a duplicate of the local suite.
I would defer independent Kernel/T1 release-train changes to a separate architecture decision. They can be valuable, but should not be allowed to expand the initial testing overhaul or become a way to bypass unresolved correctness issues.
6. What I would explicitly prohibit during implementation
There are a few failure modes I would guard against in the coding-agent instructions:
- Do not delete tests or reduce assertion coverage to make the new pipeline faster.
- Do not turn every slow test into a skipped test.
- Do not dynamically increase semantic deadlines until tests pass.
- Do not replace real PostgreSQL concurrency tests with mocks or a fake clock.
- Do not use a prebuilt template as a substitute for running actual migrations.
- Do not relax sslmode=verify-full or endpoint verification.
- Do not touch frozen Kernel contracts, introduce new Kernel primitives, or expand the T1 catalogue.
- Do not silently change the release decision because the test architecture has changed.
- Do not overwrite the in-flight test's evidence or change its execution environment mid-run.
I would also avoid treating a 95% Docker / 5% Neon split as a target that must be achieved. That percentage is a possible outcome, not an engineering requirement. The test's proof purpose determines its environment.
7. Expected efficiency improvement
I won't promise a specific runtime reduction before measuring the existing package timings and provisioning costs. But the structural sources of waste should disappear:
Current cost driver	Proposed reduction
Repeating ordinary SQL tests on Neon	Run exhaustive SQL tests on local PostgreSQL
Replaying 54 migrations repeatedly	Build and clone verified database templates
Fixed timing assertions	Deterministic orchestration and controlled time
Blind readiness loops	Bounded wait with liveness and process-state evidence
Package-level timeouts hiding the actual culprit	Per-test duration and structured failure classification
Repeated schema-maintenance lists	Centralized and catalog-derived contracts
Duplicate hosted validation	Hosted-only proof suite
Manual transcript assembly	Self-capturing structured test evidence

The main benefit is not simply shorter execution. It is that a developer can know much sooner whether a failure is a product defect, a test defect or an environment problem.

Final architectural decision
Approve the overhaul
I would adopt the following decisions:
1. A: Approve hermetic-first, hosted-proof-second.
2. B: Modify to combine internal clock control with real PostgreSQL contention and bounded wall-clock execution.
3. C: Defer independent release trains until the testing overhaul is stable.
4. D: Approve centralized, preferably catalog-derived schema contracts.
5. E: Approve verified database templates, while retaining real migration tests.
6. F: Approve universal bounded waits and diagnostics; separately fix SetVersion commit/reconciliation.
7. G: Approve explicit slow/flaky classification, with ownership and expiry rather than silent exclusion.
The most important thing: I would not start by changing individual timeout values or patching the three timing tests that turned red. I would change the testing architecture that made those failures so expensive and difficult to interpret.

I have reviewed the attached postmortem, not the current repository implementation or the still-running process itself. The next implementation should begin with the current run's final evidence, inspect the existing Taskfiles/test helpers and then execute the stages above without disturbing unrelated or uncommitted work.

The desired outcome is simple: a complete, trustworthy local test gate that is fast enough to run routinely, with Neon reserved for proving what only Neon can prove.