# Prompt46.3 Review — Local Secret Store and Fly Secrets Parity

## Verdict (read first)

A `0600` file under `~/.config/miniapp-studio/` **does not satisfy** the
same-UID threat model. Unix permissions separate users, not processes of
one user: the coding agent runs as the owner, so every owner-readable byte
— file, `/proc/<pid>/environ`, child-process environment — is agent
readable. This was verified, not assumed: `/proc` self-environ reads work,
and `MaterializeForChildren` (process-env inheritance) is precisely the
exposure path to retire.

The recommended architecture:

1. **Split the store**: owner-readable `config.env` (non-secrets; agents
   may read) vs a service-owned `secrets.env` readable only by a
   **separate-OS-identity Studio service**.
2. **Run the trusted control plane as a dedicated system user** owning the
   secret directory, loading credentials once at startup, and exposing
   only narrowly scoped operations over an authenticated local interface.
   Secrets never enter agent-visible files, environments, or responses.
3. **Reuse everything reusable**: the `secrets` registry/loader/parser
   (unchanged contract), `OpenSecure`/`CheckFileMode`, tmp+rename atomic
   writes, operator-token verification, DB-backed sessions, and the
   hostexec typed-op/audit pattern. No new auth framework.
4. **Fly parity is exact**: the same registry maps secrets→Fly Secrets and
   config→Fly `[env]`/machine env, verified against official Fly docs.
5. **CLI delegation credentials are scope+audit boundaries, not identity**:
   a same-UID CLI cannot prove humanness (the same lesson as P1-4), so
   delegated ops must be safe for the agent to invoke; human-only acts
   (provisioning, rotation) run owner-side under the separate identity.

---

## 1. Current configuration architecture

One registry, one loader, three runtimes. `secrets.StudioRegistry()` names
13 variables with sensitivity/consumers/environments; `Registry.Load`
resolves flag→env→`_FILE`→dotenv→default (config-only defaults; secret
defaults structurally rejected; multi-source fails closed naming sources).
`ParseDotEnv` enforces a strict `KEY=VALUE` subset, registry membership,
and byte bounds. `OpenSecure`/`CheckFileMode` audit opened descriptors
(O_NOFOLLOW, regular file, 0600-or-stricter, no TOCTOU; parent-dir swap
explicitly out of scope). Tmp+rename atomic writes are established repo
convention (`bind.go`, `gateway/session.go`, `gateway/outbox.go`,
`deploy/releaser.go`).

Consumption today: server boots through the registry (all secrets into the
server process); CLI resolves the same way and additionally
`MaterializeForChildren`s `OPENROUTER_API_KEY` into process env so local
OpenCode children inherit it — the exposure this review retires.
Operator login verifies token hashes and mints DB-backed sessions carried
as cookies (`server/login.go`, `store`-backed). No CLI→server path and no
CLI credential exist. No Fly deployment exists (no `fly.toml`).

## 2. Complete registry inventory

| Variable | Class | Store (local) | Store (Fly) |
|---|---|---|---|
| `STUDIO_DATABASE_URL` | secret | service-owned secrets | Fly Secrets |
| `STUDIO_OWNER_DATABASE_URL` | secret | service-owned secrets | Fly Secrets |
| `STUDIO_GATEWAY_ORG_SECRET` | secret | service-owned secrets | Fly Secrets |
| `OPENROUTER_API_KEY` | secret | service-owned secrets | Fly Secrets |
| `STUDIO_OPERATORS_FILE` | config (path) | config.env | `[env]` path or baked file |
| `MINIAPP_KEYS_FILE` | config (path) | config.env | `[env]` / baked |
| `MINIAPP_GRANTS_FILE` | config (path) | config.env | `[env]` / baked |
| `STUDIO_SPRITES_TOKEN_FILE` | config (path) | config.env | `[env]` / baked |
| `STUDIO_FLY_ORG` | config | config.env | `[env]` |
| `STUDIO_LISTEN` | config | config.env | `[env]` |
| `STUDIO_SENDER` | config | config.env | `[env]` |
| `STUDIO_WORKSPACE_ROOT` | config | config.env | `[env]` |
| `STUDIO_DEFAULT_MODEL` | config | config.env | `[env]` |
| Fly Connectors GitHub credential | provider-managed | Connectors store only | Connectors store only |
| CLI delegation credential | short-lived delegation | owner provisioned once (§5) | n/a (control-plane-local) |

