#!/usr/bin/env bash
# neon-bind.sh — one-time S5 handoff: hidden-prompt the kernel PG18
# Neon DSN into a 0600 bind file. Restored in-repo (was
# scripts/mompop/neon-bind.sh, missing since the mompop move).
# Usage: neon-bind.sh <TARGET>   (only TARGET=k18 supported)
# The DSN value is never printed, logged, or echoed; only counts.
set -u
umask 077
TARGET="${1:-}"
case "$TARGET" in
  k18) FILE="${KERNEL_PG18_DSN_FILE:-$HOME/.config/miniapp-studio/kernel-pg18-neon.dsn}" ;;
  *) echo "neon-bind: unsupported TARGET '$TARGET' (want k18)" >&2; exit 2 ;;
esac

if [ -e "$FILE" ] && [ "${FORCE:-0}" != "1" ]; then
  echo "neon-bind: $FILE already exists (FORCE=1 overwrites; value never shown)"
  exit 1
fi

mkdir -p "$(dirname "$FILE")"
TMPFILE="$(mktemp "${TMPDIR:-/tmp}/neon-bind.XXXXXX")"
trap 'rm -f "$TMPFILE"' EXIT

# Hidden prompt: prefer /dev/tty so piped stdin can never capture it.
if [ -r /dev/tty ]; then exec 3</dev/tty; IN=/dev/tty; else IN=/dev/stdin; fi
printf 'Paste the k18 Neon DSN (input hidden, never echoed): ' >&2
IFS= read -rs DSN <"$IN" || { echo; echo "neon-bind: read failed" >&2; exit 1; }
printf '\n' >&2
case "$DSN" in
  postgres://*|postgresql://*) ;;
  *) echo "neon-bind: value does not look like a postgres DSN (refused, nothing written)" >&2; exit 1 ;;
esac

printf '%s\n' "$DSN" >"$TMPFILE"
chmod 600 "$TMPFILE"
mv "$TMPFILE" "$FILE"
trap - EXIT
echo "neon-bind: wrote $FILE (mode 600, ${#DSN} chars, value not shown)"
