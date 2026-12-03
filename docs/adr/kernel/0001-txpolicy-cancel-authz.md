# ADR-Kernel-0001: Transaction-capable K3 for durable cancel (`TxPolicy`)

**Status:** Ratified (v6, 2026-12-03; implementation authorized and
complete within this scope).
**Date:** 2026-12-03. **Target commit:** `0a2edca` (`main`).
**Amendment v2:** 2026-12-03 — Owner review required four closures
(Memory sync primitive, static-wrapper reconciliation, cancel
Permission shape, global lock order); decisions 7–10 below. No other
section changed except where noted.
**Amendment v3:** 2026-12-03 — Owner accepted v2 in principle;
required three clarifications. Decision 7 expanded (K6 + competing
paths), decision 8 corrected (deployment requirements, not
auto-detection), decision 9 clarified (Subject provenance), decision
4 scoped to tx-polarity, decision 10 tied to shared race criteria.
(Authorization history preserved below; see Status.)
**Amendment v4:** 2026-12-03 — Owner accepted v3 in principle;
required one focused closure: decision 10 rewritten to establish
atomic lifecycle/K6 completion and recovery semantics (transition
map, linearization point, recovery-first-cancel-check,
decided-ahead definition, failure pairs, crash/rollback proofs on
Memory/PG16/PG18), grounded in `tick.go`, `batch.go`,
`pgstore.go`, `cursors.go`. Decisions 1–9 unchanged.
**Amendment v5:** 2026-12-03 — Owner accepted v4 in principle; one
remaining gap: cancel racing first-claim/adopt between lifecycle
read and K6 write. Decision 10 gains (h): atomic lifecycle gating
of all four K6 claim/adopt operations. Decisions 1–9 and 10(a)–(g)
unchanged.
**Amendment v6:** 2026-12-03 — Owner accepted v5 in principle; one
structural omission: the absent-cursor case. Decision 10(h)
extended with atomic create-if-absent for batch cursor creation
races (first-item claim vs pre-emptive cancel); tick-control
creation follows the identical mechanism. Everything else
unchanged.
**Authority:** `plans/evidence/wu-bc/decision.md` (Option B), unblocking
`plans/evidence/wu-bc/k3-tx-gap.md` (WU-BC rows 6/19 + 11/23 sub-parts).
This ADR is the §3.7.6 vehicle for the narrow public Kernel contract
change below. Frozen K1–K8 primitives, K5/K6 outcome vocabularies, the
single `pgstore` adapter, and all existing `Policy` uses are unchanged.

## Context

`prompt68.2_plan.md` §10.2 requires `tick.cancel`/`batch.cancel`
authorization "in the same database transaction as the conditional
lifecycle transition". The K3 `Policy` interface
(`kernel/authz/authz.go:50-58`) is opaque Go (`Allows(ctx, perm)`)
backed by userland-owned grant state, so it cannot join pgstore's SQL
transaction; WU-BC correctly STOPPED rather than ship check-then-act
(the forbidden TOCTOU race). Six resolutions were evaluated and
rejected in `k3-tx-gap.md` §3. The Owner decision selects Option B:
a tx-capable K3 extension preserving userland grant ownership.

## Decisions

1. **New interface, K3-owned, additive only.** `kernel/authz` gains:
   ```go
   type TxPolicy interface {
       Policy // Allows serves all non-transactional paths unchanged
       AllowsTx(ctx context.Context, tx pgx.Tx, p Permission) (bool, error)
   }
   ```
   plus a `CheckTx` helper mirroring `Check` (validate, nil-policy
   refuse, error-maps-to-deny). No existing signature changes.
   `pgx.Tx` (not a narrow custom tx interface) is the handle: the
   module already requires pgx, and zero adapter glue means zero
   tx-affinity bugs hiding in forwarding code. Cost accepted:
   `authz` imports pgx (new for the package, not the module).
2. **Evaluation inside the lifecycle tx (conditions 1–2).** pgstore's
   cancel methods begin one tx (DecideAtomic pattern), call
   `AllowsTx(tx, perm)` on that same tx, then conditionally
   transition. A PG implementation MUST evaluate using the passed tx
   (its own grant SELECT ... FOR UPDATE); consulting another
   connection or a preliminary check violates this ADR.
