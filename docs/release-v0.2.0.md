# Miniapp Studio v0.2.0 — release documentation (G5-05)

Status: **release candidate documentation** (G5). The v0.2.0
freeze itself is owner-approved at G6; nothing here claims the
freeze has occurred. Hosted acceptance (Neon/Fly) is NOT RUN
until owner-authorized G6 legs execute.

## Release notes (what v0.2.0 ships)

- **Framework-only Studio.** Go framework + toolchain +
  conformance. The v1 hosted control plane (`server/`, `store/`,
  `mcp/`, `tools/`, Gateway handling, `approve/`, `e2e/`) was
  retired in G0. There is no Builder and no hosted coding-agent
  product surface.
- **Contracts.** MiniappSpec v4 is the user-intent record only
  (never an execution spec). API v3 SDK (`sdk/`) with typed
  Query/Command/Job/Batch/Flow registrations, source-derived
  contracts, and admission (`admit/`) including role/target
  matrix enforcement (EX-08/EX-13).
- **Kernel.** K1–K8 unchanged (identity, tenancy, authz, audit,
  journal, idempotency, retry, receipts) in the separate
  `kernel/` module with the single canonical Postgres adapter.
- **Durable Effects.** Per-send credential Mint/Consume inside
  the Effect path, crash-window semantics (mint-not-consumed
  expires; consumed-unconfirmed holds; unknown reconciles or
  holds — never blind redispatch), fencing, budgets.
- **Credentials.** Broker-held custody with scoped refs only in
  runtimes; rotation CAS + KEK keyring dual-read; connector
  custody hardened (token-provider seam, default-deny).
- **Policy system.** Canonical EX-01..EX-13 registry
  (`policy/exregistry.json`) consumed by admission, Skill
  generation, and the framework manifest; honesty rules
  (enforced ⇒ resolvable binding + executable negative proof).
- **Capability catalog.** Eight-area inventory
  (`policy/catalog.json`) of surviving mechanisms; Layer-2
  provider operations honestly deferred (zero production
  implementations at G4 closeout) to G6 representative-Miniapp
  acceptance.
- **Fly lifecycle (G4).** Machine contract (web/worker, SIGINT,
  sized kill timeout, stop-claim→drain→pool-close), Sprite
  contract (per-(app,tenant) boundary, stateless turns with
  residue enforcement), egress resolution (Sprite NetworkPolicy
  binding; Machine restricted workloads admission-rejected),
  deploy binding audit + first-boot verify, rolling update +
  paired rollback, teardown with destruction proof. One-shot
  execution is DEFERRED/DISABLED (kill-switch, G4-03 record).
- **Skills.** Generated framework bindings in `skills/catalog/`
  (`task skills:gen` / `skills:check`); Skills are guidance,
  never an authorization boundary.
- **Manifest.** `framework-contract/v0.2.0.json` is a generated
  release-contract *candidate* (digests, modules, role/target
  matrix, required checks). Final freeze is G6-owner-approved.

## Operations pointers

| Need | Entry point |
|---|---|
| Local test gate (Docker PG18) | `task dev:test` |
| Composed contract gate | `task framework:check` |
| Static/admission/policy/kernel/sdk/runtime/t1 gates | individual `task` targets (see `task --list`) |
| Hosted Neon proof | `task dev:test:neon` (owner-terminal only) |
| Broker enroll/leases/revoke | `task dev:broker-*` |
| Secrets sync/activate split | `task dev:secrets-sync`, `task dev:secrets-activate` |
| Release sequence (local then hosted) | `task dev:test:release` (owner-terminal hosted legs) |

Container discipline for every lane follows
`AGENTS_CONTAINER.md` (canonical labels, verified removal,
inventory accounting). Live Neon/Fly operations run only in the
owner's terminal with explicit authorization.

## Migration guide (v0.1.0 → v0.2.0)

Breaking changes a Miniapp/framework consumer must apply:

1. **Retired surfaces:** `server/`, `store/`, `mcp/`, `tools/`,
   Gateway command handling, `approve/`, `e2e/` are gone (G0).
   Use `admit` CheckEx/Verify, `cmd/studio` verbs, and the SDK.
2. **Database:** PG18 only (Docker local digest-pinned; Neon
   hosted PG18, `verify-full`). PG19 deferred — no lane, no
   compatibility claim. Fly Managed Postgres prohibited by name
   at admission.
3. **Forced RLS:** tenant tables require RLS enabled+forced;
   bootstrap order is roles → migrate → provisioning grants
   (fresh-DB lifecycle is test-pinned).
4. **Manifest declarations:** classified workflows must declare
   `role` (2a|2b|ui-edge) and `target` (sprite|machine|local)
   satisfying the EX-08 matrix; `egress_restricted` on
   machine/local is rejected; `one_shot` is rejected (disabled).
5. **Credentials:** no provider credentials in Miniapp code or
   runtimes — broker leases only; connector tokens per-call via
   operator-held providers.
6. **Tightening:** registry changes classify as warn / block-new
   / rebuild-required / bounded-grandfather (expiry required) /
   revoke-stop (`admit.ClassifyTightening`); silent
   grandfathering is rejected.
7. **Skills:** regenerate bindings after any registry/catalog
   change (`task skills:gen`); drift fails `skills:check`.

## Known limitations (honest)

- Machine egress: no enforceable provider point; restricted
  Machine workloads are admission-rejected (EX-05 bounded-gap).
- Rolling update/hosted lifecycle proofs: fake/local only in
  v0.2.0 G4; hosted rollout/teardown verification is G6.
- Layer-2 provider Capability operations: deferred (no
  production implementations); catalog records the gap.
- TB policy v1 remains governing; v2 is a DRAFT pending owner
  approval (`docs/architecture/technology-boundary-policy-v2-DRAFT.md`).
- Charter PG18-only amendment: drafted in G5-07 for owner
  approval; until approved the historical charter text and the
  amendment coexist — the amendment governs engineering acts,
  approval is recorded at G6.
