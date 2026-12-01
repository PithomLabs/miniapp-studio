#!/usr/bin/env bash
# cred:doctor — run studio config cred-doctor, envelope the evidence,
# and gate on row states. Exit 0 only when every row is ok/skipped;
# missing/conflict/failed/unknown rows fail with a summary.
# Env: STUDIO_BIN (default "go run ./cmd/studio"), CRED_TENANT,
# CRED_PROVIDER, CRED_METADATA_FILE, CRED_DSN_FILE (broker row inputs,
# all optional), W0_EVIDENCE_DIR (or CRED_EVIDENCE_DIR).
set -uo pipefail
HERE="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)"
# Shared evidence/redaction library (w0-named; rename is a follow-up,
# not a duplication: one implementation, two consumers).
# shellcheck source=../w0/lib.sh
. "$HERE/../w0/lib.sh"

w0_need jq python3
STUDIO_BIN="${STUDIO_BIN:-go run ./cmd/studio}"
read -r -a _sb <<< "$STUDIO_BIN"
CMD=("${_sb[@]}" config cred-doctor --format json)
[ -n "${CRED_TENANT:-}" ] && CMD+=(--tenant "$CRED_TENANT")
[ -n "${CRED_PROVIDER:-}" ] && CMD+=(--provider "$CRED_PROVIDER")
[ -n "${CRED_METADATA_FILE:-}" ] && CMD+=(--metadata-file "$CRED_METADATA_FILE")
[ -n "${CRED_DSN_FILE:-}" ] && CMD+=(--dsn-file "$CRED_DSN_FILE")

OUT="$(mktemp)"
trap 'rm -f "$OUT"' EXIT
if ! "${CMD[@]}" >"$OUT" 2>"$OUT.err"; then
  w0_err "cred-doctor verb failed; see transcript"
  head -n 5 "$OUT.err" | sed 's/^/studio: /' >&2
  rm -f "$OUT.err"
  exit 1
fi
rm -f "$OUT.err"
w0_json_validate "$OUT" "cred-doctor output"
if [ -n "${CRED_EVIDENCE_DIR:-}" ]; then
  export W0_EVIDENCE_DIR="$CRED_EVIDENCE_DIR"
fi
ENVF="$(mktemp)"
trap 'rm -f "$OUT" "$ENVF"' EXIT
w0_envelope "cred-doctor" "$OUT" >"$ENVF"
w0_write_evidence "cred-doctor" "$ENVF" >/dev/null
BAD="$(jq -r '[.result.rows[] | select(.state=="missing" or .state=="conflict" or .state=="failed" or .state=="unknown") | .name] | join(", ")' "$ENVF")"
if [ -n "$BAD" ]; then
  w0_err "credential problems: $BAD (see latest-cred-doctor.json)"
  exit 1
fi
echo "cred-doctor: all rows ok/skipped"
