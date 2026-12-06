#!/usr/bin/env bash
# dispatch-t2.sh — run a T2 leg (tools|mcp) on an ephemeral same-region
# Fly Machine. HOSTED-ONLY (no local fallback exists by construction;
# owner-terminal runs use `task mcp:t2` directly). Shares lib.sh
# primitives with dispatch.sh (launch/wait/logs/destroy/secret
# lifecycle); dispatch.sh itself is untouched.
#
# Zero-CLI entry: `task mcp:t2:hosted LEG=tools` (LEG default tools).
# Fingerprint-gated (HEAD clean-tracked + pushed), DSN via just-in-time
# Fly Secrets (TEST_DATABASE_URL, removed + verified after), NEON_*
# binding vars via -e (non-secret, branch names already public in
# evidence), pinned image, 45min ceiling, destroy-on-all-paths.
# The remote payload replicates t2-run.sh's argv exactly (same pkgs,
# same -run pattern, same -timeout 30m — NO inflation, NO sharding);
# t2-run.sh itself is never executed here and never modified.
set -u
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
# shellcheck source=../mompop/neon-lib.sh
. "$ROOT/scripts/mompop/neon-lib.sh"
# shellcheck source=lib.sh
. "$ROOT/scripts/hosted-runner/lib.sh"

LEG="${1:-tools}"
case "$LEG" in
  tools) PATTERN="TestAgent" ;;
  mcp) PATTERN="TestLive" ;;
  *) echo "dispatch-t2: usage: dispatch-t2.sh [tools|mcp]" >&2; exit 2 ;;
esac
if [ "${LOCAL:-0}" = "1" ]; then
  echo "dispatch-t2: hosted-only (LOCAL fallback would be owner-terminal T2; run task mcp:t2 directly)" >&2
  exit 2
fi

APP="${HOSTED_RUNNER_APP:-studio-hosted-runner}"
ORG="${HOSTED_RUNNER_ORG:-personal}"
REGION="${HOSTED_RUNNER_REGION:-iad}"
IMAGE="${HOSTED_RUNNER_IMAGE:-docker.io/library/golang:1.27-bookworm}"
VM_SIZE="${HOSTED_RUNNER_VM:-performance-2x}"
VM_MEM="${HOSTED_RUNNER_MEM:-4096}"
CEILING_SECS=2700 # 45min overall; T2 keeps its own -timeout 30m argv
METADATA_FILE="${MCP_DEV_METADATA:-$HOME/.config/miniapp-studio/dev-neon.json}"
DSN_FILE="${MCP_DEV_DSN:-$HOME/.config/miniapp-studio/dev.dsn}"
LOCKDIR="${TMPDIR:-/tmp}/studio-hosted-runner.lock"

# --- single flight (one machine at a time across ALL tracks) ---
if ! mkdir "$LOCKDIR" 2>/dev/null; then
  neon_err "another hosted run holds $LOCKDIR (rmdir it if stale)"
  exit 2
fi

EVDIR="$ROOT/plans/evidence/wu-mcp2"
mkdir -p "$EVDIR"
LOG="$(neon_next_log "$EVDIR" "t2-$LEG-hosted")"
NAME="t2leg-$(date -u +%Y%m%dT%H%M%SZ)-$$"
SECRET_KEY="TEST_DATABASE_URL"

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

fail() { echo "dispatch-t2: $*" | tee -a "$LOG"; exit "${2:-1}"; }

# --- preflight ---
command -v fly >/dev/null || fail "flyctl missing"
command -v jq >/dev/null || fail "jq missing"
command -v python3 >/dev/null || fail "python3 missing (metadata parse)"
fly auth whoami >/dev/null 2>&1 || fail "fly not authenticated (fly auth login)"
fly status -a "$APP" >/dev/null 2>&1 || fail "app $APP missing (see H0-APP)"
fly platform regions 2>/dev/null | grep -q "$REGION" || fail "region $REGION unknown"
[ -f "$METADATA_FILE" ] || fail "metadata file missing: $METADATA_FILE (task dev:bind first)"
[ -f "$DSN_FILE" ] || fail "DSN file missing: $DSN_FILE (task dev:bind first)"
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
# Production refusal, mirroring t2-run.sh (denylist + protected flag).
# NEON_* binding vars export via -e (non-secret — branch/project names
# already print in evidence); only the DSN travels as a secret.
HR_RUN_ENV="-e EXPECTED_COMMIT=$COMMIT -e T2_PATTERN=$PATTERN"
_meta="$(METADATA="$METADATA_FILE" python3 -c '
import json, os, sys
with open(os.environ["METADATA"]) as f:
    b = json.load(f)
