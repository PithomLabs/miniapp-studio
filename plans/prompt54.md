# Independent Adversarial Review — MiniappSpec v4 Implementation

You are the independent senior security and Go architecture reviewer. Review the completed six-stage MiniappSpec v4 implementation in the current working tree.

Read:
- `plans/prompt8_completion_report.md`
- The exact approved MiniappSpec v4 implementation plan.
- The MiniappSpec v4 contract.
- The current Ultimate Roadmap v2 supplied by the owner.
- `AGENTS_GUIDELINES.md` and relevant agent protocol.
- All changed source and test files.

## Review scope

Independently verify all six stages. Do not accept the completion report as proof.

Focus particularly on:

1. Strict v4 parsing, validation, bounded I/O, serialization, and compatibility.
2. Human/agent provenance, actor identity, source-record fidelity, and secret redaction.
3. Generator correctness and prevention of fabricated or inferred intent.
4. Consumer migration completeness, including hidden consumers and deleted `render/` paths.
5. Authority separation: v4 must not authorize tasks, approve actions, execute operations, or grant deployment authority.
6. `deploy/run.go` v1-only version gating and all other authority-bearing entry points.
7. Digest and identity separation across intent, task, approval, and executable artifact records.
8. Legacy v1 preservation, rollback, and migration non-lossiness.
9. Frozen R0/S1 contracts and external `contract.MiniappManifest` remain unaffected.
10. Tests proving the negative security invariants, not merely happy paths.

## Explicit outstanding conditions

- D6 human `actorId` provenance remains unresolved. Verify the fail-closed behavior. Do not invent a source or silently weaken the requirement.
- `TestSpecSaveRefusesV4` and `TestLoadV4SourceMessages` were skipped pending Neon PG18 validation. Treat them as unverified.
- `store.TestNoProdDbenvImport` is reported to fail identically on pristine HEAD. Do not misattribute it to this change; independently establish the baseline where safely possible.
- README, SKILLS, and `tools/provisiondata/builder.md` contain residual MiniappSpec wording that was outside the implementation authorization. Record, but do not edit.

## Operating boundaries

- Read-only review. Do not change source code, tests, documentation, or plans.
- Do not commit, push, migrate, or perform remote operations.
- Do not read, request, expose, or rotate credentials.
- Do not run database tests unless an owner-authorized disposable Neon environment is already explicitly available.
- Preserve all existing working-tree changes and untracked files.
- No `git reset`, `git restore`, `git clean`, or destructive cleanup.
- All builds must use disposable output paths under `/tmp`; never write a binary to the repository root.
- Distinguish code-inspection evidence, executed test evidence, race-tested evidence, live verification, skipped, and not-run results.

## Deliverable

Produce a versioned review report:

`plans/miniappspec-v4-adversarial-review-report-v1.md`

Include:
- Baseline commit and exact working-tree scope.
- Finding ID, severity, affected files, exploit/failure scenario, and root cause.
- Reproduction evidence or explanation of why reproduction is unavailable.
- Required invariant and regression test for each finding.
- Findings classified P0–P3.
- Explicit review of D6 and all database-test conditions.
- A final verdict: APPROVED, APPROVED WITH CONDITIONS, or CHANGES REQUIRED.
- A precise list of work that remains blocked.

Do not implement fixes. Stop after delivering the report.