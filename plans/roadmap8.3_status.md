## 2026-12-02 21:00

# **Official Miniapp Studio roadmap status — December 2, 2026**

FINAL ARCHITECTURE FREEZE

# **Roadmap8.3**

**Implementation status: IN PROGRESS — NOT YET COMPLETE**

The product definition, architecture, Kernel v0, security boundaries and Phase 0–6 sequence are frozen. Implementation and operational acceptance remain subject to their respective gates.

## **1. Official roadmap hierarchy**

| Roadmap                              | Official status                                                                                |
| ------------------------------------ | ---------------------------------------------------------------------------------------------- |
| Roadmap A — Engineering Studio B0–B5 | Superseded as a separate product/UI completion program. Relevant capabilities carried forward. |
| Roadmap B — Operations Studio R0–R8  | Design-only; implementation not authorized.                                                    |
| **Roadmap8.3 — Miniapp Studio**      | **Canonical and frozen implementation roadmap.**                                               |

The first-party UI is not part of the target product. Historical source preservation is separate from actual repository retirement.

## **2. Roadmap8.3 implementation progress**

| Phase | Scope                              | Current status                                                        |
| ----- | ---------------------------------- | --------------------------------------------------------------------- |
| 0     | Architecture and integration proof | Architecture frozen; integration evidence and A1 remain open          |
| 1     | Durable orchestrator               | W0 and W1 completed; remaining acceptance evidence must be reconciled |
| 2     | Box and Slack intake               | W2 implementation underway; Box live integration remains a blocker    |
| 3     | Kernel, planning and approval      | Kernel v0 frozen; K1 completed; K2 awaiting independent re-review     |
| 4     | Coding, testing and GitHub PR      | Full workflow not yet demonstrated                                    |
| 5     | Fly deployment and handoff         | Full end-to-end delivery not yet demonstrated                         |
| 6     | Production hardening               | Not complete                                                          |

W0 and W1 completion are meaningful implementation milestones, but they do not establish completion of every subsequent phase gate.&#x20;

## **3. Immediate outstanding priorities**

1. Complete the bounded K2 independent re-review and obtain Owner approval.
2. Continue Kernel v0 implementation and validation, without starting K3 prematurely.
3. Close W2 and the outstanding Box integration evidence.
4. Complete the full plan → approval → implementation → PR → human merge → deployment → handoff workflow.
5. Close the companion-plan conditions A1–A8 before their corresponding release gates.

## **4. Deferred initiatives**

MCP is deferred until the Kernel and canonical Studio APIs are stable.

The UI is retired as a product direction; its actual repository cleanup must be verified separately.

**The official project position is: architecture frozen, foundation substantially implemented, integration and Kernel work still in progress, and the complete software factory not yet production-complete.**

From this point forward, we should measure progress against Roadmap8.3 Phase 0–6—not against the old B0–B5 UI roadmap.



Your latest direction suggests a useful change in emphasis: stop trying to complete the entire software factory before proving that Studio can generate useful, durable, composable Go Miniapps.

I think this is the right next development strategy. But there are two different K-series in our architecture, and an important distinction between Roadmap8.3's frozen responsibilities and your proposed UNIX-style Miniapp execution model.
1. First, distinguish the two K-series
We have two numbering systems that unfortunately overlap.
A. K0–K6: Studio Kernel implementation workstream
These are implementation cards from foundational-implementation-plan-v1.md. They establish the trusted platform foundation inside Studio.
Workstream	Responsibility	Current status
K0	Contract reconciliation: identify existing, reusable and new Kernel capabilities; assign package ownership	Completed and ratified
K1	Platform identity and tenant binding; workload identity issuance, authentication, revocation	Completed
K2	Provider-agnostic capability-grant model, lifecycle, expiry, concurrency and ceremony	Independent review approved
K3	Authorization and admission: decide whether an identity may perform a particular operation	Not started; separate authorization required
K4	Revocation and lifecycle governance: immediate denial, terminal revocation and lifecycle safety	Pending K3
K5	Authoritative Kernel audit: server-side evidence for decisions and transitions	Pending K2–K4
K6	Isolation, privilege parity, security and final Kernel acceptance	Pending K1–K5

