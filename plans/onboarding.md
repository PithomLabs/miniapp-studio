## prompt

give brief elaboration about the setup of Miniapp Studio as orchestrator vs as miniapp generator, give the workflow along with the integration, the goal is to document this as onboarding docs from multi-tenant SaaS perspective

## answer

The important distinction is that **Miniapp Studio is the orchestrator and factory; the miniapps it produces are independent applications.** It manages the development lifecycle, from human intent to a verified deployment and handoff. It is not the runtime operator of those applications after handoff.

For a multi-tenant SaaS, I would document this as two separate planes: the Studio control plane and the generated application plane.

# Miniapp Studio: From Orchestration to Miniapp Generation

## 1. What is Miniapp Studio?

Miniapp Studio is a multi-tenant software development and deployment orchestrator.

It allows organizations, teams, and developers to describe an application they want built, provide its requirements and resources, approve an implementation plan, and delegate bounded development work to AI coding agents.

Studio coordinates the complete development lifecycle:

**Human intent → Planning → Approval → Implementation → Code review → Deployment → Handoff**

Miniapp Studio is also a miniapp generator, but generation is not simply a prompt-to-application operation. It is a controlled software factory that produces independently deployable applications through an auditable development process.

## 2. Two distinct planes

### A. Studio Control Plane — The Orchestrator

This is the multi-tenant SaaS platform.

It manages:

- Organizations, tenants, users, memberships, and projects.
- Application requests, requirements, and immutable task specifications.
- Agent execution, permissions, policies, and approval checkpoints.
- Integrations, credentials, execution records, and audit history.
- GitHub pull requests and deployment orchestration.
- Usage, quotas, concurrency, and operational visibility.

Studio owns the workflow and its durable state. PostgreSQL is the authoritative system of record.

### B. Generated Application Plane — The Miniapps

These are the applications produced by Studio.

Each generated miniapp has its own:

- Source repository and release history.
- Application configuration and environment.
- Deployment target and application URL.
- Runtime dependencies and external integrations.
- Business logic and operational responsibilities.

Miniapps are deployed to Fly.io Machines. They are separate from the Studio control plane.

Studio's responsibility ends after it verifies the deployment and hands the application over to its owner. The customer operates the deployed application and its business workflows.

**Important distinction:** Fly Sprites provide isolated development-agent execution environments. Fly Machines host deployed applications. They serve different purposes.

## 3. End-to-end workflow

\<escape>Human intent\
↓\
Box / Slack\
↓\
Studio captures and freezes the request\
↓\
PostgreSQL records the task, scope, policies and evidence\
↓\
Fly Sprite starts an isolated agent execution\
↓\
Coding agent investigates the repository and prepares a plan\
↓\
Human reviews and approves the plan\
↓\
Agent implements the approved scope\
↓\
GitHub feature branch and pull request\
↓\
Human reviews and merges the pull request\
↓\
Studio verifies the exact merged commit\
↓\
Studio deploys that commit to Fly.io Machines\
↓\
Health verification\
↓\
Application URL and deployment evidence handed to customer\</escape>

### Step 1 — Request an application

A tenant submits an application request through the supported human interfaces.

Box is the primary workspace for project files, requirements, documents, and reference material. Slack provides two-way communication for summaries, questions, approvals, rejections, revisions, and cancellation.

Users are not required to follow rigid file names or folder structures.

### Step 2 — Freeze the development request

Studio resolves the request into a durable task specification.

It records:

- Tenant and project identity.
- Requesting user and authorization context.
- Requirements and referenced materials.
- Target repository and application scope.
- Applicable persistent policies.
- Acceptance criteria and constraints.

The resulting prompt bundle is frozen and auditable. Changes to the task require a new approved revision rather than silently changing an active instruction.

### Step 3 — Agent investigation and planning

Studio provisions or uses the project's persistent Fly Sprite.

The coding agent, initially OpenCode, investigates the existing repository, evaluates dependencies, identifies implementation risks, and prepares a plan.

Each task receives an isolated worktree and a thread-scoped execution session.

Agent Skills can provide reusable technical knowledge, but they do not grant additional permissions.

### Step 4 — Human approval

The agent presents its proposed implementation plan.

The human can approve, reject, request revisions, or cancel.

Approval authorizes only the defined objective and scope. It does not grant unrestricted repository, infrastructure, or deployment authority.

