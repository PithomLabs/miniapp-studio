# Autonomous Execution — W1 Durable Orchestrator Spine

**Authority:** Explicit Project Owner GO. This authorization covers W1 plan creation, implementation, testing, remediation, and evidence collection. Do not pause for routine phase-by-phase approval.

**Governing references:**
- `plans/miniapp-studio-ultimate-roadmap-v2.1.md`
- `plans/roadmap8_review_consolidated_plan.md`
- W0 accepted records under `plans/w0/`
- `plans/w0/exit-report.md`

## 1. Objective

Deliver W1: the durable orchestrator spine, establishing reliable multi-instance execution, recovery, authorization enforcement, and evidence.

Start by producing `plans/w1-implementation-plan-v1.md`. Investigate the actual repository and reconcile existing implementation before proposing changes. Then execute the plan autonomously within this authorization. No separate plan approval is required.

## 2. Mandatory first gate — RT0 contracts

Implement executable schema validation as the first W1 acceptance gate.

Cover the frozen W0 contracts:
- `studio-task/v1`
- `studio-plan/v1`
- Approval commands
- Slack event envelope
- Receipt envelope

Require strict validation, unknown-field rejection, version enforcement, malformed-input tests, and compatibility with the frozen records. Do not silently change approved contracts. Contract changes require a new version and explicit architectural justification.

No runtime component may depend on a contract until its tests pass.

## 3. W1 implementation

Create the G1–G16 coverage matrix before implementation. Every item must map to its implementation location, invariant, regression/fault-injection test, evidence artifact, and acceptance criterion.

Prioritize:
1. Durable journal and transactional outbox.
2. Event deduplication and idempotency.
3. Postgres-backed leases and monotonically increasing fencing epochs.
4. Revocation, freeze switches, and budgets.
5. Restart-safe recovery and stale-work reaping.
6. UNKNOWN outcomes, quarantine, and provider reconciliation.
7. Tenant/workspace/connection isolation and Bridge lifecycle.
8. G15 real Sprite Attach/Tasks-hold renewal, expiry, restart, detach, cancellation, and failure behavior.

Follow the accepted class A–D model. Neon PostgreSQL 18 remains authoritative. Use River/DBOS only where the roadmap permits; do not introduce an alternative authority store.

## 4. Engineering and governance rules

- Solve root causes, not symptoms.
- Preserve frozen R0/S1 contracts and unrelated worktree changes.
- Taskfile-first: every human-required CLI operation gets a repository script and Taskfile target.
- Build only to `/tmp`.
- No secrets in prompts, logs, reports, or command arguments.
- No agent self-approval or self-merge.
- Keep implementation changes bounded and independently verifiable.
- Version every new plan/report. Never overwrite accepted artifacts.

## 5. Autonomous execution boundaries

Proceed without routine approval interruptions.

Permitted: repository investigation, planning, code, tests, local development, safe test fixtures, and approved development-environment validation.

Not authorized: production changes, protected-branch merges, deployment, unapproved provisioning/spend, credential creation or rotation, or changes to frozen architecture. Neon operations remain subject to existing owner-terminal controls.

Stop only for a genuine architectural conflict, security/authority boundary violation, unavailable required external authorization, or material cost/risk outside this scope. Report the precise blocker and safest next action.

## 6. Independent review and acceptance

Use an independent reviewer for security-sensitive and cross-package changes. The implementer must never review or approve its own work.

Remediate findings with regression tests. Require independent review of the actual implementation and evidence, not merely its plan.

Final report must include:
- G1–G16 coverage and verdicts.
- RT0 schema-test results.
- Build, vet, formatting, unit, race, and integration evidence.
- G15 live proof, or a precisely documented blocker.
- Findings and remediation status.
- Remaining limitations and risks.
- Exact changed files and working-tree status.

Distinguish PASS, FAIL, SKIP, and NOT RUN. A skipped test is never a pass.

Do not claim W1 complete unless every mandatory exit criterion is proven. Preserve the work uncommitted for Project Owner review unless separately authorized.

**Success:** W1's durable orchestrator spine is implemented, independently reviewed, and supported by reproducible evidence. W2 remains separately gated.