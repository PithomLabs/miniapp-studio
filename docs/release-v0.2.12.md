# Miniapp Studio v0.2.12 — release documentation

Status: **release candidate preparation** for the G-01 stale-`PENDING`
ownership remediation. This document describes a candidate; v0.2.12 is not
tagged or published, and merge/tag/publication remain owner-authority.

## G-01: stale `PENDING` ownership

### Root cause

Kernel K5 `kernel_effects` stores the effect state (`PENDING`, `ATTEMPTING`,
`CONFIRMED`, `FAILED`, `UNKNOWN`) and `kernel_attempts` stores immutable
attempts. K5 has no owner column. Kernel K6 `kernel_idempotency` is the
ownership authority: every claim has a generation, a lease, and terminal
flags.

The previous implementation had a `PENDING` reclaim path (BUG-C, guarded by
`Attempts == 0`), but ownership was not enforced atomically across every
state transition and eventual send:

1. `kernel/minirun/effect.go:doEffectOwned` called unfenced
   `journal.Store.BeginAttempt`, allowing a stale generation to mutate
   `PENDING → ATTEMPTING` or wedge a new owner.
2. `doEffectOwned` did not recheck `eff.Attempts != 0` before beginning.
3. `AdoptAndDecideOwned` did not check its fence before emitting
   `effect.adopted` or invoking `outcomeFn`.
4. `runtime/fx` discarded `minirun.AttemptCtx` and had no durable ownership
   permit at `Cap.Call`; a pre-call check alone would still race with
   takeover.

### Implemented ownership model

- **K6 generation is the sole ownership generation.** K5 transitions that can
  mutate or finalize an active operation are bound to the live K6 generation.
- **Atomic fenced begin:** `kernel/minirun` adds `AtomicEffectBinder` with
  `BeginAttemptAtomic`. `pgstore.Store.BeginAttemptAtomic` locks K6
  `kernel_idempotency` first, verifies the row is undecided and has the
  requested generation, then performs the K5 `PENDING → ATTEMPTING` update and
  `kernel_attempts` insert in the same tenant transaction (fixed K6→K5 lock
  order). In memory, `idempotency.Memory.WithGeneration` holds the same store
  mutex used by `Adopt`/`Renew` across the generation check and K5 transition.
- **Fenced reads and pre-attempt checks:** `doEffectOwned` checks the fence
  before journal access, rejects `PENDING` with nonzero attempts, uses the
  fenced begin, and does not convert ownership loss into `EffectUnknownError`.
  `AdoptAndDecideOwned` runs its `effect.adopted` audit and attempt callback
  inside the ownership/send permit, so a stale generation cannot emit the audit
  or invoke the callback. Explicit lifecycle calls (`DoRetry`, `DoResolve`,
  `DoReconcile`) remain separately authorization-gated operations rather than
  worker-ownership operations.
- **Durable send serialization:** `AtomicEffectSender.WithSendPermit` (and
  `AttemptCtx.WithSendPermit`) obtains an exclusive permit for the effect:
  - PostgreSQL acquires a transaction-scoped advisory lock for the effect
    identity (`"fx-send\x1f" + tenant + "\x1f" + namespace`, operation key) and
    K6 `Adopt` acquires the same lock before transferring generation. Entry
    verifies the undecided K6 row, generation, and `lease_until >
    clock_timestamp()`. The provider call runs while the advisory permit is
    held; before release the transaction refreshes `lease_until =
    clock_timestamp() + lease` and commits with bounded detached cleanup.
  - Healthy lease renewal does not contend with the advisory permit, so a long
    provider call keeps renewing normally and cannot falsely lose ownership.
  - In memory, a per-key send permit is acquired **before** generation
    checking; entry verifies the live lease; `Adopt` acquires the same permit;
    the lease is refreshed before releasing the permit.
  - Renewal is intentionally not serialized by the send permit (both backends):
    renewal is a lease-extension/ownership-health check and must remain able to
    detect failure or extend during a send. Only ownership transfer (`Adopt`)
    contends with a send permit. A terminal write racing a permit makes the
    permit refresh return `ErrFenced` (fail closed).
- **Provider boundary:** `runtime/fx` uses the supplied `AttemptCtx` as the K7
  loop/provider context and runs `Cap.Call` inside the AttemptCtx send permit.
  On permit refusal before the call, any budget reservation is released with a
  bounded detached cleanup context and the result is marked `provider_calls=0`.
  If the provider call has started and permit commit/reporting fails, the
  outcome is reported as ambiguous, never as no-send. Memory cancellation
  preserves the existing `AttemptHTTP` contract: a canceled attempt may be
  entered with a canceled context, but no provider send or terminal decision
  occurs; PostgreSQL may refuse earlier at transaction begin.
- **Native HTTP boundary:** `AttemptHTTP` also wraps the actual HTTP round trip
  in the AttemptCtx permit and records a provider success followed by permit
  commit failure as an ambiguous attempt outcome.
- **Ambiguous external outcomes:** Existing K5 `ATTEMPTING`/`UNKNOWN`,
  `DecideAtomic`, K6 re-call gates, and provider EffectID/retention behavior
  remain in place. A crashed worker does not cause a blind resend: keyless
  operations reconcile or quarantine as `UNKNOWN`; key-honoring operations may
  retry only under the same EffectID. Durable/mutating agent tools remain
  disabled until record-once replay exists.

### Compatibility and migration

- No database migration is required. K6 already has `generation` and
  `lease_until` from `000004_fences`.
- No persisted schema or `wireschema` format changes. The published v0.2.11
  `wireschema` surface remains unchanged: `SchemaV2`, `NodeV2`, `OfV2`,
  `ValidateV2` are the in-memory tool-description API; `Parse`, `Compatible`,
  `Marshal`, `Fingerprint` remain the v1 `Schema` API.
- Additive kernel APIs are introduced for ownership fencing and send permits;
  existing `AtomicEffectDecider` and `journal.Store` signatures are retained.
  `kernel/testdata/exports.txt` is regenerated for the additive surface.
- The declarative MiniappSpec read-only/G-01 gate in `spec/validate.go`
  (`effectRisk` draft/reversible/irreversible rejected; `externalWrites` must
  be `"disabled"`) is **not** changed by this remediation. Changing that public
  vocabulary requires an owner-approved MiniappSpec policy decision and is
  recorded as a remaining limitation.
- F1 (operator session issuance) is unchanged and out of scope.

## Verification and evidence

The complete implementation/test evidence is maintained in
`plans/v0.2.12/g01-evidence-matrix.md` and
`plans/v0.2.12/release-report.md`. The matrix maps every G-01 invariant and
the prompt’s 15 adversarial cases to implementation locations, test names,
commands, results, evidence artifacts, and conclusions.

## Known limitations

- Hosted Fly/Neon acceptance and live provider/voice runs are NOT RUN.
- Official v0.2.12 Go proxy/sumdb verification is post-publication and owner-run.
- Nested v0.2.10/v0.2.11 module tags are not available on the Go proxy; the
  published-root compatibility proof covers the root module and labels nested
  comparisons.
- Representative extension implementation and provider migration are deferred
  until after the v0.2.12 freeze; the architecture specification and inventory
  remain in `docs/architecture/library-extensions.md` and
  `docs/architecture/provider-integrations.md`.
