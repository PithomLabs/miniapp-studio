#!/usr/bin/env bash
# test-live.sh — owner-terminal live model gate (ADR-0024).
# One-time per-provider bind (standing order): the model key is entered
# once, then reused silently from its own 0600 file
# ($HOME/.config/miniapp-studio/agent-live-model.key). Non-secret answers
# persist as prompt defaults. Env wins when already present; FORCE=1
# re-prompts everything (rotation); runtime:test:live:forget wipes state.
# Stored keys load on interactive terminals only — non-interactive runs
# use env alone, so automation can never spend. Without a key the live
# legs skip loudly (NOT RUN, never PASS).
# Self-capturing transcript (AGENTS_ZERO_CLI §4): allocates the first free
# versioned log, appends all output, leak-scans before keeping the
# artifact, and prints `transcript: <path> (exit N)` last.
# No `set -x` anywhere near secrets. Exit code = test exit code.
set -uo pipefail
HERE="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)"
ROOT="$(CDPATH= cd -- "$HERE/../.." && pwd)"
# shellcheck disable=SC1091
. "$HERE/live-secrets.sh"
EVDIR="$ROOT/plans/evidence/agent-runtime"
mkdir -p "$EVDIR"
N=1
while [ -e "$EVDIR/live-model-v$N.log" ]; do N=$((N+1)); done
LOG="$EVDIR/live-model-v$N.log"
{
  echo "== live-model-v$N =="
  echo "date: $(date -u +%Y-%m-%dT%H:%M:%SZ)"
  echo "sha: $(git -C "$ROOT" rev-parse HEAD 2>/dev/null || echo unknown)"
  echo "cmd: go test -tags live ./agent/ -run TestLive -count=1 -v (dir: runtime)"
  echo "keys: per-provider 0600 bind under ~/.config/miniapp-studio; env wins; FORCE=1 rotates"
} > "$LOG"
# Provider + config (owner-terminal, not secrets — safe to show).
# Defaults come from the agent provider catalog (single source of truth);
# every value stays overridable. Empty base URL = adapter default.
# Remembered answers persist as next run's defaults.
if [ -t 0 ]; then
  live_load_config
  eval "$(cd "$ROOT/runtime" && go run ./cmd/agent-defaults 2>/dev/null | grep ^NAMES=)" 2>/dev/null || NAMES="openai"
  printf 'Providers: %s (Meta = dev.meta.ai Muse keys).\n' "${NAMES:-openai}" >&2
  printf 'MODEL_PROVIDER [%s]: ' "${MODEL_PROVIDER:-openai}" >&2
  IFS= read -r _prov < /dev/tty || true
  printf '\n' >&2
  if [ -n "${_prov:-}" ]; then MODEL_PROVIDER="$_prov"; fi
  if ! _defs=$(cd "$ROOT/runtime" && go run ./cmd/agent-defaults "${MODEL_PROVIDER:-openai}" 2>/dev/null); then
    _err=$(cd "$ROOT/runtime" && go run ./cmd/agent-defaults "${MODEL_PROVIDER:-openai}" 2>&1 >/dev/null)
    printf 'test-live: %s\n' "$_err" >&2
    exit 2
  fi
  eval "$_defs"
  export MODEL_PROVIDER="$PROVIDER"
  _show_base="${MODEL_BASE_URL:-${DEFAULT_BASE_URL:-<adapter default>}}"
  printf 'MODEL_BASE_URL [%s]: ' "$_show_base" >&2
  IFS= read -r _base < /dev/tty || true
  printf '\n' >&2
  if [ -n "${_base:-}" ]; then MODEL_BASE_URL="$_base"; elif [ -z "${MODEL_BASE_URL:-}" ]; then MODEL_BASE_URL="$DEFAULT_BASE_URL"; fi
  export MODEL_BASE_URL
  _show_model="${MODEL_MODEL:-$DEFAULT_MODEL}"
  printf 'MODEL_MODEL [%s]: ' "$_show_model" >&2
  IFS= read -r _model < /dev/tty || true
  printf '\n' >&2
  if [ -n "${_model:-}" ]; then MODEL_MODEL="$_model"; elif [ -z "${MODEL_MODEL:-}" ]; then MODEL_MODEL="$DEFAULT_MODEL"; fi
  export MODEL_MODEL
  live_save_config "MODEL_PROVIDER=$MODEL_PROVIDER" "MODEL_BASE_URL=$MODEL_BASE_URL" "MODEL_MODEL=$MODEL_MODEL"
  unset _prov _defs _base _model _show_base _show_model PROVIDER DEFAULT_BASE_URL DEFAULT_MODEL || true
fi
# Credential entry: env wins when present; on an interactive terminal the
# key loads from its own 0600 file when bound, else one silent prompt
# binds it. Never echoed, never logged.
if [ -z "${MODEL_API_KEY:-}" ]; then
  live_key MODEL_API_KEY model "MODEL_API_KEY"
fi
set +e
(cd "$ROOT/runtime" && go test -tags live ./agent/ -run 'TestLive' -count=1 -v) >> "$LOG" 2>&1
EXIT=$?
set -e
unset MODEL_API_KEY || true
echo "exit: $EXIT" >> "$LOG"
# Leak scan on captured output: OpenAI secret shapes and key-assignment
# echoes with values. A hit deletes the artifact and fails loudly.
if grep -qE 'sk-[A-Za-z0-9]{8,}|(MODEL|DEEPGRAM|ELEVENLABS)[_A-Z]*KEY["'"'"']?[[:space:]]*[:=][[:space:]]*["'"'"']?[A-Za-z0-9_./+-]{8,}' "$LOG"; then
  rm -f "$LOG"
  echo "test-live: REFUSED — suspected secret in output; artifact deleted" >&2
  exit 2
fi
echo "transcript: $LOG (exit $EXIT)"
exit "$EXIT"
