# G-01 evidence matrix (v0.2.12)

**Target:** Miniapp Studio v0.2.12  
**Branch:** `feat/v0.2.12-g01-pending-ownership`  
**Authority:** `adv_review3.md`, `writeup.md`, `extension.md`, and `prompt9.md`  
**Status:** implementation evidence; final R/T identities and clean-gate results are recorded in the v0.2.12 release report.

## 1. Ownership invariants

| Invariant | Implementation location | Test(s) | Result / evidence | Conclusion |
|---|---|---|---|---|
| Active operation has one authoritative owner; K6 generation is that owner | `kernel/idempotency/idempotency.go` (`Memory.WithGeneration`, `WithSendPermit`), `kernel/minirun/atomic.go` (`AtomicEffectBinder`, `AtomicEffectSender`), `kernel/pgstore/atomic.go` (`BeginAttemptAtomic`, `WithSendPermit`) | `TestStaleOwnerCannotBeginPending`, `TestStalePendingOwnerCannotBeginPostgres`, `TestStaleOwnerCannotAcquireSendPermitAfterTakeoverPostgres` | `task kernel:test`; `task kernel:test:db` on PG18 | PASS (final clean run recorded below) |
| Ownership acquisition/transfer is atomic | `kernel/pgstore/atomic.go:BeginAttemptAtomic` (K6→K5 tx), `kernel/minirun/atomic.go:memoryDecider` (`WithGeneration`), `kernel/pgstore/pgstore.go:Adopt` (advisory send lock) | `TestStalePendingOwnerCannotBeginPostgres`, `TestTakeoverCannotRaceBetweenPermitAndCallbackPostgres` | PG18 shard suite | PASS |
| Lost owner cannot mutate/finalize | `kernel/minirun/effect.go:doEffectOwned` (pre-open fence, `Attempts != 0` check, fenced begin, ownership-loss errors), `AdoptAndDecideOwned` (permit wraps audit + callback), `recordDecision` uses `DecideAtomic` | `TestStaleOwnerCannotResumeAttempting`, `TestStaleOwnerCannotFinalizeAfterTakeover`, `TestStaleAttemptingOwnerCannotResumePostgres`, existing `CheckAtomicRace/stale-gen-refused` | `task kernel:test`; `task kernel:test:db` | PASS |
| Stale detection is defined and testable | Live K6 `generation` + `lease_until`; `WithSendPermit` checks `lease_until > clock_timestamp()`; `Adopt` expiry uses DB time | `TestWithSendPermitBlocksTakeoverAndRefreshesLeasePostgres`, `TestSendPermitHeldBeyondLeaseThirdPostgres`, `TestAdoptSQLUsesDBTime` | PG18 tests | PASS |
| Reclamation cannot create two owners | `pgstore.IdempotencyStore.Adopt` conditional generation bump + `Runtime`/`Memory` claim fences; `BeginAttemptAtomic` verifies generation under lock | `TestPendingConcurrentAdoptersPostgres`, `TestTakeoverCannotRaceBetweenPermitAndCallbackPostgres` | PG18 tests | PASS |
| Previously stalled owner cannot overwrite new state | `doEffectOwned`/`AdoptAndDecideOwned` fence checks; `BeginAttemptAtomic` K6 generation condition; `DecideAtomic` generation condition | `TestStaleOwnerCannotBeginPending`, `TestStalePendingOwnerCannotBeginPostgres`, `TestStaleOwnerCannotFinalizeAfterTakeover` | Memory + PG18 tests | PASS |
| Recovery safe under concurrent workers, crashes, retries | Existing BUG-C/K6/K5 suites plus new stale-owner, rollback, cancellation, replay tests | `TestPendingAdoptExpired`, `TestPendingAdoptPostgres`, `TestPendingConcurrentAdoptersPostgres`, `TestBeginAttemptAtomicRollbackPostgres`, `TestPendingBeginCanceledPostgres`, `TestFxUnknownHeldNoResend`, `TestFxKeylessKillAdoptHolds` | `task kernel:test:db`; runtime PG18 lane | PASS |
| Consequential send cannot race a final check | `kernel/minirun/AttemptCtx.WithSendPermit`; `kernel/pgstore.Store.WithSendPermit` (advisory permit + generation/live lease check + lease refresh); `runtime/fx.oneProviderTry` wraps `Cap.Call`; `runtime/fx` uses supplied AttemptCtx | `TestTakeoverCannotRaceBetweenPermitAndCallbackPostgres`, `TestSendPermitBlocksTakeoverAndRenewalStaysHealthyPostgres`, `TestProviderTryPermitCommitFailureIsAmbiguous` | PG18 tests | PASS |
| Renewal does not falsely fail while permit held | `kernel/minirun/lease.go:startRenewal`; PG advisory lock does not block `Renew`; permit refresh uses `clock_timestamp()` | `TestSendPermitHeldBeyondLeaseThirdPostgres` (holds beyond lease/3 and old lease; asserts lease remains live while permit held, B blocked, A completes, B replays with zero calls) | PG18 test | PASS |
| Live lease verified and refreshed before permit release | `kernel/pgstore/atomic.go:WithSendPermit` (`lease_until > clock_timestamp()`, refresh under generation), `kernel/idempotency/idempotency.go:Memory.WithSendPermit` | `TestWithSendPermitBlocksTakeoverAndRefreshesLeasePostgres`, `TestMemorySendPermitRefreshesLeaseAndRefusesExpired`, `TestSendPermitHeldBeyondLeaseThirdPostgres` | Memory + PG18 tests | PASS |
| Provider success + permit commit failure is ambiguous, never no-send | `kernel/minirun/context.go:AttemptCtx.WithSendPermit` (`sendState.set` when sender fails after callback success), `attemptHTTP.Do` (`ambiguous` callback), `kernel/minirun/effect.go` outcome override; `runtime/fx.oneProviderTry` `called` branch | `TestNativeHTTPPermitCommitFailureIsAmbiguous`, `TestDirectWithSendPermitCommitFailureIsAmbiguous`, `TestProviderTryPermitCommitFailureIsAmbiguous` | `task kernel:test`; runtime PG18 test | PASS |
| Ambiguous external outcomes fail closed / reconcile | Existing K5 UNKNOWN + `recordDecision`/`DoReconcile`; `runtime/fx` unknown/held paths; keyless re-call gate; send state preserves ambiguity | `TestFxUnknownHeldNoResend`, `TestFxKeylessAdoptReentryHolds`, `TestFxKeylessKillAdoptHolds`, `TestFKillAmbiguousEffect`, `TestProviderTryPermitCommitFailureIsAmbiguous` | Existing runtime PG18 suite + new tests | PASS |
| TxPolicy/authorization/tenant preserved | Existing K6/K5 tenant-armed transactions and K3 checks unchanged; `DecideAtomic` remains K6→K5; new `BeginAttemptAtomic` follows same lock order; no new authorization path | `TestAuthorizedLifecyclePostgres`, `TestDecideRecheckPostgres`, `TestKernelRLSAppRoleIsolation`, `TestAtomicRacePostgres`, `TestPendingAdoptAuthzRecheckPostgres` | PG18 kernel shards | PASS |
| No schema migration required | Existing `kernel_idempotency.generation` / `lease_until` and `kernel_effects`/`kernel_attempts` from migrations `000001`, `000002`, `000004`; no new migration | `TestMigrateIdempotent`, `TestDownThenMigrateConverges` | PG18 kernel shards | PASS |

