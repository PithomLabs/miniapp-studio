# Adversarial Review: roadmap8.1 — Structural Blockers and Kernel Freeze

**Target:** [roadmap8.1.md](/home/z/my-project/upload/roadmap8.1.md), reviewed against its baseline [roadmap8.md](/home/z/my-project/upload/roadmap8.md) and the MVP plan ([roadmap8_plan.md](/home/z/my-project/upload/roadmap8_plan.md), unchanged per the v8.1 header). Prior session artifacts: [roadmap8_plan_adv_review.md](/home/z/my-project/download/plans/roadmap8_plan_adv_review.md), [decision_note_plane_boundary.md](/home/z/my-project/download/plans/decision_note_plane_boundary.md).
**Mandate:** identify structural or foundational blockers (not nitpicks); freeze the Miniapp Studio kernel design against bloat.
**Date:** 2026-12-02. Markdown only.

---

## Verdict

**APPROVED — no structural or foundational blockers.** The three-plane split is internally coherent across every section it touches, adds no new machines or components (concepts only — the correct anti-bloat property for a clarification revision), and preserves all authority boundaries, execution classes, and Phase 0–6 gates.

**The kernel is approved as frozen at v0 per the manifest in §4 below**, conditional on the six amendments K1–K6 (§5). Without K1–K3 the "kernel" is a convention rather than a boundary — the exact bloat trajectory this revision is meant to prevent — so they are freeze-blocking for the kernel specifically, though none requires re-architecting.

---

## 1. What v8.1 actually changes (verified section by section)

| Change | Where | Nature |
|---|---|---|
| Three planes + two orchestration loops explicit; data plane = execution environment, not a third orchestrator | §1, §3.5, §17 | Clarification; ratifies the plane-boundary decision note (generation ≠ control) |
| Harness session episodic, replaceable, phase-scoped; owns no durable state | §3.3, §6.4, §7.2 | Clarification; consistent with Class D assignment of all durable waits |
| Harness completion never authoritative; only Studio's deterministic phase validator advances state | §6.4, §8.4 | New governance rule; closes the "concept of done" authority hole |
| Phase-local done vs. workflow done distinguished | §3.5 | New; consistent with §10.1 state machine |
| Miniapp data plane: deterministic Go, no model-driven reasoning loop by default; declared model dependency bounded + untrusted | §2.1.7, §3.4 | New design rule + escape hatch |
| Kernel vs. userland allocation rule (4 rules incl. provider-adapter exclusion, no duplication) | §2.1.10, §3.6 | New |
| Kernel as versioned Go library / platform SDK with guardrails | §3.7 | New |
| Everything else — §4–§5 protocol, §9 deploy/handoff, §10 lifecycle, §11 lessons, §12 decisions, §13 gates, §14 invariants, §15 defaults, §16 no-go | — | Preserved verbatim from v8.0 |

The v8.1 header's preservation claim ("scope, authority boundaries, execution classes, integration constraints, Phase 0–6 gates preserved") checks out: the A–D class table lives in the plan, the plan is declared unchanged, and no v8.1 edit touches a class-relevant mechanism.

## 2. Structural blocker hunt (five probes)

**P1 — Plane-split coherence.** Cross-checked §3.5's owns/does-not-own table against §3.2 and §3.3 must-not lists, §6.1's control-loop independence, §6.4's validator rule, and §7.2's session/sprite separation: no ownership conflicts, no orphaned responsibility. The harness's "one authorized phase at a time" (§3.5) is per task/session and compatible with §7.3's Studio-controlled cross-task concurrency. **Pass.**

**P2 — Done-semantics coherence.** §3.5, §6.4, and §8.4 state the same rule three ways (validators accept evidence; harness cannot self-complete; phase acceptance ≠ approval ≠ merge ≠ release), and §10.1's states (`PLAN_READY`, `PR_OPEN`) already encode phase-local done consistently. **Pass**, with one lifecycle gap surfaced by the probe → K5 (session failure ≠ task failure).

