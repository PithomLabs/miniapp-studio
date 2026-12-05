#!/usr/bin/env bash
# remote-run.sh — executes INSIDE the ephemeral runner (from the cloned
# checkout at the verified commit). Expects KERNEL_TEST_DATABASE_URL in
# env (secret-injected). Guard + 4 shards, same code as the local leg.
# Prints markers to stdout (captured into the owner-side transcript).
set -u
trap 'echo RUNNER_EXITCODE=$?' EXIT
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
cd "$ROOT" || exit 1
echo "runner: commit $(git rev-parse HEAD) go $(go version | awk '{print $3}')"
if [ -n "${EXPECTED_COMMIT:-}" ] && [ "$(git rev-parse HEAD)" != "$EXPECTED_COMMIT" ]; then
  echo "runner: fingerprint mismatch (have $(git rev-parse HEAD), want $EXPECTED_COMMIT)" >&2
  exit 3
fi
echo "runner: warming module cache"
(cd "$ROOT/kernel" && go vet ./pgstore/ >/dev/null 2>&1) || { echo "runner: warmup failed" >&2; exit 3; }
echo "runner: shard guard"
# shellcheck source=../mompop/kernel-shards.sh
. "$ROOT/scripts/mompop/kernel-shards.sh"
[ -n "${KERNEL_TEST_DATABASE_URL:-}" ] || { echo "runner: KERNEL_TEST_DATABASE_URL unset" >&2; exit 2; }
kernel_shards_guard "$ROOT/kernel" || exit 2
echo "runner: guard clean, starting 4 shards"
export KERNEL_TEST_DATABASE_URL
kernel_shards_run "$ROOT/kernel" /dev/stdout
code=$?
echo "runner: shards done (exit $code)"
exit "$code"
