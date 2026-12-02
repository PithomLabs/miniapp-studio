## Deepseek

# Adversarial Review: roadmap8.1 — Focus on Kernel Design Freeze

## Verdict

**BLOCKED on Kernel definition; APPROVED on architecture direction.**

Roadmap8.1 correctly separates the three planes and correctly assigns the harness to the generation plane. The two-loop model is sound, and the §3.5 "two meanings of done" table is the clearest articulation of the control/generation boundary in the project's history. None of that should be reopened.

But §3.6 and §3.7 — the Kernel specification — are not yet a contract. They are a rule plus an example list plus an open-door clause ("additional primitives may be added"). That is the exact shape that produces bloat. Freezing the Kernel is the single highest-leverage decision in this roadmap, and it cannot be made from the current text.

The five blockers below are all about **what the Kernel is**, not how the rest of the roadmap is structured. Fixing them is what lets §3.7's formula — "Miniapp = business logic + composition of Kernel libraries" — become true rather than aspirational.

---

## Blocker 1 — The Kernel list contains only control-plane primitives, not execution primitives, so the formula does not simplify Miniapps

§3.7 says the initial primitives are:

> *"platform/workload identity context, tenant context, grant/authorization contracts, admission/lifecycle integration where applicable, and authoritative audit interfaces."*

Every one of these is a **control-plane** concern — how a Miniapp presents itself to Studio, how it is admitted, how its work is audited. None of them is an **execution** concern — how a Miniapp actually performs a consequential action safely.

What a Miniapp needs at runtime, every time it calls an external system:

| Need | Is it in the Kernel list? |
|---|---|
| Effect ledger with `PENDING → ATTEMPTING → CONFIRMED \| FAILED \| UNKNOWN` | **No** |
| Idempotency keys bound to business-operation identity | **No** |
| Capability proxy for credential isolation | **No** |
| Retry with typed backoff and `Retry-After` handling | **No** |
| Reconciliation-by-read for UNKNOWN outcomes | **No** |
| Receipts for every effect (success and refusal) | Partially — "audit interfaces" is mentioned, but not the effect record |

So §3.7's formula — "Miniapp = business logic + composition of Kernel libraries" — reduces to **"Miniapp = business logic + control-plane boilerplate."** The Miniapp developer still writes the effect ledger, idempotency, retry, and reconciliation logic themselves. Every one of these is exactly where the roadmap's own earlier analysis (roadmap8 §8.4, §10.3; roadmap8_plan Class assignments) said the reliability risk lives.

**This is the load-bearing gap.** If the Kernel is a control-plane adapter surface only, then a Miniapp that performs a consequential external effect has no reusable primitive for the thing that makes external effects reliable. Every Miniapp reimplements it (see Blocker 2), inconsistently, and the roadmap has produced a control-plane platform with no data-plane SDK.

**What must be resolved:** The Kernel must either:
- **(a)** Include execution primitives (effect ledger, idempotency, retry, receipts) as first-class entries in the closed Kernel list, OR
- **(b)** Explicitly state that Miniapps own their own execution machinery, and remove §3.7's claim that the Kernel "supplies the reusable machine/platform capabilities"

Option (a) is the one that makes the product claim coherent. Option (b) is honest but weakens the pitch considerably — it means the Kernel saves the Miniapp developer nothing on the hard parts. The roadmap currently reads as (a) while implementing (b).

---

## Blocker 2 — The "no duplication" rule has no enforcement mechanism, so it cannot hold

§3.6 rule 4:

> *"No duplication: a capability classified as Kernel-owned must not be independently reimplemented in each Miniapp. Miniapp code consumes the supported Kernel primitive instead."*

§3.6 closing:

> *"The Kernel boundary is defined by responsibility and import/API discipline, not by putting all code in a single `kernel/` directory."*

These two statements are in tension. If the boundary is not a directory, then how do you detect a Miniapp that reimplemented the effect ledger? There is no import check that catches "this Miniapp wrote its own retry-with-backoff loop instead of using the Kernel's." There is no test that detects "this Miniapp has its own idempotency scheme."

