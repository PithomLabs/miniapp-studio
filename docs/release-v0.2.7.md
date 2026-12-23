# Miniapp Studio v0.2.7 — release documentation

Status: release preparation. Framework contract frozen at **v0.2.7**
(Owner-approved plan; the final manifest digest is recorded in the tagged
release record).
Baseline: v0.2.6 (`925c753`, published).

Previous public release: [v0.2.6](https://github.com/PithomLabs/miniapp-studio/releases/tag/v0.2.6).

## Release notes (what v0.2.7 ships)

- **GG-25-3 — Class A assurance context.** SDK `Reader` and `Writer`
  invocation identity now carries the authentication assurance already
  established by the channel adapter (`Kind`, `Strength`), alongside the
  GG-25-2 tenant/principal. (`Task`/`Item` constructors take no assurance;
  their accessor reports empty.) The runtime is the sole supplier; Miniapp code can
  read it but never set or override it. `runtime/ingress` gains
  `Identity`/`IdentityResolverV2` and assurance-bearing handlers; the legacy
  resolver and handlers remain, producing unknown assurance. Assurance is
  execution context, **not authorization**: `grants`, the tenant transaction
  context and forced RLS stay independently authoritative.
- **Declared strength enforcement.** `sdk.Spec.RequiredStrength` is an exact
  token (empty = none), carried unchanged into `sdk.Registration`. The
  executor re-verifies the registry requirement and denies, through the
  existing authorization-refusal path, when a non-empty requirement is
  missing or unequal. No ordering is inferred between strength tokens; a
  hand-built Spec cannot weaken the registered requirement.
- **Review remediation:** assurance travels through the actual executor
  invocation (a plumbing defect caught by the ingress test), legacy handlers
  produce unknown assurance, and the export goldens were regenerated
  deliberately.

## Module family

Five modules release together at v0.2.7:

| Module | Tag |
|---|---|
| Root (`github.com/PithomLabs/miniapp-studio`) | `v0.2.7` |
| Kernel | `kernel/v0.2.7` |
| Runtime | `runtime/v0.2.7` |
| SDK | `sdk/v0.2.7` |
| T1 | `t1/v0.2.7` |

`modules.lock` is generated (`task release:modules-lock -- --release v0.2.7`)
and verified (`task release:modules-lock:verify -- --release v0.2.7`).

## Operations pointers

- Full framework gate: `task framework:check`
- Hermetic release umbrella: `task release:gates:hermetic`
- Database gate: `task release:gates:db`
- Module lock: `task release:modules-lock -- --release v0.2.7`
- Framework manifest: `go run ./cmd/frameworkgen -root . -check`

## Migration guide (v0.2.6 → v0.2.7)

- **No module path changes and no database migration.**
- **Additive SDK API:** `InvocationIdentity.Kind/Strength`, `Spec.RequiredStrength`,
  `ingress.Identity`, `IdentityResolverV2`,
  `HandleQueryWithIdentity`/`HandleCommandWithIdentity`,
  `LegacyResolver`. Existing constructors, resolvers and handlers are
  preserved.
- **Behavioral note:** an operation that declares `RequiredStrength` now fails
  closed when the invocation strength is unknown or unequal. No shipped
  operation declares one yet; Miniapps opt in.
- **Framework contract file:** `framework-contract/v0.2.7.json` supersedes
  `v0.2.6.json`; earlier manifests stay as history.
- **No kernel or `t1/` source changes.** The module family is released
  together.

## Known limitations (honest)

- **Hosted Fly/Neon acceptance is NOT RUN for v0.2.7.**
- **Broker KEK custody** in a deployed environment is an owner operation.
- **Real Sprite fork has no provider mechanism**; isolation attestation is
  bounded to label and network-policy checks on the adapter.
- **R25-01 and R25-02 remain OPEN**: aggregate-effect reservation settlement
  and the `BindCredentials` minter-clearing edge. They must be fixed before
  production hosts rely on those paths.
- `Task`/`Item` contexts carry no assurance (their constructors take no
  assurance); async intake owns its trust context.
- Assurance is attribution, not authorization; a handler must still check
  grants, and a declared strength does not grant anything.
- Failed-attestation pins and Sprite approval one-shot records are
  process-local; effect-grant projection expiry is host-owned; kernel K4 audit
  remains unchained; unmetered sends do not accrue spend.
- RG-1 package-level role admission and deployed-host adoption remain
  deferred.

## Verification

The v0.2.7 evidence package records the exact runs against the verified source
commit: `task framework:check`, `task release:gates:hermetic`, module-lock and
manifest checks, and the PG18 lanes. See `plans/v0.2.7/release-report.md` for
the gate table and evidence paths. A check that was not executed is reported
as NOT RUN or SKIP, never as PASS.
