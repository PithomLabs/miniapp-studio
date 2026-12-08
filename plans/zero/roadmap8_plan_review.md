Adversarial review: Roadmap8 as MVP
Not yet approved for implementation
Overall assessment: The architecture is directionally sound, and the plan is substantially aligned with the product we have defined. However, I found four foundational issues that should be resolved before implementation.

Importantly, I am not recommending a rewrite. The seven-phase structure and most of the technical decisions should remain intact.
1. What I approve
The following decisions are architecturally sound.
Area	Verdict
MVP scope and production-quality security	Accept
Postgres-native durable orchestration	Accept
DBOS only when independently justified	Accept
Separate Orchestrator and Generator	Accept
Box and Slack as human communication interfaces	Accept
OpenCode as initial coding-agent harness	Accept
Platform and user-managed Agent Skills	Accept
Persistent project Sprites and isolated worktrees	Accept
Dependency-aware parallel implementation	Accept
GitHub human-owned merge	Accept
Fly Machines deployment and human handoff	Accept
No business operations after deployment	Accept

In particular, W3–W5 correctly preserve the sequence of human-approved plans, agent implementation, human merge, and Studio deployment. 
roadmap8_plan.md

2. Four foundational issues
F1. The always-on Orchestrator needs an explicit polling and wake architecture
Structural blocker
The plan describes the Box bridge as a Sprite-based adapter with approximately 30-second polling and optional webhooks. It classifies polling as a one-shot background job. 
roadmap8_plan.md

But it does not fully specify:
- Who schedules recurring polling.
- How missed polling intervals recover after a restart.
- How the Box Bridge Sprite is awakened.
- How the system operates when Sprites sleep.
- How polling state and cursors are protected across multiple orchestrator instances.
This matters because Sprites can sleep when idle. Doppel's implementation explicitly uses external ticks to wake sleeping Sprites. 
doppel-main.md

Required architectural correction:

The always-on Studio Orchestrator owns the durable scheduler, polling schedule, cursor, leases and recovery.

The Box Bridge is a specialized gateway-access worker. It must be invoked or awakened by the Orchestrator when required.

Webhook delivery can accelerate detection, but polling remains the reconciliation mechanism.

A resident process inside a potentially sleeping Sprite must not be assumed to provide a reliable 30-second event loop.
F2. Autonomy policy must explicitly permit approved development work
Structural blocker
The plan currently states:
Trust stays confirm for every human decision surface (autonomous only where risk is none/read).

It also requires every workflow to carry risk, trust and placement classifications. 
roadmap8_plan.md

This needs reconciliation with our governing principle:

Autonomy within explicitly authorized scope. No more, no less.

A user-approved development plan must authorize the coding agent to perform the necessary in-scope development operations autonomously.

For example, after approval, it should be able to:
- Modify files in its isolated worktree.
- Install permitted development dependencies.
- Run tests and builds.
- Create commits and branches.
- Open a GitHub PR.
It must not autonomously expand the approved repository, permissions, deployment target or objective. It must never merge its own PR.

The plan must explicitly define a machine-verifiable execution scope containing repository, base revision, permitted paths, tools, network access, budgets, skill versions and authorized actions.

It must also incorporate the three policy sources we agreed upon:
1. Instructions in individual prompts.
2. Persistent user-managed business policies.
3. Agent-recommended policies, which require human authorization before activation.
Without this, the implementation could accidentally make autonomy so restrictive that the coding agent cannot accomplish its primary job.
F3. Remove unnecessary MiniappSpec orchestration coupling
Architectural blocker
W0P proposes adding a Planning section to MiniappSpec containing prompt, plan, task, generator and skill references. It also proposes including this section in the content hash. 
roadmap8_plan.md

I question this decision.

We already have separate concepts:
- MiniappSpec: canonical miniapp artifact contract.
- Studio Plan: proposed development work.
- Prompt bundle: original human instructions.
- GitHub: canonical code and version history.
- Studio Postgres: orchestration state and provenance.
Putting orchestration metadata into MiniappSpec unnecessarily couples the application contract to the agent workflow.

It also means a change in planning metadata could change the artifact digest without changing the actual miniapp behavior.

Recommendation: Keep planning metadata in Studio's durable records and the versioned plan envelope. Link everything through immutable identifiers and digests.

