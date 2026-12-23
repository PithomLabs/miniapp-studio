# Miniapp Application API — Consolidated Interface v3

**Status:** Target application API contract and design specification  
**Version:** 3.0  
**Supersedes:** `interface_consolidated.md` and `interface_consolidated_v2.md`  
**Design posture:** Maximal engine, minimal application API  
**Scope:** Four execution classes A–D; five registration forms; public handler contract; identity, replay, signal, capability, ingress, compatibility, operator, security, and conformance contracts  
**Document type:** API contract/specification. This is not an implementation plan and does not authorize implementation.

---

## 0. Executive decision

Adopt the v2 architecture, with the valid findings from the consolidated v2 adversarial reviews incorporated as normative contract requirements. The reviews found no reason to redesign the four-class model or the minimal-engine philosophy. They did identify several places where the contract needed more explicit replay, authorization, determinism, and admission semantics. Version 3 resolves those ambiguities.

The design remains:

> **The developer declares business intent and writes business logic. The engine owns execution, persistence, identity, authorization enforcement, scheduling, recovery, reconciliation, and proof.**

The four execution classes and five registration forms remain:

- Class A: `Query` and `Command`.
- Class B: `Job`.
- Class C: `Batch`.
- Class D: `Flow`.

The five handler step verbs remain `Load`, `Tx`, `Effect`, `Wait`, and `Sleep`. `Start` and `Deliver` remain transaction-scoped continuation operations, not additional handler step verbs. Operator operations remain a separate control surface.

### 0.1 Contract decisions fixed in v3

1. **Stable logical identity:** `EffectID` is derived from tenant, operation, business `LogicalKey`, optional Batch record identity, and stable effect site. It never includes execution ID, owner, generation, retry count, or delivery attempt.
2. **Canonical identity encoding:** every hashed identity and input fingerprint uses a versioned, canonical, domain-separated encoding. Raw concatenation, unstable map iteration, and ad hoc JSON encoding are not valid identity algorithms.
3. **Declared signals:** every `Wait` uses a declared signal contract with delivery mode, authentication, permission, policy authorization, event identity, expiry semantics, duplicate behavior, and—where applicable—approval subject binding.
4. **Approval subject revalidation:** approval content is captured when the Flow enters the wait and re-evaluated at delivery time inside the authoritative delivery transaction. The delivery must serialize against concurrent changes to the approved subject.
5. **Safe B/C re-entry:** `Task` and `Item` steps have stable step identities. A completed `Tx` business write and its completion marker commit atomically. Re-entry returns recorded results for completed sites and executes only incomplete sites.
6. **Explicit D replay semantics:** `Load`, `Tx`, `Effect`, `Wait`, and `Sleep` each have defined replay behavior. Flow verb-site sequence divergence is detected and fails closed; a replay never silently skips, invents, or reorders a durable site.
7. **Effect retry semantics:** the engine applies the existing K7 retry authority to definitely-not-applied outcomes using the same `EffectID`. Unknown outcomes are reconciled or held. Terminal recorded outcomes replay as recorded; handler re-entry does not silently reset retry budgets or create a new effect identity.
8. **Deterministic sites:** site identity must be static or derived only from immutable operation input or stable Batch record identity. Static admission checks catch detectable violations; runtime identity checks and conformance tests remain mandatory.
9. **Engine-owned deterministic time/IDs:** replayable code does not call process wall-clock or ad hoc randomness. `Load` provides authoritative database time and engine-generated IDs as recorded values. A subsequent distinct site can obtain a later snapshot.
10. **Capability allowlisting:** `Uses` is an allowlist enforced at every provider Read inside Load and every Effect call. The derived contract pins each read/effect site to its capability and request/response contract. Static analysis is an additional detector, not the enforcement authority.
11. **Tenant-bound source connections:** Batch sources declare connection requirements; the engine resolves each connection for the trusted tenant at execution time. No tenant-bound connection is captured at registration.
12. **Tenant isolation across every ingress:** HTTP, schedules, webhooks, `Start`, signal delivery, operator actions, and redrive all use trusted tenant resolution and the same isolation rules.
13. **Authorization is re-evaluated for new mutations:** revoking the initiating execution authority prevents new external effect attempts. Already-authorized in-flight attempts cannot be recalled; reconciliation may continue; confirmed effects remain immutable evidence.
14. **Class A has a finite engine-enforced transaction bound:** it is not an operation-level knob. A finite platform default and deployment-policy override are mandatory; unbounded configurations are rejected.
15. **Class A is deliberately database-only:** it has no provider/network capability access, whether read or mutating. Provider-backed user experiences use `Command → Start → async completion`, not synchronous remote calls inside a request transaction.
16. **Schema migrations belong to release/runtime tooling:** application registration does not own migration bootstrap.
17. **No second authority:** all implementation must reconcile with frozen Kernel K1–K8 and T1 contracts, River, `minirun`, and the existing PostgreSQL-native Class D path. Any required new primitive, T1 package, independent journal, or competing authority requires a separate architecture decision.

### 0.2 Review disposition

The v2 reviews are consolidated as follows:

| Review finding | v3 treatment |
|---|---|
| DeepSeek C1 — approval subject must be revalidated | Incorporated: delivery-time `BindTo` runs inside a constrained, transaction-bound approval reader; subject identity, monotonic revision, digest, and serialization are required. |
| C2 — deterministic site enforcement | Incorporated: `Site`/`SiteFor`, static admission checks, runtime identity validation, and replay conformance. |
| C3 — Flow-to-Start composition | Incorporated: `Run` calls `Start` from inside a `Tx` callback receiving the open `Writer`. |
| C4 — `Uses` enforcement | Incorporated: runtime allowlist enforcement is mandatory; static analysis and exercised-path conformance are defense-in-depth; effect-site-to-capability mapping is pinned. |
| C5 — Batch source tenant binding | Incorporated: source connections are declared and resolved per trusted tenant at execution time. |
| C6 — `Load` snapshot semantics | Incorporated and clarified: `Load` is a recorded snapshot, not a live-on-every-replay read; fresh decisions require a new logical site/operation. |
| Z F-1 — missing Flow replay, tenant ingress, and permission-revocation tests | Incorporated into normative conformance obligations. |
| F-2 — undefined Flow re-entry | Incorporated with exact `Load`/`Tx`/`Effect`/`Wait`/`Sleep` replay behavior. |
| F-3 — no deterministic clock/ID API | Incorporated through `LoadReader.Now()` and `LoadReader.NewID()`, whose values are recorded. |
| F-4 — site-to-capability not pinned | Incorporated into admission and derived contract. |
| F-5 — Class A transaction bound | Incorporated as finite engine policy with a finite platform default and safe override rules. |
| F-6 — Class A effect prohibition decision | Recorded as an explicit architectural decision and documented UX consequence. |
| Minor notes — sealing, migrations, trigger attachment, pending delivery, canonical fingerprints, `Authorize` purity, API-surface counting | Incorporated in the relevant sections. |

No review finding authorizes a Kernel/T1 change or resolves the implementation gates in Section 24 by assertion.

---

## 1. Design goals, terminology, and non-goals

### 1.1 Goals

- Keep the common developer API small and learnable.
- Make invalid capability combinations unrepresentable where Go's type system can enforce them.
- Keep execution policy out of per-operation declarations.
- Preserve tenant isolation, authorization, atomic continuation, logical idempotency, effect safety, fencing, recovery, and evidence.
- Keep business-visible outcomes business-oriented. Application handlers do not own unresolved external-effect `UNKNOWN` states.
- Support synchronous work, independently retryable jobs, durable batches, and long-running workflows without blending their lifecycle contracts.
- Give operators visibility and safe intervention tools without exposing runtime machinery to business handlers.
- Make replay and re-entry semantics explicit enough that two independent implementations cannot make materially different correctness assumptions.

### 1.2 Non-goals

The Application API is not:

- An AI-agent framework.
- A queue, worker, scheduler, lease, workflow-journal, or cursor-management API.
- A database-pool or connection-configuration API.
- A generic arbitrary-callback effect runner.
- A mechanism that makes arbitrary Go code sandboxed.
- A new Kernel, T1, or durable execution authority.
- A promise of distributed exactly-once execution across PostgreSQL and external providers.

### 1.3 Normative language

- **MUST / MUST NOT** expresses a contract requirement.
- **SHOULD / SHOULD NOT** expresses a strong default; deviation requires a documented reason and equivalent proof.
- **MAY** expresses an allowed option.
- Illustrative Go names and signatures communicate the target surface. They are not claims of current implementation or exact compatibility with T1/Kernel APIs. The semantics are normative even where signatures are illustrative.

### 1.4 Terms

- **Logical operation:** the business operation identified by tenant, registered operation, and developer-supplied `LogicalKey`.
- **Execution:** one concrete running instance or ownership episode for a logical operation.
- **Attempt:** one delivery or provider-call attempt within an execution.
- **Site:** a stable, named durable operation location within a registered handler.
- **Step:** the durable result/transition associated with a site.
- **Effect:** one logical external mutation at a stable effect site.
- **Held:** an engine/operator state where safe automatic progress is impossible. It is not a business-handler error value.
- **Replay:** re-execution of handler code to reconstruct control flow while completed durable site results are returned from the engine's canonical state.
- **Re-entry:** repeated delivery of a bounded Job or Batch item after interruption or at-least-once delivery.

---

## 2. Four execution classes, five registration forms

There are four classes and five registration forms. Class A has two forms because read and write contexts must expose different authority.

| Class | Registration | Purpose | Lifetime and recovery | Context |
|---|---|---|---|---|
| A | `Query` | Synchronous read | Bounded request transaction; no durable continuation | `Reader` |
| A | `Command` | Synchronous business write | Bounded transaction; may atomically start work | `Writer` |
| B | `Job` | One independently retryable task | Bounded execution/retry; safe step-level re-entry | `Task` |
| C | `Batch` | Durable processing of source records | Per-record progress and safe re-entry | `Item` |
| D | `Flow` | Long-running business process | Durable replay, waits, signals, timers, cancellation, pinned version | `Run` |

### 2.1 Class A — synchronous Query and Command

A `Query` or `Command` executes within an engine-owned PostgreSQL transaction with a finite deadline. Class A is database-only: it has no provider/network capability access and no external effects. This keeps the request path bounded by the local database transaction contract.

- `Query` is read-only and receives `Reader`.
- `Command` is a business write and receives `Writer`.
- A `Command` may atomically start a Job, Batch, or Flow through `Start`.
- A duplicate Command logical key with the same canonical input returns the recorded logical result; a conflicting input is rejected.
- A command's business write, logical-result record, and any continuation created with `Start` commit atomically.

A timeout during commit can have an ambiguous client-visible outcome. The engine MUST reconcile by the same logical identity and durable transaction result; it MUST NOT report a definite rollback merely because the client did not receive commit confirmation.

### 2.2 Class B — Job

A `Job` is one independently retryable work item. River owns delivery; the engine owns logical identity, step safety, provider effect lifecycle, and the bounded retry policy.

- A Job has a mandatory `LogicalKey` and positive compatibility `Version`.
- A Job may use `Load`, `Tx`, and `Effect` through `Task`.
- A Job MUST NOT use `Wait` or `Sleep`.
- River delivery is at-least-once. The handler may re-enter from its beginning; completed sites are replayed from the step/effect authorities.
- The Job remains bounded by engine policy. It is not a long-lived workflow and has no arbitrary durable suspension.

### 2.3 Class C — Batch

A `Batch` processes a stable source of records with per-record identity and progress.

- A Batch invocation has a mandatory `LogicalKey` and positive compatibility `Version`.
- Each source record has a stable `Record.ID`.
- The engine owns source cursor persistence, record progress, and per-item re-entry.
- Each item handler may use `Load`, `Tx`, and `Effect` through `Item`; it MUST NOT use `Wait` or `Sleep`.
- Initial execution is sequential (concurrency one). Concurrency remains engine/deployment policy, not a per-operation API knob.
- The source is re-readable after interruption; stable record identity makes repeated pages safe.

### 2.4 Class D — Flow

A `Flow` is a long-running business process expressed as handler code around durable sites.

- A Flow has a mandatory `LogicalKey` and positive immutable semantic `Version`.
- The engine owns verb-site history, replay, effects, signals, waiting, timers, cancellation, and recovery.
- Only Flow may use `Wait` and `Sleep`.
- A Flow is routed to the exact registered handler version pinned to its durable execution. A deployment MUST NOT silently route an existing execution to current code with different semantics.

Class D MUST use the existing PostgreSQL-native durable execution path. This contract does not authorize a second workflow journal or runtime.

---

## 3. Public registration model

Five registration forms share one minimal operation declaration. The application registration surface describes business intent and trusted capability requirements; it does not configure worker topology, retry counts, pools, leases, or journal storage.

Registration returns an engine-created, opaque, input-typed operation reference. The reference is not an execution and carries no caller authority:

```go
type OperationRef[I any] interface {
    Name() string
    miniappOperationRef() // unexported seal
}

type SyncOperationRef[I any] interface {
    OperationRef[I]
    miniappSyncOperationRef()
}

type AsyncOperationRef[I any] interface {
    OperationRef[I]
    miniappAsyncOperationRef()
}
```

`Query` and `Command` return `SyncOperationRef[I]`; `Job`, `Batch`, and `Flow` return `AsyncOperationRef[I]`. This makes a synchronous registration ineligible for `Start` at compile time. The package constructs all references; application code cannot manufacture or implement them.

Illustrative application:

```go
app := miniapp.New("mom-n-pop")

lead := miniapp.Query(app, "lead.get",
    miniapp.Spec[LeadQuery]{Permission: "lead.read"},
    miniapp.Unkeyed(),
    func(ctx miniapp.Reader, q LeadQuery) (Lead, error) {
        return leads.Find(ctx.DB(), q.ID)
    },
)

estimate := miniapp.Command(app, "estimate.create",
    miniapp.Spec[CreateEstimate]{
        Permission: "estimate.create",
        LogicalKey: func(in CreateEstimate) string { return "estimate:" + in.EstimateID },
    },
    func(ctx miniapp.Writer, in CreateEstimate) (Estimate, error) {
        return estimates.Create(ctx.DB(), in)
    },
)

followup := miniapp.Job(app, "followup.send",
    miniapp.Spec[Followup]{
        Permission: "followup.execute",
        LogicalKey: func(in Followup) string { return in.FollowupID },
        Uses:       []miniapp.CapabilityRef{mailer},
        Version:    1,
    },
    func(ctx miniapp.Task, in Followup) error {
        _, err := miniapp.Effect(ctx, miniapp.Site("send"), mailer, in)
        return err
    },
)

imports := miniapp.Batch(app, "contacts.import",
    miniapp.Spec[ImportRequest]{
        Permission: "contacts.import",
        LogicalKey: func(in ImportRequest) string { return in.ImportID },
        Version:    1,
    },
    // contactSource declares its source connections in SourceDeclaration;
    // the engine resolves them separately for each trusted tenant.
    contactSource{},
    func(ctx miniapp.Item, item miniapp.Record[Contact]) error {
        return miniapp.Tx(ctx, miniapp.Site("upsert"), func(w miniapp.Writer) error {
            return contacts.Upsert(w.DB(), item.Value)
        })
    },
)

managerApproval := miniapp.Approval[ApproveRequest, ApprovalDecision, EstimateApprovalView](
    "manager-approval",
    miniapp.RequirePermission("estimate.approve"),
    miniapp.BindTo(func(ctx miniapp.ApprovalReader, in ApproveRequest) (miniapp.ApprovalSubject[EstimateApprovalView], error) {
        return approvalSubjectForEstimate(ctx.DB(), in.EstimateID)
    }),
    miniapp.Authorize(approvalPolicy),
    miniapp.Expires(72*time.Hour),
)

approval := miniapp.Flow(app, "estimate.approve",
    miniapp.Spec[ApproveRequest]{
        Permission: "estimate.approve",
        LogicalKey: func(in ApproveRequest) string { return "estimate:" + in.EstimateID },
        KeyedBy: func(in ApproveRequest) miniapp.Aggregate {
            return miniapp.Aggregate{Type: "estimate", ID: in.EstimateID}
        },
        Uses:    []miniapp.CapabilityRef{billing},
        Version: 1,
    },
    miniapp.WithSignals(managerApproval),
    func(ctx miniapp.Run, in ApproveRequest) (Issued, error) {
        return approveEstimate(ctx, in)
    },
)

miniapp.Run(app)
```

The `app` registration does not own schema migration bootstrap. Migrations and schema promotion are owned by release/runtime tooling. `miniapp.New` registers the application contract; it does not apply migrations.

### 3.1 The shared `Spec`

_Amended v0.2.7 (GG-25-3): `RequiredStrength` added; additive and backward compatible (empty is omitted from the generated contract)._

```go
type Spec[I any] struct {
    Permission string
    LogicalKey func(I) string
    KeyedBy    func(I) Aggregate
    Uses       []CapabilityRef
    Version    int
    RequiredStrength string
}
```

| Field | Meaning | Required |
|---|---|---|
| `Permission` | Permission required to invoke this operation | Every registration |
| `LogicalKey` | Business sameness across duplicate ingress, retries, and redrives | `Command`, `Job`, `Batch`, `Flow` |
| `KeyedBy` | Optional aggregate serialization key | Optional |
| `Uses` | External read/effect capabilities permitted to the operation | Empty for Class A; explicit allowlist for each async operation that performs provider reads or effects |
| `Version` | Async input/step/source compatibility revision | Positive for `Job`, `Batch`, `Flow`; absent/ignored for Class A |
| `RequiredStrength` | Exact authentication-strength token the invocation must present (empty = no additional requirement; no ordering is inferred between tokens). It supplements canonical grants and can only deny; grants remain the authorization authority | Optional, Class A (`Query`/`Command`) only |

The engine computes canonical logical identity from the trusted tenant, stable operation ID, and developer-supplied key. The application never supplies tenant, execution, generation, effect, or delivery IDs.

### 3.2 Explicit unkeyed read-only operations

The only allowed absence of `LogicalKey` is a read-only Query, explicitly marked:

```go
miniapp.Query(app, "lead.search", spec, miniapp.Unkeyed(), handler)
```

Admission MUST reject a Query with neither `LogicalKey` nor `Unkeyed()`, and MUST reject `Unkeyed()` on every other registration. A Query with a `LogicalKey` is permitted where query-result deduplication/attribution is useful, but a Query remains read-only.

### 3.3 Required registration validation

Admission MUST fail closed when:

- Permission is missing, unknown, or not bound to a valid authorization policy.
- A required LogicalKey is missing, empty, non-canonical, or nondeterministic.
- `Unkeyed()` appears on a non-Query.
- Async Version is absent or non-positive.
- A capability reference is malformed, unresolved, or has an invalid declaration, including an unspecified kind, invalid idempotency/retention combination, or inconsistent provider-limit state/scope/value.
- A `Load` read site or `Effect` site maps to a capability not present in `Uses` or of the wrong capability kind.
- Class A declares or attempts external provider capability access.
- Site/capability/request/response contract identity conflicts with the registered derived contract.
- A Batch source lacks stable source/record/cursor declarations or a permitted connection binding.
- A signal has inconsistent delivery/authentication/authorization/expiry declarations.
- A Flow version cannot be routed to an immutable registered handler contract.
- No finite Class A transaction policy is available.

Invalid declarations MUST NOT be converted into runtime warnings or permissive defaults.

### 3.4 Trigger attachment

Triggers are attached to exactly one `Job`, `Batch`, or `Flow` registration through that operation's registration options. A trigger cannot be registered as a free-floating application-level object that might accidentally target several operations.

Illustrative form:

```go
miniapp.Job(app, "invoice.remind", spec,
    miniapp.WithTriggers(
        miniapp.OnSchedule("daily", scheduleSpec, keyForOccurrence),
        miniapp.OnWebhook("invoice-event", verifierRef, decodeInvoiceEvent),
    ),
    handler,
)
```

The exact builder names are illustrative. Normatively, every trigger MUST name one target operation, declare its trusted tenant binding, authentication method, event identity mapping, and input mapping. Trigger ingress uses the same operation permission, tenant-isolation, LogicalKey, and input-conflict rules as all other ingress.

---

## 4. Identity model — the central safety contract

The engine MUST keep business sameness, execution instances, ownership, effects, steps, records, starts, and signal deliveries distinct.

| Identity | Meaning | Stable across redrive? | Purpose |
|---|---|---:|---|
| Tenant ID | Trusted tenant scope | Yes | Isolation and namespacing |
| Principal ID | Authenticated user or configured system principal | Per actor | Authorization and evidence |
| Operation ID | Stable registered operation name | Yes within contract | Routing and contract identity |
| LogicalKey | Developer-declared business sameness | Yes | Deduplication of logical operations |
| Execution ID | One concrete execution instance | Not necessarily | Lifecycle/observation only |
| Generation / owner | Current ownership epoch and worker | No | Fencing only |
| Effect ID | One logical external mutation site | **Yes** | Provider idempotency/reconciliation |
| Step ID | One logical durable site result | **Yes** | Re-entry/replay |
| Record ID | Stable source identity for one Batch record | Yes | Per-record progress/effects |
| Start invocation ID | One caller/site's request to start a callee | Yes for that invocation | Caller attribution and authorization evidence |
| Signal delivery ID | One authenticated event/delivery | Yes for that event | Deduplication and evidence |

### 4.1 Canonical identity encoding

Every identity hash and fingerprint MUST use a versioned, canonical, domain-separated encoding with unambiguous component boundaries and explicit type/schema identity. The encoding MUST define treatment of absent values, empty values, numeric forms, Unicode normalization, defaulted fields, and map/object ordering.

Raw string concatenation, process-dependent formatting, unstable map iteration, and unspecified JSON serialization MUST NOT be used. The hash algorithm and encoding version are part of the derived runtime contract. Changing them requires an explicit compatibility/migration decision; it is not an invisible refactor.

Signal delivery identity is stable and source-specific:

```text
SignalDeliveryID = H(
  "miniapp.signal-delivery.v1",
  tenant_id, target_flow_logical_execution_id, signal_name,
  delivery_source_kind,
  [provider_event_id],
  [caller_operation_id, caller_LogicalKey, caller_record_id, delivery_site]
)
```

Exactly one source identity form is used: an authenticated provider event ID for external callbacks, caller operation/logical identity/optional record ID/delivery site for internal `Deliver`, or a stable authorized operator-action ID for operator delivery. Delivery attempt, worker, process, and generation IDs are excluded. Internal callers delivering distinct repeat events MUST use a distinct stable LogicalKey or delivery site for each event. The same delivery identity with a conflicting canonical payload fingerprint is rejected.

### 4.2 Effect identity

```text
EffectID = H(
  "miniapp.effect.v1",
  tenant_id,
  operation_id,
  LogicalKey,
  [record_id],
  effect_site
)
```

For non-Batch operations, `record_id` is absent. For Batch items it is mandatory and source-derived.

**Execution ID, generation, worker owner, retry count, delivery attempt, and StartInvocationID MUST NEVER be inputs to EffectID.** They describe transient execution/attribution, not the logical effect.

Consequences:

- Redrive of the same logical operation reuses the same EffectID.
- Adoption after fencing change reuses the same EffectID.
- An ambiguous provider outcome is reconciled under the original EffectID.
- A genuinely new business operation requires a genuinely new LogicalKey or a distinct stable effect site where it represents a different intended business effect.
- An operator cannot manufacture a new EffectID to bypass a held outcome.

### 4.3 Step identity

```text
StepID = H(
  "miniapp.step.v1",
  tenant_id,
  operation_id,
  LogicalKey,
  [record_id],
  step_site
)
```

StepID excludes execution ID, worker attempt, owner, generation, and retry count. For Batch it includes stable Record.ID. A change to the meaning/result schema of a site is a derived-contract change; the engine MUST NOT treat it as an unrelated new step simply because code moved.

### 4.4 LogicalKey and input fingerprint

LogicalKey is required for every Command, Job, Batch invocation, and Flow. It MUST be deterministic, non-empty, stable for the intended business operation, and canonical under the registered input schema.

The engine also computes a canonical input fingerprint using the same canonical-encoding discipline. The fingerprint is used to distinguish a legitimate duplicate from a key collision/conflict.

- Same tenant + operation + LogicalKey + same canonical input: attach to/return the existing logical result/execution according to class semantics.
- Same tenant + operation + LogicalKey + conflicting canonical input: reject with an identity/input conflict; do not overwrite or silently attach.
- A new business operation: developer supplies a new LogicalKey.

For Command, the logical result and dedup record commit atomically with the business write. For Job/Flow, duplicate starts converge on the same logical execution. For Batch, invocation LogicalKey identifies the batch run and each item adds source Record.ID.

A LogicalKey in a mutating/async operation is non-reusable within its `(tenant, operation)` namespace. The engine MUST retain enough authoritative identity/tombstone state to reject reuse or conflicting input even if a detailed terminal result is compacted or archived. Detailed-record retention is an engine policy, not a per-operation knob; it MUST NOT expire while work is pending, held, redrivable, or while an effect outcome remains unresolved. Held/UNKNOWN work and the identity/evidence needed to prevent duplicate effects MUST NOT be garbage-collected. A new business operation uses a new LogicalKey; expiry of a result record MUST NOT silently make an old key new again.

### 4.5 Start identity and convergence

`Start` is idempotent on `(tenant, callee operation, callee LogicalKey)`. Different ingress paths or callers starting the same compatible logical callee converge on one logical execution.

Conceptually:

```text
LogicalExecutionID = H(
  "miniapp.execution.v1", tenant_id, callee_operation_id, callee_LogicalKey
)

StartInvocationID = H(
  "miniapp.start.v1", tenant_id,
  callee_operation_id, callee_LogicalKey,
  start_source_kind, start_source_identity
)

Internal start_source_identity = H(
  caller_operation_id, caller_LogicalKey, [caller_record_id], start_site
)
Schedule start_source_identity = H(trigger_id, normalized_schedule_occurrence)
Webhook start_source_identity = H(trigger_id, authenticated_provider_event_id)
Operator start_source_identity = H(operator_action_id)
```

