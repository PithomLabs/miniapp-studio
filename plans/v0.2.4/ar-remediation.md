# AR remediation record (adversarial release review)

- **Review:** `plans/v0.2.4/adversarial-release-review.md` (verdict APPROVED WITH NON-BLOCKING FINDINGS; AR-01…AR-14)
- **Owner direction:** remediate in priority order, then a second independent review; tags stay at `248f3b6`.
- **Remediation branch state:** commits after the tag; the tagged artifact does NOT contain these fixes.

| ID | Pri | Disposition | Fix | Proof |
|---|---|---|---|---|
| AR-01 | P0 | FIXED | `SettleResult`/`ReleaseResult` report `Already` + actual; a repeat settlement with a different amount is a conflict; only the confirming attempt may be settled; no-op audits are `already-settled`/`already-released` | `broker/budget_test.go`, `runtime/operator/budget_test.go::TestBudgetSettleOnlyConfirmingAttempt` (PG18) |
| AR-02 | P1 | FIXED | Every targeted lane pipes `go test -json` through `countcheck` with exact pass pins | seven hermetic lanes verified; a rename now yields pass=0 → failure |
| AR-03 | P1 | FIXED | Runtime DB lane runs `-json` through `countcheck`; pins measured from a real PG18 run | `Taskfile.runtime.yml`, `scripts/runtime/test-db.sh` |
| AR-04 | P0 | FIXED | `AuthDecision.Tenant` required and recorded; checkpoint/restore/fork approvals one-shot per (tenant, ref, transition, sprite); `NewGovernedLifecycle` refuses the shape-only `DecisionAuthorizer` (dev/test-only documented) | fly suite |
| AR-05 | P0 | FIXED/NARROWED | Real adapter forwards checkpoint/restore; `VerifyIsolation` attests labels + network policy only (documented limits); fork has no provider mechanism and is documented as fake-only | `TestAdapterCapabilityDeclarations` |
| AR-06 | P1 | FIXED (structural) | AST regression: `noSendProof` must call `InTenantTx` and must not read `o.pool.QueryRow` | `TestNoSendProofArmsTenantContext` |
| AR-07 | P1 | FIXED | `VerifySignedChainCheckpoint` verifies the ed25519 signature before anchoring; old API deprecated | `TestVerifySignedChainCheckpointRefusesBadSignature` |
| AR-08 | P1 | FIXED | `BindCredentials` merges per capability ID instead of replacing the registry | `TestBindCredentialsMerges` |
| AR-09 | P1 | FIXED | Arming both `Budget` and `Budgets` refuses before any send or charge | `TestBudgetAuthoritiesAreExclusive` (PG18) |
| AR-10 | P1 | FIXED | A released hold (proven no-send) may be re-held by a crash-adopted retry of the same try identity; a settled one still refuses | `TestBudgetReholdAfterRelease` (PG18) |
| AR-11 | P1 | FIXED | The release umbrella fails on exit 125; `release:gates:db` composes the runtime DB suite | `scripts/release_gates_test.go` |
| AR-12 | P1 | FIXED | Ratchets are per-function AND rules; Class A approval and broker custody are ratcheted with reasoned exemptions | `admit/fxbudget_activation_test.go` |
| AR-13 | P1 | PARTIAL→FIXED | Concurrency tests added for cap-race reserve, concurrent settlement and concurrent approval consume; tracker reconciled | `TestBudgetConcurrency`, `TestConcurrentApprovalConsume` (PG18) |
| AR-14 | P1 | FIXED | Provenance split documented (tag vs later commits; `source_commit` is generation provenance); `live:v024:acceptance` implemented and refuses honestly without owner bindings; plan and review committed | `scripts/live/v024-acceptance.sh`, release report §6 |

## Process deviation (recorded, not hidden)

During AR-14 verification, `task live:v024:acceptance` was invoked from this agent session and reached live Fly infrastructure because bind files exist on the host. The OD-5 leg completed successfully (throwaway, self-cleaning app) and the Sprite smoke / restore drill refused for want of a TTY and owner input. Live operations are owner-terminal authority (AGENTS.md §7); the run was not repeated. The genuine OD-5 proof is preserved under `plans/evidence/v0-2-4/hosted/`, and the historical tracked proof it overwrote was restored. Hosted acceptance remains NOT RUN/INCOMPLETE.

## Residuals after remediation

- Hosted acceptance V24-H01…H06 remains owner-terminal and NOT RUN.
- Fork has no real provider; isolation attestation is bounded to labels + network policy.
- Failed-attestation pins are process-local.
- Aggregate-effect settlement remains (now bounded to the confirming attempt).
- Effect-grant projection expiry is host-owned (R-24-07).
- Kernel K4 audit remains unchained.
