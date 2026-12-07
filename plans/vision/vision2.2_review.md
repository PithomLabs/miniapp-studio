## Deepseek

# Approval: `vision2.2.md`

## Verdict

**APPROVED.** No structural blockers.

This is the first vision document that correctly captures the model we aligned on: **user-owned agent drives, Studio provides the framework and guardrails via MCP, the agent consults Studio, and Studio never invokes the agent.** It preserves every frozen contract, resolves the conflicts from prior versions through an explicit register, and defines a bounded, falsifiable MVP.

---

## Why this is approved

### 1. The interaction model is now correct

The three confirmations from the prior turn are reflected verbatim:

- §2.1: "The user chooses and operates the coding agent."
- §2.2: "Studio does not run an orchestration loop that invokes `intent.extract`, then `plan.draft`... Studio never starts, schedules, selects, supervises or resumes the user's coding agent. There is no agent-harness dispatch subsystem in the MVP."
- §16.1: "Create/build/modify work begins in the user's chosen coding agent. Studio's MCP surface is the primary interface for the agent-to-Studio interaction."

The CLI is correctly demoted to setup/status/doctor/db convenience (§16.2). The approval surface is correctly described as "an exception, not a second product UI" (§16.3). This is the model we agreed on.

### 2. The honesty about limits is load-bearing

§2.4 is the most important section in the document. It states plainly:

> "Unless its host environment is additionally sandboxed, Studio cannot prevent the agent from making arbitrary local edits, running arbitrary local commands or bypassing MCP for actions that the agent's host permissions already allow. MCP is not an operating-system sandbox."

This prevents the document from overclaiming. The framework's promise is correctly scoped: **Studio controls what it accepts, authorizes, or deploys — not every action of an unrestricted local process.**

The same honesty appears in §11.2 (not every MCP read is persisted; hidden reasoning is never journaled), §14.3 (hard agent-token caps only where the host provides enforceable controls), and §20 (local agent isolation must be represented honestly; do not grant credentials Studio cannot protect).

### 3. Frozen contracts are preserved

- **API v3** remains the Miniapp generation boundary (§20).
- **K1–K8** remain frozen; no K9, no second effect journal, no parallel workflow authority (§10.1, §17 rule 15).
- **T0/T1** authority model is unchanged (§10.1).
- **SG-1** gates Class C; **OD-1/OD-2** gate Class D (§15 Phase 6, §20).
- **GitHub human merge** remains the release authorization event (§10.4, §15 Phase 3).
- **T0 for consequential operations** (§10.2 rule 4).

### 4. The MVP is bounded and falsifiable

§14.1 defines the MVP as: one owner-operated local Studio, one chosen coding agent, Docker PostgreSQL locally, Class A/B only, two golden intents (document summarizer, Slack notifier), full security envelope from the start.

§14.3 lists ten MVP success conditions. §14.4 lists eleven explicit exclusions including the Studio-provided agent, the skill dispatcher, Class C/D, remote MCP, Connector Companion, hosted Studio, and full dashboard.

Phase 0–4 deliverables are evidence-gated. Each phase exit criterion is falsifiable.

### 5. The approval-integrity requirement is correctly placed

§9.4 identifies the single hardest security problem in the agent-driven model:

> "A local browser page that merely displays a URL and an Approve button is insufficient if the coding agent can automate that browser. Phase 1 must choose and prove an owner-authenticated interaction (for example a device-bound/WebAuthn user-verification flow or an equivalently strong local confirmation mechanism)."

This is honest about the risk and correctly defers the mechanism choice to Phase 1 with a named constraint. The agent can `approval.request` and `approval.status`, but never `approval.record`. §15 Phase 1 exit criteria: "Agent assertions and tool calls alone cannot create an approval." This closes the "agent claims approval" attack.

### 6. The two-loop reframing is correct

§5.4:

> "Agent reasoning and implementation loop: user-owned, interactive, driven entirely by the coding agent. Studio does not invoke or sequence it.
> Studio authority and lifecycle state machine: deterministic and request-driven. It validates incoming MCP commands, enforces prerequisites, commits durable state, runs trusted validators and performs only authorized provider operations. It reacts to calls; it does not schedule the agent."

This is the correct framing. The agent loop and the Studio authority loop are distinct, and Studio's loop is reactive, not driving.

### 7. The conflict-resolution register is comprehensive

