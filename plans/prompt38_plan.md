# Plan to Implement Prompt 38 — Consolidated RPA Implementation Plan

## Goal

Execute the Prompt 38 autonomous implementation-planning assignment and
produce its deliverables, principally
`plans/rpa-platform-implementation-plan.md` (22 required sections) and,
if warranted, `plans/rpa-platform-consolidated-review.md`, plus the
§33 final report with a READY verdict. This file plans that
assignment; it is not the implementation plan itself.

## Success Criteria

- The implementation plan reconciles all three roadmap7 reviews
  (counting Z/Claude once), preserves every net-valid finding, and
  resolves contradictions explicitly — no requirement disappears.
- Every requirement carries an MVP classification (§12 table), and
  every work package has the 16 fields from §25.
- The plan is grounded in the actual tree: F0/Prompt36 state
  verified (not assumed), reuse claims cite real code paths, and
  absent inputs are stated, never fabricated.
- Traceability matrix, TODO register, dependency graph/critical
  path, demo script + evidence checklist, and blockers/owner
  registers are complete and internally consistent.
- A labeled adversarial self-review (or separate-agent review)
  challenges the §30 list; material contradictions are fixed
  before delivery.
- Nothing outside the two plan artifacts is modified; no code,
  migrations, infra, commits, or pushes.

## Approach

Execute in five sequential phases. Prompt 38 §31 forbids asking the
owner; make reversible decisions autonomously, record genuine
owner decisions with defaults, and keep planning unaffected work.

### Phase 1 — Input intake and repo audit (read-only)

1. Read `roadmap7_deepseek.md`, `roadmap7_z.md`,
   `roadmap7_claude.md`, and `roadmap7_consolidated.md` in full.
   Confirm by diff that Z ≡ Claude and treat them as one vote;
   note the consolidated file substantially overlaps PART II and
   must be reconciled, not duplicated.
2. Read `miniapp-studio-ultimate-roadmap.md`,
   `mom-n-pop-rpa-platform-plan.md`, `app_category_guidelines.md`,
   plus prior integration work (amendment A):
   `miniapp-studio-implementation-plan-consolidated.md` §6,
   `miniapp-studio-consolidated-direction-v2.md` §7,
   `miniapp-studio-consolidated-direction-v3.md` integration
   sections, `connectors.md`, and the four-plane discussion
   appended to prompt38. Inspect current official Fly
   documentation (Sprites connectors, provider catalog,
   Composio/agent packages, connection models) fresh — do not
   rely solely on the November 24 API contract in older plans.
3. Confirm absent inputs and record them (no fabrication):
   `plans/rpa-platform-grand-vision*.md` do not exist.
4. Resolve framework sources in the pinned miniapp module
   (`go list -m -f '{{.Dir}}'`): `contract/manifest.go`,
   `contract/policy.go`, and ADR-001 =
   `docs/adr/001-dbos-adoption.md`. Caution: studio
   `docs/architecture/decisions/` uses different numbering —
   never cite those as ADR-001.
5. Audit F0/Prompt36 implementation state — verify, do not
   assume either way (amendment E): inspect the actual
   filenames, SQL, migration history, tests, and live evidence
   for `000031`–`000033` (never presume purpose from numbers),
   plus `prompt36.md`, `docs/rpa-f0-remediation-evidence.md`,
   and F35-01…F35-06 in `adv_review_prompt35.md`. Frame the
   outcome as F0 baseline verification + residual-gap
   assessment, not a new implementation phase; only genuine
   outstanding gaps become work packages, and completed
   remediation is never reopened without contradictory
   evidence. Record implemented vs pending vs unverified-live
   per finding.
6. Inventory reuse surfaces: approvals, effects, intent-hash,
   trust, broker/leases, RLS/grant-mirror/parity, Taskfiles,
   Roadmap A/B specs and evidence, F0 evidence docs.

### Phase 2 — Review consolidation matrix

1. Build the finding-level matrix (DeepSeek S1–S7 + B1–B3/S1–S3/
   m1–m4; Z/Claude R1–R12 once; consolidated §1–§10 +
   qualifications). Deduplicate overlapping findings; one row
   per distinct issue with source, interpretation, and
   disposition (accepted / amended / deferred / rejected +
   rationale).
2. Resolve the two flagged design risks precisely (Automation
   durability vs A/B/C/D classes; webhook delivery identity)
   from first principles against repo evidence — do not copy
   oversimplified review recommendations.
3. Decide whether the matrix warrants the optional companion
   artifact `rpa-platform-consolidated-review.md` (create only
   if independently reusable; never a second spec).

### Phase 3 — Architecture baseline and classification

1. Freeze the plan's canonical glossary, seven abstraction
   families, webhook submodel, and invariants from PART II,
   recording any direct repo contradiction with a recommended
   resolution.
