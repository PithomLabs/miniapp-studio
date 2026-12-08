# P13 publication verification record (v1)

Pre-push verification of the exact pushed bytes
(`f333d6a`, parent `b716a31`), executed from pristine
checkouts so worktree dirt cannot influence verdicts.

## Hermetic lane (git-aware clone @ f333d6a)

- `./scripts/ci/hermetic-gate.sh`: exit 0,
  436/436 skips classified, 0 failures, 0 stale,
  0 drift. Reason enforcement holds live (zero
  false positives across the full stream).

## DB lane (same clone, `task release:gates:db`)

- exit 0: pass=1151 fail=0 skip=22 pkgs=20,
  duration 332s, PG 18.7 localhost Docker.
- Skips: store 4, testdb 3, sandbox 11, cmd/studio 4
  (T2/hosted + toolchain-image classes only; zero
  binding skips). Counts identical to the p12
  baseline — the remediation introduces zero
  behavioral drift in either lane.

## Static gates (same clone)

- `go test ./scripts/`: green (incl. new M2/M3/M4/L2
  drills). `ci-parity.sh`: 17/17 PASS. `sdk:test`
  pinned-green (27/0/0).

## Provenance

- Verified bytes: full SHA recorded at push time in
  the publication report. Worktree dirt (peer
  prompt80/UI files) provably absent from all runs
  above (pristine checkouts). No shared-Neon,
  production, OD-2/OD-5, W10, or hosted-CI actions.
