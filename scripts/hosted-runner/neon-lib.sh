#!/usr/bin/env bash
# neon-lib.sh — small Neon-adjacent helpers for the hosted runner.
# Restored in-repo (was scripts/mompop/neon-lib.sh, which left this
# repo with the mompop app; dispatch.sh was broken at its source line).
# Sourced by dispatch.sh. NEVER prints credential values: the leak
# check compares without echoing the secret or any fragment of it.

# neon_err <msg...> — stderr diagnostic.
neon_err() {
  echo "neon: $*" >&2
}

# neon_next_log <dir> <stem> — print the first-free versioned path
# <dir>/<stem>-vN.log (never overwrites an existing transcript).
neon_next_log() {
  local dir="$1" stem="$2" n=1 p
  while :; do
    p="$dir/${stem}-v${n}.log"
    [ ! -e "$p" ] && { printf '%s\n' "$p"; return 0; }
    n=$((n + 1))
  done
}

# neon_leak_check <logfile> <dsn-value> — 0 if the log is clean,
# 1 if it contains the DSN value or its password fragment. The
# secret and fragment are never printed (match is boolean only).
neon_leak_check() {
  local log="$1" dsn="$2" pw
  [ -n "$dsn" ] || return 0
  if grep -Fq -- "$dsn" "$log"; then
    echo "leak-check: FAILED (DSN value present in transcript)" >&2
    return 1
  fi
  # Password fragment = between first ':' after '://' and '@'.
  pw="$(printf '%s' "$dsn" | sed -E 's|^[a-zA-Z][a-zA-Z0-9+.-]*://[^:/@]+:([^@]*)@.*|\1|')"
  if [ -n "$pw" ] && [ "$pw" != "$dsn" ] && grep -Fq -- "$pw" "$log"; then
    echo "leak-check: FAILED (DSN password fragment present in transcript)" >&2
    return 1
  fi
  return 0
}
