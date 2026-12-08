# Miniapp Application API v3 (AP1) — Implementation Plan

- Status: PLAN (planning-only track per `plans/api/prompt.md`; no
  implementation authorized by this document).
- Design authority: `plans/interface_consolidated_v3.md` (1921 lines,
  sha256 `4fbbd83b…`; byte-identical to
  `plans/api/interface_consolidated_v3.md` — same digest, no
  discrepancy; the `plans/` copy is the plan2 §3.1-cited frozen one).
- Baseline: branch `vision-v2.2` @ `b978ead`, 248-entry dirty
  worktree (snapshotted 2026-12-06, preserved untouched).
- Canonical tracker: `plans/vision/todo.md` (this plan proposes
  AP1 work items for it; it creates no second tracker).
- Reviews consumed: v3 DeepSeek + Z approvals (both APPROVED, no
  structural blockers; observations O1–O5 / P-1–P-5 carried as
  plan obligations below), v2 DeepSeek (C1–C6) + Z (F-1–F-6)
  (all incorporated into v3 per §0.2 — verified in text).
- Supersession note: `api/IMPLEMENTATION_PLAN.md` (prompt78,
  v1-era facade plan) is SUPERSEDED by this v3 plan for all v3
  work. Its GAP-1/GAP-2 analysis is consistent with OD-1/OD-2
  here and is cited where it saves re-derivation; its `api/`
  module/phase structure is not reused (v3 execution lives in
  the Miniapp-side runtime + Studio admission/validation, §5).

## 1. Executive summary and target outcome

**Target:** implement the v3 contract (§0–27) as (a) a Miniapp-side
execution runtime (the `sdk` module grown from registration shapes
into real executors, consumed via require+replace like
`miniapps/mom-n-pop`), plus (b) Studio-side admission/validation/
contract-check extensions, (c) the derived-contract + Verify +
operator surfaces — all composed strictly over frozen K1–K8, the
locked T1 catalogue, River (delivery only), `minirun`, and the
PG-native Class D path. No new primitive, package, ledger,
scheduler, journal, or cursor store.

**The single most important baseline finding:** the v2.2 track has
proven the Studio AUTHORING loop (register → admit → derive →
validate → golden), not Miniapp EXECUTION. Every v3 verb
(`Load`/`Tx`/`Effect`/`Wait`/`Sleep`/`Start`) is a panic stub in
`sdk/sites.go`; no executor opens the engine-owned transaction,
checks Permission, derives EffectID/StepID, enforces Uses, or
drives replay/re-entry for any class. The golden Miniapp handlers
are pure functions under their own `go test`. This plan therefore
builds the execution plane it does not rebuild the proven
authoring plane — and it keeps those two claims separated in
every phase, work unit, and test (§3 statuses, §13).

**Recommended first phase:** AP1-0 (identity + policy foundations:
canonical-encoding helper, EffectID/StepID/fingerprint
composition, Class A tx-bound publication) then AP1-A (Class A
runtime executor), with the SG-1 ADR drafted in parallel so the
narrow B slice (AP1-B1) can start on a decided foundation. Rationale
in §7; readiness in §13.

## 2. Verified baseline and inventory

### 2.1 Prompt §2 claims — verification results

| # | Reported state | Verdict | Evidence |
|---|---|---|---|
| 1 | V2P2-07 Class A golden proof complete (real app, sandbox, app-role RLS, byte-determinism, vendor drift) | VERIFIED, with scope note | `p2-golden-v1.log`: `miniapps/golden-summarizer`, `server/golden_test.go` (FullLoop/Determinism/Isolation/VendorDrift), real docker sandbox backend, app-role RLS server, vacuity-guard repair. SCOPE NOTE: proves the Studio loop over a Class A Miniapp, not a v3 Class A executor (none exists — see §2.2). |
| 2 | P2 boundary report: 4/4 v2.2 §15 exit criteria, full gate 1031/0 | VERIFIED as recorded | `p2-boundary-v1.md` (4 PROVEN rows + FUI-2 TECH-PROVEN + owner gates); cited proof `localgate-20261206T085050Z-p3095723/proof.json` exists with `exit_code 0` (spot-checked). The "1031/0" count is the report's claim, carried as such. |
| 3 | V2P3-01A Mom n Pop A demo (`estimate.create/get`, `lead.search`) passes full loop under A-only plan | VERIFIED | `p3-momA-v1.log` (mom 2/2 + golden 4/4 + validate 4/4, `studio contract check` MATCH, fingerprint `sha256:5d2e…`); `miniapps/mom-n-pop/` on disk (estimates.go, main.go, miniapp.json, third_party/). Pre-v3 `miniapps/mom_n_pop/` untouched reference. |
| 4 | V2P3-01 Class B investigated, not implemented; proposed `v3-Job → DoEffect` shim, single-effect-site scope | HALF-VERIFIED: not-implemented confirmed; design UNRECORDED | `plans/vision/todo.md:331` activity line is the ONLY record (no design doc, log, or ADR). No Job runtime code exists (all B verbs panic). This plan re-derives the slice from the v3 contract + `DoEffect` interface (§8 AP1-B1) rather than trusting the one-line description. |
| 5 | Multi-site B/C step journaling deferred to SG-1; Miniapp runtime via require+replace | VERIFIED | Deferral in the same activity line + plan2 post-MVP gating; no SG-1/OD ADR exists (`docs/adr/` holds 0001–0017, none on gates). require+replace verified in `miniapps/mom-n-pop/go.mod` (replace → `./third_party/sdk`) + drift tests. |

### 2.2 Implementation inventory by v3 area

Statuses use the prompt §4 scale. Only on-disk, inspected facts.

**A. Registration + admission (v3 §3).**
- `sdk/` (module `miniapp-studio/sdk`, zero deps): Spec/contexts/
  sites/signals/approval shapes + fail-fast registration
  (dup-panic, Permission/LogicalKey/Unkeyed/Version/Uses rules
  mirroring §3.3) — IMPLEMENTED + unit-tested (`sdk_test.go`,
  `template_test.go`). All verbs panic by design (execution is P3).
- `admit/v3rules.go` + `v3register.go`: 12-rule static subset
  (v3/permission … v3/registration) with honest static/runtime
  divisions in the header comment; 15 fixtures, 14/14 firing
  (`p2-admit-v1.log`) — PROVEN for the static subset.
- `admit/derived.go` + `cmd/studio/contract.go` (`studio contract
  check`): derive/compare/fingerprint for ops + approval signals —
  PROVEN for its current scope (V2P2-02); PARTIAL vs §14.2 (no
  input schemas, result schemas, request/response schemas,
  provider fingerprints, trigger/source/cursor depth, timer
  semantics — see §3 row T-140).
- `admit/verify.go` `Verify(VerifyRequest) (Verdict, error)`:
  snapshot-bound acceptance authority per ADR-0013 — PROVEN for
  the A-slice checks wired through it (V2P2-03/05); needs class
  extension per phase, not replacement.

**B. Identity (v3 §4).** K6 `Key`/`Outcome`/`Store`
(Claim/Complete-write-once/Fail/Lookup/Adopt/Renew + Fence) and
`minirun` EffectKey length-prefix precedent — PROVEN mechanisms.
The v3 versioned domain-separated `H(domain, …)` constructor,
EffectID/StepID/StartInvocationID/SignalDeliveryID composition,
canonical input fingerprints, and LogicalKey tombstones are
NOT-IMPLEMENTED (nearest precedent: `DigestParams` sorted
length-prefix map hash — no domains, no schema identity; admit
`OpFingerprint` is AST-level, not runtime identity).

**C. Contexts/verbs/determinism (v3 §5–6).** Sealed sdk context
interfaces (unexported markers) — IMPLEMENTED as shapes.
`LoadReader.Now()/NewID()`, `ReadCapability`, `SiteFor`,
`Connection`, verb executors — NOT-IMPLEMENTED. Static
determinism lint — PARTIAL (R2 call-scan, R10 Authorize I/O lint;
§18.3 list not fully covered).

**D. Class A execution (v3 §2.1/§5.1/§17).** Engine-owned tx,
RO/RW contexts, Permission check, KeyedBy lock, command-result
record, tx bound — NOT-IMPLEMENTED as a Miniapp runtime. Nearest
mechanisms: K3 `Check`/`CheckTx`, `t1/identity`, advisory-xact
precedents (`server/intent.go`, `server/plan.go`,
`server/approval.go`), `intake/tx.go` statement_timeout. No
`ClassATransactionMaxDuration` value published anywhere (R12
correctly refuses to fabricate it).

