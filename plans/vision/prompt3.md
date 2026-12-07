# Task: Cement Studio's Domain-Agnostic Architecture Principle

Act as the principal architect and architectural-governance maintainer of Miniapp Studio.

## 1. The non-negotiable principle

Establish and preserve this as a foundational, permanent architectural principle:

**Miniapp Studio is domain-agnostic. It must not attempt to model, own, standardize or encode business-domain concepts or industry-specific workflows. It provides the smallest generic abstraction necessary to let coding agents generate, validate, govern and deliver Miniapps.**

The governing design philosophy is:

# Maximal Engine, Minimal Interface

- Build a powerful, reusable underlying engine.
- Expose the minimum concepts and operations necessary to coding agents.
- Prefer simple, composable generic mechanisms over specialized abstractions.
- Do not introduce abstractions without a demonstrated need.
- Do not build features into Studio merely because one Miniapp needs them.
- Do not make the user or coding agent understand unnecessary Studio internals.

The purpose of Studio is to govern how software is built, not to understand or run every kind of business.

## 2. Draw a permanent boundary between Studio and Miniapps

### Studio owns generic software-development infrastructure

Studio may own and govern:

- User intent and acceptance contracts.
- Miniapp API v3 and execution classes.
- Skills, templates, framework versions and SDK contracts.
- Generic capabilities, permissions and authorization.
- Project identity, lifecycle and orchestration state.
- Execution isolation and resource limits.
- Validation, conformance, evidence and audit.
- Budget enforcement and protected operations.
- Provider integration mechanisms.
- GitHub, deployment and operational lifecycle.

These are generic mechanisms required to generate and govern arbitrary Miniapps.

### Miniapps own their business domains

Each generated Miniapp owns its own:

- Business entities and domain models.
- Business-specific database schemas.
- Business rules, calculations and workflows.
- Industry-specific terminology and data structures.
- Business approval processes.
- Customer-facing and operator-facing behavior.
- Domain-specific integrations and acceptance scenarios.

Examples include payroll, recruitment, invoicing, inventory, CRM, customer onboarding and appointment scheduling.

These examples must not become hardcoded Studio domain models.

Studio should not introduce central concepts such as `Invoice`, `Employee`, `PayrollRun`, `CustomerLead` or `Appointment` merely because generated Miniapps use them.

A Miniapp may define all these concepts independently within its own domain.

### Important nuance: generic capabilities versus domain modeling

Studio is allowed to manage generic capability metadata, provider adapters, authorization scopes, budgets and effects.

For example, Studio may authorize a provider operation identified as `crm.read` without understanding what a lead, contact or customer means.

The capability framework governs whether the operation is permitted. The Miniapp owns the meaning and business consequences of the data.

Do not confuse domain-agnostic architecture with an inability to integrate with domain-specific providers.

## 3. Preserve API v3 as the universal Miniapp boundary

Every generated Miniapp must follow the approved API v3 contract, applicable execution class, T1 and K1–K8 requirements.

This is mandatory.

Studio must enforce compliance through:

1. Framework and contract discovery through MCP.
2. Approved skills and canonical templates.
3. Admission rules.
4. Derived-contract comparison.
5. Immutable source registration.
6. Independent conformance and security validation.
7. Evidence-bound acceptance and release gates.

The coding agent may choose how to implement business logic within the framework, but it cannot redefine API v3 or declare a nonconformant Miniapp acceptable.

Studio validates generic framework compliance. It does not need to understand the specific business semantics to perform that validation.

Business-specific acceptance criteria come from the user's intent and the individual Miniapp's own tests.

## 4. Cement the principle into durable repository memory

Do not rely on this conversation or an individual agent's temporary memory.

Inspect the repository's existing instruction and architecture documentation. Use the established conventions and make the smallest coherent set of changes.

At minimum:

1. Record the principle as a normative architectural decision in the ADR system, using the next valid ADR identity after inspecting existing records.
2. Add a concise, prominent rule to the root `AGENTS.md` so every future coding agent encounters it.
3. Link the ADR from the relevant architecture documentation.
4. Ensure the Studio framework's MCP discovery surface communicates this principle to connected coding agents.
5. Incorporate the rule into relevant agent skills, particularly intent analysis, planning, Miniapp scaffolding, implementation and validation, without duplicating large blocks of instructions.

If an existing document already establishes the same rule, strengthen and cross-reference it instead of creating duplicate documentation.

The repository documentation is the shared source of truth across OpenCode, Claude Code, Codex and other supported agents. Harness-specific memories may point to it, but must not become competing authorities.

Do not modify frozen `vision2.2.md`, approved `plan2.md`, API v3, T1 or K1–K8 merely to restate this principle. Use an additive ADR and appropriate documentation references.

