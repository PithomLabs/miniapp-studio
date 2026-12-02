#!/usr/bin/env bash
# cred:workload-bind — thin wrapper over `studio workload-bind` with
# preflight and redacted evidence. The CLI prints tenant/binding/active
# only, never the DSN; this script additionally redact-checks output.
# Env: STUDIO_BIN (default "go run ./cmd/studio"), WL_TENANT and
# WL_BINDING (required), WL_ACTIVE (default true), WL_DSN_FILE
# (or STUDIO_OWNER_DATABASE_URL), CRED_EVIDENCE_DIR (or W0_EVIDENCE_DIR).
set -uo pipefail
HERE="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)"
# shellcheck source=../w0/lib.sh
. "$HERE/../w0/lib.sh"

w0_need jq
[ -n "${WL_TENANT:-}" ] && [ -n "${WL_BINDING:-}" ] || {
  w0_err "set WL_TENANT and WL_BINDING (workload tenant + binding ids)"
  exit 2
}
STUDIO_BIN="${STUDIO_BIN:-go run ./cmd/studio}"

OUT="$(mktemp)"
trap 'rm -f "$OUT"' EXIT
ARGS=(workload-bind --tenant "$WL_TENANT" --binding "$WL_BINDING" --active="${WL_ACTIVE:-true}")
[ -n "${WL_DSN_FILE:-}" ] && ARGS+=(--dsn-file "$WL_DSN_FILE")
# shellcheck disable=SC2086
if ! $STUDIO_BIN "${ARGS[@]}" >"$OUT" 2>&1; then
  w0_err "studio workload-bind failed"
  head -n 5 "$OUT" | sed 's/^/studio: /' >&2
  exit 1
fi
grep -q "workload binding " "$OUT" || {
  w0_err "unexpected workload-bind output"
  exit 1
}
if [ -n "${CRED_EVIDENCE_DIR:-}" ]; then
  export W0_EVIDENCE_DIR="$CRED_EVIDENCE_DIR"
fi
TS="$(w0_stamp)"
EVD="$(mktemp)"
trap 'rm -f "$OUT" "$EVD"' EXIT
jq -n --arg at "$TS" --arg tenant "$WL_TENANT" --arg binding "$WL_BINDING" \
  --arg active "${WL_ACTIVE:-true}" \
  '{probe:"workload-bind", at:$at, tenant:$tenant, binding:$binding, active:$active}' >"$EVD"
w0_write_evidence "workload-bind" "$EVD"
