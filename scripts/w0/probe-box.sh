#!/usr/bin/env bash
# W0 Box probe driver (read-only). Uploads box-probe-remote.sh into an
# existing Box-enabled sprite via the sprite CLI, captures its JSON,
# and writes redacted evidence. No provisioning, no writes, no spend.
# Env: W0_SPRITE (required, existing sprite), W0_BOX_FOLDER_ID
# (default 0), W0_BOX_FILE_ID (optional; download step skipped
# without), W0_TIMEOUT_SECS (default 180), W0_EVIDENCE_DIR.
set -uo pipefail
HERE="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)"
# shellcheck source=lib.sh
. "$HERE/lib.sh"

w0_need sprite jq python3
w0_need_timeout
SPRITE="${W0_SPRITE:-}"
[ -n "$SPRITE" ] || {
  w0_err "set W0_SPRITE to an existing Box-enabled sprite (dashboard: connector allows this sprite)"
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
# No `!` here: capture the real exit code (124 = timed out).
w0_with_timeout "${W0_TIMEOUT_SECS:-180}" sprite exec -s "$SPRITE" \
  --no-stdin --no-port-forward \
  --env "W0_BOX_FOLDER_ID=${W0_BOX_FOLDER_ID:-0},W0_BOX_FILE_ID=${W0_BOX_FILE_ID:-}" \
  --file "$REMOTE:/tmp/w0-box-probe.sh" \
  -- bash /tmp/w0-box-probe.sh >"$OUT" 2>"$ERROUT"
_code=$?
if [ "$_code" -eq 124 ]; then
  w0_err "sprite exec timed out after ${W0_TIMEOUT_SECS:-180}s"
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
w0_write_evidence "box" "$ENVF"
