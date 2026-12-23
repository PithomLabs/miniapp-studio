# Miniapp Studio v0.2.9 — release documentation

Status: release preparation. Framework contract frozen at **v0.2.9**
(Owner-approved plan; the final manifest digest is recorded in the tagged
release record).
Baseline: v0.2.8 (`428e7f3`, published).

Previous public release: [v0.2.8](https://github.com/PithomLabs/miniapp-studio/releases/tag/v0.2.8).

## Release notes (what v0.2.9 ships)

Production-safeguard closure:

- **R25-01 — reservation settlement.** The broker now records a per-effect
  settlement identity (`effect_key` plus a partial unique index), so at most
  one hold of one effect can ever become spend, under any interleaving.
  `SettleResultForEffect` reports a typed `ErrEffectAlreadySettled` and rolls
  the whole transaction back. The operator settles through the effect identity
  and can **void** a duplicate stranded hold (`budget-void`) once a sibling hold
  settled, recovering cap without recording spend.
- **R25-02 — credential minter.** `fx.Driver.BindCredentials` validates before
  mutating and refuses to clear the credential minter while any capability
  remains credentialed. Rebinding a capability to explicitly uncredentialed is
  the supported sequence.

## Module family

Five modules release together at v0.2.9: `v0.2.9`, `kernel/v0.2.9`,
`runtime/v0.2.9`, `sdk/v0.2.9`, `t1/v0.2.9`.

`modules.lock` is generated (`task release:modules-lock -- --release v0.2.9`)
and verified (`task release:modules-lock:verify -- --release v0.2.9`).

## Operations pointers

- Full framework gate: `task framework:check`
- Hermetic release umbrella: `task release:gates:hermetic`
- Database gate: `task release:gates:db`
- Module lock: `task release:modules-lock -- --release v0.2.9`
- Framework manifest: `go run ./cmd/frameworkgen -root . -check`
- Budget recovery: `op:budget-reconcile`, `op:budget-settle`,
  `op:budget-release`, `op:budget-void`

## Migration guide (v0.2.8 → v0.2.9)

- **No module path changes.**
- **Broker migration `000005_reservation_effect_identity` is required**
  before the v0.2.9 binary settles reservations: it adds `effect_key` and the
  partial unique index. Rows settled before it have a NULL key and are
  grandfathered. Apply migrations before deploying the binary.
- **Additive API:** `broker.SettleResultForEffect`,
  `broker.ErrEffectAlreadySettled`, `operator.BudgetVoid`. `SettleResult` is
  unchanged and remains identity-less (compatibility wrapper).
- **Framework contract file:** `framework-contract/v0.2.9.json` supersedes
  `v0.2.8.json`; earlier manifests stay as history.
- **No kernel or `t1/` source changes.**

## Known limitations (honest)

- **Hosted Fly/Neon acceptance is NOT RUN for v0.2.9.**
- **Broker KEK custody** in a deployed environment is an owner operation.
- **Real Sprite fork has no provider mechanism**; isolation attestation is
  bounded to label and network-policy checks on the adapter.
- Refusal receipts do not carry assurance `Kind`/`Strength`; receipt volume on
  runtime routes is bounded only where a limiter is mounted; allow decisions
  through `EvaluateTx` are not receipted by the framework.
- Miniapp handler DB errors remain terminal business errors (no typed DB error
  taxonomy yet).
- Failed-attestation pins and Sprite approval one-shot records are
  process-local; effect-grant projection expiry is host-owned; kernel K4 audit
  remains unchained.
- RG-1 package-level role admission and deployed-host adoption remain
  deferred.

## Verification

The v0.2.9 evidence package records the exact runs against the verified source
commit: `task framework:check`, `task release:gates:hermetic`, module-lock and
manifest checks, and the PG18 lanes. See `plans/v0.2.9/release-report.md` for the
gate table and evidence paths. A check that was not executed is reported as
NOT RUN or SKIP, never as PASS.