§19 resolves fifteen prior ambiguities through a single table. Each row is a load-bearing clarification, not a restatement. Three worth highlighting:

- *"Studio as conductor vs Studio as framework"* → "Studio is the agent-facing framework and deterministic authority surface; it does not invoke or schedule the coding agent."
- *"Every MCP call writes to PostgreSQL"* → "Material commands/state transitions and evidence are durable. Read-only queries need not write rows; hidden reasoning is never journaled."
- *"Only Studio can make anything real"* → "Studio controls managed/protected operations and acceptance/release gates. It cannot control arbitrary local tools of an unrestricted agent; OS/Sprite isolation is required for that."

These resolve the exact tensions the prior reviews surfaced.

### 8. The phases correctly gate on evidence

Each phase exits on reproducible evidence. Phase 0 proves the MCP skeleton works with a real agent. Phase 1 proves intent/plan/approval. Phase 2 proves Class A generation + validation. Phase 3 proves Class B + production delivery. Phase 4 proves the full path under adversarial conditions.

Phase 4 is the MVP exit. §15 Phase 4 exit criteria: "All mandatory security/admission/contract tests pass with adversarial evidence... No agent can approve, merge, change policy, obtain production secrets or deploy without the human/Studio-controlled gates." This is the correct gate.

---

## Non-blocking observations

These are implementation risks worth tracking. None is a structural blocker.

**O1 — The approval-presence mechanism is genuinely hard.** Phase 1's requirement for owner-authenticated user presence that the coding agent cannot simulate is the hardest single design problem in the MVP. WebAuthn or device-bound confirmation is the right shape, but the local-machine ergonomics (how does the user authenticate once per machine, how do subsequent approvals work) must be designed in Phase 0/1 alongside the MCP skeleton. Worth prototyping the approval flow before committing to it.

**O2 — "Local agent isolation must be represented honestly" (§20) has teeth.** §10.3 correctly says: "If the chosen host cannot keep production credentials and sensitive data out of agent reach, do not grant those credentials or claim the boundary is proven." This means Phase 3 (deploy) depends on Phase 2 having a workable local-isolation story, or on Fly Sprite Builder isolation being adopted earlier than Phase 3. If the local environment can reach Fly/Neon credentials via the agent's shell, the deploy flow is compromised regardless of Studio's guards. Consider pulling a minimal "Builder Sprite for credential-touching steps" into Phase 2 if local isolation cannot be proven.

**O3 — The "second agent" is deferred to Phase 5, but agent-agnosticism is a core claim.** The MVP proves one agent. The document is honest about this (§16.1, §15 Phase 5). Worth noting in user-facing documentation that the "works with any MCP-capable agent" claim is validated progressively, not from day one.

**O4 — The local-to-Neon promotion is one of the largest unproven subsystems.** §12.3 specifies the promotion manifest, idempotency, checksum verification, conflict handling, and cutover. Phase 0 exit requires "Local and Neon schema compatibility is demonstrated on an isolated Neon branch." That's schema compatibility, not promotion correctness. Phase 3 exit requires idempotent promotion with interruption safety. The promotion itself is untested until Phase 3 — a long time for a load-bearing mechanism. Consider adding a promotion dry-run prototype to Phase 1 or Phase 2 to de-risk.

**O5 — §11.2 correctly declines to journal hidden reasoning, but the boundary between "material state" and "read-only query" needs precision.** The document says "read-only MCP calls remain read-only unless separately justified access telemetry is enabled." Phase 1 should specify exactly which MCP tools are write (durable) and which are read (non-durable), so the distinction is enforced by design rather than accident.

**O6 — The MVP's "one chosen coding agent" is correctly OpenCode by implication, but not stated.** Phase 0 doesn't name the initial agent. Phase 4 says "Test at least one supported agent end-to-end." Naming OpenCode as the initial supported agent (matching vision2.1) would give the implementation a concrete target. If the plan is to test with Claude Code first, say so. Either is fine; ambiguity is not.

---

## What this document still leaves open (correctly)

- **Which specific agent is the initial supported one** — Phase 0/4 to confirm.
- **The exact approval-presence mechanism** — Phase 1 deliverable.
- **The exact MCP tool schemas** — Phase 0 freeze.
- **The promotion manifest schema** — Phase 0 deliverable.
- **Whether Fly Sprite Builder isolation is required for Phase 3 or can defer to Phase 5** — implementation decision based on local-isolation feasibility.

