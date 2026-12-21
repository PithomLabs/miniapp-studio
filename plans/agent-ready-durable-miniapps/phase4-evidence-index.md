# Phase 4 Evidence Index

- **Program:** Agent-Ready and Durable Miniapps
- **Branch:** `planning/agent-ready-durable-miniapps`
- **HEAD:** `87aa301ff2df49338a4fdb3648992487bd4919f5` (worktree dirty: Phase 4 implementation uncommitted)
- **Date:** 2026-12-21
- **Database target:** PostgreSQL 18 only. Disposable Docker PG18,
  `postgres@sha256:0115267ab5a509022df9319c77be365cef335adb71556c75f60f5360ee247e71`.
- **Consolidated review:** NEEDS-REWORK (15 findings). Remediation is recorded in
  section 8; this index does not self-upgrade the review verdict.

Every log cited here lives under
`plans/evidence/agent-ready-durable-miniapps/`. A run is PASS only when the
cited command exited 0; SKIP is never reported as PASS.

## 1. Task disposition

| Task | Disposition | Evidence |
|---|---|---|
| PH4-01 | FIXED-PENDING-REVIEW | `runtime/operator/evidence.go`; `docs/architecture/execution-evidence-v1.md`; `TestEvidenceReconstructsOperation`, `TestEvidenceAddressesClassA`, `TestEvidenceSnapshotIsReadOnly` (in `ph4-13-runtime-db-v4.log`) |
| PH4-02 | FIXED-PENDING-REVIEW | `reportFields` allowlist + reflection test; forbidden-category table; `receipts.validatedDetails` refuses credential-shaped values; `TestValidatedDetailsEnforcesAllowlist` |
| PH4-03 | FIXED-PENDING-REVIEW | `runtime/operator/report.go`; `studio-op report` / `task op:report`; golden `runtime/operator/testdata/report-golden.txt`; seeded report asserted in the PG18 evidence test |
| PH4-04 | FIXED-PENDING-REVIEW | `TestExecuteRefusesAmbientTenantMismatch`, `TestPayloadCannotSubstituteForPrincipal`, `TestOutOfScopeGrantHeldZeroCalls`, `TestRevokedGrantExecuteHeldZeroCalls`, `TestInvokeRefusesAmbientTenantMismatch`, `TestBodyIdentityIgnored`, `TestPhaseARLSEnforced` (UPDATE/DELETE) |
| PH4-05 | FIXED-PENDING-REVIEW | Owner decisions 2026-12-21: `Load` handler runs in a READ ONLY tx with the marker in its own tx (`TestLoadTxRefusesWrite`); the applying Tx rechecks the grant via the existing `fx.GrantStore.CheckTx` (`TestApprovalGrantRecheckedAtApply`, held applies / revoked voids); expiry stays decision-layer. Existing Execb/Class A suites stand. |
| PH4-06 | FIXED-PENDING-REVIEW | Authority/verdict fields extended to tenant, agent_id, class, effect_class, read_only, grant on every framework shape (`TestRequestShapes`); hostile display/canary tests linked. Model semantics remain a residual. |
| PH4-07 | FIXED-PENDING-REVIEW | `TestEnvelopeEveryDimensionRefusesAtLimit`, `TestConsumeAgentBudgetRefusesEachMappedDimension`, `TestConsumeAgentBudgetConcurrentAtomic`, `TestAgentBudgetGateChargesPrincipalTenant`, `TestFxBudgetExhaustedMidRetryTerminalNoSend`, `TestFxBudgetNotChargedOnEntryDenial`, `TestProductionFxHostsBindBudgetOrAreExempt`. Seven dimensions remain stored-only (PH4-07 conformance). |
| PH4-08 | FIXED-PENDING-REVIEW | `server.AuditEvents` redacts credential spans (`TestAuditEventsRedactsCredentialCanary`); report hostile table; existing operator/broker/invite/tools/ingress canary sweeps. No single end-to-end scan: residual. |
| PH4-09 | FIXED-PENDING-REVIEW | `TestFxPayloadConflictBeforeProvider` exposed and closed a replay-path hole (`fx.CheckReplayPayload`); existing execa/fx/kernel/signals suites. Reordered-signal test (AM-45) is open, not blocked: it is feasible at the execb level without touching `t1/`. |
| PH4-10 | FIXED-PENDING-REVIEW | Hermetic t1/execb/fx recovery suites in `ph4-13-runtime-db-v4.log`; live Neon legs SKIP without an owner-held branch. |
| PH4-11 | FIXED-PENDING-REVIEW | `runtime/operator/verify.go` + `studio-op verify-receipts`; `TestVerifyCleanSet`, `TestVerifyDetectsTamper` (rewrite/delete/audit/journal), `TestVerifyDetectsCredentialCanary`, `TestVerifyReceiptsMethodAuthorizes`; audit-chain corpus runs in the hermetic/DB gates |
| PH4-12 | DONE | `dev:conformance:agent`, `dev:conformance:agent:db`, `dev:conformance:runtime:db`; `ph4-12-conformance-hermetic-v1.log`, `ph4-12-task-lanes-v1.log`; DB proof `localgate-20261221T080102Z-p1034811` (16 pass) |
| PH4-13 | FIXED-PENDING-REVIEW | `scripts/release/frozen-diff.sh` + allowlist + fixture red proof; `gates.sh` runs admit-check, catalogue-lock, frozen-diff; `EVIDENCE_DIR` override; red proof `ph4-13-admit-red-v1.log`; final gate `gates-20261221T071446Z.log` ALL GREEN |

