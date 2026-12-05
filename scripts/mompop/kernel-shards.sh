#!/usr/bin/env bash
# kernel-shards.sh — sourcable shard definitions for the kernel Neon leg.
# Single source of truth shared by the local leg (neon-kernel.sh) and the
# same-region remote runner (hosted-runner/remote-run.sh): identical
# patterns, identical assertions, identical per-shard budgets.
# Balance at v5-measured pace: S1 ~6.7m, S2 ~5.3m, S3 ~4.2m, S4 ~7.5m.
# Rebalance trigger: any shard over 8min (see va-host-v1.log).

# Guard: every pgstore test must match exactly one shard (exhaustive +
# disjoint). Usage: kernel_shards_guard <kernel_dir> >>log; exit 2 on gap.
kernel_shards_guard() {
  local kdir="$1" pat t hits bad=0
  local all
  all="$(cd "$kdir" && go test ./pgstore/ -list '.*' 2>/dev/null | grep '^Test' || true)"
  while IFS= read -r t; do
    [ -n "$t" ] || continue
    hits=0
    for pat in "$KSH_S1" "$KSH_S2" "$KSH_S3" "$KSH_S4"; do
      if [[ "$t" =~ $pat ]]; then hits=$((hits + 1)); fi
    done
    if [ "$hits" -ne 1 ]; then
      echo "shard guard: test $t matches $hits shards (want exactly 1)"
      bad=1
    fi
  done <<<"$all"
  return "$bad"
}

# Run the four shards sequentially, appending to $log. KERNEL_TEST_
# DATABASE_URL must already be exported by the caller. Returns combined
# exit code (nonzero if any shard failed). Caller owns leak checks.
kernel_shards_run() {
  local kdir="$1" log="$2" pat shard=0 code=0
  for pat in "$KSH_S1" "$KSH_S2" "$KSH_S3" "$KSH_S4"; do
    shard=$((shard + 1))
    echo "--- shard S$shard ($(date -u +%Y%m%dT%H%M%SZ)) ---" >>"$log"
    if ! (cd "$kdir" && go test ./pgstore/ -race -count=1 -timeout 10m -v -run "$pat" >>"$log" 2>&1); then
      code=1
    fi
  done
  return "$code"
}

KSH_S1='^(TestPauseBetweenVerifyAndDecide|TestBundleHookErrorRollsBack|TestDownThenMigrateConverges|TestK4AuditPostgres|TestK6IdempotencyPostgres|TestMigrateIdempotent|TestK6FencesPostgres|TestAdoptSQLUsesDBTime|TestMigrateConcurrentFirstBoot|TestK5JournalPostgres|TestK8ReceiptsPostgres)$'
KSH_S2='^(TestTickPostgres|TestBatchPostgres|TestDoEffectPostgres|TestCursorPostgres)$'
KSH_S3='^(TestTickRedrivePostgres|TestDoEffectFencesPostgres)$'
KSH_S4='^(TestBatchRedrivePostgres|TestEvidenceFailurePostgres|TestBatchKeyIsolationPostgres|TestTickClosedPool|TestAuthorizedLifecyclePostgres|TestAtomicRacePostgres|TestAtomicCrashPostgres|TestSuccessReadbacksPostgres|TestTickAuthzPostgres|TestBatchAuthzPostgres|TestDecideRecheckPostgres|TestTickTimeoutPostgres|TestBatchBoundsPostgres|TestTickEffectCompositionPostgres|TestTickTenantPostgres|TestBatchTenantPostgres|TestItemSingleChargePostgres|TestDuplicateItemDeliveryPostgres|TestItemRenewalStanddownPostgres|TestConflictRedriveConvergePostgres|TestConflictingListsPostgres|TestOrderingEnforcedPostgres|TestRetryExhaustionReportPostgres|TestCheckConstraintsEnforced|TestPurePathsLeaveNoRows|TestCancelLifecyclePostgres|TestLifecycleDeniedRollbackPostgres|TestLifecycleCommitFailureRollbackPostgres|TestEvidenceFailureTickFailedPostgres)$'
