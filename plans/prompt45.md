The correction is important: **we should not build the GitHub Investigator inside Studio. We should use Studio to build the GitHub Investigator.**

The coding agent is the customer/developer of Miniapp Studio in this workflow. It states the business problem, invokes the Studio CLI, generates a separate miniapp, inspects and fixes that miniapp within its own workspace, and repeatedly uses Studio's validation and testing lifecycle.

Use this rollback prompt:

# Prompt45 — Reverse Prompt44 Changes and Restore Miniapp Studio's Architectural Boundaries

## Objective

Reverse any implementation changes made under Prompt44 that mistakenly embed the GitHub Actions Failure Investigator or its business-specific functionality inside the Miniapp Studio codebase.

Restore Miniapp Studio to its approved Prompt43/config implementation baseline.

The correct product workflow is:

**User describes a business problem → coding agent uses Miniapp Studio CLI → Studio generates an independent miniapp → coding agent develops and fixes that miniapp in its own workspace → Studio CLI validates, tests, reviews and governs its lifecycle.**

Miniapp Studio is the factory. The GitHub Actions Failure Investigator is a product created by that factory.

This task is strictly a rollback and boundary-restoration exercise. Do not implement the Investigator yet.

## 1. Binding architectural principles

Preserve these distinctions throughout the repository.

### Miniapp Studio

Studio is domain-agnostic infrastructure. It provides:

- CLI and machine-readable contracts.
- Miniapp generation and specification management.
- Generic primitives and primitive registration.
- Validation and admission.
- Generic configuration and execution inputs.
- Approval and authorization.
- Testing and evidence collection.
- Connector integration interfaces.
- Artifact packaging and deployment infrastructure.
- Miniapp lifecycle management.

Studio must not become a collection of built-in business applications.

### Primitives

Primitives are reusable technical building blocks.

Examples:

- Input validation and binding.
- Connector invocation.
- Scoped data retrieval.
- Data transformation.
- Filtering and conditions.
- Scheduling and retries.
- Approval mechanisms.
- Evidence collection.
- Report rendering infrastructure.

Primitives must be reusable across unrelated business domains.

### Business capabilities

Business capabilities are domain-specific outcomes implemented by individual miniapps.

Examples:

- Investigate failed GitHub Actions workflows.
- Reconcile invoices.
- Qualify sales leads.
- Onboard employees.
- Review purchase orders.

These capabilities must not become hardcoded Studio features or core execution-engine branches.

### Provider connectors

Provider integrations are reusable adapters behind Studio's generic connector boundary.

A GitHub connector may expose authorized read operations usable by many miniapps. It must not contain the GitHub Failure Investigator's business logic.

## 2. Establish the exact rollback boundary

Before changing anything:

1. Inspect `git status`, staged and unstaged diffs, untracked files, and recent history.
2. Identify all implementation changes attributable to Prompt44.
3. Compare the current tree with the approved Prompt43/config baseline.
4. Classify each change as:
   - Prompt44-specific business functionality.
   - Generic, domain-agnostic infrastructure.
   - Pre-existing approved Studio functionality.
   - Unrelated user work.
5. Produce an exact rollback inventory before applying changes.

Do not assume every change since the last milestone belongs to Prompt44.

Do not use `git reset --hard`, blanket `git checkout`, `git clean`, or other destructive commands.

Preserve all unrelated and previously approved work.

If no Prompt44 implementation changes have actually been made, make no unnecessary source changes and report that the rollback is unnecessary.

## 3. Reverse Prompt44 business-specific implementation

Remove any Prompt44 implementation that incorrectly places the following inside Studio core:

- GitHub Actions Failure Investigator business capability.
- `investigate-failed-run` as a built-in Studio capability.
- Business-specific workflow definitions.
- GitHub failure interpretation and cause-ranking logic.
- Investigator-specific prompts and report templates.
- Fact/inference business-report models.
- GitHub workflow fixtures and investigator-specific acceptance tests.
- GitHub-specific OPS wizard logic or hardcoded questions.
- GitHub-specific execution branches in the generic interpreter.
- GitHub-specific CLI commands or lifecycle behavior.
- Any hardcoded repository, workflow or run assumptions.

Remove associated tests, registrations and documentation that exist solely to support business logic incorrectly embedded in Studio.

Do not simply hide these features or rename their packages. Remove the inappropriate coupling and restore the generic platform boundary.

## 4. Evaluate generic infrastructure changes carefully

Not every Prompt44 change is necessarily wrong.

In particular, review:

**A. Workflow input binding**

The proposed `${input.*}` mechanism may be a legitimate generic platform primitive.

Preserve it only if it is:

- Domain-agnostic.
- Defined through generic workflow/specification contracts.
- Safe by construction.
- Independently useful to unrelated miniapps.
- Enforced through existing normalization, allowlisting and admission boundaries.
- Covered by generic regression tests rather than GitHub-specific assumptions.

