#!/usr/bin/env bash
# neon-kernel.sh — R10-LIVE kernel PG18 leg (owner terminal).
# DSN from the k18 file (see neon-bind.sh); versioned transcript.
# PG16 retired 2026-12-04 (owner decision, repo-wide PG18
# standard); point-in-time Docker PG16 proofs remain in
# sb-docker-v1.log as archive.
#
# SHARDED (prompt8 VA-HOST): the 33-test suite needs ~21min on a slow
# endpoint but go test defaults to a 10min budget. Four sequential
# shards (each well under 10min at v5-measured pace) run every test
# with identical assertions — batching, not timeout inflation (no
# test's own budget changed; each shard pins the same 10min go
# default explicitly). Rebalance trigger: any shard over 8min.
set -u
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
# shellcheck source=neon-lib.sh
. "$ROOT/scripts/mompop/neon-lib.sh"

K18_FILE="${KERNEL_PG18_DSN_FILE:-$HOME/.config/miniapp-studio/kernel-pg18-neon.dsn}"
DSN18="$(neon_read_dsn "$K18_FILE")" || { neon_err "bind k18 first (task kernel:neon:bind TARGET=k18)"; exit 2; }
EVDIR="$ROOT/plans/evidence/v0-impl"
mkdir -p "$EVDIR"
LOG="$(neon_next_log "$EVDIR" sb5-r10-kernel)"
{
  echo "== R10-LIVE kernel PG18 leg (k18 only per owner disposition) =="
  echo "date: $(date -u +%Y%m%dT%H%M%SZ)"
  printf 'pg18: '; neon_describe_dsn "$DSN18"
  echo "shards: 4 sequential (S1 foundation, S2 runners, S3 redrive+fences, S4 tail)"
} >"$LOG"
cd "$ROOT/kernel" || exit 1

# Shard patterns (explicit -run alternations; balanced at v5 pace:
# S1 ~6.7m, S2 ~5.3m, S3 ~4.2m, S4 ~5m). The guard below fails loud
# if any pgstore test matches no shard (renames/additions), so the
# suite can never silently shrink.
S1='^(TestPauseBetweenVerifyAndDecide|TestBundleHookErrorRollsBack|TestDownThenMigrateConverges|TestK4AuditPostgres|TestK6IdempotencyPostgres|TestMigrateIdempotent|TestK6FencesPostgres|TestAdoptSQLUsesDBTime|TestMigrateConcurrentFirstBoot|TestK5JournalPostgres|TestK8ReceiptsPostgres)$'
S2='^(TestTickPostgres|TestBatchPostgres|TestDoEffectPostgres|TestCursorPostgres)$'
S3='^(TestTickRedrivePostgres|TestDoEffectFencesPostgres)$'
S4='^(TestBatchRedrivePostgres|TestEvidenceFailurePostgres|TestBatchKeyIsolationPostgres|TestTickClosedPool|TestAuthorizedLifecyclePostgres|TestAtomicRacePostgres|TestAtomicCrashPostgres|TestSuccessReadbacksPostgres|TestTickAuthzPostgres|TestBatchAuthzPostgres|TestDecideRecheckPostgres|TestTickTimeoutPostgres|TestBatchBoundsPostgres|TestTickEffectCompositionPostgres|TestTickTenantPostgres|TestBatchTenantPostgres|TestItemSingleChargePostgres|TestDuplicateItemDeliveryPostgres|TestItemRenewalStanddownPostgres|TestConflictRedriveConvergePostgres|TestConflictingListsPostgres|TestOrderingEnforcedPostgres|TestRetryExhaustionReportPostgres|TestCheckConstraintsEnforced|TestPurePathsLeaveNoRows|TestCancelLifecyclePostgres|TestLifecycleDeniedRollbackPostgres|TestLifecycleCommitFailureRollbackPostgres|TestEvidenceFailureTickFailedPostgres)$'

# Guard: every pgstore test must match exactly one shard.
ALL="$(go test ./pgstore/ -list '.*' 2>/dev/null | grep '^Test' || true)"
missing=0
while IFS= read -r t; do
  [ -n "$t" ] || continue
  hits=0
  for pat in "$S1" "$S2" "$S3" "$S4"; do
    if [[ "$t" =~ $pat ]]; then hits=$((hits + 1)); fi
  done
  if [ "$hits" -ne 1 ]; then
    echo "shard guard: test $t matches $hits shards (want exactly 1)" >>"$LOG"
    missing=1
  fi
done <<<"$ALL"
if [ "$missing" -ne 0 ]; then
  echo "transcript: $LOG (exit 2)"
  exit 2
fi

code=0
shard=0
for pat in "$S1" "$S2" "$S3" "$S4"; do
  shard=$((shard + 1))
  echo "--- shard S$shard ($(date -u +%Y%m%dT%H%M%SZ)) ---" >>"$LOG"
  if ! KERNEL_TEST_DATABASE_URL="$DSN18" go test ./pgstore/ -race -count=1 -timeout 10m -v -run "$pat" >>"$LOG" 2>&1; then
    code=1
  fi
done
neon_leak_check "$LOG" "$DSN18" || exit 4
echo "transcript: $LOG (exit $code)"
exit "$code"
