## prompt

earlier I asked about the control/orchestration plane and data plane for Studio-generated miniapps, I am thinking that we just leave the overall orchestration plane to the coding agent harness since it is naturally using the event loop pattern until it has a concept of done, whereas miniapps are deterministic Go programs that execute well-defined tasks by users, that provides clean separation of concerns don't you think? 


## deepseek

# Clean Separation, Yes — But "Orchestration" Is Two Different Things

Your instinct is correct, and it is the right direction. But the word "orchestration" is doing double duty in the current conversation, and the two meanings have very different owners. Once we separate them, your proposal becomes the right architecture — but not in the literal form you've stated it.

---

## The two orchestrations

**Reasoning orchestration** — the loop that decides *what to do next within a task*: read prompt, pick a tool, observe the result, decide whether to ask a question, propose a plan, refine it, decide "I'm done thinking." This is exactly what the coding agent harness (Claude Code, OpenCode, Hermes) already does well. Its "concept of done" is real and honest — for the reasoning phase of one task.

**Durable orchestration** — the loop that tracks *the lifecycle of the task across phases and across harness sessions*: intake the prompt, freeze it, validate the plan, wait for human approval (which may take hours or days), dispatch implementation, wait for human merge, deploy the merged SHA, hand off. This is what survives the harness session ending, the Sprite sleeping, the Studio restarting.

Your proposal delegates both to the harness. The harness can own the first. It cannot own the second — and if it tries, the product loses the guarantees that make it a governed platform rather than a very good prompt wrapper.

---

## Why the harness cannot own durable orchestration

The harness's event loop is **session-scoped**. Its "done" is **task-phase-scoped**. Neither survives the boundaries that define the product's lifecycle:

| Boundary the harness cannot cross | What the harness does | Why it fails |
|---|---|---|
| **Human approval pause (hours → days)** | Waits within session | Session ends; approval state lost; nothing resumes |
| **Sprite sleep** | Process paused; session frozen | Session context may not survive; no durable state outside the Sprite |
| **Studio restart** | N/A — harness doesn't know about Studio | Task state lost; no journal; no reconciliation |
| **Harness switch** (OpenCode → Claude Code) | N/A — each has its own session format | All in-flight tasks are stranded; no portable state |
| **Material-hash approval binding** | Not a primitive | The plan can change between approval and execution; no drift detection |
| **Effect ledger + UNKNOWN quarantine** | Not a primitive | An ambiguous timeout is treated as failure → retry → duplicate |
| **Tenant isolation (RLS)** | Not a primitive | Cross-tenant access depends on harness process isolation, which is not RLS |
| **Deployment gate (merged SHA only)** | Not a primitive | The harness has no concept of "approved merge"; it can only say "I opened a PR" |
| **Audit receipts** | Session logs (ephemeral) | Nothing to query months later; nothing to hand a compliance team |
| **Cross-harness portability** | Locked to one harness | Every switch is a migration |

The harness's "done" is *"I have finished reasoning about this task in this session."* The orchestrator's "done" is *"the approved workflow has reached its terminal lifecycle state, the deployment is verified, and the handoff packet has been delivered."* These are not the same "done," and the second is what the product sells.

---

## The correct split

What you're describing, correctly articulated, is **three roles**:

```
┌──────────────────────────────────────────────────────────────────┐
│  DURABLE ORCHESTRATION — Studio (Fly Machine, Postgres-backed)   │
│  Owns: intake, freeze, state machine, approval binding,          │
│        effect ledger, dispatch, deployment gate, receipts        │
│  Outer loop: task lifecycle across phases, sessions, restarts   │
│  Harness-agnostic — survives any harness switch                  │
└──────────────────────┬───────────────────────────────────────────┘
                       │  dispatch phase + receive phase output
                       ▼
┌──────────────────────────────────────────────────────────────────┐
│  REASONING ORCHESTRATION — Coding agent harness (in Sprite)      │
│  Owns: investigate, plan, ask questions, implement, test         │
│  Inner loop: reasoning within one phase of one task              │
│  Ephemeral — its session may end at any time                     │
└──────────────────────┬───────────────────────────────────────────┘
                       │  invoke
                       ▼
┌──────────────────────────────────────────────────────────────────┐
│  EXECUTION — Miniapps (deterministic Go programs)                │
│  Owns: exactly what it was told to do, nothing more              │
│  Per-step, isolated, testable                                    │
└──────────────────────────────────────────────────────────────────┘
```

