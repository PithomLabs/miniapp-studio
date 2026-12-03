The central architectural move I recommend is to make **Miniapp Studio a business-application framework and factory, not an AI-agent framework**.

A generated Miniapp should be an independently executable Go business-logic service. It may use an LLM, agents, tools, or workers, but those are optional capabilities—not the identity or foundation of the application.

The author should primarily write domain concepts: business rules, policies, use cases, and steps. Studio should supply the repetitive and safety-critical infrastructure around them: persistence conventions, execution lifecycle, authorization hooks, validation, retries, idempotency, observability, testing, and deployment packaging.

There is an important boundary in the attached material: keep the kernel deliberately small. The right place to absorb most of the patterns is a **versioned, conformance-tested Go framework above the kernel**, with Studio-generated applications required to use its contracts and defaults. This gives you strong enforcement without turning every useful shared library into another kernel primitive.

## **1. The architecture I would build**

I would organize Miniapp Studio around four layers, with a clear division of responsibility.

Studio control plane

**Miniapp Studio**

Defines the application, validates its specification, generates the project, enforces admission rules, runs verification, and handles approval and deployment.

T1 — Blessed Go libraries

**Miniapp Foundation**

Reusable, tested capabilities for business applications: policy, approvals, HTTP boundaries, evidence, execution helpers, security, and optional AI integration.

T0 — Kernel

**K1–K8**

The small, stable foundation for authorization, isolation, durability, idempotency, receipts, audit, and execution coordination.

Generated data plane

**Independently executable Go Miniapp**

Owns its business domain, its own PostgreSQL database, business policies, integrations, and customer-facing operations. It runs independently of Studio after handoff.

The important distinction is that **Studio generates and governs the application; the application executes the business process**.

A coding agent may help create the application, but it is not part of the generated application's required runtime. A Miniapp can be entirely deterministic, with no model dependency, no agent loop, and no agent session.

This is consistent with one of the most important findings in `patterns2`: none of the five examined applications actually depends on an autonomous coding agent. They use deterministic application code with models as bounded components where useful. The document explicitly argues against placing an agent runtime in the kernel.&#x20;

patterns2.md

patterns3.md



## **2. First: establish a permanent kernel growth policy**

I strongly agree with `patterns3` here. The kernel must not become a dumping ground for every useful feature.

Its five admission tests are the right constitution:

| Test                    | Question                                                                   |
| ----------------------- | -------------------------------------------------------------------------- |
| Generic                 | Does the contract avoid business-domain concepts?                          |
| Irreducible             | Does implementing it in userland leave a real security or correctness gap? |
| Boundary-bearing        | Does it protect authority, isolation, or durability?                       |
| Freezable               | Can its types, errors, and ordering guarantees remain stable?              |
| Post-handoff autonomous | Does it work on Miniapp-owned resources without live Studio?               |

All five must pass. Shared code, high demand, or implementation convenience is not sufficient.&#x20;

patterns3.md



### **The four growth destinations**

| Destination               | What belongs there                                                              | Admission rule                                                          |
| ------------------------- | ------------------------------------------------------------------------------- | ----------------------------------------------------------------------- |
| **T0 — Kernel**           | K1–K8 and formally ratified contract changes                                    | All five tests plus formal ADR, conformance evidence and owner approval |
| **T1 — Blessed userland** | Versioned Go libraries shipped by Studio                                        | Repeated real need, stable API, measurable reuse and conformance suite  |
| **T2 — Recipes/specs**    | MiniappSpec extensions, security conventions, runbooks, test fixtures           | Documented convention with enforcement through templates or review      |
| **KILL**                  | Features that introduce unnecessary authority, complexity or duplicated systems | Explicitly prohibited, with the reason recorded                         |

patterns3.md

My interpretation of the two documents is important:

- `patterns2` identifies real repeated needs across the applications.
- `patterns3` correctly rejects the idea that repeated needs automatically belong in the kernel.
- Repeated patterns are evidence for T1, not a justification for T0.

In particular, the verdict algebra proposed in `patterns2` as potentially kernel-level belongs in T1. K3 answers whether an actor may perform an operation. Business policy answers what should happen to a particular proposal. These are different responsibilities.&#x20;

