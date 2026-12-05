## prompt

think harder, design the minimal interface now based on 4 app class categories per above, you have to abstract away all the complexity and plumbing behind architectural decisions above, the principle is to maximize the mechanics of the framework to an engine (maximal engine) where the optimal design is minimal interface (API)

which of the two would you pick and why


## answer

# **My pick:&#x20;**`interface_claude.md`**&#x20;— with a substantial simplification**

I would use **Claude's design as the foundation**, not Z's. Claude makes better architectural choices at the points where the framework must guarantee correctness, while Z has a cleaner presentation of the four classes.

But I would not implement either document verbatim. I would take Claude's safety model, retain Z's insistence on a tiny, unified API, and remove options that expose infrastructure mechanics to application developers.

The principle I would enforce is:

> **The developer declares business intent. The engine determines how that intent executes, persists, recovers, and proves itself.**

This is the distinction between a framework that gives developers convenient plumbing and an engine that makes most plumbing inaccessible.

## **1. Why Claude wins**

The difference becomes clear when we test the proposals against the four execution classes and the existing architectural guarantees.

| Design question                | Claude                                          | Z                                              | My decision                |
| ------------------------------ | ----------------------------------------------- | ---------------------------------------------- | -------------------------- |
| Class A read/write distinction | Separate `Query` and `Command`                  | One `Sync` with a side-effect mode             | Claude                     |
| Class A external effects       | Prohibited                                      | `CtxSync` exposes `Effect`                     | Claude                     |
| Class B                        | `Job`                                           | `Tick`                                         | Claude                     |
| Class C                        | Dedicated `Batch`                               | `Batch`, described as B→C                      | Claude                     |
| Class D persistence            | Explicit durable `Load` and `Tx` boundaries     | Direct app DB calls between durable boundaries | Claude                     |
| External effects               | Typed capabilities with reconciliation          | Arbitrary callback passed to `Effect`          | Claude                     |
| Unknown outcomes               | Engine-owned reconciliation                     | Exposed to business code as a tri-state result | Claude                     |
| Continuation atomicity         | Transaction-bound `Enqueue`, `Start`, `Deliver` | Engine-managed durable resolution              | Both have the right intent |
| API presentation               | More symbols and concepts                       | More compact four-verb presentation            | Z                          |

The most important issue is that **Z's smaller API is not necessarily a more powerful engine**.

### **Three problems in Z that I would not accept**

**1. Class A can perform external effects.**

Z gives `CtxSync`, `CtxTick` and `CtxBatch` access to `Effect`. That means a synchronous Class A operation can perform an external mutation. But Class A should be a synchronous Go/PostgreSQL operation. An external effect should be handed off to an independently recoverable execution.

Otherwise, a timeout can leave the application unable to establish whether a remote mutation happened. This is exactly the uncertainty the engine is supposed to absorb.&#x20;

interface_z.md

interface_z.md



**2. Unknown is still the developer's problem.**

Z makes `Unknown` a value that the application must branch on. Preventing the developer from casting it to `Failed` is useful, but the application still has to understand and manage a piece of execution plumbing.

Claude's approach is stronger: the engine classifies, reconciles and parks an unresolved effect. The business function receives a confirmed result or a definite failure. It does not need to implement the recovery state machine.&#x20;

interface_claude.md

interface_z.md



**3. Class D still relies too heavily on developer discipline.**

Z has ordinary application database writes directly in the workflow function. Since the function can replay from the beginning, those writes must be made replay-safe by the developer.

Claude's `Tx` boundary is better: business data changes happen in a transaction that the engine coordinates with the durable execution checkpoint. That is much closer to the maximal-engine goal.&#x20;

interface_z.md

interface_claude.md



There are other problems: Z exposes retry counts, leases, timeouts, concurrency budgets and batch limits in its public specifications. Those are mostly execution policies. Also, Go cannot dynamically select a different handler parameter type merely because a runtime `SyncSpec` says `ReadOnly`. Separate registration forms give us actual compile-time capability boundaries.

Claude's design is stronger here, even though its API needs pruning.

## **2. The interface I would standardize**

There are **four execution classes and five registration forms**. The fifth form is not a fifth class: Class A has two distinct capabilities, read and write.

## **The four-class application model**

**A — Synchronous**

Query / Command

A request executes within a bounded PostgreSQL transaction. No external effects. A command can atomically start background work.

**B — Background job**

Job

One independently retryable task. River delivers it; the engine owns execution safety and recovery.

**C — Batch**

Batch

A durable, resumable stream of records with per-record identity, progress and bounded concurrency.

**D — Durable workflow**

Flow

A long-running execution with durable steps, external effects, waits, signals, timers, cancellation and versioned recovery.

