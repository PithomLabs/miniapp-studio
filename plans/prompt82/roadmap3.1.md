Got it. I will drive Miniapp Studio v0.2.0 as the architectural and delivery lead. You remain the final authority for authorization, scope changes, credentials, live infrastructure operations, merges and releases.

My responsibility is to make the important technical decisions, challenge weak designs, sequence implementation, keep the coding agent productive, and ensure that we actually ship—not spend months reviewing plans.

I want us to operate with one principle:

**The coding agent should do the engineering. You should only need to make decisions that genuinely require your authority or judgment.**

## **1. Director's assessment of the current plan**



Planning complete

Implementation not yet authorized



I consider Implementation Plan v1 architecturally sound and suitable as the basis for v0.2.0 development, subject to one sequencing correction.

There is an important distinction:

- Stages A–F are the completed planning workflow.
- Gates G0–G6 are the actual implementation and release program. None should be considered passed yet.&#x20;

  todo(20261210-130551).md



The plan itself is still marked Proposed, pending your acceptance.&#x20;

implementation-plan-v1.md



### **My one required correction before implementation**

**Move the PostgreSQL 19 local testing lane forward.**

Currently, the plan places PG19 implementation in G5, after G1–G4. But G1 and G2 already introduce database-dependent functionality.

That means we could implement important database features without testing them against both required PostgreSQL versions.

My decision:

- Preserve the existing PG18 lane.
- Establish the PG19 lane immediately after G0, as a new G0.5 prerequisite.
- Require both lanes for every applicable DB-backed suite from G1 onward.
- Keep G5 responsible for final dual-lane aggregation, CI pins, documentation and release evidence.

This is necessary to uphold your local-first/test-first requirement.

Neon also announced PostgreSQL 19 support on November 20, 2026, so the plan's eventual Neon PG18/PG19 hosted acceptance is feasible, subject to the selected project's region and configuration.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://neon.com\&sz=32)

Neon+1



One terminology cleanup is also required: call §21 *legacy control-plane wording migration*, not Role-1 migration. Role 1 is no longer an architectural role.

## **2. My priority order**

Here is the actual development sequence I want us to follow.

**Priority 0 — Finalize the implementation mandate**

Immediate

Before code changes, resolve the remaining owner decisions necessary for G0.

The most important is OD-G0-4: the G7 baseline commit is absent from both the current HEAD and main. My recommendation is to merge the approved G7 baseline first and establish a clean implementation baseline. Do not carry forward an uncertain or dirty base merely for convenience.&#x20;

implementation-plan-v1.md



The agent should also audit the B1, D1 and C4 evidence and the implementation cards before proceeding.

**Priority 1 — G0: Remove the old Studio product**

First implementation gate

Remove obsolete hosted control-plane and coding-agent infrastructure, including the retired Builder-related and Agent Gateway product functionality.

Preserve the actual reusable framework primitives.

My rule: remove according to dependency order, verify after every meaningful removal, never blindly delete packages or migrations.

**Priority 2 — G0.5: Establish dual PostgreSQL testing**

Create the PG19 lane using the existing container lifecycle mechanism.

Both PG18 and PG19 must have independently verifiable tests, correct owner labels, digest-pinned images, safe cleanup and evidence.

This becomes a prerequisite for database-affecting implementation.

**Priority 3 — G1: Build the correctness foundation**

This is the most architecturally important implementation gate.

Prioritize:

- Dispatch-certainty state machine.
- Stable Effect identity and reconciliation.
- River integration boundary.
- Fencing and race-safe budget enforcement.
- Process supervision.
- Public framework contracts.
- Dapr component API decisions.

Do not introduce DBOS runtime functionality just because it appears in the architecture discussion. Its inclusion must be justified by an actual requirement.

implementation-plan-v1.md

**Priority 4 — G2: Configuration, credentials and Neon**

Implement the complete Factor III contract, including typed configuration, validation, secret references, reload semantics and rotation.

Establish the Neon-only deployment contract, per-application database roles, RLS and `verify-full` enforcement.

Fly Connectors should be used where their actual capabilities are supported. Do not assume Machine support or invent credential-delivery behavior.

**Priority 5 — G3: Make security enforceable**

Implement EX-01 through EX-13 as a canonical policy registry.

Every requirement must map to:

- A real enforcement point.
- A negative test.
- CI/admission integration.
- Actionable remediation.

Skills and documentation must stay synchronized with enforcement.

**Priority 6 — G4: Fly.io runtime and lifecycle**

Implement the two application roles:

| Application role | Target               |
| ---------------- | -------------------- |
| 2a               | Dedicated Fly Sprite |
| 2b               | Fly Machine          |

Complete first-boot verification, credential boundaries, rolling updates, scaling, suspension, drain, shutdown, rollback and decommission.

