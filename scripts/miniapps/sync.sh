#!/usr/bin/env bash
# sync.sh — fetch the pinned Miniapps commit into the content-addressed cache.
# The ONLY network step in this workflow (fetch-only; never modifies the remote).
# Exit: 0 fresh install or already-valid cache; 1 any failure; 2 usage error.
# Never overwrites or deletes an existing cache; concurrent runs converge.
set -uo pipefail
HERE="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)"
ROOT="$(CDPATH= cd -- "$HERE/../.." && pwd)"
# shellcheck disable=SC1091
. "$HERE/lib.sh"

[ "$#" -eq 0 ] || { echo "usage: sync.sh (no arguments; reads .miniapps-pin)" >&2; exit 2; }
parse_pin "$ROOT/.miniapps-pin" || exit 1

dest="$(cache_path "$PIN_SHA")" || exit 1
mkdir -p "$(dirname "$dest")" || exit 1

if [ -e "$dest" ]; then
  if [ -d "$dest" ] && validate_cache "$dest" "$PIN_SHA" "$PIN_REPO" 2>/dev/null; then
    echo "miniapps: cache valid: $dest"
    exit 0
  fi
  validate_cache "$dest" "$PIN_SHA" "$PIN_REPO" 2>&1 | head -2
  echo "miniapps: refusing to overwrite or delete: $dest" >&2
  echo "miniapps: inspect and remove it manually, then re-run" >&2
  exit 1
fi

tmp="$(mktemp -d "${dest}.tmp.XXXXXX")" || exit 1
trap 'rm -rf "$tmp"' EXIT
git init -q "$tmp" \
  && git -C "$tmp" remote add origin "$PIN_REPO" \
  && timeout 300 git -C "$tmp" fetch -q --depth 1 origin "$PIN_SHA" \
  && git -C "$tmp" checkout -q --detach FETCH_HEAD \
  || { echo "miniapps: fetch/checkout of $PIN_SHA failed" >&2; exit 1; }
validate_cache "$tmp" "$PIN_SHA" "$PIN_REPO" || exit 1

if mv -T "$tmp" "$dest" 2>/dev/null; then
  trap - EXIT
  echo "miniapps: installed: $dest"
  exit 0
fi
# Lost a concurrent race (rename onto non-empty dir fails): validate the winner.
if [ -d "$dest" ] && validate_cache "$dest" "$PIN_SHA" "$PIN_REPO" 2>/dev/null; then
  trap - EXIT; rm -rf "$tmp"
  echo "miniapps: cache valid (concurrent install): $dest"
  exit 0
fi
echo "miniapps: $dest appeared but is invalid; refusing to touch it" >&2
exit 1
