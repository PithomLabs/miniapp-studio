# The Minimal Interface — Maximal Engine

**One sentence:** a Miniapp developer (human or coding agent) writes **typed business functions** and fills in **one small declaration** per operation. Everything else (identity, authorization, transactions, idempotency, effect safety, recovery, signals, timers, fencing, versioning, flow control, telemetry, conformance) is the engine's job.

- **Inputs:** the retrospective (lessons, locked Application Contract, Restate and Rea insights), your Class A–D model, and the principle that the agent writes business logic only
- **Status:** design. Every Go signature here is illustrative and must be reconciled with the existing T1 and Kernel (K1–K8) interfaces. This document authorizes **no new T1 package and no new Kernel primitive**; the API is a facade over mechanisms the retrospective already names (River, minirun and K5–K8 effect safety, PostgreSQL-native Class D, evalkit, observe, lifecycle)
- **Honesty rule:** a declaration is never evidence of compliance. Where the interface claims a guarantee, Section 9 says what enforces it and what proves it

---

## 1. The design test

An interface symbol earns its place only if the engine **cannot derive it** from the business code, the types, or the trusted runtime context. Applied to everything a developer normally writes in a distributed system:

| Normally written by the developer | In this design |
|---|---|
| HTTP, MCP, CLI, UI, webhook and worker handlers | **Gone.** One registration; every ingress converges on it |
| Tenant IDs in function parameters | **Gone.** Tenant and principal come only from trusted context |
| Authorization checks | **One string** (`Permission`); engine enforces at every ingress |
| Transaction begin, commit, rollback | **Gone.** The handler's context is already inside the right transaction |
| Idempotency tables and dedupe code | **One function** (`Identity`) that names the logical operation |
| Locks, leases, fencing tokens | **One optional function** (`Exclusive`) naming the aggregate |
| Retries and backoff | **Gone.** No retry knobs; the engine classifies and recovers |
| Outbox, signal insert, job enqueue after commit | **Three verbs that take the open transaction**, so they commit atomically with the decision |
| Timers (`time.Sleep`) and in-memory signals | **Two durable verbs** (`Sleep`, `Wait`) |
| Unknown-outcome handling | **Gone from business code.** The engine reconciles; the developer sees success or definite failure |
| Version pinning of in-flight work | **One integer** on durable flows; engine pins and refuses incompatible resumes |
| Property, crash, concurrency and tenant tests | **One call** (`evalkit.Verify`) plus optional business properties |
| Observability wiring, shutdown, migrations bootstrap | **Gone.** `miniapp.Run(app)` |

**Interface budget:** the whole public surface is about 18 symbols (Section 2). If a proposal adds a symbol, it must name the engine behavior it replaces or the invariant it protects.

---

## 2. The whole API on one page

### 2.1 Assembly (2 symbols plus one option)

```go
app := miniapp.New("mom-n-pop", miniapp.Schema(migrationsFS)) // Miniapp-owned PostgreSQL schema
miniapp.Run(app)   // subcommands: serve, worker, migrate, contract, verify, export
```

### 2.2 Registration: one verb per class (5 symbols)

```go
// Class A: synchronous, inline result
Query   [In, Out any](a *App, name string, s Spec[In], fn func(Reader, In) (Out, error)) Op[In, Out]
Command [In, Out any](a *App, name string, s Spec[In], fn func(Writer, In) (Out, error)) Op[In, Out]

// Class B: background, handle returned
Job     [In any](a *App, name string, s Spec[In], fn func(Task, In) error) JobRef[In]

// Class C: bounded, resumable batch over a source
Batch   [Rec any](a *App, name string, s Spec[Rec], src Source[Rec], fn func(Item, Rec) error) BatchRef

// Class D: durable multi-step flow
Flow    [In, Out any](a *App, name string, s Spec[In], fn func(Run, In) (Out, error)) FlowRef[In, Out]
```

### 2.3 The declaration: one struct, every field optional unless marked

```go
type Spec[In any] struct {
    Permission string             // REQUIRED for anything exposed to a caller
    Identity   func(In) string    // REQUIRED for Command, Job, Batch (per record), Flow
    Exclusive  func(In) string    // optional: one writer per aggregate (resource_key)
    Uses       []AnyCapability    // REQUIRED if the operation performs effects (runtime allow-list)
    Budget     []Capacity         // optional extra concurrency budgets (provider budgets are automatic)
    Timeout    time.Duration      // business timeout
    Version    int                // Flow only: immutable workflow version
    Check      Properties[In]     // optional: business properties for the conformance engine
}
```

