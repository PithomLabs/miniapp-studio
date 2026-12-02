#!/usr/bin/env bash
# W2 Box probe driver (read-only). Lists ONE folder page from INSIDE a
# Box-enabled sprite — the sprite-authenticated gateway proxy cannot
# be reached from owner-machine curl by design (credentials stay
# gateway-side; the gateway authenticates sprite callers).
# Env (or plans/w2/.env via: task w2:setup): W2_SPRITE (required,
# existing Box-enabled sprite), W2_BOX_FOLDER_ID (default 0),
# W2_TIMEOUT_SECS (default 180). Evidence: plans/w2/evidence/.
set -uo pipefail
HERE="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)"
# shellcheck source=../w0/lib.sh
. "$HERE/../w0/lib.sh"
# shellcheck disable=SC1091
. "$HERE/env.sh"
w2_load_env

w0_need sprite jq python3
w0_need_timeout
SPRITE="${W2_SPRITE:-}"
[ -n "$SPRITE" ] || {
  w0_err "run 'task w2:setup' first (needs the Box-enabled sprite name)"
  exit 2
}
sprite list >/dev/null 2>&1 || {
  w0_err "sprite CLI not authenticated or unreachable (run: sprite login)"
  exit 2
}
REMOTE="$HERE/box-probe-remote.sh"
[ -f "$REMOTE" ] || {
  w0_err "remote payload missing: $REMOTE"
  exit 2
}

OUT="$(mktemp)"
ERROUT="$(mktemp)"
trap 'rm -f "$OUT" "$ERROUT"' EXIT
w0_with_timeout "${W2_TIMEOUT_SECS:-180}" sprite exec -s "$SPRITE" \
  --no-stdin --no-port-forward \
  --env "W2_BOX_FOLDER_ID=${W2_BOX_FOLDER_ID:-0},SPRITE_NAME=$SPRITE" \
  --file "$REMOTE:/tmp/w2-box-probe.sh" \
  -- bash /tmp/w2-box-probe.sh >"$OUT" 2>"$ERROUT"
_code=$?
if [ "$_code" -eq 124 ]; then
  w0_err "sprite exec timed out after ${W2_TIMEOUT_SECS:-180}s"
  exit 1
fi
if [ "$_code" -ne 0 ]; then
  w0_err "sprite exec failed (exit $_code); check sprite name, login, and Box allow-listing"
  head -n 5 "$ERROUT" | sed 's/^/sprite: /' >&2
  exit 1
fi
w0_json_validate "$OUT" "box remote payload"
MERGED="$(mktemp)"
trap 'rm -f "$OUT" "$ERROUT" "$MERGED"' EXIT
jq --arg sprite "$SPRITE" '. + {sprite: $sprite}' "$OUT" >"$MERGED" || {
  w0_err "could not attach sprite name to result"
  exit 1
}
ENVF="$(mktemp)"
trap 'rm -f "$OUT" "$ERROUT" "$MERGED" "$ENVF"' EXIT
w0_envelope "box" "$MERGED" >"$ENVF"
W0_EVIDENCE_DIR="$HERE/../../plans/w2/evidence" w0_write_evidence "box" "$ENVF"