## 2. Verification lanes

| Lane | Command | Result |
|---|---|---|
| Static | `task dev:check` | PASS |
| Hermetic conformance | `task dev:conformance:agent` | PASS (`ph4-12-conformance-hermetic-v1.log`) |
| DB conformance | `task dev:conformance:agent:db` | PASS pass=16 fail=0 skip=0, 5 packages (`localgate-20261221T080102Z-p1034811`) |
| Runtime module (race) | `task runtime:test:db` | PASS; fx 11.7s, execb 180.1s, operator 5.6s (`ph4-13-runtime-db-v4.log`) |
| Release gates (hermetic) | `EVIDENCE_DIR=plans/evidence/agent-ready-durable-miniapps task release:gates:hermetic` | ALL GREEN (17 gates): fmt, vet, build, unit-root, race-kernel, race-t1, race-mompop, mcp, runtime-unit, receipts, policy, scripts, admit, admit-check, catalogue-lock, frozen-diff, deploy (`gates-20261221T084557Z.log`) |
| Dependency policy | `task policy:check` | PASS (inside the release gate) |
| Frozen diff | `task release:frozen-diff` | PASS: kernel/t1/v3 contract untouched |

## 3. Acceptance-matrix rows

| Rows | Disposition |
|---|---|
| AM-14..AM-19 | Covered by existing suites plus the PH4-04 additions above. AM-19 expiry is decision-layer only: `miniapp_effect_grants` has no expiry column. Actor vs authorized subject is a host-contract residual. |
| AM-20..AM-28 | Covered by existing Execb/Class A approval suites plus the closeout fixes: AM-20 `Load` read-only backstop (`TestLoadTxRefusesWrite`) and AM-28 apply-time grant recheck (`TestApprovalGrantRecheckedAtApply`). AM-19 expiry remains decision-layer. Class A approval remains implemented/tested but not activated by an in-repo host. |
| AM-29..AM-31 | Covered/partial: injected claims are inert across tenant/principal/effect/authorization; hostile display strings pinned. Model-output quality remains a documented residual. |
| AM-32..AM-33 | Covered: per-dimension storage refusal, adapter exhaustion, tenant spoof, concurrent atomicity. |
| AM-34 | **PARTIAL.** Storage-level exhaustion exists for fan-out/recursion, but no production consumer charges them; runtime refusal cannot be claimed until PH4-07 conformance lands. |
| AM-35..AM-37 | Partial: canary-freedom proven on many surfaces and the audit readback is now redacted; no single end-to-end canary scan. `Sharing` is descriptive; `Uses` is the authority. |
| AM-38..AM-45 | Covered except AM-45 (reordered signal): not attempted in this pass. An execb-level test is feasible through the exported signal APIs without touching `t1/`; recorded as open. |
| AM-46..AM-52 | Hermetic coverage PASS; live Neon legs SKIP (owner-held branch required), never claimed as PASS. |
| AM-53..AM-55 | AM-53 audit-chain tamper corpus PASS (31 tests; proof `localgate-20261221T080048Z-p1033764`); AM-54 reconstructed by the Evidence record/report; AM-55 allowlist + canary tests, with the documented detection limits. |
| AM-56 | PASS (`frozen-diff`). |
| AM-57 | PARTIAL: the conformance lanes exist and run, but `ph4-12-task-lanes-v1.log` is discovery + dry-run evidence only; not every AM row has been executed through a Taskfile target. |

