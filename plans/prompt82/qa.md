## question

while we are at it trying to enforce like the Rust philosophy, is the prompt all encompassing such that it covers the entire lifecycle of the process from start to shutdown where the necessary guardrails should be hard or impossible to miss like in Rust philosophy (although of course this is Go)? For example, when generating code as AI agent, it should follow the credentials security of Fly Connectors paradigm. How does Studio know and enforce all of that? Plus, how do we know that AI agents will be deployed to Fly Sprites and not to Fly Machines? I want this prompt to cover all aspects that we might have missed here and I want to take advantage of this at this stage now

## answer

Yes. I think this is precisely the right stage to address this. The earlier Prompt 3 was strong on execution isolation, Effect semantics, and admission, but it did not sufficiently specify the complete security lifecycle of an AI coding agent.

I've expanded it into a substantially broader architectural planning directive.

Revised prompt ready

Prompt 3 · Whole-lifecycle edition

**Download the complete revised prompt3.md⁠**

Approximately 12,700 words · 100 design questions · Complete Markdown file

## **1. The critical architectural distinction**

I made the placement requirements explicit:

**Fly Machines**

Trusted authority

Studio Control Plane, Agent Gateway/coordinator, trusted provisioner, durable workers, River and DBOS coordination.

Never execute the coding agent, its tools, or generated code here.

**Fly Builder Sprites**

Required agent placement

Actual AI coding-agent runner, workspace, agent-controlled tools and development environment. Dedicated to an application workspace.

**Fly Execution Sprites**

Isolated execution of potentially hostile generated code, builds, tests and evaluations. Fresh per-task environments by default, without Builder Connector privileges.

**Deployed Miniapp Runtime**

Requires architecture reconciliation

The existing guidelines say Runtime Sprite, whereas Roadmap 3 specifies a per-application Machine/runtime boundary. The prompt explicitly requires resolving this conflict rather than silently choosing one.

Most importantly, **there is no fallback to Machines when Sprite provisioning or execution fails.**

## **2. Fly Connectors security**

I incorporated the actual Fly Connector model rather than treating it as just another secrets manager.

Fly documents that Connector credentials stay in its control plane and are injected through its API proxy, rather than being placed inside the Sprite. Access defaults to deny, with Sprite selection and endpoint path restrictions.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://fly.io\&sz=32)

Fly+1



However, an important distinction remains:

**Hiding credentials does not remove the authority those credentials represent.**

An agent can still invoke permitted API operations and read returned data.

The revised prompt therefore requires:

- Default-deny Connector permissions.
- Explicit per-Sprite authorization.
- Least-privilege underlying OAuth/API scopes.
- Endpoint restrictions and network-egress restrictions.
- No customer production credentials in Builder Sprites.
- No Fly Machines Connector or broad Fly infrastructure-management access for ordinary coding agents.
- Explicit expiry, revocation, audit, and incident-response contracts.

I specifically addressed the Fly Machines Connector, which can expose an organization-scoped token, and the potentially powerful permissions available through Fly MCP.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://fly.io\&sz=32)

Fly+1



The intended separation is:

| Credential category                      | Where authority belongs                  |
| ---------------------------------------- | ---------------------------------------- |
| Model-provider API credentials           | Fly Connector                            |
| GitHub development access                | Narrowly scoped Fly Connector            |
| Customer CRM/payment/payroll credentials | Studio Connections and Credential Broker |
| Miniapp database credentials             | Application runtime identity and DB role |
| Fly infrastructure credentials           | Trusted Studio provisioner/deployer      |
| Agent callback authority                 | Short-lived, single-purpose capability   |

## **3. Full lifecycle now covered**

The prompt now requires the planning agent to trace the entire process:

1. **Human request and authorization**

   Establish identity, tenant, application, scope, and approval.
2. **Policy and Skill discovery**

   Supply the correct versioned instructions and independently enforce them.
3. **Sprite provisioning**

   Establish the actual resource identity, workspace binding, isolation and network restrictions.
4. **Agent startup and execution**

   Verify identity, connectors, tool permissions, deadlines, and process supervision.
5. **Code generation and validation**

   Enforce Go/Miniapp framework contracts and isolate generated-code execution.
6. **Build and admission**

   Establish immutable artifacts, provenance, independent policy verification and evidence.
7. **Deployment and activation**

   Enforce target placement, credentials, approval and runtime compatibility.
8. **Runtime operation**

   Govern durable effects, authorization, secrets, resource limits, observability and recovery.
9. **Cancellation, revocation and shutdown**

   Fence execution, revoke grants, drain workers, terminate processes, clean resources and reconcile failures.

## **4. How Studio actually enforces this**

This is probably the most important addition.

I added requirements that Studio must independently know and verify:

**Who is executing?** Its authoritative agent identity and workspace binding.

**Where is it executing?** The actual Fly Sprite resource identity returned by the provider, not the agent's own assertion.

**What can it access?** The server-authorized Connector and capability grants.

**What can it execute?** The workload-class restrictions and approved tool/execution boundaries.

**What can it deploy?** Only the immutable artifact that passed independent admission.

**What happens when something goes wrong?** Explicit cancellation, fencing, revocation, cleanup and reconciliation.

The plan must include negative tests that attempt to deploy an AgentRunner to a Machine, give it unauthorized Connector access, bypass network restrictions, and resume execution using stale authority.

## **5. Additional design issues deliberately exposed**

There are three particularly important issues I don't want the implementation agent to overlook:

1\. **Persistent Builder versus ephemeral Execution Sprite:** A generated-code subprocess may inherit access to the same Sprite-scoped Fly Connectors available to the agent. Process separation alone does not remove that authority.

