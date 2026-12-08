# Minimal Interface, Maximal Engine — the Miniapp Application API

**Status:** Design proposal for the locked Application Contract direction (retrospect §"LOCKED — APPLICATION CONTRACT & MOM-N-POP V2")
**Supersedes nothing; changes no frozen contract.** Kernel v0 stays exactly K1–K8 over the canonical `kernel/pgstore`; the T1 catalogue stays locked; minirun stays the B/C execution authority; WU-RTD stays the Class D implementation path. This document defines the **developer-facing layer that those ratified decisions imply**, and nothing more.
**Sources of authority:** `roadmap8.3.md` (frozen boundaries), `prompt68.1_plan.md` §4/§7/§8/§10/§11 (MCP surface, introspection read models, class contracts, B/C mechanics, WU-RTD), and the locked decisions in `retrospect.md` (Application Contract, Invariant Catalogue, Safe Execution Envelope, Conformance Engine; Restate/Rea lessons).
**Date:** 2026-12-04. Markdown only.

---

## 1. The design law

**The API is the decision surface. The engine is everything else.**

A symbol may exist in the developer-facing API only if it encodes a *business decision the engine cannot infer*. Everything that is mechanics — identity, authorization, idempotency, leases, fencing, cursors, retries, timers, signals, effect journaling, reconciliation, audit, receipts, redaction, delivery, telemetry, shutdown, version pinning — is engine-owned and must be *unrepresentable* in business code, not merely discouraged.

This yields one derivation rule applied relentlessly below: **for each of the four execution classes, enumerate what the business must decide; that set, and only that set, becomes the API.** If a proposed symbol does not carry a business decision, it moves below the API. If an engine mechanism needs a developer decision (a deadline, a permission name, an effect-site name), it surfaces as a *number or string in a declarative spec* — never as code the developer must write.

The test of minimality is mechanical, not rhetorical: **the entire API fits in one listing** (§3). If a concern is not in that listing, business code cannot express it, and two coding agents cannot implement it differently — which is the determinism goal the consolidated plan set for itself (prompt68.1 §0).

## 2. The four classes are the interface

The execution classes are not documentation; they are the API itself. Each class is one registration verb whose signature *is* the execution semantics, so implementing a Class B operation with a goroutine, or a Class D operation with hand-rolled state, is not a rule violation — **there is no API through which it can be expressed.**

| Verb | Class | Semantics the signature fixes | Business decisions left to the developer |
|---|---|---|---|
| `Sync` | A | One request, one response, bounded; no durable state | What to compute/read; whether it may mutate (and via which effect sites) |
| `Tick` | B | One logical fire, invoked at most once; replayed on duplicate | What one tick does; deadline and lease numbers; retry budget |
| `Batch` | B→C | Finite item stream, durable cursor, per-item claims | Item identity; per-item logic; bounds; error policy |
| `Run` | D | Durable multi-step execution with waits, one writer per instance | The steps as ordinary code; where to wait; what the effects are; version |

Two orthogonal dimensions ride on the specs, per the locked Restate lesson: **execution class** (above) and **concurrency semantics** — `KeyedBy` (serialized per business aggregate) and `Budget` (a named capacity scope) are declarative fields, and the six identities (`tenant_id`, `principal_id`, `resource_key`, `idempotency_key`, `capacity_scope`, `execution_id`) are *distinct types* in the API so they cannot be conflated (retrospect §Restate-5: "these identities must not be interchangeable").

## 3. The complete API

This is the entire business-facing surface — package `app`. Everything else is engine-private and unreachable by construction (Go visibility), which is what "maximal engine" means operationally.