3. **Locking protocol (condition 3 + missing-row rule).** Cancel-scope
   grants MUST be persistent rows: revocation is UPDATE (e.g.
   `revoked`), never DELETE — `SELECT FOR UPDATE` on an absent row
   locks nothing (phantom revoke-vs-check race). Tx order is fixed:
   grant row → lifecycle row → K6 close (mirrors DecideAtomic's
   fixed-order deadlock-freedom; revokers touch only the grant row,
   so no lock cycle exists). Absent grant row = deny, never proceed.
4. **Fail-closed pairing (condition 5).** Cancel entrypoints require
   `Stores.Authz` to implement `TxPolicy` (runtime assertion; plain
   `Policy` incl. `StaticPolicy` is refused with a typed error, never
   downgraded). Pairing is enforced by tx polarity: Memory stores
   pass nil tx, PG stores pass a live tx; Memory policies error on
   non-nil tx, PG policies error on nil tx. Mis-paired deployments
   fail loudly instead of authorizing outside the transaction.
   Scope, stated plainly: this mechanism detects tx-polarity
   mismatches ONLY. It cannot detect multi-process deployment, hot
   reload, or revocation-API presence around a custom static
   wrapper — those are userland deployment requirements under
   decision 8, enforced by review and the deployment checklist, not
   by code. No further interface is added for them.
5. **Scope limit.** ONLY `minirun.RequestTickCancel` and
   `minirun.CancelBatch` take `TxPolicy`. Entry/item/effect checks,
   `StaticPolicy`, `DenyAll`, and every other `Policy` consumer are
   untouched. No new primitive, adapter, migration for grants (grant
   storage stays userland-owned), or K5/K6 vocabulary change.
6. **Conformance (condition 4).** `kerneltest` gains `CheckTickCancelAuthz`
   + `CheckBatchCancelAuthz`, run against Memory AND PG16/PG18:
   allowed-cancel commits; denied/no-grant leaves zero state; revoke
   before check denies; revoke-during-check serializes (deterministic
   race via a `beforeDecide`-style seam); missing-row denies; plain
   `Policy` at the cancel boundary fails closed; Memory/PG behavior
   equivalent.

7. **Memory synchronization primitive (amendments 1+3).** Memory
   stores use per-store mutexes today (`MemoryCursor.mu`, per-store
   K6/journal locks, `memoryDecider.mu`), so a naive Memory TxPolicy
   (own mutex) plus a Memory transition (store mutexes) would NOT
   serialize revoke-vs-cancel: revocation could land between check
   and write. The reference Memory implementation MUST therefore
   share ONE bundle mutex across grant-check, grant-revoke,
   lifecycle transition, AND K6 terminalization (the `ErrTickCanceled`
   / `ErrBatchCanceled` K6 `Fail` close is inside the bundle, not
   after it) — same pattern as `memoryDecider` (one mutex, whole
   bundle), extended to cover policy and K6. Concretely: the Memory
   cancel entrypoint and the reference fake's `Revoke` take the same
   mutex; check+transition+K6-close hold it continuously (no unlock
   between). Competing Memory completion and recovery paths MUST join
   the same mutex for their lifecycle+K6 updates (coarse single
   mutex is acceptable: Memory is test/CLI-only, never the
   contended production path — PG serializes via row locks).
   Production userland Memory policies MUST document the same
   sharing or they do not conform. Legal terminal pairs are exactly:
   cancel-wins → (lifecycle `canceled`, K6 failed with the typed
   canceled reason); complete-wins → (lifecycle `completed`, K6
   completed). Conformance proves, deterministically, no partial
   pair (never canceled-lifecycle + completed-K6 or vice versa) and
   a single consistent winner under cancel-vs-complete and
   cancel-vs-recovery/adopt races on Memory; decision 10 requires
   the same criteria on PG.
8. **Static-wrapper reconciliation (amendments 2+3).** The
   persistent-row rule (decision 3) and a static table coexist under
   explicit userland deployment requirements — a static wrapper is
   permitted ONLY when ALL hold: (a) single process (no second
   evaluator can hold a divergent table); (b) no runtime revocation
   API (grants fixed at construction); (c) no hot reload (the Policy
   object is never replaced — replacement is invisible
   revocation-or-grant). Multi-process deployments, deployments with
   revocation, and deployments with reload REQUIRE the PG-backed
   TxPolicy. Honestly stated: a Go type assertion CANNOT detect
   topology, reload, or revocation-API presence, so these three are
   NOT mechanically enforced — they are documented deployer
   obligations, verified by review and the deployment checklist
   (decision 4 enforces tx-polarity pairing only). To make the safe
   shape easy, the documented userland pattern constructs grants
   immutably (copy-on-construct, no setters, no reload method —
   absence of API is absence of capability). `StaticPolicy` itself
   still does not implement `TxPolicy`; kerneltest ships the
   reference fake. No further public interface is added for this.
