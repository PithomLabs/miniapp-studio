You're right. Neon is a foundational integration, not just another optional connector: it provides Miniapp Studio's durable PostgreSQL data layer and supports the multi-tenant control plane. The revised onboarding document below incorporates Neon throughout the architecture, lifecycle, security model, and integration responsibilities.

# Miniapp Studio: Multi-Tenant SaaS Orchestration and Miniapp Generation

## 1. What is Miniapp Studio?

Miniapp Studio is a multi-tenant software development and deployment orchestrator.

It enables organizations, teams, and developers to describe applications they want built, provide requirements and resources, approve implementation plans, and delegate bounded development work to AI coding agents.

Studio coordinates the development lifecycle:

**Human intent → Planning → Approval → Implementation → Code review → Deployment → Verification → Handoff**

Miniapp Studio is also a miniapp generator, but generation is not simply a prompt-to-application operation. It is a controlled software factory that creates independently deployable applications through an auditable development process.

The platform brings together several distinct infrastructure components:

- **Neon:** Durable PostgreSQL database and authoritative operational state.
- **Fly.io:** Application hosting and isolated agent execution infrastructure.
- **Fly Sprites:** Development environments for AI coding agents.
- **Fly Machines:** Runtime environments for Studio and generated applications.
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
- Approval and rejection workflows.
- GitHub repository and pull-request coordination.
- Deployment orchestration and verification.
- Resource usage, concurrency, quotas, and auditability.
- Secure credential management and integration access.

The control plane runs as a hosted application and uses Neon PostgreSQL as its authoritative durable data store.

Studio must retain enough durable state to understand and resume an interrupted workflow without relying on a running agent, an open browser session, Box, or Slack.

### B. Generated Application Plane — The Miniapps

These are the independently deployable applications that Studio produces.

Each miniapp has its own application lifecycle, source repository, configuration, release history, deployment, runtime, and business responsibilities.

Generated miniapps are deployed to Fly Machines.

Depending on the application's requirements, a generated miniapp may also have its own database, including a Neon PostgreSQL database or an appropriately isolated Neon environment.

The miniapp must not depend on Studio's internal control-plane database as its general-purpose application database. Its business data and runtime credentials belong to the application and its owner.

Studio's responsibility ends after deployment verification and handoff. Customers operate their deployed applications and their business workflows.

**The distinction is fundamental:** Studio builds and delivers applications; it does not become the ongoing operator of every application it generates.

## 3. The infrastructure architecture

The platform has three important infrastructure responsibilities: orchestration, agent execution, and application hosting. Neon provides the durable database layer supporting the orchestration.

| Component                         | Technology                 | Responsibility                                     |
| --------------------------------- | -------------------------- | -------------------------------------------------- |
| Control-plane application         | Go application on Fly.io   | SaaS orchestration and APIs                        |
| Durable database                  | Neon PostgreSQL            | Authoritative platform state                       |
| Development database environments | Neon branches              | Isolated development and testing                   |
| Database access                   | Neon roles and credentials | Least-privilege database access                    |
| Agent execution                   | Fly Sprites                | Isolated coding-agent environments                 |
| Application deployment            | Fly Machines               | Hosting Studio and generated applications          |
| Source control                    | GitHub                     | Repositories, branches, PRs, and merges            |
| Human workspace                   | Box                        | Requirements, files, and project materials         |
| Human communication               | Slack                      | Questions, decisions, approvals, and notifications |
| Agent runtime                     | OpenCode initially         | Repository investigation and implementation        |
| Agent capabilities                | Agent Skills               | Reusable technical knowledge                       |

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

PostgreSQL is the durable source of truth. Box and Slack are human-facing interfaces, GitHub is the source of truth for code, and Fly.io provides compute infrastructure.

The platform must not treat an external integration's transient state as a substitute for its own durable records.

### 3.2 Neon branches for environment isolation

Neon's branching capability supports separate database environments without requiring every development or testing workflow to operate against production data.

The intended model is:

- **Production:** The authoritative database environment for the live Studio control plane.
- **Development:** An isolated environment for engineering and integration work.
- **Testing:** A controlled environment for automated tests and validation.
- **Preview or temporary environments:** Isolated branches where appropriate for testing a proposed change or database migration.

Branch creation, database credentials, migration execution, and cleanup should be controlled through repository-owned automation and Taskfile targets.

