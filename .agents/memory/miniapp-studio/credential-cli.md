---
type: project
description: Credential CLI architecture verdict
---

# Credential CLI verdict (owner-approved 2026-12-01, implemented U1–U5)

Retain Studio's layered security (registry + audited reads + broker + delegation); adopt Tracker's uniformity as interface discipline only.

Decisions: D1 one resolution helper per surface (`loadCLISecret`, `Registry.Load`); D2 no-secret-on-flag law upheld (flags name files); D3 all secret-file reads delegate to `secrets.ReadSecureFile` (server `loadTokenFile`, CLI `loadStrictToken`, DSN/dotenv/keys/preflight readers unified); D4 broker/registry/delegation retained, surfaced via doctor; D5 rotation inventoried per kind (`docs/credential-rotation.md`), automation only where gaps force it; D6 Taskfile delivery (`Taskfile.cred.yml`: doctor/issue/rotate/check).

Explicitly rejected from Tracker: `--credential TOK` on argv (ps-visible), `?credential=` query (log leakage), unchecked file modes, single-tenant flattening, absent rotation/revocation. Server login + connector credential reads are POST-body-only (request-tested).

Tenant scope enforced at `Registry.Load` (refuses with broker direction); no tenant entries exist yet so behavior is unchanged. `TEST_DATABASE_URL` deliberately unregistered (dev-bootstrap, not server surface; avoids polluting `FlySecrets()` which `servecontrol` requires complete).