```go
// Package app — the complete developer-facing API (v1).
// If a concern is not declared here, the engine owns it and business code
// cannot express it. ~25 symbols, 7 concepts.

// ── Identity: distinct read-only types, engine-issued, never constructible ──
type TenantID string       // tenancy and isolation (K1/K3 context)
type PrincipalID string    // who initiated (attribution, not authorization)
type OpName string         // canonical operation identity
type Site string           // effect-site / wait name within one execution
type Ref string            // opaque reference (receipt, effect, workflow)

// ── 1) Registration: one verb per class — the verb IS the class ──
func Sync[I, O any](name OpName, s SyncSpec, fn func(CtxSync, I) (O, error)) Op
func Tick[I, O any](name OpName, s TickSpec, fn func(CtxTick, I) (O, error)) Op
func Batch[I, T, O any](name OpName, s BatchSpec,
    src func(CtxBatch, I) (Items[T], error),
    fn  func(CtxBatch, T) (O, error)) Op
func Run[I, O any](name OpName, s RunSpec, fn func(CtxRun, I) (O, error)) Op

// ── 2) The one mutation gate: the only path to an external effect ──
func Effect[O any](c mutator, site Site, fn func(context.Context) (O, error)) EffectOut[O]

// ── 3) Durable continuation: CtxRun only, four resolution kinds ──
func Await(ctx CtxRun, name Site) Awaited        // promise: resolved once, reusable (decisions/approvals)
func AwaitSignal(ctx CtxRun, name Site) Event    // repeatable durable signal
func AwaitCallback(ctx CtxRun, name Site) Callback // one-shot awakeable with unique token
func Sleep(ctx CtxRun, d time.Duration)          // durable timer

// ── 4) Policy: numbers and names only — no logic, no code ──
type SyncSpec  { Timeout time.Duration; Authz string; SideEffects EffectPower;
                 KeyedBy func(I) string; Budget Budget }
type TickSpec  { MaxDuration, Lease, Await time.Duration; Retry Retry; Authz string;
                 Budget Budget }
type BatchSpec { MaxItems int; MaxBytes int64; MaxDuration, ItemTimeout time.Duration;
                 OnError AbortOrContinue; Retry Retry; Authz string; Budget Budget }
type RunSpec   { StepTimeout time.Duration; Retry Retry; Authz string; Budget Budget;
                 Version string; KeyedBy func(I) string }
type Retry     { Max int; Backoff Backoff; RespectRetryAfter bool }
type Budget    { Scope string; MaxConcurrent int }   // capacity_scope ≠ resource_key ≠ idempotency_key

// ── 5) Results and error classification ──
type EffectOut[O any] struct {
    Kind    ConfirmedKind | FailedKind | UnknownKind  // three-valued; Unknown cannot be cast away
    Out     O
    Err     error
    Receipt Ref
}
type Items[T any] struct{ ID string; Value T }     // stable item identity is a business decision
func Retryable(err error) error                     // classification hints into K7
func Permanent(err error) error
type Op struct{…}                                   // opaque registration → compiles into the
                                                    // Application Contract; not developer-traversable

// ── 6) Contexts: capability-scoped per class (§4) ──
// CtxSync / CtxSyncRO · CtxTick · CtxBatch · CtxRun
// common: Tenant() TenantID · Principal() PrincipalID · Execution() Ref ·
//         Now() time.Time · Log() *slog.Logger
// CtxSync/CtxTick/CtxBatch additionally: Effect(...)   (CtxSyncRO: none)
// CtxRun additionally: Effect(...) + Await/AwaitSignal/AwaitCallback/Sleep
```

Concept count: **registration verbs (4), mutation gate (1), durable continuation (4 forms of 1 concept), policy (declarative specs), outcomes (tri-state effect + item stream + error classifiers), identity types, capability contexts.** A read of this listing is the entire onboarding for the framework.

## 4. Capabilities: contexts grant powers

Every context is a capability, following the locked Rea lesson ("a read-only handler should not receive a mutation-capable context") — but made real rather than stubbed. A spec that declares `SideEffects: ReadOnly` compiles the handler against `CtxSyncRO`, a type with **no `Effect` method**: the read-only invariant is enforced by the compiler, not by review discipline. `Await*` and `Sleep` exist only on `CtxRun`; a Class B handler cannot express "wait for a signal" because its context type has no such method — durable continuation is unrepresentable outside Class D, exactly as prompt68.1 §8 requires. Identity accessors are read-only on every context: business code can *read* `Tenant()` and `Principal()` for scoping and attribution, and can never *set* them — which is the structural enforcement of "attribution is not authorization" (prompt68.1 D1): the developer is not given an authorization API at all, only a permission *name* in the spec for the engine to enforce at ingress (K3).

## 5. What the engine does with zero API

The maximal-engine proof: for every class, list what happens with **no developer code and no developer visibility**. If this table's cells are true, a coding agent cannot get the plumbing wrong, because there is no plumbing in its reach.