## 5. Establish an architectural decision filter for all future work

From now on, before introducing a feature, schema, package, interface, skill or abstraction, evaluate:

**A. Is this a generic Studio responsibility?**

Does it help govern arbitrary Miniapp development, rather than solve the business problem of one particular Miniapp?

**B. Does it belong to a Miniapp instead?**

Could the functionality be implemented as ordinary Miniapp domain logic without changing Studio?

**C. Is the abstraction genuinely necessary?**

Is there an established cross-domain requirement, or are we generalizing prematurely from one example?

**D. Can an existing generic mechanism solve the problem?**

Prefer extending existing contracts, capabilities, permissions, templates and validators over introducing a new subsystem.

**E. Does this increase unnecessary complexity?**

Can the same outcome be delivered with fewer abstractions, interfaces, tools or user decisions?

Apply these rules:

- If it is business-domain logic, put it in the Miniapp.
- If it is a reusable software-generation or governance mechanism, consider it for Studio.
- If its generic value is unproven, keep it outside Studio core.
- If an abstraction exists only for one demonstration, do not promote it into a Studio-wide contract.
- If a feature violates frozen architecture, reject it or escalate the actual conflict.

Do not turn these questions into a heavyweight approval ceremony. Use them as lightweight engineering judgment and document only consequential decisions.

## 6. Audit current Studio work for violations

Inspect the existing repository and the ongoing v2.2 implementation.

Look for:

- Business-specific tables or entities in the Studio Orchestration Store.
- Industry-specific business rules embedded in Studio Core.
- Studio skills that assume a particular business domain.
- Domain-specific assumptions embedded in generic templates.
- MCP tools that expose unnecessary business-domain concepts.
- Validators that attempt to enforce business rules centrally rather than framework contracts.
- Duplicated domain functionality that belongs in generated Miniapps.

Classify findings:

- `VIOLATION`: actual domain-specific responsibility has entered Studio's generic core.
- `ACCEPTABLE_FIXTURE`: a domain-specific example used only for testing or demonstration.
- `GENERIC_INTEGRATION`: provider-specific integration correctly exposed through generic capability and authorization mechanisms.
- `OPPORTUNITY`: possible simplification, but no architectural violation.

Only remediate genuine violations within the authorized scope. Do not undertake broad refactoring or destabilize proven functionality merely to make the architecture look cleaner.

Do not mistake the existing golden-intent corpus for a domain-specific Studio model. Its examples are fixtures used to test generic intent interpretation and framework enforcement.

## 7. Apply this principle to all subsequent development

For every future Studio phase:

- Keep Studio's core domain-agnostic.
- Generate business-specific schemas and behavior inside each Miniapp.
- Reuse API v3 and the established framework contracts.
- Prefer generic, versioned and governed skills.
- Keep the MCP surface as simple as possible.
- Let the coding agent make implementation decisions within Studio's authority boundaries.
- Let Studio independently validate framework compliance.
- Avoid introducing a new engine or authority when an existing generic mechanism is sufficient.

The principle applies to architecture, database design, packages, MCP tools, skills, templates, validators, documentation and future feature proposals.

## 8. Execution instructions

Work autonomously within the existing approved repository workflow.

- Read all applicable `AGENTS.md` files first.
- Respect the zero-CLI rule and established Taskfile-first process.
- Follow the canonical TODO pattern.
- Follow existing secrets-management rules.
- Preserve dirty and uncommitted work.
- Do not change frozen contracts or approved plans.
- Do not commit, push, merge, release or deploy without explicit authorization.
- Do not restart completed reviews or demand approval for ordinary reversible documentation changes.

Escalate only if a genuine architectural conflict or mandatory owner decision exists.

Do not stop ongoing Phase 0 progress for cosmetic documentation work.

## 9. Completion criteria

Report:

1. Exact durable documents updated or created.
2. The ADR recording this principle.
3. The root `AGENTS.md` instruction added or updated.
4. How future coding agents discover the principle through Studio and its skills.
5. Results of the domain-boundary audit.
6. Any actual violations found and remediated.
7. Any remaining issues, classified by severity.
8. Confirmation that API v3, T1, K1–K8 and the approved v2.2 architecture remain untouched.

The final result must make it difficult for a future coding agent to accidentally turn Studio into a domain-specific business platform.

**The enduring rule: Studio provides the engine and the guardrails. The user's intent determines the business domain. Each Miniapp owns its domain. Keep the engine maximally capable and the interface minimally complex.**


## prompt

we need to implement API v3 and security now, the target should be continuing the Mom n Pop example to demo its class A - D capabilities, that is my end goal, how does this fold into our current task now?


