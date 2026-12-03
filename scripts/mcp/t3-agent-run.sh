#!/usr/bin/env bash
# T3-agent run (M3): the real-client bidirectional agent cycle.
# OWNER TERMINAL ONLY — this spends model budget (seven bounded runs).
# Choreography (each step verified before the next starts):
#   O0 owner:  conversation_create + build_create (seed B1; the worker
#              must only ever claim Studio-created work)
#   W1 worker: claim + progress            -> adopt claimed build as B1
#   O1 owner:  cancel B1                   -> expect cancelled
#   W2 worker: heartbeat (sees cancel) + ack -> expect acknowledged
#   O2 owner:  conversation_create + build_create -> seed fresh build
#   W3 worker: claim + submit completed    -> adopt claimed build as B2
#   O3 owner:  build_status B2             -> expect succeeded
# Adoption rule: each worker step adopts the build it actually claimed
# (parsed from its own section), which equals the fresh seed on a clean
# database and heals over orphans left by failed runs. The usage line
# always names the builds actually tested.
# Model: MCP_T3_MODEL (provider/model for opencode -m); unset means the
# client's configured default — set it to the cheapest configured
# model. Per-run timeout MCP_T3_TIMEOUT (default 300). One redacted
# evidence log; usage/cost lines recorded when the transcript has them.
# If a run blocks on permission approval instead of calling tools,
# approve once interactively in your own opencode session and re-run.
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
LOG="$(mcp_next_log t3-agent-run)"
mcp_log_header "$LOG" "task mcp:t3-agent:run"
[ -n "${MCP_T3_MODEL:-}" ] && printf '# model: %s\n' "$MCP_T3_MODEL" >>"$LOG"

MODEL_ARGS=""
[ -n "${MCP_T3_MODEL:-}" ] && MODEL_ARGS="-m $MCP_T3_MODEL"

# agent_run STEP PROMPT — one bounded model run, transcript redacted
# into the evidence log. Fails fast on timeout/error envelope.
agent_run() {
  _step="$1"; _prompt="$2"
  printf '\n# --- step %s ---\n' "$_step" >>"$LOG"
  printf '# prompt: %s\n' "$_prompt" >>"$LOG"
  set +e
  # shellcheck disable=SC2086
  (cd "$WORK/project" && timeout "${MCP_T3_TIMEOUT:-300}" opencode run --format json $MODEL_ARGS "$_prompt" 2>&1 | mcp_redact "$WORK/.secrets" >>"$LOG")
  _rc=$?
  set -e
  printf '# exit: %s\n' "$_rc" >>"$LOG"
  [ "$_rc" -eq 0 ] || { mcp_err "step $_step: opencode run failed (exit $_rc; see $LOG)"; exit 1; }
  if grep -q '"isError":true' "$LOG" || grep -q '"status":"error"' "$LOG"; then
    mcp_err "step $_step: tool call errored (see $LOG)"
    exit 1
  fi
}

# agent_grep STEP PATTERN — the step's tool evidence must be present.
agent_grep() {
  if ! grep -q "$2" "$LOG"; then
    mcp_err "step $1: missing evidence /$2/ (see $LOG)"
    exit 1
  fi
}

# agent_json_in STEP TOOL FIELD — extract FIELD from the LAST completed
# TOOL call result within one step section. Step-scoped so repeated steps
# cannot misbind a parse. Parses real JSON (never regex over the raw
# transcript), so backslash-escaped tool outputs decode correctly by
# construction. Fails loudly unless a completed call carries the field.
agent_json_in() {
  python3 - "$LOG" "$1" "$2" "$3" <<'EOF'
import json, sys
log = open(sys.argv[1]).read()
step, tool, field = sys.argv[2], sys.argv[3], sys.argv[4]
mark = '# --- step ' + step + ' ---'
i = log.find(mark)
sec = log[i:] if i >= 0 else ""
nxt = sec.find('# --- step ', len(mark))
if nxt > 0:
    sec = sec[:nxt]
found = None
for line in sec.splitlines():
    line = line.strip()
    if not line.startswith('{'):
        continue
    try:
        doc = json.loads(line)
    except ValueError:
        continue
    part = doc.get('part', {})
    if part.get('type') != 'tool' or part.get('tool') != tool:
        continue
    st = part.get('state', {})
    if st.get('status') != 'completed':
        continue
    try:
        payload = json.loads(st.get('output', ''))
    except ValueError:
        continue
    if isinstance(payload, dict) and field in payload:
        found = payload[field]
if found is None:
    sys.exit("mcp: step %s lacks completed %s.%s" % (step, tool, field))
print(found)
EOF
}