**E. Class B execution (v3 §2.2/§7).** River + `t1/river`
(Runner, fencing middleware, MaxAttempts, resume/sweep) and
`minirun.DoEffect`/`AdoptAndDecide`/`DoReconcile` + K5/K6/K8 —
PROVEN. Job host, Task verbs, StepID/result records, re-entry
driver — NOT-IMPLEMENTED (SG-1 gates the journaling half; the
single-effect slice does not need it — §8).

**F. Class C execution (v3 §2.3/§12).** `minirun.RunBatch` +
`CursorStore` (claims, fencing, ItemsDigest verify, OnError,
cancel; sequential bound=1 enforced) — PROVEN. Source/Record/
cursor-format contract, per-item StepID/EffectID, item-verb
runtime — NOT-IMPLEMENTED.

**G. Class D execution (v3 §2.4/§8–10).** `t1/durable` Runtime +
Store (fenced turns, CAS, Checkpoint, ParkWait, signals, timers,
sweeps, Cancel, AdoptVersion, skew-hold) + River drivers —
PROVEN as a step-index engine. v3 function-replay, verb-site
history, divergence detection, declared Signal/Approval/BindTo
machinery, pending-delivery buffer, approval race serialization —
NOT-IMPLEMENTED (OD-1/OD-2 gate; §6). `t1/approvals` is a generic
record store (Submit/Decide/Cancel/Get/Wait), not the v3 signal
contract.

**H. Start/Deliver (v3 §9).** `river.EnqueueTx` (same-tx
enqueue) + `durable.InsertSignalTx` (tx signal insert) +
`approvals.DecideTx` (tx decision) — PROVEN precedents.
`Start`/`Deliver` with LogicalExecutionRef, convergence,
attribution, pending-delivery buffer — NOT-IMPLEMENTED.

**I. Capabilities/custody/limits (v3 §11).** `providerkit.Sender`
(Issue/Query) + `Ambiguous` fail-safe classify + K7 retry +
Studio `secrets/`/`dbenv/`/broker custody + redaction discipline
— PROVEN. Typed `Capability[Req,Resp]`, sealed `Connection`
transport, Uses runtime enforcement, retention/limit tri-states,
idempotency declarations — NOT-IMPLEMENTED.

**J. Triggers/ingress (v3 §3.4/§13).** `t1/httpbound`,
`t1/webauth`, `t1/identity` (RequireTenant/Delegate), Studio
Slack inbound handler — PROVEN mechanisms. Miniapp schedule/
webhook triggers, per-trigger tenant/principal binding, ingress
convergence — NOT-IMPLEMENTED.

**K. Authz/revocation (v3 §16).** K3 + grants + broker revocation
+ DoEffect decide-time policy re-check (revoked mid-execution
records nothing, `effect.denied` audited) — PROVEN, with two
honest limits: (1) the re-check is at DECIDE time, not before
each new provider attempt (§16.3 needs the earlier gate);
(2) in-tx authorization is a STOPPED slice (`k3-tx-gap.md`: K3
`Policy` is opaque Go, cannot join a SQL tx) — carried, §12.

**L. Operators (v3 §15).** Zero non-test symbols for
Explain/ListHeld/Resolve/Redrive/Cancel/ContractCheck/
ContractDiff — NOT-IMPLEMENTED (nearest: durable Cancel,
River redrive mechanics, `studio contract check` CLI).

**M. Errors/outcomes (v3 §19).** DoEffect outcome mapping
(confirmed/definite-failure/UNKNOWN-held, never UNKNOWN to
business) + quarantine + durable Held — PROVEN mechanisms;
v3 handler-outcome taxonomy as a Miniapp-runtime guarantee —
NOT-IMPLEMENTED (no runtime to deliver it yet).

**N. §20 conformance.** Golden A-slice suites (full-loop,
determinism, RLS isolation, vendor drift), kernel/durable
crash-fence suites, admit crashproof, red-team A01–A17 battery
spec — PROVEN where they run. v3 §20 families for
B/C/D (§20.2–20.8 kill-restart/approval-race/compat/custody)
— NOT-IMPLEMENTED (suites) / BLOCKED (gated halves).

## 3. Requirement traceability matrix (v3 §0–27)

One row per coherent requirement group. Fields: (1) v3 §,
(2) normative behavior, (3) current location, (4) status,
(5) authority, (6) gap, (7) implementation location + smallest
durable change, (8) tests/evidence, (9) deps/gates, (10) phase.
Phases: §7 (AP1-0 foundations, AP1-A/B1/B/C/D/OP/ACC).

**Identity + registration.**

- T-030 (v3 §3–3.4): five forms, shared Spec, Unkeyed Queries,
  trigger attachment, OperationRef seals. (3) `sdk/sdk.go`
  (+`sites.go` Approval shape); `admit/v3rules.go` R1–R4,R7.
  (4) PARTIAL. (5) sdk/admit. (6) No Sync/Async ref split
  (`register` returns `string`); no trigger builders shapes.
  (7) `sdk/`: typed `OperationRef[I]` + Sync/Async seals;
  trigger option shapes (semantics later). (8) Unit +
  admit-fixture negatives. (9) None. (10) AP1-0.
- T-033 (v3 §3.3): 12-rule fail-closed admission. (3)
  `admit/v3rules.go` + `verify.go` + fixtures.
  (4) PARTIAL (static subset PROVEN per `p2-admit-v1.log`;
  stateful/runtime halves open by design — see header
  comment). (5) admit/Verify. (6) R1-policy-binding,
  R5-declaration-content, R8-derived-depth, R12-values,
  adapter admission surface. (7) Extend same files per
  rule; values via AP1-0 policy. (8) Mutation fixture per
  new rule (correct-gate attribution). (9) AP1-0 (R12).
  (10) AP1-0 + per-class.
- T-041 (v3 §4.1): versioned canonical domain-separated
  encoding. (3) None (precedents: `DigestParams`,
  EffectKey framing). (4) NOT-IMPLEMENTED. (5) New
  Miniapp-runtime helper (no authority exists to own
  this — pure function, kernel-adjacent). (6) Entire
  helper + absent/empty/numeric/Unicode/map-order rules.
  (7) `sdk/internal/ids` (or kernel iff ADR says so —
  default sdk: no frozen touch): `H(domain, components…)`
  + golden vectors. (8) Cross-process stability vectors,
  ambiguity negatives. (9) None. (10) AP1-0.
- T-042 (v3 §4.2–4.3): EffectID/StepID composition + transient
  exclusion. (3) None. (4) NOT-IMPLEMENTED. (5) ids helper
  + K6 (fencing)/journal (lifecycle). (6) Composition +
  MaxKeyLen fit proof. (7) Same helper; Key mapping proven
  ≤256 incl. Batch record form. (8) Golden vectors incl.
  redrive/adopt/fence-change stability. (9) T-041. (10) AP1-0.
- T-044 (v3 §4.4): LogicalKey determinism + input fingerprints
  + converge/reject + tombstones (P-5). (3) Admit R2
  presence/literal/scan (static); `DigestParams` pattern.
  (4) PARTIAL. (5) admit (static) + runtime (fingerprints,
  tombstones). (6) Canonical fingerprint fn; conflict
  check at every ingress; tombstone storage design.
  (7) ids helper + per-ingress checks + tombstone store
  design (AP1-0 designs; per-class wires). (8) Same-key/
  same-input converge + same-key/conflict reject per
  class; compaction-never-GCs-pending proof. (9) T-041.
  (10) AP1-0 (design) → A/B/C/D (wire).
- T-045 (v3 §4.5/§9): Start identity, convergence,
  attribution; LogicalExecutionRef. (3) None (mechanism
  precedents: EnqueueTx/InsertSignalTx). (4)
  NOT-IMPLEMENTED. (5) River (B delivery) + durable
  (D intake) + runtime (identity). (6) Entire
  Start/Deliver runtime + ref locator + per-source
  authority checks. (7) Miniapp runtime `continue.go` +
  per-class intake (B: EnqueueTx; C: run-create; D:
  relay-then-InsertSignalTx — same-tx only where the
  store participates, §6 OD-2). (8) §20.1 rows 1–3;
  relay crash windows. (9) AP1-A (Writer tx);
  D-half needs OD-2. (10) AP1-A (B-target) → B/C → D.
