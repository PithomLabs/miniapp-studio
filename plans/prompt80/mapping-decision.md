# Prompt 80 — Mapping decision (Phase B spike deliverable)

Date: 2026-12-08. Read-only spike per approved plan §Phase B.
Decision: outcome (iii) — the lineages are genuinely disjoint.
No Studio migration is proposed (P5 not triggered: there is no
domain relationship for a migration to persist).

## Question

Is there a canonical relationship between `studio.projects`
(SOS lineage) and `studio.apps` + apps-lineage records (builds,
turns, questions, conversations, deployments, runs, app_specs)
that the workspace can join on?

## Evidence (all verified this session, no memory)

1. Schema, apps side (`store/migrations/000002_schema.up.sql`):
   `studio.apps` = id/tenant/slug/name/description/owner —
   no project column. `app_specs`, `deployments`, `runs`
   key on `app_id` only (deployments UNIQUE (tenant, app)).
2. Schema, SOS side (`000055_sos_core.up.sql`): `studio.projects`
   = tenant/id/name/workspace/profile — no app column.
   `project_id` appears in exactly four migrations, all SOS:
   000055 (intents), 000058 (approval_requests), 000060
   (snapshots), 000061 (validation_runs). No FK crosses the
   lineages in either direction.
3. Code: the Go file sets referencing `studio.apps` (tools/,
   some store tests) and `studio.projects` (server/, promotion)
   are disjoint; zero queries join or co-reference both; no
   `requireApp`-style check exists on any project-keyed write
   and no project check exists on any app-keyed write.
4. `application_id` on conversations (000011) and builds
   (000012) is unvalidated free text: no FK, no lookup against
   `studio.apps` on either write path
   (`tools/conversation.go:conversationCreate`,
   `tools/build.go:createBuildTx`). Joining on it would be
   exactly the name/ID-guessing prompt §B forbids.
5. History: 000002 is the v1 apps-registry world; 000055 is
   the v2.2 SOS world (plan2 V2P0-04, commit 339464b). No
   migration 000056–000065 bridges them. No ADR states a
   relationship (`approve/v2binding.go` carries a ceremony-level
   projectId + generic subject — not a persisted mapping).
6. Domain need: no Studio workflow creates an app for a project
   or a project for an app. Outcome (ii) rejected — a new
   persistent relationship would be UI-driven schema, forbidden
   by P2 and the domain-agnostic filter (ADR-0017).

## Determination

R5 (ui-contract.md) is promoted from interim ruling to final:
the workspace page is SOS-project-scoped by design, and
apps-lineage records render nowhere in it — not guessed, not
pending. The exclusion note is honest permanent copy, not a
backend-dependency placeholder.

Related scoping facts for Phase C (same verification pass):
- `studio.promotions` (000063) is tenant-keyed with NO
  project_id: promotions cannot be attributed to a project and
  stay out of project buckets (same honesty rule).
- `studio.approval_requests` (000058) IS project-keyed with
  subject_type IN (intent, plan, capability, deploy): the
  Needs-you bucket stays project-scoped including deploy
  subjects; no app join is needed or attempted.
