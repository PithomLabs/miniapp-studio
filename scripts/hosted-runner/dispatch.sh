#!/usr/bin/env bash
# dispatch.sh — run the kernel Neon leg on an ephemeral same-region Fly
# Machine (default) or locally (LOCAL=1, explicitly labeled, NEVER
# VA-HOST-qualifying). Owner entry: `task kernel:test:db:neon`.
#
# Fly path: fingerprint-gated (HEAD pushed on origin; tracked dirt is
# excluded by construction — the machine clones origin only, and any
# local dirt is recorded in the transcript header), DSN via
# just-in-time Fly Secrets (removed + verified after), pinned image,
# sequential shards.py T2 + decision1 legs, streamed transcript, exit
# propagation, 45min overall ceiling, destroy-on-all-paths.
# Fly failure FAILS LOUD — never substitutes a local pass.
set -u
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
# shellcheck source=neon-lib.sh
. "$ROOT/scripts/hosted-runner/neon-lib.sh"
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
  # Direct-local fallback (explicit only): LOCAL-ONLY labeling — a
  # green local run NEVER qualifies as same-region hosted proof.
  echo "dispatch: LOCAL=1 direct-local run (LOCAL-ONLY, never VA-HOST-qualifying)"
  _dsn_file="${KERNEL_PG18_DSN_FILE:-$HOME/.config/miniapp-studio/kernel-pg18-neon.dsn}"
  [ -f "$_dsn_file" ] || { echo "dispatch: DSN file missing: $_dsn_file"; exit 2; }
  KERNEL_TEST_DATABASE_URL="$(cat "$_dsn_file")" KERNEL_SCRATCH_STAMP="${KERNEL_SCRATCH_STAMP:-}" \
    python3 "$ROOT/scripts/kernel/shards.py" run
  exit $?
fi

# --- single flight (secret churn races overlapping runs) ---
if ! mkdir "$LOCKDIR" 2>/dev/null; then
  neon_err "another hosted run holds $LOCKDIR (rmdir it if stale)"
  exit 2
fi

EVDIR="$ROOT/plans/evidence/v0-2-0-impl/hosted"
mkdir -p "$EVDIR"
LOG="$(neon_next_log "$EVDIR" neon-03-kernelt2-fly)"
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
fly status -a "$APP" >/dev/null 2>&1 || fail "app $APP missing — owner one-time prerequisite: fly apps create $APP --org $ORG (then rerun; no config/secrets stored in the app)"
fly platform regions 2>/dev/null | grep -q "$REGION" || fail "region $REGION unknown"
[ -f "$K18_FILE" ] || fail "k18 DSN file missing: $K18_FILE (task kernel:neon:bind TARGET=k18)"
COMMIT="$(git -C "$ROOT" rev-parse HEAD)" || fail "not a git tree"
BRANCH="$(git -C "$ROOT" branch --show-current)"
[ -n "$BRANCH" ] || fail "detached HEAD (checkout the candidate branch)"
if ! git -C "$ROOT" diff HEAD --quiet; then
  # Dirt is EXCLUDED by construction (machine clones origin at the
  # fingerprint commit); record it, never silently include it.
  {
    echo "warn: tracked tree dirty at dispatch — fingerprint commit $COMMIT (origin) is the tested artifact; local dirt excluded:"
    git -C "$ROOT" diff HEAD --name-only | head -50
  } >>"$LOG"
fi
git -C "$ROOT" fetch -q origin "$BRANCH" 2>/dev/null || fail "cannot fetch origin/$BRANCH"
if ! git -C "$ROOT" merge-base --is-ancestor "$COMMIT" "origin/$BRANCH"; then
  fail "HEAD $COMMIT is not on origin/$BRANCH (push first; the runner clones origin)"
fi
{
  echo "== G6 same-region Fly leg: kernel T2 shards + decision1 (picker-attested branch) =="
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
# NOTE: hr_run_job below is the ONLY launch path. A stale inline
# 'fly machine run' here once double-launched the same $NAME (v7
# collision); launch-audit.sh regresses the single-launch invariant.
HR_RUN_ENV="-e EXPECTED_COMMIT=$COMMIT"
if [ -n "${EXPECTED_STAMP_HOST:-}" ]; then
  HR_RUN_ENV="$HR_RUN_ENV -e EXPECTED_STAMP_HOST=$EXPECTED_STAMP_HOST"
fi
# decision1 allowlisted NEON_* identifiers (non-secret) passthrough;
# values with whitespace are skipped loud (lib.sh -e pairs are
# space-separated). The DSN itself NEVER travels via -e/argv.
for kv in NEON_PROJECT_ID NEON_BRANCH_ID NEON_PARENT_BRANCH NEON_PROJECT_NAME NEON_BRANCH_NAME NEON_BRANCH_PROTECTED NEON_ENDPOINT_HOSTS; do
  eval "v=\${$kv:-}"
  [ -z "$v" ] && continue
  case "$v" in
    *[[:space:]]*) echo "dispatch: skipping $kv passthrough (value contains whitespace)" >>"$LOG" ;;
    *) HR_RUN_ENV="$HR_RUN_ENV -e $kv=$v" ;;
  esac
done
export HR_RUN_ENV
if marked="$(hr_run_job "$APP" "$NAME" "$REGION" "$IMAGE" "$VM_SIZE" "$VM_MEM" "$CEILING_SECS" "$LOG" -- sh -c "$BOOTSTRAP")"; then
  code="$marked"
  echo "runner: remote exit code $code" >>"$LOG"
else
  echo "dispatch: runner job failed (see log)" | tee -a "$LOG"
  code=1
fi
unset HR_RUN_ENV
neon_leak_check "$LOG" "$DSN18" || exit 4
echo "transcript: $LOG (exit $code)"
exit "$code"
