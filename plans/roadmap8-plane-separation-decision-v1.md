# Roadmap 8 — Generation, Control, and Data Plane Separation

**Decision note v1 — consolidated architecture position**  
**Status:** Proposed for Project Owner ratification  
**Basis:** `roadmap8.1_prompt.md` (DeepSeek and Z analyses), the current Miniapp Studio kernel boundary, and the established Roadmap 8 lifecycle.

## 1. Decision

Adopt a three-plane architecture with two distinct loops:

1. **Generation / reasoning plane — coding-agent harness.** Owns the inner, open-ended reasoning loop within one authorized phase: investigate, plan, ask questions, use tools, implement, test, correct, and report a phase result.
2. **Control plane — Studio.** Owns the durable product lifecycle across phases, harness sessions, human waits, process restarts, approvals, merges, deployment, verification, and handoff. Its transitions are deterministic and evidence-driven; it does not duplicate the harness's reasoning loop.
3. **Data / execution plane — generated Miniapps.** Owns deterministic execution of explicit user tasks through Go programs with bounded inputs, outputs, capabilities, and side effects. An autonomous reasoning loop is not part of the default Miniapp runtime.

**The harness decides how to work within an authorized phase. Studio decides whether the phase may start, whether its result satisfies the contract, and what durable lifecycle transition follows. The Miniapp executes its defined task.**

The Project Owner's original instinct is therefore accepted in its valid form: the coding-agent harness owns the event loop for reasoning; it does not own the platform's durable control plane. The correction is not to build a second agent loop in Studio, but to keep a small, durable, deterministic lifecycle controller outside the harness.

## 2. Why “done” has two meanings

The harness's completion signal means: **this reasoning session or assigned phase has produced an outcome**. It may be a plan, a question, a patch, a test report, a PR, or a failure report.

Studio's completion decision means: **the durable workflow has satisfied its independently verifiable exit conditions and may transition to the next state**. Examples include a plan digest matching the approved material, a required human approval being recorded, a PR being merged by an authorized actor, the deployed SHA matching the approved merge, and deployment health being verified.

A harness response is an input to Studio, never an authorization decision. “The agent says it is done” is not a state transition predicate.

## 3. Ownership boundaries

| Responsibility | Owner | Boundary |
|---|---|---|
| Interpret intent and reason about a phase | Coding-agent harness | Ephemeral session; may ask, plan, use tools, implement, and test within its assigned scope |
| Decide the next reasoning step | Coding-agent harness | Inner loop only; no authority to advance durable product state |
| Durable task state and lifecycle | Studio control plane | Persisted, queryable, resumable across sessions and restarts |
| Intake, snapshot/freeze, phase dispatch and result collection | Studio control plane | Harness receives a bounded phase package; Studio records its result |
| Human approval and approval-to-material binding | Studio control plane + Kernel authority | Approval is bound to the exact material/revision; the harness cannot approve its own output |
| Tenant identity, policy, grants, admission, revocation, lifecycle authority, authoritative audit | Studio Kernel | Kernel is the authority subsystem used by the control plane, not a second orchestrator |
| Effect accounting and ambiguity handling | Studio control plane | Durable effect records, idempotency, fencing, and `UNKNOWN` quarantine/reconciliation where an external effect may have occurred |
| Merge and deployment gates | Studio control plane | Verify authorized human merge, checks, approved lineage, target, deployed SHA, and health before handoff |
| Deterministic task execution | Miniapp data plane | Explicit contract, bounded capabilities, reproducible version, auditable side effects; no implicit agent loop |
| Post-handoff business operation | Customer / designated human or operating system | Studio's factory responsibility ends at verified deployment and human handoff, except for separately contracted platform services |

### 3.1 Kernel is not the orchestrator

The Kernel is part of Studio's trusted control-plane foundation. It owns platform identity, tenant isolation, authorization, grants, admission, revocation, lifecycle authority, and authoritative audit. It does not own the coding-agent reasoning loop, provider-specific integration logic, or general task scheduling.

The control plane consumes Kernel decisions. The harness and Miniapps operate only with bounded, explicitly granted authority; they cannot create grants, alter tenant ownership, approve their own work, or bypass Kernel-enforced admission.

### 3.2 Harness is phase-scoped, not product-stateful

