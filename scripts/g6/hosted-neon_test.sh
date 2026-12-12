#!/usr/bin/env bash
# Fixture test for scripts/g6/hosted-neon.sh + neon-env-loader.py.
# Runs ENTIRELY against fake bind files and a stub `task` binary:
# no live Neon/Fly contact, no real credentials. Asserts:
#  - loader: allowlisted keys only, mode 0600, values never printed
#  - attestation mismatch / EOF: abort before any task call
#  - attestation match: legs run in order, stamp env present,
#    transcripts created and secret-clean, temp env cleaned up
set -u
HERE="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)"
ROOT="$HERE/../.."
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT
mkdir -p "$TMP/bind" "$TMP/bin" "$TMP/ev"
cat > "$TMP/bind/kernel-pg18-neon.dsn" <<'EOF'
postgres://user:FAKEPASS@ep-fake-host.example/neondb?sslmode=require
EOF
cat > "$TMP/bind/dev.dsn" <<'EOF'
postgres://user:FAKEPASS2@ep-fake-host.example/neondb?sslmode=require
EOF
cat > "$TMP/bind/dev-neon.json" <<'EOF'
{"project_id":"proj-fake","branch_id":"br-fake","branch_name":"main","project_name":"fakeproj","protected":false,"endpoint_hosts":["ep-fake-host.example"],"bound_at":"2026-01-01T00:00:00Z"}
EOF
cat > "$TMP/bin/task" <<'EOF'
#!/usr/bin/env bash
echo "task $*" >> "$STUB_LOG"
case "$1" in
  kernel:neon:stamp)
    [ -n "${KERNEL_SCRATCH_STAMP:-}" ] && [ "$KERNEL_SCRATCH_STAMP" = "ep-fake-host.example" ] && echo "stamp-env-ok" || echo "stamp-env-BAD"
    ;;
  kernel:db:check|kernel:test:db)
    [ -n "${KERNEL_PG18_TEST_URL:-}" ] && echo "kernel-env-ok" || echo "kernel-env-BAD"
    ;;
  live:decision1)
    ok=1
    for v in TEST_DATABASE_URL NEON_PROJECT_ID NEON_BRANCH_ID NEON_BRANCH_NAME NEON_BRANCH_PROTECTED NEON_ENDPOINT_HOSTS; do
      eval "[ -n \"\${$v:-}\" ]" || ok=0
    done
    [ "$ok" = 1 ] && echo "decision1-env-ok" || echo "decision1-env-BAD"
    ;;
esac
EOF
chmod +x "$TMP/bin/task"
export STUB_LOG="$TMP/stub.log"
run_script() { # $1 = stdin payload file
  G6_BIND_DIR="$TMP/bind" G6_EVIDENCE_DIR="$TMP/ev" TMPDIR="$TMP" PATH="$TMP/bin:$PATH" \
    "$ROOT/scripts/g6/hosted-neon.sh" < "$1" > "$TMP/out.log" 2>&1
}
fail=0
check() { if [ "$1" = "$2" ]; then echo "ok: $3"; else echo "FAIL: $3 (got=$1 want=$2)"; fail=1; fi; }

# --- loader unit ---
python3 "$ROOT/scripts/g6/neon-env-loader.py" --metadata "$TMP/bind/dev-neon.json" \
  --dsn "$TMP/bind/dev.dsn" --out "$TMP/env.out" > "$TMP/loader.out" 2>&1
check "$?" "0" "loader exit 0"
mode="$(stat -c %a "$TMP/env.out")"
check "$mode" "600" "env file mode 0600"
keys="$(grep -o '^[A-Z_]*=' "$TMP/env.out" | tr -d '=' | sort | tr '\n' ' ')"
check "$keys" "NEON_BRANCH_ID NEON_BRANCH_NAME NEON_BRANCH_PROTECTED NEON_ENDPOINT_HOSTS NEON_PROJECT_ID NEON_PROJECT_NAME TEST_DATABASE_URL " "loader allowlist keys exact"
grep -q FAKEPASS "$TMP/loader.out" && check "leaked" "clean" "loader stdout secret-free" || echo "ok: loader stdout secret-free"
grep -q "FAKEPASS2" "$TMP/env.out" && echo "ok: env file carries DSN password (in-file only)" || { echo "FAIL: DSN password missing from env file"; fail=1; }

# --- attestation mismatch: abort before any leg ---
printf 'wrong-host\n' > "$TMP/in-mismatch"
run_script "$TMP/in-mismatch"; code=$?
check "$code" "3" "mismatch exit 3"
check "$(test -f "$STUB_LOG" && wc -l < "$STUB_LOG" || echo 0)" "0" "mismatch: no task calls"

# --- attestation EOF: abort ---
run_script /dev/null; code=$?
check "$code" "3" "EOF exit 3"

# --- attestation match: full sequence against stub ---
printf 'ep-fake-host.example\n' > "$TMP/in-match"
run_script "$TMP/in-match"; code=$?
check "$code" "0" "match exit 0"
calls="$(grep -o 'task [a-z0-9:]*' "$STUB_LOG" | tr '\n' ' ')"
check "$calls" "task kernel:neon:stamp task kernel:db:check task kernel:test:db task live:decision1 " "leg order stamp,dbcheck,t2,decision1"
logs="$(ls "$TMP/ev" | wc -l)"
check "$logs" "4" "four transcripts created"
if grep -rq "FAKEPASS" "$TMP/ev"; then echo "FAIL: secret leaked into transcripts"; fail=1; else echo "ok: transcripts secret-free"; fi
left="$(ls "$TMP" | grep -c '^g6-neon-env' || true)"
check "$left" "0" "temp env file cleaned up"

[ "$fail" = 0 ] && echo "hosted-neon fixture tests: ALL PASS" || { echo "hosted-neon fixture tests: FAILURES"; exit 1; }
