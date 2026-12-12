#!/usr/bin/env bash
# verdict-fixture.sh — bug3 §1/§5 acceptance: dispatch's per-leg
# verdict parse must (a) find RUNNER markers inside fly-log-prefixed
# lines, (b) scope counts to the authoritative remote section
# (interim sections excluded), (c) report T2=PASS/D1=NOT RUN when
# the machine wait timed out (124) during D1. The awk/grep pipeline
# below mirrors dispatch.sh verbatim — keep in sync when editing.
set -u
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT
LOG="$TMP/fly.log"
cat >"$LOG" <<'EOF'
--- remote output (kleg-test) [streamed capture] ---
2026-12-12T19:11:10Z app[m1] iad [info]shard-guard: exact-set OK (58 tests, 9 shards)
2026-12-12T19:11:10Z app[m1] iad [info]shard 1/9: exit=0
2026-12-12T19:11:10Z app[m1] iad [info]shard 2/9: exit=0
2026-12-12T19:11:10Z app[m1] iad [info]RUNNER_T2_EXIT=0
2026-12-12T19:20:00Z app[m1] iad [info]decision1-shards: exact-set OK (5 shards)
2026-12-12T19:20:00Z app[m1] iad [info]decision1-shard 1/5: durable exit=0
--- end remote output ---
--- interim polls (non-authoritative) ---
decision1-shard 1/5: durable exit=0
RUNNER_T2_EXIT=0
EOF

remote_section="$(awk '/^--- remote output/{f=1} f{print} /^--- end remote output/{f=0}' "$LOG")"
t2="$(printf '%s\n' "$remote_section" | grep -oE "RUNNER_T2_EXIT=[0-9]+" | tail -1 | cut -d= -f2)"
d1="$(printf '%s\n' "$remote_section" | grep -oE "RUNNER_D1_EXIT=[0-9]+" | tail -1 | cut -d= -f2)"
want_t2="$(printf '%s\n' "$remote_section" | grep -oE "exact-set OK \([0-9]+ tests, [0-9]+ shards\)" | tail -1 | grep -oE "[0-9]+ shards" | grep -oE "[0-9]+")"
got_t2="$(printf '%s\n' "$remote_section" | grep -cE "shard [0-9]+/[0-9]+: exit=" || true)"
want_d1="$(printf '%s\n' "$remote_section" | grep -oE "exact-set OK \([0-9]+ shards\)" | tail -1 | grep -oE "[0-9]+")"
got_d1="$(printf '%s\n' "$remote_section" | grep -cE "decision1-shard [0-9]+/[0-9]+: .* exit=" || true)"

FAIL=0
chk() { if [ "$2" = "$3" ]; then echo "VERDICT-FIXTURE ok: $1"; else echo "VERDICT-FIXTURE FAIL: $1 (want=$2 got=$3)"; FAIL=1; fi; }
chk "T2 marker found despite prefix" 0 "${t2:-MISSING}"
chk "D1 marker absent (NOT RUN)" "" "${d1:-}"
chk "want_t2 parsed" 9 "${want_t2:-}"
chk "got_t2 scoped to remote section (interim excluded)" 2 "${got_t2:-0}"
chk "want_d1 parsed" 5 "${want_d1:-}"
chk "got_d1 scoped (interim dup excluded)" 1 "${got_d1:-0}"
# Completeness must FAIL here (2/9 + 1/5): proves the assertion bites.
if [ "$got_t2" -lt "$want_t2" ] || [ "$got_d1" -lt "$want_d1" ]; then
  echo "VERDICT-FIXTURE ok: incomplete evidence detected (T2 $got_t2/$want_t2 D1 $got_d1/$want_d1)"
else
  echo "VERDICT-FIXTURE FAIL: incomplete evidence NOT detected"; FAIL=1
fi
# leg_line mirror (keep in sync with dispatch.sh) — exact printed
# lines for success / failure / NOT RUN (bug4 §2: the old
# concatenated expansions printed exit=11 for exit 1).
leg_line() { if [ -n "$2" ]; then echo "leg $1 (fly): exit=$2"; else echo "leg $1 (fly): NOT RUN"; fi; }
chk "echo 0/0 T2" "leg kernel:test:db (fly): exit=0" "$(leg_line kernel:test:db 0)"
chk "echo 0/0 D1" "leg live:decision1 (fly): exit=0" "$(leg_line live:decision1 0)"
chk "echo 1/0 T2" "leg kernel:test:db (fly): exit=1" "$(leg_line kernel:test:db 1)"
chk "echo 1/empty D1 NOT RUN" "leg live:decision1 (fly): NOT RUN" "$(leg_line live:decision1 '')"
chk "echo 124 T2" "leg kernel:test:db (fly): exit=124" "$(leg_line kernel:test:db 124)"

[ "$FAIL" -eq 0 ] && echo "VERDICT-FIXTURE PASS" || echo "VERDICT-FIXTURE FAIL"
exit "$FAIL"