patterns3.md



**Current-state correction:** `patterns3` still describes K3-TX as proposed/in-flight. That portion is now historical. ADR-Kernel-0001 v6 has since been ratified and implemented, according to the latest project state. The growth policy should record K3-TX as completed, not treat it as open work.

I would create a canonical document:

`docs/architecture/kernel-growth-policy.md`

It should become the decision reference for every future kernel proposal. The existing `patterns3` can remain the research and rationale document; the growth policy should be the concise, normative rule.

## **3. Build the T1 Miniapp Foundation**

This is where I would invest most of the engineering effort.

The attached documents identify ten T1 modules. I agree with the general allocation, but I would implement them incrementally rather than build ten packages just because they appear in a table.

patterns3.md

Here is how I would organize them.

### **The common foundation**

| Library     | Responsibility                                                                  | Why it matters                                            |
| ----------- | ------------------------------------------------------------------------------- | --------------------------------------------------------- |
| `policy`    | Pure verdicts, worst-wins aggregation, thresholds, effect classification        | Business decisions remain deterministic and testable      |
| `approvals` | Approval categories, proposals, edits, expiry, decisions and execution receipts | Consequential actions get a safe human approval lifecycle |
| `httpbound` | Route registry, strict JSON, body limits, auth hooks and degraded responses     | Every HTTP entry point starts with secure defaults        |
| `webauth`   | Session cookies, CSRF protection, security headers and rate limits              | Miniapps do not reinvent browser security                 |
| `evidence`  | Run records, decisions, refusal records, receipts, status and stale indicators  | Every important action is explainable and traceable       |
| `ministd`   | Atomic writes, validated IDs, intake validation, singleflight and safe helpers  | Removes repetitive low-level plumbing                     |
| `evalkit`   | Adversarial fixtures, fault injection and production-path test helpers          | Makes security claims executable                          |

These are the capabilities every Miniapp should be able to reuse. Not every application needs every package enabled, but a generated application should have to explicitly declare why it is not using a capability when that capability is required by its operations.

### **Execution and workflow capabilities**

The `runlib` proposal is valuable, particularly the idea of bounded execution and shared step functions.

I would put an important restriction on it, though: **do not create a general workflow engine**.

The library should offer explicit, caller-driven functions for:

- Running named business steps.
- Recording step outcomes.
- Executing bounded independent work.
- Applying per-task time and resource limits.
- Claiming scheduled work safely.
- Releasing resources on every success and failure path.
- Reconciling ambiguous external outcomes.
- Preventing automation loops.

The Miniapp itself owns its use-case and step ordering. The library owns the mechanics. No hidden background lifecycle, dynamic workflow interpreter, or new durable scheduler.

That reconciles two principles in the documents: the desire to eliminate repetitive workflow plumbing, and `patterns3`'s requirement that T1 modules remain libraries that are called rather than frameworks that own the process lifecycle.&#x20;

patterns2.md

patterns3.md



### **Optional AI capabilities**

I would isolate AI into `aillib`, a completely optional T1 capability.

It can provide:

- Provider-neutral HTTP gateway clients.
- Typed model responses.
- Fixed-tool execution loops.
- Per-tool and per-run budgets.
- Context fitting that preserves untrusted-data provenance.
- Model routing based on declared capabilities.
- Explicit mock and degraded modes.
- Skill/playbook validation and tool allowlists.

A Miniapp without AI should not import `aillib`, require an LLM credential, or contain an AI subsystem.

A Miniapp with AI should still be a deterministic business application. The model produces a proposal. Domain code validates and evaluates it. The model does not acquire authority merely by producing a convincing answer.

The five-application analysis supports this distinction: its recommended architecture makes models bounded inputs and explicitly rejects an agent runtime as a kernel responsibility.&#x20;

patterns3.md



## **4. The generated Miniapp should have a business-first structure**

I would standardize the generated project around a small number of understandable Go packages.

For example:

```
miniapp/
├── cmd/
│   └── miniapp/
│       └── main.go
│
├── internal/
│   ├── domain/
│   │   ├── lead.go
│   │   ├── customer.go
│   │   └── estimate.go
│   │
│   ├── policy/
│   │   └── estimate_policy.go
│   │
│   ├── app/
│   │   ├── intake_lead.go
│   │   ├── create_estimate.go
│   │   └── approve_estimate.go
│   │
│   ├── steps/
│   │   └── followup.go
│   │
│   ├── adapters/
│   │   ├── postgres/
│   │   ├── crm/
│   │   └── ai/              # only when declared
│   │
│   └── transport/
│       └── http/
│
├── migrations/
├── tests/
│   ├── contract/
│   ├── integration/
│   └── eval/
│
├── miniapp.json
├── go.mod
├── Taskfile.yml
└── README.md
```

The important rule is that the developer writes the domain and application logic, not another implementation of session security, idempotency, run records, request parsing, retries or resource limits.

The directory structure is a convention, not an invitation to add layers for their own sake. A simple application should remain simple.

### **The single execution path**

Every entry point should invoke the same application use case.

**HTTP request / CLI / scheduled tick / event**

**Application use case**

The canonical business operation

**Domain policy**

Validate, classify, decide

**Optional AI proposer**

Return typed proposals, never authority

**Approval and execution boundary**

K3 authorization, K5/K6 execution safety, K8 receipts

**Miniapp PostgreSQL + provider effects + evidence**

HTTP handlers should not contain business decisions. Scheduled jobs should not duplicate use cases. CLI commands should not become a second implementation.

This is the practical significance of P9: one application operation, many entry points.&#x20;

patterns2.md



## **5. What the framework must enforce**

This is the critical difference between shipping reusable packages and actually achieving your vision.

A developer can ignore documentation. A coding agent can ignore recommendations. Generated applications need mechanically enforced contracts.

I would make `studio app check` the admission gate for every generated Miniapp.

| Area               | Enforcement                                                                                     |
| ------------------ | ----------------------------------------------------------------------------------------------- |
| Dependencies       | Pin T1 versions; reject private kernel imports and unapproved dependency changes                |
| Business decisions | Use the blessed `policy` implementation or pass its conformance suite                           |
| HTTP ingress       | Declared routes, strict request shapes, body-size limits, authentication and method enforcement |
| Authorization      | No ad-hoc authorization bypass around K3                                                        |
| Side effects       | Declare effect category, idempotency behavior, credentials and approval requirements            |
| Secrets            | Detect accidental inclusion in source, prompts, logs, manifests and artifacts                   |
| Persistence        | Use the Miniapp-owned database; prohibit hidden dependencies on Studio Neon                     |
| Workflow           | Use canonical use cases and explicit execution boundaries                                       |
| Evidence           | Persist failures, denials, decisions, receipts and relevant execution outcomes                  |
| Testing            | Required unit, integration, race, fault-injection and adversarial suites                        |

The admission mechanisms proposed in `patterns3` are especially important: lint against duplicated policy implementations, require route registry usage for HTTP applications, prohibit production imports of test-only eval helpers, and demand conformance tests when a Miniapp substitutes its own implementation.&#x20;

patterns3.md



I would also require every generated app to have a capability manifest in `miniapp.json`. It should declare whether the application has HTTP ingress, external writes, scheduled work, human approvals, AI calls, file intake, and other relevant capabilities.

The manifest becomes the bridge between the MiniappSpec, generated source, security checks, and deployment configuration. If the source uses a capability that is not declared, admission fails.

**Do not make T1 an unreplaceable prison.** The attached growth-policy document has the right idea: a developer can replace a blessed implementation, but only by passing its conformance suite and recording a reason.&#x20;

patterns3.md



## **6. The best additional features—and the necessary restrictions**

Some of the patterns are especially valuable, but I would not implement them indiscriminately.

