# R25 safeguards independent adversarial review (record)

- **Reviewer:** independent general subagent, fresh context, read-only
- **Target:** `ce3c811` (verified again after `3246fc8`)
- **Verdict:** APPROVED WITH NON-BLOCKING FINDINGS
- **F1 fixed after the review:** the canonical effect identity (`broker.EffectKey`) is now shared by the operator and the in-tree fx settler.
- Remaining recorded: legacy NULL-key rows and unparseable legacy IDs (documented), legacy replay refusal semantics, staged-migration coverage.

The review is recorded verbatim below.

---

# R25 Safeguard Review — v0.2.9 @ `ce3c811`

**Target:** `/home/chaschel/Documents/go/worktrees/studio-v0.2.9-impl`, branch `release/v0.2.9`, commit `ce3c81123277ca021ccf4ae1907351e2276e2a91` (parent `ed4115f`, v0.2.8). The scoped source files match HEAD; only post-commit release-prep files are dirty in the worktree.

**Verdict: APPROVED WITH NON-BLOCKING FINDINGS**

Both fixes are materially correct in the paths they enforce. I found no interleaving that still double-spends inside the keyed settlement path, no way for `BindCredentials` to leave a credentialed binding without a minter, and no bad interaction between the two fixes. The findings below are a real but narrow security residual (the identity is not threaded through the in-tree runtime settler), a release-note claim that is broader than what is enforced, and one evidence artifact whose "green" log is actually a failed run.

## What I verified independently

| Check | Result | Label |
|---|---|---|
| `TestSettlementPerEffectIdentityDB`, `TestReserveCapRaceDB` — 10 runs, then `-race` | PASS | integration |
| Broker budget family (`TestBudget*`, R25 tests) with `-race` | PASS | integration |
| `runtime/operator` full package on a fresh PG18 database | PASS | integration |
| `runtime/fx` full package (PG18) | PASS | integration |
| `TestBindCredentialsMerges`, `TestBindBrokerCredentialsRefusesMissingAuthority` | PASS | unit |
| Migration 000005 up ×2, down, up on a throwaway PG18 clone; index definition read back | idempotent up; down clean; predicate `(state='settled' AND effect_key IS NOT NULL)` exact | integration |
| `gofmt -l` / `go vet` on all touched files/packages | clean | code-verified |
| Full `./broker/...` package in my ad-hoc setup | NOT RUN cleanly (my ad-hoc DB lacks the grants schema the harness template carries); committed transcript shows 38/0 | — |

(I also saw that the operator package fails when re-run against a *reused* database because some tests leave rows behind. That is test isolation on a shared DB, not a defect of this commit; the harness provisions a fresh run DB per process.)

---

## Findings

### F1 — Effect identity is not threaded through the in-tree production settlement path; the release-note guarantee is overstated
- **Severity:** security-correctness (residual; not release-blocking because no in-tree double-spend interleaving is demonstrated, but the claim must be corrected or the identity threaded)
- **Evidence label:** code-verified
- **Location:** `runtime/fx/budget.go:88-90` (`Settle` → `broker.Settle`), `runtime/fx/fx.go:857-868` (`settleBudget`), `broker/budget.go:304-318` (identity-less `Settle`/`SettleResult` wrappers), claim at `docs/release-v0.2.9.md:14-17`
- **Scenario:** `execb.BindBudgets` binds `fx.BrokerBudgets`, whose `Settle` calls `broker.Settle` with no effect key. Every automatic settlement after a successful provider send therefore writes `effect_key = NULL`, which the partial unique index deliberately ignores. Any host code calling the public `SettleResult` does the same. Two holds of one effect settled through one keyed and one identity-less path both become spend; the index cannot see the NULL row.
- **Impact:** The DB invariant only covers operator-initiated settlements. I could not construct a concrete in-tree interleaving: a redelivery of a CONFIRMED effect replays instead of sending, and the operator's `holdsForSite` check catches the sequential case, so a double-spend needs a fencing violation or a host that uses the public wrapper. But "at most one hold of one effect can ever become spend, under any interleaving" is not established by this implementation. The `NULL` grandfather (F2) compounds it.
- **Correction:** Carry the effect identity through `BudgetAuthority.Settle` (fx knows `op.Namespace`/`op.Key` at `fx.go:846`) and call `SettleResultForEffect`; or make the identity-less wrapper internal/deprecated. At minimum, narrow the release note to what is enforced.

### F2 — Pre-migration settled rows are exempt from the index, and the operator backstop only sees parseable IDs
- **Severity:** non-blocking (documented residual)
- **Evidence label:** code-verified
- **Location:** `broker/migrations/000005_reservation_effect_identity.up.sql:9-11`; `runtime/operator/budget.go:79-115` (`parseReservationID`), `162-187` (`holdsForSite`)
- **Scenario:** A hold settled before the migration has `effect_key = NULL`, so a stranded sibling can still be settled. `BudgetSettle`'s sibling check is the only guard, and it silently skips reservation IDs that do not match the current `tenant/namespace/key/attempt-N/try-M` shape (`parseReservationID` error → `continue`). A legacy-format settled hold is therefore invisible.
- **Impact:** Double charge remains possible for legacy data. Fail-closed only when the legacy ID parses.
- **Correction:** Documented already; a one-time audit/backfill of settled rows (or reporting unparseable settled rows as "settled-unknown" instead of skipping) would close it.

