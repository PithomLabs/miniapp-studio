## prompt

list the dimensions of all the entities (roles, etc) as a matrix that Miniapp Studio is tracking as far as these all Neon durable state is concerned, brief reply only

## answer


Miniapp Studio's Neon database is the **authoritative durable control-plane state**, not the repository for every external artifact or Miniapp business record.

Here is the consolidated entity/dimension matrix.

## **Neon durable-state entity matrix**

| Entity / aggregate              | Dimensions tracked                                                                                                                 |
| ------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------- |
| **Tenant**                      | `tenant_id`, identity, status, isolation boundary, creation/update timestamps                                                      |
| **Workspace**                   | `workspace_id`, tenant, provider, external workspace/account ID, connection reference, capabilities, status                        |
| **Project**                     | `project_id`, tenant, workspace, GitHub repository, branch, Fly app, project Sprite, configuration                                 |
| **Human actor**                 | `actor_id`, provider identity, tenant membership, role, authority, trust level, status                                             |
| **Platform role**               | Role ID/name, scope, assigned actors, permitted operations, lifecycle                                                              |
| **Workload identity**           | Workload ID, type, tenant/project binding, token hash, version, status, expiry, revocation                                         |
| **Capability grant**            | Grant ID, tenant, subject type/ID, object, operations, state, expiry, ceremony reference, version, actor                           |
| **Ceremony**                    | Ceremony ID, tenant, grant, actor, purpose, artifact fingerprint, provenance, consumption status                                   |
| **Task / workflow**             | Task ID, tenant, project, objective, source, phase, lifecycle state, parent/dependencies, budgets, retry state                     |
| **Intake event**                | Provider, external event ID, tenant/workspace, actor, channel/thread/file, event type, cursor, deduplication key                   |
| **Prompt snapshot / bundle**    | Bundle ID, task, Box file IDs, versions/ETags, paths, content digests, attachments, timestamps, content reference                  |
| **Plan / revision**             | Plan ID, task, revision, parent revision, objective, scope, DAG, repository/base SHA, digest, generator                            |
| **Approval / decision**         | Approval ID, actor, channel, task, plan revision/digest, decision, status, expiry, revocation                                      |
| **Authorization envelope**      | Tenant/project/task, permitted paths, tools, capabilities, skills, Kernel pins, budgets, prohibited actions, expiry                |
| **Harness session**             | Session ID, task, project Sprite, harness, phase, session state, lease/fencing identity, start/end, failure                        |
| **Sprite / workspace resource** | Resource ID, project/task binding, provider ID, observed state, ownership, lease, lifecycle operations                             |
| **Skill / tooling provenance**  | Skill ID/version/digest, trust class, source, harness/model configuration, allowed tools                                           |
| **Operation / outbox / lease**  | Operation ID, idempotency key, resource, expected state, attempt, lease owner, fencing token, result, `UNKNOWN` reconciliation     |
| **GitHub change**               | Repository, branch, commit/base/head SHA, PR, checks, reviewer/merger identity, merge event                                        |
| **Deployment / handoff**        | Deployment ID, approved commit, artifact digest, Fly app/Machine, result, health evidence, runtime-contract digest, named operator |
| **Audit / receipts**            | Event ID, tenant, actor/workload, action, object, decision, result, provenance, timestamp, correlation ID, digest                  |

## **Important separation of authority**

| Information                                                           | Authoritative location                                  |
| --------------------------------------------------------------------- | ------------------------------------------------------- |
| Tenant, grants, sessions, workflow state, approvals, leases, receipts | **Studio Neon**                                         |
| Human prompts, policies, visible plans and handoff artifacts          | Box                                                     |
| Human conversations and interaction events                            | Slack; normalized decisions persisted in Neon           |
| Source code, branches, PRs and merges                                 | GitHub                                                  |
| Sprite and Fly resource state                                         | Provider, with references and observed evidence in Neon |
| Miniapp business data and K5/K6/K8 effect records after handoff       | Miniapp-owned Postgres, **not Studio Neon**             |

**The important distinction:** Neon tracks identity, authority, lifecycle, provenance, execution and evidence across the software factory. It does not become the business database for every Miniapp.

Also, this is the logical entity inventory, not a claim that every row already exists as a physical Neon table. Some are implemented, others are defined by roadmap8.3 or remain phase-gated.

The central modeling dimensions are:

**Identity × Tenant × Scope × Authority × Lifecycle × Provenance × Time × Version × Relationships × Evidence.**

Those dimensions should consistently govern every durable Studio entity.&#x20;



## prompt

so why all of that complexity, are all of those really needed? reply around categories, brief only

## answer

No. **We need the necessary control-plane guarantees, not a database table for every concept.** The previous matrix was a logical inventory, not a prescription to implement every entity independently.

I would simplify into four categories:

| Category                               | What it covers                                                                                | Necessity                                                            |
| -------------------------------------- | --------------------------------------------------------------------------------------------- | -------------------------------------------------------------------- |
| **1. Identity and authority**          | Tenant, workspace, project, actor, workload identity, grants, permissions                     | Essential                                                            |
| **2. Work orchestration**              | Task, workflow state, prompt/plan references, approvals, leases, retries, idempotency, outbox | Essential                                                            |
| **3. Execution and delivery evidence** | Agent sessions, Sprite references, GitHub PR/commit, deployment, handoff, receipts            | Essential where needed for recovery, verification and accountability |
| **4. Integration metadata**            | Box events, Slack threads, provider IDs, cursors, skill versions and digests                  | Only what is needed for deduplication, provenance and reconciliation |