Branching is an environment-management mechanism, not a replacement for tenant authorization. A shared multi-tenant production database still needs strict tenant isolation.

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

### 3.4 Durable workflow state

AI agents and external services are not reliable durable storage.

A Sprite may terminate. A model request may time out. A GitHub API call may return an ambiguous result. A deployment may succeed even when the caller loses its response.

Studio therefore needs durable workflow coordination backed by PostgreSQL.

The intended architecture uses durable records for:

- Workflow state and transitions.
- Task and operation idempotency.
- Transactional outbox events.
- Worker leases and fencing.
- Approval checkpoints.
- External-operation attempts.
- Unknown and reconcilable outcomes.
- Recovery and retry decisions.

These mechanisms ensure the platform can recover from interrupted execution without accidentally performing duplicate actions.

A durable workflow engine may be introduced only when it earns its place through an explicit architectural decision. It is not a substitute for correctly modeling state and authorization.

## 4. The complete end-to-end workflow

\<escape>Human intent\
↓\
Box / Slack\
↓\
Miniapp Studio captures and freezes the request\
↓\
Neon PostgreSQL records tenant, project, task, scope and policy\
↓\
Studio provisions an isolated Fly Sprite execution\
↓\
OpenCode investigates the repository\
↓\
Agent prepares an implementation plan\
↓\
Human reviews and approves the plan\
↓\
Agent implements the approved scope\
↓\
GitHub feature branch and pull request\
↓\
Human reviews and merges the pull request\
↓\
Studio verifies the exact merged commit SHA\
↓\
Studio deploys to Fly Machines\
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

Credentials are registered and managed securely.

A tenant's credentials must never be exposed to other tenants or unrelated project executions.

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

The prompt bundle is versioned and frozen. Changes to requirements must become explicit revisions rather than silently changing the instructions of an active task.

### Step 5 — Agent investigation and planning

Studio schedules an authorized execution using Fly Sprites.

The coding agent, initially OpenCode, investigates the target repository, evaluates dependencies, identifies implementation risks, and prepares an implementation plan.

The agent operates within an isolated execution environment with a task-specific worktree and session.

The agent can use approved Agent Skills and available tools, but skills do not grant additional authority.

Studio records the execution state and relevant checkpoints in Neon so that the workflow can be recovered after interruption.

### Step 6 — Human approval

The agent presents its proposed implementation plan through the Studio workflow and supported communication interfaces.

An authorized human can approve, reject, request revisions, or cancel.

Approval authorizes only the specified objective and scope. It does not grant unrestricted access to other projects, tenant resources, credentials, repositories, or deployment environments.

Studio records the approval and its associated identity, scope, and timestamp in Neon.

### Step 7 — Autonomous implementation

After approval, the agent performs implementation within the authorized scope.

It can create a feature branch, modify code, run tests, commit, push the authorized feature branch, and open a GitHub pull request.

The agent cannot merge its own pull request or approve its own work.

Execution status and relevant evidence are persisted in Neon.

### Step 8 — Human review and merge

GitHub remains the source of truth for application code.

The human reviews the pull request and decides whether to merge.

Studio records the relevant repository, pull-request, and commit references. After the merge, it verifies the exact merged commit SHA before proceeding.

A deployment must never silently use an unreviewed working tree or an arbitrary later commit.

### Step 9 — Deployment

Studio deploys the verified commit to Fly Machines.

Deployment configuration, environment variables, and application-specific credentials are handled through secure mechanisms.

Where the miniapp needs PostgreSQL, its database connection must be configured independently of Studio's control-plane database.

Neon may provide the generated application's database when appropriate. The generated application's database credentials and access permissions must remain separate from Studio's own administrative and operational credentials.

### Step 10 — Verification and handoff

Studio verifies the deployment and performs the agreed health checks.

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
| Neon branching                        | Development, testing, preview database environments                                | Database environment isolation |
| Neon roles and credentials            | Restricted database access                                                         | Database security              |
| Fly Sprites                           | Isolated coding-agent execution environments                                       | Development compute            |
| Fly Machines                          | Hosting Studio and deployed miniapps                                               | Application compute            |
| Box                                   | Requirements, documents, reference material, project workspace                     | Human workspace                |
| Slack                                 | Communication, clarification, approvals, notifications                             | Human interaction              |
| GitHub                                | Branches, commits, pull requests, merge, source history                            | Code authority                 |
| OpenCode                              | Repository investigation, planning, implementation                                 | Agent runtime                  |
| Agent Skills                          | Reusable engineering capabilities                                                  | Agent knowledge                |
| Studio credential registry and broker | Credential resolution, scoped access, revocation                                   | Security infrastructure        |