### 2.4 Steps: five verbs, available only where the class allows them (5 symbols)

```go
Load  [T any](s Stepper, name string, fn func(Reader) (T, error)) (T, error)   // recorded read
Tx    [T any](s Stepper, name string, fn func(Writer) (T, error)) (T, error)   // recorded local transaction
Effect[Req, Res any](s Stepper, name string, c Capability[Req, Res], req Req) (Res, error) // external effect
Wait  [T any](r Run, name string, sig Signal[T], opts ...WaitOpt) (T, error)   // durable wait (flows only)
Sleep(r Run, name string, d time.Duration) error                               // durable timer (flows only)
```

`Stepper` is a sealed interface implemented only by `Task` (Class B), `Item` (Class C) and `Run` (Class D). **`Reader` and `Writer` do not implement it**, so an effect inside a Class A handler does not compile.

### 2.5 The atomic outbox: three verbs that take the open transaction (3 symbols)

```go
Enqueue[In any](w Writer, j JobRef[In], in In) error                              // start background work
Start  [In, Out any](w Writer, f FlowRef[In, Out], in In) error                   // start a durable flow
Deliver[In, Out, T any](w Writer, f FlowRef[In, Out], key string, s Signal[T], v T) error // resolve a wait
```

Because they take a `Writer`, **a business decision and its required continuation commit together or not at all** (retrospective Lesson 1).

### 2.6 Definitions the developer provides (3 symbols)

```go
type Capability[Req, Res any] interface {          // a provider adapter
    Name() string
    Call(ctx context.Context, req Req, id EffectID) (Res, error)
    Reconcile(ctx context.Context, req Req, id EffectID) (Res, Outcome, error)
    Classify(err error) Outcome                    // Failed or Unknown, never Confirmed
}
type Signal[T any]  // NewSignal[T](name, Once()|Repeat()), Approval[T](permission, ...)
type Source[Rec any] interface { Next(ctx context.Context, after Cursor, n int) ([]Rec, Cursor, error) }
```

### 2.7 Context types (what each handler is allowed to touch)

| Type | Class | Can | Cannot |
|---|---|---|---|
| `Reader` | A (Query), and inside `Load` | `DB()` read-only, `Tenant()`, `Principal()` | Write, effect, enqueue |
| `Writer` | A (Command), and inside `Tx` | `DB()` read-write, plus `Enqueue`, `Start`, `Deliver` | Effects (they are never synchronous) |
| `Task` | B | `Load`, `Tx`, `Effect` | Wait, Sleep |
| `Item` | C | `Load`, `Tx`, `Effect` (per record) | Wait, Sleep |
| `Run` | D | `Load`, `Tx`, `Effect`, `Wait`, `Sleep`, `Now()`, `NewID()` (recorded) | Unrecorded time, randomness, I/O |

Every context exposes identity read-only. **No handler receives a tenant ID as an argument, and none can set one.**

---

## 3. How the model's two dimensions appear in the API

The retrospective separates **execution class** from **state and concurrency semantics**. The API makes each one a single, separate choice:

| Dimension | Choice in code | Engine meaning |
|---|---|---|
| Execution class | Which registrar you call: `Query`, `Command`, `Job`, `Batch`, `Flow` | Delivery path, transaction boundary, retry and recovery model, return shape |
| Concurrency semantics | `Exclusive` present or absent | Absent means stateless-concurrent. Present means one writer per `resource_key` (keyed exclusive). For `Flow`, one active run per `Identity` (workflow exclusive) |
| Capacity | Automatic per capability, `Budget` to add | Bounded concurrent use of a provider, tenant, or class of work |

The six identities stay **separate**, as the retrospective requires:

| Identity | Where it comes from | Developer writes it? |
|---|---|---|
| `tenant_id` | Trusted context | No |
| `principal_id` | Trusted context | No |
| `idempotency_key` | `Spec.Identity` (a business identity such as `estimate:E-1042`) | Yes (one function) |
| `resource_key` | `Spec.Exclusive` | Optional |
| `capacity_scope` | Capability name, or `Spec.Budget` | Rarely |
| `execution_id` | Engine-minted | No |

---

## 4. Class by class

### 4.1 Class A: `Query` and `Command`

**You write:** a function over typed input returning typed output.
**You declare:** `Permission`; for `Command`, also `Identity` (and `Exclusive` if the aggregate needs one writer).

