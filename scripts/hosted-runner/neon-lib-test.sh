#!/usr/bin/env bash
# neon-lib-test.sh — fixture regression for neon-lib.sh helpers.
# No Fly access, no real credentials: a fake DSN with a distinctive
# password proves the leak check catches full-value and fragment
# leaks (without printing them) and passes clean logs.
set -u
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
# shellcheck source=neon-lib.sh
. "$ROOT/scripts/hosted-runner/lib.sh"
. "$ROOT/scripts/hosted-runner/neon-lib.sh"

TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT
FAKE_DSN='postgres://user:FAKEPW-DISTINCTIVE-123@host.example:5432/db?sslmode=verify-full'
FAIL=0
check() { # $1 desc $2 want(0|1) ; rest = command
  local desc="$1" want="$2"; shift 2
  "$@" >/dev/null 2>&1; local got=$?
  if [ "$got" -ne "$want" ]; then
    echo "NEON-LIB-TEST FAIL: $desc (want exit $want, got $got)"; FAIL=1
  else
    echo "NEON-LIB-TEST ok: $desc"
  fi
}

printf 'ordinary transcript line\n' >"$TMP/clean.log"
printf 'oops %s here\n' "$FAKE_DSN" >"$TMP/full.log"
printf 'the password is FAKEPW-DISTINCTIVE-123 ok\n' >"$TMP/frag.log"

check "clean log passes" 0 neon_leak_check "$TMP/clean.log" "$FAKE_DSN"
check "full DSN in log fails" 1 neon_leak_check "$TMP/full.log" "$FAKE_DSN"
check "password fragment fails" 1 neon_leak_check "$TMP/frag.log" "$FAKE_DSN"
check "empty DSN passes" 0 neon_leak_check "$TMP/full.log" ""

mkdir "$TMP/logs"
p1="$(neon_next_log "$TMP/logs" "stem")"
touch "$p1"
p2="$(neon_next_log "$TMP/logs" "stem")"
if [ "$p1" != "$TMP/logs/stem-v1.log" ] || [ "$p2" != "$TMP/logs/stem-v2.log" ]; then
  echo "NEON-LIB-TEST FAIL: neon_next_log first-free ($p1 / $p2)"; FAIL=1
else
  echo "NEON-LIB-TEST ok: neon_next_log first-free"
fi

err_out="$(neon_err "probe" 2>&1 >/dev/null)"
case "$err_out" in
  neon:\ probe) echo "NEON-LIB-TEST ok: neon_err format" ;;
  *) echo "NEON-LIB-TEST FAIL: neon_err format ($err_out)"; FAIL=1 ;;
esac

[ "$FAIL" -eq 0 ] && echo "NEON-LIB-TEST PASS" || echo "NEON-LIB-TEST FAIL"
exit "$FAIL"
