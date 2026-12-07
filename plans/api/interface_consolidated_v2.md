# Miniapp Application API — Consolidated Interface v2

**Status:** Revised target contract incorporating the 2026-12-05 adversarial review  
**Version:** 2.0  
**Design posture:** Maximal engine, minimal application API  
**Scope:** Four execution classes A–D; five registration forms; developer-facing application contract and required operational/compatibility contracts

---

## 0. Executive decision

Adopt the existing consolidated design as the foundation, with the three required structural amendments incorporated into the contract:

1. **Stable logical identity:** effect identity is based on tenant, operation, business `LogicalKey`, and effect site. It never includes execution ID, generation, or owner. Every mutating/asynchronous operation declares the required logical identity.
2. **Declared signals:** waits have an explicit signal contract covering who may deliver, one-shot versus repeat behavior, authorization, approval constraints, content binding, expiry, duplicate handling, and authenticated external delivery.
3. **Safe re-entry for Jobs and Batch items:** `Task` and `Item` steps are journaled at step granularity. A committed `Tx` step and its completion marker are atomic; re-entry skips completed sites and returns recorded results. Class B/C remain bounded execution classes, not miniature Class D workflows.

The review's N-1 through N-6 additions are also incorporated as target-contract requirements: capability limits and provider idempotency declarations; in-flight async compatibility; typed aggregate identity; scheduled and webhook ingress; operator verbs for held work and introspection; and explicit `Source`/`Record`/cursor semantics for Batch.

**The design philosophy remains unchanged:**

> The developer declares business intent and writes business logic. The engine owns execution, persistence, identity, authorization enforcement, scheduling, recovery, reconciliation, and proof.

This document defines the target application contract. It does not claim that the illustrative Go signatures are already implemented or directly compatible with the existing T1 and Kernel interfaces. Compatibility must be proven before implementation. No new Kernel primitive, K1–K8 contract change, or T1 catalogue expansion is authorized by this design.

## 1. Design goals and non-goals

### 1.1 Goals

- Make the common business API small and learnable.
- Make invalid combinations unrepresentable where Go's type system can enforce them.
- Keep infrastructure policy out of per-operation declarations.
- Preserve tenant isolation, authorization, atomic continuation, logical idempotency, effect safety, fencing, recovery, and evidence.
- Keep business-visible outcomes business-oriented. In particular, the application does not manage an unresolved external-effect `UNKNOWN` state.
- Support short synchronous work, independently retryable jobs, durable batches, and long-running workflows without blending their lifecycle contracts.
- Give operators enough visibility and safe intervention tools without exposing runtime internals to business handlers.

### 1.2 Non-goals

The application API is not:

- An AI-agent framework.
- A worker, scheduler, lease, queue, workflow-journal, or cursor-management API.
- A database-pool or connection-configuration API.
- A generic arbitrary-callback effect runner.
- A guarantee that arbitrary Go code is sandboxed.
- A new Kernel or T1 implementation.

The API is a facade over the existing Kernel K1–K8 and T1 contracts, River where appropriate, and the existing PostgreSQL-native Class D path. It must not introduce competing authorities for idempotency, leases, retries, effects, workflow state, or receipts.

## 2. Four execution classes, five registration forms

There are four execution classes. Class A has two registration forms because reads and writes need different capabilities.

| Class | Registration | Purpose | Lifetime and recovery | Permitted contexts |
|---|---|---|---|---|
| A | `Query` | Synchronous read | Bounded request; no durable continuation | `Reader` |
| A | `Command` | Synchronous business write | Bounded transaction; may atomically hand off work | `Writer` |
| B | `Job` | One independently retryable task | Bounded execution and retry policy; re-entry is step-safe | `Task` |
| C | `Batch` | Durable processing of a source's records | Per-record progress and recovery; re-entry is step-safe | `Item` |
| D | `Flow` | Long-running business process | Durable steps, waits, signals, timers, cancellation, versioned recovery | `Run` |

### A — Synchronous

A `Query` or `Command` executes through a bounded PostgreSQL transaction. Class A has no external effects. A `Command` can atomically start a `Job`, `Batch`, or `Flow` using `Start`.

### B — Background Job

A `Job` is one independently retryable unit of work. River handles delivery; the engine owns execution identity, step journaling, effects, recovery, and retry policy. A Job cannot wait or sleep durably.

### C — Batch

A `Batch` enumerates a source and processes records independently. The engine owns cursor persistence, record progress, and re-entry. Each record has a stable source identity. The initial implementation remains sequential (concurrency one); concurrency is engine/deployment policy, not an operation-level API knob.

### D — Durable Workflow

A `Flow` is a long-running state machine expressed as business logic around durable boundaries. The engine owns replay, durable reads and transactions, external effects, signals, waiting, timers, cancellation, and version compatibility.

Class D continues through the existing PostgreSQL-native durable execution path. The API does not introduce a second workflow journal or runtime.

## 3. Public registration model

The application declares operations using five registration forms and one shared specification type.

Illustrative Go API:

```go
app := miniapp.New("mom-n-pop", miniapp.Schema(migrations))

// A — synchronous read
lead := miniapp.Query(app, "lead.get",
    miniapp.Spec[LeadQuery]{
        Permission: "lead.read",
    },
    miniapp.Unkeyed(), // explicit: read-only operation has no logical key
    func(ctx miniapp.Reader, q LeadQuery) (Lead, error) {
        return leads.Find(ctx.DB(), q.ID)
    },
)

// A — synchronous write
estimate := miniapp.Command(app, "estimate.create",
    miniapp.Spec[CreateEstimate]{
        Permission: "estimate.create",
        LogicalKey: func(in CreateEstimate) string {
            return "estimate:" + in.EstimateID
        },
    },
    func(ctx miniapp.Writer, in CreateEstimate) (Estimate, error) {
        return estimates.Create(ctx.DB(), in)
    },
)

// B — independently retryable Job
followup := miniapp.Job(app, "followup.send",
    miniapp.Spec[Followup]{
        Permission: "followup.execute",
        LogicalKey: func(in Followup) string { return in.FollowupID },
        Uses:       []miniapp.CapabilityRef{mailer},
        Version:    1,
    },
    func(ctx miniapp.Task, in Followup) error {
        _, err := miniapp.Effect(ctx, "send", mailer, in)
        return err
    },
)

// C — durable Batch
imports := miniapp.Batch(app, "contacts.import",
    miniapp.Spec[ImportRequest]{
        Permission: "contacts.import",
        LogicalKey: func(in ImportRequest) string { return in.ImportID },
        Version:    1,
    },
    contactSource{},
    func(ctx miniapp.Item, item miniapp.Record[Contact]) error {
        return miniapp.Tx(ctx, "upsert", func(w miniapp.Writer) error {
            return contacts.Upsert(w.DB(), item.Value)
        })
    },
)

// D — long-running Flow
approval := miniapp.Flow(app, "estimate.approve",
    miniapp.Spec[ApproveRequest]{
        Permission: "estimate.approve",
        LogicalKey: func(in ApproveRequest) string {
            return "estimate:" + in.EstimateID
        },
        KeyedBy: func(in ApproveRequest) miniapp.Aggregate {
            return miniapp.Aggregate{Type: "estimate", ID: in.EstimateID}
        },
        Uses:    []miniapp.CapabilityRef{billing},
        Version: 1,
    },
    func(ctx miniapp.Run, in ApproveRequest) (Issued, error) {
        return approveEstimate(ctx, in)
    },
)

miniapp.Run(app)
```

