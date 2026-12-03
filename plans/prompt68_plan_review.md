## deepseek

# Adversarial Review: `prompt68_plan.md` against `prompt68.md`

## Verdict

**NOT APPROVED. Three foundational blockers must be resolved before implementation can begin.**

The plan correctly reuses existing infrastructure, correctly freezes the Kernel, correctly treats WU-RTD as planning-only, and correctly applies the addendum's mandate to audit Class B/C before treating Class D as the remaining priority. The source-cited coverage matrix in Addendum A is honest and specific. The work units are reasonable in scope.

But the plan has three structural gaps that a competent implementer would discover only after building half of WU-MCP1/2, at which point the rework cost is high:

1. **The bidirectional MCP interaction model is defined for only one direction.** The prompt explicitly requires both directions and explicitly warns against assuming MCP can push to a client. The plan does not define how Studio hands work to a local agent.
2. **The dependency ordering between Class B/C remediation (WU-BC) and Class D (WU-RTD) is not explicit.** The prompt's addendum requires this ordering to be stated; the plan lists both work units but leaves the ordering implicit.
3. **D1 and D2 are surfaced as Owner decisions without recommendations.** The prompt says "Do not ask the Owner routine questions. Make grounded recommendations." The plan makes no recommendation on either, and WU-BC cannot proceed without them.

Five non-blocking items are listed at the end for completeness but do not require resolution before implementation.

---

## Blocker 1 — Studio→local-agent dispatch is undefined

### What the prompt requires

prompt68.md §2.1 is explicit:

> *"Distinguish between:*
> 1. Agent-initiated MCP requests to Studio.
> 2. Studio's task dispatch and lifecycle control of the agent.
>
> **Do not assume an MCP server can spontaneously control a client-side agent. Define an actual, testable interaction model for both directions**, reusing the existing harness/gateway contracts where appropriate."

### What the plan provides

**Agent→Studio** is thoroughly specified. §3's diagram shows `agent ──MCP tools──▶ Studio canonical tools`. §4 lists read tools (`build.packet`, `conversation.stream`, `spec.get`, etc.) and write tools (`conversation.create`, `message.send`, `build.create`, `build.cancel`). WU-MCP1 and WU-MCP2 plan these as thin wrappers over canonical Studio tools. This direction is clear.

**Studio→agent** is asserted but not defined. The plan says:

- §3: *"Studio→agent: durable command dispatch + lifecycle (assign/continue/cancel/status/fetch) with exactly-once rows and gateway acks."*
- §4: *"Lifecycle ops: task create/status/cancel mirrored on `transitionBuild` edge table; **gateway-owned builds ineligible for local ops (B0 rule)**."*

Both statements reference the **existing HMAC gateway**, which is the transport for remote Sprite-based agents. Local MCP-connected agents (Claude Code, Cursor, Codex) have no HMAC gateway — they speak MCP, which is client-initiated by protocol design. The "gateway acks" path is inapplicable to them.

What the plan does not answer:
- How does a local agent learn that a build is ready for it to implement?
- Is the model pull (agent polls `get_next_build` via MCP) or push (something wakes the agent)?
- If pull, what is the polling contract, backoff, and idempotency?
- If push, what is the channel — a separate local daemon, a WebSocket, a file drop, or something else?
- When the agent finishes, how does it signal "I'm done with this build" without holding the build lock forever?
- If the agent crashes mid-build, how does the build return to a claimable state?
- When Studio needs to cancel or redirect an in-flight local agent, how does that signal reach the agent?

§2 mentions *"local B0/B1 manual bridge"* and §3 says *"gateway-owned builds ineligible for local ops (B0 rule)"*. These reference an existing B0/B1 flow, but the plan does not describe how it works or how it applies to MCP-connected agents.

### Why this is a foundational blocker

Without this defined:
- **WU-MCP1 can be implemented** (read tools work regardless)
- **WU-MCP2 cannot be correctly implemented** (its `build.create` and `build.cancel` tools are defined relative to an undefined dispatch model — "what does `build.create` actually trigger?")
- **Every subsequent work unit inherits the ambiguity** (secrets scaffold, introspection, skills, B/C remediation all assume a working local-agent loop)

Two implementers reading the current plan would build two different systems: one where the agent polls, one where the user manually triggers per build. Both are plausible. The plan does not pick.

### How to address it

