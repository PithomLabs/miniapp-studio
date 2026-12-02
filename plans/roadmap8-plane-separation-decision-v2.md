# Roadmap 8 — Generation, Control, and Data Plane Separation

**Decision note v2 — consolidated architecture position**  
**Status:** Proposed for Project Owner ratification  
**Supersedes:** Decision note v1 for future reference; v1 remains unchanged  
**Basis:** Project Owner's proposition, DeepSeek's analysis, Z's complete decision note, the established Roadmap 8 lifecycle, and the current Miniapp Studio Kernel boundary.

## 1. Decision

Adopt **three planes with two orchestration loops**:

1. **Generation / reasoning plane — coding-agent harness.** Owns the episodic, open-ended reasoning loop within one authorized phase: investigate, plan, ask questions, use tools, implement, test, correct, and report a phase outcome.
2. **Control plane — Studio.** Owns the durable product lifecycle across phases, harness sessions, human waits, restarts, approvals, merges, deployment, verification, and handoff. Its transitions are deterministic and evidence-driven; it does not duplicate the harness's reasoning loop.
3. **Data / execution plane — generated Miniapps.** Owns deterministic execution of explicit user tasks through bounded Go programs with defined inputs, outputs, capabilities, state transitions, and side effects. An autonomous reasoning loop is not part of the default Miniapp runtime.

There are **two orchestration loops**: the harness's inner reasoning loop and Studio's outer durable lifecycle loop. The Miniapp data plane is an execution environment, not a third agentic orchestrator.

> **The harness reasons within an authorized phase. Studio decides whether that phase may start, whether its result satisfies the contract, and what durable lifecycle transition follows. The Kernel supplies the authority boundary. The Miniapp executes its defined task.**

The Project Owner's original instinct is accepted in its valid form: reuse the coding-agent harness for the inner event loop; do not build a competing reasoning loop in Studio. The correction is that the harness does not own the platform's durable control plane.

## 2. “Done” is phase-local, not product release

The harness's completion signal means: **the assigned reasoning phase has produced an outcome**. That outcome may be a proposed plan, a clarification request, an implementation result, a test failure, a PR, or a blocker.

The model's self-assessment is not the completion authority. The harness phase ends when its phase-specific output contract has been met and Studio's deterministic validators confirm the required artifacts and evidence. Validation is tailored to the phase; it does not mean every phase must run the same test suite.

For an implementation phase, “done” ordinarily means **implementation work is complete, required evidence is reported, and a PR is open**. It does not mean the product is approved, merged, released, deployed, or handed off. Human merge remains a separate release gate. Studio verifies authorized merge, required checks, approved lineage, deployment target, deployed SHA, and health before handoff.

Evidence must distinguish at least: executed-and-passed, executed-and-failed, skipped-with-reason, and not-run. A harness claim is evidence input; Studio validates the required evidence and the applicable acceptance criteria before advancing durable state.

## 3. Why the harness cannot be the control plane

### 3.1 Wrong timescale and durability

The harness loop is a process/session that normally runs for minutes or hours. The control plane must preserve waits measured in hours or days: awaiting plan approval, awaiting human merge, awaiting external events, or waiting for a dependency to become available.

The harness cannot be the always-available intake and lifecycle owner. Box/Slack intake and other configured events may arrive when no harness is running. A process-scoped loop cannot safely park a task for a week and then resume the product lifecycle after a crash, redeploy, or Sprite sleep.

### 3.2 Wrong authority

The harness's “concept of done” is a model-generated assessment. Roadmap 8's governing invariant is that model output is never authorization. If the harness controls durable transitions—approval, dispatch authority, or deployment—the model effectively self-authorizes the next action.

Studio's deterministic control path must re-check digest-bound facts, authorization, revocation, freeze state, and lifecycle predicates before each governed transition. The harness may recommend an action; it cannot authorize that action or advance durable product state by assertion.

### 3.3 No durable crash or UNKNOWN handling

A restarted harness is a new session. Its local context cannot prove which external effects committed before a timeout, fence a stale worker, or independently reconcile an ambiguous result.

