# Todo Tracker — Agent-Ready and Durable Miniapps

- **Base commit:** `87aa301ff2df49338a4fdb3648992487bd4919f5`
- **Worktree:** `/home/chaschel/Documents/go/worktrees/studio-agent-ready-planning`
- **Branch:** `planning/agent-ready-durable-miniapps`
- **Plan:** `implementation-plan-v1.md`
- **Gate 1 review 1:** `plans/evidence/agent-ready-durable-miniapps/gate1-adversarial-review.md` (BLOCKED, 15 findings)
- **Gate 1 review 2:** `/home/chaschel/Documents/go/worktrees/studio-agent-ready-rereview/plans/evidence/agent-ready-durable-miniapps/gate1-remediation-rereview.md` (BLOCKED; F01, F09, F11, F15 open/partial + N01–N06)
- **Gate 1 review 3 (round 2):** `/home/chaschel/Documents/go/worktrees/studio-agent-ready-rereview2/plans/evidence/agent-ready-durable-miniapps/gate1-remediation-rereview-round2.md` (PASS WITH REMEDIATIONS; all 21 prior findings VERIFIED; new Medium G1R2-F01/F02 + Low F03–F07)
- **Gate 1 review 4 (round 3):** G1R3-F01 (schema fingerprint is not build identity). Corrected with an explicit deployment-generation seam; G1R2-F02–F07 remain accepted.

**Status values (only these are valid):** `NOT STARTED` · `IN PROGRESS` · `BLOCKED` · `FIXED-PENDING-REVIEW` · `VERIFIED` · `DEFERRED (owner decision)`.

Only the independent reviewer can move a finding to `VERIFIED`. A code change alone is never `VERIFIED`.

## 0. Gate 1 remediation (Phase 2–5 expansion paused)

| ID | Pri | Remediation | Acceptance test | Evidence | Status |
|---|---|---|---|---|---|
| G1R-F01 | P0 | Type-aware extraction; fail closed; real-Host consistency | `TestCapabilityLoad*`, `TestAgentConsistencyAgainstRuntimeDump`, `TestAgentConsistencyDump` | `admit/capability_load.go`, `capability_consistency_test.go`, `runtime/execb/agent_consistency*_test.go`; PG18 comparison PASS (2026-12-20) | VERIFIED (round 2) |
| G1R-F02 | P0 | Profile on the production `Verify` path; Class A fails closed | `TestVerifyRequiresProfileForClassA`, `TestResolveRuntimeProfile` | `admit/verify.go`, `admit/policy.go`, `server/validate.go`, `cmd/studio/validatelocal.go` | VERIFIED (round 2) |
| G1R-F03 | P1 | Real `ProviderIdempotency.Mode` mapping | `TestContractProviderMapping` | `cmd/studio/contract.go`, `contract_agent_test.go` | VERIFIED (round 2) |
| G1R-F04 | P1 | Grounded provider metadata | `TestContractProviderMapping` | same | VERIFIED (round 2) |
| G1R-F05 | P0 | One SDK declaration validator shared by runtime + admission; four bypasses | `TestCapabilityLoadAppliesRuntimeValidator` | `sdk/capvalidate.go`, `runtime/execb/execb.go`, `runtime/fx/limits.go` | VERIFIED (round 2) |
| G1R-F06 | P1 | Versioned `cap/v1` digest; capabilities in `--emit-derived`; missing digest rejected | `TestCapabilityDigestAttestsContent` | `admit/derived.go`, `cmd/studio/contract.go` | VERIFIED (round 2) |
| G1R-F07 | P1 | Skill reference resolution, dir/name identity, duplicate rejection | `TestAgentContractRejectsGhostReferences`, `TestSkillsDirectoryNameIdentity` | `admit/agentcontract.go`, `mcp/skills.go` | VERIFIED (round 2) |
| G1R-F08 | P1 | `AdmitVersion` 1.1.0; schema drift guard; strict policy decode | `TestRuntimeProfileSchemaMatchesSDK`, `TestCheckRuntimePolicyRejectsUnknownField` | `admit/verify.go`, `admit/policy.go` | VERIFIED (round 2) |
| G1R-F09 | P1 | Taskfile invokes the strong admission script | `task dev:admit:check` → `scripts/admit/check.sh` | `Taskfile.dev.yml`, `scripts/admit/check.sh`, golden; `task dev:admit:check` PASS | VERIFIED (round 2) |
| G1R-F10 | P2 | One `mcp.SupportedClasses()` authority; citation fixed | `TestSupportedClasses` | `mcp/contract.go`, `mcp/framework.go`, `server/projectstate.go` | VERIFIED (round 2) |
| G1R-F11 | P2 | Repo-wide accessor gate; synthetic class test removed; real declarations in the PG18 harness | `TestDeclaredCapabilitiesOnlyInAllowlistedFiles` | `runtime/execb/declarations_test.go` | VERIFIED (round 2) |
| G1R-F12 | P2 | Contract validation tightened | `TestAgentContractValidateRejects` (14 cases) | `admit/agentcontract.go` | VERIFIED (round 2) |
| G1R-F13 | P2 | Digest sidecar, `contract verify`, tamper + staleness | `TestContractVerifyTamperAndStale` | `cmd/studio/contract.go` | VERIFIED (round 2) |
| G1R-F14 | P2 | Tracker matches evidence (this file) | Evidence log `gate1-rereview-remediation-verification.log` | `todo.md` | VERIFIED (round 2) |
| G1R-F15 | P2 | Grounded A/B/C/D operation metadata; Flow approval only with an Approval declaration | `TestContractOperationMappingByClass`, `TestContractOperationMappingBCD` | `cmd/studio/contract.go`, `contract_agent_test.go` | VERIFIED (round 2) |
| G1R-N01 | P0 | Nested-module/build-excluded declarations fail closed | `TestCapabilityLoadRejectsNestedModuleDeclarations`, `TestCapabilityLoadRejectsBuildExcludedDeclarations`; real `miniapps/mom-n-pop` emits `v3/capability-unresolved` for `host/jobs.go` | `admit/capability_load.go` | VERIFIED (round 2) |
| G1R-N02 | P1 | Inventory + replace record updated; policy stays strict | `task policy:check` PASS | `policy/testdata/inventory-v1.json`, `policy/deps.go`, `policy/cmd/check/main.go` | VERIFIED (round 2) |
| G1R-N03 | P0 | Deploy admission enforces the Class A profile | `TestLiveDeployBindingRequiresClassAProfile`; `go test ./deploy/` PASS | `deploy/broker.go`, `deploy/bundle_h1_test.go` | VERIFIED (round 2) |
| G1R-N04 | P0 | Field-complete equality projection incl. schema IDs | `TestResolvedToSDKCoversEverySDKField`; PG18 comparison with schema IDs PASS | `admit/capability_load.go` | VERIFIED (round 2) |
| G1R-N05 | P1 | Consistency SKIP is non-green | `scripts/admit/consistency.sh` exits 3 without DSN; opt-in exits 0 | `scripts/admit/consistency.sh` | VERIFIED (round 2) |
| G1R-N06 | P1 | Build tags plumbed into `VerifyRequest`; excluded declarations fail closed | `TestCapabilityLoadRejectsBuildExcludedDeclarations` | `admit/verify.go`, `admit/capability_load.go` | VERIFIED (round 2) |