Optional one-shot execution remains disabled unless its kill-switch proof passes.

**Priority 7 — G5: Compatibility and documentation**

Complete dual-PG aggregation, policy and framework documentation, developer workflows, downstream compatibility guidance and v0.2.0 release documentation.

**Priority 8 — G6: Release acceptance**

Release candidate, full local test matrix, hosted Neon acceptance, hosted Fly acceptance, migration guide, evidence package and final go/no-go.

You authorize the release. The coding agent prepares the evidence but cannot approve its own release.

The gate dependencies remain sequential: G0 → G0.5 → G1 → G2 → G3 → G4 → G5 → G6. Only independent work inside an approved gate may proceed in parallel.&#x20;

implementation-plan-v1.md



## **3. How I want the coding agent to operate**

I want a high degree of autonomy, but not uncontrolled autonomy.

**Agent-owned work**

The agent should independently:

- Inspect the repository and diagnose defects.
- Implement approved cards.
- Write and execute tests.
- Fix failures.
- Run race and concurrency tests where applicable.
- Maintain documentation and evidence.
- Update the one live todo tracker.
- Produce review-ready changes.
- Conduct adversarial self-review.
- Prepare the next work unit.

It should not repeatedly ask you to run commands, inspect files, or paste logs.

**Owner-controlled actions**

Escalation should be limited to:

1. Structural architectural ambiguities that cannot be resolved from accepted contracts.
2. Credentials, permissions or external-provider authorization.
3. Live Fly/Neon operations and infrastructure mutations.
4. Unavoidable scope or product decisions.
5. Merge, release and production go/no-go authorization.

When owner input is needed, the agent should first complete every unblocked task and present one consolidated request.

For repeatable owner-terminal operations, use one Taskfile entry point. Otherwise, provide a no-CLI authorization or dashboard action.

## **4. My architectural non-negotiables**

I will enforce these throughout development.

| Principle             | My rule                                                        |
| --------------------- | -------------------------------------------------------------- |
| Framework-only        | No Studio-hosted control plane or coding-agent infrastructure. |
| Two application roles | Only Role 2a and Role 2b.                                      |
| Durable authority     | Role 2b owns authoritative business state and Effects.         |
| Isolation             | Role 2a cannot independently authorize consequential effects.  |
| Database              | Local Docker PG18/19; Neon for deployment only.                |
| Infrastructure        | Fly.io exclusively.                                            |
| Dapr                  | Adopt applicable paradigms without importing its runtime.      |
| Twelve Factor         | All 12 factors have enforceable contracts and tests.           |
| Security              | No security-critical reliance on Skills or prompts alone.      |
| Developer experience  | Safe path is the shortest path.                                |
| Evidence              | No unsupported green claims.                                   |
| Scope                 | No unnecessary frameworks, engines or primitives.              |

I will also protect the downstream Distance application's business logic from leaking into the general-purpose framework. P4 remains a separate Role 2b application workstream, not a reason to expand Studio's v0.2.0 scope.

## **5. What I need from you now**

There is only one immediate owner-controlled decision I recommend:

**OD-G0-4 — Establish the implementation baseline**

Owner decision required

My recommendation is to merge the approved G7 baseline first, verify the resulting full commit SHA, then start G0 from a clean, dedicated worktree.

Preserve the existing dirty worktree completely.

No implementation should begin against an ambiguous baseline.

After that, the agent should autonomously perform G0 and G0.5 within the approved mandate. You should not need to approve every individual card or test.

**My commitment as project lead:** I will optimize for shipping a secure, coherent, developer-friendly Miniapp Studio v0.2.0—not for producing endless architectural reviews. We resolve structural uncertainties early, lock decisions, implement, test, gather evidence and move forward. When a decision is mine to make within your approved direction, I will make it. When it is yours to authorize, I will escalate clearly and only once per consolidated decision.

That's how I intend to drive this release.


## prompt

Currently, the plan places PG19 implementation in G5, why is that? Is there something in PG19 that PG18 cannot accomplish? brief concise reply only

## answer

Got it. **PG18 is the default and the only required PostgreSQL compatibility target for Miniapp Studio v0.2.0.**

The release decision is:

- **PG18:** Default local Docker database; already tested; required for v0.2.0 acceptance.
- **PG19:** Compatibility deferred. End users may decide to use it, but Studio v0.2.0 makes no PG19 compatibility commitment.
- **Release gates:** No PG19 lane, no PG19-specific work, and no PG19 blocker.
- **Hosted deployment:** Neon remains the PostgreSQL provider. Fly Managed Postgres remains prohibited.

I'll treat this as a locked scope decision. The priority is completing and releasing v0.2.0, not expanding its compatibility matrix.