# W0 Threat-Model Delta (Phase-0 item-8 list)

Date: 2026-12-01. Status: recorded; each row names its owning
work unit and proving test. "Control" is the designed control,
not a claim it exists yet.

| # | Threat | Feared event | Control (design) | Owner | Proving test |
|---|---|---|---|---|---|
| 1 | Malicious prompt files | Instruction smuggling into agent context | Frozen bundle + provenance labels; user content never treated as system policy | W2/W3 | Bundle provenance tests; injection battery |
| 2 | Prompt injection in skills/attachments | Scope/permission escalation via trusted-looking text | Trust labels; skills never widen scope/grant tools; injection isolation + asset validation | W3 | Skill-poisoning negatives |
| 3 | Forged Slack events | Fake approval/commands | Signature verify + replay protection + actor authz + thread→task proof | W2 | Forged/replayed event rejection |
| 4 | Replayed approvals | Double execution of one approval | Approval single-use semantics + idempotency keys; re-verify before each effect | W3/W4 | Replay-approval tests |
| 5 | Modified Box files (post-approval) | Authorized work on changed intent | Digest-bound invalidation → pause/replan (prompt-bundle.md) | W2/W4 | Mutation-during-run drill |
| 6 | Malicious dependencies | Compromised build/test/runtime | Allowlisted packages + network rules; sha/integrity checks; build evidence | W4 | Dependency-confusion negatives |
| 7 | Compromised agent process | Out-of-scope actions | Envelope checks at every material boundary; fail-closed unknowns (I-S4) | W4 | Boundary-check + scope-expansion tests |
| 8 | Leaked credentials | Secrets in logs/receipts/prompts/PRs | `secrets/` registry discipline; IDs/digests-only receipts; secret-absence audits | W2–W5 | Grep + negative-path audits |
| 9 | Cross-tenant access | Tenant A reads/acts on B | Tenant-scoped records + RLS; per-boundary bridges; connection allow-listing | W1/W2/W6 | Isolation matrix negatives |
| 10 | Deployment confusion (wrong SHA/repo) | Deploying unreviewed code | Merge-verify 7 checks; exact-SHA deploy; UNKNOWN reconcile; no auto-rollback w/o policy | W5 | Forged/wrong-SHA deploy refusal |
| 11 | Poll/cursor races | Lost or duplicated intake | Transactional cursor+events; dedup keys; poll-correctness regardless of webhooks | W2 | Cursor-crash + overlap tests |
| 12 | Ambiguous authority grant | Guessed approval scope | Explicit commands only; ambiguity pauses (precedence record); REVIEW routing | W3 | Ambiguity-never-executes tests |

Residual accepted risks: none at W0 — every row has an owning
unit and a proving test. Rows may only move to "accepted" with a
dated owner decision citing compensating controls.
