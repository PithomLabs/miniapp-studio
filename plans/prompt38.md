I consolidated the three reviews around their substantive findings rather than simply merging their recommendations.

**One important observation:** `roadmap7_z.md` and `roadmap7_claude.md` have identical review content. They should count as one review, not two independent confirmations. `roadmap7_deepseek.md` contains a different critique and an additional adversarial review of the architecture specification.

### **Consolidated decisions to carry into implementation planning**

| Area                | Consolidated direction                                                                                                                                                                               |
| ------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Platform primitives | Seven generic abstraction families: Automation, Step, Trigger, Control Flow, Gate, Effect, Evidence. Webhook ingress is a first-class Trigger submodel with its own lifecycle and security contract. |
| Anti-bloat          | All business operations remain Miniapp capabilities, never platform primitives.                                                                                                                      |
| Skills              | Reusable, versioned business knowledge consumed by agents; not another execution engine.                                                                                                             |
| Sequencing          | Thin R0 contract freeze, then build the minimum infrastructure pulled by W1. W1 validates the architecture rather than waiting for a complete platform.                                              |
| Control flow        | Bounded semantics, no general-purpose workflow language or second execution engine.                                                                                                                  |
| Durability          | Explicit durable-wait contract, with the substrate decided through ADR-001.                                                                                                                          |
| Agent execution     | Structured, schema-validated agent steps with explicit authority and provenance.                                                                                                                     |
| Versioning          | Automation versions pin capability contracts and resolved implementations for the lifetime of a run.                                                                                                 |
| Webhooks            | Secure, tenant-bound, deduplicated, persist-before-ack ingress with recoverable asynchronous dispatch.                                                                                               |
| Tenancy             | W1 uses real RLS isolation and one organization/tenant; full hierarchy and delegation follow later.                                                                                                  |
| W1                  | Lead-to-Payment is the first architectural proof, not a permanent platform template.                                                                                                                 |
| Generality test     | W2 must be implemented using new Skills, Miniapps, connectors, and Automations without platform runtime changes.                                                                                     |

I've also incorporated the valid findings concerning capability availability, capability deprecation, Automation testing, webhook retry semantics, Skills provenance, approval UI dependencies, and future usage-event tracking.

Two design risks need particular attention: the relationship between Automation durability and individual A/B/C/D capability classifications, and webhook delivery identity. The agent must resolve these precisely rather than copy potentially oversimplified recommendations from the reviews.

## **Prompt 38 — Autonomous implementation planning**

# Prompt 38 — Consolidated Miniapp Studio RPA Implementation Plan

## Grand Vision → MVP Demonstration → Complete Product Roadmap

### Mission

Create the canonical, dependency-ordered implementation plan for realizing the Miniapp Studio RPA Platform Grand Vision.

The plan must reconcile the three supplied architecture/review documents, preserve their net-valid findings, resolve contradictions, and translate the complete architecture specification into an actionable implementation roadmap.

The goal is twofold:

1. Implement a convincing, genuinely functional MVP demonstration of the process-agnostic RPA platform, using Lead-to-Payment as its first vertical slice.
2. Preserve and track the complete grand vision so that everything not essential to the MVP remains explicitly scheduled as TODO, deferred work, or a later roadmap milestone.

**Do not reduce the grand vision to the MVP. Do not attempt to implement the entire grand vision before demonstrating a useful automation.**

The implementation plan must make clear what is essential now, what is required for the demonstration, what is important but can follow, and what belongs to the longer-term roadmap.

This is a planning-only assignment. Do not implement source code, migrations, APIs, Miniapps, connectors, or UI features.

Do not ask the Project Owner for clarification or approval. Make reasonable, reversible architectural and sequencing decisions autonomously. Identify genuine structural blockers, explain their consequences, and recommend concrete resolutions.

---

# PART I — AUTHORITATIVE INPUTS

## 1. Source documents

Read the complete contents of all three supplied review documents:

1. `roadmap7_deepseek.md`
2. `roadmap7_z.md`
3. `roadmap7_claude.md`

Also inspect the repository's current architecture and roadmap documents, especially:

- `plans/rpa-platform-grand-vision.md`, if present.
- `plans/rpa-platform-grand-vision-review.md`, if present.
- `plans/miniapp-studio-ultimate-roadmap.md`.
- `plans/mom-n-pop-rpa-platform-plan.md`.
- `plans/app_category_guidelines.md`.
- Existing Miniapp framework contracts and MiniappSpec.
- `contract/manifest.go` and `contract/policy.go`, resolving their actual current paths.
- ADR-001 and related Miniapp architecture decisions.
- Existing approvals, effects, intent-hash, trust, identity, session, tenancy, connector, capability, and credential-broker code.
- Relevant RLS, migration, grant-mirror, and privilege-parity implementations.
- Roadmap A B0–B5 and Roadmap B R0–R8 specifications and evidence.
- The F0 implementation evidence and retrospective security findings.
- Current Taskfiles and environment contracts.

Read source documents and code, not only their summaries.

### Review independence

The content of `roadmap7_z.md` and `roadmap7_claude.md` is identical. Treat them as one review, not two independent votes.

`roadmap7_deepseek.md` contains a different critique and an additional adversarial review. Evaluate its distinct findings against the other review and the actual architecture.

Do not count the same finding multiple times simply because it appears in multiple documents.

### Source precedence

Apply:

1. Explicit Project Owner decisions.
2. Ultimate Roadmap and locked decisions.
3. Approved architectural decisions and ADRs.
4. Grand Vision architecture specification.
5. Consolidated review findings.
6. Task-specific planning recommendations.

Never silently change an existing owner decision, roadmap phase number, or architectural constraint.

---

# PART II — CONSOLIDATED ARCHITECTURE TO PRESERVE

The following represents the consolidated direction. Treat it as the architectural baseline unless the current repository demonstrates a direct contradiction. Record contradictions and recommend a resolution; do not quietly invent an alternative.

## 2. Product vision

Miniapp Studio is a process-agnostic, API-first, multi-tenant RPA platform.

A business owner describes a desired business outcome. An AI agent uses reusable declarative Skills to understand the business process, discovers available capabilities, proposes an Automation, and assists with its development and operation.

Studio validates the Automation against registered capabilities, Miniapp contracts, connector attestations, security policies, and tenant authorization.

The runtime executes the process while the framework owns the difficult reliability and governance machinery.

The platform must understand how to execute and govern a business process, not what every individual business process means.

The platform must be capable of supporting thousands of business capabilities without requiring thousands of platform primitives.

## 3. Canonical conceptual model

Use one glossary, one term per concept, throughout the plan.

| Concept        | Responsibility                                                                                        |
| -------------- | ----------------------------------------------------------------------------------------------------- |
| Skill          | Reusable declarative business knowledge and procedural guidance consumed by agents                    |
| Automation     | Tenant-owned, versioned, declarative definition of a business process                                 |
| Miniapp        | Versioned executable Go application implemented using the Miniapp framework                           |
| Capability     | Typed, versioned operation exposed by a Miniapp or integration implementation                         |
| Connector      | Replaceable provider-specific integration adapter                                                     |
| Trigger        | Mechanism that starts or resumes an Automation                                                        |
| Automation Run | A particular execution of an immutable Automation version                                             |
| Step           | A unit in an Automation that invokes a capability or performs a declared control-flow/agent operation |
| Effect         | A governed externally observable side effect                                                          |
| Evidence       | Execution records, decisions, event deliveries, results, and receipts                                 |

