#!/usr/bin/env bash
# neon-test-db.sh — R3-NEON estimator leg (owner terminal).
# DSN from file (ESTIMATOR_DSN_FILE, default ~/.config/.../estimator-neon.dsn);
# runs the Miniapp suites against Miniapp-owned Neon; versioned transcript.
set -u
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
# shellcheck source=neon-lib.sh
. "$ROOT/scripts/mompop/neon-lib.sh"

DSN_FILE="${ESTIMATOR_DSN_FILE:-$HOME/.config/miniapp-studio/estimator-neon.dsn}"
DSN="$(neon_read_dsn "$DSN_FILE")" || exit 2
EVDIR="$ROOT/plans/evidence/v0-impl"
mkdir -p "$EVDIR"
LOG="$(neon_next_log "$EVDIR" sb5-r3-estimator)"
{
  echo "== R3-NEON estimator leg =="
  echo "date: $(date -u +%Y%m%dT%H%M%SZ)"
  neon_describe_dsn "$DSN"
  echo "cmd: go test ./persist/ ./approval/ . -count=1 -v (in $ROOT/miniapps/mom_n_pop/estimator)"
} >"$LOG"
cd "$ROOT/miniapps/mom_n_pop/estimator" || exit 1
ESTIMATOR_TEST_DATABASE_URL="$DSN" go test ./persist/ ./approval/ . -count=1 -v >>"$LOG" 2>&1
code=$?
neon_leak_check "$LOG" "$DSN" || exit 4
echo "transcript: $LOG (exit $code)"
exit "$code"