2\. **Remote Sprite versus local PG18:** A remote Builder Sprite cannot simply connect to Docker's local database. The architecture needs a safe validation mechanism without exposing PostgreSQL or copying credentials into the Sprite.

3\. **Runtime Sprite versus Machine:** The existing documents conflict on where approved Miniapps execute. This now requires an explicit architectural decision before the relevant deployment work is considered ready.

## **My recommendation**

Use this revised Prompt 3 before authorizing implementation planning.

The goal should not merely be to add more security checks. It should be to establish a system where:

- The agent cannot select its own execution authority.
- Unsafe operations are unavailable through supported APIs.
- Admission rejects known violations independently of the agent.
- Runtime boundaries prevent privilege expansion.
- Credentials remain outside untrusted execution environments.
- Every lifecycle transition has an authority, invariant, and recovery path.

That is the closest practical equivalent to the Rust philosophy in a Go platform.

**The key principle: Do not rely on AI agents remembering security rules. Design Miniapp Studio so that the platform enforces those rules regardless of what the AI agent generates or attempts to do.**


## question

let us vastly simplify the Miniapp Studio, from now on remove all code pertaining to builder, remote sprite and anything like that, I want Miniapp Studio to be a framework only that coding agents can reference for primitives and enforcement guidelines as to what constitutes a durable robust miniapp, confirm that you got this, also the assumption is that development should test first locally using the last 2 versions of Postgres (18 and 19 for now), also the overall paradigm that we are trying to emulate is Dapr so Studio should copy its paradigms where applicable but Studio is absolutely exclusive to Fly.io PaaS only (Sprites and Machines and whatever future infra they may offer), with Dapr paradigm I want you to nail down the 12-Factor App pattern including the configuration aspect, ask if you need to clarify anything before generating the plan and prompt


## answer

Yes. I understand, and this is a significant simplification of Miniapp Studio's product direction. We should treat it as a new architectural baseline, not another incremental revision of the previous Builder/Studio architecture.

## **What I understand as the new direction**

### **1. Miniapp Studio becomes a framework, not a platform for hosting coding agents**

Remove the Builder, remote coding-agent workspaces, Agent Gateway orchestration, remote development environments, and related control-plane functionality.

Miniapp Studio should provide:

- Go framework primitives and APIs.
- Durable execution and workflow integration.
- Security and authorization primitives.
- Credential and secrets management patterns.
- Resiliency, retries, idempotency and recovery.
- Lifecycle and resource-management contracts.
- Static enforcement, admission checks and conformance tests.
- Agent Skills, architecture guidelines and code-generation conventions.

Coding agents use these facilities when developing Miniapps. They should not need to interact with a separate Studio platform to obtain them.

### **2. Local-first, test-first development**

**Local Docker database test matrix**

# **PG18**

**PostgreSQL 18**

Required

# **PG19**

**PostgreSQL 19**

Required

Both versions must independently pass the applicable local integration and compatibility suites.

Container ownership, image pinning, cleanup, reconciliation, zero-CLI, Taskfile-first and evidence-backed todo tracking remain mandatory.

### **3. Dapr-inspired architecture, Fly.io-exclusive infrastructure**

[Overview | Dapr Docs](https://images.openai.com/static-rsc-4/Eo6QrB9Ic-UKf_ucQs8qFhU751GQf2K-3Y8sieaqdOwKA79fF6d2TgJeinAeIaZZRnro2rpDZZwi7BFGXPZaNP1kGpWOxW_5ds0RGYnIA9D4vfSmnX0Wt1esMh22k2_Id_lTFDDmO-ynGb2evzoIpHC4VlVEA-kuzSY59GiIYnU?purpose=inline)

[docs.dapr.io](https://docs.dapr.io/concepts/overview/?utm_source=chatgpt.com)

Use Dapr as the architectural reference, adopting its useful paradigms without blindly reproducing its implementation.

Miniapp Studio must remain exclusively tied to Fly.io infrastructure.

That means no Kubernetes, AWS, GCP, Azure, or generic multi-cloud abstraction.

The framework should understand Fly's infrastructure primitives and expose useful provider-neutral application APIs where that improves developer experience, while keeping the actual infrastructure adapters Fly-specific.

### **4. Make 12-Factor App a first-class architectural contract**

This must be comprehensive, not just a statement that configuration comes from environment variables.

In particular, configuration must specify:

- Externalized configuration, never embedded environment-specific settings in binaries.
- Environment-variable and configuration precedence.
- Configuration schema, types, validation and required values.
- Secrets separated from ordinary configuration.
- Fail-closed behavior for missing or invalid configuration.
- Development, test, preview and production configuration profiles.
- Configuration versioning and provenance.
- Runtime configuration changes, reload and restart semantics.
- Secret rotation and revocation.
- Build, release and run separation.

All 12 factors should have corresponding framework guidance, enforcement mechanisms and conformance tests.

## **One architectural clarification before I generate the new plan and prompt**

There is one important ambiguity concerning Fly Sprites.

My current interpretation is:

- **Remove Fly Sprites as coding-agent/Builder workspaces entirely.**
- Retain Fly Sprites as an optional execution target for generated Miniapp workloads.
- Retain Fly Machines for durable Miniapp workloads and services.
- No Studio-managed coding agents, remote Builder environments or agent-hosting control plane.

Is that the intended end state?

This distinction determines which existing code and architectural contracts should be retained, redesigned or removed. I would rather settle it now than let an implementation planner make the wrong architectural assumption.