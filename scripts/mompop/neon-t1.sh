#!/usr/bin/env bash
# neon-t1.sh — R3-NEON T1 live leg (owner terminal).
# Derives TEST_DATABASE_URL + NEON_* policy from the dev:bind files
# ($HOME/.config/miniapp-studio/dev-neon.json + dev.dsn); versioned transcript.
set -u
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
# shellcheck source=neon-lib.sh
. "$ROOT/scripts/mompop/neon-lib.sh"

METADATA="${DEV_METADATA_FILE:-$HOME/.config/miniapp-studio/dev-neon.json}"
DEV_DSN_FILE="${DEV_DSN_FILE:-$HOME/.config/miniapp-studio/dev.dsn}"
[ -f "$METADATA" ] || { neon_err "missing $METADATA (run task dev:bind first)"; exit 2; }
DSN="$(neon_read_dsn "$DEV_DSN_FILE")" || { neon_err "run task dev:bind first"; exit 2; }
eval "$(python3 - "$METADATA" <<'EOF'
import json, shlex, sys
d = json.load(open(sys.argv[1]))
for k in ("project_id", "branch_id", "endpoint_hosts", "branch_name"):
    if k not in d:
        print("echo missing-key-%s >&2; exit 2" % k, file=sys.stderr); sys.exit(2)
print("export NEON_PROJECT_ID=%s" % shlex.quote(d["project_id"]))
print("export NEON_BRANCH_ID=%s" % shlex.quote(d["branch_id"]))
print("export NEON_ENDPOINT_HOSTS=%s" % shlex.quote(",".join(d["endpoint_hosts"])))
print("export NEON_BRANCH_NAME=%s" % shlex.quote(d["branch_name"]))
print("export NEON_PROJECT_NAME=%s" % shlex.quote(d.get("project_name", "")))
print("export NEON_PARENT_BRANCH=%s" % shlex.quote(d.get("parent_branch", "")))
print("export NEON_BRANCH_PROTECTED=%s" % ("true" if d.get("protected") else "false"))
EOF
)" || exit 2
EVDIR="$ROOT/plans/evidence/v0-impl"
mkdir -p "$EVDIR"
LOG="$(neon_next_log "$EVDIR" sb5-r3-t1)"
{
  echo "== R3-NEON T1 live leg =="
  echo "date: $(date -u +%Y%m%dT%H%M%SZ)"
  neon_describe_dsn "$DSN"
  echo "policy: project=$NEON_PROJECT_ID branch=$NEON_BRANCH_ID hosts=$NEON_ENDPOINT_HOSTS"
  echo "cmd: go test ./durable/ ./river/ ./approvals/ ./evidence/ -race -count=1 -v (in $ROOT/t1)"
} >"$LOG"
cd "$ROOT/t1" || exit 1
TEST_DATABASE_URL="$DSN" go test ./durable/ ./river/ ./approvals/ ./evidence/ -race -count=1 -v >>"$LOG" 2>&1
code=$?
neon_leak_check "$LOG" "$DSN" || exit 4
echo "transcript: $LOG (exit $code)"
exit "$code"
