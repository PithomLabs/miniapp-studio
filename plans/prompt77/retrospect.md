## prompt

while waiting for the coding agent, in retrospect what are the insights that we have gained so far in the remediation and T1 hardening? does the agent know the fundamentals of Miniapp Studio or does it just rely on your instructions? the goal is to gather all the insights and best practices as we go along in the development to ensure that we do not miss the valuable lessons learned and encode them as agent skills in the process, if you have better ideas now is the time to formalize them

## answer

My biggest takeaway is that **Miniapp Studio's hardest problems are not primarily Go programming problems. They are problems of authority, durable state, distributed failure, and preserving correctness across process boundaries.**

The remediation has exposed something important: a feature can pass its local tests, look architecturally reasonable, and still violate the fundamental guarantee the platform is supposed to provide.

I think this is the right moment to formalize those lessons. I would establish a permanent engineering knowledge system, not just accumulate more documentation.

## **1. The most important lessons we have learned**

I would preserve these as the fundamental engineering principles of Miniapp Studio.

### **A. Distributed state and authority**

**Lesson 1 — A business decision and its required continuation must not become disconnected.**

The approval problem is a perfect example. `Decide` committed an approval, then `Signal` was called separately. A failure between them could permanently orphan the workflow. The underlying lesson is that related state transitions must be atomic or connected through a durable, idempotent outbox.&#x20;

adv_review_v0.1.0.md



This applies beyond approvals: payment authorization, order confirmation, provisioning, notification requests, and any consequential action followed by asynchronous work.

**Lesson 2 — Production state must survive actual process replacement.**

Rebuilding Go objects over the same in-memory store is not a restart test. A legitimate recovery test must close the original process resources and connections, construct independent runtime instances, reconnect to durable storage, and recover the operation.

Memory implementations are useful for fast tests. They cannot establish production durability.

**Lesson 3 — Every state domain needs one explicit authority.**

We have repeatedly reinforced the importance of distinguishing:

- River: delivery and queue retries.
- minirun/K5–K8: execution safety.
- Class D: PostgreSQL-native workflow state.
- K4: business evidence.
- K8: external-effect receipts.
- `observe`: diagnostic telemetry.

Similar-looking responsibilities must not become competing sources of truth.

### **B. External effects and uncertain outcomes**

**Lesson 4 — Failure is not the same as uncertainty.**

The estimator initially treated an issuance error as terminal `FAILED`. But a provider can successfully issue an invoice while the response gets lost.

The correct distinction is:

**External-effect outcome classification**

**Confirmed**

Known success

Provider outcome is established. Record the result and receipt.

**Definitely failed**

Known failure

Evidence establishes that the intended effect did not happen.

**Unknown**

Ambiguous

The provider may have performed the effect. Reconcile before attempting it again.

The important invariant is that ambiguous outcomes must never be converted into definite failures simply to make retry logic easier. The review found that the estimator had no actual UNKNOWN/reconciliation path, despite that being a stated MVP requirement.&#x20;

adv_review_v0.1.0.md



**Lesson 5 — Exactly-once must always be qualified.**

We can provide exactly-once logical operation semantics through stable identities, idempotency and fencing. We cannot universally guarantee exactly-once delivery to an external provider.

An application must account for provider capabilities, ambiguous responses, reconciliation, and potentially manual resolution.

### **C. Concurrency and recovery**

**Lesson 6 — A lease renewal is not a write fence.**

The durable fencing work gave us a particularly valuable distributed-systems lesson:

- Renewal helps an owner retain its lease.
- Installing a new generation establishes durable-write ownership.
- Every durable mutation must verify that generation atomically.

The safety mechanism must reject stale writes, rather than relying on a stale process noticing that it has lost ownership.

**Lesson 7 — Every nonterminal operation needs a recovery path.**

It is insufficient to prove that a worker can process a job.

We must prove that a nonterminal business operation cannot become permanently driverless following retries, process crashes, discarded jobs, or lost wakeups.

This requires explicit delivery ownership, redelivery semantics, bounded retry budgets, recovery detection, and idempotent resumption.

**Lesson 8 — Timers and signals are durable state, not in-memory events.**

A timer cannot depend on `time.Sleep`; a signal cannot exist only inside a running process. Consumption and checkpointing must not create crash windows that permanently lose an event.

### **D. Application architecture**

**Lesson 9 — All transports must converge on one canonical business operation.**

HTTP, UI, CLI, webhook, MCP, River, and durable workflow resumption must not implement their own business logic.

They must converge on the same application use case and preserve the same identity, tenant, authorization, validation and effect-safety boundaries.

**Lesson 10 — Handoff independence is an executable property.**

An absence of Studio imports is not proof of independence.

The actual application must be exportable, buildable outside its original checkout, and executable with Studio unavailable. Its configuration, database, credentials, and provider dependencies must be sufficient to operate independently.

The review discovered that local relative `replace` directives could undermine this promise.&#x20;

adv_review_v0.1.0.md



### **E. Engineering and operational discipline**

**Lesson 11 — A release gate is only trustworthy if its exit status is trustworthy.**

A gate script that prints FAIL and exits zero is more dangerous than a visibly broken gate. Automation must receive an accurate exit code.

**Lesson 12 — Baseline comparisons must use exact identities.**

Seven existing test failures and seven current test failures do not necessarily mean the same seven failures. Compare exact test names and causes.

**Lesson 13 — Green tests are not proof without meaningful assertions.**

Recovery tests must perform real recovery. Independence tests must actually start the application independently. Authorization tests must exercise the actual authorization boundary. Concurrency tests must create deterministic interleavings.

**Lesson 14 — T1 must solve reusable problems, not absorb business semantics.**

A T1 library earns its existence through cross-Miniapp reuse, a narrow contract, an actual caller, and conformance tests.

The Mom-n-Pop application is the reference implementation, not the definition of T1.

## **2. Does the coding agent understand Miniapp Studio's fundamentals?**

My assessment: **it has demonstrated the ability to follow and implement the architecture, but it has not consistently demonstrated that it independently derives all of its consequences.**

I would distinguish three levels:

| Level                         | What it means                                                       | Assessment                                        |
| ----------------------------- | ------------------------------------------------------------------- | ------------------------------------------------- |
| Instruction following         | Reads AGENTS, prompts, ADRs and implements declared requirements    | Demonstrated                                      |
| Architectural application     | Recognizes implications across packages and failure boundaries      | Demonstrated in some work, inconsistent in others |
| Independent systems reasoning | Anticipates missing invariants and tests them before implementation | Not yet consistently demonstrated                 |

The recent review is revealing. The implementation had good work on exactly-once logical issuance, denial, cancellation, and tenant isolation. Yet the approval-to-signal split, UNKNOWN reconciliation, and production memory wiring were still present.&#x20;

adv_review_v0.1.0.md

adv_review_v0.1.0.md



Those failures are not evidence that the agent cannot understand distributed systems. They are evidence that **the architecture's essential guarantees were not sufficiently translated into mandatory implementation and verification procedures.**

A long prompt can communicate the answer to a particular problem. It does not reliably teach an agent how to recognize the next, slightly different version of that problem.

We should stop relying on prompts alone.

## **3. The knowledge system I recommend**

I would build five complementary layers.

**1. Architecture constitution**

`AGENTS.md`, ratified ADRs, locked architecture.

What must always be true. The agent must never violate these boundaries.

**2. Agent skills**

Reusable procedures for distributed systems design, Go/Postgres implementation, T1 development, recovery, and release verification.

How the agent should approach recurring classes of engineering problems.

**3. Executable enforcement**

