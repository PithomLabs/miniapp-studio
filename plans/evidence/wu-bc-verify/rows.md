# WU-BC verification step 1 — §10.5 matrix row re-verification

- Target: repo `/home/chaschel/Documents/go/miniapp-studio` @ `b06bf9820393018ae99a39c09ab25970a41919e3` (HEAD confirmed at session start; read-only except this file).
- Source: parent plan `plans/prompt68.2_plan.md` §10.5 (lines 650-685); exec plan `plans/prompt68.2_exec_plan2.md` rule 7 (verify rows before code).
- Status rubric (per §10.5): **complete** = source + specific regression tests prove the invariant; **partial** = implementation exists but the exact required scenario or a required layer lacks proof; **missing** = capability absent; **N/A** = does not apply, with rationale.

## Cross-cutting execution note (applies to every row)

- Ran here (read-only, this session): `go test ./kerneltest/ ./minirun/ -count=1` → `ok kerneltest 3.217s`; `go test ./kerneltest/ -count=1 -race` → `ok 4.281s`; `go vet ./minirun/ ./kerneltest/` → clean. So every Memory-leg `Check*` below plus `-race` is green at the target commit.
- PG leg: every `Check*` is wired to Postgres in `kernel/pgstore/pgstore_test.go` and `Taskfile.kernel.yml test:db` runs the suite on PG16 (`:5546`) + PG18 (`:5547`), but PG execution was NOT re-run in this session (needs docker/live DB; out of read-only scope). PG tests skip honestly without `KERNEL_TEST_DATABASE_URL` (`kernel/pgstore/pgstore_test.go:23-30`). "Complete" rows below therefore still need one `task kernel test:db` re-run before the M5 gate; per-row Gaps say "none" only for the code/test delta.
- `-race` on the PG leg is not in `Taskfile.kernel.yml test:db` (race runs on Memory via `test` only) — a harness gap WU-BC step 2 should close, not attributed to individual rows.

## Row 1 — B: claim, lease, fencing, single winner

- Status: **complete**
- Implementation evidence: `kernel/minirun/tick.go:49-71` `Tick` (K6 `Claim`, positive-lease gate at :57-59); `tick.go:76-123` `runWinner` (renewal loop :83, fence-loss stand-down :87-94, final synchronous `Renew` ownership proof :98-104); `tick.go:129-188` `awaitOrAdopt` (decided replay, expiry-gated `Adopt`, bounded await); `kernel/minirun/lease.go:17-29,43-69` fail-closed renewer (any renewal error latches loss, cancels handler ctx).
- Test evidence: `CheckFencedLeases` (`kernel/kerneltest/fences.go:46-179`) — live-lease adopt refusal, expiry adopt gen bump, stale-fence `ErrFenced`, 16-way concurrent adopt elects exactly 1 winner (`fences.go:144-178`); `CheckTick` 16-way race, all read winner (`kernel/kerneltest/runners.go:45-70`); `CheckTickRedrive/renewal-stand-down` (`fences.go:320-361`) — fenced winner makes 0 provider calls, records nothing, follow-up adopts and completes with exactly 1 total call; `TestAdoptSQLUsesDBTime` (`kernel/pgstore/pgstore_test.go:124-152`) — Claim/Adopt/Renew use DB `now()`; `TestTickClosedPool` (`pgstore_test.go:332-346`) — dead store fails pre-claim with handler never run. Memory + PG legs wired (`memory_test.go:38-46`, `pgstore_test.go:109-117,246-279`).
- Gaps: none (code/test delta). Prior "reported CheckX" claims all confirmed by reading bodies above.

## Row 2 — B: bounded handler execution

