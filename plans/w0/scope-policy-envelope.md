# W0 Record — Scope Envelope + Policy Contract (Finding C, frozen)

Date: 2026-12-01. Status: frozen; W3 binds approvals to it, W4
enforces it at every material boundary.

## The 8 envelope bindings

An authorization envelope is immutable once approved and binds:

1. Tenant, workspace, project, repository, approved base SHA.
2. Task ID + prompt-bundle ID/digest.
3. Allowed paths, tools, and development operations.
4. Branch/worktree boundaries + permitted GitHub actions
   (branch/commit/push-authorized-branch/open-update-PR; never
   merge, never protected-branch write).
5. Network/dependency access rules (allowlist form).
6. Skill IDs + versions + digests + trust labels.
7. Budgets (integer values in canonical units — see I-S6 rules)
   + expiry timestamp.
8. Approval granularity + deployment target (target is informative
   for the agent; the agent holds no deploy authority).

## Policy inputs + explicit precedence (frozen)

Inputs: (1) task instructions + approval expectations, (2)
persistent user/business policy files, (3) agent-recommended
policy changes (proposals only, inert until human-authorized).

Precedence: platform invariants (non-overridable) >
persistent user policy > task instructions. Task instructions
may only add restrictions — never widen scope, targets,
permissions, budgets, or weaken policy. Any conflict, ambiguous
authority, or attempted expansion pauses for a human decision;
ambiguity never grants authority. Agent recommendations activate
only through the same approval path as any other policy change.

## Approval granularity

Plan-wide approval authorizes the listed implementation steps as
one unit. Finer policies may require re-approval at named
boundaries (minimum set: implementation-start, PR-open; custom
boundaries must be enumerable in the envelope). Platform
invariants ignore granularity — they hold at every boundary.

## Exact representation rules (I-S6, frozen)

- Budgets/thresholds are integers in canonical units only:
  bytes, tokens, milliseconds, counts. No floats, no unit
  suffixes in stored values, no dollar amounts without cited
  pricing metadata (else byte/token ceilings with the honest
  label "cost unknown").
- Digests are lowercase hex SHA-256 compared string-exact
  (constant-time compare where the value is
  security-sensitive; length + charset validated first).
- Warn zones use integer basis points (e.g. 8000 = 80%).
- All deterministic checks aggregate worst-wins (I-S3) with a
  routed REVIEW outcome; any model-adjacent assessment is
  explanation-only and cannot alter a check result (I-D5).
