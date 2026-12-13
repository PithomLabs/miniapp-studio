#!/usr/bin/env bash
# shards-list-fixture.sh — bug3 §3 acceptance: the single -race
# binary's `-test.list` enumeration must EXACTLY equal
# `go test -list` for ./pgstore/ (the runners switched from the
# latter to the former;drift here would silently shard wrong).
set -eu
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT
cd "$ROOT/kernel"
go test -c -race -o "$TMP/pgstore.test" ./pgstore/
go test -list '.*' ./pgstore/ | grep '^Test' | sort >"$TMP/via-go-test.txt"
"$TMP/pgstore.test" -test.list '.*' | grep '^Test' | sort >"$TMP/via-binary.txt"
if diff -u "$TMP/via-go-test.txt" "$TMP/via-binary.txt" >"$TMP/diff.txt"; then
  echo "SHARDS-LIST-FIXTURE PASS ($(wc -l <"$TMP/via-binary.txt") tests, -test.list == go test -list)"
else
  echo "SHARDS-LIST-FIXTURE FAIL:"
  cat "$TMP/diff.txt"
  exit 1
fi
