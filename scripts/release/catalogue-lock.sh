#!/usr/bin/env bash
# T1 catalogue lock check: t1/ must contain exactly the 15 locked
# packages (no additions, no removals, no renames). Any catalogue
# change needs an ADR + need + reuse justification first.
set -u
cd "$(dirname "$0")/../.." || exit 1

LOCKED="approvals config durable evalkit evidence httpbound identity lifecycle observe policy providerkit resilience river runlib webauth"
fail=0
for p in $LOCKED; do
  [ -d "t1/$p" ] || { echo "MISSING locked package t1/$p"; fail=1; }
done
for d in t1/*/; do
  name="$(basename "$d")"
  # Non-package dirs (testdata goldens, fixtures) are not
  # catalogue members — only dirs with Go sources count (F9).
  if ! ls "$d"*.go >/dev/null 2>&1; then continue; fi
  case " $LOCKED " in
    *" $name "*) ;;
    *) echo "UNLOCKED package t1/$name (needs ADR to join the catalogue)"; fail=1 ;;
  esac
done
[ "$fail" = 0 ] && echo "catalogue lock: 15/15 intact"
exit $fail
