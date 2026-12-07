#!/usr/bin/env bash
# test-db.sh <module-dir> <dsn-env> — full `go test -race` for one Go
# module against disposable Docker PG18. Spins an isolated container
# on a random loopback port, waits for readiness, exports the DSN
# env var for the child only, runs the suite, then reaps the
# container even on failure (trap). The password is a local-only
# disposable constant (never printed); production/Neon is never
# touched here. Callers: task runtime:test:db, task mompop:host:test.
set -uo pipefail
HERE="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)"
ROOT="$(CDPATH= cd -- "$HERE/../.." && pwd)"
MODDIR="${1:?usage: test-db.sh <module-dir> <dsn-env>}"
DSNENV="${2:?usage: test-db.sh <module-dir> <dsn-env>}"
NAME="ap1-pg18-$$"
PW="disposable-local-pw"

cleanup() { docker rm -f "$NAME" >/dev/null 2>&1 || true; }
trap cleanup EXIT

command -v docker >/dev/null 2>&1 || { echo "test-db: docker unavailable" >&2; exit 3; }
docker run -d --rm --name "$NAME" -e POSTGRES_PASSWORD="$PW" \
  -e POSTGRES_DB=testdb -p '127.0.0.1::5432' postgres:18-alpine >/dev/null || {
  echo "test-db: container start failed" >&2; exit 1
}
for _ in $(seq 1 60); do
  if docker exec "$NAME" pg_isready -U postgres >/dev/null 2>&1; then break; fi
  sleep 1
done
docker exec "$NAME" pg_isready -U postgres >/dev/null 2>&1 || {
  echo "test-db: container never became ready" >&2; exit 1
}
PORT="$(docker port "$NAME" 5432 | head -1 | sed 's/.*://')"
[ -n "$PORT" ] || { echo "test-db: no mapped port" >&2; exit 1; }
export "$DSNENV"="postgres://postgres:$PW@127.0.0.1:$PORT/testdb?sslmode=disable"
# -p 1: test packages share the ONE disposable database by design
# (single DSN contract; per-test TRUNCATE assumes no interleave),
# so packages run serially. Deterministic ordering, no flakes.
(cd "$ROOT/$MODDIR" && go test -p 1 ./... -race -count=1)
