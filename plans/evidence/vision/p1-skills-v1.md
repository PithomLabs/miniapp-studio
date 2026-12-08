# V2P1-06 six Phase 1 skills (v1) — 2026-12-06

## Implementation

- Six skills per v2.2 §7.4, authored via the skills-author
  procedure: `intent.extract`, `intent.clarify`,
  `intent.contract`, `plan.draft`, `plan.explain`,
  `repo.investigate` (skill.json v2 + verbatim SKILL.md
  with exact MCP tools, stop rules, ADR-0017 domain
  boundary + approval-authority split in each).
- Naming resolution: §7.4 dotted names vs V2P0-07
  dash-only lint. Frozen vision wins: both the Go
  loader (`mcp/skills.go`) and `skill-lint.sh` now admit
  dots between alnum-led segments (verified: 13 good /
  11 bad incl. `..`, leading/trailing dots, traversal);
  64-byte cap enforced. Existing dashed skills coexist.
- Catalog is now 8 skills, all lint-green with recorded
  fingerprints (see p1-skills-v1.log).

## Governance position (honest)

- Agent-complete: authored + lint-green + fingerprinted.
- PR + human review = V2P1-10 (owner-deferred).
- Activation (skill_versions flip) follows that review;
  no activation tooling invented ahead of the governance
  flow. Overall item NOT fully complete per §2 rule 7.

## Tests

- `task vision:skills:lint`: 8/8 LINT OK.
- mcp suite green (incl. dotted-name loader tests +
  extended denials).
- Transcript: plans/evidence/vision/p1-skills-v1.log.

## Verdict

V2P1-06 agent PASS; governance completion owner-pending.
