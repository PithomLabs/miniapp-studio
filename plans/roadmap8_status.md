Miniapp Studio roadmap — current orientation
The big picture is still one multi-tenant SaaS platform with two distinct experiences, a shared backend, and a Go-based miniapp software factory.

There are three things to keep separate:
1. The product roadmap: what Miniapp Studio is becoming.
2. The engineering roadmap: how the platform gets built and released.
3. The immediate implementation queue: what the coding agent is authorized to work on now.
I checked the consolidated Miniapp Studio Ultimate Roadmap on GitHub, dated November 27, 2026. The latest local plans and decisions from this conversation provide additional updates beyond that document.
1. Product direction: two roadmaps, one platform
Shared Miniapp Studio platform

Go · Neon PostgreSQL · Riverqueue · Fly.io · GitHub · multi-tenant identity, authorization and audit

Roadmap A

Engineering Studio

Developers and engineering agents manage application creation, code, tests, approvals, previews and releases.
B0–B5


Roadmap B

Automation Operations Studio

Operators, QA, managers and administrators manage automations, execution, approvals, exceptions and operational health.
R0–R8



Two separate information architectures, not two duplicated backends.

Roadmap A — Engineering Studio
Milestone	Purpose	Last documented status
B0	Manage one development task, conversations and approvals	Accepted
B1	Local development loop, checkpoints, Git awareness, three-environment contract	Accepted
B2	Remote Builder Sprite, resident agent, connectors, handoff and recovery	In progress; live proofs remain
B3	Per-PR Application Preview using Fly and Neon	Planned; UI partially present, preview backend absent
B4	Logs, troubleshooting and recovery loop	Planned
B5	Staging, production, release and rollback controls	Planned

The key product idea: Studio must be able to develop itself through the same controlled software-engineering lifecycle it offers to customers.

Roadmap B — Automation Operations Studio
Phase	Purpose
R0	RPA domain architecture and contracts
R1	Hierarchical multi-tenancy and tenant lifecycle
R2	Automation catalog, definitions and versioning
R3	Scheduling, orchestration and execution runtime
R4	Operations, QA and management workspace
R5	Automation preview, staging, promotion and rollback
R6	Tenant onboarding and administration
R7	Metering, quotas and billing readiness
R8	Enterprise scale, resilience and governance

Roadmap B is a separate operations experience. The roadmap's November 27 status matrix marks its features as planned, not delivered. Billing remains deferred; quota enforcement is still part of the intended platform.
2. Engineering delivery sequence
The umbrella roadmap sequences platform implementation into ten phases.
Phase	Main deliverable	Purpose
0	Foundations	Engineering constitution, governance, GitHub model, Neon-first foundation
1	Contracts and tenancy design	Freeze execution contracts, tenancy, Neon topology and staging/production ADRs
2	Class A/B runtime + Catalog v0	First usable execution substrates and internal dogfooding
3	Effects and capability boundary	Token broker, effect ledger, reconciliation, kill switches
4	CI infrastructure	Fly-based CI controller, isolated CI Sprites, Neon branch per validation run
5	Resident agent and handoff	Real Builder Sprite execution with checkpoints and recovery
6	Per-PR Application Preview	Temporary Fly application and Neon branch for each PR
7	Class C/D runtime + Runs UI	Bounded batches, selective durable workflows, approval and exception views
8	Staging	Persistent Fly and Neon staging environments
9	Production	Protected infrastructure, digest-bound approvals, release and rollback

The numbering is important: the engineering delivery sequence is Phase 0–9; the Engineering Studio UI milestones are B0–B5; the Operations Studio product roadmap is R0–R8. They are related but not interchangeable.
3. The underlying runtime architecture
The platform is intended to use one engineering discipline for every business automation, with four execution classes:
Class	Workload	Intended mechanism
A	One synchronous operation	Go handler and PostgreSQL transaction
B	One independently retryable background job	Riverqueue
C	Bounded multi-step batch	Riverqueue plus durable progress records; possible DBOS pilot
D	Durable workflow with waits, approvals, checkpoints or sagas	DBOS only if ADR-001 requirements are satisfied

