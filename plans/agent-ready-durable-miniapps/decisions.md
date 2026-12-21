# Decisions — Agent-Ready and Durable Miniapps

- **Assignment:** planning-only, base commit `87aa301ff2df49338a4fdb3648992487bd4919f5`
- **Worktree:** `/home/chaschel/Documents/go/worktrees/studio-agent-ready-planning`
- **Branch:** `planning/agent-ready-durable-miniapps`
- **Status legend:** DECIDED (owner-established), APPROVED (owner-approved with conditions), RECOMMENDED (needs owner approval), OPEN (blocking specific tasks), REJECTED (recorded alternative).

## 1. Owner-established decisions

| ID | Decision | Status |
|---|---|---|
| OD-1 | Base the planning branch on `87aa301` from `distance/a29-miniapps-pin`, not stale `main` (`9278e64`). | DECIDED |
| OD-2 | Use worktree `/home/chaschel/Documents/go/worktrees/studio-agent-ready-planning` and branch `planning/agent-ready-durable-miniapps`. | DECIDED |
| OD-3 | Leave the five deliverables uncommitted in the separate worktree; no push or merge. | DECIDED |
| OD-4 | Planning-only: no framework code, schemas, runtime behavior, deployment or existing plans changed. | DECIDED |
| OD-5 | Preserve the established architecture: Role 2a/2b, API v3 as the business boundary, `fx`, grants, typed capabilities, durable effects, Classes A–D, PG18/Neon/Fly, Taskfile-first zero-CLI workflow. | DECIDED |
| OD-6 | Pin Agentic Web to `cognizant-ai-labs/agentic-web` @ `588a6b150af31d513a3a8df1be2349d51eabeb58` (verified against GitHub; local tree matches). | DECIDED |

## 2. Approved recommendations and conditions

All six recommendations below were **APPROVED by the Owner on 2026-12-20** with these conditions:

- **R-1/R-2:** proceed with the generated contract in `admit/` and AST/runtime consistency verification; the runtime accessor must cover all applicable API v3 classes A–D.
- **R-3:** proceed with payload-bound identity at the runtime layer; do not modify frozen kernel semantics unless implementation evidence proves it unavoidable.
- **R-4:** consequential Class A approvals must reuse the existing approval authority and invariants; no parallel approval engine; fall back to Class D if a shared Class A mechanism cannot be established safely.
- **R-5:** proceed with adapter and `fx` budget enforcement using existing budget infrastructure.
- **R-6:** broker integration stays conditional; never expose raw provider credentials to browser agents, Role 2a, or Sprite files/environment.
- **F-1/F-2** (section 3): implement and test the non-frozen runtime safeguards first; no `t1/` or kernel modification without a separate ADR-0010 Owner decision.
- **Role boundaries:** ground Role 2a/2b package ownership rules against actual code and existing plans before making them mandatory admission checks (tracked as PH0-04).
### R-1 · Capability-contract emitter location

**Recommendation:** define the contract schema and builders in a new `admit/agentcontract.go`, and emit it from a new verb in the existing `cmd/studio/contract.go` (which already owns derived-contract output), with digest verification through `cmd/studio/toolkit.go`.

**Rationale:** `admit` already owns `DerivedContract`, `Digest` and the admission authority; the CLI is the composition root that may import `mcp`, `tools`, `spec` and `skills` without creating package cycles. This reuses both existing mechanisms.

**Alternatives:** a new top-level `contractgen/` package (more surface, same function); toolkit-only emission (mixes the validator manifest with the capability description); `mcp/`-only (wrong scope: it would exclude Miniapp operations and provider capabilities).

**Impact:** PH1-01..PH1-06.

### R-2 · Capability declaration extraction

**Recommendation:** extend `admit.parseV3Spec` to capture declaration literals **and** add a read-only runtime accessor with a consistency test.

**Rationale:** static admission needs the values at check time; the runtime accessor proves the AST view cannot drift from the validated runtime declarations. Each alone is weaker: AST-only can drift, runtime-only is not available to admission.

**Alternatives:** runtime-only dump (not static); AST-only (drift risk); no extraction (contract lacks idempotency/limit metadata).

**Impact:** PH1-02, PH1-03.

### R-3 · Payload-bound effect identity

**Recommendation:** bind the canonical request digest into the K6 namespace/key at the runtime layer (`runtime/internal/ids`, `runtime/fx`, `runtime/execa`), with a versioned namespace for compatibility. Escalate F-3 only if this cannot be done without changing kernel K6 semantics.

**Rationale:** a different request at the same Effect site currently replays the first outcome, which violates ARD-8. The kernel is frozen (ADR-0010), so the runtime layer is the correct first attempt; a kernel change is the fallback, not the first resort.

**Alternatives:** kernel K6 change immediately (frozen escalation); accept the residual (rejected: silent wrong outcome); journal-only payload digest (frozen and does not fix key collision).

