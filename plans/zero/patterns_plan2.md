# **The Miniapp application runtime: what it is and how it works**

The most important architectural distinction is this:

**Miniapp Studio creates and governs software. The Miniapp application runtime executes the business application. The Kernel protects the correctness and safety of that execution.**

These are three different responsibilities. They should cooperate through stable contracts, but they should not become one giant runtime or share one authority system.

Your target architecture is a Go business-application runtime, with PostgreSQL/Neon as its persistence foundation, a small frozen kernel underneath, and versioned T1 libraries providing the reusable application infrastructure.

This follows the four-layer model in your attached architecture: Studio control plane, T1 Miniapp Foundation, T0 Kernel, and independently executable generated Miniapp.&#x20;

Pasted text(20261203-191755).txt



## **1. The complete architecture**

CONTROL PLANE

**Miniapp Studio**

Requirements · Generation · Validation · Admission · Approval · Build · Deployment · Handoff

Owns software creation and governance, not post-handoff business execution.

Approved, immutable Go application artifact + contracts

APPLICATION / DATA PLANE

**Generated Miniapp**

**Miniapp Framework Runtime**

Bootstrap · Operation registry · Dispatch · Context · Runtime lifecycle

**Application code**

Domain models · Business rules · Use cases · Provider adapters

**T1 — Miniapp Foundation**

Policy · Approvals · HTTP boundaries · Evidence · Execution helpers · Durable runtime

FROZEN FOUNDATION

**T0 — Kernel K1–K8**

Identity · Tenant context · Authorization · Evidence · Effect safety · Idempotency · Retry · Receipts

**Miniapp-owned Neon PostgreSQL**

Business data · Workflow state · Effect journal · Receipts

**External providers**

CRM · Payroll · Email · Accounting · Other SaaS APIs

Runtime executes independently after handoff

One correction to a common mental model: T1 is not a second kernel, and the Class D runtime is not a new kernel primitive. T1 is where reusable application-level mechanics live. The application decides which mechanics its business operations need.

The framework's exclusive Go/Miniapp execution contract and the separation between Studio and the delivered application are already established in the roadmap.&#x20;

miniapp-studio-ultimate-roadmap-v2.md



## **2. The internals of the application runtime**

I would think of the runtime as six cooperating subsystems.

### **A. Bootstrap and operation registration**

This is the runtime's entry point.

When a Miniapp starts, it:

- Loads its immutable application version and configuration.
- Establishes its Miniapp-owned Neon PostgreSQL connection.
- Initializes the Kernel and T1 libraries.
- Registers its supported operations.
- Initializes provider adapters and credentials.
- Initializes the appropriate execution workers.
- Exposes its supported ingress mechanisms.

Each operation has an explicitly defined execution contract. Its class is not inferred from whether the caller happens to be an AI agent or whether the operation happens to run asynchronously.

For example:

| Operation                                         | Class |
| ------------------------------------------------- | ----- |
| Look up a customer                                | A     |
| Create a CRM record asynchronously                | B     |
| Import 10,000 contacts                            | C     |
| Wait for owner approval before issuing an invoice | D     |

The classification belongs to the relevant operation/task/policy records. MiniappSpec v4 remains a user-intent record, not the runtime's application descriptor or authorization model.&#x20;

miniapp-studio-ultimate-roadmap-v2.md



### **B. Ingress and dispatch**

The runtime can have several entry points:

- HTTP requests.
- MCP tools.
- CLI commands.
- Provider webhooks.
- Scheduled or queued work.
- Workflow signals and timer wakeups.

But these must not implement different versions of the business logic.

They are thin adapters to one canonical application operation.

For example:

```
HTTP request ─────┐
MCP tool ─────────┤
CLI command ──────┼──> Application Use Case
Webhook ──────────┤
River worker ─────┤
Workflow resume ──┘
```

The application use case contains the actual business operation. The adapters handle transport, validation, and invocation.

This is particularly important for agent-invokable applications: an MCP call must not bypass authorization or execution safety just because it originated from an agent.

### **C. Identity, tenancy, and authorization**

Before executing a consequential operation, the runtime establishes the trusted execution context.

Conceptually, it contains:

```
Workload identity
Tenant identity
Authenticated principal
Operation identity
Execution identity
Correlation identity
Policy / authority context
```

The Kernel supplies the shared contracts, but the application owns the enforcement context and the relevant business permissions.

A tenant ID supplied by a request or River job argument is not itself authorization. The runtime must bind it to trusted identity and tenant-owned records, then enforce the correct authorization and isolation rules.

### **D. Application logic**

This is where the developer should spend most of their time.

For the Mom-n-Pop example:

```
IntakeLead()
CreateCRMRecord()
CalculateEstimate()
ProposeEstimate()
ApproveEstimate()
IssueEstimate()
```

These functions contain business meaning.

They should not implement their own:

- Idempotency machinery.
- Durable effect journals.
- Generic retry infrastructure.
- Tenant-context propagation.
- Audit receipt mechanics.
- Worker leasing and fencing.

Those are reusable responsibilities of the T1 and T0 layers.

The developer owns *what the business process does*. The runtime owns *how the process is safely executed*.

### **E. Class-specific execution coordinators**

This is the part that differentiates the runtime from an ordinary Go HTTP application.

The operation dispatcher selects the appropriate execution mechanism according to Class A–D.

| Class | Runtime behavior                                      | Principal responsibility          |
| ----- | ----------------------------------------------------- | --------------------------------- |
| A     | Execute synchronously                                 | Handler and transaction           |
| B     | Deliver and execute a retryable job                   | River + minirun execution safety  |
| C     | Deliver bounded work and preserve item-level progress | River + minirun batch/cursor      |
| D     | Persist and resume a durable business process         | PostgreSQL-native Class D runtime |

The four classes do not require four independent application frameworks. They are four execution modes composed from the same application runtime, contracts, and safety primitives.

### **F. Persistence and external effects**

The runtime uses its own PostgreSQL persistence, distinct from Studio's control-plane database.

It owns:

- Business entities.
- Operation and workflow state.
- Effect journals and idempotency records.
- Progress and checkpoints.
- Local approval state.
- Evidence and receipts.

