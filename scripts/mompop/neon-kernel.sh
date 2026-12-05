#!/usr/bin/env bash
# neon-kernel.sh — R10-LIVE kernel PG18 leg (owner terminal).
# DSN from the k18 file (see neon-bind.sh); versioned transcript.
# PG16 retired 2026-12-04 (owner decision, repo-wide PG18
# standard); point-in-time Docker PG16 proofs remain in
# sb-docker-v1.log as archive.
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
} >"$LOG"
cd "$ROOT/kernel" || exit 1
KERNEL_TEST_DATABASE_URL="$DSN18" go test ./pgstore/ -race -count=1 -v >>"$LOG" 2>&1
code=$?
neon_leak_check "$LOG" "$DSN18" || exit 4
echo "transcript: $LOG (exit $code)"
exit "$code"
