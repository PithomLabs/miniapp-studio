#!/usr/bin/env bash
# dryrun.sh — H0-DESIGN proof: exercises the exact lib.sh helpers and
# machine patterns dispatch.sh uses, with a dummy canary (no real
# credentials) and trivial commands. Fails loud on any deviation.
# Usage: dryrun.sh  (needs fly auth + the runner app; billable seconds)
set -u
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
# shellcheck source=lib.sh
. "$ROOT/scripts/hosted-runner/lib.sh"

APP="${HOSTED_RUNNER_APP:-studio-hosted-runner}"
REGION="${HOSTED_RUNNER_REGION:-iad}"
IMAGE="${HOSTED_RUNNER_IMAGE:-docker.io/library/golang:1.27-bookworm}"
NAME="dryrun-$(date -u +%Y%m%dT%H%M%SZ)-$$"
CANARY="HR_DRYRUN_CANARY"
CANARY_VAL="hello-$(date +%s)"
fails=0
check() { # check <desc> <command...>
  local desc="$1"; shift
  if "$@" >/dev/null 2>&1; then echo "DRYRUN PASS: $desc"; else echo "DRYRUN FAIL: $desc"; fails=$((fails + 1)); fi
}

fly auth whoami >/dev/null 2>&1 || { echo "DRYRUN FAIL: fly auth"; exit 2; }
fly status -a "$APP" >/dev/null 2>&1 || { echo "DRYRUN FAIL: app $APP"; exit 2; }
echo "DRYRUN: preflight ok (app=$APP region=$REGION image=$IMAGE)"

cleanup() {
  hr_secret_remove "$APP" "$CANARY" >/dev/null 2>&1 || true
  if ! hr_machine_gone "$APP" "$NAME"; then
    mid="$(hr_machine_id "$APP" "$NAME" 2>/dev/null || true)"
    if [ -n "$mid" ]; then
      fly machine destroy "$mid" -a "$APP" --force >/dev/null 2>&1 || true
    fi
  fi
}
trap cleanup EXIT INT TERM

# 1. Dummy secret lifecycle (file-fed, never argv).
tmp="$(mktemp)" && chmod 600 "$tmp"
printf '%s=%s\n' "$CANARY" "$CANARY_VAL" >"$tmp"
hr_secret_import "$APP" "$CANARY" "$tmp" || { echo "DRYRUN FAIL: secret import"; exit 1; }
shred -u "$tmp" 2>/dev/null || rm -f "$tmp"
echo "DRYRUN PASS: secret import + verified present"

# 2. Run: toolchain probe + canary echo + exit 7, with exit marker.
if ! fly machine run "$IMAGE" -a "$APP" -r "$REGION" --name "$NAME" \
  --vm-size shared-cpu-1x --vm-memory 512 --restart no \
  -- sh -c 'trap "echo RUNNER_EXITCODE=\$?" EXIT; echo DRYRUN_ALIVE; go version; command -v git; echo CANARY=$HR_DRYRUN_CANARY; exit 7' >/dev/null 2>&1; then
  echo "DRYRUN FAIL: machine launch"
  exit 1
fi
echo "DRYRUN PASS: machine launched"
MID="$(hr_machine_id "$APP" "$NAME")"
[ -n "$MID" ] || { echo "DRYRUN FAIL: machine ID lookup"; exit 1; }
echo "DRYRUN PASS: machine ID $MID"
DIGEST="$(hr_machine_image "$APP" "$MID" 2>/dev/null)"
[ -n "$DIGEST" ] || { echo "DRYRUN FAIL: image digest pick"; exit 1; }
echo "DRYRUN PASS: image digest $DIGEST"
hr_machine_wait "$APP" "$MID" 300 || { echo "DRYRUN FAIL: machine wait"; exit 1; }
echo "DRYRUN PASS: machine reached terminal state"
LOGS="$(hr_machine_logs "$APP" "$MID" 2>/dev/null | sed -r 's/\x1b\[[0-9;]*m//g')"
echo "$LOGS" | grep -q DRYRUN_ALIVE || { echo "DRYRUN FAIL: log capture"; exit 1; }
echo "DRYRUN PASS: log capture"
echo "$LOGS" | grep -q "go version" || { echo "DRYRUN FAIL: no go toolchain"; exit 1; }
echo "$LOGS" | grep -q "bin/git" || { echo "DRYRUN FAIL: no git"; exit 1; }
echo "$LOGS" | grep -q "CANARY=$CANARY_VAL" || { echo "DRYRUN FAIL: secret not injected"; exit 1; }
echo "DRYRUN PASS: secret injected as env"
MARKED="$(echo "$LOGS" | grep -oE "RUNNER_EXITCODE=[0-9]+" | tail -1 | cut -d= -f2)"
[ "$MARKED" = "7" ] || { echo "DRYRUN FAIL: exit marker = $MARKED, want 7"; exit 1; }
echo "DRYRUN PASS: exit-code marker propagation (7)"

# 3. Teardown verification.
fly machine destroy "$MID" -a "$APP" --force >/dev/null 2>&1 || { echo "DRYRUN FAIL: destroy"; exit 1; }
hr_machine_gone "$APP" "$NAME" || { echo "DRYRUN FAIL: machine remains"; exit 1; }
echo "DRYRUN PASS: destroy verified"
hr_secret_remove "$APP" "$CANARY" || { echo "DRYRUN FAIL: secret removal"; exit 1; }
echo "DRYRUN PASS: secret removed + verified absent"
if [ "$fails" -ne 0 ]; then echo "DRYRUN: $fails FAILURES"; exit 1; fi
echo "DRYRUN: all green"
