# Credential Rotation Inventory

Date: 2026-12-01. Scope: every secret in the Studio registry plus
broker and operator credentials. Procedure states: automated
(command exists + tested), manual (documented steps, human runs),
gap (no procedure — named follow-up, not silent).

## Registry secrets

| Credential | Rotation | Procedure |
|---|---|---|
| STUDIO_DATABASE_URL (app DSN) | Partially automated | `studio provision --password-file` / serve flow rotates the app role (`store.RotateAppRole`); owner then updates the DSN file and restarts dependents |
| STUDIO_OWNER_DATABASE_URL (migration DSN) | Gap | No automation found: password change is a manual owner-DBA operation (rotate at the provider, update file, restart). Follow-up: document the exact runbook steps |
| STUDIO_GATEWAY_ORG_SECRET (HMAC root) | Gap | No rotation verb found; rotation would invalidate derived per-build keys. Follow-up: design rotation with overlap window before first use in production |
| OPENROUTER_API_KEY | Manual-external | Re-issue in the provider dashboard, update the 0600 file/env, restart consumers; old key revoked provider-side |

## Registry config paths with rotating contents

| Credential | Rotation | Procedure |
|---|---|---|
| STUDIO_SPRITES_TOKEN_FILE | Manual CLI | Fly login token (`fly auth token` / `fly tokens create`) via `task dev:fly-bind` into the 0600 bind file |
| STUDIO_OPERATOR_TOKEN_FILE | Automated | `studio config token-rotate --out <file>` (refuses missing target, prints fingerprint + hash-swap instructions) |

## Broker + operator credentials (outside the registry)

| Credential | Rotation | Procedure |
|---|---|---|
| Broker refresh (per tenant/provider) | Automated | Re-enroll supersedes (`Enroll` bumps version, revokes prior); `dev broker-revoke` for immediate invalidation |
| Broker leases | Automatic | Short TTL + single-use option; `dev broker-leases` to inspect |
| Operator delegation tokens | Automated | `studio config token-rotate`; old hash removed from operators file, service restarted (runbook §G) |
| Operator login hashes | Manual | Edit operators file (hashes only), restart; issuance via `studio config token-issue` |

## Static entries (no rotation by nature)

`STUDIO_OPERATORS_FILE`, `MINIAPP_KEYS_FILE`,
`MINIAPP_GRANTS_FILE`, `STUDIO_FLY_ORG`, `STUDIO_LISTEN`,
`STUDIO_SENDER`, `STUDIO_WORKSPACE_ROOT`, `STUDIO_DEFAULT_MODEL`
— paths, identifiers, and bind addresses. Key/grant *contents*
rotate by file replacement under the same audited readers.

## Rules that hold regardless

- Uniform resolution: CLI verbs resolve via `loadCLISecret` /
  `Registry.Load`; ad-hoc env reads are banned by audit.
- Reads go through `secrets.ReadSecureFile` (symlink-safe,
  owner-only, bounded); diagnostics name keys, never values.
- No secret on flags, URLs, logs, or chat; rotation output is
  fingerprints + instructions only.