- Status: **missing**
- Implementation evidence: `TickPolicy` has only `Await` + `Lease` (`kernel/minirun/tick.go:13-26`); no `MaxDuration` field exists anywhere in `kernel/minirun` (grep-verified); handler runs on a cancel-only lease ctx (`tick.go:81`) with no deadline.
- Test evidence: none — `CheckTickRedrive` bounds only duplicate *wait* (`Await`), never handler runtime (e.g. `renewal-keeps-alive`, `fences.go:295-314`, proves a slow handler *can* finish under renewal).
- Gaps: add positive `MaxDuration` to `TickPolicy`, deadline-bound handler ctx (earlier of caller/policy deadline), timeout test proving no completion/effect after deadline or fence loss.

## Row 3 — B: duplicate invocation and replay

- Status: **complete**
- Implementation evidence: `awaitOrAdopt` decided-replay path (`kernel/minirun/tick.go:132-138`), `ErrAlreadyDecided`→`Lookup` loop (`tick.go:152-157`).
- Test evidence: `CheckTick` (`runners.go:22-86`) — sequential replay returns winner bytes with `dup=true, runs==1` (:37-44), 16-way concurrent redelivery all read `winner` (:45-70), terminal-failure replay never re-executes (:71-85); `CheckTickRedrive/decided-replay` (`fences.go:270-291`) and `/pause-before-check` (`fences.go:404-457`) — gated duplicate parked pre-Adopt reads winner outcome with 0 dup runs. Memory + PG legs wired.
- Gaps: none (code/test delta).

## Row 4 — B: crash/restart and adoption

- Status: **complete**
- Implementation evidence: expiry-gated `Adopt` + audited adoption before run (`tick.go:139-151`); renewal stand-down without recording (`tick.go:87-94`, `lease.go:17-29`).
- Test evidence: `CheckTickRedrive` (`fences.go:226-458`) — `/crash-adopt` orphans a claim, duplicate adopts at gen 2, runs once, emits audited `tick.adopted` (:233-266); `/renewal-stand-down` 0 provider calls + undecided claim + single-call recovery (:320-361); `/audit-failure` dead sink fails loud then recovers (:365-386); `/pause-before-check` no double-execution (:404-457). Memory + PG legs wired.
- Gaps: none (code/test delta).

## Row 5 — B: retryable/permanent failure and retry exhaustion

- Status: **partial**
- Implementation evidence: K7 pure policy/runner (`kernel/retry/retry.go`, `OutcomeForClass` at :200); tick fn-error → terminal `Fail` (`tick.go:105-114`); effect-level `DoRetry` with fresh K3 (`kernel/minirun/lifecycle.go:55-74`).
- Test evidence: `CheckRetry` (`kernel/kerneltest/effects.go:240-435`) — delays, exhaustion count, cap refusal, Retry-After honor/over-cap, Ambiguous single-execution, `OutcomeForClass` mapping, deadline, cancel; `CheckAuthorizedLifecycle/retry-success` + `/retry-revoked` (`lifecycle.go:154-189`) — reopen attempt 2, revoked retry leaves op FAILED + `effect.denied`; `CheckTick` failure replay (`runners.go:71-85`).
- Gaps: (a) "no hidden tick retry loop" is true by inspection (`tick.go` has no loop) but pinned nowhere in docs/tests; (b) `OutcomeForClass` is tested but consumed by nothing in `minirun` (only `CheckRetry` references it); (c) timeout/permanent-failure representation in tick status evidence needs Row 2's deadline first.

## Row 6 — B: timeout/cancellation

- Status: **missing**
- Implementation evidence: none — no `RequestTickCancel`, no tick-control record/table, no `cancel_requested`/`canceled` lifecycle states, no `tick.cancel` K3 action (grep over `kernel/minirun` finds only `context.WithCancel` lease plumbing). Caller `ctx` cancel only aborts the duplicate await loop (`tick.go:178-181`); a running handler has no deadline and no cancel-request observation point.
- Test evidence: none.
- Gaps: entire §10.2 tick design — durable `minirun_tick_runs` record, `running→cancel_requested→canceled` conditional transitions fenced by generation, K3 `tick.cancel` in-tx, worker quiescence checks, `ErrTickCanceled` K6 close, `tick.cancel_requested`/`tick.canceled` audits, crash-after-request adoption, in-flight UNKNOWN preservation.