agent_run "O0" "Call the studio-owner conversation_create tool with title 'mcp2-t3-seed', then call the studio-owner build_create tool with the returned conversation_id. Print both results verbatim. Call only these tools."
agent_grep "O0" "conversation_create"
agent_grep "O0" "build_create"
SEED1="$(agent_json_in "O0" "studio-owner_build_create" "build_id")" || exit 1

agent_run "W1" "Call the studio-worker agent_claim_next tool with no arguments. If assigned is true, call the studio-worker agent_report_progress tool with the returned build_id, generation, and body 't3 starting'. Print the claim JSON verbatim at the end. Call only these tools."
agent_grep "W1" "agent_claim_next"
agent_grep "W1" "assignment_digest"
B1="$(agent_json_in "W1" "studio-worker_agent_claim_next" "build_id")" || exit 1
G1="$(agent_json_in "W1" "studio-worker_agent_claim_next" "generation")" || exit 1
if [ "$B1" != "$SEED1" ]; then
  printf '# note: W1 adopted pre-existing build %s instead of fresh seed %s (orphan from a failed run; continuing with the build actually claimed)\n' "$B1" "$SEED1" >>"$LOG"
fi

agent_run "O1" "Call the studio-owner build_cancel tool with build_id $B1. Print the result. Call only this tool."
agent_grep "O1" "build_cancel"
agent_grep "O1" "cancelled"

agent_run "W2" "Call the studio-worker agent_heartbeat tool with build_id $B1 and generation $G1. If cancel is true, call the studio-worker agent_ack_cancel tool with build_id $B1. Print both results. Call only these tools."
agent_grep "W2" "agent_heartbeat"
agent_grep "W2" "acknowledged"

agent_run "O2" "Call the studio-owner conversation_create tool with title 'mcp2-t3-live', then call the studio-owner build_create tool with the returned conversation_id. Print both results verbatim. Call only these tools."
agent_grep "O2" "conversation_create"
agent_grep "O2" "build_create"
SEED2="$(agent_json_in "O2" "studio-owner_build_create" "build_id")" || exit 1

agent_run "W3" "Call the studio-worker agent_claim_next tool with no arguments. Then call the studio-worker agent_submit_result tool with the claimed build_id, generation, assignment_digest, outcome 'completed', and summary 't3 live done'. Print the submit result verbatim. Call only these tools."
agent_grep "W3" "agent_submit_result"
agent_grep "W3" "succeeded"
B2="$(agent_json_in "W3" "studio-worker_agent_claim_next" "build_id")" || exit 1
if [ "$B2" != "$SEED2" ]; then
  printf '# note: W3 adopted pre-existing build %s instead of fresh seed %s (orphan from a failed run; continuing with the build actually submitted)\n' "$B2" "$SEED2" >>"$LOG"
fi

agent_run "O3" "Call the studio-owner build_status tool with build_id $B2. Print the result. Call only this tool."
agent_grep "O3" "build_status"
agent_grep "O3" "succeeded"

{
  printf '\n# --- usage ---\n'
  grep -i -o '.\{0,80\}\(usage\|tokens\|cost\).\{0,80\}' "$LOG" | head -n 20 || true
  printf '# build1=%s build2=%s (cancel leg + submit leg complete)\n' "$B1" "$B2"
} >>"$LOG"
printf '%s\n' "$LOG"
