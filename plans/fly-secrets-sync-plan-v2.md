# Fly Secrets Seamless Experience — Implementation Plan v2 (planning-only)

**Revision note:** v2 incorporates all four corrections from
`plans/fly-secrets-sync-plan-review.md` (verified below against repo
source at `b06bf98` and current official Fly documentation). v1
(`plans/fly-secrets-sync-plan.md`) is preserved unchanged. Structural
changes: file-backed secrets added as WU-FS1B; Sprites reworked to
Connectors-first with a narrowed per-Exec fallback; deployment-scope +
environment enforcement made explicit; staged-by-default activation
semantics; broker routing dropped in favor of explicit Owner-terminal
confirmation with receipts.

**Goal (unchanged):** one registry and one secure local source of truth,
with deployment-specific secret delivery — not one assumption that every
Fly execution environment handles secrets identically.

**Authorization:** planning only. No code, Fly, or credential actions
in this turn.

## 1. Current-state inventory (re-verified)

v1 inventory stands, plus:

- `fly/connectors.go` + `ConnectorManager` (`fly/interfaces.go`): typed
  Connectors REST client (the sprites-go SDK exposes no connector
  management). Credentials never returned, logged, or persisted —
  agents consume provider APIs through the gateway, not secrets.
- `secrets/secretfiles.go`: canonical `*_FILE` inventory
  (`SecretFiles()` + `ExternalFiles()` with per-entry justification)
  and `ValidateSecretFiles` coherence proof. This table — not ad hoc
  path lists — defines which config vars name secret-material files.
- `Registry.FlySecrets()` filters on `Sensitivity == SensitivitySecret`
  **only**: no scope filter, no environment filter. The review's
  correction 3 is confirmed in source and must be enforced at sync time.
- Fly mechanisms (official docs, verified 2026-12-03):
  - `fly secrets import` reads `NAME=VALUE` pairs from stdin; supports
    `--stage` (vault saved, Machines untouched).
  - `fly secrets deploy` / `fly deploy` activates staged secrets.
  - Without `--stage`, set/import updates Fly-Launch-managed Machines
    (restart/replace); Machines made with `fly machine run` are NOT
    covered by that path.
  - File delivery: `fly machine update --file-secret /path=SECRET`
    (content must be base64), `[[files]]` `secret_name` in fly.toml,
    Machines API `config.files[].secret_name`. Updating an existing
    Machine's files restarts it.
  - App secrets inject as env vars into every Machine of the app at boot.

## 2. Non-goals (explicit, revised)

- No Fly Machines provisioner (unchanged from v1).
- No automatic rotation; `Rotation: static|rotating|session` is a
  policy class for reporting, never a claim that a credential is
  currently due or fresh.
- No automatic deletion of remote secrets absent locally; unmanaged
  remote names are reported, never silently removed.
- No persistent Sprite secrets, no secret files written into Sprites,
  no unbounded forwarding of production credentials into coding-agent
  Sprites. Agent environment stays separate from Miniapp execution
  environment.
- No tenant-scoped values over Fly env (registry rule stands).
- No second secrets loader: the existing local
  file/dotenv loader remains the single application-side
  configuration contract.

## 3. Design

### 3.1 Delivery model (authoritative table)

| Workload | Secret delivery |
|---|---|
| Local development/testing | Existing secure dotenv + file-driven loader (unchanged) |
| Fly Machines (env consumers) | Fly App Secrets injected at boot (WU-FS1A) |
| Fly Machine file consumers | Base64 app secrets mounted via `secret_name` (WU-FS1B) |
| Fly Sprites, supported API providers | Existing Fly Connectors (no secrets cross) |
| Fly Sprites, arbitrary runtime vars | Explicit, allowlisted per-Exec injection from a trusted secret source; no persistent storage (WU-FS2, narrow) |

Do not claim Fly App Secrets are automatically available inside
Sprites; no documented mechanism establishes that.

### 3.2 WU-FS1A — registry-driven stdin-only sync, staged by default

`studio dev secrets-sync --env-file PATH --env NAME --app APP`
(+ `--stage` default-on; `--apply-now` requires explicit Owner
confirmation) + Taskfile wrapper:

1. **Selection (enforced, not assumed):** sync set =
   `Scope == deployment` AND `Sensitivity == secret` AND target env ∈
   `Variable.Environments`, intersected with dotenv names. Unknown,
   missing-required, and extra names are hard errors (names only).
   `FlySecrets()` alone is insufficient — the command applies the full
   predicate and tests pin each clause.
2. **Consumers check:** Fly App secrets reach *every* Machine in the
   app, so a registry `Consumers` list does not bind at the Fly
   boundary. The plan phase prints, per secret, its declared consumers
   alongside the target app; syncing a privileged credential (e.g. a
   migration-role DSN) into a shared app requires either separate Apps
   per trust tier or a verified process-level scoping story recorded
   in the evidence. No silent fan-out.
3. **Drift check:** `fly secrets list -a APP` (names only) → report
   missing / extra / unmanaged names. Managed = in the sync set.
   Unmanaged remote names are reported, never deleted. Verification
   compares managed names + deployment status only — never plaintext
   values (unreadable by design).
4. **Apply:** pipe `NAME=VALUE` pairs to
   `fly secrets import --stage --app APP` over stdin (verified
   mechanism). No argv values, no temp files holding values (stream
   directly), no fallback.
5. **Activation (separate Owner action):** staged values activate only
   via an explicit Owner-run `fly secrets deploy` / `fly deploy` (or
   documented equivalent). Default sync never restarts Machines.
