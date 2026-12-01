# Consolidated Adversarial Review: Roadmap8 as MVP

**Reviewed artifact:** `plans/roadmap8_plan.md`  
**Review basis:** The implementation plan, the attached adversarial review against `roadmap8.md`, the previously identified architectural concerns, and the owner's clarified product decisions.  
**Verdict:** **Approved with amendments. W0 is authorized to proceed; downstream work remains gated by the amendments below and the roadmap's existing phase gates.**  
**Scope:** This is a consolidated review, not an implementation authorization for W1–W6.

---

## 1. Executive decision

The implementation plan is directionally correct and preserves the intended MVP architecture. It faithfully maps W0–W6 to Roadmap8 Phases 0–6, applies the A/B/C/D execution-class discipline, uses Postgres-native durable orchestration by default, and distinguishes existing components from greenfield integrations.

The owner's clarified product boundary resolves the review's apparent product conflict:

- Miniapp Studio is a **domain-agnostic software-development and DevOps orchestrator** for creating business-process miniapps.
- The coding agent is the reasoning and implementation system.
- Miniapps are the software being built and delivered; they are **not** a business-process execution runtime managed by Studio.
- Humans own GitHub review and merge.
- Studio deploys the human-merged revision to Fly Machines, verifies deployment health, and hands it over.
- Studio's responsibility ends at deployment and handoff. It does not perform ongoing customer transactions or operate the deployed business process.

This is the software-factory product specified by Roadmap8, not an RPA/business-process runtime. Earlier “miniapps are the hands” language must not be interpreted as Studio executing business operations after deployment.

The plan should not be rewritten. Keep its seven-phase sequence and production bars. Incorporate the amendments in this review into the relevant work-unit design notes and phase gates.

## 2. Findings accepted and adjudicated

### A. Product boundary — resolved by owner clarification

**Prior finding:** The “miniapps as hands” metaphor appeared to conflict with Roadmap8's software-factory boundary.

**Resolution:** No remaining blocker. The owner's explicit clarification is that Studio automates development and DevOps; the human takes over after deployment. The roadmap's “plans are DevOps plans, not capability compositions” and “no post-handoff business operations” boundaries govern.

**Required documentation:** Add this as a frozen product decision in W0. Remove or qualify any wording that could imply Studio runs deployed miniapps as business-process executors.

### B. Always-on orchestrator, Box polling, and bridge wake — substantive design amendment

The plan correctly distinguishes the always-on Studio Orchestrator from the Sprite-based Box Bridge and coding-agent Generator. It does not yet make the polling scheduler, cursor ownership, bridge provisioning, and wake behavior sufficiently explicit.

**Required design:**

1. The Orchestrator runs continuously on its managed Fly Machine and owns the durable schedule, per-connection/folder poll cursor, leases, deduplication, retry state, and reconciliation.
2. Polling is a durable scheduled job, not an in-process timer inside a Sprite that may sleep. The Orchestrator schedules and dispatches bridge poll work; the bridge is awakened or invoked as needed.
3. Use Box webhooks only where W0 proves support and the required scopes/configuration. Webhooks accelerate detection; polling/reconciliation remains the correctness path.
4. A poll result is committed with its cursor and normalized events transactionally. Pagination, rate limits, transient errors, restart, and poll/webhook overlap must not lose or duplicate work.
5. Keep the Bridge separate from the coding-agent workspace. Its Box access is read-only and restricted to the configured folder(s); it returns frozen prompt material and evidence, not broad connector credentials.
6. Specify the bridge's owner and lifecycle. Default to a dedicated bridge identity and isolated bridge Sprite per tenant/workspace or Box-connection security boundary, never a cross-tenant shared bridge. Do not create one per task. Record the exact lifecycle and provisioning point in W1.
7. Poll interval is configurable and supported by observed Box limits, latency, and cost. “30 seconds” is a probe/default, not an unexamined production guarantee.

