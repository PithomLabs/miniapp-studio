# Task: Produce the Technology Boundary Invariant Implementation Plan

You are the senior architect and implementation planner for Miniapp Studio.

## Objective

Produce a repository-grounded, implementation-ready plan to establish and enforce the following Owner-approved architectural invariant:

**Miniapp Studio must remain technology-agnostic for business application integrations and implementation choices, while enforcing a deliberately constrained infrastructure substrate.**

The framework must not become coupled to arbitrary databases, queues, workflow engines, cloud providers, CRM systems, AI providers, or other application-specific technologies.

The approved infrastructure boundary is PostgreSQL on Neon, with Riverqueue and DBOS governed by the operation's Class A–D execution requirements and applicable ADR decisions.

This must become an enforceable architectural rule—not merely documentation or a coding convention.

**This task authorizes planning only. Do not implement the changes.**

## 1. Authoritative architectural decisions

Treat the following as the approved direction. Do not reopen these decisions or propose alternative infrastructure stacks.

### 1.1 Framework and infrastructure boundary

- Go remains the framework implementation language.
- PostgreSQL is the only supported database engine.
- Neon is the mandatory PostgreSQL platform across the approved development, CI, preview, staging, production, and application environments.
- Riverqueue and DBOS are the only approved queue/workflow execution technologies.
- Their use is governed by the operation's execution class and the applicable qualification/ADR rules.
- Do not introduce another database engine, queue implementation, workflow engine, or infrastructure provider as a framework-level dependency or first-class supported alternative without explicit Owner approval.
- Do not interpret this policy as requiring every Miniapp to use every approved technology.

The existing deployment and execution-environment policies remain independently authoritative. Do not silently expand this task into a change to Fly Machines, Sprites, deployment topology, compute placement, or trust boundaries.

### 1.2 Class A–D execution policy

Use the following matrix as the governing direction:

| Class | Required execution model | Database |
|---|---|---|
| A | Synchronous Go handler and PostgreSQL transaction. No queue or workflow engine by default. | Neon PostgreSQL |
| B | Riverqueue for one-shot, independently retryable background jobs, with transactional enqueue. | Neon PostgreSQL |
| C | Riverqueue plus durable progress and per-record idempotency by default. DBOS only when workload-specific evidence and the required ADR justify it. | Neon PostgreSQL |
| D | PostgreSQL-native durable execution by default. DBOS only after the applicable ADR-001 qualification gates are satisfied and the decision is approved. | Neon PostgreSQL |

Important rules:

- Execution class is assigned per operation, not per Miniapp.
- Class, compute placement, and trust mode are independent dimensions.
- Async, scheduled, or multi-step execution alone does not justify DBOS.
- Do not route the same workload to both River and DBOS as competing authoritative execution substrates.
- DBOS adoption must satisfy the existing qualification requirements and human-review authority. Automated checks may validate the record and evidence but must not make the business-consequence or net-complexity judgment.
- No operation may infer permissions from its execution class or compute placement.
- Preserve explicit idempotency, recovery, effect reconciliation, and partial-failure semantics.

**Resolve the documentation conflict explicitly:** some older documents describe Class D as DBOS by default, while `miniapp-studio-ultimate-roadmap-v2.md` establishes PostgreSQL-native execution as the baseline until ADR-001 qualification gates justify DBOS. The newer Owner-approved direction above governs. Identify every conflicting normative document and plan the appropriate correction without silently rewriting historical records.

### 1.3 Technology-agnostic application boundaries

Business application choices remain replaceable and application-owned, including:

- CRM, ERP, payroll, accounting, and other SaaS providers.
- External APIs and integration providers.
- AI models, AI providers, and agent harnesses.
- Frontend and presentation technologies.
- Domain-specific libraries, schemas, and business rules.
- Application-specific authentication integrations, subject to Studio's security and authorization contracts.

