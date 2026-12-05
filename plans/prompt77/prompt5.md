# Prompt — SB1/SB2 Root-Cause Remediation and Docker-First Release Verification

## Mission

Implement and verify the two defects identified by the latest adversarial review:

- **SB1 [BLOCKER]:** `estimator-pro serve` exits successfully without continuing to serve because the application treats River's non-blocking `Client.Start` as a blocking lifetime operation.
- **SB2 [MAJOR]:** the independence probe emits malformed JSON because Bash `%q` is being used as a JSON string encoder.

Fix the underlying causes, not just the observed symptoms. Add deterministic regression tests that demonstrate the original defects and prove the corrected behavior.

The final objective is to restore a genuinely operational, independently verifiable Miniapp v0.1.0 release candidate.

This is an implementation and verification mandate, not an architectural redesign.

## 1. Authority and scope

Read the actual current repository before changing anything.

Use these documents as the review authority:

- `plans/prompt77/adv_review_v0.1.0.md` — latest adversarial review and blocking findings.
- `plans/prompt77/todo.md` — canonical execution tracker.
- `plans/evidence/v0-impl/rem-report-v1.md` — Prompt3 remediation report.
- `plans/evidence/v0-impl/rem-gates-v1.log`
- `plans/evidence/v0-impl/rem-resid-v1.log`
- `plans/evidence/v0-impl/rem-t1fix-v1.log`
- Relevant individual remediation evidence logs.
- The actual implementation, tests, Taskfiles, scripts and pinned dependency source.

The adversarial review is the source of the two defects. Independently inspect the current code because concurrent remediation occurred during the review.

Scope is strictly:

1. SB1 — correct the application serving and worker lifecycle.
2. SB2 — correct probe evidence serialization.
3. Add regression tests for both root causes.
4. Re-run the relevant local PostgreSQL/Docker verification.
5. Complete the already-planned owner verification sequence only after the local gate is fully green.

Do not redesign the Application API, alter the four execution classes, expand T1, add Kernel primitives, or refactor unrelated components.

## 2. Non-negotiable Docker-first rule

**Neon must not be touched until every required local test and verification gate has passed against PostgreSQL running locally through Docker.**

This is a strict execution gate, not a preference.

### Phase ordering

1. Inspect the local environment and repository test infrastructure.
2. Fix SB1 and SB2.
3. Run unit, integration, process-lifecycle and probe regression tests.
4. Run all applicable PostgreSQL-backed tests against disposable local Docker Postgres.
5. Run the full relevant release gates and standalone export/independence checks locally.
6. Record a complete local PASS evidence pack.
7. Only then unlock Neon verification.

Before Phase 7:

- Do not connect to Neon.
- Do not resolve or test a Neon DSN.
- Do not create a Neon branch.
- Do not execute Neon SQL.
- Do not apply a Neon migration.
- Do not invoke a task that could silently connect to Neon.
- Do not use an inherited Neon environment variable as the test database.
- Do not fall back to Neon if Docker is unavailable or a local test fails.

Inspect inherited database environment variables without printing their values. Make all database-backed tests explicitly target the intended Docker Postgres instance. Verify the actual connection target from inside the test environment using safe, non-secret metadata. Do not rely on the variable's name alone.

Use the exact PostgreSQL versions and canonical repository-supported Docker test infrastructure. Do not silently substitute a different database or version.

If Docker is unavailable, the relevant PostgreSQL version cannot start, a test is skipped unexpectedly, or any required local database-backed gate fails, stop before Neon. Record the exact blocker and reproduction.

Docker is local test infrastructure only. Neon remains the approved hosted/production database provider. Preserve existing TLS, endpoint-verification and `sslmode=verify-full` production requirements.

## 3. Preserve the repository

Before work begins, record:

- HEAD and branch.
- Full `git status`, including staged, unstaged and untracked files.
- Existing concurrent remediation changes.
- Current evidence artifacts.
- Relevant Taskfile and test entry points.

Do not assume the worktree is clean or that the review's original baseline is still current.

Preserve all user and concurrent-agent work. Never reset, clean, stash, overwrite or discard existing changes.

Do not commit, tag, push, deploy or release. These actions are explicitly outside scope.

Implementation changes are authorized only within the SB1/SB2 scope described here. Do not make opportunistic cleanup changes.

## 4. SB1 — fix process lifecycle at its root

Review finding:

`estimator/main.go:190-209`

The review traced the failure to code that starts `a.runner.Start(ctx)` in a goroutine and treats its return as evidence that the service has ended. The pinned River client implementation documents `Client.Start` as starting the workers in the background and returning. A successful return is therefore not a blocking worker-lifetime signal.

The observed failure was:

- `serve` printed its serving message.
- The River start call returned nil.
- The select path treated nil as successful termination.
- The process exited 0.
- The process was dead and the port was unbound.

Confirm this behavior independently against the exact River version pinned by the repository. Do not rely only on the review description.

### Required investigation

Trace the complete lifecycle:

- Application startup.
- Database and dependency initialization.
- HTTP listener creation.
- River client startup.
- Worker readiness and error propagation.
- Main process lifetime.
- Context cancellation and signal handling.
- HTTP shutdown.
- River worker shutdown.
- Database and other resource cleanup.

Identify every place where a non-blocking `Start` return could be mistaken for completion.

Determine the correct lifecycle ownership and ordering. The application must not outlive required dependencies, and workers must not be abandoned while the process claims to be healthy.

### Required correction

Implement a clear supervisor/lifecycle model.

At minimum:

- Treat River `Start` according to the actual pinned API semantics.
- Propagate an immediate startup error as a startup failure.
- Once River has successfully started, do not interpret its nil return as service termination.
- Keep the process alive while its serving responsibilities remain active.
- Wait for the actual long-running server result, cancellation or a genuine fatal runtime condition.
- Propagate real server/runtime failures to a non-zero process result.
- Do not accidentally treat a nil channel value or an already-completed startup operation as a fatal error.
- Handle SIGINT/SIGTERM through the established application context.
- On cancellation, perform graceful HTTP shutdown and the correct River shutdown procedure.
- Ensure resources close in a safe order, respecting worker dependencies.
- Ensure a failed listener bind or failed startup cannot produce a false successful-serving state.
- Avoid leaking goroutines or leaving workers running after shutdown.

Inspect the exact River stop/shutdown API and existing T1 lifecycle abstractions. Reuse existing contracts where possible. Do not invent a parallel lifecycle mechanism.

The application must accurately distinguish:

1. Startup succeeded.
2. Service is actually alive.
3. Service terminated because of cancellation.
4. Service terminated because of a failure.

A printed "serving on" message is not proof that the process is serving.

### Regression tests — prove actual liveness

Add an integration/process-level regression test that would fail against the original implementation.

The test must establish all of the following:

1. Start the actual `serve` command or the closest genuine production entry point.
2. Observe that the process remains alive after the River `Start` call returns successfully.
3. Verify that the intended listening port is actually bound.
4. Make a real HTTP request to a reachable application endpoint and verify a valid response.
5. Verify that the process does not exit 0 immediately after startup.
6. Send a controlled shutdown signal.
7. Verify graceful shutdown completes and the process exits within a bounded deadline.
8. Verify the listener is no longer accepting connections after shutdown.

Also test:

- Port already occupied: startup must fail honestly.
- Immediate River startup failure: the error must propagate.
- Cancellation during startup.
- Cancellation after readiness.
- Server failure after readiness.
- Worker shutdown and cleanup behavior.
- Repeated start/stop behavior where supported.

Use the actual production lifecycle path wherever possible. Do not create a test-only supervisor that bypasses the production code.

The liveness test must verify process and network behavior, not just a return code, log message, sleep, or mocked call.

Use bounded deadlines, dynamic local ports and deterministic synchronization. Avoid fixed sleeps as the only readiness mechanism.

A health/readiness endpoint may be used if one already exists. Do not create an unnecessary unauthenticated production endpoint merely to satisfy the test. A known reachable route is sufficient.

### Acceptance criteria for SB1

SB1 is CLOSED only when:

- The root cause is corrected.
- The regression test fails against the old behavior and passes against the fix.
- The actual `serve` process remains alive and reachable.
- Startup failures propagate correctly.
- Graceful shutdown and cleanup are verified.
- Relevant race-enabled tests pass.
- The application no longer reports successful service startup when it has already terminated.

## 5. SB2 — fix JSON serialization at its root

Review finding:

The independence-probe shell script uses Bash `printf %q` to construct JSON. `%q` is shell escaping, not JSON serialization. Alphanumeric values may be emitted without quotes, producing malformed JSON such as:

`{"ts":20261204T114531Z,...}`

This cannot be parsed as valid JSON.

### Required investigation

Inspect:

- The complete independence-probe script.
- Every field included in its output.
- All code paths that write the evidence file.
- Existing JSON consumers and expected schema.
- Current failure and success exit behavior.
- Whether partial execution can leave an apparently complete evidence artifact.

Determine whether the defect exists in more than one output path. Search for every use of `%q` or manual JSON construction within the probe and related evidence scripts.

### Required correction

Replace shell-oriented escaping with a real JSON serializer.

Use an existing repository-approved JSON implementation or a standard-library encoder that is already available in the execution environment. Do not introduce an unnecessary dependency.