The snippets are contract illustrations. Exact generic constraints and function signatures must be reconciled with the real T1 and Kernel interfaces before implementation.

### 3.1 The shared `Spec`

```go
type Spec[I any] struct {
    Permission string
    LogicalKey func(I) string
    KeyedBy    func(I) Aggregate
    Uses       []CapabilityRef
    Version    int
}
```

Each field represents a business fact the engine cannot safely infer:

| Field | Meaning | Required use |
|---|---|---|
| `Permission` | Required authorization for invoking the operation | All registrations |
| `LogicalKey` | Business sameness across duplicate ingress, retries, and redrives | Required for `Command`, `Job`, `Batch` invocation, and `Flow` |
| `KeyedBy` | Aggregate on which executions must serialize | Optional; any returned aggregate is tenant-scoped by the engine |
| `Uses` | External capabilities this operation is permitted to invoke | Required when the operation performs external effects; otherwise empty |
| `Version` | Async input/behavior contract version | Required for `Job`, `Batch`, and `Flow`; not used by Class A |

`Version` is no longer Class-D-only. In-flight `Job` and `Batch` work is durable work too and must not be silently reinterpreted under incompatible input or cursor contracts.

### 3.2 Explicit unkeyed read-only operations

The only allowed absence of `LogicalKey` is a read-only operation.

A `Query` without a logical key must be explicitly declared `Unkeyed()` at registration:

```go
miniapp.Query(app, "lead.search", spec, miniapp.Unkeyed(), handler)
```

Admission rejects:

- A `Query` with neither a `LogicalKey` nor `Unkeyed()`.
- Any `Command`, `Job`, `Batch`, or `Flow` declared `Unkeyed()`.
- Any mutating or asynchronous operation missing its required logical identity.

`Unkeyed()` is a Query registration marker, not another field in `Spec`.

### 3.3 Validation at registration and admission

The engine validates the declaration before accepting traffic:

- Permission is present and registered.
- Logical identity is present where required and returns a non-empty canonical value.
- `Unkeyed()` is used only for read-only Query.
- Every effect site is backed by a capability in `Uses`.
- Async operations declare a valid positive version.
- Batch sources provide stable record identity and a valid cursor contract.
- Aggregate identity is typed and namespaced.
- Signal, trigger, and capability declarations are internally consistent.

Invalid declarations fail closed. They must not be converted into runtime warnings or silent defaults.

## 4. Identity model — the central safety contract

The engine maintains separate identities for business sameness, execution instances, ownership, effects, records, starts, and deliveries. They must not be conflated.

| Identity | Meaning | Stable across redrive? | Used for |
|---|---|---:|---|
| Tenant ID | Trusted tenant scope | Yes | Isolation and namespacing |
| Principal ID | Authenticated actor or trusted system principal | Depends on actor | Authorization and evidence |
| Operation ID | Stable registered operation name | Yes within a contract version | Routing and contract identity |
| `LogicalKey` | Developer-declared business sameness | Yes | Deduplication of logical operations |
| Execution ID | One concrete execution instance | No; a new attempt/instance may be created | Observation and lifecycle |
| Generation / owner | Current execution ownership epoch | No | Fencing and stale-worker rejection |
| Effect ID | One logical external effect site | **Yes** | Provider idempotency and reconciliation |
| Record ID | Stable source identity of one Batch record | Yes | Per-record progress and effect identity |
| Start invocation ID | A caller's request to start a callee at a named site | Stable for that call site | Attribution and audit |
| Signal delivery ID | One authenticated delivery attempt/event | Stable for the event | Signal deduplication and evidence |

### 4.1 Effect identity

The required logical effect identity is:

```text
EffectID = H(tenant_id, operation_id, LogicalKey, [record_id], effect_site)
```

For non-Batch operations, `record_id` is absent. For a Batch item it is mandatory and source-derived.

**Execution ID, generation, worker owner, retry count, and delivery attempt are never inputs to EffectID.** They belong to execution ownership, fencing, and telemetry only.

Consequences:

- Redriving the same logical operation reuses the same effect identity.
- Adopting work after a fencing change does not invent a new provider idempotency key.
- A retry after an ambiguous outcome reconciles the original effect rather than searching for a different attempt's effect.
- A genuinely new business operation must have a genuinely new `LogicalKey`.

The hash must use a canonical, domain-separated encoding of each identity component. String concatenation without unambiguous boundaries is not an acceptable implementation.

### 4.2 Required logical identity

`LogicalKey` is mandatory for every `Command`, `Job`, `Batch` invocation, and `Flow`. Its function must be deterministic and return a non-empty canonical value. The key is scoped by tenant and operation; reusing it means “this is the same business operation,” not “this is another attempt.”

For `Command`, a duplicate key with the same canonical input returns/attaches to the recorded logical result; the same key with conflicting input is rejected. For `Job` and `Flow`, duplicate starts converge on the existing logical execution under the same compatibility rule.

For Batch, the invocation key identifies the batch run and each record must additionally carry a stable `Record.ID`. The engine forms per-record identity from the batch logical key and the source record ID. A Batch source without stable record IDs is inadmissible.

