#!/usr/bin/env bash
# resolve.sh — print the Miniapps dir for test runs (stdout), diagnostics to stderr.
# Precedence: explicit MINIAPPS_DIR (must exist) > verified pinned cache > empty.
# Empty output + exit 0 means "unset" (caller preserves honest-skip behavior).
# Exit 1 on validation failure (malformed pin, bad explicit dir, corrupt cache).
# Never networks.
set -uo pipefail
HERE="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)"
ROOT="$(CDPATH= cd -- "$HERE/../.." && pwd)"
# shellcheck disable=SC1091
. "$HERE/lib.sh"

[ "$#" -eq 0 ] || { echo "usage: resolve.sh (no arguments)" >&2; exit 2; }

if [ -n "${MINIAPPS_DIR:-}" ]; then
  [ -d "$MINIAPPS_DIR" ] \
    || { echo "miniapps: MINIAPPS_DIR not a directory: $MINIAPPS_DIR" >&2; exit 1; }
  printf '%s\n' "$MINIAPPS_DIR"
  exit 0
fi

parse_pin "$ROOT/.miniapps-pin" || exit 1
dest="$(cache_path "$PIN_SHA")" || exit 1
[ -e "$dest" ] || exit 0
validate_cache "$dest" "$PIN_SHA" "$PIN_REPO" || exit 1
printf '%s\n' "$dest"
