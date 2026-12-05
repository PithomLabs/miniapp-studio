Yes. This is a sound release discipline: **Docker Postgres first, Neon second**. The distinction is that Docker becomes the mandatory local verification environment, while Neon remains the approved hosted database for live integration and release proof. This does not change the production architecture.

The tracker and remediation report currently leave R3-NEON, R4-PROBE and R10-LIVE outstanding. The report also explicitly prohibits commit, tag, push and deploy without separate authorization. The prompt below preserves those boundaries while making local Docker validation a hard prerequisite.&#x20;

todo(7).md

rem-report-v1.md



# Scoped Adversarial Code Review — Prompt3 Remediation / Miniapp Studio v0.1.0

## Mission

Act as an independent, hostile senior reviewer of the Prompt3 remediation in the current Miniapp Studio repository.

Prompt3 remediation is reported agent-complete: R0–R10, all ten original adversarial findings, T1 residual fixes, and the fresh release-gate run. The reported verdict is CONDITIONAL GO.

Your job is to determine whether that verdict is supported by the actual current implementation and reproducible local evidence.

Do not accept reports, checkboxes, comments, prior agent conclusions, or green summaries as proof. Inspect the code and tests independently. Attack the claimed invariants. Reproduce failures where possible.

This is a **scoped review and verification task, not an implementation task**.

## 1. Authority and source material

Read these repository sources before reviewing:

- `plans/prompt77/todo.md` — canonical execution tracker.
- `plans/prompt77/prompt3.md` — frozen remediation mandate.
- `plans/prompt77/adv_review_v0.1.0.md` — original adversarial findings.
- `plans/evidence/v0-impl/rem-report-v1.md` — remediation report and owner-terminal legs.
- `plans/evidence/v0-impl/rem-gates-v1.log`
- `plans/evidence/v0-impl/rem-resid-v1.log`
- `plans/evidence/v0-impl/rem-t1fix-v1.log`
- The individual B1, B2, M1–M4 and minor-finding evidence logs referenced by those records.
- Relevant implementation, migrations, tests, Taskfiles, shell scripts, CI workflows and release documentation.

Use the current repository contents as the source of truth. If a referenced artifact is absent, record that absence; do not reconstruct or assume its contents.

Preserve the existing tracker as the single live tracker. Do not create a competing plan.

## 2. Non-negotiable boundaries

The review must preserve these authorities:

- Frozen T0 Kernel K1–K8 and D1 contracts.
- The existing 15-package T1 catalogue and catalogue lock.
- No new Kernel primitives or T1 catalogue expansion.
- No changes to `w1pilot/`.
- No weakening of PostgreSQL endpoint verification or TLS requirements.
- Neon remains the approved hosted/production database provider.
- No new runtime, scheduler, queue or parallel authority introduced as part of this review.
- No unrelated refactoring, cosmetic cleanup or scope expansion.

**New standing order — Docker Postgres before Neon**

All feasible local verification must complete against disposable PostgreSQL instances running through Docker before any Neon interaction.

This is a hard sequencing gate:

1. Inspect the repository's existing Taskfiles, scripts, test harnesses and CI configuration to discover the canonical local Docker Postgres setup and required PostgreSQL versions.
2. Run all applicable hermetic and PostgreSQL-backed tests locally against Docker Postgres.
3. Run the local export and independence checks against Docker Postgres where they require a database.
4. Confirm every applicable local gate is green and collect its transcript.
5. Only then may the owner proceed to the Neon/live verification phase.

Do not connect to Neon, resolve or test a Neon DSN, create a Neon branch, run Neon migrations, issue Neon SQL, or execute any command that could reach Neon before steps 1–4 are complete and documented as PASS.

Before running database tests, inspect inherited environment variables and test configuration. Ensure database connection variables resolve to the intended local Docker Postgres instance. Do not print credentials or full DSNs into logs.

If Docker is unavailable, a required local PostgreSQL version cannot be started, or any local database-backed gate fails, stop before Neon. Report the precise blocker and evidence. Do not use Neon as a substitute for local verification.

Docker is local test infrastructure only. It does not replace Neon as the approved hosted/production provider and does not relax production TLS or endpoint-verification requirements.

## 3. Preserve the repository before doing anything

Record:

- Current HEAD and branch.
- `git status --short` and full worktree state.
- Existing staged, unstaged and untracked changes.
- Relevant baseline and remediation commits, where discoverable.

Do not assume the reported baseline is still the current HEAD.

Do not overwrite, discard, reset, stash, rebase, clean or otherwise disturb existing user work. Do not run destructive cleanup commands.

The review must be read-only with respect to application code and configuration.

You may create review evidence under `plans/evidence/v0-impl/`. Do not modify implementation files, tests, migrations, Taskfiles, CI workflows, frozen plans or the canonical tracker. Report suggested fixes without implementing them.

## 4. Adversarial review scope

Review the following findings against their actual failure modes. Do not merely check that the named functions or tests exist.

### B1 — Decision and signal atomicity

Attack the approval decision and durable signal boundary.

Verify:

- Decision persistence and signal insertion share the required transaction.
- A committed decision cannot be left permanently without its corresponding signal.
- Failed or interrupted transactions cannot expose a partially committed decision.
- Reconciliation resend is idempotent.
- Duplicate decisions are safe.
- Conflicting decisions are rejected under concurrency.
- Crash/restart and transaction-failure paths do not lose or duplicate logical outcomes.
- The PG implementation conforms to the intended Memory semantics.

Inspect `t1/approvals/pgstore.go`, `t1/durable/pgstore.go`, the approval flow and all relevant transaction boundaries. Challenge the red-green tests with the failure cases they claim to cover.

### B2 — Ambiguous provider outcomes and reconciliation

Attack both issuance and follow-up paths.

Verify:

- Outcomes are correctly distinguished as confirmed, definite failure or ambiguous.
- The unified Sender contract is applied consistently.
- Ambiguous outcomes enter a safe held/reconciliation state.
- Reconciliation can determine or safely retain the outcome without blindly repeating an external action.
- Both issuance and follow-up use the safe reconciliation path.
- Logical idempotency is not misrepresented as provider-level exactly-once execution.
- Retry behavior cannot bypass the classification or reconciliation rules.

Inspect the frozen K5 integration, providerkit, Sender implementations, persistence and every relevant caller. Trace the actual path from request through provider response, persistence, retry and reconciliation.

### M1 — Export and handoff independence

Attack the standalone export claim.

Verify:

- The exported artifact builds and vets outside the Studio checkout.
- Vendored dependencies and provenance/licensing are intact.
- The exported application has no hidden Studio runtime or source-tree dependency.
- Its configuration and state ownership are Miniapp-local.
- The independence probe genuinely exercises the exported artifact rather than the source checkout.
- Failure to reach an external dependency is not silently treated as success.

Run the export and offline checks locally. Run the independence probe against local Docker Postgres first. Do not attempt its Neon-backed form until the Docker-first gate has passed.

### M2 — Release gate correctness

Attack the gate umbrella.

Verify:

- Every required gate actually executes.
- A failure in any gate is accumulated and produces a non-zero overall exit.
- Later gates do not overwrite earlier failures.
- Per-gate output and skip status remain truthful.
- A missing, skipped or unexecuted gate cannot be reported as PASS.
- The CI release job observes the actual exit status.
- The harness tests demonstrate failure propagation rather than merely testing a helper function.

Independently inspect the shell scripts, Taskfiles and CI workflow. Re-run the failure scenarios using the existing harness.

### M3 — Specification and baseline guardrails

Verify:

- The baseline-versus-current offender sets are reproducible.
- Every exclusion has a defensible, narrow rationale.
- Symbol restrictions are effective against both allowed and disallowed imports.
- The fixture tests catch regressions in both directions.
- Deferred specification items are explicitly recorded and cannot accidentally be counted as completed.
- The remediation has not weakened the guard to make the current tree pass.

### M4 — Durable production state and recovery

Attack the production wiring, not just the store implementations.

Verify:

- Production approval, evidence and durable paths actually use the intended PostgreSQL-backed stores.
- No accidental Memory-store fallback remains in production paths.
- K4/K8 remain the relevant evidence and receipt authorities; no parallel receipt authority was introduced.
- Migrations are ordered, repeatable, fresh-bootstrap-safe and correctly wired.
- Recovery tests close their original pools/connections and reopen fresh ones before asserting recovered state.
- Tests do not merely reuse in-memory state or a still-open pool while claiming restart recovery.
- Expiry, cancellation, receipts and durable workflow state survive the relevant restart conditions.

