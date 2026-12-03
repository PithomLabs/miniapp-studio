# WU-BC STEP 1 — §10.5 matrix re-derived at worktree HEAD (no code)

- Worktree: `/home/chaschel/Documents/go/miniapp-studio/.muse/worktrees/subagent-v2-01a22fe5-a765-73c2-b392-638253d9e599-01a23b44-dbd6-7543-b84f-f8353aadbf93` (isolated; `git rev-parse --show-toplevel` confirms)
- Target: `0a2edcaaffec1127e1178e7ae5f311dba347175a` (main HEAD, clean worktree at STEP 1 start)
- Normative: `plans/prompt68.2_plan.md` §10.5 (rows), §10.2 (cancel), §2 (frozen), §15 (tiers)
- Method: (1) `git diff b06bf98..HEAD -- kernel/ spec/ admit/ approve/ runner/ Taskfile.kernel.yml`
  returns EMPTY (zero lines) — every source/test line cited in `plans/evidence/wu-bc-verify/rows.md`
  (target b06bf98) is byte-identical at HEAD; (2) re-read every cited source file AND test body
  at HEAD (file:line ranges below are HEAD line numbers, opened in this session); (3) re-ran
  T1 (Memory, with and without `-race`), T2 (PG16 + PG18), and root-module affected suites fresh.
- Rubric (per §10.5): complete = source + specific regression tests prove the invariant;
  partial = implementation exists but the exact required scenario or a required layer lacks proof;
  missing = capability absent; N/A = does not apply, with rationale.

## Fresh run transcripts (all at HEAD, this session)

| Command | Exit | Result |
|---|---|---|
| `go test ./... -count=1` (kernel/) | 0 | kerneltest ok 3.1s; dryrun ok; pgstore ok (DSN-unset skips) |
| `go test ./... -race -count=1` (kernel/) | 0 | kerneltest ok 4.2s; all green |
| `go test ./kerneltest/ -v` | 0 | 32 PASS / 0 FAIL / 0 SKIP (top-level) |
| `KERNEL_TEST_DATABASE_URL=...5546... go test ./pgstore/ -v` (PG16) | 0 | 25 PASS / 0 FAIL / 0 SKIP |
| `KERNEL_TEST_DATABASE_URL=...5547... go test ./pgstore/ -v` (PG16->PG18) | 0 | 25 PASS / 0 FAIL / 0 SKIP |
| `go test ./spec/ ./approve/ ./runner/ -v` | 0 | 112 PASS / 3 SKIP (all `TestRunner*`: live Neon proof pending, NEON_PROJECT_ID unset — honest env skips, unrelated to B/C rows) |
| `go test ./admit/ -v` | 1 | 57 PASS / 1 FAIL: `TestM13Completeness` — PRE-EXISTING at HEAD: `mcp/` added by HEAD commit 0a2edca ("prompt73", parallel MCP work) without admit area classification; fails closed as designed. In WU-BC's exclusive file (`admit/`); fix = fail-closed classification (deny), recorded as STEP 2 hygiene. |

## Row 1 — B: claim, lease, fencing, single winner — COMPLETE

- Source read: `kernel/minirun/tick.go:49-71` (Claim + positive-lease gate :57-59),
  `tick.go:76-123` (runWinner: renewal :83, stand-down :87-94, final Renew :98-104),
  `tick.go:129-188` (awaitOrAdopt), `kernel/minirun/lease.go:17-69` (fail-closed renewer).
- Test bodies read: `kernel/kerneltest/fences.go:46-179` (CheckFencedLeases: live refusal :77,
  16-way single winner :144-178), `runners.go:45-70` (CheckTick 16-way race),
  `fences.go:320-361` (renewal-stand-down zero-write + single-call recovery),
  `pgstore_test.go:124-152` (TestAdoptSQLUsesDBTime), `pgstore_test.go:332-346` (TestTickClosedPool).
- Run: green on Memory (incl -race), PG16, PG18 (counts above).
- Gaps: none.

## Row 2 — B: bounded handler execution — MISSING

- Source read: `TickPolicy{Await,Lease}` only (`tick.go:13-26`); no MaxDuration anywhere in
  `kernel/minirun` (grep-verified); handler on cancel-only lease ctx (`tick.go:81`), no deadline.
- Test bodies read: `fences.go:293-314` (renewal-keeps-alive proves a slow handler CAN finish —
  anti-evidence for a deadline); nothing bounds handler runtime.
- Gaps (STEP 2c): positive `MaxDuration`, deadline ctx (earlier of caller/policy), timeout test,
  no completion/effect after deadline or fence loss.

