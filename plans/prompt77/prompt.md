# Prompt 77 — Final Miniapp Studio v0.1.0 Implementation Plan

## Mission

Produce the final, comprehensive implementation plan to bring Miniapp Studio to a coherent, production-minded **v0.1.0 release**, using the attached `patterns_plan2.md` as the architectural reference, with particular authority given to:

- **LOCKED — T1 ARCHITECTURE**
- **Section 9 — My recommendation for the eventual MVP**
- The architecture, runtime boundaries, and Twelve-Factor requirements established elsewhere in that document.

This is the final planning mandate for the current codebase.

The objective is to:

1. Complete and harden the essential Miniapp Studio platform and its locked T1 foundation.
2. Establish the Mom-n-Pop Golden Path as the reference implementation demonstrating what a generated Miniapp looks like and how it executes.
3. Make the repository coherent, documented, tested, reproducible, secure, and releasable as v0.1.0.
4. Freeze the resulting Studio codebase against feature expansion.
5. Move nonessential T1 capabilities, enhancements, and non-release-blocking bug fixes into an explicitly prioritized future-work pipeline.

Do not plan an indefinite development program. Define a bounded release, explicit acceptance criteria, and a defensible stopping point.

**This task is to write the implementation plan only. Do not implement it, modify application code, fix defects, commit, tag, or deploy anything.**

---

## 1. Establish the actual repository baseline

Before designing the plan, inspect the complete current repository and working state.

Inspect at minimum:

- Git HEAD, branch, modified and untracked files.
- Root `AGENTS.md` and `AGENTS_ZERO_CLI.md`.
- README and architecture documentation.
- Existing T1 packages, framework runtime, Kernel contracts, and application examples.
- All Taskfiles and actual available commands.
- CI workflows, dependency and security checks, admission policies, and deployment configuration.
- Existing tests, fixtures, conformance suites, migration files, and evidence.
- `plans/prompt76/todo.md` and the completed remediation evidence.
- `plans/prompt76/adv_review2.md` and any subsequent closeout documentation.
- The technology-boundary policy, relevant ADRs, and existing Neon/PG deployment requirements.

Treat historical status reports as evidence to be verified against the current checkout, not as proof that the codebase remains unchanged.

Preserve existing uncommitted work. Do not discard, overwrite, or reinterpret existing Owner decisions.

Produce an evidence-based inventory showing:

- Complete and verified.
- Implemented but incomplete.
- Missing.
- Defective.
- Unverified or dependent on an Owner action.
- Candidate for future work.

Identify the actual source paths, APIs, dependencies, test coverage, and architectural constraints. Do not invent package implementations or claim that a capability exists simply because it appears in the roadmap.

## 2. Preserve the locked architecture

The plan must implement the existing architecture, not redesign it.

The governing model is:

**Miniapp Studio control plane → independently executable generated Miniapp → T1 Foundation → frozen T0 Kernel → Miniapp-owned PostgreSQL → external providers.**

Responsibilities remain distinct:

- Studio creates, validates, packages, deploys, and hands off software.
- The generated Miniapp executes the business application.
- T1 provides reusable, domain-agnostic application mechanics.
- T0 K1–K8 provides the frozen correctness and safety contracts.
- The Miniapp owns domain models, business rules, application policies, integrations, and business data.

After handoff, a Miniapp must execute independently. It must not require a live Studio dependency to carry out its business operations.

Preserve the separation between Studio-owned Neon and Miniapp-owned Neon. Do not merge their database, credentials, or authority domains.

### Frozen T0 boundaries

Kernel K1–K8 are complete and frozen.

No new Kernel primitive, Kernel redesign, private Kernel extension, or duplicated Kernel authority is authorized.

T1 may make existing Kernel contracts easier to use, but it cannot change their semantics.

### Frozen execution authority

Preserve the existing operation classes:

- **A:** synchronous Go handler and PostgreSQL transaction.
- **B:** River delivery and retry, with minirun/K5–K8 execution safety.
- **C:** River delivery plus bounded batch progress, per-record idempotency, and execution safety.
- **D:** PostgreSQL-native durable workflow runtime.

Preserve D1:

- River owns job delivery, scheduling, and queue retries.
- minirun and K5–K8 own execution claims, fencing, idempotency, and effect reconciliation.
- Class D durable state remains Miniapp-owned PostgreSQL state.
- No competing scheduler, retry engine, workflow interpreter, or effect-safety mechanism.

DBOS remains bounded by existing decisions. Do not expand the DBOS pilot or use it to introduce a second Class D authority.

### Other locked boundaries

- Go is the framework implementation language.
- PostgreSQL is the supported database; Neon is the mandatory provider under the approved technology policy.
- Preserve the approved PostgreSQL version and TLS requirements, including `sslmode=verify-full`.
- Do not introduce alternative databases, queues, workflow engines, or infrastructure providers.
- Preserve existing deployment-provider decisions.
- No mandatory frontend framework.
- No generic autonomous-agent framework.

Do not reopen these decisions in the plan.

---

## 3. Implement the locked T1 catalogue

The following catalogue is final. The plan must account for every package and its actual implementation status.

### Twelve essential core packages

1. `config`
2. `identity`
3. `policy`
4. `evidence`
5. `observe`
6. `lifecycle`
7. `resilience`
8. `providerkit`
9. `httpbound`
10. `runlib`
11. `minirun`
12. `evalkit`

These constitute the essential T1 application foundation.

The plan must define the required contract, dependencies, implementation scope, conformance tests, documentation, and release status of each package.

Particular attention:

**`config`**
- Twelve-Factor Factor III.
- Environment-driven deployment configuration.
- Typed configuration and validation.
- Safe defaults and fail-fast startup.
- Secret references and redaction, without becoming a secret manager.
- Machine-readable configuration specification for Studio deployment validation.
- Immutable startup configuration snapshots.

**`identity`**
- Consistent workload, principal, tenant, delegation, and execution context.
- Trusted context propagation across supported ingress and worker boundaries.
- No replacement for K1–K3 or Miniapp-local authorization.

**`policy`**
- Reusable policy evaluation mechanics.
- Business policy meaning remains application-owned.
- No duplicate authorization authority.

**`evidence`**
- Reusable application evidence mechanisms.
- Preserve K4/K8 contracts and their distinct responsibilities.
- Never treat diagnostic telemetry as audit evidence or an effect receipt.

**`observe`**
- Structured diagnostic logs, metrics, distributed traces, and correlation.
- Use OpenTelemetry as the instrumentation standard.
- Instrument HTTP, application operations, River, Class D, database operations, external providers, and AI when enabled.
- Preserve trace context across process boundaries and durable workflow resumes.
- Avoid high-cardinality metric labels and sensitive-data leakage.
- Telemetry failure must not change business outcomes.

**`lifecycle`**
- Startup and initialization.
- Readiness and graceful shutdown.
- Stop accepting new work during termination.
- Stop claiming new jobs and drain in-flight work within bounded limits.
- Flush telemetry and release resources.
- Do not become a process supervisor.

**`resilience`**
- Deadlines, timeouts, circuit breakers, bulkheads, concurrency controls, load shedding, and backpressure.
- Must not introduce a competing retry authority with K7 or River.

**`providerkit`**
- Safe generic outbound HTTP and provider boundaries.
- Error normalization, response validation, timeouts, and webhook verification.
- Provider-specific business integrations remain Miniapp-owned.

**`httpbound`**
- Safe HTTP ingress and request validation.
- Transport boundaries, middleware, limits, and secure server behavior.
- No business logic in transport adapters.

**`runlib`**
- Bounded execution helpers and shared runtime execution conventions.

**`minirun`**
- Class B/C execution safety and integration with the frozen Kernel.
- Preserve claims, fencing, progress, idempotency, and effect-safety boundaries.

**`evalkit`**
- Reusable conformance, fault-injection, adversarial, and reliability verification support.

Do not create additional core packages such as `health` or `ministd`; the locked catalogue is authoritative. Place their relevant responsibilities in the existing assigned packages.

Every package requires a narrow contract, documented ownership, tests, and controlled versioning. Avoid unnecessary Go module fragmentation; recommend a versioning model consistent with the actual repository structure.

