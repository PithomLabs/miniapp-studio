#!/usr/bin/env bash
# T3 doctor: run the exact opencode.json server command with closed
# stdin and a bounded timeout, capturing stderr through redaction.
# A healthy server exits 0 on EOF; a startup failure prints its reason
# and exits non-zero. Diagnoses "Connection closed" without guessing.
set -uo pipefail
HERE="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)"
# shellcheck source=lib.sh
. "$HERE/lib.sh"

mcp_need python3 timeout

WORK="$(mcp_work)"
[ -d "$WORK/project" ] || { mcp_err "no T3 scratch (run task mcp:t3:setup first)"; exit 2; }
[ -f "$WORK/.secrets" ] || { mcp_err "secrets sidecar missing; refusing unredacted run"; exit 4; }
[ -f "$WORK/project/opencode.json" ] || { mcp_err "opencode.json missing (re-run task mcp:t3:setup)"; exit 2; }

LOG="$(mcp_next_log t3-doctor)"
mcp_log_header "$LOG" "task mcp:t3:doctor"

# Extract command array + environment from the project config (paths
# only; values never printed), then execute with stdin closed.
mapfile -t CMD < <(python3 - "$WORK/project/opencode.json" <<'EOF'
import json, sys
cfg = json.load(open(sys.argv[1]))
srv = cfg["mcp"]["studio"]
for a in srv["command"]:
    print(a)
print("---ENV---")
for k, v in srv.get("environment", {}).items():
    print("%s=%s" % (k, v))
EOF
)
[ "${#CMD[@]}" -gt 0 ] || { mcp_err "no server command in opencode.json"; exit 1; }
ARGS=()
ENVSET=()
inenv=0
for a in "${CMD[@]}"; do
  if [ "$a" = "---ENV---" ]; then inenv=1; continue; fi
  if [ "$inenv" = "1" ]; then ENVSET+=("$a"); else ARGS+=("$a"); fi
done
[ -x "${ARGS[0]}" ] || { mcp_err "server binary not executable: ${ARGS[0]}"; exit 1; }
{
  printf 'argv0=%s\n' "${ARGS[0]}"
  printf 'argc=%d\n' "${#ARGS[@]}"
} >>"$LOG"

set +e
env "${ENVSET[@]}" timeout "${MCP_T3_TIMEOUT:-60}" "${ARGS[@]}" </dev/null >>"$LOG" 2>&1
_rc=$?
set -e
# Redact in place: exact secrets + any DSN-shaped string.
python3 - "$WORK/.secrets" "$LOG" <<'EOF'
import re, sys
pats = [l.rstrip("\n") for l in open(sys.argv[1]) if l.strip()]
p = sys.argv[2]
data = open(p).read()
for s in pats:
    data = data.replace(s, "<redacted>")
data = re.sub(r"postgres(ql)?://[^\s\"']+", "<redacted-dsn>", data)
open(p, "w").write(data)
EOF
printf '# exit: %s\n' "$_rc" >>"$LOG"
if [ "$_rc" -eq 0 ]; then
  printf 'server starts cleanly (exit 0 on EOF); see %s\n' "$LOG"
else
  mcp_err "server failed to start (exit $_rc; reason in $LOG)"
  exit 1
fi
printf '%s\n' "$LOG"
