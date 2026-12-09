#!/usr/bin/env bash
# CI parity check: every CI job must mirror a Taskfile gate.
# Static (no CI run): greps job commands against task targets.
# CI_YML/POLICY_YML override the scanned files (fixture tests).
set -u
cd "$(dirname "$0")/../.." || exit 1
CI_YML="${CI_YML:-.github/workflows/ci.yml}"
POLICY_YML="${POLICY_YML:-.github/workflows/policy.yml}"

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
need $CI_YML 'gofmt' 'fmt == task kernel:test / t1:test fmt legs (+ miniapps-side gofmt for lanes)'
need $CI_YML 'go vet' 'vet legs'
need $CI_YML 'go build' 'build legs'
need $CI_YML 'go test' 'unit legs'
need $CI_YML 'task kernel:test' 'kernel hermetic gate'
need $CI_YML 'task t1:test' 't1 hermetic gate'
need $CI_YML 'task --dir miniapps mompop:test' 'reference Miniapp gate (miniapps-pinned, P1-later)'
need $CI_YML 'task mcp:test' 'mcp gate'
need $CI_YML 'task sdk:test' 'sdk unit gate (M-14)'
need $CI_YML 'task sdk:offline' 'sdk offline gate (M-14)'
need $CI_YML 'task runtime:test:db' 'runtime DB suite (M-14)'
need $CI_YML 'task --dir miniapps mompop:host:test' 'mom-n-pop host suite (miniapps-pinned, M-14)'
need $CI_YML 'PithomLabs/miniapps' 'pinned miniapps checkout present for lane legs'
need $CI_YML 'task release:gates:hermetic' 'release hermetic umbrella observed by CI'
need $CI_YML 'scripts/ci/hermetic-gate.sh' 'verify job enforces the skip allowlist'
# The DB lane must never be INVOKED in CI (no hosted DB
# provisioning until T2's Fly-native CI). Match against run
# lines only (full-line and trailing comments may discuss the
# lane): whitespace-tolerant task form, quoted variants, and
# the underlying --db-only runner flag (direct invocation
# bypasses the task name entirely). M3 adversarial fixtures
# in scripts/ciparity_test.go pin each bypass.
runs=$(grep -E '^\s*-\s*run:' "$CI_YML" | sed 's/[[:space:]]#.*//')
lane_bad=0
if printf '%s\n' "$runs" | grep -Eq 'task[[:space:]]+["'"'"']?release:gates:db'; then
  echo "FAIL ci-lane: DB lane task invoked in CI (hermetic-only until T2 Fly-native CI)"
  lane_bad=1
fi
if printf '%s\n' "$runs" | grep -Eq -- '--db-only'; then
  echo "FAIL ci-lane: db-only runner flag present in CI (direct DB-lane invocation)"
  lane_bad=1
fi
if [ "$lane_bad" -eq 0 ]; then
  echo "PASS ci-lane: DB lane not invoked in CI"
else
  fail=1
fi
need $POLICY_YML 'task policy:check' 'policy gate canonical entry'
# policy.yml must not preserve the stale admit-reds note (E5 fixed all 7).
if grep -q '7 pre-existing env reds' $POLICY_YML; then
  echo "FAIL ci-note: policy.yml still claims 7 admit reds"
  fail=1
else
  echo "PASS ci-note: admit-reds note retired"
fi
exit $fail