Add a new subsection to §4 titled **"Studio→local-agent dispatch model"** with:

1. **A chosen mechanism** — one of:
   - **(a) Pull**: local agents poll `get_next_build(agent_capabilities)` via MCP. Cheap, simple, works with any MCP client. Server provides backoff hints. Build claims are lease-based with fencing so abandoned claims re-enter the pool.
   - **(b) Push via local daemon**: a small Studio-provided local daemon runs alongside the agent, receives commands from Studio (over the existing gateway protocol or a simplified local variant), and forwards them to the agent. More complex; requires the daemon to be installed.
   - **(c) User-mediated**: the user manually tells the agent which build to work on. Zero infrastructure; poor UX.

   Recommend **(a)** as the default for local-first. Note that (b) is a plausible Phase-2 upgrade if polling proves inadequate. (c) is acceptable as an interim but should not be the architectural answer.

2. **The concrete tool**: if (a), define `get_next_build` with claim semantics, lease duration, fencing token, and heartbeat contract. Add to WU-MCP2's tool list.

3. **The interaction loop**, drawn end-to-end:
   ```
   User → message.send → Studio (build ready)
   Agent → get_next_build → Studio (build assigned, lease acquired)
   Agent → (implements locally)
   Agent → report_progress → Studio
   Agent → submit_result → Studio (lease released)
   Studio → (validates, advances state)
   User → conversation.stream (sees progress)
   ```

4. **The fencing tests**: what happens if agent A claims build X, crashes, and agent B claims it while A is still running? The existing kernel has fencing infrastructure; the plan should state how it extends to local agents.

5. **Amendment to WU-MCP2** to include the `get_next_build` tool and the interaction loop tests.

This is the single highest-priority fix. Until it exists, WU-MCP2 is not implementable.

---

## Blocker 2 — WU-BC ↔ WU-RTD dependency ordering is not explicit

### What the prompt requires

prompt68.md Addendum §7:

> *"If the audit finds a B/C correctness or safety gap, identify the smallest prerequisite remediation and place it **before or alongside WU-RTD** in the plan, **with explicit dependency ordering**."*

The addendum's §6 also says *"Ensure the generated Mom-n-Pop reference Miniapp exercises at least one representative Class B operation and one representative Class C operation, alongside the planned Class A and Class D examples."* And §7 again: *"Do not silently move missing B/C functionality into WU-RTD."*

### What the plan provides

The plan's Addendum A concludes **"B/C NEED REMEDIATION"** with three specific items (K3-on-tick, cancel API, class binding). WU-BC is added to §11 as the work unit that closes these.

But §11's WU list does not state whether:
- WU-RTD implementation must wait for WU-BC to be complete
- WU-RTD and WU-BC can run in parallel
- WU-RTD's dependency list (which references `WU-KEFFECT` and `WU-RTB/C "done per status — verify-elsewhere"`) subsumes WU-BC or is orthogonal

§14 R-b says *"WU-RTD implementation unauthorized — Class D slice cannot start."* But this is about authorization, not dependency. It does not say whether WU-RTD depends on WU-BC.

Two readings are consistent with the current text:
- **Reading A**: WU-RTD depends on WU-RTB/C (existing runners) but not WU-BC (remediation), so they can proceed in parallel.
- **Reading B**: WU-RTD depends on WU-BC because the addendum says B/C must be complete before Class D is "the remaining priority."

The prompt is unambiguous that the addendum requires **explicit** dependency ordering. The current plan provides none.

### Why this is a foundational blocker

Without explicit ordering:
- **Milestone ordering is ambiguous** — M5 (B/C COMPLETE) and M6 (Skills + RTD plan) have no stated relationship
- **If Reading A is wrong and Reading B is right**, implementing WU-RTD before WU-BC would produce Class D work built on top of unresolved Class B/C semantics — the exact "silently move missing B/C into WU-RTD" pattern the addendum forbids
- **If Reading B is wrong and Reading A is right**, the plan over-sequences work and loses parallelism that was legitimately available
- **Verification is impossible** — a reviewer cannot determine whether the plan satisfies the addendum's requirement because the plan doesn't state the answer

### How to address it

Add explicit dependency language to §11 WU-RTD:

