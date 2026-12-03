# WU-BC STEP 2 — Implementation record (Outcome B, gate M5)

- Worktree (isolated): `/home/chaschel/Documents/go/miniapp-studio/.muse/worktrees/subagent-v2-01a22fe5-a765-73c2-b392-638253d9e599-01a23b44-dbd6-7543-b84f-f8353aadbf93`
- Target: `0a2edcaaffec1127e1178e7ae5f311dba347175a` (main HEAD; worktree clean at start)
- Normative: `plans/prompt68.2_plan.md` §§2,8,10 (esp. 10.2 + 10.5 matrix), 13, 15;
  `plans/prompt68.2_exec_plan2.md` §§4–5 (rules 7–8). STEP 1 record: `rows-rereeived.md`.
- Gate vocabulary: verdicts below say `B/C RUNTIME COMPLETE` only; never unqualified "B/C complete".

## 1. Files changed (every file)

Production code (kernel):
- `kernel/minirun/authzops.go` (NEW): `tick.execute`/`batch.execute` operations, escaped
  `TickObject`/`BatchObject` constructors, `TickPermission`/`BatchPermission`, audited
  `denyTick`/`denyBatch` (M4 Join). Check-then-act scope + cancel-STOP pointer documented.
- `kernel/minirun/tick.go`: K3 entry gate (before claim) + adoption/re-claim rechecks
  (`tick.denied` audits); required positive `MaxDuration`, earlier-wins handler deadline,
  `TickTimeoutError` terminal Fail + `tick.timeout` audit (non-cooperative handlers cannot
  complete late); detached bounded recordCtx (caller deadline can't wedge recording);
  Row 18 unconfirmed-effect enforcement; `runWinner` takes `TickPolicy`.
- `kernel/minirun/batch.go`: K3 entry gate (before cursor read) + per-item rechecks
  (`batch.denied`); required positive `MaxDuration`/`ItemTimeout`/`MaxPayloadBytes` +
  `MaxConcurrency==1` (refusals pre-run); overall deadline parks cursor aborted (resumable)
  with `BatchTimeoutError` + `batch.timeout` audit; `runItem` item clock with
  `ItemTimeoutError` through OnError; Row 18 enforcement; `runItem` takes policy+both IDs.
- `kernel/minirun/effect.go`: entry policy threaded through `AdoptAndDecide`/
  `AdoptAndDecideOwned`/`doEffectUnheld`/`recordDecision`/`quarantineAbandoned`;
  `recordDecision` re-verifies K3 before the atomic bundle (Row 8); stale no-recheck doc fixed.
- `kernel/minirun/lifecycle.go`: pass caller fresh policy at 3 `AdoptAndDecide` sites.
- `kernel/minirun/context.go`: `effectTracker` (mutex, value-shared) + `HandlerCtx.effects`
  wiring + `UnconfirmedEffectError` (sealed surface unchanged — methods identical).

Production code (Studio side):
- `approve/approve.go`: `permEntry` + `PermissionsOf` bind effective class+placement per op.
- `approve/review.go`: `Execution:` card section (`executionLines` per business capability,
  `classPhrase`; capability language, leak-token free).
- `runner/interpreter.go`: `requireClassA` gate in `readOp` + `execReadDry` + `entity()`
  (live + dry-run, step + lazy entity/query paths refuse non-A).
- `admit/admit.go`: `CheckOptions.SpecRaw` + `checkClassBinding` wiring (runs only when set).
- `admit/classbind.go` (NEW): spec↔manifest (missing registration + class agreement) and
  manifest↔source↔runtime (B→Tick use, C→RunBatch use, A→neither; D skipped to D gates).
- `Taskfile.kernel.yml`: `-race` added to both `test:db` legs (race leg only; closes the
  known PG-race harness gap — no alternative needed).

Tests + fixtures:
- `kernel/kerneltest/authz.go` (NEW): `AllowRunnerAuthz`, `countPolicy`, `CheckTickAuthz`,
  `CheckBatchAuthz`, `CheckDecideRecheck`.
- `kernel/kerneltest/bounds.go` (NEW): `CheckTickTimeout`, `CheckBatchBounds`.
- `kernel/kerneltest/compose.go` (NEW): 12 adversarial Checks (rows 9,10,14–18,21–23) +
  `failOnceCursorStore`, `fireDirect`, `baseTickPol`/`baseBatchPol`.
- `kernel/kerneltest/memory_test.go`: runner-allowing factories + 17 new suite wrappers.
- `kernel/kerneltest/{runners,redrive,fences,lifecycle,evidence}.go`: required-bound policy
  literals; `CheckTick` no-hidden-retry race; `concurrent-drivers` wins≤1 + converge tail.
- `kernel/kerneltest/{surface_test,evidence_test}.go`: bundle policy wiring;
  `TestPurePathsJournalFree`; `authzops.go` joined to the no-silent sweep.
- `kernel/pgstore/pgstore_test.go`: runner-allowing factories + 17 PG wrappers +
  `TestCheckConstraintsEnforced` (raw-SQL CHECK + tenant-led PKs) +
  `TestPurePathsLeaveNoRows`.
- `kernel/pgstore/atomic_test.go`: policy+Perm threading at the `AdoptAndDecide` call.
- `kernel/dryrun/dryrun_test.go`: precise tick/batch grants added to the scenario policy.
  CROSS-BOUNDARY TEST CHURN (dryrun/ is outside the exclusive list, in no active unit):
  forced by the D1 mandate (entry checks deny the previously-grantless scenario); lines
  42–49 only, no `dryrun.go` change. Flagged for Owner review.
- `admit/admit_test.go`: `mcp/` fail-closed classification (fixes pre-existing HEAD failure
  `TestM13Completeness`) + 7 classbind tests + helpers.
- `admit/testdata/{pass-classbind-b,fail-classbind-b-no-runner,fail-classbind-a-with-runner}/`
  (NEW): miniapp.json + go.mod (kernel replace) + main.go fixtures.
- `approve/{approve_test,review_test}.go`: binding/invalidation/card-display tests.
- `runner/{interpreter_test,dryrun_test}.go`: non-A refusal tests (live+dry, step+entity).

Evidence (this unit): `plans/evidence/wu-bc/{rows-rereeived.md,k3-tx-gap.md,implementation.md}`.

Untouched as required: `kernel/pgstore/migrations/*` (shipped files, zero diff), `go.mod/go.sum`
(no new dependencies), `mcp/`, `server/`, `store/`, `miniapps/`, `skills/`, `Taskfile.yml`,
`cmd/studio/`. K5/K6 outcome vocabularies unchanged (grep-verified: no CANCELED-family
identifier in kernel Go code); no ninth primitive, no second adapter, no public Kernel change.

## 2. Test evidence (all at HEAD, this worktree)

T1 — Memory + unit, `-race` (Taskfile-first: `task kernel:test`, exit 0):
- `go test ./... -race -count=1` (kernel/): kerneltest 50 top-level PASS / 0 fail / 0 skip;
  dryrun 9 PASS; pgstore in DSN-unset T1 mode: 43 SKIP (all DB-backed, `testDSN` honest skip)
  + 1 PASS (`TestAdoptSQLUsesDBTime` source pin, needs no DB). T2 runs below set the DSN and
  have 0 skips.
- kerneltest `-race -count=5` full: 250/250 PASS (post-flake-fix confidence run).
- Timing-sensitive new suites `-race -count=10`: green (TestTickTimeout+TestBatchBounds).
- `task kernel:check` (gofmt + vet + module boundary): exit 0, MODULE-BOUNDARY-OK.
- Root affected suites: spec/admit/approve/runner 183 PASS / 3 SKIP / 0 FAIL. The 3 skips are
  pre-existing `TestRunner*` live-Neon skips (NEON_PROJECT_ID unset — honest, unrelated).
  Pre-existing HEAD failure `TestM13Completeness` (mcp/ unclassified) FIXED by fail-closed
  classification; admit fully green.

T2 — PG16 + PG18, `-race` (Taskfile-first: `task kernel:test:db`, exit 0):
- PG16 (`:5546`): 44 top-level PASS / 0 fail / 0 skip, `-race`, incl. all 17 new PG suites,
  `TestCheckConstraintsEnforced`, `TestPurePathsLeaveNoRows`, `TestDownThenMigrateConverges`,
  `TestMigrateConcurrentFirstBoot`, both `beforeDecide` seam tests.
- PG18 (`:5547`): 44 top-level PASS / 0 fail / 0 skip, `-race`, same coverage.
- Race-sensitive PG suites (`BatchRedrive`, `ConflictRedriveConverge`, `ConflictingLists`)
  `-race -count=10`: green.

T3 — N/A with reason: WU-BC's acceptance boundary is the Miniapp runtime/kernel plus
disposable databases; the real generated-app integration boundary is tested separately by
WU-MNP/M7 (row 27 stays there — not implemented here, does not block M5).

## 3. Adversarial tests + invariants (new, each green on Memory/PG16/PG18/`-race`)

K3/authorization: entry denied before claim/work/allocation with zero state + denial audit
(tick + batch); grant binds subject+object+operation (cross-tick/batch/actor denied);
adopt recheck denied leaves fence unchurned + authorized recovery; revoke-between-items
stops next item, committed persist, resumable 1/1/1; decide recheck denies mid-flight
revocation on winner/adopt/quarantine paths (op unmoved, zero receipts, denial audit).
Timeouts/bounds: cooperative + NON-cooperative tick timeout (late bytes never record,
K6 Failed, replay replays failure); effects keep CONFIRMED/UNKNOWN across tick timeout;
caller-deadline-wins; bound refusals (MaxDuration/ItemTimeout/MaxPayloadBytes/MaxConcurrency)
pre-run with zero state; payload at-limit fits; sequential order pinned; overall timeout
parks aborted + resumes to 3/3 with 1/1/1 runs; item timeouts through Abort (undecided,
redrivable) and Continue (recorded cause + audit).
Composition/isolation/ordering: tick↔DoEffect replay-no-refire + crash-adopt single charge
(charges==1, calls==2); tick/batch tenant independence + cross-tenant read refusal +
K3 tenant binding; crash-mid-chunk decided-skip (1/1, no dup/skip); selective retry
(failed-recorded never retried) + aborted/partial report persistence via accessor;
item-level single charge through batch redrive; staggered duplicate-item conflict→replay;
item renewal stand-down (0 calls, no cursor, 1 total after resume); conflict→redrive
convergence (completions precede replays, terminal stability, exactly-once total);
conflicting different-list single-winner-or-refusal (no fork, winner replays, loser refused);
ordering enforcement (swallowed FAILED/UNKNOWN → tick fail / abort / recorded failure;
UNKNOWN preserved; honest CONFIRMED advances); K7 exhaustion recorded in report.
Schema: raw-SQL CHECK violations for all 11 CHECKs + tenant-led PKs + audit tenant index;
pure tick+batch leave zero journal/attempt/receipt rows (PG) + journal-free source pin.
Invariants fixed, not just tested: single-wave 0-winner races now converge by test (see §5).

## 4. Migration decision (f)

NO new migration. Every STEP 2 change is policy/API/test-level (K3 objects, deadlines,
bounds, class binding, ordering, audits). The only schema-demanding slice (tick-control
record, cursor cancel states) is STOPPED with the cancel slice (§5, `k3-tx-gap.md`) —
writing its migration without the entrypoint would be dead schema. Shipped migrations
000001–000006 byte-identical (git diff empty). Down-stack convergence re-verified on
BOTH legs: `TestDownThenMigrateConverges` green on PG16 + PG18 with `-race`
(full down-stack → 0 versions → re-migrate 6 versions + working claim).

## 5. Flake investigation (concurrent-drivers 0-winner) — root-caused and fixed

Symptom: one `TestBatchRedrivePostgres/concurrent-drivers` FAIL under the newly-required
PG `-race` leg ("0 full winners, want 1"; all 8 DriverConflict). Reproduced (isolated
-count=20 + full suite), then root-caused: the TEST over-asserted. A single wave can
legitimately elect zero full winners — leaders mutually conflict (A completes an item
and saves while X skips the decided item, steals the next claim, then loses the version
race; A loses the claim race) with every other driver already out. Progress (decided
items + advanced cursor), not single-wave victory, is the protocol guarantee; single
wave ≥2 winners remains structurally impossible (conditional saves). Fix (test-only,
no protocol change — fail-fast DriverConflict semantics preserved): `wins != 1` →
`wins > 1` (no-fork invariant) + deterministic converge tail (redrive to completed
replay; holders-decide proof) + exactly-once-across-waves pins, in
`CheckBatchRedrive/concurrent-drivers` and the new `CheckConflictRedriveConverge`.
Post-fix: 10× race-sensitive stress + 5× full `-race` (250/250) + all PG legs green.
One earlier kerneltest `-race` transient (1 FAIL/49 PASS, subtest detail lost to a
counts-only grep) never reproduced across 9 subsequent full runs; all concurrent code
audited (mutex/atomic/stateless/immutable); timing margins verified (sleeps are lower
bounds on the fire side; first-check margins ≥150ms). Recorded, not hidden.

## 6. Final §10.5 row verdicts (every row independently source-verified + green)

complete (22): 1, 2, 3, 4, 5, 7, 8, 9, 10, 12, 13, 14, 15, 16, 17, 18, 20, 21, 22, 24, 25, 26.
- Row 5 rationale: §10.5's required proof holds (CheckRetry retry/backoff/deadline/
  Retry-After/exhaustion/Ambiguous-single-execution; failure replay; new no-hidden-retry
  race pin runs==1; timeout evidence). `OutcomeForClass` stays userland-composed with
  zero minirun consumers BY FROZEN DESIGN (K7 pure/stateless per roadmap §2.3; no Miniapps
  exist in-tree to compose it); mapping pinned by CheckRetry. No invented classification.
