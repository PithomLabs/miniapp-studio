## Z

# Adversarial Review: roadmap8.2 — Structural Blockers and Kernel Freeze

**Target:** [roadmap8.2.md](/home/z/my-project/upload/roadmap8.2.md), reviewed against its baseline [roadmap8.1.md](/home/z/my-project/upload/roadmap8.1.md), my v8.1 review ([roadmap8.1_adv_review.md](/home/z/my-project/download/plans/roadmap8.1_adv_review.md)), the plane-boundary note ([decision_note_plane_boundary.md](/home/z/my-project/download/plans/decision_note_plane_boundary.md)), and the companion-plan conditions ([roadmap8_plan_adv_review.md](/home/z/my-project/download/plans/roadmap8_plan_adv_review.md)).
**Mandate:** identify structural or foundational blockers (not nitpicks); freeze the Miniapp Studio kernel design against bloat.
**Date:** 2026-12-02. Markdown only.

---

## Verdict

**APPROVED — no structural or foundational blockers. The kernel freeze is confirmed at the eight-primitive closed set**, superseding the four-primitive manifest from the v8.1 review, and the anti-bloat machinery (closed set, ADR gate, path protection, import lint, conformance, version pinning, Kernel Owner role) is now complete and enforceable.

Conditions: three required amendments (K7–K9, §4) — one coherence sync, one freeze-tightening bound, one schema default. None re-opens the architecture. All six v8.1 conditions (K1–K6) are verified folded in (§2 below); A1–A8 remain honestly carried forward in §15.1 and are **not** closed by this approval.

---

## 1. What v8.2 changes (verified)

| Change | Where | Assessment |
|---|---|---|
| Kernel v0 frozen as a **closed** 8-primitive Go library; explicit exclusion list; no live Studio dependency | §2.1.10, §3.7.1–3.7.3 | Implements the v8.1 freeze; expands 4 → 8 (K5–K8 execution-safety). Verified defensible in §3, probe 1 |
| Kernel path protection: authoritative registry, deny-by-default in envelopes, Owner-ratified change path only | §3.6.7, §8.3, invariant 13 | Implements K1 |
| Runtime contract: required, versioned, digest-bound artifact in `studio-plan/v1` + handoff packet; live-Studio dependency blocks normal handoff | §3.4, §5.4, §9.3, Phase 0.10/3.11/5.6 | Implements K4, fully |
| Kernel version/source/conformance pinning in plan provenance, approval binding, build provenance, PR evidence | §3.7.4, §5.4, Phase 3.8 | Implements K6 |
| Harness-session recovery semantics: session failure ≠ task failure; fenced replacement; task-scoped budgets/idempotency persist; one unfenced session at a time | §6.2, §10.1, invariant 17 | Implements K5, plus the stale-writer fence |
| Separation of Studio control-plane receipts vs. Miniapp self-reported receipts | §3.7.2, §10.3, Phase 1 note/4.5/5.8, invariant 15 | New authority-domain firewall; verified in §3, probe 1 |
| Enforcement machinery: `kerneltest` conformance, import lint, admission/build gate, addition gate (8-step ADR) | §3.7.5–3.7.6 | Implements the freeze mechanisms |
| §14 attack classes and hard invariants extended (12 → 17 invariants; kernel/session/runtime-contract attacks added) | §14 | No invariant removed; no weakening found |
| §15.1 explicitly lists A1–A8 as open companion-plan conditions | §15.1 | Honest bookkeeping; matches prior reviews |

Editorial fixes from the v8.1 review: §6 numbering corrected (6.1→6.2→6.3→6.4 ✔); determinism defined precisely as control-flow determinism, not bit-for-bit output (§3.4 ✔).

## 2. Verification that all v8.1 conditions landed

