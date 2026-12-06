## Implementation Result

The ratified v0.1.0 program is complete through E6. Final self-contained report:

  Miniapp Studio v0.1.0 — implementation complete, CONDITIONAL GO

  E4 Golden Path (this session's first half): slice D (estimator/approval/, 9 tests — durable approval
  workflow over native T1 with exactly-once issuance, denial, cancel, journal evidence), then UI +
  convergence + independence: usecase/ canonical ops, 6-screen server/ + webhook through httpbound,
  River worker/, CLI rewire, production wiring, 4 convergence legs, independence battery
  (task mompop:indep:probe). Evidence: plans/evidence/v0-impl/golden2-v1.log,
  plans/evidence/v0-impl/golden2-v1.log.

  E5 Studio + hardening:
  • Stages: runtime-creep audit CLEAN, acceptance matrix (plans/evidence/v0-impl/studio-matrix-v1.md), 8
    reds fixed — including a genuine product bug (admit/checkModules enforced over the MVS graph instead
    of the build closure, forcing test-only modules into allow-lists; now closure-scoped with a shared
    probe).
  • H1: deadcode audit — 4 gated removals proven (test helper, dead gateway client file, superseded MCP
    func, dead kernel private), keeps justified, root dep cleanup + policy inventory updated.
  • H2: error-semantics audit-clean, no changes. H3: one real fix (gateway dropped r.Context on
    status/fetch arms) + 2 regression tests. H4: race suites green (t1 15/15, estimator 10/10) + 2 crash
    tests. H5: two fresh-bootstrap fixes (durable never migrated; persist boot lock) proven on scratch
    PG. H6: TLS serve path, sim PII trim, UI hygiene test, T1 emit sweep clean.

  E6 Docs + gates + freeze:
  • docs/v0.1/ set (catalogue, Golden Path, boundary, ops, gates, release notes), README currency,
    estimator README rewritten.
  • task release:gates umbrella (11/12 green with transcripts), task t1:test, CI modules job + CI-parity
    script green, catalogue lock 15/15, version.txt, maintenance rules.
  • Fixed 10 more drift reds in scope (cmd/studio manifests, dbTestPackages nested-module exclusion,
    testrun fixture).

  Verdict details: 2 store guard tests stay red — verified pre-existing at clean HEAD and explicitly
  gated on the separate acceptance-remediation plan §2 (must not be fixed here). Owner-terminal legs
  pending: Neon integration, Miniapp Neon + loopback probe, t1/mcp live legs, CI dry-run, release-branch
  migrations. One scripts PTY flake observed under parallel load (passes isolated; no code path from
  this work). No commits or tags made — awaiting owner authorization.

◆ Worked for 2h 10m 18s · 5:35 PM · 4/Dec

◆ Recap: Miniapp Studio v0.1.0 implementation is complete with a conditional go pending two blocked
         store guards and owner-terminal legs. Next action: review the go/no-go pack and authorize the
         Neon legs and commit.



## Prompt

# Adversarial Code Review — Miniapp Studio v0.1.0 (E4–E6)

## Mission

Conduct an independent, hostile adversarial code review of the completed Miniapp Studio v0.1.0 implementation, covering E4 Golden Path, E5 Studio and hardening, and E6 documentation, release gates, and codebase freeze.

The implementation report declares:

**Miniapp Studio v0.1.0 — IMPLEMENTATION COMPLETE, CONDITIONAL GO.**

Do not accept this verdict without independently establishing that the implementation is correct, the evidence is genuine, the release boundaries are preserved, and the outstanding conditions are accurately represented.

Your objective is to determine whether the implementation is ready for its Owner's release and commit decision.

This is a read-only review. Do not fix code, tests, documentation, fixtures, plans, evidence, or configuration. Do not commit, tag, push, deploy, or authorize credentials.

## 1. Review authority and scope

Inspect the actual repository at its current HEAD plus complete worktree.

Use these as architectural authority:

- Ratified `plans/prompt77/v0-1-plan-v1.md`.
- Locked T1 architecture in `plans/patterns_plan2.md`.
- Ratified ADRs and frozen Kernel K1–K8 contracts.
- Prompt76 technology-boundary and RT/RTD closeout.
- Actual Taskfiles, CI workflows, release gates, and current implementation tracker.

Inspect all E4, E5, and E6 changes, their regression tests, and their associated evidence.

Start by establishing the exact Git baseline, changed files, untracked files, and current implementation state. Preserve the worktree exactly as found.

The implementation report identifies the following principal evidence:

- `plans/evidence/v0-impl/golden2-v1.log`
- `plans/evidence/v0-impl/studio-matrix-v1.md`
- E5 hardening and regression evidence.
- E6 release-gate transcripts and CI-parity evidence.
- The current go/no-go pack and release checklist.

