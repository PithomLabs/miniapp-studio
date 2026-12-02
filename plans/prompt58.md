# Prompt 58 — Miniapp Studio Kernel vs Userland Architecture

## Role

Act as Senior Platform Architect for `PithomLabs/miniapp-studio`.

Your assignment is to investigate Fly.io's `superfly/sprites-connectors` implementation and design the simplest extensible architecture for Miniapp Studio using an operating-system-inspired distinction:

- **Kernel:** small, stable, privileged platform functionality.
- **Userland:** replaceable, extensible capabilities and integrations that can evolve without rebuilding the kernel.

This is a planning and architecture task only.

## 1. Authorization

Authorized:
- Read the Miniapp Studio repository and the locally downloaded `sprites-connectors` repository.
- Inspect source code, schemas, scripts, examples, documentation and tests.
- Research official Fly documentation where necessary to verify actual runtime behavior.
- Produce a versioned implementation plan.

Not authorized:
- Modify application code.
- Add dependencies or packages.
- Implement connectors or adapters.
- Change Fly configuration, credentials, or infrastructure.
- Provision services, incur costs, or perform live external mutations.
- Commit or push changes.

Preserve the working tree and all existing work.

## 2. Governing product direction

Miniapp Studio is a software factory and development control plane. It generates trusted Go Miniapps and deploys them into Fly Sprites (Sandboxes).

The locked runtime direction is:

- One Fly Sprite per Miniapp by default.
- Generated Miniapps are trusted first-party application code.
- Fly Connectors provide external API connectivity and credential injection.
- Composio can provide a broad catalog of third-party tools through its Fly Connector.
- Neon PostgreSQL owns durable workflow and application state.
- Miniapps execute their own business workflows.
- Studio remains responsible for identity, authorization, governance, lifecycle and delivery—not provider-specific business integrations.

The architectural objective is to add providers and capabilities without requiring a Studio rebuild or release.

## 3. Study Fly's actual implementation

Inspect the locally downloaded `superfly/sprites-connectors` repository in depth.

At minimum, inspect:

- `README.md`
- `CONTRIBUTING.md`
- `v1/schema.json`
- `template/connector/`
- `examples/`
- `connectors/`
- `scripts/`
- CI workflows and repository release/tagging behavior.
- Relevant fixtures and tests.

Determine, from code rather than assumptions:

1. What a Connector manifest can express.
2. How authentication types work and where credentials are injected.
3. How allowed paths and HTTP methods are enforced.
4. How probes validate a connection.
5. How tool/service discovery works at runtime.
6. How connector metadata reaches Sprites.
7. How connectors become available to users after release.
8. What requires code changes inside Fly's gateway versus simply adding a manifest.
9. What the manifest cannot express, including OAuth, token refresh, custom signing, arbitrary request transformation and multiple credentials.
10. What guarantees are provided by Fly and what responsibilities remain with the Sprite application.

Inspect the examples to understand the intended extension model. Do not merely summarize the README.

Use the actual local repository when available. Record the exact repository commit or revision inspected.

## 4. Inspect Miniapp Studio before designing

Inspect the current repository and identify:

- The kernel-like functionality already implemented.
- Existing capability, connector, credential, authorization, tenant and runtime abstractions.
- Existing Fly Sprite lifecycle and deployment code.
- Existing Go framework/runtime interfaces.
- Existing secrets registry and broker mechanisms.
- Existing MiniappSpec v4 and application-spec boundaries.
- Existing Taskfile conventions and testing standards.

Inspect actual code and callers. Do not assume an abstraction exists merely because a package or interface has a similar name.

Do not reopen W1, W2 or other accepted work. This is a separate architecture track. Identify dependencies without expanding W2 scope.

## 5. Design principle: kernel versus userland

Propose the smallest possible architecture satisfying the following separation.

### Kernel — stable and privileged

The kernel should contain only platform invariants:

- Tenant and identity context.
- Authorization and policy decisions.
- Capability admission and scope enforcement.
- Execution lifecycle and durable state.
- Audit and evidence.
- Runtime contract/version compatibility.
- Miniapp creation, deployment and lifecycle authority.

Provider-specific API knowledge must not enter the kernel.

### Userland — extensible and replaceable

Userland should contain:

- Fly Connector configurations and provider manifests.
- Composio integration.
- Optional provider-specific adapters.
- Reusable business capabilities.
- Miniapp-specific workflows.
- Optional skills and higher-level automation packages.

Adding a normal API-key provider should require configuration or a declarative Connector definition, not a Studio code change.

Only introduce an adapter when a provider's protocol or semantics cannot be handled by existing Fly Connector capabilities.

## 6. Minimize what we build

Treat Fly's existing features as the default implementation.

The design must answer:

1. Can Studio rely directly on Fly Connector discovery instead of maintaining its own connector catalog?
2. Can Fly's declarative connector manifests handle most custom HTTP API integrations?
3. Can Composio be supported through one reusable generic tool-discovery/execution adapter?
4. Can Miniapps invoke connectors through a stable Go client without provider-specific SDKs?
5. What minimal metadata, if any, does Studio need to maintain for each Miniapp?
6. What can remain entirely in Fly's control plane?
7. What happens when a provider connector is added, updated, removed or unavailable?
8. How can a Miniapp discover newly authorized capabilities without requiring a rebuild?
9. What should happen when a Miniapp requires a capability that has not yet been authorized or configured?

