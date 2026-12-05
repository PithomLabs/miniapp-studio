#!/usr/bin/env bash
# shard-tally-test.sh — stub-go regression for kernel_shards_run tally
# (v12: exit-0 alone is unverifiable under Fly's tail window). Proves:
# per-shard exit capture through pipefail+tee, tally counts/names, and
# failure excerpts. No Docker, no Neon, no Fly.
set -u
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
# shellcheck source=kernel-shards.sh
. "$ROOT/scripts/mompop/kernel-shards.sh"

STUB="$(mktemp -d)"
trap 'rm -rf "$STUB"' EXIT
cat > "$STUB/go" <<'EOF'
#!/usr/bin/env bash
# canned 'go test -v': contents driven by per-call counter
n="$(cat "$GO_PTR" 2>/dev/null || echo 1)"
echo $((n + 1)) >"$GO_PTR"
echo "=== RUN   TestShard${n}A"
echo "--- PASS: TestShard${n}A (0.01s)"
if [ "$n" = "$GO_FAIL_ON" ]; then
  echo "=== RUN   TestShard${n}B"
  echo "--- FAIL: TestShard${n}B (0.02s)"
  echo "    stub_test.go:1: canned boom"
  echo "FAIL"
  exit 1
fi
echo "=== RUN   TestShard${n}C"
echo "--- PASS: TestShard${n}C (0.01s)"
echo "ok      stub 0.03s"
exit 0
EOF
chmod +x "$STUB/go"
export PATH="$STUB:$PATH" GO_PTR="$STUB/ptr" GO_FAIL_ON=2
KSH_S1='.'; KSH_S2='.'; KSH_S3='.'; KSH_S4='.'
KDIR="$(mktemp -d)"
LOG="$STUB/run.log"
echo 1 >"$GO_PTR"
export KERNEL_TEST_DATABASE_URL="postgres://stub/stub?sslmode=verify-full"
code=0
kernel_shards_run "$KDIR" "$LOG" || code=$?
rmdir "$KDIR"
fail=0
want() { if grep -qF -- "$1" "$LOG"; then echo "TALLY-TEST PASS: $2"; else echo "TALLY-TEST FAIL: $2 (missing: $1)"; fail=1; fi; }
[ "$code" = 1 ] && echo "TALLY-TEST PASS: combined exit 1" || { echo "TALLY-TEST FAIL: combined exit (want 1 got $code)"; fail=1; }
want "S1: exit=0 pass=2 fail=0" "S1 tallied green with 2 suites"
want "S2: exit=1 pass=1 fail=1" "S2 tallied red with fail count"
want "TestShard2A" "S2 passing suite named"
want "S3: exit=0" "S3 tallied green"
want "S4: exit=0" "S4 tallied green"
want "tally: combined=1" "combined tally line"
want "canned boom" "failure excerpt in tally window"
want "S2 failed: TestShard2B" "failed-suite names line"
want "--- context TestShard2B:" "per-failure context header"
want "shard S2: exit=1" "per-shard exit line"
want "panic=0 dur=0s suites=" "dur field in tally (stub runs <1s)"
[ "$fail" = 0 ] && echo "TALLY-TEST: all green"
exit "$fail"