9. **Cancel Permission shape (amendments 3+3).** Cancel permissions
   reuse the existing canonical renderers — no new identity scheme:
   Object = `TickObject(tenant,namespace,tickID)` /
   `BatchObject(tenant,namespace,batchKey)` (disjoint `tick:` /
   `batch:` prefixes, `idempotency.Join` anti-aliasing); Operation
   = new `tick.cancel` / `batch.cancel` constants beside
   `OpTickExecute`/`OpBatchExecute`. Subject provenance (layering
   made explicit): Subject MUST be populated by the trusted Miniapp
   server boundary from its authenticated principal and passed in as
   the `actor` argument, exactly like entry checks — the runner
   validates non-empty via `Permission.Validate` and evaluates, and
   never authenticates. The Kernel's actor/audit string is NOT
   authentication, and caller-controlled request data (payload
   fields, query params, headers) MUST NEVER determine Subject;
   any future cancel endpoint (MCP/HTTP/CLI) resolves Subject
   server-side from auth context first, and that resolution code is
   in review scope for the boundary (outside the Kernel — the
   Kernel can only prove what it does with the string it receives).
   Conformance adds, on both Memory and PG: empty/malformed-subject
   denial; wrong-subject denial (valid string, no grant) with zero
   writes; no-substitution proof (the evaluated Subject equals the
   passed actor byte-for-byte, never defaulted); cross-tenant denial
   (tenant-A grant vs tenant-B cancel) and cross-namespace denial —
   each deny with zero lifecycle/K6 writes + denial audit and no
   information about other tenants' grants in the error.
