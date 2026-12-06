# Prompt 77 — v0.1.0 Conditional-GO Remediation and T1 Hardening

## Mission and authorization

The adversarial review at `plans/prompt77/adv_review_v0.1.0.md` invalidated the previous CONDITIONAL GO.

Implement the root-cause fixes for all identified findings and close the release-critical gaps. You are authorized to improve existing T1 libraries where their implementation, contracts, persistence, reliability, security, or conformance are insufficient for the locked architecture.

The objective remains:

**A reliable, independently executable Miniapp Studio v0.1.0, with the Mom-n-Pop estimator Golden Path proving Classes A–D, followed by a disciplined codebase freeze.**

This is an implementation mandate, not another planning exercise. Inspect the actual repository, then implement autonomously within the existing architecture.

Do not ask for another GO for work already authorized here. Do not initiate endless review or planning cycles.

## 1. Establish the current baseline

Before editing:

- Inspect HEAD, branch, worktree, uncommitted changes, and untracked files.
- Read the complete adversarial report and trace every finding into the actual implementation.
- Inspect the ratified `plans/prompt77/v0-1-plan-v1.md`, locked T1 catalogue, ratified ADRs, Kernel contracts, and existing acceptance-remediation plan.
- Inspect actual production wiring, migration paths, provider adapters, release gates, CI, Taskfiles, and tests.
- Preserve every existing uncommitted implementation and evidence artifact.

Treat all reported status claims as hypotheses until verified.

Use the existing implementation tracker and evidence conventions. Do not create a competing implementation plan or replace existing source-of-truth documents.

## 2. Resolve B1 — approval decision and signal atomicity (BLOCKER)

**Root problem:** `Decide` commits the approval decision and subsequently signals the durable workflow. A failure or process restart between the two operations can permanently orphan the workflow.

Fix the underlying distributed-state inconsistency.

Requirements:

1. Persist approval decisions in Miniapp-owned Neon PostgreSQL. Memory stores may remain for tests, but production wiring must not use them.
2. Ensure the approval decision and corresponding durable signal cannot become permanently inconsistent.
3. Prefer one PostgreSQL transaction that atomically commits the decision and signal when both can use the same Miniapp database transaction.
4. Where a shared transaction is genuinely unavailable, use a durable outbox with idempotent delivery through an already-authorized delivery mechanism. Do not introduce a new scheduler, event bus, or competing workflow engine.
5. Make signal delivery and recovery idempotent.
6. Repeating the same decision and verdict must safely ensure the corresponding signal exists or is delivered.
7. A conflicting second decision must remain rejected.
8. Duplicate signal delivery must not produce duplicate approval or issuance effects.
9. Ensure process replacement cannot erase a committed approval decision or leave a permanently undeliverable signal.

Add deterministic failure-injection tests for:

- Decision persistence followed by signal failure.
- Process termination between decision and signal.
- Database transaction rollback.
- Successful signal followed by lost acknowledgement.
- Repeated identical decisions.
- Conflicting decisions.
- Concurrent decisions.
- Restart using a genuinely new process/store/database connection.
- Duplicate signal redelivery.

The primary invariant is:

**A committed approval decision must be durably associated with a signal that will eventually be delivered or safely redriven.**

Do not accept an in-memory resend mechanism as a production solution.

## 3. Resolve B2 — ambiguous provider outcomes and UNKNOWN reconciliation (BLOCKER)

**Root problem:** Ambiguous provider failures are recorded as terminal FAILED even though the provider may have accepted the external effect.

Fix the entire effect lifecycle using existing frozen K5–K8 contracts.

Requirements:

1. Inspect the existing Kernel public APIs for `UNKNOWN`, resolution, reconciliation, idempotency, and receipts.
2. Classify provider outcomes correctly:
   - Definitely not sent or rejected.
   - Confirmed successful.
   - Ambiguous: the provider may have accepted the request.