Studio must retain durable intent, idempotency and deduplication records, leases/fencing, receipts, and reconciliation for effects owned by Studio's control-plane workflows. Effects initiated by a deployed Miniapp require appropriate idempotency and ambiguity handling in that Miniapp's execution contract; they must not be silently assumed to be covered by the Studio harness session.

### 3.4 No independent mid-flight governance

Freeze controls, revocation, approval-drift invalidation, and per-transition authorization checks must remain effective even while a model is confident and a harness loop is active. Studio must deterministically refuse to start or resume a phase when its authorization or approved material is no longer valid.

For already-running Miniapps or external calls, immediate interruption is only guaranteed where the execution boundary supports and verifies it. The control plane must not claim a stronger runtime kill guarantee than the relevant execution mechanism proves.

## 4. Plane ownership

| Plane | Owner | Primary loop / behavior | Timescale | Authoritative state |
|---|---|---|---|---|
| Generation / reasoning | Coding-agent harness invoked by Studio | Episodic agentic event loop within one authorized phase | Usually minutes to hours | Session context and working artifacts are temporary; durable product facts remain in Studio |
| Control | Studio Orchestrator, backed by Postgres and Kernel authority | Durable event, lifecycle, and reconciliation loop | Hours to weeks and across restarts | Tenant-scoped journal/state, leases, approvals, receipts, digests, effect records, deployment lineage |
| Data / execution | Generated Miniapps, normally Go on Fly Machines | Executes an explicit task contract; no default agentic loop | Per task invocation | Miniapp-owned business data and explicitly defined execution state |

### 4.1 Studio Orchestrator and Kernel

The Studio Orchestrator owns task lifecycle and coordination: intake, freeze, phase dispatch, result collection, durable waits, recovery, human gates, merge/deployment verification, and handoff.

The **Studio Kernel is not a second orchestrator**. It is the trusted authority subsystem consumed by the control plane. It owns platform identity, tenant isolation, authorization, grants, admission, revocation, lifecycle authority, and authoritative audit. The orchestrator uses Kernel decisions; it does not duplicate them.

The Kernel does not own harness reasoning, provider-specific integration design, Miniapp task scheduling, or customers' post-handoff business operations.

### 4.2 Coding-agent harness

The harness owns the inner reasoning loop. Studio should not puppeteer keystrokes or duplicate tool-selection, investigation, planning, coding, and iterative debugging logic already provided by the harness. The harness may exercise autonomy inside its authorized phase envelope.

The harness may receive the minimum scoped context needed to perform its assignment, including tenant/task correlation and an approved artifact reference. Those values are not authority merely because they are present in the session. The harness is not the source of truth for tenant identity, grants, approval state, effect status, deployment lineage, or audit.

Invoke the harness through an adapter/contract so Studio is not permanently coupled to one vendor or session format. A harness switch must not strand durable tasks.

### 4.3 Miniapp data plane

Miniapps are generated applications, not coding-agent sessions. They execute explicitly authorized, deterministic-by-default Go task contracts. They do not self-issue permissions, modify their authority, or create new product behavior through hidden runtime prompts.

After verified deployment and human handoff, ongoing business operation belongs to the customer or designated operator, subject to any separately contracted platform services.

## 5. The two orchestration loops and their interaction

### Inner loop — harness reasoning

The harness works within the bounded phase package. It may investigate, plan, ask questions, use permitted tools, implement, run tests, repair defects, and report a typed outcome.

Illustrative outcomes include `PLAN_READY`, `CLARIFICATION_REQUIRED`, `IMPLEMENTATION_READY`, `TESTS_FAILED`, `PR_OPENED`, `BLOCKED`, and `PHASE_FAILED`. These are examples, not a mandate to use those exact names. The actual contract must define a small typed outcome schema and required artifacts per phase.

The harness cannot select the next durable product state by returning an outcome label. It returns artifacts and evidence; Studio verifies them.

### Outer loop — Studio durable control

Studio persists task and phase state, claims work atomically, dispatches an authorized harness phase, collects its result, validates the result, and decides whether the lifecycle may advance. It records human waits durably, applies authorization and freeze checks, handles retries/recovery, and resumes after process or Sprite interruption.

