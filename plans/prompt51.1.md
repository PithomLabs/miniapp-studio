Use this as the first prompt in your coding-agent session, with the working directory set to `/home/chaschel/Documents/go/tracker`. It follows the Miniapp Studio planning-first approach without assuming Tracker has the same architecture or requirements.

# Task: Establish the Taskfile-First, Zero-CLI Developer and Operator Experience in Tracker

**Repository:** `/home/chaschel/Documents/go/tracker`

You are the senior engineer responsible for improving Tracker's developer and operator experience. Work directly in this repository.

## Objective

Apply the same engineering and workflow principles established in Miniapp Studio:

- **Taskfile-first:** Every CLI procedure a developer or operator needs must be implemented as a repository-owned script and exposed through a Taskfile target. Users should run `task` targets, not assemble shell commands.
- **Agent-driven execution:** The coding agent should inspect, discover, configure, validate, and execute everything it can within its authorized environment.
- **Zero-CLI owner experience:** The owner should not need to perform manual shell procedures, export environment variables, edit configuration files by hand, or copy commands between instructions.
- **One guided setup command:** When a required credential or permission cannot be discovered or obtained automatically, provide one guided Taskfile command in the owner's terminal. It must use masked input for secrets and handle the remaining workflow automatically.
- **Honest execution evidence:** Distinguish local/sandbox execution from owner-terminal execution. Never represent a simulated, stubbed, or offline check as a successful live integration.

The goal is a smooth, predictable experience for both developers and operators, with as little manual intervention as possible.

## Phase 0 — Understand Tracker Before Designing

Do not assume Tracker has Miniapp Studio's architecture, integrations, workflows, or security model.

Inspect the repository thoroughly before proposing changes:

1. Read the project documentation, architecture, Taskfiles, scripts, configuration, tests, CI workflows, and existing developer/operator runbooks.
2. Identify the actual application workflows and the operations developers or operators currently perform manually.
3. Inventory external integrations, CLIs, credentials, environment variables, configuration files, and required permissions.
4. Identify existing secret-management mechanisms. Reuse established mechanisms; do not introduce another secret architecture without a demonstrated need and an explicit architectural justification.
5. Identify existing tests, validation commands, deployment procedures, and operational safety boundaries.
6. Examine current Taskfile conventions and preserve existing naming, composition, and execution patterns wherever practical.

Separate confirmed facts from assumptions. Do not invent missing integrations or requirements.

## Phase 1 — Design the Tracker Experience

Design the appropriate Tracker equivalent of the following workflow. Adapt names and scope to the actual repository.

### 1. Automatic readiness inspection

Provide a Taskfile target equivalent to `doctor` that automatically inspects:

- Required tools and their versions.
- Authentication and permissions.
- Repository and environment identity.
- Required configuration and credential-file presence.
- External integration availability.
- Prerequisites for the project's actual workflows.

Every check must have an explicit state:

`ok`, `skipped`, `failed`, or `unknown`.

Do not expose credential contents, tokens, passwords, private keys, or sensitive environment values. Produce a useful human-readable summary and machine-readable evidence.

### 2. One guided setup workflow

Provide one Taskfile target equivalent to `setup`.

Its behavior must be dual-mode:

**With an interactive TTY:**

- Automatically discover everything that can be discovered.
- Resolve a single unambiguous candidate automatically.
- Ask only when genuine ambiguity requires an owner decision.
- Prompt for missing credentials using masked input.
- Store secrets using the repository's approved mechanism and appropriate restrictive permissions.
- Invoke supported authentication flows, including browser or device authorization where appropriate.
- Verify authentication without displaying or logging secret values.
- Continue automatically into the relevant validation or operational workflow when setup is complete.

**Without an interactive TTY:**

- Perform all safe, non-interactive discovery and resolution.
- Do not hang waiting for input.
- Do not attempt to read secrets from ordinary piped input as though it were a secure TTY.
- Emit a precise, stable human-action request describing what remains, why owner intervention is necessary, and the exact supported next step.
- Exit with a meaningful status.
- Resume idempotently when invoked again.

Do not ask the owner to paste credentials into ChatGPT, agent conversations, logs, command arguments, or source files.

### 3. Taskfile-first execution

For every identified developer or operator workflow:

- Implement the actual logic in a repository-owned script or existing application command.
- Expose it through an appropriately named Taskfile target.
- Compose related operations into a straightforward end-to-end target.
- Provide useful granular targets for diagnosis and troubleshooting.
- Include preflight checks, timeouts, clear error messages, safe defaults, and meaningful exit codes.
- Capture useful, redacted execution evidence.
- Avoid duplicate logic between Taskfiles and scripts.

Prefer a single obvious command for each complete workflow.

### 4. Safety and evidence

Preserve Tracker's existing authorization and security boundaries.

- Do not perform remote mutations merely to test connectivity.
- Do not deploy, migrate, provision, publish, delete, or modify production resources without existing authorization.
- Treat missing or ambiguous permissions as a blocker, not an invitation to improvise.
- Make read-only versus mutating actions explicit.
- Redact secrets from stdout, stderr, generated evidence, and error messages.
- Ensure temporary secret material is cleaned up on success, failure, and interruption.
- Record execution provenance, such as `agent-sandbox` or `owner-terminal`.
- Keep simulated, stubbed, offline, and live evidence distinct.

Any proposed operation that requires additional authorization must be explicitly identified in the plan.

## Phase 2 — Produce an Implementation Plan Only

**Do not implement anything yet.**

Create a numbered implementation plan under the repository's existing planning convention. Inspect existing plan filenames and choose the next unused appropriate filename, such as `plans/promptN_plan.md`.

The plan must contain:

1. **Repository findings:** Existing architecture, workflows, tools, credentials, Taskfiles, scripts, and operational procedures.
2. **Current-state assessment:** What already works, what is duplicated, what is manual, and what is missing.
3. **Target experience:** The proposed end-to-end developer and operator experience.
4. **Design decisions:** Explicit decisions with reasons. Identify assumptions and unresolved questions.
5. **Implementation units:** Small, ordered units with precise files, responsibilities, dependencies, and acceptance criteria.
6. **Credential handling:** Discovery, masked TTY entry, secure storage, authentication, no-TTY degradation, and idempotent resume.
7. **Taskfile design:** Exact proposed target names and how each target composes the underlying scripts.
8. **Testing strategy:** Stubbed integrations, negative tests, secret-leak tests, TTY/no-TTY behavior, interruption cleanup, and live validation boundaries.
9. **Evidence design:** Evidence format, execution provenance, redaction requirements, and explicit check states.
10. **Risk register:** Security, portability, compatibility, operational, and user-experience risks.
11. **Non-goals:** Explicitly identify work outside the immediate scope.
12. **Final acceptance gate:** Define what must pass before the work can be declared complete.

Organize implementation into independently reviewable units. Use the following structure when appropriate:

- U1 — Automatic readiness inspection (`doctor`).
- U2 — Guided setup (`setup`).
- U3 — Taskfile-first workflow and integration hardening.
- U4 — Documentation and persistent project memory.
- U5 — Autonomous validation, evidence reconciliation, and final report.

Change the sequence or split units where Tracker's actual architecture requires it.

## Critical Working Rules

- Operate only in `/home/chaschel/Documents/go/tracker`.
- Read and respect any existing project-specific agent instructions and persistent memory.
- Do not copy Miniapp Studio-specific integrations, scripts, naming, or architecture into Tracker without evidence that they apply.
- Do not overwrite, revert, or reformat unrelated existing user changes.
- Do not introduce dependencies or new infrastructure without justification.
- Do not create competing policy documents when an existing canonical policy can be extended.
- Do not expose credentials or request them in chat.
- Do not execute remote mutations.
- Do not commit, push, publish, deploy, or migrate anything.
- Do not start implementation or modify application code before the plan is reviewed and explicitly approved.

## Completion Report

After creating the plan:

1. Read the entire saved plan back and verify that it is stable and complete.
2. Report the exact plan path and line count.
3. Summarize the most important architectural decisions and implementation units.
4. Identify any genuine blockers or unresolved decisions.
5. State explicitly that no implementation has started.

**Stop and await approval.**

The desired outcome is not merely another collection of shell scripts. It is a coherent, secure, Taskfile-first operating experience in which the agent does the work and the owner intervenes only when human authority, credentials, or judgment are genuinely required.

The key is to have the agent discover Tracker's actual workflows first. The result should be the Tracker equivalent of the Miniapp Studio pattern—not a copy of Miniapp Studio's W0 implementation.