Specifically challenge the tests that replaced the previously vacuous recovery test.

### Minor findings

**m1 — Approval separation of duties**

Verify tenant matching, known-decider checks, eligible-decider checks, role enforcement and separation-of-duties behavior at the actual decision boundary. Attack missing, mismatched, duplicate and unauthorized principals. Verify fail-closed behavior.

**m2 — Documentation accuracy**

Check that the affected documentation describes observable implementation behavior and explicitly states real limitations. Look for claims stronger than the code or tests prove.

**m3 — PTY prompt race**

Verify echo is disabled before sensitive input is prompted or accepted. Challenge the ordering and error paths. Confirm the fix does not rely on a serial fallback or merely suppress test output.

**m4 — Durable TTL**

Verify expiry is durable and results in the intended cancellation and receipt behavior. Challenge clock boundaries, repeated expiry, restart and cancellation races using the deterministic clock tests.

### T1 residuals F-T1-1 through F-T1-8

Reconcile every original T1 audit finding with its actual implementation and tests.

Pay particular attention to:

- F-T1-6: AppConfig as the configuration choke point, fail-fast missing configuration, closed-world environment handling and secret redaction.
- F-T1-7: route span coverage, safe span names, log sanitization and lifecycle setup/shutdown.
- F-T1-8: catalogue documentation describing actual wiring rather than implying unused packages are integrated.

Verify that all 15 catalogue entries remain intact and no new package was introduced to hide an unmet requirement.

### R0/R9 residual dispositions

Independently validate the recorded dispositions:

- Sessions remaining memory-only are explicitly deferred with a defensible scope rationale.
- Unused but tested `resilience`, `runlib` and `lifecycle` packages are not artificially forced into production paths.
- No other deferred item is actually an unresolved blocker disguised as accepted scope.
- Frozen authority checks remain effective.

Do not reopen a documented deferral merely because a different design is possible. Reopen it only if it creates a concrete correctness, safety, security, reliability or release-boundary failure.

## 5. Local Docker verification phase

Discover the exact repository-supported commands. Do not invent task names or substitute ad hoc commands when a canonical Taskfile target exists.

Inspect the scripts before execution to ensure none can connect to Neon.

Run the applicable local checks, including at minimum:

- The relevant formatting, vet and build gates.
- The full release-gate umbrella, provided its database configuration is confirmed local-only.
- T1 tests and conformance checks.
- Mom-n-Pop tests, including the PostgreSQL-backed legs.
- PostgreSQL-backed approvals, durable and evidence-store tests.
- Relevant Kernel PostgreSQL tests.
- Race-enabled suites wherever the repository defines them.
- Migration and fresh-bootstrap tests.
- The export build/vet/test outside the checkout.
- The independence probe against Docker Postgres.
- Catalogue-lock and policy checks.

Use the exact PostgreSQL versions and container setup already defined by the repository's test and CI contracts. Do not silently test only one version when the existing contract requires more.

For each command, record the exact command, exit code, relevant output, PostgreSQL version and whether the run used Docker Postgres. Sanitize credentials and connection strings.

A local gate is PASS only when the command completed and its intended checks actually ran. A skipped test is not a passing database proof.

### Local gate stop condition

If any required local Docker-backed test fails, cannot run, uses an unintended database, or is skipped without an accepted reason:

- Stop the local release-verification sequence.
- Do not touch Neon.
- Do not run the Neon commands from the remediation report.
- Record the failure and its exact reproduction.
- Identify whether it is an implementation defect, test defect, environment blocker or missing evidence.
- Do not modify code to fix it.

## 6. Neon/live phase — owner-terminal only, after local PASS

This review does not authorize you to connect to Neon or perform owner-terminal operations.

Once the full local Docker gate is green, produce a clearly marked **NEON UNLOCKED — OWNER ACTION REQUIRED** section. Extract and verify the exact owner commands from the repository's report, Taskfiles and scripts. Do not invent command names, credentials, DSNs, branch names or migration procedures.

The owner sequence must preserve the existing order:

1. **R3-NEON:** consolidated Miniapp PostgreSQL proof for the B1, B2 and M4 persistence/recovery legs, including the relevant T1 approvals, durable and evidence tests.
2. **R4-PROBE:** export and handoff independence proof using the exported directory and the approved database endpoint.
3. **R10-LIVE:** remaining Kernel Neon suites, MCP T2, CI dry-run and release-migration proofs, using the documented procedures.

For each item, state:

- The exact command or commands verified in the repository.
- The expected evidence artifact or transcript.
- Whether it is read-only, creates a branch, mutates database state or changes remote state.
- Any additional owner authorization required.
- The exact condition that must be met before proceeding.

Do not run any of these owner-terminal steps as part of this review. Do not ask the owner to run them before the local Docker gate is fully green.

No push, commit, tag or deploy is authorized. Do not perform remote mutations. Do not apply a migration to a release or production database as part of this review.

## 7. Review standards

Be hostile to claims, not theatrical in tone.

For every finding, require:

- A precise file and line reference.
- The invariant or frozen contract at risk.
- A concrete failure or attack scenario.
- The actual execution path.
- Reproducible evidence, preferably a failing test or a narrowly defined missing test.
- Severity and release impact.
- The smallest root-cause correction required, described but not implemented.

Distinguish clearly between:

- Verified PASS.
- Verified FAIL.
- Not run.
- Blocked by environment.
- Deferred by explicit scope decision.
- Owner-terminal proof still outstanding.

Do not call an unexecuted test green. Do not infer live PostgreSQL proof from Memory tests. Do not infer a restart guarantee from a test that never closes and reopens its persistence boundary. Do not infer handoff independence from a build that still depends on the Studio checkout.

Prioritize structural blockers and material correctness, security, durability and release-integrity failures. Do not create cosmetic findings or prolong the review with speculative nits.

## 8. Verdict

Return exactly one review verdict:

- **APPROVE** — no structural blocker found in the reviewed scope; all required local Docker checks passed. Neon owner-terminal proof may proceed, but the release is not yet promoted to GO.
- **NEEDS-REWORK** — one or more concrete, remediable structural issues remain.
- **REJECT** — a frozen contract, security boundary or fundamental architecture guarantee is violated, or the remediation cannot support the claimed release.

The review verdict is separate from the official release verdict. Do not promote the tracker or release from CONDITIONAL GO to GO.

## 9. Deliverables

Create:

`plans/evidence/v0-impl/post-remediation-review-v1.md`

Include:

1. Review scope and source artifacts inspected.
2. Repository HEAD, branch and initial worktree state.
3. Finding-by-finding attack results and file/line references.
4. Frozen-authority and T1 catalogue verification.
5. Exact local Docker Postgres test matrix, versions, commands and exit codes.
6. Test skips, environment limitations and unresolved evidence.
7. The review verdict and rationale.
8. If and only if local verification is fully green, the verified owner-terminal Neon command sequence and its risk/authorization notes.

Save sanitized command output under:

`plans/evidence/v0-impl/`

Do not include secrets, full DSNs, tokens or sensitive personal data in evidence.

Do not change the canonical tracker or mark any owner checkbox complete. Provide proposed tracker updates in the report only, with exact evidence paths.

## 10. Explicit prohibitions

- No application-code or test modifications.
- No migrations or schema changes against Neon.
- No Neon interaction before the complete local Docker gate is green.
- No Neon fallback when Docker tests are unavailable.
- No weakening of tests, policies, endpoint verification or release gates.
- No new Kernel or T1 capabilities.
- No unrelated refactoring or scope expansion.
- No commit, tag, push, deploy or release promotion.
- No claim of GO based solely on agent-side or hermetic evidence.

Finish with the verdict, the structural findings (if any), the local Docker gate result, and the precise next owner action. Be explicit about anything not proven.

The critical adjustment is that the agent must not simply take the three Neon commands from the report and run them next. It must first prove the relevant database-backed tests locally, including the exported independence probe, against Docker Postgres. Only a fully green local evidence pack unlocks the owner-terminal Neon sequence.&#x20;

rem-report-v1.md

rem-gates-v1.log



This keeps the current **CONDITIONAL GO** honest: local verification can establish readiness for live proof, but it cannot substitute for the still-pending owner evidence.