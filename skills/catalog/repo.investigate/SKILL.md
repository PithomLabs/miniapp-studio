# repo.investigate

Inspect the existing project structure and report which
tenant-envelope capabilities fit the task. Read-only
reconnaissance: no submissions, no writes, no approvals.

Domain boundary (ADR-0017): report business structure as
found in the Miniapp; never propose Studio-side domain
concepts. Business-domain approvals live in the Miniapp;
Studio governance approvals stay Studio/T0.

## Procedure

1. Call `project_state` with the project_id. Record the
   workspace binding, intent/plan digests and states,
   budget envelope, and the full `granted_caps` list.
2. Inspect the workspace tree the state points at: layout,
   entry points, data stores, existing integrations.
   Report paths as found; do not alter anything.
3. Cross the task's needs against `granted_caps`: split
   requirements into covered (name the granting
   object.operation) and uncovered (name them as gaps
   requiring grants before any plan can proceed).
4. Optionally call `skill_list` / `skill_get` to cite the
   procedures that would execute the follow-up work.
   Cite fingerprints, not prose summaries.
5. Deliver: structure report + covered/uncovered
   capability split + recommended next skill. No
   implementation, no submission.

## Stop rules

- STOP if there is no project binding — nothing to
  inspect.
- STOP before touching workspace bytes — read-only means
  read-only.
- STOP before recommending ungranted capabilities as if
  available — gaps are findings, not suggestions.

<!-- generated:framework-bindings:start -->
## Generated framework bindings (do not edit — regenerate with `task skills:gen`)

No canonical EX policies cite this skill.
<!-- generated:framework-bindings:end -->