| | `Query` | `Command` |
|---|---|---|
| Context | `Reader` | `Writer` |
| Transaction | Read-only snapshot | Read-write, tenant context set transaction-locally |
| Retried by | The caller | The caller; a duplicate `Identity` returns the **recorded** result |
| Effects | None | None directly. Use `Enqueue`, `Start` or `Deliver` in the same transaction |
| Bounded by | Engine request budget | Engine request budget |

**Why A has no effects:** a synchronous provider call has an unknowable outcome on timeout, and there is nowhere to put "reconcile later". A Command commits its decision and **hands the effect to a Job or Flow atomically**. This removes the hardest class of Class A bugs by construction.

### 4.2 Class B: `Job`

**You write:** the business steps for one background operation.
**You declare:** `Identity` (what makes this job "the same job"), `Uses` for effects, `Permission` only if exposed.

- Delivery is engine-owned: transactional enqueue, queue delivery, bounded retry, execution-safety ownership.
- The handler is **retry-as-re-entry**: it may run again. Because `Effect` carries identity from `Identity` plus the step name, re-running never duplicates a confirmed effect.
- Triggers other than `Enqueue` (schedule, webhook) are declared on the engine side, not coded in the handler.

### 4.3 Class C: `Batch`

**You write:** the per-record logic (`Item`) and a `Source` that pages records.
**You declare:** `Identity` for a **record**, and concurrency via the capability budgets.

- The engine persists the **cursor**, runs records with bounded concurrency, applies per-record idempotency, and resumes from the cursor after any restart.
- The developer does not write progress tables, resume logic, or partial-failure bookkeeping.
- A record that cannot complete after its retry budget is parked as a visible exception, not silently dropped.

### 4.4 Class D: `Flow`

**You write:** straight-line Go over typed steps, with plain functions for business rules.
**You declare:** `Identity`, `Exclusive` (if an aggregate is involved), `Uses`, `Version`.

- Only five verbs create durable boundaries: `Load`, `Tx`, `Effect`, `Wait`, `Sleep`. Everything else is **pure** business computation, which the engine may replay.
- Waiting for a person or event is a `Wait` on a typed `Signal`. Three coordination shapes from the retrospective map to two constructors plus a flag:

| Shape | Constructor | Semantics |
|---|---|---|
| Repeatable event | `NewSignal[T](name, Repeat())` | May be resolved more than once |
| One-shot callback or decision | `NewSignal[T](name, Once())` | Resolved once; later deliveries rejected |
| Human approval | `Approval[T](permission)` | One-shot, authorized by `permission`, no self-approval, expiring, content-bound |

- The engine owns the run's state, fencing, timers, signal delivery, recovery and version pinning. A run pins its `Version` and application artifact. A new deployment never silently resumes an old run on incompatible code: the run continues on its pinned version, is migrated through an approved procedure, or is held.

---

## 5. Effects: the one place providers appear

A developer writing a provider integration implements `Capability` once. The adapter's whole job is **to be honest about outcomes**:

| Method | Obligation |
|---|---|
| `Call` | Perform the request. Pass `id` as the provider idempotency key when the provider supports one |
| `Classify` | Map an error to `Failed` (the effect did not happen) or `Unknown` (it might have). Never `Confirmed`. Timeouts and lost responses are `Unknown` |
| `Reconcile` | Ask the provider what actually happened for this `id` or natural key. Return `Confirmed`, `Failed`, or `Unknown` |

What the **business code** sees from `Effect(...)`:

- `Res, nil`: the effect is confirmed.
- `_, *Declined`: the effect definitely did not happen. The flow decides what that means.
- Nothing else. **Unknown never reaches business code.** The engine runs reconciliation, retries only on definitive evidence, and parks the operation for an operator if the outcome cannot be established. In a `Flow`, the run simply stays suspended. In a `Job`, it stays in a recovery state with a visible handle.

This is the practical meaning of "failure is not uncertainty" and "exactly-once must be qualified": the interface cannot express the mistake.

---

## 6. The Application Contract is derived, never authored

There is no YAML and no hand-maintained manifest. `miniapp contract` generates the contract **from the actual registrations**, and the generated contract is compiled into the artifact:

| Section | Derived from |
|---|---|
| Application identity | Name, artifact digest, contract version, framework compatibility |
| Operation registry | Registrars, the generic In and Out types, class, `Permission` |
| Execution semantics | `Exclusive`, `Budget`, `Uses`, step kinds seen in each operation |
| Workflow definitions | `Flow` registrations, `Version`, signal types, wait and timer names |
| Conformance requirements | Class, concurrency and effect use determine which invariant suites apply |