| Pattern                                       | My decision                                                                                                                                    |
| --------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------- |
| Pure business policy and worst-wins decisions | Adopt as T1; mandatory when the application has consequential policy decisions                                                                 |
| Human approval lifecycle                      | Adopt as optional T1; required for operations whose policy mandates human review                                                               |
| Conservative effect classification            | Adopt; unknown operations must not silently inherit low-risk permissions                                                                       |
| Untrusted-evidence escalation                 | Adopt for AI-enabled and evidence-consuming workflows; preserve provenance through truncation and summarization                                |
| Strict HTTP boundary                          | Adopt for all generated HTTP applications                                                                                                      |
| Bounded workers                               | Adopt only for workloads that benefit from parallel execution                                                                                  |
| Claim-then-deliver                            | Adopt for scheduled or asynchronous external effects                                                                                           |
| Delivery reconciliation                       | Adopt when an external provider can return ambiguous outcomes; never blindly retry an unknown effect                                           |
| Restore barrier                               | Adopt as an operational contract when a restore could erase delivery evidence                                                                  |
| Item-level undo                               | Provide types and explicit reversal hooks, but leave compensation semantics to the business domain                                             |
| Status/stale indicators                       | Adopt as the standard operational status contract                                                                                              |
| Model routing/context fitting                 | Optional AI library                                                                                                                            |
| Skills and tool-scoped playbooks              | Optional AI/automation capability, not an app requirement                                                                                      |
| Canaries/honeytokens                          | Optional security detection; never treat them as a substitute for isolation                                                                    |
| Checkpoint/rewind                             | Use where the execution environment genuinely supports verified restoration; do not promise that filesystem rollback reverses external effects |

Two points deserve particular attention.

**First, approval is not just a Boolean.** It is a lifecycle: classify, propose, edit, decide, expire, record the receipt and execute once. But Miniapp business approval must remain separate from Studio's approval of generated source or deployment. They have different principals, stores and authority.

**Second, delivery is not the same as a decision.** A kernel journal can durably record an execution decision while the provider's actual outcome remains ambiguous. Stable idempotency keys, reconciliation and honest `UNKNOWN` states are essential. The restore barrier should only be introduced when the real Miniapp backup/restore topology can erase evidence; I would not blindly copy Hearth's filesystem-specific journal into every Go application.&#x20;

patterns2.md

patterns2.md



## **7. What the developer experience should look like**

The target should be a generated app where the first-party infrastructure already works, and the developer starts with a meaningful business operation.

For example, consider the Mom-n-Pop business application.

## **Mom-n-Pop: lead-to-estimate**

1. **Lead intake**

   Receive a lead and validate its required business fields.
2. **Create CRM record**

   Persist the lead and use the configured CRM adapter.
3. **Calculate estimate**

   Apply deterministic business rules and pricing policy.
4. **Owner review**

   Create a typed proposal with an explicit approval policy.
5. **Execute and record**

   Write the approved result, protect against duplicate effects, and persist the receipt.

**Optional AI extension**

Extract structured lead details from unstructured customer messages. The model only proposes fields; validation and estimate rules remain application code.

Works without AI

This is the kind of reference application I would use to prove that Studio generates a business application rather than an agent.

The developer should spend time writing the estimate rules, eligibility conditions, customer-specific logic, and approval rules. The framework should handle transport, persistence boundaries, execution records, error handling, security, and testing conventions.

The result should not require an AI agent to operate. The optional AI component simply becomes another adapter used by the business application.

## **8. An implementation sequence that avoids building a second platform**

I would not attempt all 10 T1 modules in one release. I would prove the architecture through one end-to-end generated application, then extract reusable components from the real implementation.

1. **Phase 0 — Freeze the growth policy**

   Deliver `kernel-growth-policy.md`, T0/T1/T2/KILL rules, T1 ownership and dependency rules, and the admission checklist.

   Update the K3-TX status to reflect its ratification and completion.
2. **Phase 1 — Build the deterministic Miniapp foundation**

   Implement the first essential libraries: `policy`, `evidence`, `httpbound`, `ministd`, and the necessary `approvals` capabilities.

   Establish shared conformance tests and static admission checks.
3. **Phase 2 — Prove the business application model**

   Generate and implement the Mom-n-Pop lead-to-estimate application, with its own PostgreSQL database, domain logic, approval flow, integration, and tests.

   No AI or agent runtime is required.
4. **Phase 3 — Add execution capabilities**

   Introduce caller-driven `runlib` helpers, bounded workers where needed, scheduled work and delivery reconciliation.

   Prove crash, retry, cancellation and recovery behavior.