The rule is aspirational. In practice:

- A Miniapp developer who doesn't know the Kernel's effect ledger exists will write their own.
- A Miniapp developer who knows but finds the Kernel's API inconvenient will write their own.
- A Miniapp developer who writes their own will produce a **second, subtly different** effect ledger that reconciles differently, has different UNKNOWN semantics, and produces receipts with different shapes.

The result is **the exact sprawl the Kernel is supposed to eliminate**, and there is no mechanism to prevent it.

**What must be resolved:** The roadmap must define at least one concrete enforcement mechanism. Options:

- **Static analysis check** in the Kernel's CI: Miniapps that import raw HTTP clients for external effects (rather than the Kernel's capability proxy) trigger a review gate.
- **Fixture-based conformance tests**: the Kernel ships a conformance test suite that a Miniapp must pass. A Miniapp with its own effect ledger will fail the conformance test because its ledger doesn't support the same UNKNOWN semantics.
- **Admission check**: Miniapp manifests must declare which Kernel primitives they use. A Miniapp that performs external effects but does not declare the effect-ledger primitive is rejected at admission.
- **Explicit policy statement + review checklist**: the roadmap states "Miniapps that reimplement Kernel primitives are rejected at PR review," and this becomes a documented review criterion.

Pick one, or accept that the rule is decorative. Currently the roadmap states the rule and provides nothing that makes it enforceable.

---

## Blocker 3 — The "additional primitives may be added" clause is an open door to scope creep

§3.7:

> *"Additional generic machine/runtime primitives may be added only when they are truly cross-domain, have a clear owner and security contract, and do not turn the Kernel into a provider plugin framework or business-workflow engine."*

This is the only constraint on Kernel growth, and it is a **list of things the Kernel must not become**, not a **closed list of what the Kernel is**. The three qualifiers ("truly cross-domain, clear owner and security contract, not a framework/engine") are all subjective. Every proposed addition will be argued as "truly cross-domain" by its proposer.

The result is predictable: over the next 12 months, the Kernel gains:
- A "genuinely generic" scheduling primitive (because every Miniapp needs scheduling)
- A "genuinely generic" rate-limiter (because every Miniapp needs rate limiting)
- A "genuinely generic" notification dispatcher (because every Miniapp needs notification)
- A "genuinely generic" **provider-neutral** connector abstraction (because the boundary between "generic contract" and "provider adapter" is subjective)
- A "genuinely generic" model-call wrapper (because "model/inference as a domain-level dependency" is an approved use case per §3.4)
- … and each addition was argued successfully at the time.

The Kernel absorbs the whole platform. This is the exact bloat the user asked to prevent.

**What must be resolved:** The Kernel must be **explicitly closed** at a defined point. Recommended structure:

- **Kernel v1 frozen set**: an enumerated, enumerated list of primitives with contracts (see proposed freeze below).
- **Kernel v2+ additions**: require a written ADR with a demonstrated cross-Miniapp need (at least 3 independent Miniapps that cannot be built without the primitive), an explicit contract, and owner sign-off. Additions are versioned; Miniapps on Kernel v1 continue to work.
- **Kernel v3+ removals**: allowed. When a primitive becomes obsolete, it is deprecated with a migration path, not silently removed.

The current §3.7 has none of this. It has a rule for what the Kernel should not be, but no closed list of what it is, no ADR requirement, no demonstrated-need criterion, no versioning discipline. The bloat is structurally invited.

---

## Blocker 4 — The versioning and distribution story is undefined, so the Kernel cannot actually be a "reusable library"

§3.7:

> *"The library must be usable by generated Miniapps through a documented, versioned interface. Compatibility, upgrade, and support policy must be explicit."*

> *"Miniapps must not copy Kernel source or fork its primitives to obtain platform behavior."*

Combined: every Miniapp depends on the Kernel library. When the Kernel changes, every Miniapp is affected. But §3.7 does not state:

- **How is the Kernel versioned?** SemVer? Calendar versioning? Independent per-primitive versions?
- **How do Miniapps declare their Kernel version dependency?** `go.mod` constraint? A manifest field? Both?
- **How does a Miniapp upgrade to a new Kernel version?** Automatically? On next build? Manual?
- **What is the compatibility promise?** Do Kernel v1 Miniapps work with Kernel v2?
- **Who approves a Kernel change?** The same owner who approves Miniapps, or a separate Kernel owner?
- **How is a breaking change handled?** A major version bump? A deprecation cycle? A migration tool?
- **How do Kernel changes interact with the "no duplication" rule?** If a new Kernel primitive is added, do existing Miniapps that reimplemented it have to migrate? In what timeframe?

Without these answered, the Kernel is not a library — it is a **shared mutable dependency** that every Miniapp is coupled to. The first breaking change becomes a mass migration; the first feature addition becomes a "why didn't you add it sooner" argument. This is the failure mode of every internal framework that ever grew from a "small library" to a "monolith."

**What must be resolved:** §3.7 must include a versioning section that states:

- Semantic versioning with a major-version compatibility promise
- `go.mod` constraint declaration as the primary coupling mechanism
- Upgrade is opt-in per Miniapp (a Miniapp can stay on Kernel v1 indefinitely until it needs v2 features)
- Breaking changes require a major version and a 6-month deprecation window
- Kernel additions require the ADR process described in Blocker 3
- Kernel owner is a named role separate from Miniapp developers

Without this, "Kernel as reusable library" is an aspiration, not a contract.

---

## Blocker 5 — The post-handoff dependency model is unresolved, which makes §9.3's handoff claim conditional

§9.3:

> *"After a successful handoff, Miniapp Studio's responsibility ends. It does not monitor or operate the business miniapp as an ongoing runtime service..."*

§3.7:

> *"A Kernel primitive that requires a live Studio service must declare that runtime dependency, availability contract, failure behavior, and post-handoff ownership explicitly."*

These two statements conflict for any Miniapp that uses a Studio-dependent Kernel primitive.

If a Miniapp uses a Kernel primitive that requires Studio to be alive, then either:

- **(a)** Studio must remain alive after handoff (contradicting §9.3), OR
- **(b)** The Miniapp cannot use that Kernel primitive (narrowing the Kernel's useful surface), OR
- **(c)** The primitive must degrade gracefully without Studio (which the roadmap mentions as a requirement to "declare" but not as a requirement to satisfy)

Every Miniapp that uses Studio-dependent Kernel primitives — identity verification, tenant context, admission, audit interfaces — is in this category. So the practical effect of §9.3's handoff claim is: **a Miniapp that uses the Kernel is either Studio-coupled forever, or limited to the subset of Kernel primitives that are fully embeddable.**

The roadmap does not resolve which it intends. The most likely outcome: the first real post-handoff Miniapp discovers that half its Kernel calls fail once Studio is retired, and the operator is stuck.

**What must be resolved:** The roadmap must state, for each Kernel primitive in the frozen set, whether it is:

- **Embeddable** — works standalone, no Studio dependency, no post-handoff issue.
- **Studio-coupled with graceful degradation** — works standalone at reduced capability, with a documented failure mode.
- **Studio-required** — fails if Studio is gone; handoff is conditional on Studio remaining alive.

Primitives in the third category should be **excluded from Kernel v1** unless the roadmap explicitly admits "Miniapps using this primitive require Studio to remain alive."

The current §3.7 wording — "declare that runtime dependency" — acknowledges the problem without solving it. Declaring a dependency is not the same as designing for its absence.

---

## The Kernel design freeze (proposed)

The five blockers all reduce to one: **the Kernel is not yet defined as a closed contract, so it cannot be frozen, so it will bloat.**

Here is a proposed frozen Kernel v1 to give the roadmap a concrete target.

### Frozen Kernel v1 — the closed primitive set

| # | Primitive | Category | Post-handoff behavior | Why it's Kernel |
|---|---|---|---|---|
| K1 | **Tenant context** | Identity | Embeddable — reads from configured source at boot | Every Miniapp needs it; must not be reimplemented per Miniapp |
| K2 | **Workload identity** | Identity | Embeddable — provided by the deployment environment, no Studio call | Same |
| K3 | **Capability proxy client** | Execution | Embeddable — calls the proxy endpoint the operator configured; degrades to direct-with-own-key only if operator explicitly opts in (never default) | Credential isolation is the hardest to get right; every Miniapp must use the same primitive |
| K4 | **Effect ledger client** | Execution | Embeddable with a required external store (Postgres) — no Studio dependency | UNKNOWN reconciliation is the second hardest; the semantics must be identical across Miniapps |
| K5 | **Idempotency** | Execution | Embeddable with the same external store | Coupled to K4; must not diverge |
| K6 | **Typed retry with `Retry-After` handling** | Execution | Embeddable — pure library, no dependency | Required for every external call; consistency matters |
| K7 | **Receipt emitter** | Evidence | Embeddable with the same external store — emits to the same append-only log | Receipts must be compatible across Miniapps for the audit story |
| K8 | **Admission manifest interface** | Control-plane | Studio-coupled — used only at admission time, not at runtime | Necessary for Miniapps to be admitted; does not run in production |
| K9 | **Audit query interface** | Evidence | Embeddable — reads from the same store as K7 | Operators need a single audit interface across Miniapps |

### What is NOT in Kernel v1

- **Provider-specific adapters** (Box, Slack, GitHub, Stripe, etc.) — these are userland per §3.6 rule 3. Even a "generic connector SDK" is userland unless it meets the ADR bar for v2.
- **Domain primitives** (contact, invoice, campaign, job) — userland by definition.
- **Scheduling primitive** — not in v1. If a Miniapp needs scheduling, it uses OS cron or the operator's scheduler. Adding scheduling to the Kernel requires the v2 ADR.
- **Rate limiter** — not in v1. Same reasoning.
- **Notification dispatcher** — not in v1. Same reasoning.
- **Model-call wrapper** — explicitly NOT in v1. Per §3.4, model calls are a domain-level dependency, not a Kernel primitive. A Miniapp that needs model inference declares it and manages it in userland.
- **Workflow engine** — not in v1 and not in any version of the Kernel. Miniapps are deterministic Go programs; if a Miniapp needs durable execution beyond K4/K5/K6, it uses a userland library.

### The eight rules for Kernel additions (Kernel v2+)

Any addition to the closed set requires all eight:

1. **Written ADR** in `docs/adr/kernel/` with the standard template.
2. **Demonstrated need** — at least 3 independent Miniapps in different domains that cannot be built without it.
3. **Explicit contract** — typed interface, error taxonomy, post-handoff behavior declared per §9.3.
4. **Conformance test** — the Kernel ships a test suite that every Miniapp consuming the primitive must pass.
5. **Migration path** — existing Miniapps that reimplemented the primitive have a documented migration, with a grace period of at least one major version.
6. **Owner sign-off** — the Kernel owner (a named role, not a committee) approves.
7. **Version bump** — minor if additive, major if it changes existing contract.
8. **Documentation** — the primitive appears in the Kernel reference and the Miniapp authoring guide.

### The "no duplication" enforcement mechanism

The roadmap must pick one and state it:

**Recommended:** conformance test suite. The Kernel ships a `kerneltest` package that any Miniapp can import in its integration tests. The test asserts:

- Every external call goes through K3 (detectable via a wrapper check that fails if `net/http.Client` is constructed directly in the Miniapp outside K3)
- Every effect is recorded through K4 with a business-op identity (detectable via test helpers that fail if an external call returns without a ledger entry)
- Every retry uses K6 (detectable via a linter in the conformance test that fails on custom retry loops)
- Every receipt is emitted through K7 (detectable via a mock receipt store that fails the test if it expects an entry that wasn't emitted)

The test is the mechanism. A Miniapp that doesn't import `kerneltest` and pass it is not admitted.

This is the only enforcement mechanism that scales. It does not require PR review discipline, it does not depend on the reviewer's knowledge of the Kernel, and it produces a clear pass/fail at admission.

---

## Verdict on the rest of the roadmap (frozen as-is)

Everything outside §3.6–§3.7 is architecturally sound and should not be reopened:

- **§3.1–§3.5** (three planes, two loops, meanings of done) — correct and better articulated than any prior version.
- **§4** (Box + Slack two-way) — correct.
- **§5** (truth domains, prompt freezing, flexible command semantics) — correct.
- **§6** (durable control loop, hybrid Box detection, idempotent discovery) — correct.
- **§7** (skills, project Sprite, dependency-aware parallelism) — correct.
- **§8** (autonomy, scope envelope, deterministic decisions) — correct.
- **§9** (GitHub, deployment gate, handoff) — correct, conditional on Blocker 5 being resolved.
- **§10** (durable state, exactly-once honesty) — correct.
- **§11** (lessons retained from rpt.md, Doppel, SpriteGuard) — correct and honest.
- **§13–§15** (implementation roadmap, validation, open items) — correct.

The roadmap8_plan.md that accompanies this is also approved with the prior amendments — none of the Kernel blockers affect the phase sequencing because the Kernel work happens before Phase 3 and after Phase 1's spine exists.

---

## Conditions for approval

Roadmap8.1 is approved for architectural direction. The Kernel specification is **blocked** until these five items are resolved:

| # | Resolution required | Blocks |
|---|---|---|
| B1 | Kernel includes execution primitives (K3–K7 in the proposed freeze), OR explicitly states Miniapps own their execution machinery and removes §3.7's simplification claim | §3.7 approval; Phase 3 planning (Miniapps need execution primitives before they can be built) |
| B2 | A named enforcement mechanism for the "no duplication" rule (recommended: conformance test suite) | §3.6 approval; Phase 3 admission design |
| B3 | Kernel v1 closed set with the eight-rule additions process | §3.6/§3.7 approval; any Phase 3+ work |
| B4 | Versioning and distribution contract (SemVer, `go.mod` coupling, compatibility promise, owner role) | §3.7 approval; Phase 3+ Miniapp authoring |
| B5 | Per-primitive post-handoff behavior declaration (embeddable / degraded / Studio-required), with Studio-required primitives excluded from v1 | §9.3 approval; Phase 5 deployment design |

With these five resolved, roadmap8.1 is a complete specification for Phase 0 to begin. Without them, Phase 0 can still run — the integration probes are independent of the Kernel definition — but Phase 3 cannot begin until the Kernel is frozen.

---

## The one-sentence freeze

> **The Kernel is a frozen set of nine primitives (K1–K9 above), closed by ADR, enforced by a conformance test suite, versioned under SemVer with an explicit post-handoff behavior per primitive, and additions require the eight-rule process. Anything not in the frozen set is userland, and userland is where business logic and provider adapters live. The Kernel's job is to make Miniapps stand-alone-safe software, not to be a platform runtime.**

That is the freeze. Everything else in roadmap8.1 is fine.

---

## The honest bottom line

The roadmap's own §3.7 says: *"The design objective is: Miniapp = business logic + composition of Kernel libraries."* That is the right objective. But it is currently a **slogan**, not a **contract**, because the "Kernel libraries" are undefined.

The Kernel freeze above makes it a contract. Without the freeze, the formula will either be false (Kernel provides nothing Miniapps actually need) or the Kernel will absorb the entire platform (the bloat the user asked to prevent).

The user's goal was to prevent bloat and unnecessary complexity. The single decision that accomplishes that is this: **freeze the Kernel at nine primitives, close the set, and make every addition cost an ADR.** Everything else in roadmap8.1 is downstream of that decision.



## Z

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
