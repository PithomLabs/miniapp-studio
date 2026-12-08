# Local testing strategy v1 (2026-12-08)

Canonical, enforceable testing layers for Miniapp Studio. Every
active lane states its command, prerequisites, owner, cleanup
contract, skip rules, and evidence. Hermetic and database-backed
gates stay separated; no gate provisions databases in GitHub
Actions; no silent skips.

Companion: the ownership contract
(`local-test-lifecycle-contract-v1.md`) — every lane below
that creates containers emits the contract's label schema and
reconciles through the common sweep (`dev test` preflight or
`dev test --prune`).

## 1. Hermetic/unit tests

- Command: `task release:gates:hermetic` (runs
  `scripts/ci/hermetic-gate.sh`: unit-root + race legs + policy
  + scripts + admit + deploy; `TEST_DATABASE_URL` forcibly bogus).
- Prerequisites: Go toolchain only. Must not require or contact
  Docker or external databases.
- Owner/cleanup: none (no external resources).
- Skip rules: every database/docker skip must name its
  precondition AND appear in `scripts/ci/skip-allowlist.txt`
  (exact allowlist, fail-closed both directions via
  `skipcheck.py`). Unclassified skip = gate failure.
- Evidence: `plans/evidence/v0-impl/gates-<ts>.log` + per-leg logs.
- Kernel leg: `task kernel:test` (memory implementations;
  pass/skip counts pinned by countcheck).

## 2. Docker-backed local integration tests

- Command: `task dev:test` (full) / `task dev:test:focused`
  (`-- --pkgs ...`, `-- --db-only`, `-- -run NAME`).
- Prerequisites: local Docker daemon + canonical PG18 image
  (digest-pinned; refuse-to-substitute when absent).
- Owner: the `dev test` process (pid+starttime+boot labels,
  lane `devtest`).
- Cleanup contract: deferred bounded reap on every exit path
  (green, red, setup failure, first signal); preflight sweep
  reconciles dead owners each run; SIGKILL orphans reconcile
  at the NEXT preflight/prune (never immediate — no
  supervisor). Second signal escapes a stuck shutdown (exit
  128+signo). `--keep` persists via keep-label (exempt from
  safe mode; explicit rm or `--force` releases).
- Skip rules: none local (docker absence fails loudly —
  `testdb` suites skip only with the documented no-binding
  cause, allowlisted for hermetic runs).
- Evidence: per-run dir under `plans/evidence/test-overhaul/`
  (`proof.json` + `go-test.jsonl`, never overwritten).

## 3. Database-backed suites

- Suites: `testdb`-guarded packages (19 pinned pkgs, PG18-only
  via `WantPGMajor`, production refused), `migratedb` ambiguity
  battery (own disposable PG, lane `migratedb`). Version refusal
  is enforced by hermetic unit tests over the gate classifier
  (no probe server of any other major exists).
- Commands: via layer 2 (`dev:test -- --db-only` / focused);
  `migratedb`/`testdb` lanes run inside that gate.
- Owner/cleanup: per-suite provisioners emit contract labels;
  in-process cleanup (TestMain/`t.Cleanup`) is best-effort,
  common sweep is the backstop. No fixed names, no blind
  pre-remove anywhere.
- Skip rules: `testdb` no-binding skips (documented cause,
  allowlisted); docker-absent skips (documented cause).
- Evidence: layer-2 proof bundles.

## 4. Sandbox/build tests

- Lanes: `server` dockerSandbox (lane `validate`, named +
  labeled containers, 5m timeout), `sandbox.Runner`
  (lane `sandbox-runner`, `phase-d-run-*` + labels, defer rm
  + timeout kill).
- Commands: via layer 2 (`--pkgs ./server/`, `./sandbox/`).
- Owner/cleanup: calling process identity on every run;
  daemon `--rm` covers container exit; common sweep covers
  dead-owner strays (hung inner + dead owner).
- Skip rules: docker-absent skips (documented cause,
  allowlisted); proofs unproven-without-engine (never green).
- Evidence: layer-2 proof bundles + per-check evidence.

## 5. Owner-infrastructure-only and hosted tests

- Commands: `task dev:test-neon` (exact-tree fresh-proof gate),
  `task kernel:test:db` (Neon PG18 k18 branch, guarded — see
  below), `task mcp:t2` legs, `task kernel:test:db:neon`,
  live probes / sprite-smoke / serve / boundary suites.
- Prerequisites: owner-provisioned bindings (0600 files),
  owner terminal. Never in CI, never by agents.
- Owner/cleanup: per-suite (documented in each runbook).
- Endpoint guard (`kernel:test:db`, enforced in-test, not
  convention): the suite TRUNCATEs, so `testDSN` proves
  scratch BEFORE any destructive statement — loopback allows
  (PG18-checked); `*.neon.tech` requires the pre-stamped k18
  scratch marker + PG18; anything else (incl. unparseable and
  keyword-form DSNs) fails hard. One-time stamp: `task
  kernel:neon:stamp` (requires typing the branch host).
- Skip rules: binding-absent skips with the documented cause.
- Evidence: versioned transcripts per runbook.

## 6. Parked/manual workflows

- `Taskfile.miniapp1.yml` db:up/down: PARKED (file-level; no
  gate may invoke). `miniapps/mom_n_pop` estimator:db:up/down:
  MANUAL-ONLY (no gate invokes; gated path is `mompop:host:test`
  via the labeled `scripts/runtime/test-db.sh`, lane `runtime-sh`).
  `scripts/vision/sos-bootstrap.sh`: active via
  `task vision:sos:bootstrap` (labeled, lane `sos`; trap is
  best-effort, sweep is the guarantee).
- Activation precondition (all parked/manual infra): adopt the
  lifecycle contract first (unique names, OwnerLabels lane tag,
  canonical digest image, no blind pre-remove). Until then,
  manual `db:down` after any manual use.
- `hostexec` broker (B8): VERIFIED LATENT — no live executor in
  any active lane (argv exact-pinned, tests fake-only). Its
  name-regex sweep is sound for nano-unique names; residual =
  no owner labels (invisible to the common sweep IF ever run
  live + broker dies with a hung container). Activation
  precondition: emit OwnerLabels at OpContainerRun creation.
  Its toolchain chain (`testrunner/Containerfile`
  debian:stable-slim → `studio-test-runner:1`) pins on activation.

## Image identity (all lanes)

- Canonical PG18: `testlifecycle.PostgresImage`
  (`postgres@sha256:0115…e71`) — single Go constant; CI
  service line and both shell literals pinned equal by test.
- Go sandbox: digest-pinned in `server/validate.go`.
- No other database image exists anywhere in the live tree: no
  probe server of any other major, no exception. No mutable
  image may enter an active lane.
