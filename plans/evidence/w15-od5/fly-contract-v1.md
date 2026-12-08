# Fly Machines wire contract pinned for W15 (R2a)

Source: `https://docs.machines.dev/openapi.json` + prose docs at
`docs.fly.io/machines/api/{machines,apps}-resource` and
`docs.fly.io/apps/secrets`, fetched 2026-12-07. Where prose and
spec disagree, the SPEC wins (recorded below). Live behavior
still needs OD-5 (doc-verified ≠ live-proven).

Base: `https://api.machines.dev`. Auth: `Authorization: Bearer
$FLY_API_TOKEN` (owner credential, never logged).

## Machines

| Operation | Wire shape |
|---|---|
| Create | `POST /v1/apps/{app}/machines` body `{name, region?, config, min_secrets_version?, skip_launch?}`; `config.image` required; `config.metadata{}` object carried on create |
| Reconcile lookup | `GET /v1/apps/{app}/machines?metadata.deployment-id=<id>` (exact server-side filter syntax; also `state`, `region`, `limit`, `cursor`) |
| Read-back | `GET /v1/apps/{app}/machines/{id}` → `{id, name, state, image_ref{registry, repository, tag?, digest}, config, ...}` |
| Wait | `GET .../machines/{id}/wait?state=<want>&timeout=<s>` (default state `started`) |
| Update | `POST .../machines/{id}` (config update; picks up new secrets) |
| Stop/Start/Delete | `POST .../stop`, `POST .../start`, `DELETE .../{id}` |
| Networking | Machines closed by default; public reach = app IP (`POST /v1/apps/{app}/ip_assignments {"type": shared_v4\|v4\|v6}`) + `services[]` (ports/handlers) in machine config |

## Identity rules (spec-grounded)

- `name`: the spec states names are NOT required unique (prose
  docs say "unique" — spec wins, R2a). Deterministic name is an
  operability/debug signal, never a uniqueness anchor.
- Uniqueness anchor: `config.metadata["deployment-id"]` only.
- Adopt triple: metadata deployment-id + name + `image_ref.digest`
  must ALL match the intent; multi-match or any mismatch →
  typed conflict, never auto-pick.

## Secrets

| Operation | Wire shape |
|---|---|
| Set one | `POST /v1/apps/{app}/secrets/{name}` body `{"value": "..."}` |
| Set bulk | `POST /v1/apps/{app}/secrets` body `{"values": {name: value-or-null}}` |
| Set response | `{version, secrets[]}` — response ECHOES values: client must redact (retain names+digests+version only) |
| List | `GET /v1/apps/{app}/secrets` → `{secrets: [{name, digest, created_at, updated_at}]}`; values appear ONLY with `show_secrets=true`, which the client MUST NEVER send (fenced) |
| Delete | `DELETE /v1/apps/{app}/secrets/{name}` |
| Freshness | pass set-response `version` as `min_secrets_version` on create/update — Machine provably sees the injected generation |
| Semantics | app-level vault → env on every Machine; `set` restarts each Machine unless staged (`--stage` defers to next start/update); existing Machines need update to pick up later sets |

## OD-5 must still prove live

1. `config.metadata` accepted on create AND returned on read-back AND server-filterable via `?metadata.k=v`.
2. `config.image` accepts digest form `repo@sha256:...`; read-back `image_ref.digest` equals the pushed digest.
3. Secrets set/list/delete shapes + `version` echo + digest-only listing (no values without `show_secrets`).
4. `min_secrets_version` honored (stale version refuses or waits — record actual behavior, adopt it, never assume).
5. `ip_assignments` allocates (end-to-end public HTTP reachability is proven later by the W10 live deploy, which runs a real service).
6. Duplicate-name behavior: two creates with the same name (record accept/reject; either way the plan does not rely on name uniqueness).

Any divergence → typed finding, gate stays closed, no silent substitution.
