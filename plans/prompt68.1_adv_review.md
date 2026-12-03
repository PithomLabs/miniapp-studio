# Adversarial Review: prompt68.1_plan.md — Structural Blockers and Remediation

**Target:** [prompt68.1_plan.md](/home/z/my-project/upload/prompt68.1_plan.md), reviewed strictly against its assignment [prompt68.md](/home/z/my-project/upload/prompt68.md) (including the mandatory Class B/C Addendum) and the frozen architecture [roadmap8.3.md](/home/z/my-project/upload/roadmap8.3.md).
**Mandate:** structural or foundational blockers only, each with remediation.
**Continuity:** this is the revision review following [prompt68_adv_review.md](/home/z/my-project/download/plans/prompt68_adv_review.md) rev 2. All five prior blockers (B1–B5) and all six non-blocker amendments are verified incorporated — §1 records where each landed, so the Owner does not need to re-derive it.
**Date:** 2026-12-03. Markdown only.

---

## Verdict

**The revision is faithful: every prior blocker and amendment landed, and the plan remains conformant to the frozen roadmap. Three new structural blockers (N1–N3) remain — all gating/authority ambiguities, not architecture defects. They matter because they break the plan's own §0 determinism goal ("two coding agents following it do not independently invent different dispatch, authorization, execution, or recovery models"): each leaves a load-bearing gate or permission undefined enough that two implementers can legitimately diverge. All three are plan edits.**

## 1. Prior blockers — verified incorporated (continuity record)

- **B1 real-client proof** → §4.5 mandatory real-client bidirectional acceptance; WU-MCP0 transport spike with a real client before any MCP code (M1 gate); WU-MCP2/M3 T3 = real end-to-end task cycle. ✔
- **B2 dispatch pull model** → §4.2 six-operation pull/claim contract, §4.3 claim/lease/fencing/workspace rules, §4.4 sequence, M3 requires the agent to "observe cancel." ✔
- **B3 sandbox execution** → D7 disposition + explicit optional WU-SBX with provider-capability proof, §2.6 four-execution-domain split, M9. ✔
- **B4 mandated enumerations** → §10.5 matrix now covers B timeout/cancellation, K3-at-entry, rerun-without-duplicate, C duplicate submission, C cancellation, the persistence/migration layer, admission/approval binding, the generated-app row, and a justified N/A row; §11.4 adds the mandated duplicate-approval-delivery and revocation recovery tests. ✔
- **B5 dangling D6** → retired; T1/T2/T3 normative in §15 with "N/A only with a specific reason." ✔
- **Amendments 1–6** → WU-SEC decoupled from D4 (§13 WU-SEC, §16 rule 6); read/write key classes with tool-guard agreement (§4.7); cron-status and migration-version introspection examples (§7.3); dependency source-verification as a WU-RTD gate (§11.5(a)); M5 verdict made evidence-derived with the D1/D2 rows subsumed into §10.5; §12.3 states the platform-capability purpose. ✔

## 2. New structural blockers

### N1 — The B/C COMPLETE gate is defined three incompatible ways; Class D is silently hostage to unrelated work units

**Finding.** §16 rule 4 and §14 M5 make the WU-BC verdict the gate for WU-RTD implementation. But §18.3 defines B/C COMPLETE as additionally requiring "the A/B/C generated-Miniapp demonstrator passes" — and the demonstrator is WU-MNP, which depends on WU-GEN + WU-SEC + WU-INT + WU-SKL. WU-BC's own acceptance ("B/C fixture operations work in generated Miniapp") and its T3 ("fixture-backed generated Miniapp B tick and C batch") likewise require WU-GEN output, while WU-BC declares "Dependencies: none for Kernel-level fixes," and §10.5 assigns the demonstration row to WU-MNP. So the same verdict is simultaneously (a) WU-BC's output, (b) gated on WU-GEN, and (c) gated on WU-SEC/WU-INT/WU-SKL. Consequences: the critical path is non-deterministic — one implementer may declare B/C COMPLETE when matrix rows pass, another waits for the whole demo stack — and Class D implementation, the plan's stated primary remaining runtime objective, is chained to secrets, introspection, and skills work that the assignment never made prerequisites. The addendum itself frames the dependency as B/C *safety* before WU-RTD, not the demonstrator.

**Remediation.** Define the verdict once and reference it everywhere: (1) **B/C runtime verdict** = every applicable §10.5 row complete + Memory/PG16/PG18/`-race` evidence — this alone is the M5 gate for WU-RTD implementation; (2) **generated-app demonstration** = WU-MNP/M7 acceptance, explicitly excluded from the verdict. Move "B/C fixture operations work in generated Miniapp" out of WU-BC acceptance into WU-MNP; either re-scope WU-BC's T3 to the kernel-level fixture harness or list WU-GEN as an explicit T3-only dependency. Align §13 WU-BC, §14 M5, §16 rule 4, and §18.3 to the single definition.

### N2 — Durable cancellation may silently amend the frozen K5/K6 contract; the §3.7.6 trigger is never addressed

