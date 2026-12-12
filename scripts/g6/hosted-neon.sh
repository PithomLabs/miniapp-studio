#!/usr/bin/env bash
# G6 hosted Neon acceptance — ONE consolidated owner invocation:
#   task g6:hosted-neon
# Zero-CLI contract (AGENTS_ZERO_CLI.md): this script loads the
# owner's EXISTING bind files in-shell (values never printed,
# never logged, never committed), requires the owner's explicit
# typed attestation of the scratch branch host before stamping,
# runs the existing taskfile legs, self-captures versioned
# secret-scanned transcripts, and prints only leg outcomes +
# transcript paths. No xtrace anywhere near credentials.
set -u
umask 077

ROOT="$(CDPATH= cd -- "$(dirname -- "$0")/../.." && pwd)"
BIND_DIR="${G6_BIND_DIR:-$HOME/.config/miniapp-studio}"
K18_FILE="$BIND_DIR/kernel-pg18-neon.dsn"
META_FILE="$BIND_DIR/dev-neon.json"
DEV_DSN_FILE="$BIND_DIR/dev.dsn"
EVDIR="${G6_EVIDENCE_DIR:-$ROOT/plans/evidence/v0-2-0-impl/hosted}"
RC_SOURCE="534732af71ef91af6109c24050e406c36790b837"
RC_MANIFEST_DIGEST="sha256:74bbade63feeb0d565f8e7aaa6e06d2d495a209da2f15e3208e0d0455895064f"

ENVFILE=""
cleanup_env() {
  [ -n "$ENVFILE" ] && rm -f "$ENVFILE"
}
trap cleanup_env EXIT
trap 'cleanup_env; exit 130' INT TERM

mkdir -p "$EVDIR"

alloc_log() { # $1 = stem -> first-free versioned path
  local stem="$1" n=1 p
  while :; do
    p="$EVDIR/${stem}-v${n}.log"
    [ ! -e "$p" ] && { printf '%s' "$p"; return; }
    n=$((n + 1))
  done
}

header() { # $1 log, $2 leg
  {
    echo "leg: $2"
    echo "date: $(date -u +%Y-%m-%dT%H:%M:%SZ)"
    echo "rc_source: $RC_SOURCE"
    echo "rc_manifest_digest: $RC_MANIFEST_DIGEST"
    echo "head: $(git -C "$ROOT" rev-parse HEAD 2>/dev/null || echo unknown)"
  } >> "$1"
}

leak_scan() { # $1 file -> 0 clean, 1 leak (caller deletes artifact)
  ! grep -Eiq 'postgres://[^[:space:]]+:[^@[:space:]]+@|password=|BEGIN [A-Z ]*PRIVATE KEY|ghp_[A-Za-z0-9]{20,}|sk-[A-Za-z0-9]{20,}' "$1"
}

FAILURES=0
run_leg() { # $1 name, $2 stem, rest = command
  local name="$1" stem="$2"; shift 2
  local log; log="$(alloc_log "$stem")"
  header "$log" "$name"
  echo "command: $*" >> "$log"
  "$@" >> "$log" 2>&1
  local code=$?
  if ! leak_scan "$log"; then
    rm -f "$log"
    echo "leg $name: LEAK-SCAN FAILED (transcript deleted, exit 9)"
    FAILURES=$((FAILURES + 1))
    return 9
  fi
  echo "leg $name: exit=$code transcript=$log"
  [ "$code" -ne 0 ] && FAILURES=$((FAILURES + 1))
  return "$code"
}

# --- Presence preflight (names only) ---
missing=0
for f in "$K18_FILE" "$META_FILE" "$DEV_DSN_FILE"; do
  [ -f "$f" ] || { echo "preflight: missing bind file: $(basename "$f")"; missing=1; }
done
[ "$missing" -eq 0 ] || { echo "hosted-neon: preflight failed (bind files missing; see names above)"; exit 2; }

# --- Load kernel DSN in-shell (never printed) + attestation ---
KERNEL_PG18_TEST_URL="$(cat "$K18_FILE")"
export KERNEL_PG18_TEST_URL
BRANCH_HOST="$(printf '%s' "$KERNEL_PG18_TEST_URL" | sed -E 's|.*://[^@]*@||; s|/.*||; s|:.*||')"
if [ -z "$BRANCH_HOST" ]; then
  echo "hosted-neon: could not derive branch host from bind file (refusing)"
  exit 2
fi
printf 'Scratch branch host: %s\n' "$BRANCH_HOST"
printf 'Type the host exactly to attest this is the dedicated kernel-test scratch branch: '
CONFIRM=""
IFS= read -r CONFIRM || { echo "hosted-neon: attestation aborted (EOF/interrupt; nothing stamped)"; exit 3; }
if [ "$CONFIRM" != "$BRANCH_HOST" ]; then
  echo "hosted-neon: attestation mismatch (nothing was stamped or run)"
  exit 3
fi
echo "attestation recorded (typed value not logged)"
export KERNEL_SCRATCH_STAMP="$CONFIRM"

# --- Legs (existing tasks only) ---
run_leg "kernel:neon:stamp" "neon-00-stamp" task kernel:neon:stamp
run_leg "kernel:db:check" "neon-01-dbcheck" task kernel:db:check
run_leg "kernel:test:db" "neon-03-kernelt2-rerun" task kernel:test:db

# decision1: allowlisted env assembly from bind files, sourced
# silently, temp file removed on every exit path (trap above).
ENVFILE="$(mktemp "${TMPDIR:-/tmp}/g6-neon-env.XXXXXX")"
if python3 "$ROOT/scripts/g6/neon-env-loader.py" --metadata "$META_FILE" --dsn "$DEV_DSN_FILE" --out "$ENVFILE"; then
  set -a
  . "$ENVFILE"
  set +a
  run_leg "live:decision1" "neon-04-decision1" task live:decision1
else
  echo "leg live:decision1: NOT RUN (env loader refused; see names above)"
  FAILURES=$((FAILURES + 1))
fi

if [ "$FAILURES" -ne 0 ]; then
  echo "hosted-neon: completed with $FAILURES failing leg(s) — see transcripts above"
  exit 1
fi
echo "hosted-neon: all legs passed"