**Impact:** PH2-01, PH2-02, PH2-10.

### R-4 · Class A consequential approval

**Recommendation:** add an approval-reference precondition to `runtime/execa` command execution, validated inside the business transaction against a durable approval record with the same invariants as Execb Flow approvals (principal, tenant, subject, revision, digest, one-time consume, current grant). Provide it as a reference policy plus migration, not a new engine. Consequential operations that cannot satisfy this are modeled as Class D Flows.

**Rationale:** Flow approvals already implement the required properties; Class A has no approval path today. A browser or MCP confirmation is not authorization.

**Alternatives:** require a Class D wrapper for every consequential operation (safe but conflicts with the instruction not to force everything into Class D); browser/UI confirmation (rejected); no Class A approval (rejected for consequential operations).

**Impact:** PH2-05, PH2-06, PH2-09. If rejected, the fallback is Flow-only.

### R-5 · Budget enforcement location

**Recommendation:** the `orch_budgets` tenant store remains the spend authority; the MCP/agent adapter consumes the agent execution envelope before a turn or tool call; `fx` consumes a per-attempt budget handle passed from the Core. No new budget service.

**Rationale:** client-side limits are untrusted; MCP-only cannot protect provider calls; `fx`-only lacks the tenant aggregate. The two-layer split matches the existing architecture.

**Alternatives:** MCP-only; `fx`-only; a new inference/budget platform (rejected).

**Impact:** PH3-06, PH3-07, PH3-08.

### R-6 · Broker wiring into `studio serve`

**Recommendation:** wire the existing broker into the serve path in this plan; if the Owner prefers, defer it and record the residual risk explicitly.

**Rationale:** custody is only end-to-end if the server uses it; the library and docs already exist.

**Alternatives:** defer with a recorded residual (acceptable if explicitly decided).

**Impact:** PH3-05.

### RG-1 · Role-scoped admission rules (grounding outcome, PH0-04)

- **Status:** DEFERRED pending an explicit role declaration.
- **Finding:** Role 2a is a deferred product role with no runtime or package marker at the base commit; the only role-boundary document is an untracked Distance-Miniapp artifact; `admit.Manifest` has no role field; the framework's implemented agent actor is the MCP `ClassAgentWorker` principal, not a package.
- **Recommendation:** implement role-independent rules now (v3-only exposure, declared budgets/limits, no shadow authorization); if role-scoped enforcement is wanted, add an explicit role declaration through the framework-growth/ADR process first.
- **Impact:** PH1-08.

## 3. Frozen-layer decisions (ADR-0010 escalation)

These are genuine structural questions under frozen authorities. No implementation starts before an Owner decision; the rest of the plan is not blocked.

### F-1 · Durable step rows can be overwritten by name

- **Evidence:** `t1/durable/pgstore.go:218–228`.
- **Issue:** a later step with the same name can overwrite earlier durable history, weakening replay integrity.
- **Options:** (A) approve a T1 fix through the frozen-authority process; (B) keep T1 frozen and add a `runtime/execb`/`flowtranslate` pre-check that rejects duplicate step names in a definition; (C) accept and document the residual.
- **Recommendation:** B first; A only if B cannot close the risk.
- **Status:** DECIDED (Option B): runtime duplicate-name guard; `t1/` stays frozen.

### F-2 · Version adoption does not detect step reordering

- **Evidence:** `t1/durable/runtime.go:657–659`.
- **Issue:** `AdoptVersion` may re-point a running workflow to a reordered definition, so replay could bind results to the wrong steps.
- **Options:** (A) approve a T1 compatibility gate; (B) store a step-order fingerprint at start in the runtime/execb layer and refuse adoption (HELD) when it differs; (C) accept and document.
- **Recommendation:** B (non-frozen) before A.
- **Status:** DECIDED (Option B): runtime step-order guard; `t1/` stays frozen.

### F-3 · Kernel payload binding (only if R-3 cannot be done at the runtime layer)

- **Evidence:** `kernel/idempotency/idempotency.go:38–42`, `kernel/minirun/effect.go:54–56`.
- **Issue:** K6 identity has no payload digest.
- **Options:** escalate a kernel K6 change with the R-3 evidence; or accept a documented residual if the runtime approach cannot close it.
- **Recommendation:** decide only after PH2-02 evidence.
- **Status:** NOT TRIGGERED: runtime-layer payload binding succeeded; no kernel change.

## 4. Genuine structural blockers

- None for the assignment as a whole. Phase 1 can start immediately.
- F-1 blocks PH2-07, F-2 blocks PH2-08, and R-4 blocks PH2-06. If R-4 is rejected, the fallback is to model consequential Class A operations as Class D Flows using existing approvals.

## 5. Alternatives considered and rejected

