# ADR-0017: Domain-Agnostic Studio

**Status:** Decided (prompt3 implementation, approved
`plans/vision/prompt3_plan.md`). **Date:** 2026-12-06.
**Target:** branch `vision-v2.2` and all subsequent work.

## Context

Miniapp Studio governs how software is built; it must not
become a business platform that understands payroll,
recruitment, invoicing, inventory, CRM, onboarding, or
appointment scheduling. Without an explicit boundary, each
new Miniapp creates pressure to centralize its domain
model ("just this once"), and Studio accumulates
domain-specific tables, rules, skills, and validators that
couple every future Miniapp to every past one. This ADR
draws the permanent boundary.

## Decision (binding)

1. **Principle.** Miniapp Studio is domain-agnostic. It
   must not model, own, standardize, or encode
   business-domain concepts or industry-specific
   workflows. Design philosophy: Maximal Engine,
   Minimal Interface — a powerful reusable engine
   behind the smallest generic abstraction set that
   lets coding agents generate, validate, govern, and
   deliver Miniapps.
2. **Studio owns generic software-development
   infrastructure only:** user intent and acceptance
   contracts; Miniapp API v3 and execution classes;
   skills, templates, framework versions, SDK
   contracts; generic capabilities, permissions,
   authorization; project identity, lifecycle,
   orchestration state; execution isolation, resource
   limits; validation, conformance, evidence, audit;
   budget enforcement, protected operations; provider
   integration mechanisms; GitHub, deployment,
   operational lifecycle.
3. **Miniapps own their business domains:** entities
   and domain models, business schemas, rules,
   calculations, workflows, industry terminology and
   data structures, business approval processes,
   customer/operator behavior, domain integrations
   and acceptance scenarios. Central concepts such
   as `Invoice`, `Employee`, `PayrollRun`,
   `CustomerLead`, `Appointment` must never enter
   Studio core merely because Miniapps use them.
4. **Generic capabilities are not domain modeling.**
   Studio may authorize a provider operation such as
   `crm.read` — governing WHETHER it is permitted —
   without understanding leads, contacts, or
   customers. The Miniapp owns meaning and business
   consequences. Capability metadata, adapters,
   scopes, budgets, and effects stay generic.
5. **Approval authority split (normative).**
   Business-domain approvals (estimate sign-off,
   refund acceptance, crew scheduling) belong in the
   Miniapp under explicit permission. Studio
   governance approvals, authorization, and release
   controls (plan approval, protected ops, T0
   ceremonies, deployment gates) remain Studio/T0
   responsibilities and are never delegable to a
   Miniapp. Neither side may fabricate the other's
   approvals.
6. **API v3 is the universal boundary.** Every
   Miniapp follows API v3, its execution class, T1,
   and K1–K8. Studio enforces via MCP discovery,
   skills/templates, admission, derived-contract
   comparison, immutable registration, independent
   validation, and evidence-bound gates. The agent
   chooses business implementation freely inside the
   framework; it cannot redefine conformance.

## Decision filter (all future work)

Before introducing a feature, schema, package,
interface, skill, or abstraction, evaluate:

- (A) Generic Studio responsibility? Does it govern
  ARBITRARY Miniapp development, not one Miniapp's
  business problem?
- (B) Belongs to a Miniapp instead? Could it be
  ordinary Miniapp domain logic without Studio
  changes?
- (C) Genuinely necessary? Cross-domain requirement
  demonstrated, not premature generalization?
- (D) Existing mechanism suffices? Prefer extending
  contracts, capabilities, permissions, templates,
  validators over new subsystems.
- (E) Minimal complexity? Fewest abstractions,
  interfaces, tools, decisions that deliver the
  outcome?

Rules: domain logic → Miniapp; reusable
generation/governance mechanism → consider for
Studio; unproven generic value → outside Studio
core; one-demonstration abstraction → never promote
to Studio-wide contract; frozen-architecture
conflict → reject or escalate. Lightweight
judgment, not ceremony; document only consequential
decisions.

## Consequences

- Root `AGENTS.md` §1 carries the invariant; the
  MCP `Policies` discovery string and agent skills
  communicate it to connected agents.
- The V2P0-12-class audit discipline extends to
  domain leakage: suspected central domain models
  are findings, not style notes.
- Mom n Pop proves the framework across Classes
  A–D as a reference Miniapp; its business logic
  never migrates into Studio (see
  `plans/vision/roadmap-amendment-01.md`).