LogicalExecutionID identifies the shared callee work. StartInvocationID preserves attribution of each caller/trigger/operator action and MUST NOT create a second callee execution. When the caller is a Batch Item, its stable Record.ID is included in the internal source identity. The engine checks each source's authority independently before accepting its Start invocation. Schedule and webhook source identities use their authenticated trigger/occurrence identities, not a caller-supplied tenant or event key.

A repeated Start returns/attaches to the existing handle only if canonical input fingerprints match. Same key with conflicting input is rejected.

### 4.6 Aggregate serialization

```go
type Aggregate struct {
    Type string
    ID   string
}
```

`KeyedBy` returns a typed aggregate. The engine scopes it by trusted tenant and serializes transaction-scoped business writes across operations using the same `(tenant, Type, ID)` key. The engine MUST begin the relevant PostgreSQL transaction, establish its trusted tenant/security context, then acquire the transaction-scoped advisory lock (or equivalent existing approved transaction lock) as the first application-visible database operation before invoking the handler callback or performing business reads/writes protected by the aggregate. It holds the lock only until that transaction commits or rolls back. The lock is not acquired before `BEGIN`; a transaction-scoped lock cannot exist before its transaction. The implementation MUST use an existing approved transaction-lock authority or stop for an architecture decision if none is available.

- Class A Command holds the aggregate lock for its transaction.
- A B/C/D `Tx` site acquires it for that Tx transaction only; a Batch-level KeyedBy applies to each Item Tx in that Batch.
- No aggregate lock is held across provider calls, `Wait`, `Sleep`, process suspension, or worker idle time.
- `KeyedBy` does not claim to serialize remote provider mutations. Those remain governed by Effect identity, provider idempotency/reconciliation, and provider-specific preconditions.
- `KeyedBy` is invalid on Query because Query is read-only. Per-record aggregate serialization inside one Batch is not implied by a batch-level key; use appropriate database constraints/row locks in Tx where per-record business invariants require them.

Aggregate serialization is independent of LogicalKey idempotency and never changes EffectID or StepID. Empty Type or ID is invalid when KeyedBy is configured.

---

## 5. Typed execution contexts and determinism

The context type is the capability boundary. The package exposes opaque interfaces but seals them with unexported marker methods so application code outside the package cannot implement or manufacture a privileged context.

Illustrative interface shape:

```go
type Reader interface {
    DB() ReadOnlyDB
    Now() time.Time
    miniappReader() // unexported: seals the interface
}

type Writer interface {
    DB() TransactionDB
    Now() time.Time
    miniappWriter() // unexported
}

type Task interface { miniappStepper(); /* bounded Task capabilities */ }
type Item interface { miniappStepper(); /* bounded Item capabilities */ }
type Run interface {
    Execution() LogicalExecutionRef // stable logical-execution locator, not authority
    miniappStepper() // sealed Flow context
}
```

The package, not application code, constructs concrete contexts. Exported interfaces with only exported methods are not considered sealed. No public constructor or cast may turn a `Reader` into a `Writer`, or a Class B/C context into a Flow context.

| Context | `DB()` | `Now()` | `Load` | `Tx` | `Effect` | `Wait` | `Sleep` |
|---|---:|---:|---:|---:|---:|---:|---:|
| `Reader` | Read-only transaction | Yes | No | No | No | No | No |
| `Writer` | Open write transaction | Yes | No | No | No | No | No |
| `Task` | Only in step callbacks | Via recorded `Load` | Yes | Yes | Yes | No | No |
| `Item` | Only in step callbacks | Via recorded `Load` | Yes | Yes | Yes | No | No |
| `Run` | Only in step callbacks | Via recorded `Load` | Yes | Yes | Yes | Yes | Yes |

### 5.1 Class A database access

- `Reader.DB()` exposes a read-only transaction/query surface.
- `Writer.DB()` exposes only the currently open write transaction.
- The engine establishes trusted tenant context and authorization before invoking the handler.
- No tenant setter, principal setter, or request-supplied tenant override exists.
- Database isolation still depends on restricted roles, RLS, and transaction-local tenant context. Go types do not sandbox arbitrary SQL.

### 5.2 Between-step determinism

Class B/C re-entry and Class D replay may re-execute ordinary handler code between durable sites. That code MUST be deterministic from immutable input and previously recorded site results, or pure and safe to repeat.

The following MUST NOT be used directly to make replay-relevant business decisions between sites:

- `time.Now`, process monotonic time, timers, or elapsed wall-clock measurements;
- unrecorded random number or UUID generation;
- map iteration order or other nondeterministic iteration;
- untracked network, filesystem, database, or process side effects;
- unmanaged goroutines/background work.

The engine's admission tooling MUST reject known violations where statically detectable. The contract MUST NOT claim arbitrary Go behavior is fully statically enforceable.

### 5.3 Deterministic time and identifiers

The callback context supplied to `Load` is a sealed `LoadReader`:

```go
type ID string // opaque engine-generated stable identifier

type LoadReader interface {
    DB() ReadOnlyDB
    Now() time.Time
    NewID() ID
    miniappLoadReader() // unexported seal
}

// A read capability is side-effect-free and may be invoked only inside Load.
type ReadCapability[Request, Response any] interface {
    CapabilityRef
    Read(context.Context, Connection, Request) (Response, error)
}

// Generic helper available only from a LoadReader; enforces Uses and tenant binding.
func Read[Request, Response any](r LoadReader, capability ReadCapability[Request, Response], in Request) (Response, error)
```

It is transaction/tenant-bound, permits PostgreSQL and declared provider reads only, and cannot be retained for use after the callback. `Read` is a sub-operation inside the Load boundary, not a sixth handler step verb. A ReadCapability MUST be side-effect-free, tenant-bound, and safe to repeat if the Load result was not committed. The engine enforces that its reference appears in `Uses`. `Now` and `NewID` are engine-provided deterministic inputs because the first returned value is recorded as the Load result.

Replayable handlers obtain authoritative time and engine-generated identifiers through `Load`:

```go
observed, err := miniapp.Load(ctx, miniapp.Site("approval-window-start"),
    func(r miniapp.LoadReader) (time.Time, error) {
        return r.Now(), nil // authoritative PostgreSQL time, recorded as this site's result
    },
)

id, err := miniapp.Load(ctx, miniapp.Site("new-reservation-id"),
    func(r miniapp.LoadReader) (miniapp.ID, error) {
        return r.NewID(), nil // engine-generated entropy, recorded for replay
    },
)
```

`LoadReader.Now()` MUST use the authoritative database clock in the transaction/consistency model of the durable engine, not the worker's wall clock. `LoadReader.NewID()` MUST use engine-controlled secure entropy and return a value that is durably recorded with the Load result.

On re-entry/replay, the same site returns the recorded time/ID. A later observation requires a distinct, deterministic site. A business Flow that waits and then needs the current time uses a distinct post-wait Load site; it does not refresh a previously completed site. A handler MUST NOT call `time.Now()` or a random UUID library directly for replay-relevant decisions.

For Class A, `Reader.Now()` and `Writer.Now()` return authoritative transaction time. Class A has no replay requirement, but it still MUST NOT trust client-supplied time as authoritative unless the business contract explicitly requires it.

---

## 6. Site identity and the five execution verbs

The five handler step verbs are `Load`, `Tx`, `Effect`, `Wait`, and `Sleep`. They execute only at stable sites.

### 6.1 Site contract

Illustrative type and constructors:

```go
type Site string // Site("literal") is a conversion; dynamic sites use SiteFor

func SiteFor(prefix string, immutableOccurrenceKey string) Site
```

A site is a stable, non-empty identity within an operation contract. It MUST be:

- a string literal; or
- derived deterministically from immutable operation input or stable Batch `Record.ID` using the approved site-key constructor.

Illustrative helpers:

```go
miniapp.Site("reserve-inventory")
miniapp.SiteFor("line-discount", line.ID)
miniapp.SiteFor("record-enrichment", item.ID)
```

`SiteFor` uses canonical encoding of the fixed site prefix and stable occurrence key. It MUST reject empty keys. Site derivation MUST NOT depend on current time, randomness, execution ID, generation, map iteration, mutable external state, or attempt count.

The static admission checker MUST inspect site expressions and reject detected non-deterministic sources. Dynamic site derivation is permitted only through approved constructors whose keys are derived from immutable input/record identity. Runtime MUST detect a site identity/result-schema conflict and fail closed.

The derived contract records every site, its verb, input/result schema, and—for Effect—its bound capability. Site order and branch paths are part of the replay contract.

### 6.2 `Load` — recorded snapshot

```go
value, err := miniapp.Load(ctx, miniapp.Site("customer-snapshot"),
    func(r miniapp.LoadReader) (CustomerSnapshot, error) {
        return customers.ReadSnapshot(r.DB(), customerID)
    },
)
```

`Load` executes once for a logical site and records its serializable bounded result.

- On re-entry/replay, a completed Load returns its recorded result, regardless of later changes to the underlying data.
- It is a replay snapshot, not a live read on every attempt.
- If business logic must evaluate the current database state at a later point in a Flow, it MUST use a new site representing that new decision point, normally a `Tx` step (which itself records its completed result) or a new `Load` site.
- No API operation promises to refresh the same completed site on every replay. Re-evaluation is a new logical business decision/site, not a retry side effect.
- Result values MUST be serializable and below the engine's configured size limit. Large objects should be represented by stable IDs and reloaded through a later site.

A Load callback may use only its supplied constrained `LoadReader`. It may perform PostgreSQL reads and declared `ReadCapability` calls through `Read`; it MUST NOT perform remote mutations, direct network I/O, or untracked external reads. Each Load site's read-capability references and request/result schemas are part of the derived contract.

### 6.3 `Tx` — atomic business transaction

```go
reservation, err := miniapp.Tx(ctx, miniapp.Site("reserve-inventory"),
    func(w miniapp.Writer) (Reservation, error) {
        return inventory.Reserve(w.DB(), in.SKU, in.Quantity)
    },
)
```

`Tx` runs application SQL in an engine-controlled PostgreSQL transaction. For B/C/D, the business changes and the durable completion/result record MUST commit in the same authoritative PostgreSQL transaction. A callback MUST NOT perform a remote call, filesystem mutation, or other non-transactional side effect.

- If commit succeeds, the site is completed and its result is replayed on re-entry.
- If transaction rollback is known, no completion marker exists and the site may execute again.
- If commit outcome is ambiguous, the engine reconciles by the stable StepID and transaction evidence before re-executing. It MUST NOT assume rollback from a client timeout.
- The result is serializable and bounded.

The atomicity requirement is normative. Whether the frozen T1/Kernel implementation can participate in the same transaction is an explicit implementation gate in Section 24; the contract does not pretend it is already solved.

### 6.4 `Effect` — external effect with engine-owned lifecycle

```go
result, err := miniapp.Effect(ctx, miniapp.Site("charge-card"), billing, request)
```

Every Effect call MUST:

1. Name a stable `Site`.
2. Reference a capability declared in the operation's `Uses` allowlist.
3. Match the derived site-to-capability binding and request/response contract.
4. Use the stable EffectID from Section 4.2.
5. Re-check the operation's current execution authority before each new mutating provider attempt.

The engine persists the effect lifecycle and owns retries, reconciliation, fencing, evidence, and held states. The business handler sees a confirmed result or a definite terminal failure; it never receives unresolved `UNKNOWN` as an ordinary business result.

#### 6.4.1 Effect attempt and replay semantics

The effect site has one stable EffectID and one canonical request fingerprint.

- **Confirmed applied:** persist response/evidence; replay returns the recorded response and does not call the provider again.
- **Definitely not applied, retry eligible:** the engine may retry under the existing K7 retry policy, with the same EffectID and same request fingerprint. Retry count/backoff are engine policy, not handler inputs.
- **Definitely not applied, terminal/non-retryable:** persist a terminal definite failure. Handler replay returns that same failure; it does not silently reset the K7 budget or start a new effect.
- **Outcome unknown/ambiguous:** reconcile using the same EffectID and provider evidence. Do not blindly call again. If not resolvable, park/hold for authorized operator action.
- **Reconciled applied:** persist and return the confirmed response.
- **Reconciled not applied:** a new provider attempt is permitted only if the adapter's evidence and provider declaration establish safety; it uses the same EffectID and request fingerprint.
- **Reconciliation window/retention expired:** if provider dedup retention may have elapsed and independent evidence cannot establish outcome, remain held.

A terminal failure is replayed as recorded. An explicit operator redrive may resume only under the same EffectID and only after the engine proves another attempt is safe; it cannot create a fresh identity to evade uncertainty.

### 6.5 `Wait` — durable signal wait

`Wait` is available only on `Run` and only for a declared `Signal[T]`:

```go
decision, err := miniapp.Wait(ctx, miniapp.Site("manager-approval"), managerApproval)
if errors.Is(err, miniapp.ErrExpired) {
    return expireEstimate(ctx, in)
}
if err != nil {
    return Issued{}, err
}
return issueEstimate(ctx, in, decision)
```

Wait entry and its expiry deadline are durably recorded. See Sections 8 and 10 for pending delivery, authorization, and replay semantics.

### 6.6 `Sleep` — durable timer

```go
err := miniapp.Sleep(ctx, miniapp.Site("review-period"), 72*time.Hour)
```

Sleep persists one timer identity, start time, and due time for the stable site.

- On first execution, the engine records the timer and due time using authoritative database time.
- On replay before due time, the same timer is re-armed/observed; it is not duplicated and its due time is not reset.
- On replay after due time, Sleep returns completed from the recorded timer; it does not schedule a second timer.
- Calling the same site with a different duration or incompatible timer semantics is replay divergence and fails closed.
- A distinct business delay requires a distinct stable site.

Sleep is for business delay, not worker retry/backoff. Retry scheduling remains engine policy.

---

## 7. Re-entry semantics for Job and Batch

River delivery is at-least-once. A Task or Item may re-enter from the beginning after crash, lost acknowledgement, timeout, or redelivery. The engine, not the developer, owns step-level re-entry safety.

### 7.1 Step-result contract

For each stable StepID:

- A completed `Load` returns its recorded result.
- A completed `Tx` returns its recorded result and does not repeat its business write.
- An uncommitted/known-rolled-back `Tx` has no completion marker and may re-execute.
- An ambiguous `Tx` is reconciled by stable StepID/transaction evidence before re-execution.
- A completed `Effect` returns its confirmed result; a terminal definite failure returns the recorded failure; an ambiguous outcome is reconciled/held under Section 6.4.
- Result serialization and size limits apply uniformly.

The Tx business write and step marker MUST commit atomically in the same PostgreSQL transaction. No separate post-commit marker write is acceptable because a crash between the business commit and marker would duplicate the write on re-entry.

### 7.2 What may run between steps

Pure computation over immutable input and previously recorded results may execute between sites. It may execute again after re-entry.

Direct business writes outside `Tx`, direct remote mutations outside `Effect`, untracked filesystem/process effects, and unmanaged background work are outside the contract. Static admission rejects detectable violations; restricted roles/network/deployment policy provide additional boundaries. Go cannot guarantee detection of every bypass.

### 7.3 Bounded class distinction

B/C obtain step-level safety without becoming Class D workflows:

| Property | Job (B) | Batch (C) | Flow (D) |
|---|---|---|---|
| Durable site results | Yes | Yes, per record | Yes, per flow |
| `Wait`/`Sleep` | No | No | Yes |
| Long-lived suspension | No | No | Yes |
| Retry/lifetime | Bounded by engine policy | Per-item bounded policy; batch may remain active as a collection | Long-lived durable lifecycle |
| In-flight code compatibility | Derived compatibility check; drain/migrate/hold | Input + source/cursor compatibility check; drain/migrate/hold | Immutable version pin and replay contract |
| Work identity | Job LogicalKey | Batch LogicalKey + Record.ID | Flow LogicalKey |

The step-result state MUST be represented through the existing approved authority. A separate B/C journal is not authorized by the facade; see Section 24.

---

## 8. Class D Flow replay and re-entry semantics

A Flow handler may be re-invoked from its entry point to reconstruct control flow. The engine supplies previously recorded results for completed sites and resumes at the first incomplete site. The handler's executed site sequence MUST match the persisted history for the pinned Flow version.

### 8.1 Site-sequence determinism

For a given Flow execution, the ordered sequence of durable sites and their declared verb/site schemas is part of the versioned contract.

- A replay MUST reach completed sites in the same order and with compatible site identities.
- A branch MUST be determined by immutable input or previously recorded results, not current wall time, unrecorded randomness, or mutable external state.
- If replay reaches a different site, changes site order, changes the verb at a site, changes the site schema, or supplies conflicting input to a completed site, the engine MUST fail closed as replay divergence/contract incompatibility.
- The engine MUST NOT silently skip a missing site, invent a result, reinterpret an old site, or proceed with a partial sequence.
- A legitimate behavior change requires a new Flow Version and explicit version/migration handling; an existing execution remains pinned to its old version.

### 8.2 Per-verb Flow re-entry rules

| Verb | First execution | Replay/re-entry after site completion | If interrupted before completion |
|---|---|---|---|
| `Load` | Read once and record bounded result | Return recorded snapshot; do not re-read | Re-execute only if no completed result is committed |
| `Tx` | Execute business transaction; commit result/site marker atomically | Return recorded result; do not repeat business write | Reconcile ambiguous commit; re-execute only when rollback/not-committed is established |
| `Effect` | Enter stable effect lifecycle using EffectID | Return recorded confirmed response or terminal definite failure; continue engine reconciliation if unresolved | Reconcile original EffectID; retry only under K7 and Section 6.4 safety rules |
| `Wait` | Persist wait site and expiry; consume one eligible pending/new delivery | Return the same recorded consumed delivery/result; do not consume a second event | Resume from persisted wait; duplicate wakeups converge; no lost delivery |
| `Sleep` | Persist one start/due time and timer identity | Re-observe the same timer; return only when due; never create/reset a second timer | Re-arm/observe the same persisted timer; no duplicate timer |

A completed Wait result is part of the Flow history. Replay returns the same payload and delivery identity even if more repeatable signals are pending. A later logical Wait occurrence must use a distinct stable site (typically `SiteFor`) to consume another event.

A Sleep with a changed duration at the same site is not a new delay; it is replay divergence. The developer must use a new Flow Version or a distinct site for a genuinely new business delay.

### 8.3 Crash/restart requirements

The engine MUST recover a Flow using a different process/runtime instance after abrupt termination. Recovery cannot be demonstrated solely by replaying an in-memory object or by unit-testing a mock journal.

The conformance suite MUST kill the Flow process between every relevant pair of verb sites, restart an independent runtime, and prove recorded results, effect identity, signal consumption, timer identity, and eventual progress.

### 8.4 Flow version pinning

A durable Flow execution stores its immutable registered Version and derived contract fingerprint. The runtime resolves `(operation, version, contract fingerprint)` to the exact compatible handler implementation.

- Reusing a Version with a changed derived contract is rejected.
- Deploying a new Version does not retarget existing executions.
- Old handler versions remain routable while executions are live, or those executions are explicitly migrated/held under an authorized policy.
- If the pinned handler is unavailable, the execution is held with a diagnostic; the engine MUST NOT fall back to the latest handler.

---

## 9. Atomic continuation: `Start` and `Deliver`

`Start` and `Deliver` are the two transaction-scoped continuation operations. They are not additional handler step verbs and do not expose outbox/journal mechanics.

```go
type LogicalExecutionRef string // opaque locator for a logical execution; never an authorization credential

func Start[I any](writer Writer, site Site, target AsyncOperationRef[I], input I) (LogicalExecutionRef, error)
func Deliver[T any](writer Writer, target LogicalExecutionRef, site Site, signal Signal[T], value T) error

ref, err := miniapp.Start(writer, miniapp.Site("start-followup"), followup, input)
err = miniapp.Deliver(writer, approvalFlowRef, miniapp.Site("deliver-approval"), managerApproval, decision)
```

Both require the currently open engine-owned `Writer` transaction. `Start` accepts only a registered Job, Batch, or Flow reference; Query/Command references do not satisfy `AsyncOperationRef`. It returns the stable reference for the converged logical execution. A Flow receives the same reference through `Run.Execution()`; this also covers Flow executions created by schedule/webhook triggers rather than by a `Start` call. A Flow that needs to be addressed by another operation may persist this reference through a `Tx` site. The reference is the opaque, stable, tenant-scoped representation of `LogicalExecutionID`; it identifies the logical execution, not a transient worker/execution generation. It is a locator, not a bearer credential; every use is still authenticated, tenant-scoped, and authorized. `Deliver` accepts a logical execution reference but MUST verify that the target is a Flow and that the declared signal belongs to that Flow contract; a non-Flow or cross-tenant target is rejected before mutation. An application may deserialize or reconstruct the locator, but it cannot use that value to choose or override trusted tenant identity or bypass authorization.

### 9.1 Atomicity

The business decision and continuation MUST commit or roll back together:

- If the transaction rolls back, neither business mutation nor continuation/signal acceptance is visible.
- If it commits, the continuation or accepted delivery is durably available to the existing engine delivery authority.
- Relay/worker delay is permitted; loss of a committed continuation is not.
- No cross-system atomicity is claimed where an external provider and PostgreSQL do not share a distributed transaction.

`Start`/`Deliver` MUST map to the existing transaction/continuation authority. They MUST NOT create a second outbox or continuation authority.

### 9.2 Start

`Start` may start Job, Batch, or Flow, not Query or Command. It is idempotent by callee operation and callee LogicalKey as specified in Section 4.5.

- The caller's authority to initiate the callee is checked on each invocation.
- The callee's own Permission and trusted tenant are enforced at execution/ingress.
- The same callee key and canonical input converges; conflicting input fails.
- The returned handle identifies the logical execution. It does not guarantee that a worker has already begun.

### 9.3 Run-to-Start and Run-to-Deliver composition

A Flow does not call Start/Deliver directly because continuation must be atomic with an application transaction. It composes them inside `Tx`:

```go
err := miniapp.Tx(ctx, miniapp.Site("record-decision-and-start"),
    func(w miniapp.Writer) error {
        if err := decisions.Record(w.DB(), decision); err != nil {
            return err
        }
        _, err := miniapp.Start(w, miniapp.Site("start-followup"), followup, input)
        return err
    },
)
```

The same pattern applies to `Deliver`. The operation is atomic with the Tx site marker and business write. The Run's durable site history records the result; it does not create a direct non-transactional continuation path.

### 9.4 Deliver before Wait; durable pending delivery

For a general `NewSignal` (not Approval), a valid delivery MAY arrive after the target Flow execution exists but before the Flow reaches its Wait site. The engine MUST durably authenticate, authorize, deduplicate, and buffer the candidate under the canonical signal/delivery authority. The candidate is not consumed until the matching Wait is committed and the engine accepts it for that wait.

When the Flow later reaches the matching Wait, it consumes the eligible pending delivery under the durable transaction. Pending candidates MUST survive process restart. There MUST be no in-memory-only window in which a buffered delivery can be lost before Wait consumes it. The signal's business expiry starts when Wait is committed; pre-Wait buffer retention is a separate bounded engine policy and is never represented as the business expiry.

An Approval delivery MUST NOT be accepted before its corresponding Approval Wait is open, because no approval subject/content has yet been presented and bound. An early Approval delivery is rejected without consuming the signal; the approver must act after the subject view is presented.

### 9.5 External delivery

External callbacks do not forge a user Writer or user Principal. The engine verifies the provider signature or scoped delivery token, resolves trusted tenant/operation/signal binding, creates a constrained system-principal delivery, and invokes the same signal-delivery authority.

An external event and a local business write are not claimed to be distributed-transaction atomic. The event is first authenticated and durably accepted; subsequent business writes and continuations use the engine transaction model.

---

## 10. Signal contract

A signal is a declared typed contract, not an untyped value passed to Wait or Deliver.

Illustrative declaration:

```go
managerApproval := miniapp.Approval[ApproveRequest, ApprovalDecision, EstimateApprovalView](
    "manager-approval",
    miniapp.RequirePermission("estimate.approve"),
    miniapp.BindTo(func(ctx miniapp.ApprovalReader, in ApproveRequest) (miniapp.ApprovalSubject[EstimateApprovalView], error) {
        return approvalSubjectForEstimate(ctx.DB(), in.EstimateID)
    }),
    miniapp.Authorize(approvalPolicy),
    miniapp.Expires(72*time.Hour),
)

shipmentArrived := miniapp.NewSignal[ShipmentEvent](
    "shipment-arrived",
    miniapp.Once(),
    miniapp.RequirePermission("shipment.confirm"),
    miniapp.Authorize(shipmentPolicy),
    miniapp.Expires(24*time.Hour),
)

statusChanged := miniapp.NewSignal[StatusChange](
    "status-changed",
    miniapp.Repeat(),
    miniapp.Authorize(statusPolicy),
    miniapp.NoExpiry(),
)
```

Signal declarations are attached to exactly one Flow registration using `WithSignals(...)`; they cannot float unbound or be reused across unrelated Flow contracts. The exact builder names are illustrative. The following semantics are binding.

### 10.1 Signal declaration

Every signal declares:

- Stable signal name and payload schema.
- Delivery mode: `Once` or `Repeat`.
- Required Permission for authenticated user delivery, where applicable.
- Pure authorization policy (`Authorize`).
- Business expiry measured from committed Wait entry, or explicit `NoExpiry`.
- For Approval: requester exclusion, required approval Permission, subject binding, revision/digest semantics, and one-shot behavior.
- For external callback: engine-managed provider verifier or scoped delivery-token binding.
- Event identity requirements for repeatable/external deliveries. External repeatable callbacks MUST provide a provider event ID or an equivalent authenticated stable event identity; otherwise they are inadmissible.

