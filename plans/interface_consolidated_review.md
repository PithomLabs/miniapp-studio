# Adversarial Review — Consolidated Minimal Interface (`interface_consolidated.md`)

- **Date:** 2026-12-05
- **Subject:** the consolidated target Application API: four classes, five registration forms (`Query`, `Command`, `Job`, `Batch`, `Flow`), a five-field `Spec`, five step verbs (`Load`, `Tx`, `Effect`, `Wait`, `Sleep`), two atomic continuation verbs (`Start`, `Deliver`), and a `Capability` interface with engine-owned reconciliation
- **Judged against:** the retrospective's locked decisions and lessons, the four classes A–D, your standard for this review (functionality, usability, speed, security; best developer and ops experience), and your rule: **approve unless there are structural blockers**
- **Limits:** a design review. I did not have the repository, the T1 and Kernel interfaces, or either of the two source proposals the document compares (`interface_claude.md`, `interface_z.md`). I judged the consolidated text on its own and against the retrospective

---

## 1. Verdict

**The architecture and the shape are approved. The document is not yet approved for implementation: it has three structural blockers.** All three are gaps or errors in the *contract*, not in the design philosophy, and all three can be closed by amendment without redesign (Section 4 gives the amended text). Closing them clears the interface for implementation, with no further review round needed if the amendments are adopted as written.

| ID | Structural blocker | Locked invariant it breaks |
|---|---|---|
| **B-1** | The identity model: effect identity includes the execution, and `LogicalKey` is not required where it must be | No duplicate logical effects; no blind retry of unknown outcomes |
| **B-2** | There is no `Signal` contract: nothing declares who may deliver a signal, once versus repeat, or expiry, and `Wait` has no business timeout | No lost or forged approval; no unauthorized operation; the approval/signal lesson that started the retrospective |
| **B-3** | Re-entry semantics of `Task` and `Item` steps are undefined, so Class B and C either leak idempotency back to the developer or silently become Class D | Retry-as-re-entry safety; the engine, not the developer, owns recovery |

**What is approved as written:** the four-class, five-registration model; Class A with no external effects; typed contexts and the sealed step interface; `Start` and `Deliver` taking the open `Writer`; engine-owned reconciliation (business code never sees `Unknown`); the cut-down `Spec`; the removal list; the maximal-engine acceptance test; and the honest statement that Go cannot sandbox arbitrary code.

---

## 2. What I tried to break

| # | Attack or scenario | Result | Why |
|---|---|---|---|
| 1 | Effect inside a `Query` or `Command` | **Held** | Types: `Reader` and `Writer` do not implement the step interface |
| 2 | Tenant ID injected through input | **Held** | Tenant comes only from trusted context; no setter |
| 3 | Crash between recording a decision and continuing the work | **Held** | `Start` and `Deliver` require the open `Writer` |
| 4 | Stale worker writes after losing ownership | **Held** | Engine-owned fencing, outside the interface |
| 5 | A `Wait` inside a `Job` | **Held** | Types: `Task` has no `Wait` |
| 6 | Two ingress paths start the same follow-up | **Broken (B-1)** | `Job` has no `LogicalKey` in the document's own example, and effect identity includes the execution |
| 7 | A job is redriven as a new execution after the first attempt may have succeeded | **Broken (B-1)** | New execution produces a new effect identity; reconciliation looks up the wrong id, finds nothing, reports "failed", and the retry duplicates the effect |
| 8 | Self-approval; a principal over their approval limit; a duplicate approval from a second browser tab | **Unspecified (B-2)** | No signal declaration exists |
| 9 | Approval never arrives | **Unspecified (B-2)** | `Wait` has no expiry; the document moves timeouts to "engine policy" |
| 10 | A `Task` crashes after step 1 (`Tx`) but before step 2 (`Effect`) | **Unspecified (B-3)** | Does step 1 run again? The business write may duplicate |
| 11 | Deploy while a `Flow` is waiting | **Held** | `Version` pinning |
| 12 | Deploy while a `Job` or `Batch` is in flight, with a changed input type or cursor format | **Unspecified (N-2)** | `Version` is Class D only |
| 13 | An inbound webhook or a schedule must start a `Job` | **Unspecified (N-4)** | No trigger or inbound-verification declaration |
| 14 | A tenant exhausts a provider's rate limit | **Unspecified (N-1)** | Budgets were removed; the adapter cannot declare provider limits |
| 15 | A provider call has no reconcile path and no idempotency key | **Held safely, ops path unspecified** | The engine parks it; who resolves it, with what evidence, is not in this document (N-5) |

---

## 3. Structural blockers

### B-1 — The identity model is wrong in one rule and incomplete in another

**Where:** "the engine composes [`LogicalKey`] with tenant, operation, execution and effect-site identity to produce the required internal identities"; the `Job` and `Batch` examples declare no `LogicalKey`; "`LogicalKey`: business sameness… where required."