## Row 7 — B: K3 at tick entry

- Status: **missing**
- Implementation evidence: none — `kernel/minirun/tick.go` contains zero `authz` references (verified: `authz.Check` appears only in `effect.go`/`lifecycle.go`); `Tick` accepts a bare `actor` string (`tick.go:54-56`) with no policy parameter and no grant check before claim/work.
- Test evidence: none (closest is `empty-actor` pre-claim validation, `fences.go:389-400`, which proves attribution, not authorization).
- Gaps: tick-entry authorization gate — unauthorized/revoked tick refused before K6 claim, work, and resource allocation, with denial audit + adversarial test.

## Row 8 — B: K3 before effect/revocation

- Status: **partial**
- Implementation evidence: `DoEffect` pre-claim K3 (`kernel/minirun/effect.go:99-101`, denial journals nothing via `denyEffect`); `DoRetry`/`DoResolve`/`DoResume`/`ResumeEffect`/`DoReconcile` all re-read policy at entry (`lifecycle.go:60,83,106,133,193`).
- Test evidence: `CheckDoEffect` denied-permission case — error, attempt never runs, `Journal.Lookup` returns `ErrNoEffect` (`runners.go:243-255`); `CheckAuthorizedLifecycle` `/retry-revoked`, `/resolve-revoked`, `/reconcile-revoked` (`lifecycle.go:174-189,208-220,516-538`) — togglePolicy flip denies, op unmoved, fence unchurned, `effect.denied` audited.
- Gaps: no K3 recheck between winner-start and decide — `AtomicDecision` carries no policy/perm and `DecideAtomic` re-verifies only the fence (`kernel/minirun/atomic.go:15-27,58-79`), so revocation observed mid-flight does not stop the in-flight decide (note `effect.go:79-82` claims RU-R4 adds re-verification "before each fence transition", but `DoResume`/`ResumeEffect` check once at entry, before `Adopt`, not before decide). Missing: explicit revocation-before-effect test on the `DoEffect` path and proof no new effect begins after revocation is observed mid-execution.

## Row 9 — B: rerun without duplicate business effect

- Status: **partial**
- Implementation evidence: tick replay never re-executes (`tick.go:132-138`); effect terminal replay (`effect.go:114-120,190-195`); keyless redrive governed by handler `DoEffect` under K6 capability contract (`batch.go:112-118` doc, same pattern available to tick handlers).
- Test evidence: `CheckTick` replay/failure-replay (`runners.go:37-44,71-85`); `CheckDoEffect` confirm/fail/unknown replay with `called==false` (`runners.go:211-242`); `CheckDoEffectFences/key-honoring-single-charge` (`fences.go:555-620`) — fenced winner + adopter = exactly 1 provider charge over 2 calls; `/keyless-unknown-zero-refire` (`fences.go:625-676`) — adopter returns UNKNOWN with 0 re-calls; `CheckAuthorizedLifecycle` reconcile-finality/duplicate-risk (`lifecycle.go:405-468`).
- Gaps: no tick↔effect *composition* test — no test runs `DoEffect` inside a `Tick` handler and redrives the tick to prove the business effect is not duplicated (the batch analogue exists: `keyless-redrive`, `redrive.go:208-257`).

## Row 10 — B: tenant isolation

- Status: **partial**
- Implementation evidence: K6 composite keys tenant/namespace/key (all claims keyed by tenant, e.g. `tick.go:50`); joined provider keys embed full identity (`CheckDoEffectFences` asserts `Join(tenant, ns, op)`).
- Test evidence: `CheckIdempotencyStore` isolation subtest — same key under other tenant/namespace claims independently (`conformance.go:269-278`, both legs); `CheckDoEffectFences/joined-keys` — tenant-a/b keys differ, no cross-tenant collision (`fences.go:527-550`).
- Gaps: no tick-level cross-tenant tests — same tickID under different tenants running independently, and cross-tenant `Tick`/`TickResult`/claim/read refusal probes, are untested. (Cancel-API probes N/A — Row 6 missing.)

