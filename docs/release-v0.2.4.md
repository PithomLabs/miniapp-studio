# Miniapp Studio v0.2.4 — release documentation

Status: release preparation. Framework contract frozen at **v0.2.4**
(Owner-approved plan; final manifest digest recorded with the release tags).
Baseline: v0.2.3 (`754ed6a`).

Previous release: [v0.2.3](https://github.com/PithomLabs/miniapp-studio/releases/tag/v0.2.3).

## Release notes (what v0.2.4 ships)

- **Governed host/executor/credential constructors** (R-1, R-4, R-5):
  `execb.NewGovernedHost` binds the broker-backed budget authority by
  construction; `execa.NewGoverned` requires a durable Class A approval
  policy; `fx.BindBrokerCredentials` composes the broker minter with explicit
  capability bindings. The existing constructors are unchanged.
- **Budget reservation reconciliation** (R-2): `broker.ListReservations` plus
  operator verbs `budget-reconcile`, `budget-settle`, `budget-release` (and
  `op:budget-*` Taskfile lanes). Settlement requires a CONFIRMED correlated
  effect and evidence; release requires FAILED or no attempt; UNKNOWN always
  holds until resolved.
- **Authenticated actor attribution** (P1-05): `grants.RequestAs` records
  authority kind `authenticated` only when a host-bound `ActorVerifier`
  attests `(tenant, actor)`; `grants.Request` keeps its asserted semantics.
- **Role 2a Sprite→Core turn transport** (P2-01/02/03): `runtime/agentchannel`
  mints/verifies opaque per-turn tokens (HMAC keyring with `kid` rotation,
  exact audience, bounded TTL), enforces one-time replay through the canonical
  K6 store, and provides an ingress `IdentityResolver`. The Sprite holds no
  signing key, database handle, provider credential or business authority.
- **Sprite checkpoint/restore lifecycle** (GG-24-1): authorized lifecycle
  transitions with idempotent replay and one-shot approvals; the Sprites
  adapter forwards checkpoint/restore and attests label hygiene plus a valid
  network policy. **Fork has no provider mechanism** (fake-only) and restore
  never records success when the post-effect attestation fails.
- **Receipts-layer tamper evidence** (OD-24-02): an append-only per-tenant
  hash chain written in the same transaction as each receipt, a read-only
  verifier, and external ed25519-signed checkpoints. The frozen kernel K4
  audit ledger is untouched and remains unchained.
- **Hygiene**: `admit.HasGoFilesErr` no longer masks walk errors (N3); dead
  Taskfile target removed; `op:*` paths corrected; policy workflow filters
  updated; stale documentation references marked historical.

## Release identity and provenance

The five v0.2.4 tags point at the independently reviewed release commit
(`248f3b6`). Documentation-only commits after the tag (this release record,
the plan package, final evidence) and the post-review remediation commits are
intentionally NOT inside the tag; a consumer checking out `v0.2.4` gets the
reviewed artifact, and the branch carries later work. `source_commit` in
`framework-contract/v0.2.4.json` is generation provenance, not release
identity: identity is the annotated tag plus `modules.lock`.

## Module family

Five modules ship together at v0.2.4:

| Module | Tag |
|---|---|
| Root (`github.com/PithomLabs/miniapp-studio`) | `v0.2.4` |
| Kernel | `kernel/v0.2.4` |
| Runtime | `runtime/v0.2.4` |
| SDK | `sdk/v0.2.4` |
| T1 | `t1/v0.2.4` |

`modules.lock` is generated (`task release:modules-lock -- --release v0.2.4`)
and verified (`task release:modules-lock:verify -- --release v0.2.4`).

## Operations pointers

- Full framework gate: `task framework:check`
- Hermetic release umbrella: `task release:gates:hermetic`
- Database gate: `task release:gates:db`
- New verification lanes: `dev:budget:activation`, `dev:classa:approval`,
  `dev:broker:integration`, `dev:attribution:check`, `dev:grant:revalidate`,
  `dev:agentchannel:test`, `dev:role2a:loop`, `dev:sprite:lifecycle`
- Reservation reconciliation: `op:budget-reconcile`, `op:budget-settle`,
  `op:budget-release`
- Receipts checkpoint ceremony: `op:receipts-keygen`,
  `op:receipts-checkpoint`, `op:receipts-verify`
- Module lock: `task release:modules-lock -- --release v0.2.4`
- Framework manifest: `go run ./cmd/frameworkgen -root . -check`

## Migration guide (v0.2.3 → v0.2.4)

- **No module path changes.**
- **Receipts migration `000002_receipts_chain` is required before any host
  emits receipts.** `Emitter.EmitTx` now appends a chain link in the same
  transaction; a host that emits before applying the migration fails closed.
  Apply it with the normal receipts migration path.
- **Additive runtime API.** `NewGovernedHost`, `NewGoverned`,
  `BindBrokerCredentials` and the `agentchannel` package are new; no existing
  signature changed.
- **Additive grants API.** `Actor`, `ActorVerifier`, `SetActorVerifier`,
  `RequestAs` and `ErrActorUnverified` are new; `Request` is unchanged.
- **Receipts authority vocabulary** gains `authenticated`.
- **Runtime export golden** was regenerated deliberately; the diff contains
  only the additive surfaces above.
- **Taskfile:** `t1:test:db:neon` was removed (it invoked a script that never
  existed); `t1:test:db` is the live leg. `op:*` tasks now resolve
  `./cmd/studio-op` correctly.
- **No kernel or `t1/` changes.**

## Known limitations (honest)

- No deployed production host exists in this repository. The governed
  constructors close the composition gap; a real host binding is a Miniapp
  deployment responsibility, guarded by the activation ratchet.
- Hosted Fly/Neon acceptance is **NOT RUN** for this release unless the owner
  executes `task live:v024:acceptance` in the owner terminal; it is never
  implied by a local green.
- The Role 2a Sprite loop is demonstrated with a reference harness and fakes;
  a hosted Sprite turn is owner-terminal.
- GG-24-1 isolation attestation against a live Sprite is bounded: the
  adapter proves label hygiene and network-policy validity, not credential-file
  absence or permission inheritance. Fork is fake-only.
- Hosted Sprite checkpoint/restore is **NOT RUN** (owner-terminal).
- RG-1 package-level role admission remains deferred (OD-24-04). Workflow
  role/target declarations are enforced.
- Grant expiry remains a decision-layer fact (PH4-D3 preserved; evidence in
  `plans/v0.2.4/grant-expiry-assessment.md`); the effect-grant projection
  lifetime is host-owned (R-24-07).
- Kernel K4 audit remains append-only and unchained. The receipts chain
  covers receipts written after the migration; a coordinated rewrite plus
  full hash/head recomputation is detectable only against an external
  checkpoint, and checkpoint key custody is an operator concern.
- Reservation settlement is aggregate-effect based; an older retained hold can
  be settled when a later attempt confirmed, with evidence and the actual
  amount audited. Release without a correlated effect requires proof that no
  attempt was ever authorized.
- Carried from the frozen contract manifest: DBOS runtime, a PG19 lane, EX-05
  provider egress enforcement, EX-11 rolling update/rollback mechanics, and
  Layer-2 provider Capability operations remain deferred.

## Verification

The v0.2.4 evidence package records the exact runs against the release
candidate: `task framework:check` (including both Docker PG18 legs), the
hermetic release umbrella, the framework manifest check and
`task release:modules-lock:verify -- --release v0.2.4`. A check that was not
executed is reported as NOT RUN or SKIP, never as PASS. Hosted acceptance is
owner-terminal and reported separately.