Provider APIs remain external systems. Their actual outcomes cannot be assumed from a successful local database commit.

This is why K5–K8 are so important.

## **3. How the runtime interfaces with K1–K8**

The Kernel is not a workflow engine, business framework, or application server. It is a collection of small, stable contracts and mechanisms that applications can compose.

Here is the responsibility of each primitive inside the runtime.

| Primitive                  | Responsibility inside a Miniapp                                                                 |
| -------------------------- | ----------------------------------------------------------------------------------------------- |
| **K1 — Workload identity** | Establish the identity of the running Miniapp workload.                                         |
| **K2 — Tenant context**    | Propagate tenant identity through application operations and data access.                       |
| **K3 — Authorization**     | Evaluate Miniapp-local permissions for principals, resources, and actions.                      |
| **K4 — Audit/evidence**    | Record structured application events with actor, tenant, action, object, and provenance.        |
| **K5 — Effect journal**    | Track consequential external effects and their lifecycle.                                       |
| **K6 — Idempotency**       | Prevent duplicate logical business operations and protect ownership through claims and fencing. |
| **K7 — Retry/backoff**     | Provide bounded, typed retry behavior and cancellation/deadline handling.                       |
| **K8 — Effect receipts**   | Record durable evidence of external-effect attempts and their reported outcomes.                |

These are the eight primitives defined by the frozen Kernel v0 contract.&#x20;

roadmap8.3.md

roadmap8.2.md



### **The most important relationship: K5 + K6 + K8**

Suppose a Miniapp issues an invoice through an external accounting API.

The application calls its provider adapter through the effect-safety mechanism.

**External effect lifecycle**

1. **PENDING**

   The application has declared the intended effect.
2. **ATTEMPTING**

   A single valid owner claims execution under the K6 identity and fencing rules.
3. **Provider interaction**

   The adapter invokes the accounting API using the stable idempotency identity where supported.
4. **Terminal result**

   CONFIRMED

   FAILED

   UNKNOWN

   K5 records the outcome, K8 records the receipt, and K6 protects the logical operation.

The critical point is what happens when the provider request times out.

The runtime must not assume that the invoice was not issued. It records `UNKNOWN`, quarantines the ambiguous operation, and uses provider-specific reconciliation to establish the outcome. It must not blindly issue another invoice.

The Kernel supplies generic safety mechanics. The Miniapp owns the accounting integration, provider credentials, provider-specific response interpretation, and reconciliation logic.&#x20;

roadmap8.2.md



### **What the Kernel deliberately does not own**

It does not own:

- Customer or invoice models.
- CRM and payroll integrations.
- Workflow definitions.
- Business approvals.
- Scheduling.
- A generic process interpreter.
- AI agents or model calls.
- The Studio control plane.

These responsibilities belong above the Kernel, primarily in the Miniapp Foundation and application code. This is precisely the purpose of the T0/T1/T2 separation.&#x20;

Pasted text(20261203-191755).txt



## **4. Class B and C: River plus minirun**

This is an especially important distinction because the architecture intentionally gives River and minirun different responsibilities.

**Owner-approved authority split**

**River**

Delivery authority

Job delivery

Scheduling

Queue retries

**minirun + K5–K8**

Execution-safety authority

Claims and fencing

Idempotency

Effect reconciliation

One authority per concern. Neither becomes a competing queue or scheduler.

This is the explicit D1 ruling incorporated into the technology-boundary plan.&#x20;

technology-boundary-invariant-implementation-plan-v2.md



### **Class B example**

Imagine a customer submits a request to send a follow-up email.

1. The application validates and persists the request.
2. Within the appropriate PostgreSQL transaction, it enqueues a River job.
3. River delivers that job to a worker.
4. The worker establishes the trusted tenant and execution context.
5. minirun claims the logical tick using its execution identity and fencing rules.
6. The application executes the business operation.
7. If it sends an email, that external effect uses K5/K6/K8.
8. The worker reports the delivery outcome to River.

If the worker crashes, River can redeliver. But redelivery does not grant the new worker ownership of the existing logical execution. minirun determines who owns execution and whether an existing result can be safely replayed or adopted.

That separation is how you avoid relying on queue delivery semantics for business-effect correctness.

### **Class C example**

Now consider importing 10,000 CRM contacts.

A River job delivers the batch execution. minirun handles the actual bounded batch:

- It identifies the batch using a stable ID and input digest.
- It processes individual records.
- It preserves a durable cursor.
- It gives each record a stable idempotency identity.
- It resumes without replaying completed records.
- It enforces bounded execution and partial-failure semantics.

River is responsible for getting the work delivered again. minirun is responsible for knowing which business records have already been executed safely.

The existing minirun B/C machinery is the execution-safety foundation. The separate River adapter still needs to be delivered and integrated.&#x20;

todo(2).md

todo(2).md



### **Worker hosting**

For the MVP, the decision is to embed River workers in the existing application server process, behind a run interface.

This means the runtime can eventually support separate workers without changing the business-operation contracts.

Do not create a separate deployment topology just to get the first River adapter working.

For shared-queue tenancy, `tenant_id` in job arguments is a locator, not authority. Each worker must establish and validate its tenant context, then use K6-fenced execution to prevent cross-tenant or stale-worker execution.

## **5. Class D: the PostgreSQL-native durable application runtime**

This is the most substantial part of the application runtime that remains to be built.

A Class D operation is not merely a slow HTTP request or a long-running background job.

It is a business process whose state must survive process replacement, worker restarts, long waits, and external events.

Consider the following business process:

**Example: lead-to-estimate approval**

1. Receive and validate a lead.
2. Calculate an estimate using deterministic business rules.
3. Persist the estimate proposal.
4. **Wait for owner approval**

   Durable wait
5. Resume after an authenticated approval signal.
6. Issue the approved estimate through an external provider.
7. Reconcile any uncertain outcome and record the final evidence.

The Go process cannot simply hold an open function call while the owner thinks about the estimate. It might restart, deploy, or disappear.

