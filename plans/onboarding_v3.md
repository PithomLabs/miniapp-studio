The third version should give Riverqueue a distinct place in the architecture:

- **Neon PostgreSQL** is the durable source of truth.
- **Riverqueue** dispatches and processes asynchronous background jobs, using the same PostgreSQL database.
- **Fly Machines** host Studio's application and River worker processes.
- **Fly Sprites** provide isolated environments where coding agents perform development work.
- **GitHub** remains the source of truth for code.

An important distinction: River's transactional enqueueing allows a Studio database change and its corresponding job to commit together. Its standard feature set includes retries, unique jobs, scheduling, and multiple queues. Advanced workflows, resumable jobs, and global concurrency limits are River Pro features, so the onboarding material should not imply those are automatically available in the open-source version.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://github.com\&sz=32)

GitHub+2



# Miniapp Studio: Multi-Tenant SaaS Orchestration and Miniapp Generation

## 1. What is Miniapp Studio?

Miniapp Studio is a multi-tenant software development and deployment orchestrator.

It enables organizations, teams, and developers to describe applications they want built, provide requirements and resources, approve implementation plans, and delegate bounded development work to AI coding agents.

Studio coordinates the development lifecycle:

**Human intent → Planning → Approval → Implementation → Code review → Deployment → Verification → Handoff**

Miniapp Studio is also a miniapp generator, but generation is not simply a prompt-to-application operation. It is a controlled software factory that produces independently deployable applications through an auditable development process.

The platform combines several infrastructure components:

- **Neon:** PostgreSQL database and authoritative operational state.
- **Riverqueue (River):** Transactional background-job processing and asynchronous work dispatch.
- **Fly.io:** Application hosting and isolated agent execution infrastructure.
- **Fly Sprites:** Development environments for AI coding agents.
- **Fly Machines:** Runtime environments for Studio, background workers, and generated applications.
- **GitHub:** Source-code management and human-controlled code review.
- **Box and Slack:** Human interaction, project materials, communication, and approvals.

The design separates the orchestration platform from the applications it produces.

## 2. The two planes of Miniapp Studio

### A. Studio Control Plane — The Orchestrator

This is the multi-tenant SaaS platform itself.

It manages organizations, tenants, users, memberships, projects, miniapp requests, tasks, agents, policies, approvals, integrations, deployment records, and audit history.

Its responsibilities include:

- Tenant and project administration.
- Application request intake and requirements management.
- Prompt-bundle creation and versioning.
- Agent execution and authorization.
- Background-job scheduling and dispatch.
- Approval and rejection workflows.
- GitHub repository and pull-request coordination.
- Deployment orchestration and verification.
- Resource usage, concurrency, quotas, and auditability.
- Secure credential management and integration access.

The control plane runs as a hosted application and uses Neon PostgreSQL as its authoritative durable data store.

Riverqueue handles asynchronous background work associated with the control plane. Its job records and worker activity support execution, but Studio's own domain records remain authoritative for task scope, approvals, policies, and overall workflow state.

Studio must retain enough durable state to understand and resume an interrupted workflow without relying on a running agent, an open browser session, Box, Slack, or a currently executing worker.

### B. Generated Application Plane — The Miniapps

These are the independently deployable applications that Studio produces.

Each miniapp has its own application lifecycle, source repository, configuration, release history, deployment, runtime, and business responsibilities.

Generated miniapps are deployed to Fly Machines.

Depending on the application's requirements, a generated miniapp may also have its own database, including a Neon PostgreSQL database or an appropriately isolated Neon environment.

A generated application may use its own background-job technology, including River, when that is appropriate to its requirements. It does not automatically inherit or share Studio's internal River queues, database credentials, or worker permissions.

Studio's responsibility ends after deployment verification and handoff. Customers operate their deployed applications and their business workflows.

**The distinction is fundamental:** Studio builds and delivers applications; it does not become the ongoing operator of every application it generates.