**P3 — Kernel vs. handoff, tenancy, and no-go boundaries.** The kernel's guardrails (§3.7: no provider plugin framework, no business-workflow engine, no absorption of business rules; library wrapper not an authorization boundary; DB policy enforces at runtime) are coherent with §2.2 non-goals and §9.3 handoff. But two of the five *named initial primitives* — "admission/lifecycle integration" and "authoritative audit interfaces" — plausibly imply a **live Studio service dependency for deployed Miniapps**, which §3.7's own declare-or-cut rule and §9.3's responsibility-end both forbid by default. This is the sharpest tension the revision introduces: not an architecture blocker (the guard rule exists), but a **kernel-freeze decision that must be made now** → K2/K3. **Pass with required freeze decisions.**

**P4 — Execution-class and prior-review carry-forward.** All prior review findings (A1–A8) apply unchanged: §11.1's G1–G16/R1–R14 mapping mandate is preserved (still unmet by the plan), §10.2 still flags Attach/hold live verification, §6.2 read-only bridge vs. §3.2/Phase 3.6/5.6 Box publishes still leaves the write path unassigned (A1 remains the largest open item). v8.1 changes none of them. **Carried forward, still open.**

**P5 — New-attack-surface scan.** The kernel introduces one authority-adjacent surface v8.0 lacked: kernel source lives in the same repository the coding agent works in, and the kernel *is* the grant/authorization contract layer. §3.3's must-not list ("change policy, budget, capability allowlists, or its own permissions") does not explicitly name kernel-source modification, and §14's attack classes don't include it. The scope-envelope mechanism (§8.3 allowed paths) can express the prohibition, but the roadmap never says kernel paths are special. Without that carve-out, an agent-approved plan could lawfully edit its own authority boundary — and kernel growth by agent contribution is itself the bloat vector. Not an architecture blocker (mechanism exists; one rule is missing) → K1, the keystone freeze rule.

No probe found a contradiction that breaks the architecture. Verdict stands: no structural or foundational blockers.

## 3. Nits (explicitly not blockers, recorded once)

- §6 numbering is out of order (6.1 → **6.4** → 6.2 → 6.3); renumber in the next revision.
- The `v8.1 source baseline` blob hash (`6a16c40b…`) is unverifiable from this review's input set — carried on trust like the plan's repo-internal citations.
- "Deterministic Go programs" (§1, §2.1.7) should be read as *control-flow determinism* (no agentic loop), not output determinism, per §3.4's declared-model-dependency clause; state the precision in the runtime contract (K4).

## 4. Kernel v0 freeze manifest (the binding kernel definition)