The runtime therefore needs to persist the business execution state independently of the process.

### **A. Internal durable state model**

I would organize the initial Class D implementation around these logical records. These are proposed userland runtime structures, not new Kernel primitives.

| Record          | What it owns                                                                  |
| --------------- | ----------------------------------------------------------------------------- |
| Workflow run    | Identity, tenant, workflow version, current status, and execution generation. |
| Step checkpoint | Named step identity, execution state, and durable result reference.           |
| Signal          | Received external event, deduplication identity, and consumption state.       |
| Timer           | Due time, associated workflow, and wake-up state.                             |
| Execution lease | Current worker ownership, expiry, version, and fencing information.           |

The workflow state belongs in the Miniapp's PostgreSQL database.

It must not be placed inside K5's effect journal or K6's business-operation idempotency records. Those already have their own frozen contracts and lifecycle semantics.

For example:

```
workflow_run
    run_id
    tenant_id
    workflow_version
    status
    generation
    next_wake_at

workflow_step
    run_id
    step_name
    status
    result_reference
    completed_at

workflow_signal
    signal_id
    run_id
    signal_key
    payload_reference
    consumed_at

workflow_timer
    timer_id
    run_id
    due_at
    status
```

This is a conceptual schema, not an assertion that these exact table names or columns have already been finalized.

### **B. Step execution and checkpoints**

The runtime executes named Go business steps.

For example:

```
Step 1: ValidateLead
Step 2: CreateCRMContact
Step 3: CalculateEstimate
Step 4: PersistProposal
Step 5: WaitForOwnerApproval
Step 6: IssueEstimate
Step 7: RecordCompletion
```

A step is executed under a durable workflow claim.

When a step successfully completes, its checkpoint is committed.

When the process restarts, the runtime reads the workflow state and skips steps whose completion has already been durably recorded.

It must not simply replay the entire Go function and hope that business operations remain safe. For external effects, K5/K6/K8 remain independently responsible for effect safety.

This distinction matters:

- Workflow checkpoints establish which business steps have completed.
- K5–K8 establish what happened, or may have happened, at the external-effect boundary.

They solve related but different problems.

### **C. Durable waits, signals, and timers**

A workflow wait must be durable.

Suppose an estimate is waiting for its owner.

The runtime persists the wait state and releases the worker. It does not consume a worker goroutine for several days.

When an authenticated approval signal arrives:

1. The runtime validates the workflow identity and tenant.
2. It verifies the approval against Miniapp-local K3 permissions.
3. It durably records the signal with a deduplication identity.
4. It schedules or triggers workflow resumption.
5. A worker claims the workflow under its fencing generation.
6. The runtime resumes at the appropriate step.

Timers follow the same principle. The due time is durable state; an in-memory `time.Sleep` is never the source of truth.

River can provide delivery/wakeup where appropriate. The PostgreSQL workflow records remain authoritative, so duplicate or stale wakeups cannot independently advance the workflow.

### **D. Versioning and compatibility**

This is easy to overlook but important.

Imagine that a workflow is created under application version 5, then version 6 is deployed before the workflow resumes.

The runtime must know which workflow definition and step semantics the existing execution belongs to.

I recommend:

- Bind each workflow run to an immutable workflow version.
- Preserve named-step identity.
- Refuse unsupported versions rather than silently execute incompatible code.
- Require an explicit compatibility or migration decision before upgrading in-flight workflows.

The MVP does not need a sophisticated general-purpose workflow migration engine.

### **E. Cancellation and effects**

Cancellation means that the runtime stops issuing further work under the canceled execution.

It does not mean that external effects are reversed.

For instance, an email already sent stays sent. An invoice whose provider outcome is UNKNOWN must still be reconciled.

Workflow cancellation is application lifecycle state, not a new K5 effect state or K6 idempotency outcome.&#x20;

prompt68.2_plan(1).md



## **6. How Miniapp Studio interfaces with the application runtime**

This is where the control-plane/data-plane separation becomes critical.

Studio should interact with the application at the software lifecycle boundary, not participate in every business operation.

There are five important interfaces.

### **Interface 1 — Studio to the Miniapp framework**

Studio is responsible for generating and packaging an application that conforms to the Miniapp framework.

It binds together:

- Application source and version.
- Operation registrations and execution classes.
- Required capabilities.
- Kernel version and contract compatibility.
- Dependency versions.
- Tests and conformance evidence.
- Deployment configuration and approval records.

Before deployment, Studio's admission process checks that the application actually implements the declared behavior.

For example, an operation declaring Class B cannot simply contain some asynchronous Go code and claim to use River. Its implementation must satisfy the approved River delivery contract and minirun execution-safety boundary.

The framework contract, application source, and Studio admission checks must agree.

### **Interface 2 — T1 Foundation to the Kernel**

The T1 libraries use the public, frozen Kernel APIs.

For example:

```
Miniapp application
       |
       v
T1 execution helper
       |
       v
Kernel K5/K6/K7/K8 contracts
       |
       v
Canonical kernel/pgstore
       |
       v
Miniapp-owned PostgreSQL
```

The application should not privately extend Kernel internals or create another implementation of the same primitive.

A T1 library can provide a more convenient application-level API, but it must preserve the Kernel contract.

T1 remains replaceable only where its conformance requirements allow substitution. It does not have authority to change the frozen Kernel.&#x20;

roadmap8.2_review(1).md



### **Interface 3 — Runtime to PostgreSQL/Neon**

There are two distinct database ownership domains.

**Studio Neon**

Control plane

Builds, tasks, source artifacts, policies, approvals, deployment, and handoff records.

**Miniapp Neon**

Data plane

Business records, workflow execution, effects, idempotency, evidence, and receipts.

They may both use Neon PostgreSQL, but they must not share authority or operational state.

The generated application uses its own database connection and credentials. Its K5–K8 state is not stored in Studio's database.

After handoff, Studio must not become a hidden dependency for a Miniapp to execute its business operations.&#x20;

roadmap8.2.md



### **Interface 4 — Runtime to River**

For B/C operations, the integration should look like:

```
Miniapp Application
       |
       | business transaction + enqueue
       v
Neon PostgreSQL <----> River
                         |
                         | deliver job
                         v
                    River Worker
                         |
                         v
                 minirun execution
                         |
                         v
                     K5–K8
                         |
                         v
                  Business outcome
```

River knows about jobs and their delivery lifecycle.

minirun knows about logical execution ownership and safe business execution.

This separation must be preserved even when both run inside the same server process.

### **Interface 5 — Runtime to external providers**

The application owns provider adapters.

For example:

```
Application Use Case
       |
       v
CRM Adapter
       |
       v
K5/K6 Effect Safety
       |
       v
External CRM API
       |
       v
K5 Outcome + K8 Receipt
```

Studio should not hardcode the CRM provider, accounting provider, model provider, or provider-specific business semantics into the runtime.

An application can switch providers without rewriting the Kernel or Studio control plane.

## **7. Where the T1 Miniapp Foundation fits**

I would treat T1 as the standard library of the business-application runtime.

Your attached architecture identifies these principal capabilities:

| T1 library  | Role                                                       |
| ----------- | ---------------------------------------------------------- |
| `policy`    | Deterministic business decisions and verdict aggregation   |
| `approvals` | Business approval lifecycle                                |
| `httpbound` | Strict HTTP boundary, routing, and request validation      |
| `webauth`   | Browser session and web security                           |
| `evidence`  | Run records, decisions, refusals, and operational evidence |
| `ministd`   | Common safe Go application utilities                       |
| `evalkit`   | Adversarial tests and fault-injection support              |
| `runlib`    | Bounded execution mechanics and reusable execution helpers |
| `aillib`    | Optional AI capabilities                                   |

These libraries do not all need to be included in every application. They are selected according to the application's declared capabilities.

A payroll Miniapp, for instance, would use different domain logic and provider adapters from a CRM Miniapp, even though both use the same underlying runtime contracts.

The most important constraint is that T1 modules remain libraries called by the application. They must not quietly become another process manager, generic workflow interpreter, or independent authorization system.&#x20;

Pasted text(20261203-191755).txt



## **8. What is built versus what remains**

It is useful to distinguish completed foundations from the remaining runtime work.

| Component                                  | Current position                                        |
| ------------------------------------------ | ------------------------------------------------------- |
| Kernel K1–K8                               | Complete and frozen                                     |
| K3-TX and atomic cancellation coordination | Implemented and tested                                  |
| minirun Class B tick execution             | Implemented                                             |
| minirun Class C batch/cursor execution     | Implemented                                             |
| K5–K8 effect-safety integration            | Implemented                                             |
| Studio control-plane architecture          | Established                                             |
| Neon endpoint and dependency governance    | Implemented, with owner live-validation tasks           |
| River adapter                              | Pending RT track                                        |
| PG-native Class D runtime                  | Pending WU-RTD                                          |
| DBOS                                       | Bounded existing pilot; not the default Class D runtime |

The current live tracker still lists River delivery and WU-RTD as separate pending tracks.&#x20;

todo(2).md

todo(2).md



## **9. My recommendation for the eventual MVP**

I would avoid attempting to build a large general-purpose application runtime all at once.

The best proof is one small business application that exercises all four execution classes.

**Golden-path application: Mom-n-Pop**

One business domain, four execution modes, one runtime.

**Class A — Lead lookup**

Synchronous

Find a customer and validate the submitted information.

**Class B — Follow-up**

River

Send a customer follow-up through a safely retried external effect.

**Class C — Contact import**

River + minirun

Import a bounded batch with durable progress and per-record idempotency.

**Class D — Estimate approval**

PG-native

Calculate an estimate, wait for the business owner, resume upon approval, and safely issue the estimate.

All four should use the same:

- Go/Miniapp framework.
- Miniapp-owned Neon PostgreSQL.
- Kernel K1–K8.
- T1 Foundation.
- Identity, tenant, authorization, evidence, and provider boundaries.

The application should pass its ordinary business tests with AI completely disabled. AI can be introduced later as an optional proposal-producing component.

For Class D, keep the first version deliberately limited to sequential named steps, checkpoints, durable waits, signals, timers, restart recovery, cancellation, and immutable workflow version identity. Defer parallel workflow graphs, automatic compensation, and sophisticated migration tooling.

## **10. The architectural principle I would preserve**

There is a simple rule that should guide all subsequent implementation decisions:

**The framework defines how applications execute. T1 supplies reusable application mechanics. The Kernel guarantees safety. The Miniapp owns business meaning.**

In practical terms:

- Studio knows how to create and deliver the application.
- The Miniapp framework knows how to host and invoke it.
- T1 knows how to provide reusable application-level behavior.
- K1–K8 know how to protect identity, authority, durable effects, and evidence.
- The Miniapp's own code knows what the business actually needs to accomplish.

That last distinction is what prevents Miniapp Studio from becoming a massive agent framework or a complicated generic workflow platform.

You are building a **business-application runtime with durable execution capabilities**, not an autonomous agent runtime with a collection of business tools. That is a much stronger foundation for generating real, independently executable business software.


## T1 Library

Yes. **T1 is domain-agnostic**, just like T0. The distinction is that T0 provides the small, frozen kernel contracts, while T1 provides reusable, higher-level Go libraries built on those contracts.

T1 must work across business domains: HR, payroll, CRM, finance, healthcare, inventory, customer support, and whatever Miniapp Studio generates next. It must not encode the business concepts, rules, or workflows of any one industry.

For example:

| T1 library              | Domain-agnostic responsibility            | What remains Miniapp-specific                          |
| ----------------------- | ----------------------------------------- | ------------------------------------------------------ |
| `policy`                | Reusable policy evaluation mechanisms     | Business rules and policy meaning                      |
| `approvals`             | Approval mechanics and reusable contracts | What requires approval, thresholds, eligible approvers |
| `httpbound` / `webauth` | HTTP and web security boundaries          | Application-specific endpoints and permissions         |
| `evidence`              | Reusable evidence recording mechanisms    | Which business events matter and their meaning         |
| `ministd`               | Common Miniapp conventions                | Application-specific configuration                     |
| `evalkit`               | Evaluation and conformance support        | Domain-specific evaluation criteria                    |
| `runlib`                | Reusable execution support                | Business operations and their orchestration            |
| `aillib`                | Optional AI-related capabilities          | Whether and how the application uses AI                |

