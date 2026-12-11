# Agent-Driven Miniapp Development and Delivery Protocol

**Document ID:** AMDP-001  
**Version:** 0.2 (v0.2.0 G0-08 reconciliation: hosted control plane, MCP transport, and Builder/Agent-Gateway premises retired; framework + two-role posture)  
**Status:** Proposed — for architectural adoption  
**Scope:** Miniapp Studio framework, coding agents, CLI, typed SDK, Skills, admission, local development, and environment promotion

## 1. Purpose

Define a standard protocol through which a coding agent can use Miniapp Studio to discover, create, implement, validate, dry-run, test, deploy, and promote Miniapp-based applications.

The goal is to make Miniapp Studio easy for coding agents to operate without requiring them to understand its internal implementation, infrastructure topology, database schema, authentication mechanics, or provider-specific integrations.

The agent should describe the intended outcome. Miniapp Studio should orchestrate the process, enforce policy, resolve dependencies, manage environments, and provide actionable feedback.

This protocol governs the **authoring, validation, and delivery lifecycle**. It does not introduce another business-process primitive or replace the existing Capability, Connector, Connection, Effect, grants/broker, and Evidence architecture.

## 2. Governing architecture

Four agent-facing surfaces expose one Miniapp Studio framework.
There is no hosted Studio backend: the framework is libraries,
contracts, checks, and operator tooling — authority lives in each
Miniapp's Role 2b Core plus explicit owner processes.

| Surface | Responsibility |
|---|---|
| Studio CLI | Canonical operational interface for coding agents; deterministic, scriptable, location-independent |
| Typed SDK | Authoring surface for Miniapp operations (Query/Command/Job/Batch/Flow) with registration and site contracts |
| Skills | Versioned teaching catalog (correct use, never enforcement authority) |
| Admission + diagnostics | Static/derived-contract verification with actionable remediation |

All agent-facing surfaces must agree on the same contracts,
policies, and evidence; none may bypass a restriction imposed
through another.

No interface may bypass another interface's security or governance requirements.

### 2.1 Location independence

Three locations must remain independent:

1. **Agent location:** the coding agent's own environment (developer machine or sandbox). External coding agents are not deployed Miniapp roles.
2. **Miniapp target:** local/Docker development, Fly Machine (Role 2b authority + durable Core), or dedicated Fly Sprite (Role 2a conversational runtime).
3. **Execution environment:** local, preview, staging, or production.

The Studio CLI operates regardless of these locations. It selects the appropriate target from explicit configuration and authorization.

A Fly Sprite hosts exactly one Miniapp's Role 2a runtime within its trust boundary. It is not an agent workspace, not a coding environment, and acquires no business authority beyond its scoped Core interfaces.

Each Miniapp's Role 2b Core remains authoritative for identity, authorization, Miniapp registration, capability availability, deployments, approvals, and evidence — never the framework, never Role 2a output.

## 3. Domain boundaries

The protocol must preserve these distinctions:

- **Miniapp:** Versioned Go executable unit exposing typed, versioned Capabilities.
- **Capability:** A declared business or technical operation exposed by a Miniapp.
- **Connector:** Provider-specific implementation behind a provider-neutral Capability.
- **Connection:** Tenant-owned provider authorization and credential context.
- **Automation:** Declarative business-process definition that composes Capabilities and governed execution steps.
- **Development workflow:** The lifecycle used to author, validate, package, and deliver a Miniapp.
- **Deployment:** Installation of a specific immutable Miniapp artifact into an authorized environment.
- **Activation:** Authorization to make a particular Automation or capability available for actual use.

Creating a Miniapp does not automatically create an Automation, authorize an external effect, or activate a production business process.

The development workflow is a protocol over existing platform concepts, not a new runtime semantic abstraction.

## 4. Canonical agent workflow

The Studio should offer one coherent workflow with the following stages.

### Stage 1 — Connect and establish context

The agent establishes an authenticated Studio session and discovers:

- Studio endpoint and version.
- Current agent identity and authorization scope.
- Tenant and project context.
- Available workspaces and environments.
- Supported Miniapp templates and development capabilities.
- Available CLI operations, SDK contracts, and Skills.

The agent must not guess the tenant, project, or target environment.

Missing permissions or ambiguous context must produce a clear blocker rather than silently selecting a privileged default.

