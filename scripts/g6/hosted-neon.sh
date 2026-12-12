#!/usr/bin/env bash
# G6 hosted Neon acceptance — ONE consolidated owner invocation:
#   task g6:hosted-neon
# Zero-CLI contract (AGENTS_ZERO_CLI.md): the owner selects a
# branch by NUMBER inside `studio dev hosted-neon` (picker over
# the authenticated Neon CLI, reusing dev-bind mechanisms) and
# confirms the displayed identity — no hostname/ID/DSN typing,
# no shell sequences. This script then runs the existing tasks
# (stamp -> db:check -> T2 -> decision1) with env assembled from
# the picker's selection + streamed DSN via the allowlisted
# loader, self-capturing secret-scanned transcripts. Values are
# never printed; no xtrace anywhere near credentials.
set -u
umask 077

ROOT="$(CDPATH= cd -- "$(dirname -- "$0")/../.." && pwd)"
BIND_DIR="${G6_BIND_DIR:-$HOME/.config/miniapp-studio}"
EVDIR="${G6_EVIDENCE_DIR:-$ROOT/plans/evidence/v0-2-0-impl/hosted}"
RC_SOURCE="534732af71ef91af6109c24050e406c36790b837"
RC_MANIFEST_DIGEST="sha256:74bbade63feeb0d565f8e7aaa6e06d2d495a209da2f15e3208e0d0455895064f"

ENVFILE=""
DSNFILE=""
SELFILE=""
cleanup_temps() {
  [ -n "$ENVFILE" ] && rm -f "$ENVFILE"
  [ -n "$DSNFILE" ] && rm -f "$DSNFILE"
  [ -n "$SELFILE" ] && rm -f "$SELFILE"
}
trap cleanup_temps EXIT
trap 'cleanup_temps; exit 130' INT TERM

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

# --- Picker: interactive selection over the authenticated Neon
# CLI (identity + DSN fetched by the studio binary itself; the
# DSN streams to a 0600 temp file and is never printed here).
command -v neon >/dev/null 2>&1 || { echo "hosted-neon: neon CLI not on PATH (owner terminal setup; see runbook)"; exit 2; }
DSNFILE="$(mktemp -u "${TMPDIR:-/tmp}/g6-dsn.XXXXXX")"
SELFILE="$(mktemp -u "${TMPDIR:-/tmp}/g6-selection.XXXXXX")"
echo "== Neon branch selection (choose by number; protected/production branches are ineligible) =="
if ! (cd "$ROOT" && go run ./cmd/studio dev hosted-neon --selection-out "$SELFILE" --dsn-out "$DSNFILE"); then
  echo "hosted-neon: picker aborted (no attestation/selection; nothing stamped or run)"
  exit 3
fi
KERNEL_PG18_TEST_URL="$(cat "$DSNFILE")"
export KERNEL_PG18_TEST_URL
KERNEL_SCRATCH_STAMP="$(python3 -c 'import json,sys; print(json.load(open(sys.argv[1]))["endpoint_hosts"][0])' "$SELFILE")"
export KERNEL_SCRATCH_STAMP
echo "attestation: owner-confirmed selection (typed confirmation inside picker; value not logged)"

# --- Legs (existing tasks only) ---
run_leg "kernel:neon:stamp" "neon-00-stamp" task kernel:neon:stamp
run_leg "kernel:db:check" "neon-01-dbcheck" task kernel:db:check
run_leg "kernel:test:db" "neon-03-kernelt2-rerun" task kernel:test:db

# decision1: allowlisted env assembly from the picker's
# selection record + streamed DSN temp file (0600, sourced
# silently, deleted by trap on every exit path).
ENVFILE="$(mktemp "${TMPDIR:-/tmp}/g6-neon-env.XXXXXX")"
if python3 "$ROOT/scripts/g6/neon-env-loader.py" --metadata "$SELFILE" --dsn "$DSNFILE" --out "$ENVFILE"; then
  set -a
  . "$ENVFILE"
  set +a
  run_leg "live:decision1" "neon-04-decision1" task live:decision1
else
  echo "leg live:decision1: NOT RUN (env loader refused; see names in loader output)"
  FAILURES=$((FAILURES + 1))
fi

if [ "$FAILURES" -ne 0 ]; then
  echo "hosted-neon: completed with $FAILURES failing leg(s) — see transcripts above"
  exit 1
fi
echo "hosted-neon: all legs passed"