The governing principle is:

**T1 provides reusable mechanisms; the Miniapp owns business meaning.**

An approval library, for instance, can provide generic approval mechanics. It must not decide that payroll above a certain amount requires a manager's approval. That rule belongs to the payroll Miniapp.

The resulting architecture is:

- **T0:** Domain-agnostic kernel invariants.
- **T1:** Domain-agnostic, reusable Go capabilities.
- **Miniapp:** Domain-specific business logic, policies, data, integrations, and workflows.
- **Studio:** Creates, validates, packages, deploys, and hands off Miniapps.

One important constraint: domain-agnostic does not mean building a universal workflow engine or accumulating abstractions for every conceivable use case. A T1 capability should earn its place through genuine reuse, clear boundaries, and conformance tests.




## Addendum

**Yes. Observability belongs in T1, and I would consider it a foundational library rather than an optional convenience.** I would add an `observe` or `observability` package covering structured logs, metrics, distributed traces, and correlation-context propagation.

That fits the attached architecture: T1 is the reusable application-level foundation, while the Miniapp owns business meaning and the Kernel owns safety invariants. The runtime already carries execution and correlation identities across HTTP, MCP, CLI, webhooks, River workers, and durable workflow resumes. Observability should make those execution paths visible without changing their authority or correctness semantics.&#x20;

patterns_plan2.md

patterns_plan2.md



The important design boundary: **T1 observes execution; it must not become another source of truth for execution.** Logs and telemetry must never determine whether an effect happened, whether a workflow completed, or whether an authorization decision was valid. K4/K8 evidence and receipts remain distinct from diagnostic telemetry.&#x20;

patterns_plan2.md

patterns_plan2.md



## **1. Add observability as a foundational T1 library**

I would name it `observe` or `observability`. My preference is `observe`.

Recommended: Core T1

`observe`**&#x20;— application-wide observability**

**Logs**

Structured diagnostic events

**Metrics**

Health, performance, usage

**Traces**

End-to-end execution paths

It should correlate the complete execution lifecycle:

HTTP / Web UI / MCP / CLI / Webhook

Application operation

River delivery / Class D workflow

Database and Kernel operations

External provider / AI model / tool call

All stages should share trace context and useful execution identifiers, including across process boundaries and durable workflow resumes.

I would use **OpenTelemetry as the instrumentation standard**, rather than inventing a proprietary telemetry model. Go libraries should depend on the OpenTelemetry API; the application bootstrap should configure the SDK, exporters, sampling, and shutdown. That avoids forcing every T1 library to choose a telemetry vendor or configure its own exporter.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://opentelemetry.io\&sz=32)

OpenTelemetry+1



Important details:

- Correlate trace, span, operation, workflow, execution, and provider-call identities.
- Include tenant context where appropriate, but do not put tenant IDs, user IDs, or workflow IDs into high-cardinality metric labels.
- Record queue latency, workflow duration, retries, fencing conflicts, UNKNOWN effects, reconciliation debt, provider errors, model latency, token usage, and cost.
- Redact secrets and sensitive payloads. Do not log entire prompts, model outputs, documents, or HTTP bodies by default.
- Telemetry failures must never break business transactions or alter effect outcomes.

**Keep three evidence systems distinct:**

| System              | What it proves                                                             |
| ------------------- | -------------------------------------------------------------------------- |
| `observe` telemetry | What the application reports about its execution and operational behavior  |
| Kernel K4 evidence  | Application-recorded business and audit events                             |
| Kernel K8 receipts  | Durable evidence concerning external-effect attempts and reported outcomes |

A successful log entry is not proof that an external payment happened. A trace is not an audit receipt. This distinction is important to the architecture already documented in your attachment.&#x20;

patterns_plan2.md

patterns_plan2.md



For AI applications, there is an additional consideration: tracing model calls, agent decisions, tool calls, and their results. OpenTelemetry's GenAI agent semantic conventions are still marked as development, so I would use them as an evolving compatibility target rather than freeze their current attribute schema into T1.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://github.com\&sz=32)

GitHub+1



## **2. Other T1 libraries I would add**

Your document already identifies `policy`, `approvals`, `httpbound`, `webauth`, `evidence`, `ministd`, `evalkit`, `runlib`, and optional `aillib`. It also places the durable runtime above the frozen Kernel.&#x20;

patterns_plan2.md



I would expand that foundation as follows.

### **Core additions**

| Proposed library | Responsibility                                                                              | Why it matters                                                        |
| ---------------- | ------------------------------------------------------------------------------------------- | --------------------------------------------------------------------- |
| `observe`        | Logs, metrics, traces, correlation                                                          | Diagnose distributed failures and understand production behavior      |
| `identity`       | Transport-neutral authenticated principal and delegation context                            | Preserve who initiated an action, including human-to-agent delegation |
| `config`         | Typed configuration, validation, versioning, safe secret references                         | Consistent, predictable deployment behavior                           |
| `health`         | Readiness, liveness, dependency health, graceful shutdown and draining                      | Reliable deployment, worker replacement and maintenance               |
| `resilience`     | Deadlines, timeouts, circuit breakers, bulkheads, rate limits, load shedding                | Prevent cascading failures and resource exhaustion                    |
| `providerkit`    | Safe outbound HTTP, provider error normalization, response validation, webhook verification | Consistent external integration boundaries                            |
| `blobkit`        | Safe file intake, metadata, checksums, size limits, tenant-scoped object references         | Support document-heavy web applications and AI/RAG applications       |

A few boundaries are particularly important:

`identity`**&#x20;does not replace K1–K3.** It helps translate verified web, API, MCP, CLI, and agent authentication into a consistent principal/delegation context. The Kernel and Miniapp's authorization rules still determine what that principal can do.

`resilience`**&#x20;does not introduce another retry engine.** It supplies timeouts, concurrency control, circuit breakers and resource protection. K7 owns bounded retry behavior; River owns queue delivery and retry scheduling.

