# Framework Growth Gate proposal GG-24-1 — Sprite checkpoint/restore/fork lifecycle

- **Title:** Sprite checkpoint/restore/fork lifecycle contract with pre-effect isolation attestation
- **Proposer / date:** Studio implementation agent, 2026-12-22
- **Status:** APPROVED (Owner decision OD-24-05, 2026-12-22)
- **Target release / card:** Miniapp Studio v0.2.4 / V24-P2-04

## Criterion 1 — Generic framework responsibility

Studio already owns the Fly Sprite execution substrate for Role 2a (`fly.SpriteContract`, `fly.Lifecycle`, `fly/sprites.go`). This proposal adds the missing generic mechanics for **reusing a Sprite's filesystem safely**: create a checkpoint, restore a checkpoint, and fork a new Sprite from a checkpoint, each as an authorized lifecycle transition that records a receipt and refuses unless post-effect isolation can be attested.

What leaves Miniapps: provider interaction, transition authorization, replay, receipts, and the isolation-attestation gate.
What stays in Miniapps: what a checkpoint means for their data, when to take one, retention, and all business state (Role 2b owns it).

ADR-0017 filter: no business entity, rule, workflow or approval is added. A checkpoint is execution state, not authority.

## Criterion 2 — Evidence of repeated need

1. **Role 2a workload class** (existing Studio role): an untrusted agent runtime on a Sprite needs bounded, restartable turns. `fly/spritecontract.go` already enforces per-turn residue checks and controlled replacement; checkpoint/restore is the mechanism that makes replacement bounded instead of destructive.
2. **Trusted deploy/rollback workload class**: `deploy/` uses Sprite backends for release and paired rollback (`deploy/sprite.go`, `deploy/verify.go`). A checkpoint before a release and a restore on rollback is the same primitive.
3. **External precedent**: QM treats its sandbox provider boundary as a public extraction surface (`qm/sandbox-provider`) and implements snapshot bookkeeping, restore pinning and post-restore checks. The pattern is reusable; the code is TypeScript and is not copied.

Two independent workload classes plus an existing provider adapter (`SpriteAdapter.CreateCheckpoint`/`RestoreCheckpoint`) demonstrate the need.

## Criterion 3 — Existing-mechanism search

| Searched | Result |
|---|---|
| `fly.Lifecycle` (`fly/lifecycle.go`) | Power/session transitions only (provision, wake, sleep, connect, disconnect, destroy); no checkpoint transition. |
| `fly.SpriteContract` (`fly/spritecontract.go`) | Per-turn residue/replacement and fencing; assumes replacement, does not define checkpoint semantics. |
| `fly.SpriteManager` / `SpriteAdapter` (`fly/sprites.go`) | Checkpoint create/list/restore exist as raw provider operations; no authorization, replay, receipt or isolation gate. |
| `deploy` Sprite backend | Uses the raw operations for release; no checkpoint contract. |
| `fly.LifecycleProvider` | No checkpoint/fork verbs. Extending this interface directly would break every implementation, so the proposal uses optional capability interfaces. |

The gap is real: checkpoint mechanics exist without a governed lifecycle, and the governed lifecycle has no checkpoint.

## Criterion 4 — Minimal public surface and explicit exclusions

Public surface (all in `fly`, root module):
- Transitions `TransitionCheckpoint`, `TransitionRestore`, `TransitionFork`.
- `CheckpointProvider` (2 methods), `ForkProvider` (1 method), `IsolationVerifier` (1 method).
- `(*Lifecycle).Checkpoint`, `(*Lifecycle).Restore`, `(*Lifecycle).Fork`.
- Two additive `LifecycleReceipt` fields: `Source`, `Checkpoint`.
- `ReasonIsolationUnverified`.

Explicit exclusions: no new state machine, no new authorization mechanism (the existing `AuthDecision` gates every transition), no credential copying or inheritance, no automatic rollback, no retention policy, no scheduling, no host activation, no kernel or `t1/` change. Fork is optional and refuses with `*UnsupportedError` where the provider has no mechanism; the Sprites adapter has no fork endpoint, so fork is fake-only in v0.2.4. The isolation attestation is provider-bounded (label hygiene + network policy on the adapter) and never proves credential-file absence or permission inheritance.

## Criterion 5 — Authority, enforcement and proof

- Authority: every transition requires an `AuthDecision` bound to the transition and sprite, with approver, reference and expiry (`DecisionAuthorizer`). For fork, the decision scopes the **new target**; the source is read-only.
- Isolation: restore and fork require `IsolationVerifier` **before** the effect. A provider that cannot attest is refused with `*UnsupportedError` and the provider effect never runs. A failed post-effect attestation returns `isolation-unverified`, records no success receipt and advances no state.
- Replay: per-intention idempotency key; replay returns the recorded receipt without re-effecting; a key reused for another intention is a conflict.
- Affected EX policies: EX-08 (role/target matrix) and EX-13 (authority split) are unchanged; no new EX policy is introduced. Negative proof: `fly/lifecycle_checkpoint_test.go::TestRestoreRefusesWithoutIsolationVerifierBeforeEffect` asserts zero restore calls; `TestRestoreIsolationFailureNeverReportsSuccess` asserts no receipt.

## Criterion 6 — Correct placement

Layer 1 (framework-managed lifecycle), owner package `fly` in the root module. Kernel K1–K8 unchanged; no ninth primitive; no second adapter. Role 2a/2b model unchanged: this is execution state for Role 2a, never business authority. No business-domain content in Studio core.

## Criterion 7 — Versioning, compatibility and rollback

- Additive to the root module's `fly` API; no existing signature changes. `LifecycleProvider` is untouched, so existing providers keep compiling.
- `LifecycleReceipt` gains two zero-valued fields; existing receipts and comparisons are unchanged.
- Framework contract `v0.2.4` records the API addition. Tightening class: `warn` initially (no host is activated); no grandfathering.
- Rollback: delete the callers; the raw provider operations remain. No schema or data migration.

## Criterion 8 — Complete implementation plan

| Item | Location / status |
|---|---|
| Canonical implementation | `fly/lifecycle_checkpoint.go` (DONE) |
| Fake provider support | `fly/lifecycle_fake.go` (DONE) |
| Tests (positive, negative, replay, isolation-refusal, unsupported) | `fly/lifecycle_checkpoint_test.go` (DONE, 9 tests) |
| Taskfile lane | `task dev:sprite:lifecycle` |
| Docs | this proposal + `docs/release-v0.2.4.md` |
| Manifest | regenerate `framework-contract/v0.2.4.json` deliberately |
| Evidence | `plans/evidence/v0-2-4/gg-24-1/sprite-lifecycle-v1.log` |
| Conformance registration | not a Capability; no `policy/conformance.json` row required |
| Admission wiring | none: hosts are outside admitted Miniapp source (the handoff boundary denies runtime imports by design); the lifecycle API is consumed by hosts |

## §A Approval path

1. Proposal submitted UNDER-REVIEW (this document).
2. ADR: no new ADR required for an additive lifecycle capability over existing decisions (ADR-0008/0010 unchanged); recorded in the v0.2.4 release notes.
3. Owner approval: **APPROVED** by OD-24-05 on 2026-12-22 (decision register, `plans/v0.2.4/report.md` §10).
4. Implementation: `fly/lifecycle_checkpoint.go` + tests; `task framework:check` must pass.
5. Post-merge: manifest digest regenerated; no catalog/Skill binding change.

**Drift companions:** `TestGrowthGateTemplateComplete` (policy) still guards the template; this proposal adds no policy mechanism.