No deployment default silently creates business expiry. A configured platform maximum may reject an excessively long wait but cannot silently alter the business deadline.

### 10.2 Authentication and authorization

The authorization callback receives a constrained, tenant-bound policy reader:

```go
type SignalPolicyReader interface {
    DB() ReadOnlyDB
    Now() time.Time
    miniappSignalPolicyReader() // unexported seal
}

type SignalAuthorizer[T any] func(SignalPolicyReader, Principal, T) error

// Approval binds a decision payload to a Flow input and exact typed view.
type Approval[I, Decision, View any] interface { /* declared Signal contract */ }

// BindTo is evaluated at Wait entry and again during delivery validation.
type ApprovalBinder[I, View any] func(ApprovalReader, I) (ApprovalSubject[View], error)
```

The reader exposes transaction-consistent reads only. It has no write, Effect, Start, Deliver, Wait, Sleep, or arbitrary connection-selection capability.

A delivery is accepted only when all applicable checks pass:

1. Delivery authentication succeeds (user session/principal, provider signature, or scoped token).
2. Trusted tenant, target Flow, operation, and signal binding are established by the engine.
3. The signal's required Permission is granted to the authenticated principal/system principal.
4. `Authorize` accepts the typed payload and principal under the current policy context.
5. Approval-specific requester exclusion and content-binding checks pass.
6. The signal has not expired and the delivery identity is not a duplicate.

`Authorize` is a pure policy function. Its constrained context provides read-only access to trusted, transaction-consistent policy/domain data when needed. It MUST NOT perform remote calls, mutations, asynchronous work, or write to external state.

Admission tooling SHOULD lint obvious forbidden I/O inside Authorize closures. This is not a claim that Go can prove closure purity. Residual enforcement is through restricted context, review, and signal conformance tests.

A rejected delivery MUST NOT consume a one-shot signal. Rejection and reason are recorded as evidence without treating the signal as consumed.

### 10.3 One-shot and repeat semantics

**One-shot (`Once`):**

- Scope is one `(tenant, Flow logical execution, signal declaration)`; at most one accepted delivery may satisfy that signal in that Flow execution.
- At most one accepted delivery may satisfy the logical signal wait.
- Duplicate delivery identity is rejected and never applied twice.
- A distinct second delivery after consumption is rejected as already consumed.
- Reusing the same one-shot declaration at another Wait site does not reset it. A genuinely separate approval/one-shot decision requires a distinct declared signal identity/occurrence contract.
- A rejected delivery does not consume the signal.

**Repeat (`Repeat`):**

- Each distinct authenticated event identity may be accepted once.
- Duplicate event identity is deduplicated.
- Each Wait site consumes at most one pending delivery.
- If multiple events are pending, the engine returns them in deterministic order: provider sequence when authoritative/available; otherwise accepted-commit order.
- Replaying a completed Wait returns its previously consumed event, not the next queued event.
- A subsequent event requires a subsequent distinct Wait site.

### 10.4 Approval subject/content binding

The restricted callback context and subject are conceptually:

```go
type ApprovalReader interface {
    DB() ReadOnlyDB // query-only API over the lock-capable delivery transaction; supports SELECT ... FOR SHARE
    Now() time.Time
    miniappApprovalReader() // unexported seal
}

type ApprovalSubject[View any] struct {
    ID       string
    Revision uint64
    View     View // the exact canonical presentation supplied to the approver
}
```

The engine canonicalizes the `View` and computes its content digest. `View` is a display-ready, versioned presentation model (including any material labels/amounts/text and locale-sensitive content that the approver is meant to authorize). The approver-facing UI MUST render this stored View with the renderer/presentation version pinned by the Flow contract; it MUST NOT independently re-read and render mutable business data. The digest is over the canonical View plus subject identity/revision, presentation schema, and renderer version.

Approval is always one-shot and requester-excluding. The approval is bound to the exact subject shown to the approver.

At Wait entry, the engine evaluates `BindTo` and records:

- Stable subject identity.
- Monotonically changing subject revision.
- The canonical typed View that is presented to the approver.
- A canonical digest of that View together with subject identity/revision and schema identity.
- The Flow execution and Wait-site identity.

At delivery time, the engine MUST invoke `BindTo` again using a sealed `ApprovalReader` bound to the same trusted tenant and the authoritative delivery transaction. `ApprovalReader.DB()` is an application-level query-only surface; the underlying transaction MUST be lock-capable (not PostgreSQL `READ ONLY`) so the binder can perform the required locking read, such as `SELECT ... FOR SHARE`, or use an equivalent engine-approved locking primitive. The reader exposes no business-write API, `Exec` method, Effect, Start, Deliver, Wait, Sleep, or arbitrary connection-selection capability. It is not a general-purpose Writer.

The delivery transaction MUST serialize subject validation against concurrent subject changes. The resolver MUST return an authoritative revision and digest, and the implementation MUST use a row lock, compare-and-accept revision, or equivalent concurrency control so a subject mutation cannot commit between revalidation and approval acceptance unnoticed. If the database permission model requires a narrowly scoped helper to acquire that lock, it must be an existing approved authority, not a second journal or a broad privilege grant. The conformance test must race the real subject mutation path against delivery.

- If subject identity, revision, canonical View, or digest differs, reject the delivery; do not consume the approval signal.
- If the business subject changes after the approver saw it, the old approval cannot authorize the changed subject.
- The domain write path MUST increment the revision whenever approval-relevant content changes.
- If the subject cannot be revalidated atomically/serializably, the Approval declaration is inadmissible; an implementation MUST NOT fall back to comparing a stale cached value.

The engine stores the canonical approval View/digest/revision as evidence of exactly what was presented and authorized. A subsequent business `Tx` that applies the approved decision MUST compare the current subject revision to the approved revision in the same transaction; if it changed after approval acceptance, the mutation is rejected and the Flow must obtain a new approval.

### 10.5 Expiry

`Expires(d)` is measured from the committed transition into the Wait state, using authoritative database time. The engine persists the deadline.

- Wait returns `ErrExpired` as a business-visible result when its deadline passes.
- The expiry outcome is recorded and replayed for the same Wait site.
- A late delivery is rejected and does not consume the signal.
- The Flow must explicitly handle `ErrExpired` as a business outcome.
- Infrastructure timeout or worker unavailability does not extend the deadline.
- `NoExpiry()` is an explicit declaration, not an implied default.

### 10.6 External callback authentication

An external signal callback is authenticated by an engine-managed provider verifier, signature configuration, or scoped delivery token—not a fabricated user principal.

- Secret material remains outside application code and payloads.
- Binding is scoped to tenant, operation, signal, expected event/provider, and allowed ingress.
- Replay protection uses stable event identity.
- Payload tenant fields are not trusted for tenant selection.
- The engine creates a narrowly scoped non-user system principal with only the authority configured for that trigger/signal.
- Invalid signatures, expired timestamps, replayed events, and unknown bindings are rejected before signal consumption.

### 10.7 Authorization policy purity and revision

Authorization policy identity/version is part of the derived contract. A semantic policy change is a compatibility change for any pending signal/approval. The engine evaluates the policy version required by the pinned Flow contract, or refuses/holds delivery if that policy version is unavailable. It MUST NOT silently evaluate old pending approvals under unrelated new policy semantics.

### 10.8 Signal conformance matrix

For every declared signal type, tests MUST cover:

- valid authorized delivery;
- missing/wrong Permission;
- wrong tenant, operation, Flow, or signal binding;
- self-approval;
- over-limit or otherwise rejected policy case;
- duplicate one-shot delivery;
- rejected delivery does not consume one-shot signal;
- late delivery and expiry;
- repeat event with distinct and duplicate event IDs;
- deterministic ordering of multiple pending repeat events;
- delivery before Wait, process crash, restart, then Wait consumption;
- duplicate wakeups and repeated replay of completed Wait;
- approval subject revision/content change after display;
- concurrent subject mutation racing with approval delivery;
- forged/invalid external callback and callback replay;
- crash between business decision and transactional Deliver.

---

## 11. External capabilities, provider limits, and credential custody

The application declares typed provider capabilities. The engine owns tenant binding, credentials, rate/concurrency limits, effect lifecycle, retry, reconciliation, and evidence.

Illustrative shape:

```go
type CapabilityRef interface {
    Declaration() CapabilityDeclaration
}

// Connection is constructed by the engine for one trusted tenant/provider binding.
// Application adapters can issue requests but cannot implement or manufacture it.
type Connection interface {
    Do(context.Context, ProviderRequest) (ProviderResponse, error)
    miniappConnection() // unexported seal; engine/connector constructs it
}

type ProviderRequest struct {
    Method string
    Path   string // relative to the configured provider origin; absolute URLs are rejected
    Query  url.Values
    Header http.Header // caller-supplied authorization/credential headers are rejected
    Body   []byte
}

type ProviderResponse struct {
    StatusCode int
    Header     http.Header
    Body       []byte // bounded by the connection/deployment policy
}

type CapabilityKind uint8
const (
    CapabilityKindUnspecified CapabilityKind = iota
    CapabilityReadOnly
    CapabilityMutatingEffect
}

type Capability[Request, Response any] interface {
    CapabilityRef
    Call(context.Context, Connection, Request, EffectID) (Response, error)
    Reconcile(context.Context, Connection, Request, EffectID) (Response, Outcome, error)
    Classify(error) Outcome
}

type IdempotencyMode uint8
const (
    IdempotencyUnspecified IdempotencyMode = iota // admission rejects
    NoProviderIdempotency
    ProviderHonorsEffectID
    IdempotencyNotApplicable // required for CapabilityReadOnly
)

type ProviderIdempotency struct {
    Mode      IdempotencyMode
    Scope     string
    Retention IdempotencyRetention
}

type LimitState uint8
const (
    LimitUnspecified LimitState = iota // adapter does not assert a provider limit
    LimitFinite                        // Value/Requests and Per are positive
    LimitNoProviderLimit               // provider contract explicitly documents no such limit
)

type CountLimit struct {
    State LimitState
    Value uint64 // positive only for LimitFinite
}

type RateLimit struct {
    State    LimitState
    Requests uint64        // positive only for LimitFinite
    Per      time.Duration // positive only for LimitFinite
}

type Limits struct {
    Scope         string // stable quota identity derived from trusted connection metadata
    MaxConcurrency CountLimit
    Rate           RateLimit
}

type CapabilityDeclaration struct {
    Name         string
    Kind         CapabilityKind
    RequestType  SchemaID
    ResponseType SchemaID
    Limits       Limits
    Idempotency  ProviderIdempotency // required only for MutatingEffect; NotApplicable for ReadOnly
}
```

Concrete names and types are illustrative; these semantics are binding.

### 11.1 Capability declaration and idempotency

The provider-retention declaration MUST distinguish a finite retention window from a provider guarantee that the key never expires; zero duration MUST NOT ambiguously mean both:

```go
type RetentionKind uint8
const (
    RetentionUnspecified RetentionKind = iota // admission rejects for ProviderHonorsEffectID
    RetentionFinite
    RetentionNeverExpires
    RetentionNotApplicable // required with NoProviderIdempotency or ReadOnly
)

type IdempotencyRetention struct {
    Kind   RetentionKind
    Window time.Duration // positive only for RetentionFinite
}
```

`NoProviderIdempotency` uses a not-applicable retention declaration. `ProviderHonorsEffectID` requires a non-empty key scope and either a positive finite window or an explicit, evidence-backed `RetentionNeverExpires` declaration. `CapabilityReadOnly` requires `IdempotencyNotApplicable` plus `RetentionNotApplicable` and MUST expose only the side-effect-free Read interface. `CapabilityMutatingEffect` MUST use `ProviderHonorsEffectID` or `NoProviderIdempotency`; `IdempotencyNotApplicable` is invalid for it.

Every capability MUST declare:

- Stable capability name, kind, and request/response schema identities.
- For `CapabilityReadOnly`: a side-effect-free `Read` contract, safe repeat semantics, and `IdempotencyNotApplicable`/`RetentionNotApplicable`.
- For `CapabilityMutatingEffect`: `Call`, `Reconcile`, and `Classify` behavior; either `ProviderHonorsEffectID` or `NoProviderIdempotency`; and, if the provider honors EffectID, its key scope and retention semantics. `IdempotencyUnspecified` is rejected.
- Any known provider concurrency/rate limits. Unknown bounds are explicit, not silently treated as unlimited.

If retention is finite, the engine tracks the window conservatively from the earliest possible provider acceptance: no later than the first outbound attempt's start time, not the time the client receives a response or records it locally. Once that conservative window may have elapsed, the engine MUST reconcile through independent evidence or hold; it MUST NOT assume the provider still remembers the key. An adapter may use an earlier anchor if required by the provider's documented semantics, but never a later one without evidence.