A duplicate logical operation with the same key and semantically different input is not silently attached to or overwritten. The engine rejects it as an identity/input conflict. The developer is responsible for choosing a different key when the intended business operation is genuinely new (for example, a new campaign for the same lead in a later quarter).

### 4.3 `Start` identity and convergence across ingress paths

`Start` is idempotent on the **callee operation and callee `LogicalKey`**, within the tenant scope. The same logical callee started concurrently through different ingress paths resolves to one logical execution and one effect identity per effect site.

The calling operation and named start site are retained as a separate start-invocation identity for attribution, authorization context, and audit. They do not create a second callee execution when the callee operation and key are already present. Conceptually:

```text
LogicalExecutionID = H(tenant_id, callee_operation_id, callee_LogicalKey)
StartInvocationID  = H(tenant_id, caller_operation_id, caller_LogicalKey,
                       start_site, callee_operation_id, callee_LogicalKey)
```

Different ingress paths may therefore have different invocation evidence while converging on the same `LogicalExecutionID`.

A repeated `Start` for a live or completed logical key returns/attaches to the existing execution handle when its input is compatible. Compatibility is checked against the canonical persisted input identity/fingerprint, not inferred from the key alone. If the same logical key is presented with conflicting input, the engine rejects the conflict rather than silently substituting the input.

### 4.4 Aggregate serialization

`KeyedBy` returns a typed aggregate:

```go
type Aggregate struct {
    Type string
    ID   string
}
```

The engine scopes the aggregate identity by tenant. Two aggregate types may use the same raw ID without colliding. Aggregate serialization is distinct from logical idempotency and does not change the `EffectID` formula.

## 5. Typed execution contexts

The handler receives a context appropriate to its class. The context type is the capability boundary.

| Context | `DB()` | `Load` | `Tx` | `Effect` | `Wait` | `Sleep` |
|---|---:|---:|---:|---:|---:|---:|
| `Reader` | Read-only | No | No | No | No | No |
| `Writer` | Transactional write | No | No | No | No | No |
| `Task` (B) | Only inside engine `Load`/`Tx` callback | Yes | Yes | Yes | No | No |
| `Item` (C) | Only inside engine `Load`/`Tx` callback | Yes | Yes | Yes | No | No |
| `Run` (D) | Only inside engine `Load`/`Tx` callback | Yes | Yes | Yes | Yes | Yes |

The contexts are sealed by the package so application code cannot manufacture a privileged context or implement a fake one to gain capabilities.

### 5.1 Class A database access

- `Reader.DB()` exposes a read-only transaction/query surface.
- `Writer.DB()` exposes the currently open write transaction.
- The engine establishes tenant context and authorization before invoking the handler.
- There is no tenant setter, principal setter, or request-supplied tenant override.
- Database isolation still depends on restricted roles, RLS, and transaction-local tenant context. Go types alone do not sandbox arbitrary SQL.

### 5.2 Step context

`Task`, `Item`, and `Run` implement a sealed step context. Only package-level verbs can execute durable steps. `Run` additionally permits durable waiting and timers.

Business code between durable steps must be pure or safely repeatable. A handler must not perform direct external mutations, unmanaged goroutines, or untracked writes outside the declared boundaries.

## 6. The five execution verbs

The application has five verbs. Their availability is fixed by context type.

```go
Load(ctx, "site", readFn)                 // recorded read
Tx(ctx, "site", transactionFn)           // atomic business DB transaction
Effect(ctx, "site", capability, request) // external effect with engine-owned lifecycle
Wait(ctx, "site", signal)                // durable suspension; Run only
Sleep(ctx, "site", duration)             // durable timer; Run only
```

### 6.1 `Load`

`Load` executes a read through an engine-controlled read boundary and records the result needed for safe re-entry/replay.

- The site name is stable within the operation contract. If a code location executes more than once for distinct logical sub-items, the site includes a deterministic business occurrence key; repeating the same site/key means the same logical step.
- The result must be serializable and within the engine's result-size limit.
- Re-entry at a completed site returns the recorded result rather than repeating the read.
- A changed meaning or result schema at an existing site is a contract change and must be checked against the async operation version.

Class A handlers do not use `Load`; their `Reader`/`Writer` transaction is already explicit.

### 6.2 `Tx`

`Tx` runs application database changes inside an engine-controlled transaction.

```go
result, err := miniapp.Tx(ctx, "reserve-inventory", func(w miniapp.Writer) (Reservation, error) {
    return inventory.Reserve(w.DB(), in.SKU, in.Quantity)
})
```

The transaction is the boundary for application writes. The engine coordinates the business write with the completion record for the step.

A transaction callback must not perform a remote API call or other non-transactional side effect. Those use `Effect`. The transaction site follows the same stable-site rule as `Load`.

### 6.3 `Effect`

`Effect` invokes a declared provider capability. The `site` is a stable logical effect site. If one source-code location performs distinct effects for multiple business sub-items, the site includes a deterministic occurrence key derived from those sub-items. Reusing the same site/key means the same logical effect; presenting different request content at that identity is an input conflict, not a new effect. The engine persists and manages the effect lifecycle, stable identity, idempotency, reconciliation, retry safety, and evidence.

The business handler receives a confirmed response or a definite failure. It does not receive an unresolved `UNKNOWN` as an ordinary business result.

### 6.4 `Wait`

`Wait` is available only to Class D `Run`. It suspends the Flow until a declared signal is accepted, expires, or the Flow is otherwise terminated according to the contract.

```go
decision, err := miniapp.Wait(ctx, "manager-approval", approvalSignal)
if errors.Is(err, miniapp.ErrExpired) {
    return expireEstimate(ctx, in)
}
if err != nil {
    return Issued{}, err
}
return issueEstimate(ctx, in, decision)
```

Business expiration is a business-visible result, not merely an infrastructure timeout.

### 6.5 `Sleep`

`Sleep` is a durable timer for Class D business processes. It survives process restart and is associated with a stable site in the Flow version. If one code location may sleep for distinct business occurrences, its site includes a deterministic occurrence key.

`Sleep` is not a substitute for retry/backoff configuration. Retry and worker scheduling remain engine policy. Business delays such as “wait until the review period ends” belong in Flow logic.