### Stage 2 — Discover

The agent asks Studio what it can build and what constraints apply.

Discovery should expose:

- Miniapp templates and scaffolding options.
- Capability contracts and versions.
- Supported Connector and Connection requirements.
- Required permissions and effect classifications.
- Runtime and deployment profiles.
- Available validation and test suites.
- Environment policies and promotion requirements.

Discovery must distinguish an advertised capability from one that is installed, attested, available, and authorized for the current tenant and environment.

### Stage 3 — Create and scaffold

The agent requests a new Miniapp using an approved template or an existing project.

Studio should provide:

- Repository or workspace initialization instructions.
- Required Go module and dependency conventions.
- Frozen Capability contracts.
- Required interface and metadata templates.
- Local test configuration.
- Standard validation commands.
- Relevant Skills and development instructions.

The agent remains responsible for implementing the Miniapp's code. Studio provides the contract, scaffold, and development context.

The agent should not need to manually construct internal Studio database records or understand deployment infrastructure.

### Stage 4 — Implement

The agent implements the Miniapp using its ordinary coding tools.

Studio should expose the required development context and validation operations without duplicating the coding agent's terminal, filesystem, Git, or editor functionality.

The agent may request contract documentation, examples, test fixtures, and validation feedback.

The agent must not receive owner-level Fly credentials, database credentials, raw tenant provider credentials, or unrestricted Miniapp Core access.

### Stage 5 — Validate locally

Before packaging or deployment, the agent requests validation.

The standard validation pipeline should cover:

1. Formatting and static analysis.
2. Go build and dependency checks.
3. Unit tests.
4. Capability contract conformance.
5. Version and compatibility checks.
6. Required security and policy checks.
7. Integration tests using mocks or approved local test dependencies.

Validation results must be structured and attributable to the tested source revision.

A failed validation must identify the failure, affected contract or package, and actionable remediation. The agent should not need to infer internal Studio implementation details.

### Stage 6 — Package an immutable artifact

On successful validation, Studio creates or coordinates creation of a reproducible Miniapp artifact.

The artifact should identify:

- Source revision.
- Miniapp identity and version.
- Build toolchain and dependencies.
- Capability declarations and exact version pins.
- Build and validation evidence.
- Artifact digest.
- Applicable attestations and compatibility information.

Artifacts are immutable. Rebuilding changed source produces a new artifact identity or digest.

An Automation or deployment must never silently resolve a floating `latest` version or substitute a different artifact.

### Stage 7 — Dry-run

The agent requests a dry-run against a specified target environment.

A dry-run must:

- Resolve the target environment and its policies.
- Verify required permissions and dependencies.
- Validate capability and version compatibility.
- Resolve required Connections without exposing credentials.
- Inspect effect declarations and applicable Gates.
- Produce an execution plan.
- Identify expected effects, evidence, blockers, and risks.
- Simulate execution where supported.

**A dry-run must not perform real external writes or irreversible business effects.**

A dry-run is not the same as an integration test against a provider sandbox. Provider sandbox tests may create test records or other sandbox mutations, but they must use separately authorized sandbox Connections and be explicitly classified as sandbox tests.

Dry-run results should clearly state which checks were simulated, which were actually executed, and which remain unverified.

### Stage 8 — Deploy and test in applicable environments

The protocol recognizes four environment classes.

| Environment | Purpose | Required boundary |
|---|---|---|
| Local | Developer testing and rapid iteration | Local configuration, mocks, or explicitly authorized test dependencies |
| Preview | Temporary validation of a proposed artifact | Isolated environment, tenant scope, and sandbox credentials |
| Staging | Persistent pre-production verification | Production-like configuration with non-production credentials and controlled access |
| Production | Actual authorized use | Explicit production policy, live Connections, approval requirements, and operational safeguards |

Not every Miniapp or tenant necessarily requires every environment. Studio resolves applicable environments based on policy and deployment profile.

The same artifact should be promoted between environments. Configuration and Connection bindings may differ, but the artifact must not be silently rebuilt or modified during promotion.

A production deployment is distinct from production activation of an Automation.

### Stage 9 — Verify Capability availability

After a successful deployment and required verification, the Miniapp's declared Capabilities are verified against the supported catalog (descriptors derive from code; no runtime registry — availability is declared intent plus live grants, never a separate registry write).

