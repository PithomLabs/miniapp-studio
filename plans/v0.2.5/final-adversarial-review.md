# v0.2.5 final independent adversarial review

- **Candidate reviewed:** `R` = `e55f28110c789cfdb0344c1c34013e0e8ceb1f7f`
- **Reviewer:** independent general subagent (fresh context, read-only; no part in the implementation)
- **Date:** 2026-12-23
- **Verdict:** APPROVED WITH NON-BLOCKING FINDINGS (R25-01 … R25-10)
- **Dispositions:** `plans/v0.2.5/release-report.md`

The review below is recorded verbatim from the independent reviewer. It approves the
locally verified source candidate only; it does not approve hosted Fly/Neon acceptance,
real Sprite isolation, deployed broker KEK custody, or the AR-01 "FIXED" claim as written.

---

I have completed the inspection and independent runs. Here is the full review.

---

# Miniapp Studio v0.2.5 release candidate — independent adversarial review

- **Reviewed artifact:** commit `e55f28110c789cfdb0344c1c34013e0e8ceb1f7f` (`release: v0.2.5 release content`), branch `release/v0.2.5`.
- **Baseline:** v0.2.4 tag commit `248f3b6`; delta 65 files, +4123/−252.
- **Worktree:** `/home/chaschel/Documents/go/worktrees/studio-v0.2.5-impl`.
- **Reviewer stance:** independent, adversarial, read-only. I modified no file and moved no tag/branch. All runs wrote outside the repository (Docker containers, Go cache, pre-existing `/tmp/local-binding.json`).
- **Date:** 2026-12-23.
- **Scope:** the source, call paths, tests, migrations and release documents at `e55f281`; not the release report's checklist.

## Verdict

**APPROVED WITH NON-BLOCKING FINDINGS.**

The candidate is coherent and strictly safer than the tagged v0.2.4 artifact: every mandatory local lane I could execute reproduces green with exact counts, the broker settlement migration applies cleanly on PG18, and the AR remediation is real for most findings. I found no defect that corrupts tenant data, bypasses authorization to a provider send, breaks the kernel/t1 boundary, or makes a mandatory gate fail. I did find two security-correctness residuals (AR-01 is only partially fixed; a credential-binding API edge contradicts its own fail-closed contract) and several release-record/doc-vs-code gaps that must be closed in the release-record commit `E` before tags. Hosted Fly/Neon acceptance remains **NOT RUN** and outside this verdict.

## 0. What I executed vs. only read

| Check | Command | Result | Class |
|---|---|---|---|
| Root module suite | `go test ./...` | all packages ok | unit (hermetic) |
| Runtime module suite | `go -C runtime test ./...` | all packages ok | unit (hermetic) |
| Root hermetic gate + exact skip allowlist | `./scripts/ci/hermetic-gate.sh` | `skipcheck: clean (69 classified skips, 0 failures)`, exit 0 | unit (hermetic) |
| Runtime count pin | `go -C runtime test -json ./... -count=1 \| countcheck --label runtime --expect-pass 118 --expect-skip 307 --expect-pkskip 5` | exact match, clean | unit (hermetic) |
| Kernel / t1 / sdk pins | `kernel:test`, `t1:test`, `sdk:test` commands exactly as pinned | `212/54/7`, `217/22/0`, `29/0/0` — all clean | unit (hermetic) |
| Fly targeted lane | `sprite:lifecycle` command verbatim | `pass=14 skip=0 pkskip=0`, clean | unit |
| Agentchannel targeted lane | `agentchannel:test` command verbatim | `pass=11 skip=0 pkskip=0`, clean | unit |
| **Runtime PG18 lane** | `task runtime:test:db` (disposable Docker PG18, `-race`) | `countcheck[runtime-db]: pass=433 skip=0 pkskip=5 (expected 433/0/5): clean` | **integration** |
| Broker budget suite on PG18 | disposable `postgres@sha256:0115…` container + existing local-test binding, `go test ./broker/ -run TestBudget -v` | all pass, incl. `TestBudgetSettlementResults`, `TestBudgetConcurrency`, `TestBudgetReholdAfterRelease`; broker chain applied to **v4** | **integration** |
| Framework manifest | `go run ./cmd/frameworkgen -root . -check` | `framework:manifest OK (release-contract v0.2.5 matches canonical sources)` | tool |
| Module lock | `go run ./scripts/release/moduleslock -verify --release v0.2.5` | `moduleslock: lock is current` | tool |
| Go toolchain | `go version` | `go1.27.3 linux/amd64` | — |