## 3. The infrastructure architecture

The platform has four central infrastructure responsibilities: durable data, asynchronous work processing, agent execution, and application hosting.

| Component                 | Technology                      | Responsibility                                               |
| ------------------------- | ------------------------------- | ------------------------------------------------------------ |
| Control-plane application | Go application on Fly.io        | SaaS orchestration and APIs                                  |
| Durable database          | Neon PostgreSQL                 | Authoritative platform state                                 |
| Background-job processing | Riverqueue                      | Asynchronous work dispatch, retries, scheduling, and workers |
| River persistence         | River tables in Neon PostgreSQL | Durable queue and job execution records                      |
| Database environments     | Neon branches                   | Development, testing, and preview database environments      |
| Database access           | Neon roles and credentials      | Least-privilege database access                              |
| Agent execution           | Fly Sprites                     | Isolated coding-agent execution                              |
| Worker compute            | Fly Machines                    | River workers and asynchronous platform processes            |
| Application deployment    | Fly Machines                    | Hosting Studio and generated miniapps                        |
| Source control            | GitHub                          | Repositories, branches, pull requests, and merges            |
| Human workspace           | Box                             | Requirements, files, and project materials                   |
| Human communication       | Slack                           | Questions, decisions, approvals, and notifications           |
| Agent runtime             | OpenCode initially              | Repository investigation and implementation                  |
| Agent capabilities        | Agent Skills                    | Reusable technical knowledge                                 |

### 3.1 Neon: The durable data foundation

Neon PostgreSQL is the authoritative data store for the Studio control plane.

It persists the information required to coordinate a multi-tenant software factory:

- Tenants, organizations, memberships, and users.
- Projects and miniapp definitions.
- Requests, tasks, frozen prompt bundles, and revisions.
- Persistent policies and authorization decisions.
- Agent runs, execution state, leases, and checkpoints.
- Approval, rejection, revision, and cancellation records.
- GitHub repository, branch, commit, and pull-request references.
- Deployment attempts, deployed commit SHAs, and verification results.
- Integration metadata, credential references, and audit events.
- Resource usage, quotas, and billing-related measurements.
- Workflow coordination, idempotency, and reconciliation records.

PostgreSQL is the durable source of truth.

Box and Slack are human-facing interfaces, GitHub is the source of truth for code, River is the background-job processing system, and Fly.io provides compute infrastructure.

The platform must not treat an external integration's transient state as a substitute for its own durable records.

### 3.2 Neon branches for environment isolation

Neon's branching capability supports separate database environments without requiring every development or testing workflow to operate against production data.

The intended model is:

- **Production:** The authoritative database environment for the live Studio control plane.
- **Development:** An isolated environment for engineering and integration work.
- **Testing:** A controlled environment for automated tests and validation.
- **Preview or temporary environments:** Isolated branches where appropriate for testing a proposed change or database migration.

Each environment must have the corresponding River schema and migration state before its River workers are started.

Worker processes must connect only to their intended environment. Development or testing workers must never consume jobs from the production database.

When a production-derived branch is used for testing, copied pending jobs must not accidentally trigger real production integrations. Test workers need isolated credentials, targets, and controlled queue state.

Branch creation, database credentials, migration execution, and cleanup should be controlled through repository-owned automation and Taskfile targets.

### 3.3 Neon security and tenant isolation

The platform must enforce tenant separation at the application and database levels.

The security model includes:

- Tenant-scoped queries and database access.
- PostgreSQL Row-Level Security where applicable.
- Explicit ownership and authorization checks.
- Least-privilege database roles.
- Separation of administrative and application credentials.
- Secure connection handling and credential rotation.
- Auditable database operations.
- Verified TLS connections.

Neon connection endpoints must follow the platform's database endpoint policy. In particular, database connections must use `sslmode=verify-full`, with certificate verification and endpoint identity validation. Unrecognized, loopback, or private database endpoints must not be silently accepted as alternatives.