**Finding.** Roadmap8.3 §3.7.1 freezes K5's terminal outcomes to exactly `CONFIRMED`/`FAILED`/`UNKNOWN`, and its header plus §3.7.6 require the ADR/Owner gate for any material Kernel contract change ("the Kernel cannot expand by … implicit implementation drift"). The plan introduces `cancel_requested` and terminal `canceled` (§1.3 D2, §10.2) "using the existing idempotency/effect store contract," and §8.3 places durable cancellation "in the K6 outcome/state path" — but never states at which layer the new states live or whether a new terminal outcome in the K5/K6 public vocabulary would be triggered. As written, one implementer may add a `canceled` terminal outcome to the effect store — an unratified frozen-contract change; another may represent cancellation purely as minirun lifecycle state — no contract change. The plan sets the stop-and-ADR rule for Class D composition (§2.3) but omits it for WU-BC's cancellation design, which is the unit most likely to touch the frozen vocabulary.

**Remediation.** Pin the representation in §10.2: durable cancellation lives in the minirun tick/batch lifecycle and cursor states (the non-frozen runtime layer); effects already in flight resolve only through the existing terminal outcomes — a typed cancel reason on `FAILED`, or `UNKNOWN` → reconciliation — never a new K5/K6 terminal value; no new public Kernel API or accessor. Add an explicit §3.7.6 trigger to WU-BC: if any implementation step requires changing the frozen K5/K6 public vocabulary, stop and file the ADR before proceeding.

### N3 — Agent-invocable lifecycle-mutation and messaging tools have no actor/permission-class matrix

**Finding.** §4.6 lists `conversation.create`, `message.send`, `build.create`, and `build.cancel` among guarded agent lifecycle tools, and §4.7 defines read-only vs scoped-write *key classes* — but never says which *actor* may call each mutation. Roadmap8.3 §3.3 forbids the generation-plane agent from mutating orchestrator lifecycle state, and §4.7's own attribution rule (no impersonation, no self-answering `question.answer`) implies actor semantics are load-bearing. As written, an assigned worker agent could cancel a build it does not hold, and an agent could create a conversation or send a message whose attribution to the human is unpinned. The guard framework exists ("explicit per-tool capability mapping"); the authorization matrix does not.

**Remediation.** Add a per-tool actor × key-class matrix to §4.6/§4.7: agent keys may call the `agent.*` operations and `agent.ack_cancel` (self-assignment only); `build.cancel`, `build.create`, `conversation.create`, and `message.send` are owner-class-key operations, or require explicit audited owner delegation with recorded attribution; extend the question-attribution rule to message sending. Add WU-MCP2 adversarial tests: an agent key cannot cancel a build it does not hold and cannot create owner-attributed conversations/messages; every denial is receipted.

## 3. Minor amendments (fold in with N1–N3; one line each)

1. `WU-KEFFECT`/`WU-RTB/C` (§11.5, WU-RTD dependencies) are undefined in this plan — cite their defining document (`plans/mom_n_pop_primitives_plan_v2.md`) or add one-line definitions, so the reference is resolvable.
2. §4.6 `conversation.stream` should be specified as cursor-bounded polling continuation, not server push, to avoid contradicting §4.1's no-server-initiated-request rule.
3. Pin `agent.submit_result` redelivery semantics: exact duplicate (same idempotency key and payload digest) → idempotent success; conflicting payload under the same key → rejected. §4.2's "reject … duplicate/conflicting result payloads" currently reads as rejecting both.

## 4. Checks that passed (foundational, verified against assignment and frozen roadmap)

- **Structure:** all 14 prompt-required sections plus the addendum matrix and verdict are present and in order; planning-only boundary held (§0.2); evidence rule requires target-commit re-verification (§0.3, §16 rule 9).
- **Frozen boundaries held:** K1–K8 unchanged, `kernel/pgstore` as the only adapter, no DBOS/scheduler/workflow engine, MCP as adapter over canonical services with no direct Neon access, approval/merge/deploy and `artifact.decide` unexposed, no SQL/shell/FS/Fly tools, secrets never in agent environment, post-handoff monitoring tripwire (§7.1, §16 rule 7), Class A-only interpreter until runtime proof (§8.1).
- **Honesty rules:** Sandbox secret injection deferred pending provider proof rather than improvised (§6.3, WU-SBX steps 4/6); external scheduler status reported `unknown` unless telemetry is connected (§7.2); Fly App vs Sandbox secret distinction explicit (§2.6).
- **Real-proof gates:** M1 gates all MCP code behind a real-client transport decision; T3 is defined normatively and required at every genuine external boundary; the evidence-bundle contract (§15) forbids green claims from partial runs.

## 5. Approval statement

**Approved as the planning baseline direction; three blockers must be pinned before the plan is execution-deterministic.** N1 lands in §13/§14/§16/§18.3 (single verdict definition); N2 in §10.2 plus a WU-BC §3.7.6 trigger step; N3 in §4.6/§4.7 plus WU-MCP2 tests. All three are plan edits — no architecture change, no frozen-boundary change. After remediation, re-issue the plan and re-run only the gate-definition and MCP-authority checks; no re-review of the other sections is required.