3. Route ambiguous outcomes through the existing K5 UNKNOWN state and appropriate K8 evidence/receipt behavior.
4. Implement an actual provider-aware reconciliation path for estimate issuance.
5. Reconcile using the stable issuance identity, provider idempotency key, or provider query capabilities.
6. Persist unresolved ambiguity and prevent blind resubmission.
7. Define a safe held/manual-reconciliation outcome when the provider offers no reliable query or idempotency mechanism.
8. Ensure retries after reconciliation cannot create duplicate logical issuance.

Add deterministic tests simulating:

- Provider accepts issuance but the response is lost.
- Timeout after the request may have reached the provider.
- Connection termination during response handling.
- Process crash after provider acceptance but before local confirmation.
- Reconciliation confirms success.
- Reconciliation confirms failure.
- Reconciliation cannot determine the outcome.
- Duplicate resumption of an UNKNOWN effect.
- Provider idempotency-key behavior.

The acceptance invariant is:

**An ambiguous external outcome must never be recorded as definitely FAILED and blindly retried.**

Do not modify frozen Kernel contracts or introduce a new effect journal. Use existing K5–K8 behavior. If the required semantics genuinely cannot be expressed through the frozen public API, stop that specific work and report the structural incompatibility for Owner decision.

Correct all misleading exactly-once claims. Distinguish exactly-once logical execution and idempotency from external provider guarantees.

## 4. Resolve M4 — production persistence and genuine recovery (MAJOR)

Audit all production wiring for memory-backed approval, evidence, workflow, and related state.

- Remove `approvals.NewMemory` and `evidence.NewMemory` from production paths.
- Provide durable PostgreSQL-backed implementations or adapters using the existing approved persistence contracts.
- Use the Miniapp-owned Neon database.
- Preserve K4/K8 authority. Do not create a parallel audit or effect-receipt system.
- Keep memory implementations for hermetic tests only.
- Make database initialization and migrations safe, ordered, repeatable, and compatible with fresh bootstrap.
- Ensure evidence remains available after process replacement.

Replace `TestRecoveryAcrossRuntimes` if it currently reuses the same memory stores.

The new recovery proof must construct independent application/runtime instances, close the first database connections, and recover state through a fresh connection and independently constructed stores.

Prove:
- Approval state survives restart.
- Evidence survives restart.
- Durable signals survive restart.
- UNKNOWN effect state survives restart.
- No duplicate issuance occurs.
- A workflow cannot remain permanently stuck because an in-memory record disappeared.

Add migration and Neon integration coverage.

Do not resolve this finding by silently changing the v0.1.0 product promise to a single-process demo.

## 5. Resolve M1 — actual handoff independence (MAJOR)

The current independence battery is insufficiently executed, and relative `replace` directives into `../../../t1` and `../../../kernel` make the claimed handoff dependent on the original checkout.

Fix the handoff contract.

1. Inspect the current module topology and actual release packaging.
2. Establish a reproducible standalone dependency strategy for T1 and Kernel.
3. Prefer a vendored release artifact for v0.1.0 if it is the smallest reliable solution; otherwise use immutable, versioned modules only when publication and resolution are demonstrably available.
4. Do not make public publication or remote tags an assumed prerequisite without Owner authorization.
5. Preserve development ergonomics without requiring local sibling directories in the delivered artifact.
6. Ensure dependency provenance and licensing remain intact.
7. Build from an exported application directory outside the original Studio checkout.
8. Run the application with Studio unavailable.
9. Verify its own Neon configuration and credentials are sufficient for business execution.
10. Prove provider-adapter replacement.

Run the actual `task mompop:indep:probe`, inspect every probe assertion, and retain its result artifacts.

The proof must establish more than absence of Studio imports. It must establish operational independence after handoff.

Do not report independence as proven until the external-directory build and runtime probes have genuinely passed.

## 6. Resolve M2 — truthful release-gate exit status (MAJOR)

Fix `scripts/release/gates.sh` and its Taskfile/CI integration.

Every required gate must contribute to the final exit status.

Requirements:

- Preserve complete per-gate PASS/FAIL output.
- Continue reporting remaining gate outcomes where practical.
- Accumulate gate failures.
- Exit nonzero if any required gate fails.
- Preserve accurate skipped/blocked reporting.
- Never return zero merely because the script reached its final summary.