Do not modify MiniappSpec unless a concrete existing consumer demonstrates that the planning section genuinely belongs in its artifact contract.
F4. Define prompt-bundle discovery and grouping
Required design closure
The plan correctly supports flexible Box organization, multiple files, and arbitrary filenames.

However, it needs an explicit rule for interpreting multiple file changes.

Consider:
Box/
├── 01-build-crm.md
├── 02-webhook-requirements.md
├── architecture-notes.md
├── security-policy.md
└── customer-onboarding.md


The agent should be able to interpret numbering, references, hierarchy and natural-language relationships.

But Studio must know exactly which immutable file versions were supplied to a particular generation task.

I recommend:
1. Detect file changes using Box file identity and version/etag.
2. Apply a configurable settling window before freezing the intake snapshot.
3. Give the coding agent the complete relevant snapshot and ask it to identify logical tasks, ordering and dependencies.
4. Ask through Slack when task boundaries or dependencies cannot be established confidently.
5. Treat files arriving after the snapshot as subsequent work, not silent modifications to an existing task.
6. Never interpret filenames or folder movement alone as authorization.
This preserves user freedom without sacrificing deterministic provenance.
3. Additional MVP acceptance requirement
I would add one mandatory integrated acceptance scenario.

The plan has phase-level gates, but MVP completion should also prove one complete, connected journey:
1. Human submits instructions
   
   New Box files, including supporting documents and policies.
2. Studio detects and freezes the bundle
   
   Durable event, identity and content digests.
3. Coding agent investigates and plans
   
   Uses skills, understands dependencies and asks questions through Slack.
4. Human approves
   
   Through Box or Slack, bound to the exact plan revision.
5. Coding agent implements
   
   Isolated worktree, bounded concurrency, tests and evidence.
6. GitHub PR
   
   Agent submits; human reviews and merges.
7. Studio deploys
   
   Verifies the merged SHA and deploys to Fly Machines.
8. Human handoff
   
   Results and operational documentation delivered through Box and Slack.

The complete scenario must survive orchestrator restart, duplicate events, interrupted agent execution and ambiguous deployment outcomes without unauthorized operations or false success.

The six hard-zero security outcomes in the existing plan must remain mandatory. 
roadmap8_plan.md

4. What must not change
I explicitly recommend preserving:
- W0–W6 dependency ordering.
- Durable Postgres journal, outbox, leases, fencing and UNKNOWN quarantine.
- Tenant isolation from the first implementation slice.
- Box gateway-only access and read-only prompt ingestion.
- Slack signature verification, identity, replay protection and two-way messaging.
- Human approval of exact plan revisions.
- GitHub human-controlled merging.
- Fly Machines deployment verification.
- No ongoing business-process operations after handoff.
- All security and adversarial evaluation requirements.
The plan's DBOS decision is also reasonable: Postgres-native orchestration is the default, and DBOS must earn adoption through the existing ADR process. 
roadmap8_plan.md


5. Final architectural verdict
Roadmap8 implementation-plan review
4 corrections required
The overall product architecture is approved in principle, but the implementation plan should not yet receive implementation authorization.

Required amendments
- [ ] F1 — Durable always-on polling and Sprite wake architecture.
- [ ] F2 — Scope-bounded autonomous development permissions and policy resolution.
- [ ] F3 — Remove unnecessary MiniappSpec planning-metadata coupling.
- [ ] F4 — Explicit multi-file prompt snapshot and grouping semantics.
- [ ] Add the integrated end-to-end MVP acceptance scenario.

My recommendation: Amend plans/roadmap8_plan.md in place, preserving its seven-phase structure. Do not restart the architecture exercise or introduce another framework.

One review limitation: the supplied file references plans/roadmap8.md, including its 12 hard invariants, but that original 686-line source roadmap was not included in this upload. I have therefore reviewed the implementation plan against the stated product decisions and its own requirements, not independently certified every mapping to the original roadmap.

No implementation, live integration operations, model expenditure, migrations, commits or deployments are authorized by this review.


## deepseek

# Adversarial Review: `roadmap8_plan.md` against `roadmap8.md`

## Verdict