| Condition | Status in v8.2 | Evidence |
|---|---|---|
| K1 kernel paths agent-write-prohibited; §14 attack class | **Closed** | §3.6.7, §8.3 writable-path allowlist deny-by-default, §14 both new agent attack classes, invariant 13 |
| K2 strike admission/lifecycle from miniapp-facing list | **Closed** | §3.7.3 bullet: admission/lifecycle/workload-issuance/grant-tables/Studio DB/Studio audit all excluded |
| K3 v0 primitives local, no live Studio dependency | **Closed** | §3.7 opening: all eight embeddable or Miniapp-owned-infrastructure; §3.7.3 proxy/broker exclusion; §9.3 release blocker; invariant 14 |
| K4 runtime-contract artifact | **Closed** | §3.4 para 2 (full field list, digest-bound), §5.4, Phase 0.10, Phase 5.6 rejection rule |
| K5 session failure ≠ task failure; budgets task-scoped | **Closed** | §6.2 paras 4–5 (including fencing and one-unfenced-session rule), §10.1 session states, invariant 17 |
| K6 kernel versions pinned in approval binding | **Closed** | §5.4 lines 381/389, §3.7.4 pin/upgrade policy, invariant 16 |

A1–A8: carried forward open (§15.1), correctly not claimed complete. The v8.1-review nit list (§6 ordering, blob-hash trust, determinism precision) is resolved except the baseline hash, which remains unverifiable from this input set — as does the referenced `roadmap8.1_review.md` with the DeepSeek review. The substance of DeepSeek's reported finding (miniapps making consequential external effects need shared effect-safety primitives) is independently verifiable as real, so the K5–K8 endorsement below does not depend on that document.

## 3. Structural blocker hunt (seven probes)

**P1 — Does K5–K8 merge authority domains or smuggle a Studio runtime dependency?** No. Each of the four additions is embeddable and backed by Miniapp-owned persistence; the Kernel ships contracts, generic mechanics, and a store adapter — not a service. §3.7.2 explicitly fences Studio's journal/leases/receipts from the K5–K8 layer ("similar state names or receipt fields do not merge the authority domains"), invariant 15 forbids representing the two receipt classes as interchangeable, §10.3 restates the split for both planes, and §14 includes the receipt-confusion attack. The UNKNOWN discipline is preserved end to end: ambiguous outcomes quarantine, the Kernel never blindly repeats a possibly non-idempotent effect, and unresolved UNKNOWNs surface to the human operator. **Pass.**

**P2 — Is the runtime contract complete and non-burdensome?** Field coverage is complete (dependencies, data/retention, secret *references* never values, kernel pins, determinism statement, failure/UNKNOWN behavior, cost ceilings or honest proxies, named operator). Digest-bound to approval and release; Phase 5.6 rejects handoff on undisclosed live-Studio dependencies. Residual schema questions → K9. **Pass with amendment.**

**P3 — Does kernel path protection hold at the release boundary?** The harness can mechanically write kernel files in its worktree, but nothing it writes can reach release: envelope deny-by-default, import lint, `kerneltest`, and the PR/build validators all run on the human-merge gate, and §14 covers boundary-alteration and smuggling attempts. The honesty limitation is correctly stated — semantic reimplementation undetectable statically is a review rejection criterion, not a claimed linter guarantee (§3.7.5.4). **Pass.**

**P4 — Is session recovery enforceable?** Yes: replacement requires lease/fencing proof; artifacts and completion claims are only accepted from the current fenced session ID via the signed gateway; late or partitioned sessions cannot commit or report completion after supersession (§6.2). Planning-phase session failure explicitly does not imply approval. **Pass.**

**P5 — Versioning/compatibility policy sane?** Exact pre-1.0 pinning, SemVer at v1.0.0, six-month deprecation with a documented accelerated security path, designated Kernel Owner separate from agent and feature owner, upgrades opt-in through approved plans. **Pass.**

**P6 — Contradiction scan of new vs. preserved text.** One coherence gap found: **§5.5's pre-material-action recheck list (approval, prompt digest, plan digest, repo/branch, policy version, status) was not extended with the axes §5.4/§3.7.4 added to the approval binding** — runtime-contract digest, Kernel module/source digests, primitive IDs, conformance-suite version (and the pre-existing skill digests). Invariant 16 requires kernel/conformance drift to invalidate the binding *before a material action or release*, and §5.5 is where "before a material action" is operationally defined — so the omission is now invariant-relevant, not cosmetic. Intent is unambiguous; mechanical fix → K7. No other contradiction: §9.3, Phase gates, §15–§17, and the eight-primitive count in §17 all agree with §3.7.1. **Pass with amendment.**