- Row 18 rationale: runner-ENFORCED (effectTracker + UnconfirmedEffectError in runItem AND
  runWinner — the tick case is the same defect class, implied-case fix), not merely pinned.
missing (2): 6, 19 — durable tick/batch cancellation STOPPED (K3 cannot share the cancel
transaction; `k3-tx-gap.md`). No cancel code written (writing it without in-tx authz would
BE the forbidden TOCTOU race).
partial (2): 11, 23 — every non-cancel sub-part complete and proven (tick.denied/
batch.denied/batch.timeout/batch.item.failed-timeout/exhaustion audits + M4 sweep incl.
new files); cancel-evidence sub-parts blocked by the same STOP.
N/A (2): 27 (WU-MNP — untouched as mandated), 28 (pure-op rule; recommended regression
added: PG zero-row proof + journal-free source pin).

## 7. Verdict

**B/C RUNTIME COMPLETE is BLOCKED** on rows 6 + 19 (missing) and the cancel-evidence
sub-parts of rows 11 + 23 (partial) — all four blocked by the single K3-transaction
atomicity gap documented in `k3-tx-gap.md`, which names the smallest Owner decision
(§3.7.6 ADR: kernel-owned minirun grant table OR tx-capable K3 extension). All other
applicable rows (22/26) are complete with Memory/PG16/PG18/`-race` evidence. No B/C gap
moves to WU-RTD. Miniapp-local cancel vocabulary kept disjoint from Studio build.cancel
throughout (the STOP record states the separate principals/stores/APIs/audits).
