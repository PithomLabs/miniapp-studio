# Container-sprawl remediation — evidence v1 (2026-12-08)

Owner approval: container plan GO with 3 safeguards (PID+starttime identity;
prune defaults safe, force explicit; remove only verified Studio-owned orphans).
Scope: reap-don't-share lifecycle, digest-pinned PG18 + Go images, SIGKILL
regression test. PG16 refusal-test image retained; T1 CI notice verbatim.

## 1. Orphan removal

- Initial manual sweep of pre-label `studio-devtest-pg18-*` orphans: 50
  containers removed (prior session; current state re-verified below).
- Durable proof is the SIGKILL regression test (§4), which leaks a real
  container by killing its owner and requires the sweep to reap it.
- Foreign containers present during verification (`bmark-pg`,
  `stoic_haslett`/`tender_gauss`) are NOT Studio-managed (no Studio labels);
  left untouched per cleanup-scope safeguard.
- `task dev:test:prune` (safe default) on a clean daemon:
  `prune: removed 0, kept 0 (force=false)`.

## 2. Exactly-one-during / zero-after (docker-ps assertions)

Probed live around the server local gate (`localgate-20261208T024408Z-p1959501`):

- DURING (t+100s): exactly 1 match —
  `studio-devtest-pg18-1959501`.
- AFTER (gate exit 0): 0 `studio-devtest-*` containers
  (`docker ps | grep -c studio-devtest` → `0`).
- A standalone `dev test --pkgs ./testdb/` run likewise completed
  (pass=20 fail=0) with its container reaped (in-process path).

## 3. Identical pinned PG18 image identity, local vs CI

- `cmd/studio/devtestlocal.go:47`:
  `postgres@sha256:0115267ab5a509022df9319c77be365cef335adb71556c75f60f5360ee247e71`
- `.github/workflows/ci.yml:24`: byte-identical digest.
- `docker image inspect` of the digest ref resolves to
  `sha256:0115267a…` with RepoDigest `postgres@sha256:0115267a…` —
  local const, CI line, and resolved identity all identical.
- Go sandbox image likewise pinned in `server/validate.go`:
  `golang@sha256:1a6d4452c65dea36aac2e2d606b01b4a029ec90cc1ae53890540ce6173ea77ac`.
- `dockerImageID` uses `docker image inspect` (the `images` list
  filter cannot match digest refs); `TestCanonicalImagePinned` pins
  the `repo@sha256:<64hex>` form; sandbox tests pin `golang@sha256:`.

## 4. Gates and regression tests

| Gate | Result | Bundle |
| ---- | ------ | ------ |
| `dev:test:focused -- --pkgs ./cmd/studio/` | pass=339 fail=0 skip=4 | `plans/evidence/test-overhaul/localgate-20261208T024051Z-p1951413/` |
| `dev:test:focused -- --pkgs ./server/` | pass=145 fail=0 skip=0 | `plans/evidence/test-overhaul/localgate-20261208T024408Z-p1959501/` |
| `task policy:check` | deps+boundary+endpoint PASS | (stdout, this session) |
| hermetic `scripts` lane | PASS | `plans/evidence/v0-impl/gates-20261208T022428Z.log` |

- `TestDevTestReapsSigkilledOrphan`: PASS in-gate (victim SIGKILLed
  mid-run → orphan reaped; live-labeled marker kept). Two test-harness
  bugs found red-then-green during verification (victim pid was the
  `go run` wrapper, not the container owner; build CWD was the package
  dir) — both fixed in the test, no product change; intermediate red
  bundles `localgate-20261208T023610Z-p1931471` (timeout) and
  `localgate-20261208T024014Z-p1943906` (build CWD) retained in-tree,
  unpublished.
- Sweep units (`TestOwnerAlive`, `TestSweep*`, 6 tests): all PASS in-gate.
- Hermetic `unit-root`: BLOCKED ON PEER (prompt80/UI agent), not on this
  work — `TestNoProdDbenvImport` fails on peer's `cmd/studio/devseedui.go`
  dbenv import, and 8 peer-test skips (`TestSeedUI*`, `TestIntakeSubmit*`)
  are unallowlisted. Untouched per peer protocol; peer to fix. This
  work's kill-test skip is correctly allowlisted (absent from the
  unclassified list).

## 5. Safeguard mapping

1. PID reuse: owner identity = pid + `/proc` start time (`procStartTicks`);
   stale-pid containers are reaped, live owners (pid+start match) kept,
   unknown/foreign owners never touched. Proven by the kill test's
   live-marker leg.
2. Prune safety: default sweeps dead owners only; `--force` required for
   live + legacy unlabeled containers. Proven by safe-prune output above
   and `TestSweepForceRemovesLiveAndLegacy` /
   `TestSweepDeadRemovedLiveKept` units.
3. Cleanup scope: sweep matches `studio.io/managed=true`-labeled or
   `studio-devtest-*`-prefixed containers only (legacy prefix requires
   `--force`); images never removed. Foreign containers observed and
   left running.
