# Miniapp Studio v0.2.12 — G-01 release report

- **Target:** Miniapp Studio v0.2.12
- **Branch:** `feat/v0.2.12-g01-pending-ownership`
- **Authoritative base:** `origin/main` `3a92249cc6c1cdba2941d073502ece7bf3b9a1f1`
  (merged v0.2.11 release tree)
- **Worktree:** `/home/chaschel/Documents/go/worktrees/miniapp-studio-v0.2.11`
- **Published v0.2.11 baseline preserved:** v0.2.11 tags/release remain untouched.
- **R (verified source):**
  `990c4c23b4d38bef175046acfc9a43af772fbaaf`
  (G-01 implementation, scoped ADR-0010 owner-decision record, and
  staged-consumer v0.2.12 identity fix).
- **T:** this release-record commit (generated metadata and final reports only).
- **Status:** G-01 implementation verified locally; v0.2.12 is not tagged or
  published, and publication requires separate owner authorization.

## 1. Root cause

G-01 is about Kernel K5 effect journal state `PENDING` in `kernel_effects`
(`kernel/journal/journal.go`, `kernel/pgstore/effects.go`) and K6 ownership in
`kernel_idempotency` (`generation`, `lease_until`, `claimed_at`, `completed`,
`failed`).

Before this remediation:
1. `kernel/minirun/effect.go:doEffectOwned` called unfenced
   `journal.Store.BeginAttempt`, so a stale K6 generation could mutate
   `PENDING → ATTEMPTING` after another worker adopted ownership or wedge the
   new owner.
2. The PENDING branch of `doEffectOwned` did not recheck `eff.Attempts != 0`.
3. `AdoptAndDecideOwned` did not check its `Fence` before `effect.adopted` or
   `outcomeFn`.
4. `runtime/fx` discarded `minirun.AttemptCtx` and had no durable send permit at
   `call.Cap.Call`; a bare pre-call fence check would still have a
   check-then-call race.

## 2. Remediation

- `kernel/minirun/atomic.go` adds additive `AtomicEffectBinder` and
  `AtomicEffectSender` interfaces.
- `kernel/pgstore/atomic.go` implements:
  - `BeginAttemptAtomic`: one tenant transaction, K6 row lock/verification,
    then shared K5 `PENDING → ATTEMPTING` transition and attempt insert in
    `kernel/pgstore/effects.go`; K6→K5 lock order matches `DecideAtomic`;
    bounded detached rollback/commit cleanup.
  - `WithSendPermit`: transaction-scoped PostgreSQL advisory lock on the
    effect identity, generation + live-lease (`clock_timestamp()`) check,
    provider callback under the permit, and transactional `lease_until` refresh
    from `clock_timestamp()` before commit. `IdempotencyStore.Adopt` takes the
    same advisory lock before changing generation, so ownership transfer cannot
    race a live send while healthy `Renew` remains unblocked.
- `kernel/idempotency/idempotency.go`:
  - `Memory.WithGeneration` holds the K6 store mutex across generation check and
    K5 transition/decision.
  - `Memory.WithSendPermit` acquires a per-key send permit before generation
    checking, verifies the live lease, holds the permit across the callback,
    and refreshes `lease_until` before release. `Memory.Adopt` acquires the same
    per-key permit.
- `kernel/minirun/effect.go`:
  - `doEffectOwned` checks the fence before journal access, rejects PENDING with
    nonzero attempts, uses `BeginAttemptAtomic`, and keeps ownership-loss errors
    distinct from `EffectUnknownError`.
  - `AdoptAndDecideOwned` runs the `effect.adopted` audit and attempt callback
    under the send permit, so a stale generation cannot emit the audit or
    invoke the callback.
- `kernel/minirun/context.go`:
  - `AttemptCtx.WithSendPermit` exposes the permit to attempts, marks a
    provider success followed by permit/commit failure as ambiguous, and
    preserves nested sends under the outer permit.
  - `attemptHTTP.Do` wraps the HTTP round trip and body handling in the permit.
- `runtime/fx/fx.go`:
  - Uses the supplied `AttemptCtx` for the K7 loop/provider call.
  - Wraps `Cap.Call` in `AttemptCtx.WithSendPermit`.
  - Releases budget reservations with a bounded detached context on pre-call
    permit refusal; a post-call permit failure is ambiguous and never no-send.
  - Nil-permit refusal returns before any reservation or provider work.