### 0.1 Verification at this tree (details in `plans/evidence/agent-ready-durable-miniapps/gate1-rereview-remediation-verification.log`)

| Gate | Result |
|---|---|
| `task dev:check` | PASS |
| `task dev:admit:check` | PASS |
| `task policy:check` | PASS |
| `go test ./admit/ ./cmd/studio/ ./mcp/` | PASS |
| server suite minus Docker sandbox cases (`-skip`) | PASS |
| `go test ./deploy/` | PASS |
| `go -C runtime test ./execb/ ./fx/` | PASS |
| Real-Host PG18 AST↔runtime comparison | PASS |
| Live Neon lane / other DB suites | SKIP (not claimed as pass) |

## 1. Planning deliverables

| ID | Deliverable | Status |
|---|---|---|
| PD-1 | `implementation-plan-v1.md` | DONE (document exists) |
| PD-2 | `todo.md` | DONE (document exists) |
| PD-3 | `decisions.md` | DONE (document exists) |
| PD-4 | `acceptance-matrix.md` | DONE (document exists) |
| PD-5 | `source-inventory.md` | DONE (document exists) |
| PD-6 | `role-ownership-grounding.md` | DONE (document exists) |

## 2. Owner decisions

| ID | Decision | Status |
|---|---|---|
| R-1 | Contract emitter location | APPROVED |
| R-2 | Declaration extraction | APPROVED |
| R-3 | Payload-bound identity | APPROVED (runtime first) |
| R-4 | Class A consequential approval | APPROVED (reuse authority; Flow fallback) |
| R-5 | Budget enforcement | APPROVED (adapter + fx) |
| R-6 | Broker wiring | APPROVED conditional |
| R-7 | Type loader + internal SDK dependency | APPROVED |
| R-8 | Versioned contract digest migration | APPROVED |
| R-9 | Runtime-profile source | APPROVED |
| F-1 | Frozen: durable step overwrite | DECIDED (B): runtime duplicate-name guard; `t1/` frozen |
| F-2 | Frozen: adoption reordering | DECIDED (B): runtime step-order guard; `t1/` frozen |
| F-3 | Frozen: kernel payload binding | NOT TRIGGERED (runtime-layer payload binding succeeded) |
| RG-1 | Role-scoped admission | DEFERRED (no role declaration; `role-ownership-grounding.md`) |

## 3. Phase 0

| ID | Task | Status |
|---|---|---|
| PH0-01 | Isolation and base state | DONE (evidence: `ph0-01-isolation.log`) |
| PH0-02 | Baseline gate run | NOT STARTED |
| PH0-03 | Frozen-authority inventory | NOT STARTED |
| PH0-04 | Role ownership grounding | DONE (evidence: `role-ownership-grounding.md`) |

## 4. Phase 1

| ID | Task | Status |
|---|---|---|
| PH1-01 | AgentContract types/digest | DONE (evidence: `admit/agentcontract.go` + tests) |
| PH1-02 | Type-aware declaration extraction | DONE (evidence: `admit/capability_load.go` + tests) |
| PH1-03 | Runtime accessor + consistency | FIXED-PENDING-REVIEW (PG18 PASS; reviewer verification pending) |
| PH1-04 | `contract emit` + digest verification | DONE (evidence: `cmd/studio/contract.go` + tests) |
| PH1-05 | Contract compatibility rules | DONE (evidence: `CompareAgentContracts` tests) |
| PH1-06 | A–D advertisement; skill metadata | DONE (evidence: `mcp/classes_test.go`, `mcp/skills_meta_test.go`) |
| PH1-07 | Hardcoded Class A fix | DONE (evidence: `server/validate_class_test.go`) |
| PH1-08 | Agent admission rules | IN PROGRESS (grounded rules; agent-exposure/shadow-authz deferred per RG-1) |
| PH1-09 | Runtime policy + `admit:check` | FIXED-PENDING-REVIEW (Taskfile runs the strong script) |
| PH1-10 | Skills/guidelines/fixtures | DONE (evidence: `miniapp.implement.command/SKILL.md`, bypass tests) |
| PH1-11 | ADR-0022 | IN PROGRESS (written; Owner review pending) |