5. **Phase 4 — Add optional AI capabilities**

   Build `aillib`, tool-loop constraints, untrusted-evidence handling, budget controls, context fitting and model routing.

   Demonstrate that the same business application works with AI disabled.
6. **Phase 5 — Make it the default Studio generation path**

   Refine the golden template, developer guides, security checks and CI gates.

   Measure the reduction in non-business code and validate with a second independent application.

This follows the leverage-based phases in `patterns2`, while ensuring that the foundation first proves the ordinary non-AI business-application use case.&#x20;

patterns2.md



### **What counts as success?**

I would keep the attached document's quantitative tests, with a few additions:

| Metric                 | Target                                                                    |
| ---------------------- | ------------------------------------------------------------------------- |
| Golden template        | Under 500 author-visible lines                                            |
| Non-business code      | At least 60% reduction against a hand-built baseline                      |
| Functional equivalence | Same business decisions and adversarial test outcomes                     |
| Framework duplication  | Zero D07-style duplicate-then-extract findings                            |
| Kernel growth          | Zero new public kernel surface without the formal admission process       |
| AI optionality         | Reference business app passes all non-AI tests without any model provider |
| Reliability            | Conformance, fault-injection, recovery and race tests green               |



patterns2.md

patterns3.md



## **9. My strongest recommendation**

I would make one product principle the foundation of all future decisions:

> **Miniapp Studio generates business applications. AI is an optional capability of a business application, not its defining runtime architecture. The developer owns business meaning; Studio owns the mechanics, guardrails, and proven defaults.**

That produces three distinct kinds of autonomy:

1. **Studio autonomy:** it generates, verifies, packages and deploys within explicit owner-authorized scope.
2. **Application autonomy:** the generated Go Miniapp executes its deterministic business processes independently after handoff.
3. **Optional AI autonomy:** an AI component may propose or perform explicitly permitted bounded actions, but it does not own the application's authority, policy or durable lifecycle.

The documents make a strong case for the direction, but I would not turn every proposed feature into an immediate implementation task. Their authors themselves label the material as a proposal, and some cross-language observations are based on project documentation rather than line-by-line code inspection. The right next step is to validate each proposed T1 capability through its Go conformance suite and a real generated application.&#x20;

patterns2.md



**My recommendation is to make the deterministic Mom-n-Pop application the first golden-path proof, then let its actual implementation determine which T1 libraries are mature enough to become blessed.** That prevents Studio from becoming a large framework that merely replaces the boilerplate it was meant to eliminate.

The end state is simple: a developer describes a business process, writes its domain rules, and gets a secure, durable, testable, independently executable Go application—whether or not that application ever calls a model.&#x20;


## prompt

continue where we left off here: there is one important hard rule to be made here, I want the framework to be agnostic of tech stack except Postgres, Neon, DBOS and Riverqueue per my class A - D categories, is that enforceable here

## answer

**Yes. This is enforceable, but it needs to be expressed as an architectural invariant and backed by automated admission gates—not left as a general design preference.**

I would make the rule:

> **Miniapp Studio is technology-agnostic by default, with an explicitly closed and mandatory infrastructure substrate. PostgreSQL is the only supported database engine; Neon is the standard managed PostgreSQL platform; Riverqueue and DBOS are the approved execution technologies, selected according to the operation's Class A–D requirements. No other infrastructure technology may become a framework dependency or a first-class supported alternative without an explicit Owner-approved architecture decision.**

The important distinction is that *agnostic* does not mean supporting every possible stack. It means the framework must not unnecessarily dictate the technologies used to implement business logic, integrations, or user-facing experiences—while remaining strict about the small set of infrastructure technologies you have chosen.

## **What the rule should enforce**

I would make the policy enforceable at four levels.

| Level                 | Enforceable rule                                                                                     |
| --------------------- | ---------------------------------------------------------------------------------------------------- |
| Architecture          | Only the approved infrastructure substrate is first-class and framework-owned.                       |
| Package boundaries    | Core packages cannot import arbitrary database, queue, workflow, cloud, or provider implementations. |
| Dependency checks     | CI rejects prohibited infrastructure dependencies and unapproved framework-level integrations.       |
| Admission and runtime | Each operation's declared class must match its actual database and execution mechanism.              |