| Alternative | Why rejected |
|---|---|
| A second capability registry or manifest | Violates the single-boundary rule and creates an authority that can drift from API v3. |
| Treating a capability manifest as authorization | A description is not a grant; the Core must authorize every call. |
| Browser consent/confirmation as approval | Not durable, not principal-bound, not payload-bound, not Core-enforced. |
| Agent-supplied tenant or principal identity | A model or peer cannot establish who it represents. |
| Copying `sly_data` browser private-context handling | Wrong trust model for Miniapp business state; replace with server-enforced projections. |
| A new workflow engine, scheduler, dispatcher or effect engine | Studio already has `t1/durable` + River + Execb + `fx`. |
| Forcing every operation into Class D | The class must follow business/execution requirements. |
| A new inference platform or orchestration layer | Out of scope; budgets can use existing `orch_budgets`/limits. |
| Direct database access in Role 2a | Breaks the role boundary and business authority. |
| Kernel change as the first resort | ADR-0010 requires a demonstrated irreducible gap and Owner approval. |
| A parallel approval framework | Reuse Execb approvals and the approval ceremony. |
| Treating Agentic Web conformance as sufficient security | It validates the page, not business authorization; its own spec warns schema/consent do not establish trust. |
| Hosting an MCP/control plane for interoperability | Out of scope; MCP is an adapter, not a new authority. |

## 6. Decision log

| ID | Topic | Status | Resolution / location |
|---|---|---|---|
| OD-1 | Base commit | DECIDED | `87aa301…` |
| OD-2 | Worktree/branch | DECIDED | `studio-agent-ready-planning` / `planning/agent-ready-durable-miniapps` |
| OD-3 | Deliverables | DECIDED | Uncommitted in the worktree |
| OD-4 | Planning-only | DECIDED | No implementation |
| OD-5 | Architecture preserved | DECIDED | Role model, API v3, `fx`, grants, classes, substrate |
| OD-6 | Agentic Web pin | DECIDED | `588a6b15…` |
| R-1 | Contract emitter | APPROVED | `admit/agentcontract.go` + `cmd/studio/contract.go` |
| R-2 | Declaration extraction | APPROVED | AST + runtime accessor cross-check |
| R-3 | Payload-bound identity | APPROVED | Runtime-layer digest in K6 namespace; F-3 only if needed |
| R-4 | Class A approval | APPROVED | In-tx approval reference; Flow fallback |
| R-5 | Budget enforcement | APPROVED | Adapter + `fx` handle over `orch_budgets` |
| R-6 | Broker wiring | APPROVED | Wire into serve (or recorded deferral) |
| F-1 | Durable step overwrite | DECIDED (B) | Runtime rejects duplicate step names; `t1/` frozen |
| F-2 | Adoption reorder | DECIDED (B) | Runtime step-order fingerprint; reordered adoption HELD; `t1/` frozen |
| F-3 | Kernel payload binding | NOT TRIGGERED | Payload binding achieved at the existing `fx` authorization boundary; no K6/kernel change authorized or required |
| R-7 | Type loader + internal SDK dependency | APPROVED | 2026-12-20: `x/tools/go/packages`, root→`sdk` replace, canonical validator in SDK, runtime thin wrapper, admission same rules; module graph verified acyclic |
| R-8 | Versioned contract digest migration | APPROVED | 2026-12-20: versioned digest attests all capabilities + other content; capabilities in `--emit-derived`; old formats migrated or rejected with an actionable error, never silently accepted |
| R-9 | Runtime-profile source | APPROVED | 2026-12-20: Miniapp workspace `sdk/policy/profile.json` canonical; explicit deployment default allowed and recorded with source/digest; Miniapp profile wins; no implicit permissive fallback; Class A fails closed without either |

## Phase 4 closeout decisions (Owner, 2026-12-21)

| ID | Decision | Disposition |
|---|---|---|
| PH4-D1 | `execb.Load` READ ONLY backstop | **APPROVED.** The Load handler runs in a READ ONLY transaction; the step marker is written afterwards in its own transaction (a crash between them only re-runs a read-only load). Regression: `TestLoadTxRefusesWrite`. |
| PH4-D2 | Class D apply-time grant recheck | **APPROVED (recheck at application time).** The applying Tx re-reads the grant through the existing `fx.GrantStore.CheckTx` authority with the approval's declared permission; a failed recheck voids the approval and applies nothing. No second policy mechanism. Regression: `TestApprovalGrantRecheckedAtApply`. |
| PH4-D3 | Grant expiry at `fx` | **KEEP AT THE DECISION LAYER.** `miniapp_effect_grants` has no expiry field and none will be invented. Canonical expiry evidence: `grants/grant_test.go` `TestGrantExpiryDB` and `server/plan_test.go` `TestSubmitPlanGrantStates`; `fx` enforces revocation. |

Recorded also in `todo.md` §15/§16 and `phase4-evidence-index.md`.
