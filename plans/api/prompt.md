Use this prompt with your coding agent. It directs the agent to produce a complete, repository-grounded implementation plan for **API v3 (AP1)**, while treating the existing Class A work and proposed V2P3-01 Class B slice as implementation to reconcile—not duplicate.

# Task: Write the Miniapp Application API v3 (AP1) Implementation Plan

You are the senior software architect responsible for implementing the attached **Miniapp Application API — Consolidated Interface v3** specification in the existing Miniapp Studio repository.

Your assignment is to produce a rigorous, repository-grounded implementation plan. **This is a planning-only task. Do not implement the API, modify source code, or begin implementation.**

## 1. Authoritative inputs

Read and reconcile these materials before writing the plan:

1. The complete `Miniapp Application API — Consolidated Interface v3` specification (the attached document). This is the authoritative target contract. It supersedes `interface_consolidated.md` and `interface_consolidated_v2.md`.
2. `AGENTS.md`, `AGENTS_TODO.md`, and `AGENTS_ZERO_CLI.md`.
3. The existing API v3 materials under `plans/api/`, including the contract, §0–3, §20, §24, and both approval reviews.
4. The frozen architecture and implementation baseline: `plan2.md`, `vision2.2.md`, the canonical `todo.md`, relevant ADRs, Kernel K1–K8 contracts, T1 contracts, and existing implementation plans.
5. Existing implementation, tests, evidence, and reports for Class A, Class B, the Mom n Pop miniapp, admission, effect execution, `minirun`, River, and the PostgreSQL-native Class D path.
6. Existing security and secrets policies, including the control-plane/execution-plane separation and trusted credential custody.

Do not rely on filenames or status reports alone. Inspect the actual code, tests, ADRs, schemas, interfaces, and evidence. Identify the authoritative in-repository copy of the v3 specification. If it differs materially from the supplied v3 document, record the discrepancy rather than silently reconciling or editing the contract.

## 2. Current implementation context to verify

The following is the reported state at the beginning of this assignment. Treat it as a starting lead, not proof; verify it against the repository and existing evidence.

- V2P2-07 Class A golden proof is complete. The full Studio loop was proven on a real Class A app with sandbox execution, app-role RLS isolation, byte-determinism, and vendor-drift coverage.
- The associated P2 boundary report claims all four v2.2 §15 exit criteria proven, with a full gate result of 1031/0.
- V2P3-01A Mom n Pop Class A demonstration exists under `miniapps/mom-n-pop/`. Its `estimate.create`, `estimate.get`, and `lead.search` slice reportedly passes the full loop under an A-only plan.
- V2P3-01 Class B has been investigated but is not yet implemented. The proposed design is a `v3-Job → DoEffect` shim over existing K5/K6/K8 authorities, with a single-effect-site initial scope.
- Multi-site B/C step journaling is explicitly deferred to SG-1.
- The proposed Miniapp-side runtime follows the existing `require + replace` pattern.

Verify precisely what is implemented, what is only designed, what is tested, what is proven, and what remains unproven. Do not re-implement or duplicate proven work.

In particular, distinguish a narrow Class B effect demonstration from full API v3 Class B conformance. Do not describe the latter as complete without the required StepID, recorded-result, atomic Tx, and re-entry guarantees.

## 3. Architectural invariants — non-negotiable

The plan must preserve the following boundaries.

### Existing authorities

- No new Kernel primitive and no K1–K8 contract changes.
- No T1 catalogue expansion.
- No second effect ledger, scheduler, lease authority, idempotency authority, workflow engine, continuation/outbox authority, or cursor store.
- Existing K5–K8 and `minirun` remain the applicable effect/replay authorities.
- River remains delivery infrastructure for applicable Job work. It is not effect-safety authority.
- `minirun.RunBatch` and `CursorStore` remain the Batch cursor authorities.
- Class D remains on the existing PostgreSQL-native durable execution path.
- `Start` and `Deliver` must use existing transaction/continuation authority.
- Credentials remain engine-resolved and tenant-bound.

A facade, wrapper, method name, or interface cannot claim a guarantee the underlying authority cannot prove.

### Product and architectural boundaries

- Preserve the three-plane architecture: Studio control/authority plane, replaceable user-owned agent plane, and independent Miniapp runtime/data plane.
- Studio remains domain-agnostic. Business entities, schemas, calculations, workflows, and business approvals belong to each Miniapp.
- Preserve the principle **Maximal Engine, Minimal Application API**.
- Do not introduce Mom n Pop-specific business structures into Studio Core. Mom n Pop is a consumer/reference application and proof fixture.
- The coding agent remains user-owned. Studio does not invoke, schedule, choose, or supervise the coding agent.
- MCP remains the primary agent-to-Studio interface. CLI remains convenience for setup, status, diagnostics, and administration.
- Go types and static analysis are not a sandbox. Preserve the existing RLS, restricted-role, trusted-tenant, credential-custody, and execution-isolation boundaries.

Do not weaken any of these boundaries to make implementation easier.

## 4. Required contract-to-code investigation

Build a complete traceability map across the entire v3 document, Sections 0–27. Do not limit the investigation to the sections previously read.

