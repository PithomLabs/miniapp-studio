#!/usr/bin/env bash
# launch-audit.sh — regress the single-launch invariant (v7 collision).
# dispatch.sh must contain ZERO direct code (non-comment) 'fly machine
# run' lines and call hr_run_job exactly once; lib.sh must contain
# exactly one (inside hr_run_job). dryrun.sh keeps its own allowlisted
# direct call because it deliberately exercises the raw pattern.
set -u
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
D="$ROOT/scripts/hosted-runner"
fail=0
say() { if [ "$2" = "$3" ]; then echo "AUDIT PASS: $1 ($2)"; else echo "AUDIT FAIL: $1 (want $3, got $2)"; fail=1; fi; }
code_runs() { grep -v '^[[:space:]]*#' "$1" | grep -c 'fly machine run'; }

say "dispatch.sh direct launches" "$(code_runs "$D/dispatch.sh")" 0
say "dispatch.sh hr_run_job calls" "$(grep -c 'hr_run_job "\$APP"' "$D/dispatch.sh")" 1
say "dispatch-t2.sh direct launches" "$(code_runs "$D/dispatch-t2.sh")" 0
say "dispatch-t2.sh hr_run_job calls" "$(grep -c 'hr_run_job "\$APP"' "$D/dispatch-t2.sh")" 1
say "lib.sh direct launches" "$(code_runs "$D/lib.sh")" 1
say "remote-run.sh direct launches" "$(code_runs "$D/remote-run.sh")" 0
say "remote-run-t2.sh direct launches" "$(code_runs "$D/remote-run-t2.sh")" 0
say "probe.sh direct launches" "$(code_runs "$D/probe.sh")" 0
for f in dispatch.sh dispatch-t2.sh dryrun.sh lib.sh probe.sh remote-run.sh remote-run-t2.sh launch-audit.sh wait-test.sh; do
  if bash -n "$D/$f"; then
    echo "AUDIT PASS: bash -n $f"
  else
    echo "AUDIT FAIL: bash -n $f"; fail=1
  fi
done
for f in kernel-shards.sh shard-tally-test.sh neon-kernel.sh neon-bind.sh; do
  if bash -n "$ROOT/scripts/mompop/$f"; then
    echo "AUDIT PASS: bash -n mompop/$f"
  else
    echo "AUDIT FAIL: bash -n mompop/$f"; fail=1
  fi
done
exit "$fail"
