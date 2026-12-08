#!/usr/bin/env bash
# sos-bootstrap.sh — V2P0-04 proof: from an empty Docker PG18 volume,
# provision, migrate to latest (incl. 000055 SOS core), health-check,
# backup, drop, restore, and re-verify. Self-cleaning (trap removes
# the container = best-effort; owner labels below are the guarantee —
# a SIGKILL'd run reconciles at the next sweep). Evidence: caller
# redirects stdout to the vN log.
# Zero-CLI entry: `task vision:sos:bootstrap`.
set -u
# Lifecycle identity (contract §1): owner pid + /proc starttime
# (field 22, paren-aware) + boot id; "unknown" degrades safe.
STARTNS="$(sed 's/.*) //' "/proc/$$/stat" 2>/dev/null | awk '{print $20}')"
[ -n "$STARTNS" ] || STARTNS="unknown"
BOOT="$(cat /proc/sys/kernel/random/boot_id 2>/dev/null || echo unknown)"
RAND="$(od -An -tx1 -N3 /dev/urandom 2>/dev/null | tr -d ' \n')"
[ -n "$RAND" ] || RAND="norand"
NAME="vision-sos-bootstrap-$$-${RAND}"
PORT="${SOS_PORT:-5555}"
PASS="vision-sos-proof"
# Canonical PG18 digest (same identity as testlifecycle.PostgresImage;
# refresh deliberately, all copies at once — pinned equal by test).
PGIMAGE="postgres@sha256:0115267ab5a509022df9319c77be365cef335adb71556c75f60f5360ee247e71"
cleanup() { docker rm -f "$NAME" >/dev/null 2>&1 || true; }
trap cleanup EXIT INT TERM
fail() { echo "BOOTSTRAP FAIL: $*"; exit 1; }

command -v docker >/dev/null || fail "docker missing"
command -v go >/dev/null || fail "go missing"
[ -z "$(docker ps -q -f "name=^${NAME}$")" ] || fail "stale container $NAME"
docker run -d --name "$NAME" \
  --label studio.devtest.managed=true \
  --label "studio.devtest.pid=$$" \
  --label "studio.devtest.startns=$STARTNS" \
  --label "studio.devtest.boot=$BOOT" \
  --label studio.devtest.lane=sos \
  -e "POSTGRES_PASSWORD=$PASS" \
  -p "127.0.0.1:${PORT}:5432" "$PGIMAGE" >/dev/null || fail "docker run"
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
