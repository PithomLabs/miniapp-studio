# P7-2 endpoint-policy design — v1 (decision record)
date-utc: 2026-12-04

## Requirement (prompt7 §6)
Explicit test-only local endpoint acceptance that production
initialization cannot accidentally select. Prove both sides with
negative tests. No global relaxation of production restrictions.

## Evaluated shapes

### Shape 1 (REJECTED): env-flag-gated loopback in CheckEndpoint
`TEST_ALLOW_LOOPBACK=1` makes CheckEndpoint accept loopback.
Rejected: ambient, inheritable across exec boundaries, forgeable
by any parent process; cannot distinguish a test runner from
production running in a test-contaminated environment. Fails the
"structurally impossible" bar — it is exactly global relaxation
behind a string.

### Shape 2 (REJECTED): forked dbenv/testdb for local
Duplicate policy+provisioning packages for Docker. Rejected:
duplicate authority (prompt7 §17: no second source of truth);
every future policy fix must land twice; drift guaranteed (the
TRUNCATE lesson applied to security code).

### Shape 3 (CHOSEN): typed-kind policy + constructor separation
One `EndpointPolicy` type with an UNEXPORTED `localTest` marker:

- `LocalTestPolicy(hosts...)` is the sole constructor producing
  marked policies. It accepts ONLY loopback hosts (127.0.0.1,
  localhost — not broad private ranges; Docker test endpoints
  are always loopback from the test process) and fails closed
  on anything else.
- `PolicyFromEnv` NEVER produces a marked policy (Neon-only, as
  today). `PolicyFromFile` produces one ONLY for binding files
  carrying `"kind": "local-test"` (new optional field;
  DisallowUnknownFields stays strict; old files parse to the
  Neon path unchanged).
- `CheckEndpoint` branches on the marker: local policies
  require loopback + pinned-host membership + explicit
  `sslmode=disable` (Docker has no TLS; the explicit value
  fails fast instead of dying in handshake confusion). The
  Neon path is byte-for-byte unchanged behavior.
- `Pool`/`PoolConfig` branch identically: local policies get a
  plain non-TLS config; Neon policies keep the pinned
  verifying TLSConfig. This is the delicate branch — covered
  by negative tests on both sides.
- Production gates (`store.NewPoolChecked`, `dsncheck` serve
  boot, migrate boundary) call `pol.RequireNeon()` FIRST and
  refuse marked policies even if handed one. Defense in depth:
  (a) prod loaders never construct marked policies,
  (b) prod gates refuse them at runtime,
  (c) static test (TestNoProdDbenvImport precedent) asserts no
  non-test, non-`studio dev` file references the local
  constructor or the `STUDIO_TEST_LOCAL_BINDING` handoff var.
- Handoff mirrors the Neon file pattern: the local runner
  writes a `kind: local-test` binding + DSN file and exports
  `TEST_DATABASE_URL` + `STUDIO_TEST_LOCAL_BINDING=<path>`;
  `testdb` honors the explicit file FIRST, else the Neon env
  path. Presence of a runner-written file is explicit opt-in,
  not ambient leakage; production code never reads that var
  (static test asserts).

## Why Shape 3 meets "structurally impossible"
A production path selects local ONLY by (1) calling the
test-named constructor or loading a `kind: local-test` file,
AND (2) passing a gate that refuses marked policies, AND (3)
evading the static reference test. Each layer independently
fails closed; all three must break together. The Neon path
has zero behavior change (same refusals, same TLS pinning).

## Non-goals of this stage
Template provisioning (P7-3), timing conversion (P7-4), narrow
Neon suite population (P7-5). P7-2 delivers: policy + runner +
tasks + proof record + endpoint guard + negative tests.
