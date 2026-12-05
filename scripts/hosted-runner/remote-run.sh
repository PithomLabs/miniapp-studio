#!/usr/bin/env bash
# remote-run.sh — executes INSIDE the ephemeral runner (from the cloned
# checkout at the verified commit). Expects KERNEL_TEST_DATABASE_URL in
# env (secret-injected). Guard + 4 shards, same code as the local leg.
# Prints markers to stdout (captured into the owner-side transcript).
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
# Preflight gates (the kernel leg never enforced these; v1-v5 silent).
# Endpoint printed host-only (password stripped via userinfo cut).
EP_HOST="$(printf '%s' "$KERNEL_TEST_DATABASE_URL" | sed -E 's|.*://[^@]*@||; s|/.*||; s|:.*||')"
echo "runner: endpoint $EP_HOST"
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
echo "runner: warming module cache"
(cd "$ROOT/kernel" && go vet ./pgstore/ >/dev/null 2>&1) || { echo "runner: warmup failed" >&2; exit 3; }
echo "runner: shard guard"
# shellcheck source=../mompop/kernel-shards.sh
. "$ROOT/scripts/mompop/kernel-shards.sh"
[ -n "${KERNEL_TEST_DATABASE_URL:-}" ] || { echo "runner: KERNEL_TEST_DATABASE_URL unset" >&2; exit 2; }
kernel_shards_guard "$ROOT/kernel" || exit 2
echo "runner: guard clean, starting 4 shards"
export KERNEL_TEST_DATABASE_URL
kernel_shards_run "$ROOT/kernel" /dev/stdout
code=$?
echo "runner: shards done (exit $code)"
exit "$code"
