#!/usr/bin/env bash
# restore-drill-fixture.sh — stub-CLI regression for restore-drill.sh.
# No Neon access: stub `neon`, picker, and `task` record their
# calls; asserts create flags (--no-secrets, --expires-at),
# delete-with-created-id on BOTH happy and stamp-failure paths
# (trap cleanup), and zero fake-secret leakage into transcripts.
set -u
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
STUB="$(mktemp -d)"
trap 'rm -rf "$STUB"' EXIT
mkdir -p "$STUB/ev" "$STUB/bin"
export STUB_STATE="$STUB/state"
mkdir -p "$STUB_STATE"
echo 0 >"$STUB_STATE/pickcount"

cat >"$STUB/bin/neon" <<'EOF'
#!/usr/bin/env bash
echo "neon $*" >>"$STUB_STATE/calls.log"
if [ "$1" = "branches" ] && [ "$2" = "create" ]; then
  echo "drill-999" >"$STUB_STATE/drill-id"
  printf '{"branch":{"id":"drill-999","name":"%s"}}\n' "$3"
  exit 0
fi
if [ "$1" = "branches" ] && [ "$2" = "list" ]; then
  exp=""
  [ -n "${STUB_SRC_EXPIRY:-}" ] && exp=",\"expires_at\":\"${STUB_SRC_EXPIRY}\""
  if [ -e "$STUB_STATE/deleted" ]; then
    printf '{"branches":[{"id":"src-111"%s}]}\n' "$exp"
  else
    printf '{"branches":[{"id":"src-111"%s},{"id":"drill-999"}]}\n' "$exp"
  fi
  exit 0
fi
if [ "$1" = "branches" ] && [ "$2" = "set-expiration" ]; then
  printf '{}\n'
  exit 0
fi
if [ "$1" = "branches" ] && [ "$2" = "delete" ]; then
  touch "$STUB_STATE/deleted"
  printf '{}\n'
  exit 0
fi
echo "stub neon: unexpected args: $*" >&2
exit 9
EOF

cat >"$STUB/bin/picker.sh" <<'EOF'
#!/usr/bin/env bash
sel=""; dsn=""
while [ $# -gt 0 ]; do
  case "$1" in
    --selection-out) sel="$2"; shift 2 ;;
    --dsn-out) dsn="$2"; shift 2 ;;
    *) shift ;;
  esac
done
n="$(cat "$STUB_STATE/pickcount")"
echo $((n + 1)) >"$STUB_STATE/pickcount"
if [ "$n" = "0" ]; then
  bid="src-111"; host="src.example"
else
  bid="$(cat "$STUB_STATE/drill-id")"; host="drill.example"
fi
printf '{"project_id":"proj-1","branch_id":"%s","branch_name":"b","project_name":"p","protected":false,"endpoint_hosts":["%s"]}\n' "$bid" "$host" >"$sel"
printf 'postgres://u:FAKEPW-DRILL@%s/neondb?sslmode=verify-full\n' "$host" >"$dsn"
chmod 600 "$dsn" "$sel"
EOF

cat >"$STUB/bin/task" <<'EOF'
#!/usr/bin/env bash
echo "task $*" >>"$STUB_STATE/calls.log"
case "$*" in
  *kernel:neon:stamp*) exit "${STUB_STAMP_EXIT:-0}" ;;
  *kernel:db:check*) exit 0 ;;
esac
exit 0
EOF
chmod +x "$STUB/bin/neon" "$STUB/bin/picker.sh" "$STUB/bin/task"

export PATH="$STUB/bin:$PATH" G6_EVIDENCE_DIR="$STUB/ev"
export NEON_CLI="$STUB/bin/neon" TASK_CLI="$STUB/bin/task"
export PICKER_CMD="$STUB/bin/picker.sh"
FAIL=0
chk() { if eval "$2"; then echo "DRILL-FIXTURE ok: $1"; else echo "DRILL-FIXTURE FAIL: $1"; FAIL=1; fi; }