### **1. Freeze the infrastructure contract**

I recommend this support matrix, following the latest `miniapp-studio-ultimate-roadmap-v2`:

| Class | Required execution model                                                              | Database                    |
| ----- | ------------------------------------------------------------------------------------- | --------------------------- |
| A     | Synchronous Go handler; no queue or workflow engine                                   | Neon PostgreSQL transaction |
| B     | River; transactional enqueue and independently retryable job                          | Neon PostgreSQL             |
| C     | River plus durable progress by default; DBOS only when justified by ADR               | Neon PostgreSQL             |
| D     | PostgreSQL-native durable execution by default; DBOS only after ADR-001 qualification | Neon PostgreSQL             |

The class is assigned per operation, not per Miniapp. Compute placement and trust mode remain independent dimensions.&#x20;

miniapp-studio-ultimate-roadmap-v2.md



**One policy conflict needs resolving:** older `app_category_guidelines.md` and `plan4.2(3).md` describe Class D as DBOS, while the newer ultimate roadmap makes PostgreSQL-native execution the baseline for D and requires ADR-001 qualification before DBOS adoption.&#x20;

app_category_guidelines.md

plan4.2(3).md



I would use the newer roadmap as the governing policy and update the older documents. Otherwise, two agents could implement different interpretations and both believe they are compliant.

### **2. Define what remains technology-agnostic**

The framework should not make the following choices on behalf of business applications:

- CRM, ERP, payroll, accounting, and other SaaS providers.
- AI models, AI providers, and agent harnesses.
- External APIs and integration providers.
- Frontend and presentation technologies.
- Domain-specific libraries and business rules.
- Application-specific authentication integrations, subject to Studio's authorization contracts.

These should be implemented at replaceable application boundaries. The framework provides contracts, capabilities, and conformance requirements—not an opinionated implementation for every provider.

Conversely, it must not introduce alternative database engines, queue engines, or workflow engines as supported framework substrates.

### **3. Be precise about Go and Fly.io**

There is one important wording issue.

Your existing project is a Go framework, and the current roadmap explicitly makes Neon PostgreSQL mandatory across environments while assigning Fly Machines and Sprites specific infrastructure roles.&#x20;

miniapp-studio-ultimate-roadmap-v2.md



So, strictly speaking, the entire project is not technology-agnostic. My recommendation is to distinguish:

- **Framework implementation contract:** Go.
- **Mandatory application infrastructure:** PostgreSQL on Neon, with River and DBOS governed by execution class.
- **Deployment infrastructure:** Fly Machines and Sprites under the current deployment policy.
- **Business application integration stack:** replaceable and provider-agnostic.

This preserves your existing decisions without accidentally making every technology choice mandatory for every generated application.

### **4. Make violations mechanically impossible where practical**

The existing kernel-growth doctrine provides a good foundation: T0 is deliberately tiny, T1 provides blessed userland modules, T2 contains recipes and conventions, and the admission layer gives those rules enforcement teeth.&#x20;

patterns3.md



I would extend that approach with these checks:

| Check                        | Failure condition                                                                                     |
| ---------------------------- | ----------------------------------------------------------------------------------------------------- |
| Database dependency lint     | An unapproved database driver or database implementation enters the framework.                        |
| Database endpoint validation | A non-Neon endpoint, unsupported PostgreSQL version, or weaker TLS configuration is used.             |
| Execution dependency lint    | An unapproved queue or workflow engine becomes a framework dependency.                                |
| Class conformance            | An operation uses an execution mechanism inconsistent with its approved class and ADR.                |
| Package-boundary lint        | Core packages directly depend on CRM, AI, cloud-provider, or other application-specific integrations. |
| Dependency provenance        | Framework dependencies are unpinned or not represented in the dependency inventory.                   |
| Admission tests              | A Miniapp claims a capability or execution class without satisfying its required contracts.           |

Not every application dependency needs to be forbidden. A Miniapp can use a provider's Go SDK to integrate with that provider. The restriction is against making that provider SDK part of the framework's mandatory infrastructure or coupling the framework's core to it.

