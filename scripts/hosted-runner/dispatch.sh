#!/usr/bin/env bash
# dispatch.sh — run the kernel Neon leg on an ephemeral same-region Fly
# Machine (default) or locally (LOCAL=1, explicitly labeled, NEVER
# VA-HOST-qualifying). Owner entry: `task kernel:test:db:neon`.
#
# Fly path: fingerprint-gated (HEAD must be clean-tracked and pushed),
# DSN via just-in-time Fly Secrets (removed + verified after), pinned
# image, 4 sequential shards, streamed transcript, exit propagation,
# 45min overall ceiling, destroy-on-all-paths (trap + --rm + fallback).
# Fly failure FAILS LOUD — never substitutes a local pass.
set -u
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
# shellcheck source=../mompop/neon-lib.sh
. "$ROOT/scripts/mompop/neon-lib.sh"
# shellcheck source=lib.sh
. "$ROOT/scripts/hosted-runner/lib.sh"

APP="${HOSTED_RUNNER_APP:-studio-hosted-runner}"
ORG="${HOSTED_RUNNER_ORG:-personal}"
REGION="${HOSTED_RUNNER_REGION:-iad}"
IMAGE="${HOSTED_RUNNER_IMAGE:-docker.io/library/golang:1.27-bookworm}"
VM_SIZE="${HOSTED_RUNNER_VM:-shared-cpu-1x}"
VM_MEM="${HOSTED_RUNNER_MEM:-1024}"
CEILING_SECS=2700 # 45min overall; per-shard 10m budget unchanged
K18_FILE="${KERNEL_PG18_DSN_FILE:-$HOME/.config/miniapp-studio/kernel-pg18-neon.dsn}"
LOCKDIR="${TMPDIR:-/tmp}/studio-hosted-runner.lock"

if [ "${LOCAL:-0}" = "1" ]; then
  exec "$ROOT/scripts/mompop/neon-kernel.sh"
fi

# --- single flight (secret churn races overlapping runs) ---
if ! mkdir "$LOCKDIR" 2>/dev/null; then
  neon_err "another hosted run holds $LOCKDIR (rmdir it if stale)"
  exit 2
fi

EVDIR="$ROOT/plans/evidence/v0-impl"
mkdir -p "$EVDIR"
LOG="$(neon_next_log "$EVDIR" sb5-r10-kernel)"
NAME="kleg-$(date -u +%Y%m%dT%H%M%SZ)-$$"
SECRET_KEY="KERNEL_TEST_DATABASE_URL"

IMPORTED=0
cleanup() {
  if [ "$IMPORTED" = "1" ]; then
    if hr_secret_remove "$APP" "$SECRET_KEY" >/dev/null 2>&1; then
      IMPORTED=0
    else
      echo "WARN: secret $SECRET_KEY may remain on $APP (remove manually)" | tee -a "$LOG"
    fi
  fi
  if ! hr_machine_gone "$APP" "$NAME"; then
    mid="$(fly machine list -a "$APP" --json 2>/dev/null | jq -r --arg n "$NAME" '.[] | select(.name==$n) | .id' | head -1)"
    if [ -n "$mid" ]; then
      fly machine destroy "$mid" -a "$APP" --force >/dev/null 2>&1 || true
    fi
  fi
  rmdir "$LOCKDIR" 2>/dev/null
}
trap cleanup EXIT INT TERM

fail() { echo "dispatch: $*" | tee -a "$LOG"; exit "${2:-1}"; }

# --- preflight ---
command -v fly >/dev/null || fail "flyctl missing"
command -v jq >/dev/null || fail "jq missing"
fly auth whoami >/dev/null 2>&1 || fail "fly not authenticated (fly auth login)"
fly status -a "$APP" >/dev/null 2>&1 || fail "app $APP missing (see H0-APP)"
fly platform regions 2>/dev/null | grep -q "$REGION" || fail "region $REGION unknown"
[ -f "$K18_FILE" ] || fail "k18 DSN file missing: $K18_FILE (task kernel:neon:bind TARGET=k18)"
COMMIT="$(git -C "$ROOT" rev-parse HEAD)" || fail "not a git tree"
BRANCH="$(git -C "$ROOT" branch --show-current)"
[ -n "$BRANCH" ] || fail "detached HEAD (checkout the candidate branch)"
if ! git -C "$ROOT" diff HEAD --quiet; then
  fail "tracked tree is dirty (commit or discard; the runner clones origin state)"
fi
git -C "$ROOT" fetch -q origin "$BRANCH" 2>/dev/null || fail "cannot fetch origin/$BRANCH"
if ! git -C "$ROOT" merge-base --is-ancestor "$COMMIT" "origin/$BRANCH"; then
  fail "HEAD $COMMIT is not on origin/$BRANCH (push first; the runner clones origin)"