Otherwise revert it to the approved Prompt43 baseline.

**B. Connector infrastructure**

Preserve generic connector interfaces and infrastructure where they are independently useful.

Do not embed GitHub business logic or provider-specific workflow assumptions in Studio's core.

A GitHub adapter, should one already have been added, must be assessed as a reusable provider integration rather than an Investigator feature. Keep it outside the Studio business-logic boundary and do not expand it during this rollback.

**C. Evidence taxonomy**

Preserve generic evidence mechanisms only when they represent legitimate reusable platform concepts.

Remove changes that exist solely to make the Investigator's report appear integrated into Studio.

Do not arbitrarily remove sound generic abstractions merely because Prompt44 first exposed the need for them.

## 5. Restore the intended agent-driven workflow

The future workflow must remain:

1. User tells the coding agent the business problem in plain English.
2. Coding agent invokes Miniapp Studio CLI.
3. Studio initializes an independent miniapp workspace.
4. Studio generates the MiniappSpec and required business capability declaration.
5. The coding agent uses the generated workspace to develop or refine the miniapp.
6. The coding agent invokes Studio CLI validation and testing.
7. Studio reports diagnostics and evidence.
8. The coding agent fixes problems in the miniapp workspace, not by modifying Studio core.
9. The agent repeats the Studio validation/test cycle until the miniapp meets its acceptance criteria.
10. Studio governs review, authorization, packaging and lifecycle operations.

The coding agent must treat Miniapp Studio as the development platform it is using, not as the application it is modifying to implement every business request.

Studio must not need a new built-in implementation every time the user describes another business problem.

## 6. Preserve approved Studio work

Do not roll back or weaken:

- Prompt41 S1–S8 architecture and implementation.
- Prompt42 adversarial findings and report.
- Prompt43 P1/P2 remediation.
- Existing fail-closed P1-4 live-mutation prohibition.
- Approved configuration/default-model implementation.
- Secrets registry and unified loader.
- Approval binding and atomic consumption.
- Tenant and application isolation.
- Deployment broker and release integrity.
- Existing machine-readable CLI contracts.
- Generic primitive registry and capability/primitive separation.

Preserve all unrelated user changes and existing uncommitted work.

The original Prompt44 plan may be retained as historical planning material. Do not delete historical review or evidence reports.

## 7. Verification

After the rollback:

- Run `gofmt`.
- Run `go vet ./...`.
- Run `go build ./...`.
- Run affected package tests.
- Run the complete non-destructive test suite where feasible.
- Verify the original Prompt43 regression tests still pass.
- Verify all existing CLI contracts remain unchanged unless an independently justified generic change is retained.
- Verify no Investigator-specific business logic remains in Studio core.
- Verify P1-4 still blocks all live mutations.

Add or retain tests demonstrating that Studio can generate and govern business capabilities without knowing their domain-specific implementation.

Do not make live GitHub, OpenRouter, OpenCode, Connector or Fly calls. Do not provision resources, modify secrets, run migrations, commit or push.

## 8. Required deliverables

Produce:

`docs/prompt45-rollback-evidence.md`

Include:

1. Initial repository state.
2. Exact Prompt44 changes discovered.
3. Files and functionality reverted.
4. Generic infrastructure deliberately retained, with justification.
5. Files and user changes deliberately preserved.
6. Final architecture-boundary assessment.
7. Build and test results.
8. Remaining issues, if any.
9. Confirmation that no live operations occurred.

Also provide a concise summary identifying whether the rollback restored the approved Studio baseline.

## 9. Acceptance criteria

The task is complete only when:

- Prompt44 business functionality is no longer embedded in Studio core.
- Studio retains only domain-agnostic infrastructure and legitimately reusable connector interfaces.
- The GitHub Investigator is clearly treated as an independently generated miniapp.
- The coding-agent workflow uses Studio CLI rather than modifying Studio to implement the business application.
- All approved Prompt43 functionality remains intact.
- P1-4's live-mutation restrictions remain enforced.
- Regression tests pass.
- No unrelated user work has been discarded.

**Do not start implementing the GitHub Investigator after the rollback. Stop and report the restored baseline.**

## Final principle

Miniapp Studio must not become the application it generates.

**Studio provides the factory, primitives, interfaces and governance. The coding agent uses Studio to create business-specific miniapps in separate workspaces. Each miniapp owns its own business logic and evolves independently under Studio's lifecycle and security controls.**

Solve the boundary problem at its architectural root. Do not replace one form of coupling with another.

**My recommendation:** Execute this rollback first and stop at a verified clean boundary. The next task should be to give the coding agent the business problem itself and require it to use `studio app` to create the Investigator as an independent miniapp—not to ask the agent to implement another feature inside Studio.