Add a regression test using an isolated fake failing gate. Prove that:
- A failed gate produces a nonzero umbrella exit status.
- Multiple failures are all reported.
- All-green gates return zero.
- Missing commands and execution errors are not mistaken for passes.
- CI observes the actual failing exit code.

Do not weaken or remove a gate to make the umbrella green.

The release umbrella must be a trustworthy automation boundary.

## 7. Resolve M3 — specbuild admission and allowlist violation (MAJOR)

The adversarial review established that `miniapps/mom_n_pop/specbuild/main.go` is a new offender, not part of the two baseline violations.

Follow the existing acceptance-remediation plan §2 and actual policy ownership.

- Reproduce and record the exact clean-baseline offender set.
- Reproduce the current offender set.
- Establish why specbuild imports the affected Studio package.
- Determine whether the dependency is architecturally legitimate.
- If legitimate, introduce the narrowest explicitly justified allowlist entry through the required acceptance process.
- If not legitimate, remove or refactor the dependency.
- Preserve build-closure semantics and prevent test-only modules from becoming production allowlist requirements.
- Add regression tests proving that the corrected rule detects real violations and permits only justified dependencies.

Update the baseline and policy evidence honestly. Never relabel a new violation as pre-existing.

## 8. Resolve the four MINOR findings

### m1 — Approver eligibility and authorization

The approval mechanism currently checks authentication but lacks a complete approver-eligibility rule.

Define an explicit Miniapp-local approval policy for the estimator:

- Identify who may approve.
- Define whether the proposal creator may approve their own proposal.
- Enforce role/authority and tenant boundaries at the approval operation.
- Fail closed where approval authorization is missing.
- Make the policy testable through the existing T1 `approvals` and `policy` contracts.

Use separation of duties as the safe default for the reference application: a requester cannot approve their own proposal unless an explicit application policy authorizes that exception.

Do not hardcode Mom-n-Pop eligibility rules into generic T1 mechanics.

Test authorized, unauthorized, self-approval, cross-tenant, and duplicate approval paths.

### m2 — Documentation accuracy

Update `docs/v0.1/gates.md`, release notes, and README as needed.

Do not claim:
- Independence proven before the actual independence battery passes.
- Persistent recovery when production wiring is memory-only.
- UNKNOWN reconciliation before the complete path exists.
- All gates green when any required gate is blocked or failed.

After implementation, make documentation reflect observed results and actual limitations.

### m3 — PTY flake under parallel load

Investigate the root cause of the `TestPrefixSimulation` parallel-load flake.

Prefer correcting shared state, temporary-file, environment, or process coordination over hiding the failure.

If serial execution is an unavoidable and justified limitation, encode it explicitly in the relevant test/gate contract and document why.

Add deterministic regression coverage where feasible. Do not rely on a successful isolated rerun as proof of reliability.

### m4 — Approval expiration semantics

Inspect the currently unreachable expiration path and the absence of configured TTL.

Choose one explicit v0.1.0 contract:

- Implement configured, durable expiration semantics with deterministic tests; or
- Explicitly define approvals as non-expiring in v0.1.0, remove misleading unreachable behavior, and document that limitation.

Never silently treat expired approvals as merely undecided.

## 9. T1 foundation audit and authorized improvements

The locked T1 catalogue is not permission to preserve inadequate implementations.

Audit every implemented T1 package and capability used by the Golden Path, including:

- `config`
- `identity`
- `policy`
- `evidence`
- `observe`
- `lifecycle`
- `resilience`
- `providerkit`
- `httpbound`
- `runlib`
- `evalkit`
- `webauth`
- `approvals`
- `river`
- `durable`

`minirun` remains the documented mapping to the frozen Kernel implementation, not a second implementation.

Evaluate each package for:

1. Correctness and failure semantics.
2. Domain-agnostic responsibility.
3. Narrow, stable Go API.
4. Dependency direction and absence of cycles.
5. Correct integration with K1–K8.
6. Tenant isolation and trusted context propagation.
7. Cancellation, deadline, and resource lifecycle behavior.
8. Durable persistence where restart survival is promised.
9. Race safety and concurrency semantics.
10. Observability and sensitive-data protection.
11. Conformance and fault-injection coverage.
12. Documentation and real Golden Path call sites.