`NoProviderIdempotency` does not authorize blind retry. Repeated calls are permitted only after a definitive NotApplied outcome or evidence that establishes safety.

### 11.2 Credential custody and tenant binding

The engine resolves credentials from the trusted tenant's configured connection binding and passes the adapter an opaque tenant-bound `Connection`. `Connection.Do` is the only provider-network transport exposed to an adapter through this contract: it accepts a relative provider path, request metadata, and bounded body, and returns a bounded response. The engine/connector driver pins the destination origin to the configured binding, enforces TLS and request deadlines, injects or applies the configured authentication mechanism, rejects caller-supplied credential/authorization headers, and rejects redirects or path forms that escape the binding. The adapter cannot supply an arbitrary absolute URL or select another tenant/provider origin. Provider-specific SDKs may be used only when backed by this same constrained transport; they MUST NOT create an independent credential or egress path.

- Provider credentials MUST NOT be read by application business handlers from process configuration.
- Credentials MUST NOT be included in operation input, step results, logs, evidence, receipts, or execution inspection.
- An adapter cannot choose a tenant or request another tenant's connection.
- Environment separation uses distinct connector bindings/identities.
- The Connection interface MUST NOT expose raw secret material to business code.
- Static/contract admission records the connection/capability reference, not credential values.

### 11.3 Limits

The adapter declares static limits where known. `Limits.Scope` identifies the quota namespace (for example, provider account, credential, endpoint, or tenant connection) and MUST be derived by the engine from trusted connection metadata, never from operation input. If the adapter asserts either a finite or explicitly absent provider limit, `Scope` MUST be non-empty and resolvable for every tenant binding to the actual provider quota identity. It is part of the capability declaration fingerprint. Deployment policy may impose stricter provider, tenant, environment, or operation limits. The effective limit is the most restrictive applicable bound and is enforced across workers/attempts by one authoritative limiter.

`LimitUnspecified`, `LimitFinite`, and `LimitNoProviderLimit` are distinct. `LimitFinite` requires positive values (and a positive rate window); `LimitNoProviderLimit` requires an evidence-backed provider contract; `LimitUnspecified` makes no claim. Zero MUST NOT ambiguously mean unlimited. Even when the provider documents no limit, deployment policy may impose a finite operational bound. If no safe effective bound is available for a provider that requires one, admission or execution fails closed according to provider policy. Business handlers do not set concurrency or rate knobs.

### 11.4 Per-site capability binding and Uses enforcement

`Uses` is an allowlist, not documentation.

- At every provider Read within Load and every Effect invocation, runtime MUST verify that the capability reference is declared in the operation's `Uses`, resolved for the trusted tenant, and of the correct kind.
- An undeclared or wrong-kind capability call is rejected before any provider request.
- The derived contract pins `load_site → read_capability_name + request_schema + response_schema + capability_declaration_fingerprint` and `effect_site → mutating_capability_name + request_schema + response_schema + capability_declaration_fingerprint`.
- Switching a capability at an existing effect site is a breaking derived-contract change; it requires a compatibility/version decision and safe disposition of in-flight work.
- Static admission SHOULD inspect discoverable Load/Read and Effect call sites and compare them with `Uses`; it is defense-in-depth, not the sole enforcement.
- A dynamic branch that invokes an undeclared capability is rejected at runtime. Conformance tests MUST exercise every known read/effect path and verify allowlist enforcement.
- Unused declared capabilities are allowed only where required by valid branches/trigger variants; otherwise the contract checker SHOULD flag unnecessary authority for least-privilege review. It MUST NOT infer that all declared capabilities will run on every input.

This resolves the completeness question honestly: runtime enforcement is authoritative; static analysis improves early detection but cannot prove every dynamic path.

### 11.5 Effect outcome protocol

Illustrative internal outcome type:

```go
type Outcome uint8
const (
    OutcomeUnspecified Outcome = iota
    OutcomeApplied
    OutcomeNotApplied
    OutcomeUnknown
)
```

Adapter classification distinguishes at least:

- `Applied`: provider evidence establishes the effect succeeded.
- `NotApplied`: provider evidence establishes the effect did not happen.
- `Unknown`: outcome cannot currently be established.

`Unknown` is internal engine/adapter protocol only. Business handlers do not receive it. `Classify(error)` may return `NotApplied` only when the adapter can establish that the mutation did not occur; otherwise it MUST return `Unknown`. `Applied` requires a successful provider response or authoritative reconciliation evidence, not merely the absence of a local error. Call/Retry/Reconcile behavior follows Section 6.4 and existing K5–K8 effect policy. No adapter may label an ambiguous transport failure `NotApplied` without evidence.

---

## 12. Batch Source, Record, and cursor contract

Batch has a typed source contract. The source adapter is registered with the Batch operation, but its credentials/connections are not bound to a tenant at registration time.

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

type SourceConnectionRef interface {
    Name() string
    Declaration() SourceConnectionDeclaration
}

type SourceConnectionDeclaration struct {
    Name   string
    Scopes []string
    Limits Limits
}

type SourceDeclaration struct {
    Name              string
    Schema            SchemaID
    Connections       []SourceConnectionRef
    RecordIdentity    SchemaID
    CursorFormat      SchemaID
    SnapshotSemantics string // must identify the stable-snapshot guarantee
}