## 5. Phase 2

| ID | Task | Status |
|---|---|---|
| PH2-01 | Canonical request digest | DONE (evidence: `ids.RequestDigest` + `TestRequestDigest` PASS) |
| PH2-02 | Payload-bound effect identity | FIXED-PENDING-REVIEW (R5-F01/F02 corrected: advisory identity lock, explicit `legacy` marker + CHECK, empty digest denied; focused `go -C runtime test ./fx -race` on PG18 PASS 10.65s, concurrency probe repeated; full-suite PASS from the prior round stands for unchanged packages) |
| PH2-03 | MCP intent convergence payload check | FIXED-PENDING-REVIEW (convergence compares submitted fields, not the minted intent ID; R7-F01: tenant-unique key now enforces project ownership before convergence; focused server PG18 lane PASS: pass=3 fail=0 skip=0 incl. `TestSubmitIntentCrossProjectSameKey`, log `ph2-03-server-intent-pg18-v3.log`) |
| PH2-04 | Revision/fencing metadata + audit | FIXED-PENDING-REVIEW (contract rejects approval/consequence without revision; audit `revision-enforcement-audit.md`; `TestAgentContractValidateRejects` PASS) |
| PH2-05 | Approval metadata + Class A policy | FIXED-PENDING-REVIEW (approval metadata carried by the contract; policy design `class-a-approval-policy.md`: durable reference, in-tx validation reusing Execb invariants, Flow fallback) |
| PH2-06 | Class A approval record + in-tx validation | FIXED-PENDING-REVIEW (ApprovalPolicy hook, ApprovalBinding, ReferenceApprovalPolicy, migration 000007; focused execa PG18 `-race` lane PASS 3.9s, log `ph2-06-execa-pg18.log`) |
| PH2-07 | F-1 durable step overwrite | FIXED-PENDING-REVIEW (Owner chose B: duplicate durable step names rejected at flow bind before registration; `TestFlowBindRejectsDuplicateStepNames`; PG18 `-race` PASS, log `ph2-07-08-guards-pg18.log`) |
| PH2-08 | F-2 adoption reordering | FIXED-PENDING-REVIEW (Owner chose B: adoption requires the source version bound and compares positional step order, else refuses and stays HELD; `TestFlowAdoptRequiresSourceVersion`; PG18 `-race` PASS, log `ph2-07-08-guards-pg18.log`) |
| PH2-09 | Approval conformance suite | FIXED-PENDING-REVIEW (reference-policy rows for every binding + consumed/expired/missing/rollback, and end-to-end denied/allowed Command; focused execa PG18 `-race` lane PASS 4.0s, log `ph2-06-execa-pg18-v3.log`) |
| PH2-10 | ADR-0023 payload-bound identity | DONE (ADR-0023 approved as amended; F-3 recorded as not triggered) |

## 6. Phase 3

| ID | Task | Status |
|---|---|---|
| PH3-01 | Ingress identity conformance | FIXED-PENDING-REVIEW (`trust-boundary-analysis.md`; `TestIdentityDenials` + new `tenantctx` unit tests PASS with `-race`) |
| PH3-02 | Read/write separation conformance | FIXED-PENDING-REVIEW (`TestFxUsesAndKindRefused` asserts read-only denial with zero provider calls and zero journal rows; PG18 `-race` PASS 1.2s, log `ph3-02-readonly-write-pg18.log`) |
| PH3-03 | Per-capability output projections | FIXED-PENDING-REVIEW (admission `v3/response-projection`; runtime rejects open response nodes (`any`/map/opaque) at bind for effect AND read capabilities, so undeclared fields cannot escape a closed projection; PG18 bind-rejection PASS 1.3s; full `wireschema` suite PASS for compatibility; cross-tenant isolation remains covered by the RLS suite) |
| PH3-04 | Destination-scoped sharing metadata | FIXED-PENDING-REVIEW (`AgentCapability.Sharing` derived from resolved `Uses` IDs; fx Uses allowlist is the runtime enforcement; `TestContractProviderMapping` asserts used→[miniapp.job.use], unused→none) |
| PH3-05 | Broker wiring into serve (or deferral) | DEFERRED (R-6 approved): wiring deferred, residual risk recorded in `broker-deferral.md`; no broker-dependent deployment until revisited |
| PH3-06 | Budget envelope definition and storage | DONE (evidence: `orch/budgets.go` envelope API over the existing `orch_budgets` authority; `orch/budgets_envelope_test.go`; `task dev:test:focused -- --pkgs ./orch/...` PASS 51/0/0, proof `plans/evidence/test-overhaul/localgate-20261221T020503Z-p601661/proof.json`) |
| PH3-07 | Budget enforcement at adapter and `fx` | FIXED-PENDING-REVIEW (one registration wrapper charges every MCP tool path exactly once: `chargeAgentBudget` in `mcp/server.go`/`mcp/framework.go`; `mcpBudgetGate` → `Server.ConsumeAgentBudget` → `orch_budgets`; `TestMCPAgentBudgetEndToEnd` PASS on Docker PG18, proof `plans/evidence/test-overhaul/localgate-20261221T033652Z-p644271`; `task mcp:test` PASS; server budget DB tests 2/0/0; fx per-attempt exactly-once test + full `task runtime:test:db` PASS; logs `ph3-07-*.log`) |
| PH3-08 | Role 2a vs Class D budget documentation | FIXED-PENDING-REVIEW (`docs/architecture/budget-enforcement-v1.md`: ten-dimension table plus Role 2a/Class D split; grounded by `ph3-08-budget-doc-validation-v1.log` and `-v2.log`) |

