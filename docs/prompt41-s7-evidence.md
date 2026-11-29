# S7 evidence — broker + Hearth deploy + kill switch

## Built

- `deploy/bundle.go`: deterministic workspace packaging from the
  live filesystem (uncommitted/untracked included, no GitHub
  assumption). Allowlist ships miniappspec.json + intent.md only;
  authority artifacts (approvals, owner, sessions) never ship.
  Identity = bundle digest; git contributes an opportunistic
  local-only short SHA (`nogit` fallback).
- `deploy/broker.go`: `Deploy` (build → consume → transfer →
  per-file digest verify → atomic switch → service register →
  identity+service health gate → receipt, with failure-stage
  receipts), `Stop` (pre-state → service removal → stopped
  marker → post verify → receipt, bound to the deployed
  release so workspace drift can neither misdirect nor block
  the kill switch), `Rollback` (receipt-bound target, presence
  + identity check, switch, health gate, receipt).
- `deploy/consume.go`: Flock-serialized verify+claim with O_EXCL
  markers — exactly one concurrent consumer wins; failed
  verification burns the claim (proven by race test).
- `deploy/lock_unix.go` + `lock_other.go`: cross-process
  flock serialization (single-process fallback off-unix,
  documented).
- `deploy/receipt.go`: 0600 receipts, chronological listing,
  `LatestDeploy`/`FindRelease` oracles for stop/rollback.
- `deploy/sprite.go`: SpriteBackend over `fly.SpriteManager`
  (fixed argv only — mkdir/cat/sha256sum/ln/readlink/rm —
  charset + `..` validated, no shell ever; HOME resolved and
  validated).
- `deploy/double.go`: exported in-memory SpriteDouble with
  scripted faults (digest/health/service) for rehearsal; S8
  reuses it.
- `approve` v2: Binding gains BundleDigest; `Verify(rec, live)`
  compares caller-assembled bindings; ceremony shows the bundle.
  Tool bump v1→v2 (no production records existed).
- CLI: live `deploy-request` (owner check, TTY gate for sprite
  target, 0600 token file, explicit `--approval` or unambiguous
  auto-discovery), `stop`, `rollback`; `approve` binds per
  operation (deploy→workspace+bundle, stop/rollback→receipts,
  machine target refused as unimplemented).

## Six requirements — status

1. Local custody: proven (uncommitted/untracked packaged; git optional).
2. Artifact integrity: approval binds spec + bundle digests; broker rebuilds and compares.
3. Consumption: atomic verify+claim, race-tested, replay refused.
4. Trusted broker: only broker path mutates remotes; agents reach it via request+approval.
5. Hearth: immutable releases, verified transfer, atomic switch, serialization, identity+service health, rollback — all rehearsed on double AND real local FS.
6. Kill switch: authoritative stop with pre/post states, marker, receipt.

## Explicit S8 carryover (not a gap in S7)

The broker registers the service entrypoint contract
(`studio app run-release --release <relid>`); the S8 runner
implements it. S7 health verifies deployed identity + service
state; S8 demonstrates live execution. `machine` target refused
honestly (no driver exists).

## Gates (this session)

- `gofmt`/`go vet` clean; `go build ./...` green.
- deploy (16 tests incl. race, drift, faults, stop/rollback
  lifecycles), approve, cmd/studio, spec, runner, tools,
  server, generate, wizard suites all PASS.
- gateway: one transient failure in an S7-untouched package,
  green on three consecutive re-runs (105/105 verbose) —
  recorded as flake, not a blocker.
- Zero live Sprite calls; rehearsals local-only per boundary.