**APPROVED WITH AMENDMENTS.** No structural or foundational blockers. The plan faithfully implements the roadmap's seven phases, carries each phase gate forward as an explicit exit criterion, and correctly applies the A/B/C/D execution-class discipline — including the load-bearing correction that human waits and lifecycle supervision are Class D, not the A or B the naive reading would suggest. The reuse map is honest (it names what exists vs what is greenfield), and the class-D-substrate decision (Postgres-native, DBOS only if earned via ADR-001) is the correct application of the governing doctrine rather than a shortcut.

Eight amendments below are recommended before implementation. Three are substantive (F1, F2, F3) and should be resolved in writing; five are clarifying (F4–F8) and can be folded into the work-unit design notes. None requires re-architecting the plan.

---

## What the plan gets right

The plan is a rare artifact: it takes a 686-line architectural roadmap and produces an implementation plan that does not lose the roadmap's discipline. Specific strengths worth naming:

**1. Faithful phase mapping.** W0–W6 map 1:1 to roadmap8 Phases 0–6, and each work unit carries its gate as `roadmap8 Phase X gate` rather than restating it. This means the roadmap remains the authoritative specification for acceptance criteria, and the plan cannot drift from it without visibly disagreeing. This is the correct discipline.

**2. Class assignment is honest, not convenient.** The plan classifies every workflow A–D and — critically — assigns **Clarification wait**, **Awaiting-approval**, **Awaiting-merge**, **Implementation supervision**, **Deploy pipeline**, and **Staged rollout** to Class D. These are the workflows most likely to be misclassified as A or B by a naive reading. The plan explicitly cites `plans/mode.md:67` for the human-wait rule, which means it inherits the discipline rather than re-deriving it.

**3. Class-D substrate choice honors ADR-001.** The plan uses a Postgres-native durable execution substrate (journal, outbox, leases, fencing, UNKNOWN reconciliation) rather than jumping to DBOS. It explicitly keeps DBOS available as a fallback only if a slice earns it via the ADR-001 five-question test. This is exactly what ADR-001 prescribes — the default-reject posture applied to a new workload.

**4. W0P is scope-locked.** Adding Planning metadata to MiniappSpec could easily become an unbounded scope expansion. The plan pre-commits to "nothing else unless a foundational/structural blocker is demonstrated" and explicitly defines what that means (content hashing, validation soundness, approval binding). This is the right constraint.

**5. Reuse map is grounded.** The plan distinguishes reuse (sender, gateway, approve.Ceremony, lifecycle tests, deploy receipts, DBOS-if-earned) from greenfield (GitHub adapter, Slack adapter, Fly Machines backend, Box bridge, skills catalog, plan contracts, leases, reaper). Every claim cites either an existing source file or an explicit absence.

**6. The hard invariants survive.** Roadmap8 §14 lists 12 hard invariants. W3 covers injection, forgery, drift, and self-approval; W4 covers protected-branch and worktree isolation; W5 covers unmerged code and post-handoff ops. W6's adversarial suite closes the loop. All 12 invariants have at least one test.

**7. Risk section is specific.** "Webhook support unproven for Box" is not hedging — it names the fallback (W2 poll-correct regardless), the timing (W0 probes decide), and the mitigation (owner-tracked app approvals start at W0, not W2). This is the discipline the roadmap requires.

**8. Risks/open items adopt roadmap8 §15 defaults without re-litigating.** The plan says "adopted as assumptions from roadmap8 §15 unless W0 overturns" — which is the correct posture for a plan that must not reopen settled decisions.

The plan is not perfect. The findings below are substantive but bounded.

---

## Substantive findings (should be resolved in writing before W0 begins)

### F1 — The product boundary has shifted, and the plan and the owner's latest framing disagree

The owner's most recent message describes the vision as: *"the coding agent is the brain, the Miniapp Studio-generated miniapps are the hands, and Miniapp Studio as orchestrator of the two."*

This is **not** what roadmap8 specifies. roadmap8 §1 says:

> *"The coding agent creates or modifies miniapp software for any business domain... Studio deploys only the merged revision to Fly Machines. That deployment and handoff is the end of Studio's responsibility. Humans take over operation of the deployed miniapp. Studio is not a business-process runtime and does not perform ongoing customer transactions or business operations."*

And §2.2 explicitly excludes:

> *"Executing compositions of pre-existing miniapp capabilities as the primary meaning of a 'plan.' A plan is a software-development and DevOps plan."*

The plan correctly implements roadmap8. But roadmap8 implements a **different product** than the "miniapps are hands" metaphor describes.

The gap matters:

- **"Miniapps as hands"** means: miniapps are executors, plans are capability compositions, Studio is the runtime that dispatches them, the coding agent generates plans (or new miniapps) that the *miniapps* then execute. This is the RPA-runtime product.
- **roadmap8** means: miniapps are delivered software, plans are engineering plans, the coding agent builds and modifies miniapps, Studio deploys them, humans then operate them. This is the software-factory product.

These are different products with different demos, different judges, and different end-user experiences. Both are legitimate. Only one is what roadmap8 specifies.

**Why this is substantive, not cosmetic:** W3 classifies "Plan generation" and W5 classifies "Deploy pipeline" under the assumption that plans are DevOps plans. If the actual product is "miniapps as hands," then Phase 3 must build a plan-to-miniapp-execution loop that roadmap8 explicitly forbids, and the entire class assignment is wrong.

**Required amendment:** The owner must confirm which product roadmap8 specifies. If it is the software-factory product, the "miniapps as hands" framing in the latest message is stale and should not be carried into implementation. If it is the RPA-runtime product, roadmap8 must be revised before this plan is implemented.

**Recommended resolution:** roadmap8 as written is the software-factory product. The plan correctly implements it. The owner should confirm in writing that the software-factory product is the intended MVP, and the "miniapps as hands" language should be flagged as superseded.

### F2 — G15 (Attach/session-hold live verification) is not explicitly tracked

Roadmap8 §11.1 lists 14 readiness gaps from `rpt.md` that must be closed. W1 addresses G1–G14 and G16, but G15 — the Attach/session-hold emulation, which requires live verification and renewal behavior — is not named in W1 or W6.

The plan does mention "DB leases/fencing for project Sprite and per-task workspace operations" and "multi-instance safe," but Attach-hold renewal is a distinct concern: the Sprite Tasks API hold expires after 30 minutes, and if renewal is not implemented, long-running sessions will silently drop.

**Why this matters:** roadmap8 §11.1 explicitly lists "Attach/session hold behavior is emulated and renewal/live behavior requires proof." If W1 does not include this proof, the session-hold path will be discovered to be broken at W4 (when the agent needs a long session) rather than at W1 (when the discipline is being established).

**Required amendment:** W1 must add a work item: "Prove Attach-hold behavior against a real Sprite; implement 30-minute renewal; verify hold persists across orchestrator restart. If renewal is insufficient for the longest observed implementation duration, extend to 60 minutes before shipping (B2-05 scope, as roadmap8 §11.1 references)."

### F3 — Behavior when the prompt changes *during* implementation is undefined

Roadmap8 §5.2 covers the case where the prompt changes *after a plan is generated*:

> *"If a prompt file or attached context changes after the plan is generated, the existing plan and any approval tied to the old prompt digest become stale. Studio marks them void/stale and requests a new plan. It does not silently apply the edited prompt to an already approved plan."*

The plan implements this correctly in W3: "any drift voids it."

But there is a second case: **what happens if the prompt changes after approval, during the implementation phase (W4), before the PR is opened?**

The plan does not specify. There are three plausible behaviors:

- (a) Abort the implementation immediately, void the approval, return to planning.
- (b) Continue the implementation against the frozen prompt (which the agent is already working from), treat the new prompt as a new task, and do not disrupt the in-flight one.
- (c) Pause implementation, ask the human via Slack which behavior they prefer.

Each is defensible. (a) is the safest but wastes work. (b) is the most efficient but creates a "race" where the human's prompt change and the agent's implementation diverge. (c) is the most human-respectful but adds latency and uncertainty.

**Why this matters:** Without an explicit decision, the implementation will resolve it by accident. If different developers implement different behaviors across W4's various code paths, the result is inconsistent semantics for a load-bearing workflow.

**Required amendment:** W4 must state the chosen behavior explicitly and add a test. Recommended: (a) for any prompt change to files already referenced by the approved plan; (b) for prompt changes to *new* files in the folder that the approved plan does not reference (these become new tasks, not perturbations). This split handles both "user corrects the prompt mid-implementation" (abort, don't guess) and "user adds a new prompt for the next task" (continue, don't interrupt).

