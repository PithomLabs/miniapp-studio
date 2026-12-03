#!/usr/bin/env bash
# T3-agent check: verify the real opencode client connects to BOTH
# Studio MCP servers (owner + worker) over stdio (handshake-level, no
# model spend). Evidence lands in wu-mcp2.
set -uo pipefail
HERE="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)"
# shellcheck source=lib.sh
. "$HERE/lib.sh"

mcp_need opencode python3 timeout

WORK="$(mcp_work)"
[ -d "$WORK/project" ] || { mcp_err "no T3 scratch (run task mcp:t3-agent:setup first)"; exit 2; }
[ -f "$WORK/.secrets" ] || { mcp_err "secrets sidecar missing; refusing unredacted run"; exit 4; }

ROOT="$(mcp_repo_root)" || exit 2
export MCP_EVIDENCE_DIR="$ROOT/plans/evidence/wu-mcp2"
LOG="$(mcp_next_log t3-agent-check)"
mcp_log_header "$LOG" "task mcp:t3-agent:check"
(cd "$WORK/project" && timeout "${MCP_T3_TIMEOUT:-120}" opencode mcp list 2>&1 | mcp_redact "$WORK/.secrets" | tee -a "$LOG") || true
for _srv in studio-owner studio-worker; do
  if ! grep -qi "$_srv.*connected" "$LOG"; then
    mcp_err "$_srv not connected (see $LOG)"
    exit 1
  fi
done
printf '%s\n' "$LOG"
