#!/usr/bin/env bash
# Release gate umbrella, HERMETIC lane only: every hermetic §12 gate,
# one evidence pack. Database suites NEVER run here (the unit-root leg
# enforces the exact skip allowlist — any DB execution attempt fails
# the lane). The DB lane is `task release:gates:db` (local PG18 gate).
# Exit status is load-bearing: 0 iff every required gate passed.
#
#   task release:gates:hermetic
#
# Evidence: plans/evidence/v0-impl/gates-<ts>.log (per-gate PASS/FAIL
# + transcript paths). Transcripts: plans/evidence/v0-impl/gates-<ts>/.
set -u
cd "$(dirname "$0")/../.." || exit 1

TS="$(date -u +%Y%m%dT%H%M%SZ)"
EVDIR="${EVIDENCE_DIR:-plans/evidence/v0-impl}"
GATES_OUT="$EVDIR/gates-$TS.log"
GATES_TRDIR="$EVDIR/gates-$TS"
mkdir -p "$GATES_TRDIR"
HEAD="$(git rev-parse --short HEAD 2>/dev/null || echo unknown)"

# shellcheck source=./gates_lib.sh
. ./scripts/release/gates_lib.sh

{
echo "== release gates =="
echo "date: $TS head: $HEAD"
echo
} | tee "$GATES_OUT"

gate_run fmt sh -c 'test -z "$(gofmt -l . kernel/ t1/)"'
gate_run vet sh -c 'go vet ./... && (cd kernel && go vet ./...) && (cd t1 && go vet ./...)'
gate_run build sh -c 'go build ./... && (cd kernel && go build ./...) && (cd t1 && go build ./...)'
gate_run unit-root sh -c './scripts/ci/hermetic-gate.sh'
gate_run race-kernel sh -c 'task kernel:test'
gate_run race-t1 sh -c 'task t1:test'
# race-mompop removed P1-later (lanes moved to PithomLabs/miniapps):
# hermetic + Docker coverage lives in miniapps CI now, and Studio CI
# invokes the pinned checkout (ci.yml modules/nested-db jobs). The
# umbrella keeps Studio-tree gates only; no coverage dropped.
gate_run runtime-unit sh -c 'task runtime:test'
gate_run receipts sh -c 'go test ./receipts/ -count=1'
gate_run policy sh -c 'task policy:check'
gate_run scripts sh -c 'go test ./scripts/ -count=1'
gate_run admit sh -c 'go test ./admit/ -count=1'
gate_run admit-check sh -c 'task dev:admit:check'
gate_run catalogue-lock sh -c 'task release:catalogue-lock'
gate_run frozen-diff sh -c './scripts/release/frozen-diff.sh'
gate_run deploy sh -c 'go test ./deploy/ -count=1'

{
echo
echo "--- database lane (NOT RUN here; separate verdict) ---"
echo "db: task release:gates:db (local PG18 gate; hosted legs stay owner-terminal)"
} | tee -a "$GATES_OUT"

echo "evidence: $GATES_OUT"
gates_exit