At minimum, cover:

- Four execution classes and five registration forms.
- Registration validation and admission.
- Logical identity, canonical encoding, LogicalKey, EffectID, StepID, and input fingerprints.
- Typed contexts, determinism, `Load`, `Tx`, `Effect`, `Wait`, and `Sleep`.
- Class B Job re-entry and retry semantics.
- Class C source, record, cursor, tenant binding, and per-item re-entry.
- Class D replay, version pinning, signals, approvals, timers, crash recovery, and cancellation.
- Transaction-bound `Start` and `Deliver`.
- Capability declarations, `Uses`, provider adapters, effect outcomes, reconciliation, and credential custody.
- HTTP, schedule, webhook, operator, and redrive ingress.
- Authorization, revocation, trusted tenant/principal resolution, and mutation boundaries.
- Derived contracts, compatibility checks, fingerprints, contract diffs, and in-flight work disposition.
- Operator operations: `Explain`, `ListHeld`, `Resolve`, `Redrive`, `Cancel`, `ContractCheck`, and `ContractDiff`.
- Error/outcome model and held/UNKNOWN states.
- Security and admission checks.
- Every mandatory conformance and adversarial test in §20.
- Maximal-engine acceptance responsibilities, out-of-API responsibilities, tradeoffs, architecture gates, and final design rules.

For each requirement or coherent requirement group, record:

1. The exact v3 section/subsection.
2. The normative behavior required.
3. The current implementation location and relevant interfaces.
4. Current status: `PROVEN`, `IMPLEMENTED-UNPROVEN`, `PARTIAL`, `NOT-IMPLEMENTED`, `BLOCKED`, or `NOT-APPLICABLE`.
5. The existing authority that must provide the guarantee.
6. The precise gap, if any.
7. The proposed implementation location and smallest durable change.
8. Required tests and evidence.
9. Dependencies and architecture/owner gates.
10. The implementation phase that will close it.

Do not mark a requirement proven merely because an interface, test helper, mock, or illustrative API signature exists.

## 5. Explicit treatment of the three architecture gates

The plan must treat these as real gates, not documentation formalities.

### SG-1 — Step-result authority

Determine how stable StepID and recorded step results for B/C, and the related durable site history for D, can be represented using existing approved authorities.

Investigate the proposed K6-composed per-step claim/result in the canonical `kernel/pgstore` path. Prove or disprove its suitability by examining actual interfaces and transaction behavior.

The design must account for:

- Stable identity across re-entry and redrive.
- Recorded result persistence and serialization.
- Atomic completion semantics.
- Fencing and concurrent ownership.
- No duplicate completed Tx business write.
- Ambiguous commit reconciliation.
- Effect result replay and existing K7 retry/reconciliation behavior.

If the required semantics cannot be proven within the frozen authorities, stop and identify the exact architecture decision required. Do not introduce a new journal, independent table authority, parallel claim mechanism, Kernel primitive, or T1 package.

### OD-1 — Class D replay history

Identify the actual replay host/history mechanism in the existing PostgreSQL-native Class D path. Determine whether it can preserve site order, schemas, replay version, and divergence/failure state.

Require a named ADR/design decision and proof against actual T1/Kernel interfaces before Class D facade implementation.

### OD-2 — Durable transaction participation

Determine whether the actual durable store/engine path can commit the business mutation and durable step completion marker atomically in one PostgreSQL transaction.

Do not assume that transaction participation exists because a wrapper exposes a transaction callback. Investigate actual transaction ownership, connection/transaction sharing, commit ambiguity, and recovery behavior.

Require a named ADR/design decision and proof against actual T1/Kernel interfaces before Class D facade implementation.

For SG-1, OD-1, and OD-2, distinguish:

- Investigation and evidence that can be completed by the agent.
- Requirement ADR/design drafts the agent can prepare.
- Owner ratification that the agent cannot impersonate.
- Technical implementation/proofs that must wait for the required ratification.

Preserve the existing rule: draft the requirement decisions from the frozen contracts; owner ratification precedes the corresponding gated proof implementation. Do not invent new requirements or change frozen contracts.

## 6. Implementation sequencing

Derive a dependency-ordered roadmap from the specification's §25 ordering and the actual repository state.

The roadmap must account for:

1. **Baseline reconciliation:** establish what is already complete and what can be reused.
2. **Class A:** close only genuine remaining gaps. Preserve the existing full-loop proof and Mom n Pop A-only implementation; do not rebuild them.
3. **Class B:** reconcile the existing V2P3-01 proposal with the complete v3 Job contract. Separate a narrow initial `Job → Effect` vertical slice from full multi-site Class B conformance. Make the SG-1 dependency explicit.
4. **Class C:** build on the approved `minirun`/`CursorStore` authority and prove per-record identity, source stability, cursor advancement, and re-entry. Respect SG-1.
5. **Class D:** proceed only when SG-1, OD-1, and OD-2 are resolved and ratified as required. Reuse the PostgreSQL-native path; do not create another workflow runtime.
6. **Operator surface:** implement it over the same underlying authorities and audit trail, not a parallel control system.
7. **End-to-end acceptance:** demonstrate the complete target contract and its mandatory conformance obligations with real PostgreSQL and the actual authorities.

