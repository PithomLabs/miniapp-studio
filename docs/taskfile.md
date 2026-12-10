# Taskfile reference — `task dev:*` commands

The complete operator reference for the project's Taskfile layer.
`Taskfile.yml` (root) includes the `dev`, `op`, `t1`, `release`,
`kernel`, and `policy` namespaces. Tasks orchestrate the canonical
`studio` Go verbs — they never reimplement application logic. Every
task runs `go run ./cmd/studio` from the repo root, so no build step
or install is needed.

Related contracts: [dev-contract](dev-contract.md) (database lifecycle
rules). (v0.2.0 G0: the init/serve/migrate/invite/capability/attest
tasks and their docs retired with the v1 control plane.)

## Concepts

**File handoff, never transcription.** `dev:bind` writes two files: the branch
binding (`~/.config/miniapp-studio/dev-neon.json`, identities only) and the
DSN (`~/.config/miniapp-studio/dev.dsn`, outside the repo, mode 0600).
Every other task consumes both by path. Credentials never appear in task
output, logs, or chat.

**Overridable vars.** Every path and name is a Taskfile var; override per run:

```
task dev:setup DSN_FILE=/elsewhere/dev.dsn
```

| Var | Default | Purpose |
|---|---|---|
| `METADATA_FILE` | `~/.config/miniapp-studio/dev-neon.json` | Branch binding from `dev:bind` |
| `DSN_FILE` | `$HOME/.config/miniapp-studio/dev.dsn` | Owner database URL (0600) |
| `NEON_PROJECT` / `NEON_BRANCH` | `miniapp-studio-dev` / `dev` | Bind targets |

**Production guard.** Every `dev:*` command refuses platform-protected
branches and `production`/`prod` names before touching Neon; bindings
predating branch identity fail closed with a re-bind instruction. Mark
production branches Protected in the Neon dashboard.

**Two database classes.** The shared dev database `studio_dev_ui`
(target of the broker verbs; must already exist with the broker chain
applied — preparation tooling is a G1 item, until then provision it
from a migrated template) versus disposable run-pattern databases
`studio_test_run_*` (fresh per test process, reaped when stale).
Tests never touch the shared database.

## Setup tasks

### `task dev:bind`
Binds a Neon project/branch by name. Resolves IDs via the local `neon`
CLI, records branch identity (name + platform protection marker), refuses
production targets, streams the connection string directly into the 0600
DSN file (refuses to overwrite — delete explicitly to re-fetch), and
writes the binding file. Re-run after toggling branch protection or when
told a binding predates branch identity. If the DSN step fails, the CLI's
sanitized diagnostic is shown (DSN-shaped text is redacted).

### `task dev:setup`
Neon preflight: prints bound project/branch, then verifies endpoint
binding, verify-full TLS, and the live server version. Provisions
nothing. First check when anything downstream misbehaves.

### `task dev:doctor`
Full diagnosis: toolchain, endpoint, database, and migrations, ending in
an explicit pass/fail per check (including the production-guard check).
Fails loudly with causes, never silently.

### `task dev:diag-roles`
Records `studio_lookup` capability booleans (member/set/admin/inherit) to
`~/.config/miniapp-studio/dev-diag-roles.json`. Secret-free; used to diagnose 42501-class
permission failures with evidence instead of guesses.

## Database tasks

### `task dev:reset`
Drops stale run-pattern databases on the bound branch — and only those
(anything else is refused by name, so `studio_dev_ui` is immune).
Always preview first: `task dev:reset -- --dry-run`, then execute with
`task dev:reset -- --yes`. Refuses to run with neither flag.

## Test tasks

### `task dev:test`
The complete LOCAL gate on disposable Docker PG18 (no Neon): builds a
migrated template database, then runs the database-touching packages
serially (`-p 1`), handing DSNs to the test binary as child-only
environment (never logged). Self-capturing proof (proof.json +
transcript under `plans/evidence/test-overhaul/`). Extra flags pass
through after `--`:

```
task dev:test -- -- -run 'TestFoo|TestBar' -timeout 15m -v -count=1 2>&1 | tee test-run-foo.log
```

The double `--` is load-bearing (task separator + passthrough
terminator); `-count=1` defeats result caching; `set -o pipefail` first
so a failing suite can't hide behind `tee`'s exit code.
`dev:test:focused` scopes to packages (`PKGS='./grants/...'`);
`dev:test:neon` is the narrow owner-terminal hosted proof after a
green local proof.

### `task dev:bootstrap`
The fresh-environment chain: `setup` → `doctor` → `test`, in
order, stopping at the first failure.

## Fingerprint tasks

### `task dev:fingerprint`
Prints the machine-readable environment record (JSON, R312 fields: toolchain,
project/branch identity, TLS posture, migration versions). No credentials.

### `task dev:parity-capture`
Captures the fingerprint to `~/.config/miniapp-studio/dev-parity.local.json` for
cross-environment comparison (local vs Sprite vs CI).

## Secrets tasks

### `task dev:secrets-validate`
Validates a dotenv file against the secrets registry (strict
`KEY=VALUE` subset; unknown keys, duplicates, empties, and `export`
rejected) and reports every registered variable's status (names
only — values never print). Extra secret files audit via
`-- --check-files a,b` (must be owner-only; see
[secrets](secrets.md)). `ENV_FILE` overrides the path (default
`./dev.env`).

### `task dev:secrets-plan`
Shows the sync plan for one environment (`ENV`, default `dev`):
registered keys in scope with sensitivity and rotation, and whether
each value is present in the dotenv file. Local planning only —
performs no Fly/network operations.

## Broker tasks (tenant credentials, option A)

### `task dev:broker-init-kek`
Generates the broker KEK (32 random bytes, 64 hex chars) into a
0600 file. Refuses to overwrite; `KEK_FILE` overridable (default
`$HOME/.config/miniapp-studio/broker-kek`). Run once per
environment, from the owner terminal.

### `task dev:broker-enroll`
Seals a tenant/provider refresh token into `studio_dev_ui`
(`TENANT`, `PROVIDER`, `REFRESH_FILE` — no defaults; the refresh
file must be 0600 and is never a flag). Prints names only.
Re-enrollment overwrites and clears revocation (re-consent path).

### `task dev:broker-revoke`
Marks a credential revoked; future mints fail. Missing credentials
are a typed error, not silent success.

### `task dev:broker-leases`
Lists lease metadata for a tenant (scope + lifecycle only;
`-- --provider P` filters). Tokens are never stored, so there is
nothing to leak. There is deliberately no mint verb: minting
happens only inside broker process memory (see
[broker](broker.md)).

(Retired in v0.2.0 G0: the invitation, capability, attestation,
and serve task families with their docs — the v1 tenant-onboarding
and local-UI surface died with the control plane.)

## Common workflows

**First day on a machine:** `dev:bind` → `dev:setup` →
`dev:test -- -- -run <gate>` for whatever you touch.

**After pulling upstream:** `dev:setup` (confirms binding + versions) →
`dev:test` (full local proof on disposable Docker PG18).

**Something broke:** `dev:doctor` first (it names the violated invariant),
`dev:diag-roles` for permission errors, `dev:reset -- --dry-run` if stale
run databases are suspected.

## Troubleshooting

| Symptom | Cause | Fix |
|---|---|---|
| `predates branch-identity metadata` | Binding written before the guard existed | `rm $DSN_FILE && task dev:bind` (re-fetches same credential) |
| `refusing to overwrite …dev.dsn` | Rotation protection | Delete explicitly, then re-run (see above) |
| `refusing protected/denylisted branch` | Prod guard engaged | Bind a development branch instead |
| `neon connection-string: exit status 1: …` | Neon CLI/API-side failure | The sanitized CLI diagnostic follows the colon; fix that cause and re-run |