# Happy path.
: >"$STUB_STATE/calls.log"; rm -f "$STUB_STATE/deleted"; echo 0 >"$STUB_STATE/pickcount"
"$ROOT/scripts/g6/restore-drill.sh" >"$STUB/happy.out" 2>&1; code=$?
chk "happy path exits 0" "[ $code -eq 0 ]"
chk "create used --no-secrets" "grep -q -- '--no-secrets' $STUB_STATE/calls.log"
chk "create used --name flag form" "grep -q -- '--name drill-restore-' $STUB_STATE/calls.log"
chk "create used --expires-at" "grep -q -- '--expires-at' $STUB_STATE/calls.log"
chk "delete called with drill id" "grep -q 'branches delete drill-999' $STUB_STATE/calls.log"
chk "no fake secret in transcripts" "! grep -rq 'FAKEPW-DRILL' $STUB/ev"
chk "stamp+dbcheck transcripts exist" "ls $STUB/ev/neon-05-restore-drill-stamp-v*.log $STUB/ev/neon-05-restore-drill-dbcheck-v*.log >/dev/null 2>&1"
chk "main drill transcript captures create phase" "grep -q 'creating drill-restore-' $STUB/ev/neon-05-restore-drill-v*.log"
chk "main drill transcript captures deletion verify" "grep -q 'deleted (verified absent)' $STUB/ev/neon-05-restore-drill-v*.log"

# Failure path: stamp leg fails -> drill STILL deleted (trap).
: >"$STUB_STATE/calls.log"; rm -f "$STUB_STATE/deleted"; echo 0 >"$STUB_STATE/pickcount"
STUB_STAMP_EXIT=1 "$ROOT/scripts/g6/restore-drill.sh" >"$STUB/fail.out" 2>&1; code=$?
chk "stamp-failure path exits nonzero" "[ $code -ne 0 ]"
chk "drill deleted despite stamp failure" "grep -q 'branches delete drill-999' $STUB_STATE/calls.log"

# fly-proofs preflight: missing binds -> loud exit 2 naming dev:fly-bind.
out="$(G6_BIND_DIR="$STUB/empty-bind" G6_EVIDENCE_DIR="$STUB/ev" "$ROOT/scripts/g6/fly-proofs.sh" 2>&1)"; code=$?
chk "fly-proofs preflight exits 2 without binds" "[ $code -eq 2 ]"
chk "fly-proofs preflight names dev:fly-bind" "printf '%s' \"$out\" | grep -q 'dev:fly-bind'"

# Expiry scenario: source branch carries expires_at -> script
# clears it pre-create and restores it (verified) post-delete.
: >"$STUB_STATE/calls.log"; rm -f "$STUB_STATE/deleted"; echo 0 >"$STUB_STATE/pickcount"
STUB_SRC_EXPIRY="2027-01-09T03:13:00Z" "$ROOT/scripts/g6/restore-drill.sh" >"$STUB/exp.out" 2>&1; code=$?
chk "expiry scenario exits 0" "[ $code -eq 0 ]"
clear_ln=$(grep -n "set-expiration" "$STUB_STATE/calls.log" | grep -v "expires-at" | head -1 | cut -d: -f1)
create_ln=$(grep -n "branches create" "$STUB_STATE/calls.log" | head -1 | cut -d: -f1)
delete_ln=$(grep -n "branches delete" "$STUB_STATE/calls.log" | head -1 | cut -d: -f1)
restore_ln=$(grep -n "expires-at 2027-01-09T03:13:00Z" "$STUB_STATE/calls.log" | head -1 | cut -d: -f1)
chk "expiry cleared before create" "[ -n \"$clear_ln\" ] && [ -n \"$create_ln\" ] && [ $clear_ln -lt $create_ln ]"
chk "expiry restored after delete" "[ -n \"$restore_ln\" ] && [ -n \"$delete_ln\" ] && [ $restore_ln -gt $delete_ln ]"
chk "expiry restore verified in transcript" "grep -rq 'source expiry restored (2027-01-09T03:13:00Z, verified)' $STUB/ev"

[ "$FAIL" -eq 0 ] && echo "DRILL-FIXTURE PASS" || echo "DRILL-FIXTURE FAIL"
exit "$FAIL"