K2 has now passed its independent review, including 23/23 Neon tests. Formal Owner acceptance remains a separate decision. K3 has not been authorized.

Source: Foundational implementation plan and K0 ratification.

What this series accomplishes: Studio can establish who is acting, whose resources are involved, what is permitted, when permissions are revoked, and how authoritative decisions are recorded.
B. K1–K8: Miniapp-facing Kernel v0 library
These are the eight frozen primitives in Roadmap8.3 §3.7. They are not the same as the K0–K6 Studio implementation cards.
Primitive	What a generated Miniapp gets
K1 — Workload identity	A typed identity for its own running workload
K2 — Tenant context	Consistent tenant propagation
K3 — Grant/authorization	A standard local permission model
K4 — Audit/evidence	Structured local audit evidence
K5 — Effect journal	Durable tracking of consequential operations
K6 — Idempotency	Protection against duplicate business operations
K7 — Typed retry	Bounded retry, backoff and deadline handling
K8 — Effect receipts	Durable evidence of each effect attempt

The important distinction is the persistence requirement:
- K5, K6 and K8 use Miniapp-owned Postgres.
- K7 is a pure Go library.
- The other primitives are embeddable.
- No primitive depends on Studio remaining online.
- Provider adapters and business logic remain outside the Kernel.
Roadmap8.3 §3.6–3.7

What this series accomplishes: a generated Miniapp does not have to invent its own identity propagation, permission conventions, durable effect tracking, retry semantics and receipts.

These are the primitives we should validate through actual Miniapps, rather than building a large library based only on theoretical requirements.

2. What the K-series means for your new priority
I would separate the work into three layers:
Platform foundation
Studio Kernel K0–K6

Establish trusted identity, platform authorization, revocation and authoritative audit.


Reusable Miniapp library
Kernel v0 K1–K8

Supply portable Go primitives for generated Miniapps.


Actual product proof
Reference Miniapps

Demonstrate that the primitives are sufficient for real, durable, independently executable programs.


The critical point: Studio's own durable workflow state and a Miniapp's durable business effects are different things.

Studio Neon remembers tasks, approvals, leases, authorization and generation history.

Miniapp-owned Postgres remembers its own effects, idempotency keys, attempts and receipts.

We must not merge those two persistence domains.

One more qualification: K5–K8 give a Miniapp durable effect execution. They do not constitute a general workflow engine for long-running business processes or human waits. Roadmap8.3 deliberately excludes such an engine from Kernel v0.
3. A1–A8: what they actually mean and when they matter
These are carried-forward conditions from the adversarial review of the companion implementation plan. They are not eight new features to build immediately. Each closes a particular correctness or release-evidence gap.
ID	Condition	What must be demonstrated	Relevant gate
A1	Box Publisher	Separate, least-privilege outbound Box publishing; live proof	Phase 2 and handoff
A2	Per-task file integrity	Task-specific file integrity and checkpoint correctness	Phase 1
A3	Sprite wake/hold/Attach	Real Sprite wake, attachment, hold renewal and failure behavior	Remote generation / Phase 1
A4	G1–G16 and R1–R14 traceability	Explicit mapping from requirements to implementation and tests	Phase 1 acceptance
A5	W2 bundle construction	Immutable prompt bundles with complete input provenance	Phase 2
A6	Policy precedence and scope envelope	Precedence between policy sources and all machine-verifiable action boundaries	Before autonomous agent mutations
A7	Dedup keys and prompt-byte storage	Stable event identity, deduplication and retained prompt evidence	Phase 2
A8	Execution-class completeness	Every workflow assigned the correct execution class and associated guarantees	Before workflow admission