## 7. Phase 4

| ID | Task | Status |
|---|---|---|
| PH4-01 | Execution-evidence record + correlation | FIXED-PENDING-REVIEW (`runtime/operator/evidence.go` read model over existing stores, one read-only snapshot, explicit correlation labels; `docs/architecture/execution-evidence-v1.md`; `TestEvidenceReconstructsOperation`/`TestEvidenceAddressesClassA`/`TestEvidenceSnapshotIsReadOnly` PASS on Docker PG18) |
| PH4-02 | Sanitization allowlist + tests | FIXED-PENDING-REVIEW (`reportFields` allowlist + reflection test; `Report` sanitizes free text via `safeRunes` (`unicode.IsPrint` over `secretspan.RedactSpans`); forbidden-category table (AWS/Stripe/GitHub/Slack/JWT/Bearer/DSN/PEM/controls); `receipts.validatedDetails` refuses credential-shaped values) |
| PH4-03 | Operator explanation report | FIXED-PENDING-REVIEW (`runtime/operator/report.go`; `studio-op report` + `task op:report`; hermetic golden `runtime/operator/testdata/report-golden.txt`; seeded-operation report asserted in the PG18 evidence test) |
| PH4-04 | Conformance: identity/authorization | FIXED-PENDING-REVIEW (new PG18 tests: fx ambient-tenant mismatch, payload cannot substitute principal, out-of-scope and revoked grants with zero provider calls; ingress body identity ignored; execb ambient mismatch; RLS cross-tenant UPDATE/DELETE. Grant expiry is decision-layer only: `miniapp_effect_grants` has no expiry column; actor/authorized-subject mismatch is recorded as a host-contract residual) |
| PH4-05 | Conformance: effect classification/approval | FIXED-PENDING-REVIEW (Owner decisions 2026-12-21: the `Load` handler runs in a READ ONLY tx with the step marker in its own tx, `TestLoadTxRefusesWrite`; the applying Tx rechecks the grant through the existing `fx.GrantStore.CheckTx`, `TestApprovalGrantRecheckedAtApply` held/revoked; expiry stays decision-layer per PH4-D3. Existing Execb/Class A approval suites stand.) |
| PH4-06 | Conformance: injection/malicious output | FIXED-PENDING-REVIEW (authority-field rejection extended to tenant/agent_id/class/effect/read_only/grant on every framework shape; existing tenant/principal/effect boundary and hostile-display tests linked. Model semantics remain a documented residual) |
| PH4-07 | Conformance: budgets/fan-out | FIXED-PENDING-REVIEW (per-dimension storage exhaustion; later-dimension rollback; concurrent multi-dimension atomicity; principal-tenant spoof; fx mid-retry exhaustion and entry-denial charge ordering; `fx.NewDriver` activation ratchet with exact stale-detecting exemption. Seven dimensions remain stored-only pending PH4-07 conformance/scope) |
| PH4-08 | Conformance: credential/private-context leakage | FIXED-PENDING-REVIEW (audit readback now redacts credential spans with a canary test; report hostile-category table; existing operator/broker/invite/tools/ingress canary sweeps linked. No single end-to-end scan exists yet: residual) |
| PH4-09 | Conformance: idempotency/duplicates/concurrency/stale | FIXED-PENDING-REVIEW (`TestFxPayloadConflictBeforeProvider` added; it exposed a replay-path hole and `fx.Execute` now re-checks the request digest before serving a recorded response (`fx.CheckReplayPayload` in `authorize.go`). Existing execa/fx/kernel/signals coverage linked. Reordered-signal test is BLOCKED by frozen `t1/`) |
| PH4-10 | Conformance: durability/unknown/recovery/replay/versions | FIXED-PENDING-REVIEW (hermetic t1/execb/fx recovery suites stand; live Neon legs are SKIP without an owner-held branch and are not claimed as PASS) |
| PH4-11 | Conformance: evidence integrity/sanitization | FIXED-PENDING-REVIEW (`runtime/operator/verify.go` recomputes the canonical effect digest, checks K4 cross-link/correlation, attempt sequence, journal outcome and credential spans; exposed via `studio-op verify-receipts` / `task op:verify-receipts`; tamper/delete/audit-rewrite/journal-rewrite/canary tests PASS on PG18. Coordinated multi-row rewrite stays undetectable: kernel audit has no hash chain, recorded as residual) |
| PH4-12 | Taskfile lanes for new suites | DONE (`dev:conformance:agent`, `dev:conformance:agent:db` (proof in the program evidence dir), `dev:conformance:runtime:db`; hermetic lane PASS and DB lane pass=16 fail=0 skip=0 (proof `localgate-20261221T080102Z-p1034811`)) |
| PH4-13 | Release gate update + evidence pack | FIXED-PENDING-REVIEW (`scripts/release/frozen-diff.sh` + allowlist + fixture red proof; `gates.sh` now runs admit-check, catalogue-lock and frozen-diff with `EVIDENCE_DIR` override; final hermetic gate ALL GREEN (17 gates incl. runtime-unit + receipts), log `plans/evidence/agent-ready-durable-miniapps/gates-20261221T084557Z.log`; evidence index `phase4-evidence-index.md`) |

## 8. Phase 5