## **The hard rule I would ratify**

**Technology Boundary Invariant**

Miniapp Studio shall provide a technology-agnostic business-application framework around a deliberately constrained infrastructure substrate.

1. Go remains the framework implementation language.
2. PostgreSQL is the sole supported database engine, with Neon as the mandatory PostgreSQL platform.
3. Riverqueue and DBOS are the only approved queue/workflow execution technologies, governed by the operation's Class A–D requirements and the applicable ADR gates.
4. No alternative database, queue, workflow engine, or infrastructure provider may become a framework-level dependency or supported alternative without explicit Owner approval.
5. Business logic, external providers, CRM integrations, AI providers, and presentation technologies remain replaceable and application-owned.
6. The framework must enforce these boundaries through dependency rules, package architecture, automated CI checks, and application admission—not merely documentation.
7. No convenience, individual Miniapp requirement, or coding-agent recommendation can silently expand the approved infrastructure substrate.

**My architectural recommendation:** make this a normative, versioned architecture policy, then enforce it through the existing `studio app check`/admission pathway and CI. Do not add another kernel primitive to accomplish it. The kernel-growth doctrine already demonstrates how to keep the core small while making userland and admission rules enforceable.

That gives you the balance you're looking for: **strict infrastructure discipline, without turning Miniapp Studio into a framework that dictates how every business application must be built.**


## prompt

continue where we left off here: there is one important hard rule to be made here, I want the framework to be agnostic of tech stack except Postgres, Neon, DBOS and Riverqueue per my class A - D categories, is that enforceable here

## answer

**Yes. This is enforceable, but it needs to be expressed as an architectural invariant and backed by automated admission gates—not left as a general design preference.**

I would make the rule:

> **Miniapp Studio is technology-agnostic by default, with an explicitly closed and mandatory infrastructure substrate. PostgreSQL is the only supported database engine; Neon is the standard managed PostgreSQL platform; Riverqueue and DBOS are the approved execution technologies, selected according to the operation's Class A–D requirements. No other infrastructure technology may become a framework dependency or a first-class supported alternative without an explicit Owner-approved architecture decision.**

The important distinction is that *agnostic* does not mean supporting every possible stack. It means the framework must not unnecessarily dictate the technologies used to implement business logic, integrations, or user-facing experiences—while remaining strict about the small set of infrastructure technologies you have chosen.

## **What the rule should enforce**

I would make the policy enforceable at four levels.

| Level                 | Enforceable rule                                                                                     |
| --------------------- | ---------------------------------------------------------------------------------------------------- |
| Architecture          | Only the approved infrastructure substrate is first-class and framework-owned.                       |
| Package boundaries    | Core packages cannot import arbitrary database, queue, workflow, cloud, or provider implementations. |
| Dependency checks     | CI rejects prohibited infrastructure dependencies and unapproved framework-level integrations.       |
| Admission and runtime | Each operation's declared class must match its actual database and execution mechanism.              |

### **1. Freeze the infrastructure contract**

I recommend this support matrix, following the latest `miniapp-studio-ultimate-roadmap-v2`:

| Class | Required execution model                                                              | Database                    |
| ----- | ------------------------------------------------------------------------------------- | --------------------------- |
| A     | Synchronous Go handler; no queue or workflow engine                                   | Neon PostgreSQL transaction |
| B     | River; transactional enqueue and independently retryable job                          | Neon PostgreSQL             |
| C     | River plus durable progress by default; DBOS only when justified by ADR               | Neon PostgreSQL             |
| D     | PostgreSQL-native durable execution by default; DBOS only after ADR-001 qualification | Neon PostgreSQL             |

The class is assigned per operation, not per Miniapp. Compute placement and trust mode remain independent dimensions.&#x20;

miniapp-studio-ultimate-roadmap-v2.md



**One policy conflict needs resolving:** older `app_category_guidelines.md` and `plan4.2(3).md` describe Class D as DBOS, while the newer ultimate roadmap makes PostgreSQL-native execution the baseline for D and requires ADR-001 qualification before DBOS adoption.&#x20;

app_category_guidelines.md

plan4.2(3).md



