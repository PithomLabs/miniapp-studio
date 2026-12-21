#!/usr/bin/env bash
# frozen-diff.sh — ADR-0010 frozen-authority diff guard.
#
# Fails when anything under the frozen authorities changed without a
# recorded Owner decision:
#   kernel/                                (Go module)
#   t1/                                    (Go module)
#   plans/api/interface_consolidated_v3.md  (frozen v3 contract text)
#
# It checks committed changes since FROZEN_BASE, staged and unstaged edits,
# and untracked files, so an in-session edit is caught before it can be
# committed. Approvals are lines in FROZEN_ALLOW:
#
#   <path or path-prefix> # <Owner decision reference>
#
# Environment overrides exist for the fixture test (a temp repo), never to
# skip the check: FROZEN_ROOT, FROZEN_BASE, FROZEN_ALLOW.
set -uo pipefail

ROOT="${FROZEN_ROOT:-$(CDPATH= cd -- "$(dirname -- "$0")/../.." && pwd)}"
ALLOW="${FROZEN_ALLOW:-$ROOT/scripts/release/frozen-allow.txt}"

if ! git -C "$ROOT" rev-parse --git-dir >/dev/null 2>&1; then
  echo "FAIL frozen-diff: $ROOT is not a git repository" >&2
  exit 1
fi

HEAD="$(git -C "$ROOT" rev-parse HEAD 2>/dev/null)" || {
  echo "FAIL frozen-diff: cannot resolve HEAD" >&2
  exit 1
}
BASE="${FROZEN_BASE:-$(git -C "$ROOT" merge-base HEAD origin/main 2>/dev/null)}"
if [ -z "$BASE" ] || ! git -C "$ROOT" cat-file -e "$BASE^{commit}" 2>/dev/null; then
  echo "FAIL frozen-diff: cannot resolve FROZEN_BASE (pass the recorded program base)" >&2
  exit 1
fi

FROZEN=(kernel t1 plans/api/interface_consolidated_v3.md)

# Every way a frozen path can change: committed since the base, staged,
# unstaged, untracked. Deduplicated, stable order.
changed="$(
  {
    git -C "$ROOT" diff --name-only "$BASE"...HEAD -- "${FROZEN[@]}"
    git -C "$ROOT" diff --cached --name-only -- "${FROZEN[@]}"
    git -C "$ROOT" diff --name-only -- "${FROZEN[@]}"
    git -C "$ROOT" ls-files --others --exclude-standard -- "${FROZEN[@]}"
  } | sed '/^$/d' | sort -u
)"

echo "frozen-diff: base=$BASE head=$HEAD"
echo "frozen-diff: paths=${FROZEN[*]}"

# approved reports whether one changed path matches an allowlist prefix.
approved() {
  local path="$1" line prefix
  [ -f "$ALLOW" ] || return 1
  while IFS= read -r line; do
    case "$line" in ''|'#'*) continue ;; esac
    prefix="${line%%#*}"
    prefix="$(printf '%s' "$prefix" | sed 's/[[:space:]]*$//')"
    [ -z "$prefix" ] && continue
    case "$path" in
      "$prefix"|"$prefix"/*) return 0 ;;
    esac
  done < "$ALLOW"
  return 1
}

failed=0
if [ -n "$changed" ]; then
  while IFS= read -r path; do
    if approved "$path"; then
      echo "OK frozen-diff: $path approved (ADR-0010 Owner decision)"
    else
      echo "FAIL frozen-diff: $path changed without an Owner decision (ADR-0010)"
      failed=1
    fi
  done <<< "$changed"
fi

if [ "$failed" -ne 0 ]; then
  exit 1
fi
echo "PASS frozen-diff: kernel/t1/v3 contract untouched"