### Seven capability packages

1. `webauth`
2. `approvals`
3. `river`
4. `durable`
5. `aillib`
6. `toolbound`
7. `blobkit`

These are included according to application capabilities.

The plan must distinguish which are required for the v0.1.0 Golden Path and which should be deferred.

Expected Golden Path candidates:

- `webauth` for the human-facing application.
- `approvals` for the estimate approval process.
- `river` for Class B/C.
- `durable` for Class D.

AI-related packages (`aillib`, `toolbound`) and file/document capability (`blobkit`) must be assessed against the actual MVP requirements. Do not implement optional functionality merely to populate the catalogue.

The reference application must work with AI completely disabled.

---

## 4. Make Mom-n-Pop the Golden Path reference Miniapp

Use Section 9 of `patterns_plan2.md` as the canonical MVP example.

The result must demonstrate what a real generated Miniapp looks like, how its business operations are structured, and how the runtime safely executes them.

**One business domain. Four execution classes. One application runtime.**

The reference Miniapp is a demonstration and acceptance fixture for the framework, not a reason to hardcode Mom-n-Pop business assumptions into Studio or T1.

### Class A — Lead lookup

A synchronous operation.

Demonstrate:
- Human-facing lead lookup and validation.
- Trusted request and tenant context.
- Miniapp-local authorization.
- Application-owned domain logic.
- Appropriate PostgreSQL transaction behavior.

### Class B — Customer follow-up

A retryable asynchronous operation.

Demonstrate:
- Business transaction and River enqueue semantics.
- River delivery and redelivery.
- minirun execution-safety integration.
- K5/K6/K8 handling for external effects.
- Safe behavior under transient errors and worker crashes.

### Class C — Contact import

A bounded batch operation processing a substantial collection, such as 10,000 contacts.

Demonstrate:
- Stable batch identity and input digest.
- Per-record idempotency.
- Durable cursor/progress.
- Partial-failure behavior.
- Safe continuation and recovery without reprocessing completed records.
- Tenant isolation under shared workers.

### Class D — Estimate approval

A PostgreSQL-native durable business workflow.

Demonstrate:
1. Receive and validate a lead.
2. Calculate an estimate using deterministic business rules.
3. Persist the estimate proposal.
4. Wait durably for an authorized human approval.
5. Resume after an authenticated, deduplicated approval signal.
6. Issue the approved estimate through a simulated or controlled provider.
7. Handle UNKNOWN outcomes through reconciliation.
8. Record appropriate evidence and receipts.

Include restart recovery, timers, cancellation, workflow version identity, fencing, and stale-worker protection.

Keep Class D deliberately limited to sequential named steps, checkpoints, durable waits, signals, timers, restart recovery, cancellation, and immutable workflow versions.

Do not add parallel workflow graphs, automatic compensation, or sophisticated workflow migration tooling.

### Reference application experience

The Golden Path should include an approachable human-facing Web UI sufficient to demonstrate the business application end to end.

The frontend belongs to the example Miniapp, not T1. Do not introduce a mandatory frontend framework into the Go foundation.

All UI actions must invoke the same canonical application use cases used by other ingress mechanisms.

Preserve the architecture in which HTTP, MCP, CLI, webhook, River, and durable workflow adapters converge on registered application operations instead of implementing separate business logic.

AI should be completely optional and disabled in the initial Golden Path. Business tests must pass without a model, agent, or external AI dependency.

The plan should identify the minimum useful user journey and the corresponding screens, operations, states, and acceptance tests. Avoid building a full product UI or generic UI component framework.

### Independence test

The generated Mom-n-Pop application must:
- Build as a standalone Go application.
- Own its own PostgreSQL/Neon configuration and business state.
- Run independently after handoff.
- Have no runtime dependency on Studio.
- Use the same T0/T1 contracts as any other generated Miniapp.
- Be replaceable or extensible at the provider-adapter boundary.

Studio must demonstrate that it can generate, validate, package, and deliver this application without becoming part of its ongoing business execution.

---

## 5. Define the v0.1.0 release boundary

This is the most important planning decision.

Define exactly what must be complete for a defensible v0.1.0 and what can wait.