## 4. Skips (explicit)

- Live Neon/durable legs (AM-46/47/52, AM-49 live row, kernel K8 Postgres conformance)
  need an owner-held Neon branch: **SKIP**, not PASS. The Docker PG18 lane proves
  behavior first; the narrow Neon lane repeats it.
- The root hermetic lane classifies 427 database-gated skips in
  `scripts/ci/skip-allowlist.txt`; the gate verifies the list exactly.

## 5. Production activation (honest state)

| Capability | State |
|---|---|
| MCP adapter budget (turns/tool_calls/peer_calls) | Implemented, tested, production-bound in `studio mcp serve` |
| `fx.Driver.Budget` per-attempt hook | Implemented and tested; **no production host binds it** in this tree. The activation ratchet fails any new unbound host (R-5) |
| Seven other envelope dimensions | Stored/readable; **not production-enforced** (deferred to PH4-07 conformance) |
| `budget_status` | Read-only, exempt by name |
| Broker wiring (PH3-05) | Deferred under R-6 |
| Class A approval | Implemented and tested; **not activated by an in-repo host** |
| `AgentCapability.Sharing` | Descriptive metadata; `Uses`/fx authorization is authoritative |
| RG-1 role-scoped admission | Deferred |

## 6. Known limitations and Owner decisions

1. **Owner decision:** execb `Load` read-only backstop (marker write shares the tx).
2. **Owner decision:** Class D apply-time grant recheck after approval.
3. **Owner decision:** whether effect grants need an expiry column (AM-19).
4. **Host-contract residual:** `Call.Actor` vs `Perm.Subject` coherence in `fx`.
5. Kernel audit has no hash chain; a coordinated multi-row rewrite is undetectable
   (unilateral tampering IS detected by the PH4-11 verifier).
6. `store.VerifyAuditChain` still has no production CLI caller.
7. MCP turn correlation is absent (no turn/session identity in the MCP principal).
8. Terminal bidi/DEL safety is the renderer's responsibility; the runtime report
   strips non-printable runes but clients that print decoded JSON are outside it.

## 7. Frozen components

`kernel/` and `t1/` were not modified (`git status -- kernel t1` empty;
`frozen-diff` PASS). RG-1 remains deferred.

## 8. Consolidated review findings and remediation

Review verdict: **NEEDS-REWORK**. The table records each finding and what was done.
The verdict is not self-upgraded; a focused independent verification is the next step.