| Concern | Engine behavior, invisible to business code | Frozen authority underneath |
|---|---|---|
| Identity & tenancy | Resolves tenant/principal/execution per request at ingress; injects read-only into context | K1/K3 contracts |
| Authorization | Enforces the spec's permission at operation entry and effect boundaries; revocation stops new effects | K3 |
| Logical invocation identity | Composes `(tenant, op, logical fire / workflow instance, item, site)` keys; developer never writes a key | K6 |
| Duplicate delivery | Same logical invocation replays the recorded outcome; handler not re-run for decided work | K6 replay |
| Leases, fencing, adoption | Claims, renewals, generation fencing, single-winner adoption; stale writers are rejected at the store, not by handler discipline | minirun + K6 |
| Deadlines & boundedness | Builds deadline contexts from spec numbers; refuses zero/missing bounds at registration | spec → minirun |
| Retry | K7 executes typed backoff/deadline/Retry-After; handler is simply re-invoked under the same identity | K7 |
| Durable cancellation | `cancel_requested`/`canceled` lifecycle at the runner layer; handler sees only context cancellation at safe boundaries | minirun (per N2: no new K5/K6 terminal vocabulary) |
| Effects | Journals PENDING→terminal, records receipts, blocks re-fire after UNKNOWN until reconciled | K5 + K6 + K8 |
| Reconciliation | Quarantines UNKNOWN; `app reconcile` resolves with evidence and audit; resume then replays the resolved outcome | K5/K8 |
| Waits, timers, signals | Durable records; atomic decision+continuation write (outbox where needed); survive restart and duplicate delivery | §11.2 wait/checkpoint machine composing K1–K8 |
| Batch cursor & resume | Digests input, validates on resume, advances only past durably established outcomes, partial reports | minirun cursor |
| Delivery & scheduling | Transports (HTTP/CLI/MCP/queue/scheduler) all converge on one canonical dispatch; scheduling stays external | Application dispatch + external scheduler |
| Evidence & audit | Audit events, receipts, per-item evidence, typed failure records written automatically | K4 + K8 |
| Telemetry | Correlation injected; exporter failure cannot alter business outcomes | `observe` isolation |
| Redaction | Secret/DSN scrubbing on every boundary crossing | secrets/secretspan |
| Version pinning | Artifact digest + workflow version pinned at start; in-flight runs continue/migrate/hold per compatibility rule | RunSpec.Version + artifact digest |
| Shutdown & recovery | Graceful drain, crash adoption, driverless-work detection | minirun/lifecycle |
| Conformance | Replay-determinism, tenant isolation, duplicate delivery, UNKNOWN-no-retry, stale-writer, independence probes run automatically | `evalkit` suites |

## 6. Authority map — no new authorities

Every API element resolves to an already-ratified owner; the API is a **typed veneer**, not a new layer of truth:

- Registration verbs → the **Application Contract**, derived from actual Go registrations and compiled into the artifact (locked: never independently editable YAML; "a declaration is not proof of compliance" — Studio admission cross-checks registrations against the contract and the binary).
- `Effect` → K5 journal + K6 idempotency + K8 receipts + K7 retry. No second effect-safety implementation.
- Tick semantics → minirun (`Tick`); batch semantics → minirun (`RunBatch` cursor/claims). B/C mechanics stay exactly where prompt68.1 §10 remediated them.
- `Await`/`AwaitSignal`/`AwaitCallback`/`Sleep` → the §11.2 internal wait/checkpoint state machine composing K1–K8 (WU-RTD). **No ninth public Kernel primitive** — if the engine implementation ever needs one, the plan's stop-and-ADR trigger applies, not this API.
- Permission strings → K3. Business evidence → K4. Telemetry → `observe`. Delivery → the existing delivery authority; execution safety → minirun; receipts → K8 (retrospect Lesson 3: one authority per domain — this API adds none).
- Restate and Rea remain architectural references only: no Restate server, no new event log, no Rea import, no saga engine, no second retry authority.

## 7. The effect boundary rule (the one line the developer must internalize)