These concepts are not interchangeable.

The authoring relationship is:

**Skill → guides agent → proposes Automation → composes Steps → invokes Capabilities → implemented by Miniapps and Connectors → governed by the platform runtime.**

This is a conceptual relationship, not a requirement that every artifact have a dedicated database table or Go package.

### Skill requirements

Skills are declarative knowledge, not an independent execution engine.

They may contain process knowledge, instructions, deterministic rules, decision guidance, examples, safety requirements, and required capability references.

The MVP should use the lightest useful form: version-controlled Markdown or an existing compatible agent-skill format.

A Skill must have identifiable version/provenance. Automation authoring must record the exact Skill references and content versions used.

Evaluate whether Skills also need to be referenced by runtime agent steps. If so, distinguish authoring-time guidance from explicitly pinned runtime agent instructions. In neither case may a Skill independently grant authority, credentials, or permission to execute capabilities.

Do not build a proprietary Skill runtime or a tenant Skill marketplace for the MVP.

## 4. Minimal platform abstraction set

Use the following seven generic abstraction families:

1. Automation.
2. Step / capability invocation.
3. Trigger.
4. Bounded control flow.
5. Gate / authorization.
6. Effect.
7. Evidence.

**Inbound webhook ingress is a first-class Trigger submodel**, with independently specified endpoint, delivery, verification, event normalization, routing, and invocation lifecycle.

Do not introduce conflicting counts of seven versus eight abstractions. Treat webhook ingress as a first-class trigger mechanism, not as another business operation or a separate workflow engine.

Identity, tenancy, secrets, broker, persistence, scheduling infrastructure, observability, and environment isolation are supporting platform services, not business capabilities or additional business-process primitives.

### Anti-bloat rule

The following are business capabilities, not platform primitives:

- Contact creation and update.
- Customer qualification.
- Estimate creation.
- Invoice issuance.
- Payment collection.
- Email/SMS sending.
- Campaign creation.
- Appointment booking.
- Review requests.
- Job synchronization.
- Financial analysis.
- Inventory management.
- Employee provisioning.

These may exist in Miniapps and connectors. There may eventually be thousands.

Every proposed new platform abstraction must answer:

1. Is it generic across unrelated business processes?
2. Can existing abstractions express it?
3. Does it introduce business-specific semantics into the platform core?
4. Does it solve a demonstrated cross-process security or reliability problem?
5. Is the absence of the abstraction a concrete limitation rather than a preference?

Prefer composition over adding abstractions.

## 5. Webhooks are first-class

The implementation plan must explicitly schedule inbound webhook ingress. It must not disappear into a vague "event intake" task.

Distinguish:

- Endpoint registration.
- Individual delivery.
- Verification/authentication.
- Validated, normalized event.
- Tenant and Automation routing.
- Trigger invocation and dispatch.

Requirements include:

- Tenant identity derived from the registered endpoint/connection, never from untrusted payload claims.
- Provider signature verification and secure verification-secret storage/rotation.
- Payload size and parsing bounds.
- Replay prevention and duplicate delivery handling.
- Durable persistence before provider acknowledgement.
- Asynchronous dispatch after acknowledgement.
- Delivery identity and idempotency contracts.
- Out-of-order event policy.
- Retry and recovery after acknowledgement if downstream dispatch fails.
- Correlation to an existing Automation run when an external event resumes it.
- Tenant and environment isolation.
- Evidence for accepted, rejected, duplicated, failed, and quarantined deliveries.

Do not prescribe one universal delivery-ID fallback. Prefer a provider-guaranteed stable delivery/event ID. Where unavailable, the connector must declare a defensible provider-specific deduplication strategy, its time window, and collision/false-deduplication limitations.

A provider signature authenticates a request; do not blindly treat the signature as a stable delivery identity.

Exactly-once network delivery must not be promised. Design for durable at-least-once intake with deduplication and idempotent downstream execution.

Polling, scheduled triggers, internal events, API invocation, and inbound webhooks are distinct trigger sources. Do not conflate them.

Outbound webhook delivery is not part of the inbound webhook abstraction. Model it as an ordinary capability/effect unless an actual cross-process need justifies additional machinery.

## 6. Control flow and runtime boundaries

The composition layer must remain a thin, constrained state machine over persisted execution state, capability invocations, and evidence.

For the MVP, specify the smallest required control-flow subset:

- Sequential execution.
- Typed conditional branches over validated outputs.
- Bounded iteration only where W1 demonstrably needs it.
- Durable wait for a declared event or time condition.
- Explicit timeout behavior.
- Terminal success, failure, cancellation, and expiration.

No general-purpose expression language, arbitrary code evaluation, unbounded loop, arbitrary parallel fan-out, or second workflow engine.

Specify how these operations compose. Conditions must be safe and bounded. Invalid or unavailable condition inputs fail closed rather than silently selecting a branch.

Defer parallel fan-out until a real process requires it.

### Execution category versus Automation durability

Preserve the existing Miniapp A/B/C/D categories and ADR-001.

Do not assign an Automation's execution class merely by taking the maximum class of its capabilities.

Individual Miniapp capability invocations retain their declared categories.

The Automation orchestration boundary must be classified according to its own failure/recovery promise. If it must survive durable human or external-event waits across process replacement, the Automation run requires a durable execution contract.

The plan must explicitly resolve how that orchestration boundary composes with A/B/C/D Miniapp invocations without inventing a nonexistent mixed-class substrate.

A durable wait is persisted process state plus an authenticated signal/event resumption path and bounded timeout. It must survive process restart.

**ADR-001 is the authority for choosing the durable substrate.** Do not assume DBOS adoption. Do not use in-memory timers or fire-and-forget jobs as substitutes for durable waits.

Make this a W1 implementation gate before implementing its first long-lived wait.

## 7. Agent steps and authority

Agents can reason during authoring and, when explicitly declared, inside Automation execution.

Define a constrained agent-step contract:

- Declared, bounded inputs.
- Validated structured outputs.
- Schema/version identity.
- Explicit proposing/executing principal.
- Clear distinction between advisory outputs, decisions, and action requests.
- Evidence provenance identifying agent-produced outputs.
- No ambient provider credentials.
- No direct unrestricted external effects.
- Any action request must resolve to a registered capability invocation subject to normal authorization and approval.
- Agent-generated data is untrusted input until validated.
- Decisions never bypass subsequent gates.

Separate probabilistic agent reasoning from deterministic Go domain logic.

Persist completed agent-step output so replay does not silently rerun a nondeterministic decision. Re-execution requires an explicit policy.

For agent-authored Automations, record sufficient provenance: agent identity, model/version when available, Skill versions, proposed Automation version, capability attestations consulted, and owner authorization.

## 8. Capability availability and versioning

Distinguish capability registration from tenant-specific provider availability.

The plan must define typed outcomes for at least:

- Capability not registered.
- Registered but no compatible connector.
- Provider/connector does not support the capability.
- Connection missing or disconnected.
- Credentials invalid, expired, or unauthorized.
- Available and attested.
- Temporarily unavailable or failed verification.
- Deprecated or revoked.