10. **Lifecycle/K6 completion, recovery, and lock order
    (amendments 4+4).** The grant → lifecycle → K6 order governs ALL
    paths touching more than one of those rows, not only
    cancellation — and this decision additionally establishes the
    atomic completion/recovery semantics the order protects,
    grounded in current `tick.go`, `batch.go`, `pgstore.go`,
    `cursors.go`.
    (a) Transition map. Tick-control (new record per §10.2):
    absent → `running` on first `Tick` (create-if-absent precedes
    the K6 claim); `running` → `completed`|`failed` (completion),
    `running` → `cancel_requested` (cancel); `cancel_requested` →
    `canceled` only (after quiesce); `completed`|`failed`|`canceled`
    terminal (late cancel replays terminal; late completion stands
    down with zero writes). Cursor: existing
    `running`→`completed`|`aborted` plus `running`→`cancel_requested`,
    `cancel_requested`→`canceled`, quiescent `aborted`→`canceled`
    (direct close); `completed`|`canceled` terminal and immutable
    (`reconcileCursorMiss` gains `canceled`→`ErrTerminalCursor`);
    `aborted` keeps existing resumability. Every transition is
    conditional (version/status predicate in-SQL on PG, checked
    under the bundle mutex on Memory). K6 coordination per
    transition: cancel pairs lifecycle-terminal with K6
    `Fail(ErrTickCanceled|ErrBatchCanceled)` iff the claim is still
    undecided (decided K6 rows are never touched — K6 terminality
    is write-once per `Complete`/`Fail`); completion pairs
    lifecycle-terminal with its K6 `Complete`/`Fail`.
    (b) Linearization point. The conditional lifecycle-row
    transition is THE serialization point for cancel-vs-complete
    (-vs-recovery) on both classes: exactly one of
    {complete, fail, cancel-request} moves the row out of `running`
    first; all losers observe the terminal (or `cancel_requested`)
    state and write nothing. Consequence for implementation:
    completion paths MUST join the lifecycle record — tick
    completion (which today writes K6 only) gains the conditional
    tick-control transition, and batch saves additionally refuse
    `cancel_requested`/`canceled` cursors — otherwise a completion
    could land after a cancel request undetected. `cancel_requested`
    is terminal-for-new-work: only →`canceled` may follow it.
    (c) Recovery checks cancellation FIRST. Tick `awaitOrAdopt` and
    batch redrive MUST load the lifecycle record before adopting
    anything or invoking any handler: `cancel_requested`|`canceled`
    returns terminal immediately (no Adopt, no K6 touch, no
    handler/provider call). A redrive that finds `cancel_requested`
    with quiescent items MAY settle it to `canceled` (transition
    only, zero handler calls) and MUST NOT resume work. Cancel for
    a never-started tick creates the record directly as `canceled`
    (pre-emptive cancel: a later first `Tick` observes terminal
    before claiming, leaving zero K6 state).
    (d) Decided-ahead definition (batch). Item-K6-decided while the
    cursor has not yet advanced is a LEGAL transient (the existing
    `Complete`-then-`Save` split in `runItem` + `save`):
    resume converges via the decided-skip path without re-running,
    and cancel preserves it — committed item outcomes persist into
    the canceled report, and a canceled cursor with decided-ahead
    items stays terminal-canceled (never resumed, never
    re-driven). The reverse (cursor advanced past an undecided
    effect/receipt) remains impossible: cursor advance requires
    `runItem` nil plus the Row-18 unconfirmed-effect refusal.
    (e) Failure pairs. Legal terminal pairs, failures included —
    tick: (`completed`, K6-completed), (`failed`, K6-failed incl.
    fn-error and `TickTimeoutError`), (`canceled`, K6-failed with
    the typed canceled reason); batch cursor/item scopes follow the
    same family rule per item (`aborted` cursor keeps the failed
    item undecided-and-resumable per existing semantics;
    `Continue` records K6-failed + report entry). ILLEGAL in all
    cases: lifecycle-terminal × K6-undecided (post-bundle),
    `canceled` × K6-completed-success, `completed` × K6-failed,
    and any K6 overwrite of a decided row.
    (f) Crash/rollback proofs, all legs. Denial leaves lifecycle +
    K6 byte-identical (only the denial audit appended — audit is
    evidence, not state). Mid-bundle failure (a `beforeDecide`-style
    seam failing the tx after staged writes, or audit-sink failure
    on Memory) leaves zero state writes anywhere: PG by tx
    rollback, Memory by validate-then-apply under the decision-7
    bundle mutex. Crash-mid-item-converges (decided-ahead resume),
    cancel-vs-complete single-winner, and cancel-vs-recovery
    (adopter never invokes the handler/provider under cancel) are
    proven on Memory, PG16, and PG18 by the same conformance
    checks — same pair-legality + single-winner criteria as
    decision 7, via row-lock serialization on PG.
    (g) Deadlock-freedom: completion paths hold one lock at a time
    and lose cleanly (version/epoch mismatch → fenced/stale, never
    partial commit); `DecideAtomic` holds K6→K5 over disjoint rows.
    The multi-row txs in {grant, lifecycle, K6} space are exactly
    the cancel bundle (grant → lifecycle → K6) and the (h)
    claim/adopt bundles (lifecycle → K6) — same relative order on
    shared rows, so no lock cycle exists. Normative: any future
    multi-row path in this space MUST take grant → lifecycle → K6.
    (h) Atomic lifecycle gating of K6 claim/adopt (amendment 5).
    Each of the four operations — first-tick K6 claim (`Tick`),
    tick K6 adoption (`awaitOrAdopt`), first-item K6 claim
    (`acquireItem`), item K6 adoption (`acquireItem`) — MUST check
    or lock the lifecycle row (tick-control / cursor) AND establish
    the K6 claim or adoption as ONE serialized operation. A
    preliminary status read followed by a separate claim/adopt is
    explicitly insufficient: cancel landing in between would be
    missed. PG: one tx taking the lifecycle row lock then the K6
    write (lifecycle → K6, consistent with cancel's grant →
    lifecycle → K6 prefix order — same relative order, no cycle).
    Memory: join the decision-7 bundle mutex. Gate rule:
    tick `running` (absent → create-if-absent inside the same
    bundle, then proceed) and cursor `running`|`aborted` proceed;
    `cancel_requested`|`canceled` (and `completed`, routed to the
    existing replay path) refuse with zero K6 writes — no row
    created, no generation bumped, no lease touched, no handler
    invoked. Both race directions pinned: execution-wins →
    cancellation observes the live claim/lease and quiesces it
    through the normal fence path before terminalizing (never
    orphans a running holder, never overwrites its outcome);
    cancellation-wins → subsequent claim/adopt refuses as above.
    K3 re-checks stay pre-bundle per the accepted check-then-act
    precedent (gap §4): TxPolicy is required ONLY at cancel
    (decision 5 scope preserved), and revocation-vs-claim remains
    the documented residual, unchanged by this ADR. Conformance:
    deterministic race per op × direction on Memory, PG16, PG18
    (pause inside the bundle between lifecycle lock and K6 write
    via a `beforeDecide`-style seam; run the competitor; assert
    single winner, legal pair per (e).
    Absent-cursor creation race (amendment 6): first-item claim and
    pre-emptive cancellation serialize on the cursor identity
    `(tenant, namespace, batch)` — SELECT FOR UPDATE on a missing
    row locks nothing and MUST NOT be relied upon. PG mechanism:
    conditional INSERT against the cursor primary key (`INSERT ..
    ON CONFLICT DO NOTHING RETURNING`), then, on conflict, lock
    the existing row (`SELECT .. FOR UPDATE`, which now has a row
    to lock) and follow its observed state; if the winner aborted
    between conflict and lock, retry the insert in-bundle (bounded)
    or return a redrive conflict — either way exactly one outcome
    is established and no double-create is possible. Memory: the
    same check-create-or-follow under the decision-7 bundle mutex.
    Winner semantics: execution-wins → running cursor created and
    K6 claim established atomically in the same bundle; a later
    cancel observes the live claim and quiesces it through the
    normal fence path. Cancellation-wins → terminal `canceled`
    cursor created; every later claim refuses with zero K6 writes
    (no row, no version bump, no lease change) and zero handler
    invocation. Tick-control creation follows the identical
    mechanism. Conformance adds, on Memory, PG16, PG18:
    first-claim-vs-preemptive-cancel races in both win directions
    (single winner, winner state exact, loser follows-or-refuses
    with zero stray writes), concurrent double-create (one row,
    one winner), and crash-between-create-and-K6 (rollback leaves
    no cursor and no K6 row — a later attempt cleanly recreates).
    Implementation note (F2 alignment, behavior-identical): item
    claims on an absent cursor proceed WITHOUT creating the row —
    creation is deferred to the first atomic record, and a racing
    pre-emptive cancel converges via record-gate refusal (the
    orphaned K6 claim goes inert: unadoptable and uncompletable
    under a canceled cursor) rather than via claim-time
    conditional-INSERT. Claim-time conditional creation REMAINS the
    mechanism for tick controls. End-state contract is identical in
    every interleaving (verified: `batch-cancel-mid-run` asserts
    orphan + refusal; preemptive tests assert zero-K6); this
    paragraph records the implemented item mechanism so the text
    matches the proven behavior. No decision reopened.

## Alternatives considered

- **Option A (kernel-owned `minirun_grants` table):** rejected by the
  Owner decision — moves grant ownership into the Kernel, creates a
  second authorization authority, and changes the intended
  architecture to make SQL easier.
- **Check-then-act / caller attestation / Memory-only / snapshot or
  advisory tricks:** rejected in `k3-tx-gap.md` §3 (forbidden TOCTOU,
  forbidden attestation, forbidden half-measure, unsound).
- **Narrow custom tx interface instead of `pgx.Tx`:** rejected — the
  required adapter is exactly where tx-affinity bugs would hide, with
  no compensating benefit since pgx is already a module dependency.

## Consequences

- On ratification: implement TxPolicy + reference Memory/PG fakes in
  `kerneltest`, then resume WU-BC rows 6/19 (+11/23 sub-parts) per
  §10.2 verbatim, then rerun all affected Class B/C suites; recalc M5
  only when every applicable §10.5 row passes (decision.md steps 2–4).
- Miniapp authors wanting static cancel grants write a conscious
  10-line `TxPolicy` wrapper (documented pattern); nothing grants it
  silently. Multi-process deployments MUST use the PG-backed policy;
  the pairing rule enforces this.
- `StaticPolicy` deliberately does NOT implement `TxPolicy`
  (immutability is process-local; cross-process static tables would
  silently split-brain revocation).