None of these is a structural blocker. All are correctly deferred with named gates.

---

## Final statement

**`vision2.2.md` is approved as the canonical vision and phased implementation plan for the agent-driven Miniapp Studio.**

It correctly reflects the three confirmations from the prior alignment:

1. Studio is local-first (Docker PostgreSQL locally, Neon production via controlled promotion).
2. All material orchestration state is in PostgreSQL (agent session state is not authoritative; Studio SOS is).
3. Implementation is decomposed into skills (Git source, PostgreSQL metadata, agent-driven retrieval).

It preserves every frozen contract, resolves every prior ambiguity through §19, and defines a bounded MVP (Phase 0–4) with adversarial security gating before MVP declaration.

The six non-blocking observations are Phase 0/1 design risks to track, not reasons to delay.

**Approval is unconditional.** The next step is Phase 0 implementation planning, subject to whatever separate authorization the owner requires to begin repository changes.


## Z

**APPROVAL** — no structural blockers in `vision2.2.md`. Read in full (1,035 lines).

## Verification performed

**Against your corrected topology (the alignment we locked last turn):** v2.2 implements it exactly. The north star is your sentence; §2.2 makes it normative — the user's chosen coding agent drives the reasoning and implementation loop, Studio never invokes, schedules, or dispatches it, and there is no harness adapter or skill scheduler in the MVP (§14.4, Phase 0 exit: "No Studio code path invokes or schedules a coding agent"). §2.3 delivers "Studio is the entire framework" as seven concrete components (contracts, skills, templates/SDK, state/metadata via MCP, guardrails, independent verification, protected operations). §8.2–8.3 gives the agent the state/metadata query surface you described. The guardrails hold at Studio's boundary: skills are provenance, validators are acceptance, `miniapps do not go off the rails` is enforced by admission checks against immutable snapshots — not by trusting the agent.

**Against the three locked requirements:**
1. **Local-first** ✓ — Docker PostgreSQL local SOS, MCP over stdio, no always-on cloud service; profiles in §12.4.
2. **Durable orchestration state in Neon across the SDLC** ✓ — §11.1 SOS covers every tracked fact including agent execution results as structured submissions, snapshots, validation evidence and audit. One nuance to be aware of (below): journaling is deliberately narrowed to material facts.
3. **Skills-first** ✓ — §7 with the 20-skill catalog, Git as skill source-of-truth, fingerprints/pins, "retrieval ≠ compliance."

**Structural soundness:** frozen contracts intact (v3, T1, K1–K8, no K9, no second journal — §20); SOS ≠ Miniapp business state (§11.5); human merge remains the sole release authorization with exact-artifact deploy (§10.4); Class C/D still gated on SG-1/OD-1/OD-2; promotion is one-way, idempotent, with preflight/dry-run and concurrent-write freeze (improved over v2.1); honest evidence rules preserved. Two new risks introduced by the agent-first model are handled squarely rather than hand-waved: **approval integrity** (§9.4 — agent can request/status but never assert approval; separate authenticated user-presence surface) and **isolation honesty** (§2.4, §17.14 — "MCP is not a sandbox," with OS/container/Sprite boundaries doing real isolation). The Phase 4 red-team list explicitly attacks both. Phase sequencing is coherent — the Class B Slack notifier correctly lands in Phase 3, both golden paths prove in Phase 4.

## Non-blocking notes

1. **Journaling narrowed by design:** my earlier alignment sketch said "every thought/tool call appended to agent_events as it happens." v2.2 §11.2/§19 supersedes that — material state changes, submissions and evidence are durable; read-only queries and chain-of-thought are not journaled. This is the right call for security and signal-to-noise, but it is a deliberate narrowing of the earlier sketch, so confirming it here: **approved as written.**
2. **Phase 1's hardest item is the approval mechanism:** WebAuthn/user-presence on a localhost surface must demonstrably resist agent automation (browser can be scripted). Name the chosen mechanism *and its fallback* (OS-level auth prompt, companion-device confirmation) in the Phase 1 ADR rather than discovering the constraint mid-phase.
3. **Agent-agnosticism timing:** MVP proves one agent against the frozen MCP contract; the second agent arrives in Phase 5. Cheap insurance: run a smoke test of the contract against a second agent *before* the Phase 4 exit, so the contract hasn't drifted toward one host's quirks.

Per the document's own terms, this approves the canonical direction; it does not authorize repository changes or implementation.