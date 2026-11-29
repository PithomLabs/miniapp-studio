# RPA S2 WP-R1 Evidence — Automation Definition Store

## Scope

WP-R1 (Automation definition store + version pinning + activation
validation), implemented against the frozen R0 contracts. No
substrate decision consumed: definitions, pins, and activation
gates are substrate-independent. ADR-001 pilot gate untouched.

## Changes

- `store/migrations/000034_automations.{up,down}.sql` (new):
  `studio.automations` (tenant/name/version PK, definition,
  pins, hash, state), immutability trigger (definition, pins,
  hash, version, created_by, created_at frozen; state only
  advances), RLS + FORCE, SELECT/INSERT/UPDATE to studio_app
  (no DELETE).
- `automation/automation.go` (new): Create/Validate/Activate/
  Suspend/Resume/Deprecate/Retire/Get/List; definition
  validation (frozen op subset, branch/wait/terminal rules,
  secret-span + DSN refusal, 64KB/128-step caps); exact pin
  coverage; single-transaction activation (row lock +
  revalidation + share-locked live-attestation check).
- `automation/automation_test.go` (new): 6 unit tests
  (names, versions, definition matrix, pins, hash, nil pool).
- `automation/db_test.go` (new): 4 DB tests (lifecycle,
  trigger immutability, revalidation-at-activation,
  isolation + duplicate conflict). SKIP locally (no Neon).
- `dbenv/provision.go`, `store/privilege_parity_test.go`:
  automations added to mirror + parity (no DELETE),
  preserving in-flight Increment 4 entries.

## Verification (local)

- `gofmt -l`: clean. `go vet` (automation, r0, dbenv,
  store): clean. `go build ./...`: clean.
- `go test ./automation/ ./r0/`: ok (6/6 unit pass, 4 DB
  skip). `go test -race ./automation/`: ok.
- Adversarial self-review fixes applied: fused
  Activate check+transition (TOCTOU), row locks on
  transitions, subject-scoped attestation match, honest
  list ordering, full-column freeze trigger.

## Not verified (owner terminal)

- Migration 000034 application + down-migration round trip.
- The 7 automation DB tests + parity with automations row.
- Live gate commands: `task dev:init`, focused
  `dev:test -- -- -run 'TestAutomation|TestPrivilegeParity'`.

## Follow-up verification (activation/revocation concurrency)

- Fused the attestation liveness check and its share lock into
  a single `SELECT ... FOR SHARE` statement, closing a
  check-then-lock microsecond window the original two-step
  code left open.
- Registered `./automation/...` and `./availability/...` in
  `dbTestPackages` so the owner-terminal live gate selects
  the new DB suites (caught by `TestDbTestPackagesExist`).
- Added DB tests (skip locally, run owner-side):
  `TestAutomationConcurrentActivate` (8 racers, exactly one
  winner, rest state errors), `TestAutomationConcurrentActivateRevoke`
  (10 rounds × 3 activators + revoker; legal outcomes only,
  no deadlocks, coherent final state),
  `TestAutomationTenantIsolatedRevocation` (revoke in one
  tenant never affects another; same provider/ref), plus a
  no-partial-transition assertion on refused activation.

## Residuals

- Run-time dispatch must re-verify live attestations (WP-R6
  interface contract, not WP-R1 scope).
- Automation lifecycle receipts would extend the fixed
  receipts vocabulary — deferred as TODO, not silently added.
- Definition hash covers stored bytes, not semantic identity
  (whitespace variants hash differently by design).