> *"WU-RTD (planning): Depends on WU-KEFFECT and WU-RTB/C (verify-elsewhere). **Implementation of WU-RTD does not require WU-BC completion, because the Class D runtime uses the claim-due/adopt pattern from `batch.go` (which WU-BC does not modify), not the B/C runner code paths WU-BC corrects. WU-BC and WU-RTD can proceed in parallel.** However, the B/C COMPLETE verdict (M5) must be reached before the Mom-n-Pop reference Miniapp demonstrates all four classes end-to-end, because the B/C class demonstrators are part of the same Miniapp."*

Or, if Reading B is correct:

> *"WU-RTD implementation depends on WU-BC completion. WU-BC must reach verdict B/C COMPLETE before WU-RTD planning transitions to implementation. This is because the addendum's audit-and-remediate mandate precedes treating Class D as the remaining runtime priority, and Class D's acceptance test uses Miniapp effects that share B/C semantics."*

Either is acceptable. The plan must pick one and state it. The current silence is the blocker.

---

## Blocker 3 — D1 and D2 are surfaced without recommendations

### What the prompt requires

prompt68.md §5:

> *"Do not ask the Owner routine questions. **Make grounded recommendations**, state assumptions, and identify only genuine blockers."*

And the broader §6 decision standard:

> *"Do not ask the Owner routine questions."*

### What the plan provides

§1 Executive recommendation lists *"Decisions needed from Owner: (D1) K3 authorization on tick/batch entry: add gate vs document attributed-but-unauthorized; (D2) batch cancel API + `canceled` cursor status (migration + CHECK change)."*

§14 R-a: *"D1/D2 undecided blocks WU-BC completion and B/C COMPLETE verdict."*

The plan identifies these as blockers. But it provides **no recommendation** on either:
- D1: *"add gate vs document attributed-but-unauthorized"* — no preference stated
- D2: *"batch cancel API + `canceled` cursor status"* — no argument for or against

The prompt explicitly says: when you encounter a decision, make a recommendation. The plan's silence converts what should be a strong engineering recommendation into an Owner questionnaire.

### Why this is a foundational blocker

Two consequences:

1. **WU-BC cannot proceed** — §11 says *"WU-BC remediation (R1–R3): Deps: D1, D2 decisions."* If the plan has not recommended a default, the Owner must decide *from scratch*, which converts a decision that a competent engineer should resolve into an Owner bottleneck.

2. **The plan is internally inconsistent** — §14 claims *"No other blockers"* after R-a and R-b, but R-a is entirely a plan-authoring artifact, not an actual decision the Owner needs. If the plan recommended D1 and D2 (as the prompt requires), R-a would not exist as a blocker.

The prompt's addendum §5 is even more explicit about D1 and D2 specifically:

> *"K3 authorization checks at the required execution/effect boundaries"* (Class B)
> *"cancellation, authorization revocation, concurrency conflicts, and stale-worker fencing"* (Class C)

Both requirements are stated. The plan's job is to recommend how they're met, not to ask.

### How to address it

Replace D1 and D2 in §1 with concrete recommendations:

**D1 (recommended: add K3 gate on tick/batch entry)**:
> *"Add K3 authorization gate at tick and batch entry, not only at the effect boundary. Rationale: the prompt's addendum requires 'K3 authorization checks at the required execution/effect boundaries' — the tick itself is an execution boundary because claim/lease/retry-budget allocation is a resource commitment. The existing inside-handler K3 via `DoEffect` is insufficient because a revoked agent could consume retry budget on non-effectful paths. Cost: one K3 evaluation per tick/batch entry (cheap — same infrastructure). New tests: revoked-agent-tick refused, revoked-agent-batch refused at entry. This is the smaller of the two costs; the alternative (documenting attributed-but-unauthorized) violates the addendum's explicit requirement."*

**D2 (recommended: add batch cancel API + migration)**:
> *"Add batch cancel API and `canceled` cursor status. Rationale: the prompt's addendum requires 'cancellation, authorization revocation, concurrency conflicts, and stale-worker fencing' for Class C. The existing `running|completed|aborted` CHECK lacks `canceled`, and the ctx-cancel path only aborts the run without writing durable state. Migration: one migration adding `canceled` to the CHECK. New API: `CancelBatch(batch_id, reason)` with state transition guard. New tests: cancel-mid-batch leaves partial results inspectable, cancel-during-effect reconciles via K5, cancelled batch cannot be resumed."*

