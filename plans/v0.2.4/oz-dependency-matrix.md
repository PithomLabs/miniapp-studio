# Studio–Oz dependency matrix (V24-P4-01)

- **Studio baseline:** v0.2.3 (`754ed6a`), contract `v0.2.3`.
- **Oz inspected:** `github.com/PithomLabs/oz` @ `7d128d4` (read-only; **no Oz files were modified**).
- **Pins:** Oz uses `github.com/PithomLabs/miniapp-studio v0.2.3` and `github.com/PithomLabs/miniapp v0.1.0` (`oz/go.mod`).
- **Rule:** Oz stays on v0.2.3 until Miniapp Studio v0.2.4 is released. Integration is contract-first.

## 1. Version-skew finding

Studio v0.2.3 requires `miniapp v0.0.0-20261123181255-73351a801fc5`; Oz pins `miniapp v0.1.0`. Go MVS selects v0.1.0, so Oz runs a **different `miniapp` contract/approvals version** than the one Studio v0.2.3 was verified against. This is a contract-drift risk, not a compile error. It must be resolved or explicitly accepted by the owner before Oz adopts v0.2.4.

## 2. Capability matrix

| Capability | Studio v0.2.3 | v0.2.4 candidate | Oz responsibility | Gate |
|---|---|---|---|---|
| Grants lifecycle/evaluation | Released; Oz uses `Request`, `RegisterCeremony`, `Activate`, `Revoke`, `Evaluate` | semantic compatibility only; `RequestAs` additive | role→grant mapping, catalog, separation of duties | Growth Gate only for group grants |
| Tenant transaction context | Released; Oz uses `pgutil.InTenantTx`/`TenantOf` | scope abstraction is DRAFT only | Oz RLS policies, composite FKs | - |
| Durable approval records | Released; Oz uses `approvals.Submit/Decide` | Class A activation is additive | exact-action binding, auth strength, business linkage | G2 |
| Effects (`fx`) | Released; **Oz does not use it** | budget host binding + reservation reconcile | risk classification, provider integrations | G1, G9 |
| Receipts/audit integrity | Released; **Oz does not use it** | receipts chain + external checkpoint (OD-24-02) | append-only business evidence | G4 |
| Broker custody | Released; **Oz does not use it** | broker minter composition | never give Role 2a secrets | G3, G10 |
| Role 2a Sprite runtime | `fly` contracts present; **Oz does not use them** | checkpoint/restore/fork (GG-24-1) + turn transport | workload identity, narrow Core endpoint, planner | G7 |
| Channel adapter | No framework contract | Sprite channel first; generic contract DEFERRED | Slack/API/CLI/MCP adapters | Growth Gate |
| Scope primitive | None | DRAFT only | `app.oz_scopes`, object namespace | Growth Gate |
| Watch / memory / approval card | None | REJECTED/DEFERRED (v0.2.4 dispositions) | application-specific | Growth Gate |
| Live hosted proof | NOT RUN | owner-terminal package | deployment Taskfiles | G6, owner |

Oz imports only `miniapp-studio/grants`, `pgutil`, `dbenv` and `miniapp/approvals` today. Its plans assume API v3, `fx`, Flow approvals, receipts and the broker; the code has not adopted them yet.

## 3. Oz application responsibilities (not Studio work)

Organization/tenant hierarchy; identity (OIDC/SCIM/invitations); access domain (role templates, catalog, assignments, SoD, bootstrap); GRC and evidence records; business approval binding; proposal lifecycle; Slack/API/CLI/MCP adapters and Focus Console; tenant-scoped schema/RLS; deployment integrations (OIDC/JWKS, Sprite transport, evidence storage, Slack worker, OpenAPI).

## 4. Contract/version dependencies and integration gates

1. `grants.Store` methods/constants are a compile-time contract (pre-1.0; semantic drift is silent).
2. Schema surface: `studio.operators`, `studio.workload_bindings`, `studio.capability_grants`, `app.approvals`, `app.tenant_id` GUC, roles `studio_app`/`studio_lookup`, migration lineages.
3. Oz gates G1–G10 mirror the Studio gap register; each needs evidence before a claim.
4. Oz adversarial rows A1–A20 (tenant isolation, injection, fabricated/replayed approvals, payload mutation, revoked owner, egress, guest, duplicate event, manipulated tool description, unverified compliance, break-glass, crash/UNKNOWN, delegation, policy change mid-approval, evidence poisoning, workspace spoofing, self-escalation, cross-tenant evidence).
5. New Studio primitives require a v0.2.4 release before consumption.

## 5. Silent-dependency hazards to harden (Oz-side follow-ups)

| Hazard | Evidence | Consequence |
|---|---|---|
| Direct SQL into Studio-internal tables | `internal/identity/identity.go` inserts into `studio.operators`/`studio.workload_bindings` | Runtime failure mid-membership if schema changes |
| Hard-coded role/GUC names with `IF EXISTS` guards | `migrations/000005`, `000006`, `internal/db/db.go` | Rename becomes a silent no-op, then a runtime failure |
| Migration discovery via `go list -m` | `cmd/oz-migrate/main.go` | A dependency bump silently changes applied SQL |
| FK-less approval reference | `migrations/000003_oz_ingress_proposals.up.sql` | Dangling business bindings |
| `miniapp` version skew | §1 | Different approval semantics than tested |
| Unused-but-migrated broker/receipts lineages | `cmd/oz-migrate/main.go` | A Studio schema change can break Oz migrations with no Oz code change |

Recommended Oz-side hardening: assert expected framework schema versions, replace direct table writes with public APIs (or version-check them), align the `miniapp` pin, and fail closed on missing roles/GUCs instead of `IF EXISTS`.

## 6. Release sequencing

1. During v0.2.4 development: Oz remains on v0.2.3; no unmerged Studio commit is consumed.
2. Studio publishes the v0.2.4 contract artifact and module tags.
3. Oz runs a contract diff against the artifact before bumping.
4. After the `v0.2.4` tag only: Oz bumps `miniapp-studio`; new admission tightening classes apply at the bump.
5. Oz application work (GRC, identity, access, evidence, Slack) proceeds concurrently on v0.2.3; only the integration step is serialized on the release.
