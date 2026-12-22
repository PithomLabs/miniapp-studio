# Miniapp Studio v0.2.5 — release report

- **Release:** v0.2.5 (framework contract `v0.2.5`)
- **Verified source commit `R`:** `e55f28110c789cfdb0344c1c34013e0e8ceb1f7f`
- **Tagged release-record commit `E`:** the commit carrying this report,
  tagged `v0.2.5` (five coordinated tags). `E` differs from `R` only in
  documentation, evidence and the manifest's `source_commit`/self-digest.
- **Tags (local, annotated):** `v0.2.5`, `kernel/v0.2.5`, `runtime/v0.2.5`,
  `sdk/v0.2.5`, `t1/v0.2.5` — all at `E`.
- **Baseline:** v0.2.4 tag commit `248f3b6` (preserved unchanged as
  historical evidence; an unpublished internal candidate, never published);
  the previous **public** release is v0.2.3 (`754ed6a`).
- **Worktree:** `/home/chaschel/Documents/go/worktrees/studio-v0.2.5-impl`
- **Date:** 2026-12-23
- **Status:** locally verified release candidate at `R`; **hosted acceptance
  NOT RUN**; publication is owner-terminal.

## 1. Release identity (owner-approved Option A)

A commit cannot contain its own SHA (the field would depend on the commit,
which depends on the tree, which depends on the field). The owner therefore
approved a two-commit identity:

- **`R`** is the final source and release-content commit. Every mandatory
  gate and the final independent adversarial review ran against `R`.
- **`E`** carries the gate evidence, the final review, the regenerated
  manifest with `source_commit: R`, and this report. The tags point at `E`.

`framework-contract/v0.2.5.json` `source_commit` identifies the **verified
source commit `R`**, not the tag commit `E`. This is deliberate and is the
only honest way to have the manifest inside the tagged release while naming
the commit the gates verified. The manifest's content digests are identical
at `R` and `E` (they cover framework sources, not this record).

## 2. Mandatory gate results at `R`

| Gate | Result | Evidence |
|---|---|---|
| `task framework:check` | **PASS (exit 0)** | `plans/evidence/v0-2-5/final/framework-check-v1.log` |
| Framework manifest `go run ./cmd/frameworkgen -root . -check` | PASS (`release-contract v0.2.5 matches canonical sources`) | `plans/evidence/v0-2-5/final/framework-manifest-check-v1.log` |
| `task release:gates:hermetic` | **PASS (15/15 gates)** | `plans/evidence/v0-2-5/final/release-gates-hermetic-v1.log`; transcripts `plans/evidence/v0-2-5/hermetic/` |
| `task release:modules-lock:verify -- --release v0.2.5` | PASS (`lock is current`) | `plans/evidence/v0-2-5/final/modules-lock-verify-v1.log` |
| Module lock against an archived `R` tree | PASS (`lock is current`) | independent `git archive R` + `moduleslock -verify` |
| Runtime PG18 lane (`runtime:test:db`) | PASS (`433/0/5`, exact pins) | inside `framework-check-v1.log` |
| Root PG18 lane (`dev:test`) | PASS (`325 pass / 0 fail / 3 skip`, 7 packages) | inside `framework-check-v1.log`; proof `plans/evidence/v0-2-5/root-db/localgate-20261222T215340Z-p1367802/proof.json` |
| Kernel hermetic lane | PASS (`212/54/7`) | inside `framework-check-v1.log` |
| Runtime hermetic lane | PASS (`118/307/5`) | inside `framework-check-v1.log` |
| T1 hermetic lane | PASS (`217/22/0`) | inside `framework-check-v1.log` |
| SDK hermetic lane | PASS (`29/0/0`) | inside `framework-check-v1.log` |

The three root DB skips are exactly the hosted-only T2 tests
(`TestLiveBranchBindingDB`, `TestLiveSuspendScopeDocuments`,
`TestLiveTLSVerifiedConnectionDB`). Every other root DB test executed. The
runtime DB lane executed 433 tests with zero skips under exact pins.

## 3. Independent adversarial review

The final review (`plans/v0.2.5/final-adversarial-review.md`) was performed by
a fresh, read-only reviewer with no part in the implementation. **Verdict:
APPROVED WITH NON-BLOCKING FINDINGS** (R25-01…R25-10). It independently
executed the root and runtime hermetic suites, the exact skip allowlist, all
count pins, the fly/agentchannel targeted lanes, the runtime PG18 lane
(`433/0/5`) and the broker budget suite on PG18 (broker v4).

### Dispositions

