# Miniapp Studio v0.2.8 — release documentation

Status: release preparation. Framework contract frozen at **v0.2.8**
(Owner-approved plan; the final manifest digest is recorded in the tagged
release record).
Baseline: v0.2.7 (`428e7f3`, published).

Previous public release: [v0.2.7](https://github.com/PithomLabs/miniapp-studio/releases/tag/v0.2.7).

## Release notes (what v0.2.8 ships)

- **GG-25-4 — domain authorization seam in the Class A executor.**
  `sdk.DomainRequest`, `sdk.DomainAuthorizer` and `sdk.ErrDomainDenied`, bound
  through `execa.Config.Domain`. It runs after canonical K3 authorization and
  `RequiredStrength`, inside the executor's tenant-armed transaction, after the
  Command identity/aggregate advisory locks, and before approval consumption
  and the handler. It receives the typed operation input, the runtime identity
  and the executor's transaction handle. It can only deny; handler code cannot
  reach or replace it.
- **Transaction-aware canonical evaluation.** `grants.EvaluateTx(ctx, tx, …)`
  shares `Evaluate`'s decision core, evaluates on the caller's transaction with
  an `app.tenant_id` equality check, and writes no receipt. `Evaluate` keeps
  its existing semantics.
- **Durable refusal receipts.** A domain denial rolls the business transaction
  back and releases its locks before a canonical `grant.refused` receipt is
  committed in its own transaction (`execa.Config.Refusals` is required with a
  domain authorizer). The executor returns 403 only after that receipt
  commits, and 503 on any receipt failure. `grants.NewRefusalRecorder` persists
  the receipt through the one receipts ledger with tenant, principal,
  operation, attempt identity and a bounded, redacted reason.
- **Fail-closed wiring:** typed-nil authorizers are normalized; a domain
  authorizer without a refusal recorder is refused at construction.

## Module family

Five modules release together at v0.2.8:

| Module | Tag |
|---|---|
| Root (`github.com/PithomLabs/miniapp-studio`) | `v0.2.8` |
| Kernel | `kernel/v0.2.8` |
| Runtime | `runtime/v0.2.8` |
| SDK | `sdk/v0.2.8` |
| T1 | `t1/v0.2.8` |

`modules.lock` is generated (`task release:modules-lock -- --release v0.2.8`)
and verified (`task release:modules-lock:verify -- --release v0.2.8`).

## Operations pointers

- Full framework gate: `task framework:check`
- Hermetic release umbrella: `task release:gates:hermetic`
- Database gate: `task release:gates:db`
- Module lock: `task release:modules-lock -- --release v0.2.8`
- Framework manifest: `go run ./cmd/frameworkgen -root . -check`

## Migration guide (v0.2.7 → v0.2.8)

- **No module path changes.**
- **No database migration.** Independently verified: no migration file differs
  from v0.2.7 (`git diff v0.2.7 -- '*migrations*'` is empty).
- **Additive SDK/runtime API:** the domain-authorization types above,
  `execa.Config.Domain`/`Config.Refusals`, `grants.EvaluateTx`,
  `grants.NewRefusalRecorder`, and the receipts action `grant.refused`.
  Existing constructors and callers are unchanged; a host that binds no domain
  authorizer behaves exactly as before.
- **Framework contract file:** `framework-contract/v0.2.8.json` supersedes
  `v0.2.7.json`; earlier manifests stay as history.
- **No kernel or `t1/` source changes.** The module family is released
  together.

## Known limitations (honest)

- **Hosted Fly/Neon acceptance is NOT RUN for v0.2.8.**
- **Broker KEK custody** in a deployed environment is an owner operation.
- **Real Sprite fork has no provider mechanism**; isolation attestation is
  bounded to label and network-policy checks on the adapter.
- **R25-01 and R25-02 remain OPEN**: aggregate-effect reservation settlement
  and the `BindCredentials` minter-clearing edge. They must be fixed before
  production hosts rely on those paths.
- Allow decisions through `EvaluateTx` are not receipted by the framework
  (allow evidence is the K3 policy store's receipt plus the committed business
  result); Query refusals carry no correlation identity beyond the operation.
- Failed-attestation pins and Sprite approval one-shot records are
  process-local; effect-grant projection expiry is host-owned; kernel K4 audit
  remains unchained; unmetered sends do not accrue spend.
- RG-1 package-level role admission and deployed-host adoption remain
  deferred.

### Release-review residuals (non-blocking, recorded)

The final independent review recorded these; they are visible here deliberately
and are not claimed fixed:

- **Refusal provenance:** the canonical `grant.refused` receipt records
  tenant, principal, operation, attempt and reason, but not the assurance
  `Kind`/`Strength` (NB-1).
- **Host-trusted transaction seam:** the domain authorizer receives the live
  executor transaction; "authorization only" is a host convention, not an
  enforced property (in a Command the dynamic handle also exposes `Exec`).
- **Host error mapping (NB-8):** a host authorizer must map
  `grants.DeniedError` to `sdk.ErrDomainDenied`; otherwise the invocation
  becomes a 503 with no refusal receipt.
- **Refusal-receipt volume:** every domain denial appends to the per-tenant
  receipts chain and serializes on its head; no rate limit is part of this
  delta.
- **Error passthrough:** the host reason is returned unbounded in the error
  text; only the receipt copy is bounded and redacted.
- **Test discrimination gaps (NB-2…NB-6):** the tenant-GUC equality check and
  the no-receipt property of `EvaluateTx` are not mutation-pinned; the
  fail-closed constructor and typed-nil wiring have no dedicated tests;
  Command-side ordering and the canceled-context receipt path are
  code-verified only.
- **Convergence semantics (NB-7):** the domain check runs before dedup
  convergence, so a same-key retry after revocation is refused rather than
  replayed (safe direction, documented here).

## Verification

The v0.2.8 evidence package records the exact runs against the verified source
commit: `task framework:check`, `task release:gates:hermetic`, module-lock and
manifest checks, and the PG18 lanes. See `plans/v0.2.8/release-report.md` for
the gate table and evidence paths. A check that was not executed is reported
as NOT RUN or SKIP, never as PASS.
