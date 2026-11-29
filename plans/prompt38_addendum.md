## prompt

I think we need to make this critical decision. When Miniapp Studio is deployed to Fly Sprites with coding agents, it should be exposed as MCP server only while when deployed to Fly Machines, it should be exposed as API server and user-facing UI server, make sense?

## answer

**Yes. I would adopt this as a fundamental deployment-architecture decision for Miniapp Studio.** It gives the two Fly compute environments distinct responsibilities:

- **Fly Sprites = agent interface.** Expose Miniapp Studio to coding agents through MCP.
- **Fly Machines = product interface.** Expose Miniapp Studio to people and external applications through its HTTP API and user-facing UI.

I would give this decision a name: **Dual-Surface Deployment Architecture**.

There is one refinement I consider important: this should be a default exposure policy based on the deployment role, not a hard technical restriction imposed by Fly. MCP can run over local `stdio` or remote Streamable HTTP. When the coding agent and MCP server run inside the same Sprite, `stdio` is the natural default. When an agent outside the Sprite needs network access, Streamable HTTP is available.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://github.com\&sz=32)

GitHub+1



## **1. The proposed architecture**

## **Miniapp Studio — Dual-Surface Architecture**

**Agent Workspace**

Fly Sprites

[Our plan for running 100 Parallel Coding Agents | Superset](https://images.openai.com/static-rsc-4/QfguXqrjP-n2feworJN9W-oke95gN_yytrQiPN0Tb0B79kSGJNo8m5XeD7tIxpuk3ioEEqUerh7Lk5M0OAKELVsmWZmnaCjtSBGWiDvREypLxy9VXyBJWwPcA9Z52A3QH1Uxwb0MJiMA8TQDGS6VWWlepX95xyWlrCQC--UIye8?purpose=inline)

[superset.sh](https://superset.sh/blog/roadmap-to-100-agents?utm_source=chatgpt.com)

**Coding agents:** Claude Code · Codex · OpenCode · Antigravity · other compatible agents

**Miniapp Studio MCP Server**

Agent-facing tools, resources and prompts

stdio by default

Authenticated, scoped connection

No public UI, no general-purpose REST surface, no direct database authority.

**Authoritative Control Plane**

Fly Machines

**User-facing UI**

Browser experience

**HTTP API**

REST / webhooks / service APIs

**Shared application and domain services**

Identity · Tenancy · Authorization · Skills · Automations · Capabilities · Connectors · Connections · Runs · Gates · Effects · Evidence

**Neon Postgres + F0 security foundation**

**External world**

Tenant SaaS accounts · provider APIs · webhook sources · databases · business systems

The Sprite is an agent workspace and controlled client of the platform. The Machine-hosted service remains authoritative for business state, authorization, tenant isolation, and execution governance.

## **2. Why this separation is valuable**

**A. Different consumers, different interfaces.**

A coding agent needs discoverable, structured tools that it can invoke. It doesn't need a browser application or a general-purpose public API.

A business owner needs a polished UI. External applications need stable, documented APIs. They don't need to speak MCP.

**B. Different security boundaries.**

| Concern              | Sprite MCP                       | Machine API/UI                    |
| -------------------- | -------------------------------- | --------------------------------- |
| Primary identity     | Agent/workspace identity         | Human, tenant, service identity   |
| Authority            | Explicitly granted agent tools   | Platform authorization policies   |
| Database access      | None directly                    | Authorized domain services        |
| Provider credentials | No raw credentials               | F0 broker-mediated                |
| Execution            | Development and agent operations | Authoritative business operations |
| Public exposure      | No by default                    | Controlled HTTPS                  |
| Audit                | Every tool invocation            | Every consequential operation     |

The Sprite's MCP server should be a thin adapter, not a second control plane.

**C. We can support multiple agent ecosystems without changing the platform.**

One correction worth making explicit: Fly already has its own unified MCP server at `https://mcp.fly.io`, which exposes Fly resource-management tools to compatible agents under OAuth authorization. That is Fly's infrastructure MCP, not Miniapp Studio's business or engineering MCP. We should integrate with it where useful, not duplicate its responsibilities.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://fly.io\&sz=32)

Fly+2



## **3. Four rules I would lock down**

1\. **Same domain, different adapters.** MCP handlers and HTTP handlers call the same application/domain services. Never implement the same operation twice.

2\. **Sprite MCP delegates authority.** Give each agent a short-lived, scoped identity. It calls the Machine-hosted control plane through an authenticated API. No shared owner token, database connection, or unrestricted administrative credential.

3\. **Machine remains authoritative.** Tenant isolation, Automation lifecycle, business execution, Effects, Evidence, credential brokerage, and webhook ingress belong to the trusted control plane.

4\. **MCP is portable.** Default to local `stdio` inside a Sprite. Support authenticated Streamable HTTP when a remote agent needs it. Don't make the application logic dependent on either transport. The MCP protocol defines both standard transports.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://github.com\&sz=32)

GitHub+1



## **4. One refinement for future compatibility**

I would not prohibit MCP on Fly Machines forever. A future customer might want Claude Code, Codex, or another agent running outside Fly to interact directly with a customer's Studio instance.

In that case, the Machine deployment could expose an optional remote MCP endpoint backed by the same services as its API. Fly has documented hosting remote MCP servers on Machines, so this is a viable extension.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://www.fly.io\&sz=32)

Learn+1



But it should not be mandatory for the initial Machine deployment.

## **5. Proposed architecture decision**

**ADR — Dual-Surface Deployment Architecture**

Recommended

**Sprite deployment profile — Agent Workspace**

Exposes Miniapp Studio through an MCP server, using stdio by default. No user-facing UI or general-purpose public API. All authoritative operations delegate to the Machine-hosted control plane.

**Machine deployment profile — Control Plane**

Exposes the user-facing web UI and versioned HTTP API. Owns authoritative application state, tenancy, authorization, integrations, Automation execution, and evidence. Optional remote MCP is a later interface adapter.

**Invariant**

Both deployment profiles use the same domain contracts and authorization model. Deployment changes the presentation and transport surfaces, never the platform's business semantics or security guarantees.

I would incorporate this into the architecture as a foundational decision **before further S0/S1 implementation planning**. It affects the deployment topology, API boundaries, MCP design, identity model, authorization, and trust boundaries—not merely how we expose endpoints.

The key idea is: **Sprites are where agents work; Machines are where Miniapp Studio operates as a product.**


## prompt

The goal is to minimize the friction where Miniapp Studio interface with coding agents and Fly Sprites

## answer

That clarifies the architectural priority. We should optimize for **the least amount of setup and integration work between Miniapp Studio, coding agents, and Fly Sprites**—not simply maintain a clean separation of deployment interfaces.

I would refine the architecture accordingly.

## **1. One-click agent workspace, one authoritative Studio**

The user should experience something like this:

## **Miniapp Studio**

**1. Select project and coding agent**

Repository · Claude Code / Codex / OpenCode / Antigravity

**2. Launch agent workspace**

Studio automatically provisions or reuses a Fly Sprite, prepares the workspace, and configures the agent.

**3. Agent starts with its integrations ready**

Native Sprite tools + Miniapp Studio MCP + project-specific Skills and context.

**4. Agent works inside the Sprite**

Code, execute commands, test, checkpoint, inspect results, and interact with Studio.

**5. Studio receives and governs the result**

Task status, artifacts, test evidence, approvals, audit records, and deployment lifecycle.

The important thing is that the user should not manually configure multiple integrations every time a new Sprite or agent is launched.

## **2. Let Fly provide the infrastructure integration**

This is where I would deliberately avoid reinventing existing capabilities.

Fly already provides agent-specific integration packages and setup paths for Claude Code, Codex, OpenCode, Antigravity, and other agents. These include combinations of MCP, Skills, commands, hooks, and native plugins.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://fly.io\&sz=32)

Fly



Miniapp Studio should leverage these rather than reimplementing Fly's Sprite management tools.

The division should be:

| Responsibility                                 | Preferred implementation                   |
| ---------------------------------------------- | ------------------------------------------ |
| Create, inspect, checkpoint and manage Sprites | Fly APIs, SDK and native agent integration |
| Agent terminal and filesystem                  | Coding agent's native tools inside Sprite  |
| Access external developer APIs                 | Fly Sprites Connectors Gateway             |
| Discover project instructions and procedures   | Miniapp Studio Skills                      |
| Interact with Studio                           | Miniapp Studio MCP                         |
| Authoritative application state and governance | Miniapp Studio API on Machines             |

Fly's Connectors Gateway also keeps provider credentials outside the Sprite and injects them into authorized requests. That is precisely the kind of functionality we should reuse for agent workspace integrations.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://fly.io\&sz=32)

Fly+1



## **3. Miniapp Studio should provide a thin agent integration package**

I would build one Miniapp Studio agent integration package with:

- A local MCP server, preferably using `stdio` inside the Sprite.
- Agent-specific configuration adapters where necessary.
- Skills that explain how agents should work with Miniapp Studio.
- Optional commands and hooks for supported agents.
- A small authentication/bootstrap mechanism for connecting to the Machine-hosted API.

The MCP server should expose meaningful Studio operations, such as:

`studio.task.get`, `studio.task.update`, `studio.workspace.status`, `studio.artifact.submit`, `studio.evidence.report`, `studio.approval.request`.

These are examples, not a frozen tool schema.

It should not duplicate ordinary filesystem, shell, Git, or Fly Sprite tools that the agent already possesses.

MCP supports `stdio` specifically for clients that launch a server subprocess; Streamable HTTP is available for remote clients.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://github.com\&sz=32)

GitHub



## **4. Preserve the authority boundary**

There is one security principle I would not compromise to achieve convenience.

The coding agent must not receive a broad Miniapp Studio administrator token, Fly organization token, database credentials, or tenant provider credentials.

Instead, workspace bootstrap should establish a short-lived, revocable, workspace-scoped agent identity. Even when the agent can see its own token, that token must only authorize the operations granted to that agent.

Business Automations remain separately governed:

`Automation → Capability → Connector Adapter → Tenant Connection → F0 Broker → Provider`

Fly's Sprite connector grants are not substitutes for tenant Connections.

## **5. The resulting deployment model**

**Fly Machines**

Authoritative

**Miniapp Studio Control Plane**

User-facing UI · REST API · identity · authorization · tenancy · persistence · business runtime · evidence · integration management

**Fly Sprites**

Agent Workspace

**Agent Execution Environment**

Coding agent · local Miniapp Studio MCP bridge · Skills · Fly-native agent tools · workspace files · tests · checkpoints

One authoritative backend, multiple disposable or persistent agent workspaces, multiple supported coding agents.

## **6. The architecture decision I recommend**

I would amend Prompt 38's integration architecture with this governing principle:

> **Miniapp Studio must make coding agents first-class participants in its development and operation without forcing users to manage the integration complexity. Fly Sprites provide the agent execution environment and native infrastructure integrations. Miniapp Studio provides a lightweight, agent-native MCP interface that delegates to the authoritative Machine-hosted API. Workspace provisioning, agent configuration, Skills, permissions, and connectivity should be automated. The agent should be ready to work immediately after workspace launch.**

I would add one measurable acceptance criterion:

**From the Studio UI, a user can launch a selected supported coding agent inside a Fly Sprite, with its Miniapp Studio MCP tools, Skills, repository context, and permitted Fly integrations already configured—without manually editing MCP configuration or copying credentials.**

That is the experience we should optimize for.

My strongest recommendation: **don't deploy a second Miniapp Studio backend in every Sprite. Deploy a lightweight agent bridge there, and keep the actual Studio centralized on Fly Machines.** This achieves the separation you proposed while minimizing operational and integration friction.


## prompt

The other goal is to minimize the friction where Miniapp Studio interface with Fly Machines as UI server and enforcing security


## answer

That makes the architecture clearer. We have **two friction problems to solve**, and both should be addressed by the same control-plane design:

1. Make Miniapp Studio almost effortless to connect to coding agents running in Fly Sprites.
2. Make Miniapp Studio equally effortless to operate on Fly Machines, while centralizing authentication, authorization, tenant isolation, and security enforcement.

I would therefore make Fly Machines the **single authoritative Miniapp Studio control plane**, not merely its UI host.

## **1. Recommended architecture**

## **Miniapp Studio — Central Control Plane**

**Fly Sprites**

Agent workspaces

Coding agents · terminal · filesystem · Git · checkpoints · Fly-native tools

**Local Miniapp Studio MCP bridge**

stdio · Skills · scoped workspace identity

Authenticated HTTPS API calls

**Fly Machines**

Authoritative control plane

**User-facing UI**

**Versioned HTTP API**

**Webhook ingress**

**Security enforcement**

**One shared Go application/domain layer**

Identity · Authorization · Tenancy · Agent sessions · Skills · Automations · Connectors · Connections · Runs · Gates · Effects · Evidence

**Neon PostgreSQL + F0 Credential Broker**

**External providers and customer systems**

SaaS APIs · databases · business systems · event sources

The key is that Sprites do not host another complete Studio backend. They host agents and a small MCP bridge. Machines host the authoritative product and expose the interfaces needed by people, agents, providers, and external applications.

## **2. Make the Machine deployment simple**

I recommend a single Go application initially, served by Fly Machines:

| Route         | Consumer                     | Purpose                                      |
| ------------- | ---------------------------- | -------------------------------------------- |
| `/`           | Human users                  | Studio UI                                    |
| `/api/v1/*`   | UI, agents, external clients | Application API                              |
| `/webhooks/*` | External providers           | Verified event ingress                       |
| `/healthz`    | Fly health checks            | Minimal operational health                   |
| `/internal/*` | Trusted internal services    | Private operational interfaces, where needed |

This avoids maintaining separate UI and API deployments, separate authentication systems, or duplicate application logic.

The browser UI and MCP bridge are simply different clients of the same application services.

For the first version, I would use server-rendered Go UI and ordinary versioned HTTP APIs. Add another service only when a demonstrated operational or security requirement justifies it.

## **3. Security must be enforced at multiple layers**

This is the crucial distinction: **Fly Machines provide infrastructure and network security capabilities; Miniapp Studio must enforce application and business security itself.**

| Layer                  | Responsibility                                        |
| ---------------------- | ----------------------------------------------------- |
| Fly Proxy              | HTTPS termination, request routing, edge protection   |
| Fly private networking | Private service-to-service communication              |
| Authentication         | Verify human, agent, service, and provider identities |
| Authorization          | Check permissions for every operation                 |
| Tenant isolation       | Tenant-scoped access, RLS, ownership and delegation   |
| Runtime governance     | Capability policies, Gates, Effects, limits           |
| Credential protection  | F0 broker, short-lived leases, revocation             |
| Audit and Evidence     | Record consequential actions and outcomes             |

Fly's default 6PN provides encrypted private networking between applications in an organization. Flycast can expose services privately, without a public IP. But a service with a public IP and configured public services is exposed to the internet. Network placement therefore cannot replace application-level authentication and authorization.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://flyio-landing.fly.dev\&sz=32)

Fly Docs+2



I would enforce the following rules:

**Human users:** secure sessions using HTTP-only, Secure cookies, tenant-aware authorization, and CSRF protection.

**Coding agents:** distinct, short-lived, revocable agent identities, restricted to an authorized workspace and declared Studio tools.

**External applications:** scoped API credentials with explicit permissions and expiration.

**Webhook providers:** provider-specific signature verification over raw request bytes, followed by durable event persistence and asynchronous dispatch.

**Business integrations:** tenant-specific Connections and F0 broker leases. Never reuse a developer's or Fly organization's credentials as a tenant's business authorization.

An especially important point: assume code running inside a coding-agent Sprite can inspect its own filesystem and environment. Never put an owner-level token, Fly organization token, database credential, or tenant provider credential there. Any token the agent must use should be deliberately limited in authority and lifetime.

## **4. How Sprites securely communicate with Machines**

The intended interaction should be:

**Coding agent**

Claude Code / Codex / OpenCode

**Miniapp Studio MCP bridge**

Local tools and Skills, running in Sprite

**Agent identity and scoped authorization**

Short-lived token, workspace and operation scope

**Machine-hosted Studio API**

Authentication → authorization → domain services → audit

I would use authenticated HTTPS as the initial Sprite-to-Machine connection. Do not assume Sprites automatically participate in the same 6PN as Machines; verify that networking path before designing around private addresses.

For internal Machine-to-Machine communication, use Fly private networking where appropriate. Fly's `.internal` DNS and Flycast provide useful mechanisms for this.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://flyio-landing.fly.dev\&sz=32)

Fly Docs+1



## **5. Minimize operational friction too**

There are three things I would avoid:

- A separate authentication implementation for each coding agent.
- A separate backend or database connection for every Sprite.
- A separate UI, API, and security implementation that have to evolve independently.

Instead, Studio should provide a workspace bootstrap process that provisions or reuses a Sprite, installs/configures the selected agent, configures the MCP bridge and Skills, and establishes its scoped identity.

On the Machine side, one deployment should configure the HTTPS application, API, Fly secrets, networking, health checks, and database access.

There is one operational caveat: Fly Proxy autostop/autostart responds to incoming traffic, not arbitrary background work. Long-running workers and durable orchestration should therefore have an explicit lifecycle strategy rather than being hidden inside the UI server.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://flyio-landing.fly.dev\&sz=32)

Fly Docs+1



## **6. The decision I would add to the architecture**

Recommended architecture decision

**Centralized Control Plane, Distributed Agent Workspaces**

1. Miniapp Studio's authoritative application, security, and business logic runs on Fly Machines.
2. Machines expose the user-facing UI and versioned HTTP API; webhook ingress is part of the controlled API surface.
3. Fly Sprites host coding agents and a lightweight local Miniapp Studio MCP bridge.
4. Agents communicate with the authoritative control plane through scoped, authenticated interfaces.
5. The same domain services serve the UI, HTTP API, and MCP tools.
6. Fly infrastructure policies and Miniapp application authorization are independent, complementary security layers.
7. Tenant Connections and the F0 broker remain the exclusive foundation for governed business-provider credentials.

**My strongest recommendation:** optimize the architecture around one authoritative Machine-hosted control plane and many easily provisioned Sprite workspaces.

This gives us the simplest operational model: one product to secure, one application layer to maintain, multiple coding agents to support, and as many isolated development workspaces as needed.

It also preserves the larger vision: coding agents become first-class participants in building and operating Miniapp Studio without becoming privileged owners of the platform.


## PROMPT

I would treat this as a **Prompt 38 architectural addendum**, not a new implementation project. It directs the coding agent to incorporate the deployment decision into the existing implementation plan, including security, integration, and operational acceptance criteria.

# Prompt 38 Addendum — Centralized Control Plane and Low-Friction Agent Workspaces

## Objective

Refine the completed Prompt 38 RPA Platform Implementation Plan to establish a definitive deployment and integration architecture for Miniapp Studio across Fly.io Machines and Fly.io Sprites.

The primary goal is to minimize friction between:

1. Miniapp Studio and coding agents.
2. Miniapp Studio and Fly Sprites.
3. Miniapp Studio and Fly Machines.
4. Fly Machines and the external systems, APIs, and services used by the platform.

This is an architecture-planning assignment, not an implementation assignment.

Preserve the existing Prompt 38 vision, approved architecture, S0–S6 sequencing, work-package structure, and MVP boundaries. Do not restart Prompt 38 or create a competing implementation plan.

## 1. Governing Architecture Decision: Centralized Control Plane, Distributed Agent Workspaces

Adopt the following deployment model as the proposed governing architecture.

### A. Fly Machines — Authoritative Miniapp Studio Control Plane

Fly Machines host the actual Miniapp Studio application.

The Machine deployment exposes:

- User-facing web UI.
- Versioned HTTP API.
- Webhook ingress endpoints.
- Authentication and session management.
- Authorization and tenant isolation.
- Agent identity and workspace management.
- Automation management and execution.
- Capability and Connector management.
- Connection management and credential brokerage.
- Approval and Gate services.
- Effect management and Evidence persistence.
- Operational health and diagnostics.

These interfaces use the same Go application and domain services.

**Initial implementation preference:** one deployable Go application exposing the UI, HTTP API, and webhook endpoints. Do not introduce separate microservices or independent UI/API implementations without demonstrated operational or security justification.

Fly Machines remain authoritative for application state, identity, authorization, tenant context, business execution, and evidence.

### B. Fly Sprites — Coding-Agent Workspaces

Fly Sprites are isolated execution environments for coding agents.

Supported agents may include Claude Code, Codex, OpenCode, Antigravity, and other compatible agents.

A Sprite deployment exposes Miniapp Studio to its resident coding agents through a lightweight **Miniapp Studio MCP Bridge**.

The default interaction model is:

- MCP over local stdio when the agent and bridge run in the same Sprite.
- Authenticated Streamable HTTP only when a remote agent or remote client requires it.
- No user-facing Miniapp Studio UI inside the Sprite.
- No general-purpose public Miniapp Studio HTTP API hosted by the Sprite.
- No independent Miniapp Studio backend, database, or authoritative business state inside each Sprite.

The bridge delegates authorized operations to the Machine-hosted Miniapp Studio API over authenticated HTTPS.

The Sprite is an agent workspace, not another Studio control plane.

### C. Optional Future Remote MCP

Do not prohibit MCP exposure from Fly Machines permanently.

A future Machine deployment may expose a remote MCP endpoint for coding agents operating outside Fly.

This is an optional transport adapter and is not an MVP requirement. It must reuse the same application services and authorization policies as the existing API and local MCP bridge.

## 2. Minimize Agent Integration Friction

The user should not manually configure every coding agent, Sprite, MCP endpoint, Skill, or credential whenever a workspace is created.

Design an automated workspace lifecycle:

1. User selects a repository/project and coding-agent provider in Miniapp Studio.
2. Studio creates or reuses an appropriately configured Fly Sprite.
3. Studio prepares the repository/workspace.
4. Studio installs or configures the selected coding agent using its supported native integration mechanism.
5. Studio installs/configures the Miniapp Studio MCP Bridge.
6. Studio supplies the appropriate Skills and project-specific instructions.
7. Studio establishes a short-lived, workspace-scoped agent identity.
8. Studio verifies MCP connectivity, tool discovery, repository access, and required permissions.
9. The coding agent becomes ready to work.
10. Workspace status, agent status, connectivity, and execution evidence are visible through the Machine-hosted Studio UI.

Workspace creation and configuration must be idempotent and recoverable. Repeated provisioning must not create duplicate workspaces, credentials, or registrations.

Avoid reimplementing tools the coding agent already possesses natively, such as filesystem access, terminal execution, Git operations, and repository inspection.

Use Fly's native integrations where appropriate. Investigate existing agent packages, MCP configurations, Skills, plugins, hooks, CLI tooling, and SDK support.

Produce an agent compatibility matrix indicating:

- Agent provider.
- Native integration mechanism.
- MCP configuration method.
- Skill/configuration support.
- Authentication and permission behavior.
- Verified workspace bootstrap method.
- Known limitations.
- MVP support classification.

Do not assume that all coding agents share identical configuration or security behavior.

## 3. Miniapp Studio MCP Bridge

Design a thin adapter between coding agents and the Machine-hosted Studio control plane.

Responsibilities include:

- Exposing a curated collection of Studio-specific MCP tools.
- Discovering authorized project/workspace context.
- Retrieving approved Skills and project instructions.
- Reading and updating permitted task/workspace state.
- Submitting artifacts and implementation evidence.
- Reporting test results and execution outcomes.
- Requesting human approval when necessary.
- Querying permitted execution and diagnostic information.

The exact tool catalog must be derived from repository inspection and actual workflow requirements. Do not invent a large tool catalog merely because MCP supports it.

Existing framework MCP transport and contracts must be inspected and reused where appropriate.

The MCP bridge must not:

- Implement a second business-logic layer.
- Connect directly to the authoritative database.
- Retrieve raw tenant provider credentials.
- Bypass Machine-hosted authorization.
- Approve its own agent-proposed consequential actions.
- Grant itself Fly organization administration privileges.
- Execute arbitrary privileged actions merely because the agent requests them.

MCP tool descriptions are not security boundaries. Every operation must be authorized by the Machine-hosted service.

## 4. Unified Application and Authorization Architecture

The UI, HTTP API, and MCP bridge must be separate interface adapters over shared Go application/domain services.

Conceptually:

Browser UI ───────┐\
External API ─────┼──> Machine-hosted application services\
Sprite MCP Bridge ┘           |\
v\
Authentication and authorization\
|\
v\
Tenant-scoped domain operations\
|\
v\
Persistence / Broker / Runtime / Evidence

Do not duplicate authorization rules across transports.

For equivalent operations, HTTP API and MCP calls must produce equivalent authorization decisions.

MCP may expose a curated subset of API functionality, with tool-specific input/output schemas and permissions. It does not need to mirror every REST endpoint.

Define the identity and authorization model for:

- Human users.
- Coding-agent identities.
- Sprite/workspace identities.
- External service identities.
- Webhook/provider identities.
- Internal platform services.

An agent's authority must be explicitly bound to its workspace, project, task, and permitted operations. Tenant context must be derived from trusted server-side identity and registration data, not arbitrary claims supplied by the agent.

## 5. Credential and Trust Boundaries

The architecture must distinguish:

- Fly organization credentials.
- Fly infrastructure-management credentials.
- Sprite identity and workspace credentials.
- Coding-agent provider credentials.
- Miniapp Studio agent tokens.
- Tenant-owned business-provider credentials.
- Internal platform credentials.

No owner-level Fly token, database credential, or tenant provider credential may be supplied to a coding-agent Sprite.

Agent authentication should use a short-lived, revocable, narrowly scoped workspace identity. Its exact issuance, renewal, storage, validation, and revocation mechanism must be chosen from verified platform capabilities.

Assume an agent can inspect its own workspace and environment. A scoped agent token must therefore be safe to expose within that agent's trust boundary, with limited authority, expiration, and revocation. Do not pretend that environment variables or filesystem permissions hide a token from the resident agent.

The Machine-hosted services enforce all consequential authorization independently.

The established business integration path remains:

Automation → Capability → Connector Adapter → Tenant Connection → F0 Credential Broker → Provider.

Business effects and outcomes are governed by the existing Effect and Evidence mechanisms.

A developer agent's access to a provider through Fly Sprites Connectors does not authorize a business Automation to use that provider or account.

## 6. Fly Integration Responsibilities

Clearly distinguish four integration planes:

1. **Coding-agent integrations:** MCP, Skills, plugins, hooks, native agent integration packages.
2. **Fly infrastructure integrations:** Fly APIs, MCP, CLI, SDKs, Machine and Sprite lifecycle.
3. **Fly Sprites Connectors:** organization-managed external API credentials and per-Sprite access policies.
4. **Miniapp business integrations:** Go Connector Adapters, tenant Connections, F0 credential brokerage, and provider-specific execution.

Reuse Fly-native capabilities wherever doing so reduces complexity without compromising authority or isolation.

Do not build a second Fly infrastructure management system.

Do not treat Fly Sprites Connectors as a substitute for the Miniapp tenant Connection and Credential Broker model.

For every integration, document:

- Provider identity and connected account.
- Credential owner and sharing scope.
- Effective downstream account reach.
- Available permission restrictions.
- Potential provider-side control bypasses, including privileged database credentials that bypass RLS.
- Tenant and account isolation guarantees.
- Allowed execution environments.
- Risk classification.
- Revocation and incident response behavior.

Connector access does not imply tenant isolation.

## 7. Machine Deployment and Security Architecture

The initial Machine-hosted application should expose conceptual endpoint groups for:

- User-facing UI.
- Versioned application API.
- Webhook ingress.
- Health/readiness.
- Restricted operational interfaces.

Concrete URL paths and transport schemas remain subject to the appropriate implementation specifications.

Assess the simplest suitable Fly deployment topology. Prefer one application and shared Go services before introducing multiple services or process groups.

Address:

- Fly Proxy and HTTPS behavior.
- Public versus private service exposure.
- Fly private networking and Flycast where appropriate.
- Machine autostop/autostart.
- Health checks and readiness.
- Cold-start and concurrency behavior.
- Persistent state and Neon connectivity.
- Webhook delivery reliability.
- Worker lifecycle and background processing.
- Deployment, rollback, and secret management.

**Important:** do not assume Fly Sprites and Fly Machines share a 6PN/private-network identity or can reach each other through `.internal` DNS automatically. Verify the actual supported Sprite-to-Machine connectivity path. Authenticated outbound HTTPS is the baseline to evaluate; private connectivity may be adopted only if the supported topology is demonstrated.

Do not allow network placement to replace application authentication and authorization.

The existing F0 foundation remains authoritative for identity, tenancy, secrets, broker, and persistence. Do not create parallel security mechanisms.

## 8. Operational Experience and Minimum Friction

Design the end-to-end experience from the user's perspective.

From Studio, the user should be able to:

- Select or create a project.
- Select a coding agent.
- Launch or resume an isolated Sprite workspace.
- Observe workspace provisioning and connectivity.
- Inspect agent/tool availability and permissions.
- See current task, execution, and test status.
- Inspect artifacts and Evidence.
- Stop or revoke a workspace.
- Reconnect or recreate a failed workspace without losing authoritative Studio state.

The user should not need to manually copy broad credentials, edit MCP JSON configuration, or independently configure every provider integration.

Prefer automated, repeatable bootstrap and reconciliation over manual operational rituals.

Preserve a clean distinction between:

- Workspace state stored locally in a Sprite.
- Authoritative Studio state stored in the Machine-hosted control plane and Neon.
- Agent working files and checkpoints.
- Submitted artifacts and verified Evidence.

## 9. Mandatory Acceptance Scenarios

Add explicit acceptance scenarios and tests.

1. A user launches a selected coding agent from Studio and receives a ready Fly Sprite without manual MCP configuration.
2. The agent discovers the expected Miniapp Studio MCP tools through local stdio.
3. The agent can perform an authorized Studio operation through the Machine API.
4. The same operation through HTTP and MCP uses the same application services and produces equivalent authorization outcomes.
5. An agent cannot access another workspace, tenant, or project outside its grants.
6. Expired or revoked agent credentials fail closed.
7. The agent cannot retrieve raw owner, Fly organization, database, or tenant provider credentials.
8. The agent cannot approve its own consequential proposal.
9. A Sprite cannot connect directly to the authoritative database using platform credentials.
10. Native Fly infrastructure tools and Miniapp Studio MCP tools have distinct authority boundaries.
11. Fly Sprites Connector access does not imply authorization for Miniapp business operations.
12. A tenant Automation invokes a business Capability using its own Connection and F0 broker lease, with Effect and Evidence records.
13. Restarting or replacing a Sprite does not destroy authoritative task, tenant, or project state.
14. A Machine restart does not invalidate valid workspace state or leave the control plane inconsistent.
15. No public MCP listener or duplicate Studio backend is exposed from the Sprite by default.
16. Revoking a workspace immediately prevents new authorized Studio operations, subject to explicitly documented in-flight operation semantics.

Add failure-injection and cross-tenant negative tests where applicable.

## 10. MVP Classification and Roadmap Impact

For every proposed feature, classify it using Prompt 38's existing MVP classification system.

Distinguish:

- Architecture decisions that must be frozen at S1/R0.
- Minimum Machine UI/API and application security foundations.
- Minimum Sprite MCP bridge needed for coding-agent interoperability.
- Workspace bootstrap capabilities required for the MVP.
- Optional agent-specific integrations.
- Optional remote MCP.
- Full workspace fleet management and advanced orchestration.
- Enterprise policy and administration features.

Do not automatically add the full workspace lifecycle, every agent provider, or all Fly infrastructure tooling to the W1 critical path.

Preserve the existing Roadmap A B0–B5 dependency rules and the S0–S6 sequencing. Any new dependency must be justified by a concrete MVP or security requirement.

The architecture decision must not delay F0 baseline verification or the Increment 4 audit.

## 11. Required Deliverable Updates

Amend the existing:

- `plans/rpa-platform-implementation-plan.md`
- `plans/rpa-platform-consolidated-review.md`, only where the new decision changes finding dispositions or introduces a necessary new finding.

Update relevant sections concerning:

- Architecture and deployment topology.
- Integration architecture.
- Agent-step and identity contracts.
- API responsibilities.
- Security and trust boundaries.
- Work packages and dependencies.
- MVP definition and scope.
- Roadmap A/B mapping.
- Acceptance tests.
- Traceability matrix.
- TODO and owner-decision registers.
- Risks and operational assumptions.

Add a clearly named architecture decision section: **Centralized Control Plane, Distributed Agent Workspaces**.

Do not create another competing grand-vision document or restart the entire Prompt 38 process.

## 12. Research and Evidence Requirements

Inspect the actual Miniapp Studio and Miniapp framework repositories before making reuse claims.

Inspect existing:

- MCP transport and tool registration.
- HTTP transport and server.
- Authentication and session implementation.
- Authorization and tenant scoping.
- F0 secrets and Credential Broker.
- Fly API/SDK adapters.
- Sprite provisioning and workspace management.
- Roadmap A/B implementation surfaces.
- Taskfiles and deployment configuration.

Verify current official Fly documentation for:

- Fly Machines APIs and networking.
- Fly Proxy and autostop/autostart.
- Sprites APIs and lifecycle.
- Sprites connector gateway.
- Coding-agent integrations and configuration.
- MCP transport compatibility.
- Fly private networking and Sprite-to-Machine connectivity.

Do not infer that a feature exists from a package dependency, empty directory, plan, or documentation claim. Distinguish implemented, tested, demonstrated, planned, and unverified.

Use current API versions and record the verification date. Do not make critical architecture decisions using stale connector API assumptions.

## 13. Final Adversarial Review

Challenge the proposed architecture against these failure modes:

- Duplicate application logic between Machine API and Sprite MCP.
- Multiple incompatible identity or authorization systems.
- Overprivileged agent tokens.
- Raw credentials exposed to coding agents.
- Confusion between Fly infrastructure permissions and business permissions.
- Implicit tenant sharing through Fly organization connectors.
- Sprite-to-Machine network assumptions that are not actually supported.
- Excessive microservice and deployment complexity.
- Agent-specific configuration drift.
- Lost task or Evidence state when a Sprite is replaced.
- Machine scale-to-zero behavior breaking long-running work.
- MCP transport or tool changes breaking agent compatibility.
- A second workflow engine or database access path introduced accidentally.

Resolve structural contradictions in the implementation plan. Record rejected alternatives and rationale.

## 14. Execution Boundaries

This assignment is planning-only.

- No Go implementation.
- No schema or migration changes.
- No Fly provisioning or configuration changes.
- No secrets or credential enrollment.
- No live service changes.
- No commits or pushes.
- Preserve all uncommitted and third-party work.
- Do not overwrite or discard existing artifacts.
- Modify only the permitted Prompt 38 planning deliverables.

## 15. Definition of Done

The architecture is ready when:

1. Machines and Sprites have unambiguous, non-overlapping responsibilities.
2. The Sprite MCP bridge and Machine API/UI share one authoritative application/domain layer.
3. Coding agents can be launched and configured with minimal manual intervention.
4. Agent identities and permissions are scoped, independently revocable, and enforced by Machines.
5. Fly infrastructure tools, Sprite Connectors, and Miniapp business Connectors have distinct security contracts.
6. The network and deployment assumptions are supported by current evidence.
7. Every mandatory acceptance scenario maps to a work package or explicit TODO.
8. Existing S0–S6 sequencing remains coherent.
9. No structural blocker remains unresolved for the architecture freeze.

Deliver a concise decision summary, updated sections, change log, source/repository evidence, unresolved risks, and final verdict.

The desired outcome is one authoritative Miniapp Studio control plane on Fly Machines, with easily provisioned and replaceable agent workspaces on Fly Sprites.

**Optimize for developer experience and minimum integration friction without weakening security or introducing duplicate systems.**

**My recommendation:** run this as a planning amendment before S1/R0 is frozen. It should settle the Machine/Sprite boundary now, so later implementation agents don't independently invent different MCP, API, authentication, and workspace-provisioning architectures.

## Prompt

I think we miss the critical workflow in the prompt 38 how coding agents drive Miniapp Studio via CLI in addition to MCP, the CLI interface is how coding agents operate the Studio regardless if the Studio is on local device or Fly sprites, make sense?


## answer

Yes. This is a significant architectural omission, not just another integration detail. **The Miniapp Studio CLI should be a first-class, agent-facing interface alongside MCP.** In fact, I would make the CLI the canonical operational interface for coding agents, with MCP as a complementary interface.

The distinction matters:

- **CLI:** How a coding agent operates Miniapp Studio through its normal shell and terminal tools. It should support deterministic, scriptable workflows and work whether the agent runs on a developer's machine or inside a Fly Sprite.
- **MCP:** How an agent discovers and invokes Studio tools through its native MCP integration. Useful for tool-oriented interaction, but not a prerequisite for operating Studio.
- **HTTP API:** The versioned interface through which the CLI and MCP adapters communicate with the authoritative Studio services when operating remotely.
- **Web UI:** The human-facing interface for managing, inspecting, and authorizing work.

All four should converge on the same domain/application services and authorization rules. We must not build four separate implementations of Studio behavior.

## **The workflow we are missing**

The intended experience should look like this:

**Coding agent**

Claude Code · Codex · OpenCode · Antigravity

**Studio CLI**

Primary operational interface

Shell commands, structured output, scripts, validation, lifecycle operations

**Studio MCP**

Complementary tool interface

Native agent tool discovery and invocation

**Shared Studio API and application services**

One authorization model · One source of truth · One implementation of business rules

**Miniapp Studio Control Plane**

Local deployment or Fly Machines — authoritative state, governance, execution and evidence

The CLI is installed alongside the coding agent. Its location does not determine where Studio runs:

- **Local Studio:** CLI communicates with the local Studio instance.
- **Fly-hosted Studio:** CLI communicates with the authenticated remote Studio API.
- **Agent inside a Fly Sprite:** Same CLI, same commands, same contracts; authenticated remote communication to the Control Plane.

That means we should not make the CLI a Fly-specific tool, nor confuse it with `flyctl`. `flyctl` manages Fly infrastructure; the Studio CLI manages Miniapp Studio.

## **What the CLI should enable**

At a minimum, agents should be able to:

1. Inspect Studio status, current identity, tenant, project and workspace.
2. Discover registered Miniapps, Capabilities, Connectors and available Skills.
3. Create, inspect, modify and validate Automation definitions.
4. Resolve capability versions and inspect compatibility.
5. Generate deterministic plans and diffs before activation.
6. Submit proposed changes and approval requests without approving their own effectful actions.
7. Execute authorized development and test workflows.
8. Inspect Runs, Step Executions, Effects, Evidence and failures.
9. Bootstrap or attach an agent workspace without exposing privileged credentials.

The CLI should provide stable machine-readable output (especially JSON), predictable exit codes, non-interactive operation, explicit confirmation behavior, and safe credential handling. It must not become a backdoor around Studio authorization.

## **What this changes in the approved amendment plan**

The uploaded eight-step plan currently freezes the Sprite profile around an MCP bridge and makes MCP configuration a focus of the agent compatibility matrix. It does not explicitly establish the Studio CLI as an interface.&#x20;

prompt38_addendum_plan.md

prompt38_addendum_plan.md



I recommend amending it as follows:

| Plan area                   | Required amendment                                                                                                       |
| --------------------------- | ------------------------------------------------------------------------------------------------------------------------ |
| Step 2 — Reuse audit        | Audit existing CLI commands, command frameworks, configuration and authentication surfaces before proposing a new CLI.   |
| Step 4 — Decision           | Freeze CLI as a first-class agent-facing interface, MCP as complementary, and API as the shared remote contract.         |
| Step 5 — Propagation        | Include CLI in topology, API, identity, authorization, security, packages, dependencies, MVP scope and acceptance tests. |
| Step 6 — Compatibility      | Evaluate each agent's shell/CLI invocation and MCP support separately.                                                   |
| Step 7 — Adversarial review | Test CLI/API/MCP behavior parity, token exposure, command injection, output stability and authorization bypass.          |
| Step 8 — Delivery           | Include executable CLI workflow evidence, not merely a documented CLI design.                                            |

I would also amend the transport-independence invariant to:

**UI, CLI, MCP and HTTP API are replaceable interface adapters over shared Studio application services. They must enforce equivalent authorization and governance; none owns independent business logic or authoritative state.**

One important qualification: CLI and MCP need not expose identical interaction styles or every low-level operation. They must, however, reach the same authorized use cases without bypassing policy.

**My recommendation:** amend Prompt 38 before execution proceeds. Treat CLI as a core part of the agent integration architecture, not as a later convenience feature. This is essential to the low-friction experience you are aiming for, and it does not require delaying W1 or creating a second backend.

## prompt

add brief prompt that security should be first class across all operations at any stage among Miniapp Studio, Fly Sprites, Fly Machines and coding agents

## answer

### Security-First Requirement — All Operations and Trust Boundaries

Treat security as a first-class, cross-cutting architectural requirement across **every operation and lifecycle stage** involving Miniapp Studio, Fly Sprites, Fly Machines, and coding agents—not as a separate feature or a final hardening phase.

Audit and enforce security from workspace provisioning and agent bootstrap through authentication, authorization, development, API/CLI/MCP interactions, deployment, execution, credential access, inter-service communication, evidence handling, revocation, recovery, and teardown. Apply least privilege, explicit trust boundaries, tenant isolation, scoped and revocable identities, secure secret handling, authenticated communication, input/output validation, auditable actions, and fail-closed behavior consistently.

No component, interface, infrastructure gateway, agent, or execution environment may inherit authority merely because it is inside the same Fly organization, Sprite, Machine, workspace, or tenant. Verify that security policies cannot be bypassed through an alternate interface or execution path. Require concrete negative tests, failure-injection tests, and cross-tenant isolation tests for material security boundaries.

Propagate this requirement through the architecture decision, CLI/MCP/API/UI contracts, identity and credential model, deployment topology, work packages, acceptance criteria, compatibility matrix, and adversarial review. Identify residual risks explicitly; never treat an undocumented assumption as a security guarantee.