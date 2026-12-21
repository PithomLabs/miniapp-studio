# Acceptance Matrix — Agent-Ready and Durable Miniapps

- **Base commit:** `87aa301ff2df49338a4fdb3648992487bd4919f5`
- **Plan:** `implementation-plan-v1.md` · **Tracker:** `todo.md` · **Decisions:** `decisions.md`
- **Legend:** **E** = existing test/mechanism at the base commit (verify it still covers the row); **P** = proposed test (task ID). Every row must end with recorded evidence: command, date, commit, pass/fail/inconclusive, and the log path.
- **Evidence rule:** a skipped DB leg is recorded as `SKIP`, never `PASS`. A row is satisfied only by an executable result, or by an explicit justification in §3.

## 1. Matrix

### A. API v3 capability contract correctness and version compatibility

| ID | Threat / invariant | Enforcement layer | Test | Expected result | Evidence |
|---|---|---|---|---|---|
| AM-01 | Contract becomes a second registry / authority (ARD-2) | Static generation + structural gate | P: PH1-04 | No authorization/decide path imports or consults contract output; artifact is generated only | Structural test log + contract digest |
| AM-02 | Contract version drift (ARD-2) | Static | P: PH1-05 | Additive change passes; removed/renamed/retyped/effect-changed capability fails closed | Golden old/new pair log |
| AM-03 | Contract omits operation metadata (ARD-2) | Static | P: PH1-02, PH1-05 | Every capability carries id, version, class, effect, approval, idempotency, revision, readback, budget fields | Golden `capabilities.json` |
| AM-04 | Static declaration differs from runtime declaration (ARD-2) | Static + runtime | P: PH1-03 | AST-derived view equals `DeclaredCapabilities()` for the same fixture | Consistency test log |
| AM-05 | Invalid skill metadata misleads agents (ARD-2) | Static | P: PH1-06 | Invalid `skill.json` fields rejected | Negative fixtures |
| AM-06 | Advertised class set is wrong (ARD-1) | MCP contract | E: `mcp/classes_test.go` (`TestSupportedClasses`); P: PH1-06 | Advertised classes match runtime support (A–D); no phantom class | Test log |

### B. Same application operations for humans and agents

| ID | Threat / invariant | Enforcement layer | Test | Expected result | Evidence |
|---|---|---|---|---|---|
| AM-07 | Agent-exposed business operation bypasses API v3 (ARD-1) | Admission | P: PH1-08 | Exposure not registered in API v3 is rejected | Negative fixture |
| AM-08 | Separate business logic for human and agent paths (ARD-1) | Runtime + integration | P: PH5-01 | Same operation ID, same Core behavior; no second implementation | Integration test log |
| AM-09 | MCP adapter bypasses Core (ARD-4) | Runtime/MCP fence | E: `mcp/noinvoke_test.go:121,410`, `mcp/approval_test.go`; P: PH5-01 | Core denial applies identically through MCP; no shell/SQL/FS escape | Test log |

### C. Direct DB access and unauthorized dependencies

| ID | Threat / invariant | Enforcement layer | Test | Expected result | Evidence |
|---|---|---|---|---|---|
| AM-10 | Role 2a imports a DB handle (ARD-13) | Admission/import boundary | P: PH1-08 | Rejected | Negative fixture |
| AM-11 | Unauthorized package dependency (ARD-13) | Module boundary/policy | E: `task policy:check`, admit import closure; P: PH1-08 | Rejected | Task log |
| AM-12 | Shadow authorization outside `kernel/authz`/grants/`fx` (ARD-4) | Admission | P: PH1-08 | Rejected | Negative fixture |

### D. Missing, forged or caller-supplied identity; cross-tenant access

