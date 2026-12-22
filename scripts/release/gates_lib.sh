#!/usr/bin/env bash
# Gate harness library: per-gate PASS/FAIL/SKIP reporting with
# failure accumulation. Sourced by gates.sh and by tests.
# Exit-code contract: 0 pass; anything else (including 125, the common
# test-framework skip code) fails the gate AND the umbrella. A skip is
# never release evidence (AR-11).
#
#   GATES_OUT=logfile GATES_TRDIR=dir source gates_lib.sh
#   gate_run <name> <cmd...>
#   gates_exit   # exits $GATES_FAIL (0/1)

GATES_FAIL=0

gate_run() {
  name="$1"; shift
  log="$GATES_TRDIR/$name.log"
  "$@" >"$log" 2>&1
  code=$?
  case $code in
    0)
      echo "PASS $name" | tee -a "$GATES_OUT"
      ;;
    125)
      echo "FAIL $name (exit 125: silent skip is not release evidence; see $log)" | tee -a "$GATES_OUT"
      GATES_FAIL=1
      ;;
    *)
      echo "FAIL $name (exit $code; see $log)" | tee -a "$GATES_OUT"
      GATES_FAIL=1
      ;;
  esac
}

gates_exit() {
  if [ "$GATES_FAIL" = 0 ]; then
    echo "gates: all green" | tee -a "$GATES_OUT"
  else
    echo "gates: FAILURES present" | tee -a "$GATES_OUT"
  fi
  # Terminates the calling shell by design (umbrella scripts
  # execute; tests run scenarios in subshells).
  exit "$GATES_FAIL"
}