Credentials must be managed through Studio's secure credential mechanisms rather than embedded in source code, prompts, Taskfiles, logs, or command-line secret values.

### 3.4 Riverqueue: Asynchronous work processing

Riverqueue, commonly called River, is the background-job processing system integrated with Studio's Go and PostgreSQL architecture.

River is backed by PostgreSQL or SQLite. Studio uses its PostgreSQL integration with Neon.

The important design decision is that River uses the same Neon PostgreSQL database as the relevant Studio application data when atomic job enqueueing is required.

This gives Studio a transactional boundary between changing durable application state and scheduling the corresponding background work.

For example, when a customer submits a new miniapp request:

1. Studio creates the durable task record.
2. Studio inserts a River job referencing that task.
3. Both operations commit in the same database transaction.
4. The worker can see and process the job only after that transaction commits.

If the transaction rolls back, the associated job insertion rolls back as well.

This prevents a common failure in distributed systems: successfully recording a task but losing the corresponding background-work request, or enqueueing work for a task that never committed.

#### River's responsibility

River handles asynchronous execution concerns, including:

- Background-job insertion and processing.
- Worker registration and execution.
- Automatic retry behavior.
- Scheduled jobs.
- Unique jobs.
- Multiple queues for separating workload categories.
- Job cancellation and snoozing.
- Recurring and cron-style jobs.
- Job execution errors and panic handling.
- Operational inspection and queue statistics.

These capabilities make River suitable for coordinating bounded asynchronous operations within the Studio control plane.

#### What River does not replace

River is not the authoritative application workflow model.

The following remain Studio responsibilities, persisted in Neon:

- Tenant and project ownership.
- Task scope and frozen instructions.
- Persistent authorization and policies.
- Human approval and rejection.
- Workflow state transitions.
- Idempotency and external-operation reconciliation.
- Audit history and deployment evidence.
- Ownership of generated applications.

A River job is not permission to perform arbitrary work. A job handler must re-read the authoritative task, tenant, policy, and approval state before executing an operation.

River job completion must not automatically be interpreted as successful completion of the entire Studio task.

#### River workers and Fly Machines

River workers execute as controlled background processes hosted on Fly Machines.

They are separate from Fly Sprites.

Their responsibilities include processing eligible jobs and coordinating the appropriate operation, such as:

- Starting an agent run in a Fly Sprite.
- Dispatching a bounded integration operation.
- Processing a GitHub event.
- Scheduling an authorized deployment.
- Running a verification operation.
- Sending a notification through Slack.
- Performing maintenance and reconciliation work.

A worker should generally perform a bounded unit of work and persist its outcome.

It should not occupy a worker indefinitely while waiting for a human approval or an agent session that may take an extended period. Instead, Studio records the current state and schedules or receives the next event when the relevant condition is satisfied.

For a longer-running agent execution, a worker can initiate the Sprite operation, persist the execution identity, and return. Subsequent completion handling or bounded polling can advance the workflow.

#### River jobs are not Studio tasks

A Studio task is a durable business-level object representing an authorized development objective.

A River job is an executable unit of asynchronous work associated with that task.

One Studio task can produce many River jobs over its lifecycle.

For example:

- A task-dispatch job.
- An agent-planning job.
- An implementation-dispatch job.
- A GitHub synchronization job.
- A deployment job.
- A deployment-verification job.
- A notification job.

The job lifecycle and the task lifecycle are related, but they are not interchangeable.

#### Transactional enqueueing

Studio should use River's transaction-aware insertion mechanism when a state transition and its corresponding background job must be committed atomically.

For example:

\<escape>Database transaction:\
update task state to approved\
record approval evidence\
insert River implementation-dispatch job\
COMMIT\</escape>

The worker must not process the job before the approval and task-state changes become durable.