**Problem 1: execution identity must not be part of effect identity.** The retrospective keeps six identities separate, and says `idempotency_key` names the logical operation while `execution_id` names the instance being observed. If the execution is folded into the *effect* identity, then any new execution of the same logical operation (a redrive after a discarded job, adoption after a fencing change, an operator rerun, a second `Start`) gets a **new effect id**. A provider that succeeded the first time never sees the repeat as the same request, and reconciliation, which looks up by the effect id, searches for the wrong one. The engine would then do exactly what it was built not to do: classify a succeeded-but-unseen effect as definitely failed and retry it.

**Problem 2: `LogicalKey` is optional where it is the only dedupe.** A `Job` with `Uses` (effects) and no `LogicalKey` is two jobs if two callers start it. `Command` idempotency (recorded result on duplicate) also depends on it.

**Why this is structural:** it decides whether the central guarantee, "no duplicate logical effects," holds by construction. As written, every mechanism behaves as specified and the effect still duplicates.

**Required amendment (A-1):**

1. **Effect identity = H(tenant, operation, `LogicalKey`, effect-site).** Execution id, generation and owner are for fencing, ownership and telemetry only.
2. **`LogicalKey` is mandatory** for every `Command`, `Job`, `Batch` (per record), and `Flow`. The only permitted absence is a read-only operation, which an explicit `Unkeyed` marker declares and admission checks.
3. **`Start` is idempotent on (callee operation, callee `LogicalKey`)**, and the calling site is part of the start identity: a second `Start` for a live or completed logical key attaches to the existing execution and returns its handle. A business rerun ("a new campaign for the same lead next quarter") is a **different `LogicalKey`** that the developer writes, which is exactly the business knowledge the engine cannot have.
4. A conformance test per operation: two concurrent starts through different ingress paths yield one execution and at most one confirmed effect; a redrive after an unknown outcome reuses the effect identity.

### B-2 — The signal contract is missing

**Where:** `Wait(ctx, "site", signal)` and `Deliver(writer, flow, signal, value)` use a `signal` that is never defined, and the removal list drops "business timeouts" with the rest of the execution policy.

**Problem:** the signal is where the retrospective's founding defect lives (a committed approval whose workflow continuation was lost) and where its authorization risks sit. Nothing in the interface can say:

- who may deliver it, beyond the coarse `Permission` of whichever `Command` calls `Deliver`;
- whether it is one-shot or repeatable, and what a duplicate does;
- that the requester cannot approve their own request;
- what a principal with the permission but over their approval limit does;
- when the wait expires and what the flow sees at expiry;
- whether a rejected delivery consumes a one-shot signal;
- how an unauthenticated external party (a customer acceptance link, a provider callback) delivers one.

`Deliver` from a `Writer` fixes atomicity, but it does not fix authorization or business timeout. And **expiry is not execution plumbing**: "approvals expire after 72 hours" is a business rule, so it cannot be moved into deployment policy.

**Why this is structural:** the maximal-engine test says the engine authorizes and deduplicates, but there is no declaration the engine could read to do it for signals.

**Required amendment (A-2):** reinstate a small `Signal` definition (from the earlier design), extended with an authorization hook:

```go
type Signal[T any] // constructed with NewSignal[T](name, Once()|Repeat(), opts...) or Approval[T](permission, opts...)

// options (all evaluated by the engine inside the delivery transaction)
Authorize(func(p Principal, in T) error)   // pure policy: approval limits, ownership; may reject
Expires(d time.Duration)                   // relative to the Wait; Wait returns ErrExpired
// built into Approval: one-shot, requester cannot deliver, content-bound to what was shown
```

Rules to state:

1. A delivery is accepted only if authentication, `Permission` and `Authorize` pass; a **rejected delivery never consumes** a one-shot signal.
2. A duplicate delivery of a one-shot signal is rejected, not applied twice.
3. `Wait` returns `(T, error)`, and `ErrExpired` is a business-visible outcome the flow handles.
4. An external callback is a signal with a delivery token (public ingress), authenticated by the token, not by a user principal.
5. Conformance: the signal matrix (self-approval, duplicate, late, over-limit, wrong principal, crash between decision and delivery) is generated per declared signal.

### B-3 — Class B and C step semantics are undefined, so the class boundary blurs

**Where:** `Task` and `Item` are given `Load`, `Tx` and `Effect`, but nothing says what happens when the handler re-enters after a crash.

**Problem:** river delivery is at-least-once, so a `Task` re-runs from the top.

- If `Tx` steps have no completion marker, `Tx("mark-queued")` runs twice. The developer has to make business writes idempotent, which is the plumbing the engine was supposed to remove.
- If the engine records per-step completion, Class B quietly acquires a journal and becomes Class D minus `Wait`, which blurs the class model that the engine's guarantees, tests and cost are built on.

The document says "one independently retryable task" and then offers a multi-step verb set. The two statements conflict.

**Required amendment (A-3):** choose and state one rule. I recommend:

1. **Steps in a `Task` and an `Item` are engine-journaled at the step level.** Each `Tx` commits an execution-scoped step marker in the same transaction as the business write; re-entry skips completed sites and returns their recorded result. `Effect` is already protected by the effect ledger keyed by the B-1 identity.
2. **Class B and C differ from Class D by bounds, not by safety:** no `Wait` or `Sleep`, a bounded duration and retry budget, no immutable version pinning of in-flight work, and per-record concurrency for C.
3. A step's recorded result must be serializable and small; the engine rejects oversized step results (payload discipline).
4. Conformance: kill the process between any two steps of a `Task` and an `Item`, restart independent runtimes, and assert that no business write or effect repeats.

---

## 4. Amended contract fragments (adopt as written)

```go
// A-1: mandatory business identity
type Spec[I any] struct {
    Permission string
    LogicalKey func(I) string      // required for Command, Job, Batch (per record), Flow
    KeyedBy    func(I) string      // optional aggregate serialization (see N-3)
    Uses       []AnyCapability     // required if the operation performs effects
    Version    int                 // see N-2
}
// Effect identity = H(tenant, operation, LogicalKey, effect-site). Never includes execution.

// A-2: signals are declared, authorized, expiring
//   NewSignal[T](name, Once()|Repeat(), Authorize(...), Expires(...))
//   Approval[T](permission, Expires(...))          // one-shot; requester cannot deliver
func Wait[T any](r Run, site string, s Signal[T]) (T, error)   // ErrExpired is business-visible

// A-3: Task and Item steps are journaled at step granularity
//   Tx commits its step marker atomically with the business write.
//   Effect is deduplicated by the effect ledger via the A-1 identity.
```

---

## 5. Non-blocking amendments (required before first release, additive)

| ID | Amendment | Why |
|---|---|---|
| **N-1** | `Capability` gains optional static `Limits` (concurrency, rate) and a declaration of whether the provider honors `EffectID` as an idempotency key; credentials are resolved by the engine from the trusted tenant (a connection handed to `Call`), never read from process configuration | Only the adapter author knows the provider's limits and idempotency; without the declaration the engine cannot protect providers or decide when a repeat `Call` is safe; multi-tenant credentials need engine custody |
| **N-2** | In-flight compatibility for `Job` and `Batch`: derive and compare input schemas and cursor formats in `miniapp contract --check`; additive-only changes pass, breaking changes require a version bump on any async operation | The retrospective's pinned-version lesson applies to every durable work item, not only flows |
| **N-3** | `KeyedBy` returns a namespaced aggregate (`Aggregate{Type, ID}`) | A raw string cannot tell the engine that two operations act on the same aggregate, or that two different aggregates merely share an id |
| **N-4** | A declared trigger and inbound-verification path: schedule and webhook starts for `Job`, `Batch` and `Flow`, with provider signature verification and event identity mapped to `LogicalKey`; non-user principals for webhook-authenticated calls | The retrospective lists the webhook as one of the ingress paths; without it, event-driven applications cannot be expressed |
| **N-5** | The operator surface for held work (resolve an unknown with evidence, redrive, cancel) and read-only introspection (`explain` an execution, diff the derived contract) specified as engine verbs outside business code | Best operator experience depends on a held execution being observable and resolvable |
| **N-6** | Specify `Source` and `Record` (record identity comes from the source; cursor semantics) | The `Batch` example is not implementable without them |

Minor consistency fixes (the `Tx` callback signature in the `Batch` example, the non-generic `[]Capability` slice) can be handled in the next draft.

---

## 6. Evaluation against your criteria

| Criterion | Assessment |
|---|---|
| **Functionality** | Covers the four classes well. Gaps: signals (B-2), event-driven starts (N-4), provider limits (N-1) |
| **Usability: developer** | Excellent. About 18 symbols, impossible mistakes made unexpressible, business identity as the only sameness question. After A-1 to A-3 the rules the developer must remember are few and testable |
| **Usability: operations** | Unspecified in this document. A thin API hides a lot; N-5 is what makes it operable |
| **Speed** | Acceptable. Journaled steps add database round trips (A-3 makes that cost explicit and bounded). The async hand-off for effectful work costs latency in flows where a user waits on a provider; mitigate with transport-level wait-for-result on the returned handle, not with effects in Class A |
| **Security** | Strong by construction (no tenant parameters, no effects in sync handlers, atomic continuations). Weak points to keep visible: `ctx.DB()` exposes SQL, so isolation depends on database roles and transaction-local tenant context; Go sandboxing is not claimed (the document is honest about this); signal authorization is open until A-2; tenant credential custody is open until N-1 |

---

## 7. Approval conditions

The interface is **approved for implementation** when all of the following are true:

1. A-1, A-2 and A-3 are written into the contract as in Section 4.
2. The four named conformance tests exist as requirements: duplicate start across two ingress paths, redrive after an unknown outcome, the signal matrix, and a crash between two `Task` steps.
3. N-1 to N-6 are recorded in the plan with owners (they need not block the first slice, which should be Class A, then B).
4. The facade is reconciled with the real T1 and Kernel interfaces, with no new T1 package and no new Kernel primitive, as the locked decision requires.

I recommend that the first implementation slice be Class A (`Query`, `Command`), since it needs none of B-2 and B-3 and proves ingress convergence, tenant isolation and the derived contract, with B-1 already enforced through `LogicalKey` on `Command`.