This is an event-driven deterministic controller, not an LLM reasoning loop. Reuse the existing Neon-backed `orch/` journal, leases, deduplication, and outbox primitives where they satisfy the contract. Do not create a competing workflow engine or duplicate durable substrate without demonstrated need.

A continuously available logical control plane does not require one process to remain alive forever. Pollers, webhooks, workers, and scheduled wake-ups may restart; correctness derives from persisted state, atomic claims, idempotency, fencing, and reconciliation.

## 6. Reference lifecycle

A typical Roadmap 8 task follows this pattern:

1. **Intake:** Studio receives a prompt or event and records tenant-scoped provenance, even when no harness session is running.
2. **Freeze:** Studio creates an immutable, content-addressed input package and records its digest.
3. **Plan generation:** Studio checks authority and dispatches a bounded phase. The harness investigates and returns a proposed plan and evidence, or requests clarification.
4. **Validation and approval:** Studio validates the proposed output, persists the exact plan revision/digest, and waits durably for any required human approval. Approval binds to the exact material.
5. **Implementation:** Studio dispatches a new authorized phase referencing the approved plan revision. The harness implements, tests, and opens a PR, then its session may end.
6. **Human merge wait:** Studio waits for an authorized human merge. It verifies required checks, repository provenance, and that the merged SHA follows the approved lineage.
7. **Deployment:** Studio deploys only the verified merged SHA to the authorized target, verifies deployment health, and records evidence.
8. **Handoff:** Studio delivers deployment and handoff evidence. The Miniapp thereafter executes its defined Go task contract; ongoing business operations belong to the customer/designated operator, not the coding-agent session.

The harness may be invoked repeatedly for different phases. Approval or merge waits may last days. Studio's durable state remains authoritative throughout.

## 7. Miniapp data-plane rules

1. **Go-first, deterministic by default.** A Miniapp is an application, not an agent session. Given the same version, explicit inputs, and controlled external observations, its execution path should be predictable and testable.
2. **Explicit task contract.** Define inputs, outputs, state transitions, errors, timeouts, retries, idempotency, and externally visible effects.
3. **Bounded authority.** A Miniapp receives only the capabilities and data access it requires. It cannot self-issue permissions or expand its authority.
4. **No hidden autonomous loop.** Do not embed an open-ended model/tool loop in an ordinary Miniapp. If a model call is genuinely required, declare it in the plan as an explicit data-plane dependency with bounded input/output, authority, cost, timeout, and failure semantics. The model call must not become a self-authorizing control-flow engine.
5. **Governed behavior changes.** New or changed behavior follows the Studio-governed chain: new intent, freeze, plan, required approval, implementation, human merge, verification, and redeployment. Do not introduce invisible self-modifying runtime behavior.
6. **Honest external effects.** A Miniapp's own effects need idempotency and durable accounting appropriate to their risk. A timeout after a possible side effect is `UNKNOWN` until reconciled; it is not automatically safe to retry.

“Deterministic Go program” is an architectural target, not a guarantee conferred by Go alone. External APIs, clocks, randomness, concurrency, and mutable data remain sources of nondeterminism and must be explicit in contracts and tests. If a model dependency is approved, the Miniapp is not fully deterministic in the strict mathematical sense; it must isolate and bound that dependency rather than hide it in control flow.

## 8. Failure and recovery invariants

- **Harness crash or Sprite sleep:** no durable approval, task, or Studio-owned effect state is lost; Studio can resume or redispatch safely.
- **Studio restart:** lifecycle resumes from committed state; no process-local event loop is the source of truth.
- **Human approval/merge wait:** the task remains queryable and resumable without keeping a harness session alive.
- **Harness replacement:** another supported harness can continue from the durable phase package and artifacts; product state is not trapped in a vendor session.
- **Duplicate event/dispatch:** durable deduplication, leases/fencing, and idempotency prevent duplicate transitions or uncontrolled Studio-owned side effects.
- **Ambiguous external result:** an uncertain effect is quarantined as `UNKNOWN` and reconciled before retry or completion by the component that owns that effect.
- **Revocation/freeze:** Kernel/control-plane authorization is rechecked at governed transition and resume boundaries; an active reasoning loop cannot override revocation or freeze.
- **Tenant isolation:** RLS and server-derived tenant identity remain authoritative; process isolation in the harness is not a substitute.
- **Approval drift:** implementation and deployment must follow the approved content digest and lineage; changed material invalidates prior approval according to policy.
- **Deployment integrity:** only the authorized, verified merged SHA may be deployed and handed off.