Discover the complete evidence set from the repository rather than assuming this list is exhaustive.

## 2. E4 — Golden Path adversarial review

### A. Class D estimator and approval workflow

Review the entire `estimator/approval/` implementation and its nine tests.

Attack:

- Duplicate approval and denial delivery.
- Concurrent approval and cancellation.
- Cancellation immediately before and after a durable transition.
- Worker crash at every meaningful step boundary.
- Stale execution ownership and overlapping workflow turns.
- Process replacement and restart during a durable wait.
- Duplicate issuance requests and ambiguous provider outcomes.
- Reconciliation of UNKNOWN effects.
- Tenant and principal substitution.
- Evidence and receipt failure.

Verify:
- The workflow genuinely uses the approved PostgreSQL-native durable runtime.
- Approval authorization is Miniapp-local and enforced at the consequential operation boundary.
- Denial and cancellation cannot accidentally issue an estimate.
- The effect path correctly uses K5/K6/K8.
- No external effect is blindly repeated after an ambiguous outcome.
- The claimed exactly-once issuance semantics are accurate.

Be precise about exactly-once claims: distinguish logical operation idempotency and single-winner execution from the delivery guarantees of an external provider. Do not accept an unconditional exactly-once external-delivery guarantee without proof.

### B. Canonical use cases and ingress convergence

Inspect:
- `usecase/` canonical operations.
- Six-screen `server/` implementation.
- Webhook ingress through `httpbound`.
- River worker integration.
- CLI rewiring.
- Production bootstrap and dependency wiring.

Verify that every ingress is a thin adapter into the same canonical use cases.

Attack:
- Authentication and authorization bypass through alternate ingress.
- Missing tenant or principal context propagation.
- Context cancellation and deadline loss.
- Inconsistent input validation between HTTP, CLI, webhook, and workers.
- Different business behavior caused by adapter-specific logic.
- Duplicate execution through overlapping ingress paths.
- Incorrect error mapping and error disclosure.

Inspect all four convergence legs directly. A test that only checks shared function names is insufficient; verify equivalent authorization, input, state-transition, and effect behavior.

### C. Independence battery

Inspect `task mompop:indep:probe` and its underlying assertions.

Verify that the test establishes actual independence after handoff:

- Standalone application build.
- Miniapp-owned Neon configuration and business state.
- No required Studio runtime or Studio database connection.
- No Studio imports or hidden runtime dependencies.
- Application execution with Studio stopped.
- Replaceable provider adapter.
- No implicit dependency on Studio credentials or control-plane services.

Determine whether the battery proves runtime independence or merely absence of direct imports. Challenge indirect dependencies, generated runtime configuration, shared services, and bootstrap paths.

## 3. E5 — Studio completion and hardening

### A. Studio lifecycle acceptance

Inspect `plans/evidence/v0-impl/studio-matrix-v1.md` and independently trace each lifecycle stage:

Requirements → Generation → Validation → Admission → Approval → Build → Deployment → Handoff.

Verify the eight claimed regression fixes and their tests.

Confirm that the runtime-creep audit is genuinely clean. Studio must remain a software creation and governance control plane, not become the post-handoff business runtime.

### B. Admission MVS/build-closure correction

Give special attention to the `admit/checkModules` correction.

The previous implementation reportedly evaluated the full MVS module graph rather than the actual build closure, forcing test-only modules into allow-lists.

Verify:
- The new closure calculation is correct.
- Test-only modules do not become accidental production requirements.
- Production dependencies cannot evade admission.
- Indirect imports and generated packages are handled correctly.
- The shared probe and regression tests actually distinguish MVS from build closure.
- Existing policy and boundary checks remain effective.

Treat this as a real product correctness fix, not merely a test adjustment.

### C. H1–H6 hardening

**H1 — Dead-code and dependency audit**

Review every removal:
- Test helper.
- Dead gateway client file.
- Superseded MCP function.
- Dead private Kernel implementation.

Verify that removed code was truly unreachable or superseded, that no public contract changed, and that the frozen Kernel semantics remain intact.

Check root dependency cleanup and policy inventory consistency.

**H2 — Error semantics**

Verify the claimed audit-clean result. Look for swallowed errors, incorrect wrapping, lost causes, inconsistent retry classification, and accidental exposure of sensitive details.

No changes were made according to the report; independently establish whether that disposition is justified.

**H3 — Context propagation**

Inspect the gateway status/fetch fix.

Prove that `r.Context()` reaches the relevant operations on every affected branch. Check cancellation, deadline propagation, and resource cleanup.

Verify both regression tests actually reproduce the former bug.

**H4 — Race and crash testing**

Inspect the claimed race suites:
- T1: 15/15.
- Estimator: 10/10.

Inspect the two crash tests and determine whether they prove meaningful recovery invariants rather than merely exercising process termination.