---

## Clarifying amendments (fold into W0's design notes)

### F4 — W0P may be scope creep

W0P adds Planning metadata to MiniappSpec — a reference-by-digest to the plan, the prompt bundle, the generator identity, and the skills used. Roadmap8 §5.4 specifies that plans are versioned artifacts, but does not require the *spec* to carry plan references. The plan-level provenance could live in Studio's Postgres just as well.

Arguments for W0P:
- The spec travels with the code (in git, in the artifact manifest), so provenance survives outside Studio.
- When a deployed miniapp is audited months later, the spec carries the trail to its originating plan.

Arguments against W0P:
- It couples the spec schema to Studio's plan lifecycle, violating the separation that roadmap8 §2.2 insists on ("A plan is an engineering execution proposal, not a list of business transactions").
- It is not required by roadmap8.
- It must "land before W3 plan generation," which couples W0 to W3 in a way the phase ordering does not otherwise require.

**Recommended resolution:** Either defer W0P entirely (provenance lives in Studio Postgres, retrieved by spec hash when needed), or move it to W6 (hardening) rather than W0. W0P is a nice-to-have, not a W0 deliverable, and pinning it to W0's frozen envelope means the envelope cannot change in response to probe findings without re-doing W0P.

If W0P stays, the plan should add a paragraph justifying why spec-level provenance is necessary rather than Postgres-level.

### F5 — G1–G16 coverage table is missing

The plan says W1 covers G1–G16, but it does not enumerate which work item closes which gap. This makes coverage auditable only by reading both documents side-by-side, which reviewers will not do.

**Recommended amendment:** W1's description should include a small table mapping each G1–G16 to the specific work item and test that closes it. This is one extra page and makes the rpt.md coverage verifiable at review time.

### F6 — Frozen-prompt delivery mechanism is unspecified

W2 says "the generator gets frozen bundles" and W3 says "frozen prompt packages in, versioned plan + questions out" via the harness. But the mechanism — file drop? artifact egress? inline in the dispatch command? a dedicated HTTP fetch? — is not specified.

Roadmap8 §7.2 says "Durable context comes from Box snapshots, GitHub history, plan artifacts, and explicit project notes — not solely from an opaque agent session." This implies the frozen prompt is delivered as a file or artifact, not as session memory. But the delivery channel matters for security (a prompt delivered via HTTP could be intercepted; via file drop could be replayed; inline in the dispatch command could be in logs).

