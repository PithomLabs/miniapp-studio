# Miniapp Studio v0.2.9 — release report

- **Release:** v0.2.9 (framework contract `v0.2.9`)
- **Verified source commit `R`:** `bdcaa01ff55d52c9d6a09604328c17e610abb687`
- **Release-record commit `E`:** the commit carrying this report, the manifest regenerated at `R` and the final `modules.lock`. `E` differs from `R` only in documentation, evidence, the manifest's `source_commit`/self-digest and `modules.lock` (release metadata regenerated after the source gate because the runtime export golden changed; the lock was verified against the module content of BOTH archived `R` and `E` trees).
- **Tags:** **NONE created.** v0.2.9 tags/publication require separate owner authorization.
- **Baseline:** v0.2.8 tag commit `ed4115f` (published; immutable). Previous public release: v0.2.8.
- **Worktree:** `/home/chaschel/Documents/go/worktrees/studio-v0.2.9-impl`
- **Date:** 2026-12-23
- **Status:** locally verified release candidate at `R`; **not tagged, not published**; hosted acceptance NOT RUN.

## 1. Release identity (Option A)

`R` is the verified source and release content; `E` carries evidence, the final
review and the manifest regenerated at `R`. `framework-contract/v0.2.9.json`
`source_commit` names `R`, not the record commit `E`. Content digests are
identical at `R` and `E`.

## 2. Mandatory gate results at `R`

| Gate | Result | Evidence |
|---|---|---|
| `task framework:check` | **PASS (exit 0)** | `plans/evidence/v0-2-9/final/framework-check-v5.log` |
| `task release:gates:hermetic` | **PASS (15/15)** | `plans/evidence/v0-2-9/final/release-gates-hermetic-v2.log`; transcripts `plans/evidence/v0-2-9/hermetic-v2/` |
| `modules-lock:verify --release v0.2.9` | PASS | worktree and archived `R`/`E` trees |
| Framework manifest check | PASS | at `R` and `E` |
| Root PG18 lane | PASS (`328 pass / 0 fail / 3 skip`, 7 packages) | `plans/evidence/v0-2-9/final/framework-check-v5.log` |
| Runtime PG18 lane | PASS (`443/0/5`, exact pins) | same log |
| Kernel / SDK / T1 / runtime hermetic | PASS (`212/54/7`, `33/0/0`, `217/22/0`, `119/316/5`) | same log |

Superseded runs are retained (`framework-check-v1.log` failed the runtime
golden; `-v2.log` failed the schema golden at broker v5; `-v3`/`-v4` were
superseded by the final pin/golden/lock commits).

## 3. R25-01 / R25-02 delivery

- **R25-01 (reservation settlement):** RED reproduced at the owning component
  (`settled=2 spent=80`, `plans/evidence/v0-2-9/r25-01-red-v1.log`). The broker
  now records a per-effect settlement identity (`effect_key` + partial unique
  index, migration `000005`); `SettleResultForEffect` returns a typed
  `ErrEffectAlreadySettled` and rolls the whole transaction back. One canonical
  `broker.EffectKey` derivation is shared by the operator and the in-tree fx
  settler. `BudgetVoid` recovers a duplicate stranded hold without spend.
  GREEN: concurrent two-hold settlement converges to one, the cap race never
  oversubscribes, the full broker package passes.
- **R25-02 (credential minter):** `BindCredentials` validates before mutating
  and refuses to clear the minter while any capability remains credentialed;
  rebinding to explicitly uncredentialed is the valid sequence. Full
  `runtime/fx` PG18 suite passes.
- **Independent review:** APPROVED WITH NON-BLOCKING FINDINGS
  (`plans/v0.2.9/r25-review.md`); F1, F6, F7, F8, F10, F11 remediated in
  `3246fc8`.

## 4. Migration compatibility and legacy-data disposition

Broker migration `000005_reservation_effect_identity` is required before the
v0.2.9 binary settles reservations (adds `effect_key` and the partial unique
index; pre-existing settled rows are grandfathered by NULL). Idempotent up and
clean down were independently verified. Apply before deploying.

Legacy-data disposition (owner-required):
- **Preflight:** `broker.PreflightEffectIdentity` (via the audited read-only
  `op:budget-preflight`) reports grandfathered settled rows, live holds,
  unparseable reservation ids and duplicate effect identities. It is safe
  before and after the migration and never rewrites data.
- **Upgrade-path test (PG18):** a staged v4 database with legacy settled
  rows, unparseable ids and live holds is preflighted, migrated to v5, and
  asserted: the exact index predicate, the legacy row stays NULL (no invented
  identity), a keyed settlement is unique per effect, and the post-upgrade
  report is stable.
- **No backfill:** an effect identity that cannot be reconstructed is
  reported, not invented. Unparseable records are surfaced by the preflight
  for manual handling.

## 5. Residual risks (explicit)

- **R25 legacy data:** pre-migration settled rows have a NULL effect key; the
  operator backstop skips unparseable legacy IDs. A one-time audit/backfill is
  recommended but not required for new settlements.
- **Compatibility wrapper:** `broker.SettleResult` remains identity-less for
  callers that do not thread an effect key; in-tree settlers use the canonical
  identity.
- **Hosted Fly/Neon acceptance: NOT RUN.**
- **Broker KEK custody: NOT RUN** (owner operation).
- **Real Sprite fork/full isolation: unavailable and unproven.**
- Refusal receipts lack assurance `Kind`/`Strength`; allow decisions through
  `EvaluateTx` are not receipted by the framework; Miniapp handler DB errors
  remain terminal business errors (no typed DB taxonomy).
- Failed-attestation pins and Sprite approval one-shot records are
  process-local; effect-grant projection expiry is host-owned; kernel K4 audit
  remains unchained.
- RG-1 package-level role admission and deployed-host adoption remain deferred.

## 6. Stop point

No v0.2.9 tag (local or remote) and no GitHub Release were created. The
five-module family (`v0.2.9`, `kernel/v0.2.9`, `runtime/v0.2.9`, `sdk/v0.2.9`,
`t1/v0.2.9`) will be tagged only on separate owner authorization.
