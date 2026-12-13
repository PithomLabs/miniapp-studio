#!/usr/bin/env bash
# G6 Neon restore drill — ONE owner invocation: task g6:restore-drill
# Zero-CLI contract: owner picks branches BY NUMBER inside the
# existing picker (twice: source + drill) and confirms; this script
# creates a restore branch from the attested acceptance branch,
# verifies it (stamp + db:check via existing tasks), then ALWAYS
# deletes the drill branch (trap on every exit path; the branch
# also carries --expires-at as a backstop). Values are never
# printed; transcripts are leak-scanned (deleted on leak).
set -u
umask 077

ROOT="$(CDPATH= cd -- "$(dirname -- "$0")/../.." && pwd)"
EVDIR="${G6_EVIDENCE_DIR:-$ROOT/plans/evidence/v0-2-0-impl/hosted}"
NEON_CLI="${NEON_CLI:-neon}"
TASK_CLI="${TASK_CLI:-task}"
PICKER_CMD="${PICKER_CMD:-go run ./cmd/studio dev hosted-neon}"

mkdir -p "$EVDIR"
# Main drill transcript: EVERY phase (picker/create/list/delete
# included) is captured here — picker stdout is tee'd so the
# owner still interacts live while session evidence is retained
# (capture-fix: pre-leg failures previously left no artifact).
DRILL_LOG=""

alloc_log() {
  local stem="$1" n=1 p
  while :; do
    p="$EVDIR/${stem}-v${n}.log"
    [ ! -e "$p" ] && { printf '%s' "$p"; return; }
    n=$((n + 1))
  done
}
header() {
  {
    echo "leg: $2"
    echo "date: $(date -u +%Y-%m-%dT%H:%M:%SZ)"
    echo "head: $(git -C "$ROOT" rev-parse HEAD 2>/dev/null || echo unknown)"
  } >> "$1"
}

DRILL_ID=""
FAILURES=0
delete_drill() {
  [ -n "$DRILL_ID" ] || return 0
  # v9.9.3 delete is non-interactive (no --force/--yes exists):
  # direct delete-by-id + list-verify below is the contract.
  "$NEON_CLI" branches delete "$DRILL_ID" --project-id "$PROJECT_ID" -o json >>"$DRILL_LOG" 2>&1 || true
  if "$NEON_CLI" branches list --project-id "$PROJECT_ID" -o json 2>/dev/null | grep -q "$DRILL_ID"; then
    echo "restore-drill: WARNING drill branch $DRILL_ID still present (delete manually: neon branches delete $DRILL_ID --project-id $PROJECT_ID)" | tee -a "${DRILL_LOG:-/dev/null}"
    return 1
  fi
  echo "restore-drill: drill branch $DRILL_ID deleted (verified absent)" | tee -a "${DRILL_LOG:-/dev/null}"
  DRILL_ID=""
}
SRC_EXPIRY_ORIG=""
EXPIRY_CLEARED=0
# Restore the source branch's original expiration (set-expiration
# with the flag omitted REMOVES expiry; with it, restores). Runs
# in cleanup after drill deletion, on every exit path; failure
# is loud with the exact manual restore command (no secrets).
restore_source_expiry() {
  [ "$EXPIRY_CLEARED" = "1" ] || return 0
  if "$NEON_CLI" branches set-expiration "$SRC_BRANCH_ID" --project-id "$SRC_PROJECT_ID" --expires-at "$SRC_EXPIRY_ORIG" >>"$DRILL_LOG" 2>&1; then
    now_exp="$("$NEON_CLI" branches list --project-id "$SRC_PROJECT_ID" -o json 2>/dev/null | python3 -c 'import json,sys; d=json.load(sys.stdin); items=d if isinstance(d,list) else d.get("branches",[]); print(next((b.get("expires_at") or "" for b in items if b.get("id")==sys.argv[1]), ""))' "$SRC_BRANCH_ID")"
    if [ "$now_exp" = "$SRC_EXPIRY_ORIG" ]; then
      echo "restore-drill: source expiry restored ($SRC_EXPIRY_ORIG, verified)" | tee -a "$DRILL_LOG"
      EXPIRY_CLEARED=0
      return 0
    fi
    echo "restore-drill: WARNING source expiry restore unverified (now=$now_exp want=$SRC_EXPIRY_ORIG)" | tee -a "$DRILL_LOG"
    return 1
  fi
  echo "restore-drill: WARNING source expiry restore FAILED (manual: neon branches set-expiration $SRC_BRANCH_ID --project-id $SRC_PROJECT_ID --expires-at $SRC_EXPIRY_ORIG)" | tee -a "$DRILL_LOG"
  return 1
}
cleanup() {
  delete_drill || true
  restore_source_expiry || true
  [ -n "${DSNFILE:-}" ] && rm -f "$DSNFILE"
  [ -n "${SELFILE:-}" ] && rm -f "$SELFILE"
}
trap cleanup EXIT
trap 'cleanup; exit 130' INT TERM