## Row 11 — B: status/audit/evidence

- Status: **partial**
- Implementation evidence: `tick.started/completed/failed/fenced/adopted/redriven` emits (`tick.go:77-80,89-91,99-103,107-108,118-121,145-149`); mandatory-evidence `emit` fails the op on sink failure (`minirun.go:268-294`).
- Test evidence: `CheckSuccessReadbacks/tick` — `tick.completed` audit + replay-reads-recorded-value (`lifecycle.go:856-873`); `CheckEvidenceFailure` `/tick-started`, `/tick-fn-failure` (boom+audit joined), `/tick-fenced` (fenced+audit joined), `/tick-adopted` (adopted-but-unaudited never runs) (`evidence.go:51-96,222-240`); `CheckTickRedrive` asserts `tick.adopted` audit (`fences.go:253-265`); `TestNoSilentEvidence` structural `_ =` sweep over tick/batch/effect/lifecycle (`evidence_test.go:16-29`).
- Gaps: timeout/cancel/revocation tick events cannot exist until Rows 2/6/7 land; no-silent-evidence coverage for those future emits needed then.

## Row 12 — C: batch and item identity

- Status: **complete**
- Implementation evidence: `itemsDigest` length-prefixed sha256 over ordered IDs (`minirun.go:247-257`); escaped `Join(batchKey, itemID)` item claims, never separator-joined (`batch.go:227-229`); resume-identity-before-fast-path digest check (`batch.go:164-176`).
- Test evidence: `CheckBatchKeyIsolation` (`redrive.go:403-459`) — 4 alias groups (separator ambiguity, escape order, unicode) each run exactly once + hostile shapes (percent/unicode/200-char) run clean; `TestJoinComposition` (`fences_test.go:16-95`); `CheckBatchRedrive/shape-refusals` — reorder/substitute/prefix-shift all refuse with "different item list" (`redrive.go:262-282`); `/digest-tamper` corrupted stored digest refuses (`redrive.go:288-314`); `CheckBatch` shape-changed resume refused (`runners.go:182-185`). Memory + PG legs wired.
- Gaps: none (code/test delta).

## Row 13 — C: bounded count/bytes/time/concurrency

- Status: **partial**
- Implementation evidence: `BatchPolicy{MaxItems, OnError, Lease}` (`batch.go:24-36`); oversize refused pre-run (`batch.go:148-150`); positive-lease gate (`batch.go:127-129`); sequential single-loop execution by construction (`batch.go:224-285`).
- Test evidence: `CheckBatch` oversized-batch refusal (`runners.go:107-110`).
- Gaps: no aggregate input/payload byte limit (`Item.Payload` unbounded, `batch.go:40-43`); no `MaxDuration`/`ItemTimeout` fields or deadline enforcement; `MaxConcurrency=1` is structural, not an explicit policy field with a refusal test. Missing: oversize-bytes and overall/per-item timeout refusal tests.

## Row 14 — C: cursor integrity and resume

- Status: **partial**
- Implementation evidence: versioned conditional `Save` (stale loses, terminal immutable) (`minirun.go:184-214`); cursor statuses + validation (`minirun.go:86-90,120-133`); resume identity before fast path (`batch.go:164-195`); monotonic offset, terminal coherence check (`batch.go:286-293`).
- Test evidence: `CheckCursor` (`redrive.go:23-111`) — malformed key/cursor refusal, v1 landing, stale-save loss, terminal immutability, M3 Report-alias pins both directions; `CheckBatchRedrive` `/interleaved` offsets never retreat + terminal stability (`redrive.go:357-396`), `/coherence` corrupt-set completion refuses (`redrive.go:319-352`), `/digest-tamper` refuses (`redrive.go:288-314`); `CheckBatch` abort→resume 1/2/1 counts (`runners.go:135-165`). Memory + PG legs wired.
- Gaps: crash-mid-chunk untested — no test crashes between item K6 `Complete` and cursor `save`, so the decided-item skip path (`errItemDecided`, `batch.go:236-247,318-320`) has no direct proof; no test asserts the cursor can never advance beyond durable outcomes under that interleave.

