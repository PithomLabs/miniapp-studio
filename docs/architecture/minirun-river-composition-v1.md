# Minirun/River Composition Markers v1 (Owner ruling D1, derived)

| Field | Value |
|---|---|
| Status | PROPOSED (markers defined; binding awaits TB6 contract verification) |
| Date | 2026-12-03 (UTC) |
| Authority | Owner decision D1 (approve composition); Technology Boundary Policy v1 §3 |
| Scope | Derives enforceable admission markers from the ruling. Defines no new behavior. |

## 1. The ruled split (authoritative text)

- **River** owns job delivery, scheduling, and queue retries.
- **Minirun/K5–K8** own execution safety: claims, fencing, idempotency, and effect
  reconciliation.
- The two must never become competing queue or scheduling authorities.

Consequences used below: "River backed by Neon" in code means the `riverqueue`
library worker/enqueue path inside a Neon transaction. "Minirun-only" means Tick/
Batch/K5–K8 usage with no queue library. Minirun-only satisfies PG-native
attestations, never a River declaration, and vice versa.

## 2. Authority non-compete rules (binding on admission design)

1. River delivers and redelivers; it must not write K5/K6/K8 rows or implement
   claim/fence/idempotency semantics. A River worker reaching into effect-journal
   tables directly is a boundary violation (execution safety belongs to minirun).
2. Minirun executes safely; it must not implement delivery or scheduling. Polling
   loops, cron-like reapers-as-delivery, or bespoke retry schedulers inside
   minirun-composed code are violations (delivery belongs to River).
3. River retries are delivery retries (redeliver the job); effect retries happen
   only inside minirun attempt semantics or DBOS steps. A River retry configured
   to re-fire a non-idempotent effect without a K6 claim is a violation.
4. No workload names two delivery authorities (River + bespoke scheduler) or two
   safety authorities (minirun + hand-rolled claims). One authority per concern.

## 3. Per-class marker table (TB6 enforcement input)

| Declared | Required markers (all must hold) | Forbidden markers (any fails) |
|---|---|---|
| A | Sync Go handler path; Neon tx; no queue/engine usage | minirun Tick/Batch, River enqueue/worker, DBOS workflow APIs, durable waits |
| B | River enqueue marker + River worker entrypoint **and** minirun Tick safety markers (K6 claim on the job identity) | Minirun-only claiming B; River-only without K6 claim; DBOS APIs |
| C | River enqueue + worker **and** durable-progress markers (cursor/progress rows) **and** per-record idempotency markers (K6 per record) | Batch without progress; progress without per-record keys; DBOS APIs unless DBOS-with-ADR markers also hold |
| D (PG-native) | PG-native durable-spine markers (TBD — no runtime exists; WU-RTD scope) | Any engine import; DBOS APIs unless DBOS-with-ADR markers hold |
| D (DBOS exception) | DBOS workflow markers (`RegisterWorkflow`/`RunWorkflow`/`Recv`/steps/transactions) **and** adapted-ADR reference + approval state + evidence links | DBOS markers without approved ADR evaluation; dual-substrate routing |

DBOS-evidence markers reference the ADR record shape from `docs/adr/0003-*` §6
(Neon project/branch evidence links, pinned versions, per-operation record).

## 4. Current-tree transition state (verified 2026-12-03 @ 2b5ce5f)

- **No `river/` adapter package exists; no `riverqueue` dependency; the framework
  ships no River executor.** River-marker checks therefore cannot pass for any
  workload today.
- **No Class B business code exists in tree** (`ClassB` references only in
  `spec/`, `admit/`, `runner/`, `tools/`, `approve/` + fixtures; `miniapps/`
  holds plans only). No current-tree breakage from activating B checks.
- **No PG-native Class D runtime exists** (WU-RTD scope; framework executors are
  `classa/` + `dbos/` only). D-PG-native declarations cannot pass today either.
- **Material implication (fail-closed, following D1):** until the `river/`
  adapter lands (RT track, out of scope of this plan) and WU-RTD delivers a D
  runtime, Class B declarations and PG-native Class D declarations fail admission
  with explicit diagnostics ("River adapter not implemented" / "no PG-native D
  runtime"), not with silent passes or interim minirun-only acceptance. The only
  operable Class D path today is DBOS-with-approved-ADR (e.g. w1pilot-shaped
  workloads after TB2 ratification). This implication is stated here so approval
  of this note is informed; it changes no ruling.

## 5. TB6 contract-verification questions (entry gate, one per marker family)

TB6 must answer each with cited evidence before implementing the corresponding
check; unverifiable markers stay unimplemented and fail closed:

1. **River enqueue:** pinned `riverqueue` version + transactional-enqueue API
   reference; proof enqueue can share the caller's pgx tx with the K6 claim
   (or the exact two-phase shape and its failure windows, if not).
2. **River worker:** worker entrypoint API + retry/backoff semantics reference;
   proof retries are delivery-scoped (no effect re-fire outside minirun claims).
3. **Minirun Tick/Batch:** existing K5/K6 contract refs (no new proof needed —
   cite kernel docs); proof of the *absence* rule (A-files must not use runners)
   via the current `checkClassBinding` implementation.
4. **DBOS markers:** exact `dbos-transact-golang` API set constituting "DBOS use"
   (Register/RunWorkflow/Recv/steps/transactions/Sleep/signals) with version ref;
   proof each is AST-detectable at admission time.
5. **Framework override path:** end-to-end trace of `contract.checkSubstrate`
   callers (registry/admission/server paths); proof of what a Studio-side FAIL
   does to a framework PASS (refuse/route/flag) at each call site. No trace, no
   override claim.
6. **PG-native D markers:** deferred to WU-RTD (no runtime to verify against);
   record the deferral explicitly in TB6 evidence.