| ID | Task | Status |
|---|---|---|
| PH5-01 | Framework interoperability exposure (re-anchored: contract artifact + API v3; MCP server retired) | FIXED-PENDING-REVIEW (`docs/architecture/framework-interoperability-v1.md`; contract emit/verify/check tests in `cmd/studio`) |
| PH5-02 | Publish the Standard document | FIXED-PENDING-REVIEW (`docs/architecture/agent-ready-durable-miniapp-standard-v1.md`, ARD-1..13 re-anchored to the current architecture) |
| PH5-03 | AGENTS and skills updates | FIXED-PENDING-REVIEW (`policy.NewSkillCatalog` re-homes the catalog reader, stdlib only; the contract now emits 14 skills from the real catalog; AGENTS.md §8 and the implement.command/query Skills point at the Standard; commit `9982291`) |
| PH5-04 | Final gate, evidence pack, Owner report | FIXED-PENDING-REVIEW (fresh-subagent external build: 8 tests PASS, `contract check` MATCH, admission ADMITTED; log `plans/evidence/agent-ready-durable-miniapps/ph5-04-external-agent-v1.log`. Caveat: same harness/vendor, not a third-party model vendor, and the demo is Role 2b Class A, not a Role 2a loop. Final hermetic gate rerun recorded below) |

## 9. Critical path

PH0-01 → PH1-01 → PH1-04 → PH1-08 → PH1-09 → PH2-01 → PH2-02 → PH2-06 → PH4-09 → PH4-13 → PH5-04.

Gate 1 path: G1R-F01/N01/N03/N04 → G1R-N02/F09/N05/N06 → G1R-F11/F15 → independent re-review.

## 10. Evidence rules

- Evidence lives under `plans/evidence/agent-ready-durable-miniapps/` with command, UTC date, commit, and pass/skip counts.
- A finding is `VERIFIED` only by the independent reviewer after executing the acceptance test.
- Skips are skips; inconclusive is not pass.
- No task is closed by documentation alone unless its deliverable is documentation.

## 0.2 Round-2 findings (G1R2)

| ID | Severity | Defect | Acceptance test | Status |
|---|---|---|---|---|
| G1R2-F01 | Medium | Collision check forbade legitimate same-ID rebinds, breaking `TestSchemaEffectErasedHold` | `TestSchemaEffectErasedHold` + `TestBindCollisionLeavesNoPartialState` | SUPERSEDED by G1R3-F01 (generation seam; runtime DB suite PASS on the corrected tree) |
| G1R2-F02 | Medium | Runtime module lacked the `x/tools` `go.sum` entry | `go -C runtime build ./...` (in `dev:check` and `scripts/admit/check.sh`); removal probe fails, restore passes | FIXED-PENDING-REVIEW (probe: fail on removal, pass on restore, go.sum byte-identical) |
| G1R2-F03 | Low | No partial-registration regression test | `TestBindCollisionLeavesNoPartialState` | FIXED-PENDING-REVIEW |
| G1R2-F04 | Low | Static/runtime duplicate policy not explicit; harness lost duplicate coverage | Documented policy on `capabilityRebind`; identical duplicate restored in the PG18 harness | FIXED-PENDING-REVIEW |
| G1R2-F05 | Low | `_test.go` declaration falsely rejected in production admission | `TestCapabilityLoadIgnoresTestFileDeclarations` | FIXED-PENDING-REVIEW |
| G1R2-F06 | Low | Deploy test proved refusal only, not profile pass-through | `TestLiveDeployBindingValidatesProfile` | FIXED-PENDING-REVIEW |
| G1R2-F07 | Low | Stale tracker labels | This file | DONE (round-2 section recorded; prior findings re-labelled VERIFIED per round 2) |

### Round-3 correction (G1R3-F01)

| ID | Severity | Defect | Correction | Status |
|---|---|---|---|---|
| G1R3-F01 | Medium | A response-schema fingerprint was used as build identity; two schema instantiations could be bound in one process | Unexported `beginDeployment()` generation seam; same-generation conflicting duplicates rejected; newer generation may replace same ID/Name/Kind; cross-type/Name/Kind always rejected; `bindMu` serializes generation changes with binding; all checks before mutation | FIXED-PENDING-REVIEW |

| Gate | Result |
|---|---|
| `task dev:admit:consistency` (disposable PG18) | PASS (`AST-derived declarations match the runtime DeclaredCapabilities() dump.`) |
| `task runtime:test:db` (Docker PG18, `-race`) | PASS (`runtime-db-exit=0`, 0 FAIL lines, execb 173.7s; log `gate1-round3-runtime-db.log`) |

### Round-2 verification

| Gate | Result |
|---|---|
| `task runtime:test:db` (Docker PG18, `-race`) | PASS (`runtime-db-exit=0`; execb 178.7s, fx 10.5s; log `gate1-round2-runtime-db.log`) |
| F01 PG18 AST↔runtime comparison | PASS (round-2 reviewer, `r2-consistency-pg18-v2.log`) |
| `task dev:check`, `task dev:admit:check`, `task policy:check` | PASS (round-2 reviewer) |
| `go -C runtime build ./...` | PASS after the dependency fix; missing-sum probe FAILS as required |

## 11. PH2-02 R5 remediation (round 5)

| ID | Severity | Defect | Correction | Status |
|---|---|---|---|---|
| R5-F01 | High | Payload-conflict check not atomic across principals sharing an identity | `pg_advisory_xact_lock` on the identity acquired before grant validation and digest lookup, held to commit/rollback; grant-row `FOR UPDATE` unchanged; uniform identity→grant ordering | FIXED-PENDING-REVIEW (concurrent two-principal test PASS on PG18 `-race`, repeated) |
| R5-F02 | Medium | Empty incoming digest could create an unbound identity; legacy tolerance open-ended | Empty digest denied; `legacy` column marks pre-migration rows; CHECK `(legacy AND digest='') OR (NOT legacy AND digest<>'')`; conflict read uses `NOT legacy`; historical grandfathering documented (no full conflict claim for those identities) | FIXED-PENDING-REVIEW |
| R5-F03 | Low | Digest binds JSON bytes, not Go type identity; nil vs empty differ | Documented in ADR-0023 as intentional with the safe false-conflict consequence; schema compatibility stays with the contract/wireschema authority | DONE (ADR-0023 amended) |

