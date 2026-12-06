# Isolated Miniapp Application API — Implementation Plan v1

- Status: PLAN (planning-only track prompt78; no implementation authorized).
- Design authority: `plans/interface_consolidated.md` (frozen, sha256
  `643ddc15…`; see `plans/evidence/api-plan/design-v1.log`).
- Evidence base: `plans/evidence/api-plan/` (`baseline-v1.log`,
  `design-v1.log`, `archmap-v1.log`, `module-v1.log`, `compat-v1.log`).
- Baseline: `main` @ `9278e64` (dirty worktree preserved; P0 inventory).
- Non-goals (hard): no Studio/Kernel/T1/Mom-n-Pop/admit/CI/Taskfile/
  migration changes; no new Kernel primitives; no T1 catalogue
  expansion (15 locked); no second runtime/effect/idempotency/receipt/
  audit/retry authority; no Docker/Neon touched by THIS track (§H is
  future-implementation strategy); implementation forbidden until v0.1.0
  remediation completes AND this plan is ratified AND implementation is
  separately approved.

## A. Executive design decision

**Decision.** Adopt the authority's maximal-engine/minimal-API direction
(Claude architecture, compact contract): 4 execution classes, 5
registration forms, 5 typed contexts, 5 step verbs, 2 atomic
continuations, typed provider capabilities with engine-owned UNKNOWN.
The api/ module is a **facade + adapter layer** over frozen
Kernel K1–K8, the locked T1 catalogue, River (D1 delivery), and the
PG-native Class D engine. Everything the engine cannot infer stays in
`Spec`; everything else is engine/deployment policy.

**Design laws** (carried from the authority + P4 audit):

1. L1 facade-only: every public symbol maps to an existing mechanism
   (§C table); unmappable promises ship as UNAVAILABLE, never as
   unbacked API.
2. L2 compiler-first: capability boundaries the Go type system CAN
   enforce MUST be types (sealed contexts), not runtime flags.
3. L3 atomicity-honesty: same-tx is claimed ONLY where one pgx.Tx
   actually spans the work (A.+Start→B); D/C continuations are
   RELAYED (commit ⇒ continuation will occur), specified exactly.
4. L4 no-second-authority: journal states (K5), claims (K6), receipts
   (K8), River delivery (D1), durable steps (t1/durable), batch
   cursors (minirun) are the sole records. Adapters DRIVE and FEED;
   they never re-record.
5. L5 logical-not-provider exactly-once: R2 wording carries verbatim —
   exactly-once is a LOCAL claim+journal property, never a provider
   promise.
6. L6 Go-limits doctrine: typed contexts + admission + restricted DB
   roles + deployment controls. The plan's §G assigns each guarantee
   to exactly one enforcement level.

**Complete proposed API** (ILLUSTRATIVE — signatures unproven until
implementation + conformance; package `api`, module
`github.com/PithomLabs/miniapp-api` per §B/R1):

```go
// App + entry.
app := api.New("mom-n-pop", api.Schema(migrations))
api.Serve(app) // process entry: lifecycle + observe + serve + workers

// A — synchronous read (read-only tx) and write (read-write tx).
leadRef := api.Query(app, "lead.get",
    api.Spec[LeadQuery]{Permission: "lead.read"},
    func(ctx api.Reader, q LeadQuery) (Lead, error) {
        return leads.Find(ctx.DB(), q.ID)
    })
estRef := api.Command(app, "estimate.create",
    api.Spec[CreateEstimate]{
        Permission: "estimate.create",
        LogicalKey: func(in CreateEstimate) string { return "estimate:" + in.EstimateID },
        KeyedBy:    func(in CreateEstimate) string { return in.CustomerID }, // optional
    },
    func(ctx api.Writer, in CreateEstimate) (Estimate, error) {
        est, err := estimates.Create(ctx.DB(), in)
        if err != nil { return Estimate{}, err }
        _, err = api.Start(ctx, "followup-site", followupRef, Followup{EstimateID: in.EstimateID})
        return est, err
    })

// B — independently retryable background job (River delivers).
followupRef := api.Job(app, "followup.send",
    api.Spec[Followup]{
        Permission: "followup.execute",
        LogicalKey: func(in Followup) string { return "followup:" + in.EstimateID },
        Uses:       []api.Capability{mailer},
    },
    func(ctx api.Task, in Followup) error {
        _, err := api.Effect(ctx, "send", mailer, in)
        return err
    })

// C — durable batch (sequential v0; adapter Source + Item handler).
importsRef := api.Batch(app, "contacts.import",
    api.Spec[ImportRequest]{Permission: "contacts.import"},
    contactSource{},
    func(ctx api.Item, item api.Record[Contact]) error {
        _, err := api.Tx(ctx, "upsert", func(w api.Writer) error {
            return contacts.Upsert(w.DB(), item.Value)
        })
        return err
    })

// D — durable multi-step workflow (SHAPE GATED ON OWNER DECISION OD-1:
// function-with-verbs vs declared-steps; see §J. Function form shown.)
approvalRef := api.Flow(app, "estimate.approve",
    api.Spec[ApproveRequest]{
        Permission: "estimate.approve",
        LogicalKey: func(in ApproveRequest) string { return "estimate:" + in.EstimateID },
        KeyedBy:    func(in ApproveRequest) string { return in.EstimateID },
        Uses:       []api.Capability{billing},
        Version:    1, // int in Spec; decimal rendering to durable version string (F-D8)
    },
    func(ctx api.Run, in ApproveRequest) (Issued, error) {
        return approveEstimate(ctx, in) // Load/Tx/Effect/Wait/Sleep inside
    })

// Provider capability (non-generic registration face per F-D1;
// generic implementation constructor provided by api/).
type Mailer struct{ api.CapabilityOf[Followup, SendReceipt] }
```

## B. Isolation architecture

**Module boundary (P3 verdict: SEPARATE MODULE).** `api/go.mod` —
module `github.com/PithomLabs/miniapp-api` — requiring ONLY
`miniapp-kernel` + `miniapp-t1` (+ third-party pins shared with t1:
pgx/v5, river v0.51.2, otel) with RELATIVE replaces (`../kernel`,
`../t1`) for in-checkout development (estimator precedent). It MUST
NEVER require `miniapp-studio` (root): leaf-ward direction is
compiler-enforced; the nested module is skipped by root
`go test ./...` (zero Studio-suite interference); independent tags
version the developer API; exported Minipps pin versions (no
absolute replaces — the lane-module anti-pattern is forbidden).

