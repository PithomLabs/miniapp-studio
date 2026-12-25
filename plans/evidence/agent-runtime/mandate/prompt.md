I recommend running this as a **separate Miniapp Studio framework project, in parallel with ORC**. The prompt below directs the coding agent to design and implement the reusable Go runtime without turning it into another orchestration platform or making AI mandatory for ordinary Miniapps.

# Project: Miniapp Studio — Go-Native Agent Runtime

## Mission

Build a reusable, production-oriented, Go-native Agent Runtime as an **optional capability of Miniapp Studio**.

The runtime will allow developers and generated Miniapps to implement AI-powered applications, including voice agents, conversational assistants and tool-using agents, without every application having to reinvent agent execution.

**Do not build a complete agent framework from scratch.** Evaluate and adopt an established Go-native agent framework where it provides the right foundation. Miniapp Studio should supply the integration, guardrails, lifecycle and developer experience that make it safe and natural to use.

This is an independent project running concurrently with ORC. It must not block ORC development or require ORC changes.

The architect is the project owner and has final authority over material architectural decisions. Execute autonomously, escalating only for genuine structural blockers, security concerns, framework contract changes or decisions requiring owner authorization.

---

## 1. Product outcome

A developer should be able to build an ordinary Go Miniapp without any AI dependency.

When the Miniapp needs AI, the developer should be able to opt into the Agent Runtime and implement its application-specific behavior.

Examples include:

- Voice agents that converse naturally with users.
- Customer support agents.
- Booking and scheduling agents.
- Research and information assistants.
- Business process agents.
- AI-powered applications that invoke application tools and APIs.
- Multi-turn conversational applications.

The runtime must support different models and providers without binding the Miniapp to a single AI vendor.

The runtime is a framework capability, not a separate hosted agent platform.

A generated Miniapp owns its application-specific instructions, agent behavior, conversation experience and business tools. Miniapp Studio provides the reusable execution foundation and enforces the boundaries around consequential operations.

## 2. Architectural positioning

Preserve this division of responsibility.

### Miniapp Studio

Owns:

- Go Miniapp application framework.
- API v3 contracts and SDK.
- Application lifecycle.
- Typed Capabilities and Commands.
- Durable Flows and Jobs.
- Effects and their execution semantics.
- Authorization and policy enforcement.
- Human approvals.
- Tenant and application boundaries.
- Persistence and database integration.
- Budgets, cancellation and execution receipts.
- Security and framework admission.

The Agent Runtime must reuse these capabilities rather than recreate them.

### Agent Runtime

Owns the generic agent execution mechanism:

- Agent execution loop.
- Model interaction.
- Tool/function calling.
- Multi-turn execution.
- Streaming responses and events.
- Structured outputs.
- Conversation context management.
- Tool selection and dispatch.
- Run cancellation and bounded execution.
- Model and tool failure handling.
- Provider adapters.
- Integration with Studio lifecycle and capability contracts.

### Generated Miniapp

Owns:

- Application-specific agent instructions.
- Business rules and domain knowledge.
- Application-specific tools, expressed through Studio-compatible capabilities.
- User-facing conversation behavior.
- Application-specific conversation state and persistence requirements.
- Application-specific integrations and configuration.

### Voice integration

Voice is an optional layer that consumes the Agent Runtime.

It should support integration with voice providers and media infrastructure for:

- Audio input and output.
- Speech-to-text and text-to-speech where applicable.
- Real-time speech-to-speech models where applicable.
- Streaming audio.
- Turn detection and interruption.
- Conversation continuity.
- Tool execution during a voice conversation.

Do not assume all voice agents must use a sequential STT → LLM → TTS architecture. Evaluate both sequential and real-time speech-to-speech approaches.

Do not implement an entire audio/media/telephony platform when suitable existing components can be integrated.

---

## 3. Go-native agent framework selection

Evaluate existing Go-native agent frameworks before implementing the runtime.

At minimum, investigate:

- CloudWeGo Eino ADK.
- Google ADK for Go.
- Other credible Go-native alternatives discovered during the investigation.

Eino is the initial leading candidate, not a predetermined decision.

Evaluate each candidate using actual code, current documentation, release maturity and licensing, not feature-list marketing.

Compare:

