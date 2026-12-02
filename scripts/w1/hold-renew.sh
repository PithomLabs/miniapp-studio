#!/usr/bin/env bash
# W1 hold renew (LIVE: delete + recreate cycle; owner terminal only).
# POST re-assertion was proven live to 409 on existing holds, so renewal
# deletes first, recreates, and verifies. Verified requires every leg:
# POST 201 AND DELETE 204 (or 404-when-absent) AND presence after AND a
# non-backwards expiry (ties pass: second-precision timestamps).
# Exit 0 verified renewed, 1 otherwise, 2 usage/env.
# Env: W1_SPRITE (required), W1_HOLD_NAME (default studio-mgmt),
# W1_HOLD_EXPIRY (default 30m), W1_TIMEOUT_SECS (default 90).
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
EXPIRY="${W1_HOLD_EXPIRY:-30m}"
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

BEFORE="$(mktemp)"
AFTER="$(mktemp)"
trap 'rm -f "$BEFORE" "$AFTER" "$BEFORE.post" "$BEFORE.json"' EXIT
_code=0
_before_http="$(fetch GET "http://sprite/v1/tasks/$NAME" "$BEFORE")" || _code=$?
if [ "$_code" -ne 0 ]; then
  w0_err "hold renew read-before transport failed (exit $_code)"
  exit 1
fi
# Delete-before-recreate: a 404 here means no prior hold (fresh path).
_del_http="$(fetch DELETE "http://sprite/v1/tasks/$NAME" "$BEFORE.del")" || _code=$?
if [ "$_code" -ne 0 ]; then
  w0_err "hold renew delete transport failed (exit $_code)"
  exit 1
fi
_post_http="$(fetch POST "http://sprite/v1/tasks" "$BEFORE.post" "{\"name\":\"$NAME\",\"expire\":\"$EXPIRY\"}")" || _code=$?
if [ "$_code" -ne 0 ]; then
  w0_err "hold renew create transport failed (exit $_code)"
  exit 1
fi
_after_http="$(fetch GET "http://sprite/v1/tasks/$NAME" "$AFTER")" || _code=$?
if [ "$_code" -ne 0 ]; then
  w0_err "hold renew read-after transport failed (exit $_code)"
  exit 1
fi
export RENEW_BEFORE="$BEFORE" RENEW_AFTER="$AFTER" RENEW_POST="$_post_http"
export RENEW_DEL="$_del_http" RENEW_BEFORE_HTTP="$_before_http" RENEW_AFTER_HTTP="$_after_http"
if ! python3 - >"$BEFORE.json" <<'EOF'
import json, os
def expiry(path):
    try:
        with open(path) as f:
            data = json.load(f)
    except Exception:
        return None
    if isinstance(data, list):
        rows = data
    elif isinstance(data, dict) and isinstance(data.get("tasks"), list):
        rows = data["tasks"]
    elif isinstance(data, dict):
        rows = [data]
    else:
        rows = []
    if len(rows) != 1 or not isinstance(rows[0], dict):
        return None
    return rows[0].get("expires_at") or rows[0].get("expire")
before = expiry(os.environ["RENEW_BEFORE"])
after = expiry(os.environ["RENEW_AFTER"])
fresh = before is None
post = os.environ["RENEW_POST"]
delete = os.environ["RENEW_DEL"]
# Verified renewal requires every leg: a real delete (204, or 404 only when
# nothing existed), a real create (201 — a 409 means the old hold survived
# and no refresh happened), presence after, and a non-backwards expiry.
# Ties pass (second-precision timestamps on a genuine cycle).
post_ok = (post == "201")
delete_ok = (delete == "204") or (delete == "404" and fresh)
present = after is not None
advanced_or_tie = fresh or (after >= before)
verified = post_ok and delete_ok and present and advanced_or_tie
print(json.dumps({
    "post_status": post,
    "delete_status": delete,
    "before_http": os.environ["RENEW_BEFORE_HTTP"],
    "after_http": os.environ["RENEW_AFTER_HTTP"],
    "before_expiry": before,
    "after_expiry": after,
    "present": present,
    "advanced": bool(before and after and after > before),
    "verified_renewed": verified,
}))
EOF
then
  w0_err "could not shape hold-renew evidence"
  exit 1
fi
w0_json_validate "$BEFORE.json" "hold-renew shaping"
ENVF="$(mktemp)"
w0_envelope "hold-renew" "$BEFORE.json" >"$ENVF"
w0_write_evidence "hold-renew" "$ENVF"
if ! python3 -c 'import json,sys; sys.exit(0 if json.load(open(sys.argv[1]))["verified_renewed"] else 1)' "$BEFORE.json"; then
  w0_err "hold was not renewed"
  exit 1
fi