### **What we should avoid**

- Building a generalized enterprise RBAC system prematurely.
- Mirroring entire Box, Slack, GitHub or Fly databases in Neon.
- Storing Miniapp business data in Studio Neon.
- Creating separate tables for every lifecycle concept when a single aggregate suffices.
- Persisting transient information that can safely be reconstructed.
- Building generalized workflow, notification or connector registries without demonstrated need.

### **My architectural principle**

**Persist only what Studio must remember to survive a crash, enforce authority, prevent duplicate effects, resume work, prove decisions, and complete handoff.**

Everything else should be derived, transient, or owned by its respective provider.

I would make this a standing database-design rule: **minimum durable state, maximum explicit guarantees.** That is how we keep Miniapp Studio lean without sacrificing reliability or security.


**Locked as a binding Miniapp Studio architecture decision.**

### **Durable-state design rule**

> **Persist only what Studio must remember to survive a crash, enforce authority, prevent duplicate effects, resume work, prove decisions, and complete handoff. Everything else should be derived, transient, or owned by its respective provider.**

The four categories are:

1. **Identity and authority** — tenants, actors, workloads, grants and permissions.
2. **Work orchestration** — tasks, workflow state, prompt/plan references, approvals, leases, retries and idempotency.
3. **Execution and delivery evidence** — sessions, resource references, PRs, deployments, handoffs and receipts.
4. **Integration metadata** — only necessary provider IDs, event cursors, deduplication and provenance.

### **Binding constraints**

- Minimum durable state; maximum explicit guarantees.
- No mirroring entire external provider databases.
- No unnecessary tables or generalized registries.
- No Miniapp business data in Studio Neon.
- No persistence of safely reconstructible transient information.
- No premature enterprise RBAC or workflow-engine abstractions.

**This is now the default design and review standard for all future Studio database schemas and persistence decisions.**

No repository or roadmap files have been modified yet.



## prompt

in light of above, are the dev:test tests still essential or not


## answer

**Yes, but not every&#x20;**`dev:test`**&#x20;test deserves equal priority or needs to run on every change.**

Our minimum-durable-state principle should also apply to testing: test the guarantees that justify persistence, not every implementation detail.

### **Recommended test categories**

| Category                            | Essential tests                                                                      | Execution frequency                     |
| ----------------------------------- | ------------------------------------------------------------------------------------ | --------------------------------------- |
| **1. Core correctness**             | State transitions, validation, idempotency, error handling                           | Every change                            |
| **2. Security and authority**       | Tenant isolation, RLS, grants, ACLs, ceremony verification, no-PUBLIC                | Every relevant change                   |
| **3. Durability and recovery**      | Transactions, concurrency, fencing, retries, UNKNOWN reconciliation, atomic receipts | When affected; mandatory before release |
| **4. Integration contracts**        | Neon migrations, effective privileges, Box/Slack/GitHub/Fly boundaries               | When affected; phase gates              |
| **5. Regression and compatibility** | Previously fixed bugs and cross-package behavior                                     | CI and release gates                    |

### **What I would eliminate**

- Duplicate tests proving the same invariant.
- CRUD tests with no meaningful security or lifecycle implications.
- Tests for transient state that does not need persistence.
- Excessive Neon round trips for pure Go logic.
- Tests that merely mirror implementation rather than challenge its guarantees.

### **My recommendation for&#x20;**`task dev:test`

Keep it, but establish three execution levels:

1. **Fast:** DB-free unit tests and static guards on every change.
2. **Focused:** disposable Neon tests for the affected database invariants.
3. **Full:** complete integration/regression suite at milestone completion and before release.

For example, changing grant evaluation requires focused grant and privilege tests—not necessarily rerunning every Box, Slack and Fly integration test.

**The principle: fewer tests, stronger guarantees. Never sacrifice tests for authorization, tenant isolation, concurrency, migration safety or crash recovery merely to make the suite smaller.**

I would retain `task dev:test` as the canonical test entry point and optimize its test selection rather than remove it.



## prompt

since we removed the UI from Studio, is it safe to say that we can reconstruct the UI and workflow state per the durable state metadata stored in Neon, right? brief reply


## answer

**Yes, with one important qualification.**

We can reconstruct the **workflow interface and operational state as a projection of durable metadata**, without making the UI itself a source of truth.

Neon provides:

- Tasks, lifecycle states and dependencies.
- Actors, tenants, permissions and approvals.
- Prompt/plan references and digests.
- Agent sessions and execution history.
- Leases, retries, failures and reconciliation status.
- GitHub PR, deployment and handoff references.
- Audit records and receipts.

Other systems supply the underlying artifacts:

- Box: prompts, plans and documents.
- GitHub: source code, PRs and commits.
- Fly: deployment and runtime observations.
- Slack: conversation history.

**The architectural principle:**

> The UI is disposable. Durable state and evidence are authoritative. Any future UI, CLI or MCP client should be able to reconstruct the relevant workflow view from those sources.

One caveat: reconstruction is limited by retained history, artifact availability and provider reconciliation. Neon alone does not contain every artifact or every real-time provider state.

This is exactly why retiring the UI is architecturally safe.