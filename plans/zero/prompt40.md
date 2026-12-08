Use this prompt to move the project into the **W1 DBOS Pilot Acceptance and Live Verification** phase. It authorizes verification and narrowly scoped defect correction, not further feature expansion or platform-wide DBOS adoption.

# Prompt 40 — W1 DBOS Pilot: Live Verification, Recovery Drills, and Acceptance

## Mission

You are operating in AUTONOMOUS MODE as the senior architect, implementation engineer, and verification lead for Miniapp Studio.

The bounded W1 DBOS pilot has been implemented and the owner has authorized PILOT in ADR-001.

Your next objective is to establish, through reproducible evidence, whether the W1 DBOS pilot satisfies its eight acceptance conditions and whether the existing implementation is safe to operate.

**Do not develop additional workflow features. Freeze feature development and concentrate on verification, adversarial testing, operational measurements, and evidence reconciliation.**

Continue automatically through every authorized and executable verification task. Do not stop to request routine approval.

---

## 1. Authoritative baseline

Preserve the following decisions:

- S1/R0 contracts remain frozen.
- ADR-001 records the owner's explicit PILOT decision dated 2026-11-28.
- Pilot scope is W1 only.
- Execution substrate is the existing `executor/dbosexec`.
- DBOS Go SDK remains pinned at v1.9.0.
- One Miniapp family: `studio.w1pilot`, version v1.0.0.
- Three Class D wait tools share one deterministic workflow.
- The OSS polling path is the selected pilot approach; do not silently introduce enterprise-only features.
- The workflow executor remains always available during the pilot.
- No workflow-worker autostop or scale-to-zero until the wake/recovery behavior is proven safe.
- No custom durable-wait engine or second workflow engine.
- Increment 4 live verification remains an independent mandatory gate.
- PILOT does not imply platform-wide DBOS adoption.

Inspect the actual repositories and authoritative ADR before execution. Verify the owner record rather than relying solely on previous reports.

## 2. Inspect before executing

Read and reconcile:

- `docs/adr/001-dbos-adoption.md` in the Miniapp framework repository.
- `docs/DBOS.md`, especially §7 and §9.
- `docs/rpa-s2-dbospilot-evidence.md`.
- `docs/rpa-s2-wp-r1-evidence.md`.
- `docs/rpa-s2-wp-r2-evidence.md`.
- `docs/rpa-s2-wp-r0-11-evidence.md`.
- `rpa-inc4-evidence.md` and the authoritative Increment 4 evidence.
- `Taskfile.dev.yml` and `docs/taskfile.md`.
- The actual `w1pilot/`, `automation/`, `availability/`, `broker/`, `invite/`, `attest/`, and `receipts/` implementations and tests.
- Migration files, grant mirrors, privilege-parity tests, and `dbTestPackages`.

Produce an initial verification matrix containing all eight pilot conditions, their existing evidence, remaining gaps, exact tests, and required execution environment.

Reconcile every reported test name and command against the actual repository. Do not invent test names, package paths, commands, or migration status.

## 3. Establish the live Neon verification environment

Use the existing owner-terminal development environment.

Inspect the binding and configuration before executing any database mutation.

Required preflight:

1. Confirm the Neon project and branch identity.
2. Confirm that the selected branch is the authorized development branch.
3. Confirm that the production protection guard is active.
4. Confirm that the DSN comes from the existing protected file handoff.
5. Never print, copy into logs, or expose the DSN, passwords, tokens, or credentials.
6. Run the documented setup and doctor checks.
7. Confirm that the branch is not production or otherwise protected.

Use the existing canonical commands:

```
task dev:setup
task dev:doctor
```

Use explicit file arguments only when required by the existing Taskfile contract.

**Do not change the branch binding or select another database simply to make a failing verification pass.**

If the environment is not demonstrably the intended development branch, stop database mutation and report the exact blocker.

## 4. Apply migrations and establish schema state

Once preflight passes:

```
task dev:init
```

This is authorized for the existing development Neon branch.

Verify that all pending migrations apply cleanly, including:

- Increment 4 migration `000033_attestations`.
- WP-R1 migration `000034_automations`.
- W1 pilot migration `000035_pilot_waits`.

Verify:

- Applied migration version equals the repository's latest version.
- Migration state is clean.
- RLS and FORCE RLS are present on the applicable tables.
- DELETE restrictions remain intact.
- Grant mirrors and privilege parity match.
- No migration was silently skipped or manually marked as applied.

Do not manually repair migration metadata or bypass migration checks.

If migration execution fails, investigate the underlying cause. Never reset or drop the shared development database as a shortcut.

## 5. Execute live database verification

Run the database-touching test packages serially using the existing test harness.

At minimum, verify:

### WP-R1 — Automation

- Creation and immutable version behavior.
- Frozen definition validation.
- Exact capability pin validation.
- Activation and revocation concurrency.
- Eight concurrent activation attempts: exactly one valid winner.
- Concurrent activation/revocation over repeated rounds.
- No deadlocks.
- No partial state transitions.
- Tenant-isolated revocation.

### WP-R2 — Capability availability

- Registered-to-connected-to-supported-to-credentialed-to-attested resolution.
- Attestation revocation overrides.
- Attested-only invocation.
- Shared organization connector does not confer tenant authorization.
- Tenant A and tenant B isolation against actual broker and attestation records.

### Increment 4 — Independent live gate

Verify the actual database changes for:

- Attestation persistence and RLS.
- Receipt emission and transactional coupling.
- Broker changes.
- Invitation changes.
- Capability changes.
- Live RLS fix.
- Grant mirror and privilege parity.

Do not claim Increment 4 is complete unless its own live acceptance criteria pass.

### W1 pilot

Run all six database acceptance tests, including:

- Restart-mid-wait recovery.
- Idempotency and four-way redelivery.
- Version draining.
- Tenant isolation.
- Timeout and cancellation.
- Any additional test covering the error outcome and terminal-state behavior.

Check actual test execution counts. A skipped test is not a passing test.

Use the existing canonical test harness, for example:

```
task dev:test -- -- -v -timeout 30m -count=1
```

Inspect the CLI and Taskfile arguments first and adjust only when the repository's actual contract requires it.

Capture the complete command, environment identity, migration version, test counts, and result.

Do not run destructive test resets against the shared development database.

## 6. Prove actual process-kill recovery

This is a mandatory distinction.

An in-test executor restart does not prove recovery after actual process termination.

Design and execute an isolated process-kill drill:

1. Use an isolated test database or disposable run-pattern database.
2. Use a dedicated test tenant and non-production workflow identity.
3. Start a W1 workflow and allow it to reach a persisted wait.
4. Confirm the wait and checkpoint state are durable.
5. Terminate the actual executor process abruptly.
6. Start a fresh executor process using the same authorized database and workflow version.
7. Demonstrate that the workflow resumes from the persisted state.
8. Verify that completed steps are not repeated.
9. Signal the next wait and verify the expected transition.
10. Verify final state and evidence.

Use process termination rather than graceful shutdown alone.

Inspect DBOS recovery semantics and the existing executor lifecycle before constructing the drill. The test must exercise the actual production-intended executor path, not a mock or substitute implementation.

If true process-kill testing is not safely executable in the current environment, document the limitation and provide a reproducible owner-terminal procedure. Do not claim this condition passed.

## 7. Validate all eight pilot acceptance conditions

Maintain this explicit acceptance matrix:

| # | Acceptance condition     | Required proof                                                                                                   |
| - | ------------------------ | ---------------------------------------------------------------------------------------------------------------- |
| 1 | Three W1 waits           | Owner approval, customer acceptance, payment status                                                              |
| 2 | Restart recovery         | Actual process-kill and replacement executor recovery                                                            |
| 3 | Idempotency              | Redelivery and retry without duplicate consequential effects                                                     |
| 4 | Version draining         | Safe handling of in-flight executions across versions                                                            |
| 5 | Tenant isolation         | Isolation of workflow identity, state, events, and access                                                        |
| 6 | DBOS §7 obligations      | Determinism, idempotency, transaction boundaries, identity, versioning, payload discipline, recovery, operations |
| 7 | OSS edition verification | Every used DBOS feature available in pinned OSS version                                                          |
| 8 | Operational cost         | Measurements from the actual stack and documented operating burden                                               |

Each condition must have one status:

- PASS — directly demonstrated with reproducible evidence.
- FAIL — contradicted by the observed behavior.
- PARTIAL — some evidence exists, but the complete condition is not proven.
- BLOCKED — required environment, authority, or infrastructure unavailable.
- NOT APPLICABLE — only with a documented, technically justified reason.

No optimistic status inflation.

## 8. DBOS edition and version verification

Inspect the actual pinned dependency and implementation.

Verify:

- DBOS SDK version is exactly v1.9.0.
- All invoked APIs are present in the selected open-source distribution.
- No Enterprise-only sleep-suspend or other restricted feature is required.
- OSS polling behavior is explicitly exercised.
- Durable wait behavior survives the actual restart drill.
- Workflow identity, checkpointing, and version handling behave as expected.

Inspect dependency source or authoritative version-specific documentation as necessary.

Do not infer OSS availability from a general feature description.

Record the exact feature, implementation reference, version, edition, and test proving its use.

## 9. Operational cost measurement

Collect measurements rather than making qualitative claims.