The release should deliver a coherent, usable, independently demonstrable Miniapp Studio platform — not merely a repository that compiles.

The plan must address:

### Studio control-plane essentials

Inspect the existing implementation and establish the minimum complete lifecycle:

Requirements → generation → validation → admission → approval → build → deployment → handoff.

For each stage, identify actual implementation, gaps, tests, and release acceptance criteria.

Do not duplicate business runtime responsibilities inside Studio.

### Runtime essentials

Complete the framework's bootstrap, registration, dispatch, context, and lifecycle contracts sufficiently to host the reference Miniapp through all four execution classes.

### T1 essentials

The twelve core packages form the locked essential foundation. Establish their minimum coherent v0.1.0 contracts and implementation level.

Do not overengineer them. Where a capability is not exercised by the Golden Path, prefer a narrow reusable implementation and conformance proof over a speculative abstraction.

### Capability scope

Explicitly identify the capability packages required for the Golden Path and defer unused capabilities.

### Deployment and operations

Verify the complete application lifecycle, including:
- Startup configuration and secret injection.
- Database connection and TLS validation.
- Database migrations and safe initialization.
- Readiness and health signaling within `lifecycle`.
- Graceful termination and worker draining.
- Structured diagnostic telemetry.
- Process replacement and recovery.
- Backing-service failure behavior.
- Application release identity and configuration visibility.
- Deployment and rollback/handoff procedures.
- Backup/restore or recovery assumptions for Miniapp-owned state.

### Documentation

Define the minimum complete human-facing documentation:
- Root README describing Studio, its purpose, architecture, capabilities, current limitations, and getting started.
- Architecture and T1 catalogue documentation.
- Golden Path/Mom-n-Pop reference documentation.
- Configuration reference and deployment prerequisites.
- Build, test, release, migration, and recovery instructions.
- Clear explanation of the Studio versus generated-Miniapp responsibility boundary.

Keep AI-agent instructions in `AGENTS.md`; zero-CLI procedures belong in `AGENTS_ZERO_CLI.md`. README must remain human-oriented.

Do not duplicate instructions across documents.

---

## 6. Tighten the codebase for v0.1.0

The plan must include a systematic engineering-hardening phase, driven by actual repository findings.

Assess:

**Code quality**
- Package ownership and dependency direction.
- Duplicate helpers and unnecessary abstractions.
- Dead code, stale interfaces, abandoned experiments, and unused dependencies.
- Error semantics and error wrapping.
- Resource ownership and cleanup.
- Context cancellation and deadline propagation.
- Concurrency and race safety.
- Naming and API consistency.
- Configuration and dependency initialization.
- Compatibility and migration correctness.

**Reliability and distributed-system correctness**
- Tenant isolation.
- Claim ownership and fencing.
- Idempotency and effect reconciliation.
- Duplicate delivery and retry behavior.
- Cancellation and crash recovery.
- Stale workers and overlapping executions.
- Durable timer and signal semantics.
- Workflow version compatibility.
- Provider ambiguity and UNKNOWN effects.
- Bounded resource usage and backpressure.

**Security**
- Authentication and authorization boundaries.
- Secret handling and accidental disclosure.
- Tenant-scoped access.
- Webhook authenticity.
- Input and output validation.
- HTTP limits and resource-exhaustion exposure.
- SQL and migration safety.
- Dependency and supply-chain risks.
- Sensitive data in logs, traces, metrics, and error messages.

**Build and release quality**
- Dependency pinning and reproducibility.
- Clean builds.
- Format, vet, test, and race gates.
- Static analysis and security checks available in the repository.
- CI consistency with local Taskfile workflows.
- Migration bootstrap and upgrade behavior.
- Deterministic artifact generation.
- Release notes, licensing, and dependency attribution where applicable.

Do not plan cosmetic refactoring for its own sake. Each change must remove a real defect, simplify a boundary, improve reliability/security, or establish a required release guarantee.

---

## 7. Separate release blockers from future work

The goal is to freeze the codebase after v0.1.0, not to pretend that all conceivable work is complete.

Create a clear classification for every identified gap.

### Must complete before v0.1.0

