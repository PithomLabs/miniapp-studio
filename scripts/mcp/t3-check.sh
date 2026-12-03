#!/usr/bin/env bash
# T3 check: verify the real opencode client connects to the Studio MCP
# server over stdio (handshake-level, no model spend). Fails loudly
# unless "connected" appears for the studio server.
set -uo pipefail
HERE="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)"
# shellcheck source=lib.sh
. "$HERE/lib.sh"

mcp_need opencode python3

WORK="$(mcp_work)"
[ -d "$WORK/project" ] || { mcp_err "no T3 scratch (run task mcp:t3:setup first)"; exit 2; }
[ -f "$WORK/.secrets" ] || { mcp_err "secrets sidecar missing; refusing unredacted run"; exit 4; }

LOG="$(mcp_next_log t3-check)"
mcp_log_header "$LOG" "task mcp:t3:check"
if ! (cd "$WORK/project" && timeout "${MCP_T3_TIMEOUT:-120}" opencode mcp list 2>&1 | mcp_redact "$WORK/.secrets" | tee -a "$LOG" | grep -qi "studio.*connected"); then
  mcp_err "studio server not connected (see $LOG)"
  exit 1
fi
printf '%s\n' "$LOG"