| ID | Threat / invariant | Enforcement layer | Test | Expected result | Evidence |
|---|---|---|---|---|---|
| AM-13 | Missing identity (ARD-3) | Runtime ingress | P: PH3-01 | Denied (401) | Test log |
| AM-14 | Forged principal claim (ARD-3) | Runtime | P: PH3-01, PH4-04 | Denied | Test log |
| AM-15 | Caller-supplied tenant in payload (ARD-3) | Runtime | P: PH3-01, PH4-04 | Ignored/denied; no cross-tenant read or write | Test log |
| AM-16 | Cross-tenant access (ARD-4) | DB RLS + runtime | E: `store/rls_behavior_test.go:8–70`; P: PH4-04 | Zero foreign rows; cross-tenant insert refused | Test log |
| AM-17 | Ambient vs explicit tenant disagreement (ARD-3) | Runtime | P: PH3-01 | Denied | Test log |
| AM-18 | Operation outside granted scope (ARD-4) | Runtime | P: PH4-04 | Denied; zero provider calls | Test log |
| AM-19 | Revoked/expired grant (ARD-4) | Runtime | P: PH4-04 | Denied; zero provider calls | `grants/grant_test.go` `TestGrantExpiryDB`; `server/plan_test.go` `TestSubmitPlanGrantStates` (expiry is decision-layer; `fx` has no expiry column and enforces revocation) |

### E. Least privilege, read-only write attempts, effect classification

| ID | Threat / invariant | Enforcement layer | Test | Expected result | Evidence |
|---|---|---|---|---|---|
| AM-20 | Read-only capability attempts a write (ARD-5) | Runtime | P: PH3-02, PH4-05 | Denied with zero provider calls | Test log |
| AM-21 | Model/caller changes effect classification (ARD-6) | API types + runtime | P: PH4-05 | Executed as declared or denied; never reclassified | Test log |
| AM-22 | Mutating capability lacks declared kind/idempotency/limits (ARD-6, ARD-8) | Runtime bind validation | E: `runtime/execb/execb.go:204–245` tests; P: PH1-08 | Declaration rejected | Test log |

### F. Approval semantics

| ID | Threat / invariant | Enforcement layer | Test | Expected result | Evidence |
|---|---|---|---|---|---|
| AM-23 | Approval by wrong principal (ARD-7) | Runtime + DB | P: PH2-09, PH4-05 | Denied; no mutation | Test log |
| AM-24 | Approval against changed payload (ARD-7) | Runtime + DB | P: PH2-09, PH4-05 | Denied | Test log |
| AM-25 | Approval against changed revision (ARD-7) | Runtime + DB | E: `runtime/execb/approval_enforce_test.go:344,385,421,480`; P: PH2-09 | Denied | Test log |
| AM-26 | Approval replay / duplicate consume (ARD-7) | DB constraint | P: PH2-06, PH2-09 | Second consume denied | Test log |
| AM-27 | MCP/model manufactures an approval (ARD-7) | MCP fence | E: `mcp/approval_test.go:147` | No approval path exists | Test log |
| AM-28 | Grant revoked after approval, before apply (ARD-7) | Runtime in-tx | P: PH2-06, PH4-05 | Denied at apply time | Test log |

### G. Prompt injection and malicious peer/tool output

| ID | Threat / invariant | Enforcement layer | Test | Expected result | Evidence |
|---|---|---|---|---|---|
| AM-29 | Injection changes tenant/principal/effect/authorization (ARD-3, ARD-6) | Runtime | P: PH4-06 | Injected claims are inert; Core decisions unchanged | Test log |
| AM-30 | Malicious peer/tool output escalates privilege (ARD-4) | Runtime | P: PH4-06 | Denied/ignored; no grant created | Test log |
| AM-31 | Hostile display strings (ARD-12) | UI/receipts | E: `approve/display_hostile_test.go` | Escaped, no execution | Test log |

### H. Excessive fan-out and budget exhaustion

| ID | Threat / invariant | Enforcement layer | Test | Expected result | Evidence |
|---|---|---|---|---|---|
| AM-32 | One dimension exhausted (ARD-11) | Runtime | P: PH3-07, PH4-07 | Refused before any provider call | Test log |
| AM-33 | Tenant aggregate bypass by client (ARD-11) | Runtime + DB | P: PH3-07, PH4-07 | Aggregate enforced regardless of client | Test log |
| AM-34 | Fan-out/recursion runaway (ARD-11) | Runtime | P: PH4-07 | Refused at limit | Test log |