- T-046 (v3 §4.6): KeyedBy aggregate advisory-xact lock,
  first-op placement, per-Tx scope. (3) Precedents only
  (`server/intent.go` etc.). (4) NOT-IMPLEMENTED.
  (5) PG advisory locks (existing approved primitive) +
  runtime (placement). (6) v3 helper + tenant-scoping +
  BEGIN-first ordering (O3) + collision policy.
  (7) Miniapp runtime `aggregate.go` (lock AFTER BEGIN +
  tenant ctx, first app-visible op). (8) §20.10 matrix
  incl. crash/cancel release. (9) AP1-A executor. (10) AP1-A.

**Contexts, verbs, determinism.**

- T-050 (v3 §5): sealed contexts + capability matrix.
  (3) sdk sealed interfaces (shapes). (4) PARTIAL.
  (5) sdk (types) + runtime (constructors). (6) No
  constructors; no Now(); no Run.Execution(); cast
  dollies untested. (7) Runtime context ctors per class
  + NEG compile tests. (8) CT tests (forbidden verbs
  unnameable) + cast-attempt negatives. (9) Per-class
  executors. (10) AP1-A → B/C/D.
- T-053 (v3 §5.3): LoadReader Now/NewID recorded;
  ReadCapability side-effect-free repeat. (3) None.
  (4) NOT-IMPLEMENTED. (5) Runtime + PG clock +
  secure entropy. (6) Entire Load executor + read
  transport. (7) `Load` executor (DB time in-tx;
  crypto/rand IDs; result record). (8) §20.13 replay
  identity rows; adapter-review trust note (O5).
  (9) SG-1 (record store for B/C; D via OD-1).
  (10) AP1-B/C/D (not A — A has no Load).
- T-061 (v3 §6.1/§8.1): Site/SiteFor static-or-immutable
  derivation + admission + runtime conflict detection.
  (3) `sdk.Site` (non-empty only); R2/R6 scans.
  (4) PARTIAL. (5) sdk + admit + runtime.
  (6) No SiteFor; no canonical prefix+key encoding;
  no runtime schema-conflict check. (7) ids helper +
  admit rule + runtime check at site open. (8) §20.13
  stability/empty-key negatives; divergence tests (D).
  (9) T-041. (10) AP1-0 (SiteFor) → per-class wire.
- T-062 (v3 §6.2): Load recorded snapshot, bounded,
  no refresh. (3) None (panic stub). (4)
  NOT-IMPLEMENTED. (5) Runtime + step-result store.
  (6) Entire executor + size-limit policy. (7) `Load`
  executor over SG-1/OD-1 record store. (8) §20.3–20.4
  Load rows; oversize/non-serializable negatives.
  (9) SG-1 (B/C), OD-1 (D). (10) AP1-B/C/D.
- T-063 (v3 §6.3/§7.1): Tx business+marker atomic,
  ambiguity reconciliation. (3) None. (4)
  NOT-IMPLEMENTED (B/C/D); Class A single-tx is the
  executor's own tx (AP1-A, no marker needed).
  (5) PG tx + step-result store. (6) Atomicity design
  = SG-1/OD-2 (see §6). (7) Per §6 verdicts.
  (8) §20.3 rows 3–5; §20.4 Tx→Effect. (9) SG-1,
  OD-2. (10) AP1-B/C/D.
- T-064 (v3 §6.4/§7.1/§11.5): Effect lifecycle (K7
  retry same-ID, UNKNOWN reconcile/hold, terminal
  replay, retention expiry hold). (3) `DoEffect`/
  `AdoptAndDecide`/`DoReconcile`/quarantine/K5/K7/K8/
  `Ambiguous` — PROVEN mechanisms. (4) PARTIAL
  (mechanisms proven; v3 driver + Classify/retention/
  window rules missing). (5) minirun/K5–K8/providerkit.
  (6) v3 Effect driver (site→EffectID, Uses check,
  pre-attempt authz, Classify wiring, retention
  windows, reconcile loop driver, hold surfacing).
  (7) Miniapp runtime `fx.go` driving frozen
  `DoEffect` etc. (no kernel change). (8) §20.3 rows
  6–7; §20.4 Effect rows; §20.8 UNKNOWN rows;
  no-blind-resend negatives. (9) T-042 (EffectID),
  T-114 (Uses). (10) AP1-B1 (single-site) → full B/C/D.
- T-065 (v3 §6.5–6.6/§8.2): Wait/Sleep durable replay
  (same-timer observe, no reset/duplicate, duration
  change = divergence). (3) Durable ParkWait/timers
  (mechanisms PROVEN). (4) PARTIAL. (5) t1/durable.
  (6) v3 Wait/Sleep executors + divergence checks.
  (7) D runtime over ParkWait. (8) §20.4 Sleep/Wait
  rows. (9) OD-1. (10) AP1-D.

**Re-entry, replay, signals, approvals.**

- T-070 (v3 §7): B/C re-entry (recorded results, no
  Tx repeat, ambiguity first, §7.3 class bounds).
  (3) Mechanisms only. (4) NOT-IMPLEMENTED.
  (5) Runtime + SG-1 record store. (6) Re-entry
  driver + between-steps discipline (admit R-lint +
  roles). (7) B/C runtime. (8) §20.3 kill-between-
  sites battery. (9) SG-1. (10) AP1-B/C.
- T-080 (v3 §8): D replay (sequence determinism,
  per-verb table, crash/restart, version pin).
  (3) Step-index engine only (no replay).
  (4) NOT-IMPLEMENTED; form BLOCKED on OD-1.
  (5) t1/durable + runtime. (6) Replay host per
  OD-1 verdict (§6). (7) Per OD-1. (8) §20.4–20.5
  batteries. (9) OD-1 + OD-2. (10) AP1-D.
- T-100 (v3 §9.3–9.5/§10–10.3/10.5–10.8): Run-composed
  Start/Deliver, pending-delivery buffer + crash window,
  external delivery; declared signals (Once/Repeat,
  authn/authz, expiry, ordering, conformance matrix).
  (3) `t1/approvals` record store (PROVEN, wrong
  shape); durable SignalRecord/ParkWait (PROVEN
  mechanisms); admit R10 lint (PARTIAL).
  (4) PARTIAL. (5) t1/durable (signals) + runtime
  (declarations) + admit (lint). (6) Signal
  declaration/executor/delivery/ordering/pending-
  buffer machinery. (7) D runtime + `studio`
  delivery ingress. (8) §10.8 matrix (18 rows) +
  §20.2. (9) OD-1. (10) AP1-D.
- T-104 (v3 §10.4): approval BindTo capture +
  delivery-time revalidation under lock + UI pins
  stored View + applying-Tx revision re-check.
  (3) None. (4) NOT-IMPLEMENTED. (5) Runtime +
  existing row-lock authority (P-3 verifies
  lock-capable delivery tx). (6) Entire flow +
  revision-increment discipline on domain writes.
  (7) D runtime + approval UI contract. (8) §20.2
  linearizability race (real mutation path).
  (9) OD-1; P-3 confirm (delivery tx lockable).
  (10) AP1-D.
- T-106 (v3 §10.6–10.7): external callback auth +
  policy identity/version pinning (P-1).
  (3) Studio Slack handler (mechanism precedent
  only). (4) NOT-IMPLEMENTED. (5) Runtime +
  secrets custody. (6) Verifier/token bindings +
  policy-version derivation rule (P-1: explicit
  developer-declared version recommended).
  (7) Trigger/signal ingress. (8) §10.8 forged/
  replay rows; policy-unavailable hold. (9) AP1-D.
  (10) AP1-D (+ trigger plan P-2 one-shot/site
  lint in admit).

**Capabilities, batch, triggers.**

- T-110 (v3 §11/§11.1–11.3): capability declarations
  (kind, idempotency/retention tri-states, limits
  tri-states, scope). (3) None (`Sender` is email-
  shaped precedent). (4) NOT-IMPLEMENTED.
  (5) Runtime (declare/validate) + deployment
  (effective limits). (6) Declaration types +
  admission content checks (R5-deep) + limiter.
  (7) sdk shapes + runtime + single limiter.
  (8) §20.8 limit/retention rows. (9) None
  structural. (10) AP1-B1 (minimal decl) → full.