**Package name (P4 R1): `api`, NOT `miniapp`.** `miniapp` collides
with the framework module path (`github.com/PithomLabs/miniapp`,
artifact/toolchain.go:14). `api.Query` / `api.Run` read cleanly and
no `package api` exists in-repo (verified).

**Directory structure** (all under root `api/`; public = godoc API,
private = internal/):

```
api/
  go.mod go.sum            # module miniapp-api (see above)
  README.md                # track pointer (this file's companion)
  IMPLEMENTATION_PLAN.md   # THIS plan (frozen once ratified)
  doc.go                   # package api overview + design laws
  app.go                   # New, Schema, Serve (entry), App
  spec.go                  # Spec[I], Ref[I], Capability face + CapabilityOf
  contexts.go              # Reader/Writer/Task/Item/Run + sealed verb ifaces
  register.go              # Query/Command/Job/Batch/Flow + registry + dup-panic
  verbs.go                 # Load/Tx/Effect/Wait/Sleep
  continue.go              # Start/Deliver
  contract.go              # registry → manifest/spec generator
  errors.go                # outcome taxonomy (definite-fail vs held vs busy)
  internal/
    execa/                 # Class A executor (tx open, KeyedBy lock, K3, dispatch)
    execb/                 # Class B host (River args/worker, Task verbs)
    execc/                 # Class C host (Source contract, RunBatch driver, digest)
    execd/                 # Class D host (GAP-1 resolution: steps or replay host)
    fx/                    # effect driver (DoEffect bridge, reconcile loop, resume)
    ids/                   # LogicalKey→K6 composition rule + EffectID derivation
    dsn/                   # DSN hygiene guard (P3 R2; parity-tested vs dbenv)
    relay/                 # C/D continuation relay jobs (create/signal/launch)
  conformance/             # api/ conformance suites (tenant/auth/dup/fence/UNKNOWN/
                           # resume/replay/determinism/cancel/version/recovery/export)
  testdata/                # fixtures incl. contract-generation golden files
  example/
    discharger/            # minimal 4-class Miniapp proving export independence
  evidence/                # api/-specific future evidence (red-green logs per phase)
```

Public surface: `api` root package ONLY (`App`, `Spec`, `Ref`,
`Capability`, 5 contexts, 5 registrations, 5 verbs, 2 continuations,
`Serve`, errors, `Record`, `Source`). Everything else is `internal/`
or test-only. No `export_test`, no public adapter knobs.

## C. Current-to-target architecture map

`Public API → api/ adapter → existing mechanism → authority → proof`.
Status: DONE / ADAPT / GAP. (Source: archmap-v1.log; file:line pins.)

| # | Public API | api/ adapter | Existing mechanism | Authority | Proof |
|---|---|---|---|---|---|
| C1 | Query/Command executor (tx open/commit, read-only vs read-write) | internal/execa | pgx tx (SET TRANSACTION READ ONLY for Query); NO engine executor exists | api/ (novel composition) | conformance: rollback-atomicity, RO-reject-write |
| C2 | Permission | registry check → K3 call | authz.Check/CheckTx + Policy data (estimator/policy.go precedent) | K3 | conformance: allow/deny/fail-closed across ingress |
| C3 | LogicalKey → identities | internal/ids composition rule | idempotency.Key + Claim/Complete/Fail/Adopt/Renew + Fence (idempotency.go) | K6 | conformance: dup-invocation dedup; concurrent same-key |
| C4 | KeyedBy serialization | lock in Command tx | pg_advisory_xact_lock(hash) — NEW use of a PG primitive (no existing aggregate lock; migrations-only precedent) | api/ (adapter-owned) | conformance: concurrent same-aggregate serializes; no deadlock |
| C5 | Uses allowlist | registry check at Effect entry | none (novel enforcement) | api/ | negative test: unlisted capability refused |
| C6 | Job delivery/schedule/retry | internal/execb args+worker | River + t1/river Runner/FencingMiddleware/MaxAttempts/sweep (adapter.go, resume.go) | River per D1 | conformance: redelivery dedup, stale-worker fence |
| C7 | Task verbs (Load/Tx/Effect) | internal/execb + fx | K6 claims + DoEffect + journal + receipts + providerkit.Ambiguous | minirun/K5–K8 | conformance: UNKNOWN park + reconcile + resume |
| C8 | Batch run | internal/execc Source + driver | minirun.RunBatch + CursorStore + cancel (batch.go, cursors.go) | kernel/minirun + pgstore | conformance: crash/resume, digest-mismatch refuse |
| C9 | Input digest | digest rule (canonical JSON) | Cursor.ItemsDigest persist + VERIFY (batch.go:284-287) | kernel/minirun | negative test: changed input refused on resume |
| C10 | Item verbs | internal/execc + fx | same as C7 | minirun/K5–K8 | same as C7 |
| C11 | Flow steps/waits/signals/timers | internal/execd (GAP-1 shape) | t1/durable Runtime+Store (fence/CAS/Checkpoint/ParkWait/sweeps/Cancel/AdoptVersion) + t1/river drivers | t1/durable + River | conformance: signal/timer/cancel/version/recovery |
| C12 | Run verbs | internal/execd + fx | GAP-1: verb-site history has NO engine store (per-step Prior/StepRecord only) | DECISION OD-1 | gated: conformance TBD by OD-1 |
| C13 | D-Tx atomicity | internal/execd | GAP-2: Store has NO tx participation (cf. DecideTx/EnqueueTx precedents) | DECISION OD-2 | coordinated-not-atomic semantic + proof, or frozen change |
| C14 | Capability Call/Reconcile/Classify | internal/fx bridge | DoEffect/AdoptAndDecide/DoReconcile/quarantine + Sender.Query pattern + Ambiguous | minirun/K5–K8 + providerkit | conformance: UNKNOWN lifecycle end-to-end |
| C15 | Reconcile loop + resume | internal/fx loop | DoReconcile + evidence (mechanism DONE; loop is Miniapp-userland today: followup/, approval/) | api/ drives, minirun decides | conformance: reconcile-then-resume; unresolvable-held |
| C16 | Start→B same-tx | continue.go | river.EnqueueTx in Command pgx.Tx (adapter.go:154) | River | conformance: commit ⇒ job; rollback ⇒ absent |
| C17 | Start→C/D, Deliver relayed | internal/relay jobs | EnqueueTx(relay) + idempotent apply (Create-by-ID, InsertSignal, batchKey) | River + durable | conformance: commit ⇒ eventual continuation; exactly-once apply |
| C18 | Version | itoa rendering (F-D8) | Definition.Version + AdoptVersion + skew-hold (string) | t1/durable | conformance: skew-held; adopt-resumes |
| C19 | Registry → Contract | contract.go generator | admit.Manifest schema (admit.go:50; truth stays Studio) | Studio/admit (api/ generates) | root-side admit test over api/testdata fixture (future integration) |
| C20 | Entry Serve(app) | app.go | t1/lifecycle + observe.Setup + httpbound + river Runner (estimator main/wire precedent) | T1 | example boots; graceful shutdown; export build |
| C21 | Tenant/principal | executor wiring | K1/K2 + t1/identity (RequireTenant, Delegate, carriers) | K1/K2 | conformance: isolation across tenants |
| C22 | Telemetry | executor spans | t1/observe (Setup/Start/Emit/Counter/correlation) | T1 | spans present; no business-code setup |
| C23 | DSN hygiene | internal/dsn guard | dbenv/neon.go + bind.go (Studio-side; api/ CANNOT import) | api/ guard, dbenv owner | parity test vs dbenv behavior (root-side) |
| C24 | Batch/Job/D budgets | engine defaults (NOT Spec) | BatchPolicy (MaxItems/Payload/Duration/Timeouts/Lease; CONCURRENCY=1 v0), River MaxAttempts, durable MaxAttempts | respective engines | config-surface test: no Spec plumbing accepted |