## Row 3 — B: duplicate invocation and replay — COMPLETE

- Source read: `tick.go:132-138` (decided replay), `tick.go:152-157` (ErrAlreadyDecided→Lookup loop).
- Test bodies read: `runners.go:22-86` (CheckTick: sequential replay dup/runs==1 :37-44, 16-way
  redelivery :45-70, terminal-failure replay :71-85), `fences.go:270-291` (decided-replay),
  `fences.go:404-457` (pause-before-check, 0 dup runs).
- Run: green Memory/-race/PG16/PG18. Gaps: none.

## Row 4 — B: crash/restart and adoption — COMPLETE

- Source read: `tick.go:139-151` (expiry-gated Adopt + audited adoption), `tick.go:87-94` +
  `lease.go:17-29` (stand-down without recording).
- Test bodies read: `fences.go:226-458` (CheckTickRedrive: crash-adopt gen-2 + audited :233-266,
  renewal-stand-down 0 calls :320-361, audit-failure :365-386, pause-before-check :404-457).
- Run: green all legs. Gaps: none.

## Row 5 — B: retryable/permanent failure, exhaustion — PARTIAL

- Source read: `kernel/retry/retry.go:200-208` (OutcomeForClass), `tick.go:105-114` (fn-error→Fail),
  `minirun/lifecycle.go:55-74` (DoRetry fresh K3).
- Test bodies read: `kerneltest/effects.go:240-435` (CheckRetry: delays, exhaustion, cap refusal,
  Retry-After, Ambiguous single-execution, OutcomeForClass mapping :354-366, deadline, cancel),
  `lifecycle.go:154-189` (retry-success/retry-revoked), `runners.go:71-85` (failure replay).
- Gaps: (a) no-hidden-tick-retry-loop true by inspection (`tick.go` has no loop) but pinned nowhere;
  (b) `OutcomeForClass` consumed only by its own test (grep: `retry.go:200` def + `effects.go:362`
  use — no minirun consumer); (c) timeout/permanent-failure tick evidence needs Row 2 first.

## Row 6 — B: timeout/cancellation — MISSING

- Source read: no `RequestTickCancel`, no tick-control record/table, no cancel_requested/canceled
  states, no `tick.cancel` K3 action (grep over `kernel/minirun`: only `context.WithCancel` lease
  plumbing); caller ctx cancel aborts only the duplicate await loop (`tick.go:178-181`).
- Tests: none. Gaps: entire §10.2 tick design. STEP 2b verdict: STOP — K3 cannot share the
  cancel transaction (see `k3-tx-gap.md`); row stays missing, BLOCKS M5.

## Row 7 — B: K3 at tick entry — MISSING

- Source read: zero `authz` references in `tick.go` (authz.Check only in `effect.go`/`lifecycle.go`);
  `Tick` takes bare `actor` string (`tick.go:54-56`), no policy, no grant check before claim/work.
- Test bodies read: `fences.go:389-400` (empty-actor pre-claim validation — attribution, not authz).
- Gaps (STEP 2a): entry gate — revoked/unauthorized tick refused before K6 claim/work/allocation,
  denial audit + adversarial tests. Implementable check-then-act (DoEffect precedent); the §10.2
  in-tx demand applies to cancel only.

## Row 8 — B: K3 before effect/revocation — PARTIAL

- Source read: `effect.go:99-101` (DoEffect pre-claim K3, denyEffect journals nothing),
  `lifecycle.go:60,83,106,133,193` (entry rechecks), `atomic.go:15-27,58-79` (AtomicDecision has
  NO policy/perm; DecideAtomic re-verifies fence only), `effect.go:79-82` doc (revocation
  re-verification claim), `effect.go:381-400` (recordDecision → DecideAtomic, no recheck).
- Test bodies read: `runners.go:243-255` (denied-permission journals nothing),
  `lifecycle.go:174-189,208-220,516-538` (retry/resolve/reconcile-revoked: op unmoved, fence
  unchurned, effect.denied audited).
- Gaps: no K3 recheck between winner-start and decide; missing explicit revocation-before-effect
  test on the DoEffect path + proof no new effect begins after mid-execution revocation observed
  (STEP 2a: thread entry policy to recordDecision; counting-policy tests).

## Row 9 — B: rerun without duplicate business effect — PARTIAL

- Source read: `tick.go:132-138` (tick replay never re-executes), `effect.go:114-120,190-195`
  (terminal replay), `batch.go:112-118` layering doc.