A harness session may retain its own context, working tree, and temporary state while executing a phase. It must not be the authoritative store for product lifecycle, approvals, tenant authority, effect status, deployment lineage, or audit evidence. Studio persists those facts outside the harness.

The harness is invoked through an adapter/contract so the Studio lifecycle is not coupled to one harness vendor or session format. Switching harnesses must not strand durable tasks.

## 4. The two loops

### Inner loop — harness reasoning

The harness performs open-ended work inside the authorized phase. It terminates by returning a typed phase outcome, for example:

- `PLAN_READY`
- `CLARIFICATION_REQUIRED`
- `IMPLEMENTATION_READY`
- `TESTS_FAILED`
- `PR_OPENED`
- `BLOCKED`
- `PHASE_FAILED`

These are illustrative outcome categories, not a mandate to adopt these exact enum names. The implementation contract must define a small typed result and evidence schema. The harness cannot select the next durable lifecycle state merely by returning an outcome label.

### Outer loop — Studio durable control

Studio persists the current task state and evaluates deterministic transition predicates. It dispatches the next phase only when prerequisites are satisfied, records human waits durably, handles retries/recovery, and resumes after process or Sprite interruption.

This outer loop is event-driven and durable, not an LLM reasoning loop. Use the existing Neon-backed state, journal, leases, deduplication, and outbox primitives (`orch/`) where they fit. Do not create a competing workflow engine or duplicate durable substrate without demonstrated need.

A continuously available logical control plane does not require one process to remain alive forever. Pollers, webhooks, workers, and scheduled wake-ups may be restarted; correctness must derive from persisted state, atomic claims, idempotency, and reconciliation.

## 5. Reference lifecycle

A typical Roadmap 8 task follows this pattern:

1. **Intake:** Studio receives a prompt/event and records tenant-scoped provenance.
2. **Freeze:** Studio creates an immutable, content-addressed input package and records its digest.
3. **Plan generation:** Studio dispatches a bounded phase to a coding-agent harness. The harness investigates and returns a proposed plan plus evidence, or asks for clarification.
4. **Validation and approval:** Studio validates the result, persists the exact plan revision/digest, and waits durably for the required human approval. Approval binds to that exact material.
5. **Implementation:** Studio dispatches a new authorized harness phase referencing the approved plan revision. The harness implements, tests, and opens a PR; its session may then end.
6. **Human merge wait:** Studio waits for an authorized human merge. It independently verifies checks, repository provenance, and that the merged SHA follows the approved lineage.
7. **Deployment:** Studio deploys only the verified merged SHA to the authorized target, then verifies deployment health and records evidence.
8. **Handoff:** Studio delivers the deployment and handoff evidence. The generated Miniapp thereafter executes its defined Go task contract; ongoing business operation belongs to the customer/designated operator, not the coding-agent session.

The harness can be invoked multiple times for different phases. A human wait can last days. Studio's durable state remains authoritative throughout.

## 6. Miniapp data-plane rules

1. **Go-first, deterministic by default.** A Miniapp is an application, not an agent session. Given the same version, explicit inputs, and controlled external observations, its execution path should be predictable and testable.
2. **Explicit contract.** Inputs, outputs, state transitions, errors, timeouts, retries, idempotency keys, and externally visible effects must be defined.
3. **Bounded authority.** A Miniapp receives only the capabilities and data access it requires. It cannot self-issue permissions or expand its own authority.
4. **No hidden autonomous loop.** Do not embed an open-ended model/tool loop in an ordinary Miniapp. If a model call is genuinely needed, declare it as an explicit data-plane dependency with bounded input/output, cost, timeout, and failure semantics; it does not become a self-authorizing control-flow engine.
5. **Behavior changes are governed changes.** New behavior is introduced through the Studio-controlled change path—new intent, freeze, plan, required approval, implementation, human merge, verification, and redeployment—not by an invisible self-modifying runtime.
6. **Effects are honest.** External effects need idempotency and durable accounting appropriate to their risk. A timeout after a possible side effect is `UNKNOWN` until reconciled; it is not automatically safe to retry.

“Deterministic Go program” is an architectural target, not a guarantee conferred by the Go language alone. External APIs, clocks, randomness, concurrency, and mutable data remain sources of nondeterminism and must be made explicit in the contract and tests.