Source: Roadmap8.3 §15.1.
Which ones block your local-first objective?
Not all eight.
Condition	Can local-first prototyping proceed without full closure?
A1 Box Publisher	Yes, using local prompts/artifacts
A2 File integrity	Limited single-task experiments; close before reliable multi-task execution
A3 Sprite Attach/hold	Yes, using local OpenCode; required before claiming remote Sprite reliability
A4 Traceability	Yes, but required before declaring the applicable release gates accepted
A5 Bundle construction	Yes, using explicitly frozen local input files; required for Box-driven intake
A6 Scope envelope	Minimum scope enforcement is still required before allowing agent writes
A7 Dedup and prompt storage	Yes for isolated local runs; required for reliable asynchronous/replayed intake
A8 Execution classes	Local experiments can be classified manually; complete coverage before automated admission

This is important: A1–A8 are release-gated obligations, not a reason to prevent useful local development.

We should close each condition immediately before the capability that depends on it is promoted to a supported release.
4. Your new development strategy
I recommend prioritizing a local-first reference implementation rather than attempting all seven roadmap phases as one large program.
Stage 1 — Local OpenCode development loop
Run Studio locally with your locally installed OpenCode harness.

The initial proof should be:
1. Studio accepts a task through its local API/development interface.
2. It freezes the task inputs and establishes a bounded scope.
3. It invokes local OpenCode through the same harness contract intended for production.
4. OpenCode generates a Go Miniapp.
5. The Miniapp builds and passes focused tests.
6. Studio records the result and evidence.
No Box dependency, remote Sprite dependency, GitHub PR, or Fly deployment is necessary for this first proof.

This tests whether the core product works before adding external integration complexity.

A local harness adapter should be a development placement option, not a reason to abandon the replaceable-harness contract or create a second authority system.
Stage 2 — Generate two reference Miniapps
I suggest using two small but consequential examples rather than two elaborate business applications.










Miniapp 1 — GitHub PR Operator

One responsibility: prepare and open/update a PR for a supplied branch and authorized revision.

It must never merge its own PR.













Miniapp 2 — Deployment Operator

One responsibility: deploy a specific human-approved merged commit/artifact and return deployment and health evidence.

It must reject an unauthorized target or revision.



These are useful examples because they exercise real external effects, rather than only trivial CRUD.

Both can use the same Kernel libraries where applicable, while owning their own provider-specific clients and configuration.

They should be independently buildable, executable and testable.
Stage 3 — Extract the minimum reusable durable library
After generating both, compare their implementations.

Ask:
- What code is genuinely identical?
- Which semantics must be identical for security and durability?
- Which parts are merely GitHub-specific or Fly-specific?
- What must survive process crashes?
- What can be reconstructed from the provider?
- Which state belongs to Studio versus the Miniapp?
- Which operations require human authorization?
Then validate the eight existing Kernel primitives against those actual implementations.

My expectation is that the most important shared value will be K5–K8:
- Effect journal.
- Idempotency.
- Typed retry and deadline handling.
- Effect receipts.
But do not assume all eight primitives need to be consumed by every Miniapp. The runtime contract should declare the subset each application actually uses.

The eight-primitive contract is frozen today. Any removal, addition or material change must follow the ADR process in §3.7.6; the prototypes should inform that decision rather than silently changing the contract.

5. The important architectural decision: who owns GitHub and deployment?
Here I think your UNIX philosophy points to a leaner architecture, but we need to be precise about authority.

Roadmap8.3 currently assigns:
- GitHub integration and PR/merge verification to Studio.
- Fly deployment and release verification to Studio.
- Miniapps are delivered software handed to humans.
Your proposal is:
- github-pr is a Miniapp.
- fly-deploy is a Miniapp.
- Other external capabilities are independent Miniapps.
- Each does one job, has a typed input/output contract, and can be composed with other Miniapps.
- Studio provides the durable control plane and invokes authorized Miniapps.
I prefer this direction.
Proposed UNIX-style composition
Studio Orchestrator
Identity, authorization, task state and execution coordination

GitHub PR
Open / update PR

Fly Deploy
Deploy / verify

Other tools
Single-purpose Miniapps



