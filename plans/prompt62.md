# Miniapp Studio: Retire First-Party UI and Freeze Headless/API-First Architecture

## Role

Act as the Senior Go Architect and implementation engineer for `PithomLabs/miniapp-studio`.

Your assignment is to retire the existing first-party Studio UI from the active codebase while preserving its complete historical source in Git history.

The target architecture is a **headless, API-first Miniapp Studio**. The platform is operated through its APIs, Box and Slack integrations, coding-agent harnesses, and authorized developer/operations tooling. A first-party Studio web UI is not part of the supported product.

This is a focused product-boundary and repository-hygiene change, not a platform rewrite.

## 1. Authority and governing decisions

The following decisions are binding:

1. Miniapp Studio has no supported first-party end-user web UI.
2. Existing UI source must be retired from the active codebase.
3. Existing UI source must remain recoverable through ordinary Git history.
4. Do not rewrite Git history, delete historical commits, force-push, or perform destructive repository operations.
5. Do not create a replacement UI, alternative dashboard, admin console, or frontend framework.
6. APIs and backend services remain the primary product interfaces.
7. Box remains the human-facing durable workspace.
8. Slack remains the two-way conversational and notification interface.
9. Coding agents continue to operate through the authorized harness/gateway interfaces.
10. The existing Miniapp Studio Kernel, orchestration architecture, and Roadmap8.3 Phase 0–6 structure remain unchanged.

Roadmap authority: `plans/roadmap8.3.md`.

This task implements the no-first-party-UI direction already consistent with the frozen product contract. Do not reopen or redesign Roadmap8.3.

## 2. Baseline and discovery — mandatory before editing

Inspect the complete repository before changing anything.

Record:

- Branch and HEAD.
- Working-tree status.
- Tracked and untracked files.
- Existing build, test, CI and deployment entry points.
- All first-party UI/frontend applications, packages, routes, components, static assets and frontend-specific configuration.
- All backend/API packages and shared contracts.
- All runtime and deployment references to the UI.
- All Taskfile, Makefile, Docker, Compose, CI and release references involving frontend tooling.
- Any documentation that incorrectly implies a Studio UI is required.

Classify every candidate file or directory into:

A. UI-only source that can be retired.

B. Mixed UI/backend code that must be separated carefully, preserving backend behavior.

C. Backend/API contracts and models that must remain.

D. Generic static assets or documentation that remain relevant to API consumers, generated Miniapps, or operations.

Do not assume that every JavaScript, TypeScript, HTML, CSS, or JSON file is UI code. Follow actual dependencies and runtime ownership.

Produce a concise baseline inventory before implementation.

## 3. Retirement implementation

### A. Remove UI-only application code

Retire the first-party UI from the active repository:

- Frontend application source.
- Page, component, layout and routing trees.
- UI-only state management and client-side application logic.
- UI-only CSS, themes, styling and design-system components.
- UI-only static images, icons, fonts and assets.
- Frontend-only dependencies and package manifests.
- Frontend-specific build and development configuration.
- UI-only generated artifacts and bundles.

Preserve any shared backend contracts, API models, validation rules, authorization logic, or server functionality that happens to reside near UI code.

Do not delete or weaken API endpoints merely because the UI previously called them.

### B. Remove UI from the runtime and deployment architecture

Inspect and update all relevant references:

- Server startup and route registration.
- Static-file serving and embedded frontend bundles.
- Frontend build steps.
- Dockerfiles and container build stages.
- Compose files.
- Fly deployment configuration.
- Taskfiles and development commands.
- CI workflows.
- Release and packaging steps.
- Environment variables and secrets used exclusively by the UI.
- Health checks and readiness checks.

The Studio server must no longer compile, serve, embed, or depend on a first-party UI.

Remove UI-only dependencies from production builds and deployment artifacts.

Do not remove backend API routing, authentication, authorization, tenancy, health endpoints, metrics, audit, or operational interfaces needed by the headless platform.

### C. Remove misleading product and developer expectations

Update relevant documentation so it consistently describes Miniapp Studio as a headless/API-first platform.