- T-112 (v3 §11.2): sealed Connection transport
  (relative paths, no cred headers, no redirects,
  SDKs ride it). (3) None. (4) NOT-IMPLEMENTED.
  (5) Runtime + secrets custody. (6) Entire
  transport + TLS/deadline/pinning enforcement.
  (7) Runtime `conn.go` + adapter SDK rules.
  (8) §20.8 custody rows; exfil negatives (A16).
  (9) Secrets bindings exist (Studio-side).
  (10) AP1-B1 → full.
- T-114 (v3 §11.4): Uses runtime allowlist +
  site pinning + compat on switch. (3) Admit R6
  static subset only. (4) PARTIAL. (5) Runtime
  (authoritative) + admit (lint). (6) Per-call
  check + pinning in derived contract.
  (7) fx driver + `derived.go` depth. (8) §20.8
  undeclared/wrong-kind negatives on every path.
  (9) T-140 (pin depth). (10) AP1-B1 → full.
- T-120 (v3 §12): Source/Record/cursor contract
  (stable snapshot, Record.ID rules, cursor
  authority stays RunBatch/CursorStore).
  (3) RunBatch/CursorStore PROVEN; source
  contract none. (4) PARTIAL. (5) minirun/
  pgstore + runtime (source decl). (6) Source/
  Record/Cursor types + snapshot-guarantee
  admission + per-item re-entry. (7) C runtime
  over RunBatch (no second engine — source-scan
  gate). (8) §20.6 matrix. (9) SG-1 (per-item
  steps). (10) AP1-C.
- T-130 (v3 §3.4/§13): triggers (schedule/webhook/
  ingress authority, per-trigger tenant binding).
  (3) None (Studio Slack precedents only).
  (4) NOT-IMPLEMENTED. (5) Runtime + River/
  durable delivery + secrets. (6) Trigger decl +
  schedule engine + webhook verifier + ingress
  guards. (7) New trigger runtime (scheduler =
  durable timers or River periodic — decided in
  AP1-C/D; no second scheduler: reuse). (8) §20.9
  trigger legs; occurrence-key stability.
  (9) B/C/D executors. (10) AP1-C/D (B-triggers
  with B-full).

**Contracts, operators, authz, bounds, security.**

- T-140 (v3 §14): derived contract depth + B/C
  compat + D pinning + fingerprints. (3) `derived.go`
  skeleton + `studio contract check` (PROVEN shallow).
  (4) PARTIAL. (5) admit. (6) §14.2 depth (schemas,
  bindings, fingerprints, sources, triggers, timers).
  (7) Extend `derived.go` + CLI. (8) Golden drift
  fixtures; §20.7 matrix. (9) Per-class shapes.
  (10) AP1-0 → per-class depth.
- T-150 (v3 §15): Explain/ListHeld/Resolve/Redrive/
  Cancel/ContractCheck/ContractDiff over same
  authorities + audit. (3) None (nearest: durable
  Cancel, River mechanics, contract CLI).
  (4) NOT-IMPLEMENTED. (5) Same authorities (no
  parallel control system). (6) Entire surface +
  evidence-gated Resolve + no-new-EffectID Redrive.
  (7) New operator package (Studio-side, MCP/CLI-
  served). (8) Operator §20.9 legs; Resolve-without-
  evidence negatives. (9) B/C/D runtimes. (10) AP1-OP.
- T-160 (v3 §16): ingress check + per-attempt
  re-check + revocation linearization + pause/hold.
  (3) K3/grants/broker + decide-time re-check
  (PARTIAL). (4) PARTIAL. (5) K3 + runtime.
  (6) Pre-NEW-attempt gate (§16.3) + linearization
  proof; in-tx authz stays STOPPED (k3-tx-gap —
  cancel paths blocked, §12). (7) fx driver gate
  + hold reason. (8) §20.12 matrix. (9) T-064.
  (10) AP1-B1 (gate) → full.
- T-170 (v3 §17): ClassATransactionMaxDuration
  publish + enforcement + A DB-only + ambiguous
  commit reconcile. (3) None (R12 TBD by design).
  (4) NOT-IMPLEMENTED. (5) Platform policy +
  runtime. (6) Default + max values (O4: Phase 0
  deliverable of THIS plan) + enforcement
  (ctx + statement/lock/idle controls) + command-
  result record. (7) Policy profile doc + A
  executor. (8) §20.11 matrix. (9) None (owner
  publishes values). (10) AP1-0 (values) → AP1-A.
- T-180 (v3 §18): enforcement stack (RLS/roles/
  tenant ctx/deploy) + §18.3 checker scope +
  no-sandbox honesty. (3) Roles/RLS proven for
  SOS + golden app-role reads; admit static
  subset; deployment controls exist. (4) PARTIAL.
  (5) dbenv/secrets/deploy + admit + runtime.
  (6) Per-Miniapp provision (V2P3-04, separate
  track — dependency, not this plan), checker
  depth, ctx.DB() role discipline. (7) Checker
  rules + runtime guards; provision via V2P3-04.
  (8) §20.9 RLS legs with real app roles; A16
  scans. (9) V2P3-04 for prod-shape proof.
  (10) AP1-0 → per-class.
- T-190 (v3 §19): handler outcome taxonomy (never
  UNKNOWN/fencing/cursors to business). (3)
  Mechanisms (DoEffect mapping, Held). (4) PARTIAL.
  (5) Runtime. (6) Runtime taxonomy enforcement.
  (7) contexts/errors. (8) Taxonomy negatives per
  class. (9) Per-class executors. (10) With each.
- T-200 (v3 §20): full conformance batteries. (3)
  A-slice suites only. (4) PARTIAL. (5) Runtime +
  live suites. (6) §20.1–20.13 batteries per §10
  of this plan. (7) Suite packages. (8) The
  batteries (real PG, kill-restart, races).
  (9) Per-class runtimes + gates. (10) AP1-ACC.
- T-210 (v3 §21–23/§26): responsibility split +
  out-of-API + tradeoffs + design rules as
  acceptance checklist. (3) N/A (acceptance
  lens). (4) NOT-APPLICABLE as build work;
  tracked as the AP1-ACC gate checklist (§10).
  (10) AP1-ACC.
- T-240 (v3 §24): frozen boundaries + SG-1/OD-1/
  OD-2 + no-facade rule + migration ownership.
  (3) ADRs 0010/0017, catalogue-lock, import
  fences. (4) PARTIAL (boundaries stated; gates
  open). (5) Owner + ADRs. (6) Gate ADRs (§6).
  (7) ADR docs + proof legs. (8) Gate proofs.
  (9) Owner ratification. (10) AP1-0 (draft) →
  ratified before gated phases.
- T-250 (v3 §25): A→B→C→D→operator order. (3) N/A.
  (4) NOT-APPLICABLE (adopted as §7 order).
- T-010 (v3 §1): goals/non-goals/normative language/terms.
  (4) NOT-APPLICABLE as build work (framing; terms adopted
  verbatim — Logical operation, Execution, Attempt, Site,
  Step, Effect, Held, Replay, Re-entry — and used
  consistently in this plan).

## 4. Architecture and authority mapping

Three planes (vision2.2 §5): Miniapp runtime/data plane (this
plan's executor half) ↔ Studio control plane (admission/Verify/
contract/operators) ↔ user-owned agent plane (untouched).

| v3 need | Authority (frozen) | Adapter (new, Miniapp runtime) | Proof |
|---|---|---|---|
| Operation registry, Spec, contexts, sites | sdk (shapes PROVEN) | Executors construct contexts; no second registry | Unit + NEG-compile |
| Admission §3.3 static | admit/ R1–R12 subset (PROVEN) | Rule depth per class | Mutation fixtures |
| Derived contract, compat, fingerprints | admit/derived.go + Verify (PROVEN shallow) | §14.2 depth | Goldens + §20.7 |
| Tenant/principal, Permission | K1/K2/K3, t1/identity, grants (PROVEN) | Ingress wiring per class | §20.9 matrix |
| Identity composition H() | NEW pure helper (no owner exists) | `sdk/internal/ids` | Golden vectors |
| Fencing/ownership | K6 claims/generations (PROVEN) | Step/execution claim discipline | Fence suites |
| Effect lifecycle | minirun DoEffect/Adopt/DoReconcile + K5/K7/K8 (PROVEN) | v3 fx driver (EffectID, Uses, pre-attempt authz, windows) | §20.3/20.4/20.8 |
| Classify/reconcile pattern | providerkit.Ambiguous/Sender (PROVEN) | Typed Capability bridge | Adapter contract tests |
| B delivery/schedule/retry | River + t1/river (PROVEN) | Job host + worker kinds | Redelivery/dedup |
| C cursors/progress | RunBatch/CursorStore (PROVEN) | Source contract + item driver (source-scan gate: no second store) | §20.6 |
| D steps/waits/timers/signals | t1/durable + River drivers (PROVEN) | v3 Flow host per OD-1/OD-2 | §20.2/20.4/20.5 |
| Same-tx continuations | EnqueueTx/InsertSignalTx/DecideTx (PROVEN precedents) | Start/Deliver per §6 | §20.1 + relay windows |
| Approval records | t1/approvals (PROVEN, generic) | v3 signal layer above (not inside) | §10.8 matrix |
| Secrets/custody/redaction | secrets/dbenv/broker (PROVEN) | Connection transport (no cred touch) | A16 scans |
| Class A tx | pgx + K3 + advisory locks (PROVEN pieces) | A executor (bound, lock, dedup record) | §20.11 |
| Operators | Same authorities (no parallel system) | New Studio-side operator pkg | §20.9 operator legs |
| Migrations | Release/runtime tooling (v3 §24.6) | None (compat info only) | — |

