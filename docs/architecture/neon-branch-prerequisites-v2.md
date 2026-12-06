# Neon Branch Prerequisites v2 (per-environment)

Supersedes v1 (preserved byte-identical): PG16 retired 2026-12-04
(owner decision; PG18-only standard, matching dbenv.WantPGMajor).

| Field | Value |
|---|---|
| Status | PROPOSED (ships with TB7; corrections welcome pre-approval) |
| Date | 2026-12-04 (UTC) |
| Authority | Technology Boundary Policy v1 §3; `dbenv.PolicyFromEnv` (verified code) |

Every environment binds exactly one Neon branch via metadata. No local, Docker,
Testcontainers, or Sprite-hosted PostgreSQL exists in the policy path.

## Required metadata (all environments)

`NEON_PROJECT_ID`, `NEON_BRANCH_ID`, `NEON_ENDPOINT_HOSTS` (comma-separated exact
endpoint hostnames, normally one; pooled + direct makes two), `NEON_PROJECT_NAME`,
`NEON_BRANCH_NAME`, `NEON_BRANCH_PROTECTED` (`true`/`false`). Absent or malformed
metadata fails closed (`dbenv.ErrNoPolicy`) with setup instructions — never a
default branch, never a localhost fallback.

## Per-environment binding

| Environment | Branch source | Provision / verify commands (verified targets) |
|---|---|---|
| Local dev | Neon developer branch | `task dev:bind`, `task dev:setup`, `task dev:doctor`, `task dev:test` |
| Agent/Sprite workspace | Dedicated Neon agent branch | Same `dev:*` binding flow on the Sprite; isolated worktree per task |
| CI | Fresh Neon CI branch per run (target state; current service container is a recorded TB8 violation) | TB8 migrates; until then see ADR-007 track note in `ci.yml` |
| PR preview | Neon PR branch | Per roadmap §11 env contract; exact target verified at TB8 |
| Staging | Persistent Neon staging branch | Same; migration rehearsal per roadmap |
| Production | Protected Neon production branch/project | Owner-terminal only; `RefuseProductionBranch` guards test paths |
| Generated Miniapps | App-owned Neon database/branch | DSN validated via endpoint policy before kernel Store open (template rule; see residual below) |

## Credential rules (verified code)

- DSNs travel in 0600 files or env, never flags/URLs/logs (`bind.go`,
  `secrets` registry, `loadCLISecret`).
- DSN files are normalized to `sslmode=verify-full` on write
  (`normalizeDSNFile`); weaker modes never persist.
- Owner-terminal commands print prerequisites and fingerprints, never values.

## Kernel T2 legs (TB8)

- One Neon project on PG18 (PG majors are per-project) with a test branch.
  Source: [Neon compatibility](https://neon.com/docs/reference/compatibility)
  ("Neon supports Postgres 14–19; version selected per project").
- Environment: `KERNEL_PG18_TEST_URL` (full DSN with `?sslmode=verify-full`;
  owner-managed, never committed).
- Verify: `task kernel:db:check` (fail-closed presence gate), then
  `task kernel:test:db` (PG18 leg, `-race`).
- No superuser-dependent statements in kernel migrations/tests (verified TB8),
  so `neon_superuser`-membership roles suffice.
- Docker `kernel-pg16/18` flow is retired (TB8); historical references in
  evidence docs and old prompts are left intact as archive.
- Neon PG16 retired 2026-12-04 (owner decision); v1 kept as archive.

## Residuals (explicit, not silent)

- R-TB7-1: kernel `pgstore` takes its DSN as given (kernel cannot import `dbenv`
  under stdlib+pgx-only). Studio callers are routed (coverage table in
  `plans/evidence/tech-boundary/tb7-v1.log`); Miniapp boot code MUST validate
  via endpoint policy before opening a kernel Store. Enforcement: golden-template
  default (future T1 work) + review checklist (now).
- R-TB7-2: `server.New` trusts `cfg` (library entry); validation lives at the
  four CLI call sites (`serve`, `mcp serve`, gateway provision/upgrade).
  Direct `server.New` embeds own their validation; lint-allowlisted with this
  justification.