**Out-of-process mutations go through `Effect`. The Miniapp's own PostgreSQL is not an external effect.** Business writes to app-owned tables are ordinary code — the engine cannot wrap them without owning business data, which the frozen boundary forbids — and therefore carry one developer discipline: *idempotent on `(tenant, business key)`*, the same rule as any retry. Everything external (Stripe, mail, SMS, third-party APIs) is expressible only inside `Effect`, where the engine journals attempts, records receipts, and enforces the tri-state outcome. The `EffectOut` sum type makes the retrospect's Lesson 4 structural: `Unknown` is a value the developer must branch on, **cannot be converted to `Failed` to simplify retry logic** (the type has no such cast), and re-invoking the same site after an UNKNOWN returns the recorded UNKNOWN — blind retry is not merely forbidden, it is impossible. Reconciliation flips the recorded outcome with evidence; the next resume replays it.

## 8. Class by class — the Mom-n-Pop v2 golden path in full

This is **all** the business code for the four-class reference (bodies trimmed; domain types and repositories are ordinary app code):

```go
// A — synchronous, read-only: the compiler grants no Effect method on CtxSyncRO
var GetLead = app.Sync("lead.get", app.SyncSpec{
    Authz: "lead.read", SideEffects: app.ReadOnly, Timeout: 3 * time.Second,
}, func(ctx app.CtxSyncRO, q LeadQuery) (Lead, error) {
    return leads.ByID(ctx, ctx.Tenant(), q.ID) // tenant-scoped by engine-issued identity
})

// B — one-shot background tick
var FollowUpTick = app.Tick("followup.tick", app.TickSpec{
    MaxDuration: 5 * time.Minute, Lease: 2 * time.Minute,
    Retry: app.Retry{Max: 3, Backoff: app.Exponential, RespectRetryAfter: true},
}, func(ctx app.CtxTick, fire Fire) (Sent, error) {
    due, err := followups.Due(ctx, ctx.Tenant(), ctx.Now()) // fire identity never used for keys
    if err != nil { return Sent{}, err }
    out, oc := app.Effect(ctx, "send-reminder", func(c context.Context) (Sent, error) {
        return sms.Send(c, due)                              // the only external path
    })
    switch oc.Kind {
    case app.Confirmed: return out, nil
    case app.Failed:    return Sent{}, app.Retryable(oc.Err)
    default:            return Sent{}, errOutcomePending  // UNKNOWN: engine quarantines;
    }                                                      // `app reconcile` resolves; resume replays
})

// C — bounded batch: source re-derives deterministically; items carry stable IDs
var ImportContacts = app.Batch("contacts.import", app.BatchSpec{
    MaxItems: 5000, MaxBytes: 8 << 20, ItemTimeout: 30 * time.Second, OnError: app.Continue,
}, importSource, importItem) // importSource → app.Items[Row]{ID: fileDigest + ":" + line}
                             // importItem  → upsert + optional Effect("crm-upsert", …)
                             // engine: input digest, durable cursor, per-item claims, resume refuses
                             // changed input, partial report; developer writes none of it

// D — durable workflow: an ordinary function with durable boundaries
var ApproveEstimate = app.Run("estimate.approve", app.RunSpec{
    Authz: "estimate.approve", Version: "2",
    KeyedBy: func(r ApproveReq) string { return r.EstimateID },
}, func(ctx app.CtxRun, req ApproveReq) (Issued, error) {
    if err := pricing.Validate(ctx, req); err != nil { return Issued{}, err } // pure
    if err := proposals.Upsert(ctx, ctx.Tenant(), req); err != nil { ... }    // app DB, idempotent

    ok := app.Await(ctx, "owner-approval")        // durable promise: resolved once, duplicate-
    if !ok.Value { return Issued{}, app.Permanent(errDenied) } // delivery-safe, decision+resume atomic

    issued, oc := app.Effect(ctx, "issue-estimate", func(c context.Context) (Invoice, error) {
        return billing.Issue(c, ok.Payload)
    })
    if oc.Kind == app.Unknown { return Issued{}, errOutcomePending } // quarantined → reconciled → replayed
    return issued, nil
})
```

The Class D crash property, stated once because the engine makes it true everywhere: **if the process dies at any point, the engine re-executes the function from the top; completed durable boundaries return their journaled results (effects replay K5 outcomes, awaits return recorded resolutions), the first unresolved boundary parks the instance, and no business effect can duplicate and no committed decision can be lost.** The developer wrote a straight-line function; the engine supplied durability. That is the Restate insight adopted without its infrastructure: re-execution with journaled boundaries, implemented over K5/K6/K8 and the §11.2 wait/checkpoint machine — not a new event log.