leak_scan() { # $1 file, $2 secret value (may be empty)
  local f="$1" v="${2:-}"
  if grep -Eiq 'postgres://[^[:space:]]+:[^@[:space:]]+@|password=|BEGIN [A-Z ]*PRIVATE KEY|ghp_[A-Za-z0-9]{20,}|sk-[A-Za-z0-9]{20,}' "$f"; then
    return 1
  fi
  if [ -n "$v" ] && grep -Fq -- "$v" "$f"; then
    return 1
  fi
  return 0
}

run_leg() { # $1 name, $2 stem, rest = command
  local name="$1" stem="$2"; shift 2
  local log; log="$(alloc_log "$stem")"
  header "$log" "$name"
  echo "command: $*" >> "$log"
  "$@" >> "$log" 2>&1
  local code=$?
  if ! leak_scan "$log" "${KERNEL_PG18_TEST_URL:-}"; then
    rm -f "$log"
    echo "leg $name: LEAK-SCAN FAILED (transcript deleted, exit 9)"
    FAILURES=$((FAILURES + 1))
    return 9
  fi
  echo "leg $name: exit=$code transcript=$log"
  [ "$code" -ne 0 ] && FAILURES=$((FAILURES + 1))
  return "$code"
}

pick() { # $1 label -> sets SELFILE/DSNFILE (fresh temps), exports IDs
  local label="$1"
  DSNFILE="$(mktemp -u "${TMPDIR:-/tmp}/g6-drill-dsn.XXXXXX")"
  SELFILE="$(mktemp -u "${TMPDIR:-/tmp}/g6-drill-sel.XXXXXX")"
  echo "== $label (choose by number) ==" | tee -a "$DRILL_LOG"
  # shellcheck disable=SC2086
  (cd "$ROOT" && $PICKER_CMD --selection-out "$SELFILE" --dsn-out "$DSNFILE") 2>&1 | tee -a "$DRILL_LOG"
  if [ "${PIPESTATUS[0]}" -ne 0 ]; then
    echo "restore-drill: picker aborted ($label); nothing run" | tee -a "$DRILL_LOG"
    return 1
  fi
  PROJECT_ID="$(python3 -c 'import json,sys; print(json.load(open(sys.argv[1]))["project_id"])' "$SELFILE")"
  BRANCH_ID="$(python3 -c 'import json,sys; print(json.load(open(sys.argv[1]))["branch_id"])' "$SELFILE")"
  echo "selected: project=$PROJECT_ID branch=$BRANCH_ID (values not logged beyond ids)"
}

command -v "$NEON_CLI" >/dev/null 2>&1 || { echo "restore-drill: neon CLI not on PATH (owner terminal setup)"; exit 2; }
DRILL_LOG="$(alloc_log "neon-05-restore-drill")"
header "$DRILL_LOG" "g6:restore-drill"
echo "phases: pick-source -> create -> list-verify -> pick-drill -> stamp -> dbcheck -> delete-verify (trap)" >>"$DRILL_LOG"

# 1) Source branch (the attested acceptance branch).
pick "Source branch (acceptance branch to restore FROM)" || exit 3
SRC_BRANCH_ID="$BRANCH_ID"
SRC_PROJECT_ID="$PROJECT_ID"
SRC_DSN_VAL="$(cat "$DSNFILE")"
echo "source selected: project=$SRC_PROJECT_ID branch=$SRC_BRANCH_ID" >>"$DRILL_LOG"

