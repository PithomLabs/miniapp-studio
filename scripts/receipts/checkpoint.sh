#!/usr/bin/env bash
# scripts/receipts/checkpoint.sh - zero-CLI operator surface for the
# receipts hash chain and external signed checkpoints (OD-24-02).
#
#   checkpoint.sh keygen      generate the ed25519 seed (0600, refuses overwrite)
#   checkpoint.sh checkpoint  verify the tenant chain read-only, sign its tip
#   checkpoint.sh verify      verify the artifact signature; with a DSN also
#                             prove the checkpoint is an intact chain ancestor
#
# Every leg self-captures a versioned transcript under
# plans/evidence/v0-2-4/receipts-chain/ (EVIDENCE_DIR overridable), appends all
# output, leak-checks the DSN, and prints the transcript path last. Secrets
# (seed, DSN) are never printed; a transcript containing the DSN is deleted.
#
# Environment (Taskfile passes task vars here; optional unless noted):
#   SEED_FILE, PUB_FILE       keygen paths (defaults under ~/.config/miniapp-studio)
#   TENANT                    checkpoint tenant (required for checkpoint)
#   KEY_FILE, KEY_ID, OUT     checkpoint inputs (KEY_FILE defaults to SEED_FILE;
#                             OUT defaults to a timestamped evidence artifact)
#   ARTIFACT, PUBKEY_FILE     verify inputs (required for verify)
#   STUDIO_OP_DSN / DSN_FILE  database (checkpoint requires one; verify optional)
#   EVIDENCE_DIR              transcript directory override

set -u
set -o pipefail

ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
cd "$ROOT" || exit 1

SUB="${1:-}"
if [ -z "$SUB" ]; then
  echo "usage: $0 keygen|checkpoint|verify" >&2
  exit 2
fi
shift || true

EVIDENCE_DIR="${EVIDENCE_DIR:-plans/evidence/v0-2-4/receipts-chain}"
mkdir -p "$EVIDENCE_DIR" || exit 1

# next_log <dir> <stem>: first free <stem>-vN.log; never overwrites.
next_log() {
  local dir="$1" stem="$2" n=1 p
  while :; do
    p="$dir/${stem}-v${n}.log"
    [ ! -e "$p" ] && { printf '%s\n' "$p"; return 0; }
    n=$((n + 1))
  done
}

LOG="$(next_log "$EVIDENCE_DIR" "receipts-${SUB}")"
HEAD="$(git rev-parse --short HEAD 2>/dev/null || echo unknown)"
{
  echo "== receipts ${SUB} =="
  echo "date: $(date -u +%Y-%m-%dT%H:%M:%SZ)"
  echo "head: ${HEAD}"
  echo "command: scripts/receipts/checkpoint.sh ${SUB}"
  echo
} >"$LOG"

# One Go helper, invoked through the module: no installed binary, no
# hand-assembled path. The helper owns key/DSN secure-file reads.
HELPER=(go run ./receipts/cmd/receipts-checkpoint)

run_body() {
  local dsn_args=()
  [ -n "${DSN_FILE:-}" ] && dsn_args=(--dsn-file "$DSN_FILE")
  case "$SUB" in
    keygen)
      local seed_file="${SEED_FILE:-$HOME/.config/miniapp-studio/receipts-checkpoint.key}"
      local pub_file="${PUB_FILE:-$seed_file.pub}"
      mkdir -p "$(dirname "$seed_file")" || return 1
      "${HELPER[@]}" keygen --seed-file "$seed_file" --pub-file "$pub_file"
      ;;
    checkpoint)
      local tenant="${TENANT:-}"
      local key_file="${KEY_FILE:-${SEED_FILE:-$HOME/.config/miniapp-studio/receipts-checkpoint.key}}"
      local key_id="${KEY_ID:-receipts-checkpoint-1}"
      local out="${OUT:-}"
      if [ -z "$tenant" ]; then
        echo "checkpoint: TENANT is required" >&2
        return 2
      fi
      if [ -z "$out" ]; then
        out="$EVIDENCE_DIR/checkpoint-${tenant}-$(date -u +%Y%m%dT%H%M%SZ).json"
      fi
      "${HELPER[@]}" checkpoint --tenant "$tenant" --key-file "$key_file" \
        --key-id "$key_id" --out "$out" "${dsn_args[@]}"
      ;;
    verify)
      local artifact="${ARTIFACT:-}" pubkey_file="${PUBKEY_FILE:-}"
      if [ -z "$artifact" ] || [ -z "$pubkey_file" ]; then
        echo "verify: ARTIFACT and PUBKEY_FILE are required" >&2
        return 2
      fi
      "${HELPER[@]}" verify --artifact "$artifact" --pubkey-file "$pubkey_file" "${dsn_args[@]}"
      ;;
    *)
      echo "unknown subcommand: $SUB" >&2
      return 2
      ;;
  esac
}

set +e
run_body 2>&1 | tee -a "$LOG"
CODE=${PIPESTATUS[0]}
set -e
echo "exit: $CODE" >>"$LOG"

# Leak check: a kept transcript must never contain the DSN. Boolean match
# only; the secret is never echoed. STUDIO_OP_DSN is compared directly; a
# DSN_FILE is used as a fixed-string pattern file so its value never enters
# the shell or the transcript.
leak_check() {
  local log="$1"
  if [ -n "${STUDIO_OP_DSN:-}" ] && grep -Fq -- "$STUDIO_OP_DSN" "$log"; then
    return 1
  fi
  if [ -n "${DSN_FILE:-}" ] && [ -r "$DSN_FILE" ] && grep -Fq -f "$DSN_FILE" "$log"; then
    return 1
  fi
  return 0
}

if ! leak_check "$LOG"; then
  rm -f "$LOG"
  echo "leak-check: FAILED (DSN in transcript); transcript deleted" >&2
  exit 4
fi

echo "transcript: $LOG (exit $CODE)"
exit "$CODE"