Three dimensions remain independent:
- Execution: A, B, C or D.
- Placement: local, Sprite, Machine or hybrid.
- Trust: dry-run, confirm or autonomous.
The platform, not each generated miniapp, should own common mechanisms such as idempotency, authorization, approval gates, external-effect tracking, reconciliation, tenant context and blast-radius limits.

Neon is the mandatory PostgreSQL provider throughout development, CI, previews, staging, production and generated applications. Verified TLS using sslmode=verify-full is a hard requirement.

Fly responsibilities remain distinct:
- Sprites: untrusted or agent-generated development execution.
- Machines: hosted Studio, workers and deployed application runtimes.
- Riverqueue: asynchronous Studio work, backed by PostgreSQL.
- GitHub: source-code authority and human-controlled merge.
River's intended role is particularly important for Classes B/C. It does not replace Studio's durable task, authorization and approval records.
4. MiniappSpec v3 — an important architectural todo
Design completed; implementation not started
This is the most important new specification decision from our recent discussion.

The previous MiniappSpec v1 became too ambitious. It attempted to define application identity, data entities, UI, workflows, capabilities, business operations, policies, fixtures and presentation in one contract. The v2 brief then proposed an API-only and composable application model.

Your latest directive narrows the purpose further:

MiniappSpec is metadata and provenance only. It is not an execution specification or source of authority.

The v3 document I prepared is the guideline for that redesign:

Download MiniappSpec v3 — Flat Metadata and Provenance Contract
What v3 should look like
miniappspec.json — deliberately flat

{
  "schemaVersion": "miniappspec/v3",
  "id": "invoice-review",
  "name": "Invoice Review API",
  "version": "1.0.0",
  "description": "Invoice review decisions.",
  "apiContract": "openapi.yaml",
  "createdAt": "2026-12-01T09:00:00Z",
  "createdBy": "principal:usr_123",
  "generator": "miniapp-studio",
  "model": "provider/model-id",
  "originRef": "task:task_abc123"
}
  


Proposed contract, not yet implemented.

No nested DSLs, no arbitrary extension maps, no duplicated definitions.
Where everything belongs after v3
Concern	Correct owner
Identity and provenance	MiniappSpec
HTTP routes and request/response schemas	OpenAPI
Business rules	Miniapp Go implementation and tests
Tenant ownership and authorization	Studio control plane and Neon
Tasks and approvals	Studio durable records
Background jobs	Riverqueue
Agent execution	Fly Sprites
Application deployment	Fly Machines
Source-code authority	GitHub
Credentials and runtime configuration	Studio security/deployment infrastructure

MiniappSpec implementation TODO
I would organize this as a separate, gated workstream:
1. S0 — Repository audit
   
   Inspect spec/, all readers and writers, approval, runner, deploy, bundle and receipt consumers, render/, wizard/, genbuild/, geninput/, approve/review.go, and contract.MiniappManifest.
   
   Establish which consumers still treat MiniappSpec as execution authority.
2. S1 — Resolve the contract ownership conflict
   
   The existing umbrella roadmap expects a canonical MiniappSpec and a manifest carrying execution classification, trust modes and limits. V3 deliberately removes those responsibilities.
   
   Decide where the necessary execution metadata lives without creating another competing editable manifest. Preserve frozen R0/S1 contracts unless explicitly authorized otherwise.
3. S2 — Freeze v3 contract tests
   
   Test strict decoding, required fields, versioning, path traversal, symlinks, size limits, provenance and the absence of execution or authorization behavior.
4. S3 — Implement the minimal descriptor
   
   Replace the old contract with the small flat structure. Reuse existing secure-read mechanisms. Compute integrity digests externally in Studio records.