# 2) Create drill branch. Default: branch-tip restore from the
# source branch (deterministic restore-mechanism proof: data +
# migrations at tip). PITR-TIMESTAMP mode: DRILL_PARENT=<RFC3339
# timestamp> restores the source branch to that point in time
# (neon --parent accepts branch id OR timestamp). --no-secrets
# is REQUIRED (default would print credentials). --expires-at
# is the backstop if cleanup somehow does not run.
TS="$(date -u +%Y%m%dT%H%M%SZ)"
DRILL_NAME="drill-restore-$TS"
EXPIRES="$(date -u -d '+2 hours' +%Y-%m-%dT%H:%M:%SZ 2>/dev/null || date -u +%Y-%m-%dT%H:%M:%SZ)"
PARENT="${DRILL_PARENT:-$SRC_BRANCH_ID}"
# Neon refuses children of expiring branches ("Branches with an
# expiration date cannot have child branches" — live-verified).
# If the source carries an expiry, clear it for the drill window
# (remembered above; trap restores + verifies). No-op when unset.
SRC_EXPIRY_ORIG="$("$NEON_CLI" branches list --project-id "$SRC_PROJECT_ID" -o json 2>/dev/null | python3 -c 'import json,sys; d=json.load(sys.stdin); items=d if isinstance(d,list) else d.get("branches",[]); print(next((b.get("expires_at") or "" for b in items if b.get("id")==sys.argv[1]), ""))' "$SRC_BRANCH_ID")"
if [ -n "$SRC_EXPIRY_ORIG" ]; then
  if "$NEON_CLI" branches set-expiration "$SRC_BRANCH_ID" --project-id "$SRC_PROJECT_ID" >>"$DRILL_LOG" 2>&1; then
    EXPIRY_CLEARED=1
    echo "restore-drill: source expiry $SRC_EXPIRY_ORIG cleared for drill window (trap restores)" >>"$DRILL_LOG"
  else
    echo "restore-drill: clearing source expiry FAILED (nothing created; source untouched)" | tee -a "$DRILL_LOG"
    exit 1
  fi
fi
echo "restore-drill: creating $DRILL_NAME from parent $PARENT (no-secrets, expires $EXPIRES)" | tee -a "$DRILL_LOG"
CREATE_OUT="$("$NEON_CLI" branches create --name "$DRILL_NAME" --project-id "$SRC_PROJECT_ID" --parent "$PARENT" --no-secrets --expires-at "$EXPIRES" -o json 2>&1)"
create_code=$?
printf '%s\n' "$CREATE_OUT" >>"$DRILL_LOG"
if [ "$create_code" -ne 0 ]; then
  echo "restore-drill: branch create FAILED" | tee -a "$DRILL_LOG"; exit 1; fi
DRILL_ID="$(printf '%s' "$CREATE_OUT" | python3 -c 'import json,sys; d=json.load(sys.stdin); b=d.get("branch",d); print(b.get("id",""))')"
[ -n "$DRILL_ID" ] || { echo "restore-drill: create output had no branch id"; exit 1; }
PROJECT_ID="$SRC_PROJECT_ID"
echo "restore-drill: created drill branch id=$DRILL_ID" | tee -a "$DRILL_LOG"
"$NEON_CLI" branches list --project-id "$PROJECT_ID" -o json 2>/dev/null | grep -q "$DRILL_ID" || {
  echo "restore-drill: drill branch NOT in list after create (aborting; trap will delete)" | tee -a "$DRILL_LOG"; exit 1; }
echo "restore-drill: drill branch present in list (verified)" >>"$DRILL_LOG"

# 3) Verify the restored branch: picker-select it, stamp + db:check.
pick "Drill branch (the restored copy just created)" || exit 1
if [ "$BRANCH_ID" != "$DRILL_ID" ]; then
  echo "restore-drill: picker selected $BRANCH_ID but drill is $DRILL_ID (aborting; trap deletes drill)" | tee -a "$DRILL_LOG"
  exit 1
fi
KERNEL_PG18_TEST_URL="$(cat "$DSNFILE")"
export KERNEL_PG18_TEST_URL
KERNEL_SCRATCH_STAMP="$(python3 -c 'import json,sys; print(json.load(open(sys.argv[1]))["endpoint_hosts"][0])' "$SELFILE")"
export KERNEL_SCRATCH_STAMP
run_leg "kernel:neon:stamp" "neon-05-restore-drill-stamp" "$TASK_CLI" kernel:neon:stamp
run_leg "kernel:db:check" "neon-05-restore-drill-dbcheck" "$TASK_CLI" kernel:db:check

# 4) Final value-compare leak scan over the main drill log.
if ! leak_scan "$DRILL_LOG" "${SRC_DSN_VAL:-}" "${KERNEL_PG18_TEST_URL:-}"; then
  rm -f "$DRILL_LOG"
  echo "restore-drill: LEAK-SCAN FAILED on main transcript (deleted)"
  FAILURES=$((FAILURES + 1))
else
  echo "restore-drill: main transcript=$DRILL_LOG (leak scan clean)"
fi

# 5) Cleanup happens in trap (delete + verify absent) on every path.
if [ "$FAILURES" -ne 0 ]; then
  echo "restore-drill: completed with $FAILURES failing leg(s)"
  exit 1
fi
echo "restore-drill: PASS (restored branch verified; deletion follows in cleanup)"