A Capability must not become available for invocation merely because its code compiled or its artifact was deployed.

Availability requires the applicable registration, compatibility, attestation, policy, and authorization checks.

Automation definitions may then reference the exact authorized Capability versions.

### Stage 10 — Promote and activate

The agent may prepare a promotion request and present its supporting evidence.

Studio calculates the required changes and checks:

- Artifact identity and digest.
- Environment compatibility.
- Capability versions and attestations.
- Required Connection bindings.
- Effect and permission changes.
- Security and tenant policies.
- Required human approvals.

Effectful production changes require the applicable human authorization. An agent cannot approve its own proposed change or widen its own authority.

Activation of an Automation remains a separate governed operation.

### Stage 11 — Observe and recover

After deployment, agents and authorized operators should be able to inspect:

- Deployment status and artifact identity.
- Health and validation results.
- Available Capability versions.
- Run and execution outcomes.
- Effects and Evidence.
- Failures, warnings, and policy refusals.
- Rollback eligibility and recovery actions.

Rollback must identify the exact prior artifact and deployment state. It must not blindly reverse external business effects or retry an operation whose outcome is UNKNOWN.

## 5. CLI operational contract

The Studio CLI is the canonical operational interface. (The MCP agent-tool transport was retired in v0.2.0 G0; agent integration is the CLI plus the typed SDK, Skills, and admission diagnostics.)

Its logical operation families should include:

| Operation family | Purpose |
|---|---|
| Context | Establish identity, tenant, project, workspace, and environment |
| Discovery | Discover templates, Miniapps, Capabilities, Connectors, and policies |
| Scaffold | Initialize a new Miniapp |
| Inspect | Inspect source, contract, artifact, deployment, and Automation state |
| Validate | Run build, test, conformance, and security checks |
| Package | Produce an immutable artifact |
| Dry-run | Produce a side-effect-free execution plan |
| Deploy/promote | Deploy and promote authorized artifacts |
| Verify | Verify Capability availability against the supported catalog |
| Observe/recover | Inspect results, diagnose failures, and request safe recovery |

These are logical operation families, not assertions that the existing CLI already implements every command.

Actual commands should reuse the existing `cmd/studio` CLI conventions. Do not introduce a second CLI framework or duplicate existing development verbs.

Skills teach discovery and invocation; admission diagnostics explain
violations. Neither implements Miniapp lifecycle logic — the CLI,
SDK, and runtime contracts own it.

## 6. Stable machine-readable responses

Every operation intended for agent consumption should return a versioned, predictable response.

At minimum, responses should communicate:

- Protocol and response version.
- Operation identifier.
- Operation status.
- Current tenant, project, and environment context where appropriate.
- Resource or artifact identifier.
- Artifact digest where applicable.
- Policy and authorization outcome.
- Validation results.
- Errors and warnings.
- Missing prerequisites.
- Evidence references.
- Whether retry is safe.
- The next permitted action.

The CLI should support stable JSON output, deterministic exit codes, and non-interactive operation.

Human-readable output may supplement JSON but must not replace the machine-readable contract.

Secrets, access tokens, credential contents, and sensitive provider responses must never appear in ordinary command output or diagnostic logs.

## 7. Security and authorization

Security applies throughout the complete development and delivery lifecycle.

The following invariants are mandatory:

1. Every operation is authenticated and authorized server-side.
2. Identity is scoped to the agent, tenant, project, workspace, and required operation.
3. Tokens are short-lived, revocable, and least-privilege.
4. Co-location in a Sprite, Machine, workspace, or Fly organization grants no implicit authority.
5. Tenant provider credentials remain behind the authorized Connection and Credential Broker mechanisms.
6. Agents cannot read raw credentials or bypass the broker.
7. Agents cannot approve their own effectful actions.
8. Production and live effects require explicit policy authorization.
9. CLI, SDK, Skills, and admission diagnostics cannot be used to bypass a restriction imposed through another surface.
10. Every material operation is auditable.
11. Failed authorization and invalid context fail closed.
12. Cross-tenant isolation is tested at every relevant boundary.

Security validation must include negative tests, failure injection, token revocation, and cross-tenant access attempts.

## 8. Environment and artifact invariants

The protocol must enforce the following:

- Environments are explicit; no implicit production defaults.
- Local, preview, staging, and production credentials are separate.
- Sandbox and live Connection bindings cannot be interchanged silently.
- Artifact identity remains immutable across promotion.
- Capability versions are pinned exactly.
- Environment configuration is separate from artifact contents.
- Production deployment and Automation activation are separate governed decisions.
- Dry-run execution cannot silently become a real effect.
- A failed or uncertain effect is not blindly retried.
- Deployment rollback does not imply business-effect compensation.

Fly-specific infrastructure operations should remain behind Studio's deployment adapters. Coding agents should not need to manipulate Fly Machines, networking, secrets, or lifecycle APIs directly to complete an ordinary Miniapp development workflow.

## 9. Failure and recovery behavior

Every operation must distinguish:

- **Rejected:** Invalid request or authorization refusal.
- **Blocked:** Required prerequisite is missing.
- **Failed:** Operation did not complete successfully.
- **Succeeded:** Operation completed and evidence is available.
- **Unknown:** Completion or external outcome cannot safely be determined.
- **Pending approval:** Human authorization is required.
- **In progress:** Execution has started but is not complete.

Responses should identify whether the operation can safely be retried.

Unknown outcomes involving external effects require reconciliation or human intervention rather than automatic retries.

## 10. MVP and roadmap boundaries

The protocol defines the intended end-to-end experience. It does not mean every stage must be fully implemented before W1.

**Early MVP / W1 demonstration**

- Agent establishes Studio context.
- Agent discovers the required development contracts.
- Agent creates or works with the demo Miniapp.
- Agent uses the existing CLI and local development workflow.
- Build, unit, and Capability conformance validation.
- Dry-run or equivalent explicitly side-effect-free plan.
- Sandbox-only integration testing where required.
- Inspectable result and evidence.

**Post-MVP Next**

- Full CLI catalog conformance.
- Automated remote CLI authentication and client lifecycle.
- General-purpose Miniapp scaffold catalog.
- Fully automated preview and staging provisioning.
- Workspace bootstrap and scaffold packaging.
- Cross-agent bootstrap compatibility.
- Generalized artifact promotion and rollback experience.
- Richer deployment orchestration and environment management.

The existing W1 critical path must not be expanded merely to deliver the entire long-term protocol.

## 11. Acceptance criteria

The protocol is considered correctly implemented only when tests demonstrate:

1. A coding agent can operate Studio through the CLI without relying on any retired transport.
2. The same CLI workflow works with local targets and explicitly authorized remote targets.
3. Skills teach the same authorized operations the CLI performs (never a divergent procedure).
4. No agent surface can bypass another surface's authorization restrictions.
5. An agent can discover contracts and scaffold a Miniapp.
6. An agent can validate a Miniapp and obtain structured results.
7. A dry-run produces an inspectable plan without external writes.
8. A sandbox integration test is distinguishable from a dry-run.
9. An immutable artifact can be deployed and identified in an authorized environment.
10. Promotion retains the same artifact digest.
11. Production deployment and Automation activation require their separate policy checks.
12. An agent cannot access another tenant's source, credentials, artifacts, or deployments.
13. Expired and revoked identities fail closed.
14. A Sprite restart does not destroy authoritative Miniapp state (durable state lives in Neon; Sprite holds no authority).
15. Failed and UNKNOWN operations are reported without unsafe automatic retries.
16. Every material operation produces auditable evidence.

## 12. Architectural decision

Adopt this protocol as the standard agent-facing Miniapp authoring and delivery workflow.

Keep the responsibilities distinct:

- R0 freezes platform runtime semantics and policy contracts.
- AMDP defines how coding agents use Studio to author, validate, and deliver Miniapps.
- CLI provides the canonical operational interface.
- SDK provides the typed authoring surface with registration contracts.
- Skills teach correct use (never enforcement authority).
- Admission verifies source against contracts with diagnostics.
- Fly Machines host each Miniapp's authoritative Role 2b Core.
- Fly Sprites host dedicated Role 2a runtimes (no business authority).

**The intended user experience is outcome-oriented:** an agent should be able to request, implement, validate, dry-run, test, and prepare a Miniapp for promotion through a small, stable set of Studio operations. Miniapp Studio—not the agent—must manage the underlying contracts, environments, authorization, infrastructure, and execution details.