**Not executed by me:** the full root PG18 lane end-to-end (the dev-gate template path requires writing gate evidence into the repo, which the read-only brief forbids; the owner-side log records `pass=325 fail=0 skip=3 pkgs=7`), the receipts/grants DB suites outside that template (an ad-hoc run fails environmentally because `GrantTestPrivileges` expects the pre-migrated multi-chain template; this is **not** a product failure and is not reported as one), and every hosted leg. Claims about Fly/Neon/Sprite behavior are labeled below as read-only or NOT RUN, never as accepted.

## 1. Findings

### R25-01 (security-correctness) AR-01 is only partially fixed: a non-confirming hold can be settled, two holds for one effect can settle concurrently, and a duplicate hold can wedge forever

**Locations:** `runtime/operator/budget.go:224-248` (`recommendReservation`), `:308-317` (`primary` = highest `attempt/try`), `:375-385` (`BudgetSettle` refuses only when a *settled* sibling exists, then calls `broker.SettleResult` with no re-check); `broker/budget.go:308-365` (`SettleResult` locks one reservation row, never the effect).

**Failure scenario A (sequential, no race):** an effect is CONFIRMED with two retained holds (`attempt-1/try-1` and `attempt-2/try-1`). The reconcile report correctly recommends `settle` only for the newer one, but `BudgetSettle(older)` performs no primary check: `holdsForSite` returns `settled=0`, so the older hold is settled. The newer (actually confirming) hold is then permanently unsettleable (`another hold … already settled`) and unreleasable (`BudgetRelease` refuses a CONFIRMED effect at `:434-441`). Its held amount is lost from the cap with no operator verb to recover it.

**Failure scenario B (concurrent):** two `BudgetSettle` invocations for the two different holds both read `settled=0` before either commits; each then settles its own reservation (the budget-row `UPDATE` serializes the writes but nothing re-evaluates the sibling invariant under that lock). Spend is charged twice for one provider send.

**Evidence:** code-verified. The regression `runtime/operator/budget_test.go:479-531` only settles `newer` first and then asserts `older` is refused; it never tries the reverse order and never runs the two settles concurrently. I executed the broker budget suite on PG18 (all pass) but it contains no two-holds-one-effect case.

**Impact:** over-counted spend (legitimate work pauses), permanent cap leak, misleading accounting evidence. It cannot overspend the cap: each settle is bounded by its own hold and `spent+reserved ≤ cap` was established at reserve time. Same severity class as the original AR-01 (Medium).

**Recommended correction:** correlate the hold to the confirmed attempt (the journal attempt that decided CONFIRMED, or `miniapp_effect_attempt_authz` evidence) and enforce it inside `BudgetSettle` (not only in the report); serialize the check+settle per effect identity (e.g., advisory lock on tenant/namespace/key); add a `void`/`abandon` verb for duplicate holds with evidence; add a red-then-green two-holds-one-confirmed-effect test, including a concurrent variant.

**Release-note consequence:** `docs/release-v0.2.5.md:21-26` says "only the confirming attempt may be settled and at most one settlement is allowed per effect". The second half holds only sequentially; the first half is a recommendation, not an enforced property. Either the note is corrected or the fix completed before publication.

### R25-02 (security-correctness) `BindCredentials` can silently disable credential enforcement while keeping credentialed bindings, contradicting its own fail-closed comment

**Locations:** `runtime/fx/credential.go:530-558` (comment `:539-541`, `d.Minter = minter` at `:557`); `runtime/fx/fx.go:819` (`if d.Minter != nil { … binding checks … }`).

**Failure scenario:** a host wires `BindCredentials(minter, {"cap-a": credentialed})` and later, incrementally, `BindCredentials(nil, {"cap-b": uncredentialed})`. The merge keeps `cap-a`'s credentialed binding, but `d.Minter` becomes nil. In `oneProviderTry` the entire binding block is skipped when the minter is nil, so a send for `cap-a` proceeds on the legacy unauthenticated path. The new comment claims the opposite: "a nil minter leaves existing credentialed bindings fail-closed at send time rather than silently authorizing".

**Evidence:** code-verified. `TestBindCredentialsMerges` (`runtime/fx/credential_test.go:1134-1157`) uses only `BindingUncredentialed` entries, and `credential_test.go:763` deliberately clears the minter to reach "legacy mode" — no test asserts the claimed fail-closed behavior.

**Impact:** a host-wiring mistake silently downgrades a credentialed capability to an unauthenticated provider call. K3 grants and business authorization still run; this is credential omission, not an authorization bypass. Not reachable without host code calling the API this way, but the API documents the opposite guarantee.

