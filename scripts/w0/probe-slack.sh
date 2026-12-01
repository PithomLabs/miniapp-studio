#!/usr/bin/env bash
# W0 Slack probe (READ-ONLY). Verifies auth + list shapes against the
# Slack Web API and writes redacted evidence. It never posts: message
# posting belongs to a separately authorized integration test.
# Env: W0_SLACK_TOKEN_FILE (required, 0600 bot token file),
# W0_TIMEOUT_SECS (default 60), W0_EVIDENCE_DIR.
set -uo pipefail
HERE="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)"
# shellcheck source=lib.sh
. "$HERE/lib.sh"

w0_need curl jq python3
TOKFILE="${W0_SLACK_TOKEN_FILE:-}"
w0_secret_file "$TOKFILE" "slack token file" >/dev/null
TOKEN="$(cat "$TOKFILE")"
[ -n "$TOKEN" ] || {
  w0_err "slack token file is empty: $TOKFILE"
  exit 2
}

WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT

# api PATH OUTFILE — GET, prints "<status> <ms>".
api() {
  _start=$(w0_millis)
  _code="$(curl -sS --max-time 20 -o "$2" -w '%{http_code}' \
    -H "Authorization: Bearer $TOKEN" "https://slack.com/api/$1" 2>/dev/null)"
  [ -n "$_code" ] || _code="000"
  _ms=$(( $(w0_millis) - _start ))
  printf '%s %s\n' "$_code" "$_ms"
}

AUTH_INFO="$(api "auth.test" "$WORK/auth.json")"
LIST_INFO="$(api "conversations.list?types=public_channel,private_channel&limit=50&exclude_archived=true" "$WORK/list.json")"
export AUTH_INFO LIST_INFO WORK

if ! python3 - >"$WORK/result.json" <<'EOF'
import hashlib, json, os
work = os.environ["WORK"]
def handle(s):
    return hashlib.sha256(str(s).encode()).hexdigest()[:12]
def parts(s):
    p = s.split()
    return (int(p[0]) if p and p[0].isdigit() else 0,
            int(p[1]) if len(p) > 1 and p[1].isdigit() else 0)
def load(n):
    try:
        with open(os.path.join(work, n)) as f: return json.load(f)
    except Exception: return {}
a, l = load("auth.json"), load("list.json")
astatus, ams = parts(os.environ["AUTH_INFO"])
lstatus, lms = parts(os.environ["LIST_INFO"])
channels = l.get("channels") or []
print(json.dumps({
  "auth_test": {"http_status": astatus, "ms": ams, "ok": a.get("ok"),
                "team_handle": handle(a.get("team_id", "")) if a.get("team_id") else None,
                "user_handle": handle(a.get("user_id", "")) if a.get("user_id") else None,
                "error": a.get("error")},
  "conversations_list": {"http_status": lstatus, "ms": lms, "ok": l.get("ok"),
                "count": len(channels),
                "sample": [{"id_handle": handle(c.get("id", "")), "name_hash": handle(c.get("name", "")),
                            "private": bool(c.get("is_private"))} for c in channels[:10]],
                "error": l.get("error")},
}))
EOF
then
  w0_err "could not shape slack evidence (transcript redacted on purpose)"
  exit 1
fi

w0_json_validate "$WORK/result.json" "slack evidence shaping"
ENVF="$WORK/envelope.json"
w0_envelope "slack" "$WORK/result.json" >"$ENVF"
w0_write_evidence "slack" "$ENVF"