Explicitly NOT created: second scheduler, lease authority,
effect ledger, idempotency authority, workflow engine/journal,
outbox authority, cursor store, sandbox claim. Every "NEW" cell
above is Miniapp-side composition or Studio-side tooling over
listed frozen owners.

## 5. Package/module/file-level implementation map

All paths verified to exist (new files marked +). No frozen
file is modified (kernel/, t1/, ADRs, v3 docs, plan2, trackers).

**Miniapp-side runtime (module `miniapp-studio/sdk`, require +
replace into each Miniapp — the mom-n-pop precedent):**

- `sdk/` (existing): + `OperationRef` Sync/Async seals (T-030),
  + trigger option shapes, + `SiteFor`, + capability
  declaration types, + `Connection` iface, + Source/Record/
  Cursor/Signal/Approval executor-facing shapes. Existing
  `register` grows refs (no behavior break: golden/miniapp
  JSON compatibility held by test).
- `sdk/internal/ids/` (+): canonical `H()`, EffectID/StepID/
  ExecutionID/StartInvocationID/SignalDeliveryID, input
  fingerprints, Key mapping + MaxKeyLen proof, golden vectors.
- `sdk/runtime/` (+, new package in the sdk module — Miniapp
  process code): `execa/` (A executor: tx, RO/RW, K3, KeyedBy,
  dedup record, bound), `execb/` (Job host + Task verbs),
  `execc/` (Source driver + Item verbs over RunBatch),
  `execd/` (Flow host per OD-1), `fx/` (Effect driver over
  DoEffect), `continue.go` (Start/Deliver), `aggregate.go`,
  `conn.go` (sealed transport + limiter), `tombstones.go`
  (P-5 design), `errors.go` (taxonomy). Depends on
  miniapp-studio/kernel (+ miniapp-studio/t1 for D/River hosts) via require +
  replace — the kernel's stdlib+pgx self-containment
  (kernel/go.mod) is what makes this importable without
  Studio.
- `sdk/conformance/` (+): §20 batteries shared by all Minipps
  (identity, re-entry kill-restart, signals, batch, compat,
  custody, isolation, bounds, revocation, determinism).

**Studio-side (root module, existing homes only):**

- `admit/`: rule depth (R1/R5/R8/R10–R12 halves), `derived.go`
  §14.2 depth, P-2 one-shot lint, policy-version derivation
  (P-1), trigger/source admission. Proven files extended, none
  replaced.
- `cmd/studio/contract.go`: emit/compare depth to match.
- New `studio` operator surface (T-150): package under
  `cmd/studio/` + server handlers reusing durable/River/admit
  queries (names decided at implementation; no new authority).
- `server/`: v3 Miniapp-ingress handlers (HTTP A ingress,
  webhook ingress, delivery intake) — thin, over the same
  auth/tenant stack as existing handlers.
- `templates/`: + `class-b/` (+C/D at their phases) beside
  `templates/class-a/`; `miniapps/golden-summarizer` and
  `miniapps/mom-n-pop` grow B/C/D slices in place (no new
  demo apps; mom_n_pop stays the untouched pre-v3 reference).
- Evidence: `plans/evidence/vision/ap1-*.log` (new stems in the
  existing area dir; no new tracker).

## 6. SG-1, OD-1, OD-2 investigation results and gates

Investigated against actual interfaces (not docs). Each gate
separates: agent-completable investigation (DONE here), ADR
draft the agent can prepare (AP1-0), owner ratification
(agent cannot impersonate), gated implementation (waits).

### SG-1 — Step-result authority (B/C steps + D site history)