## 7. Re-entry semantics for Job and Batch — structural safety rule

River delivery is at-least-once. A `Task` or `Item` handler can therefore re-enter after a process crash or lost acknowledgement. The engine must make this safe at the step boundary rather than requiring every developer write to invent its own idempotency mechanism.

### 7.1 Step journal

`Task` and `Item` steps are engine-journaled at step granularity.

For each named step site:

- A completed `Load` stores its result and returns that result on re-entry.
- A `Tx` commits its business write and its step-completion marker atomically in the same PostgreSQL transaction.
- A completed `Tx` site is skipped on re-entry and its recorded result is returned.
- An `Effect` uses the stable B-1 `EffectID` and the engine-owned effect ledger; re-entry returns the confirmed result or continues reconciliation without creating a new logical effect.
- A failed/uncommitted `Tx` has no completion marker and may be re-executed.

The step journal is scoped to the **logical execution** and, for Batch, the source record—not to a transient worker attempt or fencing generation. Conceptually:

```text
StepID = H(tenant_id, operation_id, LogicalKey, [record_id], step_site)
```

The external effect identity remains separately namespaced and uses `effect_site` rather than `step_site`. Both identities survive redrive; neither includes a transient execution ID, attempt ID, or owner generation.

Step results must be serializable, deterministic enough to replay, and bounded in size. The engine rejects unsupported or oversized results with an actionable admission/runtime error. Large business objects should be reloaded by key rather than persisted as step results.

### 7.2 What may run between steps

Pure computation may run between durable steps and may run again after a crash. Direct business database writes, remote mutations, filesystem side effects, and unmanaged background work between steps are outside the contract and must be rejected by static admission where detectable and prohibited by the programming model.

### 7.3 Class B/C versus Class D

Class B and C share step-level re-entry safety with D, but they remain bounded classes:

| Property | Job (B) | Batch (C) | Flow (D) |
|---|---|---|---|
| Step journal | Yes | Yes, per item | Yes, per flow |
| `Wait` | No | No | Yes |
| `Sleep` | No | No | Yes |
| Long-lived suspension | No | No | Yes |
| In-flight version behavior | Compatibility-checked; no immutable handler pin | Compatibility-checked; no immutable handler pin; cursor format checked | Immutable Flow version/replay contract |
| Work unit | One job | One source record at a time | Long-running process |
| Recovery | Bounded re-entry/retry policy | Per-record progress and re-entry | Durable replay/resume |

The step journal does not turn Job/Batch into Class D. Their lifetime, allowed verbs, retry budgets, and concurrency policy remain bounded by their class.

## 8. Atomic continuation: `Start` and `Deliver`

The two continuation verbs are deliberately small and require the currently open `Writer`.

```go
handle, err := miniapp.Start(writer, "start-followup", followup, followupInput)
err := miniapp.Deliver(writer, flowHandle, approvalSignal, decision)
```

Both operations are transaction-bound:

- The business decision and the continuation are committed together.
- If the transaction rolls back, neither the business change nor continuation is visible.
- If it commits, the continuation is durably available for engine delivery.
- Delivery can be delayed by relay/worker availability, but the committed continuation cannot be lost.

### 8.1 `Start`

`Start` may start a Job, Batch, or Flow. It is idempotent on `(tenant, callee operation, callee LogicalKey)`.

- Calling operation and start site are preserved for attribution.
- Duplicate ingress paths converge on the same callee logical execution.
- A repeated start returns the existing execution handle if input is compatible.
- Same key with different input is a conflict.
- The returned handle identifies the logical execution, not a promise that the worker has already begun.
- A Job's `LogicalKey` is mandatory. A Batch also requires a batch-run logical key and stable record IDs. A Flow's `LogicalKey` is mandatory.

`Start` does not grant permission beyond the callee's declaration. The engine verifies the caller's authority to initiate that operation.

### 8.2 `Deliver`

`Deliver` records a signal delivery in the same transaction as the caller's business decision. The signal's authentication, authorization, duplicate, expiry, and consumption rules are evaluated by the engine.

A delivery that fails authentication or authorization does not consume a one-shot signal. The exact accepted/rejected outcome is recorded for evidence.

### 8.3 External delivery

External callbacks do not forge a user `Writer` or principal. The engine exposes a dedicated verified ingress path, authenticates the callback using the configured delivery token or provider signature, establishes a non-user system principal, and invokes the same durable signal-delivery mechanism.

Where an application must make an external event and its local business write atomic, the event is first authenticated and durably accepted by the engine; any subsequent business write and continuation are handled through the transaction model. The API must not claim atomicity across an external provider and PostgreSQL where no such distributed transaction exists.

## 9. Signal contract

A signal is a declared contract, not an untyped value passed to `Wait` or `Deliver`.

Illustrative declarations:

```go
// A general one-shot signal.
shipmentArrived := miniapp.NewSignal[ShipmentEvent](
    "shipment-arrived",
    miniapp.Once(),
    miniapp.RequirePermission("shipment.confirm"),
    miniapp.Authorize(func(p miniapp.Principal, in ShipmentEvent) error {
        return shipmentPolicy.MayConfirm(p, in)
    }),
    miniapp.Expires(24*time.Hour),
)

// A repeatable signal; each event has its own stable delivery identity.
statusChanged := miniapp.NewSignal[StatusChange](
    "status-changed",
    miniapp.Repeat(),
    miniapp.Authorize(statusPolicy),
    miniapp.NoExpiry(),
)

// An approval is intrinsically one-shot, excludes the requester,
// and is bound to the exact subject/content presented for approval.
managerApproval := miniapp.Approval[ApprovalDecision](
    "manager-approval",
    "estimate.approve",
    miniapp.BindTo(func(ctx miniapp.Run) miniapp.ApprovalSubject {
        return currentEstimateApprovalSubject(ctx)
    }),
    miniapp.Authorize(approvalPolicy),
    miniapp.Expires(72*time.Hour),
)
```

These builder names are illustrative; the normative behavior below is binding.

### 9.1 Signal declaration fields/semantics

A signal declaration defines:

- A stable signal name/site.
- Payload type/schema.
- Delivery mode: `Once()` or `Repeat()`.
- Required permission for authenticated user delivery, where applicable.
- A pure authorization hook `Authorize(func(Principal, T) error)`.
- Business expiry relative to the time the Flow enters the wait, or an explicit `NoExpiry()` declaration. There is no implicit deployment-policy timeout silently substituted for business expiry.
- For Approval: requester exclusion, content binding, one-shot semantics, and required approval permission.
- For external callbacks: an engine-managed delivery-token or provider-signature verification binding.

The engine persists the declaration identity and evaluates authorization/consumption under the delivery transaction.

### 9.2 Authorization and consumption rules

1. A delivery is accepted only after authentication, required `Permission`, and `Authorize` succeed.
2. `Authorize` is a deterministic, side-effect-free policy function. It may inspect the trusted principal and typed delivery payload; it must not perform external calls or mutate state.
3. A rejected delivery never consumes a one-shot signal.
4. A duplicate delivery of a one-shot signal is rejected and never applied twice.
5. A repeatable signal accepts distinct authenticated deliveries; each delivery has a stable event/delivery identity and is deduplicated on that identity. Each `Wait` consumes one pending delivery. If several are pending, the engine returns them in the declared deterministic order (provider sequence when available, otherwise accepted-commit order); further `Wait` calls consume subsequent deliveries. A repeated delivery with the same event identity is not enqueued twice.
6. A requester cannot approve their own request through an `Approval` signal.
7. A principal with the right broad permission but outside the declared approval limit is rejected by `Authorize`.
8. Approval is bound to the exact approval subject/content shown to the approver. The binding includes a stable subject identity/revision and canonical content digest. If the subject changes, the old approval cannot authorize the changed content; a new approval is required.
9. Signal delivery and Flow continuation are atomic in the engine's durable transaction.
10. The engine records the authenticated actor/system identity and accepted/rejected decision for evidence.

### 9.3 Expiry

`Expires(d)` is a business rule measured from the committed transition into the wait state. The engine persists the expiry deadline using the authoritative database time.

- `Wait` returns `ErrExpired` to business code when the signal expires.
- Expiry does not silently become a generic infrastructure timeout.
- A late delivery is rejected and does not consume the expired signal.
- The Flow must explicitly handle `ErrExpired` as a business outcome.
- Deployment policy may impose a maximum allowed wait duration, but it cannot silently replace or extend the declared business expiry.

### 9.4 External callbacks

An external callback signal is authenticated by an engine-managed delivery token or provider signature, not by a fabricated user principal.

- Secret material is held outside application payloads and resolved by the engine.
- The token/signature is bound to the registered tenant, operation, signal, and expected event identity.
- Replay protection and event identity map to the stable delivery identity and, where applicable, the operation `LogicalKey`.
- The callback does not receive unrestricted permission to deliver arbitrary signals.

### 9.5 Required signal conformance matrix

Every declared signal type must be exercised against the applicable matrix:

- Authorized delivery.
- Wrong principal/permission.
- Self-approval.
- Duplicate one-shot delivery.
- Repeat delivery with distinct and duplicate event IDs.
- Approval over-limit rejection.
- Rejected delivery does not consume one-shot signal.
- Late delivery after expiry.
- Expiry returns `ErrExpired` to the Flow.
- Content/subject changes after the approval was shown.
- Forged or invalid external callback.
- Duplicate external callback.
- Crash between the business decision and delivery; verify atomicity and recovery.

## 10. External capabilities and provider credentials

The application declares typed capabilities. The engine owns invocation lifecycle and credentials.

Illustrative contract:

```go
type CapabilityRef interface {
    Declaration() CapabilityDeclaration
}

type Capability[Request, Response any] interface {
    CapabilityRef

    Call(
        context.Context,
        Connection, // opaque tenant-bound connection supplied by engine
        Request,
        EffectID,
    ) (Response, error)

    Reconcile(
        context.Context,
        Connection,
        Request,
        EffectID,
    ) (Response, Outcome, error)

    Classify(error) Outcome
}

type CapabilityDeclaration struct {
    Name        string
    Limits      Limits
    Idempotency ProviderIdempotency
}

type IdempotencyMode uint8

const (
    IdempotencyUnspecified IdempotencyMode = iota // admission rejects this value
    NoProviderIdempotency
    ProviderHonorsEffectID
)

type ProviderIdempotency struct {
    Mode      IdempotencyMode
    Scope     string        // e.g. account, tenant, endpoint; documented by adapter
    Retention time.Duration // provider's actual dedupe retention, if bounded
}

type Outcome uint8 // Applied, NotApplied, or Unknown; engine/adapter protocol only

type Limits struct {
    MaxConcurrency int
    Requests       int
    Per            time.Duration
}
```

The concrete types are illustrative. The required behavior is normative.

Admission rejects an unspecified provider-idempotency declaration. If `Mode` is `ProviderHonorsEffectID`, the adapter must specify the actual idempotency scope and retention semantics; if `Mode` is `NoProviderIdempotency`, the engine must not assume a repeated call is safe. Once a provider's finite idempotency-retention window may have elapsed, the engine must reconcile through independent evidence or hold the outcome; it must not assume the provider still remembers the key. For `Limits`, a zero value means the adapter has not declared that particular static bound; deployment policy may still impose one. A rate limit must specify both a positive request count and period.

### 10.1 Capability declaration

The adapter author declares:

- A stable capability name.
- Optional static provider limits: concurrency and request rate.
- Whether the provider honors the supplied `EffectID` as an idempotency key, and the scope/retention semantics of that guarantee.
- The adapter's call, reconciliation, and error-classification behavior.

Tenant-specific deployment policy may impose stricter limits. The effective limit is the most restrictive applicable provider, tenant, and environment policy. Business handlers do not set rate or concurrency knobs per operation.

### 10.2 Credential custody

Provider credentials are resolved by the engine from the trusted tenant's configured connection binding. The engine passes the adapter an opaque tenant-bound `Connection`.

- Credentials are never read from application process configuration by business handlers.
- Credentials are not included in request payloads, execution results, step results, logs, evidence, or checkpoints.
- A capability cannot select another tenant's connection.
- Environment separation uses separate connector bindings and identities.
- The opaque connection must not expose raw secret material to business code.

### 10.3 Idempotency and ambiguous outcomes

The engine supplies the stable `EffectID` on every call and reconciliation attempt.