Preserve the current evidence semantics and consumer contract unless a concrete schema defect requires a documented correction.

Requirements:

- Every JSON string is encoded as a valid JSON string.
- Timestamps have an explicit, consistent representation.
- Integers, booleans, arrays and null values retain their intended JSON types.
- Paths, quotes, backslashes, control characters and Unicode are escaped correctly.
- Missing values are represented consistently.
- The output is syntactically valid on success and failure paths.
- Partial or incomplete runs cannot be represented as successful evidence.
- The final artifact is written atomically where practical.
- Evidence fields reflect actual executed checks; no fabricated PASS values.
- The probe's exit status remains consistent with its actual pass/fail result.

Do not use Bash `%q` as JSON escaping anywhere in this evidence generation path.

### Regression tests — parse the actual artifact

Add tests that execute the real probe-output generation path and parse the produced evidence using an independent JSON parser.

Cover at least:

- Ordinary alphanumeric timestamp and identifier values.
- Empty strings.
- Paths containing spaces.
- Quotes and backslashes.
- Newlines and control characters.
- Unicode.
- Failed checks.
- Partially completed probes.
- Missing optional values.
- A complete successful probe.

Verify the expected schema and field types, not just that parsing succeeds.

The test must fail against the original malformed output and pass against the corrected serializer.

### Acceptance criteria for SB2

SB2 is CLOSED only when:

- No manual shell escaping remains in the JSON generation path.
- The actual emitted file parses as JSON.
- Schema and value types are asserted.
- Failure evidence is truthful and machine-readable.
- Exit status and evidence status agree.
- Existing consumers continue to work or receive a documented compatibility update.

## 6. Do not weaken previously verified work

The review independently verified the following and found them satisfactory:

- B1 shared-transaction decision and signal commit, plus idempotent resend.
- B2 UNKNOWN classification and dual reconciliation.
- M2 release gate failure accumulation and exit propagation.
- M3 specification disposition.
- M4 PostgreSQL production wiring and recovery fixes.
- m1 separation-of-duties policy.
- m2 documentation corrections.
- m3 PTY echo-ordering fix.
- m4 durable TTL.
- T1 catalogue lock and selected frozen boundaries.
- H1/H3 and store guard checks.
- Export mechanics and vendored provenance.

Do not reopen or modify these areas unless a new concrete regression or structural dependency on SB1/SB2 is demonstrated.

Do not treat the fact that they were previously verified as permission to skip relevant regression gates. Re-run the checks affected by your changes and preserve the existing evidence.

Do not change K1–K8, D1, the 15-package T1 catalogue, `w1pilot/`, or the frozen production database boundary.

## 7. Local Docker verification — mandatory before Neon

After implementing SB1 and SB2, execute the following sequence entirely locally.

Discover the exact canonical targets from the current Taskfiles and scripts. Do not invent task names.

### 7.1 Targeted regressions

Run:

- SB1 process-liveness integration test.
- SB1 startup failure and graceful shutdown tests.
- SB2 JSON parser/schema tests.
- Relevant estimator tests.
- Relevant script/probe tests.
- Race-enabled affected packages.

Capture exact commands and exit codes.

### 7.2 Docker PostgreSQL-backed tests

Start the repository-supported disposable Docker Postgres test instance(s).

Verify the actual database endpoint and server version safely. Ensure that every relevant test uses the local Docker instance, not an inherited or configured Neon connection.

Run the canonical PostgreSQL-backed checks required by the repository, including:

- Mom-n-Pop application tests.
- Relevant T1 conformance and PostgreSQL suites.
- Durable, approvals and evidence-store tests.
- Relevant Kernel PostgreSQL suites.
- Migration/bootstrap and restart-recovery tests.
- Any PostgreSQL-backed release-gate components affected by the changes.

Use the required local PostgreSQL versions. Preserve test and CI version parity.

### 7.3 Full local release verification

Run all applicable canonical local gates, including:

- Formatting.
- Vet.
- Build.
- Root unit tests.
- Kernel race tests.
- T1 race tests.
- Mom-n-Pop race tests.
- MCP tests.
- Policy checks.
- Script tests.
- Admission checks.
- Deploy/manifest checks that are local and do not deploy.
- Catalogue lock.
- Standalone export build, vet and tests outside the checkout.
- Full Docker-backed independence probe.

Specifically, re-run the full `task release:gates` contract after verifying that its database configuration is local-only.

The export/independence tests must exercise the exported artifact outside the Studio checkout, not silently reuse source-tree files.

The corrected probe must demonstrate:

- All previously SB1-dependent serve legs now pass.
- The output evidence JSON parses.
- The JSON schema and status reflect the actual results.
- No sandbox/environment failure is misrepresented as a product success or failure.

