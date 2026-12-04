# Technology Boundary Policy v1

| Field | Value |
|---|---|
| Document ID | `technology-boundary-policy` |
| Version | **v1** |
| Date | 2026-12-03 (UTC) |
| Status | PROPOSED (awaiting Owner approval; not enforceable until approved) |
| Supersedes | None (first version) |
| Source | `plans/technology-boundary-invariant-implementation-plan-v2.md` §4 (transcribed verbatim) |
| Authority | `plans/prompt76.md` §1 (Owner-approved direction) |

> Versioning: this document follows the §16 rule — immutable after publication;
> changes create `technology-boundary-policy-v2.md` with a `Supersedes` reference.

---

## 1. The invariant

Miniapp Studio is technology-agnostic for business application integrations and
implementation choices, around a closed infrastructure substrate: Go (framework
language); PostgreSQL 18 on Neon with `verify-full` TLS (sole database); River and
DBOS (sole queue/workflow technologies, selected per-operation by Class A–D with ADR
qualification where required). No other database, queue, workflow engine, or
infrastructure provider becomes a framework dependency or supported alternative
without explicit Owner approval recorded in a new policy version.

## 2. Framework and infrastructure boundary

- Go remains the framework implementation language.
- PostgreSQL is the only supported database engine.
- Neon is the mandatory PostgreSQL platform across development, CI, preview,
  staging, production, and authorized application environments.
- Riverqueue and DBOS are the only approved queue/workflow execution technologies,
  governed by the operation's Class A–D requirements and applicable ADR rules.
- No other database engine, queue implementation, workflow engine, or infrastructure
  provider becomes a framework-level dependency or first-class supported alternative
  without explicit Owner approval.
- This policy does not require every Miniapp to use every approved technology.

Deployment and execution-environment policies (Fly Machines, Sprites, deployment
topology, compute placement, trust boundaries) remain independently authoritative
and are not modified by this policy.

## 3. Class A–D execution matrix

| Class | Required execution model | Database |
|---|---|---|
| A | Synchronous Go handler and PostgreSQL transaction. No queue or workflow engine by default. | Neon PostgreSQL |
| B | Riverqueue for one-shot, independently retryable background jobs, with transactional enqueue. | Neon PostgreSQL |
| C | Riverqueue plus durable progress and per-record idempotency by default. DBOS only when workload-specific evidence and the required ADR justify it. | Neon PostgreSQL |
| D | PostgreSQL-native durable execution by default. DBOS only after the applicable ADR-001 qualification gates are satisfied and the decision is approved. | Neon PostgreSQL |

Rules:

- Execution class is assigned per operation, not per Miniapp.
- Class, compute placement, and trust mode are independent dimensions.
- Async, scheduled, or multi-step execution alone does not justify DBOS.
- The same workload must not be routed to River and DBOS as competing authoritative
  execution substrates.
- DBOS adoption must satisfy the qualification requirements and human-review
  authority. Automated checks may validate the record and evidence but must not make
  the business-consequence or net-complexity judgment.
- No operation may infer permissions from its execution class or compute placement.
- Explicit idempotency, recovery, effect reconciliation, and partial-failure semantics
  are preserved per class.

**Ruled composition (Owner decision D1):** River owns job delivery, scheduling, and
queue retries. Minirun/K5–K8 own execution safety: claims, fencing, idempotency, and
effect reconciliation. The two must not become competing queue or scheduling
authorities. Admission binds this split only after contract verification proves both
sides (implementation plan TB6 entry gate).

## 4. Technology-agnostic application boundaries

The following remain replaceable and application-owned. The framework exposes stable
contracts, capability boundaries, and conformance requirements; it must not hardcode
provider implementations or make a provider SDK a mandatory framework dependency:

- CRM, ERP, payroll, accounting, and other SaaS providers.
- External APIs and integration providers.
- AI models, AI providers, and agent harnesses.
- Frontend and presentation technologies.
- Domain-specific libraries, schemas, and business rules.
- Application-specific authentication integrations, subject to Studio's security and
  authorization contracts.

A Miniapp may use a provider SDK or application-specific library in application
packages. That never authorizes coupling framework core packages to it.

## 5. Precedence

Highest first:

1. This policy (once Owner-approved), for substrate questions.
2. Roadmap8.3 frozen boundaries (kernel K1–K8, authority domains, no-live-Studio
   rule). A conflict with this policy is an escalation, not a silent override.
3. `miniapp-studio-ultimate-roadmap-v2[.1].md` for product/execution direction.
4. Ratified ADRs (`docs/adr/`, `docs/adr/kernel/`).
5. Agent instructions (`AGENTS_GUIDELINES.md`, `AGENTS_PROTOCOL.md`).
6. Older roadmaps/prompts as historical records only.

`app_category_guidelines.md` keeps its taxonomy/selection-procedure value but loses
normative substrate authority to this policy pending its versioned correction.

## 6. Expansion rule

No convenience, individual Miniapp requirement, or coding-agent recommendation can
silently expand the approved infrastructure substrate. Expansion requires explicit
Owner approval recorded in a new version of this policy.