- Test bodies read: `runners.go:37-44,71-85` (tick replay/failure-replay),
  `runners.go:211-242` (DoEffect confirm/fail/unknown replay called==false),
  `fences.go:555-620` (key-honoring single charge), `fences.go:625-676` (keyless zero-refire),
  `lifecycle.go:405-468` (reconcile-finality/duplicate-risk).
- Gaps: no tick↔effect COMPOSITION test — DoEffect inside a Tick handler + tick redrive proving
  no business-effect duplication (batch analogue exists: `redrive.go:208-257`).

## Row 10 — B: tenant isolation — PARTIAL

- Source read: K6 composite keys (tick claims keyed by tenant, `tick.go:50`); joined provider keys.
- Test bodies read: `conformance.go:269-278` (K6 isolation subtest),
  `fences.go:527-550` (joined-keys cross-tenant).
- Gaps: no tick-level cross-tenant tests — same tickID under different tenants running
  independently; cross-tenant Tick/TickResult/claim/read probes untested. (Cancel probes N/A.)

## Row 11 — B: status/audit/evidence — PARTIAL

- Source read: `tick.go:77-80,89-91,99-103,107-108,118-121,145-149` (tick.* emits),
  `minirun.go:268-294` (mandatory-evidence emit fails op).
- Test bodies read: `lifecycle.go:856-873` (CheckSuccessReadbacks/tick),
  `evidence.go:51-96,222-240` (CheckEvidenceFailure tick cases), `fences.go:253-265` (tick.adopted),
  `evidence_test.go:16-29` (TestNoSilentEvidence sweep incl tick.go).
- Gaps: timeout/revocation tick events (need Rows 2/7); cancel events BLOCKED (Row 6 STOP).

## Row 12 — C: batch and item identity — COMPLETE

- Source read: `minirun.go:247-257` (itemsDigest length-prefixed sha256), `batch.go:227-229`
  (escaped Join item claims), `batch.go:164-176` (resume-identity-before-fast-path).
- Test bodies read: `redrive.go:403-459` (CheckBatchKeyIsolation: 4 alias groups + hostile shapes),
  `redrive.go:262-282` (shape-refusals), `redrive.go:288-314` (digest-tamper),
  `runners.go:182-185` (shape-changed resume refused), `fences_test.go:16-95` (Join composition).
- Run: green all legs. Gaps: none.

## Row 13 — C: bounded count/bytes/time/concurrency — PARTIAL

- Source read: `batch.go:24-36` (BatchPolicy{MaxItems,OnError,Lease}), `batch.go:148-150` (oversize
  refused pre-run), `batch.go:127-129` (positive-lease gate), `batch.go:224-285` (structural
  sequential loop), `batch.go:40-43` (Item.Payload unbounded).
- Test bodies read: `runners.go:107-110` (oversized-batch refusal).
- Gaps (STEP 2c): aggregate payload limit, positive overall + per-item deadlines, explicit
  MaxConcurrency=1 policy field with refusal test; oversize-bytes + timeout refusal tests.

## Row 14 — C: cursor integrity and resume — PARTIAL

- Source read: `minirun.go:184-214` (versioned conditional Save), `minirun.go:86-90,120-133`
  (statuses + validation), `batch.go:164-195` (resume identity), `batch.go:286-293` (coherence).
- Test bodies read: `redrive.go:23-111` (CheckCursor), `redrive.go:357-396` (interleaved),
  `redrive.go:319-352` (coherence), `redrive.go:288-314` (digest-tamper),
  `runners.go:135-165` (abort→resume 1/2/1).
- Gaps: crash-mid-chunk untested — no crash between item K6 Complete and cursor save, so the
  decided-item skip path (`errItemDecided`, `batch.go:236-247,318-320`) has no direct proof.

## Row 15 — C: partial success/error policy — PARTIAL

- Source read: `batch.go:13-22` (OnError), `batch.go:259-278` (abort/continue),
  `batch.go:57-61` (recount).
- Test bodies read: `runners.go:135-165` (abort→redrive), `runners.go:166-180` (continue-partial),
  `redrive.go:319-352` (coherence).
- Gaps: no selective-retry test (resume a Continue batch; only eligible items run); no
  failure-report persistence test (partial/aborted report via BatchReport — SuccessReadbacks/batch
  covers success only, `lifecycle.go:875-895`).

## Row 16 — C: per-item idempotency — PARTIAL

- Source read: `batch.go:309-336` (acquireItem), `batch.go:346-368` (runItem renewal + final Renew).
- Test bodies read: `redrive.go:135-178` (concurrent-drivers exactly-once),
  `redrive.go:182-203` (crash-adopt), `redrive.go:208-257` (keyless-redrive 0 re-calls),
  `runners.go:122-134` (replay runs==1).