Verification for this wave (standing order: only what is necessary):

| Check | Result |
|---|---|
| `go -C runtime test ./fx -race` on disposable PG18 | PASS (10.65s, exit 0; log `r5-fx-focused-v2.log`) |
| Two-principal concurrency probe, repeated (`-count=3`) | PASS |
| Sequential conflict/convergence, cross-principal identical payload, empty digest, legacy row | PASS (same fx run) |
| `go -C runtime test ./migrate` | PASS |
| `task dev:check` | PASS |
| `task policy:check` | SKIPPED (dependency graph unchanged) |
| Full runtime DB suite | NOT REPEATED (its prior PASS stands for unchanged packages) |

## 12. Gate 2 closure (2026-12-21)

Consolidated independent review: **PASS**, no outstanding Medium or higher findings. Accepted: PH2-01, PH2-02, PH2-03, PH2-04, PH2-05, PH2-06, PH2-09. No further review cycle is authorized for these; do not reopen them.

Key accepted result: four concurrent commands competing for one approval produced exactly one handler execution and one consumption; handler failure rolled back approval consumption and the business result together. The Class A mechanism preserves Execb approval authority for Class D; no parallel approval engine was introduced.

### Five Low residuals (tracked, not release blockers)

| Residual | Disposition |
|---|---|
| No permanent concurrency regression test for approval | Add before enabling a production Class A approval host |
| Incorrect `ApprovalBinding` comment | Correct during maintenance |
| Grant revalidation runs outside the command transaction | Accept under the current static-policy assumption; revisit before dynamic grant policy |
| No in-repo host enables Class A approval | Remains opt-in; do not claim production activation |
| Unrelated dirty local-gate pointer | Keep out of unrelated changes; reconcile before any eventual commit |

### Remaining Phase 2 work

- PH2-07/08: BLOCKED on Owner decisions F-1/F-2.
- PH2-10: ADR-0023 documented; formal closure remains.

## 13. Phase 3 review remediation (G3R)

| ID | Severity | Finding | Correction | Status |
|---|---|---|---|---|
| G3R-F01 | Medium | Declared `ResponseType` never resolved or matched to bound `Resp` | Type-aware resolution using real import bindings/aliases; SDK `Capability`/`ReadCapability` identified by package+declaration identity; `types.Identical` comparison; resolvability always checked, correspondence only when `Resp` is recoverable; read and effect paths | FIXED-PENDING-REVIEW (`TestCapabilityLoadValidatesResponseType` PASS; reference Miniapp host PG18 PASS, log `g3r-mompop-host-pg18.log`) |
| G3R-F02 | Medium | `TestFlowVersionSkewHolds` regressed under the PH2-08 guard | Guard kept (attestation + manifest fingerprint cannot reconstruct step order); test now asserts refusal, HELD state, unchanged pin, zero adoption records, no step re-execution | FIXED-PENDING-REVIEW (full `task runtime:test:db` PASS: 0 FAIL lines, log `g3r-runtime-db-v2.log`) |
| G3R-F03 | Low | `decisions.md` recorded F-2 as OPEN and DECIDED | All three status lines corrected: F-1 DECIDED (B), F-2 DECIDED (B), F-3 NOT TRIGGERED | DONE |
| G3R-F04 | Low | `Sharing` destinations not validated | Validated against emitted OPERATION IDs (not capability IDs): ghost and capability-ID destinations rejected, fail closed | FIXED-PENDING-REVIEW (`TestAgentContractSharingDestinations` PASS) |

## 14. PH3-07 / PH3-08 completion (2026-12-21)

The end-to-end test exposed a real gap and PH3-07 was corrected in place: the
budget gate previously lived only in `callFramework`, so canonical read,
agent and owner tools bypassed it. It is now ONE registration wrapper in
`Adapter.Server` (`mcp/server.go` `addTool` → `mcp/framework.go`
`chargeAgentBudget`), so every tool path is charged exactly once before its
handler. `budgetDimsFor(kind)` charges turn+tool for reads and adds peer for
command/protected tools; `budget_status` never consumes. There is still no
second ledger and no parallel budget service.

| Gate | Result |
|---|---|
| `TestMCPAgentBudgetEndToEnd` (real in-memory MCP client, authenticated agent-worker via `KeyRing`, `mcpBudgetGate`, `Server.ConsumeAgentBudget`, `orch_budgets` on Docker PG18) | PASS pass=1 fail=0 skip=0; proof `plans/evidence/test-overhaul/localgate-20261221T033652Z-p644271`; log `ph3-07-mcp-budget-e2e-v2.log` |
| MCP adapter T1 gate (`task mcp:test`, `-race`) | PASS 5.008s; log `ph3-07-mcp-unit-race-v2.log` |
| Server budget binding (`TestConsumeAgentBudgetDB`, `TestEnvelopeDimensionMapping`) | PASS pass=2 fail=0 skip=0; proof `plans/evidence/test-overhaul/localgate-20261221T033024Z-p636769`; log `ph3-07-server-budget-db-v1.log` |
| fx per-attempt exactly-once (`TestFxBudgetChargesEachProviderAttemptOnce`) + full runtime module `task runtime:test:db` (-race, Docker PG18) | PASS, fx 12.817s; log `ph3-07-fx-runtime-db-v1.log` |
| `task dev:check` | PASS |
| `task policy:check` | PASS |