Automation validation must fail when a required capability is unavailable. Optional capabilities may use explicitly declared fallback or human-escalation behavior. Never silently substitute a different business operation or provider behavior.

Automation versions must pin the exact capability contract versions and declared compatibility constraints.

At activation, resolve and record the implementation/artifact binding required for reproducible behavior.

A running Automation must remain bound to its resolved contract and implementation versions for its lifetime. A Miniapp update must never silently change an in-flight run.

Specify capability deprecation behavior:

- New Automation versions cannot newly activate against deprecated capabilities except through an explicit compatibility policy.
- Existing pinned versions retain their declared behavior while supported.
- Emergency revocation blocks invocation with an explicit error and recovery path.
- No silent capability mutation.

Include contract drift and compatibility tests in the plan.

## 9. Gate, Effect, Evidence reuse

Reuse existing Studio machinery.

### Gate

Use the existing framework approval mechanism and B0 approval surface for W1.

Approval must bind the exact material, tenant, scope, principal, and expiry. The agent proposing an action cannot authorize its own action.

Roadmap B R4's full Operations approval inbox is not a prerequisite for W1.

### Effect

Reuse the existing effect ledger, idempotency, UNKNOWN quarantine, and reconciliation contracts. Never blindly retry an ambiguous external operation.

### Evidence

Evidence and receipts are framework-level facilities, not business Miniapps.

Inspect existing store, audit, effect, approval, and receipt machinery before adding anything.

Implement only the missing framework write/query/retention capabilities required by W1. Do not duplicate audit or effect tables simply to satisfy a roadmap label.

## 10. Tenancy and environments

W1 must not be single-tenant by architectural shortcut.

Minimum W1 tenancy:

- One real organization.
- One tenant scope.
- Existing RLS and transaction-local tenant context enforced end-to-end.
- Tenant-scoped connector connections and broker leases.
- Tenant-scoped Automations, runs, webhook endpoints, evidence, and capabilities.
- Negative cross-tenant tests.

Full organization/workspace/delegation lifecycle remains Roadmap B R1, implemented incrementally after W1. Its contracts and extension points must not be contradicted or hardcoded away by the MVP.

Do not make invitation UX a W1 prerequisite if one owner can securely provision the demonstration tenant. Existing F0 invitation/security work remains part of the platform foundation and must not be silently abandoned.

Preserve the mandatory Neon-only database doctrine, verify-full TLS, and the existing Fly placement rules.

Development, preview, staging, and production remain distinct environments. No shared mutable data or credentials.

---

# PART III — CONSOLIDATE THE REVIEWS

## 11. Review findings that must be incorporated

Create a traceable consolidated review matrix. Reconcile duplicate and overlapping findings rather than reproducing every source document verbatim.

The following findings are net-valid and must be resolved in the implementation plan.

### DeepSeek's original roadmap critique

- S1: Contact management and business operations are capabilities, not platform primitives.
- S2: W1 must pull and validate platform machinery incrementally, not wait for a large framework-first build.
- S3: Skills must be represented in the authoring roadmap.
- S4: Webhooks must be explicitly first-class, with security and identity contracts.
- S5: Identify the actual Roadmap A dependencies for W1.
- S6: Define a process-agnosticism acceptance test.
- S7: Explain whether F0 invitations are actually required for W1. They must not be included in W1's critical path merely because they are platform work.

### Z/Claude's architecture review (one duplicated review)

- R1: Unify contradictory platform-first and W1-first sequencing.
- R2: Define bounded control-flow semantics and prevent a second workflow engine.
- R3: Define durable waits and make them a prerequisite gate for W1's long-lived stages.
- R4: Bind Automation versions to exact capability contracts and running versions.
- R5: Define agent-step authority, validated structured output, and provenance.
- R6: Fully specify and schedule webhook ingress.
- R7: Define minimum W1 tenancy without prematurely implementing full hierarchical tenancy.
- R8: Evidence/receipts belong to the shared framework.
- R9: Eliminate vocabulary drift and obsolete P1–P14 platform-primitive suggestions.
- R10: W1 uses existing B0 approval handlers.
- R11: Define honest unavailable-capability behavior.
- R12: Record future usage-event requirements for quotas/metering, without prematurely building billing.

### DeepSeek's adversarial review of the architecture plan

Incorporate these additional valid corrections:

- Mixed execution categories and Automation-level durability require an explicit orchestration contract.
- Agent steps during Automation execution need an explicit authority boundary.
- Webhook delivery needs a stable, provider-aware deduplication identity.
- Skill versioning and provenance must be defined.
- Capability availability must distinguish registration from tenant/provider readiness.
- Control-flow constructs require composition and error semantics.
- Capability deprecation behavior must be tracked.
- Automation testing and pre-activation validation require a clear MVP/future boundary.
- Webhook dispatch retries must work after provider acknowledgement.
- Agent-authored Automation provenance must be recorded.

Do not accept every suggested implementation detail blindly. For example, a single generic webhook-ID fallback or putting all Skill content into the Evidence database may be inappropriate. Preserve the security and traceability requirements while choosing the smallest sound implementation.

### Explicitly resolve sequencing conflicts

The final plan must provide one authoritative dependency sequence.

Use the following principle:

**R0 is a thin contract freeze. W1 then pulls the minimum required runtime and integration work.**

Do not build full R1, R2, R3, or R4 before W1. Do not build W1 against contradictory or unfrozen contracts either.

Freeze semantics and security invariants first; implement only the machinery W1 needs; validate it in W1; then generalize.

---

# PART IV — IMPLEMENTATION PLAN REQUIREMENTS

## 12. The plan must be MVP-first but roadmap-complete

Create a plan that covers the entire grand vision without requiring all of it for the first demo.

Every requirement from the architecture specification and consolidated reviews must be assigned one of these classifications:

| Classification               | Meaning                                                                                    |
| ---------------------------- | ------------------------------------------------------------------------------------------ |
| MVP — Demo critical          | Must work in the first end-to-end demonstration                                            |
| Foundation — Required now    | Security or architectural contract that must exist before MVP execution                    |
| MVP — Minimal implementation | A deliberately narrow implementation sufficient for W1                                     |
| Post-MVP — Next              | Important capability scheduled immediately after W1                                        |
| Roadmap TODO                 | Required by the full grand vision but not necessary for W1                                 |
| Deferred                     | Explicitly excluded until justified by a real use case                                     |
| Structural blocker           | Prevents safe or coherent implementation until resolved                                    |
| Owner decision               | Requires an explicit product/security decision; propose a default and explain consequences |

No design requirement may disappear merely because it is not MVP-critical.

Build a traceability matrix mapping every major section and acceptance criterion from the Grand Vision specification to:

- Implementation work package.
- MVP or future classification.
- Dependencies.
- Acceptance criteria.
- Tests/evidence.
- Roadmap phase.
- Current implementation status.

The plan should be usable as the durable task breakdown for autonomous coding agents.

## 13. Workstream 0 — Complete F0 security foundation

Inspect the actual current repository and the latest F0 status.

Do not assume Prompt36 remediation has already been implemented merely because a plan exists.

The retrospective adversarial review identified:

- F35-01: stale invitations can reactivate offboarded operators.
- F35-02: nil-cancel panic in F0 CLI error paths.
- F35-03: DSN/password leakage through CLI errors.
- F35-04: OAuth redirect credential exfiltration.
- F35-05: credential revocation races.
- F35-06: secret-file permission/read TOCTOU.

Prompt36 also proposed corrective migrations and low-severity cleanup.

If these remain unresolved in the current tree, they are a security prerequisite before W1 depends on credential brokerage or invitations.

The plan must account for:

- Remediation of the six findings.
- Corrective migrations without rewriting applied migrations 000028–000030.
- Regression and fresh adversarial review.
- Live Neon verification by the owner.
- Correct distinction between previous v28/v30 results and tests of newly remediated behavior.

Do not claim F0 is approved until the actual evidence supports that status.

Also inventory the existing implementation of:

- Secrets management.
- Credential broker and leases.
- Invitation lifecycle.
- Capability refresh.
- Existing approval, effects, and intent-hash.
- Tenant isolation and RLS.
- Current evidence/receipt facilities.

Reuse existing machinery and identify actual gaps only.

## 14. Workstream 1 — R0 thin contract freeze

Create a small but precise contract-freeze milestone.

Freeze the semantics necessary for W1 and future compatibility:

- Canonical glossary and artifact relationships.
- Automation lifecycle and immutable version semantics.
- Skill version references and provenance.
- Step and capability invocation semantics.
- Trigger types and tenant binding.
- Webhook delivery lifecycle and security.
- Bounded control flow and composition rules.
- Agent-step contract.
- Capability availability states.
- Capability contract/version binding.
- Gate, Effect, and Evidence reuse boundaries.
- Automation run lifecycle and durable-wait behavior.
- Minimum W1 tenancy.
- API boundary responsibilities.
- Promotion and rollback principles.

This is not an instruction to create a giant schema or abstract framework upfront.

Produce contracts and contract tests only to the extent needed to prevent divergent implementations. Keep storage/schema choices evolvable where no immediate invariant requires a freeze.

Identify unresolved decisions and recommend safe defaults.

## 15. Workstream 2 — W1-driven minimum runtime

W1 must pull the minimum platform runtime it needs.

The plan should identify work packages for:

1. Automation definition and version pinning.
2. Minimal capability discovery/registry and tenant availability resolution.
3. Trigger registration and invocation.
4. First-class inbound webhook ingress.
5. Persist-before-ack delivery processing.
6. Duplicate/replay suppression and async dispatch recovery.
7. Minimal bounded control flow.
8. Agent-step validation and provenance.
9. Durable wait/resume contract.
10. Existing approval machinery integration.
11. Existing effect ledger and idempotency integration.
12. Evidence/receipt write and query path.
13. Tenant-scoped connector binding and credential leases.
14. Run status and exception visibility sufficient for the demo.

Each package must be justified by a concrete W1 requirement. Cut anything that W1 does not demand unless it is a security or architectural prerequisite.

Do not create:

- A second workflow engine.
- A general-purpose programming language for Automations.
- An expansive workflow designer.
- A hardcoded business operation catalog.
- A full marketplace or agent registry.
- Generic parallel execution before needed.
- Unnecessary Skills database/service infrastructure.
- Full operations-management workspace before W1.

### Durable-wait decision gate

W1 includes approval and customer-acceptance waits across process restarts.

The plan must explicitly include an ADR-001 evaluation before implementing the first durable wait.

The decision must compare the smallest safe persisted-state/queue/signal approach with DBOS only where relevant, using the actual ADR-001 gates and evidence.

No implementation may rely on an in-memory timer, a fire-and-forget job, or an undocumented custom workflow engine.

## 16. Workstream 3 — W1 Lead-to-Payment vertical slice

W1 is the first proof of the architecture, not a permanent definition of the platform.

Define a complete MVP scope, using controlled provider sandboxes and one real tenant.

A suitable process outline:

1. Receive an inquiry through an API, inbound webhook, or a deliberately selected supported polling adapter.
2. Normalize and persist the event.
3. Identify the tenant and target Automation from trusted endpoint/trigger registration.
4. Qualify the inquiry using a constrained agent step and/or deterministic domain logic.
5. Invoke contact capabilities implemented in a Miniapp.
6. Compute an estimate using deterministic Go domain logic.
7. Present the exact estimate to the owner using the existing B0 approval surface.
8. Send the approved estimate through a connector-backed capability and framework effect.
9. Receive and correlate customer acceptance through an authenticated event/webhook.
10. Schedule the job through an actual calendar/workforce capability.
11. Issue the invoice and collect a sandbox payment under explicit approval gates.
12. Request a review under a declared policy.
13. Present final run evidence, effect outcomes, approvals, and exceptions.

Do not assume every step needs a new platform capability.

Do not make contact, estimate, invoice, payment, messaging, calendar, or job operations platform primitives. They are Miniapp capabilities or provider adapter implementations.

For every W1 capability, identify:

- The Miniapp that owns the business logic.
- The provider-neutral capability contract.
- The selected connector/provider implementation.
- Input/output contract.
- Authorization and trust requirements.
- Execution class.
- Idempotency/effect behavior.
- Sandbox verification.
- Evidence generated.

### W1 MVP provider strategy

Choose a minimal provider set with genuine sandbox/test support and adequate webhook support.

Inspect existing connector implementations, available test environments, and provider contracts before recommending one.

Avoid integrating several interchangeable providers just to demonstrate abstraction.

Make a defensible default provider recommendation autonomously. Record credentials and provider enrollment as owner-performed operations; do not perform them.

### W1 demo requirements

The demo must visibly demonstrate:

- A declarative Skill used by an agent.
- A versioned Automation definition.
- Capability discovery and validation.
- A real Miniapp capability invocation.
- A real connector-backed external operation.
- An inbound webhook trigger or resumed execution.
- A human approval through the existing B0 surface.
- Brokered tenant credential use.
- Durable progress across a restart or an equivalent deterministic failure/recovery test.
- Idempotency and duplicate-event handling.
- Evidence and run status.

Use sandbox providers. Never move real money or send uncontrolled customer communications.

A stubbed or simulated integration must be labeled as such; do not present it as a complete end-to-end real provider demonstration.

## 17. Workstream 4 — Skills and Automation authoring

The Skills model must be part of the MVP authoring story without creating a proprietary Skill runtime.

Plan:

- Minimal version-controlled Markdown Skills compatible with existing agent tooling.
- Clear Skill metadata and version identity.
- Reference to Skill versions in Automation authoring/provenance.
- Agent discovery of available tenant capabilities.
- Structured Automation proposals.
- Validation against registered capability contracts and connector attestations.
- Explicit unsupported-capability report.
- Owner review and authorization before activation.
- Immutable activated Automation versions.
- New Automation version for every material change.

The MVP can use repository- or package-based Skills. Full tenant Skill catalog, authoring UI, marketplace, and advanced discovery may be later roadmap work.

If a Skill is used inside a runtime agent step, pin its version and enforce the agent-step contract. Do not assume all Skills are authoring-only if the actual use case requires runtime guidance.

## 18. Workstream 5 — W2 process-agnosticism test

After W1 works, build W2: Missed-call-to-Booked-Job.

Use:

- New Skill.
- New Automation.
- New Miniapp capabilities.
- New connector adapters where necessary.

The test must require **zero changes to the platform runtime and zero additions to the platform abstraction set**.

If W2 exposes a genuine missing generic abstraction, record the failure, apply the anti-bloat test, revise the contract only with evidence, and rerun the test. Do not disguise a platform change as configuration or duplicate hidden runtime code inside a Miniapp.

W2 is the acceptance test that makes process-agnosticism measurable.

Track additional unrelated examples such as employee onboarding, order fulfillment, marketing campaigns, and financial reporting as architecture scenario tests and future Miniapp/Automation examples, not MVP requirements.

---

# PART V — ROADMAP AND PRIORITIZATION

## 19. One unified dependency sequence

Resolve the sequencing contradictions identified by the reviews.

Use a unified sequence broadly equivalent to:

| Stage | Work                                               | Outcome                                          |
| ----- | -------------------------------------------------- | ------------------------------------------------ |
| S0    | F0 security remediation and live verification      | Safe foundation                                  |
| S1    | R0 thin contract freeze                            | One coherent architecture and testable contracts |
| S2    | W1-pulled minimum runtime and webhook ingress      | Only the generic machinery W1 actually requires  |
| S3    | W1 Miniapps, connector adapters, Skill, Automation | Complete business process composition            |
| S4    | W1 sandbox demonstration and operational evidence  | First useful end-to-end proof                    |
| S5    | W2 zero-runtime-change generality test             | Process-agnosticism validated                    |
| S6    | Remaining R1–R8 and broader product roadmap        | Complete platform productization                 |

This sequence is not a competing roadmap. Map every stage to the canonical F0, Roadmap A, and Roadmap B phase numbers.

W1 must not wait for the full R1 hierarchy, R2 catalog, R4 operations workspace, R5 automation-promotion UI, R6 onboarding, R7 metering, or R8 enterprise-scale work.

However, W1 must use a genuine tenant boundary, existing RLS, and tenant-scoped broker leases. Do not implement a single-tenant shortcut.

## 20. Roadmap A — Engineering Studio critical path

Continue B0–B5 according to the Ultimate Roadmap.

Explicitly state W1 dependencies:

- B0: existing approval handlers are used for owner gates.
- B1: local development loop and required development contracts.
- B2: only required if remote Builder Sprite execution or handoff is needed for the chosen demo; not automatically a hard dependency.
- B3: per-PR preview is not a W1 prerequisite.
- B4: full troubleshooting loop is not a W1 prerequisite.
- B5: staging/production release controls are not a W1 prerequisite for a sandbox MVP.

B3–B5 remain important engineering-roadmap work and should continue according to available capacity without artificially blocking W1.

No Roadmap B work may duplicate Roadmap A backend services.

## 21. Roadmap B — Automation Operations Studio R0–R8

Preserve canonical numbering and scope:

- R0: thin RPA domain architecture and contract freeze.
- R1: full hierarchical tenancy and lifecycle.
- R2: Automation catalog, definitions, and versioning.
- R3: broader scheduling, orchestration, and execution runtime.
- R4: operations/QA/management workspace.
- R5: per-Automation preview, staging, promotion, and rollback.
- R6: tenant onboarding and administration.
- R7: metering, quotas, billing.
- R8: enterprise scale, resilience, and governance.

W1 pulls only the subset of R3 and supporting services required to prove the architecture. The rest stays on the roadmap.

Do not rename or reorder any milestone.

## 22. Future-work register

The plan must include a durable TODO register covering the full specification.

At minimum, classify the following:

- Full hierarchical organization/workspace/delegation lifecycle.
- Tenant Skill catalog and advanced Skill discovery.
- Full Automation catalog/search/version management UI.
- Expanded capability discovery and availability management.
- Capability deprecation and migration tooling.
- Full webhook administration, provider breadth, secret rotation UX, and advanced event routing.
- Generalized polling adapters and scheduler fleet.
- Parallel fan-out semantics.
- Advanced control-flow constructs, if ever justified.
- Generic Automation synthetic testing and test fixtures.
- Full run monitoring, operations, QA, and exception workspaces.
- Per-Automation preview/staging/promotion/rollback.
- Full onboarding and invitation UX.
- Metering/quotas and billing-compatible usage events.
- Enterprise capacity, resilience, governance, and SLOs.
- Additional provider connectors.
- Outbound webhook delivery only if a real use case justifies dedicated machinery.
- UI-RPA/screen scraping as a separately gated future capability with its own security ADR.
- Two-UI deployment topology D-5.
- Full agent/Skill catalog or proprietary agent runtime only if a demonstrated need emerges.

For each TODO record:

- Why it matters.
- Why it is not MVP-critical.
- Dependency.
- Suggested roadmap milestone.
- Acceptance criteria or condition for starting.
- Whether it is an architectural decision, implementation task, or deferred product feature.

Do not leave TODOs as vague prose. Make them trackable work packages.

---

# PART VI — STRUCTURAL BLOCKERS AND OPEN DECISIONS

## 23. Identify real structural blockers

The plan must explicitly distinguish:

- Structural blockers: prevent safe or coherent implementation.
- MVP prerequisites: must be satisfied before W1 demonstration.
- Important follow-ups: do not block MVP.
- Owner decisions: materially affect product/security choices.
- Engineering choices: can be decided autonomously.

At minimum investigate these potential blockers:

1. F0 security findings remain unresolved or lack live verification.
2. Durable-wait substrate and Automation-run recovery are not adequately specified.
3. Webhook delivery identity, persistence, acknowledgement, deduplication, and retry are incomplete.
4. Agent-step authority and output contracts are insufficient.
5. Automation-to-capability version pinning is missing.
6. Tenant/provider capability availability cannot be validated honestly.
7. W1 minimum tenancy is ambiguous.
8. W1 approval is not connected to the existing B0 approval surface.
9. W1 provider sandbox availability or credential enrollment is not feasible.
10. No evidence/query path exists for the demonstration's process and effect outcomes.

For every actual blocker, provide:

- Evidence from the current repo/design.
- Failure scenario if left unresolved.
- Smallest safe resolution.
- Required decision or ADR.
- Exact milestone that it blocks.

Do not invent blockers to justify more planning.

If an issue can be resolved through a reversible engineering choice, select a safe default and document it. Do not stop to ask the Project Owner routine questions.

For genuinely owner-only decisions, record a recommended default and its consequences, but continue planning the unaffected work.

## 24. Reconcile the existing F0 security remediation

The current F0 adversarial report identified six HIGH/MEDIUM findings, and Prompt36's remediation plan has two further amendments concerning invitation invalidation and credential-version-bound leases.

Inspect the current implementation state before planning:

- Do not assume the remediation code exists.
- Do not assume it is still pending if it has since been implemented.
- Verify commits, files, migration versions, tests, and evidence.
- Preserve corrective-migration discipline.
- Keep owner-only live Neon verification separate from local implementation.

The W1 path must not rely on unsafe invitation/offboarding behavior, credential revocation races, OAuth redirect forwarding, secret-file TOCTOU, or secret leakage.

---

# PART VII — IMPLEMENTATION PLANNING QUALITY

## 25. Work-package format

Break the plan into independently actionable work packages.

