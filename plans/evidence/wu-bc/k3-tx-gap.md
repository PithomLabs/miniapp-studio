# WU-BC STEP 2b — STOP: K3 cannot share the cancel transaction (rows 6, 19 BLOCKED)

- Status: slice STOPPED per `plans/prompt68.2_plan.md` §10.2 ("If the K3 grant store cannot
  participate in that transaction, stop and document the precise atomicity gap; do not implement
  a time-of-check/time-of-use race") and the WU-BC mandate ("If K3 grant store cannot share the
  required transaction: STOP that slice + document exact atomicity gap (no TOCTOU workaround)").
- No cancel code written (no `RequestTickCancel`/`CancelBatch`, no tick-control record, no cursor
  cancel states, no migration): a cancel entrypoint without in-tx authorization IS the forbidden
  TOCTOU race, and dead mechanics without an entrypoint would be worse than none.
- Blocked rows: 6 (B timeout/cancellation — the durable-cancel half; the deadline half proceeds
  in STEP 2c), 19 (C cancellation), and the cancel-evidence sub-parts of rows 11 and 23.
  M5 (`B/C RUNTIME COMPLETE`) is BLOCKED on rows 6 + 19.

## 1. The required invariant (§10.2)

"The existing K3 authorization contract must authorize action `tick.cancel` [resp. `batch.cancel`]
for the target tenant/namespace/tick [resp. batch] using the authenticated Miniapp principal in
the same database transaction as the conditional lifecycle transition."

Threat closed by the invariant: principal P authorized at T0, revoked at T1, cancel landing at T2
must be impossible — a revoked principal must never record a cancel against work it no longer
owns. Check-then-act (evaluate policy, then transition) leaves the T1–T2 window open and is
explicitly forbidden for this path ("do not implement a time-of-check/time-of-use race";
"Never accept a caller-supplied actor or boolean as authorization").

## 2. Source locations proving the gap

1. `kernel/authz/authz.go:50-58` — `Policy` is an opaque Go interface:
   `Allows(ctx context.Context, p Permission) (bool, error)`. It takes no transaction handle and
   names no storage. `kernel/authz/authz.go:1-11` (package doc): "Implementations live in
   userland (static tables, database lookups, standing-policy evaluators)". The grant store is
   userland-owned Go state, not adapter state.
2. `kernel/pgstore/atomic.go:37-165` — the canonical adapter's in-tx pattern (`DecideAtomic`):
   `pool.Begin`, row locks (`SELECT ... FOR UPDATE`), conditional writes, commit. Everything
   atomic here is SQL against kernel-owned tables in one `pgx.Tx`. An opaque Go `Allows` call
   cannot execute inside that SQL transaction — there is no grant row to lock or re-read.
3. `kernel/minirun/atomic.go:39-79` — the Memory equivalent (one bundle mutex). A Memory-only
   atomic check+transition is implementable (mutex around check+transition), but Memory is
   test-only and M5 requires PG16/PG18; shipping Memory cancel with a non-atomic PG path is
   exactly the forbidden half-measure.
4. No grant table exists: `kernel/pgstore/migrations/000001–000006` contain audit, idempotency,
   effects, attempts, receipts, cursors — no grant store. No `tick.cancel`/`batch.cancel` action
   exists anywhere in the tree (grep-verified).

Conclusion: "the K3 grant store" (userland Go policy state) cannot participate in pgstore's
SQL transaction. The stop condition is met as a matter of architecture, not effort.

## 3. Attempted resolutions (all rejected, none implemented)

| # | Resolution | Why rejected |
|---|---|---|
| 1 | Check outside tx, transition inside (fail-closed ordering) | IS the forbidden TOCTOU race (§10.2: "do not implement a time-of-check/time-of-use race"). Revoke-between-check-and-transition lands an unauthorized cancel. |
| 2 | Kernel-owned `minirun_grants` table + in-tx `SELECT`, userland populates | New K3 storage contract = public Kernel change: contradicts "Implementations live in userland" (`authz.go`), splits lifecycle authz across two grant stores ("do not add a second authority system", §1.1), and needs the §3.7.6 ADR/Owner gate — which is itself a STOP ("public Kernel change = IMMEDIATE STOP + ADR/Owner report, no workaround"). |
| 3 | `TxAuthorizer` callback interface (userland SQL inside the kernel tx) | Same verdict as 2: new public Kernel contract surface invented by the implementation agent under a frozen boundary = IMMEDIATE STOP. Also strands the default `StaticPolicy` path (immutable policies would need a marker + special case — more invented contract). |
| 4 | Snapshot sharing / advisory locks / serializable isolation | Unsound: none makes Go policy evaluation atomic with the SQL conditional write (snapshot is stale by write time; locks require the userland revoker to cooperate with a lock it doesn't know). |
| 5 | Caller attests authorization (boolean/actor passthrough) | Explicitly forbidden: "Never accept a caller-supplied actor or boolean as authorization." |
| 6 | Memory-only cancel, PG deferred | Forbidden half-measure: M5 requires PG16/PG18; divergent-leg safety semantics for a security boundary are worse than an honest STOP. |

## 4. Why entry/item/effect K3 (STEP 2a) is NOT stopped

§10.1(1) and rows 7/8/20 require authorization "at tick entry and batch entry, with rechecks
before each next item/effect boundary" — with NO in-tx language. The in-tx demand appears ONLY
in §10.2 (cancel). Rows 7/20 proof language ("refused before claim/work", "no claim/start if
unauthorized") specifies check-then-act ordering, matching the established `DoEffect`
check-then-claim precedent (`kernel/minirun/effect.go:99-103`). STEP 2a implements exactly
that, with the residual window documented in code (`kernel/minirun/authzops.go` header).

## 5. Smallest Owner decision to unblock rows 6 + 19

Ratify ONE of the following via the §3.7.6 ADR process (problem, alternatives, typed contract,
conformance, versioning — the plan already supplies the lifecycle design in §10.2):

- **Option A (recommended): kernel-owned minirun grant table.** New forward migration
  `minirun_grants(tenant, subject, object, operation, ...)` + minimal Grant/Revoke API;
  `RequestTickCancel`/`CancelBatch` evaluate the grant with `SELECT ... FOR UPDATE` inside the
  lifecycle tx. Then WU-BC-cancel implements §10.2 verbatim (tick-control record, cursor states,
  single-winner races, `ErrTickCanceled`/`ErrBatchCanceled` K6 closes, audits).
- **Option B: tx-capable K3 extension.** New optional `authz.TxPolicy`-style interface + reference
  Memory/PG implementations in `kerneltest`; cancel entrypoints require it (plain `Policy`
  rejected at the cancel boundary, not silently downgraded).

Either option re-opens ONLY the cancel slice; all other STEP 2 work stands. Until ratified,
rows 6 and 19 remain missing and M5 remains BLOCKED — no B/C gap moves to WU-RTD.