type Source[Q, T any] interface {
    Name() string
    Declaration() SourceDeclaration
    Read(context.Context, SourceContext, Q, Cursor) (Page[T], error)
}
```

`SourceContext` is a sealed, engine-created context. It can resolve only the source's declared connection references, each bound to the trusted tenant at execution time:

```go
type SourceContext interface {
    Connection(SourceConnectionRef) (Connection, error)
    BatchLogicalKey() string // trusted engine identity; read-only
    miniappSourceContext() // unexported seal
}
```

No connection is captured from a developer's local environment or selected by tenant ID in application input.

### 12.1 Source declaration

A SourceDeclaration MUST specify:

- Stable source identity/name and schema identity.
- Declared connection references and required scopes/capabilities.
- Record identity semantics and uniqueness scope.
- Cursor schema/format version and canonical encoding.
- Page ordering and replay semantics.
- A stable-snapshot guarantee: repeating `Read` for the same Batch LogicalKey and cursor returns the same ordered record identities, compatible record content, and next-cursor meaning.
- Relevant provider limits and safe retry/read behavior.

The initial empty-cursor read MUST also resolve to the same logical source snapshot for the same Batch LogicalKey after a crash. If the provider cannot supply stable snapshot pagination, the adapter must use an immutable export/snapshot token or materialize a stable source snapshot before Batch processing. A provider operation that creates/mutates such a snapshot is an external effect and must occur through the appropriate effect-safe operation, not be hidden inside `Source.Read`. A shifting live listing that can omit or rewrite records when re-read is inadmissible.

The engine resolves declared connections for the trusted tenant when the Batch runs. A Source cannot use a connection not declared in its SourceDeclaration. Connection credentials are held by the engine.

### 12.2 Record identity

`Record.ID` MUST be non-empty, stable across source re-reads/retries, and unique across the entire source snapshot for the Batch logical run. It MUST NOT be derived from page position alone unless the source guarantees immutable ordering and position identity. Repeated `Record.ID` with a different canonical value fingerprint is a source-contract conflict, not a new record.

The Batch invocation LogicalKey identifies the batch run. `Record.ID` distinguishes items within that run. StepID and EffectID for an item include both identities.

### 12.3 Cursor and progress ownership

- The engine owns cursor persistence, per-record state, and page/record progress.
- The source returns a next cursor; it does not persist the engine's cursor.
- Cursor advancement MUST NOT pass a record/page until all records covered by the advancement have durable terminal outcomes under the engine's record-progress authority.
- Duplicate page reads are permitted and safe due to stable Record.ID.
- The source cursor is bounded, serializable, versioned, and deterministic.
- Batch cursor storage MUST use the existing `minirun.RunBatch`/`CursorStore` authority. This contract does not authorize another cursor store.
- Initial Batch processing is sequential. Any later concurrency change is an engine/runtime policy and must preserve per-record isolation and cursor correctness.

---

## 13. Triggers and inbound verification

Job, Batch, and Flow may be started by an authorized Start, schedule, webhook, or other explicitly registered trusted ingress. Triggers attach to exactly one operation as described in Section 3.4.

### 13.1 Schedule triggers

- The engine owns scheduling, timer persistence, delivery, missed-run handling, and recovery.
- Each schedule occurrence maps to a deterministic LogicalKey derived from schedule identity and scheduled occurrence (including timezone-normalized occurrence identity), or an explicit business key function.
- Duplicate scheduler delivery converges on the same logical operation.
- Timezone, daylight-saving, catch-up, and overlap semantics are part of the trigger contract; queue polling cadence is engine policy.
- Schedule input/occurrence identity is canonical and persisted; process wall-clock at worker execution is not used as the occurrence key.

### 13.2 Webhook triggers

- Provider signature verification is mandatory where the provider supports signed delivery; otherwise use a scoped authenticated delivery token or equivalent approved mechanism.
- Verification credentials are engine-managed and tenant-bound.
- Provider event identity maps to the operation LogicalKey; duplicate event deliveries converge.
- Tenant identity is resolved from the trusted webhook binding, never from a payload tenant field.
- The principal is a configured non-user webhook/system principal with only the operation's declared authority.
- Replay, invalid signature, expired timestamp, unknown tenant/binding, malformed event identity, and unsupported schema are rejected before business handler execution.
- Trigger decoding and event-to-input mapping are versioned contract components; changing their meaning is an async compatibility change.

### 13.3 Ingress authority

Every ingress path—HTTP, schedule, webhook, Start, signal delivery, operator action, and redrive—MUST establish trusted tenant and principal/system-principal context before operation lookup or mutation. Payload tenant IDs and caller-supplied principal IDs are never authoritative.

---

## 14. Async contract compatibility and versioning

In-flight B/C/D work is durable and MUST NOT be silently reinterpreted by deployment. The compatibility model differs by class lifetime.

### 14.1 Version requirements

- Query and Command do not require an async Version.
- Job and Batch require positive `Spec.Version`, used as a compatibility-contract revision. It is not an immutable per-execution handler pin.
- Flow requires positive immutable semantic Version and is pinned to that handler/version contract for its lifetime unless explicitly migrated under authorized policy.

### 14.2 Derived contract

`miniapp contract --check` or its equivalent derives and compares, without requiring a hand-maintained duplicate schema list:

- operation name, class, Permission, and canonical input schema;
- LogicalKey and Aggregate derivation contract;
- async Version and input/result serialization identities;
- `Site` set, deterministic site derivation, site order/branch structure where statically knowable; `wait_site → signal_name`, `sleep_site → timer semantics`, and each read/effect capability binding;
- verb type and recorded result schema per site;
- effect-site-to-capability mapping, request/response schema, provider declaration fingerprint, and `Uses` allowlist;
- signal names, payload schemas, permissions, authorization policy identity/version, delivery mode, expiry, approval subject binding, and each `wait_site → signal_name` mapping;
- Batch source identity, connection declaration, record identity, cursor schema/format, and page semantics;
- trigger attachment, authentication/verifier binding, event identity mapping, and input decoder schema;
- Flow timer/wait/effect sites and pinned replay version.

The derived contract is canonical and fingerprinted. The checker MUST identify additive, breaking, and operationally unsafe changes. A developer cannot bypass a contract incompatibility by keeping the same numeric Version while changing the derived contract.

### 14.3 Job/Batch compatibility

Job/Batch work is bounded and may use the currently deployed handler only when the old persisted input/step/source contract remains compatible.

- Additive change is compatible only if old payloads/cursors remain decodable and preserve meaning under deterministic defaults.
- Breaking input, step-result, effect-site binding, source, or cursor change requires Version change and a pre-deployment disposition.
- A Version bump alone does not make old data safe.
- Before deploying a breaking change, affected work must be drained, explicitly migrated, or held/dispositioned under authorized release policy.
- In-flight B/C work is not silently sent to an incompatible handler.

### 14.4 Flow compatibility and immutable pinning

Flow Version binds the execution to its immutable semantic handler contract.

- A Version cannot be reused with a different derived contract fingerprint.
- The registry must retain the `(operation, version, fingerprint)` handler mapping while executions depend on it.
- A new Flow Version does not change existing executions.
- An unavailable pinned handler causes hold/diagnostic, never fallback to latest.
- Explicit migration between versions requires an authorized migration procedure with proof that durable site history, signals, timers, effects, and input semantics remain sound.

---

## 15. Operator surface — outside business code

A minimal business API still requires a complete operations model. Operator functions are engine/control-plane actions, not additional handler verbs.

| Action | Purpose | Required safety |
|---|---|---|
| `Explain` | Read-only execution/effect/step/signal/timer explanation | Tenant/role scoped; shows provenance, identity, pinned version, current authority, and last progress |
| `ListHeld` | Find held/unresolved work | Tenant/role scoped; no implicit mutation |
| `Resolve` | Resolve an ambiguous effect with evidence | Explicit authority, evidence reference, actor attribution, immutable audit record; cannot fabricate proof |
| `Redrive` | Re-enter eligible work | Reuses LogicalKey, StepID, EffectID; checks authorization and safety; cannot bypass UNKNOWN |
| `Cancel` | Cancel eligible execution | Engine lifecycle semantics; cannot erase confirmed external effects or committed business writes |
| `ContractCheck` | Compare declarations with in-flight work | Read-only validation |
| `ContractDiff` | Explain derived contract change | Identifies breaking/additive changes and affected work |

An operator cannot mark an effect Applied or NotApplied without the required evidence. Insufficient evidence leaves it held. Redrive cannot manufacture a new EffectID to evade an unresolved outcome.

Operator authorization is separate from business operation Permission. Every operator action is tenant-scoped, role-scoped, attributed, and audited.

---

## 16. Authorization model, including revocation

Authorization is not only an ingress check. It is re-evaluated at each boundary where a new mutation is about to occur.

### 16.1 Operation ingress

Before a Query, Command, Job, Batch, or Flow begins, the engine authenticates the caller/trigger and checks the operation's declared Permission under the trusted tenant. The engine records the initiating principal or configured system principal as execution authority provenance.

### 16.2 Start and signal delivery

Every Start independently checks the caller's authority to initiate the callee. Signal delivery checks the delivery principal's Permission and Authorize policy; approval-specific restrictions are additional checks.

### 16.3 Effect execution and permission revocation

Before every **new mutating provider Call attempt**, the engine re-evaluates the operation Permission for the execution's recorded initiating authority (user or configured system principal) against current authorization state.

- If permission has been revoked before the attempt is authorized/claimed, no new provider Call is issued.
- Authorization and creation of the effect-attempt claim must have a defined transaction/linearization point. If the attempt is durably authorized before a later revocation commits, that already-authorized in-flight attempt may complete; the engine cannot recall a remote request already issued.
- After revocation, no subsequent mutating retry is issued unless authority is restored or a separately authorized operator/system policy explicitly permits it.
- Non-mutating reconciliation needed to establish the outcome of an already-issued attempt may continue under the engine's narrowly scoped system authority. Reconciliation MUST NOT create a new provider mutation.
- Confirmed effects and committed business writes are immutable history; revocation does not roll them back.
- This contract's revocation gate is specifically authoritative for new external Effect attempts. It does not retroactively cancel already-authorized execution or undo committed Tx sites. Any requirement to re-authorize each business SQL mutation is enforced separately through the transaction's current authorization policy, restricted role, and RLS; it must not be inferred from the Effect rule.
- A revoked execution is paused/held with an explainable authorization reason, not mislabeled as a provider failure.

System-triggered work uses a configured system principal bound to that trigger/tenant/operation. An application payload cannot nominate a system principal.

### 16.4 Authorization conformance

Tests MUST prove that revocation before an Effect attempt prevents the call; a previously authorized in-flight call may complete but cannot be retried after revocation; reconciliation may establish the existing outcome without issuing a mutation; and restoring permission permits only policy-allowed continuation under the same stable EffectID.

---

## 17. Class A execution bound and external-effect decision

### 17.1 Finite transaction policy

Every Class A Query/Command MUST execute under a finite engine-enforced transaction deadline.

- The platform defines and publishes a named finite non-zero default Class A transaction bound (`ClassATransactionMaxDuration`) in its runtime policy profile.
- Deployment policy may override the default only within a finite platform maximum. A deployment may shorten the bound; it may not disable it, set it to infinity, or use a zero/unbounded sentinel.
- The effective bound is part of runtime policy and is visible in diagnostics/Explain; it is not duplicated in each operation's Spec.
- Admission/runtime startup fails closed if no valid finite bound is available.
- The engine enforces the bound through request context, database statement/lock/idle-transaction controls, cancellation, rollback/connection disposal, and bounded cleanup appropriate to the driver.
- A transaction timeout is not proof of rollback if commit may have been sent. Command outcomes are reconciled using the stable LogicalKey and atomic command-result record.

No exact duration is hard-coded in this API document. The platform's policy definition MUST publish the concrete default and maximum before the first implementation is accepted. This avoids both an unbounded contract and a fabricated timeout value without runtime evidence.

### 17.2 Explicit architectural decision: no Class A external effects

Class A external capability access is deliberately prohibited, including synchronous provider reads or mutations hidden inside an adapter or callback. `Reader`/`Writer` expose only the application PostgreSQL transaction.

The product-visible consequence is explicit: a feature requiring a provider-backed mutation MUST be modeled as:

1. Class A Command validates/records the request.
2. The Command atomically `Start`s a Job/Flow (or other appropriate async operation).
3. The caller receives an accepted/pending handle or business status.
4. Provider reads occur through `Load`/ReadCapability; provider mutations occur through `Effect` under engine safety.
5. Completion is surfaced through local Query, signal, notification, or another declared continuation.

The API intentionally does not support a synchronous HTTP request that waits for an external provider mutation to complete before returning a final provider-backed result. This is a deliberate safety/latency tradeoff, not an omission to be repaired by adding `Effect` to `Writer`.

---

## 18. Security model and enforcement limits

### 18.1 Engine-enforced properties

The engine MUST enforce:

- trusted tenant and principal establishment;
- operation Permission at ingress;
- current execution authority at new mutating Effect attempts;
- signal authentication, permission, policy, expiry, and consumption rules;
- typed/sealed context capabilities;
- Class A provider/network capability prohibition;
- runtime `Uses` capability allowlist;
- tenant-bound capability and source connections;
- stable identity and input-conflict checks;
- atomic Start/Deliver transaction composition;
- effect retries/reconciliation/held semantics;
- execution ownership/fencing through existing authorities;
- async contract compatibility and Flow version pinning.

### 18.2 Limits of Go and static admission

Go does not sandbox arbitrary application code. An application can attempt to bypass the facade with raw HTTP clients, another database driver, filesystem access, process configuration, unmanaged goroutines, or hidden closure side effects.

The system combines:

- sealed typed contexts;
- static admission checks for detectable forbidden operations and nondeterministic sites;
- runtime capability allowlists;
- restricted database roles and RLS;
- controlled dependency injection and tenant-bound connections;
- network/deployment controls;
- artifact provenance, review, and conformance tests.

The contract MUST distinguish hard enforcement from lint/review. Static analysis is not represented as a complete sandbox. `ctx.DB()` is a deliberate SQL escape hatch inside an engine-controlled transaction; its authority is constrained by database roles, RLS, and transaction-local tenant context.

### 18.3 Static checker scope

The admission checker SHOULD detect at least:

- direct `time.Now`, `time.Since`, random UUID/entropy calls in replay-relevant handler paths;
- unstable site expressions or site values derived from mutable/untrusted execution state;
- direct HTTP/network I/O outside `Load`/ReadCapability and direct mutation outside `Effect`;
- unmanaged goroutine/timer use in durable handlers;
- capability references absent from Uses where statically discoverable;
- effect-site capability changes;
- non-sealed context construction attempts;
- migration/schema bootstrap hidden inside application registration.

Undetectable dynamic behavior remains subject to runtime guards, review, and conformance. No check is advertised as stronger than it is.

---

## 19. Error and outcome model

Business handlers receive only outcomes they can safely interpret:

- declared successful result;
- definite business/validation/authorization error, including wrong operation class or signal/Flow binding;
- definite external effect failure after engine retry policy reaches a terminal known outcome;
- declared business result such as `ErrExpired`;
- cancellation/terminal operation error where the class contract exposes it.

Business handlers MUST NOT receive or manage:

- unresolved `UNKNOWN` provider outcome;
- lease ownership or fencing generation;
- provider attempt states or retry counters;
- reconciliation polling state;
- queue delivery attempts;
- Batch cursor/journal state;
- signal persistence/consumption internals;
- internal held-state mutation APIs.

An unresolved outcome suspends/holds engine progress and is visible to authorized operators through Explain/ListHeld. It is not converted to `Failed` just to simplify a Go return type.

---

## 20. Required conformance and adversarial test contract

The API is not accepted because examples compile. The engine MUST demonstrate the guarantees below using the real PostgreSQL and existing Kernel/T1 authorities. Tests that time out before reaching their assertion are UNPROVEN, not passing. Recovery tests must kill and restart independent processes/runtimes, not merely replay an in-memory fake.

### 20.1 Identity and ingress convergence

1. Concurrent Starts for the same callee operation/LogicalKey from different ingress paths produce one logical execution.
2. Each caller's Start authority is independently checked and attributed.
3. Same key/same canonical input converges; same key/conflicting input is rejected.
4. Canonical fingerprints are stable across process/runtime instances and reject encoding ambiguity.
5. Each effect site produces at most one confirmed logical effect.
6. Redrive after ambiguous outcome reuses EffectID and reconciles.
7. Fencing/owner/attempt changes do not change EffectID or StepID.
8. A genuinely new LogicalKey produces a distinct logical operation.

### 20.2 Signal and approval matrix

For each signal declaration, prove all cases in Section 10.8, including authorization, expiry, content changes, delivery-before-Wait durability, repeat ordering, duplicate delivery, and crash-safe consumption.

For Approval specifically, race a subject mutation against delivery and prove the result is linearizable: either the old revision is approved before the mutation commits, or the changed revision causes rejection; there is no approval of content that was never shown.

### 20.3 Task/Item re-entry

1. Kill a Job process between every pair of step sites; restart an independent runtime.
2. Kill a Batch item process between every pair of step sites; restart an independent runtime.
3. Completed Tx write+marker is not repeated; recorded result is returned.
4. Uncommitted/known rollback Tx has no marker and can re-execute.
5. Ambiguous Tx commit is reconciled before retry.
6. Effect uses stable EffectID; no duplicate confirmed effect.
7. Terminal definite failure replays as the same recorded failure; no implicit budget reset.
8. Oversized/non-serializable step results are rejected.

### 20.4 Flow crash/replay/re-entry

The suite MUST kill the Flow process between every relevant pair of verb sites, then restart an independent runtime and verify:

- Tx→Effect: committed business state and completion result are not duplicated; Effect uses the same identity.
- Effect→next site: confirmed result is replayed, not reissued.
- ambiguous Effect→restart: reconciliation/hold resumes; no blind resend.
- Effect definite failure→restart: terminal recorded failure replays, or K7 retry continues only when still within the original policy budget.
- Wait entry→delivery→restart: pending/accepted signal survives and consumes exactly once.
- Deliver-before-Wait→restart→Wait: buffered event is not lost.
- completed Wait→replay with another pending repeat event: original Wait returns the same consumed event.
- duplicate wakeups: one durable continuation/result, no lost or double-consumed signal.
- Sleep scheduled→restart before due: same timer/due time is observed; no duplicate timer.
- Sleep after due→restart: returns completed exactly once.
- Flow never becomes driverless after any crash point; it either resumes, completes, or is explicitly held with reason.

### 20.5 Replay determinism and site-sequence test

Execute/replay the same logical Flow and compare the observed durable site sequence with persisted history. Tests MUST prove:

- identical input and recorded step results produce the same site/verb sequence;
- nondeterministic site generation is rejected by static admission where detectable;
- a changed branch/site order/verb/schema is detected as replay divergence;
- replay divergence fails closed and does not perform a new external mutation;
- a legitimate semantic change requires a new pinned Flow Version.

### 20.6 Batch Source/cursor

- Source connections resolve for the executing tenant, never registration tenant or payload tenant.
- Tenant A cannot read Tenant B's source connection/data.
- Duplicate page read does not duplicate record outcomes.
- Record IDs remain stable across re-read and restart.
- Cursor cannot advance past non-terminal record outcomes.
- Cursor/source format mutation is detected by ContractCheck.
- Per-record StepID/EffectID is stable for same batch+record and distinct across records.

### 20.7 Async compatibility and Flow pinning

- Safe additive input changes are accepted.
- Breaking Job/Batch input, step, effect binding, source, or cursor changes are rejected unless Version/disposition rules are satisfied.
- In-flight B/C work drains, migrates, or holds; it is never silently reinterpreted.
- Same Flow Version with changed fingerprint is rejected.
- New Flow deployment does not retarget old execution.
- Missing pinned handler is held, never routed to latest.

### 20.8 Capability, provider, and credential custody

- undeclared or wrong-kind provider Read/Effect invocation is refused before provider call;
- Load read site or Effect site cannot switch capabilities without compatibility failure;
- tenant-specific connections never cross tenants;
- credential values never enter app input, logs, steps, evidence, operator explanations, or receipts;
- provider limits are enforced across workers;
- finite idempotency retention expiry leads to independent reconcile or hold;
- Unknown never becomes definite failure without evidence;
- revoked Permission blocks new mutating attempts according to Section 16.

### 20.9 Tenant isolation through every ingress

Generate the same isolation suite across:

- authenticated HTTP Query/Command;
- schedule triggers;
- webhook triggers;
- Start from another operation;
- user and external signal delivery;
- operator Explain/ListHeld/Resolve/Redrive/Cancel;
- Batch source connection resolution;
- Flow replay/recovery.

Tenant A MUST NOT read, mutate, start, signal, resolve, redrive, or inspect Tenant B's work through any ingress or operator path. Payload-supplied tenant/principal fields MUST NOT change the trusted binding.

### 20.10 Aggregate serialization

- Two different operations with the same trusted tenant and Aggregate Type/ID serialize their Tx write boundaries.
- Different tenant, Type, or ID values do not contend except for conservative hash collisions (which may reduce concurrency but MUST NOT break isolation).
- Locks release automatically on commit, rollback, crash, and cancellation.
- A Flow does not retain an aggregate lock while waiting or sleeping; it reacquires for its next Tx.
- An external Effect is not represented as serialized by the PostgreSQL transaction lock.

### 20.11 Class A boundary and finite bound

- Query cannot mutate and Class A cannot use provider ReadCapability, Effect, Wait, or Sleep through typed contexts; `Uses` is empty.
- An attempted hidden synchronous external call is detected where statically/runtime observable and is excluded by admission/deployment/network policy where enforceable; the contract does not claim Go is a sandbox.
- Missing/invalid/unbounded transaction policy is rejected.
- Timeout before commit, timeout during ambiguous commit, rollback, and independent reconciliation are tested.
- A duplicate Command after lost commit response returns the recorded result without repeating the business mutation.

### 20.12 Authorization and revocation

- Permission is required at ingress.
- Revocation before a new Effect attempt prevents that provider call.
- Attempt authorization linearized before revocation may complete, but no later retry is issued after revocation.
- Reconciliation may continue without issuing a new mutation.
- Confirmed effects remain immutable.
- Permission restoration permits only safe continuation using the same EffectID.

### 20.13 Capability allowlist, sites, and determinism

- Static checker rejects detectable `time.Now`, random site, map-order, raw HTTP mutation, and unsupported goroutine/timer patterns.
- Runtime enforces Uses even when static analysis cannot resolve a dynamic path.
- `SiteFor` canonicalization is stable across processes and rejects empty/unstable keys.
- Different site-to-capability mapping fails ContractCheck.
- `LoadReader.Now` and `NewID` return identical recorded values on replay and new values only at distinct sites.

---

## 21. Maximal-engine acceptance test

| Concern | Responsible party |
|---|---|
| Authenticate requests and external ingress | Engine |
| Establish trusted tenant/principal/system principal | Engine |
| Authorize operation ingress and new effect attempts | Engine, using Permission and current policy |
| Authorize signal delivery and approval subject | Engine, using declared policy/binding |
| Start and commit Class A transaction | Engine |
| Determine business sameness | Developer supplies LogicalKey |
| Canonicalize input and reject key conflicts | Engine |
| Persist logical idempotency/result | Engine |
| Generate/preserve EffectID and StepID | Engine |
| Serialize aggregate | Engine, using typed Aggregate |
| Control execution ownership/fencing | Existing engine/Kernel authority |
| Schedule and deliver Jobs | River + engine runtime, no competing scheduler |
| Persist Batch cursor and record progress | Existing Batch authority |
| Make Task/Item re-entry safe | Engine over approved durable authority |
| Replay/restore Flows | Existing PostgreSQL-native durable engine path |
| Manage signal persistence, pending delivery, and timers | Existing durable engine authority |
| Retry/reconcile/hold provider effects | Engine + capability adapter + existing K5–K8 authority |
| Resolve tenant credentials/connections | Engine |
| Enforce provider/tenant limits | Engine, using declarations + deployment policy |
| Enforce async compatibility/version pin | Admission/runtime registry |
| Enforce site-to-capability binding | Admission + runtime |
| Provide operator visibility/intervention | Authorized engine control surface |
| Prove conformance | Engine/evalkit and real integration suites |
| Define pricing, eligibility, approval limits, business outcomes | Developer |
| Implement provider/source-specific behavior | Adapter/source author |
| Define stable business identity | Developer |

---

## 22. What remains outside the business-facing API

| Not exposed per operation | Engine/runtime/operator responsibility |
|---|---|
| Retry counts and backoff | Existing class-specific retry policy (including K7) |
| Lease duration/renewal/fencing | Existing ownership authority |
| Worker/queue configuration | River/runtime policy |
| Database pools/connections | Runtime and trusted tenant connection layer |
| Workflow journal/checkpoints | Existing PostgreSQL-native durable execution authority |
| Effect ledger/reconciliation states | Existing Kernel K5–K8/T1 authorities |
| Batch cursor persistence | Existing `minirun.RunBatch`/`CursorStore` |
| Signal persistence/timers | Existing Class D durable authority |
| Tenant/principal setters | Trusted identity layer; no public setter |
| Provider credentials | Engine-managed tenant connections |
| Provider limit tuning per handler | Capability declaration + deployment policy |
| Class A transaction duration per operation | Finite platform/deployment policy |
| Telemetry setup/shutdown | Runtime/observe layer |
| Migration bootstrap | Release/runtime tooling |
| Operator resolution/redrive | Separate authorized operator surface |
| Contract derivation and conformance implementation | Admission tooling/evalkit |

---

## 23. Explicit architectural decisions and tradeoffs

### 23.1 Class A is database-only

This is a deliberate narrowing from any earlier interpretation that a synchronous Command might directly invoke a provider. The decision is final for this target contract: Class A handlers have no provider/network capability access, including read-only provider calls. A provider-backed read or mutation is performed through an asynchronous class and surfaced after completion. This trades synchronous final-response UX for bounded request latency, durable recovery, and a single engine-owned provider lifecycle.

### 23.2 `Load` is a replay snapshot

A completed Load site never refreshes on replay. This is required for deterministic control flow. Business logic needing a later view creates a new logical site/decision point, rather than making one site mean “fresh whenever retried.”

### 23.3 B/C step safety does not imply a new workflow engine

B/C receive stable per-step re-entry semantics, but no Wait/Sleep, no unbounded suspension, and no immutable handler pin per execution. Their compatibility is checked and breaking changes require drain/migrate/hold. Their delivery and retry authorities remain bounded and class-specific.

### 23.4 Unknown is an engine/operator state

Business code does not manage unknown provider outcomes. This does not remove the need to reconcile; it places reconciliation and evidence at the engine/operator layer.

### 23.5 No sandbox claim

The small API and sealed contexts reduce accidental misuse; they do not sandbox arbitrary Go. Defense-in-depth remains mandatory.

---

## 24. Frozen architecture boundaries and implementation gates

This document defines target semantics. It does not authorize changes to the implementation authorities.

### 24.1 Frozen boundaries

- No new Kernel primitive or K1–K8 contract change.
- No T1 catalogue expansion.
- No second scheduler, lease authority, effect ledger, idempotency authority, workflow engine, continuation/outbox authority, or cursor store.
- River remains delivery for applicable B work and relevant batch/task delivery; it does not become effect-safety authority.
- `minirun.RunBatch`/`CursorStore` remain Batch cursor authorities.
- Existing K5–K8 and `minirun` remain effect/replay safety authorities according to their contracts.
- Class D remains on the existing PostgreSQL-native durable execution path.
- `Start`/`Deliver` must use existing transactional continuation authority.
- Credentials remain engine-resolved and tenant-bound.

### 24.2 Step-result authority gate (SG-1)

The v3 contract requires stable StepID and recorded step results for B/C, plus durable verb-site history for D. This is a semantic requirement, not permission to create a second journal.

Before implementing B/C step journaling, the implementation design MUST identify how the StepID/result records are represented by the existing approved authorities. A K6-composed per-step claim/result in the canonical `kernel/pgstore` path is a candidate only if its atomicity, result persistence, and replay semantics are proven. If the implementation requires a new Kernel primitive, new T1 package, independent journal/table authority, or parallel claim system, STOP and request an explicit architecture decision/ADR. Do not silently add it because the public API requires the behavior.

### 24.3 OD-1 — Class D verb-site replay history

A concrete replay host/history mechanism must be identified in the existing PostgreSQL-native Class D path. It must preserve site order, result schemas, replay version, and failure/divergence state. The contract must not pretend ordinary function re-execution alone provides durable replay history.

OD-1 requires a named ADR/design decision and proof against actual T1/Kernel interfaces before Class D facade implementation.

### 24.4 OD-2 — Durable transaction participation

`Tx` requires the business mutation and durable step completion marker to commit atomically in one PostgreSQL transaction. The actual durable store/engine path must participate in that transaction or have another explicitly proven design that preserves the same atomicity.

No claim of cross-store atomicity is permitted. OD-2 requires a named ADR/design decision and proof against actual T1/Kernel transaction interfaces before Class D facade implementation. If the only available option is non-atomic dual-write without a complete recovery/reconciliation proof, the implementation is blocked.

### 24.5 No facade-over-claim rule

The application facade MUST expose only guarantees the underlying implementation can prove. A wrapper, interface, or method name cannot make a missing kernel/store property true. If SG-1, OD-1, or OD-2 cannot be satisfied within frozen boundaries, the corresponding class implementation stops for an owner architecture decision; the contract is not weakened silently.

### 24.6 Migration and release ownership

Schema migration/bootstrap belongs to release/runtime tooling, not `miniapp.New` or operation registration. The Application API may expose derived schema/contract compatibility information, but it does not own migrations or production migration authority.

---

## 25. Contract-level dependency order

This is the dependency order of the target contract, not an implementation work plan:

1. **Class A:** Query/Command typed contexts, logical identity, transaction bound, authorization, and atomic command result/continuation.
2. **Class B:** Job identity/version, effect safety, and approved step-result authority (SG-1).
3. **Class C:** Batch Source/Record/cursor contract over existing `minirun` authority, plus per-item re-entry proof.
4. **Class D:** only after SG-1/OD-1/OD-2 mappings are resolved against frozen authorities; then Flow replay, signals, approvals, timers, immutable version routing, and crash recovery.
5. **Operator surface:** Explain, ListHeld, Resolve, Redrive, Cancel, ContractCheck, ContractDiff using the same authorities and audit trail.

No stage authorizes expansion of the Kernel/T1 catalogue or a second execution authority.

---

## 26. Final design rules

1. The developer declares business intent; the engine owns mechanics.
2. Four execution classes use five registration forms; Query and Command have distinct capability contexts.
3. Every mutating/asynchronous logical operation has a stable business LogicalKey; only an explicitly marked read-only Query may be unkeyed.
4. EffectID and StepID are derived from canonical tenant/operation/business/site identity, never transient execution/owner/attempt identity.
5. Canonical input fingerprints reject same-key/conflicting-input requests.
6. Every durable site is stable, deterministic, versioned, and included in the derived contract.
7. Load is a recorded snapshot; fresh decisions require a new site/decision point.
8. Tx commits the business write and step completion marker atomically; ambiguous commit is reconciled, never assumed rolled back.
9. Effect uses a declared capability and stable EffectID; K7 governs safe retry; Unknown is reconciled or held, never blindly retried or exposed to business code.
10. Wait and Sleep have explicit stable-site replay semantics; completed Wait returns the same event; Sleep never resets or duplicates its timer.
11. Every signal is declared, authenticated, authorized, deduplicated, and expiring or explicitly non-expiring.
12. Approval is one-shot, requester-excluding, and revalidates subject identity/revision/content at delivery under transaction-safe concurrency control.
13. Every Job/Batch item step has engine-owned atomic re-entry semantics; this does not turn B/C into Class D.
14. Batch records have stable source IDs; source connections are resolved per trusted tenant; cursor authority remains existing `minirun`/`CursorStore`.
15. Start/Deliver are transaction-bound; Run composes them inside Tx; accepted pre-Wait deliveries are durable.
16. Authorization is checked at ingress and before every new external mutation attempt; revocation prevents later attempts but cannot recall an already-issued request.
17. Class A transactions always have a finite engine-enforced bound; Class A external effects are deliberately prohibited.
18. Flow replay follows the pinned handler version and exact durable site history; divergence fails closed.
19. The derived contract pins effect-site-to-capability mapping, signal/trigger/source schemas, and compatibility identities.
20. Operator recovery is authorized, attributed, evidence-backed, and separate from business code.
21. Go types and static checks are not a sandbox; database roles, RLS, connection custody, runtime checks, and deployment controls remain mandatory.
22. No implementation may add a second authority or cross a frozen Kernel/T1 boundary to make the facade convenient.

**The target is a small developer API backed by a strong engine—not a small API that leaves correctness and recovery work to the application.**

---

## 27. Status and approval boundary

This v3 is the consolidated target API contract/specification. It resolves the contract-level ambiguities identified by the v2 reviews and makes the acceptance obligations explicit.

It is **not** an implementation plan, a claim that all required mechanisms already exist, or authorization to implement. The next step—when separately requested—is to have a coding agent inspect the actual repository, T1 and Kernel interfaces, and produce an implementation plan that maps every v3 contract requirement to existing authorities, implementation gaps, tests, and explicit SG-1/OD-1/OD-2 decisions.

No implementation plan should begin by assuming that a required API method proves its underlying guarantee exists. The plan must reconcile the contract against the real interfaces and stop where frozen boundaries prevent a sound mapping.