**Finding.** The v3 §24.2 candidate ("K6-composed per-step
claim/result in kernel/pgstore") is HALF-RIGHT, and the halves
matter:

- PROVEN AVAILABLE: K6 `Key` + Claim/Adopt/Renew + Fence
  (`kernel/idempotency/idempotency.go:38–125`) give stable
  step identity, single-winner ownership, and generation
  fencing with zero frozen changes. `Complete` is write-once
  with immutable result bytes — but as a STANDALONE op only.
- PROVEN UNAVAILABLE: no K6/K5 operation joins a caller
  transaction. `Store` interfaces take no `pgx.Tx`; all
  pgstore tx helpers (`k6claimTx` etc.,
  `kernel/pgstore/lifecycle.go:140–189`) are unexported;
  `DecideAtomic` (`kernel/pgstore/atomic.go:37`) opens its
  OWN tx. So K6 `Complete` CANNOT be the §7.1 atomic
  business+marker commit. K5 `Attempt.CloseEvidence` as a
  result store is rejected as contract abuse (evidence
  strings are not a result schema; `Effect` has no result
  field).
- VIABLE-WITHOUT-FROZEN-CHANGE CANDIDATE (agent verdict,
  needs ADR + proof): **K6-claims-for-fencing +
  step-marker-embedded-in-the-business-Tx**. Protocol:
  (1) derive StepID (T-042); (2) K6 Claim(StepKey) —
  winner executes, loser awaits/Adopts; (3) winner runs
  ONE PG tx = business writes + `step_markers` row
  (StepID, result bytes, schema id) — atomic by
  construction, no dual-write; (4) re-entry reads the
  marker first (present → return recorded result, never
  re-execute); absent → claim path. Ambiguous commit
  resolves by FRESH READ on a new connection (a single
  PG tx is either committed or not — no heuristic).
  The marker table is Miniapp-owned schema (like any
  app table), NOT a framework authority: K6 remains
  the sole claim/fencing authority; the marker is a
  result record under engine-defined rules proven by
  conformance. Why this is not a "second journal":
  no lifecycle, no claims, no fencing of its own —
  all three stay K6/K5.
- REJECTED alternatives: K6-Complete-as-marker (no tx
  join — disproven above); K5-evidence-as-result
  (abuse); adapter-owned journal with own lifecycle
  (second journal — forbidden, STOP).

**Gate.** SG-1-ADR (agent drafts in AP1-0 from this finding;
owner ratifies) must record: the protocol above, the
no-second-authority classification with reviewer sign-off,
MaxKeyLen fit, the fresh-read ambiguity rule, Adopt/expiry
recovery, and the kill-restart proof plan. B/C MULTI-SITE
step journaling is BLOCKED until ratified. The AP1-B1
single-effect slice does NOT need SG-1 (one site, no
marker table — DoEffect's own journal is the record).

### OD-1 — Class D verb-site replay history

**Finding.** The existing path (`t1/durable/types.go`,
`runtime.go`, `pgstore.go`) is a FORWARD-ONLY STEP-INDEX
engine, not a replay host:

- Present: NextStep pointer, per-step latest `StepRecord`
  (name/status/result/error/attempts), version string +
  skew→hold, fenced turns, signals with ConsumedAtStep,
  timers/sweeps/Cancel/AdoptVersion.
- Absent (verified): site ORDER as history (`ListSteps` is
  explicitly "unordered set; pointer drives execution" —
  order comes from current code, not history); result
  SCHEMAS (bare `[]byte`); replay version beyond the
  string (no contract fingerprint on the row); DIVERGENCE
  record (hold reason goes to audit narrative only,
  `runtime.go:502–512`); function re-invocation with
  sequence comparison (no such mechanism exists).
- Therefore NO mapping of v3 §8 function-replay onto the
  frozen path exists without either (a) TRANSLATING Flow
  handlers to declared steps (no frozen change, but
  AMENDS the v3 function form — owner-level contract
  decision), or (b) EXTENDING history (frozen T1 change —
  STOP), or (c) adapter-side site journal (second journal
  — forbidden). (a) is the only plannable path.

**Gate.** OD-1-ADR must EITHER record decision (a) with the
exact translation + what happens to §8.1/§8.2/§20.5 (which
rows survive translation, which are vacated by amendment)
OR the owner amends the contract another way. No D facade
code before ratification. P-3 (lock-capable delivery tx)
rides this ADR as a verification item.

### OD-2 — Durable transaction participation

**Finding.** `t1/durable.Store` takes no transaction handle
(`types.go:120+`); `Checkpoint` begins its own tx
(`pgstore.go:186`) and is NOT idempotent-success on repeat
(same expected/next after success → pointer mismatch →
`ErrStaleTurn`). One tx-variant precedent EXISTS:
`InsertSignalTx(ctx, tx, …)` (`pgstore.go:298`) — the
codebase accepts tx-participation as a function shape
(cf. `DecideTx`, `EnqueueTx`), but ADDING `CheckpointTx`
is still a frozen-T1 semantic change (ADR-0010 bars t1/
edits in v2.2 MVP) → STOP/owner.

- VIABLE-WITHOUT-FROZEN-CHANGE CANDIDATE (needs ADR +
  proof): **split-tx with business-marker truth +
  pointer reconciliation**. Protocol: (1) business tx
  commits (writes + step marker, §SG-1 pattern);
  (2) `Checkpoint` advances pointer/status/retires wait
  in the durable tx; (3) crash between → resume sees
  business marker (skip re-execution), then reconciles:
  re-read pointer; if already at `next` with the step
  record present → complete (no-op); else `Checkpoint`
  with the STILL-expected pointer (fence ownership
  makes the read-then-checkpoint safe — single turn
  owns the row). The "atomicity" is split across two
  txs but the crash window is CLOSED by the marker
  (no silent re-execution, no lost pointer advance).
  Wait-retirement split is safe under the same rule
  (resume re-Checkpoints; arrival paths are
  non-destructive by Store contract).
- This satisfies v3 §6.3's INTENT (no duplicate write,
  reconciled ambiguity) but NOT its LETTER (one tx).
  The ADR must say so explicitly and carry the
  window-by-window proof (business-tx crash,
  between-tx crash, checkpoint-tx crash, timeout at
  each point). If the owner requires literal one-tx,
  OD-2a (`CheckpointTx` frozen change) is the only
  path — STOP for T1-authority process, not just
  this track.

**Gate.** OD-2-ADR (agent drafts; owner ratifies) records
split-vs-literal with the full crash-window proof (or
the STOP for OD-2a). D Tx implementation waits for it.
Note the dependency: OD-2's business-marker half REUSES
the SG-1 marker design — SG-1 ratification precedes
OD-2 proof work (but OD-2 drafting can run in parallel).

**Agent/owner split (all three gates).** Agent: this
investigation (done), ADR drafts with interface proofs,
proof-leg implementation AFTER ratification. Owner:
ratification of each ADR (three separate decisions; SG-1
may bundle with OD-2's marker half but the record must
stay explicit). Nothing here invents requirements or
touches frozen contracts.

## 7. Dependency graph and phased roadmap

Derived from v3 §25 + verified state. Grouped by genuine
dependency/proof boundaries, not equal sizes.

```
AP1-0 foundations ─┬─→ AP1-A (Class A runtime) ─→ AP1-B1 (narrow Job slice)
                   │         │                         │
                   │         └─→ Start/Deliver B-target ┘
                   ├─→ SG-1-ADR ─→ AP1-B (full B) ─→ AP1-C (Batch)
                   │                     (multi-site)      │
                   ├─→ OD-1/OD-2 ADRs ─→ AP1-D (Flow) ←────┘
                   │                         │
                   └─→ admit/derived depth (continuous) ─→ AP1-OP (operators)
                                                              │
                                                     AP1-ACC (acceptance)
```

- **AP1-0 Identity/policy foundations + gate drafts.** T-030/
  T-041/T-042/T-061(SiteFor)/T-140-skeleton/T-170-values +
  SG-1/OD-1/OD-2 ADR drafts + tombstone design (P-5) + policy-
  version rule (P-1). Exit: ids helper + goldens; tx-bound
  values published; three ADR drafts filed; tombstone + compat
  designs recorded. Agent-owned except value/ADR ratification.
- **AP1-A Class A runtime.** T-046/T-050(A)/T-170-exec/T-045(B-
  target)/T-190(A): executor (RO/RW tx, K3, KeyedBy, dedup
  record, bound enforcement, Start→B), HTTP ingress wiring,
  §20.11 + §20.1(A-legs). Exit: mom-n-pop slice runs through
  the REAL executor (not pure functions) with all A proofs.
  No gate blocks this phase.
- **AP1-B1 Narrow Job→Effect slice.** T-064-min/T-110-min/
  T-112-min/T-114-min/T-160-gate: ONE Job shape (single
  Effect site + optional Load/Tx-around-Effect? NO —
  single Effect site ONLY; any Tx-needing slice waits for
  SG-1), River host, Uses check, pre-attempt authz gate,
  Connection transport, UNKNOWN→hold. Explicitly NOT full
  B: no multi-site journaling, no StepID records, no
  triggers. Exit: slice demo + conformance for exactly
  what it claims + a written NON-claims list (the prompt's
  most important distinction). Needs no gate.
- **AP1-B Full Class B.** SG-1-ratified markers + re-entry
  driver + T-070 + §20.3 battery + B triggers. BLOCKED on
  SG-1 ratification; drafting/prototyping against the
  draft ADR may proceed, gated proofs may not.
- **AP1-C Batch.** T-120 + per-item SG-1 + §20.6 + C
  triggers. BLOCKED on SG-1 ratification.
- **AP1-D Flow.** OD-1-shaped host + OD-2 Tx + T-065/T-080/
  T-100/T-104/T-106 + signals/approvals/triggers + §20.2/
  20.4/20.5. BLOCKED on OD-1 + OD-2 (+ SG-1 marker half
  for OD-2 proofs).
- **AP1-OP Operators.** T-150 + §20.9 operator legs. Needs
  B/C/D query surfaces; Resolve/Redrive needs their
  lifecycle proofs.
- **AP1-ACC Acceptance.** §20 batteries end-to-end on real
  PG, §21/§26 checklist (T-210), red-team A01–A17 v3 legs,
  readiness declaration. Reuses (never reruns for ceremony)
  golden/admit/kernel/durable suites unless invalidated.

**Agent/owner split.** Agent proceeds WITHOUT owner input:
AP1-0 build items, AP1-A, AP1-B1, all drafting, all
non-gated proofs. Owner-ratified: tx-bound values (T-170),
SG-1/OD-1/OD-2 ADRs, policy-version rule (P-1), any OD-1(a)
contract amendment, V2P3-04 provision (separate track).
Preparatory-while-waiting: gated-phase prototypes against
draft ADRs (marked UNRATIFIED, never merged as proof),
admit/derived depth, conformance harness, trigger designs.
Owner-pending work MUST NOT stall unrelated agent engineering
(AP1-A and AP1-B1 are fully agent-owned).

## 8. Detailed work units

Naming: AP1-<phase>-<nn>. Each lists prerequisites, deliverables,
verification, evidence, exit criteria. All implementation work is
red-green TDD with `ap1-*.log` evidence; kill-restart/race legs
use real processes/connections. Owners: [agent] unless marked.

- **AP1-0-01 ids helper + vectors.** Pre: none. Del: T-041/T-042/
  T-061-SiteFor/T-044-fingerprint (helpers + goldens + MaxKeyLen
  proof + cross-process stability). Ver: golden suites incl.
  separator/Unicode/empty/map-order negatives. Ev: `ap1-ids-v1.log`.
  Exit: all vectors green on two runtimes (local + sandbox).
- **AP1-0-02 refs + shapes.** Pre: none. Del: T-030 (Sync/Async
  seals, trigger shapes), capability/Connection/Source/Signal
  declaration shapes. Ver: unit + admit fixtures compile/green;
  golden/miniapp JSON compat held. Ev: `ap1-shapes-v1.log`.
- **AP1-0-03 policy publication.** Pre: none. Del: T-170 values
  (default + max published in a versioned policy profile),
  size-limit policy (Load/Tx results), tombstone design (P-5),
  policy-version rule (P-1). Ver: R12 startup check consumes
  values; fail-closed on missing/unbounded. Ev: profile doc +
  `ap1-policy-v1.log`. Exit: [owner] values ratified.
- **AP1-0-04 gate ADR drafts.** Pre: §6 of this plan. Del:
  SG-1/OD-1/OD-2 ADR drafts with interface proofs, rejected
  alternatives, proof plans; P-3 verification item inside
  OD-1. Ver: review against cited file:line (no invented
  interface). Ev: ADR docs. Exit: [owner] three ratifications.
- **AP1-A-01 A executor.** Pre: AP1-0-01/03. Del: tx-per-invocation
  (RO/RW), identity+K3, KeyedBy lock (T-046), dedup record +
  conflict reject, bound enforcement, taxonomy errors. Ver:
  §20.11 + §20.1(A) + §20.10 + KeyedBy races. Ev: `ap1-execa-v1.log`
  (real PG16/18 per repo matrix).
- **AP1-A-02 A ingress + Start→B.** Pre: AP1-A-01. Del: HTTP
  Query/Command ingress (auth/tenant/permission), Start→B via
  EnqueueTx with convergence + attribution. Ver: §20.9(A-legs),
  commit⇒job / rollback⇒absent. Ev: `ap1-inga-v1.log`.
- **AP1-A-03 mom executor cutover.** Pre: AP1-A-02. Del:
  mom-n-pop slice runs through the real executor; golden
  loop re-green WITHOUT weakening (pure-function tests
  stay as unit tests; executor conformance added). Ver:
  mom 2/2 + golden 4/4 + validate 4/4 + new A proofs.
  Ev: `ap1-moma-v1.log`. Exit: A fully PROVEN (§13 row A).
- **AP1-B1-01 fx driver (single-site).** Pre: AP1-0-01, AP1-A-01
  (Writer tx for Start tests). Del: T-064-min (site→EffectID,
  K7 retry same-ID, UNKNOWN→reconcile/hold, terminal replay),
  T-114-min (Uses check), T-160 gate (pre-attempt authz),
  T-110/T-112-min (decl + Connection). Ver: DoEffect-composition
  tests (not re-proofs) + §20.8 single-site rows + custody
  negatives. Ev: `ap1-fx-v1.log`.
- **AP1-B1-02 Job host + slice demo.** Pre: AP1-B1-01. Del:
  River host (kinds, worker, fencing reuse), Task executor
  (single Effect site; Load/Tx NOT in slice scope), demo
  Job (followup-shaped) + NON-claims list + full-vs-slice
  conformance split doc. Ver: redelivery dedup, fence,
  UNKNOWN hold/resume; slice battery green. Ev: `ap1-b1-v1.log`.
  Exit: slice PROVEN, full-B explicitly UNPROVEN.
- **AP1-B-01 SG-1 markers + re-entry.** Pre: SG-1 ratified.
  Del: marker schema + claim protocol + re-entry driver +
  Load/Tx executors for Task. Ver: §20.3 full battery
  (kill-between-every-pair, real restart). Ev: `ap1-bmark-v1.log`.
- **AP1-B-02 B-full + triggers.** Pre: AP1-B-01. Del: multi-site
  Jobs, B schedule/webhook triggers, §20.7(B) compat. Ver:
  §20.1(B) + trigger legs + redrive-uses-EffectID. Ev: `ap1-bfull-v1.log`.
- **AP1-C-01 source contract + driver.** Pre: SG-1 ratified.
  Del: T-120 (Source/Record/Cursor decl, snapshot admission,
  tenant-bound resolution) + RunBatch driver + Item verbs.
  Ver: §20.6 matrix + no-second-engine source-scan gate.
  Ev: `ap1-csrc-v1.log`.
- **AP1-C-02 C re-entry + triggers.** Pre: AP1-C-01. Del:
  per-item markers + resume + C triggers + §20.7(C). Ver:
  crash-mid-batch resume without reprocessing; digest-
  changed refusal. Ev: `ap1-cfull-v1.log`.
- **AP1-D-01 Flow host per OD-1.** Pre: OD-1 ratified (+OD-2
  for Tx sites). Del: host shape, Wait/Sleep executors,
  divergence checks, version routing. Ver: §20.4–20.5
  batteries. Ev: `ap1-dhost-v1.log`.
- **AP1-D-02 Tx per OD-2.** Pre: OD-2 ratified. Del: D-Tx
  executor per the ratified semantic + window proofs. Ver:
  crash-window battery (business/between/checkpoint crashes
  + timeouts). Ev: `ap1-dtx-v1.log`.
- **AP1-D-03 signals + approvals.** Pre: AP1-D-01. Del: T-100/
  T-104/T-106 (declarations, delivery, ordering, pending
  buffer, BindTo capture/revalidation, UI View pins,
  policy versions). Ver: §10.8 18-row matrix + §20.2
  linearizability race on the real mutation path. Ev:
  `ap1-dsig-v1.log`.
- **AP1-D-04 D triggers + pinning.** Pre: AP1-D-01. Del: D
  triggers, immutable routing registry, migration/hold
  procedure. Ver: §20.7(D) + unavailable-handler hold.
  Ev: `ap1-dtrig-v1.log`.
- **AP1-OP-01 operator surface.** Pre: AP1-B (Resolve/Redrive
  need B lifecycle; extend per class). Del: T-150 seven
  actions over same authorities + audit. Ver: §20.9
  operator legs + evidence-gate negatives. Ev: `ap1-op-v1.log`.
- **AP1-ACC-01 acceptance batteries.** Pre: per-class exits.
  Del: §20.1–20.13 runnable batteries + T-210 checklist
  run + A01–A17 v3 legs. Ver: all-PASS on real PG with
  kill-restart/race legs; timeouts marked UNPROVEN.
  Ev: `ap1-acc-v1.log` + readiness declaration.
- **Continuous: AP1-X admit/derived depth.** Pre: AP1-0. Del:
  per-class rule halves + §14.2 depth + P-2 lint, each
  with mutation fixtures. Ver: correct-gate attribution.
  Ev: `ap1-admit-vN.log` per increment.

## 9. Security, tenant-isolation, credential, failure-mode analysis

**Tenant isolation.** Trusted tenant established at every ingress
from binding/session (never payload) via K1/K2 + `t1/identity`;
RLS-forced app roles + transaction-local context (golden app-role
precedent); per-tenant capability/source connection resolution;
§20.9 suite generated across all nine ingresses. Residual: prod-
shape RLS proof waits on V2P3-04 per-Miniapp provisioning
(separate track, explicit dependency — local app-role proof does
not claim prod roles).

**Credential custody.** Secrets stay in Studio custody
(`secrets/`, broker, 0600 files, sync/activate split); the v3
`Connection` transport resolves tenant-bound credentials
engine-side and exposes NO secret material (headers/URLs/redirects
constrained); A16 exfil scans on every response/log/evidence/DB
surface; adapter review is an explicit trust item (O5:
side-effect-free Read is a contract requirement no runtime check
can fully enforce). No DSN/token/password in MCP responses —
existing redaction tests extended to every new tool.

**Failure modes.** Per-class: A — tx timeout ambiguity → LogicalKey
reconcile (never assume rollback); B/C — crash/redelivery →
marker/re-entry protocol (SG-1); provider UNKNOWN → reconcile-or-
hold (never blind retry, never business-visible); D — crash →
pointer/marker reconciliation (OD-2); divergence → hold, never
silent skip; approval race → linearizable accept/reject (§20.2);
revocation → no new attempts, pause with reason, in-flight
completes once, reconciliation non-mutating. Operator failures:
Resolve without evidence refused; Redrive cannot mint EffectIDs;
Cancel cannot erase confirmed effects. Deployment failures:
missing/unbounded policy → fail-closed startup; policy-version
unavailable → refuse/hold delivery (P-1 fallback kept).

**Honesty items:** Go is not a sandbox (§18.2 — ctx.DB()
escape hatch constrained by roles/RLS/ctx, not types); static
admission is lint-grade where stated (Authorize purity, dynamic
Uses, nondeterministic sites — runtime guards + review +
conformance carry the residual); in-tx authorization remains
STOPPED (k3-tx-gap — cancel paths and any future in-tx authz
claim stay blocked, §12 R-GAP3).

## 10. Test/conformance matrix (→ v3 §20)

Batteries live in `sdk/conformance/` (+ class harnesses); all DB
legs on real PG (repo matrix PG16/18 local, PG18 Neon hosted per
AGENTS.md); kill-restart legs use real process death + independent
runtime restart; timeouts are UNPROVEN; PASS/FAIL/UNPROVEN/UNRUN/
STALE/BLOCKED throughout.

| v3 § | Battery | Reuses (not rerun for ceremony) | New proofs |
|---|---|---|---|
| §20.1 | Identity/ingress convergence (8 rows) | K6 fence suites, River dedup | Cross-ingress Start convergence, fingerprint conflict rejects, fence-neutral EffectID/StepID |
| §20.2 + §10.8 | Signals/approvals (18 + race) | t1/approvals conformance (record shape) | Full matrix per signal decl + approval linearizability race on real mutation path |
| §20.3 | B/C re-entry (8 rows) | DoEffect/RunBatch unit suites | Kill-between-every-pair + independent restart; no-Tx-repeat; ambiguity-first; terminal replay |
| §20.4 | D crash/replay (11 edges) | Durable runtime_live/conformance | All 11 edges incl. never-driverless invariant |
| §20.5 | Replay determinism (5 rows) | — | Sequence compare; admission rejects; divergence fails closed with zero new mutations |
| §20.6 | Batch source/cursor (7 rows) | CursorStore suites | Tenant-bound resolution; stable re-read; no-advance-past-nonterminal; per-record ID stability |
| §20.7 | Compat/pinning (6 rows) | Derived goldens | Additive/breaking matrix; drain/migrate/hold; pin-hold (never latest) |
| §20.8 | Custody/limits (8 rows) | Redaction suites, A16 battery | Uses negatives per path; pin-switch compat fail; cross-worker limits; retention-expiry hold; UNKNOWN-never-definite |
| §20.9 | Tenant isolation × 9 ingresses | Golden isolation, river tenant tests | Generated suite per ingress incl. operators + replay/recovery; payload-tenant spoof negatives |
| §20.10 | Aggregate serialization (5 rows) | — | Cross-op serialization; collision-concurrency-only; crash/cancel release; no lock across Wait/Sleep; Effect-not-serialized claim |
| §20.11 | Class A bound (5 rows) | — | RO enforcement; hidden-call detection bounds; policy fail-closed; timeout/ambiguity/rollback/reconcile; lost-response duplicate |
| §20.12 | Revocation (6 rows) | Decide-time re-check tests | Pre-attempt gate; in-flight-once; non-mutating reconcile; immutability; same-ID restore |
| §20.13 | Allowlist/sites/determinism (5 rows) | Admit fixtures | Static rejects; runtime Uses on dynamic paths; SiteFor stability; pin-diff fail; Now/NewID replay identity |
| §15/A01–A17 | Operator + red-team v3 legs | P4 battery spec, red-team v1 | 7 operator actions + 17 attacks with v3-specific payloads |

## 11. Migration, compatibility, rollout

- **No migration of Minipps:** none exist yet beyond golden/
  mom slices (which grow in place). `miniapp.json` contract
  versions forward-only; `studio contract check` gates drift.
- **Spec/sdk evolution:** additive shapes stay compatible;
  breaking changes bump async Version + derived fingerprint
  with drain/migrate/hold disposition (§14.3); Flow pinning
  never retargets (§14.4). B/C semantic-only changes are the
  developer's drain responsibility (O1 — document one sentence
  in the guide, not a mechanism).