**Your instinct is right about the middle and bottom layers.** The harness *is* the reasoning brain. The miniapps *are* the deterministic hands. That separation is clean and correct.

**The top layer cannot be delegated to the harness** — because it is precisely the layer that gives the product its governance properties, and those properties are what the buyer is paying for.

---

## How the two loops actually interact

A concrete flow for a single task, showing where each loop runs:

```
[Harness session 1 — reasoning loop]
  Studio dispatches frozen prompt package
  Harness: investigate repo, read skills, reason
  Harness: "I have a plan; questions answered; plan artifact ready"
  Harness: session ends → emits plan artifact + exits
  ↓
[Studio — durable loop]
  Validates plan against capability registry (deterministic)
  Renders summary (deterministic, not by harness)
  Persists plan; state: AWAITING_APPROVAL
  Human approves → binding record written
  ↓
[Harness session 2 — reasoning loop, fresh session]
  Studio dispatches "implement approved plan revision 3"
  Harness: implements, tests, opens PR
  Harness: session ends → emits PR + evidence
  ↓
[Studio — durable loop]
  Waits for human merge (may be days — harness is long gone)
  Merge webhook arrives → verifies SHA, checks, provenance
  Deploys merged commit to Fly Machines
  Verifies health
  Publishes handoff packet
  State: HANDED_OFF
```

The harness appears twice, as two ephemeral sessions, for two reasoning phases. The durable state machine carries the task across both, across the human-wait windows between them, and across any restarts. The harness never sees the approval binding, the effect ledger, or the deployment gate — and does not need to. The miniapps execute exactly what the orchestrator authorized, nothing more.

This is the clean separation you're describing. The "orchestration plane" in your framing is split into two, and they have different owners for good reasons.

---

## What you would actually lose if you delegate the durable loop to the harness

If the harness were the durable orchestrator (rather than the reasoning orchestrator), you would lose:

**1. The approval-drift guarantee.** There is no material-hash binding primitive in any harness. An approval given for plan revision 3 would silently apply to revision 4 if the harness mutated the plan between approval and execution. This is the single most important safety property of the governed platform, and it is only enforceable when the orchestrator (not the harness) holds the binding.

**2. The UNKNOWN-quarantine guarantee.** There is no effect ledger in any harness. A 30-second timeout on a payment call would be treated as failure → retried → double-charged. The framework's `PENDING → ATTEMPTING → CONFIRMED | FAILED | UNKNOWN` protocol with reconciliation is what prevents this, and it lives in the orchestrator.

**3. Harness portability.** Every task would be locked to the harness's session format. When the buyer switches from OpenCode to Claude Code (or vice versa), all in-flight tasks would be stranded. The framework's harness-agnostic interface is what lets the product evolve past any single harness vendor.

**4. The audit trail.** Harness session logs are ephemeral. There is nothing to query six months later when a compliance auditor asks "why did this agent send $10,000 to this vendor?" The receipts — approval record, plan digest, effect ledger entries, deployment SHA — must live outside the harness.

**5. The deployment gate.** The harness has no concept of "approved merge." It can say "I opened PR #42." It cannot verify that the merge was performed by an authorized human, that required checks passed, that the merged SHA matches the approved lineage, and that the deployment target is the approved one. That gate is the orchestrator's.

**6. Tenant isolation.** RLS at the database layer is not something the harness provides. If the harness holds task state, tenant isolation depends on the harness's own process isolation — a weaker guarantee than database-level enforcement.

**7. The state machine itself.** The lifecycle states (DISCOVERED → SNAPSHOTTED → UNDERSTANDING → ... → HANDED_OFF) are what make the task queryable, resumable, and auditable. The harness has "session active / session done" — two states, ephemeral, per-session. That is not a task lifecycle.

None of these are conveniences. They are the product.

---

## The honest question back

