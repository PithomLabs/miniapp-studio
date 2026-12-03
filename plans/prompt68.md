## prompt

I would like to make these clear:

- OpenCode on Sprites is on roadmap but deferred, the priority is to use any local coding agent that talks 2-way to Miniapp Studio via MCP (refer to plans/roadmap_mcp.md)

- let us make secrets management on generated miniapps first class and as seamless as it is with Miniapp Studio, follow the same pattern where Studio needs to generate the necessary scripts and Taskfile such that end users just need to input their secrets and credentials via script in the terminal

- let us make miniapp state management first class by introspecting the Postgres database about its metadata, workflow status and other metadata. The goal is that coding agents should be able to query Studio MCP server about the state regarding the lifecycle of a task (e.g. did the cron task succeed, what is the status of the approval and the like) and to aid in troubleshooting task management

- let us make agent skills as first class, that is, we need to stick to UNIX philosophy of one task per agent (not monolithic) so tasks can be composed into a workflow if needed

- Studio-generated code (miniapps) are considered trusted in Fly Sprites (now renamed as Fly sandbox)

- let us make app categorization (Class A - D) part of the miniapp generation process and build the necessary guardrails for robust durable miniapps

- do not overthink, deliver the simplest minimal solution that achieves the same goal with less effort and time

- let us do all of these local-first, reality-first, dev-first (that is our motto)

- we do not need to do 100% porting of Mom n Pop, the goal is to illustrate all the Class A - D use cases

- finish the Stage 4 — Class D remains outstanding This is the major remaining Kernel/runtime gap.


## answer


I recommend making this a single coordinated implementation plan with several small, independently deliverable work units—not a new platform redesign.

The central objective should be **Local Miniapp Studio: Connect → Generate → Classify → Build → Execute → Inspect → Recover**.

I have incorporated the MCP roadmap, the existing Studio secrets architecture, the frozen Kernel v0 contract, and the outstanding Class D runtime.

# Prompt68 — Local-First Miniapp Generation, MCP, Secrets, State Introspection, Agent Skills and Class D

## Role

Act as the Principal Platform Architect and Senior Go Engineer for `PithomLabs/miniapp-studio`.

Your assignment is to study the actual repository, reconcile the existing implementation with the Project Owner's clarified direction, and produce one practical, dependency-ordered implementation plan.

**Planning only. Do not implement code.**

The objective is to make Miniapp Studio capable of generating useful, durable, independently executable Go Miniapps using locally available coding agents, while using the Mom-n-Pop repository as a limited reference workload to demonstrate all four execution classes.

The plan must favor the simplest solution that achieves the required outcome with the least implementation effort and time.

Our development principles are:

**Local-first. Reality-first. Dev-first. Durable-first.**

## 1. Authoritative inputs and repository investigation

Inspect the actual current `main` branch and relevant implementation before proposing work.

Read these documents first:

1. `plans/roadmap8.3.md` — frozen product architecture, three planes, two loops, authority model, Kernel v0, security boundaries and Phase 0–6.
2. `plans/roadmap_mcp.md` — Miniapp Studio MCP interface direction.
3. `plans/mom_n_pop_primitives_plan_v2.md` — Mom-n-Pop workload, Kernel mapping, Class A–D requirements and WU-RTD.
4. `plans/roadmap8.3_status.md` — historical implementation status; verify every claim against the current repository because this report predates recent implementation.
5. `plans/adv_review_prompt67_clearance.md` — final independent remediation clearance.

Inspect the actual implementation in:

- `kernel/`, including `kernel/go.mod`, `kernel/README.md`, `kernel/kerneltest/`, `kernel/pgstore/`, `kernel/minirun/` and `kernel/dryrun/`.
- `admit/`, `spec/`, `geninput/`, `genbuild/`, `generate/` and `runner/`.
- `server/`, `orch/`, `intake/`, `agentlaunch/`, `agentenv/`, `gateway/`, `secrets/`, `secretspan/` and existing MCP-related code, if present.
- Root `Taskfile.yml` and relevant included Taskfiles, particularly `Taskfile.dev.yml`, `Taskfile.cred.yml` and `Taskfile.kernel.yml`.
- Existing secret setup scripts, credential registry, validation, secure-file handling, Fly secret synchronization and redaction.
- Existing database metadata, task lifecycle, approval, workflow, job and audit models.
- Existing local development and agent execution paths.

