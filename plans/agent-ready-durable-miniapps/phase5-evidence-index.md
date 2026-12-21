# Phase 5 Evidence Index and Residual Register

- Branch: `integration/agent-ready-phase5` (remote tip pushed: `290bdcf`; later commits are local pending owner push authorization)
- Baseline: `origin/main` `aa4ff613`
- Checkpoint (immutable): `backup/agent-ready-durable-miniapps` `1e7a8032`
- Commits: `3d8ff40` integration, `a5df124` review remediation, `f2f1d27` re-pin,
  `9b44b90` retry-test fix, `71207c1` docs, `290bdcf` verifier gaps,
  `9982291` PH5-03, `6abbfbc` PH5-04
- Date: 2026-12-21

## 1. Evidence artifacts

| Artifact | Location |
|---|---|
| Hermetic release gate (15 gates) | final: `plans/evidence/agent-ready-durable-miniapps/gates-20261221T141611Z.log` (fmt, vet, build, unit-root, race-kernel, race-t1, runtime-unit, receipts, policy, scripts, admit, admit-check, catalogue-lock, frozen-diff, deploy) |
| Runtime module, Docker PG18, -race | `ph5-integration-runtime-db-v4.log` (final tree; supersedes v3) |
| Root database lane, Docker PG18 | `localgate-20261221T122609Z-p1678941` (282 pass / 0 fail / 3 owner-only skips) |
| Consolidated Phase 5 review | subagent report recorded in `todo.md` §17 |
| Focused remediation verification | subagent report recorded in `todo.md` §17 |
| PH5-04 external-agent demonstration | `ph5-04-external-agent-v1.log` |
| Integration report | `phase5-integration-report.md` |

## 2. PH5 dispositions

| ID | Disposition | Evidence |
|---|---|---|
| PH5-01 | FIXED-PENDING-REVIEW | `docs/architecture/framework-interoperability-v1.md`; contract emit/verify/check tests |
| PH5-02 | FIXED-PENDING-REVIEW | `docs/architecture/agent-ready-durable-miniapp-standard-v1.md` |
| PH5-03 | FIXED-PENDING-REVIEW | `policy.NewSkillCatalog`; contract emits 14 real skills; commit `9982291` |
| PH5-04 | FIXED-PENDING-REVIEW | Fresh-subagent Miniapp: 8 tests PASS, contract MATCH, admission ADMITTED; `ph5-04-external-agent-v1.log` |

## 3. Residual register

| ID | Residual | Sev | Impact / rationale | Owner decision |
|---|---|---|---|---|
| R-1 | No production host binds `fx.Budgets` | High for activation | Enforcement exists and the ratchet guards new hosts, but production budget enforcement is not demonstrated. | Before ARD-11 production activation |
| R-2 | Retained reservations after crash/unknown need operator reconciliation | Medium | No settle/release CLI; holds are conservative, never overspend. | Follow-up |
| R-3 | Kernel audit has no hash chain | Medium | Coordinated multi-row rewrite is undetectable; unilateral tampering IS detected. | Frozen-layer decision |
| R-4 | Class A approval not host-activated | Medium | Implemented and tested; no in-repo host enables it. | Deployment decision |
| R-5 | Broker integration deferred (R-6) | Medium | Recorded in `broker-deferral.md`. | Existing decision |
| R-6 | RG-1 package-level role admission deferred | Medium | Workflow role/target declarations DO exist and are matrix-enforced (`admit/roletarget.go`); the remaining gap is a package-level Role 2a/2b declaration for agent-exposed business code. | Re-grounded; existing decision |
| R-7 | Grant expiry is decision-layer only | Low | `fx` has no expiry column; revocation is enforced. | Recorded |
| R-8 | Effect correlation is namespace-only without the deployed source | Low | Effect ids are one-way hashes; the record labels it. | Recorded |
| R-9 | Unmetered provider cost unobservable | Low | Same limit as main; unmetered sends settle at 0. | Recorded |
| R-10 | AM-34 fan-out/recursion runtime refusal deferred | Medium | The `orch_budgets` envelope was retired with the control plane; no runtime envelope exists on the integrated tree, so the refusal is not enforced. | Scope decision |
| R-11 | AM-45 reordered-signal test open | Low | Feasible at execb level without touching `t1/`. | Follow-up |
| R-12 | AM-57 Taskfile-first evidence partial | Low | Lanes exist and run; dry-run covers discovery. | Follow-up |
| R-13 | P4-11 operator audit best-effort for River cancel/redrive | Low | Loud stderr; job state is the mutation record; kernel/T1 audit is atomic. | Accepted residual |
| R-14 | `Call.Actor` vs `Perm.Subject` coherence is a host contract | Low | Both are host-supplied; no caller control. | Follow-up |
| R-15 | Live Neon/durable legs SKIP | Info | Owner-held branch required; never claimed as PASS. | Owner terminal |
| R-16 | Bidi/DEL safety is the client renderer's responsibility | Low | The runtime report strips non-printable runes; decoded JSON printing is outside it. | Recorded |
| R-17 | MCP turn correlation absent | Info | The MCP surface is retired. | N/A |
| R-18 | Studio hash-chained audit retired | Medium | Dropped with `store/` on main; `receipts/` verifier covers kernel receipts. | Recorded |

## 4. Not tested / blocked

- Third-party vendor model conformance (PH5-04 used a fresh subagent of the same vendor).
- Role 2a agent-loop demonstration (PH5-04 built a Role 2b Class A Miniapp).
- Live hosted Neon legs (owner-held).
- Production budget enforcement (R-1).
