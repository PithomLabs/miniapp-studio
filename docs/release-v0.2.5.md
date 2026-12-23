# Miniapp Studio v0.2.5 — release documentation

Status: release preparation. Framework contract frozen at **v0.2.5**
(Owner-approved plan; the final manifest digest is recorded in the tagged
release record).
Baseline: v0.2.4 (`248f3b6`, tags preserved as historical evidence).

Previous public release: [v0.2.3](https://github.com/PithomLabs/miniapp-studio/releases/tag/v0.2.3).
**v0.2.4 was an unpublished internal development/release candidate**,
superseded by v0.2.5 after post-tag remediation; its local tags and evidence
are preserved as history and were never published. v0.2.5 is the first public
release after v0.2.3.

## Why v0.2.5 exists

v0.2.4 was tagged at `248f3b6` before the independent adversarial release
review and its remediation landed. The owner directed that the v0.2.4 tags
stay pinned (history is not rewritten) and that the corrected state ship as
v0.2.5. v0.2.5 therefore carries the v0.2.4 feature set plus the
post-v0.2.4 review remediation; it is a corrective release, not a new
architectural line.

## Release notes (what v0.2.5 ships)

- **Budget reservation lifecycle hardening** (AR-01): settlement results are
  recorded (`settled_minor`, broker migration `000004`); a repeated settlement
  with a different amount is a conflict rather than a silent no-op; the
  operator audits `already-settled`/`already-released` distinctly; once one
  hold for an effect has been settled, a second hold for the same effect is
  refused sequentially, and the reconcile report marks the primary
  `(attempt, try)` candidate. The settle verb does not itself require the
  primary hold, and two holds settled concurrently can still double-count:
  that is the carried limitation R25-01 (see the release report).
- **Governed Sprite lifecycle authorization** (AR-04): `AuthDecision` carries
  the tenant; checkpoint/restore/fork approvals are one-shot per
  (tenant, reference, transition, sprite); `NewGovernedLifecycle` refuses the
  shape-only `DecisionAuthorizer` (kept for dev/test).
- **Real provider checkpoint forwarding, narrowed isolation attestation**
  (AR-05): the Sprite adapter forwards checkpoint/restore. `VerifyIsolation`
  attests labels and network policy only; fork has no real provider mechanism
  and is documented as fake-only.
- **Receipts checkpoint verification** (AR-07): `VerifySignedChainCheckpoint`
  verifies the ed25519 signature before anchoring; the unsigned anchoring API
  is deprecated.
- **Credential and budget composition** (AR-08/AR-09): credential bindings
  merge per capability ID; arming both budget authorities refuses before any
  send or charge.
- **Reservation recovery** (AR-10): a released hold may be re-held by a
  crash-adopted retry of the same try identity only after proven no-send; a
  settled hold still refuses.
- **Verification integrity** (AR-02/AR-03/AR-11/AR-12): targeted lanes are
  count-guarded (a rename fails instead of passing vacuously); the runtime DB
  lane is exactly pinned; the release umbrella fails on a skipped gate and
  `release:gates:db` composes the runtime DB suite; admission ratchets are
  per-function and cover the Class A approval and broker custody modes.
- **Concurrency coverage** (AR-13): cap-race reserve, concurrent settlement
  and concurrent approval consumption.
- **Owner-terminal acceptance surface** (AR-14): the hosted acceptance script
  exists, requires a TTY/confirmation, and refuses honestly without owner
  bindings. No hosted leg is claimed passed.

The authenticated actor attribution, Role 2a turn transport, receipts hash
chain and external signed checkpoints delivered by v0.2.4 are unchanged in
contract; see [release-v0.2.4.md](release-v0.2.4.md) for their original notes.

## Module family

Five modules ship together at v0.2.5:

| Module | Tag |
|---|---|
| Root (`github.com/PithomLabs/miniapp-studio`) | `v0.2.5` |
| Kernel | `kernel/v0.2.5` |
| Runtime | `runtime/v0.2.5` |
| SDK | `sdk/v0.2.5` |
| T1 | `t1/v0.2.5` |

`modules.lock` is generated (`task release:modules-lock -- --release v0.2.5`)
and verified (`task release:modules-lock:verify -- --release v0.2.5`).

## Operations pointers

- Full framework gate: `task framework:check`
- Hermetic release umbrella: `task release:gates:hermetic`
- Database gate: `task release:gates:db`
- Module lock: `task release:modules-lock -- --release v0.2.5`
- Framework manifest: `go run ./cmd/frameworkgen -root . -check`
- Budget reconciliation: `op:budget-reconcile`, `op:budget-settle`,
  `op:budget-release`
- Receipts checkpoints: `op:receipts-keygen`, `op:receipts-checkpoint`,
  `op:receipts-verify`

## Migration guide (v0.2.4 → v0.2.5)

- **No module path changes.**
- **Broker migration `000004_reservation_settlement` is required before the
  v0.2.5 binary settles reservations.** It adds `settled_minor`; the normal
  broker migration path converges the receipts chain first. Apply migrations
  before deploying the new binary. (Release does not read the new column.)
- **Additive runtime API.** `NewGovernedLifecycle`,
  `VerifySignedChainCheckpoint` and the settlement result types are new;
  existing signatures are unchanged (the unsigned checkpoint anchor is
  deprecated, not removed).
- **Receipts and grants schema are unchanged since v0.2.4.**
- **Framework contract file:** `framework-contract/v0.2.5.json` supersedes
  `v0.2.4.json`; the earlier manifests stay as history.
- **Taskfile:** the runtime DB lane is exactly pinned and the release umbrella
  now fails on a skipped gate. No existing task was removed for v0.2.5.
- **No kernel or `t1/` source changes.** The module family is released
  together; the kernel and t1 contents are unchanged from v0.2.4.

## Known limitations (honest)

- **Hosted Fly/Neon acceptance is NOT RUN for v0.2.5.** The v0.2.4 owner-terminal
  attempt did not pass (H01/H03/H04/H05 not run; H02/H06 failed or aborted).
  No hosted capability is claimed until genuine owner-terminal evidence exists.
- **Broker KEK custody in a deployed environment** is an owner operation.
- **Real Sprite fork has no provider mechanism.** Isolation attestation for
  restore/fork is bounded to label and network-policy checks on the adapter;
  there is no full credential/permission isolation verifier.
- Failed-attestation pins are process-local across a restart.
- Sprite lifecycle approval one-shot records are process-local: a restart
  forgets a consumed approval reference, and the tenant recorded on a decision
  is not bound to the sprite's owner by the controller. Multi-instance
  checkpoint creation also needs an orchestrator lease (the adapter serializes
  only within one process; it identifies the newest checkpoint after creation).
- Effect-grant projection expiry is host-owned (R-24-07); canonical grants
  enforce expiry, the projection does not.
- Kernel K4 audit remains append-only and unchained. The receipts chain covers
  post-migration receipts only; a coordinated rewrite is detectable only
  against an external checkpoint whose key custody is the operator's.
- Reservation settlement is at most once per effect, but the settled amount is
  operator-evidenced, and unmetered sends do not accrue spend.
- The Role 2a turn token is a bearer credential bounded by expiry, audience and
  one-time use; it is authentication, not authorization.
- Oz remains untouched; its pin bump is a separate owner decision after
  publication.
- RG-1 package-level role admission and deployed-host adoption of the governed
  constructors remain deferred.

## Verification

The v0.2.5 evidence package records the exact runs against the verified source
commit: `task framework:check`, `task release:gates:hermetic`, the runtime
PG18 lane, the root PG18 lane, the framework manifest check and
`task release:modules-lock:verify -- --release v0.2.5`. See
`plans/v0.2.5/release-report.md` for the gate table and evidence paths. A check
that was not executed is reported as NOT RUN or SKIP, never as PASS.
