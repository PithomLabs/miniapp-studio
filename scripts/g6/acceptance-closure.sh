#!/usr/bin/env bash
# G6 acceptance closure — ONE owner invocation:
#   task g6:acceptance-closure
# Runs the Neon restore drill, then the Fly proofs, sequentially
# with INDEPENDENT tally (a failure in the drill does not hide
# the Fly legs and vice versa). Each sub-script owns its picker
# attestations, transcripts, and cleanup. Zero shell assembly by
# the owner beyond the in-task pickers/confirmations.
set -u

ROOT="$(CDPATH= cd -- "$(dirname -- "$0")/../.." && pwd)"
failures=0

echo "== acceptance-closure: Neon restore drill =="
"$ROOT/scripts/g6/restore-drill.sh" || failures=$((failures + 1))

echo "== acceptance-closure: Fly proofs (od5 + sprite-smoke) =="
"$ROOT/scripts/g6/fly-proofs.sh" || failures=$((failures + 1))

if [ "$failures" -ne 0 ]; then
  echo "acceptance-closure: completed with $failures failing part(s) — see transcripts above"
  exit 1
fi
echo "acceptance-closure: all parts passed"