`providerkit`**&#x20;does not become a collection of hardcoded SaaS integrations.** CRM, payroll, accounting and AI provider adapters remain Miniapp-owned. T1 provides safe generic integration mechanics.

`health`**&#x20;does not become a process supervisor.** It exposes health and lifecycle hooks that the hosting environment can use.

### **Optional additions**

| Proposed library   | Responsibility                                                                       | When to include                                                       |
| ------------------ | ------------------------------------------------------------------------------------ | --------------------------------------------------------------------- |
| `privacy`          | Data classification, redaction, retention hooks and privacy-safe telemetry           | Applications handling personal, financial or confidential data        |
| `realtime`         | SSE/WebSocket connection lifecycle and authenticated event delivery                  | Applications requiring live dashboards, notifications or streaming UI |
| `searchkit`        | Reusable search and retrieval interfaces                                             | Applications with document discovery or AI-assisted retrieval         |
| `aillib` evolution | Model clients, bounded agent turns, tool invocation and structured output validation | Applications that expose AI capabilities                              |

These should be capability-selected rather than automatically included in every Miniapp.

## **3. An additional AI-specific layer**

I would evolve the existing optional `aillib` rather than introduce a generic autonomous-agent framework.

Optional T1 capability

Its responsibility should be to make AI a safe, bounded way of interacting with the business application.

`aillib`**&#x20;— AI application capabilities**

**Model client**

Provider-neutral model invocation, deadlines, token budgets, usage accounting, cancellation and structured output.

**Tool boundary**

Typed tool schemas, registered-operation binding, principal and tenant propagation, K3 authorization, and approval enforcement.

**Bounded execution**

Maximum turns, maximum tool calls, execution budgets, output-size limits and explicit stopping conditions.

**Untrusted-content handling**

Clear separation of trusted instructions from user input, retrieved documents and external tool results.

**Evaluation and observability integration**

Model/tool traces, failure analysis, adversarial evaluations, usage and cost measurements.

This is particularly important because an agent can fail in ways that ordinary infrastructure metrics will not expose. OWASP's agent security guidance calls out the need to monitor decisions, tool calls, outcomes, costs, and unusual behavior, while protecting sensitive data in telemetry.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://cheatsheetseries.owasp.org\&sz=32)

OWASP Cheat Sheet Series+2



I would impose one non-negotiable rule:

**An AI agent can propose and invoke authorized application operations, but it cannot bypass the application runtime to access business data or perform external effects directly.**

The business operation remains the same whether invoked by a person in a browser, an MCP client, or an AI agent.

## **4. What I would standardize in the T1 catalogue**

I would organize the eventual T1 foundation into capability groups:

| Group                             | Libraries                               |
| --------------------------------- | --------------------------------------- |
| Application foundations           | `ministd`, `config`, `health`           |
| Identity and boundaries           | `identity`, `httpbound`, `webauth`      |
| Business authority                | `policy`, `approvals`                   |
| Execution and reliability         | `runlib`, `resilience`, durable runtime |
| Evidence and visibility           | `evidence`, `observe`                   |
| External integrations             | `providerkit`, `blobkit`                |
| Quality and conformance           | `evalkit`                               |
| Optional AI capabilities          | `aillib`                                |
| Optional specialized capabilities | `privacy`, `realtime`, `searchkit`      |

A Miniapp should declare the capabilities it requires. For instance:

**Example capability profiles**

**Web application**

identity · httpbound · webauth · observe · health · config · resilience

**AI-enabled application**

identity · policy · approvals · observe · aillib · evalkit · providerkit

Both profiles use the same business operations, Kernel contracts and application-owned data. These are illustrative capability selections, not a finalized dependency manifest.

## **5. What I would deliberately keep out of T1**

There are several tempting additions that could undermine the architecture:

- A new generic workflow engine or scheduler. Class B/C and Class D already have defined execution authorities.
- A second authorization framework. K3 and Miniapp-local policy enforcement own this boundary.
- An agent autonomy framework that controls business decisions independently of the Miniapp.
- Vendor-specific CRM, accounting or payroll SDKs as mandatory foundation dependencies.
- A universal event bus, distributed-lock service, or alternative idempotency mechanism that duplicates Kernel responsibilities.
- Frontend UI component frameworks. T1 is the Go application foundation, not a frontend component library.

## **My recommendation**

I would prioritize the additions in this order:

1. **First:&#x20;**`observe`

   Make execution visible across all transports, workers, workflows and external effects.
2. **Second:&#x20;**`identity`**&#x20;and&#x20;**`config`

   Establish trustworthy human/agent identity propagation and predictable application configuration.
3. **Third:&#x20;**`health`**&#x20;and&#x20;**`resilience`

   Make applications recover gracefully from process replacement, provider outages and overload.
4. **Fourth:&#x20;**`providerkit`**&#x20;and&#x20;**`blobkit`

   Standardize the most common external integration and document-ingestion boundaries.
5. **Fifth: evolve&#x20;**`aillib`

   Add bounded model/tool capabilities and agent-specific security and evaluation support.

The end goal should be a **reliable business-application foundation that can expose the same application through a web UI, APIs, MCP and AI agents** without implementing separate business logic or weakening its execution guarantees.

One final qualification: T1 should not become a giant standard library that every application must import. Each library needs a narrow contract, independent conformance tests, and a clear reason to exist across multiple Miniapps. That preserves the distinction in your architecture: T1 provides reusable mechanics; the Miniapp owns business meaning.&#x20;

patterns_plan2.md



I would make `observe`, `identity`, `config`, `health`, and `resilience` the next architectural design subjects, before expanding the optional integrations and AI capabilities.


## Twelve-Factor App

**Yes.&#x20;**`config`**&#x20;should absolutely be part of the essential T1 foundation.** I would make it one of the first packages implemented.

My final recommendation is to establish a **12-package core T1 foundation**, with additional capability packages for Web UI, asynchronous execution, durable workflows, and AI. All packages remain domain-agnostic, and Miniapps only include the capabilities they actually need.