### Step 5 — Autonomous implementation

After approval, the agent implements the task within its authorized boundaries.

It can create a feature branch, make changes, commit, push the authorized branch, and open a GitHub pull request.

The agent cannot merge its own pull request or approve its own work.

### Step 6 — Human review and merge

GitHub is the source of truth for application code.

A human reviews and merges the pull request. Studio subsequently verifies the merged commit SHA before proceeding.

### Step 7 — Deployment and handoff

Studio deploys the exact verified commit to Fly.io Machines, performs deployment and health verification, and records the result.

The customer receives the application URL, release information, and relevant operational handoff details.

Studio does not continue running the application's business processes or acting as its operational transaction engine.

## 4. Integration responsibilities

| Integration                | Responsibility                                                        | Architectural role      |
| -------------------------- | --------------------------------------------------------------------- | ----------------------- |
| Box                        | Project files, requirements, reference materials                      | Human workspace         |
| Slack                      | Communication, approvals, clarification, notifications                | Human interaction       |
| PostgreSQL                 | Tasks, tenants, policies, approvals, execution and deployment records | Authoritative state     |
| Fly Sprites                | Isolated coding-agent execution                                       | Development compute     |
| OpenCode                   | Repository investigation, planning and implementation                 | Agent runtime           |
| Agent Skills               | Reusable technical capabilities                                       | Agent knowledge         |
| GitHub                     | Branches, commits, pull requests, code review and merge               | Code authority          |
| Fly Machines               | Running deployed miniapps                                             | Application runtime     |
| Secret registry and broker | Credential resolution, scoped access and revocation                   | Security infrastructure |

External integrations must be tenant-aware. A tenant's Box, Slack, GitHub, or deployment credentials must never become available to another tenant or an unrelated project.

## 5. Multi-tenant SaaS model

The fundamental ownership hierarchy is:

**Studio → Tenant → Project → Miniapp → Task / Deployment**

A tenant represents an organization or customer. It can have multiple users, projects, miniapps, and authorized integrations.

Each operation must execute within an established tenant and project context.

### Tenant isolation

The platform should enforce:

- Tenant-scoped database access and authorization.
- Tenant-scoped project, task, and deployment ownership.
- Isolation of credentials and integration connections.
- Isolated agent execution contexts and worktrees.
- Tenant-aware audit records and execution evidence.
- Per-tenant usage, concurrency, and resource limits.
- Explicit authorization for access across tenant boundaries.

Logical tenant isolation is mandatory. Stronger physical isolation can be selected according to customer security and deployment requirements.

### Credential ownership

Credentials must remain outside prompt bundles, source code, logs, and ordinary communication messages.

Studio uses its credential registry, secure file handling, and broker mechanisms to manage access.

Agents receive only the credentials and capabilities required for their authorized task. Short-lived grants, tenant scope, and revocation remain part of the security model.

### Resource and cost ownership

Development and deployment resources must be attributable to the tenant and project that requested them.

This includes Sprite execution, agent/model usage, GitHub operations, Fly Machine resources, and applicable external service consumption.

The platform should enforce tenant-level budgets and concurrency limits rather than allowing one tenant to consume shared resources without bounds.

## 6. What Miniapp Studio is not

Miniapp Studio is not:

- A general-purpose AI chatbot that simply returns application code.
- A shared execution environment for every customer's business application.
- A CRM, payroll, or business transaction engine.
- An autonomous agent with unrestricted access to customer infrastructure.
- The ongoing operator of customer applications after deployment and handoff.

It is a controlled software factory: it orchestrates the creation, review, deployment, and handoff of applications.

## 7. The mental model for onboarding

Think of Miniapp Studio as a software engineering team with an automated development infrastructure.

The tenant provides the objective, requirements, resources, and approval.

Studio coordinates the engineering process, uses AI agents to perform authorized development, maintains the audit trail, and delivers a verified deployment.

The tenant receives an independently deployable miniapp and remains responsible for operating it.

**One platform. Multiple tenants. Multiple projects. Multiple generated applications. One controlled and auditable software-development lifecycle.**

**Documentation note:** This describes the intended architectural and operating model, not a claim that every multi-tenant control or integration is already production-complete. The onboarding documentation should label capabilities as implemented, partial, or planned according to actual evidence in the repository.