### Integration boundaries

Every integration has a distinct responsibility.

Neon does not replace GitHub as the source of code truth. GitHub does not replace Neon as the authoritative source of Studio workflow state. Box and Slack do not become the platform's database. Fly Sprites do not become the deployed application runtime.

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

### 6.6 Generated application database ownership

Studio's Neon database stores Studio's operational data.

A generated miniapp may need its own application database. That database can be provisioned and managed separately, with its own roles, credentials, schema, lifecycle, and backup requirements.

Where Neon is selected for that miniapp, Studio can orchestrate the database provisioning and configuration within the authorized scope.

The generated application must not receive unrestricted access to Studio's control-plane database.

### 6.7 Resource and cost ownership

Resources must be attributable to the tenant and project that requested them.

This includes:

- Neon database compute, storage, and branch usage.
- Fly Sprite execution.
- AI model and agent usage.
- GitHub operations.
- Fly Machine resources.
- External service consumption.

The platform should enforce tenant-level budgets and concurrency limits and maintain enough usage evidence to support cost allocation.

## 7. Security and credential ownership

Security applies across the entire lifecycle, not just at login.

Studio maintains a credential registry, secure file handling, and a broker for controlled access.

Credentials must not be embedded in source code, prompt bundles, ordinary task messages, logs, or shell command arguments.

The agent receives only the access necessary for its approved task.

The platform should enforce:

- Tenant and project scope.
- Least-privilege permissions.
- Secure storage and permission checks.
- Short-lived credentials where appropriate.
- Credential provenance and auditing.
- Explicit rotation and revocation procedures.
- Verified TLS for Neon database connections.
- Separation between control-plane and generated-application secrets.

An agent skill, integration connection, or successful authentication must never be interpreted as unlimited authorization.

## 8. What Miniapp Studio is not

Miniapp Studio is not:

- A general-purpose chatbot that merely returns generated code.
- A shared runtime for all customers' business applications.
- A replacement for GitHub code review.
- A CRM, payroll, or business transaction engine.
- An unrestricted autonomous agent.
- A database shared indiscriminately between tenants and generated applications.
- The ongoing operator of customer applications after deployment and handoff.

It is a controlled software factory that orchestrates application development, verification, deployment, and delivery.

## 9. The onboarding mental model

Think of Miniapp Studio as an automated software engineering organization operating as a multi-tenant SaaS.

The customer supplies intent, requirements, authorized resources, and approvals.

Studio coordinates the engineering process, stores durable operational state in Neon, runs coding agents in isolated Fly Sprites, manages source-code workflows through GitHub, and deploys verified applications to Fly Machines.

Neon provides the durable memory and coordination foundation of the control plane. Fly.io provides the compute infrastructure. GitHub preserves code authority. Box and Slack connect the platform to people.

The customer receives an independently deployable miniapp and remains responsible for operating it.

**One platform. Multiple tenants. Multiple projects. Multiple applications. One durable, secure, auditable software-development lifecycle.**

## 10. Capability maturity and implementation status

This document describes the target architecture and operating model. It must not be interpreted as proof that every capability is already production-complete.

Onboarding materials and product screens should distinguish:

| Maturity    | Meaning                                                                                 |
| ----------- | --------------------------------------------------------------------------------------- |
| Implemented | Code and validation evidence demonstrate the capability                                 |
| Integrated  | The external service connection works, with verified end-to-end behavior                |
| Partial     | Some components exist, but the full workflow is not complete                            |
| Planned     | The architecture and implementation plan exist, but the capability is not yet delivered |
| Unverified  | Evidence is insufficient to claim the capability works                                  |

In particular, the presence of a Neon project does not by itself prove tenant isolation, reliable workflow recovery, secure database access, or production readiness. Those capabilities require explicit tests and operational evidence.

The onboarding experience should show customers what is available today without presenting roadmap items as completed functionality.

The key architectural separation is now explicit: **Neon stores Studio's durable control-plane state; Fly Sprites execute development; Fly Machines host applications; and each generated miniapp has separately governed runtime data and credentials.**