Gaps/prerequisites summary: GAP-1 (OD-1) and GAP-2 (OD-2) gate Class D
phases; C4/C5/C23 are adapter-owned designs with conformance proofs
(no owner decision, but no silent semantics either); C19's root-side
proof is future owner-authorized integration (§I).

## D. Public API contract

**Registration semantics.** `Query/Command/Job/Batch/Flow(app, name,
spec, …)` register at bootstrap (before `Serve`). Names are app-unique;
DUPLICATE registration panics (fail-fast programming error). Each
returns a typed `Ref[I]` binding the input type for `Start` call sites.
`Flow` ≠ entry: entry is `Serve(app)` (P4 R2 resolved).

**Spec fields** (exactly; F-D1/F-D8 applied):

- `Permission string` — required, K3-checked on every invocation.
- `LogicalKey func(I) string` — optional EXCEPT where the class
  requires dedup/identity (Command-with-Start, Job, Flow): business
  sameness; engine composes internal IDs (C3).
- `KeyedBy func(I) string` — optional aggregate serialization (C4).
- `Uses []Capability` — capabilities the handler may invoke (C5;
  non-generic registration face: `Name() string` + sealed marker;
  typed behavior via `CapabilityOf[Req, Resp]` implementation helper).
- `Version int` — Class D ONLY (other classes: must be zero, else
  registration panics); decimal rendering to the durable version
  string (F-D8).

**Operation references.** `Ref[I]` is opaque, comparable, and the ONLY
`Start` target (no stringly-typed dispatch). Refs also address
contract generation (C19).

**Context capabilities** (compiler-enforced per §ctx matrix):

- `Reader`: `DB()` (read-only tx handle). No verbs.
- `Writer`: `DB()` (read-write tx handle). No verbs (it IS the tx).
- `Task`: `Load`, `Tx`, `Effect`. No `Wait`/`Sleep` (compile error).
- `Item`: `Load`, `Tx`, `Effect`, plus the current `Record[T]`.
- `Run`: `Load`, `Tx`, `Effect`, `Wait`, `Sleep` (shape per OD-1).

**Step verbs.** `Load(ctx, site, readFn)` recorded read;
`Tx(ctx, site, fn(w Writer))` atomic app-tx (D-scope per OD-2);
`Effect(ctx, site, cap, req)` journaled external call;
`Wait(ctx, site, channel)` durable signal wait (single channel;
deterministic per site; OR-waits UNSUPPORTED — two-step pattern);
`Sleep(ctx, site, duration)` durable timer (site REQUIRED — F-D3
resolved: the authority's siteless form is rejected as
unimplementable against replay/timer identity).

**Atomic continuations.** `Start(w Writer, site, ref Ref[I], input I)
(execID string, err error)` (all classes as target);
`Deliver(w Writer, flowID string, channel string, value any) error`
(D waits). `Start` returns the assigned execution identity, derived
deterministically from the target's LogicalKey composition (C3) —
for D the durable workflow ID, for C the batch run ID, for B the job
execution key. The D workflow ID is passed VERBATIM to `Deliver`
(which addresses `(flowID, channel)`); because derivation is
deterministic, a caller may also re-derive the ID instead of
threading the return value, and `Deliver` may reference a workflow
whose relayed creation is still pending (durable InsertSignal-
before-create semantics, verified + specified in WU-6.3).
Semantics: Start→B same-tx (L3); Start→C/D and Deliver RELAYED
(commit ⇒ continuation will occur; pending window visible;
idempotent apply). Duplicate `Start` (same LogicalKey) returns the
EXISTING execID with nil error (no second execution). F-D4/F-D5
resolved: `operation` is `Ref[I]`, `input` is JSON-marshalable `I`,
`flow` is the assigned workflow ID, `signal` is (channel, JSON
payload).

**Capability interface** (F-D1 applied):

```go
type Capability interface { Name() string; seal() }  // registration face
type CapabilityOf[Req, Resp any] struct { … }        // typed impl helper
// Engine calls (via fx bridge): Call(ctx, req, effectID) (Resp, error);
// Reconcile(ctx, req, effectID) (Resp, Outcome, error); Classify(err) Outcome.
```

Business code sees confirmed results or definite failures ONLY —
never unresolved UNKNOWN (parked + reconciled + resumed, or held for
authorized intervention). Exactly-once is LOGICAL (L5).

**Errors and outcomes.** Taxonomy: `OK(confirmed)` / `Failed(definite,
business-handlable)` / `Held(needs intervention)` / `Busy(retryable
fence/busy — engine-retried, never business-visible except via
deadline)`. UNKNOWN is an ENGINE state, not a public outcome.

**Application entry.** `Serve(app)` — wires lifecycle, observe,
migrations bootstrap, HTTP (A ingress), River workers (B/C-relay/D
drivers), sweeps; graceful shutdown. `New(name, Schema(...))` builds
the registry.

