#!/usr/bin/env bash
# Release gate umbrella: every hermetic §12 gate, one evidence pack.
# Owner-terminal legs (Neon, Fly, CI dry-run) are NAMED, never run.
# Exit status is load-bearing: 0 iff every required gate passed.
#
#   task release:gates
#
# Evidence: plans/evidence/v0-impl/gates-<ts>.log (per-gate PASS/FAIL
# + transcript paths). Transcripts: plans/evidence/v0-impl/gates-<ts>/.
set -u
cd "$(dirname "$0")/../.." || exit 1

TS="$(date -u +%Y%m%dT%H%M%SZ)"
EVDIR="plans/evidence/v0-impl"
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

gate_run fmt sh -c 'test -z "$(gofmt -l . kernel/ t1/ miniapps/)"'
gate_run vet sh -c 'go vet ./... && (cd kernel && go vet ./...) && (cd t1 && go vet ./...) && (cd miniapps/mom_n_pop/estimator && go vet ./...)'
gate_run build sh -c 'go build ./... && (cd kernel && go build ./...) && (cd t1 && go build ./...) && (cd miniapps/mom_n_pop/estimator && go build -o /tmp/est-gate .)'
gate_run unit-root sh -c 'go test ./... -count=1'
gate_run race-kernel sh -c 'task kernel:test'
gate_run race-t1 sh -c 'task t1:test'
gate_run race-mompop sh -c 'task mompop:test'
gate_run mcp sh -c 'task mcp:test'
gate_run policy sh -c 'task policy:check'
gate_run scripts sh -c 'go test ./scripts/ -count=1'
gate_run admit sh -c 'go test ./admit/ -count=1'
gate_run deploy sh -c 'go test ./deploy/ -count=1'

{
echo
echo "--- owner-terminal (NOT RUN here) ---"
echo "neon-integration: task kernel:test:db + task dev:test (PG18; PG16 retired 2026-12-04)"
echo "miniapps-neon: task mompop:test:db + task mompop:indep:probe (ESTIMATOR_DATABASE_URL)"
echo "t1-live: task t1:test:db (TEST_DATABASE_URL + NEON policy)"
echo "mcp-live: task mcp:t2"
echo "ci-dry-run: scratch-branch push (owner-optional per tb10)"
echo "migrations-neon: task dev:init + task dev:migrate on the release branch"
} | tee -a "$GATES_OUT"

echo "evidence: $GATES_OUT"
gates_exit