Use the canonical local Mom-n-Pop reference checkout:

`/home/chaschel/Documents/go/Mom-n-Pop-Skills-main`

Treat that checkout as the reference source. Do not implement the Mom-n-Pop business application during this assignment. If the local checkout cannot be accessed, explicitly report that limitation instead of silently replacing it with an upstream version.

Identify what already exists, what has already been verified, what is missing, and what can be reused. Do not propose rebuilding completed functionality.

## 2. Product direction and non-negotiable decisions

### 2.1 Local coding agents and MCP are the immediate priority

OpenCode running inside Fly Sprites/Fly Sandbox is deferred.

The immediate priority is to support locally installed coding agents that can communicate bidirectionally with Miniapp Studio through its MCP server.

Miniapp Studio must not become dependent on a particular coding-agent vendor or harness.

The intended relationship is:

- Miniapp Studio owns durable task state, project identity, scope, authorization, plans, approvals, lifecycle and evidence.
- A locally available coding agent performs one bounded generation or implementation task at a time.
- The coding agent connects to Studio's MCP interface to obtain authorized context, query task state, request clarification, report progress and submit results.
- Studio validates agent outputs and controls task transitions.
- A different compatible coding agent can replace the first without redesigning Studio.

Follow `plans/roadmap_mcp.md`.

Important MCP rules:

- MCP is an interoperability interface, not the source of authority.
- Every MCP operation delegates to canonical Studio application services.
- Neon remains Studio's authoritative control-plane database.
- No direct Neon access from MCP handlers.
- No arbitrary SQL, shell, filesystem or Fly CLI execution tools.
- Separate read and scoped write permissions.
- Mutations must be audited, bounded and idempotency-protected.
- MCP does not authorize plan approval, GitHub merge or production deployment.
- Do not expose an MCP tool that lets an agent approve its own work.
- MCP must not become another workflow engine or independent state database.

Plan the smallest practical local-agent integration first. Evaluate standard local MCP transports and choose the simplest approach that works with multiple coding-agent clients.

Distinguish between:

1. Agent-initiated MCP requests to Studio.
2. Studio's task dispatch and lifecycle control of the agent.

Do not assume an MCP server can spontaneously control a client-side agent. Define an actual, testable interaction model for both directions, reusing the existing harness/gateway contracts where appropriate.

Remote MCP access and OAuth can follow when remote access is required. Do not make remote authentication infrastructure a prerequisite for local development.

### 2.2 First-class secrets management for generated Miniapps

Generated Miniapps must have a secrets-management experience as seamless as Miniapp Studio's existing experience.

Study the existing Studio implementation, particularly:

- `secrets/`
- `secretspan/`
- `agentenv/`
- `Taskfile.dev.yml`
- `Taskfile.cred.yml`
- Existing `scripts/cred/` and secret-management scripts.

Reuse its proven patterns rather than inventing another secrets platform.

Every generated Miniapp should receive an appropriate, application-specific secrets contract and automated setup workflow.

The end-user experience should be:

1. Run one documented Taskfile command.
2. A generated terminal script interactively asks for required provider credentials and secrets.
3. The script validates the inputs and stores them securely.
4. The user can inspect readiness without revealing the secret values.
5. The application can run locally using the configured secrets.
6. A separate, explicit task can synchronize the appropriate secrets into Fly Sandbox when required.

Required design properties:

- No secret values in source code, generated manifests, Git, logs, MCP messages, plans, PR descriptions or agent-visible environments.
- Never pass secrets as command-line flags or expose them through shell history.
- Interactive input must not echo secret values.
- Secure local file permissions, preferably `0600` or stricter.
- Validate file ownership, file type, symlink behavior and permissions using the existing secure-file principles.
- Support separate development, sandbox and production secret scopes.
- Distinguish configuration from secret material.
- Maintain a generated secret-name registry containing metadata only.
- Support validation, readiness diagnostics, provenance, rotation and redaction.
- Use secret references in runtime contracts; never embed values.
- Only the Miniapp process receives the secrets it actually needs.
- The coding agent must not receive unrestricted application credentials.