- Gaps: no item-level key-honoring provider proof through a batch redrive (only raw-DoEffect
  level, `fences.go:555-620`); no dedicated duplicate-delivery test at item granularity.

## Row 17 — C: crash/restart/concurrency/fencing — PARTIAL

- Source read: `batch.go:73-88,231-235,251-254` (DriverConflictError fail-fast),
  `batch.go:353-360` (fence-loss → conflict, records nothing).
- Test bodies read: `redrive.go:135-178,182-203,357-396` (drivers/crash-adopt/interleaved),
  `redrive.go:64-74` (stale-save loss). Memory -race green here.
- Gaps: no renewal-failure-during-runItem test (tick analogue exists; no batch zero-write proof);
  no loser-conflict→redrive→converge loop test; PG-leg -race is a HARNESS gap (Taskfile
  test:db has no -race) — STEP 2 closes or justifies (race leg is owned).

## Row 18 — C: effect/receipt/cursor ordering — PARTIAL

- Source read: `batch.go:280-284` (cursor advances after runItem nil), `batch.go:112-118`
  (layering doc: re-fire governance lives in handler DoEffect).
- Test bodies read: `redrive.go:208-257` (keyless-redrive: UNKNOWN item error, 0 re-calls,
  effect row stays UNKNOWN).
- Gaps: no explicit assertion cursor cannot advance past unconfirmed effect/receipt — advance keys
  off handler-nil, not effect/receipt state. Runner-side enforcement would need a handler-declared
  effect contract (public Kernel change — NOT taken); STEP 2e test-pins the convention (nil return
  advances; DoEffect error does not) + documents the handler contract.

## Row 19 — C: cancellation — MISSING

- Source read: no CancelBatch; cursor states only running/completed/aborted (`minirun.go:86-90`,
  PG CHECK `000003_cursors.up.sql:13`); ctx cancel stops invocation only.
- Tests: none. Gaps: entire §10.2 batch design. STEP 2b verdict: STOP — same K3-tx gap as Row 6
  (see `k3-tx-gap.md`); row stays missing, BLOCKS M5.

## Row 20 — C: K3 at batch entry/item boundaries — MISSING

- Source read: zero `authz` references in `batch.go`; RunBatch takes bare actor (`batch.go:130-132`),
  no policy, no entry check, no per-item/effect recheck.
- Tests: none. Gaps (STEP 2a): batch-entry gate (no claim/start if unauthorized) + revoke-between-
  items enforcement, adversarial tests. Check-then-act per DoEffect precedent (in-tx demand is
  cancel-only).

## Row 21 — C: duplicate batch submission — PARTIAL

- Source read: `batch.go:185-195` (completed replay), `batch.go:171-176` (digest check),
  `batch.go:224-285` (claims + versioned saves serialize drivers).
- Test bodies read: `runners.go:122-134` (replay runs==1), `redrive.go:391-395` (terminal
  stability), `redrive.go:262-282` + `runners.go:182-185` (changed-input refuses),
  `redrive.go:135-178` (same-input concurrent converges).
- Gaps (narrow): conflicting concurrent submit with DIFFERENT item lists on one key untested
  (single-winner vs digest-refusal outcome unpinned).

## Row 22 — C: tenant isolation — PARTIAL

- Source read: tenant-scoped cursor keys (`minirun.go:92-97`, PG PK `000003:12`), tenant-scoped
  item K6 keys (`batch.go:229`), `bundle.go:125-139` (batchReport read path).
- Test bodies read: key-composition isolation only (Row 12 + `conformance.go:269-278`); NO
  cursor/batch-level tenant test exists.
- Gaps: cross-tenant cursor/report probes — B loading/resuming A's cursor, reading its report via
  BatchReport, never attempted-and-refused. (Cancel probes N/A.)

## Row 23 — C: status/report/audit — PARTIAL

- Source read: `batch.go:198-201,255-258,294-299` (batch.* emits + BatchReport),
  `minirun.go:77-83` (durable cursor report JSON).
- Test bodies read: `runners.go:166-180` (partial report), `lifecycle.go:875-895`
  (SuccessReadbacks/batch), `evidence.go:118-149` (batch-item evidence failure),
  `evidence_test.go:16-29` (batch.go in no-silent sweep).
- Gaps: timeout/revocation/retry-exhaustion batch evidence (need Rows 13/20); cancel evidence
  BLOCKED (Row 19 STOP); per-item failure evidence itself proven.