Each work package must include:

1. Unique ID.
2. Name and objective.
3. MVP classification.
4. Architecture requirement being fulfilled.
5. Existing code/contracts to reuse.
6. Exact scope.
7. Explicit non-scope.
8. Dependencies.
9. Expected deliverables.
10. Security and tenant-boundary requirements.
11. Acceptance criteria.
12. Test strategy, including failure injection where appropriate.
13. Evidence required for completion.
14. Migration/rollback implications where applicable.
15. Blockers and owner-only actions.
16. Definition of done.

Write tasks clearly enough that a coding agent can execute them without independently inventing the architecture.

Do not create tasks for abstractions that the current source already implements.

## 26. Dependency graph and critical path

Produce:

- A dependency graph (Mermaid is acceptable).
- An explicit W1 critical-path table.
- Parallelizable workstreams.
- Tasks that must remain sequential.
- External dependencies such as provider sandbox access or owner-performed OAuth.
- Security and migration gates.
- Demo readiness gates.
- Post-demo roadmap gates.

Avoid false parallelism where two work packages change the same contracts, database surfaces, or execution lifecycle.

## 27. MVP definition and demo acceptance

Define one unambiguous MVP definition.

The MVP is not a polished complete Operations Studio. It is a demonstrable process-agnostic platform foundation with one complete Automation.

At minimum, the demonstration must prove:

- A reusable Skill is available to an agent.
- The agent can discover real registered capabilities.
- The agent proposes a versioned Automation.
- The Automation is validated against Miniapp capability and connector contracts.
- The Automation can be activated under owner authorization.
- A real trigger invokes it.
- A first-class inbound webhook works safely.
- Capabilities execute through Miniapps and provider connectors.
- Human approval uses the existing approval system and B0 surface.
- Tenant credentials are brokered and scoped.
- External effects are idempotent and recoverable.
- A durable wait survives process restart.
- Execution evidence is visible and queryable.
- The same runtime is not modified to accommodate W1-specific business semantics.

Use controlled provider sandboxes. No real financial transactions or uncontrolled customer communications.

Define a demo script and evidence checklist as part of the plan.

---

# PART VIII — DELIVERABLES

## 28. Primary artifact

Create:

`plans/rpa-platform-implementation-plan.md`

This is the canonical implementation plan.

It must contain:

1. Executive implementation strategy.
2. Consolidated review disposition.
3. Canonical glossary and architecture invariants.
4. Current implementation/status inventory.
5. MVP definition and non-goals.
6. F0 security and foundation prerequisites.
7. R0 thin contract-freeze work.
8. W1-pulled runtime and webhook work.
9. W1 Miniapps, connectors, Skill, and Automation.
10. Durable-wait and ADR-001 gate.
11. W1 demo readiness and acceptance.
12. W2 process-agnosticism acceptance test.
13. Roadmap A B0–B5 dependency mapping.
14. Roadmap B R0–R8 implementation mapping.
15. Full future TODO register.
16. Structural blockers and owner-decision register.
17. Work-package specifications.
18. Dependency graph and critical path.
19. Security, migration, and testing gates.
20. Completion criteria and evidence requirements.
21. Traceability matrix mapping the complete Grand Vision specification to work packages.
22. Explicitly superseded ideas and decisions that must not reappear.

The plan must be internally consistent. Where sections overlap, use one canonical definition and cross-reference it.

## 29. Optional companion artifact

If the consolidated review produces meaningful decisions or dispositions that need to remain independently reusable, create:

`plans/rpa-platform-consolidated-review.md`

This should contain:

- Finding ID.
- Source review.
- Consolidated interpretation.
- Accepted / amended / deferred / rejected.
- Rationale.
- Where it is addressed in the implementation plan.

Do not create a second competing architecture specification.

## 30. Autonomous quality review

After writing the implementation plan, conduct an adversarial review of the plan.

Prefer a separate agent that did not author it. If unavailable, perform an explicit self-adversarial review and label it accordingly.

Challenge:

- Framework-first delay and scope creep.
- Business capabilities creeping back into platform primitives.
- Webhooks being postponed or reduced to polling.
- Lack of durable waits or accidental second workflow engine.
- Ambiguous capability/Automation version binding.
- Agent authority and capability fabrication.
- Tenant isolation shortcuts.
- Reimplementation of existing approvals/effects/evidence.
- Excessive Skills infrastructure.
- Roadmap numbering conflicts.
- Missing TODOs from the full specification.
- MVP being too thin to demonstrate the grand vision.
- MVP being too broad to finish.
- Hidden external/provider dependencies.
- Missing test/evidence gates.
- W1-specific assumptions leaking into the platform runtime.

Fix material contradictions in the plan before delivery.

---

# PART IX — AUTONOMY AND BOUNDARIES

## 31. Autonomous execution

This assignment is explicitly authorized to produce the implementation plan without another approval or clarification round.

- Make reasonable engineering and sequencing decisions.
- Choose the smallest safe MVP.
- Record genuine owner decisions with recommended defaults.
- Identify structural blockers honestly.
- Continue planning unaffected work even when one external dependency remains unresolved.
- Do not create another plan-review loop for minor preferences.
- Do not ask the Project Owner questions that can be answered through repository inspection or reversible assumptions.

The objective is a plan ready for autonomous implementation, not an endless architecture exercise.

## 32. Scope restrictions

This assignment is planning-only.

Do not:

- Implement source code.
- Add database migrations.
- Change current contracts.
- Implement webhook handlers.
- Provision or mutate Neon/Fly.
- Enroll provider credentials or perform OAuth.
- Execute live external effects.
- Commit or push.
- Modify the Ultimate Roadmap silently.
- Replace approved roadmap numbering.
- Create redundant architecture documents.

Preserve existing uncommitted changes.

If a source file or supplied review cannot be accessed, state that explicitly. Do not fabricate its contents.

## 33. Final report

Deliver a concise report stating:

1. Exact artifact paths created.
2. The unified implementation sequence.
3. What is essential for the MVP.
4. What has been explicitly deferred to the roadmap.
5. Structural blockers and their recommended resolutions.
6. Key owner decisions with defaults.
7. The W1 critical path and Roadmap A dependencies.
8. How the W2 process-agnosticism test will validate the architecture.
9. Adversarial review findings and fixes.

Use one verdict:

- **READY FOR IMPLEMENTATION:** no unresolved structural blocker prevents the first implementation package.
- **READY WITH GATED BLOCKERS:** the plan is coherent, but named security/architecture gates must pass before specific work packages can start.
- **NOT READY:** a fundamental contradiction or missing contract prevents a safe, coherent plan.

The deliverable is a complete implementation plan for the grand vision, with a realistic MVP path, an explicit future roadmap, and no ambiguity about what must be built now versus later.

Do not implement the plan in this assignment.

### **My recommendation on the resulting execution order**

The implementation plan should converge on this:

## **MVP path**

1. **Secure F0**

   Finish Prompt36 remediation and live verification.
2. **Freeze R0 contracts**

   Resolve the minimum Automation, capability, trigger, webhook, control-flow, agent-step, versioning, and durable-wait contracts.
3. **Build only what W1 pulls**

   Webhook ingress, minimum Automation execution, capability discovery, durable waits, and missing evidence/query paths.