Follow-on jobs should similarly be inserted in the same transaction as the Studio state transition that authorizes them.

#### Idempotency and recovery

Automatic retries are useful, but they do not eliminate the need for application-level idempotency.

A worker may encounter an ambiguous external outcome. For example, Fly may successfully create a deployment while the worker loses its response.

Studio must not blindly repeat the deployment simply because the worker timed out.

The platform maintains durable operation attempts, idempotency keys, execution leases, fencing where appropriate, and explicit `UNKNOWN` outcomes requiring reconciliation.

Job arguments should contain stable identifiers such as:

- Tenant ID.
- Project ID.
- Task ID.
- Operation ID.
- Execution or revision ID.
- A versioned job-kind identifier.

They should not contain credentials, secret tokens, database passwords, or unrestricted authorization capabilities.

The worker retrieves the current task and authorization context from Neon before performing the work.

#### Queue organization and tenant fairness

River supports multiple queues, allowing Studio to separate different workload categories and worker availability.

For example, Studio may organize workloads into categories such as:

- Agent dispatch.
- Integration operations.
- GitHub operations.
- Deployment and verification.
- Notifications.
- Maintenance and reconciliation.

These are conceptual workload categories; the final queue names and worker topology should follow the implementation's capacity and operational design.

Queue separation is not a tenant security boundary.

Studio must independently enforce tenant authorization, concurrency limits, resource budgets, and fair scheduling. A high-volume tenant must not be allowed to starve other tenants merely by filling a shared queue.

River Pro offers additional capabilities such as workflows, resumable jobs, sequences, and global concurrency limits. These are optional product capabilities, not assumptions of the base River integration. Any adoption must be explicit about licensing, operational requirements, and architectural value.

### 3.5 Fly.io: Execution and application hosting

Fly.io provides the compute infrastructure for the platform.

Studio uses two distinct Fly execution environments.

**Fly Sprites — Development execution**

Sprites provide isolated environments for AI coding agents.

They are used for repository investigation, planning, coding, testing, and other bounded development activities.

**Fly Machines — Hosted execution**

Machines host the Studio control-plane application, River worker processes, and deployed miniapps.

The control plane and River workers may run as separate processes or deployments so that API serving and asynchronous processing can be scaled and managed independently.

The generated miniapps have their own deployment and runtime lifecycle.

These responsibilities should not be confused:

| Fly infrastructure          | Primary purpose                  |
| --------------------------- | -------------------------------- |
| Sprite                      | Agent development environment    |
| Machine — Studio            | Hosted orchestration application |
| Machine — River worker      | Asynchronous job processing      |
| Machine — generated miniapp | Customer application runtime     |

## 4. End-to-end workflow

The following illustrates how the integrations cooperate.

\<escape>Human intent\
↓\
Box / Slack\
↓\
Miniapp Studio receives the request\
↓\
Neon transaction:\
persist tenant, project, task and frozen request\
insert River dispatch job\
↓\
Transaction commits\
↓\
River worker on Fly Machine claims the job\
↓\
Worker validates task, tenant and authorization\
↓\
Worker starts an isolated Fly Sprite execution\
↓\
OpenCode investigates the repository\
↓\
Agent prepares an implementation plan\
↓\
Neon records the plan and pending approval\
↓\
Slack / Studio communicates with the human\
↓\
Human reviews and approves\
↓\
Neon transaction:\
record approval\
authorize next workflow transition\
insert River implementation job\
↓\
River worker dispatches implementation to Fly Sprite\
↓\
Agent implements approved scope\
↓\
GitHub feature branch and pull request\
↓\
Human reviews and merges\
↓\
Studio verifies exact merged commit SHA\
↓\
Neon transaction records deployment intent\
and schedules River deployment job\
↓\
River worker initiates deployment to Fly Machine\
↓\
Health and deployment verification\
↓\
Neon records deployment and handoff evidence\
↓\
Application URL and deployment information handed to customer\</escape>