I would use the newer roadmap as the governing policy and update the older documents. Otherwise, two agents could implement different interpretations and both believe they are compliant.

### **2. Define what remains technology-agnostic**

The framework should not make the following choices on behalf of business applications:

- CRM, ERP, payroll, accounting, and other SaaS providers.
- AI models, AI providers, and agent harnesses.
- External APIs and integration providers.
- Frontend and presentation technologies.
- Domain-specific libraries and business rules.
- Application-specific authentication integrations, subject to Studio's authorization contracts.

These should be implemented at replaceable application boundaries. The framework provides contracts, capabilities, and conformance requirements—not an opinionated implementation for every provider.

Conversely, it must not introduce alternative database engines, queue engines, or workflow engines as supported framework substrates.

### **3. Be precise about Go and Fly.io**

There is one important wording issue.

Your existing project is a Go framework, and the current roadmap explicitly makes Neon PostgreSQL mandatory across environments while assigning Fly Machines and Sprites specific infrastructure roles.&#x20;

miniapp-studio-ultimate-roadmap-v2.md



So, strictly speaking, the entire project is not technology-agnostic. My recommendation is to distinguish:

- **Framework implementation contract:** Go.
- **Mandatory application infrastructure:** PostgreSQL on Neon, with River and DBOS governed by execution class.
- **Deployment infrastructure:** Fly Machines and Sprites under the current deployment policy.
- **Business application integration stack:** replaceable and provider-agnostic.

This preserves your existing decisions without accidentally making every technology choice mandatory for every generated application.

### **4. Make violations mechanically impossible where practical**

The existing kernel-growth doctrine provides a good foundation: T0 is deliberately tiny, T1 provides blessed userland modules, T2 contains recipes and conventions, and the admission layer gives those rules enforcement teeth.&#x20;

patterns3.md



I would extend that approach with these checks:

| Check                        | Failure condition                                                                                     |
| ---------------------------- | ----------------------------------------------------------------------------------------------------- |
| Database dependency lint     | An unapproved database driver or database implementation enters the framework.                        |
| Database endpoint validation | A non-Neon endpoint, unsupported PostgreSQL version, or weaker TLS configuration is used.             |
| Execution dependency lint    | An unapproved queue or workflow engine becomes a framework dependency.                                |
| Class conformance            | An operation uses an execution mechanism inconsistent with its approved class and ADR.                |
| Package-boundary lint        | Core packages directly depend on CRM, AI, cloud-provider, or other application-specific integrations. |
| Dependency provenance        | Framework dependencies are unpinned or not represented in the dependency inventory.                   |
| Admission tests              | A Miniapp claims a capability or execution class without satisfying its required contracts.           |

Not every application dependency needs to be forbidden. A Miniapp can use a provider's Go SDK to integrate with that provider. The restriction is against making that provider SDK part of the framework's mandatory infrastructure or coupling the framework's core to it.

## **The hard rule I would ratify**

**Technology Boundary Invariant**

Miniapp Studio shall provide a technology-agnostic business-application framework around a deliberately constrained infrastructure substrate.

1. Go remains the framework implementation language.
2. PostgreSQL is the sole supported database engine, with Neon as the mandatory PostgreSQL platform.
3. Riverqueue and DBOS are the only approved queue/workflow execution technologies, governed by the operation's Class A–D requirements and the applicable ADR gates.
4. No alternative database, queue, workflow engine, or infrastructure provider may become a framework-level dependency or supported alternative without explicit Owner approval.
5. Business logic, external providers, CRM integrations, AI providers, and presentation technologies remain replaceable and application-owned.
6. The framework must enforce these boundaries through dependency rules, package architecture, automated CI checks, and application admission—not merely documentation.
7. No convenience, individual Miniapp requirement, or coding-agent recommendation can silently expand the approved infrastructure substrate.

**My architectural recommendation:** make this a normative, versioned architecture policy, then enforce it through the existing `studio app check`/admission pathway and CI. Do not add another kernel primitive to accomplish it. The kernel-growth doctrine already demonstrates how to keep the core small while making userland and admission rules enforceable.

That gives you the balance you're looking for: **strict infrastructure discipline, without turning Miniapp Studio into a framework that dictates how every business application must be built.**