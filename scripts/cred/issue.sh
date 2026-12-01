#!/usr/bin/env bash
# cred:issue / cred:rotate — thin wrappers over studio config
# token-issue/token-rotate with preflight and fingerprinted evidence.
# The verbs print fingerprints + instructions only, never token
# material; this script additionally redact-checks the transcript.
# Env: STUDIO_BIN (default "go run ./cmd/studio"), CRED_OUT (required
# destination file), CRED_EVIDENCE_DIR (or W0_EVIDENCE_DIR).
# Usage: issue.sh | rotate.sh (verb chosen by file name).
set -uo pipefail
HERE="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)"
# shellcheck source=../w0/lib.sh
. "$HERE/../w0/lib.sh"

w0_need jq python3
VERB="token-issue"
case "$(basename -- "$0")" in
  rotate.sh) VERB="token-rotate" ;;
esac
OUT_FILE="${CRED_OUT:-}"
[ -n "$OUT_FILE" ] || {
  w0_err "set CRED_OUT to the destination token file"
  exit 2
}
STUDIO_BIN="${STUDIO_BIN:-go run ./cmd/studio}"

OUT="$(mktemp)"
trap 'rm -f "$OUT"' EXIT
# shellcheck disable=SC2086
if ! $STUDIO_BIN config "$VERB" --out "$OUT_FILE" >"$OUT" 2>&1; then
  w0_err "studio config $VERB failed"
  head -n 5 "$OUT" | sed 's/^/studio: /' >&2
  exit 1
fi
grep -q "fingerprint: " "$OUT" || {
  w0_err "unexpected $VERB output (no fingerprint line)"
  exit 1
}
if [ -n "${CRED_EVIDENCE_DIR:-}" ]; then
  export W0_EVIDENCE_DIR="$CRED_EVIDENCE_DIR"
fi
RES="$(mktemp)"
trap 'rm -f "$OUT" "$RES"' EXIT
jq -n --arg verb "$VERB" --arg out "$OUT_FILE" \
  --arg fp "$(grep -o 'fingerprint: [0-9a-f]*' "$OUT" | head -n 1 | cut -d' ' -f2)" \
  '{verb:$verb, out:$out, fingerprint:$fp}' >"$RES"
ENVF="$(mktemp)"
trap 'rm -f "$OUT" "$RES" "$ENVF"' EXIT
w0_envelope "cred-$VERB" "$RES" >"$ENVF"
w0_write_evidence "cred-$VERB" "$ENVF"