Check whether tests use deterministic barriers and fault-injection seams instead of timing-dependent sleeps.

**H5 — Fresh bootstrap and migration**

Review both reported fixes:
- Durable runtime was not migrated during bootstrap.
- Boot-lock persistence.

Challenge concurrent startup, interrupted initialization, transaction boundaries, process replacement, repeated bootstrap, and partial migration failure.

Independently inspect the scratch PostgreSQL proof and determine exactly what it demonstrates. Distinguish scratch-PG results from mandatory Neon release evidence.

**H6 — Security and operational hygiene**

Inspect:
- TLS serve path.
- Simulated PII trimming.
- UI hygiene test.
- T1 emit/telemetry sweep.

Verify secrets and sensitive data cannot leak through logs, traces, metrics, diagnostics, errors, or simulated output. Confirm TLS is enforced through the actual serving path, not just configured in an unused structure.

## 4. E6 — Documentation, release gates, CI, and freeze

### A. Documentation

Review `docs/v0.1/`, the root README, and estimator README.

Verify that documentation reflects the actual implementation.

Attack:
- Claims of functionality that is incomplete or only planned.
- Incorrect package names or import paths.
- Stale configuration examples.
- Incorrect deployment assumptions.
- Missing owner prerequisites.
- Claims of standalone independence not supported by tests.
- Confusion between T0, T1, Studio, and Miniapp responsibilities.

Confirm that human-facing documentation remains separate from AI-agent instructions in `AGENTS.md` and zero-CLI instructions in `AGENTS_ZERO_CLI.md`.

### B. Release-gate umbrella

Inspect the actual `task release:gates` definition and every constituent target.

The reported result is 11/12 green.

Determine:
- The identity of all twelve gates.
- Which eleven actually passed.
- Which gate did not pass and why.
- Whether the umbrella task reports partial success honestly.
- Whether every gate is wired to a real executable command.
- Whether any important acceptance condition is omitted.
- Whether task execution and CI enforce equivalent contracts.

Do not describe 11/12 as fully green.

Inspect:
- `task t1:test`.
- CI modules job.
- CI-parity script.
- Catalogue lock check (15/15).
- `version.txt`.
- Maintenance rules.
- Any additional gate transcripts.

Check that the catalogue lock actually prevents unauthorized additions or responsibility changes rather than merely documenting the intended catalogue.

### C. Ten additional drift fixes

Inspect the reported fixes to:
- `cmd/studio` manifests.
- `dbTestPackages` nested-module exclusion.
- `testrun` fixture.

Determine whether each fix addresses the underlying defect and whether it creates an unintended exclusion or blind spot in the release tooling.

### D. PTY flake

Investigate the scripts PTY flake observed under parallel load.

The report says it passes in isolation and is unrelated to the implementation.

Verify:
- The actual failure mode.
- Whether it is environmental or a deterministic concurrency defect.
- Whether parallel CI or release execution can encounter it.
- Whether the current release process is reproducible despite the flake.

Classify it accurately. Do not dismiss an operationally reproducible CI failure merely because an isolated rerun passes.

## 5. Critical review — the two excluded store-guard failures

This is a mandatory high-priority part of the review.

The report states that two store-guard tests remain red, were reproduced at clean HEAD, and are explicitly gated by the separate acceptance-remediation plan §2. They must not be fixed in this implementation scope.

Independently verify:

1. Exact test names, packages, assertions, and failure output.
2. Whether both failures genuinely exist at the claimed clean baseline.
3. Whether their causes are unchanged by E4–E6.
4. Whether the current implementation introduced any additional failures or weakened their assertions.
5. Whether the separate acceptance-remediation plan §2 exists, is authoritative, and provides concrete remediation and acceptance criteria.
6. Whether the affected store behavior creates a current security, data-integrity, tenant-isolation, or external-effect risk.
7. Whether the failures can legitimately be isolated from the v0.1.0 Golden Path and production guarantees.
8. Whether the plan explicitly prevents them from being forgotten after release.

Do not fix these tests or their underlying behavior. Their disposition is outside this implementation scope.

However, do not automatically accept a known red test as a harmless exception. If either failure undermines a v0.1.0 invariant, classify it as a release blocker despite its pre-existing status.

State clearly whether the conditional-go exception is technically justified.

## 6. Owner-terminal release legs

The following remain pending and must not be represented as PASS:

- Neon integration.
- Miniapp Neon plus loopback independence probe.
- T1/MCP live legs.
- CI dry-run.
- Release-branch migrations.

For each leg:
- Find the exact task/command and runbook.
- Identify prerequisites and required credentials.
- Determine whether the leg is a release prerequisite or optional additional evidence.
- Check whether current local evidence legitimately covers any part of it.
- Identify what remains unproven.
- Specify the exact Owner action required, preferably as one consolidated action.