**Phase gate:** W0 proves Box access, polling/webhook behavior, folder/version semantics, and operating limits. W1 specifies and provisions the durable bridge lifecycle. W2 implements intake.

### C. Autonomy and scope policy — substantive design amendment

The plan's risk/trust/placement axes and approval binding are appropriate, but the statement that all decision surfaces remain `confirm` is too broad if it prevents approved development work from proceeding autonomously.

The product rule is: **autonomy within explicitly authorized scope—no more, no less.** The agent autonomously chooses how to implement an approved objective; it cannot expand the objective, target, permissions, budget, or deployment authority.

W0/W3 must define a deterministic, machine-verifiable scope envelope. At minimum it binds:

- tenant/workspace, project, repository, and approved base SHA;
- task and prompt-bundle identifiers/digests;
- allowed paths, tools, and development operations;
- branch/worktree boundaries and permitted GitHub actions;
- network/dependency access rules;
- skill IDs, versions, digests, and trust labels;
- resource/time/byte/token budgets and expiry;
- required approval granularity and deployment target.

The policy model must support the three agreed inputs:

1. Task-specific natural-language instructions and approval expectations.
2. Persistent user/business policy files.
3. Agent-recommended policy changes, which are proposals only and require human authorization before activation.

Users may choose coarse- or fine-grained approval for development operations. A plan-wide approval may authorize the listed implementation steps; finer policies may require approval at specified boundaries. Platform security invariants remain non-overridable. Conflicts, ambiguous authority, and attempted scope expansion pause and ask the human; they do not silently default to broader permission.

For the intended GitHub workflow, the agent may work in an isolated branch/worktree, commit, push the authorized branch, and open/update a PR. It may not merge a protected branch. A human merges. Studio deploys only the verified human-merged revision.

**Phase gate:** W0 freezes the scope and policy contract; W3 binds approvals to it; W4 enforces it at every material execution boundary.

### D. Prompt changes and immutable bundle semantics — substantive design amendment

The plan correctly binds approvals to prompt and plan digests, but must specify prompt changes during implementation.

**Required behavior:**

- Every task runs against an immutable, content-addressed prompt bundle consisting of exact Box file IDs, versions/etags, content digests, attachment identities, and relevant policy/skill references.
- If a file in the approved bundle changes after approval, the task's authorization becomes stale. Studio signals cancellation/pause to the agent, prevents further authorized steps, records partial work, and returns to planning for a new plan revision and approval. Do not silently continue against changed intent.
- A newly arriving file that is not part of the frozen bundle is a new intake candidate. It does not mutate or interrupt the existing task unless the human explicitly relates it to that task.
- File deletion, movement, renaming, or folder position alone is not approval, cancellation, or revocation unless the human has explicitly configured and authenticated that exact convention. Prefer explicit commands bound to the target task/revision/digest.
- A change to the repository/base SHA or deployment target that invalidates the approved plan must similarly trigger revalidation and, when material, a new approval.

A settling window may help group files arriving together, but it must not determine task meaning by itself. The coding agent interprets user naming, numerical order, folder structure, references, and natural-language relationships. Studio records the exact snapshot supplied to the agent. Ambiguous grouping or dependency is routed to the human through Slack and recorded in Box.

**Phase gate:** W0 defines bundle and invalidation semantics; W2 proves snapshot capture; W3 binds the snapshot to approval; W4 tests mutation during an active run.

### E. MiniappSpec planning metadata (W0P) — defer by default

W0P proposes adding a `Planning` section to MiniappSpec and including it in content hashing. This creates coupling between the canonical miniapp artifact contract and Studio's prompt/plan/skill lifecycle, while the plan and review identify no concrete consumer requiring that coupling.

**Decision:** Defer W0P. Keep prompt, plan, task, generator, and skill provenance in Studio's durable Postgres records and content-addressed artifacts, linked by immutable IDs/digests. GitHub commit/PR provenance and deployment receipts provide the software-delivery trail.

