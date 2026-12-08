#!/usr/bin/env bash
# G3B hermetic lane: bare `go test` + exact skip-allowlist enforcement.
# Usage: scripts/ci/hermetic-gate.sh  (exit 0 iff no failures and every
# skip is allowlisted; allowlist staleness also fails — curate, don't
# accumulate). Root module only; nested modules have their own gates.
# Needs: go toolchain, python3, git + docker present (absence changes
# skip behavior and fails against the pinned list — by design).
set -u
# pipefail: go's exit status is load-bearing. Without it, a go test
# process that dies (OOM/SIGKILL/runner death) after emitting the
# last allowlisted skip would report clean on a truncated stream
# (M1: tail packages wireschema/wizard carry real tests, zero
# allowlisted skips). All four exit combos verified correct:
# go✓/py✓→0; anything else nonzero.
set -o pipefail
cd "$(dirname "$0")/../.." || exit 1
command -v python3 >/dev/null 2>&1 || { echo "hermetic-gate: python3 required" >&2; exit 2; }
command -v go >/dev/null 2>&1 || { echo "hermetic-gate: go toolchain required" >&2; exit 2; }
# Forced unreachable URL: the lane must be deterministic regardless
# of caller env (a leaked live URL must never change verdicts, and
# URL-gated tests must behave exactly as in CI, where the service
# URL is set). Hermetic tests never dial it (binding-gated suites
# skip first); any test that does is either self-contained
# (redaction probes against 127.0.0.1:1) or fails loudly.
export TEST_DATABASE_URL="postgres://hermetic:invalid@127.0.0.1:1/db"
# -count=1 defeats result caching (cached "ok" lines carry no test
# events and would false-stale the whole allowlist); -p 1 matches CI.
go test -json -p 1 -count=1 ./... 2>&1 | python3 scripts/ci/skipcheck.py --allowlist scripts/ci/skip-allowlist.txt