Three consequences:

1. **A declaration cannot claim a capability the executable lacks**, because the declaration is produced from the executable.
2. **`Uses` is enforced at runtime.** An operation calling a capability it did not declare is refused. Studio compares `Uses` with a static scan of actual `Effect` calls and flags drift.
3. **Breaking changes are detectable.** `miniapp contract --check` compares against the last released contract and fails the build on removed operations, class changes, signal type changes, or a changed `Identity` behavior (checked against recorded identity vectors) without a version bump.

---

## 7. The engine: what sits behind every call

Mapped to the architectural decisions and the layers the retrospective names (River, minirun and K5–K8, PostgreSQL-native Class D, K4, K8, observe). Verify exact component names against the repository.

| When you call or declare | The engine does |
|---|---|
| Any registered operation, from any ingress | Resolve trusted identity and tenant; authenticate; enforce `Permission`; same boundary for HTTP, UI, CLI, MCP, webhook, worker and workflow resumption |
| `Query` | Read-only snapshot, bounded execution |
| `Command` | One transaction with tenant context; idempotent replay returns the recorded result; `Exclusive` takes a keyed exclusive claim |
| `Enqueue`, `Start`, `Deliver` | Transactional outbox in the same transaction; delivery by the queue authority; redelivery safe; duplicate signal rejected |
| `Job`, `Batch` | River delivery, minirun execution safety, bounded retry budgets, recovery of driverless work, cursor persistence for `Batch` |
| `Effect` | Effect lifecycle: pending, attempting, confirmed, failed, unknown; stable identity; reconciliation before any repeat; receipts recorded as external-effect evidence |
| `Flow` | PostgreSQL-native durable run state, generation fencing checked on every durable mutation, durable timers and signals, cancellation, version pinning |
| `Wait` | Durable suspension; delivery authorization; expiry; deduplication |
| `Sleep` | Durable timer that survives restart |
| `Exclusive`, `Budget` | Keyed ownership; bounded concurrent use of providers and tenants |
| Everything | Telemetry isolated from outcomes (a broken exporter cannot change a business result); graceful shutdown that never silently abandons ownership |

### Invariant, enforcement, proof

| Invariant | Enforced by | Proven by `evalkit` |
|---|---|---|
| No cross-tenant access | Trusted context only; no tenant parameters; transaction-local tenant context | Generated tenant-isolation suite across every ingress |
| No duplicate logical effects | `Identity` plus effect lifecycle | Duplicate and concurrent execution properties |
| No stale-worker writes | Generation fencing at every durable mutation | Concurrent-owner state-machine tests |
| No lost committed decision | `Enqueue`, `Start`, `Deliver` require the open `Writer` | Crash between decision and continuation |
| No blind retry of unknown effects | `Classify` plus engine reconciliation; unknown not visible to business code | Provider-accepted-then-timeout tests |
| No permanently driverless work | Engine-owned delivery and recovery | Worker exhaustion and redrive tests |
| No unauthorized operation through another ingress | One registration, one dispatch boundary | Cross-adapter authorization suite |
| In-flight work survives a deploy | Pinned artifact and `Version` | Old runs across new deployments |
| No dependency on Studio after handoff | `export` produces a self-contained artifact | Independent build and run probe |
| Telemetry failure cannot change outcomes | Isolated observe path | Broken-exporter fault injection |

---

## 8. Verification is one call

```go
func TestConformance(t *testing.T) {
    evalkit.Verify(t, app, evalkit.OnPostgres())
}
```

`Verify` reads the derived contract and, **without the developer writing any of it**, runs the suites each operation's class and concurrency imply:

| Family | Generated from |
|---|---|
| Contract | Registrations, types, classes, permissions |
| Property | Duplicate identity, tenant isolation, unauthorized principal, terminal stays terminal |
| Model-based | Per-flow valid and invalid sequences of signals, timers, duplicates and cancellations |
| Crash and recovery | Independent runtime instances and fresh durable connections after a kill |
| Concurrency | Deterministic interleavings with fake clocks and barriers; failing seeds retained |
| Adapter convergence | Same operation through HTTP, CLI, MCP, UI, webhook and worker |
| Effect | Confirmed, definitely failed, and unknown-then-reconciled outcomes for each declared capability |
| Version | In-flight runs across deployments |