At minimum, record:

- Number of executor processes and deployment instances.
- Idle CPU and memory consumption.
- Active execution resource consumption.
- Database connection-pool usage.
- Database writes and polling/query activity associated with waits.
- Recovery time after executor termination.
- Time required to drain or replace an executor version.
- Operational procedures needed to inspect and recover failed workflows.
- Monitoring and alerting gaps.
- Always-available worker cost and implications for Fly Machine autostop.

Measure realistic pilot behavior, particularly multiple outstanding waits.

Do not invent production-scale projections from a small test. Distinguish observed pilot measurements from extrapolated estimates.

## 10. Adversarial review

Challenge the implementation against these failure modes:

- Duplicate Start requests.
- Advisory-lock contention.
- Process termination between DBOS submission and wait-record persistence.
- Redelivery of the same signal.
- Signal delivered before or after timeout.
- Cancellation racing with completion.
- Executor restart during a transaction.
- Workflow version change while a wait is pending.
- Revoked tenant authorization.
- Cross-tenant correlation or workflow ID collision.
- Malformed or oversized payloads.
- Secret leakage in serialized workflow input, logs, or evidence.
- Database connection loss.
- Polling backlog.
- Unexpected error terminal outcomes.
- Stale or orphaned wait rows.
- Concurrent signal and cancellation.
- Deployment rollback with existing workflow records.

Fix genuine correctness or security defects at their root cause.

Add regression tests for each material defect.

Do not use this review as an opportunity to expand features or change the frozen R0 contracts.

## 11. Scope and change restrictions

This phase is verification-first.

Permitted:

- New or improved tests.
- Test-harness corrections.
- Narrow root-cause fixes for demonstrated correctness or security defects.
- Operational instrumentation necessary to measure pilot cost.
- Evidence and documentation updates.

Not permitted:

- New workflow features.
- Additional wait primitives.
- General workflow-engine abstractions.
- Platform-wide DBOS migration.
- Post-MVP bridge, bootstrap, or full CLI conformance work.
- Changes to frozen S1/R0 semantics.
- Production deployment.
- Live provider effects or real payments.
- Destructive database resets.
- Silent ADR decision changes.

Preserve all existing uncommitted changes, especially Increment 4 work.

Do not commit, push, release, or deploy.

## 12. Evidence deliverables

Update:

`docs/rpa-s2-dbospilot-evidence.md`

The report must include:

1. Authorization and scope confirmation.
2. Repository revision and dependency versions.
3. Exact Neon project/branch identity, without credentials.
4. Applied migration versions.
5. Complete test inventory and results.
6. Test execution counts, including skips.
7. WP-R1 and WP-R2 live verification.
8. Increment 4 live-verification results.
9. Actual process-kill recovery drill.
10. Version-draining evidence.
11. Tenant-isolation evidence.
12. DBOS OSS edition and API verification.
13. Operational measurements.
14. Adversarial findings and fixes.
15. Remaining limitations and risks.
16. Acceptance matrix for all eight conditions.

Keep the distinction between:

- Previously proven local tests.
- Newly proven live database tests.
- Actual process-level recovery evidence.
- Simulated or incomplete checks.
- Unverified assumptions.

Record exact command output or reproducible evidence references without exposing secrets.

## 13. Final verdict

Deliver one evidence-based recommendation:

- **PILOT ACCEPTED:** All eight conditions are demonstrated, including actual process-kill recovery.
- **PILOT CONDITIONALLY ACCEPTED:** Remaining gaps are explicitly bounded, non-critical to the demonstrated scope, and have an owner-approved closure plan.
- **PILOT NOT ACCEPTED:** One or more material correctness, security, recovery, or operational requirements failed.
- **PILOT INCOMPLETE:** Required verification could not be executed.

Do not automatically change ADR-001 from PILOT to ADOPT.

A separate owner decision is mandatory for broader adoption. Based on the evidence, recommend ADOPT, DEFER, or REJECT and explain why.

## 14. Autonomous execution instruction

Proceed continuously through every safe, authorized, and executable verification step.

Do not stop because one independent test fails. Investigate the root cause and continue with unrelated verification.

Do not stop at a local green test suite when live evidence remains possible.

If the required owner-terminal Neon environment is available, execute the live gates. If it is unavailable, report the precise access or environment blocker and provide the exact reproducible commands for the owner.

Never claim execution that did not happen.

**The objective is not to make the pilot appear successful. The objective is to prove whether it is safe, recoverable, tenant-isolated, operationally viable, and worthy of a separate adoption decision.**

**Expected outcome:** one defensible W1 pilot acceptance report, with all eight conditions individually evidenced and a separate recommendation on whether DBOS deserves broader adoption.