### F3 — Replaying a legacy settled hold through the effect-aware API reports a refusal, not an idempotent no-op
- **Severity:** non-blocking
- **Evidence label:** code-verified
- **Location:** `broker/budget.go:353-365`; `runtime/operator/budget.go:360-374`
- **Scenario:** A row settled pre-migration has `settled_minor` set and `effect_key = NULL`. `BudgetSettle` replayed with the same amount enters the settled branch and gets `ErrEffectAlreadySettled` because `settledEffect == nil`, instead of `Already`.
- **Impact:** Operability only (fail-closed, no spend change), but it conflates "legacy unknown identity" with "another effect settled it".
- **Correction:** Report the legacy case distinctly (`Already` with a legacy marker) or document the refusal.

### F4 — The committed "green" evidence log is a failed run
- **Severity:** non-blocking (must be corrected before publication)
- **Evidence label:** code-verified (I read the transcript)
- **Location:** `plans/evidence/v0-2-9/r25-01-green-v1.log:104-109` and `:210-215`; claim at `plans/evidence/v0-2-9/r25-safeguards-v1.log:38-47`
- **Scenario:** `r25-01-green-v1.log` records a build failure (`undefined: errors`) and then `--- FAIL: TestSettlementPerEffectIdentityDB`, both `exit 1`. The passing runs exist only as untracked transcripts (`localgate-…122533Z`, `…122910Z`, `…123450Z`, the last being the full broker package 38/0). The GREEN table and the commit message cite PASS.
- **Impact:** Substanively true (I reproduced the pass), but a reader of the committed evidence would conclude the opposite. This violates the repo's "never claim PASS unobserved" rule.
- **Correction:** Regenerate the versioned green log from the passing transcripts (test, full broker package, fx suite), or label the current file RED attempts and add the green artifacts.

### F5 — Full-suite and hermetic claims have no committed artifact
- **Severity:** non-blocking
- **Evidence label:** code-verified (absence)
- **Location:** `plans/evidence/v0-2-9/r25-safeguards-v1.log:46-47`; `plans/v0.2.9/todo.md:20-21`
- **Scenario:** "full runtime/fx PG18 suite passes" and "hermetic gate … 71 classified skips" are recorded without logs. I independently ran the full fx suite (PASS) and the operator package on a fresh DB (PASS); the hermetic gate is not independently verified here.
- **Correction:** Attach the logs or mark the hermetic row NOT RUN in this evidence package.

### F6 — The concurrent settlement test doesn't assert the loser's error type or the residual hold
- **Severity:** non-blocking
- **Evidence label:** code-verified
- **Location:** `broker/budget_test.go:286-302`
- **Scenario:** The concurrent phase counts only `err == nil`; a deadlock or serialization failure would count the same as a correct `ErrEffectAlreadySettled` refusal. `reserved_minor` is printed but not asserted (it should be 100 after one conversion).
- **Impact:** A regression that fails for the wrong reason could still pass this phase.
- **Correction:** Assert `errors.Is(err, ErrEffectAlreadySettled)` for the loser and `reserved == 100`.

### F7 — The cap-race test is a one-round probabilistic detector
- **Severity:** non-blocking
- **Evidence label:** code-verified
- **Location:** `broker/budget_test.go:320-365`
- **Scenario:** Eight goroutines, one round. With the `FOR UPDATE` implementation it deterministically yields 3/90/0 (I ran it 10× and under `-race`). A non-locking implementation would usually be caught, but could pass under favourable scheduling; it does not prove absence of oversubscription.
- **Correction:** Add a start barrier, repeat rounds, and assert `reserved <= cap` after each round.

### F8 — Migration postcondition checks the index by name only; index build takes a write-blocking lock
- **Severity:** non-blocking
- **Evidence label:** code-verified / integration
- **Location:** `broker/migrations/000005_reservation_effect_identity.up.sql:15-32`
- **Scenario:** A pre-existing index with the same name but a wrong predicate satisfies the postcondition. The non-concurrent `CREATE UNIQUE INDEX` runs inside the migration's implicit transaction (verified: the migratedb adapter executes the whole body in one `Exec`), taking a SHARE lock on `broker_budget_reservations` for the build.
- **Impact:** False postcondition on an anomalous DB; a brief write stall on a large table during deployment.
- **Correction:** Verify the definition via `pg_indexes.indexdef` (or `pg_get_indexdef`) in the postcondition; document the maintenance window (the release note already requires applying before deploy).