| ID | Sev | Finding | Disposition |
|---|---|---|---|
| P4-01 | High | Evidence snapshot never armed `app.tenant_id`; RLS tables (Class A approvals) returned zero rows under the app role while the superuser test passed. | FIXED: `set_config('app.tenant_id', $1, true)` in the read-only snapshot. Residual: no non-owner RLS test role in the runtime lane; recorded. |
| P4-02 | Medium | Verifier flagged legitimate resolved effects (`DoResolve` writes no receipt). | FIXED: `resolved_evidence` short-circuits the last-receipt comparison; added resolved-accepted and unresolved-still-detected tests. |
| P4-03 | Medium | Audit queried only when effects exist; logical-key denials invisible; `app.audit_events` never queried. | FIXED: audit always queried by effect ids, operation prefix, object prefix or logical key (wildcard-safe `left()`); Studio audit correlation limit always recorded as a gap; pre-effect denial limit recorded. |
| P4-04 | Medium | Runtime hermetic gate red (count pins stale). | FIXED: pins curated to pass=81 skip=265 pkskip=5 after reviewing the delta; `task runtime:test` PASS. |
| P4-05 | Medium | Audit-chain corpus claimed but not run. | FIXED: `TestAuditChain` corpus run on PG18, 31 pass, proof `localgate-20261221T080048Z-p1033764`. |
| P4-06 | Low | AM-57 marked PASS from dry-run evidence. | CORRECTED: marked PARTIAL. |
| P4-07 | Low | Tracker named a sanitizer mechanism that does not exist. | CORRECTED: names `safeRunes`. |
| P4-08 | Low | Activation ratchet recognized only the literal `fx.NewDriver` and substring binding. | IMPROVED: import-path/alias-resolved AST call detection and AST non-nil `Budget` binding detection. Wrapper constructors remain a documented limit. |
| P4-09 | Low | Verifier rebuilt correlation with `Sprintf` instead of `idempotency.Join`. | FIXED. |
| P4-10 | Low | Read-only snapshot test overclaimed. | STRENGTHENED: business-table row counts compared before/after. |
| P4-11 | Low | Operator audit append error discarded. | PARTIAL: failures now print loudly to stderr; propagation to mutating callers remains a residual. |
| P4-12 | Low | AM-45 "blocked by frozen t1" unsubstantiated. | CORRECTED: recorded as open, feasible at execb level. |
| P4-13 | Low | DB conformance lane description/regex overclaimed. | FIXED: regex narrowed to tests that exist; description corrected; new proof 16 pass. |
| P4-14 | Low | Evidence index pre-declared a verdict. | CORRECTED: actual review outcome recorded here. |
| P4-15 | Low | Release gate did not include the conformance/runtime unit suites. | FIXED: `runtime-unit` and `receipts` gates added to `gates.sh`. |

## 9. Closeout dispositions (Owner-authorized, 2026-12-21)

| Item | Disposition | Impact |
|---|---|---|
| `Load` READ ONLY | IMPLEMENTED | Read-only handler transaction; marker written afterwards. A crash re-runs a read-only load. |
| Class D apply-time grant recheck | IMPLEMENTED | Reuses the one grants authority in the applying tx; a failed recheck voids the approval and applies nothing. |
| Grant expiry | KEPT AT DECISION LAYER | `fx` has no expiry column; canonical evidence is `grants` `TestGrantExpiryDB` + `server` `TestSubmitPlanGrantStates`. |
| AM-34 | PARTIAL/DEFERRED | Storage exhaustion proven; runtime fan-out/recursion consumption is deferred and ARD-11 is only partially enforced. |
| AM-45 | PARTIAL/DEFERRED | No reordered-signal test yet; feasible at execb level without touching `t1/`. Adjacent no-stale/duplicate/exactly-once coverage exists. Low release impact. |
| AM-57 | PARTIAL | Lanes exist and run; dry-run covers discovery; owner-only rows stay SKIP. |
| P4-11 | RETAINED (Low) | Operator audit is best-effort for River cancel/redrive (loud stderr, job state is the mutation record); kernel/T1 mutations have authoritative atomic audit. |
| Consolidated review | NEEDS-REWORK recorded | 14/15 findings remediated and focused-verified; P4-11 retained as above. |