Generate the necessary scripts and Taskfile targets automatically with each Miniapp. End users should not need to handcraft `.env` files or manually construct long command sequences.

The plan should specify the smallest viable implementation, reusing Studio's existing code where appropriate. Do not introduce OpenBao, Vault or another secret-management service solely to support the first local Miniapps.

### 2.3 First-class Miniapp state management and PostgreSQL introspection

Generated Miniapps must be observable and diagnosable through a standardized operational metadata contract.

The goal is that a coding agent can query Miniapp Studio's MCP server and ask questions such as:

- Did the scheduled/cron task run?
- When did it last run?
- Did it succeed or fail?
- What was the last safe error summary?
- What is the current status of a Class D workflow?
- Is an approval pending, approved, rejected or expired?
- Which checkpoint is waiting?
- What effects remain UNKNOWN?
- What happened during the last execution attempt?
- Which database migrations and schema versions are installed?

Study the current Studio Neon models and Miniapp-owned PostgreSQL structures before defining anything new.

Preserve the fundamental ownership boundary:

**Studio state and Miniapp state are separate databases and separate authority domains.**

Studio Neon remains authoritative for:

- Studio tasks and their lifecycle.
- Agent sessions and task assignments.
- Plans, revisions and human approvals.
- Generation history and evidence.
- Dispatch, leases and orchestration state.

Each Miniapp's PostgreSQL remains authoritative for:

- Its business data.
- Its application-specific cron/job execution records.
- Its workflow checkpoints and approval records.
- Its effect journal, idempotency and receipts.
- Its application-specific runtime status.

Design a minimal, standardized Miniapp operational metadata contract that lets Studio inspect these records safely.

Evaluate using PostgreSQL catalog metadata (`information_schema` and `pg_catalog`) together with a small generated set of operational views or tables.

Avoid arbitrary schema crawling or arbitrary SQL tools exposed to agents.

Prefer a bounded read-only introspection interface with:

- Explicit Miniapp identity and environment.
- A registered, owner-controlled database connection.
- A dedicated read-only credential.
- Allowlisted metadata schemas/views.
- Bounded results, pagination and query deadlines.
- Secret and business-data redaction.
- Audit evidence for inspection requests.

The plan must decide how to expose the minimum useful MCP tools/resources for task status, cron executions, approval status, workflow checkpoints, effect outcomes and database metadata.

Do not duplicate K5–K8 or create another operational database merely to display status.

Do not confuse a Studio plan approval with a Miniapp business approval. They are distinct concepts and must have distinct identifiers and status semantics.

Also preserve Roadmap8.3's handoff boundary: Studio must not silently become the permanent operator of customer business workflows after handoff. Define clearly which introspection is for local development/troubleshooting and what, if anything, is explicitly supported after handoff. Any proposed ongoing Studio monitoring or control of handed-off business processes must be identified as a product-boundary change, not silently added.

### 2.4 Agent skills must be first-class and composable

Follow the UNIX philosophy:

**One task per agent. Small skills. Explicit inputs and outputs. Compose when needed.**

The plan must define a minimal agent-skill model.

A skill should have:

- One clear responsibility.
- A version and provenance.
- Defined inputs and outputs.
- Required context and dependencies.
- Allowed tools and permissions.
- Expected execution behavior.
- Acceptance and verification criteria.
- Applicable risk, trust and placement constraints.

Skills should be discoverable and reusable. A workflow should compose multiple skills as a bounded dependency graph/DAG.

Examples could include:

- Inspect repository.
- Analyze a business workflow.
- Design a PostgreSQL schema.
- Generate a Go package.
- Implement one API capability.
- Add a provider adapter.
- Write regression tests.
- Run a Class A–D admission assessment.
- Diagnose a failed task using operational metadata.

Do not make one monolithic agent responsible for understanding, designing, generating, testing, approving and operating an entire Miniapp.

Do not create a generic plugin marketplace or a new agent orchestration platform. Reuse Studio's existing task, phase and harness abstractions where possible.