With these recommendations in the plan, R-a evaporates as a blocker (the Owner confirms or overrides the recommendations, but the plan is unimplementable without them — which is exactly what the prompt means by "make grounded recommendations"). WU-BC proceeds on the recommended defaults.

---

## Non-blocking items worth addressing before implementation

These do not gate approval but will need to be resolved before the relevant work units are scheduled.

### N1 — Fly Sandbox execution is neither planned nor explicitly deferred

prompt68.md §2.5 requires a "minimal trust and execution model" for Studio-generated Miniapps in Fly Sandbox, and §5 of planning principles says *"No OpenCode-on-Fly-Sandbox implementation in this assignment"* — but §2.5 is about executing the *generated Miniapp*, not the agent.

The plan §5 mentions *"Optional Fly Sandbox secret injection"* as a Taskfile target with insertion point at `wizard.Scaffold`, but no work unit exists for the execution model itself (admission → sandbox launch → evidence capture → teardown). §12 M3 tests `fly-sync(dry)` only, not execution.

**Recommendation**: Add an explicit deferral to §10 (Minimal Mom-n-Pop scope) or §11 that states *"Fly Sandbox execution of generated Miniapps is deferred to Phase N of roadmap8.3; prompt68 proves local execution only. The `fly-sync` Taskfile target is the sandbox secrets-planning scaffold, not execution."* This is a small addition that removes the ambiguity between "we plan to do this" and "we are deferring it."

### N2 — Skills discovery via MCP is not specified

prompt68.md §2.4 says *"Skills should be discoverable and reusable."* The plan §7 defines the artifact format and DAG composition but does not include MCP discovery tools (`list_skills`, `get_skill`). WU-SKL's purpose is *"artifact format spec + DAG composition guide + lead-to-payment example"* — no discovery mechanism.

Without discovery, a coding agent has no way to learn what skills are available, and "first-class skills" is a catalog that nobody can see.

**Recommendation**: Expand WU-SKL to include `list_skills` and `get_skill` MCP tools (read-only, allowlisted, redacted). Small addition; closes a completeness gap.

### N3 — D4 (genbuild lane disposition) has no recommendation

§2 says *"genbuild lane has zero production callers (dead)."* §14 lists D4 as a decision needed. WU-0 says *"record D4."* But the plan makes no recommendation.

The plan's own §2 evidence strongly suggests "delete" — zero production callers is about as clear a signal as exists.

**Recommendation**: Change D4 to a recommendation: *"D4 (recommended: delete genbuild lane). The lane has zero production callers per §2 source evidence; retaining dead code violates the prompt's 'simplest minimal solution' principle. WU-0 records the deletion."* If the Owner disagrees, the decision is overridden, but the plan does not defer a decision that the plan's own evidence resolves.

### N4 — MCP ADR is listed as "needed" but not scheduled

§13 says *"Needed: MCP ADR (new)."* But no work unit schedules it. Either it's small enough to be an implicit step in WU-MCP1, or it needs a WU of its own.

**Recommendation**: Add *"Write MCP ADR under `docs/adr/`"* as the first step of WU-MCP1. The ADR should be small (~1-2 pages: MCP adapter over canonical tools, no authority duplication, read-then-scoped-write surface, local transport choice). This makes the plan's §13 dependency explicit rather than implicit.

### N5 — The plan does not state what users type to connect a local agent

The plan describes the MCP adapter but not the user-facing UX for connecting an MCP client. For Claude Code, Cursor, and Codex, this is a configuration file (`.mcp.json` or equivalent). The plan §4 says *"Local transport + auth: Streamable HTTP first on loopback `net/http` server... stdio later only if a bundled client needs subprocess launch."* But it does not say what the user adds to their agent config.

**Recommendation**: Add one paragraph to §4 showing the exact `.mcp.json` (or equivalent) that a user adds for Claude Code, Cursor, and Codex. This is one of the most user-visible aspects of the plan and its absence would be discovered immediately by any implementer testing with a real client.

---

## Structural soundness of the rest of the plan

The following sections are architecturally sound and should not be reopened:

- **§2 verified current-state inventory** — thorough, source-cited, distinguishes existing from missing. The Addendum A coverage matrix is one of the strongest artifacts in the plan.
- **§3 target interaction architecture** — correct for the agent→Studio direction (the Studio→agent direction is Blocker 1).
- **§5 secrets experience** — correct pattern, reuses existing infrastructure, exact Taskfile commands specified.
- **§6 operational metadata** — correctly distinguishes Studio Neon from Miniapp PG, correctly uses existing tables, correctly scopes to dev/troubleshooting.
- **§7 skills model** — thin but directionally correct; N2 addresses the gap.
- **§8 Class A-D guardrails** — correctly per-operation, correctly identifies class-binding gap (R1).
- **§9 WU-RTD** — correct planning-only framing, correct PG-native approach, correct rejection of DBOS.
- **§10 minimal Mom-n-Pop scope** — correct restraint; the "do not port all 16 skills" call is correct.
- **§11 work units** — reasonable decomposition, correct reuse of existing code (modulo Blocker 2 dependency ordering and Blocker 3 recommendations).
- **§13 boundary review** — correct identification that MCP ADR is needed, correct preservation of frozen architecture.
- **§14 risks** — honest about verify-elsewhere on status-doc claims.

The Addendum A verdict **B/C NEED REMEDIATION** is correct and the three items are the right three.

---

## Conditions for approval

The plan is approved for implementation **conditional on resolving three blockers**:

| # | Resolution | Blocks |
|---|---|---|
| **Blocker 1** | Define Studio→local-agent dispatch model (recommend: pull via `get_next_build` MCP tool; document lease/claim/fencing semantics) | WU-MCP2, all subsequent work units |
| **Blocker 2** | State explicit dependency ordering between WU-BC and WU-RTD (recommend: parallel, with joint acceptance at M5+M6, because Class D uses claim-due/adopt patterns WU-BC does not modify) | WU-RTD scheduling; addendum compliance |
| **Blocker 3** | Provide grounded recommendations for D1 and D2 (recommend: both as "add the gate/API") | WU-BC start; §14 R-a as stated |

Non-blocking items N1–N5 should be addressed in the same revision but do not require a second review pass.

With these three blockers resolved, the plan is complete and ready for implementation authorization. Without them, two competent implementers would build different systems, the addendum's explicit requirement is not satisfiable, and the plan's own §14 misidentifies a plan-authoring gap as an Owner-blocking decision.

---

## The one-sentence summary

**The plan is well-researched, correctly scoped, and honest about B/C gaps; it needs one architectural decision (Studio→agent dispatch), one ordering decision (WU-BC ↔ WU-RTD), and two recommendations (D1, D2) before it can be implemented — none of which requires reopening the frozen roadmap, and all of which a competent engineer should be able to resolve today.**


## Z

# Adversarial Review: prompt68_plan.md — Structural Blockers and Remediation

**Target:** [prompt68_plan.md](/home/z/my-project/upload/prompt68_plan.md), reviewed strictly against its assignment [prompt68.md](/home/z/my-project/upload/prompt68.md) (including the mandatory Class B/C Addendum). Session context: roadmap8.x/8.2 kernel-freeze reviews ([roadmap8.2_adv_review.md](/home/z/my-project/download/plans/roadmap8.2_adv_review.md)).
**Mandate:** structural or foundational blockers only, each with remediation.
**Date:** 2026-12-02. Markdown only.

---

## Verdict

**The plan's substance is sound and planning-only discipline is preserved, but it is not yet trustworthy as a milestone-driving plan: five structural blockers (B1–B5) must be remediated first.** Three are completeness failures against the prompt's own proof standards (real-agent MCP proof, dispatch-model specification, silent scope drop of Fly Sandbox execution); two are evidence-integrity failures (mandated test enumerations not fully carried into the matrix and the WU-RTD recovery list; a dangling decision reference D6). None contradict the frozen Kernel v0 architecture — no re-architecture is required, and the B/C verdict (NEED REMEDIATION) is directionally correct.

Repo-state claims (29 tools, kernel symbols, test names, file paths) cannot be re-verified from this review's input set; they are carried on trust per standing practice, with the caveat that the prompt itself demanded source-truth verification.

## 1. Conformity summary (what the plan gets right)

All 14 required sections + the addendum matrix + a verdict are present. Spot-checks against the prompt's non-negotiables: planning-only held (WU-RTD authorized for planning only, D3); frozen architecture preserved (no ninth primitive, no second PG adapter, no DBOS, K1–K8 untouched, §3.7.6 not triggered); MCP-not-authority rules all held (approval/merge/deploy unexposed, no SQL/shell/FS tools, no direct Neon access, idempotency + audit on mutations, agent cannot self-answer questions — WU-MCP2 attribution tests); secrets reuse-not-rebuild (no Vault/OpenBao); Mom-n-Pop minimal scope with explicit NOT-ported list and the "agent drafts → owner approves → execute" rule retained; N3 handled exactly per prompt §5 — verified as recorded in the memory note, repo path unfilled, WU-0 places it, nothing silently claimed implemented.