## Row 24 — B/C: persistence/migration/adapters — PARTIAL

- Source read: migrations 000001–000006 up+down read in full; CHECK states verified in SQL —
  audit non-empty (`000001:14-15`), idempotency not-both (`000001:31`), effects states
  (`000002:14-16`), attempts (`000002:28-30`), cursors statuses + offset>=0 (`000003:13-14`),
  generation>=1 (`000004:15`), cursor version>=0 (`000005:13`); tenant leads every PK; single
  canonical adapter (`pgstore.go`), no second store.
- Test bodies read: `pgstore_test.go:101-106` (idempotent migrate), `:157-193` (8-way concurrent
  first-boot), `migrate_down_test.go:18-66` (down-stack → 0 versions → re-migrate 6 + claim),
  every Check* wired on PG leg (`pgstore_test.go:246-417`), PG16+PG18 harness
  (`Taskfile.kernel.yml:12-40`, test:db has NO -race — harness gap).
- Run: PG16 + PG18 re-ran green HERE (25/25 each). Gaps: PG-leg -race (STEP 2 closes); no raw-SQL
  test proving DB-level CHECK enforcement independent of Go validation (minor — STEP 2e adds).

## Row 25 — B/C: admission/class behavior — MISSING

- Source read: spec executionClass validated A|B|C|D (`spec/validate.go:315-319`, default A
  `spec/types.go:347-348`); manifest workflow class validated (`admit/admit.go:187-193`);
  runner tool registered ClassA (`runner/register.go:67`); ZERO ExecutionClass references in
  admit/runner/approve non-test code (grep-verified); `Execute` dispatches on step type only
  (`runner/interpreter.go:61-119`); `Admit` checks spec-validity + tenant only
  (`runner/admission.go:27-43`); registry Implementation has ONLY ClassATools (miniapp module).
- Test bodies read: bad-class spec rejection (`spec/axes_test.go:85`), manifest/class finding
  (`admit/admit_test.go:208`), no generated Go runtime registration exists (mom_n_pop = plans only).
- Gaps (STEP 2d): cross-check spec↔manifest↔Go-source↔runtime; refuse non-A interpreter execution.

## Row 26 — B/C: approval and review binding — MISSING

- Source read: `permEntry` binds connection/paths/effect/risk/trust only (`approve/approve.go:84-91`),
  `PermissionsOf` emits exactly those (`approve.go:97-118`); `RenderCard` prints capabilities/
  permissions/trust/status with no class or placement (`approve/review.go:27-53`).
- Test bodies read: order-invariance (`approve/approve_test.go:62`), card content
  (`review_test.go:9-30`), leak-free token list (`review_test.go:38-55` — camelCase field names
  banned; human "Execution class"/"Placement" labels do not collide).
- Gaps (STEP 2d): bind ExecutionClass + Placement per op into PermissionsOf/approval digest
  (invalidates prior approvals on change) + review-card display, with binding tests.

## Row 27 — generated-app demonstration — N/A (WU-MNP)

- Rationale: excluded from B/C runtime verdict by §10.5; no generated Go Miniapp in tree
  (mom_n_pop = plans only; no Tick/RunBatch/minirun consumers outside kernel/). Implementation
  forbidden to WU-BC (would block nothing, belongs to WU-MNP/M7). Gaps: none (runtime verdict).

## Row 28 — pure-op K5/K6/K8 use — N/A

- Rationale: effects required only for external effects. Confirmed: zero journal/receipt refs in
  `tick.go`/`batch.go` (grep-verified); K6 use is dedup/fencing; sealed HandlerCtx exposes only
  DoEffect + read accessors (`context.go:35-69`, reflect-pinned `surface_test.go:41-116`).
- Gaps: none blocking. Non-blocking: add pure tick/batch leaves-journal-empty regression test
  when touching these paths (STEP 2e).

## Summary counts

complete 4 (1,3,4,12) · partial 15 (5,8,9,10,11,13,14,15,16,17,18,21,22,23,24) ·
missing 7 (2,6,7,19,20,25,26) · N/A 2 (27,28).

## Verdict at STEP 1 close

**B/C NEED REMEDIATION** (unchanged). Non-complete applicable rows: partial — 5,8,9,10,11,13,14,
15,16,17,18,21,22,23,24; missing — 2,6,7,19,20,25,26. Nothing taken on trust: every cited
source line and test body above was opened at HEAD in this session, and every suite re-ran
green (except pre-existing TestM13Completeness, unrelated to §10.5 — STEP 2 hygiene).
