#!/usr/bin/env bash
# MCP2 T2: run the disposable-DB legs (tools agent tests, mcp live
# tests) through `studio dev test` file handoff. Zero manual exports:
# branch binding resolves from METADATA_FILE + DSN_FILE (dev:bind
# outputs; override via MCP_DEV_METADATA / MCP_DEV_DSN). Each leg
# tees a redacted transcript to the next free
# plans/evidence/wu-mcp2/t2-<leg>-vN.log (never overwrites).
# OWNER TERMINAL ONLY (needs a bound Neon branch). Prints each log
# path. DSN bytes never touch stdout or logs (redacted + verified).
set -uo pipefail
HERE="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)"
# shellcheck source=lib.sh
. "$HERE/lib.sh"

mcp_need go python3

LEG="${1:-all}"
case "$LEG" in
  tools|mcp|all) ;;
  *) mcp_err "usage: t2-run.sh [tools|mcp|all]"; exit 2 ;;
esac

ROOT="$(mcp_repo_root)" || exit 2
resolve() {
  _p="$1"
  case "$_p" in
    /*) printf '%s\n' "$_p" ;;
    ./*) printf '%s\n' "$ROOT/${_p#./}" ;;
    *) printf '%s\n' "$ROOT/$_p" ;;
  esac
}
METADATA="$(resolve "${MCP_DEV_METADATA:-$HOME/.config/miniapp-studio/dev-neon.json}")"
DSN_FILE="$(resolve "${MCP_DEV_DSN:-$HOME/.config/miniapp-studio/dev.dsn}")"
for _f in "$METADATA" "$DSN_FILE"; do
  [ -f "$_f" ] || { mcp_err "missing dev binding file: $_f (run task dev:bind first)"; exit 2; }
done

: "${MCP_EVIDENCE_DIR:=$ROOT/plans/evidence/wu-mcp2}"
export MCP_EVIDENCE_DIR

# Secrets sidecar for transcript redaction (0600, temp only, shredded
# after). The DSN value lives in shell vars/files only — never echoed.
DSN="$(cat "$DSN_FILE")"
PATTERNS="$(mktemp)" || { mcp_err "mktemp failed"; exit 1; }
chmod 600 "$PATTERNS"
printf '%s\n' "$DSN" >"$PATTERNS"

run_leg() {
  _stem="$1" _pattern="$2"
  _log="$(mcp_next_log "$_stem")" || return 2
  mcp_log_header "$_log" "task mcp:t2 ($_stem)"
  # Fail-closed canary: never stream past a broken redactor.
  if [ -n "$DSN" ] && ! mcp_redact_selftest "$PATTERNS" "$DSN"; then
    rm -f "$_log" "$PATTERNS"
    mcp_err "secret-hygiene refusal: redactor self-test failed (nothing written)"
    exit 4
  fi
  # Stream redacted output to the terminal DURING the leg (stderr;
  # stdout stays machine-clean for the log path below) while the
  # identical bytes append to the versioned log. Redaction precedes
  # the tee, so the terminal only ever sees post-redaction bytes.
  (cd "$ROOT" && go run ./cmd/studio dev test --db-only \
    --metadata-file "$METADATA" --dsn-file "$DSN_FILE" \
    --run "$_pattern" -v -- -race) 2>&1 | mcp_redact "$PATTERNS" | tee /dev/stderr >>"$_log"
  _status=$?
  if [ -n "$DSN" ] && grep -qF "$DSN" "$_log"; then
    rm -f "$_log" "$PATTERNS"
    mcp_err "secret-hygiene refusal: transcript would leak DSN (nothing written)"
    exit 4
  fi
  printf '%s\n' "$_log"
  return "$_status"
}

FAILED=""
case "$LEG" in
  tools|all)
    run_leg t2-tools TestAgent || FAILED="$FAILED tools"
    ;;
esac
case "$LEG" in
  mcp|all)
    run_leg t2-mcp TestLive || FAILED="$FAILED mcp"
    ;;
esac
rm -f "$PATTERNS"
DSN=""
if [ -n "$FAILED" ]; then
  mcp_err "T2 leg(s) failed:$FAILED (see logs above)"
  exit 1
fi