## 2. Prompt9 15 adversarial cases

| # | Case | Test coverage | Result |
|---|---|---|---|
| 1 | Normal acquisition and completion | `TestPendingAdoptExpired`, `TestPendingAdoptPostgres`, `TestStalePendingOwnerCannotBeginPostgres` (winner B), existing `CheckDoEffect*` | PASS |
| 2 | Two workers concurrently acquire same PENDING | `TestPendingConcurrentAdopters`, `TestPendingConcurrentAdoptersPostgres`, `TestDoEffectFences*/key-honoring-single-charge` | PASS |
| 3 | Worker stale, another safely reclaims | `TestStaleOwnerCannotBeginPending`, `TestStalePendingOwnerCannotBeginPostgres`, `TestPendingAdoptPostgres` | PASS |
| 4 | Original resumes after ownership transfer | `TestStaleOwnerCannotBeginPending`, `TestPendingBeginCanceledDuringTransfer`, new PG blocking A/B test `TestStalePendingOwnerCannotBeginPostgres`; runtime `TestSendPermitBlocksTakeoverAndRenewalStaysHealthyPostgres` | PASS |
| 5 | Stale original attempts finalize | `TestStaleOwnerCannotFinalizeAfterTakeover`, `TestStaleOwnerCannotResumeAttempting`, `TestStaleAttemptingOwnerCannotResumePostgres`, existing `TestAtomicRacePostgres/stale-gen-refused` | PASS |
| 6 | Process crashes before consequential action | Existing `TestPendingAdoptExpired`, `TestNoRowAdoptExpired`, PG mirrors `TestPendingAdoptPostgres`, `TestNoRowAdoptPostgres` | PASS |
| 7 | Crash after external action may have occurred, before durable result | Existing `TestFxUnknownHeldNoResend`, `TestFxKeylessAdoptReentryHolds`, `TestFxKeylessKillAdoptHolds`, `TestFKillAmbiguousEffect`, `TestDoEffectFences*/keyless-unknown-zero-refire` | PASS |
| 8 | Duplicate requests and retries | Existing `TestK6FencesPostgres`, `TestDoEffectPostgres`, `TestFxConfirmAndReplay`, `TestFxKeylessNotAppliedVerdictRetries` | PASS |
| 9 | Concurrent renewal, expiry, ownership transfer | `TestSendPermitHeldBeyondLeaseThirdPostgres`, `TestTakeoverCannotRaceBetweenPermitAndCallbackPostgres`, existing `TestPauseBetweenVerifyAndDecide` | PASS |
| 10 | Cancellation while ownership changing | `TestPendingBeginCanceledDuringTransfer`, `TestPendingBeginCanceledPostgres`, existing `TestCancelLifecyclePostgres` | PASS |
| 11 | DB transaction rollback during acquisition/finalization | `TestBeginAttemptAtomicRollbackPostgres` (failure after K5 update + attempt insert; K5/K6 rollback; detached cleanup), existing `TestBundleHookErrorRollsBack` | PASS |
| 12 | Multiple workers/processes racing same operation | Existing PG concurrency tests + `TestStalePendingOwnerCannotBeginPostgres` + real child-process crash/restart tests (`TestFKillAmbiguousEffect`, `TestFxKeylessKillAdoptHolds`) | PASS |
| 13 | Repeated recovery after partial failures | Existing redrive/reconcile suites (`TestConflictRedriveConvergePostgres`, `TestBatchResumeParksCursor`, `TestSweepStuckRedrive`), repeated stale owner refusal in new tests | PASS |
| 14 | Read-only operations retain behavior | Existing `TestLoadTxRefusesWrite`, `TestQueryCommitReadOnly`, `TestReadCapabilityHappyAndBounds`, `TestAgentTurnReadTool` | PASS |
| 15 | Mutating operations disabled where record-once/replay absent | Existing `TestAgentTurnEffectTool`, `TestRetryableAgentTurnRefusesDurableToolBeforeModelGeneration`, `TestRetryableAgentStreamRefusesDurableToolBeforeModelGeneration`, `TestAgentCallDispatchRefusesMutatingCapability`, `TestRetryableBatchItemRefusesDurableToolBeforeModelGeneration`; spec gates remain unchanged | PASS |