Fix shortcomings within existing T1 packages where they are genuine reusable requirements.

Particular focus:

- `approvals`: durable storage contract, atomic decision/signal integration, authorization hooks, idempotent decisions.
- `evidence`: durable K4 integration; never substitute diagnostic telemetry for evidence or K8 receipts.
- `observe`: portable OpenTelemetry instrumentation, cross-boundary correlation, safe exporter failure, no PII/secret leakage.
- `providerkit`: distinguish definite failure from potentially completed external requests; provide a clear adapter contract for ambiguous outcomes.
- `identity`: reliable human/workload/principal/tenant/delegation propagation without duplicating Kernel authority.
- `config`: immutable validated startup configuration, environment-first production configuration and secret redaction.
- `lifecycle`: readiness, graceful termination, stop-claiming, bounded drain, telemetry flush and cleanup.
- `resilience`: resource protection without competing retry authority.
- `durable` and `river`: preserve D1 and existing ownership boundaries.
- `evalkit`: provide reusable deterministic crash, fault-injection and conformance support.

Every improvement must have a genuine cross-Miniapp justification and meaningful conformance tests.

### T1 scope control

The T1 catalogue remains locked.

- Improve existing package implementations, interfaces, contracts, and tests as necessary.
- Do not add `health`, `ministd`, or another package that duplicates an existing responsibility.
- Do not add a new T1 package merely to accommodate an implementation preference.
- Do not introduce a second authorization, workflow, retry, scheduler, effect, idempotency, or audit authority.
- If a genuinely essential missing responsibility cannot fit the locked catalogue without a structural compromise, document the minimal proposal and stop for explicit Owner authority before adding a package.

The goal is a stronger implementation of the existing T1 architecture, not catalogue expansion.

## 10. Reconcile all prior residuals and release exceptions

Review previous prompt76 and prompt77 residuals, including the separately tracked store-guard failures and acceptance-remediation plan §2.

Do not automatically inherit an old exception.

For every unresolved item:
- Verify that it still exists.
- Identify its actual scope and cause.
- Determine whether it affects v0.1.0 correctness, security, data integrity, or tenant isolation.
- Fix it if within the authorized T1/Studio/application scope.
- If it requires changing frozen Kernel contracts or another Owner-controlled authority, stop and explain the blocker.
- Record an explicit disposition and promotion condition for genuinely nonblocking future work.

A pre-existing bug is not automatically safe to release.

## 11. Implementation and testing discipline

Follow red-then-green development:

1. Reproduce the actual defect using a deterministic test.
2. Record the RED result.
3. Implement the root-cause correction.
4. Prove the same regression test GREEN.
5. Run relevant package suites.
6. Run broader gates after dependencies converge.
7. Preserve reproducible evidence.

Avoid sleep-based race synchronization. Prefer fake clocks, channels, barriers, transaction injection, controlled provider responses, and deterministic fault seams.

Use the actual repository Taskfiles and commands. Do not invent test targets.

At minimum, verify the applicable:
- Root and estimator builds.
- T1 package tests and conformance.
- Race suites.
- Kernel compatibility/conformance without changing Kernel contracts.
- `task policy:check`.
- Admission and boundary checks.
- Release-gate umbrella, including failure-injection test.
- Golden Path Classes A–D.
- Approval restart and signal-recovery tests.
- UNKNOWN effect reconciliation tests.
- CI parity.
- Migration fresh-bootstrap and repeatability.
- Independent exported-artifact build and runtime probe.

Use Neon under the approved technology policy. No Docker/local PostgreSQL fallback where prohibited.

## 12. Owner-terminal work and zero-CLI principle

Complete all agent-side work first.

Execute available authorized checks and prepare the live legs:

- Neon integration.
- Miniapp Neon and loopback independence probe.
- T1/MCP live legs.
- CI dry-run.
- Release-branch migrations.

Use existing credentials and integrations safely. Do not expose DSNs or secrets in evidence.