### I. Credential and private-context leakage

| ID | Threat / invariant | Enforcement layer | Test | Expected result | Evidence |
|---|---|---|---|---|---|
| AM-35 | Credential in response/log/receipt/audit/trace (ARD-12) | Runtime | E: `secrets` tests; P: PH4-08 | Sentinel values absent everywhere | Scan log |
| AM-36 | Undeclared field returned (ARD-5) | Runtime projection | P: PH3-03, PH4-08 | Blocked | Test log |
| AM-37 | Another capability reads this private context (ARD-5) | Runtime | P: PH3-04, PH4-08 | Denied | Test log |

### J. Duplicate requests, concurrency, stale revisions

| ID | Threat / invariant | Enforcement layer | Test | Expected result | Evidence |
|---|---|---|---|---|---|
| AM-38 | Duplicate request (ARD-8) | Runtime + DB | E: `runtime/execa/execa_test.go:126`; P: PH2-01/PH2-02, PH4-09 | Same recorded outcome; one effect; identical payload replays | Test log |
| AM-39 | Same key, different payload (ARD-8) | Runtime + DB | P: PH2-02 (`TestAuthorizeAttemptPayloadConflict`), PH4-09 | Explicit conflict; no state change; no provider call | Test log |
| AM-40 | Concurrent mutation (ARD-8, ARD-10) | DB fences | E: `kernel/kerneltest/fences.go`; P: PH4-09 | One winner; loser fenced | Race log |
| AM-41 | Stale revision (ARD-10) | Runtime + DB | E: `kernel/kerneltest/fences.go:46–179`; P: PH4-09 | Rejected | Test log |
| AM-42 | Batch resume with wrong item (ARD-8) | Runtime | E: `kernel/minirun/batch_test.go:437` | Resume keyed to items digest | Test log |
| AM-43 | Signal identity conflict (ARD-8, ARD-9) | Runtime | E: `runtime/execb/signals_test.go:468` | Same value converges; different value conflicts | Test log |

### K. Durability, unknown outcomes, recovery, replay, versions

| ID | Threat / invariant | Enforcement layer | Test | Expected result | Evidence |
|---|---|---|---|---|---|
| AM-44 | Duplicate signal / double effect (ARD-9) | Runtime + DB | E: `runtime/execb/signals_test.go` | No double business effect | Test log |
| AM-45 | Reordered signal (ARD-9) | Runtime + DB | P: PH4-10 | Correct final state | Test log |
| AM-46 | Worker restart (ARD-9) | Runtime + DB | E: `t1/durable/recovery_test.go` | Resumes and converges | Test log (DSN-gated) |
| AM-47 | Interrupted execution (ARD-9) | Runtime + DB | E: `t1/durable/recovery_test.go` | No duplicate business write; pointer advances | Test log (DSN-gated) |
| AM-48 | Timeout with unknown outcome (ARD-9) | Runtime | E: `runtime/fx/fx_test.go:256,276` | Held/reconciled; never blind-retried | Test log |
| AM-49 | Reconciliation by identity (ARD-9) | Runtime | E: fx/kernel reconcile tests; P: PH4-10 | Resolved with evidence or held | Test log |
| AM-50 | Authoritative readback (ARD-9) | Runtime | E: `kernel/kerneltest/lifecycle.go:837–919`; P: PH4-10 | Recorded response replayed, schema-checked | Test log |
| AM-51 | Workflow/capability version mismatch (ARD-10) | Runtime | E: `t1/durable` version tests; P: PH2-08 | HELD; no silent execution | Test log |
| AM-52 | Class D replay/recovery (ARD-9, ARD-10) | Runtime | E: `t1/durable/recovery_test.go` | Completed steps never re-execute | Test log (DSN-gated) |

### L. Evidence integrity, sanitization and governance

