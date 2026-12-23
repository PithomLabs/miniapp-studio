# Adversarial review remediation (v0.2.4, review 1)

- **Review range:** `ef62cab..53c7fd7`; verdict **NEEDS-REWORK** (4 Medium, 9 Low, 1 Info).
- **Reviewer:** independent subagent (read-only), brief `plans/v0.2.4/prompt_adv.md`.
- **Disposition rule:** fix at the owning component with a red-then-green regression; never weaken a test; re-run the affected suite.

| ID | Sev | Finding | Fix | Regression |
|---|---|---|---|---|
| F-01 | Med | `BudgetRelease` could release a hold whose effect was not correlated; reservation-id split is ambiguous | Release without an effect row now requires proof that no attempt was ever authorized (`miniapp_effect_attempt_authz`). The id's namespace/key split is resolved by journal correlation over every candidate; ambiguity refuses. Settle uses the same resolution | `TestBudgetReleaseEvidenceFloor` (slash namespace, authz-only refusal, audit) |
| F-02 | Med | The authorized reconcile provider send bypassed the reservation authority | Reviewed: a second reservation is incorrect - the UNKNOWN attempt's hold is retained, and a new `ReserveAll` hold deadlocks against it and double-counts the same attempt (proven by the first failing test). Fixed instead: the read-only cap guard now covers **every** budget-bound reconcile path (previously credentialed-only), and the retained-hold rationale is documented in `reconcileOnce` | `TestReconcileUsesRetainedHold` (1 reserve = initial send, 0 settles, and 0 reconcile provider calls under a cap refusal) |
| F-03 | Med | A failed post-effect attestation left no replay record, so a retry re-ran restore/fork | Failed intentions are pinned; retries refuse with `effect-unattested` until `Reconcile`, and an unattested fork adopts the target so it can be destroyed | `TestForkAttestationFailurePinsIntention`, `TestRestoreAttestationFailurePinsIntention` |
| F-04 | Med | Governed constructors only checked the nil interface; typed-nil defeated them | Typed-nil detection (reflect) in `NewGoverned`, `BindBrokerCredentials`, `RequestAs`/`SetActorVerifier` | typed-nil legs in `governed_test.go`, `credential_test.go`, `grant_auth_test.go` |
| F-05 | Low | Replay scope omitted checkpoint/source | Replay compares `Source`/`Checkpoint` and refuses a different intention | `TestReplayScopeIncludesCheckpoint` |
| F-06 | Low | Fork target existence was process-local only | Fork consults `provider.Describe(target)` before the effect | `TestForkChecksProviderExistence` |
| F-07 | Low | Budget verbs did not audit early refusals | Parse/evidence/amount refusals now emit `op.budget*` audit rows | `TestBudgetReleaseEvidenceFloor` audit assertion |
| F-08 | Low | Verification lanes passed with their DB legs skipped | Split into hermetic and `:db` lanes; DB lanes carry explicit binding preconditions | `Taskfile.dev.yml` |
| F-09 | Low | Matrix rows claimed tests that did not exist | Added the `jti` test; V24-T09 corrected to cite the existing authn≠authz proof (transport adds no authorization path) | `TestClaimsRequireTokenID` |
| F-10 | Low | `VerifyChainCheckpoint` documented as proving a *signed* checkpoint | Documented that the caller verifies the signature first; the library anchors only | `docs/architecture/execution-evidence-v1.md` |
| F-11 | Low | Evidence transcripts captured on dirty worktrees / stale SHA | Final evidence re-run at the committed HEAD with a clean-tree header | `plans/evidence/v0-2-4/*-final-v1.log` |
| F-12 | Low | Expiry accepted at exactly `exp`; non-strict base64; sprite claim implied a binding | Strict expiry (`now < exp`), strict base64, documented bearer semantics | `TestVerifyTimeAndAudienceBounds` |
| F-13 | Low | `SetActorVerifier` was unsynchronized | `RWMutex` around the verifier; construction-time safety documented | race suites |
| F-14 | Info | `KernelReplay.TTL` comment claimed a replay effect it does not have | Comment corrected: K6 claims are first-writer-wins and rows are not deleted; TTL is not security-relevant | - |

Also hardened from the review checklist: `BindBudgets(nil)` panics instead of arming a gate that cannot check; the activation ratchet now recognizes `execb.NewHost`, `execb.NewGovernedHost` and bare `fx.Driver{...}` literals.

**Status:** all 14 findings fixed; F-11 closed by the final evidence run. Re-review of the fixes is required by the mandatory-checkpoint rule.

---

## Re-review round 2 (independent) — remaining items and disposition

Verdict was NEEDS-REWORK. Dispositions:

| Finding | Re-review verdict | Round-2 fix |
|---|---|---|
| F-01 | PARTIAL (RLS-unarmed read fails open) | `noSendProof` now reads through `pgutil.InTenantTx`, arming `app.tenant_id` exactly like every other RLS read |
| F-02 | FIXED w/ residuals | Budget guard moved BEFORE minting (no lease consumed on pause); Taskfile lane names the real `TestReconcileUsesRetainedHold` |
| F-03 | PARTIAL (pin lost after Reconcile) | `Reconcile` no longer clears failed-attestation pins: a fresh idempotency key is required. Residual: the pin is process-local (a restart requires reconcile + a fresh key); recorded |
| F-04 | PARTIAL (remaining constructors) | Typed-nil refusal added to `execb.NewHost` (K6), `fx.NewBrokerMinter`, `fx.BindCredentials`, `fly.NewLifecycle`; tests added |
| F-05 | FIXED | `dev:sprite:lifecycle` regex also selects `TestReplayScopeIncludesCheckpoint` |
| F-07 | PARTIAL | `BudgetSettle` correlation-error audit and authorize-denial audits added |
| F-08 | PARTIAL (root lanes) | Root DB lanes now require both `TEST_DATABASE_URL` and a test-database binding |
| F-11 | NOT FIXED | Final clean-HEAD evidence run is performed after the fixes are committed |
| F-13 | FIXED (code-verified) | Mutex in place; a concurrent regression remains a recorded residual (no DB-free way to exercise the read path) |

Still-residual (recorded, not pass-claims): memory-only pins across restart; cross-process fork target creation; aggregate-effect settlement; unmetered provider cost; the authn-actor mutex lacking a concurrency test.