**Recommended correction:** when `minter == nil` and the merged registry still contains any `BindingCredentialed`, either refuse or keep the previous minter; add a regression. (Merely documenting replace-the-minter semantics would also be acceptable, but then the fail-closed sentence must be removed.)

### R25-03 (non-blocking limitation) AR-04's one-shot approval is process-local and tenant is carried but never bound to the resource; ambiguous provider errors are not pinned

**Locations:** `fly/lifecycle.go:279-281` (`usedRefs` in memory), `:398-405` (`refKey` uses the caller-supplied `d.Tenant`), `:456-459`, `:478-480`; `fly/lifecycle_checkpoint.go:86-111` (restore), `:197-210` (fork); `fly/lifecycle_authorizer_ratchet_test.go:41-58`.

**Failure scenarios:**
1. After a process restart, `usedRefs` is empty; the same approval `Reference` can authorize another restore/fork. The release notes state the one-shot property without this qualification (only failed-attestation pins are disclosed as process-local).
2. The one-shot key includes a tenant the caller writes into `AuthDecision`; no shipped code compares it to the sprite's owner. `AuthRequest` does not carry the resource tenant, so even a real `Authorizer` cannot bind it from the request alone (the `SpriteRuntime` path happens to pass a tenant-embedding sprite name, a bare `Lifecycle` caller does not).
3. `RestoreCheckpoint`/`ForkSprite` can error after partially applying; on that path the approval is neither consumed nor the intention pinned, so a retry with a fresh key and the same approval re-runs a non-idempotent restore/fork. Only *attestation* failures are pinned.
4. The ratchet only matches `NewLifecycle(p, DecisionAuthorizer{…}, …)` literally; `a := DecisionAuthorizer{}; NewLifecycle(p, a, …)` or any shape-only custom authorizer passes, and `NewLifecycle` remains exported and permissive.

**Evidence:** unit — the full `fly` package passes hermetically (including the 14 pinned targeted tests); `NewGovernedLifecycle` refusal is tested (`fly/lifecycle_checkpoint_test.go:391-395`). No production wiring of `Lifecycle` exists in this repository, and no real `Authorizer` is shipped.

**Impact:** bounded today (library-only, fail-closed provider checks, no hosted restore/fork evidence); the "tenant-bound one-shot" claim is stronger than the implementation. **Recommended correction:** carry the resource tenant in `AuthRequest` (or bind it in the controller), make one-shot durable or document it as process-local, pin ambiguous provider errors, and make the ratchet alias-aware.

### R25-04 (non-blocking limitation) Stale `failed`-pin comment contradicts `Reconcile`

**Location:** `fly/lifecycle.go:274-277` says "Reconcile of the affected sprite clears it", while `:485-495` documents (correctly) that `Reconcile` does **not** clear failed-attestation pins. The code does not clear them. This is the exact contradiction the v0.2.4 review flagged; it survived the remediation.

**Correction:** fix the comment (documentation-only).

### R25-05 (non-blocking limitation) Release-record incoherence at `R` that must be closed in `E`

**Locations / facts:**
- `docs/release-v0.2.5.md:135` points to `plans/v0.2.5/release-report.md`, which does not exist in the tree (`plans/v0.2.5/` contains only `todo.md`). This repeats the AR-14 class of dangling release-record reference.
- `framework-contract/v0.2.5.json:5` records `source_commit: e34174e…`, the parent of `R`, not `R` itself. The commit message and `cmd/frameworkgen/main.go:22-26` document `source_commit` as generation provenance, and check mode ignores it, so this is accepted *if* the release record says so and `E` regenerates it at `R`. As of this review the claim "final manifest digest recorded with the release tags" (`docs/release-v0.2.5.md:4`) is not yet backed by a manifest at `R`.
- `docs/release-v0.2.5.md:89-92` says migration `000004` is required before the binary "settles or releases reservations". `ReleaseResult` never reads `settled_minor`; only settlement does. Harmless overstatement, but the guide should be exact.
- `plans/v0.2.5/todo.md` Phase 1 is still unchecked although `e55f281` performed it, and the (concurrently edited) Phase 2 now cites a `plans/evidence/v0-2-5/root-db/` proof path that does not exist at review time. A tracker must not reference evidence that isn't there.

**Impact:** provenance/coherence only; no runtime effect. **Correction:** in `E`, regenerate the manifest at `R`, add the release report (or remove the reference), correct the migration sentence, and reconcile the tracker with actual evidence paths. If `E` is tagged with the dangling reference still present, the tag repeats AR-14.