Keep agent skills separate from Miniapp business workflows and separate from the Kernel v0 primitives.

### 2.5 Studio-generated Miniapp code and Fly Sandbox

Studio-generated Go Miniapps are considered trusted generated artifacts and are eligible for execution in Fly Sandbox as part of the development and validation process.

The plan should specify the minimal trust and execution model:

- Bind execution to the exact Studio-generated source snapshot and approved plan.
- Require successful Go admission and applicable tests before execution.
- Use an isolated, disposable sandbox with explicit resource and network constraints.
- Inject only the secrets required by that Miniapp and execution environment.
- Do not expose Studio credentials, Neon credentials, Box credentials or unrelated application secrets to the generated process.
- Record the source digest, build identity, sandbox identity and execution evidence.
- Distinguish local execution, Fly Sandbox execution and production deployment.

"Trusted generated code" does not mean unrestricted host access or bypassing admission, authorization, isolation or approval boundaries.

Do not make OpenCode-on-Sprites a dependency. Fly Sandbox execution is a separate concern from where the coding agent itself runs.

### 2.6 Class A–D classification is part of Miniapp generation

Classify individual operations, not the entire Miniapp.

The four execution classes are:

| Class | Meaning                       | Example                                           |
| ----- | ----------------------------- | ------------------------------------------------- |
| A     | Synchronous operation         | CRM lookup or deterministic estimate calculation  |
| B     | One-shot background execution | Voicemail polling or payment-status tick          |
| C     | Bounded batch execution       | CSV import or bounded contact processing          |
| D     | Durable multi-step workflow   | Owner approval wait and lead-to-payment lifecycle |

Classification must be part of the generation lifecycle:

1. Extract candidate operations from the requirements and reference skills.
2. Have the coding agent propose the appropriate execution class for each operation.
3. Validate the classification against the actual implementation behavior.
4. Generate the required runtime and persistence structure.
5. Run class-specific admission, tests and crash/recovery checks.
6. Present classification and evidence for human review.
7. Refuse admission when class and behavior do not match.

Risk, trust and placement remain independent axes. Do not infer approval requirements from execution class alone.

Reuse the existing per-operation `CapabilityOp.ExecutionClass` contract and `admit/` implementation. Identify the smallest missing guardrails rather than redesigning the classifier.

### 2.7 Mom-n-Pop is a representative benchmark, not a full port

Do NOT port all 16 skills, scripts or business capabilities.

The objective is to illustrate all four execution classes with a small, coherent, useful Go Miniapp.

Retain the earlier agreed boundary:

- One independently executable Miniapp.
- One Miniapp-owned PostgreSQL database.
- Internally modular business capabilities.
- No 16 deployables.
- No inter-Miniapp communication framework.

Select the smallest representative slices that demonstrate:

- Class A: synchronous CRM/lead lookup or estimate calculation.
- Class B: one-shot voicemail/intake polling or payment-status check.
- Class C: bounded CSV import or resumable contact batch.
- Class D: owner approval wait and a small lead-to-payment lifecycle with durable recovery.

Use local fixtures and deterministic fake/sandbox provider adapters initially. Do not require live Stripe, QuickBooks, Outlook, Mailchimp or other provider credentials for the first local proof.

Preserve the source's central business rule:

**Agent drafts → owner approves → execute.**

The Miniapp owns business policy, domain logic, provider adapters and business data. Studio owns software generation and delivery lifecycle.

## 3. Finish Stage 4 — Class D runtime is the primary outstanding runtime objective

The Mom-n-Pop primitives plan identifies WU-RTD as the outstanding major runtime gap.

Plan its completion as a first-class work unit.

Reuse the implemented Kernel v0 K1–K8 contracts, particularly K3, K5, K6, K7 and K8. Persistent effect state belongs in Miniapp-owned PostgreSQL through the one canonical `kernel/pgstore` adapter.

Class D should provide the minimum necessary machinery for:

- Durable waits and deadlines.
- Human approval checkpoints.
- Persisted workflow progress.
- Safe resumption after process restart.
- Cancellation and revocation handling.
- Leases and fencing against stale workers.
- Idempotent effect execution.
- UNKNOWN outcome quarantine and reconciliation.
- Audit and immutable receipts.
- Safe retry behavior.
- Bounded resource usage.