Remove obsolete instructions that require users or operators to:

- Open the Studio dashboard.
- Use a Studio web console.
- Submit tasks through Studio forms.
- Review or approve plans through Studio pages.
- Manage projects through a Studio frontend.

Replace these references with the actual supported interaction path:

- Box for durable human instructions, plans, feedback and artifacts.
- Slack for two-way communication, clarification and explicit decisions.
- GitHub for source code, PR review and human merge.
- Supported APIs and Taskfile commands for authorized platform operations.
- Coding-agent harness interfaces for generation and implementation.

Do not imply that Box or Slack replaces the authoritative backend authorization and audit mechanisms.

### D. Preserve historical UI source through Git history

The UI retirement must be an ordinary additive repository change represented by normal Git deletions and related configuration/documentation edits.

Git history must remain intact.

Requirements:

- Do not rewrite or squash away historical commits.
- Do not force-push.
- Do not use `git filter-repo`, BFG, history rewriting, or destructive cleanup.
- Do not use `git reset`, `git restore`, or `git clean`.
- Do not create an unrequested archival branch or copy the entire UI into the active repository under an `archive/` directory.
- Do not discard existing uncommitted work.

The historical UI must remain recoverable from the parent revision and earlier Git history after the retirement change is merged.

In the implementation report, record the original UI paths and the baseline commit from which they can be recovered.

An optional lightweight architecture decision record may document the retirement and historical recovery instructions. Do not duplicate the retired source merely to preserve it.

## 4. Headless/API-first product contract

Verify that the resulting architecture supports these interaction paths without a first-party UI.

| Actor | Supported interface |
|---|---|
| Human submitting work | Box and Slack |
| Human approving/rejecting work | Authenticated Box/Slack command paths |
| Developer/operator | Documented APIs and Taskfile-first tooling |
| Coding agent | Authorized signed gateway and artifact contracts |
| External integration | Versioned, authenticated APIs |
| Delivered Miniapp | Its own runtime contract and Kernel libraries |
| Source/release authority | GitHub human review and merge |
| Deployment | Studio-controlled Fly deployment gate |

The platform must not make a UI session, browser cookie, frontend state store, or manually performed dashboard action necessary for authoritative business logic.

All authority-bearing operations must remain enforceable by backend services and persistence-layer security.

Do not make the backend trust caller-supplied identities merely because the UI has been removed.

## 5. API-first verification

Inspect the actual API surface and determine whether the removal exposes any hidden coupling.

Verify:

- API endpoints continue to work independently of frontend assets.
- Authentication and authorization are enforced server-side.
- Tenant resolution and RLS remain intact.
- API request/response contracts remain stable unless a specific UI-only endpoint is proven safe to remove.
- Error responses remain typed and usable by non-browser clients.
- Context propagation, deadlines and cancellation remain correct.
- Health/readiness/metrics endpoints continue working.
- No API operation depends on frontend session state.
- No backend authorization decision depends on client-side validation.
- Box and Slack integration paths remain independent of frontend runtime.
- Coding-agent gateway and artifact handoff remain functional.
- The deployment artifact contains no unintended frontend build output.

If an API endpoint exists exclusively to support the retired UI, classify it. Remove it only when it has no independent API, integration, testing, operational, or automation consumer. Record the evidence for any removal.

Do not use this task as an opportunity to redesign the API.

## 6. Build, CI and repository hygiene

After retirement:

- No frontend build is required for a backend build.
- No frontend package installation is required for backend development.
- No UI bundle is included in production images.
- No UI-only environment variable or secret is required.
- No frontend service is started by development or production Compose configurations.
- No frontend-only CI job remains.
- No UI-related test is required to validate the headless product.

Preserve all backend test, lint, security, migration, Taskfile and deployment gates.

Follow the repository's Taskfile-first convention. Prefer existing Taskfile commands and update them narrowly.

Do not introduce a new build framework or repository-wide tooling redesign.

## 7. Tests and evidence

Add or adjust tests to prove:

1. The server starts without frontend build artifacts.
2. API health and readiness endpoints work independently of any frontend.
3. Core API routes are not accidentally removed.
4. Authentication, authorization, tenancy and RLS remain enforced.
5. Static frontend asset serving is no longer present.
6. No production startup path attempts to locate or compile a UI bundle.
7. Box, Slack and coding-agent interfaces do not require UI components.
8. Production image/build output excludes retired UI assets and dependencies.
9. Existing Go package and database behavior remains intact.

Run the appropriate:

- `gofmt`
- `go vet`
- `go build ./...`
- Relevant unit and integration tests
- Existing repository Taskfile validation gates
- CI-equivalent checks where available

Distinguish clearly between executed/passed, executed/failed, skipped-with-reason, and not-run.

Do not claim a live integration was verified when only a mock or local test was used.

Do not run migrations or mutate shared/production infrastructure.

## 8. Scope protection

Explicitly prohibit changes to the following unrelated architectural areas:

- Roadmap8.3 Kernel v0 primitive set.
- Kernel ownership and addition gate.
- K2 grant remediation.
- K3 admission, which remains separately unauthorized.
- W0/W1/W2 intake and orchestration scope.
- Box/Slack authority and interaction model.
- Postgres authoritative state and security boundaries.
- GitHub human merge requirement.
- Fly deployment gate and human handoff.
- Miniapp deterministic Go runtime boundary.

Do not introduce a new user-facing interface under a different name.

Do not replace the retired UI with an admin dashboard, CLI-only business workflow, or alternate browser application.

A CLI may remain as developer/operator tooling where already part of the approved architecture. It is not a substitute product UI and must not become mandatory for ordinary human task submission and approval.

## 9. Completion report

Create:

`plans/ui-retirement-report.md`

Include:

### A. Baseline
- Branch, HEAD and initial working-tree status.
- Complete UI source inventory.
- Shared/backend files identified and preserved.
- Runtime/build/deployment dependencies discovered.

### B. Changes
- Every retired UI path.
- Every configuration, dependency, CI, Taskfile and deployment reference updated.
- APIs or backend components intentionally preserved.
- Any UI-only API endpoint removed, with evidence of no independent consumer.

### C. Historical preservation
- Baseline commit containing the original UI source.
- Original paths and recovery instructions.
- Confirmation that Git history was not rewritten.
- Confirmation that no archival duplicate was added to the active codebase.

### D. Verification
- Exact commands and outcomes.
- Backend/API behavior retained.
- No frontend dependency in build/deploy paths.
- Explicit skipped/not-run items.

### E. Architectural confirmation
Explicitly confirm:

- Miniapp Studio is headless/API-first.
- No first-party Studio UI is part of the supported product.
- Box and Slack remain the human interaction surfaces.
- API and backend authorization remain authoritative.
- Kernel v0 and Roadmap8.3 remain unchanged.
- K3 remains unauthorized.
- No unrelated work was altered.

### F. Final disposition
Choose one:

- **READY FOR REVIEW** — UI is retired, backend behavior preserved, evidence gates pass.
- **PARTIAL** — specific remaining UI dependencies or verification gates remain.
- **BLOCKED** — a core backend/API dependency cannot be separated safely.

List exact remaining items.

## 10. Execution discipline

This is a focused repository implementation task.

- Inspect before changing.
- Preserve all existing work.
- Solve the actual dependency boundaries, not merely hide UI routes or disable a frontend build.
- Do not rewrite the backend.
- Do not expand the product scope.
- Do not create a replacement UI.
- Do not commit or push.
- Do not deploy.
- Do not perform destructive Git operations.
- Do not touch unrelated migrations or infrastructure.
- Do not start K3.
- Do not reopen the frozen roadmap.

The human owner retains merge and release authorization.

When complete, provide a concise terminal summary, exact changed-file inventory, verification results, and the path to `plans/ui-retirement-report.md`.

**Final intended state: Miniapp Studio remains a lean, headless, API-first software factory. Its historical UI remains recoverable through Git history, but no longer exists as an active product, runtime, build, deployment, or maintenance dependency.**