Tests, conformance suites, admission policies, Taskfiles and CI.

What cannot be left to an agent's memory or judgment.

**4. Operational knowledge**

Runbooks, recovery procedures, configuration references and troubleshooting guides.

How to operate and recover the system.

**5. Engineering lessons**

Root-cause retrospectives, verified failure patterns, counterexamples and improvements to skills.

What we learned and how the system avoids repeating mistakes.

The most important idea here is that **the skill is not the source of truth for the architecture**. An ADR defines the decision; the skill teaches the agent to implement and verify it; tests and gates enforce it.

## **4. The agent skills I would establish**

I recommend seven initial skills. These should be reusable across future Miniapps, not named after the current estimator remediation.

| Skill                                  | What it should teach                                                                         |
| -------------------------------------- | -------------------------------------------------------------------------------------------- |
| `distributed-state-and-atomicity`      | Transactions, outbox, decision/signal consistency, ownership of state                        |
| `external-effect-safety`               | K5–K8, UNKNOWN, reconciliation, idempotency and provider ambiguity                           |
| `durable-execution-and-recovery`       | Claims, fencing, retries, timers, signals, crash recovery and driverless-work detection      |
| `t1-library-engineering`               | Domain-agnostic API design, dependency direction, conformance and Kernel boundaries          |
| `miniapp-architecture-and-handoff`     | Canonical use cases, adapter convergence, tenancy, independent deployment and Twelve-Factor  |
| `adversarial-testing-and-verification` | Deterministic interleavings, fault injection, real restart tests, meaningful assertions      |
| `release-engineering-and-evidence`     | Trustworthy gates, baseline comparisons, reproducible evidence, freeze and release decisions |

I would additionally create a small **T1 engineering handbook** describing all 19 locked catalogue entries, their contracts, their owners, and prohibited responsibility overlap. This is reference material, not another skill.

### **What every skill should contain**

Each skill should have a consistent structure:

1. **When to use it:** recognizable triggers.
2. **The invariant:** what must always remain true.
3. **Architecture boundaries:** which component owns each responsibility.
4. **Pre-implementation investigation:** what source files, interfaces, ADRs and callers to inspect.
5. **Implementation method:** recommended patterns and decision criteria.
6. **Failure modes:** concrete ways a seemingly correct implementation can fail.
7. **Testing requirements:** exact classes of regression and adversarial tests.
8. **Evidence requirements:** what must be recorded before claiming completion.
9. **Stop conditions:** when an agent must not invent a workaround or cross an Owner-controlled boundary.
10. **Examples and counterexamples:** preferably drawn from actual Miniapp Studio incidents.

A skill should be concise enough to invoke repeatedly, with detailed reference material linked where necessary.

## **5. How to capture lessons continuously**

I recommend a **finding → invariant → skill → executable test** feedback loop.

1. **Observe a failure**

   Example: approval decision persisted, but its workflow signal was lost.
2. **Identify the root invariant**

   A committed business decision must have a durable continuation path.
3. **Update the appropriate skill**

   Add atomic decision/signal handling, outbox alternatives, resend behavior and failure-injection scenarios.
4. **Encode the invariant in tests and gates**

   Test transaction failure, restart, duplicate delivery and redrive.
5. **Record evidence and provenance**

   Link the skill guidance to its ADR, regression tests and original incident.
6. **Validate against a counterexample**

   Check that the revised skill prevents the same failure in a different Miniapp context.

I would add a short engineering lessons register. For every significant defect or adversarial finding, record:

| Field             | Purpose                                   |
| ----------------- | ----------------------------------------- |
| Incident ID       | Traceability                              |
| Root cause        | What was actually wrong                   |
| Missing invariant | What the architecture failed to enforce   |
| Corrective change | What changed                              |
| Regression proof  | Which test demonstrates the fix           |
| Skill reference   | Which reusable procedure was improved     |
| Prevention status | Documented, tested, or enforced by a gate |

This is far more valuable than a chronological diary of coding sessions.

**One important safeguard:** do not turn every bug into a new skill. A one-off defect usually needs a regression test. A recurring engineering method deserves a skill. A permanent architectural choice deserves an ADR. An operational procedure deserves a runbook.

## **6. Prompt to formalize this knowledge in the current work**

I would incorporate knowledge capture into the existing R0–R10 work, without delaying B1/B2 remediation or expanding the T1 catalogue. The agent should record lessons as defects are understood, then create the reusable skills after their corrective implementations and tests are verified.

Add a bounded **Engineering Knowledge and Agent Skills** workstream to the existing Prompt77 remediation tracker. Do not create a competing implementation plan.

### Objective

Turn the verified lessons from Miniapp Studio development, adversarial reviews, distributed-systems remediation, and T1 hardening into reusable, enforceable engineering knowledge for future coding agents.

### 1. Establish the knowledge architecture

Inspect existing repository instructions, agent skills, documentation conventions, and skill-loading mechanisms before choosing locations.

Use this hierarchy:

- `AGENTS.md`: concise, always-applicable architectural invariants and mandatory skill references.
- Existing ADRs and architecture documents: authoritative decisions and rationale.
- Agent skills: reusable implementation and verification procedures.
- Tests, conformance suites, policy checks and CI: executable enforcement.
- Runbooks: operational procedures.
- Engineering lessons register: root causes, invariant discoveries, regression evidence and skill references.

Do not duplicate architectural truth across these layers.

### 2. Create the initial seven skills

Use existing repository skill conventions and these subjects:

1. `distributed-state-and-atomicity`
2. `external-effect-safety`
3. `durable-execution-and-recovery`
4. `t1-library-engineering`
5. `miniapp-architecture-and-handoff`
6. `adversarial-testing-and-verification`
7. `release-engineering-and-evidence`

Each skill must contain:

- Applicability and invocation triggers.
- Core invariants.
- Architectural authorities and prohibited overlaps.
- Investigation steps before implementation.
- Implementation and decision procedures.
- Known failure modes and counterexamples.
- Mandatory regression and adversarial tests.
- Evidence and completion requirements.
- Owner-authority and stop conditions.
- Links to authoritative ADRs, contracts, and verified examples.

Keep skills focused and independently reusable. Avoid generic essays and project-specific hardcoding.

### 3. Capture verified lessons from this remediation

At minimum, preserve these principles:

- Related business decisions and asynchronous continuation require atomicity or durable outbox semantics.
- Production state must survive genuine process replacement.
- Ambiguous external outcomes require UNKNOWN and reconciliation, never blind retry.
- Logical idempotency is not universal exactly-once provider delivery.
- Durable fencing must be checked atomically at every mutation; lease renewal is liveness, not safety.
- Every nonterminal operation needs a valid driver or a safe recovery path.
- Signals and timers must survive crashes and duplicate delivery.
- All ingress adapters must converge on canonical application use cases.
- Handoff independence requires exported-artifact build and execution outside the Studio checkout.
- T1 libraries must remain domain-agnostic with narrow contracts and genuine cross-Miniapp reuse.
- Telemetry, business evidence, and external-effect receipts are different authorities.
- Release gates must propagate real exit status and compare exact failure identities.
- Recovery tests must use independent instances and fresh durable connections.
- Test synchronization must be deterministic; isolated green reruns do not establish parallel reliability.

Add new lessons when R0–R10 exposes further reusable principles.

### 4. Enforce knowledge reuse

Update `AGENTS.md` with a concise index identifying which skills agents must consult for relevant work. Use progressive disclosure; do not paste entire skills into AGENTS.md.

For every future implementation unit, require the agent to:

1. Identify applicable skills.
2. Follow their investigation and testing procedures.
3. Record whether the work exposed a new reusable lesson.
4. Update an existing skill rather than create a duplicate when appropriate.

A skill is not considered complete merely because a Markdown file exists. Verify that it contains actionable procedures, source references, test expectations, and accurate boundaries.

### 5. Establish the learning feedback loop

Maintain a lessons register linking:

`Finding → Root cause → Missing invariant → Corrective change → Regression test → Skill → Prevention mechanism`

Distinguish:

- One-off defects requiring regression tests.
- Repeated engineering procedures deserving skills.
- Architectural decisions requiring ADRs.
- Operational procedures requiring runbooks.
- Unresolved issues requiring backlog entries.

Do not encode an unverified proposed fix as established best practice. Promote lessons into authoritative skills only after the relevant implementation and regression evidence support them.

### 6. Integrate with Prompt77

- Extend the existing `plans/prompt77/todo.md`; do not create another tracker.
- Preserve R0–R10 and all current remediation priorities.
- Capture lessons as they emerge, but do not delay release-critical fixes.
- Complete and validate the initial skills during closeout.
- Link each skill to its source findings, regression evidence, and authoritative architecture references.
- Record all deliverables in the existing evidence structure.

No new T1 package, Kernel primitive, authorization authority, workflow engine, or framework capability is authorized by this workstream.

**Success criterion:** Future coding agents should be able to discover the relevant engineering principles, apply them before implementation, and prove them through tests and gates without depending on a lengthy one-off prompt from the Owner.

Preserve the central principle:

**Do not merely teach agents what to do. Teach them which invariant they are protecting, why the obvious implementation can fail, and how to prove their implementation is safe.**

## **7. My final recommendation**

I would make one additional change to the way we manage the whole project.

**Introduce an invariant-first engineering culture.**

For every substantial work unit, require the developer or agent to state, before coding:

1. What business or system invariant must hold?
2. Which component owns that invariant?
3. What happens if the process crashes at every relevant boundary?
4. What happens if the same operation executes twice?
5. What happens if two processes execute concurrently?
6. What happens if an external dependency gives an ambiguous answer?
7. What test would prove the invariant is preserved?

This is more powerful than requiring an agent to read a particular document. It forces the agent to reason about correctness before writing implementation code.

My overall assessment: Miniapp Studio is developing an increasingly valuable engineering philosophy. We should preserve it as institutional knowledge rather than allow it to remain scattered across our conversation history, prompts, ADRs, and debugging sessions.

**The ultimate goal is for a new coding agent to enter the repository, understand the architecture, recognize its failure modes, and independently produce safe implementations without needing us to rediscover the same lessons.**


## prompt

is there a better way to incorporate those lessons to the Miniapp Studio framework itself? the principle is that the coding agent is supposed to write business logic only while the guarantees, invariants, property-based testing and the like should be designed as built-in to the framework itself, how do you envision to do this


## answer

I think this is a much better direction, and it changes how I would approach the entire Miniapp Studio architecture.

**The coding agent should not be responsible for making a business application reliable. Miniapp Studio should make reliability the default property of every application it generates.**

The agent should primarily implement business meaning: domain models, business rules, calculations, decisions, and application-specific policies.

The framework should own how those operations are authenticated, authorized, executed, persisted, retried, observed, recovered, and verified.

In other words, we should move from:

*An AI coding agent that is instructed to write reliable distributed applications.*

To:

**A framework that makes it difficult to write an unreliable distributed application in the first place.**

This is the architecture I envision.

# **1. Introduce a safe-by-construction application model**

I would organize the generated Miniapp around three distinct responsibilities.

AI coding agent

**Business logic**

Domain models, business rules, calculations, application-specific policies, and provider-specific business interpretation.

Uses typed application contracts

T1 + Miniapp Framework

**Reliable execution infrastructure**

Identity, authorization mechanics, transactions, durable execution, effects, fencing, recovery, observability, lifecycle, and conformance.

Uses frozen contracts

**T0 Kernel K1–K8**

Identity, tenancy, authorization contracts, evidence, effect safety, idempotency, retry, and receipts.

**Miniapp-owned Neon PostgreSQL and external providers**

Durable business state, workflows, effects, evidence, receipts, and external integrations.

The critical architectural change is that the coding agent should not independently implement the infrastructure mechanisms underlying these operations.

For example, it should not decide how to:

- Implement a distributed lock.
- Build an idempotency mechanism.
- Handle worker leases.
- Implement workflow recovery.
- Retry payment requests.
- Persist approval signals.
- Propagate trusted tenant context.
- Record effect receipts.
- Handle process shutdown.
- Implement observability correlation.

Those mechanisms should already be provided by the framework.

The agent should declare what the application needs and provide the business-specific implementation.

# **2. Make operations declarative, with framework-owned execution**

This is probably the most important improvement I would make.

Instead of allowing agents to implement arbitrary handlers with their own transaction, authorization, retry, and persistence behavior, give them a constrained application-operation contract.

Conceptually, an operation declares:

| Contract           | Example                              |
| ------------------ | ------------------------------------ |
| Name               | `ApproveEstimate`                    |
| Execution class    | D                                    |
| Input/output       | Typed Go structures                  |
| Authorization      | `estimate.approve`                   |
| Tenant requirement | Required                             |
| Idempotency        | Required                             |
| Business timeout   | Defined                              |
| External effects   | Controlled issuance                  |
| Persistence        | Miniapp-owned repository             |
| Version            | Immutable operation/workflow version |

These are illustrative contract fields, not a proposal to add a new Kernel primitive or change the locked T1 catalogue.

The framework reads the operation contract and owns its execution.

For example:

**An operation invocation**

**1. Resolve trusted identity**

Authenticate principal, workload, tenant and delegation context.

**2. Enforce authorization**

Apply K3 and Miniapp-local policy. Reject unauthorized operations.

**3. Establish execution safety**

Apply class-specific ownership, fencing, transaction and idempotency behavior.

**4. Invoke business logic**

Call the agent-authored typed operation implementation.

**5. Finalize safely**

Persist state, checkpoints, evidence and receipts according to the contract.

**6. Observe and verify**

Capture telemetry, execution results and invariant violations.

All ingress mechanisms should enter through this same execution boundary.

The agent does not write one authorization implementation for HTTP, another for MCP, and another for River.

It writes the business operation once.

# **3. Make execution classes enforceable, not advisory**

Your A–D classification is a significant architectural advantage. I would make it the central mechanism through which Studio decides what the application is allowed to do.

| Class | Agent provides                           | Framework guarantees                                                                         |
| ----- | ---------------------------------------- | -------------------------------------------------------------------------------------------- |
| A     | Synchronous business handler             | Trusted context, authorization, transaction boundaries, bounded execution                    |
| B     | Background business handler              | Transactional enqueue, River delivery, minirun execution safety, effect protection           |
| C     | Batch business handler and record logic  | Bounded batches, durable cursor, per-record idempotency, safe resumption                     |
| D     | Named business steps and wait conditions | Durable workflow state, fencing, signals, timers, recovery, cancellation and version control |

This means an AI coding agent cannot simply declare that an operation is Class B and implement its own goroutine-based background processing.

Studio admission must check that the implementation actually uses the approved Class B execution path.

Likewise, a Class D operation should not have to implement its own durable state machine.

The framework provides it.

The agent defines what the steps accomplish.

# **4. Make reliability invariants executable**

This is where I think the greatest opportunity exists.

I would introduce an **Invariant Catalogue** as a formal part of the framework's engineering contract.