1. Agent execution and tool-calling model.
2. Model-provider interoperability.
3. Streaming and cancellation.
4. Multi-turn conversations and context handling.
5. Structured output support.
6. Tool registration and execution control.
7. Extensibility and middleware.
8. Observability and debugging.
9. Concurrent execution.
10. Compatibility with Miniapp Studio API v3.
11. Integration with real-time voice providers.
12. Operational complexity and dependency footprint.
13. Stability, maintenance and long-term adoption risk.

Do not build our own model abstraction, tool-calling loop, streaming engine or agent framework when an established framework already solves the problem adequately.

At the same time, do not allow the selected framework to dictate Miniapp Studio's public API, security model or architecture.

Use a narrow Studio-owned integration boundary so the underlying agent framework can eventually be replaced.

Document the decision briefly with evidence and trade-offs. Do not turn framework selection into an extended research project.

## 4. Architectural requirements

### A. Optional adoption

The Agent Runtime must be optional.

A standard Miniapp must:

- Build without AI dependencies.
- Run without an AI provider account or API key.
- Avoid agent runtime initialization.
- Avoid unnecessary database tables or background services.

An AI-powered Miniapp explicitly imports and configures the Agent Runtime.

Do not make the runtime a mandatory dependency of every generated Miniapp or the default application scaffold.

### B. Model-provider independence

Define a sensible provider integration boundary.

The runtime must not assume a single provider or model family.

Provider-specific implementations must remain replaceable adapters.

Do not prematurely build a universal abstraction for every conceivable provider. Implement the smallest useful interface supported by actual integration requirements.

### C. Tool execution and authority

This is a fundamental security boundary.

An agent can reason, select tools and propose actions. It does not receive independent business authority.

All consequential application operations must go through Miniapp Studio's existing typed Capabilities, authorization and Effects machinery.

Requirements:

- No direct database access by agents.
- No bypass of Studio authorization or capability checks.
- No unrestricted arbitrary API execution.
- No credentials exposed in model prompts.
- No implicit permission escalation through tool registration.
- Tenant and application boundaries must be preserved.
- Human approval must be delegated to Studio's existing approval mechanism.
- External consequential operations must account for retries, idempotency and reconciliation.

Respect existing framework restrictions on registered operations and L1/L2/L3 API access. Do not silently introduce arbitrary API write capabilities.

Do not build a second credential broker, policy engine, authorization system or effect runtime.

### D. Durable execution

Miniapp Studio API v3 remains the authoritative durability and workflow foundation.

Use existing Flows, Jobs, Effects, persistence, cancellation and execution lifecycle machinery where applicable.

Distinguish:

- An interactive agent turn.
- A bounded agent execution.
- A long-running operation requiring durable execution.

Do not force every interactive token or conversation step into a durable workflow.

Long-running consequential operations must use Studio's durable execution machinery.

Do not introduce DBOS, Temporal or another independent workflow runtime as part of the Miniapp application framework unless a demonstrated architectural requirement justifies a separate owner-approved decision.

Do not duplicate Studio queues, schedulers, workflow state, approvals or persistence.

### E. Conversation state and memory

Establish a clean distinction between:

- In-memory execution context.
- Conversation history.
- Application-owned persistent data.
- Durable workflow execution state.

Reuse Studio persistence and application-owned storage where appropriate.

Do not introduce a mandatory vector database, generic long-term memory platform, knowledge base or RAG subsystem as part of this project.

Such capabilities may become optional extensions later, based on actual application requirements.

### F. Bounded and safe execution

The runtime must support configurable limits, including:

- Maximum agent turns or iterations.
- Model token and cost budgets where available.
- Tool-call limits.
- Execution deadlines.
- Cancellation.
- Concurrency limits.
- Appropriate error and retry handling.

The framework must fail closed when authorization or execution policy cannot be established.

Treat model output, user input, retrieved content and external tool results as untrusted data.

## 5. Voice-agent capability

Voice is the first important reference use case, not a reason to turn the entire runtime into a voice framework.

Establish a clean separation between:

1. Agent execution.
2. Model provider.
3. Audio/voice provider.
4. Media transport.
5. Application-specific tools and business logic.

Evaluate existing Go-compatible components and providers.

Do not implement speech recognition, speech synthesis, WebRTC, telephony or media transport from scratch if appropriate existing infrastructure can be reused.

The architecture should allow an AI Miniapp to support either:

- A text-based conversational interface.
- A voice interface.
- Both interfaces using the same application-specific agent logic.

A voice interaction must be able to invoke the same Studio-governed tools as a text interaction.

Do not make voice functionality mandatory for the core Agent Runtime.

## 6. Developer experience