- `kernel/kerneltest` test wrappers forward the new memory guards; the sealed
  surface test includes the reviewed `WithSendPermit` method.

## 3. Compatibility

- No database migration: K6 already has `generation` and `lease_until`.
- No persisted schema or `wireschema` format changes. Published v0.2.11
  `wireschema` surface is preserved: `SchemaV2`, `NodeV2`, `OfV2`,
  `ValidateV2` are in-memory tool-description types; `Parse`, `Compatible`,
  `Marshal`, `Fingerprint` are v1 `Schema` methods. `ParseV2`/`CompatibleV2`
  remain absent and are not reintroduced.
- Additive kernel APIs only; `AtomicEffectDecider` and `journal.Store`
  signatures are unchanged. `kernel/testdata/exports.txt` is regenerated for the
  additive API.
- The declarative MiniappSpec read-only G-01 gate in `spec/validate.go`
  (`effectRisk` draft/reversible/irreversible rejected; `externalWrites` must be
  `"disabled"`) is unchanged. Lifting it requires an owner-approved MiniappSpec
  write-policy vocabulary.
- F1 remains open and untouched.
- Memory cancellation intentional-difference note: memory `WithGeneration` does
  not reject a canceled caller context before the K5 transition, preserving the
  existing `AttemptHTTP` cancellation test; `WithSendPermit` and the provider
  boundary still prevent a canceled attempt from sending or finalizing.
  PostgreSQL `BeginAttemptAtomic` uses the caller context at transaction begin
  and may refuse earlier. Send permits serialize only sends and `Adopt`, not
  healthy `Renew` (renewal must remain able to extend or detect failure).

## 4. Adversarial tests and verification

The complete invariant-to-test matrix is in
`plans/v0.2.12/g01-evidence-matrix.md`. Required results include:

- `task kernel:test` — **PASS** `pass=219 skip=62 pkskip=7`
- `task kernel:test:db` (PG18) — all 9 shards/66 tests **PASS**
- `task runtime:test` — **PASS** `pass=180 skip=327 pkskip=5`
- `task runtime:test:db` (PG18) — **PASS** `pass=515 skip=0 pkskip=5`
- `task runtime:test:race` — **PASS**
- `task release:gates:hermetic` — **PASS**
- `task release:gates:db` — **PASS**
- `task framework:check` — **PASS**
- `task release:gates:ci-parity` — **PASS**
- `task release:compat:v0210` and `task release:compat:v0211` — **PASS**
- `task release:staged-consumer` at clean T — **PASS**
- Evidence logs are kept outside the immutable release tree under
  `/home/chaschel/Documents/go/worktrees/v0212-evidence/`.

## 5. Independent review

The independent review found and the implementation corrected:
1. PostgreSQL permit lease time source (`now()` → `clock_timestamp()`).
2. Direct `AttemptCtx.WithSendPermit` post-callback permit failure ambiguity.
3. Atomic ownership across audit/callback invocation (now under permit, with
   dedicated advisory-lock serialization against K6 `Adopt`).
4. Nil-permit budget reservation ordering.
5. Detached bounded cleanup in `BeginAttemptAtomic`.
6. Historical manifest/conformance coupling (conformance file reverted).
7. Compat script parameterization and release evidence paths.
8. Shard duration metadata and stale row-lock comments.

Final independent re-review verdict: **G-01 core PASS**; no remaining code or
release-script blocker. Its remaining release-readiness condition was to run and
record the final clean-T gate artifacts listed in the evidence matrix. That
condition is addressed by the final T evidence under
`/home/chaschel/Documents/go/worktrees/v0212-evidence/clean-T/`.

## 6. Known limitations / NOT RUN

- Official v0.2.12 Go proxy/sumdb verification is post-publication and NOT RUN.
- Hosted Fly/Neon acceptance and live provider/voice tests are NOT RUN;
  ElevenLabs streaming remains deferred.
- MiniappSpec read-only write gate remains unchanged (owner policy decision).
- Durable mutation replay / mutating agent tools remain deferred.
- No v0.2.12 tag, push, or publication was performed without separate owner
  authorization.
