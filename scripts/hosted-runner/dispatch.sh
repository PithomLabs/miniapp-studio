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
IMAGE="${HOSTED_RUNNER_IMAGE:-docker.io/library/golang:1.27.3-bookworm@sha256:dc0963f32053e4bc451d24d87e3892d42d01021b61f093e98eb95c0352bb84b0}"
VM_SIZE="${HOSTED_RUNNER_VM:-performance-4x}" # bug4: 8x reverted (26s compile @4x; override retained for controlled benchmarking)
VM_MEM="${HOSTED_RUNNER_MEM:-8192}"
# Outer ceiling DERIVED (bug4, from the COMPLETE v2 same-region
# run @perf-4x): bootstrap 120 (launch->vercheck-done observed
# ~36s + clone allowance) + T2 leg 600 (builds 120 + 1.5 x
# measured shard-sum 301s; max shard 82s; shards 1/8 failed-fast
# so 1.5x margin covers their passing durations) + D1 leg 300
# (builds 120 + 1.5 x ~90s modeled tests; v2 leg total measured
# 137s INCL. builds) + fetch/destroy 60 = 1080s. Per-shard hang
# bounds (600s/480s) remain inner limits; per-leg timeouts in
# remote-run.sh bind cumulative slowness first.
CEILING_SECS=1080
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
  echo "budgets: ceiling=bootstrap120+T2leg600(builds120+1.5x301)+D1leg300(builds120+1.5x90)+fetch60 [bug4 derived from v2 complete run]; wait-start stamped in hr_run_job line"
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
marked=""
if marked="$(hr_run_job "$APP" "$NAME" "$REGION" "$IMAGE" "$VM_SIZE" "$VM_MEM" "$CEILING_SECS" "$LOG" -- sh -c "$BOOTSTRAP")"; then
  code="$marked"
  echo "runner: remote exit code $code" >>"$LOG"
else
  echo "dispatch: runner job failed (see log)" | tee -a "$LOG"
  code=1
fi
unset HR_RUN_ENV
# Per-leg verdicts are AUTHORITATIVE for legs (bug3 §1): parse
# markers from the authoritative remote section, unanchored
# (fly-log lines carry timestamp/app prefixes). A green leg is
# recorded even when the other leg or the outer wait fails.
remote_section="$(awk '/^--- remote output/{f=1} f{print} /^--- end remote output/{f=0}' "$LOG")"
t2="$(printf '%s\n' "$remote_section" | grep -oE "RUNNER_T2_EXIT=[0-9]+" | tail -1 | cut -d= -f2)"
d1="$(printf '%s\n' "$remote_section" | grep -oE "RUNNER_D1_EXIT=[0-9]+" | tail -1 | cut -d= -f2)"
leg_line() { # $1 label, $2 exit code (empty = NOT RUN) — explicit
  # conditional formatting (bug4: concatenated ${x:+..}${x:-..}
  # expansions double-print the value, e.g. exit=11 for exit 1).
  if [ -n "$2" ]; then echo "leg $1 (fly): exit=$2"; else echo "leg $1 (fly): NOT RUN"; fi
}
leg_line "kernel:test:db" "$t2" | tee -a "$LOG"
leg_line "live:decision1" "$d1" | tee -a "$LOG"
# Completeness assertion (bug3 §5): every shard's exit line must
# be present in the authoritative remote section; absence means
# evidence incomplete — an infrastructure failure, never a pass.
incomplete=0
want_t2="$(printf '%s\n' "$remote_section" | grep -oE "exact-set OK \([0-9]+ tests, [0-9]+ shards\)" | tail -1 | grep -oE "[0-9]+ shards" | grep -oE "[0-9]+")"
got_t2="$(printf '%s\n' "$remote_section" | grep -cE "shard [0-9]+/[0-9]+: exit=" || true)"
want_d1="$(printf '%s\n' "$remote_section" | grep -oE "exact-set OK \([0-9]+ shards\)" | tail -1 | grep -oE "[0-9]+")"
got_d1="$(printf '%s\n' "$remote_section" | grep -cE "decision1-shard [0-9]+/[0-9]+: .* exit=" || true)"
if [ -z "$want_t2" ] || [ -z "$want_d1" ] || [ "$got_t2" -lt "$want_t2" ] || [ "$got_d1" -lt "$want_d1" ]; then
  echo "dispatch: EVIDENCE INCOMPLETE (T2 shards $got_t2/$want_t2, D1 shards $got_d1/$want_d1) — infrastructure failure" | tee -a "$LOG"
  incomplete=1
else
  echo "completeness: T2 shards $got_t2/$want_t2, D1 shards $got_d1/$want_d1 present" >>"$LOG"
fi
if [ -n "$t2" ] && [ -n "$d1" ] && [ "$incomplete" -eq 0 ]; then
  # Both legs accounted for with complete evidence: overall is
  # the AND of leg verdicts (marked/RUNNER_EXITCODE is machine-
  # level corroboration; a mismatch is loud, legs stand).
  if [ "$t2" -eq 0 ] && [ "$d1" -eq 0 ]; then code=0; else code=1; fi
  if [ -n "$marked" ] && [ "$marked" != "$code" ]; then
    echo "dispatch: WARN machine exit $marked != leg-AND $code (leg markers authoritative)" | tee -a "$LOG"
  fi
else
  code=1
fi
neon_leak_check "$LOG" "$DSN18" || exit 4
echo "transcript: $LOG (exit $code)"
exit "$code"