The same suites run on the in-memory implementation for speed and on PostgreSQL for truth. **Only PostgreSQL results count as production evidence.**

The developer contributes only **business properties**:

```go
Check: miniapp.Properties[EstimateReq]{
    Gen:  genEstimateReq,                          // domain-valid inputs
    Law:  func(r EstimateReq) error { return priceIsNonNegative(r) },
    Examples: approvedExamples,                    // approved business cases
}
```

---

## 9. What the interface prevents, what admission catches, what needs deployment controls

Go cannot sandbox arbitrary in-process code, and this design does not pretend it can.

| Level | Examples | Mechanism |
|---|---|---|
| **Impossible to express** | An effect in a `Query` or `Command`; a write in a `Query`; a wait in a `Job`; a tenant ID passed in; a transaction handle that outlives the handler | Types: sealed `Stepper`, separate `Reader` and `Writer`, no tenant parameter |
| **Refused at runtime** | Calling an undeclared capability; resuming a run on an incompatible version; a stale writer; a self-approval | Engine checks |
| **Caught by admission (static and conformance)** | Direct `net/http` client use, raw database drivers, `os/exec`, goroutines in handlers, unrecorded `time.Now`, randomness and map-order dependence inside flows; `Uses` drift; failing suites | Analyzer plus `evalkit` |
| **Needs deployment controls** | Hostile code opening its own sockets or database connections | Restricted database roles, credentials held outside the process, network egress policy, process isolation |

The framework can make bypasses **difficult, detectable and inadmissible**. It cannot claim to prevent every action by unrestricted Go code.

---

## 10. The whole thing in practice: Mom-n-Pop v2

Illustrative only. The business functions (`price`, `eligible`, `compose`, `toInvoice`) are ordinary Go with no infrastructure.

```go
package main

import m "example.com/miniapp"

var (
    ownerApproval = m.Approval[EstimateDecision]("estimate.approve")
    mail          = mailer.Capability{}   // implements m.Capability
    invoicer      = issuer.Capability{}   // implements m.Capability
)

func main() {
    app := m.New("mom-n-pop", m.Schema(migrations))

    // ---- Class A -------------------------------------------------------
    m.Query(app, "LeadLookup",
        m.Spec[LeadQuery]{Permission: "lead.read"},
        func(r m.Reader, q LeadQuery) (Lead, error) { return leads.Find(r.DB(), q.ID) })

    // ---- Class B -------------------------------------------------------
    followUp := m.Job(app, "FollowUp",
        m.Spec[FollowUpReq]{
            Identity: func(r FollowUpReq) string { return "followup:" + r.LeadID },
            Uses:     m.Caps(mail),
        },
        func(t m.Task, r FollowUpReq) error {
            msg := compose(r)                              // pure business rule
            _, err := m.Effect(t, "send", mail, msg)       // engine: identity, outcomes, reconcile
            return err
        })

    // ---- Class C -------------------------------------------------------
    m.Batch(app, "ImportContacts",
        m.Spec[ContactRow]{
            Identity: func(c ContactRow) string { return "contact:" + c.ExternalID },
        },
        csvSource{},                                        // pages records; engine keeps the cursor
        func(it m.Item, c ContactRow) error {
            _, err := m.Tx(it, "upsert", func(w m.Writer) (struct{}, error) {
                return struct{}{}, contacts.Upsert(w.DB(), c)
            })
            return err
        })

    // ---- Class D -------------------------------------------------------
    approve := m.Flow(app, "ApproveEstimate",
        m.Spec[EstimateReq]{
            Permission: "estimate.request",
            Identity:   func(r EstimateReq) string { return "estimate:" + r.EstimateID },
            Exclusive:  func(r EstimateReq) string { return r.EstimateID },
            Uses:       m.Caps(invoicer),
            Version:    1,
            Check:      estimateProperties,
        },
        func(run m.Run, r EstimateReq) (Issued, error) {
            est := price(r)                                                   // pure
            if _, err := m.Tx(run, "persist", func(w m.Writer) (struct{}, error) {
                return struct{}{}, estimates.Save(w.DB(), est)
            }); err != nil {
                return Issued{}, err
            }
            d, err := m.Wait(run, "owner", ownerApproval, m.Expires(72*time.Hour)) // durable, authorized, deduplicated
            if err != nil || !eligible(est, d) {
                return Issued{}, ErrNotApproved
            }
            return m.Effect(run, "issue", invoicer, toInvoice(est))           // unknown outcomes never surface here
        })

    // The human decision and its continuation commit atomically.
    m.Command(app, "DecideEstimate",
        m.Spec[EstimateDecision]{
            Permission: "estimate.approve",
            Identity:   func(d EstimateDecision) string { return "decision:" + d.EstimateID },
            Exclusive:  func(d EstimateDecision) string { return d.EstimateID },
        },
        func(w m.Writer, d EstimateDecision) (Ack, error) {
            if err := decisions.Record(w.DB(), d); err != nil { return Ack{}, err }
            return Ack{}, m.Deliver(w, approve, d.EstimateID, ownerApproval, d) // cannot be lost
        })

    m.Run(app)
}
```

