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
# Each shard streams live (tee) AND is captured, so the end-loaded
# SHARD TALLY below always lands inside Fly's tail-window transcript
# (v12 proved exit-0 alone is unverifiable: S1-S3 had scrolled out).
kernel_shards_run() {
  local kdir="$1" log="$2" pat shard=0 code=0
  local tmp s_exit s_pass s_fail s_race s_panic s_names s_dur s_start t1 t2 t3 t4 d1 d2 d3 d4
  tmp="$(mktemp -d)" || return 2
  t1=9; t2=9; t3=9; t4=9; d1=0; d2=0; d3=0; d4=0
  for pat in "$KSH_S1" "$KSH_S2" "$KSH_S3" "$KSH_S4"; do
    shard=$((shard + 1))
    echo "--- shard S$shard ($(date -u +%Y%m%dT%H%M%SZ)) ---" >>"$log"
    s_start=$(date +%s)
    if (set -o pipefail; cd "$kdir" && go test ./pgstore/ -race -count=1 -timeout 10m -v -run "$pat" 2>&1 | tee "$tmp/s$shard.log" >>"$log"); then
      s_exit=0
    else
      s_exit=1; code=1
    fi
    s_dur=$(( $(date +%s) - s_start ))
    echo "shard S$shard: exit=$s_exit dur=${s_dur}s" >>"$log"
    case "$shard" in 1) t1="$s_exit"; d1="$s_dur";; 2) t2="$s_exit"; d2="$s_dur";; 3) t3="$s_exit"; d3="$s_dur";; 4) t4="$s_exit"; d4="$s_dur";; esac
  done
  {
    echo "=== SHARD TALLY ==="
    for shard in 1 2 3 4; do
      s_pass="$(grep -c '^--- PASS: ' "$tmp/s$shard.log")"
      s_fail="$(grep -c '^--- FAIL: ' "$tmp/s$shard.log")"
      s_race="$(grep -c 'WARNING: DATA RACE' "$tmp/s$shard.log")"
      s_panic="$(grep -c '^panic:' "$tmp/s$shard.log")"
      s_names="$(grep '^--- PASS: ' "$tmp/s$shard.log" | sed 's/^--- PASS: //; s/ (.*//' | tr '\n' ' ')"
      case "$shard" in 1) s_exit="$t1"; s_dur="$d1";; 2) s_exit="$t2"; s_dur="$d2";; 3) s_exit="$t3"; s_dur="$d3";; 4) s_exit="$t4"; s_dur="$d4";; esac
      echo "S$shard: exit=$s_exit pass=$s_pass fail=$s_fail race=$s_race panic=$s_panic dur=${s_dur}s suites=$s_names"
    done
    # Failure contexts AFTER all summaries (verdict never pushed out
    # of the tail window), diagnostics BEFORE the FAIL line (v14's -A
    # excerpt caught the wrong side and lost both the assertion text
    # and the second failure's name).
    for shard in 1 2 3 4; do
      if grep -q '^--- FAIL: \|^panic:' "$tmp/s$shard.log"; then
        echo "S$shard failed: $(grep '^--- FAIL: ' "$tmp/s$shard.log" | sed 's/^--- FAIL: //; s/ (.*//' | tr '\n' ' ')"
        grep '^--- FAIL: ' "$tmp/s$shard.log" | sed 's/^--- FAIL: //; s/ (.*//' | sort -u | head -3 | while IFS= read -r fn; do
          echo "--- context $fn:"
          grep -m1 -B12 -A3 -- "--- FAIL: $fn (" "$tmp/s$shard.log" | head -16
        done
      fi
    done
    echo "tally: combined=$code"
  } >>"$log"
  rm -rf "$tmp"
  return "$code"
}

KSH_S1='^(TestPauseBetweenVerifyAndDecide|TestBundleHookErrorRollsBack|TestDownThenMigrateConverges|TestK4AuditPostgres|TestK6IdempotencyPostgres|TestMigrateIdempotent|TestK6FencesPostgres|TestAdoptSQLUsesDBTime|TestMigrateConcurrentFirstBoot|TestK5JournalPostgres|TestK8ReceiptsPostgres)$'
KSH_S2='^(TestTickPostgres|TestBatchPostgres|TestDoEffectPostgres|TestCursorPostgres|TestPendingAdoptPostgres|TestNoRowAdoptPostgres|TestPendingLiveLeasePostgres|TestPendingConcurrentAdoptersPostgres|TestPendingZombieFencedPostgres|TestPendingAdoptAuthzRecheckPostgres|TestPendingNonzeroAttemptsFailClosedPostgres)$'
KSH_S3='^(TestTickRedrivePostgres|TestDoEffectFencesPostgres)$'
KSH_S4='^(TestBatchRedrivePostgres|TestEvidenceFailurePostgres|TestBatchKeyIsolationPostgres|TestTickClosedPool|TestAuthorizedLifecyclePostgres|TestAtomicRacePostgres|TestAtomicCrashPostgres|TestSuccessReadbacksPostgres|TestTickAuthzPostgres|TestBatchAuthzPostgres|TestDecideRecheckPostgres|TestTickTimeoutPostgres|TestBatchBoundsPostgres|TestTickEffectCompositionPostgres|TestTickTenantPostgres|TestBatchTenantPostgres|TestItemSingleChargePostgres|TestDuplicateItemDeliveryPostgres|TestItemRenewalStanddownPostgres|TestConflictRedriveConvergePostgres|TestConflictingListsPostgres|TestOrderingEnforcedPostgres|TestRetryExhaustionReportPostgres|TestCheckConstraintsEnforced|TestPurePathsLeaveNoRows|TestCancelLifecyclePostgres|TestLifecycleDeniedRollbackPostgres|TestLifecycleCommitFailureRollbackPostgres|TestEvidenceFailureTickFailedPostgres)$'
