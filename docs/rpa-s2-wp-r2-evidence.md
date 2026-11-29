# RPA S2 WP-R2 Evidence — Capability Discovery & Availability

## Scope

WP-R2 (capability discovery/registry + tenant availability
resolution). No substrate decision consumed: resolution is a
pure read across five sources with no execution, no waits,
no dispatch. ADR-001 pilot gate untouched.

## Changes

- `availability/availability.go` (new): Resolver over five
  narrow interfaces (manifest, bindings, connections,
  credentials, attestations); ladder registered →
  connected → supported → credentialed → attested with
  typed reasons; revocation overrides; only attested is
  invocable; nil sources refused; source errors propagate
  (never downgraded to a state). FlyConnections adapter
  (org-level, documented tenant boundary).
- `availability/availability_test.go` (new): 6 unit tests
  (full ladder, 8 stop rungs incl. wrong-subject,
  rejects, tenant forwarding, error propagation,
  connection matching incl. nil manager).
- `availability/db_test.go` (new): 2 DB tests (live
  ladder unenrolled→credentialed→attested→revoked;
  CredentialState transitions). SKIP locally (no Neon).
- `broker/store.go` (+1 method): CredentialState —
  enrolled/revoked metadata only; no KEK use, no
  plaintext/ciphertext leaves the database.

## Verification (local)

- `gofmt -l`: clean. `go vet` (availability, broker):
  clean. `go build ./...`: clean.
- `go test ./availability/`: 6/6 unit pass, 2 DB skip.
  `go test -race ./availability/`: ok.
  `go test ./broker/`: ok (no regressions).
- Adversarial self-review: tenant forwarding tested;
  revocation-before-attestation ordering; exact-ID ref
  match; deprecated state explicitly never returned
  (no source exists — documented, not silent); version
  rule (pin == manifest version) documented as v1
  assumption.

## Not verified (owner terminal)

- The 2 availability DB tests against Neon (need broker +
  attestations tables + mirror, already live).
- No new migration in WP-R2 (resolution is computed).

## Follow-up verification (org connector vs tenant auth)

- Added `TestOrgConnectorNeedsTenantAuth` (unit, passing):
  with a shared org connection present, the authorized
  tenant resolves attested while a sibling tenant with
  identical pins stops at supported — never invocable.
- Added `TestResolveTenantIsolatedLive` (DB, skips
  locally): same invariant against real broker and
  attestation tables.

## Residuals / interface contracts

- Run-time dispatch (WP-R6) must re-resolve availability
  at dispatch; discovery-time states are advisory.
- Deprecation source does not exist; ladder extends when
  manifests carry deprecation.
- Pin versions are per-capability; manifests version per
  miniapp — v1 rule equates them (revisit if manifests
  gain per-tool versions).
