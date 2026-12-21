#!/usr/bin/env bash
# Gate 1 F09: the admission gate that actually proves what it claims.
#
# 1. determinism   two independent emits are byte-identical
# 2. golden digest the emitted contract matches the pinned digest
# 3. negative      the production Verify path fails closed without a profile
# 4. affected pkgs the tests that hold the new behavior all run
set -euo pipefail

root=$(cd "$(dirname "$0")/../.." && pwd)
cd "$root"

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

echo "== determinism =="
go run ./cmd/studio contract emit --skills skills/catalog --format json >"$tmp/one.json" 2>/dev/null
go run ./cmd/studio contract emit --skills skills/catalog --format json >"$tmp/two.json" 2>/dev/null
diff -u "$tmp/one.json" "$tmp/two.json"

echo "== golden digest =="
got=$(go run ./cmd/studio contract emit --skills skills/catalog 2>/dev/null | sed -n 's/^contract: //p')
want=$(tr -d '[:space:]' <"${GOLDEN:-scripts/admit/agent-contract.golden}")
if [ "$got" != "$want" ]; then
	echo "FAIL: contract digest $got != golden $want" >&2
	echo "If the contract change is intended, re-record scripts/admit/agent-contract.golden deliberately." >&2
	exit 1
fi

echo "== negative runtime profile =="
go test ./admit/ -run 'TestVerifyRequiresProfileForClassA|TestCheckExEnforcesPresentRuntimeProfile' -count=1

echo "== affected packages =="
go test ./admit/ ./cmd/studio/ ./policy/ ./receipts/ -count=1
go -C runtime build ./...
go -C runtime vet ./execb/
go -C runtime test ./execb -run 'TestDeclaredCapabilities|TestAgentConsistencyDump' -count=1

echo "PASS: admit:check (deterministic, golden, profile fail-closed, affected packages)"