The runtime must feel like a natural part of building a Go Miniapp.

Aim for:

- Minimal configuration.
- Clear typed interfaces.
- Sensible defaults.
- Straightforward provider configuration.
- Easy tool registration.
- Clear lifecycle ownership.
- Excellent local development experience.
- Deterministic testing without live model credentials.
- Useful errors and observability.

Provide examples that demonstrate how an application developer uses the runtime without needing to understand its internal implementation.

The framework must be developer-first and security-first.

Prefer compile-time constraints, typed APIs and automatic framework enforcement over documentation-only recommendations.

Do not create unnecessary abstractions, configuration systems, registries or interfaces without a concrete need.

## 7. Role and architectural boundaries

Preserve Miniapp Studio's existing role model, API v3 architecture and dependency direction.

The Agent Runtime is a reusable Go library/capability used by generated Miniapps. It does not create a new numbered Studio runtime role.

Do not introduce another Studio control plane or governance runtime.

Do not give external AI agents authority to deploy applications or alter framework governance.

The Agent Runtime must not become an alternative to ORC, Miniapp Studio or the existing application lifecycle.

## 8. Concurrent project boundaries

This is a separate Miniapp Studio project running alongside ORC.

Requirements:

- Work in the Miniapp Studio repository.
- Use a separate project branch.
- Keep its plan, progress and evidence distinct from ORC's canonical implementation plan.
- Do not modify ORC code or its implementation plan.
- Do not make ORC depend on the Agent Runtime to continue development.
- Do not block ORC milestones on this project's completion.
- Design the runtime's public API so ORC can eventually generate Miniapps that consume it.
- Avoid changing existing framework contracts simply to accommodate an agent framework.

Integration with ORC will be a subsequent consumer use case, not part of this project's implementation scope.

## 9. Technology and governance constraints

Follow the existing Miniapp Studio repository governance and development conventions.

Mandatory constraints:

- Go is the implementation language.
- Preserve Miniapp Studio API v3.
- PostgreSQL 18 is the sole required PostgreSQL compatibility target.
- Preserve the existing local Docker PG18 workflow.
- Neon remains the hosted PostgreSQL target.
- No Fly Managed Postgres.
- Fly Machines are the normal production hosting target for durable Miniapps.
- Fly Sprites may be used as optional isolated development/build environments, not as a requirement for the Agent Runtime.
- Twelve-Factor App principles.
- Security-first and developer-first design.
- Strict Zero-CLI / Taskfile-first development.

Every routine development, test, database and verification operation must have an appropriate documented Taskfile task.

If a required task does not exist, add it rather than bypassing the Taskfile.

Use the repository's existing quality gates, dependency policies and testing conventions. Do not weaken existing checks to make the new project pass.

Do not introduce migrations unless the design proves they are necessary and existing Studio persistence cannot satisfy the requirement.

Do not upgrade framework, Go or infrastructure versions merely to accommodate a candidate dependency without evidence and appropriate authorization.

## 10. Implementation strategy

Work in evidence-backed increments.

### Phase 0 — Inspect and establish the project boundary

Inspect the canonical Miniapp Studio repository and current governance before proposing implementation.

Identify:

- Current framework architecture.
- Public SDK/API v3 contracts.
- Existing typed Capabilities and Effects.
- Existing durable execution and persistence mechanisms.
- Existing application role and dependency rules.
- Current Go version and dependency policies.
- Existing Taskfile workflows.
- Existing testing and release conventions.

Do not assume that earlier architecture descriptions reflect the current source tree exactly.

Establish a separate project branch and a concise project plan.

### Phase 1 — Select the agent foundation

Evaluate the Go agent framework candidates.

Conduct a small code-level proof of the leading candidate.

Demonstrate at least:

- Model invocation through an adapter.
- Tool/function calling.
- Multi-turn execution.
- Streaming.
- Cancellation.
- A tool call mediated through a Studio-compatible capability boundary.

Choose the framework based on evidence.

If no existing candidate meets the requirements, identify the specific gaps and propose the smallest integration or extension. Do not immediately start building a new agent framework.

### Phase 2 — Implement the reusable Studio Agent Runtime

Implement the smallest coherent public API.

Include the essential agent execution lifecycle, model integration, tool dispatch, streaming, bounded execution, observability and Studio capability integration.

Keep provider-specific functionality out of universal runtime primitives.

Keep application-specific behavior in the consuming Miniapp.

### Phase 3 — Voice integration proof