PH3-08: `docs/architecture/budget-enforcement-v1.md` records all ten
dimensions (storage, enforcement location, consumption boundary, execution
class, lifetime) and separates Role 2a ephemeral limits from Class D durable
workflow budgets. Grounding is in `ph3-08-budget-doc-validation-v1.log` /
`-v2.log`. Documented residuals (not hidden): seven dimensions are stored
but not yet charged by a production consumer (PH4-07), `RequireEnvelope` has
no production caller, `SetBudgetGate(nil)` binds no gate, tokens/spend are
not metered, and no production host binds `fx.Driver.Budget` in this tree.

Evidence is preserved for the single consolidated Phase 3 review (PH2-07/08,
G3R corrections, PH3-01..PH3-08). No intermediate independent review cycle
was opened, and `kernel/` and `t1/` were not modified.

## 16. AR3R10 remediation (Phase 3 consolidated review)

Review: `studio-agent-ready-rereview10/plans/evidence/agent-ready-durable-miniapps/phase3-consolidated-review.md` (PASS WITH REMEDIATIONS; no Critical/High).

| ID | Severity | Finding | Correction | Status |
|---|---|---|---|---|
| AR3R10-F01 | Medium | `usedCaps` collected Go identifier names while the projection rule compares dotted capability IDs, so the rule was unreachable | `usedCaps` includes `UsesIDs`; integration regression fixture (`TestAgentProjectionRuleUsesResolvedIDs`) covers used-without-projection, unused, and valid declared | FIXED-PENDING-REVIEW |
| AR3R10-F02 | Low | `AgentCapability.Projection` was never populated | Populated from the bound Go response type (go/types): sorted top-level JSON wire names, empty for non-objects; excluded from `DerivedCapability.Print` but included in the AgentContract digest. Miniapp operation field lists stay empty (no authoritative source). | FIXED-PENDING-REVIEW (`TestContractProviderMapping` asserts deterministic `[Note Sent]`; `TestProjectionCoveredByContractDigest` proves digest coverage) |
| AR3R10-F03 | Low | Four evidence records lacked command/UTC/HEAD/exit headers | Reran only those checks; new records carry real headers: `g3r-runtime-db-v3.log` (runtime suite rerun, PASS, full header), `g3r-mompop-host-pg18-v2.log`, `ph2-07-08-guards-pg18-v2.log`; the payload-identity record ran the same runtime suite and is superseded by `g3r-runtime-db-v3.log`. Originals untouched. Originals untouched (no fabricated historical metadata). | FIXED-PENDING-REVIEW (reruns PASS with headers: `ph2-07-08-guards-pg18-v2.log`, `ph3-02-readonly-write-pg18-v2.log`, `ph3-03-projection-pg18-v2.log`, `g3r-mompop-host-pg18-v2.log`) |

**R-5 activation prerequisite:** no provider-calling production host may be enabled for agent-originated work until it binds and verifies the mandatory `fx` budget hook. Recorded in `docs/architecture/budget-enforcement-v1.md` §6. This tree does not claim FX provider-attempt budgets are production-enforced.

## 15. Phase 4 consolidated review remediation (P4)

Consolidated adversarial review verdict: **NEEDS-REWORK** (15 findings). Details and
evidence: `phase4-evidence-index.md` §8. The review verdict is not self-upgraded.

| ID | Sev | Status |
|---|---|---|
| P4-01 | High | FIXED: tenant armed in the evidence snapshot before RLS reads |
| P4-02 | Medium | FIXED: resolved effects no longer reported as tamper |
| P4-03 | Medium | FIXED: audit always queried; Studio-audit correlation limit always a gap |
| P4-04 | Medium | FIXED: runtime countcheck pins curated (81/265/5); `task runtime:test` PASS |
| P4-05 | Medium | FIXED: audit-chain corpus run on PG18 (31 pass, proof `plans/evidence/agent-ready-durable-miniapps/localgate-20261221T080048Z-p1033764`) |
| P4-06 | Low | CORRECTED: AM-57 is PARTIAL (dry-run evidence only) |
| P4-07 | Low | CORRECTED: tracker names `safeRunes` |
| P4-08 | Low | IMPROVED: alias-resolved AST call/binding detection; wrapper limit documented |
| P4-09 | Low | FIXED: `idempotency.Join` correlation |
| P4-10 | Low | STRENGTHENED: business-table counts compared |
| P4-11 | Low | PARTIAL: audit failure now loud on stderr; caller propagation residual |
| P4-12 | Low | CORRECTED: AM-45 recorded as open, not blocked |
| P4-13 | Low | FIXED: lane regex/description narrowed; proof 16 pass |
| P4-14 | Low | CORRECTED: actual review outcome recorded |
| P4-15 | Low | FIXED: `runtime-unit` and `receipts` gates added to `gates.sh` |

## 16. Phase 4 closeout dispositions

