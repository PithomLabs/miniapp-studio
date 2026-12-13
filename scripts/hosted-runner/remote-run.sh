#!/usr/bin/env bash
# remote-run.sh — executes INSIDE the ephemeral runner (from the cloned
# checkout at the verified commit). Expects KERNEL_TEST_DATABASE_URL in
# env (secret-injected). Runs the SAME shard runners as the local leg:
# kernel T2 (scripts/kernel/shards.py, exact-set guard) then decision1
# (scripts/live/decision1.py), sequentially, tallying BOTH legs so
# neither hides the other. Prints markers to stdout (captured into
# the owner-side transcript).
set -u
trap 'echo RUNNER_EXITCODE=$?' EXIT
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
cd "$ROOT" || exit 1
# Pinned image is golang:1.27.3-bookworm BY DIGEST (dispatch.sh):
# toolchain matches the go.mod floor exactly — no auto-download,
# GOTOOLCHAIN=local fails loud on any future floor bump instead.
export GOTOOLCHAIN=local
command -v python3 >/dev/null || (apt-get update -qq && apt-get install -y -qq python3 >/dev/null 2>&1)
command -v python3 >/dev/null || { echo "runner: REFUSED (no python3 in image)" >&2; exit 3; }
echo "runner: commit $(git rev-parse HEAD) image-go $(go version | awk '{print $3}') floor $(grep '^go ' go.mod | awk '{print $2}')"
if [ -n "${EXPECTED_COMMIT:-}" ] && [ "$(git rev-parse HEAD)" != "$EXPECTED_COMMIT" ]; then
  echo "runner: fingerprint mismatch (have $(git rev-parse HEAD), want $EXPECTED_COMMIT)" >&2
  exit 3
fi
# Preflight gates (the kernel leg never enforced these; v1-v5 silent).
# Endpoint printed host-only (password stripped via userinfo cut).
EP_HOST="$(printf '%s' "$KERNEL_TEST_DATABASE_URL" | sed -E 's|.*://[^@]*@||; s|/.*||; s|:.*||')"
echo "runner: endpoint $EP_HOST"
if [ -n "${EXPECTED_STAMP_HOST:-}" ] && [ "$EP_HOST" != "$EXPECTED_STAMP_HOST" ]; then
  echo "runner: REFUSED (endpoint host $EP_HOST != picker-attested stamp host)" >&2
  exit 3
fi
case "$EP_HOST" in
  *-pooler.*)
    echo "runner: REFUSED (pooler endpoint: transaction pooling breaks K6 advisory locks; rebind the direct endpoint)" >&2
    exit 3
    ;;
esac
case "$KERNEL_TEST_DATABASE_URL" in *\?*) QRY="${KERNEL_TEST_DATABASE_URL#*\?}";; *) QRY="";; esac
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
	conn, err := pgx.Connect(ctx, os.Getenv("KERNEL_TEST_DATABASE_URL"))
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
(cd "$ROOT/kernel" && go run /tmp/vercheck.go) || exit 3
echo "$(date -u +%FT%TZ) runner: phase vercheck-done (vet warmup deleted, bug3 §3)"
echo "runner: shard guard"
[ -n "${KERNEL_TEST_DATABASE_URL:-}" ] || { echo "runner: KERNEL_TEST_DATABASE_URL unset" >&2; exit 2; }
python3 "$ROOT/scripts/kernel/shards.py" guard || exit 2
echo "runner: guard clean, starting T2 shards"
echo "$(date -u +%FT%TZ) runner: phase T2-start leg_budget=600s"
export KERNEL_TEST_DATABASE_URL
if [ -n "${EXPECTED_STAMP_HOST:-}" ]; then export KERNEL_SCRATCH_STAMP="$EXPECTED_STAMP_HOST"; fi
# Per-leg budget (bug4 derivation from complete v2 run):
# cumulative slowness binds HERE first; per-shard 600s hang
# bounds remain inner limits. On leg timeout the marker records
# 124 and decision1 still runs (independent verdicts).
timeout 600s python3 "$ROOT/scripts/kernel/shards.py" run
t2=$?
echo "RUNNER_T2_EXIT=$t2"
echo "$(date -u +%FT%TZ) runner: T2 done (exit $t2)"
# decision1 leg (same machine, same secret): TEST_DATABASE_URL alias
# + allowlisted NEON_* passthrough env (non-secret identifiers).
export TEST_DATABASE_URL="$KERNEL_TEST_DATABASE_URL"
echo "$(date -u +%FT%TZ) runner: phase D1-start leg_budget=300s (t1 vet warmup deleted, bug3 §3)"
echo "runner: decision1 shards"
(cd "$ROOT/t1" && timeout 300s python3 ../scripts/live/decision1.py)
d1=$?
echo "RUNNER_D1_EXIT=$d1"
echo "$(date -u +%FT%TZ) runner: decision1 done (exit $d1)"
if [ "$t2" -eq 0 ] && [ "$d1" -eq 0 ]; then exit 0; fi
exit 1
