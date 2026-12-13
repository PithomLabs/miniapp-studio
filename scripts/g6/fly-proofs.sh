#!/usr/bin/env bash
# G6 Fly proofs — ONE owner invocation: task g6:fly-proofs
# Zero-CLI contract: TWO bind files from one-time
# `task dev:fly-bind` — fly-token (`fly tokens create org`
# output -> od5prove app creation) and sprites-token
# (`fly tokens create sprites` output -> sprite-smoke) —
# loaded in-shell here, never printed, never on argv.
# Legs: od5prove (Machines wire contract ->
# live-proof.json on total success) then sprite-smoke (TTY +
# typed-phrase ceremony by design — stdout tee'd so the prompt
# is visible; stdin stays the owner's terminal). Independent
# tally: each leg verdict retained even if the other fails.
set -u
umask 077

ROOT="$(CDPATH= cd -- "$(dirname -- "$0")/../.." && pwd)"
BIND_DIR="${G6_BIND_DIR:-$HOME/.config/miniapp-studio}"
EVDIR="${G6_EVIDENCE_DIR:-$ROOT/plans/evidence/v0-2-0-impl/hosted}"
TOKEN_FILE="$BIND_DIR/fly-token"
SPRITES_TOKEN_FILE="$BIND_DIR/sprites-token"
IDENTITY_FILE="$BIND_DIR/fly-identity.json"

mkdir -p "$EVDIR"

alloc_log() {
  local stem="$1" n=1 p
  while :; do
    p="$EVDIR/${stem}-v${n}.log"
    [ ! -e "$p" ] && { printf '%s' "$p"; return; }
    n=$((n + 1))
  done
}

header() {
  {
    echo "leg: $2"
    echo "date: $(date -u +%Y-%m-%dT%H:%M:%SZ)"
    echo "head: $(git -C "$ROOT" rev-parse HEAD 2>/dev/null || echo unknown)"
  } >> "$1"
}

# Value-compare leak scan: regex sweep + exact token comparison
# (values never printed). $1 log, rest = secret values.
leak_scan() {
  local f="$1"; shift
  if grep -Eiq 'postgres://[^[:space:]]+:[^@[:space:]]+@|password=|BEGIN [A-Z ]*PRIVATE KEY|ghp_[A-Za-z0-9]{20,}|sk-[A-Za-z0-9]{20,}|FlyV1 |fo1_' "$f"; then
    return 1
  fi
  local v
  for v in "$@"; do
    if [ -n "$v" ] && grep -Fq -- "$v" "$f"; then
      return 1
    fi
  done
  return 0
}

FAILURES=0

# --- Preflight: BOTH bind files (one-time task dev:fly-bind) ---
for f in "$TOKEN_FILE" "$SPRITES_TOKEN_FILE" "$IDENTITY_FILE"; do
  [ -f "$f" ] || { echo "fly-proofs: missing $f — run 'task dev:fly-bind' once first"; exit 2; }
done
FLY_API_TOKEN="$(cat "$TOKEN_FILE")"
export FLY_API_TOKEN
SPRITES_TOKEN="$(cat "$SPRITES_TOKEN_FILE")"
FLY_ORG="$(python3 -c 'import json,sys; print(json.load(open(sys.argv[1]))["org"])' "$IDENTITY_FILE")"
export FLY_ORG
echo "fly-proofs: binds loaded (org=$FLY_ORG, token values not shown)"

# --- Leg 1: od5prove (Machines wire contract; Fly API token) ---
log="$(alloc_log "fly-01-od5prove")"
header "$log" "live:od5:prove"
echo "command: go run ./cmd/od5prove (env from fly-bind; values not shown)" >> "$log"
(cd "$ROOT" && go run ./cmd/od5prove) >> "$log" 2>&1
code=$?
if ! leak_scan "$log" "$FLY_API_TOKEN" "$SPRITES_TOKEN"; then
  rm -f "$log"
  echo "leg live:od5:prove: LEAK-SCAN FAILED (transcript deleted, exit 9)"
  FAILURES=$((FAILURES + 1))
else
  echo "leg live:od5:prove: exit=$code transcript=$log"
  [ "$code" -ne 0 ] && FAILURES=$((FAILURES + 1))
fi

# --- Leg 2: sprite-smoke (Sprites token; TTY ceremony) ---
export STUDIO_SPRITES_TOKEN_FILE="$SPRITES_TOKEN_FILE"
log="$(alloc_log "fly-02-spritesmoke")"
header "$log" "dev:sprite-smoke"
echo "command: go run ./cmd/studio dev sprite-smoke (token from fly-bind sprites file; TTY ceremony on stdin)" >> "$log"
echo "sprite-smoke: when prompted, type the exact phrase shown (provision live sprite <name>):"
(cd "$ROOT" && go run ./cmd/studio dev sprite-smoke) 2>&1 | tee -a "$log"
code=${PIPESTATUS[0]}
if ! leak_scan "$log" "$FLY_API_TOKEN" "$SPRITES_TOKEN"; then
  rm -f "$log"
  echo "leg dev:sprite-smoke: LEAK-SCAN FAILED (transcript deleted, exit 9)"
  FAILURES=$((FAILURES + 1))
else
  echo "leg dev:sprite-smoke: exit=$code transcript=$log"
  [ "$code" -ne 0 ] && FAILURES=$((FAILURES + 1))
fi

if [ "$FAILURES" -ne 0 ]; then
  echo "fly-proofs: completed with $FAILURES failing leg(s)"
  exit 1
fi
echo "fly-proofs: all legs passed"