Do not add a ninth Kernel primitive.

Do not duplicate the existing Class B/C runners or the Studio control-plane orchestrator.

Do not introduce DBOS or another workflow engine without measured evidence that the existing PostgreSQL-native approach is inadequate and a separately approved ADR.

The plan must define a minimal Class D acceptance scenario using the Mom-n-Pop reference:

1. A lead receives an estimate.
2. A proposal is persisted.
3. The workflow waits durably for owner approval.
4. The process is stopped or restarted while waiting.
5. The approval arrives later.
6. The same workflow resumes from its checkpoint.
7. A simulated payment effect is executed with idempotency.
8. An ambiguous result becomes UNKNOWN and is reconciled safely.
9. The final state and receipts can be inspected through the operational metadata interface.

Required recovery tests should cover process termination at important checkpoints, repeated restarts, duplicate approval delivery, cancellation races, stale worker fencing, authorization revocation, UNKNOWN outcomes and no duplicate consequential effects.

**WU-RTD is the primary remaining Kernel/runtime gap.** Planning it is authorized by this assignment; implementation is not authorized by this prompt.

## 4. Implementation plan structure

Produce one consolidated implementation plan:

`plans/prompt68_plan.md`

Use the following structure.

### 1. Executive recommendation

Describe the smallest viable architecture and the intended end-user experience.

Clearly distinguish:

- Existing capabilities.
- Required new work.
- Deferred work.
- Decisions that need Owner approval.

### 2. Verified current-state inventory

For every relevant subsystem, record:

- Existing implementation.
- Important files and symbols.
- Tests and evidence.
- Actual gaps.
- Reusable code.

Do not rely on stale roadmap status documents.

### 3. Target interaction architecture

Explain how the local coding agent, Studio MCP server, canonical Studio APIs, Studio Neon, generated Miniapp, Miniapp PostgreSQL, secrets scripts and Fly Sandbox interact.

Include a simple sequence diagram.

Make the state and credential boundaries explicit.

### 4. MCP implementation

Specify:

- Minimal tools, resources and schemas.
- Local transport and authentication choice.
- Read-only versus scoped write operations.
- Task submission, context retrieval, progress reporting and result submission.
- Task lifecycle and operational-state inspection.
- Error behavior and idempotency.
- How multiple local coding agents can integrate without vendor-specific Studio code.

Do not expose approval, merge or production deployment as agent-authorized operations.

### 5. Generated Miniapp secrets experience

Specify:

- Generated secret registry/manifest.
- Interactive terminal setup script.
- Secure local storage.
- Validation and readiness checks.
- Rotation and environment separation.
- Taskfile targets.
- Optional Fly Sandbox secret injection.
- Redaction and agent-secret isolation.

Show the exact intended commands an end user would run. Prefer one guided entry point.

### 6. Miniapp operational metadata and MCP introspection

Specify the minimal database metadata/operational-state contract.

Show how cron executions, workflow progress, approvals, checkpoints and effect outcomes are represented and queried.

Specify the minimal MCP inspection interface and its authorization boundaries.

Show example natural-language queries and the structured information returned.

### 7. Agent skill model

Define the minimal skill artifact format, lifecycle, provenance, versioning and composition model.

Show one example of a multi-skill workflow executed as bounded agent tasks rather than one monolithic agent session.

### 8. Class A–D generation and guardrails

Map all four classes to representative Mom-n-Pop operations.

For each class, specify:

- Required runtime behavior.
- Generated code artifacts.
- Persistence requirements.
- Admission rules.
- Tests and evidence.
- What the agent is forbidden to do.
- What human review is required.

### 9. WU-RTD implementation plan

Define the minimum Class D runtime implementation, dependencies, files, database changes, acceptance tests, failure recovery tests and evidence.

Show the lead → estimate → approval wait → payment simulation → reconciliation example.

### 10. Minimal Mom-n-Pop reference implementation scope

Choose only the representative operations necessary to demonstrate all four classes.

Explicitly list what will NOT be ported.