## 3. Exact verification commands and results

All final verification is Taskfile-first. Logs are stored outside the immutable
release tree under `/home/chaschel/Documents/go/worktrees/v0212-evidence/clean-T/`.
Final verification is executed at clean T, which differs from final R
`990c4c23b4d38bef175046acfc9a43af772fbaaf` only by generated metadata and
release records.

| Command | Result |
|---|---|
| `task kernel:test` | **PASS** — `countcheck[kernel]: pass=219 skip=62 pkskip=7 (expected pass=219 skip=62 pkskip=7)`; `countcheck[kernel]: clean`; exit 0 |
| `KERNEL_PG18_TEST_URL=<disposable PG18> task kernel:test:db` | **PASS** — `shard-guard: exact-set OK (66 tests, 9 shards)`; shards 1–9 all `exit=0`; exit 0 |
| `task runtime:test` | **PASS** — `countcheck[runtime]: pass=180 skip=327 pkskip=5 (expected pass=180 skip=327 pkskip=5)`; `countcheck[runtime]: clean`; exit 0 |
| `TEST_MINIAPP_DATABASE_URL=<disposable PG18> task runtime:test:db` | **PASS** — `countcheck[runtime-db]: pass=515 skip=0 pkskip=5 (expected pass=515 skip=0 pkskip=5)`; `countcheck[runtime-db]: clean`; exit 0 |
| `task runtime:test:race` | **PASS** — all runtime packages `ok`; exit 0 |
| `task release:gates:hermetic` | **PASS** — all 15 gates green including `frozen-diff` after the scoped ADR-0010 owner-decision record; exit 0 |
| `task release:gates:db -- --evidence-dir <external>` | **PASS** — root local gate `pass=328 fail=0 skip=3 pkgs=7`; runtime `pass=515 skip=0 pkskip=5`; exit 0 |
| `task framework:check` | **PASS** — exit 0 (includes canonical `frameworkgen -check` for v0.2.12) |
| `task release:gates:ci-parity` | **PASS** — all CI mirror checks pass; exit 0 |
| `task release:compat:v0210` | **PASS** — actual published v0.2.10 root module `h1:w3p3zSXq3puYwfbBym4iu5BkA4WWKuQCTqmVPAtKfhU=`; default v1 byte-identical; real old reader rejects versionless v2 envelope |
| `task release:compat:v0211` | **PASS** — actual published v0.2.11 root module `h1:1lA3X6mszfzr/FNB/fL03wQLzc+SpQPKnoOwbBoU3Jo=`; default v1 byte-identical; real old reader rejects versionless v2 envelope |
| `task release:modules-lock:verify -- --release v0.2.12` | **PASS** — `moduleslock: lock is current`; exit 0 |
| `STAGED_CONSUMER_EVIDENCE_DIR=<external> task release:staged-consumer` | **PASS** — five staged v0.2.12 archives downloaded with empty caches through file GOPROXY and no `replace` directives; exit 0 |

Evidence paths under `/home/chaschel/Documents/go/worktrees/v0212-evidence/`:
- `clean-T/kernel-test.log`
- `clean-T/kernel-test-db.log`
- `clean-T/runtime-test.log`
- `clean-T/runtime-test-db.log`
- `clean-T/runtime-race.log`
- `clean-T/release-gates-hermetic.log`
- `clean-T/release-gates-db.log`
- `clean-T/framework-check.log`
- `clean-T/ci-parity.log`
- `clean-T/compat-v0210/`
- `clean-T/compat-v0211/`
- `clean-T/moduleslock-verify.log`
- `clean-T/staged-consumer/`