Do not change MiniappSpec for MVP planning metadata unless a specific artifact consumer is demonstrated to require self-contained planning references outside Studio. Any later proposal must show the use case, hash/validation implications, approval compatibility, and migration strategy in a separate design note.

This does not weaken MiniappSpec validation or content hashing. It preserves the separation between the miniapp contract and the orchestration control plane.

**Phase gate:** Remove W0P from W0's critical path. If retained as a future option, park it in the deferred decisions register, not as a prerequisite for W3.

### F. Sprite Attach/session-hold (G15) — explicit W1 closure

G15 is a distinct readiness gap. Generic Sprite leases and lifecycle receipts do not prove the vendor Tasks API hold remains alive for long-running agent sessions.

**Required W1 work:**

- Prove Attach/Tasks-hold behavior against a real Sprite in an owner-authorized live test.
- Implement renewal before the documented 30-minute expiry.
- Make renewal restart-safe and tied to the durable project/task owner record.
- Test renewal failure, detach, cancellation, orchestrator restart, and long-running session behavior.
- Choose a longer hold (for example, 60 minutes) only if measured agent-session duration and vendor behavior justify it; do not change expiry speculatively.
- Ensure an expired hold is observable and does not imply that the agent process is still attached or healthy.

**Phase gate:** W1 cannot exit with G15 merely “covered by leases”; live evidence and renewal behavior are required.

### G. G1–G16 traceability — add a W1 coverage matrix

W1 should contain an auditable table mapping every readiness gap G1–G16 to:

- the concrete work item and owning package;
- the regression or fault-injection test;
- whether live verification is required;
- the evidence artifact and W1 exit criterion.

This matrix must explicitly include G15. It prevents gaps from being implicitly claimed as closed by broad statements such as “lifecycle hardening.”

**Phase gate:** Matrix exists before W1 implementation and is fully evidenced at W1 exit.

### H. Frozen-prompt delivery — content-addressed transport, direction verified

“Frozen prompt bundle in” is not a sufficient transport specification. Prompt contents must not be placed in dispatch commands, logs, or long-lived agent-session memory as the only source of truth.

**Required design:**

1. The Bridge captures the Box snapshot and writes it to an immutable, content-addressed artifact store controlled by Studio.
2. The Orchestrator records the bundle manifest and digest, then dispatches only the manifest ID/digest and authorized fetch reference.
3. The Generator retrieves the bundle through a narrowly scoped, authenticated, expiring transport and verifies the digest before use.
4. The exact transport must be chosen after checking the direction and semantics of the existing gateway `fetch_artifact` command. Do not assume the existing Sprite-to-Studio artifact-egress path can be reused unchanged for Studio-to-Sprite input delivery.
5. No Box snippet bytes, credentials, raw prompt contents, or secret-bearing paths appear in Postgres receipts or logs. Persist IDs, digests, versions, and redacted metadata.

**Phase gate:** W0 records the transport decision; W2/W3 prove bundle delivery and digest verification end to end.

### I. Lifecycle locking, leases, fencing, and external-effect semantics

The plan mentions both the existing in-process lifecycle mutex and database leases/fencing. Their authority must be explicit.

**Required design:**

- Postgres leases with monotonically increasing fencing epochs are authoritative across orchestrator instances.
- A per-Sprite in-process mutex may remain as a contention optimization, but it is not the cross-instance correctness mechanism. Avoid a single global mutex that unnecessarily serializes unrelated Sprites.
- Every journal/state transition verifies the current lease owner and fencing epoch.
- Use provider idempotency keys where the Fly API supports them. Do not claim that a Postgres lease can fence an external Fly API call if the provider does not receive or enforce that token.
- If an external call may have succeeded but the response/receipt is lost, record UNKNOWN and reconcile using provider Describe/List and durable evidence. Never blindly retry a non-idempotent operation.
- State guarantees precisely: exactly-once state transitions within the journal where constraints enforce them; provider effects are effectively-once only where provider idempotency plus reconciliation proves it, otherwise UNKNOWN quarantine prevents unsafe duplicate action.