4. **Deliver Lead-to-Payment**

   Build the process-specific Miniapps, connectors, Skill, and Automation.
5. **Prove generality with W2**

   Build Missed-call-to-Booked-Job without modifying the platform runtime.

The key is that **we are implementing the entire architecture as a roadmap, but only implementing the minimum complete slice needed to prove it first**. This preserves the ambition without allowing the platform infrastructure to become the project itself.


## prompt

read plans/roadmap7_claude.md, consolidate where net valid


## answer

**Four more work increments** in the original five-step RPA sequence after Ledger/Receipts:

1. Contacts
2. Webhook/event intake
3. Scheduling
4. Business-capability Miniapps (estimates, messaging, invoices, payments, calendar)

One numbering caveat: the architecture plan calls Ledger/Receipts **Mom-n-Pop Increment 1**. Your repo’s current **Increment 4** is a separate numbering sequence, so we should map the two explicitly before assigning the next increment numbers.&#x20;

roadmap7_z.md



## prompt

after increment 4 is it wise and high time to begin with the consolidated prompt you made a while ago

## answer

**Yes. I think that is exactly the right time.** After Increment 4 is completed and verified, I would move directly to the consolidated RPA platform prompt (Prompt 38), rather than inventing another standalone increment.

The important distinction: **use Prompt 38 to establish the authoritative implementation roadmap, not to start building the entire platform in one pass.**

It should:

1. Audit the actual repository and identify what Increment 4 delivered, what already exists, and what remains missing.
2. Incorporate the consolidated architecture and all valid Claude review amendments.
3. Produce a dependency-ordered implementation plan, with explicit acceptance tests and verification gates.
4. Keep the critical path focused on **R0-min → ADR-001 evidence → R1/R2/R3 minimum → W1 Lead-to-Payment**.
5. Require W-X, a structurally different second process, before declaring the platform contract generally proven.
6. Place R4–R8 and other deferred capabilities on the longer-term roadmap.

That sequencing addresses the central lesson of the review: don't build a giant RPA platform before proving it can execute real business processes.&#x20;

roadmap7_claude(1).md



My recommendation: **finish Increment 4, then make Prompt 38 the governing implementation-planning assignment.** It becomes the bridge from foundational infrastructure work to building the actual RPA platform.


## prompt

for prompt38, I would like to nail down the integration/connector story in its head, Sprites has connector integration which are being configured via Fly.io dashboard. How does this overlap with the coding agent's integration feature itself? The goal is to include the integration part as first-class while we are still at the design stage


## answer

**Yes. Integration architecture deserves its own first-class workstream in Prompt 38.** I would go further: it should be one of the central architectural decisions, alongside execution, tenancy, security, and durable orchestration.

There is, however, an important distinction we need to settle before implementation:

> **The coding agent's ability to connect to a service, Fly's ability to give a Sprite access to a service, and Miniapp's ability to execute a governed business operation against that service are three different things.**

They overlap at the provider level, but they have different identities, credentials, execution contexts, and security responsibilities.

## **1. Four integration planes**

**1. Coding-agent integrations**

Agent tool plane

Claude Code, Codex, OpenCode, and other agents can connect to tools through MCP servers, plugins, skills, hooks, or native integrations. These make tools available to the model in that agent's session or environment.

Examples: GitHub MCP, Slack MCP, database MCP, a custom MCP server, or a Fly plugin. MCP exposes tools and data to the agent; it is not itself the provider's business-operation contract.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://code.claude.com\&sz=32)

Claude Code Docs+1



**2. Fly infrastructure integrations**

Infrastructure control plane

Fly MCP, SDKs, and CLI integrations let an authorized developer or coding agent manage Fly resources: Sprites, Machines, Apps, deployments, and related infrastructure.

These are privileged infrastructure tools. They should have narrowly scoped Fly permissions and should not be confused with access to a customer's CRM or accounting system.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://fly.io\&sz=32)

Fly



**3. Fly Sprites Connectors**

Sprite API gateway

This is Fly's external API credential gateway. An organization configures a connector in the Fly dashboard, and grants selected Sprites permission to use it. The credential is stored encrypted by Fly and is attached by the gateway; the Sprite does not receive the raw token.

A Sprite calls the gateway using its Fly identity. Access can be restricted by Sprite name or labels and, where configured, by API endpoint. Fly also provides a pre-installed `sprite-api-gateway` skill that lets supported coding agents discover and use available connectors from inside the Sprite.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://docs.fly.io\&sz=32)

Fly.io+1



**4. Miniapp business integrations**

RPA application runtime

This is the actual integration system for business Automations.

A Go Connector adapter implements one or more typed Miniapp Capabilities. A tenant establishes a Connection to its own provider account. The F0 credential broker provides appropriately scoped credentials to the trusted runtime. Runtime policy, Gates, Effects, and Evidence govern what happens.

This is what lets a customer's Automation use its own HubSpot, Salesforce, Slack, QuickBooks, or other account—not the developer's Fly organization connection.&#x20;

roadmap7_z.md



These are complementary, not competing integration approaches.

## **2. How they overlap in practice**

Take GitHub as an example. The same provider can appear in all three places, but the resulting access is not interchangeable.

| Integration                                  | Who is acting?                            | What it is for                                                            |
| -------------------------------------------- | ----------------------------------------- | ------------------------------------------------------------------------- |
| GitHub MCP in Claude Code                    | Developer's coding agent                  | Read issues, inspect PRs, help develop code                               |
| GitHub via Fly Sprites Connector             | Agent running inside an authorized Sprite | Access GitHub through Fly's credential gateway                            |
| Miniapp GitHub Connector + tenant Connection | An Automation running for a tenant        | Execute an approved business operation using that tenant's GitHub account |

The credentials may even belong to different GitHub accounts. We must never silently reuse one connection for another purpose.

The same distinction applies to Slack, Google Workspace, Linear, HubSpot, Salesforce, QuickBooks, and other providers.

**One provider does not imply one universal connection.** Provider identity, user identity, organization identity, tenant identity, and runtime identity must remain distinct.

## **3. A critical architectural boundary**

There is one detail in our earlier connector design that needs to be revisited.

The previous consolidated implementation plan proposed that Sprite-hosted agent connector calls should transit `runtime.Service` to ensure invocation and audit coverage.&#x20;

miniapp-studio-implementation-plan-consolidated(2).md



However, Fly's current documentation says the gateway authenticates requests using the identity of the requesting Sprite, and gateway calls must originate inside a running Sprite. It does not treat an ordinary backend or laptop request as a Sprite request.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://docs.fly.io\&sz=32)

Fly.io



We should therefore **not blindly make the Fly gateway the Miniapp runtime's provider adapter**.

I recommend separating the paths:

**Development and coding-agent path**

Coding agent inside Sprite

`sprite-api-gateway` skill

Fly Sprites Connector Gateway

External development service

Governed by Fly organization and Sprite access policies. This is not the business Automation effect ledger.

**Business Automation path**

Automation / Run

Miniapp Runtime Service

Capability → Go Connector Adapter

Tenant Connection → F0 Credential Broker

External business provider

Governed by tenant authorization, connection mode, capability policy, Gates, Effects, and Evidence.

