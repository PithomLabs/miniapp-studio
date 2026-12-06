#!/usr/bin/env bash
# remote-run-t2.sh — executes INSIDE the ephemeral runner (from the cloned
# checkout at the verified commit). Runs ONE T2 leg with t2-run.sh's argv
# replicated exactly (same pkgs, same -run pattern, same -timeout 30m —
# NO inflation, NO sharding). Expects TEST_DATABASE_URL (secret) +
# NEON_* (env) + T2_PATTERN (env). Prints redacted markers to stdout
# (captured into the owner-side transcript); NOTHING unredacted leaves
# the machine (Fly logs are org-visible).
set -u
trap 'echo RUNNER_EXITCODE=$?' EXIT
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
cd "$ROOT" || exit 1
# The golang image pins GOTOOLCHAIN=local (go1.27.1) while go.mod
# requires >=1.27.3 (v10 refused). Un-pin to Go's default auto-upgrade:
# GOSUMDB-verified, same trust as the module downloads below.
export GOTOOLCHAIN=auto
echo "runner: commit $(git rev-parse HEAD) image-go $(go version | awk '{print $3}') floor $(grep '^go ' go.mod | awk '{print $2}')"
if [ -n "${EXPECTED_COMMIT:-}" ] && [ "$(git rev-parse HEAD)" != "$EXPECTED_COMMIT" ]; then
  echo "runner: fingerprint mismatch (have $(git rev-parse HEAD), want $EXPECTED_COMMIT)" >&2
  exit 3
fi
if [ -z "${T2_PATTERN:-}" ]; then
  echo "runner: REFUSED (T2_PATTERN unset — dispatch must set the leg pattern)" >&2
  exit 3
fi
if [ -z "${TEST_DATABASE_URL:-}" ]; then
  echo "runner: REFUSED (TEST_DATABASE_URL unset — secret missing)" >&2
  exit 3
fi
# Preflight gates. Endpoint printed host-only (password stripped).
EP_HOST="$(printf '%s' "$TEST_DATABASE_URL" | sed -E 's|.*://[^@]*@||; s|/.*||; s|:.*||')"
echo "runner: endpoint $EP_HOST"
case "$TEST_DATABASE_URL" in *\?*) QRY="${TEST_DATABASE_URL#*\?}";; *) QRY="";; esac
MODE="$(printf '%s' "$QRY" | tr '&' '\n' | grep -i '^sslmode=' | tail -1 | cut -d= -f2- | tr 'A-Z' 'a-z')"
if [ "$MODE" != "verify-full" ]; then
  echo "runner: REFUSED (DSN sslmode=$MODE, want verify-full)" >&2
  exit 3
fi
echo "runner: tls verify-full confirmed"
cat > /tmp/vercheck.go <<'GOEOF'
package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/jackc/pgx/v5"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	conn, err := pgx.Connect(ctx, os.Getenv("TEST_DATABASE_URL"))
	if err != nil {
		fmt.Println("runner: version check connect failed:", err)
		os.Exit(3)
	}
	defer conn.Close(context.Background())
	var num int
	if err := conn.QueryRow(ctx, `SELECT current_setting('server_version_num')::int`).Scan(&num); err != nil {
		fmt.Println("runner: version check query failed:", err)
		os.Exit(3)
	}
	fmt.Printf("runner: server_version_num=%d major=%d\n", num, num/10000)
	if num/10000 != 18 {
		fmt.Println("runner: REFUSED (want PostgreSQL 18)")
		os.Exit(3)
	}
}
GOEOF
if ! go run /tmp/vercheck.go; then exit 3; fi
# Redaction: mirror mcp_redact (fixed-string replace of the DSN bytes,
# streamed) with the fail-closed selftest (mirror mcp_redact_selftest).
# Patterns live 0600 temp-only, shredded after.
PATTERNS="$(mktemp)" && chmod 600 "$PATTERNS"
printf '%s\n' "$TEST_DATABASE_URL" >"$PATTERNS"
redact() {
  python3 -c '
import sys
pats = [l.rstrip("\n") for l in open(sys.argv[1]) if l.strip()]
for line in sys.stdin:
    for p in pats:
        line = line.replace(p, "<redacted>")
    sys.stdout.write(line)
    sys.stdout.flush()
' "$PATTERNS"
}
if [ "$(printf '%s\n' "$TEST_DATABASE_URL" | redact)" != "<redacted>" ]; then
  shred -u "$PATTERNS" 2>/dev/null || rm -f "$PATTERNS"
  echo "runner: secret-hygiene refusal: redactor self-test failed" >&2
  exit 4
fi
# Package set COPIED from scripts/mcp/t2-run.sh (T2_PKGS): same 19 pkgs.
# If the source list changes, mirror it here (same discipline as the
# source file's own header). Pattern comes from T2_PATTERN (dispatch).
T2_PKGS=(./store/... ./server/... ./tools/... ./testdb/... ./runner/... ./spike/... ./sandbox/... ./cmd/studio/... ./broker/... ./invite/... ./capability/... ./attest/... ./automation/... ./availability/... ./w1pilot/... ./orch/... ./intake/... ./mcp/... ./grants/...)
echo "runner: leg pattern $T2_PATTERN (argv mirrors t2-run.sh: -p 1 -count 1 -race -timeout 30m -v)"
code=0
(set -o pipefail; go test -p 1 -count 1 -race -timeout 30m -run "$T2_PATTERN" -v "${T2_PKGS[@]}" 2>&1 | tee /tmp/t2raw.log | redact) || code=$?
{
  echo "=== T2 TALLY (pattern $T2_PATTERN) ==="
  grep -hE '^(ok|FAIL)\s' /tmp/t2raw.log | grep -v 'no tests to run' | sed -E 's/\s+/ /g' || true
  echo "tests: pass=$(grep -c '^--- PASS' /tmp/t2raw.log) fail=$(grep -c '^--- FAIL' /tmp/t2raw.log) race=$(grep -c 'WARNING: DATA RACE' /tmp/t2raw.log) panic=$(grep -c '^panic:' /tmp/t2raw.log)"
  echo "per-test results:"
  grep -hE -- '--- (PASS|FAIL|SKIP): ' /tmp/t2raw.log | sed -E 's/^[[:space:]]+//' || true
  echo "failed suites:"
  grep '^--- FAIL: ' /tmp/t2raw.log | sed 's/^--- FAIL: //' || true
  grep '^--- FAIL: ' /tmp/t2raw.log | sed 's/^--- FAIL: //; s/ (.*//' | sort -u | head -3 | while IFS= read -r fn; do
    [ -n "$fn" ] || continue
    echo "--- context $fn:"
    grep -m1 -B12 -A3 -- "--- FAIL: $fn (" /tmp/t2raw.log | head -16
  done
  echo "tally: combined=$code"
} | redact
shred -u "$PATTERNS" /tmp/t2raw.log 2>/dev/null || rm -f "$PATTERNS" /tmp/t2raw.log
exit "$code"