- **Migrations/bootstrap stay in release/runtime tooling**
  (v3 §24.6): `sdk.New` never migrates; step-marker tables ride
  Miniapp versioned migrations applied by the release path.
- **Rollout order = §7 phases** (A → B1 → B → C → D → OP →
  ACC); each phase exits on its proofs, never on the next
  phase's needs. Class A read prohibition is a recorded
  product decision (P-4 — document so no work unit
  re-litigates it). `LoadReader` wording clarified per the
  Z minor (recorded return covers internal reads).
- **V2P3-04 dependency:** prod-shape RLS/role/TLS proofs need
  per-Miniapp provisioning from that track; AP1 marks those
  legs BLOCKED-on-V2P3-04 (not waived) until it lands.

## 12. Risks, unresolved questions, exact owner actions

**Risks.**

- R-GAP1 (OD-1a amends v3 function-replay): if the owner
  rejects declared-steps translation AND rejects frozen
  changes, Class D has no plannable path — the plan then
  reports D as BLOCKED with the two priced options, not a
  workaround. No silent weakening (§24.5).
- R-GAP2 (OD-2 literal one-tx): same structure — split-tx
  satisfies intent, not letter; literal needs `CheckpointTx`
  frozen change. ADR must force the explicit choice.
- R-GAP3 (in-tx authz STOPPED): k3-tx-gap blocks cancel paths
  + any in-tx authz claim; §16.3's linearization point is
  therefore the attempt-claim commit, with the documented
  check-then-act residual. Do not overclaim.