6. **Approval + audit (not the deploy broker):** per review, do not
   force this through `deploy/broker.go` (built around release
   deploy/stop). Instead: explicit Owner-terminal confirmation +
   receipted mutation — every apply writes a receipt (UTC time, app,
   managed-name set, `--stage` flag state, flyctl exit/output
   head with values redacted) into the evidence bundle. Approval and
   audit requirements from §5 of the parent program still apply.

### 3.3 WU-FS1B — file-secret sync and secure mapping

`studio dev secrets-sync-files` (same Taskfile family):

1. **Source of truth:** `SecretFiles()` + `ExternalFiles()` tables
   (not a new list). Only entries whose material the local flow can
   legitimately read (bootstrap secrets dir, serve-init outputs) are
   eligible; each ineligible entry is reported with its standing
   justification, never force-included.
2. **Delivery:** for each eligible file: read bytes via the audited
   secure opener → base64 in memory → `fly secrets import --stage`
   under a derived secret name → `fly machine update --file-secret
   /path=SECRET` per target Machine (or `[[files]]` declaration where
   the app is fly.toml-managed — implementation records which path
   was taken and why). Owner-only file permissions on the mounted
   path; verify the mode post-apply where the API reports it.
3. **Loader compatibility (acceptance-critical):** after delivery, prove
   the existing application loader reads the mounted paths: the same
   `*_FILE` variables resolve through the unchanged loader against a
   fixture mimicking the mounted layout. No second loader, no
   path-munging shims.
4. **Activation:** machine update restarts the Machine — same separate
   Owner action rule as WU-FS1A. Never bundled silently into sync.
5. Values never appear in Machine config, command arguments, logs, or
   evidence; base64 handled in memory, buffers zeroed where the
   language permits.

### 3.4 WU-FS2 — Sprites (Connectors-first, narrow fallback)

1. **Primary path — Connectors:** for supported API providers, Miniapps
   and agents use the existing `ConnectorManager` connections; no
   secret values cross into any Sprite. Work: document the exact
   provider→connection→Sprite wiring an operator performs
   (runbook evidence), plus a negative test proving a Sprite-side
   caller cannot retrieve credential material through the manager.
2. **Fallback — allowlisted per-Exec injection:** only where Connectors
   cannot serve and the owner justifies it per variable: extend the
   existing fly manager (additive) with one method running a command
   with an explicit env allowlist drawn from registry names, values
   from the trusted local source, nothing persisted, nothing logged.
3. **Prohibited in this unit:** persistent Sprite secrets, secret
   files written via `WriteFile`, production credential forwarding
   into coding-agent Sprites on admission-pass alone.

## 4. Work units

### WU-FS1A — stdin-only staged sync
- Files: new verb in `cmd/studio/devsecrets.go` (+ tests),
  Taskfile target, runbook evidence.
- Reuse: `StudioRegistry`, `ParseDotEnv`, `secrets-plan` output shape,
  Fly CLI mechanisms verified above.
- Tests (T1, no live Fly): selection predicate per clause (scope /
  sensitivity / environment / unknown / missing / extra); drift diff
  against fixture `secrets list` JSON incl. unmanaged-remote reporting
  and no-delete rule; stdin-payload construction byte-proof with argv
  cleanliness assertion (exec argv captured, values absent); staged
  default + explicit-activation separation (no deploy invocation from
  the sync path).
- Acceptance: dry-run shows exact managed set + consumer warnings;
  `--help` documents the Fly contract; evidence holds plan transcript
  + redaction scan. Live proof is owner-terminal T3-equivalent against
  a dev app: names re-listed equal, machines untouched until explicit
  deploy.

### WU-FS1B — file-secret sync
- Files: new verb + Taskfile target + tests as above.
- Tests (T1): eligibility derived from the secret-file tables
  (unknown/unjustified entry refused); base64 round-trip;
  `--file-secret` argv shape proof (`/path=SECRET` pairs, names only);
  loader-compatibility fixture (mounted layout resolves through the
  unchanged loader); mode/permission assertions where observable.
- Acceptance: same dry-run/evidence discipline; owner-terminal live
  proof on a dev app + machine restart explicitly authorized
  separately; mounted-path readability verified post-apply.

### WU-FS2 — Sprites delivery model
- Files: additive fly-manager method + unit tests with the fake
  manager; runbook doc; negative connector-material test.
- Tests (T1): allowlist enforcement, redaction scan on outputs,
  fake-manager round trip, Connectors negative test.
- Acceptance: documented wiring + limits; no persistent-secret or
  file-smuggling code added.

### Deferred (unchanged + extended)
Machines provisioning, automatic rotation, persistent Sprite secrets,
unbounded credential forwarding, tenant-secret delivery (broker-owned).

## 5. Gates and boundaries

- T1 `-race` for all new Go; static guards for any new scripts
  (mirror `scripts/mcp_test.go`).
- T2 N/A (no database boundary). T3-equivalent: owner-terminal live
  sync + file-mount proof against a dev app/machine.
- Evidence per unit under `plans/evidence/fly-secrets/` with versioned
  `.log` transcripts; every transcript redaction-scanned; values never
  in evidence (names, digests-of-shape, and exit codes only).
- Frozen boundaries untouched: no new primitive/adapter/engine, no
  Kernel changes, no §5 amendment, no reopening closed findings.
- `task mcp:t3` stays paused and resumable; this work does not block
  WU-MCP2 or WU-BC.

## 6. Risks

- Fly CLI/Machines API surface drift: re-verify each depended-upon
  flag (`import`, `--stage`, `--file-secret`, `deploy`) against the
  installed flyctl at implementation start; stop on divergence rather
  than improvising argv shapes.
- Machine targeting mistakes (wrong app/machine): mitigated by
  staged-by-default, explicit activation, names-only planning, and
  the per-secret consumer warnings.
- `WriteFile`-based smuggling pressure if the per-Exec fallback feels
  limiting: prohibited without a fresh owner security decision.