## 9. What this architecture deliberately does not build

- A second agent-reasoning loop inside Studio.
- A harness-owned durable product lifecycle.
- A universal agent framework or harness-specific workflow language.
- A Studio-owned model runtime hidden inside every Miniapp.
- A second durable workflow engine alongside the existing `orch/` spine without evidence that the current substrate cannot meet the contract.
- A requirement that the harness remain alive across approval, merge, or other human waits.
- A design in which harness output itself is approval, authorization, audit truth, release, or proof of deployment.
- Studio ownership of customers' ongoing post-handoff business operations.

## 10. Mapping to the current Roadmap 8 direction

This decision clarifies rather than replaces the Roadmap 8 direction:

- W0/W1 provide integration and durable orchestration foundations.
- W2 provides bounded Box/Slack intake and delivery paths, with its own acceptance and live-provider gates.
- Generation and implementation phases invoke the harness for phase-local reasoning and work.
- Studio's durable control loop owns the waits, authority checks, approval binding, dispatch, merge/deployment gates, and handoff.
- Kernel v4 supplies the authority boundary used by the control plane.
- Miniapps remain deterministic-by-default Go deliverables rather than miniature coding-agent sessions.

The existing autonomy envelope remains: the harness may act autonomously within its authorized phase without Studio supervising every keystroke. Human or deterministic Studio gates remain at the boundaries where the roadmap requires them. The phase's class and approval requirements are determined by the existing Roadmap 8 policy; this note does not redefine those classifications.

This note does not authorize W3, new connector work, deployment, or changes to existing implementation plans by itself.

## 11. Implementation guidance and acceptance

Map these concepts to existing Roadmap 8 states and `orch/` contracts before implementation. Do not invent parallel abstractions. For each harness phase, define:

- Authorized phase type and immutable input/package reference.
- Scoped workspace, permitted tools, and capabilities.
- Typed terminal outcomes and required evidence artifacts.
- Deterministic Studio-side validators and lifecycle transition predicates.
- Timeout, cancellation, retry, fencing, and recovery behavior.
- Durable correlation to tenant, task, phase, source revision, and artifact digests without placing secrets in logs.

Accept this architecture when:

1. Harness reasoning can end and restart without losing durable task state.
2. Studio can survive restart and continue a task across human waits and unsupervised intake events.
3. Harness output cannot independently approve, authorize, release, deploy, or mark the durable product workflow complete.
4. Phase completion is determined by phase-specific validation and evidence, not model self-assessment.
5. Approval and deployment lineage are content-bound and independently verified; human merge remains the release gate.
6. Kernel authorization and tenant isolation remain server/database enforced.
7. Miniapps execute explicit, bounded Go contracts without an implicit autonomous reasoning loop.
8. External effects have appropriate idempotency, evidence, and `UNKNOWN` reconciliation owned by the component performing them.
9. The implementation reuses existing orchestration infrastructure and does not introduce a duplicate reasoning or workflow engine without demonstrated necessity.

---

## Consolidated conclusion

> **The coding-agent harness is the episodic reasoning engine. Studio is the durable, deterministic control plane. The Kernel is Studio's authority boundary. Generated Miniapps are the deterministic-by-default execution/data plane.**
>
> The harness investigates, plans, implements, tests, and reports within an authorized phase. Studio owns durable lifecycle truth across phases, sessions, human waits, approvals, restarts, merge, deployment, and handoff. The Kernel decides which platform identities and actions are authorized. A Miniapp executes only its explicit task contract.

This retains the valid simplification in the original proposition—reuse the harness's inner event loop—while preserving the durable governance and recovery responsibilities that cannot safely be delegated to an ephemeral model session.
