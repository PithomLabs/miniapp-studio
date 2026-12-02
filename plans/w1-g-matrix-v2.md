# W1 G1–G16 Coverage Matrix v2

**Version:** v2 (this file: `plans/w1-g-matrix-v2.md`).
**Prior:** `plans/w1-g-matrix-v1.md` — preserved unchanged.
**Changes from v1:** test names mapped to as-built identifiers (no coverage
dropped — every v1 row traces below); three tests added
(`TestOutboxConcurrentClaimDB`, `TestBridgeGatewayOnly`,
`TestFreezeGlobalReadDB`, all allowed additions); G15 evidence refs point
at the new-shape live runs. Row rules unchanged: rows close only on named
tests + evidence; "covered by leases" never closes a row.

| G | Work item + owning package | Tests (as-built) | Live? | Evidence artifact | Exit criterion |
|---|---|---|---|---|---|
| G1 | Journal + outbox (`orch/`, mig 36–37) | `TestJournalAppendListDB`, `TestOutboxClaimDB`, `TestOutboxConcurrentClaimDB`, `TestJournalRecorderDB` | No (DB-gate owner-side) | suite + migration report | Green; executed-only effects; refusals receipted |
| G2 | Dedup + idempotency (`orch/`, mig 39) | `TestDedupFirstWinsDB`, `TestDedupConcurrentDB`, `TestDedupKeyStable` | No (DB-gate owner-side) | suite + race | Same key → single effect, incl. concurrent |
| G3 | Leases + fencing (`orch/`, mig 38) | `TestLeaseAcquireFenceDB` (acquire/renew/contend/verify-fence/takeover), `TestLeaseConcurrentDB` (exactly-one-winner), `TestMutexRegistrySerializesPerKey` | No (DB-gate owner-side) | suite + fault logs | Stale owner fenced; epochs monotonic |
| G4 | Locking note + crash windows + Fly audit | `plans/w1-locking-note-v1.md`; windows covered by `TestLeaseAcquireFenceDB` (fence), `TestRestartReplayDB` (restart), `TestHoldRestart` (amnesia), `TestLeaseConcurrentDB`/`TestDedupConcurrentDB` (races) | No | note + suites | Note precedes wiring; audit evidenced |
| G5 | Revocation in-path (`orch/`) | `TestCheckCredential` (revoked/unenrolled/error/ordering) | No (DB-free) | suite | Revoked → receipted refusal pre-effect |
| G6 | Freeze switches (`orch/`, mig 40) | `TestFreezeTenantDB`, `TestFreezeGlobalPolicy` (static: global rows unwritable in-suite by design, so the policy text is pinned instead) | No (DB-gate owner-side + DB-free) | suite | Frozen scope refuses with receipt |
| G7 | Budgets + caps (`orch/`, mig 41) | `TestBudgetConsumeDB` (incl. scope independence), `TestValidUnit` | No (DB-gate owner-side) | suite | Over-budget → receipted refusal |
| G8 | Reaper + recovery (`orch/`) | `TestReaperDryRunPurgeDB` (genuine backdating), `TestReaperWindowValidation`, `TestResumePositionDB` | No (DB-gate owner-side) | suite + drill logs | Dry-run first; resume from commit |
| G9 | Restart/replay proof (`orch/`) | `TestRestartReplayDB` (relative seq assertions) | No (DB-gate owner-side) | suite + drill logs | No loss, no dup across restart |
| G10 | UNKNOWN + quarantine (`orch/`, mig 42) | `TestUnknownRecordReconcileDB` | No (DB-gate owner-side) | suite + drill logs | Zero unsafe retries |
| G11 | Tenant isolation + negatives (RLS + `orch/`) | `TestCrossTenantOrchNegativeDB`, `TestTenantReservation`, `TestValidTenantID` | No (DB-gate owner-side) | suite | A never reads/acts on B |
| G12 | Bridge lifecycle (`orch/`, mig 43) | `TestBridgeRegisterCheckDB` (identity/allow-list/edges/recommission), `TestBridgeGatewayOnly` (read-only proof), `TestBridgeEdgesTerminal`, `TestValidateAllowList` | No (DB-gate owner-side) | suite | Per-boundary identity; provisioning point recorded (provisioning itself is W2+) |
| G13 | Lifecycle wiring (server runtime) | `TestLifecycleWiredOnce` (exactly-one construction), composition via `ProductionLifecycle` | No | suite | Exactly one production controller |
| G14 | Identity mapping (`orch/`) | `TestStudioID` (128-bit, determinism, empty-scope, negatives) | No (DB-free) | suite | Collision-resistant IDs; namespace + alias plan recorded in code |
| G15 | Hold renewal (`orch/hold.go`, scripts, Taskfile) | `TestNeedsRenewal`, `TestParseHoldState`, `TestReassert`, `TestRenewCycle`, `TestHoldRenewFailure|Detach|Cancel|Restart|LongSession`, `task w1:check`, live runs `hold-*-20261201T2230*.json` + expiry probe | **Yes — DONE owner-terminal** | suite + live evidence | Review §F closure; never "covered by leases" |
| G16 | Execution-path hardening (authz, deadlines, power, WriteFile, gateway) | `TestPerTransitionAuthz`, `TestRequireDeadline`, `TestRetryErrorUnwraps`, `TestPowerObservational`, `TestWriteFileCheckpoint`, `TestNoGeneratorDBImport`, `TestHoldCancel` | No | suite | All proven; generator has no DB path |

## Row rules (unchanged from v1)

- Test names above are binding as of this revision. Further renames take
  a matrix revision (`-v3`), never a quiet edit. New tests may be added;
  listed tests may not be dropped.
- DB-backed rows run owner-terminal (`task dev:test`) after owner-applied
  migrations (`task dev:migrate`); their DB-free logic cores run in CI.
- Live-verification "No" means no live spend/surface; "DB-gate owner-side"
  means owner-terminal Neon, not CI.
- G15's live step ran per w1-plan §7; any future live deviation is a finding.