The design objective is not merely to follow Twelve-Factor. It is to produce independently deployable Go applications that are observable, secure, horizontally scalable, resilient to process failure, and safe when executing distributed business operations.

## **1. Final T1 core foundation**

Recommended core catalogue

| Package       | Essential responsibility                                                               |
| ------------- | -------------------------------------------------------------------------------------- |
| `config`      | Typed, validated, environment-driven application configuration                         |
| `identity`    | Workload, principal, tenant, delegation and execution-context propagation              |
| `policy`      | Reusable authorization and policy evaluation mechanisms                                |
| `evidence`    | Structured business evidence and integration with K4/K8                                |
| `observe`     | Structured logs, metrics, distributed traces and correlation                           |
| `lifecycle`   | Startup, readiness, graceful shutdown, draining and resource cleanup                   |
| `resilience`  | Timeouts, deadlines, circuit breakers, bulkheads, concurrency limits and backpressure  |
| `providerkit` | Safe outbound HTTP, provider boundaries, error normalization and webhook verification  |
| `httpbound`   | HTTP server boundary, request validation, transport limits and middleware              |
| `runlib`      | Bounded execution helpers and common runtime execution conventions                     |
| `minirun`     | Class B/C execution safety, claims, fencing, progress and idempotency integration      |
| `evalkit`     | Conformance testing, fault injection, adversarial testing and reliability verification |

These are the essential reusable mechanisms I would standardize. The existing Kernel remains the authority for its frozen K1–K8 contracts; none of these T1 packages should reimplement those primitives.

### **Why these 12?**

They cover the fundamental requirements of a robust distributed application:

- Configuration and dependency management.
- Trusted identity and authorization.
- Business evidence.
- Operational visibility.
- Process lifecycle and graceful termination.
- Failure containment and resource management.
- Safe interaction with external services.
- Consistent ingress boundaries.
- Safe execution and recovery.
- Testable reliability guarantees.

## **2. Configuration must be a first-class T1 package**

Mandatory

Twelve-Factor Factor III explicitly requires deployment-varying configuration to be stored in the environment. It includes database connection handles, external service credentials, and deployment-specific values. It also distinguishes deployment configuration from internal application configuration that does not vary between deployments.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://12factor.net\&sz=32)

12factor.net



I would define `config` with these responsibilities:

| Capability             | Expected behavior                                                    |
| ---------------------- | -------------------------------------------------------------------- |
| Environment loading    | Environment variables are the authoritative production source        |
| Typed configuration    | Decode into typed Go structs                                         |
| Validation             | Fail fast on invalid or missing required configuration               |
| Defaults               | Explicit, safe defaults only                                         |
| Secret handling        | Never expose secret values through logs or diagnostics               |
| Documentation          | Generate or expose a machine-readable configuration specification    |
| Resource configuration | Validate database, provider, queue and telemetry connection settings |
| Deployment identity    | Capture environment, release, service and instance metadata          |

**Important architectural decisions:**

1. Production secrets are injected by the deployment platform or secret manager. `config` is not itself a secret manager.
2. Production applications must not depend on `.env` files or configuration files baked into container images.
3. Configuration should be loaded and validated during startup, producing an immutable configuration snapshot.
4. Configuration changes that affect process behavior should normally require a new release or controlled restart, not invisible dynamic mutation.
5. Configuration errors must be actionable but must never reveal credentials.

I would also make the configuration specification available to Miniapp Studio so it can generate accurate deployment configuration and validate required environment variables before deployment.

## **3. Capability-specific T1 packages**

Not every Miniapp needs these packages, but they should be part of the standardized T1 catalogue.

| Package     | When required             | Responsibility                                                         |
| ----------- | ------------------------- | ---------------------------------------------------------------------- |
| `webauth`   | Browser-based application | Browser sessions, authentication and web security                      |
| `approvals` | Human approval workflows  | Approval lifecycle, decisions and authorization integration            |
| `river`     | Class B/C operations      | Approved River delivery and retry adapter                              |
| `durable`   | Class D operations        | PostgreSQL-native durable workflows, waits, signals and recovery       |
| `aillib`    | AI-enabled applications   | Model invocation, bounded agent execution and tool orchestration       |
| `toolbound` | MCP/agent exposure        | Safely expose registered application operations as authenticated tools |
| `blobkit`   | Document/file workloads   | File intake, validation, metadata and tenant-scoped object references  |

Two particularly important boundaries:

- `river` must preserve the existing authority split: River owns delivery and retries; minirun/K5–K8 own execution safety.
- `durable` must remain the PostgreSQL-native Class D runtime, not a competing workflow engine.

Likewise, `aillib` must never become an independent business authorization or execution framework. Agents invoke existing Miniapp operations through the same identity and policy boundaries as human users.

The attached architecture already establishes that HTTP, MCP, CLI, webhooks, River and durable workflow resumes should converge on the same canonical business operations. These packages support that model rather than creating separate application logic.&#x20;

patterns_plan2.md



## **4. How the T1 foundation implements Twelve-Factor**

An important distinction: Twelve-Factor is an application design methodology, not a requirement to create twelve packages. Some factors belong to Studio, the framework runtime or the deployment platform rather than T1.

| Twelve-Factor principle | Primary implementation responsibility                                       |
| ----------------------- | --------------------------------------------------------------------------- |
| I. Codebase             | Git, repository and Studio                                                  |
| II. Dependencies        | Go modules, dependency pinning and build pipeline                           |
| III. Config             | `config`                                                                    |
| IV. Backing services    | `config`, `providerkit`, database and River adapters                        |
| V. Build, release, run  | Studio and immutable application artifacts                                  |
| VI. Processes           | `runlib`, `minirun`, `durable`, external persistence                        |
| VII. Port binding       | Framework bootstrap and `httpbound`                                         |
| VIII. Concurrency       | `runlib`, `resilience`, River and process model                             |
| IX. Disposability       | `lifecycle`                                                                 |
| X. Dev/prod parity      | Studio, `config`, `evalkit` and conformance tests                           |
| XI. Logs                | `observe`                                                                   |
| XII. Admin processes    | Framework CLI and one-off commands using the same release and configuration |