Typed inputs · outputs · exit status · effect receipts
Composable, independently executable programs

The critical boundary is that Studio must retain authorization, human approval, durable task state and release policy. A Miniapp executes its specifically authorized operation; it cannot authorize itself or bypass the human merge requirement.

This approach uses Miniapps for provider-specific capabilities and avoids putting every integration inside a growing Studio monolith.

There is one roadmap consequence: moving the actual PR and deployment execution into Miniapps changes the implementation responsibility described in Phases 4 and 5. If that is your intended permanent product direction, we should record a focused Owner-ratified roadmap amendment rather than pretend it is unchanged.
6. What I would prioritize now
I would reorder our practical development priorities as follows:
Priority	Work	Intended proof
1	Finish K2 Owner acceptance	Trusted grant foundation
2	Local Studio + local OpenCode	Working local generation loop
3	Generate two reference Miniapps	Real, independently executable Go programs
4	Validate Kernel v0 libraries against them	Prove reusable durable primitives
5	Compose GitHub PR and deployment Miniapps	UNIX-style external capabilities
6	Determine the minimum Studio control plane	Avoid unnecessary orchestration and persistence
7	Introduce Box/Slack/Sprites and remote operation	Only after the local path is proven

K3 remains a separate authorization decision. For now, local prototypes can be developed in a restricted, explicitly authorized development environment; they should not become production grant/admission callers.

One repository bookkeeping item: roadmap8.3_status.md still says K2 is awaiting independent review. That is now outdated relative to the completed K2 re-review report. It should be reconciled after your formal Owner decision.

My strategic recommendation
I would make the next milestone:

Local Miniapp Studio: OpenCode → Generate → Execute → Verify → Reuse.

Not Box integration. Not MCP. Not a dashboard. Not a complete Fly deployment platform.

First prove that local OpenCode can generate useful Go programs, that those programs can operate independently, and that our reusable Kernel makes them durable without every Miniapp reinventing infrastructure.

Then we will know what Studio genuinely needs to provide and what should simply be another small Miniapp.

One decision I need to distinguish before we amend the roadmap: Do you intend Miniapps to own the actual GitHub PR and Fly deployment operations while Studio retains authorization and orchestration, or do you also intend to transfer the approval and release-control workflows to Miniapps?

My recommendation is the first. It preserves Studio as the trusted control plane while giving you the modular, UNIX-style execution architecture you want.


That clarifies the product direction considerably. I agree with it, and I would make it our **primary development strategy from this point forward**.

I would summarize your philosophy in four words:

**Local-first. Reality-first. Dev-first. Durable-first.**

The objective is not to finish a large orchestration platform and then eventually produce Miniapps. The objective is to prove that Miniapp Studio can reliably generate useful Miniapps for real automation requirements, with durable state and reproducible development workflows.

# **1. The product boundary I now recommend**

There are two distinct products:

**Miniapp Studio — the generator**

Its job is to turn real automation requirements into working, tested, maintainable Go Miniapps.

It owns generation lifecycle, task state, prompt provenance, agent execution boundaries, approvals and generation evidence.

**Miniapps — the deliverables**

They implement actual automation requirements. They own their business logic, provider integrations, operational data and durable business effects.

Examples from our earlier discussions include CRM/VA automation and HR/WFM/payroll rule-driven automation. These are candidate application domains, not assumptions about which two we must build first.&#x20;

The responsibility boundary becomes:

# **Miniapp Studio**

**Generate useful, durable software**

Local OpenCode · Go generation · Taskfiles · Validation · Provenance

**Miniapp A**

Real automation capability

**Miniapp B**

Different real automation capability

**Human-owned applications**

Independent execution · Miniapp-owned data · Durable effects

Studio is not the runtime for the customer's business automation after handoff.

# **2. The new development priorities**

I would organize the immediate work into five milestones.