The capability declaration states whether the provider enforces that identifier as an idempotency key. The adapter must accurately describe the provider's scope and retention window; a marketing claim or local cache is insufficient.

- If the provider enforces the key, repeated calls use the same key.
- If provider idempotency is unavailable but authoritative reconciliation exists, the engine reconciles before considering another call.
- If neither idempotency nor reliable reconciliation can establish safety after an ambiguous outcome, the engine parks the effect. It does not blindly resend.
- An unresolved effect is held for authorized operator intervention with evidence. Business code never converts it to a definite failure.

`Outcome` is an engine/adapter protocol, not a business-handler result. It distinguishes at least confirmed-applied, definitely-not-applied, and unresolved/ambiguous states.

### 10.4 Limits

Static limits are safety declarations, not a public tuning surface. The engine enforces them across workers and retries. It applies stricter tenant/environment policies where present and exposes limit contention through operational evidence, not through extra handler parameters.

## 11. Batch `Source`, `Record`, and cursor contract

Batch requires a concrete source contract. Cursor persistence remains engine-owned.

Illustrative types:

```go
type Record[T any] struct {
    ID    string // stable source-derived identity
    Value T
}

type Cursor []byte // opaque, bounded, versioned source cursor

type Page[T any] struct {
    Records []Record[T]
    Next    Cursor
    Done    bool
}

type SourceContext interface {
    Connection() Connection // bound to this source and trusted tenant
}

type Source[Q, T any] interface {
    Name() string
    Read(context.Context, SourceContext, Q, Cursor) (Page[T], error)
}
```

The exact source adapter interface must align with the existing `minirun.RunBatch`/`CursorStore` path; this document does not authorize a new cursor engine. `SourceContext` is opaque, tenant-bound, and source-bound; it cannot choose an arbitrary tenant connection. If a source reads from an external provider, its connection is resolved by the engine for the trusted tenant; source code never reads provider credentials from process configuration.

### 11.1 Source contract

A source must declare/guarantee:

- Stable source identity.
- Stable, non-empty, unique `Record.ID` values within the source's identity scope.
- A deterministic cursor encoding with an explicit format version.
- Bounded, serializable cursor values.
- Defined page semantics across re-reads and retries.

A source may return a page again after a crash. That is safe because the engine deduplicates progress by stable record identity. It must not advance the committed cursor past records whose terminal item outcomes have not been durably recorded.

### 11.2 Record identity and per-record effects

The Batch invocation `LogicalKey` identifies the logical import/run. The source-derived `Record.ID` identifies each item within that run.

Per-record step/effect identity includes both the batch logical identity and `Record.ID`. This prevents two records from sharing an effect identity and makes a replay of the same record safe.

### 11.3 Cursor ownership

- The engine persists cursor state and item progress.
- The application does not implement a cursor store or checkpoint journal.
- The engine commits cursor advancement only when all records covered by that advancement have durable terminal outcomes.
- Cursor format changes are part of the async compatibility contract.
- Initial Batch execution is sequential; concurrency remains engine policy and is not exposed as a per-Batch setting.

## 12. Triggers and inbound verification

Jobs, Batches, and Flows may be started manually through an authorized `Start`, by a schedule, or by a verified webhook/event ingress.

The operation declaration may include typed trigger registrations, conceptually:

```go
miniapp.Triggers(
    miniapp.OnSchedule("nightly", scheduleSpec),
    miniapp.OnWebhook("provider-event", providerVerifier, decodeEvent),
)
```

### 12.1 Schedule triggers

- The engine owns timer persistence, schedule delivery, missed-run handling, and execution recovery.
- Each scheduled occurrence maps to a stable logical key derived from schedule identity and scheduled occurrence, or from an explicit business key function.
- Repeated scheduler delivery converges on the same logical operation.
- Schedule timezone, daylight-saving, and catch-up behavior are declared and validated as business scheduling semantics; worker polling/queue timing remains engine policy.

### 12.2 Webhook triggers

- Signature verification is mandatory for providers that support signed delivery; otherwise a scoped delivery token or equivalent authenticated mechanism is required.
- Verification secrets are engine-managed and tenant-bound.
- Event identity maps to the operation `LogicalKey`; duplicate provider deliveries converge on the same logical operation.
- Tenant identity is resolved from the trusted webhook binding, never trusted from an arbitrary payload tenant field.
- The authenticated actor is a non-user webhook/system principal with only the operation's declared authority.
- Replays, invalid signatures, expired timestamps, and unknown tenant bindings are rejected before business handler execution.

The same identity model applies regardless of whether work begins from an HTTP command, a schedule, a webhook, or another operation's `Start`.

## 13. Async contract compatibility and versioning

In-flight Jobs, Batches, and Flows are durable work. Their input and replay formats cannot be silently changed by deploying new code. The compatibility mechanism is deliberately different for bounded B/C work and long-lived D work: B/C do **not** receive immutable per-execution handler-version pinning; D retains its explicit Flow-version pin/replay contract.

### 13.1 Version requirement

`Job`, `Batch`, and `Flow` must declare a positive `Spec.Version`. Class A operations do not require an async version.

For Job and Batch, `Version` is a compatibility-contract revision used by `miniapp contract --check`; it is not an immutable handler-version pin for each in-flight execution. The engine records the accepted input-schema and, for Batch, source/cursor-format identity so compatibility can be evaluated. If the derived contract remains compatible, in-flight work may be processed by the current handler. For Flow, `Version` remains the immutable semantic/replay version associated with the durable execution.

### 13.2 Derived contract checks

`miniapp contract --check` (or its equivalent) derives and compares:

- Operation names and class.
- Input schema and serialization identity.
- Required/optional fields and defaults.
- Step-site names and recorded result shapes where applicable.
- Capability references and signal declarations.
- Batch source identity and cursor format.
- In-flight Job/Batch payload compatibility (without per-execution handler pinning) and Flow version pin compatibility.
- Flow signal/timer sites and versioned durable behavior.

The contract checker is authoritative for compatibility admission; developers do not hand-maintain a second schema list.

### 13.3 Additive versus breaking changes

An additive change may pass without a version bump only when old persisted inputs/cursors remain decodable and preserve their existing meaning under deterministic defaults.

A breaking change requires a version bump on the async operation. Examples include:

- Removing or renaming a stored input field.
- Changing a field type or semantic meaning.
- Making an optional field required without a safe default.
- Changing Batch source record identity or cursor interpretation.
- Changing the meaning/result schema of a durable step site.
- Changing signal payload or authorization/content-binding semantics incompatibly.

For Job and Batch, a version bump does not itself make a breaking change safe. Before deploying a breaking change, the operator must drain affected work, explicitly migrate its stored input/cursor into the new contract, or otherwise disposition it under an authorized release plan. Do not silently execute incompatible payloads with the new handler. This is a bounded-work compatibility gate, not immutable old-handler pinning.

Class D retains its established Flow version/replay rules and immutable version pin. No deployment may silently reinterpret a Flow already waiting at a durable site.

## 14. Operator surface — outside business code

A minimal application API must still be operable. The operator surface is engine-owned and not exposed as additional business-handler verbs.

Required operator actions:

| Verb | Purpose | Safety rule |
|---|---|---|
| `Explain` | Read-only execution/effect/step/signal explanation | No mutation; show provenance and current authority |
| `ListHeld` | Find unresolved/held work | Tenant- and role-scoped |
| `Resolve` | Resolve an ambiguous effect with evidence | Requires explicit authority, outcome evidence, actor attribution, and immutable audit record |
| `Redrive` | Re-enter eligible work | Reuses logical/effect identities; refuses unsafe unknown-effect resend |
| `Cancel` | Cancel eligible execution | Uses engine lifecycle semantics; cannot erase committed external effects |
| `ContractCheck` | Validate current declarations against in-flight work | Read-only validation |
| `ContractDiff` | Explain derived contract changes | Shows breaking/additive changes and affected executions |

An operator must not mark an effect confirmed or not-applied without the evidence required by the adapter/engine protocol. If evidence is insufficient, the effect remains held. Redrive never manufactures a new `EffectID` to evade an unknown result.

## 15. Error and outcome model

The application should see a small, business-meaningful error model:

- Normal success with the declared result.
- Definite business/validation/authorization failure.
- Explicit business outcomes such as `ErrExpired` from a declared signal wait.
- Cancellation or terminal execution errors where the operation contract exposes them.

The application must not receive or manage internal states for:

- Effect claim and lease ownership.
- Fencing generations.
- Provider call attempt state.
- Reconciliation polling.
- Ambiguous `UNKNOWN` effect outcomes.
- Queue delivery attempts or retry scheduling.
- Durable cursor and journal persistence.

Those belong to the engine and operator evidence surface.

## 16. Security model and limits

### 16.1 Enforced by the interface/engine

- Trusted tenant and principal context; no application setter.
- Permission enforcement at operation ingress.
- Typed read/write/step capabilities.
- No external effect in Class A.
- Capability allowlisting through `Uses`.
- Stable logical/effect identity.
- Atomic `Start` and `Deliver` with business writes.
- Signal authentication, authorization, expiry and consumption policy.
- Tenant-bound provider connection resolution.
- Execution ownership and fencing through existing authorities.
- Engine-owned effect reconciliation and held-work handling.
- Async contract compatibility checks.

### 16.2 Not guaranteed by Go types alone

Go cannot sandbox arbitrary application code. An application can attempt to bypass the facade with raw HTTP clients, direct database drivers, unbounded goroutines, filesystem access, or process-level configuration.

Therefore the framework must combine:

- Static admission checks and policy checks.
- Restricted database roles and RLS.
- Trusted runtime construction and controlled dependency injection.
- Environment-specific credentials and network policy.
- Build/deployment controls and artifact provenance.
- Review and conformance tests.

`ctx.DB()` remains a deliberate escape hatch for business SQL inside the permitted transaction. Its authority is constrained by the database role and transaction context, not by pretending arbitrary SQL is statically safe.

## 17. Conformance requirements

The interface is not accepted merely because the examples compile. The engine must prove the following invariants against the real PostgreSQL/T1/Kernel implementation.

### 17.1 Identity and ingress convergence

1. Two concurrent starts for the same callee operation and `LogicalKey`, through different ingress paths, produce one logical execution.
2. Each logical effect site produces at most one confirmed effect.
3. Same key with incompatible input is rejected.
4. A new business operation with a new key creates a distinct logical execution.
5. Redrive after an ambiguous provider outcome reuses the original `EffectID` and reconciles rather than issuing a new logical effect.
6. Fencing-generation changes do not change `EffectID`.

### 17.2 Signal matrix

For each declared signal type, test self-approval, duplicate delivery, late delivery, over-limit approval, wrong principal, forged external callback, rejected-delivery non-consumption, repeat-event deduplication, content changes, requester exclusion, and crash between decision and delivery.

### 17.3 Task/Item re-entry

1. Kill a Job process between each pair of step sites and restart an independent runtime.
2. Kill a Batch item process between each pair of step sites and restart an independent runtime.
3. Verify completed `Tx` writes are not repeated and recorded results are returned.
4. Verify an uncommitted `Tx` has no marker and may safely re-run.
5. Verify effects retain the same `EffectID` and do not duplicate after redrive.
6. Verify oversized/non-serializable step results are rejected.

### 17.4 Batch source and cursor

- Duplicate page delivery does not duplicate record outcomes.
- Source record IDs remain stable through retries.
- Cursor does not advance beyond uncommitted record outcomes.
- Invalid/mutated cursor format is refused by compatibility checking.
- Per-record effect identities are distinct across records and stable for the same record.

### 17.5 Async compatibility

- Additive schema change with safe defaults is accepted.
- Breaking input schema change without version bump is rejected.
- Breaking change with version bump does not silently reinterpret existing work.
- Old-version work remains routable, explicitly migrated, or held.
- Batch cursor/source incompatibility is detected.

### 17.6 Capability and credential custody

- Disallowed capability use is rejected.
- Tenant A cannot use Tenant B's provider connection.
- Credentials do not appear in application input, logs, step records, evidence, or execution inspection.
- Provider limits are enforced across workers.
- Ambiguous outcome with no safe idempotency/reconciliation path is held, never blindly retried.

### 17.7 Class boundaries

- Class A cannot call `Effect`, `Wait`, or `Sleep` through typed contexts.
- Job/Batch cannot wait or sleep.
- Only Flow can declare durable signals and timers.
- Application code cannot manufacture privileged contexts.
- Admission rejects unsupported escape paths where statically detectable.

