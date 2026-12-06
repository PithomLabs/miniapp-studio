#!/usr/bin/env bash
# neon-kernel.sh — R10-LIVE kernel PG18 leg, LOCAL execution path.
# (Owner-terminal entry is `task kernel:test:db:neon`, which dispatches
# to the same-region Fly runner by default; LOCAL=1 selects this path
# explicitly. A LOCAL transcript is stamped LOCAL-ONLY and can NEVER
# close VA-HOST — same shards, same assertions, wrong placement.)
# DSN from the k18 file (see neon-bind.sh); versioned transcript.
# PG16 retired 2026-12-04 (owner decision, repo-wide PG18 standard).
set -u
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
# shellcheck source=neon-lib.sh
. "$ROOT/scripts/mompop/neon-lib.sh"
# shellcheck source=kernel-shards.sh
. "$ROOT/scripts/mompop/kernel-shards.sh"

K18_FILE="${KERNEL_PG18_DSN_FILE:-$HOME/.config/miniapp-studio/kernel-pg18-neon.dsn}"
DSN18="$(neon_read_dsn "$K18_FILE")" || { neon_err "bind k18 first (task kernel:neon:bind TARGET=k18)"; exit 2; }
EVDIR="$ROOT/plans/evidence/v0-impl"
mkdir -p "$EVDIR"
LOG="$(neon_next_log "$EVDIR" sb5-r10-kernel)"
{
  echo "== R10-LIVE kernel PG18 leg (k18 only per owner disposition) =="
  echo "date: $(date -u +%Y%m%dT%H%M%SZ)"
  printf 'pg18: '; neon_describe_dsn "$DSN18"
  echo "mode: LOCAL-ONLY (owner-terminal execution; does NOT satisfy VA-HOST)"
  echo "shards: 4 sequential (S1 foundation, S2 runners, S3 redrive+fences, S4 tail)"
} >"$LOG"
if ! kernel_shards_guard "$ROOT/kernel" >>"$LOG" 2>&1; then
  echo "transcript: $LOG (exit 2)"
  exit 2
fi
export KERNEL_TEST_DATABASE_URL="$DSN18"
kernel_shards_run "$ROOT/kernel" "$LOG"
code=$?
unset KERNEL_TEST_DATABASE_URL
neon_leak_check "$LOG" "$DSN18" || exit 4
echo "transcript: $LOG (exit $code)"
exit "$code"