- R-SCP1 (B1 mistaken for B-full): mitigated by the NON-claims
  list + split conformance doc as AP1-B1 exit gates (the
  prompt's most important distinction, enforced by artifact).
- R-SCP2 (admission scope creep): §18.3 SHOULD-list tempts
  overclaiming static proof — every new rule ships with its
  documented static/runtime division (R-file header pattern).
- R-EV1 (evidence sprawl): mitigated by `ap1-*.log` stems in
  the existing vision area + no new tracker (§9 compliance).
- R-DEP1 (V2P3-04 timing): prod-shape legs marked BLOCKED, never
  PASS-by-local-proxy.

**Unresolved questions (all answerable in AP1-0, none blocking
this plan):** exact tx-bound values (owner publishes); ids-helper
home if the ADR prefers kernel (default sdk); scheduler reuse
shape for triggers (durable timers vs River periodic); operator
package naming; tombstone retention windows (P-5 design).

**Exact owner actions.**

1. Ratify this plan (or request revision) — unblocks AP1-0.
2. Publish Class A tx-bound default + max (T-170) — unblocks
   AP1-A proofs.
3. Ratify SG-1-ADR — unblocks AP1-B/AP1-C journaling proofs
   (drafting may precede).
4. Ratify OD-1-ADR (incl. any §8 amendment + P-3) — unblocks AP1-D.
5. Ratify OD-2-ADR (split-vs-literal) — unblocks D-Tx proofs.
6. Decide P-1 policy-version derivation (recommended: explicit
   developer-declared version) — rides OD-1 or standalone.
7. V2P3-04 provisioning (separate track) — unblocks prod-shape legs.

## 13. Readiness assessment

| Scope | Verdict | Basis |
|---|---|---|
| Class A authoring/admission/validation | PROVEN, reuse as-is | Golden + mom + admit + Verify suites (§2.1). |
| Class A execution | IMPLEMENTABLE NOW (AP1-0 → AP1-A) | All mechanisms exist; no gate blocks. |
| Narrow B slice (single Effect) | IMPLEMENTABLE NOW (AP1-B1) | DoEffect/River/Connection/Uses-check need no gate. |
| Full B multi-site + C | GATED on SG-1 ratification | Viable candidate exists (§6); proofs wait for the ADR. |
| Class D | GATED on OD-1 + OD-2 (+ SG-1 marker half) | OD-1a amends the contract (owner-level); OD-2 split-vs-literal needs the explicit choice. |
| Operators | IMPLEMENTABLE after B/C/D surfaces | No gate except its dependencies. |
| Full §20 acceptance | GATED on the above | Batteries specified (§10); nothing claimed early. |

**What cannot be honestly claimed yet:** any v3 execution
behavior (no executor exists); multi-site re-entry; D replay;
signal/approval delivery; triggers; operators; prod-shape
isolation. The plan claims none of them — every PROVEN in §2
names the loop it actually proves.

**Recommended first implementation phase:** AP1-0 (ids helper +
policy publication + gate ADR drafts), then AP1-A. Reason: AP1-0
unblocks everything (identity is load-bearing for all classes;
values/ADRs are the owner-lead-time items); AP1-A closes the
largest honest gap in §25 order with zero gate dependence and
turns the golden/mom slices from pure-function demos into
executor-proven Minipps; AP1-B1 follows on the same foundation
while SG-1 ratification pends — owner-pending work never stalls
agent engineering.