**Recommended amendment:** W2 or W3 should specify the frozen-prompt delivery mechanism and cite why it is preferred. My recommendation: the frozen prompt is delivered as a **content-addressed artifact** via the existing `fetch_artifact` egress pattern, with the digest included in the dispatch command. The generator fetches by digest, so a replayed dispatch that tries to deliver a different prompt fails the digest check. This reuses existing infrastructure (the fetch pattern is in the plan's reuse map) and inherits its audit properties.

### F7 — Box bridge Sprite provisioning not sequenced

W2 says "Box bridge adapter in a Sprite" but does not say who provisions the bridge Sprite or when. W1's lifecycle controller could handle it, but the sequence is implicit.

**Recommended amendment:** W1 should state: "The Box bridge Sprite is provisioned by the lifecycle controller at project onboarding. Its lifecycle is the same as the project Sprite (provision/describe/destroy). The bridge's access is scoped to the configured Box prompt folder and no other Box paths." This clarifies that the bridge is not a per-task sprite (too expensive) and not a shared sprite across projects (insufficient isolation).

### F8 — Mutex + leases coexistence is unclear

W1 says "Wire exactly one production `NewLifecycle`" (inheriting the existing single-mutex design) and also "Implement database leases/fencing for project Sprite and per-task workspace operations; ensure multi-instance orchestrator safety."

These are not obviously compatible. The existing single-mutex serializes all lifecycle transitions across all sprites in one process. Database leases serialize across processes but allow concurrent transitions on different sprites. If both are active, either:
- (a) The mutex becomes redundant (leases replace it), or
- (b) The mutex remains as a fast in-process check and leases are the authoritative cross-process safety, or
- (c) The mutex is kept for some operations (e.g., checkpoint creation) and leases for others.

**Recommended amendment:** W1 should state which pattern is intended. My recommendation: leases replace the mutex for lifecycle transitions; a per-sprite mutex remains as an in-process optimization for concurrent same-sprite operations. The plan should name this so the implementation is not ambiguous.

---

## Structural assessment

No blockers.

- **Architecture:** the plan's components map cleanly to roadmap8's architecture. Studio orchestrator on Fly Machine, agent generator on project Sprite, Box bridge on a separate Sprite, Box + Slack as human surfaces, GitHub as code truth, Fly Machines as delivery target.
- **Phases:** W0–W6 map 1:1 to roadmap8 Phases 0–6, and each gate carries forward the roadmap's gate.
- **Test coverage:** all 12 hard invariants from roadmap8 §14 have at least one test in W3–W6.
- **Class assignment:** all Class D assignments are correct under ADR-001's doctrine. No workflow with a durable wait is misclassified as A/B/C.
- **Reuse vs greenfield:** the reuse map is grounded (cites existing files); the greenfield list is honest (names what does not exist).
- **Security model:** the plan inherits roadmap8's security model (Postgres authority, Box/Slack command surfaces, digest-bound approvals, no post-handoff ops) without weakening it.
- **Risk discipline:** the risks are named and the mitigations are concrete.

The plan is structurally sound. It is not yet fully specified in three places (F1, F2, F3) and would benefit from five clarifications (F4–F8), but none of those is a blocker to beginning W0.

---

## Approval conditions

The plan is approved for W0 to begin. The following must be resolved in writing before their respective downstream work units begin:

| Finding | Must be resolved before |
|---|---|
| **F1 (product-boundary confirmation)** | W0's plan-freeze step (before W1 begins, because W3 and W5 depend on the answer) |
| **F2 (G15 Attach-hold tracking)** | W1 exit gate |
| **F3 (prompt-change-during-implementation behavior)** | W4 entry (design decision can be recorded in W0's contracts freeze) |
| **F4 (W0P justification or deferral)** | W0 exit (the work unit lands or does not) |
| **F5 (G1–G16 coverage table)** | W1 entry (added to W1's description) |
| **F6 (frozen-prompt delivery mechanism)** | W2/W3 boundary (design decision recorded in W0) |
| **F7 (Box bridge provisioning)** | W1 entry (added to W1's description) |
| **F8 (mutex + leases pattern)** | W1 entry (design decision recorded before code) |

---

## The one concern that would change the verdict

**F1 is the only finding that could become a structural blocker.** If the owner confirms that "miniapps as hands" is the intended product rather than "miniapps as delivered software," then roadmap8 is the wrong roadmap and the plan correctly implements the wrong thing. In that case, the plan is approved against roadmap8 but blocked against the actual product vision — and the roadmap must be revised before any work begins.

My reading of roadmap8's product boundary — the explicit exclusions in §2.2, the "hand off to human after deployment" language in §1 and §9.3, and the "plans are DevOps plans not capability compositions" statement — is that roadmap8 is the software-factory product. The "miniapps as hands" framing in the owner's latest message is likely aspirational framing from earlier conversations, not the current specification. But this should be confirmed before W0 begins.

If confirmed (software-factory product is the intended MVP), the plan is approved with amendments F2–F8 as noted.

If not confirmed (RPA-runtime product is intended), then roadmap8 must be revised first, and the plan should be re-reviewed against the revised roadmap.

---

## Final note

The plan is among the strongest documents in the project's planning history. It does not carry the optimism of earlier plans; it does not hide gaps; it does not conflate framework discipline with feature delivery. It reads as a plan written by someone who understands that the roadmap's §14 hard invariants are load-bearing, not decorative — and that the plan's job is to make them enforceable, not to assume they will hold.

The eight findings are all resolvable in the W0 freeze step. None requires reopening the plan's structure. The discipline the roadmap demands — every phase gated on real evidence, every workflow classified A–D, every approval digest-bound, every external effect reconciled — is present in the plan.

**W0 is authorized to begin pending the F1 confirmation.** Everything else can be resolved in the W0 contract freeze as the probes reveal what is true.

The roadmap8_plan.md plan is approved. The F1 confirmation is the only open question that could invalidate it.