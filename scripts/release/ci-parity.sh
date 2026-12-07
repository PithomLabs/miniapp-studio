#!/usr/bin/env bash
# CI parity check: every CI job must mirror a Taskfile gate.
# Static (no CI run): greps job commands against task targets.
set -u
cd "$(dirname "$0")/../.." || exit 1

fail=0
need() { # file, pattern, mapping
  if grep -q "$2" "$1"; then
    echo "PASS ci-mirror: $3"
  else
    echo "FAIL ci-mirror: $3 ($1 lacks [$2])"
    fail=1
  fi
}

# ci.yml hermetic legs mirror task targets (commands may inline the
# same go invocations; the mapping below is the contract).
need .github/workflows/ci.yml 'gofmt' 'fmt == task kernel:test / mompop:test / t1:test fmt legs'
need .github/workflows/ci.yml 'go vet' 'vet legs'
need .github/workflows/ci.yml 'go build' 'build legs'
need .github/workflows/ci.yml 'go test' 'unit legs'
need .github/workflows/ci.yml 'task kernel:test' 'kernel hermetic gate'
need .github/workflows/ci.yml 'task t1:test' 't1 hermetic gate'
need .github/workflows/ci.yml 'task mompop:test' 'reference Miniapp gate'
need .github/workflows/ci.yml 'task mcp:test' 'mcp gate'
need .github/workflows/ci.yml 'task sdk:test' 'sdk unit gate (M-14)'
need .github/workflows/ci.yml 'task sdk:offline' 'sdk offline gate (M-14)'
need .github/workflows/ci.yml 'task runtime:test:db' 'runtime DB suite (M-14)'
need .github/workflows/ci.yml 'task mompop:host:test' 'mom-n-pop host suite (M-14)'
need .github/workflows/ci.yml 'task release:gates:hermetic' 'release hermetic umbrella observed by CI'
need .github/workflows/ci.yml 'scripts/ci/hermetic-gate.sh' 'verify job enforces the skip allowlist'
# The DB lane must never be INVOKED in CI (no hosted DB
# provisioning until T2's Fly-native CI): assert the task
# reference is absent (comments may discuss it).
if grep -q 'task release:gates:db' .github/workflows/ci.yml; then
  echo "FAIL ci-lane: DB lane invoked in CI (hermetic-only until T2 Fly-native CI)"
  fail=1
else
  echo "PASS ci-lane: DB lane not invoked in CI"
fi
need .github/workflows/policy.yml 'task policy:check' 'policy gate canonical entry'
# policy.yml must not preserve the stale admit-reds note (E5 fixed all 7).
if grep -q '7 pre-existing env reds' .github/workflows/policy.yml; then
  echo "FAIL ci-note: policy.yml still claims 7 admit reds"
  fail=1
else
  echo "PASS ci-note: admit-reds note retired"
fi
exit $fail
