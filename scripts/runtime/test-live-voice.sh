#!/usr/bin/env bash
# test-live-voice.sh — owner-terminal live voice gate (ADR-0024 voice).
# One-time per-provider bind (standing order): each voice key is entered
# once, then reused silently from its own 0600 file
# ($HOME/.config/miniapp-studio/agent-live-{deepgram,elevenlabs}.key),
# separate from the model bind. Provider + voice/model config are visible
# prompts that persist as next run's defaults. Env wins when already
# present; FORCE=1 re-prompts everything (rotation);
# runtime:test:live:forget wipes state. Stored keys load on interactive
# terminals only — non-interactive runs use env alone, so automation can
# never spend. Without a provider's key its legs skip loudly (NOT RUN,
# never PASS). Cross-provider legs need both keys. No `set -x` anywhere
# near secrets. Exit code = test exit.
set -uo pipefail
HERE="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)"
ROOT="$(CDPATH= cd -- "$HERE/../.." && pwd)"
# shellcheck disable=SC1091
. "$HERE/live-secrets.sh"
EVDIR="$ROOT/plans/evidence/agent-runtime"
mkdir -p "$EVDIR"
N=1
while [ -e "$EVDIR/live-voice-v$N.log" ]; do N=$((N+1)); done
LOG="$EVDIR/live-voice-v$N.log"
{
  echo "== live-voice-v$N =="
  echo "date: $(date -u +%Y-%m-%dT%H:%M:%SZ)"
  echo "sha: $(git -C "$ROOT" rev-parse HEAD 2>/dev/null || echo unknown)"
  echo "cmd: go test -tags live ./voice/ -run TestLive -count=1 -v (dir: runtime)"
  echo "keys: per-provider 0600 binds under ~/.config/miniapp-studio; env wins; FORCE=1 rotates"
} > "$LOG"
if [ -t 0 ]; then
  live_load_config
  printf 'Providers: deepgram elevenlabs (cross-provider legs run when both keys are present).\n' >&2
  printf 'VOICE_PROVIDER [%s]: ' "${VOICE_PROVIDER:-deepgram}" >&2
  IFS= read -r _prov < /dev/tty || true
  printf '\n' >&2
  if [ -n "${_prov:-}" ]; then VOICE_PROVIDER="$_prov"; else VOICE_PROVIDER="${VOICE_PROVIDER:-deepgram}"; fi
  export VOICE_PROVIDER
  # Display-only hints; Go consts are authoritative for behavior.
  if [ "$VOICE_PROVIDER" = "elevenlabs" ]; then _dstt="scribe_v2"; _dtts="eleven_multilingual_v2"; else _dstt="nova-3"; _dtts="aura-asteria-en"; fi
  _show_stt="${VOICE_STT_MODEL:-$_dstt}"
  printf 'VOICE_STT_MODEL [%s]: ' "$_show_stt" >&2
  IFS= read -r _stt < /dev/tty || true
  printf '\n' >&2
  if [ -n "${_stt:-}" ]; then VOICE_STT_MODEL="$_stt"; fi
  export VOICE_STT_MODEL="${VOICE_STT_MODEL:-}"
  _show_tts="${VOICE_TTS_MODEL:-$_dtts}"
  printf 'VOICE_TTS_MODEL [%s]: ' "$_show_tts" >&2
  IFS= read -r _tts < /dev/tty || true
  printf '\n' >&2
  if [ -n "${_tts:-}" ]; then VOICE_TTS_MODEL="$_tts"; fi
  export VOICE_TTS_MODEL="${VOICE_TTS_MODEL:-}"
  if [ "$VOICE_PROVIDER" = "elevenlabs" ]; then
    printf 'ELEVENLABS_VOICE_ID (voice id; empty = premade default, free-tier OK) [%s]: ' "${ELEVENLABS_VOICE_ID:-}" >&2
    IFS= read -r _vid < /dev/tty || true
    printf '\n' >&2
    if [ -n "${_vid:-}" ]; then ELEVENLABS_VOICE_ID="$_vid"; fi
    export ELEVENLABS_VOICE_ID="${ELEVENLABS_VOICE_ID:-}"
    live_save_config "VOICE_PROVIDER=$VOICE_PROVIDER" "VOICE_STT_MODEL=$VOICE_STT_MODEL" "VOICE_TTS_MODEL=$VOICE_TTS_MODEL" "ELEVENLABS_VOICE_ID=$ELEVENLABS_VOICE_ID"
  else
    live_save_config "VOICE_PROVIDER=$VOICE_PROVIDER" "VOICE_STT_MODEL=$VOICE_STT_MODEL" "VOICE_TTS_MODEL=$VOICE_TTS_MODEL"
  fi
  unset _prov _stt _tts _vid _dstt _dtts _show_stt _show_tts || true
fi
# Credential entry: env wins when present; bound keys always load silently
# (cross legs use both without asking). Only the selected provider's key
# prompts when still missing. Never echoed, never logged.
if [ -z "${DEEPGRAM_API_KEY:-}" ]; then
  live_key_load DEEPGRAM_API_KEY deepgram
fi
if [ -z "${ELEVENLABS_API_KEY:-}" ]; then
  live_key_load ELEVENLABS_API_KEY elevenlabs
fi
if [ "${VOICE_PROVIDER:-deepgram}" = "elevenlabs" ]; then
  if [ -z "${ELEVENLABS_API_KEY:-}" ]; then
    live_key ELEVENLABS_API_KEY elevenlabs "ELEVENLABS_API_KEY"
  fi
elif [ -z "${DEEPGRAM_API_KEY:-}" ]; then
  live_key DEEPGRAM_API_KEY deepgram "DEEPGRAM_API_KEY"
fi
set +e
(cd "$ROOT/runtime" && go test -tags live ./voice/ -run 'TestLive' -count=1 -v) >> "$LOG" 2>&1
EXIT=$?
set -e
unset DEEPGRAM_API_KEY ELEVENLABS_API_KEY || true
echo "exit: $EXIT" >> "$LOG"
# Leak scan on captured output: key shapes and key-assignment echoes with
# values. A hit deletes the artifact and fails loudly.
if grep -qE 'sk-[A-Za-z0-9]{8,}|(DEEPGRAM|ELEVENLABS|MODEL)[_A-Z]*KEY["'"'"']?[[:space:]]*[:=][[:space:]]*["'"'"']?[A-Za-z0-9_./+-]{8,}' "$LOG"; then
  rm -f "$LOG"
  echo "test-live-voice: REFUSED — suspected secret in output; artifact deleted" >&2
  exit 2
fi
echo "transcript: $LOG (exit $EXIT)"
exit "$EXIT"