## Row 15 — C: partial success/error policy

- Status: **partial**
- Implementation evidence: `OnErrorAbort`/`OnErrorContinue` (`batch.go:13-22`); abort leaves item undecided + cursor aborted (`batch.go:259-268`); continue records `Fail` + per-item error (`batch.go:270-278`); set-derived counts (`BatchReport.recount`, `batch.go:57-61`).
- Test evidence: `CheckBatch` abort→redrive completes with 1/2/1 run counts (`runners.go:135-165`); continue-partial `Completed=2/Failed=1/Errors["i-1"]="bad row"` (`runners.go:166-180`); `CheckBatchRedrive/coherence` (`redrive.go:319-352`).
- Gaps: no selective-retry test (resume a Continue batch and prove only eligible items run; `Continue` batches are never resumed in tests); no failure-report persistence test (partial/aborted report readable via `BatchReport` accessor after abort — `CheckSuccessReadbacks/batch` covers success only, `lifecycle.go:875-895`).

## Row 16 — C: per-item idempotency

- Status: **partial**
- Implementation evidence: `acquireItem` claim/adopt/decided/conflict (`batch.go:309-336`); `runItem` renewal + final-`Renew` ownership proof before any recording (`batch.go:346-368`).
- Test evidence: `CheckBatchRedrive/concurrent-drivers` — 8 racers, 1 full winner, each item runs exactly once (`redrive.go:135-178`); `/crash-adopt` undecided-expired item adopted at gen 2, completes once (`redrive.go:182-203`); `/keyless-redrive` crashed keyless effect surfaces UNKNOWN with 0 provider re-calls through handler `DoEffect` (`redrive.go:208-257`); `CheckBatch` replay runs==1 (`runners.go:122-134`).
- Gaps: no item-level key-honoring provider proof — single-charge recovery is proven only at raw `DoEffect` level (`key-honoring-single-charge`, `fences.go:555-620`), never through a batch item redrive; duplicate item *delivery* converges via replay but has no dedicated duplicate-delivery test at item granularity.

## Row 17 — C: crash/restart/concurrency/fencing

- Status: **partial**
- Implementation evidence: per-item K6 claims + versioned cursor saves serialize drivers; `DriverConflictError` fail-fast (`batch.go:73-88,231-235,251-254`); `runItem` fence-loss → conflict, records nothing (`batch.go:353-360`).
- Test evidence: `concurrent-drivers` (above); `crash-adopt` (above); `interleaved` convergence (`redrive.go:357-396`); `CheckCursor` stale-save loss (`redrive.go:64-74`). Memory + PG legs wired; `-race` green on Memory here.
- Gaps: no renewal-failure-during-`runItem` test (the tick analogue `renewal-stand-down` exists; no `renewFailStore` batch test proves stale item-worker zero-write); no loser-conflict→redrive→converge loop test (conflict is proven, redrive-after-conflict convergence is not); `-race` on PG leg is a harness gap (see cross-cutting note).

## Row 18 — C: effect/receipt/cursor ordering

- Status: **partial**
- Implementation evidence: cursor advances only after `runItem` returns nil (`batch.go:280-284`); layering doc — re-fire governance lives in handler `DoEffect` (`batch.go:112-118`).
- Test evidence: `CheckBatchRedrive/keyless-redrive` (`redrive.go:208-257`) — redriven keyless item returns UNKNOWN as the item error with 0 provider re-calls, effect row stays UNKNOWN.
- Gaps: no explicit assertion that the cursor cannot advance past an unconfirmed effect/receipt — cursor advance keys off handler-nil, not on effect/receipt state, so a handler returning nil without confirming still advances; ordering is convention (handler must return the `DoEffect` error), not runner-enforced or test-pinned.