### Step 1 — Tenant onboarding

An organization registers with Studio and establishes its tenant.

The organization can invite users, assign roles, create projects, and configure its integrations.

Studio records the tenant's identity, membership, authorization, policies, and configuration in Neon.

Each project belongs to a tenant and must be accessed within that tenant's authorization context.

### Step 2 — Integration configuration

The tenant or an authorized administrator connects the required services.

Typical integrations include:

- Box for project documents and reference materials.
- Slack for communication and approvals.
- GitHub for source-code access.
- Fly.io for development and deployment infrastructure.
- Neon for database resources where the tenant's application requires them.

River is part of Studio's internal control-plane infrastructure rather than a customer-provided service that every tenant must configure.

Credentials are registered and managed securely.

A tenant's credentials must never become available to other tenants or unrelated project executions.

### Step 3 — Application request

The user describes the miniapp they want built.

Box is the primary workspace for project files, requirements, reference documents, and supporting materials.

Slack supports two-way communication, including summaries, questions, clarifications, approval, rejection, revision, and cancellation.

Users do not need to follow rigid filenames, folder structures, or artificial naming conventions.

### Step 4 — Freeze the development request

Studio resolves the request into a durable task specification.

The frozen request records:

- Tenant and project identity.
- Requesting user and authorization context.
- Requirements and referenced materials.
- Target repository and application scope.
- Applicable persistent policies.
- Acceptance criteria and constraints.
- Required integrations and resources.

The task specification and its associated references are recorded in Neon.

Once the task is ready for asynchronous processing, Studio inserts the corresponding River job in the same transaction as the relevant state change.

The prompt bundle is versioned and frozen. Changes to requirements must become explicit revisions rather than silently changing the instructions of an active task.

### Step 5 — Agent investigation and planning

A River worker receives the dispatch job.

It verifies the task's current state and authorization, then coordinates the agent execution in a Fly Sprite.

The coding agent, initially OpenCode, investigates the target repository, evaluates dependencies, identifies implementation risks, and prepares an implementation plan.

The agent operates within an isolated execution environment with a task-specific worktree and session.

The worker records relevant execution identifiers and state in Neon.

When planning is complete, Studio records the result and moves the task into the human approval stage.

### Step 6 — Human approval

The agent presents its proposed implementation plan through the Studio workflow and supported communication interfaces.

An authorized human can approve, reject, request revisions, or cancel.

Approval authorizes only the specified objective and scope. It does not grant unrestricted access to other projects, tenant resources, credentials, repositories, or deployment environments.

Studio records the approval and its associated identity, scope, and timestamp in Neon.

A River worker does not remain occupied waiting for the human. Human approval is a durable Studio state transition.

After approval is committed, Studio schedules the next authorized operation.

### Step 7 — Autonomous implementation

A River worker dispatches the approved implementation work to the relevant Fly Sprite.

The agent performs implementation within the authorized scope.

It can create a feature branch, modify code, run tests, commit, push the authorized feature branch, and open a GitHub pull request.

The agent cannot merge its own pull request or approve its own work.

Execution status and relevant evidence are persisted in Neon.

### Step 8 — Human review and merge

GitHub remains the source of truth for application code.

The human reviews the pull request and decides whether to merge.

Studio records the relevant repository, pull-request, and commit references.

After the merge, Studio verifies the exact merged commit SHA before proceeding.

A deployment must never silently use an unreviewed working tree or an arbitrary later commit.

### Step 9 — Deployment

Studio authorizes a deployment operation and schedules it through River.

A River worker deploys the verified commit to Fly Machines.

Deployment configuration, environment variables, and application-specific credentials are handled through secure mechanisms.

Where the miniapp needs PostgreSQL, its database connection is configured independently of Studio's control-plane database.

Neon may provide the generated application's database when appropriate. The generated application's database credentials and access permissions remain separate from Studio's administrative and operational credentials.