## 2. Structural blockers and remediation

### B1 — The plan never proves the prompt's core objective: real-agent MCP interoperability

**Finding.** The prompt's decision standard is "A local coding agent can communicate with Miniapp Studio through MCP…" and its milestone standard is explicit: "A milestone is complete only when the working software and reproducible evidence exist. A plan, scaffold or passing mock alone is not proof of live integration," plus "Reality-first: use a real local coding agent." Yet M1's acceptance is `task mcp:test` green + an unauthenticated-refused probe, and M2's is internal adversarial logs (illegal edges, double-submit, self-answer refused). No milestone, work unit, or acceptance criterion ever requires a real, third-party, locally installed coding agent to complete one bidirectional loop. The plan can fully satisfy M1–M2 while the actual objective fails. The same gap undermines the transport decision: Streamable HTTP is chosen for "multi-client fan-out," but no client's supported transports were checked — stdio is the de-facto local standard for coding-agent MCP clients, and HTTP transport support varies by client. The prompt required evaluation "that works with multiple coding-agent clients"; the plan asserts, not validates.

**Remediation.** (a) Make M1/M2 acceptance require a named real client (vendor-neutral: whichever agent the Owner actually runs locally) completing: obtain authorized context → submit work → report progress → submit result → Studio validates and advances durable state. (b) Add a transport decision gate before WU-MCP1 commits: verify the chosen client(s)' MCP transport support and pick the intersection; keep stdio as a fallback work unit, not a deferred-afterthought. (c) Add the vendor-neutrality evidence: either two different clients against the same server, or one real client plus the protocol-conformance suite, stated in M2.

### B2 — The Studio→agent dispatch model is named but never specified or tested for local agents

**Finding.** Prompt §2.1 requires an "actual, testable interaction model for both directions." Direction 1 (agent→Studio) is concrete: tools, auth, idempotency, intake. Direction 2 (Studio dispatch/lifecycle control) is asserted via existing machinery (§3: "durable command dispatch… assign/continue/cancel/status/fetch"), but its MCP realization is left implicit — dispatched commands surface only as fields inside the build-status view (§4 resources), the plan never states that local MCP-connected agents receive dispatch by polling those rows, and no milestone test exercises it. The existing HMAC gateway path does not reach local MCP agents (the inventory itself notes the local B0 bridge is retired), so without an explicit pull-side specification and an end-to-end dispatch test, direction 2 is exactly the thing the prompt warned against assuming.

**Remediation.** Specify the pull model explicitly: local (non-gateway) builds deliver dispatch through MCP polling of the command/build-state rows (the `after_seq` keyset stream already exists — extend its contract to assignment/command rows), and add one M2 test: Studio creates and assigns a task; the agent discovers it via MCP polling within a bounded window; a lifecycle transition (continue or cancel) issued by Studio is observed and honored by the agent.

### B3 — Fly Sandbox execution is silently out of scope

**Finding.** Prompt §2.5 defines a minimal trust/execution model for generated code in Fly Sandbox and §4.12 lists "Optional Fly Sandbox execution" as a milestone. The plan plans secret injection into the sandbox (§5, WU-SEC fly-sync) and analyzes the trust boundary (§13, T2), but sandbox *execution* appears nowhere: not in Build-new (§1), not in the work units (§11), not in the milestones (§12), and not in the Defer list (§1) either. It falls through every list — violating the prompt's requirement to "clearly distinguish required new work vs deferred work," and leaving the trust model (execution bound to source snapshot/digest, admission before execution, disposable sandbox, recorded execution evidence) undelivered by any unit.

**Remediation.** Record an explicit disposition: either a small optional work unit + milestone that executes the admitted generated app in a disposable sandbox bound to the recorded digests with execution evidence, or a new Owner decision (D7) deferring it with the §2.5 trust model preserved verbatim; in both cases, state the local-execution vs Fly-Sandbox-execution vs production-deployment distinction explicitly in §3 as the prompt requires.