**Phase gate:** W1 design note defines the locking hierarchy, fencing semantics, provider limitations, and crash-window tests before wiring production calls.

### J. End-to-end MVP acceptance

Add one integrated acceptance scenario that exercises the actual product boundary, not merely each phase in isolation:

1. Human creates flexible, potentially multi-file instructions in Box.
2. Studio detects, groups only when justified, freezes, and records the exact bundle.
3. OpenCode in the project Sprite investigates the repository and applicable platform/user skills, then produces a plan and any necessary questions.
4. Studio publishes the plan to Box and sends a Slack summary. Human can respond through Box or Slack.
5. Approval is authenticated and bound to the exact prompt bundle, plan revision, repository/base SHA, scope, skills, budgets, and target.
6. The agent implements autonomously within that approved scope in isolated worktrees, runs the required checks, and opens a GitHub PR.
7. A human reviews and merges the PR.
8. Studio independently verifies the human merger, PR lineage, required checks, and exact merged SHA, then deploys that revision to Fly Machines.
9. Studio verifies deployment health and sends a handoff packet to Box and Slack. It performs no subsequent business-process operations.
10. The scenario survives orchestrator restart, duplicate/overlapping Box and Slack events, interrupted agent execution, prompt mutation, and ambiguous deployment outcomes without unauthorized actions or false-green reporting.

Valid intended flows must pass; a system that blocks everything is not a successful MVP.

---

## 3. Findings mapped to the existing work units

| Work unit | Consolidated amendments required | Exit evidence |
|---|---|---|
| **W0 — Integration probes and contracts** | Freeze software-factory product boundary; specify always-on scheduler/bridge model; define autonomy policy and scope envelope; define immutable prompt bundle, grouping and invalidation; defer W0P; verify Box/Slack/GitHub/Fly scopes, limits and event support; choose prompt delivery direction. | Redacted live probe evidence; frozen contracts; threat-model delta; A–D class review; explicit deferred-decision record. |
| **W1 — Durable orchestrator spine** | Wire durable lifecycle; bridge provisioning/ownership; leases/fencing vs local mutex; G1–G16 matrix; G15 live Attach-hold renewal; restart/replay/UNKNOWN behavior; authorization and revocation; reaper and time budgets. | Restart and multi-instance tests; crash-window and UNKNOWN tests; G1–G16 traceability complete; owner-authorized live Attach/renewal evidence; no orphan or unauthorized transition. |
| **W2 — Box + Slack intake** | Gateway-only read access; durable scheduler and poll cursor; webhook acceleration plus poll reconciliation; snapshot bundle and content-addressed storage; secure delivery to Generator; two-way Slack with actor auth, signature/replay protection and durable clarification state. | Live Box folder read/version evidence; Slack two-way interaction; duplicate poll/webhook collapse; snapshot digest verified by Generator; no secret leakage. |
| **W3 — Plan generation and approval** | Platform/user Agent Skills with trust labels; scope validation; plan publication; Box/Slack decisions; configurable approval granularity; policy precedence/conflict handling; digest-bound approval and expiry/revocation. | Valid approvals work; forged/replayed/wrong-revision decisions fail; skill poisoning and self-approval attacks fail; ambiguity pauses. |
| **W4 — Implementation and PR** | Isolated worktrees; dependency-aware bounded parallelism; policy-bounded autonomous development; prompt/policy/base-SHA drift checks; stop/pause/replan semantics; tests/evidence; PR-only agent delivery. | No cross-task worktree contamination; no scope expansion; prompt mutation behavior proven; required checks evidenced; protected branches cannot be merged by agent. |
| **W5 — Merge, deploy and handoff** | Verify human merger and PR lineage through GitHub API; deploy exact merged SHA; reconcile deploy UNKNOWN; deterministic rollback policy only; complete handoff packet; no post-handoff operations. | Forged/unmerged/wrong-SHA deploy refused; real scratch Fly Machine deployment; health verification; complete handoff; no runtime business actions by Studio. |
| **W6 — Hardening and rollout** | Full adversarial battery; chaos/restart/duplicate/race/lease/prompt-drift tests; tenant isolation; cost/latency bounds; freeze/rotation/offboarding; integrated MVP scenario; staged rollout. | All roadmap hard invariants hold; zero unauthorized approval/merge/deploy, cross-tenant access, secret leakage, or unsafe UNKNOWN retry; valid flow succeeds end to end. |