### Step 10 — Verification and handoff

Studio schedules and performs the agreed deployment and health verification.

The deployment record includes the tenant, project, application, release, commit SHA, target environment, result, and verification evidence.

The customer receives:

- Application URL.
- Deployed release and commit information.
- Deployment and verification result.
- Relevant environment and configuration handoff information.
- Operational ownership and responsibility.

After successful handoff, the customer operates the application.

## 5. Integration responsibilities

| Integration                           | Responsibility                                                                     | Architectural role             |
| ------------------------------------- | ---------------------------------------------------------------------------------- | ------------------------------ |
| Neon PostgreSQL                       | Tenants, projects, tasks, policies, approvals, execution state, deployment records | Durable control-plane data     |
| Neon branches                         | Development, testing, and preview database environments                            | Database environment isolation |
| Neon roles and credentials            | Restricted database access                                                         | Database security              |
| Riverqueue                            | Transactional background jobs, retries, scheduling, job execution                  | Asynchronous processing        |
| River workers                         | Execute bounded platform operations                                                | Background compute             |
| Fly Sprites                           | Isolated coding-agent execution environments                                       | Development compute            |
| Fly Machines                          | Hosting Studio, River workers, and deployed miniapps                               | Application compute            |
| Box                                   | Requirements, documents, reference material, project workspace                     | Human workspace                |
| Slack                                 | Communication, clarification, approvals, notifications                             | Human interaction              |
| GitHub                                | Branches, commits, pull requests, merge, source history                            | Code authority                 |
| OpenCode                              | Repository investigation, planning, implementation                                 | Agent runtime                  |
| Agent Skills                          | Reusable engineering capabilities                                                  | Agent knowledge                |
| Studio credential registry and broker | Credential resolution, scoped access, revocation                                   | Security infrastructure        |

### Integration boundaries

Every integration has a distinct responsibility.

Neon does not replace GitHub as the source of code truth. GitHub does not replace Neon as the authoritative source of Studio workflow state. River does not replace Studio's task and approval model. Box and Slack do not become the platform's database. Fly Sprites do not become the deployed application runtime.

These boundaries prevent the system from coupling its entire operational model to one external service.

## 6. Multi-tenant SaaS architecture

The fundamental ownership hierarchy is:

**Studio → Tenant → Project → Miniapp → Task / Deployment**

### 6.1 Tenant

A tenant represents an organization or customer.

It owns its users, memberships, policies, projects, integrations, and applications.

Tenant identity must be established before performing any protected operation.

### 6.2 Project

A project represents a development initiative inside a tenant.

It contains its application requirements, repository references, integrations, policies, task history, and generated miniapps.

A tenant may have multiple projects, and each project may contain multiple miniapps.

### 6.3 Miniapp

A miniapp is an independently deployable application belonging to a project.

It has its own source repository, configuration, release lifecycle, deployment environment, and runtime responsibilities.

A miniapp's runtime data must not be confused with Studio's internal operational data.

### 6.4 Tenant isolation

The platform must enforce:

- Tenant-scoped database access and authorization.
- PostgreSQL RLS and other database safeguards where applicable.
- Tenant-scoped projects, tasks, and deployments.
- Isolation of integration credentials.
- Isolated agent execution contexts.
- Tenant-aware audit and execution records.
- Per-tenant budgets, quotas, and concurrency limits.
- Explicitly authorized cross-tenant access where required.

Logical isolation is mandatory. Stronger physical separation, such as dedicated database environments or infrastructure, can be considered for enterprise and regulated customers.

### 6.5 Neon data isolation model

Neon serves the Studio control plane, but tenant data must remain isolated regardless of whether multiple tenants share a database environment.

The default multi-tenant SaaS model may use shared PostgreSQL infrastructure with tenant-scoped records, database policies, and strict authorization.