### 7.4 Docker-first hard stop

Neon is locked until all required local gates pass.

If anything fails, is unexpectedly skipped, uses the wrong database, cannot be executed, or produces invalid evidence:

- Stop before Neon.
- Record the exact failure.
- Determine whether it is code, test, environment, dependency or configuration related.
- Do not substitute Neon.
- Do not mark the release unblocked.
- Continue only with fixes inside the authorized SB1/SB2 scope.

A green unit suite is not enough. A green build is not enough. A successful export is not enough.

The Docker-backed release verification must be complete.

## 8. Neon verification — only after complete local PASS

After the complete Docker-first evidence pack is green, Neon verification may proceed using the existing owner-approved procedures and credentials.

Do not discover or test Neon credentials before the Docker gate passes.

Use the exact approved commands in the current remediation report and repository Taskfiles. Do not invent branch names, DSNs, schemas, migrations or database procedures.

Preserve the existing order of owner-terminal proof:

1. R3-NEON: consolidated Miniapp PostgreSQL proof for the B1/B2/M4 persistence legs and applicable T1 approvals, durable and evidence tests.
2. R4-PROBE: exported independence proof using the corrected probe and approved database endpoint.
3. R10-LIVE: remaining Kernel Neon suites, MCP T2, CI dry-run and release migration evidence.

For each command:

- Confirm its exact current implementation and purpose.
- Classify whether it is read-only, writes test data, creates a branch or changes remote state.
- Use only the designated test database/branch and existing owner credentials.
- Never print or persist secrets or complete DSNs.
- Preserve the existing endpoint verification and `sslmode=verify-full` rules.
- Capture exact transcripts and exit codes.

Do not apply migrations to a production database, perform an irreversible remote change, or deploy anything. If a command requires authority beyond this remediation mandate, stop and identify the required owner authorization.

If the local Docker gate has not passed, no Neon operation is permitted, even if credentials are available.

## 9. Evidence and tracker

Write a focused remediation report:

`plans/evidence/v0-impl/sb-fix-v1.md`

Store sanitized execution transcripts and generated probe artifacts under:

`plans/evidence/v0-impl/`

The report must include:

1. Initial HEAD, branch and worktree state.
2. SB1 root cause and actual River API semantics verified.
3. SB1 implementation changes and regression-test evidence.
4. SB2 root cause and serialization correction.
5. SB2 regression-test evidence, including independent JSON parse and schema validation.
6. Exact local Docker PostgreSQL versions and connection-target verification.
7. Exact test and gate commands, exit codes and results.
8. Export and independence-probe results.
9. All skipped, blocked or incomplete checks.
10. Whether the Docker-first gate passed.
11. Whether Neon was unlocked and, if authorized and run, exact sanitized owner-terminal evidence.
12. Remaining blockers and the resulting release recommendation.

Update the existing canonical `plans/prompt77/todo.md` to reflect SB1/SB2 remediation and attach evidence pointers. Do not create a competing tracker or mark unrelated owner legs complete.

Preserve the latest adversarial review as historical evidence. Do not erase or rewrite the original BLOCKED finding. Add a dated remediation disposition with links to the new evidence.

The official release verdict remains BLOCKED until the required local and owner-terminal proof is complete. Do not promote to GO merely because SB1/SB2 unit tests pass.

## 10. Explicit prohibitions

- No API redesign or Application Contract implementation.
- No unrelated refactoring.
- No new Kernel primitive.
- No T1 catalogue expansion.
- No changes to frozen Kernel/T1 authority boundaries.
- No weakening of existing tests, guards or release gates.
- No Docker-to-Neon fallback.
- No Neon interaction before the complete local Docker-backed gate is green.
- No production migration or deployment.
- No commit, tag, push or release.
- No deletion or overwriting of existing user/concurrent-agent work.
- No claim of successful serving based only on logs or exit code.
- No claim of valid JSON without parsing the actual generated evidence file.

## 11. Completion standard

Report one of these outcomes:

- **FIXED — LOCAL DOCKER GREEN:** SB1/SB2 root causes fixed, regression tests green, all required local Docker-backed gates green. Neon verification is now permitted under the existing authorization rules.
- **PARTIALLY FIXED — DOCKER BLOCKED:** one or both fixes are incomplete, or a required local test/gate is blocked or failing. Neon remains locked.
- **FIXED — LIVE PROOF COMPLETE:** local Docker gate passed first, followed by the authorized Neon/live legs with valid evidence. This does not itself authorize commit, tag, push or deploy.

Be precise. Report what was actually proven, what was not run and what remains blocked.

The measure of success is not two patches. It is a serving process that stays alive and serves real requests, machine-readable evidence that an independent parser can trust, and an honest local verification record before any Neon interaction.