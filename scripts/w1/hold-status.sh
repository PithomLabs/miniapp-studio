#!/usr/bin/env bash
# W1 hold status (read-only). Reports hold presence/expiry for one sprite.
# Exit 0 observed (present or absent), 1 could not observe, 2 usage/env.
# Env: W1_SPRITE (required), W1_HOLD_NAME (default studio-mgmt),
# W1_TIMEOUT_SECS (default 90). Evidence honors W0_EVIDENCE_DIR, which
# Taskfile.w1.yml points at plans/w1/evidence.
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
# Array, not a function: timeout(1) execs external commands only.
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
trap 'rm -f "$OUT"' EXIT
_code=0
_http="$(fetch GET "http://sprite/v1/tasks/$NAME" "$OUT")" || _code=$?
if [ "$_code" -eq 124 ]; then
  w0_err "hold status timed out"
  exit 1
fi
if [ "$_code" -ne 0 ]; then
  w0_err "hold status transport failed (exit $_code)"
  exit 1
fi
if [ "$_http" != "200" ] && [ "$_http" != "404" ]; then
  w0_err "hold status unexpected HTTP $_http"
  exit 1
fi
export STATUS_OUT="$OUT" STATUS_HTTP="$_http"
if ! python3 - >"$OUT.json" <<'EOF'
import json, os
http_status = os.environ["STATUS_HTTP"]
try:
    with open(os.environ["STATUS_OUT"]) as f:
        body = f.read()
except Exception:
    body = ""
result = {"http_status": int(http_status)}
if http_status == "404":
    result.update({"observed": True, "present": False, "expires_at": None})
else:
    try:
        data = json.loads(body or "null")
    except Exception:
        data = None
    # Proven shapes: bare list, single object, or {"tasks": [...]}.
    if isinstance(data, list):
        rows = data
    elif isinstance(data, dict) and isinstance(data.get("tasks"), list):
        rows = data["tasks"]
    elif isinstance(data, dict):
        rows = [data]
    else:
        rows = []
    # Responses carry expires_at (requests send expire); both read.
    def expiry(row):
        return row.get("expires_at") or row.get("expire") if isinstance(row, dict) else None
    if not rows:
        result.update({"observed": True, "present": False, "expires_at": None})
    elif len(rows) == 1:
        result.update({"observed": True, "present": True, "expires_at": expiry(rows[0])})
    else:
        result.update({"observed": True, "present": True, "expires_at": None,
                       "rows": len(rows), "note": "multiple holds visible"})
print(json.dumps(result))
EOF
then
  w0_err "could not shape hold-status evidence"
  exit 1
fi
trap 'rm -f "$OUT" "$OUT.json"' EXIT
w0_json_validate "$OUT.json" "hold-status shaping"
ENVF="$(mktemp)"
w0_envelope "hold-status" "$OUT.json" >"$ENVF"
w0_write_evidence "hold-status" "$ENVF"