The corresponding developer invariant is narrow and testable: **code between durable boundaries must be deterministic given prior boundary results** (no wall-clock, no randomness, no direct I/O — use `ctx.Now()`, put I/O behind `Effect`). The conformance suite proves it by double-execution comparison, so violations surface as generated test failures, not production incidents.

## 9. Operational verbs — generated, not coded

The engine runtime is compiled into the artifact (handoff independence is then structural: the app runs with Studio offline; the independence probe in conformance proves it per retrospect Lesson 10). The generated main exposes exactly these verbs; business code contains zero ingress, dispatch, or wiring:

```text
app serve                                  # Class A ingress (HTTP); all transports converge here
app tick <op> --fire <id>                  # Class B entry for the external scheduler / Studio
app batch <op> run | resume                # Class C entry; resume re-validates the input digest
app resolve <wf> <name> --value|--deny     # promise/signal/callback resolution, K3-enforced
app reconcile <ref> --confirmed|--failed --evidence <path>
app status [op|wf|batch|effects]           # the §7 introspection read models; Studio MCP reads the same
app secrets setup|doctor|validate|plan|fly-sync
```

Studio's MCP surface is **unchanged** from prompt68.1 §4 (pull/claim agent operations, bounded reads, `skills.list/get`): the agent world and the app world meet only at these read models and canonical dispatch. No new agent-facing tool is introduced by this API.

## 10. Enforcement: the retrospect lessons become unrepresentable

Three enforcement levels (locked): compile-time (capability types, generics, no transport/queue types in scope, spec bounds validated at registration), runtime (engine dispatch, K3 at ingress and effect boundaries, fencing at the store, effect gate, tri-state outcomes), admission/conformance (`evalkit` suites every generated app must pass: replay determinism, tenant isolation across every ingress, duplicate delivery, UNKNOWN-no-retry, stale-writer zero-write, driverless-work detection, crash-and-recover with real process replacement, exported-artifact independence).

Mapping the recorded incidents to structure:

| Lesson (retrospect) | Structural disposition in this API |
|---|---|
| L1 decision/continuation disconnected | Await resolution and wake record are written atomically by the engine; the developer cannot split them because the developer cannot touch either |
| L4 Unknown converted to Failed | `EffectOut` has no such conversion; same-site re-invocation returns the recorded UNKNOWN |
| L5 exactly-once overclaim | Keys are engine-composed; provider ambiguity surfaces only as the Unknown branch |
| L6 lease renewal ≠ write fence | Fencing exists only below the API; stale writes are rejected at the store |
| L7 driverless work | Adoption/detection is engine machinery; no handler can strand |
| L8 in-memory timers/signals | The only timer/signal API is the durable one; no other exists to misuse |
| L9 per-transport logic | There is no transport API; all ingress converges on one dispatch |
| L10 handoff independence | Engine compiled into the artifact + independence probe at admission |
| L11–L13 untrustworthy gates/baselines/green tests | Conformance results are part of the evidence bundle; baseline comparison by exact test identity is a gate requirement |
| L14 T1 absorbs business semantics | `app` calls frozen contracts; no T1 package changes |

## 11. Honest limits

Go cannot sandbox arbitrary in-process code: a determined handler can still import `net/http` or open raw connections. The enforcement claim is therefore precise — the API makes the safe path the *only expressible* path for everything the framework controls; admission (import rules, capability narrowing, DB roles, egress policy where required) makes bypasses detectable and inadmissible; and the fixture-provider harness fails any provider call made outside `Effect`. Determinism between boundaries is a proven invariant, not runtime magic: it is enforced by replay conformance, and the fixture clock makes it testable. None of this is hostility-proofing of adversarial code — that remains the deployment isolation layer's job, exactly as the locked direction states.

## 12. Sequencing and what this document does not authorize

This is a design artifact, not an implementation mandate. Per the locked sequencing: the Prompt77 R-track remediation closes first; the Application Contract and enforcement architecture are then the next explicitly planned and Owner-authorized evolution; Class D's engine internals arrive through WU-RTD under its existing gates (B/C COMPLETE verdict per the single definition, separate Owner authorization); Mom-n-Pop v2 migrates incrementally onto this API as the contract-native reference, preserving v1 regression coverage and keeping AI strictly optional. Until then, this document is the interface target that WU-RTD, WU-GEN, and the contract work units design against — it adds no package, no primitive, no authority, and authorizes no code.