The framework should expose stable contracts, capability boundaries, and conformance requirements rather than hardcoding individual provider implementations.

A Miniapp may use a provider SDK or an application-specific library when needed. That does not authorize making the SDK a mandatory framework dependency or coupling framework core packages to it.

## 2. Repository investigation — required before planning

Inspect the actual repository and its current state before writing the plan.

First establish:

- Repository root, current branch, HEAD, and worktree status.
- Existing uncommitted changes and owner-owned work that must remain untouched.
- Current architecture documents, ADRs, roadmaps, contributor/agent instructions, dependency policies, and implementation plans.
- Existing Taskfiles, CI workflows, package boundaries, import/dependency checks, `studio app check` or equivalent admission tooling, and relevant tests.

Do not assume that a previously discussed implementation exists. Verify every claimed capability in the repository.

Inspect at least:

1. `miniapp-studio-ultimate-roadmap-v2.md`
2. `app_category_guidelines.md`
3. Relevant `plan4.x` and subsequent approved architecture/implementation records.
4. The T0/T1/T2/KILL kernel-growth doctrine in `patterns3.md` and any adopted successor policy.
5. Existing PostgreSQL/Neon/TLS/environment policies.
6. Class A–D and ADR-001 documentation.
7. Dependency and package-boundary policies.
8. Existing application templates, generators, manifests, admission checks, and CI gates.
9. Existing database, River, and DBOS adapters and their actual import/dependency boundaries.

Search the entire repository for:

- Database drivers, database abstractions, embedded databases, and ORM dependencies.
- PostgreSQL connection configuration and endpoint-validation paths.
- Neon-specific connection, TLS, branch, credential, and environment policies.
- Queue and workflow libraries, adapters, and execution entrypoints.
- Direct imports of provider SDKs or infrastructure implementations from framework core.
- Dependencies that are only used by tests, development tools, generators, or CI.
- Dependency injection, plugin, interface, or adapter mechanisms that could accidentally introduce unsupported infrastructure alternatives.

Record concrete paths, package names, imports, dependencies, commands, and CI workflow names. Do not base the plan on assumptions or a superficial grep alone.

### Special investigation: existing database test infrastructure

The repository has historically used PostgreSQL 16/18 test environments, while the latest roadmap specifies Neon PostgreSQL 18 and prohibits local/self-hosted PostgreSQL environments as the normal stack.

Investigate the actual current testing topology and determine how the approved Neon-only rule should coexist with:

- Unit tests.
- PostgreSQL integration and conformance tests.
- Race tests.
- CI and PR validation.
- Disposable database/branch provisioning.
- Existing PG16/PG18 evidence and test harnesses.

Do not silently delete existing conformance coverage or downgrade verification. Identify the migration path and any evidence that must be regenerated. Clearly distinguish a genuine policy exception from an implementation that violates the approved Neon-only rule.

## 3. Design the enforcement architecture

Develop a concrete implementation strategy covering the following enforcement layers.

### A. Normative architecture policy

Identify the canonical location and document structure for a versioned, normative Technology Boundary Policy.

The policy must clearly distinguish:

- Framework implementation language.
- Approved database engine and mandatory provider.
- Approved queue/workflow technologies.
- Per-operation Class A–D execution rules.
- Replaceable application-level integrations.
- Deployment infrastructure, which is governed by its own policies.
- Explicit Owner approval required to expand the approved infrastructure substrate.

Define precedence against existing roadmaps, ADRs, agent instructions, and older documents.

Avoid creating multiple competing policy documents or duplicating the same decision across unrelated files.

### B. Dependency governance

Design mechanical enforcement for direct and transitive dependencies.

The plan must address:

- Unapproved database drivers and database engines.
- Unapproved queue and workflow implementations.
- Unapproved infrastructure providers becoming framework dependencies.
- Provider-specific SDKs leaking into framework core.
- Production versus test-only versus development-only dependencies.
- Go module declarations, indirect dependencies, and dependency lock/provenance.
- Approved framework adapters and the boundaries through which they are accessed.