Where credentials or Owner authority are genuinely unavailable:
- Mark the exact leg BLOCKED or NOT RUN.
- Finish all work that does not depend on it.
- Provide one consolidated Owner action with a no-CLI alternative where possible.
- Never request a sequence of manual exports or commands.
- Never claim unavailable live checks passed.

Do not create projects, publish modules, push tags, deploy, or alter Owner-controlled credentials without the necessary authority.

## 13. Frozen boundaries

These constraints are mandatory:

- No Kernel K1–K8 contract or primitive changes.
- No `w1pilot/` modifications.
- No framework fork or new execution authority.
- No new scheduler or generic workflow engine.
- Preserve D1: River delivery, minirun/K5–K8 execution safety, PostgreSQL-native Class D.
- Preserve Neon-only/PostgreSQL-only approved infrastructure.
- Preserve `sslmode=verify-full`.
- No required AI dependencies for the Golden Path.
- No mandatory frontend framework.
- No Studio runtime dependency after Miniapp handoff.
- Preserve the locked T1 catalogue and change-control rules.

If a genuine defect cannot be corrected without crossing one of these boundaries, do not bypass the boundary. Stop that specific change and explain the structural incompatibility.

## 14. Evidence, tracker, and documentation

Update the existing implementation tracker and evidence structure. Do not create duplicate sources of truth.

For every finding record:

- Original finding ID.
- Root cause.
- Files/packages changed.
- Regression test.
- RED evidence.
- GREEN evidence.
- Broader gate evidence.
- Remaining limitations.
- Final disposition.

Use PASS, FAIL, BLOCKED, and NOT RUN accurately.

Update:
- `plans/prompt77/` implementation tracking.
- `plans/evidence/v0-impl/` with versioned remediation evidence.
- Golden Path documentation.
- Approval and UNKNOWN reconciliation documentation.
- `docs/v0.1/gates.md`.
- Release notes and README where claims have changed.
- Relevant T1 package contract documentation.

The report must never say a capability is proven when only a static inspection or skipped test supports it.

## 15. Definition of done

The remediation is complete only when:

1. B1 is closed: approval decisions and durable signals cannot become permanently inconsistent.
2. B2 is closed: ambiguous provider outcomes are UNKNOWN and safely reconcilable; no blind resubmission.
3. Production approvals and evidence survive genuine process replacement.
4. The independence battery passes from an exported artifact without local sibling-module dependencies.
5. Release-gate automation exits nonzero whenever a required gate fails.
6. The specbuild violation has a truthful, policy-compliant disposition.
7. All four MINOR findings have explicit, tested dispositions.
8. T1 package shortcomings discovered in scope have been corrected and conformance-tested.
9. Classes A–D remain functional and converge on canonical operations.
10. AI-disabled execution remains proven.
11. No unresolved release-critical defect is hidden in a prior exception.
12. Mandatory gates and available live legs have passed.
13. All frozen-boundary checks pass.
14. Documentation reflects actual capabilities and limitations.
15. Remaining Owner-terminal work is presented as one consolidated, precisely scoped action.

## 16. Completion report

Deliver one consolidated implementation report containing:

- Findings table: B1, B2, M1–M4, m1–m4, and additional verified T1 findings.
- Root cause and correction for every finding.
- Files and packages changed.
- RED/GREEN regression evidence.
- T1 package audit and conformance results.
- Approval persistence and restart-recovery proof.
- UNKNOWN/reconciliation proof.
- Independence probe result and artifact.
- Release-gate failure-injection result.
- Exact admission baseline diff.
- Gate and Neon/live verification matrix.
- Frozen-boundary audit.
- Remaining Owner actions, if any.
- Final verdict: GO, CONDITIONAL GO, or NEEDS-REWORK.

No commit, tag, push, or deployment without separate Owner authorization.

**Autonomous execution is authorized within this mandate.** Do not wait for routine confirmation. Stop only for genuine structural incompatibility with a frozen authority, S0 correctness/security risk requiring Owner authority, or unavailable Owner credentials after completing all agent-side work.

The governing principle remains:

**The framework defines how applications execute. T1 supplies reusable application mechanics. The Kernel guarantees safety. The Miniapp owns business meaning. Studio creates and delivers the software.**