**P7 — Bloat scan (the mandate).** The expansion 4 → 8 is justified, not creep: each addition is an irreducible cross-domain runtime concern (a miniapp making consequential external effects must have durable effect state, idempotency identity, honest retry semantics, and receipts; without kernel provision each miniapp hand-rolls them — which would violate §3.6.4's own no-duplication rule). K4-audit vs. K8-receipts are deliberately distinct (operator audit trail vs. per-effect reconciliation evidence). No new machines, services, or always-on components were added anywhere in v8.2 — the correct anti-bloat property. Residual vectors: (a) K5's "typed store interface for other explicitly supported stores" is the one phrase that could grow into adapter proliferation → K8 binds it; (b) `kerneltest` could grow from a conformance suite into a framework — bounded today by seven named test areas; watch item only; (c) the runtime contract is required even for dependency-free miniapps — the schema should permit an explicit minimal "no external dependencies" value rather than pushing invented fields (folded into K9). **Pass with one tightening amendment.**

## 4. Required amendments

- **K7 — Sync §5.5 with the full approval-binding axes.** The pre-material-action recheck must include: prompt-bundle digest, plan digest, runtime-contract digest, target repo/branch/base SHA, skill versions/digests, Kernel module version/source digest, primitive IDs, conformance-suite version, policy version, and status. This is what makes invariant 16 mechanically true rather than aspirational.
- **K8 — Bound the K5 store surface in v0.** v0 ships exactly one canonical Postgres store adapter (schema migrations for a Miniapp-owned schema) plus the typed store interface; additional store adapters arrive only through the §3.7.6 ADR gate. "Other explicitly supported stores" should not become a compatibility matrix.
- **K9 — Define the named-operator default and the minimal contract.** §3.4/§5.4 require a named post-handoff operator; specify the fallback (requesting workspace owner unless explicitly overridden), forbid unresolved placeholders, define the typed handoff-blocked state if no responsible operator can be established, and allow the runtime contract to state "no external dependencies" explicitly for dependency-free miniapps.

## 5. Nits (not blockers, one line each)

- §10.2's illustrative session-state vocabulary (starting/running/attached/detached/failed) differs from §10.1's authoritative tracked set (STARTING/RUNNING/RETURNED/CRASHED/TIMED_OUT/FENCED); point §10.2 at §10.1 to avoid two vocabularies.
- The SHA-256 baseline and the DeepSeek review document remain unverifiable from this input set — carried on trust, per standing practice.
- §3.7.1's K5 row is the densest table cell in the document; the contract/conformance split for K5–K8 would benefit from a dedicated schema annex at Phase 0 freeze time (Phase 0.9 already requires the freeze evidence).

## 6. Kernel freeze statement

The Miniapp-facing Kernel is **frozen at v0: exactly eight primitives** — workload identity context, tenant context, Miniapp-local grant/authorization contract, Miniapp-local audit/evidence sink, effect journal/ledger, business-operation idempotency, typed retry/backoff, and effect receipts — all embeddable or Miniapp-owned-infrastructure, zero live Studio dependency. The freeze holds because all five anti-bloat mechanisms are in place simultaneously: (1) closed enumeration with an explicit exclusion list; (2) path registry with deny-by-default agent access and Owner-only change path; (3) version/source/conformance pinning bound into approval and release; (4) an eight-step ADR addition gate that blocks expansion by agent recommendation, reuse counts, or drift (§3.7.6, verbatim the mandate's requirement); (5) a designated Kernel Owner accountable for contract, release, and conformance. Conditional items: K7 (recheck sync), K8 (store-adapter bound), K9 (operator default) — none re-opens the primitive set.

## 7. Approval statement

Approved on the strength of: seven structural probes passed, all six prior conditions verified closed with evidence citations, the K5–K8 expansion passing both the authority-separation probe and the irreducibility test, zero new runtime components, and no weakening of any preserved invariant (12 → 17, all additive).

Conditions: (1) fold K7–K9 in before the Phase 0 contract freeze — K7 is invariant-bearing and must land with the W0 `studio-plan/v1` freeze; K8/K9 are schema-level and land in the Phase 0.9/0.10 outputs; (2) the kernel primitive set is closed pending the §3.7.6 ADR process — no ninth primitive without it; (3) A1–A8 remain open companion-plan conditions (§15.1), with A1 (Box publish path) and A3 (Attach/hold proof) still gating end-to-end live execution. This approval covers the roadmap architecture and kernel freeze only; it does not represent the companion plan as complete.



## DeepSeek

# Adversarial Review: roadmap8.2 — Kernel Freeze Determination

## Verdict

**APPROVED. Kernel v0 is frozen. No structural or foundational blockers remain.**

All five blockers from the roadmap8.1 review are closed. No new foundational blocker is introduced. The Kernel is defined as a closed eight-primitive contract with a formal addition gate, version pinning, conformance testing, path protection, and explicit post-handoff safety per primitive. The roadmap8.1 review's demand — *"freeze the Kernel at nine primitives, close the set, and make every addition cost an ADR"* — has been satisfied in substance, at eight primitives instead of nine (K5 and K6/K8 are enumerated as distinct contracts even though they are coupled; that is fine).

Below: blocker-by-blocker verification, the Kernel freeze confirmation, and the small set of clarifications that are not blockers.

---

## 1. Prior blockers — verification

### B1 (execution primitives were missing from the Kernel) — **CLOSED**

Roadmap8.1's Kernel list contained only control-plane primitives (identity, tenant, grant, admission, audit). A Miniapp performing external effects still had to write its own effect ledger, idempotency, retry, and reconciliation. The §3.7 formula "Miniapp = business logic + composition of Kernel libraries" reduced to "Miniapp = business logic + control-plane boilerplate."

Roadmap8.2 §3.7.1 enumerates the eight primitives. K5 (effect journal), K6 (business-operation idempotency), K7 (typed retry/backoff), and K8 (effect receipts) are now explicitly present. The Miniapp developer no longer writes the reliability primitives — they consume the Kernel's. §3.7.1's opening states: *"K5–K8 address DeepSeek's valid execution-safety gap, but only as embeddable libraries backed by Miniapp-owned persistence."* The formula now reads correctly: **Miniapp = business logic + composition of Kernel v0 libraries + Miniapp-owned provider adapters and persistence.**

### B2 ("no duplication" rule had no enforcement mechanism) — **CLOSED**

Roadmap8.1 said "miniapps must consume the Kernel primitive" without stating how a duplicate would be caught.

Roadmap8.2 §3.7.5 layers four enforcement mechanisms:

1. **Path protection** — Kernel source paths in an authoritative registry, excluded from ordinary agent scope envelopes by default (§3.6 rule 7, §8.3 writable-path allowlist).
2. **Import lint** — public/private API boundary enforced; private Kernel imports rejected.
3. **Conformance tests** — `kerneltest` package; admission requires every declared primitive's conformance suite to pass.
4. **Provenance check** — known copied Kernel source rejected; declared Kernel module version/source digest must match the approved plan.

The roadmap is honest about the limit: *"Semantic duplication that cannot be reliably detected statically remains an explicit PR review rejection criterion; the roadmap does not claim a linter can prove the absence of all duplicate logic."* That honesty is correct. Semantic detection of "this Miniapp reimplemented the effect ledger but slightly differently" is undecidable in general; the layered mechanism catches most cases and the human review catches the rest.

### B3 ("additional primitives may be added" was an open door) — **CLOSED**

Roadmap8.1's only constraint was "truly cross-domain, clear owner and security contract, not a plugin framework or business engine" — all subjective.

Roadmap8.2 §3.7.6 replaces it with a formal eight-condition gate:

1. Written ADR under `docs/adr/kernel/`.
2. Evidence of irreducible cross-domain concern (not "shared code, convenient abstraction, or provider-neutral wrapper").
3. Typed public contract, error taxonomy, security model, data/tenant boundary, resource semantics, post-handoff behavior.
4. Proof that the addition does not require a live Studio service after handoff (unless the Owner separately revises the product boundary).
5. Conformance tests, import/path enforcement, documentation, compatibility analysis, migration plan.
6. SemVer/deprecation treatment, additive-or-breaking classification.
7. Written approval by the designated Kernel Owner and the platform Owner.
8. Versioned release with opt-in Miniapp upgrade (no silent version changes).

Closing: *"The Kernel cannot expand by agent recommendation, repeated reuse, or implicit implementation drift."*

This is the closed-set-with-formal-amendment-process that B3 required.

### B4 (versioning/distribution undefined) — **CLOSED**

Roadmap8.1 had one paragraph ("documented, versioned interface; compatibility, upgrade, and support policy must be explicit") without stating what those were.

Roadmap8.2 §3.7.4 defines:

- **Distribution**: canonical Go module; exact version pinned in `go.mod`; source digest + primitive IDs in plan provenance and runtime contract.
- **Version policy**: v0 is pre-1.0 (consumers pin exact versions, no auto-upgrade, breaking changes allowed with pinning); v1.0.0 triggers SemVer with a 6-month deprecation window for breaking changes.
- **Owner**: one designated Kernel Owner accountable for contract, release, compatibility, documentation, conformance suite.
- **Binding**: Kernel module version(s), source digest(s), primitive IDs, and conformance-suite version are bound into `studio-plan/v1`, plan approval, build provenance, PR evidence, and the handoff packet. Version drift after approval voids the approval.

This is the contract B4 required.

### B5 (post-handoff dependency model undefined) — **CLOSED**

Roadmap8.1 said *"A Kernel primitive that requires a live Studio service must declare that runtime dependency, availability contract, failure behavior, and post-handoff ownership explicitly"* — declaring the problem, not solving it.

Roadmap8.2 §3.7.1 adds a "Post-handoff behavior" column to the primitive table. Every one of the eight primitives is marked as one of:

- **Embeddable** (K1, K2, K3, K4, K7)
- **Embeddable with Miniapp-owned persistence** (K5, K6, K8)

No primitive calls a live Studio service. None uses Studio Postgres. None requires Studio to remain online. §3.7.1's opening states: *"No v0 primitive calls a live Studio service, uses Studio Postgres, or requires Studio to remain online."*

§3.4 and §9.3 enforce it: *"A dependency requiring Studio to remain live is not permitted by Kernel v0 and blocks normal handoff unless the product boundary is separately changed by the Owner."* Runtime contract makes this explicit per Miniapp; handoff validation rejects any Miniapp whose runtime contract depends on live Studio.

This is the resolution B5 required.

---

## 2. No new structural blockers

The full review of roadmap8.2's new material (§3.4 runtime contract, §3.6 rule 7 Kernel path protection, §3.7 full Kernel v0, §6.2 session-failure recovery, §10.1 session state separation, §10.3 Miniapp vs Studio effect-journal separation, §14 new hard invariants 13–17) does not introduce a new foundational gap. Specifically:

- **§3.4 runtime contract** — a real addition (runtime dependencies, data boundaries, Kernel pins, cost/latency ceilings, post-handoff operator), bound by digest into plan approval and handoff. No new primitive; it is a contract over the frozen set.
- **§3.6 rule 7 Kernel path protection** — makes the "no duplication" rule enforceable for the write side. A Miniapp plan cannot gain Kernel-path write authority; Kernel changes require a separately ratified platform work item.
- **§3.7 Kernel v0** — the closed set, the eight-primitive enumeration, the per-primitive post-handoff declaration, and the addition gate are the freeze.
- **§6.2 session-failure recovery** — new and correct: session failure ≠ task failure; session state and task state are separate; re-dispatch preserves task-scoped budgets, idempotency, retry history; at most one unfenced session may write; late session writes are rejected. This closes a real gap in roadmap8.1 where "harness session ends" was implicitly treated as "task proceeds."
- **§10.1 session states separate from task states** — the state machine now correctly shows `STARTING | RUNNING | RETURNED | CRASHED | TIMED_OUT | FENCED` as session states distinct from task states.
- **§10.3 Studio vs Miniapp effect-journal separation** — the two journals are declared separate authority domains. K5–K8 belong to the Miniapp; the Studio journal is Studio control-plane state. They share field names but not authority.
- **§14 hard invariants 13–17** — Kernel path protection, no live Studio dependency, Studio-vs-Miniapp receipt separation, version drift voids approval, session failure ≠ terminal task failure. These invariants make the new material enforceable.

No new primitive. No new plane. No new authority domain. The roadmap's structure is unchanged; the Kernel is the only substantial new contract, and it is closed.

---

## 3. The Kernel freeze — confirmed

The question the review was asked to answer was specifically whether the Kernel is frozen. It is. Confirmation:

| Freeze property | Where defined | Status |
|---|---|---|
| **Closed set** — exactly eight primitives, enumerated | §3.7.1 | ✅ |
| **Explicit exclusions** — what is not in v0 and will not be added casually | §3.7.3 | ✅ |
| **Post-handoff behavior per primitive** — embeddable / Miniapp-owned persistence / no live Studio | §3.7.1 | ✅ |
| **Versioning** — SemVer post-1.0, exact pins pre-1.0, 6-month deprecation | §3.7.4 | ✅ |
| **Distribution** — canonical Go module, `go.mod` pins, digest recording | §3.7.4 | ✅ |
| **Ownership** — one designated Kernel Owner | §3.7.4 | ✅ |
| **Enforcement** — conformance + import lint + path protection + PR review | §3.7.5 | ✅ |
| **Addition gate** — eight-condition process for any new primitive | §3.7.6 | ✅ |
| **Path protection** — Kernel-owned paths excluded from agent scope | §3.6 rule 7, §8.3 | ✅ |
| **Source protection** — registry-maintained, Owner-controlled changes | §3.6 rule 7 | ✅ |
| **Runtime contract binding** — Kernel version/digest/conformance bound to approval | §5.4, §9.3 | ✅ |

This is the freeze. The Kernel cannot grow by convenience, cannot grow by reuse, cannot grow by agent recommendation, cannot silently change versions, and cannot be modified by an ordinary Miniapp task. Every addition requires an ADR and Owner ratification. Every Miniapp pins the exact version and primitive IDs it uses. Every version drift voids approval.

The eight primitives themselves are a defensible v0:

| # | Primitive | Irreducible? |
|---|---|---|
| K1 | Workload identity context | Yes — every Miniapp needs it; consistency matters |
| K2 | Tenant context | Yes — multi-tenant is non-optional |
| K3 | Grant/authorization contract | Yes — shared vocabulary prevents per-Miniapp grant dialects (enforcement is in Miniapp code, but the vocabulary is Kernel) |
| K4 | Miniapp audit/evidence sink | Yes — audit compatibility across Miniapps |
| K5 | Effect journal | Yes — the reliability primitive |
| K6 | Business-operation idempotency | Yes — coupled to K5 but logically distinct |
| K7 | Typed retry/backoff | Borderline — a common utility, but shipping it ensures consistency across Miniapps |
| K8 | Effect receipts | Yes — coupled to K5 but the receipt schema must be shared |

A reasonable argument could be made that K5+K6+K8 are one "effect safety" primitive with three aspects, or that K7 belongs in a "utility" module rather than a frozen Kernel. But since they are enumerated as separate contracts and the addition gate is strict, the count being eight versus six is not a structural concern. The closed set is the point.

---

## 4. Non-blocking clarifications (worth addressing but not blockers)

These are worth surfacing for the Owner's consideration before Phase 0 finalizes, but none is a structural or foundational blocker.

**C1 — §15.1 A1 (Box write path) remains the largest open item.**

§3.1 says "read-only Box event/poll bridge." §4.2 and §9.3 require writing plans and handoff packets to Box. The two are in tension. §15.1 honestly flags A1 as open and says *"largest integration assignment."*

The resolution is architectural, not just implementation: either (a) the Box bridge is read-only and a separate write-capable adapter (with its own scoped credentials) is added, or (b) the Box bridge is read-write and the §3.1 "read-only" language is corrected. Either works. The roadmap does not pick, but it correctly refuses to pretend the issue is closed. That is acceptable for a pre-Phase-0 roadmap.

**C2 — §3.7.1 "other explicitly supported stores" for K5–K8 is undefined.**

The Kernel ships a canonical Postgres store adapter. "Other explicitly supported stores" is mentioned but not enumerated. If a Miniapp uses MySQL, does the Kernel support it, or must the Miniapp implement the typed store interface itself? Both are viable answers, but the roadmap should state which before Phase 3 begins so Miniapp developers know the scope of their obligation.

**C3 — §14 hard invariant 11 ("every decision, refusal, and external effect is receipted") needs scope clarification.**

Per §3.7.2, Studio's receipts and Miniapp's receipts are separate. The invariant is true in the sense that every effect is receipted *somewhere*, but not in one unified log. This is the correct architecture for "Studio hands off Miniapps as ordinary software," but the invariant phrasing implies unification. A one-line clarification — "Studio control-plane effects are receipted by Studio; Miniapp business effects are receipted by the Miniapp's K8 receipts; neither observes the other after handoff" — would close the ambiguity.

**C4 — §3.6 rule 7 Kernel-path protection and legitimate Miniapp extension.**

If a Miniapp needs functionality that is *close to* a Kernel primitive but not actually covered by it (e.g., a provider-specific adapter that wraps the K5 effect journal with custom reconciliation logic), it must implement that in userland. It cannot "extend" the Kernel. This is architecturally correct — the Kernel is closed and Miniapps extend by composition, not by modification — but the roadmap should be explicit that "userland" is where all such extension lives. Otherwise the first Miniapp that "needs to modify the Kernel slightly" will be an argument.

**C5 — Kernel Owner as a single point of authority.**

§3.7.4 designates one Kernel Owner. For a small team this is fine; at scale it becomes a throughput bottleneck on Kernel additions. The Owner should be a named role with an explicit successor/acting-Owner rule, or the gate should allow a Kernel Review Board for v1+. Not urgent, worth stating.

None of C1–C5 requires a roadmap revision before Phase 0 begins. C1 must be resolved before Phase 2. C2 and C4 before Phase 3. C3 and C5 whenever the Owner chooses to clarify.

---

## 5. Structural soundness — the rest of the roadmap

The other §1–§17 material is unchanged from roadmap8.1 in substance and remains architecturally sound:

- Three planes, two loops, two meanings of done — correct and well-articulated.
- Box + Slack two-way — correct.
- Truth domains (Box / Postgres / GitHub / Slack / Fly) — correct.
- Prompt freezing, flexible command semantics, plan artifact — correct.
- Durable control loop, hybrid Box detection, idempotent discovery — correct.
- Skills, project Sprite, dependency-aware parallelism — correct.
- Autonomy and scope envelope — correct, now with Kernel pins.
- GitHub / deployment / handoff — correct, now with runtime-contract binding and live-Studio-dependency rejection.
- Durable state, exactly-once honesty — correct, now with explicit Studio-vs-Miniapp journal separation.
- Lessons from rpt.md, Doppel, SpriteGuard — correct and honest.
- Implementation roadmap Phases 0–6 — correct; Phase 0 and Phase 3 gain explicit Kernel freeze work.
- Validation and adversarial evaluation — correct; attack classes and hard invariants 13–17 now cover Kernel path/version/conformance attacks and session-failure recovery.
- Open items — honest.

The roadmap8.2 revision does not reopen any settled decision. It preserves the architecture and adds the Kernel contract that was the missing piece.

---

## 6. Final determination

**roadmap8.2 is approved.** The Kernel v0 is frozen. The five blockers from roadmap8.1 are closed:

- **B1** — execution primitives K5–K8 added to the closed set.
- **B2** — enforcement mechanism layered (path protection + import lint + conformance + provenance + PR review, with honest limits stated).
- **B3** — closed eight-primitive set with formal eight-condition addition gate.
- **B4** — versioning, distribution, ownership, and binding fully specified.
- **B5** — every primitive explicitly post-handoff-safe; live Studio dependency blocks handoff.

No new structural or foundational blocker. Non-blocking clarifications C1–C5 are recorded for the Owner.

**Recommended next step:** Phase 0 can begin. The C1 resolution (Box write path) should be the first order of Phase 0 work, since it is the largest open integration assignment and everything downstream depends on it. C2–C5 can be resolved as Phase 0 contracts are frozen.

**The Kernel freeze, in one sentence:** *Eight closed primitives — K1 workload identity, K2 tenant context, K3 grant contract, K4 audit sink, K5 effect journal, K6 idempotency, K7 typed retry, K8 receipts — all embeddable or Miniapp-owned-persistence, no live Studio dependency, exact-version pinned, conformance-tested, path-protected, and amendable only by Owner-ratified ADR. Miniapps extend by composition, never by modification. Anything outside these eight is userland.*

That is the freeze the review was asked to confirm. It holds.