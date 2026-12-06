# v0.1.0 operations (prerequisites + instructions)

## Prerequisites

- Go 1.27+, `task` 3.x, `psql`, `docker` (scratch PG only),
  `curl`, `openssl`, `jq` (evidence inspection).
- Studio Neon project (owner-provisioned; branch metadata via
  `~/.config/miniapp-studio/dev-neon.json`, DSN via `~/.config/miniapp-studio/dev.dsn`
  — never on the command line).
- Miniapp-owned Postgres 16+ (Neon for proof; local/docker
  for development). Never the Studio database.
- Fly credentials (deployments; owner-terminal).

## Build / test

```sh
task mompop:test          # reference Miniapp: fmt + vet + -race
task kernel:test          # kernel hermetic (-race, no DB)
task kernel:test:db       # kernel PG legs (Neon; owner-terminal)
task mcp:test             # MCP suite (live legs skip)
task policy:check         # dependency + boundary + endpoint gates
go test ./scripts/        # script gates
```

## Migrate

```sh
task dev:init              # Studio: provision + framework baseline
task dev:migrate           # Studio: forward-only migrations
ESTIMATOR_TEST_DATABASE_URL=... task mompop:test:db   # Miniapp persist suite (migrates)
```

Migration sets: Studio `store/migrations` (bounded adapter,
framework-v6/app-role/dirty gates), kernel `pgstore`
(advisory-locked), durable (advisory-locked, versioned),
Miniapp `persist/migrations` (advisory-locked, version-gated),
River (version-pinned). All idempotent; safe for concurrent
boot. Never edit an applied migration — forward-only.

## Release

```sh
task release:gates        # umbrella: every §12 gate with evidence
```

Per-gate evidence lands in `plans/evidence/v0-impl/` with
PASS/FAIL/BLOCKED/NOT RUN discipline. Live legs name the DB
version and environment. See the [go/no-go pack](gates.md).

## Recovery

- **Killed transactions**: single-tx submits roll back clean
  (proven by kill-restart tests); retry with the same
  idempotency key replays (no gaps, no dupes).
- **Crashed workflows**: wake turns adopt expired leases and
  replay from history (durable recovery tests).
- **Failed deploys**: drifted snapshots refuse before transfer;
  re-validate and re-bind (`deploy` H1 tests).
- **Backup assumptions**: Miniapp-owned state backs up with
  the Miniapp's own database (documented; operator-owned).
  Studio state backs up with the Studio database. No
  cross-database transactions exist to coordinate.
