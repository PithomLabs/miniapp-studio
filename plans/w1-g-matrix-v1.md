# W1 G1–G16 Coverage Matrix v1

**Version:** v1 (this file: `plans/w1-g-matrix-v1.md`; first version).
**Status:** pre-implementation baseline — test names below are binding; P4/P5
implement exactly these. A row closes only on its named tests + evidence.
"Covered by leases" (or any broad claim) never closes a row.
**Sources:** w1-implementation-plan-v1 §2 (per-G citations); review §F (G15).

| G | Work item + owning package | Regression / fault-injection test | Live? | Evidence artifact | Exit criterion |
|---|---|---|---|---|---|
| G1 | Journal + outbox (`orch/`, mig 36–37) | `TestJournalAppendOnly`, `TestOutboxClaimExactlyOnce`, `TestJournalCrashReplay` | No | suite + migration report | Green; executed-only effects; refusals receipted |
| G2 | Dedup + idempotency (`orch/`, mig 39) | `TestDedupSameKeyNoDoubleEffect`, `TestDedupConcurrentSameKey` | No (DB-gate owner-side) | suite + race | Same key → single effect, incl. concurrent |
| G3 | Leases + fencing (`orch/`, mig 38) | `TestLeaseAcquireFence`, `TestStaleOwnerFencedOut`, `TestEpochMonotonic` | No (DB-gate owner-side) | suite + fault logs | Stale owner fenced; epochs monotonic |
| G4 | Locking note + crash windows + Fly audit | `plans/w1-locking-note-v1.md`, `TestCrashWindows` | No | note + suite | Note precedes wiring; audit evidenced |
| G5 | Revocation in-path (`orch/`) | `TestRevokedRefused`, `TestRevocationCheckedInPath` | No | suite | Revoked → receipted refusal pre-effect |
| G6 | Freeze switches (`orch/`, mig 40) | `TestFreezeGlobalRefuses`, `TestFreezeTenantRefuses` | No | suite | Frozen scope refuses with receipt |
| G7 | Budgets + caps (`orch/`, mig 41) | `TestBudgetEnforce`, `TestCapsRefuse` | No | suite | Over-budget → receipted refusal |
| G8 | Reaper + recovery (`orch/`) | `TestReaperDryRun`, `TestReaperExecuteStaleOnly`, `TestRecoveryResumePosition` | No | suite + drill logs | Dry-run first; resume from commit |
| G9 | Restart/replay proof (`orch/`) | `TestRestartReplay` (fault-injection) | No (DB-gate owner-side) | suite + drill logs | No loss, no dup across restart |
| G10 | UNKNOWN + quarantine (`orch/`, mig 42) | `TestUnknownRecordedNotRetried`, `TestQuarantineReconcile` | No | suite + drill logs | Zero unsafe retries |
| G11 | Isolation + negatives (RLS + `orch/`) | `TestCrossTenantOrchNegative` | No (DB-gate owner-side) | suite | A never reads/acts on B |
| G12 | Bridge lifecycle (`orch/`, mig 43) | `TestBridgeIdentityPerBoundary`, `TestBridgeAllowList`, `TestBridgeGatewayOnly` | No | suite | Per-boundary identity; provisioning point recorded (provisioning itself is W2+) |
| G13 | Lifecycle wiring (server runtime) | `TestLifecycleWiredOnce` | No | suite | Exactly one production controller |
| G14 | Identity mapping (`orch/`) | `TestIdentity128Bit`, `TestEmptyScopeNamespace` + migration/alias plan note | No | suite + note | Collision-resistant IDs; namespace + plan recorded |
| G15 | Hold renewal (`orch/hold.go`, scripts, Taskfile) | `TestHoldRenewFailure`, `TestHoldDetach`, `TestHoldCancel`, `TestHoldRestart`, `TestHoldLongSession` + §7 live run | **Yes (owner-terminal)** | suite + live evidence or precise blocker | Review §F closure; never "covered by leases" |
| G16 | Execution-path hardening (authz, deadlines, power, WriteFile, gateway) | `TestPerTransitionAuthz`, `TestDeadlineCancelRetry`, `TestPowerObservational`, `TestWriteFileCheckpoint`, `TestNoGeneratorDBImport` | No | suite | All five proven; generator has no DB path |

## Row rules

- Test names are binding. Renames take a matrix revision (`-v2`), never a
  quiet edit. New tests may be added; listed tests may not be dropped.
- DB-backed rows run owner-terminal (`task dev:test`) after owner-applied
  migrations (`task dev:migrate`); their DB-free logic cores run in CI.
- Live-verification "No" means no live spend/surface; "DB-gate owner-side"
  means owner-terminal Neon, not CI.
- G15's live step follows w1-plan §7 exactly; any deviation is a finding.