## 7. Failure and recovery invariants

The architecture is correct only if these remain true:

- **Harness crash or Sprite sleep:** no durable approval, task, or effect state is lost; Studio can resume or redispatch safely.
- **Studio restart:** lifecycle resumes from committed state; no process-local event loop is the source of truth.
- **Human approval/merge wait:** the task remains queryable and resumable without keeping a harness session alive.
- **Harness replacement:** another supported harness can continue from the durable phase package and artifacts; product state is not trapped in a vendor session.
- **Duplicate event/dispatch:** durable deduplication, leases/fencing, and idempotency prevent duplicate transitions or uncontrolled side effects.
- **Ambiguous external result:** an uncertain effect is quarantined as `UNKNOWN` and reconciled before retry or completion.
- **Revocation/freeze:** Kernel/control-plane authorization is rechecked at the required boundaries; an active reasoning loop cannot override a revocation or freeze.
- **Tenant isolation:** RLS and server-derived tenant identity remain authoritative; process isolation in the harness is not a substitute.
- **Approval drift:** implementation and deployment must match the approved content digest and lineage; changing material invalidates the old approval as defined by policy.
- **Deployment integrity:** only the authorized, verified merged SHA may be deployed and handed off.

## 8. What this architecture deliberately does not build

- A second agent-reasoning loop inside Studio.
- A universal agent framework or harness-specific workflow language.
- A Studio-owned model runtime hidden inside every Miniapp.
- A second durable workflow engine alongside the existing `orch/` spine without evidence that the current substrate cannot meet the contract.
- A requirement that the harness remain alive across approval, merge, or other human waits.
- A design in which harness output itself is approval, authorization, audit truth, or proof of deployment.
- Studio ownership of customers' ongoing post-handoff business operations.

## 9. Mapping to the current Roadmap 8 direction

The separation confirms rather than replaces the existing Roadmap 8 direction:

- W0/W1 provide integration and durable orchestration foundations.
- W2 provides bounded Box/Slack intake and delivery paths, with its own acceptance and live-provider gates.
- W3/W4-style generation and implementation phases invoke the harness for reasoning work.
- Deployment/handoff remains a Studio-controlled lifecycle gate.
- Kernel v4 supplies the authority boundary used by the control plane.
- Miniapps remain deterministic Go deliverables rather than miniature coding-agent sessions.

This note clarifies the responsibility boundary. It does not authorize W3, new connector work, deployment, or changes to existing implementation plans by itself.

## 10. Implementation guidance and acceptance

Before implementation, map these concepts to existing Roadmap 8 states and `orch/` contracts rather than inventing parallel abstractions. For each harness phase, define:

- Authorized phase type and immutable input/package reference.
- Scoped workspace and permitted tools/capabilities.
- Typed terminal outcomes and required evidence artifacts.
- Deterministic Studio-side validators and transition predicates.
- Timeout, cancellation, retry, fencing, and recovery behavior.
- Durable correlation to tenant, task, phase, source revision, and artifact digests without placing secrets in logs.

Accept this architecture when:

1. Harness reasoning can end and restart without losing durable task state.
2. Studio can survive restart and continue a task across human waits.
3. Harness output cannot independently approve, authorize, deploy, or mark the product workflow complete.
4. Approval and deployment lineage are content-bound and independently verified.
5. Kernel authorization and tenant isolation remain server/database enforced.
6. Miniapps execute explicit, bounded Go contracts without an implicit autonomous reasoning loop.
7. External effects have appropriate idempotency, evidence, and `UNKNOWN` reconciliation.
8. The implementation reuses existing orchestration infrastructure and does not introduce a duplicate reasoning or workflow engine without demonstrated necessity.

---

## Consolidated conclusion

The valid synthesis of the two analyses is:

> **The harness is the episodic reasoning engine. Studio is the durable, deterministic control plane. The Kernel is Studio's authority boundary. Miniapps are the deterministic execution/data plane.**
>
> The harness reasons within a phase and reports an outcome. Studio owns lifecycle truth across phases, sessions, approvals, restarts, merges, deployment, and handoff. The Kernel decides what identities and actions are authorized. A Miniapp executes only its defined task contract.

This preserves the user's simplification—reuse the harness instead of building another agent loop—without delegating durable governance to an ephemeral process.