This is especially important because our architecture uses Sprites for untrusted agent-generated code and Fly Machines for trusted control-plane/runtime work. We should not accidentally make production business integrations dependent on a Sprite's organization-level authorization.

## **4. The integration model Miniapp should own**

I would preserve the existing architecture's concepts rather than introduce another collection of platform primitives.

| Concept               | Responsibility                                                                        |
| --------------------- | ------------------------------------------------------------------------------------- |
| **Provider**          | External service, such as GitHub, Slack, HubSpot, or QuickBooks                       |
| **Capability**        | Provider-neutral, typed operation that an Automation can request                      |
| **Connector Adapter** | Versioned Go implementation translating a Capability into provider-specific API calls |
| **Connection**        | Tenant-owned authorization and account binding for a provider and environment         |
| **Credential Broker** | Secure storage, rotation, revocation, and short-lived credential leases               |
| **Attestation**       | Evidence that an adapter conforms to its declared contract and permitted behavior     |

For example:

```
Automation
  └── Capability: customer.record.update
        ├── HubSpot Connector Adapter
        ├── Salesforce Connector Adapter
        └── GoHighLevel Connector Adapter

Tenant A
  ├── HubSpot Connection
  └── Salesforce Connection

Tenant B
  └── GoHighLevel Connection
```

The platform does not need to know what a customer record means. It needs to know which declared Capability is being invoked, which adapter implements it, which Connection is authorized, and what execution policy applies.

This also preserves the architecture's provider-independent Capability and Connector relationship.&#x20;

roadmap7_z.md



**Do not introduce&#x20;**`Integration`**&#x20;as another core runtime abstraction.** Integration should be a first-class product and architectural area, with the existing Capability, Connector, and Connection concepts underneath it.

## **5. What the coding agent should integrate with**

There is another important piece: Miniapp Studio itself should expose an agent-facing integration surface.

I recommend that Prompt 38 investigate and design a first-party **Studio MCP/API interface**.

This would let Claude Code, Codex, OpenCode, and other supported agents interact with Miniapp Studio through authorized tools, rather than each agent inventing its own way to manipulate Studio's database or call internal services.

For example, an agent could:

- Discover available Skills, Capabilities, Connectors, and Connections.
- Create or modify a draft Automation.
- Validate an Automation and inspect the deterministic validation report.
- See which provider operations are available to a tenant.
- Request activation approval.
- Inspect execution status, Effects, failures, and Evidence.

The MCP interface is an agent-facing transport, not a second business-logic implementation. It should call the same authorized domain services as the Studio UI and API. Our existing Miniapp framework already has an MCP transport, so the implementation plan should audit and reuse that where it fits.

Critically, the agent can propose and operate within its authorization, but it cannot approve its own consequential actions, retrieve raw provider credentials, or bypass the runtime's Effect and Evidence mechanisms.

The distinction is:

- **MCP gives the agent tools to interact with Miniapp Studio.**
- **Miniapp Connectors give Automations governed access to external providers.**
- **Fly Sprites Connectors give Sprite-hosted agents controlled access to external APIs.**

Those are three different contracts.

## **6. What I want Prompt 38 to nail down**

I would add a dedicated **Integration Architecture and Ecosystem** deliverable to Prompt 38. It should be design work first, based on actual repository inspection and current official documentation.

Its requirements should include:

1\. **Integration taxonomy:** clearly distinguish coding-agent MCP/plugins/skills, Fly MCP, Fly Sprites Connectors, Miniapp Connector Adapters, and tenant Connections. Map overlap without conflating authority or credentials.

2\. **Provider discovery and catalog:** distinguish publicly listed providers, Fly organization-configured connectors, per-Sprite authorization, Miniapp-supported adapters, and tenant-configured Connections. Our earlier design already established that catalog visibility, configured state, and actual authorization must not be collapsed.&#x20;

miniapp-studio-consolidated-direction-v3.md



3\. **Connection lifecycle:** define discovery, OAuth/API-key setup, authorization scopes, testing, tenant assignment, environment binding, health checks, credential rotation, revocation, and reconnection.

4\. **Capability discovery and conformance:** define how adapters advertise supported operations, schemas, effect classifications, provider-specific deviations, compatibility, and attestations. A provider being connected must never mean every operation is automatically authorized.

5\. **Credential ownership and isolation:** explicitly distinguish Fly organization credentials, developer credentials, agent session credentials, and tenant provider credentials. Tenant credentials go through F0's broker. No raw secrets in agent context, Skills, Automation definitions, generated code, Sprite filesystems, logs, or Evidence.

6\. **Custom integrations:** support a path for providers without native adapters, but do not turn it into an unrestricted HTTP proxy. Require declared methods, paths, schemas, authentication rules, operation scopes, and egress protections.

7\. **Events and polling:** integrate provider webhooks, connection-specific event routing, and polling into the same Trigger architecture, preserving the webhook and polling contracts from the consolidated review.

8\. **Operational reliability:** account for token expiry, provider rate limits, retries, idempotency, ambiguous outcomes, reconciliation, provider outages, and connection revocation during active Runs.

9\. **Agent compatibility:** decide the supported integration surface for Claude Code, Codex, OpenCode, and other relevant coding agents. MCP should be evaluated as the portable baseline, with client-specific plugins and Skills where they provide meaningful improvements. Do not assume all agent clients have identical configuration, authentication, or confirmation behavior.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://code.claude.com\&sz=32)

Claude Code Docs+1



10\. **Acceptance tests:** prove that an agent can use a Fly connector from a Sprite without possessing its raw credential, while a tenant Automation can independently invoke a provider through its own Connection, broker lease, policy, Effect, and Evidence path.

## **7. My recommended product experience**

I would make **Integrations** a prominent Studio area, but organize it by purpose:

## **Integration Center**

**Agent Tools**

MCP servers, plugins, Skills, and supported agent integrations.

**Fly Infrastructure**

Fly MCP, SDKs, CLI, Sprite and Machine access.

**Sprite API Connectors**

Fly-managed external API connections, organization configuration, Sprite access, and endpoint permissions.

**Business Integrations**

Miniapp provider adapters, tenant Connections, supported Capabilities, scopes, health, and authorization.

**Custom Provider**

Declare and configure a provider-specific API adapter where no native integration exists.

A user should be able to understand not merely that Salesforce is listed, but that a Salesforce adapter is supported, the tenant has authorized an account, the required scopes are available, a particular Capability is supported, and that Capability is permitted in the selected environment.

That is what makes integration a platform capability rather than just a directory of logos.

## **My recommendation for Prompt 38**

**Make integration a first-class design track, but do not implement a full integration marketplace or dozens of provider adapters as part of the planning assignment.**

The planning assignment should produce the integration architecture, contracts, lifecycle, trust boundaries, agent-interface strategy, provider-adapter strategy, and acceptance tests. It should also explicitly reconcile the older Fly-centric connector design with the newer multi-tenant RPA architecture.

The central design principle should be:

> **An agent's access to a tool, a Sprite's access to an API, and an Automation's authority to perform a business operation are independent permissions. Miniapp Studio must govern the last one itself, regardless of which agent, compute platform, connector gateway, or provider is involved.**

That gives us a genuinely extensible integration architecture without making Miniapp Studio dependent on Fly's connector catalog, any particular coding agent, or a single provider ecosystem.