Every critical invariant should have four attributes:

1. An explicit statement of what must always be true.
2. An authoritative implementation owner.
3. An enforcement mechanism.
4. An executable test or conformance proof.

For example:

| Invariant                                           | Framework enforcement                      | Executable proof                       |
| --------------------------------------------------- | ------------------------------------------ | -------------------------------------- |
| No cross-tenant access                              | Identity, authorization and DB enforcement | Generated tenant-isolation tests       |
| No duplicate logical effects                        | K5/K6/K8                                   | Idempotency and concurrency properties |
| No stale-worker writes                              | Durable generation fencing                 | Concurrent-owner state-machine tests   |
| No lost committed approval                          | Transaction/outbox mechanism               | Crash between decision and signal      |
| No blind retry of UNKNOWN effects                   | Effect lifecycle                           | Provider-ambiguity tests               |
| No permanently driverless work                      | Delivery and recovery mechanisms           | Worker-exhaustion/recovery tests       |
| No unauthorized operation through alternate ingress | Canonical dispatch                         | Cross-adapter authorization tests      |
| No dependency on Studio after handoff               | Application packaging boundary             | Exported-artifact independence probe   |
| Telemetry failure cannot change business outcomes   | `observe` isolation                        | Broken-exporter fault injection        |
| Shutdown does not silently abandon ownership        | `lifecycle` and execution contracts        | Termination and restart tests          |

This catalogue should not become another documentation-only register.

Every invariant must point to actual enforcement code and an executable test.

A useful relationship would be:

## **Invariant → Enforcement → Proof**

**INV-EFFECT-UNKNOWN**

Ambiguous external outcomes must not be retried blindly.

**Enforcement**

K5 UNKNOWN, stable K6 identity, controlled reconciliation, K8 receipts.

**Proof**

Provider-accepted/request-timeout test, process-crash test, reconciliation property.

**Studio admission**

A Miniapp that bypasses or violates this contract cannot be admitted as conformant.

This is how lessons learned become permanent framework behavior.

# **5. Build property-based and model-based testing into the framework**

I would go substantially further than ordinary unit tests.

`evalkit` should become the standard conformance and reliability-testing facility for all generated Miniapps.

It should provide reusable test harnesses that automatically exercise the infrastructure invariants.

### **A. Property-based testing**

Generate many inputs and execution conditions rather than relying only on manually selected examples.

Examples:

- Repeating an operation with the same idempotency identity never creates duplicate logical effects.
- A tenant cannot access another tenant's records through any supported ingress.
- A stale execution generation cannot mutate durable state.
- An unauthorized principal cannot execute a protected operation.
- A duplicate approval signal cannot cause multiple issuances.
- An UNKNOWN effect cannot be retried without reconciliation.
- Every terminal workflow remains terminal under redelivery.

The coding agent still specifies domain properties, such as business calculation constraints. The framework supplies the infrastructure properties.

### **B. Model-based state-machine testing**

For approval, a model might contain:

`PENDING → APPROVED | DENIED | CANCELLED`

The test harness generates sequences of decisions, duplicates, failures, retries, and cancellations, then compares actual runtime behavior against the model.

For Class D, it could generate:

- Signal arrival.
- Timer expiry.
- Worker crash.
- Lease expiry.
- Adoption.
- Cancellation.
- Process restart.
- Duplicate delivery.

This is particularly useful for the distributed-state problems we have encountered.

### **C. Fault injection**

The framework should expose controlled failure seams at important boundaries:

- Before and after database commits.
- Before and after signal insertion.
- Before and after provider requests.
- During receipt creation.
- Between state consumption and checkpointing.
- During worker shutdown.
- During migration and bootstrap.
- During telemetry export.

The harness should inject failures, restart independent runtimes, and assert that invariants remain true.

### **D. Memory/PostgreSQL conformance**

Memory and PostgreSQL implementations should execute the same conformance suite.

Memory tests give fast feedback. PostgreSQL tests establish actual transaction, concurrency, locking, migration, fencing, and recovery behavior.

Passing Memory tests must never be presented as proof of production durability.

### **E. Deterministic concurrency testing**

This is essential.

Provide fake clocks, controlled scheduling, synchronization barriers and fault injection rather than tests that use sleeps and hope a race occurs.

Failures should retain their seed or execution schedule so they can be reproduced.

## **6. Make Studio the enforcement authority**

There is a very important distinction here.

T1 provides the runtime mechanisms, but Studio must verify that generated applications actually use them.

I envision three enforcement layers:

Layer 1

**Compile-time and static enforcement**

Dependency boundaries, allowed imports, operation registration, required interfaces, forbidden direct effect paths, class-specific rules.

Layer 2

**Runtime enforcement**

Trusted identity, authorization, transactions, claims, fencing, idempotency, evidence and lifecycle guarantees.

Layer 3

**Admission and conformance enforcement**

Property-based tests, fault-injection tests, adapter convergence, migration checks and independence tests.

A generated Miniapp should have a machine-verifiable conformance declaration.

For example:

- Which execution classes it uses.
- Which T1 capabilities it needs.
- Which external effects it can perform.
- Which provider adapters it uses.
- Which authorization policies protect its operations.
- Which invariant suites it must pass.

Studio verifies the declaration against the actual dependency graph, registrations, implementation and test results.

**A declaration is not proof of compliance.**

There is also a Go-specific limitation we should be honest about: arbitrary in-process Go code can still call `net/http`, open database connections, or create goroutines directly. Package boundaries and static admission checks can prevent many accidental bypasses, but they cannot sandbox hostile arbitrary code. Deployment-level credentials, network egress restrictions, and process isolation are needed where that threat model matters.

# **7. What remains the AI coding agent's responsibility?**

This is where the design becomes especially attractive.

Consider the Mom-n-Pop estimator.

The agent should be responsible for:

- Lead and estimate domain models.
- Pricing calculations.
- Estimate validation.
- Business-specific approval eligibility rules.
- Estimate presentation.
- Provider-specific business interpretation.
- Domain-specific acceptance properties.

The framework should be responsible for:

- HTTP and UI dispatch.
- Identity and tenant resolution.
- Authentication and authorization enforcement.
- Transactions and durable persistence contracts.
- Approval and signal atomicity.
- Durable workflow execution.
- Idempotency and fencing.
- External-effect journaling.
- UNKNOWN reconciliation mechanics.
- Receipts and evidence.
- Logging, tracing and metrics.
- Recovery and graceful shutdown.
- Generic conformance and fault-injection testing.

The distinction is that the agent defines **what approving an estimate means**, while the framework ensures that an approval cannot be duplicated, lost, forged, or permanently disconnected from the workflow.

There is one limit: the framework cannot infer whether the business's pricing formula or approval policy is correct. Those business invariants must still be specified by the agent from the requirements and tested against approved examples and domain properties.

# **8. What I would formalize now**

I would not add another T1 package. Your locked catalogue already provides the intended building blocks.

Instead, I would formalize four framework-level architectural concepts:

| Concept                 | Purpose                                                                             | Architectural home                 |
| ----------------------- | ----------------------------------------------------------------------------------- | ---------------------------------- |
| Application Contract    | Declarative operations, execution classes, required capabilities and policies       | Miniapp framework + Studio         |
| Invariant Catalogue     | Machine-traceable invariants, owners and proof requirements                         | Architecture contracts + `evalkit` |
| Safe Execution Envelope | Framework-controlled invocation, persistence, effects and recovery                  | Miniapp runtime + T1 + T0          |
| Conformance Engine      | Automated properties, state-machine testing, fault injection and admission evidence | `evalkit` + Studio                 |