### R25-06 (non-blocking limitation) `Reserve` of an in-flight duplicate under `ReserveAll` can report budget exhausted instead of converging

**Location:** `broker/budget.go:176-198` and `:207-237` vs `:241-275`.

**Failure scenario:** two concurrent `Reserve` calls for the same reservation ID with `ReserveAll`, first remaining cap. The loser's initial reservation `SELECT` sees no row (winner uncommitted); it then blocks in `lockCap` on the budget row; after the winner commits, remaining is 0, so `lockCap` returns `BudgetExhaustedError` *before* reaching the duplicate-INSERT convergence path. An idempotent retry fails spuriously; a later retry converges.

**Evidence:** code-verified. **Impact:** liveness only. **Correction:** after `lockCap` fails with exhaustion, re-read the reservation row and return the existing hold if present.

### R25-07 (non-blocking limitation) Pre-migration settled reservations have `settled_minor = NULL`, so an idempotent re-settle after upgrade errors

**Location:** `broker/migrations/000004_reservation_settlement.up.sql` (no backfill), `broker/budget.go:331-340`.

**Failure scenario:** a hold settled under v0.2.4, then a retry/operator re-settle under v0.2.5 with the same amount → `broker: reservation … already settled at unknown, not N` instead of the `Already` no-op. Fail-closed, but noisy and could park an otherwise-finished retry.

**Evidence:** code-verified; the migration applied cleanly on my PG18 run (broker v4). **Correction:** treat NULL as "legacy settled" explicitly (documented no-op) or record a deliberate backfill decision.

### R25-08 (non-blocking limitation) One runtime DB lane remains unpinned

**Location:** `Taskfile.dev.yml:331-334` (`conformance:runtime:db` calls `scripts/runtime/test-db.sh runtime TEST_MINIAPP_DATABASE_URL` without `RUNTIME_DB_COUNT`). The AR-03 fix covers `task runtime:test:db` only; a rename or silent skip in this second lane still hides behind package `ok`.

**Evidence:** code-verified. **Correction:** pass the same pins or delete the duplicate lane in favour of `runtime:test:db`.

### R25-09 (non-blocking limitation) AR-13 tracker reconciliation did not happen

**Location:** `plans/v0.2.4/todo.md:34` (`P2-05 Adversarial + concurrency rows` unchecked) and `:38` (`Phase 3 … Verdict: NOT STARTED` despite P3-02..04 checked). `plans/v0.2.4/ar-remediation.md:21` claims "tracker reconciled".

**Impact:** acceptance record only; v0.2.5's own tracker is the live one. **Correction:** close P2-05 with a waiver or update the verdicts.

### R25-10 (non-blocking limitation) Real-adapter checkpoint/restore are untested, and cross-instance checkpoint misattribution is undisclosed in the release notes

**Location:** `fly/sprites.go:284-329`.

`CreateCheckpoint` returns "the newest checkpoint after creation". The code comment correctly warns that cross-instance races need an orchestrator lease, but the release notes newly advertise real checkpoint/restore forwarding without that caveat. `SpriteAdapter.CreateCheckpoint/RestoreCheckpoint` have no test at all (`fly/sprites_test.go` never exercises them against `FakeSpriteManager`); the adapter wrapper is only compile-asserted by `TestAdapterCapabilityDeclarations`.

**Impact:** wrong-snapshot restore (data loss) if multi-instance use is allowed; test gap otherwise. **Correction:** disclose the multi-instance constraint in the release notes and add adapter tests against the fake.

### Minor observations (not numbered findings)

- `holdsForSite` lists and re-resolves every reservation for each row inspected (`runtime/operator/budget.go:162-187`, `:308-315`), so `BudgetReconcile` is O(n²) journal lookups; and one ambiguous reservation anywhere in a tenant makes every settle/reconcile fail. Correctness is unaffected; scalability is.
- `BudgetReconcile`'s `sites` map (`:273`, `:288`) is written and never read.

## 2. AR-01…AR-14 remediation audit (claim vs. verified behavior)

