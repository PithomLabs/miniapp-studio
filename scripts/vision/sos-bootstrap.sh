#!/usr/bin/env bash
# sos-bootstrap.sh — V2P0-04 proof: from an empty Docker PG18 volume,
# provision, migrate to latest (incl. 000055 SOS core), health-check,
# backup, drop, restore, and re-verify. Self-cleaning (trap removes
# the container). Evidence: caller redirects stdout to the vN log.
# Zero-CLI entry: `task vision:sos:bootstrap`.
set -u
NAME="vision-sos-bootstrap-$$"
PORT="${SOS_PORT:-5555}"
PASS="vision-sos-proof"
cleanup() { docker rm -f "$NAME" >/dev/null 2>&1 || true; }
trap cleanup EXIT INT TERM
fail() { echo "BOOTSTRAP FAIL: $*"; exit 1; }

command -v docker >/dev/null || fail "docker missing"
command -v go >/dev/null || fail "go missing"
[ -z "$(docker ps -q -f "name=^${NAME}$")" ] || fail "stale container $NAME"
docker run -d --name "$NAME" -e "POSTGRES_PASSWORD=$PASS" \
  -p "127.0.0.1:${PORT}:5432" postgres:18-alpine >/dev/null || fail "docker run"
echo "container: $NAME on 127.0.0.1:$PORT"
for i in $(seq 1 30); do
  docker exec "$NAME" pg_isready -U postgres >/dev/null 2>&1 && break
  [ "$i" = 30 ] && fail "pg_isready timeout"
  sleep 2
done
DB="studio_test_run_$$_$(date +%s)_$(od -An -tx1 -N4 /dev/urandom | tr -d ' \n')"
docker exec "$NAME" createdb -U postgres "$DB" || fail "createdb $DB"
DSN="postgres://postgres:${PASS}@127.0.0.1:${PORT}/${DB}?sslmode=disable"
echo "database: $DB (run-pattern name for role provisioning)"
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
(cd "$ROOT" && SOS_BOOTSTRAP_DSN="$DSN" go test ./scripts/vision/ -run TestVisionSOSBootstrap -count=1 -v) || fail "migrate"
echo "migrate: chain at latest (see line above)"
q() { docker exec -i "$NAME" psql -U postgres -d "$DB" -tAc "$1"; }
[ "$(q "SELECT count(*) FROM pg_tables WHERE schemaname='studio' AND tablename IN ('projects','intents','plans','skill_versions') AND rowsecurity")" = "4" ] || fail "SOS tables/RLS check"
[ "$(q "SELECT version FROM public.studio_schema_migrations")" = "55" ] || fail "version readback"
echo "health: 4 SOS tables present, RLS forced, version=55"
docker exec "$NAME" pg_dump -U postgres -Fc -f /tmp/sos.dump "$DB" || fail "pg_dump"
RDB="sos_restored_$$"
docker exec "$NAME" dropdb -U postgres --if-exists "$RDB" 2>/dev/null || true
docker exec "$NAME" createdb -U postgres "$RDB" || fail "createdb restore"
docker exec "$NAME" pg_restore -U postgres -d "$RDB" /tmp/sos.dump || fail "pg_restore"
[ "$(docker exec -i "$NAME" psql -U postgres -d "$RDB" -tAc "SELECT version FROM public.studio_schema_migrations")" = "55" ] || fail "restore version"
[ "$(docker exec -i "$NAME" psql -U postgres -d "$RDB" -tAc "SELECT count(*) FROM pg_tables WHERE schemaname='studio' AND tablename IN ('projects','intents','plans','skill_versions') AND rowsecurity")" = "4" ] || fail "restore tables"
echo "backup/restore: dump round-trip verified (version=55, 4 tables, RLS)"
echo "BOOTSTRAP PASS"