| Priority | Milestone                     | Acceptance outcome                                                         |
| -------- | ----------------------------- | -------------------------------------------------------------------------- |
| P0       | Local Studio + local OpenCode | Complete generation loop works locally                                     |
| P1       | First real Miniapp            | Actual automation requirement implemented, built and tested                |
| P2       | Second real Miniapp           | Different requirement demonstrates reuse and identifies missing primitives |
| P3       | Kernel validation             | Minimum reusable primitives proven against both applications               |
| P4       | Operational expansion         | Box, Sprites, GitHub PR, deployment and remote execution                   |

The first four are our immediate product-development priorities. P4 is important, but it need not delay them.

## **P0 — Local Studio + OpenCode**

The first demonstration should be simple:

1. Give Studio a real automation requirement.
2. Studio freezes the input and creates a bounded generation task.
3. Studio invokes your local OpenCode installation.
4. OpenCode generates a Go Miniapp.
5. The appropriate Taskfile automation builds and tests it.
6. Studio captures the result, task state and evidence durably.

No Box dependency, remote Sprite requirement, GitHub PR or Fly deployment is necessary yet.

Crucially, local-first refers to running Studio and OpenCode locally. It does not require replacing our established Neon-only authoritative persistence architecture with SQLite or another temporary database.

## **P1–P2 — Generate two real Miniapps**

This is the most important learning exercise.

Don't choose two toy CRUD applications. Choose two real automation requirements with actual operational constraints.

For each, document:

- Business input and expected output.
- Provider integrations and API boundaries.
- Permissions and allowed mutations.
- Business data ownership.
- Failure and retry semantics.
- Duplicate-event behavior.
- Required durable state.
- Human intervention and reconciliation requirements.
- Taskfile-based build/test acceptance.

The second Miniapp should deliberately exercise different requirements from the first. That is how we discover genuine shared primitives rather than inventing abstractions prematurely.

# **3. How the K-series fits**

I would not abandon the frozen Kernel architecture, but I would change how we validate and prioritize its implementation.

**Studio Kernel workstream K0–K6:**

| Work                               | Current disposition                                    | Priority                                  |
| ---------------------------------- | ------------------------------------------------------ | ----------------------------------------- |
| K0 — Contract reconciliation       | Completed                                              | Closed                                    |
| K1 — Platform identity             | Completed                                              | Closed                                    |
| K2 — Platform grants               | Independent review approved; Owner acceptance separate | Close now                                 |
| K3 — Authorization/admission       | Not authorized                                         | Production security gate                  |
| K4 — Revocation/lifecycle          | Pending                                                | Before trusted production execution       |
| K5 — Authoritative audit           | Pending                                                | Before production authorization decisions |
| K6 — Isolation/security acceptance | Pending                                                | Final Kernel acceptance                   |

**Miniapp-facing Kernel v0:**

K1–K8 remain the eight frozen reusable Go primitives. Each generated Miniapp consumes only the primitives it needs.

I would specifically use the two Miniapps to validate K5, K6, K7 and K8: effect journaling, idempotency, safe retries and receipts.

However, the eight-primitive contract remains frozen. A prototype cannot silently change it. Actual additions or material changes require the existing ADR and Owner approval process.

Also, K3–K6 of the Studio implementation workstream should not all become blockers to a restricted local generation experiment. They remain necessary for the corresponding trusted production authorization and execution gates.

# **4. Durable state is not negotiable**

Your emphasis here is important.

We should distinguish three kinds of durable state:

| State            | Owner                                          | Purpose                                                                                          |
| ---------------- | ---------------------------------------------- | ------------------------------------------------------------------------------------------------ |
| Generation state | Studio Neon                                    | Tasks, snapshots, plan references, agent sessions, approvals, provenance and generation evidence |
| Business state   | Each Miniapp's own database                    | Customers, records, workflow-specific information and business rules                             |
| Effect state     | Miniapp-owned Postgres using Kernel primitives | Idempotency, attempts, effect outcomes, UNKNOWN reconciliation and receipts                      |

We should not make Studio Neon the database for every generated application.

Nor should we turn the Kernel into a universal workflow engine.

The standard is still: minimum durable state, maximum explicit guarantees.