Build a reference voice-agent Miniapp or equivalent focused acceptance fixture.

Demonstrate:

- Voice input and output.
- Conversation continuity.
- Streaming.
- Interruption and cancellation, where supported by the selected voice stack.
- Tool invocation through Studio-authorized capabilities.
- At least one deterministic business operation with correct authorization.
- Correct failure behavior.

Use mocks for unavailable external credentials. Do not claim live provider acceptance when only mocks have been tested.

### Phase 4 — Admission, testing and acceptance

Prove:

- An ordinary non-AI Miniapp is unaffected.
- An AI Miniapp can opt into the runtime.
- No provider credentials are needed to run deterministic tests.
- Agent tools cannot bypass Studio authorization.
- Tenant boundaries are maintained.
- Budgets and cancellation work.
- Concurrency and race tests pass.
- Streaming and error handling behave correctly.
- Durable operations remain under Studio API v3 authority.
- The reference voice-agent application passes its acceptance tests.
- The runtime is documented with a practical developer example.

Maintain evidence for all acceptance claims.

## 11. Explicit non-goals

Do NOT build:

- A standalone agent platform.
- A general-purpose agent orchestration control plane.
- An agent marketplace.
- A coding-agent hosting product.
- A general-purpose visual workflow editor.
- A second workflow engine.
- A second queue or scheduler.
- A second persistence or database authority.
- A second policy, authorization or credentials platform.
- A mandatory memory or vector database system.
- A general-purpose RAG platform.
- A complete voice/telephony infrastructure platform.
- A new model provider.
- A complete agent framework from scratch.
- ORC functionality inside Miniapp Studio.
- A requirement that every Miniapp use AI.

Do not add a feature simply because a candidate framework supports it.

Every addition must demonstrate a direct contribution to reusable, production-quality Go Miniapp development.

## 12. Success criteria

The project succeeds when:

1. Miniapp Studio provides an optional, reusable Go-native Agent Runtime.
2. A developer can build an AI-powered Miniapp without implementing an agent execution loop from scratch.
3. A developer can build a voice-agent Miniapp using the runtime and replaceable voice/model integrations.
4. Application tools execute through Studio's authorization and capability model.
5. Durable business operations continue to use Studio API v3.
6. Non-AI Miniapps remain unaffected.
7. The selected agent framework can be replaced without redesigning Miniapp Studio's public architecture.
8. The implementation is adequately tested, documented and accepted under existing framework governance.

**The ultimate measure is not how many agent capabilities the framework supports. It is how much complexity Miniapp Studio removes from developers building reliable AI-powered Go applications without sacrificing the guarantees of the framework.**

## 13. Execution instructions

Act as an autonomous senior Go framework engineer.

The user is the architect and has final authority on architectural decisions. Do not second-guess established architecture or repeatedly seek approval for routine implementation choices.

Inspect first, establish the project baseline, evaluate the existing Go frameworks, and produce a concise implementation plan.

Then proceed autonomously with implementation wherever there is no genuine structural blocker or owner-only authorization requirement.

Use Taskfile-first execution and preserve the existing governance.

Keep documentation and project administration proportionate. Do not spend more time producing plans and reports than building and validating the framework.

Escalate only:

- A material architectural conflict.
- A security or authorization issue.
- A required change to existing public Studio contracts.
- A necessary migration or framework-version change.
- A decision that requires owner authorization.
- A genuine blocker that cannot be resolved within the established architecture.

Do not expand the scope to ORC. Do not wait for ORC. Build the reusable Go-native Agent Runtime as an independent, concurrent Miniapp Studio framework capability.

My recommendation is to give the coding agent this prompt on a **new Miniapp Studio branch**, leaving ORC untouched. The important outcome is a reusable capability that ORC can later generate applications against—not another dependency that ORC must operate.

## Repository setup and release target

Before implementation, clone the **latest canonical PithomLabs Miniapp Studio repository** into a dedicated checkout at:

`/home/chaschel/Documents/go/worktrees/miniapp-studio-agent-runtime`

Fetch and verify the latest remote `main` before creating a new project branch. Preserve existing repository governance and leave all other worktrees untouched.

**Release target: Miniapp Studio v0.2.10.** The Go-native Agent Runtime described in this prompt is the primary deliverable for that release. Ensure implementation, tests, documentation, release notes and acceptance evidence are completed against the v0.2.10 release criteria. Do not tag or publish the release until all existing release gates pass and required owner authorization is obtained.