Examples:
- Correctness, data-integrity, security, authorization, and tenant-isolation defects.
- Defects that can corrupt state or duplicate external effects.
- Broken recovery, migration, or release behavior.
- Incomplete mandatory core T1 contracts.
- Golden Path acceptance failures.
- Build, test, or admission failures beyond explicitly established baselines.
- Missing documentation needed to operate the released system safely.
- Material Twelve-Factor violations in the supported deployment path.

No known release-blocking defect may be silently deferred.

### May enter the future-work pipeline

Examples:
- Nonessential capability packages.
- AI integrations and more advanced agent functionality.
- Advanced file/document processing.
- Realtime UI features and specialized search.
- Additional providers and integrations.
- Performance improvements without demonstrated release impact.
- Noncritical bug fixes with bounded, understood impact.
- Advanced workflow features deliberately excluded from the Class D MVP.
- New features that do not contribute to the v0.1.0 acceptance contract.

For every deferred item, document:
- Unique backlog ID.
- Problem or opportunity.
- Reason for deferral.
- Impact and severity.
- Dependencies.
- Acceptance criteria for future implementation.
- Conditions that would promote it to release-blocking work.

Use explicit severity and priority. A data-loss, security, or correctness problem cannot be classified as nonessential merely to meet a date.

Preserve existing known residuals and previously reviewed findings. Verify whether each has been fixed, documented, accepted as a bounded limitation, or requires resolution before release.

---

## 8. Release quality gates and acceptance criteria

Define executable, repository-grounded release gates.

Inspect Taskfiles and CI first. Reference actual commands; do not invent new commands or assume tools are installed.

The implementation plan must cover:

### Core verification
- Formatting.
- Static analysis/vet.
- Full build.
- Unit and package tests.
- Race-enabled suites.
- T1 conformance.
- Kernel conformance without modifying frozen Kernel contracts.
- Admission policy and package-boundary checks.
- Golden Path end-to-end tests.

### Database verification
- Neon-backed integration tests.
- Supported PostgreSQL baseline.
- Migration fresh bootstrap.
- Upgrade and, where supported, downgrade/re-upgrade behavior.
- Tenant isolation and database permission tests.
- TLS and endpoint-policy checks.
- Crash/restart and concurrent-worker tests.

### Class A–D acceptance
- Class A transactional behavior.
- Class B River delivery/redelivery and safe effects.
- Class C bounded, resumable batch processing.
- Class D durable waits, signal delivery, timers, cancellation, restart recovery, version compatibility and reconciliation.

### Security and operations
- Configuration validation and secret redaction.
- Authentication and authorization tests.
- Observability correlation.
- Sensitive-data redaction.
- Graceful shutdown and drain behavior.
- Resource-bound enforcement.
- Provider failure and ambiguous outcome tests.

### CI and release evidence
- CI must enforce the same meaningful contracts as the approved Taskfile workflows.
- Every release gate must have reproducible evidence.
- Distinguish PASS, FAIL, BLOCKED, and NOT RUN.
- Skipped tests must never be counted as passing.
- Existing pre-existing test baseline failures must be compared by exact test identity, not merely by count.
- Live database evidence must identify the actual database version and execution environment.

Use Neon branches under the existing approved workflow. No Docker/local-Postgres fallback where the technology policy disallows it. PG16 testing must be marked NOT RUN if no authorized PG16 project is available; do not imply that PG18 proves PG16.

### v0.1.0 release acceptance

Define a single go/no-go checklist requiring:
- All required platform and T1 contracts implemented.
- Golden Path succeeds across A–D.
- AI completely disabled and no AI dependency required.
- Generated Miniapp runs independently after handoff.
- All mandatory gates pass.
- No unresolved release-blocking defects.
- Documentation and configuration references are accurate.
- Artifacts and dependencies are reproducible.
- Future-work backlog is explicit.
- Frozen-boundary audit passes.
- Release notes and version metadata are ready.

---

## 9. Establish the codebase freeze

The implementation plan must define what "freeze" means operationally.

After the v0.1.0 release candidate satisfies all acceptance criteria:

- No new feature development in the frozen Studio scope.
- No expansion of the locked T1 catalogue.
- No architecture redesign or new Kernel primitives.
- No opportunistic dependency or framework additions.
- No optional capability work folded into the release without an explicit Owner decision.
- Only release-critical defect corrections may reopen the frozen scope.
- Every post-freeze change must be classified as a release-critical fix or a separately authorized future enhancement.

Define the maintenance policy for the v0.1.x line, the conditions for reopening the codebase, and how future T1 packages and bug fixes move through the backlog.

Do not confuse code freeze with abandoning the project. The objective is a stable foundation for building future Miniapps, not endless platform expansion.

---

## 10. Required implementation plan structure

Create one canonical implementation plan following the repository's existing planning conventions. Prefer a single source of truth; do not create overlapping plans or duplicate trackers.

The plan should contain:

1. Executive summary and v0.1.0 release objective.
2. Locked architectural assumptions and non-negotiable boundaries.
3. Verified current-state inventory with source paths and evidence.
4. T1 package-by-package implementation and conformance matrix.
5. Capability-package inclusion/deferment decisions.
6. Mom-n-Pop Golden Path architecture and user journey.
7. Studio control-plane completion scope.
8. Twelve-Factor and operational-hardening matrix.
9. Codebase cleanup and v0.1.0 tightening scope.
10. Dependency-ordered implementation phases.
11. Concrete work units with:
    - Goal.
    - Exact scope and expected files/packages.
    - Dependencies.
    - Acceptance criteria.
    - Regression and conformance tests.
    - Required evidence.
    - Risks and rollback considerations.
12. Release gates and go/no-go checklist.
13. Deferred future-work backlog, with priorities and promotion criteria.
14. Frozen-boundary and change-control rules.
15. Risks, known residuals, Owner-only decisions, and external dependencies.
16. Final definition of done.

Organize the implementation phases by dependencies rather than arbitrary package ordering. The plan should identify foundational contracts first, then runtime integration, the Golden Path, hardening, and release closure.

Where possible, reuse existing packages, contracts, evidence, Taskfiles, and documentation. Avoid creating a replacement architecture simply to make the plan easier to write.

---

## 11. Execution and planning discipline

Follow the repository's agent instructions and zero-CLI operating model.

- Autonomous repository inspection and planning.
- Taskfile-first command recommendations.
- No manual CLI sequences for the Owner.
- Identify the single consolidated Owner action only where credentials or authority genuinely require it.
- Preserve uncommitted work.
- Do not commit, tag, push, deploy, or alter credentials.
- Do not ask questions that can be answered by inspecting the repository.
- If a decision cannot be resolved from existing authority, state the issue and the smallest necessary Owner decision.
- Do not reopen locked architecture.
- No scope expansion.

The plan must be implementable by a coding agent without requiring another architectural planning cycle. Avoid vague work items such as "improve reliability" or "finish observability"; describe concrete changes and testable invariants.

Do not invent source paths, commands, tests, package APIs, or capabilities. Ground every recommendation in the actual codebase.

## 12. Final deliverable and completion report

Deliver:

**One canonical v0.1.0 implementation plan**, with a clear path from the current repository state to release and freeze.

Also ensure the plan explicitly identifies:

- Which T1 packages must be complete for v0.1.0.
- Which capability packages are required by the Golden Path.
- Which packages and enhancements are deferred.
- Which defects must be fixed before release.
- Which nonblocking bugs can safely enter the future pipeline.
- Exactly how Mom-n-Pop proves all four execution classes.
- How Studio hands off an independently executable Miniapp.
- Which release gates demonstrate that the codebase is ready to freeze.

Finish with a concise report containing:
- Plan file path.
- Repository baseline inspected.
- Main scope decisions.
- Release blockers found.
- Deferred work categories.
- Owner decisions, if any.
- Confirmation that no application code or unrelated files were modified.

**The final outcome should be a stable Miniapp Studio v0.1.0 foundation and a credible Golden Path reference Miniapp — not a perpetually expanding framework.**

The governing principle remains:

**The framework defines how applications execute. T1 supplies reusable application mechanics. The Kernel guarantees safety. The Miniapp owns business meaning. Studio creates and delivers the software.**