## Row 19 — C: cancellation

- Status: **missing**
- Implementation evidence: none — no `CancelBatch`, no `cancel_requested`/`canceled` cursor states (only `running/completed/aborted`, `minirun.go:86-90`; PG CHECK `status IN ('running','completed','aborted')`, `000003_cursors.up.sql:13`); caller `ctx` cancel only stops the invocation, with no durable request, no new-item stop, no in-flight settle, no terminal-cancelled semantics.
- Test evidence: none.
- Gaps: entire §10.2 batch design — `cancel_requested`/`canceled` cursor lifecycle, `minirun.CancelBatch` conditional versioned transition + K3 `batch.cancel` in-tx, idempotent re-request, `aborted→canceled` direct close, `completed` preservation, terminal-cancelled resume rejection, `ErrBatchCanceled` K6 close, `batch.cancel_requested`/`batch.canceled` audits, cancel/complete and cancel/item-start single-winner races.

## Row 20 — C: K3 at batch entry and item boundaries

- Status: **missing**
- Implementation evidence: none — `kernel/minirun/batch.go` contains zero `authz` references; `RunBatch` accepts a bare `actor` string (`batch.go:130-132`) with no policy parameter, no batch-entry check, and no per-item/effect-boundary recheck.
- Test evidence: none.
- Gaps: batch-entry authorization gate (no claim/start if unauthorized) + revocation-between-items enforcement (revoke prevents next item/effect), with adversarial tests.

## Row 21 — C: duplicate batch submission

- Status: **partial**
- Implementation evidence: completed replay (`batch.go:185-195`); resume identity digest check (`batch.go:171-176`); per-item claims + versioned saves serialize concurrent drivers (`batch.go:224-285`).
- Test evidence: same key+input replay with runs==1 (`CheckBatch`, `runners.go:122-134`); terminal stability across replays (`interleaved`, `redrive.go:391-395`); changed input refuses (`shape-refusals`, `redrive.go:262-282`; `CheckBatch` b1/items(5), `runners.go:182-185`); same-input conflicting concurrent submit converges without duplicate work (`concurrent-drivers`, `redrive.go:135-178`).
- Gaps (narrow): conflicting concurrent submit with *different* item lists racing on one key is untested (single-winner vs digest-refusal outcome unpinned).

## Row 22 — C: tenant isolation

- Status: **partial**
- Implementation evidence: tenant-scoped cursor keys (`CursorKey{Tenant,...}`, `minirun.go:92-97`; PG `PRIMARY KEY (tenant, namespace, batch)`, `000003_cursors.up.sql:12`); item K6 keys tenant-scoped (`batch.go:229`).
- Test evidence: key-composition isolation only — `CheckBatchKeyIsolation` (Row 12) and K6 isolation subtest (`conformance.go:269-278`); no cursor/batch-level tenant test exists.
- Gaps: no cross-tenant cursor/report probes — tenant B loading/resuming tenant A's cursor, or reading its report via `BatchReport` (`bundle.go:125-139`), is never attempted-and-refused in tests. (Cancel probes N/A — Row 19 missing.)

## Row 23 — C: status/report/audit

- Status: **partial**
- Implementation evidence: `batch.started/completed/item.failed` emits + `BatchReport` (`batch.go:198-201,255-258,294-299`); durable cursor report JSON (`minirun.go:77-83`).
- Test evidence: `CheckBatch` partial report (`runners.go:166-180`); `CheckSuccessReadbacks/batch` — `batch.completed` audit + identical-report replay (`lifecycle.go:875-895`); `CheckEvidenceFailure/batch-item` — Continue records boom+audit joined, Abort wraps both (`evidence.go:118-149`); `TestNoSilentEvidence` covers `batch.go` (`evidence_test.go:16-29`).
- Gaps: cancellation/timeout/revocation/retry-exhaustion batch evidence cannot exist until Rows 13/19/20 land (features absent); per-item failure evidence itself is proven.