The original methodology emphasizes portable deployment, attached backing services, stateless processes, horizontal scaling, graceful shutdown and logs as event streams.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://12factor.net\&sz=32)

12factor.net+1



Two details deserve special attention:

**Logs should be event streams**, not application-managed log files. `observe` should support structured output to stdout and portable telemetry export.

**Disposability must be designed into the runtime.** On termination, a process should stop accepting new work, stop claiming jobs, drain in-flight operations within a bounded period, flush telemetry and release resources. It must not assume that it will always have time to finish.

## **5. Non-negotiable boundaries between T1 packages**

I would freeze these architectural rules as part of the T1 contract.

| Concern                                         | Authority                                  |
| ----------------------------------------------- | ------------------------------------------ |
| Identity, tenancy, authorization invariants     | Kernel K1–K3 and Miniapp-local enforcement |
| Business evidence and effect receipts           | Kernel K4/K8 contracts                     |
| Effect safety, idempotency and retry invariants | Kernel K5–K7                               |
| Business policy meaning                         | Miniapp                                    |
| Human approval requirements                     | Miniapp                                    |
| Diagnostic telemetry                            | `observe`                                  |
| Deployment configuration                        | `config`                                   |
| Failure containment                             | `resilience`                               |
| Job delivery and retry scheduling               | River                                      |
| Class B/C execution safety                      | minirun                                    |
| Class D workflow state and recovery             | `durable`                                  |
| AI model and tool invocation                    | `aillib` and `toolbound`                   |
| Software lifecycle and deployment               | Studio                                     |

In particular:

- `resilience` must not introduce another retry engine competing with K7 or River.
- `observe` must not become an audit or effect-receipt authority.
- `identity` must not introduce an alternative authorization system.
- `providerkit` must not become a collection of mandatory vendor-specific SDKs.
- `lifecycle` must not become a process supervisor.
- `durable` must not become a generic scheduler.
- `aillib` must not become a separate business application runtime.

## **6. What I would exclude from the essential foundation**

I would not make these mandatory T1 packages:

| Candidate               | Decision                                                                                                     |
| ----------------------- | ------------------------------------------------------------------------------------------------------------ |
| `ministd`               | Avoid a catch-all package. Put capabilities in clearly owned packages.                                       |
| `searchkit`             | Optional specialized capability                                                                              |
| `realtime`              | Optional UI capability                                                                                       |
| `blobkit`               | Optional capability, not every app needs document processing                                                 |
| `privacy`               | Treat privacy and data minimization as cross-cutting requirements of identity, evidence, observe and storage |
| Generic event bus       | Do not introduce another distributed coordination mechanism                                                  |
| Generic workflow engine | Already have explicit B/C and D execution authorities                                                        |
| Generic agent framework | AI is an optional application capability, not the foundation                                                 |

I would rather have twelve well-designed packages with narrow contracts than thirty packages that produce overlapping abstractions.

## **7. Final architectural picture**

**Miniapp Studio**

Generate · Validate · Package · Deploy · Handoff

**Generated Miniapp**

Business operations · Domain models · Provider adapters

**T1 — Miniapp Foundation**

config

identity

policy

evidence

observe

lifecycle

resilience

providerkit

httpbound

runlib

minirun

evalkit

**Capability packages**

webauth · approvals · river · durable · aillib · toolbound · blobkit

**T0 — Frozen Kernel K1–K8**

Identity · Authority · Evidence · Effect safety · Idempotency · Retry · Receipts

**Miniapp-owned Neon PostgreSQL**

Business data · Workflows · Effects · Evidence · Receipts

This retains the central principle in your architecture: Studio creates and governs software; T1 provides reusable application mechanics; T0 guarantees safety; each Miniapp owns its business logic and state.&#x20;

patterns_plan2.md



## **Final decision**

I would freeze the T1 design direction around:

- **12 core packages** for the essential application foundation.
- **7 capability packages** for web authentication, approvals, B/C, D, AI, agent tools and files.
- No mandatory frontend framework.
- No generic agent runtime.
- No new Kernel primitives.
- No duplicate authorization, retry, workflow or effect-safety authorities.
- Every package independently versioned, documented, conformance-tested and selectively included.

And yes: `config`**&#x20;is mandatory, not optional.** It should be among the first T1 packages implemented, alongside `observe`, `identity` and `lifecycle`.

I would use this as the proposed final T1 catalogue and treat further additions as requiring a concrete cross-Miniapp reuse case, a clearly bounded responsibility, and conformance tests.


LOCKED — T1 ARCHITECTURE

The proposed T1 catalogue is now the **architectural baseline for Miniapp Studio**.

### **Locked catalogue**

**12 core T1 packages**

1. `config`
2. `identity`
3. `policy`
4. `evidence`
5. `observe`
6. `lifecycle`
7. `resilience`
8. `providerkit`
9. `httpbound`
10. `runlib`
11. `minirun`
12. `evalkit`

**7 capability packages**

1. `webauth`
2. `approvals`
3. `river`
4. `durable`
5. `aillib`
6. `toolbound`
7. `blobkit`

### **Locked architectural rules**

- T1 is domain-agnostic and consists of reusable Go application libraries.
- `config` is mandatory and follows Twelve-Factor configuration principles.
- Core packages are foundational; capability packages are included according to application requirements.
- T1 uses frozen Kernel K1–K8 contracts and introduces no new Kernel primitives.
- No duplicate authorization, effect-safety, idempotency, retry, scheduling or workflow authorities.
- Observability, business evidence and effect receipts remain distinct.
- AI is optional. AI agents and Web UI applications invoke the same canonical business operations.
- No mandatory frontend framework or generic agent framework.
- Every package requires a narrow responsibility, documented contract, independent conformance tests and controlled versioning.

**Change-control rule:** Future additions, removals or responsibility changes require an explicit architectural decision supported by a concrete need and cross-Miniapp reuse justification. This baseline is not to be casually expanded during implementation.

The T1 catalogue is locked. Future engineering work should implement and conform to it rather than reopen its architecture.