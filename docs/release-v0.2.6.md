# Miniapp Studio v0.2.6 — release documentation

Status: release preparation. Framework contract frozen at **v0.2.6**
(Owner-approved plan; the final manifest digest is recorded in the tagged
release record).
Baseline: v0.2.5 (`517bd26`, published).

Previous public release: [v0.2.5](https://github.com/PithomLabs/miniapp-studio/releases/tag/v0.2.5).

## Release notes (what v0.2.6 ships)

v0.2.6 completes the v0.2.5 framework line with two owner-approved Growth Gate
capabilities and their independent-review remediation:

- **GG-25-1 — release provenance without a root import.** Release-mode
  admission now authenticates the Studio root module from the Go module graph
  when it is absent from the compiled package closure. A compliant Miniapp
  imports only `sdk`/`kernel`; it no longer has to import a root package to
  satisfy admission. All existing checks are kept: exactly one root identity,
  no replacement or local override, a non-empty verified checksum, the
  operator-locked version and checksum, `modules.lock` read only from the
  validated module directory, every framework module in the closure matched
  against the merged release identity, and admission-binary self-binding.
  The consumer must download the pinned family (`go mod download`) before
  admission: an unimported module has no `Sum`/`Dir` until its zip is cached.
- **GG-25-2 — Class A invocation identity.** SDK `Reader`, `Writer`, `Task`
  and `Item` contexts expose the runtime-verified tenant and principal as
  immutable read-only values (`sdk.InvocationIdentity`,
  `sdk.TenantOf`/`PrincipalOf`, `NewReaderWithIdentity`,
  `NewWriterWithIdentity`). The runtime is the sole supplier from
  `t1/identity`; the existing constructors are preserved with a
  distinguishable empty identity. Identity is attribution and execution
  context, **not authorization**: `grants`, the tenant transaction context and
  forced RLS remain independently authoritative. A principal that contradicts
  the trusted invocation identity now denies exactly like a tenant
  contradiction.
- **Review remediation:** duplicate module-graph root entries are rejected;
  runtime count pins are exact; the SDK export golden is regenerated
  deliberately; `VerifyInstallIdentity` has its matrix tests. Both Growth
  Gates received independent adversarial review; GG-25-2 was
  NOT APPROVED in round 1 and APPROVED after fixes.

## Module family

Five modules ship together at v0.2.6:

| Module | Tag |
|---|---|
| Root (`github.com/PithomLabs/miniapp-studio`) | `v0.2.6` |
| Kernel | `kernel/v0.2.6` |
| Runtime | `runtime/v0.2.6` |
| SDK | `sdk/v0.2.6` |
| T1 | `t1/v0.2.6` |

`modules.lock` is generated (`task release:modules-lock -- --release v0.2.6`)
and verified (`task release:modules-lock:verify -- --release v0.2.6`).

## Operations pointers

- Full framework gate: `task framework:check`
- Hermetic release umbrella: `task release:gates:hermetic`
- Database gate: `task release:gates:db`
- Module lock: `task release:modules-lock -- --release v0.2.6`
- Framework manifest: `go run ./cmd/frameworkgen -root . -check`

## Migration guide (v0.2.5 → v0.2.6)

- **No module path changes.**
- **No database migration.** v0.2.6 adds no schema change; the broker
  `000004_reservation_settlement` chain is already part of v0.2.5.
- **Additive SDK API.** `InvocationIdentity`, `Present`, `Identity` on the
  four execution contexts, and `NewReaderWithIdentity`/`NewWriterWithIdentity`
  are new. `TenantOf`/`PrincipalOf` changed from `Task` to `any`: ordinary
  calls are source-compatible, but function-value uses (e.g.
  `var f func(sdk.Task) string = sdk.TenantOf`) would need adaptation.
- **No kernel or `t1/` source changes.** The module family is released
  together.
- **Framework contract file:** `framework-contract/v0.2.6.json` supersedes
  `v0.2.5.json`; earlier manifests stay as history.

## Known limitations (honest)

- **Hosted Fly/Neon acceptance is NOT RUN for v0.2.6.** No hosted capability
  is claimed.
- **Broker KEK custody** in a deployed environment is an owner operation.
- **Real Sprite fork has no provider mechanism**; isolation attestation is
  bounded to label and network-policy checks on the adapter.
- **R25-01 and R25-02 remain OPEN**: aggregate-effect reservation settlement
  (concurrent double-settle / duplicate-hold cap leak) and the
  `BindCredentials` minter-clearing edge. They must be fixed before production
  hosts rely on those paths.
- Failed-attestation pins and Sprite approval one-shot records are
  process-local; the tenant on a decision is not resource-bound.
- Effect-grant projection expiry is host-owned (R-24-07); kernel K4 audit
  remains unchained; the receipts chain covers post-migration receipts only.
- Unmetered sends do not accrue spend; the Role 2a turn token is bearer
  authentication, not authorization.
- RG-1 package-level role admission and deployed-host adoption of the
  governed constructors remain deferred.

## Verification

The v0.2.6 evidence package records the exact runs against the verified source
commit: `task framework:check`, `task release:gates:hermetic`, module-lock and
manifest checks, and the PG18 lanes. See `plans/v0.2.6/release-report.md` for
the gate table and evidence paths. A check that was not executed is reported
as NOT RUN or SKIP, never as PASS.