Do not force these into arbitrary equal-sized phases. Group work by genuine dependency and proof boundaries. Each phase must have concrete deliverables, prerequisites, tests, evidence, exit criteria, and honest status.

The plan must explicitly identify what can proceed without owner input, what is blocked on owner ratification, and what can be prepared while waiting. Do not let owner-pending work become an excuse to stop unrelated agent-owned engineering.

## 7. Testing and proof strategy

Every normative v3 guarantee must have a corresponding verification strategy.

Prioritize real integration/conformance proof over mocked demonstrations. In particular:

- Use the actual PostgreSQL and existing Kernel/T1 authorities for transactional and re-entry guarantees.
- Test across independent process/runtime restarts wherever the contract requires crash recovery.
- Exercise same-key/same-input convergence and same-key/conflicting-input rejection.
- Prove stable EffectID/StepID across retries, redrive, and ownership changes.
- Prove completed Tx writes are not repeated and ambiguous commits are reconciled before re-execution.
- Prove provider UNKNOWN outcomes are reconciled or held, never blindly retried or surfaced as ordinary business results.
- Prove runtime `Uses` enforcement, tenant binding, authorization revocation, and effect-site/capability binding.
- Prove RLS and restricted-role isolation with real application roles.
- Cover signal, approval, expiry, pending delivery, duplicate delivery, and subject-mutation races.
- Cover Batch source identity, cursor advancement, and per-record re-entry.
- Cover Flow site-order divergence, version pinning, timer/signal identity, and process restart.
- Distinguish `PASS`, `FAIL`, `UNPROVEN`, `UNRUN`, `STALE`, and `BLOCKED`. A test that times out before its assertion is `UNPROVEN`, not passing.

Reuse existing test suites and evidence when they remain valid. Do not rerun expensive proven suites simply for ceremony. Rerun only when implementation changes invalidate previous proof or a specific uncovered requirement demands it.

## 8. Required plan deliverable

Write the implementation plan to:

`plans/api/v3_implementation_plan.md`

If that exact file already exists, inspect it and preserve its history; update it only if it is clearly the intended plan. Do not overwrite an unrelated document.

The plan must contain:

1. Executive summary and target outcome.
2. Verified baseline and existing implementation/evidence inventory.
3. Complete v3 requirement traceability matrix.
4. Architecture and authority mapping.
5. Package/module/file-level implementation map grounded in the actual repository.
6. SG-1, OD-1, OD-2 investigation results and explicit decision/ratification gates.
7. Dependency graph and phased implementation roadmap.
8. Detailed work units with prerequisites, deliverables, verification, evidence, and exit criteria.
9. Security, tenant-isolation, credential, and failure-mode analysis.
10. Complete test/conformance matrix mapped to v3 §20.
11. Migration, compatibility, and rollout considerations, with migration/bootstrap remaining under release/runtime tooling.
12. Risks, unresolved questions, and exact owner actions.
13. A final readiness assessment: what is implementable now, what is gated, and what cannot be honestly claimed yet.

Use precise source references, package paths, symbol names, ADR identifiers, existing tracker IDs, and test names wherever available. Do not invent them.

## 9. Repository and execution discipline

- Read and obey all repository agent instructions first.
- Preserve all existing dirty, untracked, and user-owned changes. Inspect Git status before doing anything.
- Never use destructive Git operations such as reset, clean, stash, or checkout to discard work.
- Do not modify `plan2.md`, `vision2.2.md`, API v3, T1, Kernel contracts, or existing ADRs as part of this assignment.
- Do not create a second tracker. Map work to the existing canonical tracker where appropriate; propose necessary additions in the plan only.
- Do not alter secrets, provider credentials, Neon configuration, Fly configuration, owner MCP configuration, or user grants.
- Do not commit, push, merge, tag, release, or deploy.
- Do not implement code, schema migrations, test fixtures, or infrastructure changes.
- Apart from the single implementation-plan document, make no repository modifications.

## 10. Completion report

When the plan is written, report:

- Exact path of the plan.
- Verified current implementation status, with evidence references.
- Which parts of API v3 are already satisfied and reusable.
- What V2P3-01 contributes to AP1 and what it does **not** yet satisfy.
- SG-1, OD-1, and OD-2 findings and owner-ratification requirements.
- Recommended first implementation phase and why.
- Any genuine structural blocker that prevents a sound implementation.
- Confirmation that no source code or other repository files were changed.

Do not request another planning cycle for routine uncertainty. Make the best evidence-based decision, record assumptions explicitly, and escalate only a genuine frozen-contract, authority, security, or owner-approval blocker.

**Success means one coherent, executable implementation plan for the complete API v3 contract—not another redesign, not a duplicate Class A/B implementation, and not a plan that assumes missing guarantees already exist.**

The most important instruction in this prompt is the distinction between the **initial Class B&#x20;**`Job → Effect`**&#x20;slice** and **full Class B v3 conformance**. That prevents the implementation from being mistaken for completion of SG-1 or the broader API.