## 18. Maximal-engine acceptance test

| Concern | Responsible party |
|---|---|
| Authenticate request and external ingress | Engine |
| Establish tenant and principal identity | Engine |
| Authorize operation and signal delivery | Engine, using developer-declared policy |
| Start and commit database transaction | Engine |
| Determine business sameness | Developer supplies `LogicalKey` |
| Persist logical idempotency | Engine |
| Generate and preserve `EffectID` | Engine |
| Serialize a declared aggregate | Engine, using developer-declared `Aggregate` |
| Control execution ownership and fencing | Engine |
| Schedule and deliver Jobs | Engine/runtime |
| Persist Batch cursor and record progress | Engine |
| Make Task/Item re-entry safe | Engine |
| Recover durable Flows | Engine |
| Authenticate/authorize signal delivery | Engine, using signal declaration and pure policy |
| Handle ambiguous provider outcomes | Engine and authorized operator |
| Resolve tenant-specific provider credentials | Engine |
| Enforce provider/tenant limits | Engine, using capability declaration and deployment policy |
| Enforce in-flight async compatibility | Engine/admission tooling |
| Prove conformance | Engine/evalkit and integration suites |
| Define pricing, eligibility, approval limits, and business outcomes | Developer |
| Implement provider-specific request/reconcile behavior | Capability adapter author |
| Define stable business identity | Developer |
| Define source record identity and source semantics | Source adapter author |

## 19. What remains outside the business-facing API

The following stay engine/deployment/operator concerns:

| Not exposed per operation | Engine responsibility |
|---|---|
| Retry count and backoff | Class-specific execution policy |
| Lease duration and renewal | Ownership and fencing |
| Worker and queue configuration | River/runtime |
| Database pools and connection policy | Runtime configuration |
| Workflow journals and checkpoints | Existing durable engine path |
| Effect ledger and reconciliation states | Existing Kernel/T1 authorities |
| Batch cursor persistence | Existing Batch engine path |
| Signal persistence and timers | Class D runtime |
| Tenant/principal setters | Trusted identity layer |
| Provider credentials | Engine-managed tenant connections |
| Provider rate/concurrency tuning per handler | Capability limits + deployment policy |
| Telemetry setup/shutdown | Runtime/observe layer |
| Migration bootstrap | Release/runtime tooling |
| Operator held-work resolution | Separate authorized operator surface |
| Contract derivation and conformance implementation | Admission tooling/evalkit |

## 20. Compatibility and implementation boundaries

This target contract must be reconciled against the actual T1 and Kernel interfaces before implementation.

Hard constraints:

- No new Kernel primitive and no K1–K8 contract changes.
- No T1 catalogue expansion.
- No second journal, scheduler, lease authority, idempotency authority, effect ledger, or cursor store.
- River remains the delivery mechanism for the applicable B/C work; the engine/K5–K8 authorities retain effect safety.
- Class D continues through the existing PostgreSQL-native durable path.
- `Start` and `Deliver` must map to existing transaction/continuation authority rather than creating a second outbox authority.
- Capability reconciliation must map to existing effect lifecycle and evidence contracts.
- Task/Item step journaling must be implemented using existing permitted authorities. If it requires a new Kernel primitive, a new T1 package, or a second journal, stop and seek an explicit architecture decision; do not smuggle the change into the facade.

The previously identified Class D implementation questions remain explicit gates:

- **OD-1:** the chosen Flow function replay model must have a sound, existing way to persist/retrieve verb-site history. A facade must not pretend this exists if the current T1/Kernel path does not support it.
- **OD-2:** durable-store participation in transaction boundaries must have an explicit, sound atomicity contract. Do not claim cross-store atomicity without proof.

These are implementation/architecture gates, not permission to weaken the target API guarantees. The v2 document does not resolve them by assertion.

## 21. Required implementation order

The initial implementation should proceed in increasing complexity:

1. **Class A — Query and Command:** establish typed contexts, admission, trusted identity/authorization integration, `LogicalKey` for Command, explicit Query `Unkeyed`, derived contract checks, and atomic `Start` as supported.
2. **Class B — Job:** require logical identity/version; implement and prove Task step journaling and stable effect identity across redrive.
3. **Class C — Batch:** add the explicit `Source`/`Record`/cursor contract over the existing Batch authority; prove per-record identity and re-entry.
4. **Class D — Flow:** only after OD-1 and OD-2 are decided and the facade is shown to map to the existing PostgreSQL-native path; add declared signals, authorization, expiry, `Wait`, `Sleep`, and versioned recovery.
5. **Operational surface:** expose `Explain`, held-work listing/resolution, safe redrive/cancel, and contract diff/check through authorized operator tooling, not business handlers.

Before first release, N-1 through N-6 are required, not optional polish. Their presence in this v2 makes them explicit acceptance criteria and prevents them from disappearing into a future backlog.

## 22. Final design rules

1. The developer declares business intent; the engine owns mechanics.
2. Every mutating or asynchronous logical operation has a stable business key.
3. Execution identity is never part of logical effect identity.
4. Every effect site is stable and uses the same `EffectID` across retries, redrives, and fencing changes.
5. Every wait is backed by a declared, authorized, expiring-or-explicitly-nonexpiring signal contract.
6. Approval is one-shot, requester-excluding, and bound to the content actually presented.
7. Every Job/Batch step that changes business state has engine-owned, atomic re-entry semantics.
8. Batch record identity comes from a stable source record ID; cursor persistence remains engine-owned.
9. Async input/cursor/replay compatibility is checked before deployment.
10. External credentials are tenant-bound and engine-resolved; application code does not read provider secrets from process configuration.
11. Unknown provider outcomes are reconciled or held; they are never blindly retried or exposed as a routine business result.
12. Class A has no external effects. Class B/C cannot wait or sleep. Only Class D supports long-lived waits and timers.
13. Operator recovery is explicit, authorized, evidence-backed, and separate from business code.
14. Go's type system is one enforcement layer, not a sandbox; database roles, admission checks, runtime policy, and deployment controls remain necessary.
15. No implementation may add a second authority or cross a frozen Kernel/T1 boundary to make the facade convenient.

**The target is a small developer API backed by a strong engine—not a small API that leaves correctness work to the application.**