Show how the example proves reusable platform capabilities rather than becoming a business-specific Studio feature.

### 11. Dependency-ordered work units

Break the plan into small, independently reviewable units.

For each work unit specify:

- Purpose and expected outcome.
- Existing code to reuse.
- Exact files/packages likely to change.
- Dependencies.
- Implementation steps.
- Acceptance criteria.
- T1/T2/T3 tests.
- Taskfile entry points.
- Failure and rollback strategy.
- Deferred items.

Prefer a short sequence of coherent work units rather than many artificial tickets.

### 12. Milestones and acceptance

Define measurable milestones for:

- Local coding-agent MCP connectivity.
- Bidirectional task interaction.
- Generated secrets setup.
- Operational metadata introspection.
- First-class agent skills and task composition.
- Class A–D generation and admission.
- Class D crash/recovery behavior.
- The minimal Mom-n-Pop demonstration.
- Optional Fly Sandbox execution.

A milestone is complete only when the working software and reproducible evidence exist. A plan, scaffold or passing mock alone is not proof of live integration.

### 13. Security and architectural boundary review

Explicitly verify:

- No secret values exposed to agents.
- No direct MCP-to-Neon or arbitrary-SQL access.
- Separate Studio and Miniapp database authority.
- No self-approval or unauthorized mutations.
- No hidden post-handoff Studio workflow ownership.
- No Kernel duplication or private imports.
- No ninth primitive.
- No second PostgreSQL adapter.
- No unbounded agent task.
- No unsafe sandbox credential inheritance.

Identify any required narrow ADR or Owner-ratified roadmap amendment. Do not silently change frozen architecture.

### 14. Risks and unresolved decisions

List only decisions that genuinely prevent a correct plan. Make reasonable engineering defaults for everything else.

Avoid a long questionnaire and avoid speculative future-proofing.

## 5. Planning principles and implementation boundaries

- Local-first: no dependency on OpenCode inside Fly Sandbox for the first proof.
- Reality-first: use a real local coding agent, actual generated Go code, real PostgreSQL and reproducible tests.
- Dev-first: every workflow must have Taskfile-first commands.
- Durable-first: approvals, jobs, effects and Class D progress must survive restart.
- Minimalism: reuse existing abstractions and code; avoid unnecessary frameworks and services.
- Vendor neutrality: no hard dependency on one coding-agent product.
- No UI project: Studio remains headless/API-first with MCP as an agent-facing interface.
- No full Mom-n-Pop port.
- No live business operations or real payment/customer communications in the initial demonstration.
- No new Kernel primitive or persistence adapter.
- Preserve the frozen eight-primitive Kernel contract.
- Preserve all existing work and uncommitted changes.
- Do not overwrite the frozen roadmap or existing plans.
- Do not use destructive Git commands.
- No source-code modifications, migrations, commits, pushes, deployments, credential provisioning or live operations during planning.
- No WU-RTD implementation in this assignment.
- No OpenCode-on-Fly-Sandbox implementation in this assignment.

The published `miniapp-kernel` module distribution decision may be recorded as a separate packaging/release concern. Do not let repository extraction or publication delay local Miniapp generation or Class D planning.

The N3 `HasGoFiles` error-propagation item from the final clearance review must remain recorded as a prerequisite before enabling the Go plane. Verify the record's actual existence; do not silently claim it exists or implement it here.

## 6. Decision standard

The goal is not to build a perfect platform for every imaginable agent, secret provider, database or workflow.

The goal is to build the smallest practical solution that demonstrates:

**A local coding agent can communicate with Miniapp Studio through MCP, generate a Go Miniapp from a bounded real requirement, classify its operations correctly, configure secrets securely, run and inspect its state, and safely execute all four classes—including durable Class D workflows.**

The generated Miniapp must be independently executable and must not rely on Studio being online for its business operations after handoff.

The implementation plan must make clear what can be proven locally now and what requires later Fly Sandbox, Box, Slack, GitHub or production authorization.

Do not ask the Owner routine questions. Make grounded recommendations, state assumptions, and identify only genuine blockers.

**Deliverable:** `plans/prompt68_plan.md`.

**Stop after writing and self-checking the implementation plan. No implementation.**