```go
func TestConformance(t *testing.T) { evalkit.Verify(t, app, evalkit.OnPostgres()) }
```

**What this application does not contain:** an HTTP handler, a worker, a lock, a retry loop, an idempotency table, a signal table, an authorization check, a transaction begin or commit, a timer, tenant plumbing, a version migration routine, telemetry code, or a fault-injection test. All of it exists, enforced and verified, and none of it is written by the agent.

---

## 11. Operating the engine without opening it

A minimal interface must not become a black box. The engine adds **read-only introspection**, not more API:

- `miniapp explain <execution_id>`: the steps taken, recorded results, current wait, owner, version and generation.
- `miniapp contract`: the derived contract, diffable between releases.
- `miniapp verify`: the same conformance run as `evalkit.Verify`, for CI and for Studio admission.
- `miniapp export`: the self-contained artifact that runs without Studio.

Operator actions on parked work (resolve an unknown effect with evidence, redrive, cancel) belong to the operator surface and are authorized and audited; they are never reachable from business code.

---

## 12. Adoption: a facade, not a rewrite

1. **Contract first.** Define the registrars, `Spec`, contexts and the derived-contract generator over the existing T1 and Kernel contracts. No new T1 package.
2. **Class A first.** `Query` and `Command` are the smallest slice and prove ingress convergence and tenant-isolation generation.
3. **Then B and C**, then **D**, each only after its engine guarantees have conformance proof.
4. **Mom-n-Pop v2** migrates one class at a time, preserving v1 as the behavioral baseline.
5. **Adversarial proof.** Deliberately violate each invariant in a test application and confirm that the types, runtime or admission reject it.
6. **Sequencing:** after the current remediation tracker closes, as the locked decision requires.

---

## 13. Where this design is weakest

| Weakness | Why it matters | Mitigation |
|---|---|---|
| **`Identity` is a single point of semantic correctness.** An identity function that includes a timestamp breaks idempotency silently | The engine cannot know business sameness | `evalkit` checks that `Identity` is pure, deterministic and stable under property generation; recorded identity vectors make changes visible |
| **Flow replay and Go closures.** A closure capturing mutable state is replay-unsafe | Determinism is partly a convention in Go | Analyzer, `Run.Now()` and `Run.NewID()`, and runtime detection of step-sequence divergence that holds the run |
| **`DB()` exposes SQL.** Tenant isolation then depends on database roles and row-level security | The type system cannot restrict what a query says | Restricted roles, transaction-local tenant context, generated cross-tenant tests |
| **`Uses` is an allow-list, not a sandbox** | Code can still open a socket | Analyzer plus network egress policy |
| **No generic compensation** | Some flows need rollback logic | Compensation is ordinary, explicit business code using more `Effect` steps; a generic saga engine is deliberately deferred |
| **Class A cannot perform effects** | Slightly less convenient for simple calls | This is the point: the decision commits, the effect is handed off atomically. The cost is one Job or Flow |
| **Unverified against the repository** | Names and mechanisms come from the retrospective | Step 1 of adoption is reconciling this facade with the real T1 and Kernel interfaces |
| **Debuggability of a thin API** | A small surface can hide a lot | Read-only introspection (Section 11) |

---

## 14. Summary

- **Five registrars** (one per class, with A split into read and write), **five step verbs**, **three outbox verbs**, **three definitions**, **one declaration struct**, **two assembly calls**.
- **Impossible mistakes are made unexpressible** (effects in sync handlers, tenant parameters, unrecorded waits). Violations the types cannot see are refused at runtime or caught by admission. What no framework can prevent is named and left to deployment controls.
- **The engine does everything else**, and `evalkit.Verify` proves it on PostgreSQL.
- **The agent's job shrinks to its real job:** the pricing rule, the eligibility rule, the message text, the provider's business meaning, and the properties that define "correct" for the business.