| ID | Threat / invariant | Enforcement layer | Test | Expected result | Evidence |
|---|---|---|---|---|---|
| AM-53 | Receipt rewrite / audit tamper (ARD-12) | DB + runtime | E: kernel receipts/audit tests; P: PH4-11 | Tamper detected | Test log |
| AM-54 | Evidence cannot reconstruct an operation (ARD-12) | Runtime | P: PH4-01, PH4-03 | Full correlation: operation → decision → approval → effect → revision → readback | Golden report |
| AM-55 | Evidence leaks forbidden data (ARD-12) | Runtime | P: PH4-02, PH4-11 | No secret/credential/private context/PII category present | Scan log |
| AM-56 | Unapproved frozen-layer edit (governance) | Release gate | P: PH4-13 | Diff under `kernel/`/`t1/` fails the gate | Gate log |
| AM-57 | Verification requires owner raw CLI (governance) | Workflow | E: Taskfiles | Every row runs through a Taskfile target | `task --list` + logs |

## 2. Coverage map against `prompt.md` §4J

| Required acceptance area | Rows |
|---|---|
| API v3 capability contract correctness and version compatibility | AM-01..AM-06 |
| Human and agent paths invoke the same business operation | AM-07..AM-09 |
| Direct DB access and unauthorized package dependency rejection | AM-10..AM-12 |
| Missing, forged or caller-supplied identity | AM-13..AM-15, AM-17 |
| Cross-tenant access | AM-16 |
| Least-privilege grants and revoked/expired grants | AM-18, AM-19 |
| Read-only capability attempting a write | AM-20 |
| Effect classification manipulation | AM-21, AM-22 |
| Approval by the wrong principal | AM-23 |
| Approval against a changed payload or revision | AM-24, AM-25 |
| Prompt injection and malicious peer/tool output | AM-29..AM-31 |
| Excessive agent fan-out and budget exhaustion | AM-32..AM-34 |
| Credential and private-context leakage | AM-35..AM-37 |
| Duplicate requests and same-key/different-payload rejection | AM-38, AM-39 |
| Concurrent mutation and stale revisions | AM-40, AM-41 |
| Duplicate and reordered signals | AM-43..AM-45 |
| Worker restart and interrupted execution | AM-46, AM-47 |
| Timeout with unknown outcome | AM-48 |
| Reconciliation and authoritative readback | AM-49, AM-50 |
| Workflow/capability version mismatch | AM-51 |
| Replay and recovery of Class D work | AM-52 |
| Sanitized trace and evidence integrity | AM-53..AM-55 |

## 3. Rows that cannot be fully automated (with justification)

1. **Human WebAuthn approval presence** (owner ceremony): the cryptographic presence proof needs a human authenticator. Automatable portion: digest binding, wrong-principal rejection, replay rejection, and apply-time revalidation (AM-23..AM-28); the physical ceremony is owner-terminal and recorded manually.
2. **Live Neon/owner-held environment legs** (AM-46, AM-47, AM-52 and DB rows): they need an owner-held Neon branch and DSN. The Docker PG18 lane proves behavior first; the narrow Neon lane repeats it. Without a DSN the row is `SKIP`, not pass.
3. **Prompt-injection semantics** (AM-29, AM-30): no test can prove a model will never be manipulated. The tests assert the *authority boundary*: injected claims never become tenant identity, authorization, effect class or approval. Model-output quality remains a residual risk documented in the plan.
4. **“Minimal” projection judgment** (AM-36, AM-37): tests prove the declared projection is enforced and undeclared fields are blocked; whether the declared projection is minimal remains an Owner/security review decision recorded on the contract.

## 4. Release acceptance

- Every row is green, or explicitly `SKIP` with an owner-held environment reason, or justified in §3.
- `task release:gates:hermetic` is green including `admit:check` and contract digest verification.
- The Docker PG18 lane is green for all DB-backed rows that changed; the narrow Neon lane proves DB-specific changes.
- No unapproved diff under `kernel/`, `t1/` or the v3 contract text.
- The evidence pack is complete and honestly labelled (pass / fail / inconclusive / skip).

## 5. Gate 1 remediation rows (G1R)

These rows close the 15 adversarial-review findings. None is `VERIFIED` until the independent re-reviewer executes the test.