No variable is stored in two places. The `*_FILE` path entries stay
config-class: the audit rule is that the *targets* they name hold secrets
under owner-only-or-better modes, and the service (not agents) reads them.

## 3. Proposed local storage layout

```
~/.config/miniapp-studio/
  config.env            0644 owner  — non-secrets; agents MAY read
  (no persistent owner-readable secret file — see §4)
Service-owned (see §5), e.g. /var/lib/miniapp-studio/:
  secrets.env           0600 studio — registry secrets only
  operator-tokens.json  0600 studio — token hashes, never tokens
```

- **Split, not single `.env`.** The split is load-bearing: it separates
  readability domains. A single `.env` forces all-or-nothing and would
  either leak secrets to agents or hide harmless config from them.
- Reuse `ParseDotEnv` directly for both files (strictness + registry
  membership + bounds already correct). Reuse `OpenSecure`/`CheckFileMode`
  on open; reuse tmp+rename for rotation writes.
- 0700 directory / 0600 files for the service-owned side; ownership by
  the service identity (not merely mode bits) is the actual boundary.
- Discovery: fixed conventional paths first, explicit `--config`/`--dir`
  overrides second, env last — so no `_FILE` path is ever re-supplied
  after bootstrap. Unknown keys fail closed via registry membership.
- Backup/recovery: owner backs up the service-owned dir like any system
  credential store (documented in runbook; agent never touches it).
- Existing live files (`dev.dsn`, `app-role.pw`, tokens/keys/operators
  JSON — inventoried by name+mode only, contents never read) migrate per
  §10; their values are re-entered owner-side, never copied by the agent.

## 4. Same-UID threat analysis