| Item | Disposition | Evidence / release impact |
|---|---|---|
| PH4-D1 `Load` READ ONLY | IMPLEMENTED | Read-only handler tx + separate marker tx; `TestLoadTxRefusesWrite` (write refused, zero rows) |
| PH4-D2 Class D apply-time grant recheck | IMPLEMENTED | `checkApprovalApply` reuses `fx.GrantStore.CheckTx`; `TestApprovalGrantRecheckedAtApply` (grant held → applies; revoked → voids, zero rows) |
| PH4-D3 Grant expiry | KEPT AT DECISION LAYER | `grants` `TestGrantExpiryDB`; `server` `TestSubmitPlanGrantStates`; `fx` has no expiry column and enforces revocation |
| AM-34 fan-out/recursion at runtime | PARTIAL/DEFERRED | Storage exhaustion proven per dimension (`TestEnvelopeEveryDimensionRefusesAtLimit`); no production consumer. Release impact: ARD-11 partially enforced; deferred to the PH4-07 conformance unit |
| AM-45 reordered signal | PARTIAL/DEFERRED | Not implemented in this pass; feasible at the execb level through exported signal APIs without touching `t1/`. Adjacent coverage: `TestSignal_NoStaleRedelivery`, `TestSignal_DuplicateSignalsHarmless`, durable exactly-once conformance. Low release impact |
| AM-57 Taskfile-first verification | PARTIAL | Lanes exist and execute; discovery is dry-run evidence only; owner-only rows remain SKIP |
| P4-11 operator audit | RETAINED (Low) | Kernel/T1 mutations write authoritative audit atomically; River cancel/redrive actor lines are best-effort with loud stderr, and the River job state is the mutation record. No cross-transaction rewrite was introduced |
| Consolidated review | NEEDS-REWORK recorded; 14/15 findings remediated and focused-verified; P4-11 retained | `phase4-evidence-index.md` §8 |

## 17. Phase 5 consolidated review (2026-12-21)

Independent reviewer verdict: **NEEDS-REWORK** (recorded as issued; not self-upgraded).
Remediation commit: `a5df124`. Details: `phase5-integration-report.md`.

| ID | Sev | Finding | Disposition |
|---|---|---|---|
| F-01 | High | Committed tree failed the hermetic gate: framework manifest stale after the skills edit | FIXED: `frameworkgen -write`; manifest check PASS |
| F-02 | High (latent) | Reservation id constant across K7 retries; a released hold was re-used | FIXED: per-provider-try reservation id + PG18 retry regression test |
| F-03 | Medium | Activation ratchet scanned `Budget`, not the mandatory `Budgets`/`BindBudgets` | FIXED: ratchet targets the reservation authority; fixtures updated |
| F-04 | Medium | Conformance lanes referenced the retired MCP task and packages | FIXED: surviving packages only; DB lane is the approved DB gate |
| F-05 | Medium | `budget-enforcement-v1.md` presented retired architecture as current | FIXED: marked historical/superseded with a pointer to the reservation contract |
| F-06 | Medium | `--skills` advertised a no-op | RELABELED reserved (reader re-home deferred to PH5-03 follow-up) |
| F-07 | Low | Interop doc `contract check` argument shape wrong | FIXED |
| F-08 | Low | ARD-4 said AuthorizeAttempt commits "inside the effect transaction" | FIXED: own authorization transaction (ADR-0021) |
| F-09 | Low | DB proofs came from the uncommitted worktree and omitted the 3 T2 skips | FIXED: post-commit reruns recorded; skips stated |
| F-10 | Low | Reservation reuse did not validate scope; concurrent duplicate surfaced a raw unique violation | FIXED: scope check + 23505 convergence; scope-mismatch and concurrent tests |
| F-11 | Low | Credentialed reconcile outside the reservation contract | DOCUMENTED: read-only, no spend recorded (main's contract) |

Final gate state after remediation (commit `9b44b90`, clean tree):

| Gate | Result |
|---|---|
| `task release:gates:hermetic` | ALL GREEN (15 gates incl. runtime-unit and receipts), final log `plans/evidence/agent-ready-durable-miniapps/gates-20261221T134504Z.log` |
| `task runtime:test:db` (Docker PG18, -race) | PASS, log `plans/evidence/agent-ready-durable-miniapps/ph5-integration-runtime-db-v3.log` |
| `task release:gates:db` (root PG18) | PASS 282/0/3 owner-only skips, proof `plans/evidence/agent-ready-durable-miniapps/localgate-20261221T122609Z-p1678941` |

The original review verdict (NEEDS-REWORK) remains recorded; a focused verifier confirmed the remediations were accepted except the explicitly documented residuals.

### Final Phase 5 review (AR5)

Verdict **NEEDS-REWORK** recorded as issued; final gate after remediation: `plans/evidence/agent-ready-durable-miniapps/gates-20261221T141611Z.log` (all 15 gates green).

| ID | Sev | Finding | Disposition |
|---|---|---|---|
| AR5-01 | Medium | No PG18 proof for the post-review DB fixes | FIXED: full runtime PG18 lane PASS on the final tree (`ph5-integration-runtime-db-v4.log`) |
| AR5-02 | Medium | Savepoint regression could pass with an aborted-tx error | FIXED: the loser must report a deliberate identity refusal; 25P02/aborted fails the test |
| AR5-03 | Medium | "Pushed to origin" overstated the final tip | CORRECTED: pushed tip is `290bdcf`; later commits are local pending Owner push authorization |
| AR5-04 | Low | Gate count said 17 | CORRECTED: 15 gates (named in the index) |
| AR5-05 | Low | Dirty-worktree wording vs proof field | CORRECTED: proof dirty flag reflects non-source churn; source fingerprint matched the clean tree |
| AR5-06 | Low | RG-1 premise stale | RE-GROUNDED: workflow role/target declarations exist and are enforced; package-level role admission remains deferred |
| AR5-07 | Low | R-10 cited a test removed in integration | CORRECTED: envelope retired with the control plane; no runtime envelope exists |
| AR5-08 | Low | Conformance lane description mentioned an MCP matrix | CORRECTED |
| AR5-09 | Low | ARD-2 claimed a structural test that does not exist | CORRECTED: reference-verified, no structural test yet |
| AR5-10 | Low | Interop doc said the contract carries the digest | CORRECTED: digest on stderr / `.sha256` sidecar; `--skills` is the default |
| AR5-11 | Info | Stale MCP/RecordSpend comments | CORRECTED |
