#!/usr/bin/env bash
# test-live-voices.sh — owner-terminal ElevenLabs voice list (ADR-0024).
# No spend (GET /v1/voices). Loads the ElevenLabs key from its bind/env
# (no new input), prints name|id|category per voice, and remembers the
# first premade (free-tier-usable) voice id for the live voice gate.
# Self-capturing transcript (AGENTS_ZERO_CLI §4). No `set -x` anywhere
# near secrets. Exit 0 listed, 2 on usage/upstream error.
set -uo pipefail
HERE="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)"
ROOT="$(CDPATH= cd -- "$HERE/../.." && pwd)"
# shellcheck disable=SC1091
. "$HERE/live-secrets.sh"
EVDIR="$ROOT/plans/evidence/agent-runtime"
mkdir -p "$EVDIR"
N=1
while [ -e "$EVDIR/live-voices-v$N.log" ]; do N=$((N+1)); done
LOG="$EVDIR/live-voices-v$N.log"
{
  echo "== live-voices-v$N =="
  echo "date: $(date -u +%Y-%m-%dT%H:%M:%SZ)"
  echo "sha: $(git -C "$ROOT" rev-parse HEAD 2>/dev/null || echo unknown)"
  echo "cmd: GET https://api.elevenlabs.io/v1/voices (key from bind/env)"
} > "$LOG"
if ! command -v curl >/dev/null 2>&1; then
  echo "test-live-voices: REFUSED — curl not found" | tee -a "$LOG" >&2
  exit 2
fi
if [ -z "${ELEVENLABS_API_KEY:-}" ]; then
  live_key ELEVENLABS_API_KEY elevenlabs "ELEVENLABS_API_KEY"
fi
if [ -z "${ELEVENLABS_API_KEY:-}" ]; then
  echo "test-live-voices: REFUSED — no ElevenLabs key (bind it via the live voice gate first)" | tee -a "$LOG" >&2
  exit 2
fi
curl_exit=0
out="$(curl -sS -m 30 -w '\nHTTP:%{http_code}' -H "xi-api-key: $ELEVENLABS_API_KEY" https://api.elevenlabs.io/v1/voices 2>&1)" || curl_exit=$?
unset ELEVENLABS_API_KEY || true
code="$(printf '%s' "$out" | grep ^HTTP: | tail -n 1 | cut -d: -f2)"
body="$(printf '%s' "$out" | grep -v ^HTTP:)"
if [ "$curl_exit" -ne 0 ] || [ "${code:-}" != "200" ]; then
  echo "test-live-voices: upstream error (curl_exit=$curl_exit http=${code:-none}): $(printf '%s' "$body" | head -c 500)" | tee -a "$LOG" >&2
  case "$body" in
    *voices_read*)
      echo "hint: enable the voices_read permission on this API key in the ElevenLabs dashboard (API keys -> key permissions), or skip listing: 'task runtime:test:live:forget:voice' clears the saved voice id and the gate uses the verified premade default" | tee -a "$LOG" >&2
      ;;
  esac
  exit 2
fi
json="$body"
table="$(printf '%s' "$json" | python3 -c '
import json, sys
d = json.load(sys.stdin)
for v in d.get("voices", []):
    print("%s | %s | %s" % (v.get("name", "?"), v.get("voice_id", "?"), v.get("category", "?")))
prem = [v for v in d.get("voices", []) if v.get("category") == "premade"]
if prem:
    print("RECOMMENDED=%s" % prem[0]["voice_id"])
')"
printf '%s\n' "$table" | tee -a "$LOG"
rec="$(printf '%s\n' "$table" | grep ^RECOMMENDED= | head -n 1 | cut -d= -f2)"
if [ -n "${rec:-}" ]; then
  live_save_config "ELEVENLABS_VOICE_ID=$rec"
  echo "remembered ELEVENLABS_VOICE_ID for the live voice gate (premade, free-tier-usable)" | tee -a "$LOG"
else
  echo "no premade voice found; paste one voice id at the live gate prompt" | tee -a "$LOG"
fi
echo "exit: 0" >> "$LOG"
if grep -qE 'sk-[A-Za-z0-9]{8,}|(DEEPGRAM|ELEVENLABS|MODEL)[_A-Z]*KEY["'"'"']?[[:space:]]*[:=][[:space:]]*["'"'"']?[A-Za-z0-9_./+-]{8,}' "$LOG"; then
  rm -f "$LOG"
  echo "test-live-voices: REFUSED — suspected secret in output; artifact deleted" >&2
  exit 2
fi
echo "transcript: $LOG (exit 0)"
exit 0