## answer

This gives Miniapp Studio a much clearer implementation target. I would make **Mom n Pop the primary end-to-end reference Miniapp for proving Studio's API v3 and security framework across Classes A–D.**

The important distinction is that Studio remains domain-agnostic. Mom n Pop is the application we use to prove the framework, not a reason to put Mom n Pop's business logic into Studio.

## **1. Two products, two responsibilities**

## **Miniapp Studio — the generic engine**

Owns the universal framework and enforcement:

- API v3 and execution contracts
- T0/T1 security and K1–K8
- Capabilities and authorization
- Skills, templates and SDK
- Admission, validation and evidence
- Lifecycle and deployment controls

## **Mom n Pop — the reference application**

Owns its own business domain:

- Business entities and database
- Business rules and calculations
- Domain-specific operations
- Its own Class A–D Miniapp implementations
- Business-specific acceptance tests

Studio must be capable of generating other Miniapps without knowing anything about Mom n Pop.

## **2. Change the implementation priority**

The existing plan identifies API v3 admission as incomplete, with derived-contract comparison and independent `Verify` authority still missing. It also keeps Class C/D behind SG-1 and OD-1/OD-2.&#x20;

plan2(20261206-045149).md



I recommend this execution sequence:

1. **Finish Phase 0**

   Complete the remaining live MCP owner configuration. The corpus is approved. Record the domain-agnostic principle in the appropriate architectural documentation without reopening frozen plans.
2. **Implement API v3 and security enforcement**

   Complete the generic admission system, derived-contract verification, snapshot-bound validation, T0 authorization and required T1/K1–K8 enforcement.

   This is the most important engineering priority. Templates and generated code must not get ahead of the mechanisms that judge them.
3. **Continue Mom n Pop — Classes A and B**

   Use the existing application to prove ordinary operations and durable background jobs through the real API v3 framework.

   Studio must independently validate the resulting Miniapp.
4. **Unlock Class C**

   Implement and prove SG-1 requirements, then demonstrate actual batch execution in Mom n Pop.

   Do not merely demonstrate that Studio rejects Class C. Demonstrate a functioning, conformant Class C implementation.
5. **Unlock Class D**

   Resolve and prove OD-1 and OD-2, then demonstrate actual durable workflow execution in Mom n Pop.

   Again, a refusal test is not a substitute for a functioning Class D demonstration.
6. **Complete the A–D demonstration**

   Run the full Mom n Pop example through Studio's contracts, security controls, validators and lifecycle. Establish reproducible evidence that all four execution classes work.

## **3. What changes in the current plan?**

I would not discard the approved `plan2.md`. Its Phase 0 work and generic Studio foundations remain valuable.

But its original MVP boundary is no longer sufficient to represent your ultimate demonstration target.

We should make one deliberate roadmap adjustment:

| Existing direction                                 | Revised direction                                               |
| -------------------------------------------------- | --------------------------------------------------------------- |
| Class A/B Studio MVP                               | A/B as the first usable milestone                               |
| Class C/D deferred                                 | Actively implement their readiness gates                        |
| Summarizer and Slack as golden examples            | Retain as generic intent tests                                  |
| Mom n Pop as reference input                       | Make it the primary A–D integration demonstration               |
| API v3 enforcement developed as part of generation | Prioritize API v3 and security as foundational engineering work |

The existing golden corpus should remain. It tests whether Studio understands generic intent correctly. Mom n Pop tests whether Studio can actually govern a real application across the execution model.

## **4. What must not happen**

There are four architectural traps I would explicitly prohibit.

1. Do not put Mom n Pop business entities, payroll rules or other domain logic into Studio Core.
2. Do not build separate implementations of Class A–D inside Studio and Mom n Pop. There must be one authoritative API v3 execution contract.
3. Do not bypass SG-1, OD-1 or OD-2 simply to obtain a visually impressive A–D demo.
4. Do not create another workflow engine or effect journal to support Class D. Preserve the existing authority and K1–K8 architecture.

## **5. My recommendation**

Make this the new engineering north star:

> **Build Miniapp Studio as a domain-agnostic, secure, API v3 development framework. Prove its completeness by continuing Mom n Pop as the reference Miniapp, progressively demonstrating real Class A, B, C and D capabilities under the same universal contracts and guardrails.**

This is a meaningful adjustment to the approved implementation roadmap, particularly the timing of Class C and D. Preserve `plan2.md` as the approved baseline and record a focused roadmap amendment rather than silently changing its scope.

Most importantly, we should now optimize for **working API v3, proven security and a functioning Mom n Pop A–D demonstration**, not more planning and review cycles.