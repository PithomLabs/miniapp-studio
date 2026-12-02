#!/bin/sh
# W2 Slack probe: read-only auth check (auth.test) using the owner's
# token file. Owner-terminal only. Evidence redacted (ok/user/team
# only — never the token, never message content).
set -u
# shellcheck disable=SC1091
. ./scripts/w2/env.sh
w2_load_env
: "${W2_SLACK_TOKEN_FILE:?w2: run 'task w2:setup' first (one-time guided setup)}"
OUT="${W0_EVIDENCE_DIR:-./plans/w2/evidence}"
mkdir -p "$OUT"
TS=$(date -u +%Y%m%dT%H%M%SZ)
DEST="$OUT/slack-$TS.json"
TOKEN="$(cat "$W2_SLACK_TOKEN_FILE")"
curl -sS -m 20 -X POST https://slack.com/api/auth.test \
  -H "Authorization: Bearer $TOKEN" \
  | jq '{probe:"slack-auth", ok, user, team, team_id}' > "$DEST" || {
  echo "w2: slack probe failed" >&2
  exit 1
}
if [ "$(jq -r .ok "$DEST")" != "true" ]; then
  echo "w2: slack auth failed (see $DEST)" >&2
  exit 1
fi
echo "$DEST"