**Contract generation + compatibility.** `api contract` (generator API,
not CLI) emits versioned `miniapp.json` + spec from the registry;
schema version pinned; drift against admit/ detected root-side (C19).
Compat rules: operation names stable; Spec.Version monotonic per Flow;
removing an operation is a MAJOR contract break (admission rejects
dangling River/durable drivers).

**Guarantees / non-guarantees.** Guarantees: §C proofs. Explicit
NON-guarantees: no provider-level exactly-once; no OR-waits; no
parallel batch items (v0 bound=1); no D same-tx (unless OD-2a lands);
no sandboxing of business code (Go-limits doctrine — admission +
roles + deployment carry it); `DB()` handles must not escape their
callback (admission rule, not compiler).

## E. Four-class implementation design

### Class A — Query/Command (executor: internal/execa)

Registration: immediate (no durable record). Execution: ingress (HTTP
via httpbound) → identity (K1/K2/t1-identity) → K3 Permission check →
open tx (RO for Query incl. SET TRANSACTION READ ONLY; RW for Command)
→ KeyedBy advisory-xact-lock (if set) → handler → commit/rollback.
Identity: LogicalKey→K6 claim when dedup required (concurrent same-key
⇒ one winner, rest deduped/conflict per op config… NOTE: conflict-vs-
dedup return shape is a §D detail the plan fixes as: second concurrent
caller gets the winner's result (dedup), NOT an error). Authorization:
K3 per invocation, fail-closed. Tx boundaries: single pgx.Tx per
invocation; Start→B enqueued in-tx (C16). Concurrency: KeyedBy
serializes aggregates; otherwise PG MVCC. External effects: FORBIDDEN
(compiler: no Effect on Reader/Writer). Recovery: N/A (bounded sync;
client retries with same LogicalKey dedup). Cancellation: ctx cancel ⇒
rollback. Version: N/A. Conformance: §G A-rows. Deps: WU-2.1/WU-2.2
(§F); blockers: none (all ADAPT).

### Class B — Job (host: internal/execb + fx)

Registration: Ref + River args kind `api.job:<name>` (versioned kind
namespace; River 0.51.2). Execution: River delivers → fencing
middleware (existing) → K3 check → Task verbs → ack/retry. Identity:
LogicalKey→K6 + River idempotency (dedupe window = engine default).
Authorization: K3 at enqueue-admission AND at execution (tenant from
job args, middleware-verified). Tx: per-verb txs (Task.Tx opens
bounded txs; cross-verb atomicity NOT promised). Concurrency: River
workers + KeyedBy (Job-level KeyedBy ⇒ advisory lock at execution).
Effects: §fx lifecycle (UNKNOWN parks the JOB: error + reconcile
worker resumes via re-enqueue, idempotent). Recovery: River retries +
sweep redrive (existing). Cancellation: River cancel + K6 fail.
Version: job-args schema version (minor-evolvable; breaking ⇒ new op
name). Conformance: §G B-rows. Deps: fx (phase 3) before host.
Blockers: none.

### Class C — Batch (host: internal/execc + fx)

Registration: Ref + Source binding. Source contract (ADAPT, novel):
`Describe() (batchKey derivation, canonical input)` — deterministic
re-derivation from (tenant, request) + canonical-JSON digest rule
(contacts precedent). Execution: Start→C relay creates the run; River
driver job calls RunBatch(items from Source, BatchPolicy engine
defaults, C24); Item handler wraps BatchFunc with Item verbs.
Identity: batchKey (LogicalKey-derived) + per-record IDs (Source-
defined, uniqueness-admitted). Authorization: K3 at launch + driver.
Tx: per-item txs via Item.Tx; cursor+report atomicity is engine
(RunBatch). Concurrency: SEQUENTIAL v0 (engine bound=1; plan states
it; parallelism is future engine work, NOT api/ scope). Effects:
§fx per item. Recovery: same-batchKey resume (digest-verified,
cursor-offset, idempotent claims). Cancellation: minirun cancel
(cursor parks; resume-or-abandon is operator decision). Version:
Source schema version. Conformance: §G C-rows. Deps: fx, relay. No
second batch engine (RunBatch is the sole runner).

### Class D — Flow (host: internal/execd + fx; GATED)

Registration: Ref + durable Definition (translation per OD-1).
Execution/auth/tx/concurrency/effects/recovery/cancel/version: per
§C C11–C13/C18 + §d audit; waits single-channel deterministic;
timers stored-deadline-wins; fencing BusyError-retry; skew-held
versions; UNKNOWN via §fx with D-park (hold) + resume-by-signal/
sweep. Identity: LogicalKey-derived workflow ID (stable across
retries; duplicate Start ⇒ existing ID, no second workflow).
Conformance: §G D-rows. Deps: OD-1 + OD-2 decisions, fx, relay.
Blockers: OD-1 (shape), OD-2 (Tx semantic) — §J.

## F. Dependency-ordered implementation phases

Phase order is TECHNICAL, not numerical-convenience: 0→1→2→3→{4,5}→
6(gated)→7→8→9→10→11. Dependency graph:

```
PH0(isolation) → PH1(registry) → PH2(A) → PH3(fx) → PH4(B) ─┐
                                              └→ PH5(C) ─┤
PH3 + OD-1 + OD-2 → PH6(D) → PH7(relay/C19-proof-shape) → PH8(contract)
→ PH9(conformance-harness) → PH10(example/export) → PH11(docs/release)
(PH7 relay C-early: Start→C relay ships with PH5; Start→D/Deliver with PH6;
 PH7 finalizes + proves all three. PH9 harness starts at PH2, completes here.)
```

Conventions per work unit: unique ID, objective, exact api/ paths,
existing contracts depended on, implementation notes, acceptance
criteria, ±regression tests, conformance evidence, deps/blockers,
out-of-scope. ALL implementation work carries red-green TDD with
evidence under `api/evidence/` (phase logs), Docker-first per §H.

### PH0 — API isolation + module boundary

- WU-0.1 module scaffold. Objective: create api/go.mod (module
  miniapp-api; requires kernel+t1+pgx+river+otel; relative replaces
  ../kernel ../t1 for dev), doc.go (design laws), README pointer.
  Contracts: t1/go.mod + kernel/go.mod shapes (precedent). Accept:
  `cd api && go build ./...` green; root `go build ./...` + `go test`
  ./... output IDENTICAL to pre-api baseline (nested-module skip
  proven by diff); api/ requires NOTHING root-side (go list check).
  Tests: +scaffold builds; −(negative) a probe import of any
  miniapp-studio package FAILS go build (test asserts the failure…
  implemented as a scripted check, not a committed import). Evidence:
  api/evidence/ph0-v1.log. Deps: none. Out: any API types.
- WU-0.2 isolation gates. Objective: api/-local checks (forbid
  miniapp-studio imports; forbid absolute replaces; catalogue
  untouched). Accept: check script green; documented in README.
  Evidence: same log. Out: root CI wiring (explicitly §I future).

### PH1 — Contract types + registration

- WU-1.1 Spec/Ref/registry. Paths: spec.go, register.go, errors.go.
  Objective: Spec[I] (5 fields, D-only Version enforced), Ref[I],
  Query/Command/Job/Batch/Flow registrars, dup-panic, name validation
  (bounds mirror K5/K6 key rules). Contracts: none (novel). Accept:
  5 forms register; dup panics; bad names rejected; zero-Value Spec
  usable for Query. Tests: +all forms; −dup, −empty name, −Version
  on non-D, −nil handler. Evidence: api/evidence/ph1-v1.log. Deps:
  PH0. Out: execution, contract emission.
- WU-1.2 internal/ids. Objective: LogicalKey→K6 composition rule
  (tenant/op/exec/site; length-prefix framing per EffectKey
  precedent) + EffectID derivation. Contracts: K6 Key/Validate/
  MaxKeyLen. Accept: golden vectors (incl. separator-collision
  pairs distinguished); oversize rejected. Tests: +vectors;
  −aliasing pair, −oversize. Evidence: same log. Out:store writes.

### PH2 — Class A Query/Command (+ Start→B path TBD in PH4)

- WU-2.1 execa executor. Paths: internal/execa/, contexts.go (Reader/
  Writer). Objective: tx-per-invocation (RO/RW), identity wiring,
  K3 check, KeyedBy advisory-xact-lock, handler dispatch, commit/
  rollback mapping to errors.go taxonomy. Contracts: K1/K2/K3,
  t1/identity, pgx.Tx. Accept: Query rejects writes (RO tx error
  surfaced, not masked); Command commits atomically; denied ⇒
  fail-closed error (no handler run); KeyedBy serializes (parallel
  test). Tests: +commit/rollback/deny/RO-allow-reads; −write-in-
  Query, −deny-runs-handler, −lock-escape-after-rollback. Evidence:
  api/evidence/ph2-v1.log (Docker PG18 per §H; PG16 retired 2026-12-04). Deps: PH1. Out:
  HTTP ingress (PH10 example wires httpbound; executor is
  transport-free), Start (PH4/PH7).
- WU-2.2 A conformance slice. Objective: §G A-rows as runnable suite
  (tenant isolation, authz matrix, dup-LogicalKey dedup, rollback
  atomicity). Accept: suite green on Docker PG18. Out: B/C/D rows.

### PH3 — Typed effect capability + safety boundary

- WU-3.1 Capability face + fx bridge. Paths: spec.go (Capability/
  CapabilityOf), internal/fx/. Objective: non-generic registration
  face (F-D1), typed helper, Call→DoEffect bridge (site keys via
  ids), Classify→Ambiguous composition, journal-state mapping to
  errors.go. Contracts: minirun.DoEffect/AdoptAndDecide, K5/K6/K8,
  providerkit.Ambiguous. Accept: confirmed/failed/UNKNOWN paths each
  covered; unlisted-capability refused (C5); R2-worded outcomes.
  Tests: +3 paths; −unlisted use, −Classify-masking-ambiguous. Deps:
  PH1. Out: reconcile loop (WU-3.2).
- WU-3.2 reconcile loop + resume/hold. Objective: UNKNOWN→
  Reconcile-evidence→DoReconcile→resume; unresolvable→held +
  operator API (inspect/hold/resolve — Miniapp-facing, narrow).
  Contracts: DoReconcile, quarantine precedent, River re-enqueue
  (B), durable Signal (D). Accept: reconciled resumes exactly once;
  poison-evidence rejected; held visible with evidence. Tests: +loop
  incl. crash-between-reconcile-and-resume (idempotent); −blind-
  resubmit, −resolve-without-evidence. Evidence: api/evidence/ph3-
  v1.log. Out: class hosts.

### PH4 — Class B Job

- WU-4.1 execb host + Task verbs. Paths: internal/execb/, verbs.go
  (Load/Tx/Effect), continue.go (Start→B). Objective: River kind
  namespace + worker (fencing middleware reuse), Task contexts, K3
  at enqueue+execute, EnqueueTx Start path (C16). Contracts: t1/river
  Runner/Client/middleware, D1 ruling. Accept: Job runs via River;
  redelivery dedups; stale worker fenced (BusyError path); Start→B
  commit/rollback semantics proven. Tests: +delivery/retry/dedup/
  fence; −tenant-spoof args, −enqueue-without-tx-on-Start-path.
  Evidence: api/evidence/ph4-v1.log. Deps: PH2 (Writer tx for
  Start), PH3. Out: C/D relays.
- WU-4.2 B conformance slice (§G B-rows). Accept: green Docker
  PG18. Out: the rest of §G.

### PH5 — Class C Batch

- WU-5.1 Source contract + digest rule. Paths: spec.go (Record/Source
  public faces), internal/execc/. Objective: Source interface (determin-
  istic re-derive + canonical-JSON digest), batchKey derivation,
  record-ID uniqueness admission rule (static check spec for §I).
  Contracts: Cursor.ItemsDigest verify (batch.go:284-287). Accept:
  digest stability vectors; changed-input resume refused (engine
  proof). Tests: +vectors; −nondeterministic source detected (test
  double). Deps: PH1. Out: driver.
- WU-5.2 execc driver + Item verbs + Start→C relay (early).
  Objective: relay job (create run) + River driver → RunBatch with
  engine BatchPolicy defaults (C24, concurrency=1 stated) + Item
  handler wrap. Contracts: RunBatch, CursorStore, cancel, River.
  Accept: full batch → report; crash mid-run resumes without
  reprocessing (proof test with injected crash); cancel parks.
  Tests: +resume/partial-failure(Abort+Continue)/cancel; −digest-
  changed resume, −second-engine (code-review gate: execc contains
  NO cursor/progress persistence of its own — asserted by a source
  scan test). Evidence: api/evidence/ph5-v1.log. Deps: PH3, PH4
  (relay pattern). Out: D.

### PH6 — Class D Flow (GATED on OD-1 + OD-2)

- WU-6.1 execd host per OD-1. Paths: internal/execd/, verbs.go
  (Wait/Sleep), contexts.go (Run). Objective: implement the DECIDED
  shape — (a) declared-steps translation to durable Definition, or
  (b) replay host + adapter verb journal (with the §J-recorded
  rationale + new-table migration design if (b)). Contracts:
  t1/durable Runtime+Store, river drivers. Accept: Flow runs end to
  end (signal+timer+effect+version paths); fencing/versions/cancel
  behave per C11/C18. Tests: +each verb + park/resume + skew-hold +
  adopt; −channel-switch (engine rule), −OR-wait expression.
  Evidence: api/evidence/ph6-v1.log. Deps: OD-1, OD-2, PH3. BLOCKED
  until decisions recorded. Out: anything beyond the decided shape.
- WU-6.2 D-Tx per OD-2. Objective: implement the DECIDED semantic —
  (b) coordinated-not-atomic + idempotence discipline + admission
  rule, or (a) durable tx-participation (requires the frozen-contract
  change to have LANDED — verify, never assume). Accept: crash-window
  tests prove the SPECIFIED semantic exactly (same-tx claimed ONLY
  under (a)-landed). Tests: +window tests; −silent uncoordination
  (a test that FAILS if app-write and checkpoint can diverge
  undetectably — under (b) divergence must be DETECTED+healed).
  Out: weakening the spec to fit the code.
- WU-6.3 Start→D/Deliver relays + D conformance slice. Objective:
  relay jobs (create/signal) + idempotent apply + §G D-rows. Accept:
  commit⇒continuation proven; dup-Start⇒same ID; Deliver-before-
  create handled (durable InsertSignal semantics — verify + specify).
  Tests: +all; −lost-continuation (kill relay worker mid-flight).
  Deps: WU-6.1. Out: §G completeness (PH9).

### PH7 — Continuations finalization

- WU-7.1 relay hardening + proofs. Paths: internal/relay/. Objective:
  unify B(same-tx)/C/D(relayed) Start + Deliver under one tested
  semantic doc (in-code); relay-worker crash tests; poison-relay
  quarantine. Accept: the three-path matrix green (commit/rollback ×
  B/C/D + Deliver). Tests: +matrix; −relay-without-idempotency-key.
  Evidence: api/evidence/ph7-v1.log. Deps: PH4–PH6. Out: contract.

### PH8 — Application Contract generation

- WU-8.1 contract.go. Objective: registry → versioned miniapp.json +
  spec emitter; schema version pin; golden files in testdata/.
  Contracts: admit.Manifest JSON shape (READ-ONLY reference; truth
  stays Studio). Accept: goldens byte-stable; unknown-field policy
  specified. Tests: +emission incl. all 4 classes; −schema drift
  (emitter validates against the pinned schema doc). Evidence:
  api/evidence/ph8-v1.log. Deps: PH1 (registry), PH4–6 (class
  coverage). Out: root-side proof (listed §I, owner-authorized).
- WU-8.2 compatibility rules. Objective: name-stability, Version
  monotonicity, removal=MAJOR checks (generator-side). Accept: rule
  tests. Out: Studio enforcement (admit-side, §I).

### PH9 — Conformance + admission completion

- WU-9.1 conformance/ suite completion. Objective: every §G row
  runnable (harness begun PH2, extended per phase; THIS unit closes
  gaps + the cross-class rows: tenant/authz-everywhere, fencing,
  UNKNOWN, cancel/expiry races, fresh-conn recovery, export-
  independence-of-artifact, no-Studio-dep). Accept: FULL suite green
  Docker PG18. Tests: the suite IS the tests (+ per row; − per
  row where a negative exists). Evidence: api/evidence/ph9-v1.log.
  Deps: PH2–PH8. Out: Neon (§I-gated future).
- WU-9.2 admission-rule specs. Objective: write (NOT implement —
  admit/ is frozen) the admission rules api/ requires (no raw
  clients/drivers/goroutines in D; DB()-escape; deterministic
  sources; Uses-oracle) as a spec doc for the §I admit work.
  Accept: spec reviewed against existing admit checks (no invented
  check names; each rule names its base check or NEW). Out: admit/
  edits (forbidden).

### PH10 — Independent example + export proof

- WU-10.1 example/discharger. Objective: minimal 4-class Miniapp
  (lead.get Query, estimate.create Command+Start, followup Job,
  contacts Batch, approval Flow) with HTTP ingress + worker + tests.
  Accept: boots via Serve; exercises every verb; hermetic tests green.
  Deps: PH2–PH8. Out: Mom-n-Pop changes (untouched, forever).
- WU-10.2 export proof. Objective: copy example OUT of the checkout;
  replace versions-for-replaces; offline build+vet+suite; vendor
  audit (Studio excluded — estimator R4 precedent). Accept: the
  R4-PROBE-shaped battery green outside the checkout (Docker PG).
  Tests: the battery. Evidence: api/evidence/ph10-v1.log. Out: Neon
  legs (owner-terminal future), publication.

### PH11 — Documentation, versioning, release readiness

- WU-11.1 docs. Objective: api/ godoc completeness, 4-class guide,
  deployment contract (roles, budgets, DSN, verify-full), error-
  taxonomy reference, non-guarantees page. Accept: every public
  symbol documented; guide reviewed against implementation (no
  invented behavior). Out: Studio docs edits.
- WU-11.2 release readiness. Objective: tag/version policy, changelog
  shape, go/no-go checklist (all §K criteria), handoff note for the
  §I integration track. Accept: checklist present with EVIDENCE
  POINTERS per item (no prose-only claims). Evidence: api/evidence/
  ph11-v1.log + checklist. Out: tagging/publishing (owner acts).

## G. Conformance and verification

Every row names its enforcement level: CT compile-time, RT runtime,
SA static-analysis/admission, CF conformance-test, DP deployment.
Rows marked (NEG) are negative tests (must-fail proves the boundary).

**Cross-class.**

- Tenant isolation (CF): A/B/C/D ops across two tenants; no
  cross-read, cross-signal, cross-claim. (NEG) spoofed tenant in B
  args / D signal rejected.
- Authorization matrix (CF+RT): allow/deny/fail-closed per class ×
  ingress (HTTP A, enqueue B/C/D, relay, operator API).
- Duplicate + concurrent invocation (CF): same LogicalKey twice ⇒
  dedup (A-second-gets-result, B/C/D idempotent); concurrent ⇒ one
  winner. KeyedBy: same aggregate serializes (CF); different
  aggregates parallel (CF).
- Logical identity stability (CF): golden vectors incl. separator
  collisions; oversize rejected (NEG).
- Stale-worker fencing (CF): killed-then-redelivered B/C/D turns ⇒
  BusyError + winner-only progress (reuses K6/durable fence proofs
  via composition tests, not re-proof).
- No Studio dependency (CF+SA): api/ testdata Miniapp builds with
  Studio ABSENT (module-cache-only); source scan rejects
  miniapp-studio imports (NEG).
- Fresh-connection recovery (CF): close all pools mid-run (B/C/D),
  reopen, prove resume (no in-memory progress dependence).

**Class A.**

- Rollback atomicity (CF): handler error ⇒ zero effects incl. no B
  job (Start→B rollback leg); commit ⇒ job exactly once.
- Read-only Query (CF+RT): write attempt in Query ⇒ engine error
  surfaced (NEG); DP: RO role cannot write even if the tx flag is
  bypassed (deployment test).
- Forbidden verbs (CT): `Effect/Wait/Sleep/Tx/Load` unnameable from
  Reader/Writer — proven by NEG compile tests (testdata packages
  that MUST fail `go build`; harness asserts failure).

**Class B/C effects.**

- UNKNOWN quarantine + reconciliation (CF): ambiguous provider ⇒
  parked; Reconcile-evidence ⇒ resumed exactly once (incl. crash
  between reconcile and resume); poison evidence rejected (NEG);
  unresolvable ⇒ held with evidence for operator.
- No blind resubmission (CF+NEG): UNKNOWN NEVER retried as failed.
- Logical-not-provider wording (SA): source scan rejects
  "exactly-once" claims without the logical qualifier (docs + code).

**Class C.**

- Crash/resume without reprocessing (CF): kill mid-batch ⇒ resume
  completes remainder; done items skipped by claim (proof, not mock).
- Input integrity (CF): changed input on resume ⇒ engine refuses
  (ItemsDigest);
- Partial failure (CF): OnError Abort parks-on-item; Continue
  reports all item errors.
- Sequential bound (CF+SA): concurrency=1 asserted (policy test +
  source scan rejecting parallel-runner additions).
- No second engine (SA): execc owns no cursor/progress tables (NEG
  source scan).

**Class D (gated on OD-1/OD-2; rows adapt to the decided shape).**

- Wait/signal/timer (CF): Deliver-before-create + create-before-
  Deliver orders; timer fires on stored deadline; µs truncation
  parity.
- Cancel + expiry races (CF): cancel-during-park ⇒ terminal wins;
  late signal after cancel ⇒ refused, never resurrected.
- Version compatibility (CF): skew-held; AdoptVersion resumes;
  reorder-across-adopt stays human-reviewed (explicit residual).
- Determinism discipline (SA+CF): no wall-clock/rand/raw-clients in
  D logic (admission rules per WU-9.2); deterministic wait targets
  (NEG: channel-switching test double refused or engine-detected).
- D-Tx semantic (CF): the OD-2-specified crash-window behavior
  proven EXACTLY (same-tx iff OD-2a landed; else detect+heal path).
- Verb-sites (CF): per OD-1 — (a) step translation fidelity; (b)
  journal skip-on-replay + Park fidelity.

**Contract/export.**

- Contract goldens (CF): registry→manifest byte-stable; drift vs
  pinned schema fails (NEG).
- Export independence (CF): WU-10.2 battery outside the checkout.

## H. Docker-first verification strategy

Standing order preserved: ALL feasible local PG testing passes on
Docker Postgres BEFORE any Neon interaction. (This track touches
neither; this section binds FUTURE implementation.)

- Required version from the repo matrix: PG18 (kernel PG suites
  target the PG18 branch — Taskfile.kernel.yml; dbenv gates PG18
  for Neon prod; miniapp1 precedent: postgres:18-alpine).
  PG16 retired repo-wide 2026-12-04 (owner decision); prompt77 S0
  dual-version record stands as point-in-time archive. Future api/
  Docker fixtures: `postgres:18-alpine` (implementation resolves
  the exact tag + records).
- Every PH2–PH10 DB-touching suite runs against BOTH disposable
  local containers FIRST. Proof-of-target: each suite logs
  `SELECT version()` major + a container-marker (implementation
  asserts major ∈ {16,18} AND non-Neon endpoint — values redacted,
  verdict recorded).
- Local gates complete (api/ suites + WU-0.1 root-diff check)
  BEFORE any Neon proposal. ANY local failure, wrong-DB detection,
  or unavailable Docker ⇒ HARD STOP with the exact blocker; Neon
  stays locked.
- Neon (future, owner-authorized, separate approval): hosted
  integration proof ONLY (mirroring the R3-NEON/R4-PROBE/R10-LIVE
  owner-terminal pattern): test branch, verify-full preserved,
  transcripts pasted, agent files. No prod migration/deploy/commit/
  tag/push in the api/ track.
- Production `sslmode=verify-full` + endpoint verification stay
  mandatory (internal/dsn guard + deployment contract; parity vs
  dbenv proven root-side per C23).

## I. Studio integration boundary

Four planes (never confused):

1. Developer-facing API = this plan's `api` package (intent).
2. Miniapp runtime engine = kernel/minirun + T1 + River + PG (mechanics).
3. Studio control plane = root module (admission, codegen, release, ops).
4. Generated Miniapp data plane = exported Miniapp (api/ + engine only).

Studio consumes WITHOUT coupling: codegen EMITS api/-target source
(string-level; no Studio→api import); admission VALIDATES the emitted
manifest (existing admit/ + NEW api/-driven rules as separate work);
packaging/export treats api/ as a versioned dependency. The Studio
build NEVER requires api/ (P3 axis 6).

Future integration points OUTSIDE api/ (each needs SEPARATE owner
authorization; explicitly NOT in PH0–PH11):

- INT-1: root-side admit test proving C19 (manifest fixture from
  api/testdata admitted green) + drift alarm.
- INT-2: new admission rules per WU-9.2 spec (admit/ implementation).
- INT-3: DSN parity test (dbenv behavior vs internal/dsn guard).
- INT-4: root Taskfile/CI wiring for the api/ module (until then,
  api/ recipes live INSIDE api/ and run via `cd api`).
- INT-5: codegen templates targeting api/ (generate/ work).
- INT-6: Neon hosted proof legs (owner-terminal, §H).

## J. Risks, structural blockers, go/no-go gates

**Owner decisions (implementation BLOCKED until recorded):**

- OD-1 GAP-1 Flow shape: (a) declared-steps translation (CHANGES the
  authority's function form — needs explicit authority amendment) vs
  (b) replay host + adapter verb journal (keeps the function form;
  adds adapter-owned persistence + migration surface). Evidence:
  compat §d. Recommendation: NONE in-plan (genuine fork; both
  plannable; owner weighs API purity vs new persistence). PH6 gated.
- OD-2 GAP-2 D-Tx semantic: (a) authorize a durable tx-participation
  contract change (frozen T1 change — needs T1-authority process, NOT
  just this track's owner) enabling true same-tx, vs (b) specify
  coordinated-not-atomic + idempotence discipline (plannable now, no
  frozen change). Recommendation: (b) now, (a) as flagged future.
  WU-6.2 gated.

**Risks (owned, mitigated in-plan):**

- R-ADM: api/ needs new admission rules but admit/ is frozen ⇒
  mitigated by WU-9.2 spec + INT-2 (no silent enforcement gap;
  D-determinism rows stay SA-gated until INT-2 lands).
- R-DRV: C19 drift between emitter and admit truth ⇒ mitigated by
  pinned schema + INT-1 alarm; generator fails closed on unknown fields.
- R-KEY: KeyedBy hash collisions / lock-ordering deadlocks ⇒
  mitigated by 64-bit hash + single-lock-per-tx rule + contention
  conformance (C4 proof).
- R-REL: relayed continuations' pending window surprises operators ⇒
  mitigated by visible relay-state + exactly-once apply proofs (C17).
- R-EXP: export independence rots (absolute replaces creep back) ⇒
  mitigated by WU-0.2 gate + WU-10.2 battery.
- R-SCP: pressure to add Spec knobs (retry/timeout/lease) ⇒
  mitigated by L1 + C24 config-surface test (emitter/executor REJECT
  unknown Spec fields — NEG test).

**Go/no-go gates:** G0 plan ratified (this track's closeout);
G1 OD-1 + OD-2 recorded (before PH6); G2 v0.1.0 remediation at approved
completion (before ANY PH0 execution); G3 Docker-first §H honored per
phase (evidence pointers or stop); G4 §K criteria met (before release);
G5 Neon/INT items need their own approvals (never implied).

## K. Completion criteria

The isolated API implementation is COMPLETE iff ALL hold (each with an
on-disk evidence pointer; prose claims count for nothing):

1. api/ builds/tests/vets clean as a separate module; root build/test
   output byte-identical to the pre-api baseline (WU-0.1 diff).
2. Public surface = §B list exactly (godoc diff gate).
3. Registry + 5 forms + Spec enforcement green incl. NEG tests.
4. Class A/B/C/D behaviors green per §E + §G on Docker PG18.
5. UNKNOWN lifecycle + reconcile + hold proven end-to-end (B + D).
6. Start/Deliver semantics proven per path (same-tx B; relayed C/D).
7. Contract goldens stable; compatibility rules enforced.
8. Example Miniapp boots via Serve; export battery green outside the
   checkout (WU-10.2).
9. Docs complete (guide, deployment contract, taxonomy,
   non-guarantees); release checklist with pointers (WU-11.2).
10. Zero modifications outside api/ (+ sanctioned evidence/tracker);
   catalogue lock 15/15; admit baseline unchanged; no Neon touched
   without its own approval.
11. OD-1/OD-2 recorded and implemented as decided; §J risks retired
   with evidence or carried explicitly.

## Completion report (mandate §9 — planning track closeout)

1. Repository HEAD, branch, initial worktree state: `main` @
   `9278e64`, 163-entry dirty worktree snapshotted to
   `plans/evidence/api-plan/worktree-9278e64.txt` (P0; preserved,
   never cleaned).
2. `api/` did NOT exist (`ls` verified); NOTHING pre-existed to
   preserve. Created: `IMPLEMENTATION_PLAN.md` + `README.md` only.
3. Module-boundary recommendation: SEPARATE module `miniapp-api`
   (P3: 9-axis comparison; decisive axes — root-suite skip,
   export independence; estimator/kernel/t1 precedent; R1/R2
   root-touching needs resolved without root imports).
4. Proposed structure + dependency direction: §B (public `api`
   package + `internal/` adapters + conformance + example +
   evidence); leaf-ward ONLY (kernel + t1 + third-party); package
   named `api` (P4 R1: `miniapp` collides with the framework module).
5. Four-class sequence: PH2(A) → PH3(fx) → PH4(B) + PH5(C) →
   PH6(D, OD-gated) → PH7(relay) → PH8(contract) → PH9 → PH10 → PH11
   (dependency graph + 24 work units in §F).
6. Authority mapping: §C table (C1–C24) grounded in cited engine
   file:line (K1–K8, D1 ruling, locked T1 15, minirun, River,
   K5–K8, t1/durable WU-RTD, evalkit, observe/lifecycle, admit).
7. Structural blockers + owner decisions: OD-1 (GAP-1 Flow shape),
   OD-2 (GAP-2 D-Tx semantic) — §J; 6 future integration points
   INT-1..6 (§I, each needs separate authorization); 6 owned risks
   with mitigations.
8. Untouched confirmation: worktree diff vs the P0 snapshot =
   IDENTICAL except the new `api/` dir (verified by diff this
   session); no Studio/Kernel/T1/Mom-n-Pop/admit/CI/Taskfile/
   migration/prompt77/release-evidence change; catalogue 15/15;
   no Docker/Neon touched; no go.mod/go.work created or altered.
9. Exact plan path: `api/IMPLEMENTATION_PLAN.md` (§§A–K + this
   report); companion `api/README.md`; review prompt
   `plans/prompt78/prompt_adv.md`.

Gates restated: implementation FORBIDDEN until v0.1.0 remediation
completes AND this plan is ratified AND implementation is separately
approved AND OD-1/OD-2 are recorded (D phases).