Adversary: the coding agent running as the owner UID. Verified
capabilities on this machine: read any owner-readable file (0600
included); read `/proc/<own-pid>/environ` (confirmed readable);
drive PTYs; reinvoke the CLI; read all process output. (`sudo` sits
with the human owner, not the agent's sandbox.)

Findings:

1. **0600 ≠ isolation.** Every file-based secret readable by the owner is
   agent-readable. The proposed single owner-readable `.env` therefore
   fails the stated threat model outright. Convenience must not override
   this: the review's binary answer is **no**.
2. **Environment inheritance leaks.** `MaterializeForChildren` places raw
   key material in process env; same-UID `/proc` reads expose it. Any
   design keeping secrets in agent-process environments fails identically.
3. **The hostexec broker is not an isolation boundary.** It runs as a
   systemd *user* unit (same UID); its hardening constrains the broker
   process, and its value is capability-narrowing (9 typed ops, inert
   jobs, audit). Reuse the *pattern* (typed ops, no secrets in requests,
   logged results), never cite it as same-UID protection.
4. **Keyring/secret-service don't fix it either.** `gnome-keyring-daemon`
   exists but the Secret Service grants same-session (same-UID) callers
   access to unlocked collections; kernel keyrings (`keyctl` present) are
   likewise UID-scoped. Both move the file, not the boundary.
5. **The only local boundary is a separate OS identity.** A service user
   owning the secret directory with 0700/0600 modes is unreadable to the
   owner UID (absent sudo, which the agent lacks). This is standard,
   boring, and sufficient. Everything else audited is either equivalent
   to 0600 theater or disproportionate (TPM sealing).

Consequence for the operator token: a bearer token in an owner-readable
0600 file is agent-readable, period. The delegation credential therefore
cannot be an *identity* boundary — same-UID CLI processes cannot prove
humanness, the exact P1-4 lesson. It is a *scope + audit + rotation*
boundary: it must authorize only agent-safe operations (scoped, logged,
secret-free responses), while human-only acts stay owner-side (§5).

## 5. Trusted local control-plane design

- **Identity**: dedicated system user (e.g. `miniapp-studio`), created
  once by the owner (sudo available on this machine). Owns the secret
  directory; group membership grants nothing to the owner UID.
- **Service**: Studio control plane (existing server binary) running as
  that user via a system systemd unit (not user unit), loading
  `secrets.env` once at startup through the unchanged registry/loader.
- **Interface**: Unix domain socket in a service-owned 0750 directory
  shared with a `miniapp-users` group (traverse + connect only), with
  `SO_PEERCRED` peer logging; the secrets directory itself stays 0700
  (never group-readable). The socket serves the typed delegated
  operations only: connector checks, generation dispatch, readiness
  audit. Responses carry results/readiness/sanitized diagnostics —
  never secret values, tokens, or secret paths.
- **Auth**: CLI presents the one-time operator credential; the service
  verifies against its hashes and enforces the CLI scope allowlist. Abuse
  is bounded by scope and visible in audit logs; rotation re-issues.
- **Children**: the service never exports secrets to child environments;
  builder-lane children needing keys run service-side with inherited env
  the agent cannot read (different UID → `/proc` denied).
- **No new framework**: registry, loader, parser, token verification,
  session store, typed-op + audit pattern are all reused. New code is the
  socket listener, the CLI transport, and the scope policy — each small
  and independently testable.

## 6. Fly Secrets mapping

Verified against official Fly documentation (public pages only, fetched
2026-11-30; no API calls, no credentials):

- [Secrets and Fly Apps](https://docs.fly.io/apps/secrets): `fly secrets
  set` writes to a per-app encrypted vault; the host agent decrypts and
  injects values as environment variables at Machine boot on every Machine
  of the app (restarting Machines; `--stage` defers to next start/update).
  `fly secrets list` shows names + digests, never values; plaintext is
  unreadable by design. Secrets are also mountable as files.
- [Machine runtime environment](https://docs.fly.io/machines/runtime-environment):
  Machine env comes from three sources — Secrets, Machine-config env
  settings, and Fly infrastructure vars — confirming non-secret config
  belongs in `[env]`/machine env, not the vault.

Mapping (same registry, both runtimes):

| Registry class | Local (systemd service) | Fly (Machine) |
|---|---|---|
| secret (4 vars) | service-owned `secrets.env`, loaded at start | `fly secrets set` (vault → boot env) |
| config (9 vars) | owner-readable `config.env` | `[env]` / machine env |
| provider-managed (GitHub) | Connectors store only | Connectors store only |

Rules enforced: no local `.env` is ever uploaded into a Sprite/agent
workspace (only individual registered values cross into runtimes, through
the documented mechanism per side); secret rotation is vault/file-side
with no app/spec/prompt edits (§8).

## 7. Provider credential ownership

GitHub credentials live **exclusively** in the Fly Connectors credential
store. Studio discovers — through its trusted control plane holding the
Fly token — connection existence, provider identity, tenant association
(via account ID confirmation), authorized endpoints, and readiness; the
agent receives only the redacted readiness rows defined by the preflight
contract. Copying provider credentials into `.env`, miniapp workspaces,
agent environments, dotenv flags, or generated specs is prohibited, with
one narrow, audited exception: none identified — no flow needs it.

## 8. Bootstrap and rotation workflow

Bootstrap (owner, once):

1. Owner creates the service identity + directories (one sudo step) and
   installs the system unit.
2. Owner enters each registry secret **directly into service-owned
   storage** (stdin-prompted installer running under the service identity;
   values never rest in an owner-readable file, never pass through chat).
3. Owner writes `config.env` (non-secrets; agent may read).
4. Owner runs the readiness audit (§9); all rows ready before any agent
   workflow starts.

Rotation (owner, per secret): re-enter value → service reloads (restart
or signal, documented per side; Fly: `fly secrets set` re-boots
Machines) → audit re-run. No spec, app, or prompt edits. Operator
delegation credential rotates by re-issue + old-hash removal; in-flight
abuse window is bounded by scope + audit.

## 9. CLI interface recommendations

Adopt the proposed shape with two adjustments:

- `studio config init` — owner-side bootstrap writer (service-identity
  aware; refuses to store secrets owner-readably; refuses to run with
  agent-observable output of values).
- `studio config doctor` — merge, don't fork: implement as the existing
  doctor/contract machinery pointed at the new store (same rows philosophy
  as preflight: ready/missing/misconfigured/… with remediations).
- `studio config status` — secret-safe summary (names + provenance +
  freshness, never values).
- Auto-discovery order: conventional service paths → explicit flags →
  env. Post-bootstrap, no `_FILE` path is ever re-supplied.

## 10. Migration strategy from existing configuration

1. State check: record current sources (env, dotenv flags, live
   `~/.config/miniapp-studio/` files by name+mode) without reading values.
2. Stand up the new layout alongside (no destructive step first):
   service identity, directories, `config.env` from current non-secrets.
3. Owner re-enters each secret value into service-owned storage;
   the agent never copies file contents. Old owner-readable secret files
   are then securely removed by the owner (documented command) after the
   audit passes — never before.
4. Repoint server/CLI to the new store; run doctor + preflight + full
   suite; keep old files restorable until the audit is green, then delete.
5. Fly side needs no migration (nothing deployed): first provisioning
   follows the runbook directly.

## 11. Security limitations and residual risks

1. **Delegation credential readability.** The CLI operator credential is
   agent-readable by construction (same UID). Contained by: minimal scope
   (agent-safe ops only), audit logging, rotation. It must never gate a
   human-only act — those stay owner-side. This is the accepted residual;
   eliminating it requires human-presence hardware (out of scope).
2. **Bootstrap window.** Values typed at owner prompts transit owner-UID
   process memory briefly. Mitigated by direct-to-service piping and
   immediate memory hygiene; window is seconds, owner-initiated, logged.
3. **sudo = full compromise.** Anyone (or any agent escape) reaching the
   owner's sudo password owns the service identity too. Out of scope by
   necessity; documented, not solved.
4. **Fly deploy access exfiltrates.** Per Fly's own warning, deploy access
   can print secrets from Machines. Mitigation: owner-only deploys (already
   the rule: no agent commits/pushes/deploys).
5. **Parent-dir swap** remains out of scope per `OpenSecure`'s documented
   tradeoff; service-owned directory ancestry under `/var/lib` narrows it
   in practice.

## 12. Recommended implementation sequence

1. Land the store layout + discovery + `studio config` commands against
   the current single-UID model (works immediately, no identity change),
   with secrets still owner-provisioned — **explicitly labeled as not
   yet same-UID-isolated**.
2. Add the service identity + systemd unit + socket interface; move
   `secrets.env` under service ownership; re-point the server.
3. Retire `MaterializeForChildren` for agent-invoked flows behind
   delegation; keep direct mode owner-explicit only.
4. Wire CLI delegation transport + scope policy + audit; extend preflight
   with delegated checks.
5. Rotation workflow + docs; migration run for the existing files;
   Fly runbook execution when the app exists.
6. Regression close-out: sentinel secret-safety sweep, honest-failure
   matrix, P1-4 re-verification, full suite.

This sequence feeds 46.2 directly: steps 1–2 settle the store, steps 3–4
are 46.2 Slice 3's dependency, step 5 covers Slice 5, and the pending Q2/Q3
handoffs dissolve once step 4 is live and provisioned.