| ID | Severity | Assessment | Disposition in this release |
|---|---|---|---|
| R25-01 | Security-correctness (Medium) | AR-01 partially fixed: settle verb does not require the primary hold; two holds settled concurrently can double-count; an older settled hold can permanently leak cap | **Carried limitation.** The release-note claim was corrected (§2 of `docs/release-v0.2.5.md`); the remaining design work (effect-scoped settle serialization, hold→attempt correlation, a void verb) is a v0.2.6 follow-up. No source change after `R`. |
| R25-02 | Security-correctness (Low/Medium) | `BindCredentials(nil, …)` after a credentialed bind clears the minter while keeping credentialed bindings, silently disabling the credential gate | **Carried limitation.** Requires host code to call that sequence; no production host exists. Recorded for v0.2.6. |
| R25-03 | Non-blocking | One-shot approval records are process-local; tenant is recorded but not bound to the sprite; ambiguous provider errors are not pinned; ratchet is literal-match | **Carried limitation**, documented in the release notes and known-limitations list. |
| R25-04 | Non-blocking | `Lifecycle.failed` comment says `Reconcile` clears the pin; it does not | **Carried** (comment-only; the code behavior is correct and documented at `Reconcile`). |
| R25-05 | Non-blocking | Release-record incoherence: missing release report, manifest source_commit at parent, migration sentence, tracker paths | **Fixed in `E`:** this report exists, the manifest was regenerated at `R`, the migration sentence was corrected, the tracker cites committed evidence. |
| R25-06 | Non-blocking | Concurrent duplicate `ReserveAll` can report exhaustion instead of converging on the winner's hold | **Carried limitation** (liveness only). |
| R25-07 | Non-blocking | Pre-v0.2.5 settled reservations have `settled_minor = NULL`, so an idempotent re-settle reports `unknown` | **Carried limitation** (fail-closed). |
| R25-08 | Non-blocking | `conformance:runtime:db` still lacks exact pins | **Carried limitation**; `runtime:test:db` is pinned and is the release evidence. |
| R25-09 | Non-blocking | v0.2.4 tracker not reconciled (P2-05 open, Phase 3 verdict stale) | **Historical by owner direction:** v0.2.4 is preserved as evidence; the v0.2.5 tracker is the live one. |
| R25-10 | Non-blocking | Real-adapter checkpoint/restore untested; cross-instance checkpoint misattribution undisclosed | **Release note corrected** with the multi-instance lease caveat; adapter tests are a follow-up. |

The reviewer's minor observations (O(n²) reconcile lookups; an unused `sites`
map) are recorded as low-priority follow-ups.

## 4. AR-01…AR-14 remediation status

The remediation record is `plans/v0.2.4/ar-remediation.md`; the original review
is `plans/v0.2.4/adversarial-release-review.md`. Independent assessment of the
remediation (from the final review):

- **Fixed:** AR-02, AR-03, AR-06, AR-07, AR-09, AR-10, AR-11, AR-12, AR-14.
- **Honest / narrowed:** AR-05 (adapter checkpoint forwarding; isolation is
  labels + network policy; fork fake-only).
- **Partial:** AR-01, AR-04, AR-08, AR-13 (see R25-01…R25-09 and R25-10).

None of the residual items is release-blocking under the owner-approved local
release definition. They are recorded rather than claimed fixed.

## 5. Delivered work

- v0.2.4 feature set (governed constructors, reservation reconciliation,
  authenticated actor attribution, Role 2a turn transport, Sprite
  checkpoint/restore/fork, receipts hash chain + signed checkpoints).
- Post-v0.2.4 AR remediation (see §4), including broker migration
  `000004_reservation_settlement`, the governed lifecycle constructor,
  signed checkpoint verification, per-function admission ratchets, exact
  runtime DB pins and the owner-terminal acceptance script.
- v0.2.5 release identity: `framework-contract/v0.2.5.json`,
  `modules.lock` v0.2.5, release notes and module-family tags.

## 6. NOT RUN / owner-terminal

| Item | State |
|---|---|
| Hosted Fly/Neon acceptance V24-H01…H06 | **NOT RUN for v0.2.5.** The v0.2.4 attempt did not pass (H01/H03/H04/H05 not run; H02/H06 failed or aborted). |
| Broker KEK custody in a deployed environment | **NOT RUN** (owner operation) |
| Real Sprite fork / full isolation attestation | **UNAVAILABLE** (fake-only fork; isolation bounded to labels + network policy) |
| Publication of the five tags | **OWNER ACTION** (`plans/v0.2.5/publication-handoff.md`) |
| Oz pin bump | **NOT RUN**; Oz untouched |

## 7. Residuals and limitations

- Hosted acceptance has not passed; no hosted capability is claimed.
- Real Sprite fork has no provider; isolation attestation is partial.
- Sprite lifecycle approvals: one-shot state is process-local, tenant is not
  resource-bound, and ambiguous provider errors are not pinned.
- Failed-attestation pins are process-local.
- Effect-grant projection expiry is host-owned (R-24-07).
- Kernel K4 audit remains unchained; the receipts chain covers post-migration
  receipts only and checkpoint key custody is the operator's.
- Reservation settlement is at most one per effect sequentially; concurrent
  settlement and duplicate-hold recovery remain open (R25-01).
- Unmetered sends do not accrue spend.
- The Role 2a turn token is bearer authentication, not authorization.
- RG-1 package-level role admission and deployed-host adoption remain deferred.
- The v0.2.4 release report contains two `## 7` sections; v0.2.4 is preserved
  as historical evidence and is not rewritten.

### v0.2.6 security carry (OPEN — not fixed)

The owner accepted the v0.2.5 candidate with these two findings explicitly
carried. They must be fixed before any production host relies on the affected
paths, and v0.2.6 is their target:

1. **R25-01** — concurrent/duplicate reservation settlement
   (`broker/budget.go`, `runtime/operator/budget.go`). The sequential
   at-most-one guard is real, but there is no per-effect serialization and no
   hold→attempt correlation; two holds for one confirmed effect can
   double-count, and an older settled hold can leak cap.
2. **R25-02** — `BindCredentials(nil, …)` clears the minter while keeping
   credentialed bindings (`runtime/fx/credential.go`), after which
   `oneProviderTry` skips the credential gate for those capabilities.

The v0.2.5 tag does **not** claim either finding fixed. The AR-01/AR-08
remediation records describe what was improved, not closure of these two
residuals.

## 8. Publication

The five tags are local at `E`. They are not pushed. The owner controls
publication; `plans/v0.2.5/publication-handoff.md` records the exact commands,
the verification steps and the remaining NOT RUN legs. Hosted acceptance, KEK
custody and any Oz pin bump happen only after publication and remain owner
work.