Do not execute owner-authorized or credential-dependent live operations during this review. Do not create/delete Neon branches, modify secrets, or perform deployments.

Classify every outstanding leg as BLOCKED, NOT RUN, or WAITING FOR OWNER ACTION.

## 7. Frozen architecture and release integrity

Verify all implementation changes against the ratified v0.1.0 plan and locked boundaries:

- T0 K1–K8 unchanged in contract and authority.
- Locked T1 catalogue preserved.
- No unauthorized packages or capabilities.
- No duplicate authorization, effect, idempotency, retry, scheduler, or workflow authorities.
- D1 River/minirun split preserved.
- PostgreSQL/Neon-only infrastructure policy preserved.
- `sslmode=verify-full` enforcement intact.
- No Studio runtime dependency after handoff.
- No generic agent runtime.
- AI-disabled Golden Path remains genuinely independent of AI dependencies.
- No business runtime behavior leaked into Studio.
- No unapproved DBOS expansion.
- Twelve-Factor principles remain satisfied.

Inspect the codebase freeze mechanism and v0.1.x maintenance rules. Establish whether catalogue and scope freeze are enforced by executable checks and process rules, not just prose.

Inspect the worktree for unintended files, generated credentials, DSNs, temporary artifacts, duplicate plans, and evidence inconsistencies.

Confirm that no commit or tag was made and that the Owner retains control over those actions.

## 8. Verification discipline

Read the code exercised by every load-bearing test.

Inspect evidence provenance, timestamps, exit codes, task commands, and source revisions.

Re-run safe, hermetic verification where useful, after inspecting task definitions and side effects. Do not rerun expensive owner-terminal live legs.

Do not treat:
- Test count as coverage proof.
- A successful isolated rerun as proof of CI reliability.
- Scratch PostgreSQL as Neon proof.
- Unit tests as distributed-system proof.
- Logs as K4 evidence or K8 receipts.
- An absent import as proof of runtime independence.
- A green CI subset as full release acceptance.

Every finding must cite exact `file:line` locations and identify the relevant test or evidence artifact.

Use these statuses:
- PASS
- FAIL
- BLOCKED
- NOT RUN
- NOT VERIFIED

Never conflate them.

## 9. Review severity

- **BLOCKER:** Security, tenant isolation, data integrity, external-effect correctness, architectural authority violation, or release-critical failure.
- **MAJOR:** Broken Golden Path class, incomplete handoff, nonfunctional recovery, dishonest gate, or substantial release acceptance gap.
- **MINOR:** Bounded correctness risk, operational fragility, incomplete test protection, or documentation defect.
- **OBSERVATION:** Nonblocking concern with a clear and accepted disposition.

For each finding provide:
- Exact `file:line`.
- Trigger or adversarial interleaving.
- Consequence.
- Evidence and reproduction.
- Smallest root-cause correction or required Owner action.
- Whether it blocks v0.1.0.

Do not manufacture findings, but do not soften genuine release risks.

## 10. Deliverable

Create one review report at:

`plans/prompt77/adv_review_v0.1.0.md`

The report must contain:

1. Executive verdict and strongest reason.
2. Reviewed Git baseline and worktree state.
3. Findings table with severity, file:line, trigger, consequence, and release impact.
4. Detailed E4 Class A–D and Golden Path assessment.
5. Detailed E5 hardening assessment, especially MVS/build-closure and fresh-bootstrap fixes.
6. E6 documentation, release-gate, CI, and freeze assessment.
7. Exact disposition of both excluded store-guard test failures.
8. Owner-terminal release-leg matrix.
9. Frozen-boundary audit.
10. Evidence integrity and reproducibility assessment.
11. Residual risks and limitations.
12. Final go/no-go recommendation.

Use one of these verdicts:

- **APPROVE — GO:** Release conditions satisfied; no unresolved blockers.
- **CONDITIONAL GO:** Implementation is sound, with specifically bounded Owner-terminal prerequisites or explicitly accepted exceptions.
- **NEEDS-REWORK:** Concrete implementation or verification defects must be addressed.
- **REJECT:** Fundamental architecture or safety approach is unsound.

The report must separately state whether the code is ready for commit, ready for release candidate, and ready for public v0.1.0 release. These are not necessarily the same decision.

## Review rules

- Read-only. Do not modify code, tests, plans, fixtures, evidence, or configuration.
- Do not fix the known two store-guard failures.
- Do not expand the implementation scope.
- Do not create a competing implementation plan.
- Do not commit, tag, push, deploy, or alter credentials.
- Preserve the complete worktree.
- Do not ask routine questions that repository inspection can answer.
- No endless review cycles: identify genuine structural blockers and material release risks only.

The purpose is to establish whether the reported v0.1.0 implementation is genuinely correct and whether its CONDITIONAL GO is justified by evidence, not optimism.