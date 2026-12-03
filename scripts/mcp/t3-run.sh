#!/usr/bin/env bash
# T3 run: one real-client model-driven Studio MCP read (the M2 gate).
# OWNER TERMINAL ONLY — this spends model budget. Bounded by timeout;
# full JSON transcript (redacted) goes to a versioned evidence log.
# If the client blocks on permission approval instead of calling the
# tool, approve once interactively in your own opencode session and
# re-run; the transcript distinguishes both outcomes.
set -uo pipefail
HERE="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)"
# shellcheck source=lib.sh
. "$HERE/lib.sh"

mcp_need opencode python3 timeout

WORK="$(mcp_work)"
[ -d "$WORK/project" ] || { mcp_err "no T3 scratch (run task mcp:t3:setup first)"; exit 2; }
[ -f "$WORK/.secrets" ] || { mcp_err "secrets sidecar missing; refusing unredacted run"; exit 4; }

PROMPT="${MCP_T3_PROMPT:-Use the studio activity_list tool with limit 2 and summarize what it returns.}"
LOG="$(mcp_next_log t3-opencode-run)"
mcp_log_header "$LOG" "task mcp:t3:run"
printf '# prompt: %s\n' "$PROMPT" >>"$LOG"

set +e
(cd "$WORK/project" && timeout "${MCP_T3_TIMEOUT:-300}" opencode run --format json "$PROMPT" 2>&1 | mcp_redact "$WORK/.secrets" >>"$LOG")
_rc=$?
set -e
printf '# exit: %s\n' "$_rc" >>"$LOG"
[ "$_rc" -eq 0 ] || { mcp_err "opencode run failed (exit $_rc; see $LOG)"; exit 1; }
grep -q "activity_list" "$LOG" || { mcp_err "no activity_list tool call in transcript (see $LOG)"; exit 1; }
# opencode renders tool failures as "status":"error" in its event
# envelope (the MCP-level isError flag does not appear verbatim);
# check both shapes so a failed call can never pass silently.
if grep -q '"isError":true' "$LOG" || grep -q '"status":"error"' "$LOG"; then
  mcp_err "tool call errored (see $LOG)"
  exit 1
fi
printf '%s\n' "$LOG"