Dedicated Neon projects or environments can be considered when a customer requires stronger isolation.

Neon branches are useful for development, testing, and preview workflows. They should not automatically be treated as the isolation boundary for every individual tenant or task.

A branch is an environment-management tool, not a substitute for authorization or RLS.

### 6.6 River queue isolation and tenant ownership

River is an internal platform service. Its queues are not independent customer workspaces and must not become a way to bypass tenant authorization.

Every tenant-related job should carry stable references to the owning tenant, project, task, and operation.

Before executing a job, the worker must:

1. Read the referenced task and operation from Neon.
2. Verify that the tenant and project relationships still exist.
3. Verify the current authorization and policy state.
4. Confirm that the task is in a state that permits the requested operation.
5. Resolve only the credentials and capabilities needed for that operation.
6. Record the result and relevant evidence.

A job payload is an instruction to inspect and perform an authorized operation, not an independent source of authority.

Queue separation can improve throughput and operational isolation, but it does not establish customer-level security.

Tenant fairness, budgets, concurrency, and workload admission must be enforced by Studio's own control-plane policies.

### 6.7 Generated application database ownership

Studio's Neon database stores Studio's operational data.

A generated miniapp may need its own application database. That database can be provisioned and managed separately, with its own roles, credentials, schema, lifecycle, and backup requirements.

Where Neon is selected for that miniapp, Studio can orchestrate the database provisioning and configuration within the authorized scope.

The generated application must not receive unrestricted access to Studio's control-plane database or its internal River tables.

### 6.8 Generated application background jobs

Studio's River integration is for Studio's internal orchestration work.

A generated miniapp may have its own asynchronous processing requirements, such as sending emails, processing uploads, or running scheduled business tasks.

Those requirements belong to the generated application.

Studio may generate an application that uses River, another suitable job-processing system, or no background-job framework at all.

If River is selected for a generated application, its queue, workers, database credentials, and deployment lifecycle must be independently governed. It must not share Studio's internal queue or administrative credentials by default.

### 6.9 Resource and cost ownership

Resources must be attributable to the tenant and project that requested them.

This includes:

- Neon database compute, storage, and branch usage.
- River job volume and worker consumption.
- Fly Sprite execution.
- AI model and agent usage.
- GitHub operations.
- Fly Machine resources.
- External service consumption.

The platform should enforce tenant-level budgets and concurrency limits and maintain enough usage evidence to support cost allocation.

## 7. Security and credential ownership

Security applies across the entire lifecycle, not just at login.

Studio maintains a credential registry, secure file handling, and a broker for controlled access.

Credentials must not be embedded in source code, prompt bundles, ordinary task messages, River job arguments, logs, or shell command arguments.

The agent and background workers receive only the access necessary for their approved task.

The platform should enforce:

- Tenant and project scope.
- Least-privilege permissions.
- Secure storage and permission checks.
- Short-lived credentials where appropriate.
- Credential provenance and auditing.
- Explicit rotation and revocation procedures.
- Verified TLS for Neon database connections.
- Separation between control-plane and generated-application secrets.
- Independent worker permissions and restricted queue access.

A River job must never be treated as a bearer credential or authorization token.

An agent skill, integration connection, or successful authentication must never be interpreted as unlimited authorization.

## 8. Operations, observability, and recovery

A multi-tenant orchestration platform must make asynchronous work observable and recoverable.

Studio should provide authorized operators with a unified view of:

- Current task and workflow state.
- River job state and retry history.
- Worker availability and execution health.
- Tenant and project ownership.
- Agent execution and Sprite identifiers.
- GitHub pull-request and merge status.
- Deployment attempts and verification results.
- Failed and unknown external operations.
- Resource usage and concurrency.

River's operational interface can be useful for examining the queue itself. It should remain an internal operational surface with appropriate access controls. Tenant-facing users should normally see Studio's task and application views rather than direct access to an unrestricted queue administration interface.