# **5. Dev-first means Taskfile-first**

I would make this a mandatory property of every generated Miniapp and Studio development.

| Environment          | Automated responsibility                                                            |
| -------------------- | ----------------------------------------------------------------------------------- |
| Local development    | Setup, configuration, development and local OpenCode execution                      |
| Local build          | Formatting, compile, static checks and artifact creation                            |
| Local test           | Fast and focused tests against the relevant dependencies                            |
| CI                   | Reproducible build and test execution with explicit results                         |
| Database integration | Focused Neon/disposable-database verification through approved Taskfile targets     |
| Production           | Packaging, deployment, runtime validation and operations — first-class but deferred |

Our previously locked three-tier testing policy continues:

- T1: fast DB-free checks on every change.
- T2: focused database and integration verification when relevant.
- T3: full regression/security suite at milestone and release gates.

We should not return to the practice of making every code change wait for an expensive full Neon test run.

Every Miniapp should arrive with reproducible Taskfile commands for developing, building and testing it. A generated application that can only be built by manually assembling shell commands is not a finished deliverable.

# **6. What happens to A1–A8?**

We should stop treating all eight conditions as prerequisites for the first useful Miniapp.

| Condition                             | New treatment                                                                                                |
| ------------------------------------- | ------------------------------------------------------------------------------------------------------------ |
| A1 — Box Publisher                    | Defer until Box-driven operation is needed                                                                   |
| A2 — Per-task file integrity          | Required before reliable multi-task/resumable generation                                                     |
| A3 — Sprite wake/hold                 | Defer until remote Sprite generation                                                                         |
| A4 — G1–G16/R1–R14 traceability       | Close at its applicable Phase 1 acceptance gate                                                              |
| A5 — W2 bundle construction           | Defer until Box intake                                                                                       |
| A6 — Policy precedence/scope envelope | Minimal enforceable scope is required immediately; full policy integration before autonomous production work |
| A7 — Dedup and prompt retention       | Full requirement before asynchronous Box/event-driven intake                                                 |
| A8 — Execution-class completeness     | Before automated workflow admission and broader orchestration                                                |

These conditions are retained. We are changing when they must be closed, not removing their guarantees.

Source: [Roadmap8.3 §15.1](https://github.com/PithomLabs/miniapp-studio/blob/main/plans/roadmap8.3.md?utm_source=chatgpt.com).

# **7. One important roadmap clarification**

I would preserve Roadmap8.3's frozen architecture, but establish a new immediate execution priority:

Proposed next milestone

# **Local-First Miniapp Generation**

**Objective:** Prove Studio can generate at least two useful, durable, independently executable Go Miniapps using local OpenCode.

**Exit criteria:**

- Real requirements, not synthetic demos.
- Repeatable generation from frozen inputs.
- Correct Go builds and automated tests.
- Durable business-effect handling where needed.
- Reusable Kernel primitives validated against both.
- Reproducible Taskfile automation.
- No dependency on Studio UI, remote Sprites, GitHub PRs or deployment for local acceptance.

I would not remove the later GitHub and Fly stages. They remain first-class operational capabilities in the overall product architecture, but their implementation can follow the successful generation milestone.

One distinction: Roadmap8.3 currently assigns PR and deployment gates to Studio. A future decision to have generated operator Miniapps perform those provider-specific operations would require a focused roadmap amendment. It is not necessary to settle that now.

## **My final recommendation**

Make **generating useful Miniapps** the immediate measure of Miniapp Studio's success.

Not the number of Kernel packages, database migrations, integrations, UI screens or orchestration services.

A successful first milestone is that you can describe a real automation requirement, let local OpenCode generate the Go application, and automatically develop, build and test it through Taskfiles—with durable state and no architectural shortcuts.

Then do it again with a second, genuinely different automation.

**Let real Miniapps prove which infrastructure deserves to become a permanent Studio or Kernel primitive.**

That is the reality-first approach: build something useful, let it encounter actual constraints, and extract only the durable foundations that survive.