name = (b.get("branch_name") or "").strip()
if not name:
    sys.exit("refusing branch with unknown identity (re-run dev:bind to record it)")
if name.lower() in ("production", "prod"):
    sys.exit("refusing denylisted branch name %r (bind a development branch instead)" % name)
if b.get("protected"):
    sys.exit("refusing platform-protected branch %r (bind a development branch instead)" % name)
pairs = [
    ("NEON_PROJECT_ID", b.get("project_id", "")),
    ("NEON_BRANCH_ID", b.get("branch_id", "")),
    ("NEON_PARENT_BRANCH", b.get("parent_branch", "")),
    ("NEON_ENDPOINT_HOSTS", ",".join(b.get("endpoint_hosts") or [])),
    ("NEON_PROJECT_NAME", b.get("project_name", "")),
    ("NEON_BRANCH_NAME", name),
    ("NEON_BRANCH_PROTECTED", "false"),
]
sys.stdout.write("\n".join("-e %s=%s" % p for p in pairs))
' 2>&1)" || fail "binding refused: $_meta"
# -e values travel unquoted through hr_run_job: refuse whitespace in
# the branch name rather than silently splitting it (IDs/hosts are
# safe-charset by construction).
case "$(jq -r '.branch_name // ""' "$METADATA_FILE")" in
  *[[:space:]]*) fail "branch name contains whitespace (cannot pass via -e safely)" ;;
esac
HR_RUN_ENV="$HR_RUN_ENV $_meta"
export HR_RUN_ENV
{
  echo "== T2 $LEG leg on iad ephemeral runner (path-a placement) =="
  echo "date: $(date -u +%Y%m%dT%H%M%SZ)"
  echo "mode: FLY (same-region ephemeral runner; argv mirrors t2-run.sh exactly)"
  echo "commit: $COMMIT (branch $BRANCH, verified on origin)"
  echo "runner: app=$APP org=$ORG region=$REGION image=$IMAGE vm=$VM_SIZE mem=${VM_MEM}MB machine=$NAME ceiling=${CEILING_SECS}s"
} >"$LOG"

# --- secret (just-in-time via stdin redirect, verified, removed in trap) ---
DSN="$(cat "$DSN_FILE")"
hr_secret_import "$APP" "$SECRET_KEY" "$DSN_FILE" >>"$LOG" 2>&1 || fail "secret import failed"
IMPORTED=1
echo "secret: $SECRET_KEY staged on $APP (removal verified post-run)" >>"$LOG"

# --- run (explicit lifecycle; hr_run_job is the ONLY launch path) ---
BOOTSTRAP="trap 'echo RUNNER_EXITCODE=\$?' EXIT; set -e
command -v git >/dev/null || (apt-get update -qq && apt-get install -y -qq git >/dev/null 2>&1)
command -v go >/dev/null || { echo 'runner: no go toolchain in image' >&2; exit 3; }
rm -rf /src && git clone -q --no-checkout https://github.com/PithomLabs/miniapp-studio.git /src
cd /src && git checkout -q $COMMIT
test \"\$(git rev-parse HEAD)\" = \"$COMMIT\" || { echo 'runner: fingerprint mismatch' >&2; exit 3; }
trap - EXIT
exec scripts/hosted-runner/remote-run-t2.sh"
if marked="$(hr_run_job "$APP" "$NAME" "$REGION" "$IMAGE" "$VM_SIZE" "$VM_MEM" "$CEILING_SECS" "$LOG" -- sh -c "$BOOTSTRAP")"; then
  code="$marked"
  echo "runner: remote exit code $code" >>"$LOG"
else
  echo "dispatch-t2: runner job failed (see log)" | tee -a "$LOG"
  code=1
fi
unset HR_RUN_ENV
neon_leak_check "$LOG" "$DSN" || exit 4
echo "transcript: $LOG (exit $code)"
exit "$code"
