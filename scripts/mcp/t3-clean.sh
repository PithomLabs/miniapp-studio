#!/usr/bin/env bash
# T3 clean: remove disposable scratch (binary, keys, project config).
# Evidence logs under plans/evidence/wu-mcp1/ are the record and stay.
set -uo pipefail
HERE="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)"
# shellcheck source=lib.sh
. "$HERE/lib.sh"

WORK="$(mcp_work)"
case "$WORK" in
  /tmp/*) ;;
  *) mcp_err "refusing to clean outside /tmp: $WORK"; exit 2 ;;
esac
rm -rf "$WORK"
[ ! -e "$WORK" ] || { mcp_err "scratch still present: $WORK"; exit 1; }
ROOT="$(mcp_repo_root)" || exit 2
printf 'cleaned %s (evidence retained under %s/plans/evidence/wu-mcp1/)\n' "$WORK" "$ROOT"