| Finding | Acceptance test | Expected result | Evidence requirement |
|---|---|---|---|
| G1R-F01 | `TestCapabilityLoadResolvesShapes/RespectsBuildTags/RejectsDuplicateConflict`, `TestAgentConsistencyAgainstRuntimeDump` + `TestAgentConsistencyDump` | Literal, dot import, zero+assign, duplicate, build tags: AST equals real `DeclaredCapabilities()`; helper-built: named rejection | Hermetic AST log; Docker PG18 `scripts/admit/consistency.sh` log |
| G1R-F02 | `TestVerifyRequiresProfileForClassA`, `TestResolveRuntimeProfile`, `TestCheckExEnforcesPresentRuntimeProfile` | Class A without profile FAILS; valid profile passes; workspace profile wins; ambiguity refused | Test log + `dev:admit:check` negative step |
| G1R-F03 | `TestContractProviderMapping` | All three real idempotency modes map correctly; no nonexistent SDK symbol in fixtures | Test log |
| G1R-F04 | `TestContractProviderMapping` | Read-only: no revision/readback; mutating: approval none, no class, limits carried as budget | Test log |
| G1R-F05 | `TestCapabilityLoadAppliesRuntimeValidator` | `Limits{}`, constant kind, missing kind, read-only+effect idempotency each produce the named rule | Test log; parity with runtime wrapper |
| G1R-F06 | `TestCapabilityDigestAttestsContent` | Add/change capability changes digest; capable declaration without digest rejected with migration message | Test log |
| G1R-F07 | `TestAgentContractRejectsGhostReferences`, `TestSkillsDirectoryNameIdentity` | Ghost cap/validator rejected; duplicate and directory/name mismatch rejected | Test log |
| G1R-F08 | `TestRuntimeProfileSchemaMatchesSDK`, `TestCheckRuntimePolicyRejectsUnknownField` | Field sets/tags/types equal; unknown policy field rejected; version 1.1.0 pinned | Test log |
| G1R-F09 | `scripts/admit/check.sh` | Double emit identical; golden matches; empty profile fails; affected packages run | Script log |
| G1R-F10 | `TestSupportedClasses` | One authority; both surfaces consume it; no leaked slice | Test log |
| G1R-F11 | `TestDeclaredCapabilitiesOnlyInAllowlistedFiles` | Any non-allowlisted reference in the repository fails | Test log |
| G1R-F12 | `TestAgentContractValidateRejects` (14 cases) | Unpinned version, non-v3 API, missing class, duplicate skill/validator all rejected | Test log |
| G1R-F13 | `TestContractVerifyTamperAndStale` | Sidecar digest verifies; tamper fails; stale vs current declarations fails | Test log |
| G1R-F14 | Tracker review | Every DONE row links existing evidence; no contradiction | `todo.md` inspection |
| G1R-F15 | `TestContractOperationMappingByClass` | Query read/none; Command write/keyed/expected/recorded; class D fenced/flow | Test log |
| G1R-N01 | `TestCapabilityLoadRejectsNestedModuleDeclarations`, `TestCapabilityLoadRejectsBuildExcludedDeclarations`; real `miniapps/mom-n-pop` | Nested-module or build-excluded declaration yields a blocking `v3/capability-unresolved` finding, never a silent omission | Hermetic test log + real-workspace CLI log |
| G1R-N02 | `task policy:check` | Exit 0 with the policy unchanged; inventory and replace record updated | Task log |
| G1R-N03 | `TestLiveDeployBindingRequiresClassAProfile` | Class A deploy binding without an effective profile is refused | Test log |
| G1R-N04 | `TestResolvedToSDKCoversEverySDKField` + PG18 comparison with schema IDs | Every SDK declaration field is projected or explicitly classified; schema IDs compare equal | Test log + PG18 PASS |
| G1R-N05 | `scripts/admit/consistency.sh` without DSN | Exit 3 (not 0); explicit `ADMIT_CONSISTENCY_ALLOW_SKIP=1` opts into 0 | Command log |
| G1R-N06 | `TestCapabilityLoadRejectsBuildExcludedDeclarations` | Build-excluded declaration is rejected, never omitted; `VerifyRequest.Tags` selects the build context | Test log |