Do not build:
- A replacement connector marketplace.
- A custom secrets-management platform.
- A second integration proxy.
- A generic plugin-loading framework without a concrete need.
- Provider-specific code for integrations Fly already handles.
- A second workflow engine.
- A new authority database.

Prefer configuration, manifests, existing APIs and small versioned interfaces.

## 7. Capability contract and authority boundary

Evaluate whether a small provider-neutral Capability API is necessary.

It should cover only what the runtime needs, potentially:

- Discover available capabilities.
- Inspect a capability's input schema.
- Validate invocation arguments.
- Invoke the selected capability.
- Normalize success, failure, retryable and ambiguous outcomes.

Do not finalize an elaborate interface if direct HTTP access plus one Composio adapter is sufficient.

Separate these concepts:

- Discovery: what the Sprite can see.
- Authorization: what the Miniapp is permitted to invoke.
- Execution: what is actually invoked.
- Evidence: what happened and how the outcome was determined.

Discovery must never grant authorization.

Studio/Neon remains authoritative for tenant identity, approved scope and platform policy. Fly remains responsible for Connector credential injection.

Explicitly examine the Composio Fly Connector's restrictions:
- v3.1 tool discovery and named-tool execution only.
- Existing connected accounts required.
- `connected_account_id` must be supplied for execution.
- Project-key access may expose multiple connected accounts to authorized Sprites.
- No OAuth/account administration or raw credentials through this Connector.
- A successful key check does not prove account health or execution permission.

Design tenant/account isolation without assuming Fly or Composio automatically provides per-Sprite account isolation.

## 8. Simplicity test: three concrete examples

Validate the architecture with these examples:

**Example A — Gmail**

A Miniapp needs to search emails and send messages through Composio. No Gmail SDK, Gmail OAuth implementation or Gmail-specific integration code should be required in the Miniapp.

**Example B — New custom API**

A user wants a provider not currently built into Fly. The integration should ideally be added as a declarative Fly Custom Connector, without rebuilding Studio or Miniapp Runtime.

**Example C — Specialized provider**

A provider requires OAuth, request signing, unusual pagination or custom response semantics that Fly's declarative Connector format cannot handle. Determine the smallest appropriate extension path, and explain when provider-specific code is justified.

For each example, show exactly which layer changes and which layers remain untouched.

## 9. Required architecture deliverable

Create:

`plans/kernel-userland-architecture-plan-v1.md`

Include:

1. Executive recommendation.
2. Repository versions/commits inspected.
3. Actual Fly Connector architecture findings, with source-file references.
4. Current Miniapp Studio architecture findings, with code references.
5. Kernel versus userland component boundary.
6. Minimum required interfaces and contracts.
7. Connector discovery and execution sequence.
8. Composio adapter design.
9. Authorization, tenant isolation and credential boundaries.
10. Runtime and release compatibility.
11. The three example walkthroughs.
12. What we explicitly will NOT build.
13. Ordered implementation stages and dependencies.
14. Tests and proof required for each stage.
15. Risks, limitations and unresolved decisions.
16. A migration/compatibility strategy that preserves existing Miniapps.
17. A clear implementation acceptance gate.

Include a concise architecture diagram.

For each proposed new component, identify the concrete requirement that existing Fly or Studio functionality cannot already satisfy. If no such requirement exists, do not introduce the component.

## 10. Required simplicity and acceptance criteria

The proposal must pass these tests:

- Adding a normal API-key Connector does not require a Studio release.
- Adding or enabling a Composio integration does not require provider-specific Miniapp code.
- Existing Miniapps can discover newly authorized capabilities without recompilation where the runtime supports dynamic discovery.
- Raw external-provider credentials never enter Miniapp code, source repositories, or Sprite files.
- Tenant and connected-account authorization remain explicit and deny by default.
- The kernel does not contain provider-specific business logic.
- The architecture reuses Fly's existing Connector discovery, route restrictions, credential injection and validation.
- No duplicate secrets manager, connector catalog, gateway or workflow engine is introduced.
- Specialized adapters are justified by concrete protocol limitations, not speculation.

Reject any design that introduces a large plugin framework merely to achieve these outcomes.

## 11. Versioning and governance

- Create v1 only; do not overwrite existing plans.
- Keep this a design-only plan.
- Identify any architectural decisions that need Project Owner approval.
- Do not imply that plan completion authorizes implementation.
- Do not reopen the accepted W1/W2 work.
- Preserve all existing working-tree changes.

## 12. Final report

Return:

1. Readiness verdict: READY FOR DIRECTOR REVIEW, CONDITIONALLY READY, or BLOCKED.
2. The three most consequential findings from Fly's actual implementation.
3. The proposed minimal architecture.
4. What Studio needs to build versus what Fly already provides.
5. The most important security or extensibility risk.
6. The plan path.
7. Any genuine Project Owner decisions required.

The objective is not to build a plugin platform. The objective is to keep Miniapp Studio's kernel small while allowing its userland capabilities to grow independently.