2. Classify every requirement with the §12 table (MVP demo
   critical / foundation / minimal / post-MVP / TODO / deferred /
   blocker / owner decision).
3. Author the integration-architecture track from the appended
   answers (§1–§7: four planes, Miniapp-owned model, Studio
   MCP/API audit-and-reuse, acceptance tests) as first-class
   design content with the same classification discipline:
   - (B) Specify each plane's identity, authorization,
     credential ownership, and execution context
     independently; business Automations always use
     Automation → Capability → Connector Adapter → Tenant
     Connection → Credential Broker → Provider with Effect
     and Evidence records. Explicitly reconcile (and bound)
     the older proposal routing all Sprite-agent connector
     calls through `runtime.Service` — it must not silently
     become the universal architecture.
   - (C) Require every integration design to declare provider
     identity/account, shared vs tenant-specific credentials,
     downstream account reach, provider-side control bypasses
     (e.g., RLS), per-tenant/account/operation/Sprite
     restrictability, risk classification, and permitted
     environments. Connector-call permission never implies
     tenant isolation.
   - (D) Include the eight mandatory acceptance scenarios
     (cross-plane separation, no implied business
     authorization, per-tenant isolation, undeclared-op
     rejection, raw-credential denial, governed writes,
     fail-closed revocation, broad-authority surfacing) plus
     an agent compatibility matrix (no universal-plugin
     assumption).

### Phase 4 — Work packages, sequencing, registers

1. Write §25-format work packages for workstreams S0–S6
   (F0 closure → R0-min → ADR-001 gate → W1 pull → W1 slice →
   W2 test → R-series), each justified by a concrete W1 need
   or a security prerequisite; cut the rest to TODO/deferred.
2. Produce the dependency graph (Mermaid), W1 critical-path
   table, parallel/sequential split, Roadmap A mapping
   (B0/B1 only on the critical path), and S6 productization.
3. Write the MVP definition, demo script + evidence checklist,
   W1 provider default (from connector/sandbox inspection;
   enrollment stays owner-performed), W2 acceptance test, full
   TODO register (§22 fields), blockers/owner-decision
   registers (§23 evidence + smallest safe resolution), and
   the §21 traceability matrix.
4. Mark explicitly superseded ideas (P1–P14 as primitives,
   canonical business ontology, framework-first build).

### Phase 5 — Adversarial review and delivery

1. Self-review the draft against the §30 challenge list (or a
   separate agent if available); fix material contradictions
   in the plan before delivery and record findings + fixes.
2. Verify internal consistency (one canonical definition per
   concept, cross-references, numbering untouched) and PART II
   coverage (no dropped requirement).
3. Deliver the §33 final report with one verdict
   (READY FOR IMPLEMENTATION / GATED BLOCKERS / NOT READY).

## Validation Plan

- Artifact presence + §28 22-section checklist (manual readback).
- Every §12 classification and §25 field present per package
  (mechanical scan of the draft).
- Every consolidated-matrix row traces to a work package, TODO,
  or explicit rejection with rationale (matrix walk).
- F0-state claims re-checked against files/migrations/evidence
  cited (spot-read each citation).
- No forbidden side effects: `git status` shows only the two
  (or one) new plan files; no code/migration/infra diffs.

## Risks / Open Questions

- Risk: F0 remediation partially implemented or unverified-live
  → containment: Phase 1 verdict per finding; W1 packages that
  need brokerage/invitations stay gated (S0 prerequisite).
- Risk: W1 sandbox provider set infeasible → containment:
  provider choice is evidence-gated in Phase 4; enrollment is
  owner-performed and never blocks unrelated packages.
- Risk: review contradictions with no clean merge → containment:
  owner-decision register with defaults; plan continues.
- Open questions: None. No owner clarification needed; prompt38
  mandates autonomous execution and all unknowns are
  workspace-researchable.

## Key Decisions

- This file is the execution plan for the Prompt 38 assignment,
  not the implementation plan (that artifact is produced by it).
- Z/Claude counted once (verified identical content class);
  DeepSeek evaluated as the independent second review.
- F0/Prompt36 state will be verified from tree + evidence, never
  assumed implemented or pending.
- ADR-001 resolves to the framework module's
  `docs/adr/001-dbos-adoption.md`, not studio ADR numbering.
- Integration track (appended answers) is in scope as
  first-class design content, not an optional extra.
- Governing independence principle (from the review): Miniapp
  Studio must be independent of any particular coding agent,
  external connector gateway, or provider ecosystem — agents
  are replaceable clients, gateways replaceable
  infrastructure, adapters replaceable implementations; the
  platform owns tenant authorization, capability contracts,
  execution governance, and evidence.
- Amendments A–E from `prompt38_plan_review.md` are
  incorporated above and require no further approval cycle.