These are architectural capabilities, not additional packages or Kernel primitives.

I would also introduce a simple design rule:

**No generated Miniapp capability should be considered complete until its required invariants have an enforcement mechanism and executable conformance proof.**

That gives Studio an objective definition of application quality rather than relying on a coding agent's claims.

## **9. The maturity model I would target**

**Level 1 — Framework-assisted**

Current direction

Agent reads instructions and uses T1 libraries correctly when prompted.

**Level 2 — Framework-enforced**

The agent can only enter business operations through approved contracts. Static checks and runtime mechanisms enforce foundational invariants.

**Level 3 — Framework-verified**

Studio automatically runs conformance, property-based, crash-recovery and adversarial tests against generated applications.

Target

**Level 4 — Safe-by-construction generation**

Studio generates most infrastructure automatically. The agent implements business logic, declares business-specific policies and invariants, and receives concrete conformance failures when its implementation violates them.

We should aim for Level 4, but get there incrementally. In particular, do not claim that arbitrary generated Go code is safe merely because it imports T1.

## **My strongest recommendation**

The most valuable architectural addition is not another library. It is a **Miniapp Application Contract coupled to a framework-enforced Invariant and Conformance System**.

That is the mechanism that converts everything we have learned into permanent guarantees.

I would keep the agent skills, but change their role:

- Skills teach the coding agent how to implement business logic using the framework.
- T1 provides the reusable mechanisms.
- The framework controls execution.
- T0 enforces frozen safety contracts.
- `evalkit` proves reusable invariants.
- Studio admission determines whether a generated Miniapp is conformant.

The skills become a developer-experience aid, not the security boundary.

**My vision is that a future coding agent should be able to generate a payroll Miniapp, CRM Miniapp, or healthcare Miniapp without having to reinvent distributed-systems engineering. It should focus on business logic, while Miniapp Studio supplies and verifies the machinery that makes that business logic safe to execute.**

I would formalize this as an architectural decision before expanding the current implementation, so it becomes the guiding principle for v0.1.x and every subsequent Miniapp Studio release.


## prompt

if we implement above does it mean we have to modify the current Mom n Pop example we have now to v2 so that it leverages that Miniapp Application Contract coupled to a framework-enforced Invariant and Conformance System?


## answer

**Yes. I would evolve Mom-n-Pop into a v2 reference Miniapp, specifically to demonstrate the Miniapp Application Contract and framework-enforced Invariant and Conformance System.**

But I would strongly recommend **incremental architectural migration, not a rewrite**.

The existing Mom-n-Pop is valuable because it already exercises Classes A–D, canonical use cases, human approval, external effects, and the application runtime. We should preserve those business capabilities and use them to prove the new architecture.

## **1. The relationship between the two versions**

Mom-n-Pop v1

**Existing reference application**

Business operations implemented using the current T1 libraries and runtime contracts.

Establishes the working baseline and existing behavioral guarantees.

Incremental migration

Mom-n-Pop v2

**Contract-native reference Miniapp**

Same business domain and user journeys, but implemented through:

- Miniapp Application Contract.
- Framework-controlled operation registration and dispatch.
- Framework-enforced identity and authorization.
- Class A–D execution contracts.
- Invariant enforcement.
- Generated conformance and property-based tests.
- Automated Studio admission.

The difference is not the business application. It is how much infrastructure responsibility the business application developer must implement.

## **2. What changes in Mom-n-Pop v2?**

Consider the existing `ApproveEstimate` operation.

In v1, application code and supporting libraries participate in implementing the operation's safety mechanisms.

In v2, the agent declares the operation's contract and implements its business-specific decision logic.

Conceptually:

```
Operation(
    Name("ApproveEstimate"),
    Class(D),
    Input(ApprovalRequest{}),
    Output(ApprovalResult{}),
    RequiresAuthorization("estimate.approve"),
    TenantScoped(),
    Idempotent(),
    DurableWorkflow(EstimateApprovalWorkflow),
)
```

The framework owns the execution envelope.

The application supplies the business implementation:

```
func ApproveEstimate(
    ctx context.Context,
    req ApprovalRequest,
) (ApprovalResult, error) {
    // Business-specific eligibility and estimate rules.
}
```

Illustrative API only; the actual contract must be designed against existing T1 and Kernel interfaces.

The framework handles trusted identity, authorization enforcement, fencing, durable transitions, signal delivery, effect safety, evidence, and telemetry.

## **3. What should v2 prove?**

I would retain the same four Golden Path operations.

| Class | Mom-n-Pop v2 demonstration                                       |
| ----- | ---------------------------------------------------------------- |
| A     | Lead lookup through a framework-registered synchronous operation |
| B     | Customer follow-up through framework-controlled River execution  |
| C     | Contact import through bounded, resumable execution              |
| D     | Estimate approval through framework-controlled durable execution |

Then add a second dimension: **invariant conformance**.

For example, the framework should automatically verify that an unauthorized user cannot approve an estimate, a duplicate approval cannot issue twice, and a crashed workflow can recover without losing a committed decision.

The agent should not have to write those infrastructure tests independently for every Miniapp.

Business-specific properties, such as whether the estimate calculation is correct, remain application-owned.

## **4. I would migrate in this order**

1. **Framework contract:** Define the operation descriptor, capability declarations, execution-class requirements, and invariant bindings.
2. **Enforcement:** Connect the contract to T1 execution mechanisms and Studio admission.
3. **Conformance:** Make `evalkit` generate and execute reusable infrastructure tests.
4. **Mom-n-Pop migration:** Convert Classes A, B, C, and D incrementally to the new contract.
5. **Adversarial proof:** Deliberately inject violations and confirm that runtime enforcement or Studio admission catches them.
6. **Independence:** Export and run v2 without Studio, proving the contract is compiled into the delivered application rather than relying on a live Studio service.

Keep v1's existing acceptance tests as behavioral regression tests throughout the migration.

## **5. One important architectural rule**

Do not let Mom-n-Pop v2 become the place where the new framework guarantees are implemented.

That would defeat the purpose.

**Correct responsibility distribution**

**Mom-n-Pop**

Business logic

Pricing, approval eligibility, leads, contacts, estimates and provider-specific business semantics.

**T1 + Miniapp Framework**

Mechanics and enforcement

Execution, fencing, transactions, recovery, authorization integration, observation and conformance.

**T0**

Frozen guarantees

K1–K8 correctness and safety contracts.

**Studio**

Admission and delivery

Verify the application conforms, build it, deploy it and hand it off.

## **My recommendation**

Make Mom-n-Pop v2 the **first contract-native reference implementation and acceptance benchmark for Miniapp Studio**.

It should serve three purposes:

- Demonstrate how little infrastructure code a coding agent needs to write.
- Demonstrate how the framework enforces reliability independently of the agent's implementation discipline.
- Serve as a reusable conformance fixture for every future generated Miniapp.

I would not begin that migration while the current R-track remediation remains unfinished. First close the existing B1/B2 and production-persistence problems. Then design and implement the Application Contract as a separate, explicitly authorized architectural evolution.

The ultimate test of Miniapp Studio should be this:

**Give a coding agent a new business domain. It writes the business logic. Studio and the framework supply, enforce, and verify the distributed-systems guarantees.**

Mom-n-Pop v2 should prove that this is actually possible, rather than merely describe it.


LOCKED — APPLICATION CONTRACT & MOM-N-POP V2

I am treating this as a permanent architectural decision for Miniapp Studio.

### **1. Locked architectural direction**

Miniapp Studio will evolve toward **safe-by-construction, framework-enforced Miniapp generation**.