The Studio interface should correlate a River job with the corresponding Studio task and operation, allowing an operator to understand both the background job and the business-level workflow.

### Recovery principles

- Failed jobs may be retried according to bounded retry policies.
- Non-repeatable external operations require idempotency and reconciliation.
- A worker interruption must not erase the durable Studio task state.
- An ambiguous deployment or external API result must be represented honestly.
- Human approvals must survive worker restarts.
- Queue maintenance must not silently change task authorization.
- Operational repair actions must be audited.

Retries are an execution mechanism, not proof that an operation is safe to repeat.

## 9. What Miniapp Studio is not

Miniapp Studio is not:

- A general-purpose chatbot that merely returns generated code.
- A shared runtime for all customers' business applications.
- A replacement for GitHub code review.
- A CRM, payroll, or business transaction engine.
- An unrestricted autonomous agent.
- A database shared indiscriminately between tenants and generated applications.
- A replacement for a durable domain-level workflow and authorization model.
- The ongoing operator of customer applications after deployment and handoff.

It is a controlled software factory that orchestrates application development, verification, deployment, and delivery.

## 10. The onboarding mental model

Think of Miniapp Studio as an automated software engineering organization operating as a multi-tenant SaaS.

The customer supplies intent, requirements, authorized resources, and approvals.

Studio coordinates the engineering process:

- **Neon** remembers the platform's durable state.
- **Riverqueue** dispatches and processes asynchronous work.
- **Fly Sprites** provide isolated development environments for coding agents.
- **Fly Machines** host the control plane, worker processes, and deployed miniapps.
- **GitHub** preserves code authority and the human review process.
- **Box and Slack** connect the platform to people.
- **The credential registry and broker** protect access across tenants and execution environments.

The customer receives an independently deployable miniapp and remains responsible for operating it.

**One platform. Multiple tenants. Multiple projects. Multiple applications. One durable, secure, auditable software-development lifecycle.**

## 11. Capability maturity and implementation status

This document describes the target architecture and operating model. It must not be interpreted as proof that every capability is already production-complete.

Onboarding materials and product screens should distinguish:

| Maturity    | Meaning                                                                                 |
| ----------- | --------------------------------------------------------------------------------------- |
| Implemented | Code and validation evidence demonstrate the capability                                 |
| Integrated  | The external service connection works, with verified end-to-end behavior                |
| Partial     | Some components exist, but the full workflow is not complete                            |
| Planned     | The architecture and implementation plan exist, but the capability is not yet delivered |
| Unverified  | Evidence is insufficient to claim the capability works                                  |

The presence of a Neon project does not by itself prove tenant isolation, reliable workflow recovery, or secure database access.

The presence of River dependencies or queue tables does not by itself prove that Studio workflows are idempotent, tenant-safe, recoverable, or correctly authorized.

The presence of Fly Machines or Sprites does not by itself prove deployment verification or secure execution isolation.

Each capability requires explicit tests and operational evidence.

The onboarding experience should show customers what is available today without presenting roadmap items as completed functionality.

## 12. Technical references

- [Neon Documentation](https://neon.tech/docs)
- [Neon Branching](https://neon.tech/docs/introduction/branching)
- [River Documentation](https://riverqueue.com/docs)
- [River GitHub Repository](https://github.com/riverqueue/river)
- [River Transactional Enqueueing](https://riverqueue.com/docs/transactions)
- [River Web UI](https://github.com/riverqueue/riverui)
- [Fly.io Documentation](https://fly.io/docs/)
- [Fly Sprites](https://sprites.dev/)
- [GitHub Documentation](https://docs.github.com/)

**Architectural takeaway:** Neon and River belong together, but they are not interchangeable. Neon is the durable data foundation; River processes asynchronous work against that foundation. Studio's own task, approval, authorization, and recovery model remains authoritative, while Sprites perform development and Machines host the resulting applications.