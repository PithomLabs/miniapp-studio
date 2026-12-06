> HISTORICAL — review of superseded `vision.md` (conductor model).
> Governing vision is `vision2.2.md`; current reviews are
> `vision2.2_review.md` and `plan_review.md`. Preserved for
> provenance; content below unchanged.

# Adversarial Review — "Intent is the interface. Software is the outcome."

- **Date:** 2026-12-06
- **Subject:** `vision.md`: the multi-turn vision for Miniapp Studio as a local-first conductor of coding agents that delivers generated Miniapps, with Fly Sprites and Machines, Connector Companions, MCP in three roles, and maintenance as an ongoing responsibility
- **Judged on:** functionality, usability, speed and security, with the goal of the best developer and operator experience, and your constraint that Studio must not bloat
- **Limits:** a design review. I had no repository, no `roadmap8.3.md`, no `studio-plan/v1` or MiniappSpec schemas, and no v0.1.0 evidence, so I judged the vision on its own terms and against the minimal-interface design and review we already did

---

## 1. Verdict

**The direction is right and I would not change it.** The distinctions that matter are sound: the coding agent builds the software while the software performs the business process; MCP is an adapter, not the authority; Machines run business applications while Sprites are isolated workers; "finding a connector does not authorize its use"; Studio should know when *not* to use an agent. The bloat rules are good.

**It is not yet a basis for an implementation plan.** Five structural problems would make a plan built on it either unsafe or unbuildable. Each is fixable without changing the vision:

| ID | Structural blocker | One line |
|---|---|---|
| **S1** | The authority location is unresolved | The vision moves Studio's control plane from Fly Machines to the user's laptop, then adds an always-on relay, without deciding who holds authoritative state, audit and release authority |
| **S2** | Release authority for a non-technical user is undefined, and approvals can be laundered | "A non-technical user approves; human merge authorizes release" cannot both hold unless something defines what the human actually approves and who may merge |
| **S3** | There is no root of truth for "working" | Nothing defines acceptance independently of the coding agent, so tests can be correlated with the code they check |
| **S4** | The MVP boundary is missing | Maintenance autonomy, placement engine, Connector Companions, a relay, three MCP roles and three harnesses are all in the core story |
| **S5** | Generation safety depends on a target that does not exist yet | Agents can only be made safe at scale by generating against a small, conformance-checked API, and the amendments that make it safe are still open |

---

## 2. Structural blockers

### S1 — Who is the authority when Studio is local-first?

**What the vision says.** Earlier locked: the control plane runs on Fly Machines as a durable, always-on authority. Latest: Studio is a local Go application, "local is the default home," with an optional managed relay for maintenance, and the vision says it supersedes the earlier assumption.

**Problems.**

1. **Authoritative state on a laptop is not authoritative.** The locked security design relies on a trusted kernel for tenant identity, grants, revocation and audit. A laptop is inside the user's trust domain: its audit trail, approval records and policy store can be edited, lost or rolled back. That is acceptable for one owner who trusts themselves; it is not acceptable once a customer, a team or production deployments depend on those records.
2. **Maintenance requires an always-on authority.** "Studio stays responsible after deployment" and "a laptop that is off cannot react" together mean the relay is not optional. A "very small" relay with signed, expiring delegation will accumulate state, queues, dispatch logic and credentials until it is the control plane. The vision says it is "not a second Studio," but that is precisely what a thing with durable pending work, delegated deploy authority and event intake becomes.
3. **Delegation is the highest-value target.** A relay holding signed delegations that can dispatch agents and approve nothing is still a path to production; where the signing keys live, how they are rotated and how a stolen laptop revokes them is unspecified.
4. **Local-first and "Fly and Neon automation by Studio" pull in opposite directions.** Provisioning needs credentials to Fly and Neon organizations. Holding those on a user machine broadens exposure; holding them remotely contradicts local-first.

**Fix (decision, not redesign).** Choose one authority model and say it plainly:

- **One Studio Core binary, one authoritative store per project, two deployment modes.** *Local mode* for a single owner: the owner's machine is the authority and the vision's local-first experience holds. *Hosted mode* for anything with customers or a team: the same binary on a Machine with its store in Neon.
- **MVP is local mode for one owner.** Maintenance in the MVP means "while Studio is running, plus alerts to the owner," not autonomous remediation. The relay waits until a real customer needs continuous maintenance, and it ships as hosted mode, not as a third thing.
- **Production credentials never live on the laptop.** The laptop holds the *right to request* provisioning, and a minimal provisioning service (or the hosted mode) holds the credentials.

