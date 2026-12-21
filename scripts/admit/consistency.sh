#!/usr/bin/env bash
# Gate 1 F01 AST<->runtime capability-consistency harness.
#
# The runtime half binds real declarations through BindCapability on a real
# Host and dumps DeclaredCapabilities(); the static half parses the SAME
# fixture file with go/types and compares. Requires the Docker PG18 lane
# binding (TEST_MINIAPP_DATABASE_URL); without it the harness is an honest SKIP.
set -euo pipefail

root=$(cd "$(dirname "$0")/../.." && pwd)

if [ -z "${TEST_MINIAPP_DATABASE_URL:-}" ]; then
	if [ "${ADMIT_CONSISTENCY_ALLOW_SKIP:-0}" = "1" ]; then
		echo "SKIP: TEST_MINIAPP_DATABASE_URL not set (explicitly allowed by ADMIT_CONSISTENCY_ALLOW_SKIP=1)." >&2
		exit 0
	fi
	# A skip is NOT a pass: CI without a database must not look green.
	echo "NOT VERIFIED: TEST_MINIAPP_DATABASE_URL not set; run on the Docker PG18 lane." >&2
	echo "Set ADMIT_CONSISTENCY_ALLOW_SKIP=1 only where skipping is explicitly acceptable." >&2
	exit 3
fi

dump=$(mktemp)
trap 'rm -f "$dump"' EXIT

AGENT_CONSISTENCY_DUMP="$dump" go -C "$root/runtime" test ./execb -run TestAgentConsistencyDump -count=1
AGENT_CONSISTENCY_DUMP="$dump" go -C "$root" test ./admit -run TestAgentConsistencyAgainstRuntimeDump -count=1

echo "PASS: AST-derived declarations match the runtime DeclaredCapabilities() dump."