Do not propose brittle rules that ban legitimate provider SDKs from application-owned packages. The rule must enforce architectural boundaries, not prevent application-specific integrations.

Identify the best enforcement mechanism for this repository (for example, Go AST/import analysis, dependency graph inspection, package allowlists, generated policy, or a combination). Explain the failure modes each mechanism catches and what it cannot catch.

### C. Package and architecture boundaries

Define enforceable dependency direction and ownership boundaries.

The architecture should ensure:

- Framework core does not import application-specific provider implementations.
- Database access remains within approved PostgreSQL/Neon boundaries.
- River and DBOS integration is centralized behind the approved framework contracts.
- Business logic can depend on stable framework contracts without importing infrastructure internals.
- Provider integrations remain replaceable at application boundaries.
- No alternative substrate can be introduced through an indirect adapter or plugin escape hatch.
- No new kernel primitive or kernel-surface expansion is needed for this policy.

Respect the existing T0/T1/T2/KILL doctrine. Prefer Studio-side policy, package lint, blessed userland libraries, templates, and admission enforcement. Do not turn technology governance into a kernel feature.

### D. Class A–D conformance and admission

Determine how the current `studio app check` / admission system should enforce the execution matrix.

Plan the required checks for:

- Operation-level execution-class declarations.
- Correct database substrate.
- Correct queue/workflow usage.
- Class C River default and justified DBOS exceptions.
- Class D PostgreSQL-native default and justified DBOS exceptions.
- ADR presence, approval state, qualification gates, and evidence links.
- Prohibition on ambiguous or conflicting execution substrates.
- Idempotency, retry, recovery, and progress requirements appropriate to each class.
- Consistency between declarations and actual implementation.

Admission must fail closed for missing or contradictory mandatory metadata. It must not automatically approve DBOS or other exceptions.

Make clear which decisions are machine-verifiable and which require explicit human judgment.

### E. Neon and connection-policy enforcement

Inspect existing Neon endpoint and TLS controls. Plan how the technology boundary will be consistent across:

- Local development.
- Coding-agent/Sprite environments.
- CI and PR validation.
- Staging and production.
- Authorized generated application environments.

Preserve the existing requirement for `sslmode=verify-full` and the approved TLS verification path. Plan fail-closed behavior for unsupported endpoints and configurations.

Do not add a fallback to local PostgreSQL, Docker PostgreSQL, Testcontainers PostgreSQL, or another managed database provider.

Identify credential and Neon branch provisioning prerequisites without inventing owner credentials or assuming live access that has not been verified.

### F. CI, Taskfile, and developer experience

Plan how all enforcement will run through the existing Taskfile-first developer workflow.

The plan must cover:

- A local deterministic policy-validation command.
- CI enforcement on relevant pull requests.
- Dependency drift detection.
- Package-boundary validation.
- Admission/conformance tests.
- Clear diagnostic messages identifying the violated invariant and approved path.
- Reproducible checks that do not require undocumented manual shell steps.

Avoid adding redundant scripts or another policy engine if the repository already has an appropriate mechanism.

## 4. Required deliverable structure

Produce one complete implementation plan containing:

1. **Executive summary** — architectural intent, current enforcement gap, and proposed end state.
2. **Repository baseline** — verified branch/HEAD/worktree and relevant paths.
3. **Current-state inventory** — existing enforcement, missing enforcement, and duplicated/conflicting rules.
4. **Normative policy design** — exact invariant, precedence, and Class A–D matrix.
5. **Enforcement architecture** — dependency, import, package-boundary, Neon, admission, and CI controls.
6. **Implementation work units** — sequenced, independently verifiable units.
7. **File-level change inventory** — exact existing files to modify and new files to create, with reasons and intended content.
8. **Test and verification strategy** — positive tests, negative tests, regression tests, CI tests, and environment-dependent checks.
9. **Migration and compatibility plan** — how existing dependencies, documents, templates, applications, and test infrastructure transition without breaking approved behavior.
10. **Documentation conflict register** — stale or contradictory policy statements and their planned disposition.
11. **Risk and failure-mode analysis** — bypasses, false positives, false negatives, transitive-dependency loopholes, test-only leakage, and governance gaps.
12. **Acceptance criteria** — objective, measurable completion conditions.
13. **Execution sequence and dependencies** — smallest coherent implementation order, with no unnecessary phases or duplicate work.
14. **Owner decisions or structural blockers** — only decisions that genuinely cannot be derived from the approved direction.

Every work unit must specify:

- Objective and scope.
- Exact affected paths.
- Dependencies and prerequisites.
- Implementation approach.
- Deterministic verification commands.
- Required positive and negative tests.
- Acceptance criteria.
- Risks and rollback/recovery considerations.

## 5. Required adversarial analysis

Before finalizing the plan, challenge it against these failure scenarios:

1. A developer adds an unsupported database driver through a transitive dependency.
2. A Miniapp imports a new workflow engine while declaring Class B.
3. A provider SDK leaks into a framework core package.
4. A developer uses a different managed PostgreSQL provider while claiming Neon compliance.
5. A weaker TLS mode or unrecognized connection endpoint bypasses the intended database policy.
6. A Class C operation adopts DBOS without workload evidence or human approval.
7. A Class D operation silently uses an ad-hoc custom workflow implementation.
8. A generated application bypasses `studio app check`.
9. A plugin or adapter mechanism becomes an escape hatch for unsupported infrastructure.
10. A test-only dependency accidentally reaches production binaries.
11. Old architecture documents cause a coding agent to implement the obsolete Class D=DBOS-default policy.
12. CI skips enforcement because Neon credentials are unavailable, without clearly reporting what was and was not verified.

For each scenario, state whether the proposed controls block it, detect it, or leave residual risk. Add work only where necessary.

## 6. Scope and governance constraints

- Planning only. Do not edit source code, configuration, CI, Taskfiles, architecture documents, or existing plans.
- The only permitted repository change is the new implementation-plan artifact.
- Do not modify existing files to make the plan easier to write.
- Do not execute migrations, deploy, provision infrastructure, change Neon branches, or alter credentials.
- Do not introduce new kernel primitives, new database adapters, new workflow engines, or new abstraction layers merely for convenience.
- Do not propose a generic plugin architecture as a workaround for the technology boundary.
- Preserve all uncommitted changes and owner work.
- Do not reopen already approved architecture decisions.
- Do not turn this into an open-ended architecture review. Resolve details from repository evidence and the approved invariant. Escalate only genuine structural conflicts or authority decisions.
- Do not create a cascade of separate plans, trackers, or review documents. This task has one implementation-plan deliverable.

## 7. Plan versioning

Follow the repository's plan-versioning convention.

Use a descriptive versioned filename, preferably:

`plans/technology-boundary-invariant-implementation-plan-v1.md`

Before creating it, inspect whether a plan with this subject already exists. If one does, preserve it and create the next version with an explicit `Supersedes` reference and a concise change history.

Include plan metadata: status, version, date, repository baseline, author/agent, scope, authorization boundary, and supersession information where applicable.

The document must be implementation-ready, not a generic roadmap or a list of recommendations.

## 8. Completion report

After writing the plan, report:

- Exact path of the created artifact.
- Repository branch and HEAD observed.
- Confirmation that no implementation or unrelated file changes were made.
- The most important enforcement decisions.
- Any genuine structural blocker or Owner decision that remains.

End with exactly one of:

**READY FOR OWNER APPROVAL**

or

**STRUCTURAL DECISION REQUIRED**

Do not begin implementation. Wait for explicit Owner authorization.