| ID | Claimed | Independent assessment | Evidence |
|---|---|---|---|
| AR-01 | FIXED | **PARTIAL** — conflict detection (`settled_minor`), distinct audits and sequential sibling refusal are real; "confirming attempt" is a report heuristic and the settle verb is not atomic per effect (R25-01) | code-verified + broker PG18 |
| AR-02 | FIXED | **FIXED** for all `Taskfile*.yml` `-run` lanes (all now pipe through `countcheck`); script-level `-run` in `scripts/admit/check.sh` remains guarded only by module count pins | code-verified + executed lanes |
| AR-03 | FIXED | **FIXED** for `runtime:test:db` (verified 433/0/5); `conformance:runtime:db` still unpinned (R25-08) | integration + code |
| AR-04 | FIXED | **PARTIAL/NARROWED** — tenant required and recorded, one-shot for checkpoint/restore/fork, governed constructor refuses the literal authorizer; tenant is unbound and one-shot is process-local (R25-03) | unit |
| AR-05 | FIXED/NARROWED | **Honest** — adapter forwards checkpoint/restore, isolation is bounded to labels + network policy, fork fake-only, all documented; forwarding is untested (R25-10) | code-verified |
| AR-06 | FIXED (structural) | **FIXED as stated** — AST regression enforces `InTenantTx` + `tx`-only reads; still not a behavioral RLS proof | unit |
| AR-07 | FIXED | **FIXED** — `VerifySignedChainCheckpoint` verifies ed25519 before any DB read (test uses a nil pool to prove the ordering); old API deprecated but retained | unit |
| AR-08 | FIXED | **FIXED for merge**, but the new minter-clearing edge contradicts the new comment (R25-02) | code-verified |
| AR-09 | FIXED | **FIXED** — refusal before any charge or send, tested | unit |
| AR-10 | FIXED | **FIXED at the broker** — re-hold after release tested; I reproduced the test on PG18 | integration |
| AR-11 | FIXED | **FIXED** — exit 125 fails the umbrella; `gates:db` composes `runtime:test:db` | unit (`scripts/release_gates_test.go`) |
| AR-12 | FIXED | **FIXED** — per-function AND rules for budget, Class A approval and broker custody with reasoned exemptions | unit |
| AR-13 | PARTIAL→FIXED | **PARTIAL** — cap-race reserve, same-reservation concurrent settle and concurrent approval consume exist; no two-holds-one-effect settle test; tracker not reconciled (R25-09) | integration (runtime DB lane, broker) |
| AR-14 | FIXED | **FIXED for the documented provenance split and the acceptance script**; `docs/release-v0.2.5.md` introduces a new dangling record reference (R25-05) | code/read |

## 3. Owner-terminal / hosted items (NOT RUN)

| Item | State | Note |
|---|---|---|
| V24/V25-H01 Neon PG18 migrations + RLS | **NOT RUN for v0.2.5** | The v0.2.4 evidence log shows H01 not run (missing binding). I did not run any hosted leg. |
| V24-H02/H06 Fly Sprite lifecycle, restore drill | **FAILED/ABORTED in v0.2.4** | Restore-drill branch picker aborted; sprite-smoke refused for lack of a TTY (`plans/evidence/v0-2-4/hosted/hosted-acceptance-v1.log:8-27`). Nothing changed for v0.2.5. |
| V24-H03 Role 2a hosted loop | **NOT RUN** | no hosted agent loop exists. |
| V24-H04 broker KEK custody | **NOT RUN** | owner credential operation. |
| V24-H05 Oz pin bump | **NOT RUN** | Oz untouched by this release. |
| Real Sprite isolation / fork | **NOT RUN / fake-only** | `IsolationVerifier` proves labels + network policy only; fork has no provider. |

`scripts/live/v024-acceptance.sh` is a genuine improvement: it enforces a TTY and explicit confirmation, records legs, and exits non-zero while any leg is NOT RUN. It does not make any hosted claim, and neither do I.

## 4. Verdict rationale and conditions

The candidate is a coherent corrective release and every locally executable mandatory gate matches its pinned counts, including the runtime PG18 lane (433/0/5) and the broker budget suite (all pass on PG18, broker schema v4). The remediation is substantively real rather than test-only for AR-02/03/06/07/09/10/11/12/14, honest for AR-05, and partial for AR-01/04/08/13.

None of the findings is release-blocking under the stated definition. R25-01 becomes release-blocking **if** the AR-01 "only the confirming attempt may be settled" claim ships as written; I recommend either completing the settle-verb guard or correcting the release note. Before creating the five tags at `E`, the release record should: regenerate the framework manifest at `R` (or explicitly document the provenance semantics at the tag), add or de-reference `plans/v0.2.5/release-report.md`, correct the migration sentence, and commit evidence whose paths the tracker actually cites.

This verdict approves the locally verified source candidate only. It does not approve hosted Fly/Neon acceptance, real Sprite isolation, deployed broker KEK custody, or the AR-01 "FIXED" claim as written.