### S2 — What does the human approve, and who may merge?

**What the vision says.** A non-technical user "receives a working deployed application without a terminal," while "GitHub remains source truth, human merge authorizes release" and "you approve the plan, not merely the agent's confidence."

**Problems.**

1. **A non-technical person cannot review a diff.** If the human merge is the release control, a non-technical owner's approval is either a rubber stamp or a request for someone else's judgment. A rubber stamp turns the strongest control in the design into theatre.
2. **Approval laundering.** The agent writes the plan, the summary and the review text the human reads. A prompt-injected or merely overconfident agent can describe code that does X while shipping code that does X and Y. The vision says Studio validates the plan, but does not say that the **facts shown to the human are computed by Studio from the artifact, not written by the agent**.
3. **Two different authorizations are collapsed into one.** *Business acceptance* ("this behaviour is what I want, with these permissions and this spending") belongs to the intent owner. *Release integrity* ("this artifact is safe to run") belongs to automated gates plus a qualified human. A non-technical owner can do the first; they cannot do the second.

**Fix.**

- Define **three approvals with three owners**: (1) intent and acceptance (the owner), (2) permissions, data access and spend (the owner, shown as plain-language facts derived from the artifact's contract), (3) release (the Studio operator or a qualified reviewer, with the automated gates as preconditions). For the MVP, the owner and the releasing human are the same technical person, and that is stated.
- **Everything a human approves is rendered by Studio from derived facts**: the contract diff (operations, permissions, effects, capabilities it uses), verification results, and the acceptance scenarios that passed. Agent prose is shown only as clearly labelled commentary, never as the basis of an approval.

### S3 — There is no root of truth for "working"

**What the vision says.** Studio "validates that the application satisfies the approved requirements," and the user approves "the plan."

**Problem.** If the same agent writes the code and the tests, a misunderstanding of the intent produces tests that pass for the wrong behaviour. The vision's central promise, that intent becomes working software, hangs on the step it describes least: turning a loose sentence into something checkable. Requirements elicitation is also the hardest part of "figures out what to build," and the vision treats it as an intelligence layer rather than a contract.

**Fix.** Freeze an **Intent Contract** before any code is written, and make every later check trace to it:

- the outcome in the owner's words;
- the assumptions Studio made, listed for confirmation;
- **acceptance scenarios** in business language ("when a lead submits the form, I am notified within a minute, and it appears in the list"), approved by the owner;
- permissions, data access, spend and non-goals.

Verification then runs from the *approved scenarios*, authored or at least independently re-derived in a pass separate from the implementing agent, and the artifact's derived contract must match the plan. Bind this into `studio-plan/v1` as a section rather than creating a competing document.

### S4 — There is no MVP boundary

**What the vision says.** The core has five responsibilities (intent and planning, agent orchestration, execution placement, lifecycle and authority, provider and protocol adapters), plus maintenance as a sixth stage, a placement engine for three environments, Connector Companion Sprites, a managed relay, MCP as consumer, local interface and external server, three harness adapters, team collaboration, and a capability ecosystem.

**Problem.** Each of those is a product. The vision's own bloat rules prohibit some of them in the abstract, but nothing says which are in the first release, so scope will be decided by whichever is built first.

**Specific items that should not be in the first release:**

| Item | Why defer |
|---|---|
| Execution Placement Engine | A static table (build in a Sprite, run on a Machine, local for interaction) is enough until two real cases disagree |
| Connector Companion Sprite | Adds a hop and a sleeping component to the production path of every integration call, and Fly Connectors' multi-tenant isolation is unproven. Use direct provider adapters with Fly secrets for the first single-owner apps |
| Managed Studio Relay | Needs an authority decision first (S1) |
| Autonomous maintenance | Highest-risk capability (below); keep to alert, fix-intent, normal pipeline |
| Three harnesses | One reliable harness first; the adapter boundary preserves the option |
| MCP external server and per-app MCP endpoints | Valuable, but they depend on authentication and approval design that should be proven first |
| Team collaboration and sync | Not needed for one owner |

### S5 — Generation safety depends on a target that is not built

**Problem.** Studio's promise is that agents generate Miniapps without users knowing the technical details. The safe way to do that is not to trust the agent, but to constrain what it can write and verify the result mechanically: a tiny API where unsafe code is not expressible, a derived contract, and an engine-owned conformance suite. We reviewed that interface and found three blockers (identity composition, signal contracts, step re-entry). Until those are closed and the Class A slice is proven, the "execution class" decision that Studio's planner makes has no safe place to land: a generated `Job` can duplicate effects at scale with every individual check passing.

**Fix.** Make the minimal API, its derived contract and `evalkit.Verify` the **first dependency of the generation work**, and make "passes engine conformance" a hard acceptance gate that no agent can waive.

---

## 3. Other material risks (not blockers)

| ID | Risk | Dimension | Mitigation |
|---|---|---|---|
| R1 | **Production data flowing to coding agents during maintenance.** "Reproduce and diagnose" invites logs and records into model providers and agent sandboxes | Security | No production data to agents; redacted logs and synthetic reproduction; explicit data-classification gate |
| R2 | **Free generation fails often.** Reuse is promised but the capability catalogue starts empty | Functionality, speed | Start with a handful of vetted **templates** for common shapes so most requests are parameterization plus small business logic |
| R3 | **Agent prompt injection through repositories, dependencies and MCP tools.** Studio's own MCP tools (`environment.request`, `approval.request`) are agent-callable | Security | Treat every agent request as an untrusted proposal; scoped tokens per task; Studio recomputes facts; no tool grants authority |
| R4 | **Cost and latency.** An agent build can take long and cost real money; "intent-to-app time" is a headline metric with no budget | Speed | Budgets per build (time, tokens, spend); prepared Builder checkpoint so a build starts in seconds; reuse |
| R5 | **Operator experience is thin.** "Operate" is one sentence; an operator needs health, rollback, pause, and a way to ask for a fix | Usability (ops) | Minimal operate surface in the first release: status, redacted logs, rollback, pause, "request a change" |
| R6 | **Fly and Neon provisioning details.** Role privileges on new Neon roles, Sprite and Machine lifecycle, secrets handling | Security | Explicit provisioning tests; never assume a new role is least-privileged; verified TLS; separate roles for migration and runtime |
| R7 | **MCP authorization is non-trivial.** The protocol does not provide business authorization; remote clients need real authentication | Security | Local MCP first; per-task scoped tokens; remote MCP only after an authentication design and review; verify the current MCP authorization specification |
| R8 | **Fly Connectors availability and isolation vary by organization** | Functionality | Treat Connectors as an optimization, not a dependency; keep provider adapters behind T1 contracts so Fly Connectors can be one backend |

---

## 4. What the vision gets right (keep)

1. The brains / conductor / hands split, and "intent-to-software, not intent-to-agent-execution."
2. Harness neutrality and the rule that no harness owns durable state or authority.
3. MCP as an adapter over Studio's internal contracts, never the foundation.
4. Agents untrusted; no production secrets in the Builder; finding a connector is not authorization.
5. Studio recognizes when not to use an agent (reuse, templates, simple generation).
6. Four user-facing experiences (Create, Review, Progress, Operate) with progressive disclosure.
7. The proof-gate habit: "implementation prerequisites, not reasons to reopen the direction."

---

## 5. Evaluation on your four criteria

| Criterion | Assessment |
|---|---|
| **Functionality** | The right end-to-end loop. The weak point is defining "working" (S3); free generation without templates will fail often (R2) |
| **Usability** | Excellent intent. The user-facing simplicity is undermined by an unclear approval model (S2). Operator experience is underspecified (R5) |
| **Speed** | Agent builds are slow and costly unless Studio uses prepared Builder checkpoints, templates and reuse (R4). Local-first improves interactive speed |
| **Security** | The architecture is strong in principle. The gaps are approval laundering (S2), authority location (S1), production data in maintenance (R1) and the cost of every additional component (S4) |

---

## 6. Approval conditions

The vision is cleared as the basis for an implementation plan when:

1. **S1:** one authority model is chosen, and the MVP is local mode for one owner, with the relay and maintenance autonomy explicitly deferred.
2. **S2:** the three approvals and their owners are defined, and every approval screen is rendered from facts Studio derives from the artifact.
3. **S3:** the Intent Contract (with owner-approved acceptance scenarios) is a required, frozen input to every build, and bound into `studio-plan/v1`.
4. **S4:** an MVP boundary with a written exclusion list is adopted.
5. **S5:** the minimal API's amendments are closed, and engine conformance is a non-waivable release gate.

The companion plan (`studio_mvp_workflow_and_phases.md`) is written to satisfy all five.
