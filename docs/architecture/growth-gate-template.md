# Framework Growth Gate — proposal template (v1)

Version: 1 (G3-10, 2026-12-11). Any proposal to expand the public
framework contract — new Capability, public API, dependency,
provider, target, Kernel primitive, or architectural mechanism —
must be submitted on this template and approved through the path in
§A before implementation. The Growth Gate is a governance and
review contract supported by deterministic repository checks. It is
**not** a policy service, semantic approval engine, autonomous
agent, or runtime authorization mechanism.

Agents may prepare proposals. Agents may **not** self-approve public
contract expansion, waive policies, introduce providers/targets/
dependencies, or add Kernel primitives.

## Proposal metadata

- Title:
- Proposer / date:
- Status: DRAFT | UNDER-REVIEW | APPROVED | REJECTED
- Target release / card:

## Criterion 1 — Generic framework responsibility

State the generic, domain-agnostic responsibility (ADR-0017 filter:
shared mechanics, not business entities/rules/workflows/approvals).
Name exactly what leaves Miniapps and what stays there.

## Criterion 2 — Evidence of repeated need

Cite independent Miniapps or workload classes demonstrating the need,
or the cross-cutting safety invariant that requires a framework
mechanism. Single-app convenience is not evidence.

## Criterion 3 — Existing-mechanism search

List the existing APIs, packages, Skills, spec fields, adapters,
policies, and tests searched (with paths). State why each existing
mechanism cannot serve, or confirm reuse instead of new mechanism.

## Criterion 4 — Minimal public surface and explicit exclusions

Define the smallest public surface (types, IDs, versions) and the
explicit exclusions (what this deliberately does not do). No
unbounded provider integrations, plugin discovery, or generic
escape hatches.

## Criterion 5 — Authority, enforcement, and proof

For each affected EX policy (canonical registry IDs): identity,
roles/targets, grants, credentials, budgets, enforcement binding,
and the executable negative test that proves rejection. Declaration
is never a grant. Static claims must name their authoritative layer.

## Criterion 6 — Correct placement

Classify Layer 1 (framework-managed lifecycle) / Layer 2 (typed
Capability) / Layer 3 (durable Effect) and the owner package/role.
Confirm Kernel K1–K8 unchanged (no ninth primitive, no second
adapter), Role 2a/2b model unchanged, no business-domain content in
Studio core.

## Criterion 7 — Versioning, compatibility, and rollback

API/contract versioning, compatibility window, migration path,
tightening class (warn / block-new / rebuild-required /
bounded-grandfather with expiry / revoke-stop), rollback plan, and
deprecation path. No silent grandfathering.

## Criterion 8 — Complete implementation plan

Complete means: canonical implementation, Skills/scaffold/docs
(regenerated bindings, `task skills:gen`), admission/runtime
enforcement wiring, positive + negative + race/failure tests,
conformance registration (`policy/conformance.json`), catalog entry
(`policy/catalog.json`, supported only with real implementation +
binding + negative proof), evidence logs, and `task framework:check`
integration. A compiling package alone is not completion.

## §A Approval path (required before implementation)

1. Proposal on this template, status UNDER-REVIEW.
2. ADR record for any public-contract, Capability, dependency,
   provider, target, or architectural expansion (owner-approved per
   AGENTS.md §2/§7 for new policy versions, primitives, engines).
3. Explicit owner approval recorded in the proposal (approver +
   date + SHAs reviewed). Silence is not approval.
4. Implementation lands as focused commits referencing this proposal;
   `task framework:check` must pass (manifest digests regenerated
   deliberately in the same change set).
5. Post-merge: catalog/registry/Skill bindings verified by drift
   gates; tightening classification recorded for the registry diff.

## Drift enforcement (deterministic companions)

- Policy divergence: EX registry validation + mutation tests
  (`policy/exregistry_test.go`, `policy/g304_metatest_test.go`).
- Skill divergence: `task skills:check`.
- Catalog divergence: `ValidateCatalog` + mutation tests.
- Manifest divergence: `cmd/frameworkgen -check` (digest-bound);
  required-check removal rejected.
- Template integrity: `TestGrowthGateTemplateComplete` (policy)
  asserts all eight criteria and the approval path remain present
  in this document.
