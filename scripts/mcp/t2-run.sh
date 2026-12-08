#!/usr/bin/env bash
# MCP2 T2: run the disposable-DB legs (tools agent tests, mcp live
# tests) via direct `go test` with binding-derived child env. Zero
# manual exports: branch binding resolves from METADATA_FILE + DSN_FILE
# (dev:bind outputs; override via MCP_DEV_METADATA / MCP_DEV_DSN).
# Each leg tees a redacted transcript to the next free
# plans/evidence/wu-mcp2/t2-<leg>-vN.log (never overwrites).
# OWNER TERMINAL ONLY (needs a bound Neon branch). Prints each log
# path. DSN bytes never touch stdout or logs (redacted + verified).
#
# NOTE (P7-2 cutover): this script previously shelled through
# `studio dev test --db-only` file handoff. `dev test` is now the
# local-Docker gate (Neon flags refused) and `dev test-neon` runs a
# fixed narrow package set (testdb/store/cmd/studio) that excludes
# the T2 legs (tools/mcp/r0 + broad TestAgent/TestLive matches).
# The old hosted executor (runDevTestLegacy) survives in cmd/studio
# but is unreachable. So T2 drives `go test` itself, replicating the
# pre-cutover behavior exactly: same argv shape (devTestArgv +
# effectiveTimeout), same package set (dbTestPackages, cmd/studio/
# dev.go — the Go completeness test keeps the SOURCE honest; if that
# list changes, mirror it here), same 9-var child env contract
# (childEnvFromBinding, cmd/studio/devtestneon.go), same production
# refusal (dbenv RefuseProductionBranch). No preflight (the legacy
# path had none); the T1 hermetic legs + `task dev:test` local gate
# upstream (`task dev:test:release`) are the Docker-first proof.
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

# Child env from the binding files. Mirrors childEnvFromBinding
# (cmd/studio/devtestneon.go:142) exactly: same 9 vars, same join
# rules, same production refusal (dbenv/production.go: empty name,
# production|prod denylist, platform-protected — any one refuses).
# Python emits newline-separated KEY=VALUE pairs (no eval, no quoting
# games; Neon IDs/hostnames/names never contain newlines); branch/
# project names print to the log (non-secret).
_meta_env="$(METADATA="$METADATA" python3 -c '
import json, os, sys
with open(os.environ["METADATA"]) as f:
    b = json.load(f)
name = (b.get("branch_name") or "").strip()
if not name:
    sys.exit("t2: refusing branch with unknown identity (re-run dev:bind to record it)")
if name.lower() in ("production", "prod"):
    sys.exit("t2: refusing denylisted branch name %r (bind a development branch instead)" % name)
if b.get("protected"):
    sys.exit("t2: refusing platform-protected branch %r (bind a development branch instead)" % name)
pairs = [
    ("NEON_PROJECT_ID", b.get("project_id", "")),
    ("NEON_BRANCH_ID", b.get("branch_id", "")),
    ("NEON_PARENT_BRANCH", b.get("parent_branch", "")),
    ("NEON_ENDPOINT_HOSTS", ",".join(b.get("endpoint_hosts") or [])),
    ("NEON_PROJECT_NAME", b.get("project_name", "")),
    ("NEON_BRANCH_NAME", name),
    ("NEON_BRANCH_PROTECTED", "false"),
]
sys.stdout.write("\n".join("%s=%s" % p for p in pairs))
' 2>&1)" || { _rc=$?; rm -f "$PATTERNS"; mcp_err "binding refused: $_meta_env"; exit "$_rc"; }
while IFS= read -r _pair; do
  [ -n "$_pair" ] || continue
  export "${_pair%%=*}"="${_pair#*=}"
done <<<"$_meta_env"
export TEST_DATABASE_URL="$DSN"
_meta_env=""

# Pre-cutover hosted package set (dbTestPackages, cmd/studio/dev.go).
T2_PKGS=(./store/... ./server/... ./tools/... ./testdb/... ./runner/... ./spike/... ./sandbox/... ./cmd/studio/... ./broker/... ./invite/... ./capability/... ./attest/... ./automation/... ./availability/... ./w1pilot/... ./orch/... ./intake/... ./mcp/... ./grants/...)

run_leg() {
  _stem="$1" _pattern="$2"
  _log="$(mcp_next_log "$_stem")" || return 2
  mcp_log_header "$_log" "task mcp:t2 ($_stem)"
  printf '# branch: %s\n' "$NEON_BRANCH_NAME" >>"$_log"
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
  # Argv mirrors the pre-cutover hosted path (devTestArgv -p 1 -count 1
  # -v, effectiveTimeout 30m for db legs, -race): -race now precedes
  # the package list (unambiguous build flag position).
  (cd "$ROOT" && go test -p 1 -count 1 -race -timeout 30m \
    -run "$_pattern" -v "${T2_PKGS[@]}") 2>&1 | mcp_redact "$PATTERNS" | tee /dev/stderr >>"$_log"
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