### F9 — Effect-key validation/normalization is minimal
- **Severity:** non-blocking
- **Evidence label:** code-verified
- **Location:** `broker/budget.go:326-331`; `runtime/operator/budget.go:404`
- **Scenario:** `SettleResultForEffect` only rejects blank keys; `"E"` and `"E "` are distinct identities, so a caller can double-settle one effect under variants. `effectKeyOf` joins with `\x1f`, which is ambiguous if a namespace/key contains that byte (collision → false refusal, fail-closed, not double-spend).
- **Correction:** Validate/normalize the key (reject control characters) or length-prefix the site encoding.

### F10 — `BudgetVoid` audits "ok" even when a concurrent void already released the hold
- **Severity:** non-blocking
- **Evidence label:** code-verified
- **Location:** `runtime/operator/budget.go:459-465`
- **Scenario:** `ReleaseResult` returns `Already=true` for a re-release, but `BudgetVoid` ignores the result and audits `ok`.
- **Impact:** Audit accuracy only; no spend or hold is lost.
- **Correction:** Branch on `Already` and audit `already-released`.

### F11 — Committed build artifact (out of declared scope)
- **Severity:** non-blocking (observation)
- **Evidence label:** code-verified
- **Location:** `runtime/studio-op` (21.8 MB ELF, executable, not stripped) added in `ce3c811`
- **Scenario:** No code references this file; the Taskfile uses `go run ./cmd/studio-op`.
- **Impact:** Repository bloat and a stale-binary hazard.
- **Correction:** Remove it from the release commit.

### F12 — No automated upgrade-path test for migration 000005
- **Severity:** non-blocking
- **Evidence label:** code-verified
- **Location:** `broker/budget_test.go` (coverage)
- **Scenario:** The suite always converges a fresh DB to latest; nothing stages a v4 database with existing reserved/settled rows, migrates to v5, and asserts the invariant. I verified the upgrade path manually (clone at v5 → down to v4 → up twice).
- **Correction:** Add a staged-version test with pre-existing rows.

---

## Owner question matrix

| Question | Answer |
|---|---|
| Two holds of one effect both spend under any interleaving (settled branch, different amounts, NULL grandfather)? | **No within the keyed path** (row lock + partial unique index + full-tx rollback). **Still possible through the identity-less path** used by `runtime/fx` (F1) and for legacy NULL rows (F2). |
| Unique index partial predicate correct? | **Yes** — verified in `pg_indexes`: `(tenant_id, effect_key) WHERE state='settled' AND effect_key IS NOT NULL`. |
| Migration safe on an existing DB (idempotent, down, locks, data loss)? | **Idempotent up and clean down verified.** Lock: SHARE during build (F8). Up loses no data; down discards `effect_key` by design. |
| Duplicate-settlement error rolls back the budget update / half-applied state? | **Yes** — same `InTenantTx`; test asserts spent stays 40 after a duplicate. |
| `BudgetVoid` safe (only hold, settled hold, no settled sibling, destroys spend, role gate)? | **Safe.** It requires CONFIRMED, `reserved`, exactly one settled sibling, and releases only (never settles); settled siblings can never revert, so it can't release the only hold. Role gate enforced and tested. Minor audit nit (F10). |
| `BudgetSettle` replay/conflict/released/UNKNOWN correct? | **Yes** for replay (`Already`), conflicting amounts (error), UNKNOWN/in-flight/absent (refused). Released holds are refused by the broker but not covered by an operator-level test. |
| Cap-race test deterministic and discriminating? | Deterministic under the lock; probabilistic detector otherwise (F7). |
| R25-02: credentialed binding with nil minter after any sequence? | **No** within `BindCredentials`: typed-nil normalized, effective registry checked, validation before mutation, rebind-to-uncredentialed is the valid clearing path. The exported `Driver.Minter` field remains a direct-write escape hatch outside the API contract. |
| Does a refused call mutate state? | **No** — refusal happens before any write; test checks minter and binding retention (it doesn't check that a newly named binding in the refused call is absent, but the code returns before the merge loop). |
| R25-02 test discriminating? | **Yes** — without the invariant `BindCredentials(nil, nil)` clears the minter and `credential_test.go:1170` fails. |
| Do the fixes interact badly (void + settle racing)? | **No.** Void only releases; settle is row-locked; the index blocks a second keyed settlement. The only shared exposure is the NULL-key path (F1). |
| Test false positive / overstated evidence? | **F4** (green log is red), **F5** (unlogged claims), **F6/F7** (test strength). |

## Notes on method
- Read-only: I created files only under `/tmp/opencode/r25-review` and throwaway databases on the disposable PG18 (`127.0.0.1:32858`, dropped afterwards). No repository files were modified.
- The committed `r25-01-red-v1.log` is genuine red evidence: it reproduces the double charge (`settled=2 spent=80`) on the pre-fix code at the owning broker component.
