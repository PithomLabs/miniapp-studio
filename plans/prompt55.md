# Prompt 55 — MiniappSpec v4 Acceptance Closure Plan

Act as the senior Go architect and implementation planner.

The MiniappSpec v4 six-stage implementation has received an independent adversarial review with verdict APPROVED WITH CONDITIONS.

Read:
- `plans/miniappspec-v4-adversarial-review-report-v1.md`
- `plans/prompt8_completion_report.md`
- The approved v4 implementation plan and v4 contract.
- Ultimate Roadmap v2.
- `AGENTS_GUIDELINES.md` and relevant source/test files.

## Objective

Produce a bounded implementation and acceptance-closure plan addressing all review findings and outstanding owner conditions.

## Required work units

1. V4-F1: Correct the consumer-migration evidence. Verify every production `spec/` importer and assign Implemented, Deferred-with-reason, or Closed-with-proof. Correct the wizard disposition and include a reproducible importer sweep. Specify a CI regression guard.
2. V4-F3: Add a two-tenant negative test proving tenant A cannot load tenant B's conversation messages. Identify the approved Neon PG18 Taskfile gate for executing the DB-backed tests.
3. V4-F2: Plan explicit v1 validation at every `SaveSpecVersion` persistence boundary, including regression coverage for app.id-bearing non-v1 content. This is a security-sensitive change and must receive independent adversarial review.
4. V4-F4: Correct the roadmap's schema-version example in a new versioned roadmap revision. Never modify the locked v2.
5. V4-F5: Specify the reader-side redaction prerequisite, its required tests, and the exact conditions that must be satisfied before a v4 display/persistence consumer is introduced.
6. D6: Reproduce the three owner options from the approved plan's §12. Analyze their compatibility, migration, identity-provenance, and security consequences. Do not choose an option for the owner.

## Guardrails

- Planning first; no implementation in this assignment.
- Preserve the completed six-stage implementation and all unrelated working-tree changes.
- No production v4 generation, workspace migration, or v1-to-v4 cutover.
- Do not infer, invent, or default human actor identity.
- No live database operation or credential access.
- Use the existing Taskfile-first workflow for owner-required CLI procedures.
- Preserve all existing security and authorization boundaries.
- Version every new Markdown plan. Never overwrite a prior accepted plan or report.

## Deliverables

Create:

`plans/miniappspec-v4-acceptance-remediation-plan-v1.md`

The plan must include:
- Exact finding-to-work-unit traceability.
- Files and code paths affected.
- Root causes and required invariants.
- Regression tests and acceptance criteria.
- DB-backed and live verification boundaries.
- D6 owner decision brief with options and consequences.
- Sequencing, dependencies, rollback, and risk assessment.
- Explicit adversarial review scope for V4-F2.
- A consolidated acceptance checklist.

No code, tests, documentation, roadmap, or Taskfile changes. Stop for architect review.