**My architectural recommendation:** make MCP the immediate agent interface, generated secrets and operational introspection part of every Miniapp's standard scaffold, and Class D the main remaining runtime milestone. Use one small Mom-n-Pop example to prove A, B, C and D together. That gives us a concrete product demonstration without needing to port the entire business or finish remote Sprite orchestration first.


## Addendum — Prove Complete Class B and Class C Support

This addendum is mandatory. Incorporate it into `plans/prompt68_plan.md` and its work-unit plan.

### Objective

Before treating Class D / WU-RTD as the remaining runtime priority, independently verify that **Class B (one-shot background operations) and Class C (bounded batch operations) are complete, usable, recoverable, and properly integrated across the entire Miniapp generation lifecycle**.

Do not assume that the existence of `kernel/minirun/`, earlier Stage 3 completion reports, or passing tests proves complete support. Inspect the actual implementation, contracts, migrations, generated-code path, and test coverage.

The goal is not to rebuild working functionality. Identify what is genuinely complete, what is incomplete, and the smallest remediation necessary.

### 1. Audit the entire support path

Trace both classes end to end across:

- MiniappSpec: declaring and validating an operation's execution class and required configuration.
- Generation: producing the correct Go code, registration, manifests, and runtime integration.
- Admission: enforcing class-specific constraints, determinism, imports, transport rules, and effect requirements.
- Runtime: invoking, claiming, executing, completing, recovering, and reporting work.
- Kernel: correct use of K1–K8 and the canonical `kernel/pgstore` adapter.
- Persistence: migrations, tenant isolation, concurrency safety, and PostgreSQL compatibility.
- Operations: local developer and operator workflows, Taskfile integration, diagnostics, and status inspection.
- Observability: sufficient run-level and item-level evidence for troubleshooting through the Studio's approved operational interfaces.
- Testing: unit, PostgreSQL integration, race, crash/restart, concurrency, recovery, security, and failure-path coverage.

For every layer, explicitly classify the current state as **complete, partial, missing, or not applicable**, and cite the relevant implementation files and tests.

### 2. Class B — one-shot background operations

Verify that Class B supports a bounded, independently invocable background operation, such as polling voicemail or checking payment status.

The plan must establish and verify:

- A clear invocation and execution contract, including inputs, tenant/workload identity, limits, and completion behavior.
- Safe claiming and fencing so overlapping invocations or stale workers cannot incorrectly complete work.
- Bounded execution by item count, deadline, or another explicit resource limit.
- Correct handling of success, no-op, transient failure, permanent failure, timeout, cancellation, and retry exhaustion.
- Bounded retries using K7, including backoff, jitter, deadlines, and applicable `Retry-After` behavior.
- Safe crash recovery and re-invocation without duplicating business effects.
- K3 authorization checks at the required execution/effect boundaries.
- K5/K6/K8 integration for effectful operations, including idempotency and durable attempt evidence. Pure operations must not acquire unnecessary effect-journal requirements.
- Tenant isolation and collision-resistant operation/run identifiers.
- Useful run status, failure details, and audit evidence.

Do not turn Class B into a new general-purpose scheduler. Scheduling and triggering may remain external; the Miniapp runtime must provide a reliable bounded execution contract when invoked.

### 3. Class C — bounded batch operations

Verify that Class C supports finite, bounded batches such as CSV imports, contact batches, or campaign batches.

The plan must establish and verify:

- A durable batch identity and a well-defined input boundary, including stable input identity or an equivalent reproducible source reference.
- Deterministic item identity and processing semantics.
- Bounded batch size, chunk size, concurrency, and execution time/resource limits.
- Durable progress and cursor/checkpoint behavior that survives process termination.
- Safe resume after interruption without silently skipping or duplicating items.
- Correct handling of partial success: successful items remain complete, while failed or unprocessed items can be retried safely.
- Per-item idempotency for effectful work, using K5/K6/K8 as appropriate.
- Correct coordination between effects, receipts, and cursor advancement; a checkpoint must not advance past work that has not reached the required durable outcome.
- Bounded retries and isolation of item-level failures so one bad item does not corrupt the entire batch.
- Cancellation, authorization revocation, concurrency conflicts, and stale-worker fencing.
- Tenant isolation and collision-resistant batch/item identifiers.
- Useful batch-level and item-level status, progress, failure details, and audit evidence.