Adopted as the kernel design, frozen until a separately ratified platform contract changes it (per §3.6.3's own gate):

**IN — exactly four Miniapp-facing primitives, all local, zero live-Studio dependency:**
1. **Workload/platform identity context** — typed identity propagation; the Miniapp's own deployment identity, not Studio's.
2. **Tenant context** — typed tenant scoping propagated through the Miniapp; enforcement lives in database policy, not the library (§3.7's own rule).
3. **Grant/authorization contract** — typed grant model the Miniapp uses for its own user-facing authorization; DB-policy enforced; the library is never the boundary.
4. **Audit interface** — structured local sink contract with provenance fields (who/what/when/digest), written locally; no Studio ingestion post-handoff.

**OUT — explicit exclusions (the anti-bloat half of the freeze):**
- Provider adapters of any kind (Box/Slack/GitHub/Fly clients, credentials, catalogs) — userland unless separately ratified (§3.6.3 restated as exclusion).
- Business rules, domain schemas, customer workflows.
- Any business-workflow engine or orchestration runtime.
- Any provider plugin framework.
- **Admission/lifecycle integration** — Studio-internal only; struck from the Miniapp-facing v0 list. Build-time tooling may expose it later via a separately ratified contract if a generated Miniapp demonstrates the need.
- **Any primitive requiring a live Studio service post-handoff** — declare-or-cut rule (§3.7) resolved to *cut* in v0; a live dependency may be introduced only by a future ratified contract with explicit availability, failure, and post-handoff ownership semantics.

**Mechanisms that make the freeze real (else it is convention, not boundary):**
- Kernel-owned path registry; agent scope envelopes default-exclude kernel paths (K1).
- Generation-time import lint in the W3/W4 validators: generated code may import only the versioned public kernel surface; private-package imports are BLOCK, receipted like any other refusal.
- Kernel library version pinning travels with skill digests in plan provenance and approval binding (K6).
- Addition gate for any fifth primitive: design note + owner ratification + proof it is a platform/runtime concern with a security contract (§3.7 bullet 3), never merely "shared by several projects" (§3.7 final bullet).

The v0 shape is deliberately small: four primitives cover what every Miniapp genuinely needs (identity, tenancy, authorization, audit) without a single live upstream dependency, which is what makes handoff (§9.3) and invariant 10 stay true after the agent is gone.

## 5. Required amendments (fold in before the host phase starts)

- **K1 — Kernel paths are agent-write-prohibited by default.** Scope envelopes (§8.3) default-exclude kernel-owned paths; a plan needing kernel changes is a separately ratified platform work item, not an agent task. Add "agent modifies kernel-owned source" to the §14 attack classes. *Keystone rule: without it the agent can grow or alter its own authority boundary, and kernel bloat becomes agent-driven.*
- **K2 — Strike "admission/lifecycle integration" from the Miniapp-facing primitive list (§3.7).** It is Studio-internal; a Miniapp consuming Studio lifecycle at runtime converts Studio into the Miniapp's operating runtime — colliding with §9.3 and invariant 10.
- **K3 — Fix the v0 primitives as local/no-live-dependency (§4 manifest).** Resolves the declare-or-cut rule by cutting in v0; audit and identity work identically before and after handoff.
- **K4 — Create the runtime contract artifact.** §3.4 requires a declared model dependency to be bounded by an "approved plan and runtime contract," but no artifact schema exists. Add it to `studio-plan/v1` and the §9.3 handoff packet: declared dependencies, data access bounds, cost/latency/failure behavior, control-flow determinism statement.
- **K5 — Separate harness-session failure from task failure.** A crashed or timed-out session leaves the task in-phase and re-dispatches under the same envelope and frozen inputs; budgets, leases, and idempotency keys are task-scoped and persist across re-dispatches; `FAILED` (§10.1) is reserved for terminal task failure. Without this, a crash loop either fails tasks spuriously or silently resets budgets.
- **K6 — Pin kernel versions in the approval binding.** Kernel library version(s) join skill versions/digests in §5.4 plan provenance and the Phase 3.8 binding axes; drift voids approval like any other supply-chain input.

## 6. Carried forward from the prior plan review (unchanged, still open)

A1 (Box write path for plan/handoff publishes — the largest open item), A2 (per-task file integrity in W1), A3 (sprite wake/hold probes), A4 (G1–G16 + R1–R14 traceability table), A5 (bundle construction in W2 steps), A6 (policy precedence + envelope extras in the W0 freeze), A7 (§6.3 dedup-key composition + prompt-byte storage), A8 (class-table completeness). The v8.1 header declares the plan unchanged, so these remain binding conditions of the earlier approval.

## 7. Approval statement

Approved on the strength of: five structural probes passed, zero contradictions between the new kernel/plane rules and the preserved authority/handoff/no-go boundaries, zero new machines added, and the "concept of done" authority hole closed coherently in three independent sections.

Conditions: (1) fold K1–K6 in before Phase 0 contract freeze — K1–K3 are part of the kernel freeze itself, K4–K6 land in the W0/W3 contracts they amend; (2) apply the §4 manifest as the binding kernel v0 definition and reject any fifth primitive absent the ratified addition gate; (3) the prior review's A1–A8 remain open conditions on the plan. If K2's strike-out or K3's no-live-dependency rule is later overturned by a demonstrated Miniapp need, that is a ratified-contract revision of this freeze — return the kernel section for re-review only.