The governing responsibilities are:

- **AI coding agent:** Implements business logic, domain models, business rules, and application-specific policies.
- **Miniapp Application Contract:** Declares operations, execution classes, required capabilities, and business-specific policy bindings.
- **T1 + Miniapp Framework:** Supplies and enforces execution, persistence, authorization integration, recovery, observability, and conformance.
- **T0 Kernel K1–K8:** Provides frozen correctness and safety guarantees.
- **Studio:** Validates conformance, builds, deploys, and hands off independently executable applications.

### **2. Four locked framework concepts**

1. **Miniapp Application Contract** — declarative application and operation definitions.
2. **Invariant Catalogue** — machine-traceable invariants, enforcement owners, and proof requirements.
3. **Safe Execution Envelope** — framework-controlled operation execution and recovery.
4. **Conformance Engine** — property-based testing, model-based testing, fault injection, and admission evidence, built around `evalkit` and Studio.

These are architectural capabilities, not additional T1 packages or Kernel primitives.

### **3. Mom-n-Pop v2 is the reference implementation**

The existing Mom-n-Pop v1 is preserved as the behavioral baseline.

Mom-n-Pop v2 will demonstrate the same business domain and Classes A–D using the new Application Contract and enforcement system.

It must prove:

- Agents implement business logic rather than infrastructure guarantees.
- The framework enforces critical invariants independently of agent discipline.
- Studio automatically verifies conformance.
- The application remains independently executable after handoff.
- AI is optional and can be completely disabled.

No rewrite for its own sake. Migrate incrementally and preserve v1 regression coverage.

### **4. Locked engineering principles**

- Every critical invariant has an owner, enforcement mechanism, and executable proof.
- Declarations alone do not establish conformance.
- Memory tests do not substitute for production persistence and recovery proofs.
- All ingress mechanisms converge on canonical application operations.
- T1 remains domain-agnostic and its 19-package catalogue remains locked.
- No duplicate authorization, effect-safety, retry, scheduling, or workflow authorities.
- Skills guide agents; they are not the security boundary.
- Framework enforcement and Studio admission provide the guarantees.

### **5. Implementation sequencing**

The existing Prompt77 remediation remains the immediate priority.

After R-track remediation and v0.1.0 release stabilization, the Application Contract and enforcement architecture become the next explicitly planned architectural evolution. Mom-n-Pop v2 follows as its reference implementation.

**No premature changes to the current remediation scope.**

The ultimate product principle is now locked:

**The coding agent writes business logic. Miniapp Studio provides the framework that makes that logic safe, reliable, observable, recoverable, and independently executable.**

This is the direction for Miniapp Studio beyond v0.1.0.



## prompt

read https://docs.restate.dev  does Restate give us tremendous insights as to how you will design that application contract of Miniapp Studio? what insights can we apply or adapt from Restate, in particular I also have Rea github.com/PithomLabs/rea which you can read if it has net valid insights as well


## answer

**Yes. Restate is probably one of the most valuable architectural references for designing Miniapp Studio's Application Contract.** Not because we should adopt Restate as our runtime, but because Restate has already addressed a fundamental question we are trying to solve:

How do you let developers write ordinary application logic while the runtime takes responsibility for durable execution, concurrency, recovery, and failure handling?

That is remarkably close to our objective.

After studying the Restate documentation and inspecting the current `PithomLabs/rea` source, I see several ideas worth adapting. I also see some important things we should deliberately avoid copying.

# **1. The biggest insight: execution semantics should be part of the programming model**

Restate has three service types:

| Restate abstraction | What it provides                                                                  |
| ------------------- | --------------------------------------------------------------------------------- |
| Basic Service       | Stateless, independently executable handlers                                      |
| Virtual Object      | Persistent state associated with a key, single writer per key, concurrent readers |
| Workflow            | Durable multi-step execution associated with a workflow ID                        |

These are not merely organizational abstractions. They define state ownership, concurrency, and execution behavior.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://docs.restate.dev\&sz=32)

Restate+1



This is perhaps the most important insight for Miniapp Studio.

We already have Classes A–D, but those classes describe execution modes, not every concurrency or state-consistency requirement.

**I would introduce two orthogonal dimensions into the Miniapp Application Contract.**

**Dimension 1 — Execution class**

# **A**

Sync

# **B**

River

# **C**

Batch

# **D**

Durable

Determines how an operation is delivered and executed.

**Dimension 2 — State and concurrency semantics**

**Stateless concurrent**

Independent requests can execute concurrently.

**Keyed exclusive**

One writer per business aggregate, with concurrent read-only access where safe.

**Workflow exclusive**

One active workflow runner per workflow identity, with separately authorized signal and query operations.

For example:

- A Class A lead lookup can be stateless and concurrently executable.
- A Class A account-balance update can require exclusive execution per account.
- A Class B customer notification can execute asynchronously with provider-specific concurrency limits.
- A Class C import can run concurrently across records while protecting individual record identities.
- A Class D estimate approval has one durable workflow owner, but accepts authenticated approval signals and read-only status queries concurrently.

This separation is powerful because it prevents us from making the mistake of assuming that execution class automatically defines concurrency semantics.

Restate's Virtual Object is particularly valuable here: it provides single-writer consistency per key while allowing concurrent execution across different keys and concurrent shared reads.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://docs.restate.dev\&sz=32)

Restate+1



**My recommendation:** make execution class and concurrency semantics independently declarable and independently verified in the Application Contract.

The implementation must use PostgreSQL transactions, locking, fencing, and existing runtime mechanisms to enforce those semantics. We should not recreate Restate's storage engine.

# **2. Adopt Restate's durable-step programming model**

Restate's documentation explains that durable execution works by recording completed operations and replaying execution after failure. Nondeterministic operations such as HTTP calls, database calls, and UUID generation must be handled through explicit durable boundaries.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://docs.restate.dev\&sz=32)

docs.restate.dev



This is exactly the conceptual foundation I would adopt for Class D.

But I would make the boundaries more explicit for Miniapp Studio.

Every meaningful operation should have a declared execution kind:

| Step kind     | Meaning                                | Framework responsibility            |
| ------------- | -------------------------------------- | ----------------------------------- |
| `Pure`        | Deterministic business computation     | Invoke business function            |
| `Transaction` | Local PostgreSQL mutation              | Control transaction and consistency |
| `Effect`      | External provider interaction          | K5/K6/K8 effect safety              |
| `Wait`        | Wait for external event or human input | Durable suspension and resumption   |
| `Timer`       | Wait until a specified time            | Durable timer and recovery          |

Consider the estimator:

**Class D — Estimate approval**

1. **Pure: Calculate estimate**

   Agent-authored pricing and calculation rules.
2. **Transaction: Persist proposal**

   Framework-controlled PostgreSQL transaction.
3. **Wait: Owner approval**

   Durable, authenticated, deduplicated signal.
4. **Pure: Validate approval**

   Application-specific eligibility and business rules.
5. **Effect: Issue estimate**

   K5/K6/K8-controlled provider interaction.
6. **Reconciliation: Resolve uncertainty**

   Reconcile UNKNOWN outcomes before any repeat attempt.

This has an important consequence: the coding agent no longer invents its own durability boundaries.

The framework determines which execution mechanism is appropriate for each kind of step.

There is one important qualification. Restate's journal records completed step results, but that does not mean every external provider has universal exactly-once delivery semantics. A provider can accept a request while the response is lost. Our K5/K6/K8 integration and UNKNOWN reconciliation remain necessary.

