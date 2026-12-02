#!/usr/bin/env bash
# W1 hold detach (LIVE: deletes the hold; owner terminal only). Deletes,
# then verifies absence. An already-absent hold is recorded (observed),
# matching the adapter: already-released surfaces for the live proof.
# Exit 0 verified absent, 1 otherwise, 2 usage/env.
# Env: W1_SPRITE (required), W1_HOLD_NAME (default studio-mgmt),
# W1_TIMEOUT_SECS (default 90).
set -uo pipefail
HERE="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)"
# shellcheck source=../w0/lib.sh
. "$HERE/../w0/lib.sh"

w0_need sprite jq python3
w0_need_timeout
SPRITE="${W1_SPRITE:-}"
[ -n "$SPRITE" ] || { w0_err "set W1_SPRITE to the target sprite"; exit 2; }
sprite list >/dev/null 2>&1 || { w0_err "sprite CLI not authenticated or unreachable (run: sprite login)"; exit 2; }
NAME="${W1_HOLD_NAME:-studio-mgmt}"
sx=(sprite exec -s "$SPRITE" --no-stdin --no-port-forward --)

# fetch METHOD URL OUTFILE [DATA] — curl via sprite exec; prints the HTTP
# code. Body and code split on the HOST: curl -o would resolve paths
# inside the sprite, not here.
fetch() {
  _args=(-s -w '\n%{http_code}\n' --unix-socket /.sprite/api.sock)
  if [ "$1" != "GET" ]; then
    _args=("${_args[@]}" -H 'Content-Type: application/json' -X "$1")
  fi
  if [ -n "${4:-}" ]; then
    _args=("${_args[@]}" -d "$4")
  fi
  _resp=""
  _resp="$(w0_with_timeout "${W1_TIMEOUT_SECS:-90}" "${sx[@]}" curl "${_args[@]}" "$2" 2>/dev/null)" || return $?
  printf '%s\n' "$_resp" | sed '$d' >"$3"
  printf '%s\n' "$_resp" | tail -n 1
}

OUT="$(mktemp)"
trap 'rm -f "$OUT" "$OUT.json"' EXIT
_code=0
_del_http="$(fetch DELETE "http://sprite/v1/tasks/$NAME" "$OUT.del")" || _code=$?
if [ "$_code" -ne 0 ]; then
  w0_err "hold detach transport failed (exit $_code)"
  exit 1
fi
_get_http="$(fetch GET "http://sprite/v1/tasks/$NAME" "$OUT")" || _code=$?
if [ "$_code" -ne 0 ]; then
  w0_err "hold detach verify transport failed (exit $_code)"
  exit 1
fi
export DETACH_DEL="$_del_http" DETACH_GET="$_get_http" DETACH_OUT="$OUT"
if ! python3 - >"$OUT.json" <<'EOF'
import json, os
with open(os.environ["DETACH_OUT"]) as f:
    body = f.read()
try:
    data = json.loads(body or "null")
except Exception:
    data = None
if isinstance(data, list):
    rows = data
elif isinstance(data, dict) and isinstance(data.get("tasks"), list):
    rows = data["tasks"]
elif isinstance(data, dict):
    rows = [data]
else:
    rows = []
get = os.environ["DETACH_GET"]
absent = get == "404" or not rows
already = os.environ["DETACH_DEL"] == "404" and absent
print(json.dumps({
    "delete_status": os.environ["DETACH_DEL"],
    "get_status": get,
    "verified_absent": absent,
    "already_absent": already,
}))
EOF
then
  w0_err "could not shape hold-detach evidence"
  exit 1
fi
w0_json_validate "$OUT.json" "hold-detach shaping"
ENVF="$(mktemp)"
w0_envelope "hold-detach" "$OUT.json" >"$ENVF"
w0_write_evidence "hold-detach" "$ENVF"
if ! python3 -c 'import json,sys; sys.exit(0 if json.load(open(sys.argv[1]))["verified_absent"] else 1)' "$OUT.json"; then
  w0_err "hold still visible after detach"
  exit 1
fi