## 4. Decisions and non-decisions

### Confirmed product decisions

- MVP means the complete Roadmap8 product with production bars; it is not a hackathon demo or a mock-backed shortcut.
- Box is the primary human work interface and durable file workspace; users may organize files and express intent flexibly.
- Slack is two-way communication for notifications, clarification, approval, rejection, revision, cancellation, and other explicit decisions.
- Postgres is Studio's authoritative operational state; Box and Slack are command/presentation surfaces and evidence mirrors.
- The agent harness is the brain; OpenCode is the first implementation, behind a future provider-neutral boundary only where justified.
- Platform and user-managed Agent Skills are both supported; skills guide reasoning but do not grant permissions or expand scope.
- A persistent project Sprite is used with isolated per-task worktrees and thread-scoped agent sessions; independent work may proceed in bounded parallelism.
- The agent may implement and open PRs within the approved scope. It cannot self-approve or merge protected branches.
- A human merges. Studio deploys the verified merged revision to Fly Machines and hands over.
- Studio has no responsibility for ongoing business operations after handoff.
- Autonomy is bounded by explicit human instructions and deterministic policy: no more, no less.

### Deferred or evidence-dependent decisions

- Box webhook availability and exact subscription model: W0 probe; polling remains correctness path.
- Exact Box folder identity and multi-file bundle grouping heuristics: W0 contract; ask human on ambiguity.
- Exact Box-to-Generator transport: W0 design based on actual direction/security of gateway APIs.
- MiniappSpec planning metadata (W0P): deferred unless an external consumer proves necessity.
- DBOS adoption: deferred per ADR-001; Postgres-native durable journal is default.
- Poll interval and operating costs: set from W0 measurements, not assumption.
- Attach hold duration beyond 30 minutes: choose from live measurement, not speculation.

## 5. Approval and authorization decision

**Review verdict: Approved with amendments.**

**W0 authorization:** W0 may begin as specified in Roadmap8: read-only integration probes, contract/design work, and redacted evidence collection. The product-boundary ambiguity (the earlier F1) is resolved by the owner's explicit statement that Studio's responsibility ends at deployment and human handoff.

**W0 exit conditions:** Before W1 begins, W0 must record the design decisions for scheduler/bridge wake, policy and scope envelope, prompt bundle/grouping/invalidation, W0P deferral, and secure frozen-prompt delivery. W0 must also preserve the roadmap's original phase-0 gate and threat model.

**Downstream authorization:** W1–W6 are not blanket-authorized by this review. Each work unit remains subject to its own phase gate, owner authorization for live operations, and the roadmap's existing production acceptance criteria. No migration, live provisioning, model spend, GitHub write, Fly deployment, commit, or push is authorized merely by this review.

## 6. Final assessment

Roadmap8 as an MVP is coherent and viable. The main risks are not that the architecture needs a different framework; they are incomplete contracts at a handful of boundaries: always-on scheduling versus sleeping Sprites, autonomous implementation versus explicit scope, immutable prompt snapshots versus mutable Box files, durable leases versus external provider effects, and the ownership of the Bridge Sprite.

Resolve those boundaries in W0/W1 as mapped above. Keep the seven-phase roadmap, preserve its hard invariants, and do not let the amendments grow into a platform rewrite.

**Governing rule:** Humans define the outcome and authorization. The coding agent determines how to accomplish the approved development work. Studio enforces scope and durable control. GitHub preserves human code ownership. Fly Machines receive the deployed software. Humans take over after handoff.