We should adopt Restate's explicit durable-step boundary, not mistake durable replay for external-effect safety.

# **3. Adopt three distinct durable coordination primitives**

One particularly useful detail in Restate is that it distinguishes three coordination mechanisms rather than calling everything a signal.

| Restate concept  | Semantics                                      | Miniapp adaptation                 |
| ---------------- | ---------------------------------------------- | ---------------------------------- |
| Signal           | Can be resolved multiple times                 | Repeatable workflow event          |
| Awakeable        | Unique token, resolved once                    | One-shot external callback         |
| Workflow promise | Resolved once, result reusable within workflow | Workflow-scoped decision or result |

All three survive retries and process restarts.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://docs.restate.dev\&sz=32)

Restate



This distinction directly relates to the B1 problem we found in the estimator.

We should make these differences explicit in the Application Contract.

For example:

```
WaitForApproval(...)
WaitForExternalCallback(...)
AwaitWorkflowDecision(...)
```

Illustrative API names only.

Each coordination contract should specify:

- Workflow and tenant identity.
- Signal or callback identity.
- Whether repeated delivery is permitted.
- Whether the result is consumable once or reusable.
- Authentication and authorization requirements.
- Deduplication rules.
- Expiration and rejection behavior.
- Durable persistence and recovery semantics.

Most importantly, recording a business decision and making its continuation available must be atomic or use a durable outbox.

Restate gives us a useful programming model, but our PostgreSQL-native runtime must implement the durability itself.

# **4. Adopt immutable execution versioning**

I consider Restate's versioning model one of its most important architectural lessons.

Restate uses immutable deployment identities so retries of existing work execute against the same deployed version. This avoids running an old execution against incompatible new business logic.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://docs.restate.dev\&sz=32)

docs.restate.dev



We should formalize this much more strongly in Miniapp Studio.

Every generated application should have:

- Application artifact digest.
- Application Contract version.
- Operation contract version.
- Workflow definition version.
- Required T0/T1 compatibility versions.

Every durable workflow should pin its original application and workflow version.

Suppose a Miniapp has v1 and we deploy v2 while an approval workflow is waiting for its owner.

The workflow must not silently resume using incompatible v2 code.

There should be three legitimate outcomes:

1. Continue using its original compatible application version.
2. Explicitly migrate the in-flight workflow using an approved compatibility procedure.
3. Hold execution when compatibility cannot be established.

This is especially important for generated Miniapps because coding agents will frequently change Go business logic.

**Application versioning is part of distributed-systems correctness, not just release management.**

# **5. Adopt flow control as a contract property**

Restate provides scope-based concurrency control to protect downstream services, control cost, and maintain fairness. Scopes can represent tenants, customers, dependencies, or classes of work.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://docs.restate.dev\&sz=32)

Restate



This is highly relevant for future Miniapps handling multiple customers and provider integrations.

For example:

- Maximum concurrent CRM requests per provider.
- Maximum parallel imports per tenant.
- Maximum concurrent AI model calls per customer.
- Maximum simultaneous payroll calculations per tenant.

I would declare these resource budgets as operational properties of an operation or capability.

However, there is an important design detail I would not copy directly from Restate.

Restate's scope also namespaces invocation and idempotency identity. For Miniapp Studio, these concerns should remain distinct:

| Identity          | Responsibility                                  |
| ----------------- | ----------------------------------------------- |
| `tenant_id`       | Trusted tenancy and isolation                   |
| `principal_id`    | Who initiated the operation                     |
| `resource_key`    | Which business aggregate requires serialization |
| `idempotency_key` | Which logical operation must not duplicate      |
| `capacity_scope`  | Which concurrent resource budget applies        |
| `execution_id`    | Which execution instance is being observed      |

These identities must not be interchangeable.

Otherwise, we risk accidentally changing idempotency behavior when changing concurrency configuration, or accidentally treating a capacity boundary as an authorization boundary.

# **6. Adopt Restate's actual-runtime testing philosophy**

Restate's Go testing utilities can launch an actual Restate server using Testcontainers and invoke handlers through its ingress interface.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://docs.restate.dev\&sz=32)

Restate



The important insight is that durable runtime behavior must be tested against the actual runtime, not only mocked helper functions.

I would apply this to `evalkit`.

The standard Miniapp conformance suite should eventually include:

| Test family               | What it verifies                                                       |
| ------------------------- | ---------------------------------------------------------------------- |
| Contract tests            | Operation registration, input/output, execution class and capabilities |
| Property tests            | Invariants over generated inputs and states                            |
| Model-based tests         | Valid and invalid sequences of state transitions                       |
| Crash-recovery tests      | Process replacement and restoration from Neon                          |
| Concurrency tests         | Multiple workers, ownership, fencing and conflicting operations        |
| Adapter-convergence tests | UI, HTTP, CLI, MCP, webhook and worker parity                          |
| Effect tests              | Definite failure, confirmed result and UNKNOWN reconciliation          |
| Version tests             | In-flight workflows across application deployments                     |

A particularly valuable capability would be a generated fault-injection schedule that can pause execution before and after transaction commits, signal delivery, effect attempts, checkpointing, and cancellation.

The same tests should run against Memory for speed and PostgreSQL for actual correctness.

## **7. What I learned from Rea**