5. S4 — Migrate consumers
   
   Remove UI and workflow DSL dependencies, move API description to OpenAPI, and route authorization decisions to Studio's actual authority systems.
6. S5 — Migrate v1 artifacts and verify
   
   Produce an inventory and migration report. Preserve historical artifacts. Never silently discard non-empty v1 business logic or workflow information.
One important unresolved point: the relationship between spec.MiniappSpec, contract.MiniappManifest, tool manifests and the Roadmap A/B execution catalog must be reconciled before implementation. The answer must not be to reintroduce the same complexity under a different filename.
5. Current implementation queue
Based on the latest plans and approvals in our conversation, the immediate sequence looks like this:
Workstream	Latest known state	Next gate
Credential CLI U1–U5	Implemented; adversarial review completed	Remediate findings
Credential remediation R1–R6	Authorized	Complete fixes and tests
Neon-backed authentication tests	Outstanding	Owner-side approved disposable Neon validation
MiniappSpec v3	Design document created	Repository audit and implementation plan
Roadmap A B2	In progress	Live Sprite/Gateway and handoff evidence
Phase 1 / R0 contracts and tenancy	Design workstream	Reconcile contracts and owner approvals
Class A/B runtime and Catalog	Planned	Phase 1 contract gates
Preview, staging and production	Planned	CI, Sprite and release gates

Current priority: credential remediation
The latest approved plan, plans/prompt52.1_plan.md, authorizes R1–R6 to fix seven P2 findings from the adversarial review:
- F-01: unchecked secret-file read.
- F-02: multi-source credential resolution bypass.
- F-03: dead credential-doctor file audit.
- F-04: unbounded authentication request bodies.
- F-05: unsafe secret-file creation.
- F-06: unsafe concurrent operators-file updates.
- F-07: unrestricted bootstrap fallback.
The approval requires preserving unrelated working-tree modifications and leaving the DB-backed tests outstanding unless the approved disposable Neon environment is available. The implementation completion report has not yet been provided in this conversation, so I would not call these fixes complete yet.

The final credential acceptance gate is more than green offline tests: the specified login and connector database-backed tests must explicitly PASS, not SKIP.
6. What I would do next, in order
My recommended sequence is:
1. Finish credential R1–R6. Close the P2 findings and obtain the outstanding Neon-backed test evidence.
2. Finalize the MiniappSpec v3 architectural decision. Resolve the manifest/metadata ownership conflict before authorizing code changes.
3. Produce the MiniappSpec implementation plan. Use source-backed consumer inventory, contract tests first, explicit migration behavior and a rollback strategy.
4. Advance B2. Complete its real Sprite execution, handoff and recovery evidence.
5. Continue the Phase 1/R0 foundation. Freeze the required domain, tenancy and execution contracts without breaking accepted R0/S1 interfaces.
6. Build the first useful Class A/B vertical slice. Dogfood it with Studio's own internal automations and make its execution visible in the catalog.
Do not start the Operations Studio R0–R8 UI implementation ahead of its domain and execution foundations. Roadmap B can have its information architecture designed independently, but should consume shared services rather than create its own backend.

7. The overall destination
Miniapp Studio
A multi-tenant software factory
It accepts human intent, coordinates authorized AI engineering, and produces independently deployable API applications.

Engineering Studio

Builds and maintains applications through a rigorous development lifecycle.

Automation Operations Studio

Discovers, supervises, governs and monitors the automations businesses use.

Shared platform

Go · Neon · Riverqueue · Fly.io · GitHub · secure credentials · durable state · tenant isolation.

The product promise: Customers describe what they need. Studio orchestrates how the software gets built, verified and delivered. Customers retain ownership and operation of the resulting applications.

The key next architectural decision is MiniappSpec v3: make its metadata-only role explicit throughout the codebase, and determine where the execution manifest responsibilities move. That prevents the old contract complexity from quietly reappearing in the next phase.