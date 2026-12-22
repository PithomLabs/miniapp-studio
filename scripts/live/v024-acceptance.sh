#!/usr/bin/env bash
# v0.2.4 hosted acceptance matrix (V24-H01..H06) - OWNER TERMINAL ONLY.
#
# One owner invocation: task live:v024:acceptance
# Zero-CLI: prerequisites come from one-time binding ceremonies
# (task dev:bind, task dev:fly-bind); nothing is read from argv and no
# secret is printed. Every executed leg appends to one versioned transcript.
#
# Honesty rules: a leg that cannot run is NOT RUN, never PASS. The matrix is
# INCOMPLETE while any leg is NOT RUN, and the script exits non-zero then -
# hosted acceptance is never implied by a local green.
set -u
umask 077

# Owner-terminal boundary is ENFORCED, not conventional: live Fly/Neon
# operations require an interactive terminal and an explicit confirmation.
if [ ! -t 0 ] || [ ! -t 1 ]; then
  echo "v024-acceptance: OWNER TERMINAL ONLY (interactive TTY required; refusing non-interactive live operations)" >&2
  exit 2
fi
printf 'This runs LIVE Fly/Neon operations for v0.2.4 acceptance. Type exactly "accept v0.2.4" to continue: '
read -r CONFIRM
if [ "$CONFIRM" != "accept v0.2.4" ]; then
  echo "v024-acceptance: aborted (no confirmation)"
  exit 2
fi

ROOT="$(CDPATH= cd -- "$(dirname -- "$0")/../.." && pwd)"
BIND_DIR="${G6_BIND_DIR:-$HOME/.config/miniapp-studio}"
EVDIR="${G6_EVIDENCE_DIR:-$ROOT/plans/evidence/v0-2-4/hosted}"
FLY_TOKEN="$BIND_DIR/fly-token"
SPRITES_TOKEN="$BIND_DIR/sprites-token"
METADATA_FILE="${METADATA_FILE:-$BIND_DIR/neon-branch.json}"
DSN_FILE="${DSN_FILE:-$BIND_DIR/neon.dsn}"

mkdir -p "$EVDIR"
LOG="$EVDIR/hosted-acceptance-v1.log"
n=1
while [ -e "$LOG" ]; do
  n=$((n + 1))
  LOG="$EVDIR/hosted-acceptance-v${n}.log"
done

{
  echo "# command: task live:v024:acceptance"
  echo "# sha: $(git -C "$ROOT" rev-parse HEAD 2>/dev/null || echo unknown)"
  echo "# date: $(date -u +%Y-%m-%dT%H:%M:%SZ)"
  echo "# legs: H01 neon | H02/H06 fly+restore | H03 role2a | H04 broker KEK | H05 Oz"
} > "$LOG"

FAILED=0
INCOMPLETE=0
leg() { # leg <id> <verdict> <detail>
  echo "$1 $2 ${3:-}" | tee -a "$LOG"
  case "$2" in FAIL*) FAILED=1 ;; NOT-RUN) INCOMPLETE=1 ;; esac
}
run_leg() { # run_leg <id> <task...>
  local id="$1"; shift
  echo "== $id: task $*" >> "$LOG"
  if task "$@" >> "$LOG" 2>&1; then
    leg "$id" PASS "task $*"
  else
    leg "$id" FAIL "task $* (see transcript)"
  fi
}

# H01 needs the Neon branch binding; H02/H06 need the Fly + Sprites tokens.
if [ -f "$METADATA_FILE" ] && [ -f "$DSN_FILE" ]; then
  run_leg H01 dev:test:neon
else
  leg H01 NOT-RUN "missing Neon binding (task dev:bind)"
fi

if [ -f "$FLY_TOKEN" ] && [ -f "$SPRITES_TOKEN" ]; then
  run_leg H02+H06 g6:acceptance-closure
else
  leg H02+H06 NOT-RUN "missing Fly/Sprites tokens (task dev:fly-bind)"
fi

# These legs have no executable framework path in v0.2.4; they stay NOT RUN.
leg H03 NOT-RUN "hosted Role 2a loop: only the local reference loop exists (no hosted agent loop was built)"
leg H04 NOT-RUN "broker KEK custody: owner credential operation (OD-24-09); never automated"
leg H05 NOT-RUN "Oz on v0.2.4: Oz stays on v0.2.3 until Studio v0.2.4 is published; Oz is untouched"

{
  if [ "$FAILED" = 1 ]; then
    echo "v0.2.4 hosted acceptance: FAILED (see legs above)"
  elif [ "$INCOMPLETE" = 1 ]; then
    echo "v0.2.4 hosted acceptance: INCOMPLETE (executed legs passed; NOT RUN legs remain)"
  else
    echo "v0.2.4 hosted acceptance: COMPLETE"
  fi
  echo "transcript: $LOG"
} | tee -a "$LOG"

[ "$FAILED" = 0 ] && [ "$INCOMPLETE" = 0 ]