### B4 — Mandated minimum test enumerations are not fully carried into the plan (two occurrences)

**Finding.** (a) Addendum §5/§6 makes the coverage matrix load-bearing for the B/C verdict ("At minimum, demonstrate the following scenarios"). The matrix omits: Class B timeout/cancellation (no row); Class B authorization-revocation-before-effect as an explicit row (the kernel's `CheckAuthorizedLifecycle` exists but is never mapped to this scenario); Class B re-invocation without duplicate business effects (only implicit in crash/redrive rows); Class C duplicate batch submission (no row); and an explicit Persistence-layer row (migrations, PG-version matrix, concurrency) even though the addendum enumerates Persistence as a layer. The addendum also requires four-state classification (complete/partial/missing/**not applicable**) — the matrix never uses N/A. (b) Prompt §3's WU-RTD recovery-test list mandates "duplicate approval delivery" and "authorization revocation" tests; plan §9's recovery list covers crash-mid-wait, lease adopt, stale-writer fencing, cancel-vs-fire, and `-race`, but omits both. The verdict (NEED REMEDIATION) is directionally right — K3-on-tick and durable cancel are genuinely missing — but a verdict derived from an incomplete matrix is not evidence-grade.

**Remediation.** Make the plan's enumerations mirror the prompt's one-to-one: add the missing matrix rows with status + evidence (or N/A + justification), add a Persistence row, and add duplicate-approval-delivery and revocation tests to §9's recovery list. Re-derive the verdict after the matrix is exhaustive.

### B5 — Dangling internal decision reference D6

**Finding.** WU-MCP1's acceptance says "T3: defined-or-dropped per D6," but §1 defines only D1–D5. The referenced decision governs whether the T3 (adversarial/live) test tier exists per work unit — load-bearing because prompt §4.11 requires T1/T2/T3 per work unit and the plan's own inventory notes "no T3 task exists" for the kernel. A milestone-gating decision that is referenced but never stated makes the plan's test tier indeterminate.

**Remediation.** Define D6 in §1 (recommendation: T3 is defined per work unit wherever live legs are safe and authorized, and explicitly recorded as deferred with a reason where they are not) and apply it consistently to every work unit's T3 line.

## 3. Non-blocker amendments (one line each, fold in with B1–B5)

1. **WU-SEC's dependency on D4 is false serialization** — the secrets scaffold inserts at `wizard.Scaffold` (live lane) regardless of the dead genbuild lane's disposition; decouple or justify.
2. **MCP key classes** — §4 enforces read/write separation at tool level only; state that per-key permission classes (read-only vs scoped-write) exist so transport auth enforces what tool guards enforce.
3. **Two prompt-mandated introspection examples are missing from §6**: "did the scheduled/cron task run (last run, outcome)" and "which migrations/schema versions are installed" — add both to the example set and WU-INT acceptance.
4. **WU-RTD dependency verification should be an acceptance criterion**, not just risk R-c ("code-truth confirmation before scheduling" → gate).
5. **M5's verdict-flip condition should be conditioned on D1/D2 outcomes** (either resolution flips with evidence; currently ambiguous).
6. **§10 should state explicitly how the example proves reusable platform capabilities** rather than a business-specific Studio feature (one sentence; the class-to-platform mapping in §8 carries it implicitly).

## 4. Checks that passed (foundational, verified against the prompt)

- Planning-only boundary, frozen-architecture preservation, N3 fidelity, Mom-n-Pop minimal scope, secrets reuse pattern, MCP-not-authority, Studio-Neon vs Miniapp-PG authority split (including the plan-approval ≠ business-approval distinction and the post-handoff amendment tripwire), Class-per-operation classification with the existing `CapabilityOp.ExecutionClass`/`admit/` reuse, and the B/C-vs-WU-RTD firewall (no B/C gap silently moved into WU-RTD — the addendum's central structural requirement) all check out.

## 5. Approval statement

Approved as direction; blocked as a milestone-driving plan until B1–B5 are folded in. B1 and B2 land in WU-MCP1/MCP2 acceptance and §4/§12; B3 is a §1/§3/§12 disposition record; B4 lands in Addendum A and §9; B5 lands in §1. All five are edits to the plan, not to the architecture. After remediation, re-issue the plan at rev 2 and re-run only the B/C-matrix and MCP-milestone checks; no re-review of the other sections is required.