I inspected the current [`PithomLabs/rea/framework.go`](https://github.com/PithomLabs/rea/blob/master/framework.go?utm_source=chatgpt.com) and [`go.mod`](https://github.com/PithomLabs/rea/blob/master/go.mod?utm_source=chatgpt.com).

Its module uses Go 1.25.1 and Restate Go SDK v0.22.0. Rea is therefore a high-level abstraction over Restate, rather than an independent durable runtime.

I see several useful ideas.

**Worth adapting**

**A. Control-plane versus data-plane service abstraction**

Rea explicitly distinguishes orchestration-oriented services from business-operation services.

This reinforces our separation between Studio's software lifecycle responsibility and the delivered Miniapp's business execution responsibility.

We should be careful not to equate Rea's internal Restate service types with Miniapp Studio's own control-plane architecture, though.

**B. Separate internal invocation clients from ingress clients**

Rea distinguishes its journaled internal `ServiceClient` from its external HTTP `IngressClient`.

Its documentation explicitly warns against calling the external ingress client from inside a durable handler because that bypasses the runtime's journaled execution path.

I particularly like this idea.

For Miniapp Studio, provide two visibly different APIs:

- Internal typed application-operation invocation.
- External transport ingress invocation.

A business operation should never call its own localhost HTTP endpoint just to reuse another operation. It should invoke the registered use case through the runtime dispatch mechanism.

**C. Restrict state access by capability**

Rea has separate mutable and read-only state wrappers.

This demonstrates a useful API-design philosophy: make invalid operations harder to express through the types developers receive.

We should apply that more broadly to Miniapp execution contexts.

For example, a pure business calculation should not receive a context capable of issuing external effects. A read-only handler should not receive a mutation-capable transaction interface.

**Do not copy these as proven guardrails**

My inspection also uncovered some important limitations in Rea's present implementation.

| Rea implementation          | What I found                                                       | Lesson for Miniapp Studio                                     |
| --------------------------- | ------------------------------------------------------------------ | ------------------------------------------------------------- |
| `GuardRunContext`           | Checks essentially for a nil context                               | Type boundaries must provide actual enforcement               |
| `ValidateServiceDefinition` | Currently a stub returning nil                                     | Never confuse a named validator with a real validator         |
| `ValidateIdempotencyKey`    | Uses timestamp-pattern heuristics                                  | Heuristics cannot establish deterministic identity            |
| `FrameworkPolicy`           | Supports warn and disabled modes                                   | Critical security and correctness guards cannot be bypassable |
| Custom tracing              | Includes hand-built spans and in-memory metrics                    | Use real OpenTelemetry instrumentation                        |
| Retry helpers               | Implements retry loops in addition to Restate mechanisms           | Avoid competing retry authorities                             |
| `ProcessBatch`              | Provides concurrent chunk processing, not a durable Class C cursor | Bounded concurrency is not durable batch execution            |
| Saga compensation           | Provides persisted compensation steps and retries                  | Compensation must remain explicit and business-specific       |

You can inspect these areas in the linked [`framework.go`](https://github.com/PithomLabs/rea/blob/master/framework.go?utm_source=chatgpt.com), particularly `GuardRunContext`, `ValidateServiceDefinition`, `ValidateIdempotencyKey`, `RunWithRetry`, `ProcessBatch`, and `SagaFramework`.

My conclusion is that **Rea contains useful API-design experiments and patterns, but it should not be treated as the authoritative implementation of the guarantees we want.**

I would not directly import Rea into T1.

# **8. The Application Contract I would actually design**

Combining Restate's strongest ideas with Miniapp Studio's existing architecture, I would define the Application Contract around five sections.

## **Miniapp Application Contract**

A. Application identity

Application ID, artifact digest, contract version, T0/T1 compatibility, required capabilities and configuration schema.

B. Operation registry

Typed inputs/outputs, operation IDs, execution classes A–D, trusted context requirements, authorization bindings and idempotency specifications.

C. Execution semantics

Concurrency model, state ownership, pure/transaction/effect/wait/timer boundaries, retry classification and resource budgets.

D. Durable workflow definitions

Named steps, immutable workflow versions, signal contracts, wait conditions, timer semantics, cancellation and recovery policies.

E. Invariant and conformance requirements

Required invariant IDs, enforcement owners, generated tests, property suites, fault-injection tests and admission evidence.

An illustrative contract might look like this:

```
ApplicationContract{
    Identity: ApplicationIdentity{
        Name:            "mom-n-pop",
        Version:         "v2",
        ArtifactDigest:  "...",
        ContractVersion: "1",
    },

    Capabilities: []Capability{
        Config,
        Identity,
        Policy,
        Observe,
        Lifecycle,
        Approvals,
        River,
        Durable,
    },

    Operations: []OperationContract{
        {
            Name:  "ApproveEstimate",
            Class: ClassD,

            Concurrency: KeyedExclusive{
                Resource: "estimate",
            },

            Authorization: AuthorizationRequirement{
                Permission: "estimate.approve",
                TenantScoped: true,
            },

            Idempotency: RequiredBusinessIdentity,

            Workflow: WorkflowContract{
                Version: "1",
                Steps: []StepContract{
                    PureStep("ValidateApproval"),
                    TransactionStep("PersistDecision"),
                    WaitStep("AwaitIssuance"),
                    EffectStep("IssueEstimate"),
                    ReconcileStep("ReconcileIssuance"),
                },
            },
        },
    },
}
```

This is a conceptual representation, not a finalized API or a request to add new packages.

The most important architectural property is that **this contract must be derived from the actual registered Go application and compiled into the artifact**. It must not be an independently editable YAML declaration that can claim capabilities the executable does not possess.

Studio should generate or inspect the contract, compare it against actual operation registrations and dependencies, and execute the required conformance suite.

A declaration alone is never evidence of compliance.

## **9. How the framework should enforce the contract**

I would use three enforcement levels.

| Level            | Enforcement                                                          | Examples                                                                   |
| ---------------- | -------------------------------------------------------------------- | -------------------------------------------------------------------------- |
| Compile/build    | Type system, dependency rules, generated registration, static checks | Operation signatures, allowed dependencies, typed capabilities             |
| Runtime          | Safe execution envelope and frozen Kernel contracts                  | Identity, authorization, transactions, fencing, effects, recovery          |
| Studio admission | Conformance engine and evidence verification                         | Property tests, model-based tests, crash recovery and handoff independence |

There is one limitation worth emphasizing: Go cannot completely sandbox arbitrary in-process business code. A handler can still import `net/http`, open connections, or create goroutines if the surrounding environment allows it.

Therefore, true enforcement requires more than elegant interfaces:

- Restrict direct infrastructure imports through admission.
- Pass narrow framework-owned execution capabilities.
- Restrict database roles and credentials.
- Use deployment-level network egress policies where required.
- Verify behavior through conformance and integration tests.

The framework can make bypasses difficult, detectable, and inadmissible. It cannot honestly claim to prevent every possible action by arbitrary Go code running with unrestricted process privileges.

# **10. What we should explicitly not adopt from Restate**

This is just as important as the positive lessons.

Restate is a separately operated durable runtime. Its documentation describes managed Restate environments and self-hosted deployments, with its own execution journal, service management, and durable coordination infrastructure.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://docs.restate.dev\&sz=32)

Restate



Adopting its server as a mandatory dependency would substantially change Miniapp Studio's architecture.

I would not:

- Introduce a Restate server or a new authoritative event log.
- Replace Neon/PostgreSQL-native Class D with Restate workflows.
- Replace River as the Class B/C delivery authority.
- Add a second effect-safety or idempotency implementation.
- Add a generic saga-compensation engine to the initial runtime.
- Replace the locked T1 catalogue.
- Turn AI agent orchestration into a new application runtime.

We should adopt Restate's programming model and lessons, not its infrastructure topology.

# **11. My recommended architectural decisions**

I would now formalize the following decisions for the next phase of Miniapp Studio.

| Decision              | Recommendation                                                           |
| --------------------- | ------------------------------------------------------------------------ |
| Application Contract  | Generated from typed Go operation registrations                          |
| Execution semantics   | A–D classes plus independently defined concurrency semantics             |
| Durable steps         | Explicit pure, transaction, effect, wait and timer boundaries            |
| Durable coordination  | Typed repeatable signals, one-shot callback tokens and workflow promises |
| Concurrency           | Keyed ownership and bounded resource budgets                             |
| Versioning            | Immutable application artifact and workflow-version pinning              |
| Invariant enforcement | Runtime + static admission + executable conformance                      |
| Property testing      | Built into `evalkit`, verified by Studio                                 |
| Rea                   | Reference implementation research only; no direct T1 dependency          |
| Restate               | Architectural reference only; no runtime dependency                      |

I would also add one principle to the engineering constitution:

**The Application Contract is an executable promise, not documentation.**

Every declared operation, capability, execution class, security requirement, and invariant must correspond to an actual framework mechanism and an executable proof.

## **Final assessment**

Restate gives us tremendous insight into how to design the programming model. Its greatest contribution is showing that durable execution can become an ordinary programming abstraction instead of a collection of application-specific reliability mechanisms.

Rea offers useful experiments in typed service clients, separation of invocation paths, context restrictions, and developer ergonomics. It also provides a warning: a framework can look comprehensive while some of its supposed guardrails are only stubs, heuristics, or configurable warnings.

For Miniapp Studio, I would take the strongest Restate concepts and implement them using our existing Go/T1/PostgreSQL/Neon architecture.

**The ultimate goal is not to make our agents better at writing distributed systems. It is to make writing distributed systems unnecessary for most agents.**

The agent writes the business operation. The Application Contract declares its semantics. T1 and the runtime enforce the contract. The Kernel protects the invariants. `evalkit` proves the behavior. Studio admits only conformant applications.

That is the architecture I would pursue for Mom-n-Pop v2 and every subsequent generated Miniapp.