The registration API:

```
app := miniapp.New("mom-n-pop", miniapp.Schema(migrations))

// A — synchronous read
lead := miniapp.Query(app, "lead.get",
    miniapp.Spec[LeadQuery]{
        Permission: "lead.read",
    },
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

// B — one independently retryable background job
followup := miniapp.Job(app, "followup.send",
    miniapp.Spec[Followup]{
        Permission: "followup.execute",
        Uses:       []miniapp.Capability{mailer},
    },
    func(ctx miniapp.Task, in Followup) error {
        _, err := miniapp.Effect(ctx, "send", mailer, in)
        return err
    },
)

// C — durable batch
imports := miniapp.Batch(app, "contacts.import",
    miniapp.Spec[ImportRequest]{
        Permission: "contacts.import",
    },
    contactSource{},
    func(ctx miniapp.Item, item miniapp.Record[Contact]) error {
        _, err := miniapp.Tx(ctx, "upsert", func(w miniapp.Writer) error {
            return contacts.Upsert(w.DB(), item.Value)
        })
        return err
    },
)

// D — durable multi-step workflow
approval := miniapp.Flow(app, "estimate.approve",
    miniapp.Spec[ApproveRequest]{
        Permission: "estimate.approve",
        LogicalKey: func(in ApproveRequest) string {
            return "estimate:" + in.EstimateID
        },
        KeyedBy: func(in ApproveRequest) string {
            return in.EstimateID
        },
        Uses:    []miniapp.Capability{billing},
        Version: 1,
    },
    func(ctx miniapp.Run, in ApproveRequest) (Issued, error) {
        // Business logic and durable boundaries.
        // The engine owns replay, waiting, effects and recovery.
        return approveEstimate(ctx, in)
    },
)

miniapp.Run(app)
```

This is illustrative Go, not a claim that these signatures are already implemented or directly compatible with the existing T1 interfaces.

### **The public declaration**

I would keep one specification type, but cut it down:

```
type Spec[I any] struct {
    Permission string

    LogicalKey func(I) string  // business sameness
    KeyedBy    func(I) string  // optional aggregate serialization

    Uses    []Capability       // external capabilities allowed
    Version int                // Class D only
}
```

Each field represents something the engine genuinely cannot infer:

- `Permission`: the business authorization requirement.
- `LogicalKey`: when two invocations represent the same logical business operation.
- `KeyedBy`: when operations on a business aggregate must be serialized.
- `Uses`: which external capabilities this operation is allowed to invoke.
- `Version`: the version of a durable workflow's semantics.

Importantly, `LogicalKey` is not an idempotency key. The engine composes it with tenant, operation, execution and effect-site identity to produce the required internal identities.

The engine generates tenant identity, principal identity, execution IDs, fencing generations, effect IDs and delivery IDs. The application cannot manufacture or override them.

## **3. The only execution verbs**

I would retain Claude's five durable step operations:

```
Load(ctx, "site", readFn)       // recorded read
Tx(ctx, "site", transactionFn) // atomic application DB transaction
Effect(ctx, "site", capability, request)
Wait(ctx, "site", signal)      // durable suspension
Sleep(ctx, duration)            // durable timer
```

Their availability is determined by context type:

| Context    | Load | Tx  | Effect | Wait | Sleep |
| ---------- | ---- | --- | ------ | ---- | ----- |
| `Reader`   | —    | —   | —      | —    | —     |
| `Writer`   | —    | —   | —      | —    | —     |
| `Task` (B) | Yes  | Yes | Yes    | No   | No    |
| `Item` (C) | Yes  | Yes | Yes    | No   | No    |
| `Run` (D)  | Yes  | Yes | Yes    | Yes  | Yes   |

Class A handlers already receive their appropriate database transaction through `Reader` or `Writer`. They do not need `Load` or `Tx`.

The context separation is important. It should be impossible to compile an external effect in a `Query`, or a durable wait in a `Job`. Claude's sealed `Stepper` idea is the right direction.&#x20;

interface_claude.md

interface_claude.md



### **The atomic continuation interface**

I would simplify Claude's three outbox verbs into two:

```
Start(writer, site, operation, input)
Deliver(writer, flow, signal, value)
```

`Start` launches any B, C or D operation.

`Deliver` resolves a durable wait.

Both require the current `Writer`, ensuring that the application decision and its continuation are committed in the same transaction.

This preserves the critical guarantee: a committed business decision cannot be disconnected from the background work or workflow continuation it requires.&#x20;

interface_claude.md



### **The external capability interface**

The application implements each provider adapter once:

```
type Capability[Request, Response any] interface {
    Name() string

    Call(
        context.Context,
        Request,
        EffectID,
    ) (Response, error)

    Reconcile(
        context.Context,
        Request,
        EffectID,
    ) (Response, Outcome, error)

    Classify(error) Outcome
}
```

The engine owns the lifecycle.

Business code sees:

- A confirmed result.
- A definite failure it can handle as business logic.

It does not receive an unresolved `UNKNOWN` as an ordinary business result. The engine parks the execution, reconciles using provider evidence, and resumes when the outcome is established. If it cannot establish the outcome, it remains held for authorized intervention.

This is the important part: **the developer writes what the provider does; the engine owns what happens when the provider behaves unpredictably.**

## **4. What I would remove from both proposals**

To maximize the engine, I would deliberately remove the following from the business-facing API:

| Remove from application API              | Engine responsibility              |
| ---------------------------------------- | ---------------------------------- |
| Retry counts and backoff                 | Class-specific execution policy    |
| Lease durations and renewals             | Ownership and fencing              |
| Worker configuration                     | River and execution runtime        |
| Database connection and pool settings    | Runtime configuration              |
| Workflow journal and checkpoint tables   | PostgreSQL-native execution engine |
| Cursor persistence                       | Batch engine                       |
| Effect journal and reconciliation states | K5–K8                              |
| Signal and timer persistence             | Class D runtime                    |
| Tenant and principal setters             | Trusted identity and authorization |
| Telemetry setup and shutdown             | `observe` and lifecycle            |
| Migrations bootstrap plumbing            | Runtime and release tooling        |
| Conformance test implementation          | `evalkit`                          |

These are not business decisions. They should be configurable through deployment or engine policy where necessary, not through every operation's declaration.

There are two exceptions worth preserving:

**Business identity.** The engine cannot know whether two different requests represent the same business operation. The application must identify that sameness where required.

**Business properties.** The engine can verify generic safety properties, but it cannot invent the business definition of a valid estimate, eligible customer or approvable transaction. Those are supplied as business tests, separately from the runtime registration API.

## **5. The maximal-engine test**

I would use this as the standard for accepting any future API feature:

| Question                                                     | Desired answer |
| ------------------------------------------------------------ | -------------- |
| Who authenticates the request?                               | Engine         |
| Who establishes tenant identity?                             | Engine         |
| Who authorizes the operation?                                | Engine         |
| Who starts and commits the transaction?                      | Engine         |
| Who persists idempotency?                                    | Engine         |
| Who controls execution ownership?                            | Engine         |
| Who prevents stale writers?                                  | Engine         |
| Who schedules and delivers jobs?                             | Engine         |
| Who persists batch progress?                                 | Engine         |
| Who recovers interrupted workflows?                          | Engine         |
| Who handles unknown provider outcomes?                       | Engine         |
| Who enforces workflow version compatibility?                 | Engine         |
| Who proves conformance?                                      | Engine         |
| Who writes the pricing rule?                                 | Developer      |
| Who defines approval eligibility?                            | Developer      |
| Who defines what a successful business operation means?      | Developer      |
| Who implements the provider's business-specific API adapter? | Developer      |

This is the division of responsibility I would optimize for.

There is one unavoidable limit: Go cannot sandbox arbitrary application code. An application can still bypass the public API with raw HTTP clients, direct database drivers or unbounded goroutines. The framework must combine typed contexts with static admission checks, restricted database roles and deployment controls. Neither document should claim that a small API alone makes unsafe behavior impossible.&#x20;

interface_claude.md



## **6. My final recommendation**

Recommended direction

**Adopt Claude's architecture, redesigned around this smaller public contract.**

I would preserve these design choices:

1. Four execution classes, with `Query` and `Command` as the two safe modes of Class A.
2. Typed, capability-scoped contexts.
3. Explicit durable boundaries for reads, transactions and effects.
4. Typed provider capabilities and engine-owned reconciliation.
5. Transactional `Start` and `Deliver`.
6. A small declaration containing only business decisions the engine cannot infer.

I would take Z's best contribution: insist that the entire developer-facing interface remain understandable from one compact API listing. But I would not sacrifice type safety or execution guarantees to hit an arbitrary symbol count.

**The most important design decision:** do not expose the engine's internal state machine to the developer. Give the developer a way to express intent, and make the engine responsible for turning that intent into a safe, durable execution.

One last boundary: this is a facade over the already-locked Kernel K1–K8 and T1 contracts, not authorization to add another Kernel primitive or expand T1. Class D must continue through its already-defined PostgreSQL-native implementation path. Both proposals recognize that boundary; the design must preserve it.&#x20;

interface_claude.md

interface_z.md



I would make this the target Application API and require an adversarial API-design review before implementation—not another broad architecture redesign.