The architectural choice depends on what product you are actually building:

**If the product is "one user, one Sprite, one harness, simple workflows"** — your proposal is correct. The harness's "done" is sufficient. The orchestrator is overkill. Build the thin dispatch layer, let the harness own the lifecycle, ship it. This is a developer-tool product.

**If the product is roadmap8** — multi-tenant, approvals, deployment gates, audit trail, handoff — the durable orchestration layer is not optional. It is the layer that makes the product a governed platform rather than a very good prompt wrapper. This is the enterprise-platform product.

The roadmap8 plan is clearly the second. The personal-agent-on-a-Sprite framing from the Hacksgiving conversation is closer to the first. Both can be right for different product phases — but the same architecture cannot be both at the same time.

The cleanest formulation is this: **the harness is a reasoning plane the orchestrator calls, not a control plane the orchestrator is.** The orchestrator dispatches to the harness; the harness reasons; the harness reports; the harness session ends; the orchestrator continues. The harness is stateless with respect to the product's durable state — it holds no approval, no ledger, no tenant context, no lifecycle. It holds only the reasoning session.

---

## What this means for the plan

The roadmap8_plan.md already implements this correctly. W1 (durable spine), W3 (plan generation via the harness), W4 (implementation via the harness), W5 (deployment gate) are exactly the split above: harness is called per-phase, orchestrator holds the durable state between phases.

Your proposal, correctly articulated, is not a refactor of that plan — it is a **confirmation** of the role division the plan already assumes. The clarification worth adding to the plan is one sentence: *"The coding agent harness owns reasoning within a phase and is invoked stateless per phase; the orchestrator owns durable state across phases. The harness is never asked to hold approval state, effect ledger state, tenant context, or lifecycle state — these are orchestrator-only by construction."*

That sentence would make the boundary explicit for future implementers. The plan's current implicit assumption would become a design decision. If a future reviewer reads the plan and asks "why is there an orchestrator at all — isn't the harness enough?" — that sentence is the answer.

---

## The clean separation, stated once

> **The coding agent harness is the reasoning brain, invoked per phase, stateless with respect to the product. The miniapps are the deterministic hands, invoked per step, isolated per execution. The orchestrator is the durable state machine that carries the task across phases, harness sessions, human waits, restarts, and deployments — and holds the approval binding, effect ledger, tenant context, and receipts that make the reasoning and execution trustworthy.**

You were right about the shape. The correction is that the shape has three layers, not two, and the top layer is the one that cannot be delegated. That is not a limitation of the harness — it is the definition of what a harness is. The orchestrator exists precisely because the harness is not the orchestrator, and the product requires a thing that is.



## Z

Short answer: you've got the right instinct — deterministic Go miniapps as the data plane is exactly right — but the boundary is drawn one plane too high. The harness's event loop is the *generation plane*, not the control plane. Let me write this up as a short decision note, since it's an architecture position worth keeping with the others.
Half right — and the half that's right matters, so let me be precise. Full note saved as [decision_note_plane_boundary.md](/home/z/my-project/download/plans/decision_note_plane_boundary.md).

## Where you're right

- **The inner loop belongs to the harness.** Investigate → plan → implement → test → iterate *is* naturally an event loop, and OpenCode-class harnesses already implement it. Studio puppeteering keystrokes would be duplication — §8.3 already grants autonomy inside the envelope.
- **Deterministic Go miniapps are the correct data plane.** No model in a miniapp's runtime path means no prompt-injection surface in production, deterministic latency/cost, trivial audit, honest handoff. I'd promote this from implication to an explicit design rule: a model call, if a miniapp genuinely needs one, is declared in the plan as a data-plane dependency — never the miniapp's control flow. New behavior goes back through the governed chain (new intent → freeze → plan → approval → PR → human merge → redeploy).

## Where the boundary is one plane too high

If the harness is also the *control plane*, four things break:

1. **Wrong timescale.** The harness loop is a process — minutes to hours, dies on crash/redeploy/sprite sleep. But awaiting-approval and awaiting-merge are durable waits measured in *days* (Class D in the plan), and the always-on Box/Slack intake must listen even when no loop is dispatched. An event loop that terminates at "done" has nothing that can park for a week and resume safely.
2. **Wrong authority.** "Concept of done" is the model's self-assessment — and roadmap8's central invariant is that model output is never authorization (§8.4, §11.3). If the harness controls flow, the model implicitly self-authorizes every transition. That's exactly the SpriteGuard lesson.
3. **No crash honesty.** A restarted harness is a new session; it can't know which effects already happened, can't fence a stale worker, can't quarantine an UNKNOWN. The journal/leases/receipts spine (§10.3) exists precisely because no process-scoped loop can do this.
4. **No mid-flight revocation.** Freeze switch and per-transition revocation checks must fire while the model is confident and mid-loop. Only a deterministic outer layer can refuse to resume it.

## The restatement that keeps your simplification

Three loops at three timescales: **generation** (harness loop, episodic, minutes–hours, terminates on *deterministic* done — Studio validators confirm the plan's acceptance criteria, not model self-assessment), **control** (Studio orchestrator, Postgres-durable, always-on, owns waits/gates/revocation/deploy), **data** (deterministic Go miniapps, no model at runtime, human-owned after handoff).

Rule of thumb: the control plane is whichever plane must still be correct after a crash — and must never be running when nobody authorized it. The harness fails both tests; Studio and the miniapps pass them. Your instinct is right that this is clean separation of concerns — it just lands as three planes, not two, and roadmap8 §1/§3 already contains the split; your framing sharpens it rather than replacing it.



## ChatGPT

Yes. I think this is a strong architectural direction, and it could eliminate a significant amount of unnecessary orchestration machinery in Studio.

I would formalize it as **three clearly separated responsibilities**, though.

## **1. Coding-agent harness: agentic orchestration**

Let the coding-agent harness own the open-ended execution loop:

- Interpret user intent.
- Plan and decompose work.
- Select tools and skills.
- Execute tasks and inspect results.
- Retry, correct mistakes, and iterate.
- Determine when its work is complete.
- Produce evidence and report completion.

The harness naturally owns this loop because it already understands tool execution, context, iteration, and completion.

Studio should not build another agent loop to compete with it.

## **2. Studio Kernel: authority and governance**

Studio still owns the things an agent harness must never be allowed to decide for itself:

- Tenant identity and isolation.
- Workload identity.
- Authorization and grants.
- Admission and deployment permissions.
- Lifecycle governance.
- Authoritative audit.
- Human approval requirements.

The harness operates within these boundaries. It cannot grant itself permissions, change tenant ownership, or approve its own privileged actions.

This is exactly where our Kernel v4 architecture fits.

## **3. Miniapps: deterministic execution**

Go programs

Miniapps are compiled, deterministic Go applications that execute well-defined user tasks.

They should have:

- Explicit inputs and outputs.
- Defined capabilities and permissions.
- Predictable execution paths.
- Proper error handling and idempotency.
- Explicit persistence and state transitions.
- No autonomous agent loop by default.

When a task requires reasoning or open-ended decision-making, invoke an agentic capability explicitly rather than turning every Miniapp into an autonomous agent.

## **The resulting architecture**

**Coding Agent Harness**

Intent · Planning · Tool execution · Iteration · Completion

Bounded platform operations and authorization

**Studio Kernel**

Identity · Tenancy · Grants · Admission · Audit · Lifecycle

Verified deployment and execution authority

**Miniapp Runtime — Go**

Deterministic tasks · Explicit capabilities · Data operations

One important qualification: keep Studio's existing `orch/` infrastructure as a thin durability substrate where needed for job records, leases, dispatch, retries, and completion evidence. It should not become a competing agent-reasoning engine.

Also, keep the harness behind an adapter so Studio isn't permanently coupled to one coding-agent vendor.

## **My architectural recommendation**

Adopt this principle:

**The harness decides how to accomplish a task. The kernel decides whether it is authorized. The Miniapp executes the defined task.**

This gives us a much cleaner separation than building a universal orchestration platform inside Studio. It also preserves Studio's role as a software factory through verified deployment and human handoff, rather than making it responsible for reinventing an agent runtime.&#x20;