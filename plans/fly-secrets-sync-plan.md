# Fly Secrets Seamless Experience — Implementation Plan (planning-only)

**Goal:** close the deploy half of secrets management. Local file-driven
secrets already work end to end (`dev bind`, `dev serve`, dotenv +
registry + `secrets-validate`/`secrets-plan`). This plan adds the
missing Fly side: registry-driven sync of secret *values* into
`fly secrets`, drift detection, and the narrowest viable Sprites story
— without weakening any existing boundary.

**Authorization:** planning only. No code, Fly, or credential actions
in this turn.

## 1. Current-state inventory (source-verified 2026-12-03)

- `secrets/registry.go`: `StudioRegistry()` inventory with
  Scope/Sensitivity/Rotation/Environments; `FlySecrets()` structural
  rule (every `SensitivitySecret` entry travels as a Fly secret).
- `secrets/load.go`, `dotenv.go`: strict multi-source load
  (env / `*_FILE` / dotenv), exactly-one-source rule, no-secrets-via-flags,
  tenant-scope broker routing, `MaterializeForChildren`.
- `cmd/studio/devsecrets.go`: `dev secrets-validate`, `dev secrets-plan`
  (local only, no Fly calls). **No sync/push verb exists.**
- `scripts/w0/probe-fly.sh`: flyctl *reads* only
  (`apps/status/machines/secrets-list`). No flyctl writes anywhere in
  repo Go, scripts, or Taskfiles (verified by search).
- `deploy/`: broker/releaser over local releases (+ `systemd/`); **no
  Machines API client, no flyctl integration, no env plumbing.**
- `fly/`: `SpriteOptions{Region, Labels}` and `ServiceRequest` carry
  **no env**; vendored `sprites-go` SDK exposes environment only as
  per-`Exec`-call process env — no persistent env/secrets API surfaced.
- Standing rules that bind this work: owner-terminal for live Fly ops;
  agent never handles secret values; broker pattern (approval record →
  receipted mutation) for authorized mutations; Taskfile-first;
  versioned evidence logs.

## 2. Non-goals (explicit)

- No Fly Machines provisioner. Nothing in this tree provisions Machines
  today; building one is a separate, larger workstream. This plan covers
  secret *delivery and verification* only, against apps/machines the
  owner already operates.
- No tenant-scoped values over Fly env. Registry rule stands: tenant
  scope resolves via the credential broker, never the environment.
  Sync covers `ScopeDeployment` + `SensitivitySecret` only.
- No secrets in argv, logs, evidence, prompts, or chat transcripts —
  values travel stdin/file-descriptor only, and redaction scans gate
  every evidence bundle touching this flow.

## 3. Design

### 3.1 `dev secrets-sync` (core verb)

New `studio dev secrets-sync --env-file PATH --env NAME --app APP [--dry-run]`
+ `task secrets:sync` wrapper:

1. **Plan phase (reuse, don't reinvent):** load dotenv through the
   registry (`ParseDotEnv`), intersect with `FlySecrets()` for the
   target env. Unknown names, missing required names, and extras are
   hard errors listing names only.
2. **Drift check:** `fly secrets list -a APP --json` (names only) →
   report missing/extra/stale-suspect names. Stale cannot be proven
   (values are unreadable); report "rotation due" from registry
   `Rotation` metadata instead of claiming verification.
3. **Apply phase:** pipe `NAME=value` pairs to flyctl over stdin —
   never argv. Verify against the installed flyctl at implementation
   time whether `fly secrets import` (stdin) exists; if not, use a
   temp 0600 file + `--from-file`-style flag if supported, else STOP
   and report (no argv fallback, ever).
4. **Owner-terminal + approval:** live Fly mutation. Grounding step at
   implementation start: read `deploy/broker.go`/`releaser.go` to
   decide route — (a) broker-routed with approval record + receipt
   (preferred if the broker has a generic mutation path), or
   (b) explicit `--confirm-live` + owner-terminal + receipt file.
   Record the choice with rationale; do not invent a third mechanism.
5. **Post-apply verify:** re-list names; confirm set equality with the
   plan. Values are never read back.

### 3.2 Machines consumption contract (no provisioner)

Document (in the sync verb's help + runbook evidence): Machines receive
secrets as env at boot from `fly secrets`; app code reads process env
through the existing registry loader with `*_FILE`-or-env sources.
No code change — the contract already holds wherever the runtime is
Fly. Anything that provisions Machines stays out of scope.

### 3.3 Sprites minimal path (honest limits)

- **What works today:** per-`Exec`-call env via the SDK's `Env []string`.
  Add a narrow helper (on the existing fly manager, additive only) that
  runs one command with an explicit env allowlist drawn from registry
  names — values supplied by the caller, never logged.
- **What does NOT work:** persistent Sprite env, service-process env
  (`ServiceRequest` has no env field), secret rotation inside Sprites.
- Writing env/secret files into a Sprite via `WriteFile` (secrets at
  rest on a third-party host) requires an explicit owner security
  decision first — proposed default: refuse. Record the decision.
- If the Sprites API later gains first-class secrets, extend
  `SpriteOptions` then; do not emulate with hidden files.

## 4. Work units

### WU-FS1 — `dev secrets-sync` (plan + drift + stdin apply)
- Files: `cmd/studio/devsecrets.go` (+ tests), `Taskfile.*.yml` target,
  `scripts/` wrapper only if multi-step shell is needed (prefer Go).
- Reuse: `StudioRegistry`, `FlySecrets`, `ParseDotEnv`, `secrets-plan`
  output shape, broker-or-confirm decision per §3.1.4.
- Tests (T1, no live Fly): registry intersection incl. unknown/missing/
  extra; drift diff against fixture `secrets list` JSON; stdin-payload
  construction byte-proof (values present, argv clean — assert on the
  exec argv, never on values); unknown-name refusal; tenant-scope
  exclusion (`ScopeTenant` never selected for sync).
- Acceptance: dry-run shows exact set/removal plan with names only;
  `--help` documents the Fly contract; evidence bundle holds plan
  transcript + redaction scan. Live apply proven only in owner
  terminal (T3-equivalent): real `fly secrets set` against a disposable
  or dev app, then names re-listed equal.

### WU-FS2 — Sprites per-exec env helper + limits record
- Files: additive method on the existing fly manager + unit tests with
  the fake manager; doc note on persistent-env limits.
- Tests: allowlist enforcement (unregistered name refused), secret
  values never in errors/logs (redaction scan on test output),
  fake-manager round trip.
- Acceptance: one Exec with explicit env succeeds via fake; limits
  documented; no `WriteFile`-based secret smuggling added.

### Explicitly deferred
- Machines provisioner; Fly-side rotation automation; tenant-secret
  delivery (broker-owned); `WriteFile` env-file approach (needs owner
  security decision).

## 5. Gates and boundaries

- T1 `-race` for all new Go; static guards for any new scripts (mirror
  `scripts/mcp_test.go`: bash syntax, executable bit, no xtrace).
- T2 N/A (no database boundary). T3-equivalent: owner-terminal live
  sync against a dev app + names re-listed.
- Evidence per unit under `plans/evidence/fly-secrets/` with versioned
  `.log` transcripts; every transcript redaction-scanned.
- Frozen boundaries untouched: no new primitive/adapter/engine, no
  Kernel changes, no §5 amendment, no reopening closed findings.
  WU-MCP2/WU-BC/WU-GEN remain ungated by this work; T3 (`task mcp:t3`)
  resumes after.

## 6. Risks

- Installed flyctl may lack a stdin secret-import path → design stops
  at §3.1.3 verification rather than degrading to argv.
- `ServiceRequest`/Sprites API gaps cannot be worked around in-tree;
  the plan records limits instead of emulating.
- Live-apply testing needs a disposable/dev Fly app — owner-owned.
