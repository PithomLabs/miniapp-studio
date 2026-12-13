#!/usr/bin/env bash
# wait-test.sh — stub-PATH regression for hr_machine_wait (v11: a single
# unreadable status poll destroyed a healthy mid-shard machine).
# Cases: transient blips survive; failed-state returns fast; persistent
# unreadable returns 1; timeout returns 124. No Fly access, no billables.
set -u
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
# shellcheck source=lib.sh
. "$ROOT/scripts/hosted-runner/lib.sh"
command -v jq >/dev/null 2>&1 || { echo "WAIT-TEST FAIL: jq missing"; exit 2; }

STUB="$(mktemp -d)"
trap 'rm -rf "$STUB"' EXIT
cat > "$STUB/fly" <<'EOF'
#!/usr/bin/env bash
# Serves $FLY_SEQ lines in order for 'machine status'; FAIL = API error.
if [ "${1:-}" = "machine" ] && [ "${2:-}" = "status" ]; then
  n="$(cat "$FLY_PTR" 2>/dev/null || echo 1)"
  line="$(sed -n "${n}p" "$FLY_SEQ")"
  [ -z "$line" ] && line="$(tail -n 1 "$FLY_SEQ")" # past EOF: hold steady state
  echo $((n + 1)) >"$FLY_PTR"
  if [ "$line" = "FAIL" ]; then exit 1; fi
  printf '{"state": "%s"}\n' "$line"
  exit 0
fi
echo "stub fly: unexpected args: $*" >&2; exit 9
EOF
chmod +x "$STUB/fly"
export PATH="$STUB:$PATH" FLY_PTR="$STUB/ptr" HR_WAIT_POLL_SECS=0
fail=0
run_case() { # <name> <want_code> <seq...> — seq via stdin file
  local name="$1" want="$2"; shift 2
  printf '%s\n' "$@" >"$STUB/seq"; export FLY_SEQ="$STUB/seq"
  echo 1 >"$FLY_PTR"
  local got=0
  hr_machine_wait testapp testid "${WT_TIMEOUT:-30}" || got=$?
  local consumed=$(( $(cat "$FLY_PTR") - 1 ))
  if [ "$got" = "$want" ]; then
    echo "WAIT-TEST PASS: $name (code=$got polls=$consumed)"
  else
    echo "WAIT-TEST FAIL: $name (want=$want got=$got polls=$consumed)"; fail=1
  fi
}
# Stdout purity (F1): interim phase lines must NEVER reach stdout
# (hr_run_job's stdout is the exit-code contract captured by
# dispatch.sh command substitution); they belong on stderr.
printf '%s\n' "2026-01-01T00:00:00Z app[x] iad [info]shard 3/9 running" >"$STUB/stream.log"
printf '%s\n' started stopped >"$STUB/seq"; export FLY_SEQ="$STUB/seq"; echo 1 >"$FLY_PTR"
purity_out="$(hr_machine_wait testapp testid 30 "$STUB/stream.log" 2>"$STUB/err.log"; echo "rc=$?")"
case "$purity_out" in
  *"phase:"*) echo "WAIT-TEST FAIL: phase line leaked to stdout ($purity_out)"; fail=1 ;;
  *"rc=0"*) echo "WAIT-TEST PASS: stdout purity (no phase on stdout, rc=0)" ;;
  *) echo "WAIT-TEST FAIL: stdout purity unexpected ($purity_out)"; fail=1 ;;
esac
if grep -q "phase:" "$STUB/err.log"; then
  echo "WAIT-TEST PASS: phase line routed to stderr"
else
  echo "WAIT-TEST FAIL: phase line missing from stderr"; fail=1
fi

run_case "transient blips survive" 0 started FAIL FAIL started stopped
run_case "failed state fast" 0 started failed
run_case "persistent unreadable gives up" 1 FAIL FAIL FAIL FAIL FAIL FAIL FAIL
WT_TIMEOUT=1 run_case "timeout" 124 started started started
[ "$fail" = 0 ] && echo "WAIT-TEST: all green"
exit "$fail"