A batch must have explicit completion and partial-completion semantics. Do not treat a batch as a single opaque background job if doing so hides item-level recovery or failure.

### 4. Security and architectural invariants

All Class B/C support must preserve the frozen architecture:

- No ninth Kernel primitive without the required formal ADR and Owner ratification.
- No alternate persistence adapter; use the canonical PostgreSQL adapter.
- Miniapp-owned business/effect state stays in the Miniapp's own PostgreSQL database.
- Effectful B/C execution must use the established K5/K6/K8 path; no bypass through generated helpers or direct provider calls.
- Pure work must not be forced through effect-journal machinery without a demonstrated need.
- Preserve admission, determinism, tenant isolation, authorization, audit, and fencing guarantees.
- No arbitrary SQL, shell, filesystem access, or privileged database access exposed through MCP.
- Do not introduce a generic scheduler, workflow engine, batch platform, or another orchestration system to fill gaps that can be handled by the existing architecture.

### 5. Required adversarial tests and acceptance evidence

Audit existing tests and plan only the missing tests. At minimum, demonstrate the following scenarios for the applicable class:

**Class B**
- Duplicate and overlapping invocations.
- Worker crash during execution followed by recovery.
- Lease expiry and stale-worker completion attempt.
- Retryable and non-retryable failures, including retry exhaustion.
- Timeout and cancellation.
- Authorization revocation before an effect is performed.
- Re-invocation without duplicate business effects.
- Cross-tenant isolation.

**Class C**
- Batch interruption and restart/resume.
- Duplicate batch submission.
- Crash during a chunk and recovery from the durable checkpoint.
- Partial item failure and selective retry.
- Duplicate item identifiers and idempotency-key collisions.
- Concurrent workers and stale-worker fencing.
- Cancellation and authorization revocation.
- No cursor advancement past unconfirmed effectful work.
- Cross-tenant isolation.

For both classes, verify the relevant PostgreSQL integration behavior, `-race` behavior, and supported PostgreSQL version matrix already required by the project. Tests must use disposable databases and fake/test providers; do not perform live business transactions.

Passing happy-path tests alone is insufficient. Each critical invariant must have a regression test that would fail if the invariant were broken.

### 6. Explicit coverage matrix and plan changes

Include a Class B/Class C coverage matrix in `plans/prompt68_plan.md`. It must map each requirement to:

1. Existing implementation file(s).
2. Existing test(s) and the failure mode they prove.
3. Current status: complete, partial, missing, or not applicable.
4. Any required work unit, its dependencies, and its acceptance criteria.

Distinguish genuine implementation gaps from documentation, integration, or test-coverage gaps. Do not create work units for functionality already proven complete.

Ensure the generated Mom-n-Pop reference Miniapp exercises at least one representative Class B operation and one representative Class C operation, alongside the planned Class A and Class D examples. These should be small, deterministic, and use fixtures/fake providers rather than real customer data or live transactions.

The resulting project must demonstrate that Class A–D are all represented in the generation contract and that B/C are not merely theoretical classifications.

### 7. Relationship to WU-RTD / Class D

Keep WU-RTD focused on Class D durable multi-step workflows. Do not silently move missing B/C functionality into WU-RTD or assume Class D will make B/C correct.

If the audit finds a B/C correctness or safety gap, identify the smallest prerequisite remediation and place it before or alongside WU-RTD in the plan, with explicit dependency ordering.

Do not implement anything in this task. Prompt68 remains **planning-only**. Preserve the existing authorization boundary: implementation of WU-RTD or any newly identified remediation requires separate Owner authorization.

### Final decision required

The plan must conclude with a clear verdict:

- **B/C COMPLETE:** existing implementation and tests prove the required contracts and invariants; or
- **B/C NEED REMEDIATION:** list only the specific missing work units and the evidence explaining why they are necessary.

Do not declare B/C complete based on prior status reports or the presence of runner code. The verdict must be supported by the source-level coverage matrix and adversarial test evidence.