## Row 24 — B/C: persistence/migration/adapters

- Status: **partial**
- Implementation evidence: migrations `000001`–`000006` (up+down) in `kernel/pgstore/migrations/`; CHECK states verified in SQL — audit non-empty (`000001:14-15`), idempotency not-both (`000001:31`), effects PENDING/ATTEMPTING/CONFIRMED/FAILED/UNKNOWN (`000002:14-16`), attempts (`000002:28-30`), cursors running/completed/aborted + offset>=0 (`000003:13-14`), generation>=1 (`000004:15`), cursor version>=0 (`000005:13`); tenant leads every PK; single canonical adapter (`pgstore.go`), no second store.
- Test evidence: `TestMigrateIdempotent` re-runnable migrate (`pgstore_test.go:101-106`); `TestMigrateConcurrentFirstBoot` 8-way parallel first-boot converges (`pgstore_test.go:157-193`); `TestDownThenMigrateConverges` full down-stack → 0 versions → re-migrate 6 versions + working claim (`migrate_down_test.go:18-66`); every `Check*` wired on the PG leg (`TestTick/Batch/DoEffect/TickRedrive/DoEffectFences/Cursor/BatchRedrive/EvidenceFailure/BatchKeyIsolation/AuthorizedLifecycle/AtomicRace/AtomicCrash/SuccessReadbacks*Postgres`, `pgstore_test.go:246-417`); PG16+PG18 harness (`Taskfile.kernel.yml:12-40`).
- Gaps: PG16/PG18 execution not re-run in this session (read-only scope; re-run `task kernel:db:up && task kernel:test:db` in WU-BC step 2); no raw-SQL test proving DB-level CHECK enforcement independent of Go validation (minor).

## Row 25 — B/C: admission/class behavior

- Status: **missing**
- Implementation evidence (fragments that exist): spec `executionClass` validated A|B|C|D (`spec/validate.go:315-319`, default A in `spec/types.go:347-348`); manifest workflow class validated A|B|C|D (`admit/admit.go:187-193`); runner tool registered `ClassA` (`runner/register.go:67`).
- Test evidence (fragments): bad-class spec rejection (`spec/axes_test.go:85`); `manifest/class` finding (`admit/admit_test.go:208`).
- Gaps: the required cross-check is absent — the Class A interpreter never consults class (`Execute` dispatches on step type only, `runner/interpreter.go:61-119`, zero class references; `Admit` checks spec-validity + tenant only, `runner/admission.go:27-43`), so non-A operation execution is not refused; no spec↔manifest↔Go-registration↔runtime consistency check exists; no generated Go runtime registration exists at all (`miniapps/mom_n_pop/` holds `plans/` only; no `TickPolicy`/`RunBatch` consumers outside `kernel/`).

## Row 26 — B/C: approval and review binding

- Status: **missing**
- Implementation evidence: none of the required binding — `permEntry` binds connection/paths/effect/risk/trust only (`approve/approve.go:84-91`), and `PermissionsOf` emits exactly those fields (`approve.go:97-118`); `RenderCard` prints capabilities/permissions/trust/status with no class or placement (`approve/review.go:27-53`).
- Test evidence: none for class/placement (closest: `PermissionsOf` order-invariance, `approve/approve_test.go:62`).
- Gaps: bind `ExecutionClass` + `Placement` per operation into `PermissionsOf`/approval digest (invalidating prior approvals on change) and surface them on the review card, with binding tests.

## Row 27 — B/C: generated-app demonstration

- Status: **not applicable**
- Rationale: excluded from the B/C runtime verdict by plan §10.5 (tracked under WU-MNP/M7). Confirmed: no generated Go Miniapp exists in the tree — `miniapps/mom_n_pop/` contains `plans/` only, and no `Tick`/`RunBatch`/`minirun` consumers exist under `apps/`, `miniapps/`, `generate/`, or `genbuild/`.
- Gaps: none (runtime verdict); demonstration remains a WU-MNP deliverable after WU-GEN + runtime units.

