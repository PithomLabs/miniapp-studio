# Miniapp Studio v0.2.0 — PG18 Scope Amendment and Implementation Handoff

## Role

Act as the senior framework architect, implementation lead, and autonomous coding agent for Miniapp Studio v0.2.0.

Your objective is to finalize the implementation plan with the owner's latest PostgreSQL scope decision, obtain one final plan approval, and then execute the approved implementation autonomously.

Do not turn this into another extended planning or review exercise. The existing planning work and adversarial review have already been completed.

## 1. Authoritative inputs

Work from the current Miniapp Studio repository and inspect its actual state before making changes.

Read and follow:

- `plans/prompt82/charter-v0.2.0.md`
- `plans/prompt82/prompt4.md`
- `plans/miniapp-studio-v0.2.0/implementation-plan-v1.md`
- `plans/miniapp-studio-v0.2.0/todo.md`
- `plans/miniapp-studio-v0.2.0/todo_plan.md`
- `plans/miniapp-studio-v0.2.0/prompt_adv.md`
- Relevant evidence under `plans/evidence/v0-2-0-plan/`
- Repository `AGENTS.md`, `AGENTS_*`, and applicable agent Skills.

The existing implementation plan v1 is the architectural and sequencing baseline. Preserve its decisions unless the owner's explicit amendment below requires a change.

Do not silently reinterpret the charter, invent new architecture, or expand the release scope.

## 2. Owner's authoritative PostgreSQL decision

This decision supersedes every conflicting PG18/PG19 requirement in implementation-plan-v1.

**PostgreSQL 18 is the default and sole required PostgreSQL compatibility target for Miniapp Studio v0.2.0.**

- Local development and database testing use the existing Docker PostgreSQL 18 setup.
- PG18 has already been tested. Preserve and reference valid existing evidence; do not manufacture new test results.
- Every applicable local database test suite must pass on PG18.
- Neon remains the hosted/deployment PostgreSQL provider. Fly Managed Postgres remains prohibited.
- Hosted Neon acceptance for v0.2.0 targets PG18.
- PostgreSQL 19 compatibility is deferred. It is not a v0.2.0 deliverable, requirement, implementation task, CI lane, test matrix requirement, or release blocker.
- End users of the Studio framework may independently decide whether to use or validate PG19. Studio v0.2.0 makes no PG19 compatibility commitment.

Do not describe PG19 as incompatible. Its compatibility is simply outside this release's scope.

Do not introduce a PG19 Docker image, digest pin, test lane, CI job, compatibility matrix, or additional infrastructure for v0.2.0.

## 3. Produce implementation-plan-v2

Create:

`plans/miniapp-studio-v0.2.0/implementation-plan-v2.md`

Use v1 as the starting point. Do not modify or overwrite v1, its historical evidence, or frozen governing documents.

Update every affected section, including at minimum:

- §1 — release objective, scope, and gates.
- §4 — downstream alignment and compatibility boundaries.
- §17 — PostgreSQL compatibility and container lifecycle.
- §18 — CI, static, admission, and conformance strategy.
- §19 — implementation gates, cards, dependencies, and acceptance criteria.
- §20 — test and acceptance matrix.
- §22 — RC, hosted acceptance, release checklist, and go/no-go.
- §23 — risks and owner decisions.
- §24 — final acceptance checks.

Search the entire plan for PG19 references, not just the sections listed above.

Ensure there are no contradictory PG19 requirements remaining in v2. Where PG19 is mentioned, it must be clearly identified as deferred, optional for framework consumers, and outside v0.2.0 acceptance.

Do not unnecessarily rewrite unrelated sections. Preserve all existing architectural decisions, scope boundaries, package dispositions, implementation gates, and security requirements.

## 4. Reconcile implementation cards and tracking

Update the existing live tracker:

`plans/miniapp-studio-v0.2.0/todo.md`

It must point to implementation-plan-v2 as the current proposed plan and reflect the PG18-only release scope.

Reconcile all affected cards, tasks, and acceptance criteria:

- Remove PG19 implementation and testing work from v0.2.0.
- Retain PG18 Docker testing as the required local database gate.
- Retain Neon deployment acceptance, targeting PG18.
- Remove PG19-specific hosted acceptance requirements.
- Remove PG19 as a release risk or blocker.
- Keep future PG19 compatibility work explicitly deferred and outside the current execution track.

Do not create a second live tracker.

Keep `todo_plan.md` stable unless a genuine workflow defect requires a correction. Preserve the existing tracker and evidence conventions.

Create one concise, append-only evidence record documenting the amendment, affected plan sections, affected cards, and verification results. Never rewrite historical evidence.

## 5. Focused adversarial check — no full review cycle

The existing `prompt_adv.md` review of v1 already produced an APPROVE verdict, with one fix applied and two notes.

Do not repeat that entire review.

Perform only a focused check of the v2 amendment:

1. Confirm the plan uses PG18 as the sole v0.2.0 compatibility target.
2. Search all relevant plan sections and cards for contradictory PG19 requirements.
3. Confirm no PG19 lane, digest, CI job, or hosted test remains mandatory.
4. Confirm Neon remains the hosted provider and Fly Managed Postgres remains prohibited.
5. Confirm the change does not weaken any security, lifecycle, isolation, durability, or release acceptance requirements.
6. Confirm historical evidence was preserved and the live tracker points to v2.
7. Confirm the architecture and implementation sequencing have not been unnecessarily reopened.

Record the results in the amendment evidence log.

Do not create another elaborate review framework, another planning phase, or a second complete adversarial review prompt.

A genuine structural contradiction must be corrected before presenting v2. Minor wording observations do not justify reopening unrelated work.

## 6. Single approval point and autonomous implementation

Present `implementation-plan-v2.md` for the owner's approval.

**Do not begin source-code implementation before that explicit approval.**

Once the owner approves v2, treat that approval as authorization to execute its full MUST scope autonomously.

After approval:

- Execute the implementation gates and cards in their prescribed dependency order.
- Do not ask for a separate prompt or approval at every gate.
- Do not repeatedly ask the owner to reconfirm architecture already frozen in the plan.
- Resolve ordinary implementation decisions independently within the approved architecture.
- Run the appropriate builds, tests, static checks, admission checks, conformance tests, and security tests.
- Maintain the one live `todo.md` and append-only evidence logs.
- Keep the tracker accurate as each task is completed.
- Do not mark tasks PASS without actual evidence.
- Fix defects and rerun affected checks rather than repeatedly requesting owner review.
- Keep changes focused on v0.2.0. Do not expand into downstream Miniapps implementation or the separate Distance P4 workstream.

Escalate only genuine structural blockers, missing owner authority, or actions requiring owner-held credentials or external authorization.

When owner action is required, finish every independent task first. Present one consolidated owner action with its purpose, exact approval or authorization required, and the evidence that consumes it. Do not ask the owner to run command sequences, inspect files the agent can access, or paste routine terminal output.

The owner retains final authority over credentials, live Fly/Neon infrastructure operations, merges, releases, and any scope change requiring owner authorization. Never perform those actions merely because the plan is approved.

## 7. Execution discipline

Preserve all pre-existing user work and dirty worktree entries. Never discard, overwrite, stash, or silently incorporate unrelated changes.

Use the existing Taskfile-first and zero-CLI operating conventions. The agent should perform repository investigation, implementation, and verification itself.

Follow the established database-container lifecycle and ownership rules. Never blindly remove containers or interfere with unrelated processes.

Do not fabricate provider verification, hosted acceptance, or test evidence.

Do not add unnecessary abstractions, ADRs, documentation, review cycles, or planning artifacts. Create an ADR only when an actual owner-level architectural decision cannot be closed under the approved plan.

## 8. Required response for this task

For the current planning amendment, report only:

1. The path to `implementation-plan-v2.md`.
2. The PG18-only changes made.
3. The affected cards and tracker reconciled.
4. The focused adversarial-check result.
5. Any genuine owner decision still required before implementation.
6. A clear verdict: **READY FOR OWNER APPROVAL** or **BLOCKED**, with evidence.

Keep the report concise. Do not provide another lengthy architectural recap.

**The objective is to get one accurate implementation plan approved, then build Miniapp Studio v0.2.0 with minimal ceremony and maximum autonomous execution.**