fi
{
  echo "== R10-LIVE kernel PG18 leg (k18 only per owner disposition) =="
  echo "date: $(date -u +%Y%m%dT%H%M%SZ)"
  echo "mode: FLY (same-region ephemeral runner; qualifies VA-HOST on green)"
  echo "commit: $COMMIT (branch $BRANCH, verified on origin)"
  echo "runner: app=$APP org=$ORG region=$REGION image=$IMAGE vm=$VM_SIZE mem=${VM_MEM}MB machine=$NAME ceiling=${CEILING_SECS}s"
} >"$LOG"

# --- secret (just-in-time via stdin redirect, verified, removed in trap) ---
DSN18="$(cat "$K18_FILE")"
hr_secret_import "$APP" "$SECRET_KEY" "$K18_FILE" >>"$LOG" 2>&1 || fail "secret import failed"
IMPORTED=1
echo "secret: $SECRET_KEY staged on $APP (removal verified post-run)" >>"$LOG"

# --- run (explicit lifecycle: launch, wait, fetch logs, destroy) ---
# --rm is deliberately NOT used: it hides exit codes and races log
# collection. Explicit destroy (here + trap) reaches the same end
# state verifiably. Exit codes come from our own RUNNER_EXITCODE
# marker (the API's exit_code fields stay null — verified).
BOOTSTRAP="trap 'echo RUNNER_EXITCODE=\$?' EXIT; set -e
command -v git >/dev/null || (apt-get update -qq && apt-get install -y -qq git >/dev/null 2>&1)
command -v go >/dev/null || { echo 'runner: no go toolchain in image' >&2; exit 3; }
rm -rf /src && git clone -q --no-checkout https://github.com/PithomLabs/miniapp-studio.git /src
cd /src && git checkout -q $COMMIT
test \"\$(git rev-parse HEAD)\" = \"$COMMIT\" || { echo 'runner: fingerprint mismatch' >&2; exit 3; }
trap - EXIT
exec scripts/hosted-runner/remote-run.sh"
if ! fly machine run "$IMAGE" -a "$APP" -r "$REGION" \
  --name "$NAME" --vm-size "$VM_SIZE" --vm-memory "$VM_MEM" \
  --restart no -e "EXPECTED_COMMIT=$COMMIT" \
  -- sh -c "$BOOTSTRAP" >>"$LOG" 2>&1; then
  echo "dispatch: machine launch failed (see log tail)" | tee -a "$LOG"
  exit 1
fi
MID="$(hr_machine_id "$APP" "$NAME")"
[ -n "$MID" ] || { echo "dispatch: launched machine not found" | tee -a "$LOG"; exit 1; }
echo "runner: machine $MID launched" >>"$LOG"
if digest="$(hr_machine_image "$APP" "$MID" 2>/dev/null)" && [ -n "$digest" ]; then
  echo "runner-image-digest: $digest" >>"$LOG"
else
  echo "runner-image-digest: UNRECORDED" >>"$LOG"
fi
code=1
if hr_machine_wait "$APP" "$MID" "$CEILING_SECS"; then
  echo "--- remote output ---" >>"$LOG"
  hr_machine_logs "$APP" "$MID" 2>/dev/null | sed -r 's/\x1b\[[0-9;]*m//g' >>"$LOG" || true
  echo "--- end remote output ---" >>"$LOG"
  marked="$(grep -E "^RUNNER_EXITCODE=[0-9]+$" "$LOG" | tail -1 | cut -d= -f2)"
  # NOTE: fly log lines carry timestamp/source prefixes, so match the
  # marker loosely as a fallback (strict match preferred).
  if [ -z "$marked" ]; then
    marked="$(grep -oE "RUNNER_EXITCODE=[0-9]+" "$LOG" | tail -1 | cut -d= -f2)"
  fi
  if [ -n "$marked" ]; then
    code="$marked"
    echo "runner: remote exit code $code" >>"$LOG"
  else
    echo "runner: NO EXIT MARKER (killed? OOM?) — failing loud" | tee -a "$LOG"
    code=1
  fi
else
  wc=$?
  if [ "$wc" -eq 124 ]; then
    echo "dispatch: 45min ceiling hit; destroying the runaway machine now" | tee -a "$LOG"
  else
    echo "dispatch: machine wait failed ($wc)" | tee -a "$LOG"
  fi
  code=1
fi
fly machine destroy "$MID" -a "$APP" --force >/dev/null 2>&1 || true
if hr_machine_gone "$APP" "$NAME"; then
  echo "runner: machine destroyed (verified)" >>"$LOG"
else
  echo "runner: machine NOT destroyed (verify manually)" | tee -a "$LOG"
  code=1
fi
neon_leak_check "$LOG" "$DSN18" || exit 4
echo "transcript: $LOG (exit $code)"
exit "$code"