## Row 28 — Pure B/C operation: K5/K6/K8 use

- Status: **not applicable**
- Rationale: K5/K6/K8 are required only for external effects. Structurally confirmed: `kernel/minirun/tick.go` and `kernel/minirun/batch.go` contain zero journal/receipt references (grep-verified — pure handlers that never call `DoEffect` cannot journal); K6 use in tick/batch is dedup/fencing, not effect journaling; sealed `HandlerCtx` exposes only `DoEffect` + read accessors (`context.go:35-69`, reflect-pinned by `TestBundleSealedSurface`, `surface_test.go:41-116`).
- Gaps: none blocking (N/A row, excluded from verdict). Non-blocking recommendation: no regression test pins "pure tick/batch leaves the journal empty" — add one when touching these paths so a future journal write fails loudly.

## Summary

| Row | Requirement | Status |
|---|---|---|
| 1 | B claim/lease/fencing/single winner | complete |
| 2 | B bounded handler execution | missing |
| 3 | B duplicate invocation and replay | complete |
| 4 | B crash/restart and adoption | complete |
| 5 | B retryable/permanent failure, exhaustion | partial |
| 6 | B timeout/cancellation | missing |
| 7 | B K3 at tick entry | missing |
| 8 | B K3 before effect/revocation | partial |
| 9 | B rerun without duplicate business effect | partial |
| 10 | B tenant isolation | partial |
| 11 | B status/audit/evidence | partial |
| 12 | C batch and item identity | complete |
| 13 | C bounded count/bytes/time/concurrency | partial |
| 14 | C cursor integrity and resume | partial |
| 15 | C partial success/error policy | partial |
| 16 | C per-item idempotency | partial |
| 17 | C crash/restart/concurrency/fencing | partial |
| 18 | C effect/receipt/cursor ordering | partial |
| 19 | C cancellation | missing |
| 20 | C K3 at batch entry/item boundaries | missing |
| 21 | C duplicate batch submission | partial |
| 22 | C tenant isolation | partial |
| 23 | C status/report/audit | partial |
| 24 | B/C persistence/migration/adapters | partial |
| 25 | B/C admission/class behavior | missing |
| 26 | B/C approval and review binding | missing |
| 27 | Generated-app demonstration | N/A (WU-MNP) |
| 28 | Pure-op K5/K6/K8 use | N/A |

Counts: complete 4 · partial 15 · missing 7 · N/A 2.

## Verdict

**B/C RUNTIME COMPLETE is BLOCKED.** Non-complete applicable rows: partial — 5, 8, 9, 10, 11, 13, 14, 15, 16, 17, 18, 21, 22, 23, 24; missing — 2, 6, 7, 19, 20, 25, 26. All prior/YOLO-era "reported CheckX" claims used by these rows were independently confirmed by reading test bodies (Rows 1, 3, 4, 8, 9, 12, 14–17); nothing was taken on trust from names or prior reports. Before the M5 gate, WU-BC step 2 must also re-run the PG16/PG18 adapter suite (`task kernel:db:up && task kernel:test:db`) and add `-race` to the PG leg — neither was executable in this read-only session.

## Addendum — PG execution evidence (parent session, same target commit)

`task kernel:test:db` executed fresh against disposable containers
(`kernel-pg16`, `kernel-pg18`): `ok .../pgstore 5.400s` (PG16) and
`ok .../pgstore 5.230s` (PG18), zero failures. This closes the
"pending PG confirmation" caveat on the suite as a whole: every
currently-passing test cited above also passes on PG16+PG18 today.
Row statuses are unchanged — the partials' deltas are missing
scenarios/assertions, not unexecuted suites. Open item carried to
WU-BC step 2: PG leg still runs without `-race` (T2 command has no
`-race` flag); add it or record why not before the M5 gate.
