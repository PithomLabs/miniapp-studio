# Prompt 13 — Adversarial Closeout Review: G3B, G4, W4 Evidence and Release-Gate Integrity

## Role

Act as an independent principal engineer conducting a hostile, evidence-driven code review of the Miniapp Studio v2.2 closeout.

Repository: `PithomLabs/miniapp-studio`  
Branch: `vision-v2.2`  
Expected reviewed commit: `b716a31`  
Expected parent: `164d962`

This is a scoped adversarial review, not an implementation task.

Your job is to determine whether the Prompt12 closeout claims are technically justified, whether the new release gates enforce their advertised guarantees, and whether the evidence is sufficient to accept the work.

Do not assume the implementation is correct because tests are green or the closeout report says PASS.

## 1. Scope

Review the exact changes introduced by `b716a31` and the G3B/G4 implementation in its ancestry.

Inspect the relevant files, discovering exact paths from the commit diff rather than assuming filenames:

- Hermetic gate wrapper and skip classifier.
- Generated skip allowlist and its generation procedure.
- Release Taskfile targets and gate scripts.
- CI parity checker.
- GitHub Actions workflow changes.
- Database test runner and its enforced package set.
- `AGENTS_TODO.md` test-command contract.
- `plans/vision/todo.md`.
- `plans/evidence/vision/p12-closeout-v1.md`.
- G3B/G4 verification evidence and clean-checkout transcripts.
- W4 evidence report and all six referenced bundles.

Review W4 implementation only to the extent needed to verify migration, evidence, and closeout claims. Do not reopen settled W4 design or unrelated architecture.

## 2. G3B — Hermetic gate adversarial review

Determine whether `scripts/ci/hermetic-gate.sh` and its skip classifier actually enforce an exact, fail-closed skip contract.

Attack these guarantees:

**A. Both-direction allowlist integrity**
- Every observed skip must match exactly one approved classification.
- Every allowlist entry must still correspond to an observed skip.
- New, removed, renamed, duplicated, or reclassified tests must be detected.
- Whole-package skips must not conceal individual test outcomes.
- Malformed, incomplete, truncated, or unexpected `go test -json` output must fail closed.
- Test failures, build failures, panics, and package errors must never be mistaken for permitted skips.

**B. Classification integrity**
- Verify every allowlist entry has a defensible reason.
- Confirm reason classification is not based on fragile substring matching that could misclassify unrelated failures.
- Verify duplicate test names across packages cannot collide.
- Verify package-level and test-level skip accounting is accurate.
- Check whether a new skip can inherit an existing allowance accidentally.

**C. Database isolation**
Challenge the strongest claim: hermetic tests cannot touch a real database.

Trace every database connection path and relevant environment variable, including test database, DBOS, Neon, application configuration, fallback DSNs, and package-specific overrides.

Determine whether forcing an unreachable `TEST_DATABASE_URL` is sufficient under arbitrary caller environment state.

Check:
- Whether other DSN variables survive.
- Whether configuration falls back to a real endpoint.
- Whether a test can bypass the standard testdb helper.
- Whether tests can make external network connections.
- Whether the CI service URL or credentials can leak into the hermetic process.

Do not accept the word "hermetic" merely because one environment variable is overridden. Identify the actual isolation guarantee and its limits.

**D. Reproducibility**
Verify the skip census was generated under the documented CI-equivalent conditions and that the generation procedure is reproducible. Assess whether the pinned service image, URL-set behavior, binding absence, and allowlist match the actual workflow.

## 3. G4 — Release gate separation

Review the separation between:

- `release:gates:hermetic`
- `release:gates:db`

Verify:

1. The hermetic umbrella delegates to the exact hermetic wrapper.
2. The DB umbrella runs the complete approved DB package set.
3. The package set covers every relevant DB-backed package and does not omit test-bearing modules.
4. A required DB suite cannot silently skip because its binding, endpoint, or test environment is missing.
5. The DB gate reports passes, failures, skips, endpoint identity, and exit status accurately.
6. The CI release job invokes the hermetic gate only.
7. The CI parity script mechanically prevents the DB lane from being invoked by CI.
8. The retired `release:gates` name has no live references that could preserve ambiguous semantics.
9. A hermetic PASS cannot be represented as complete release acceptance.

Examine whether 1151/0/22 really represents 1,151 passes, zero failures, and 22 permissible skips, with no hidden DB-binding skips.

Assess whether the 22 skips are correctly classified and whether any conceal a required database test.

Do not recommend adding Docker database provisioning to GitHub Actions. The T1 notice and Fly-native CI direction under T2/ADR-007 remain binding.

## 4. Evidence integrity and provenance

Independently inspect `plans/evidence/vision/p12-closeout-v1.md` and its referenced artifacts.

Verify the reported clean-checkout results:

- Hermetic: 12/12 legs, exit 0.
- Skip classifier: 436 allowed, zero unclassified, zero stale.
- CI parity: PASS.
- Local PG18 DB gate: 1151/0/22, exit 0, 20 packages.
- W4 corpus: five runs, each 31/0/0.
- W4 full store: 108/0/4.

For each proof bundle:
- Re-tally terminal events in the JSONL transcript.
- Compare pass/fail/skip counts with `proof.json`.
- Check endpoint, PostgreSQL version, command, timestamp, exit code, and commit identity.
- Identify missing artifacts, inconsistent counts, or unsupported claims.

Verify that W4's historical evidence retains its actual provenance: `d8dc089`, dirty worktree, and shared source fingerprint. It must not be represented as clean-checkout evidence.

Assess the clean-checkout comparison and the attribution of the earlier dirty-tree failure to peer-owned `devseedui.go` and in-flight `intake_submit` tests. Distinguish directly proven facts from explanations based on captured diffs or logs.

## 5. Tracker and owner-boundary audit

Check that `plans/vision/todo.md` accurately distinguishes:

- Implementation complete.
- Evidence verified.
- Local DB proof.
- Hosted CI proof.
- Owner action required.
- NOT RUN / UNVERIFIED / BLOCKED.

Check these owner-held items without attempting to execute them:

- OD-2 credential exposure acceptance or decline.
- OD-5 Fly live proof.
- Shared-Neon migration 000062 verification and the required 000064/000065 sequence.
- W9 audit continuity policy decision.
- W10 deployment dependency gates.
- Fly-native hosted CI prerequisites under ADR-007/010/011.

No agent may infer owner approval, use owner credentials, or perform production mutations.

## 6. Adversarial test strategy

Use static inspection, existing tests, targeted read-only test execution, transcript analysis, and isolated temporary fixtures where useful.

At minimum, attempt to identify counterexamples for:

- An unexpected skip.
- A stale allowlist entry.
- A duplicate test identity.
- A malformed JSON event stream.
- A package that exits successfully while required DB tests skip.
- An alternate database DSN bypassing `TEST_DATABASE_URL`.
- An omitted DB-backed package.
- A CI workflow change that bypasses the parity assertion.
- A hermetic PASS being mistaken for DB acceptance.

Do not modify tracked source, workflow, Taskfiles, plans, evidence, or tracker files while testing. Do not repair issues during the review.

Temporary files and fixtures must remain outside the repository or be removed before finishing.

## 7. Findings and severity

Every finding must include:

- Severity: BLOCKER, HIGH, MEDIUM, or LOW.
- Exact file and line reference.
- Concrete failure scenario or counterexample.
- The guarantee violated.
- Reproduction evidence or a precise proof.
- Whether the finding invalidates an existing PASS claim.
- Minimum corrective action.

Prioritize structural correctness and release-integrity issues. Do not manufacture findings from stylistic preferences or reopen settled decisions without contradictory evidence.

In particular, distinguish:
- A defect in the gate implementation.
- A missing test or proof.
- An honestly unexecuted owner/hosted gate.
- A documentation or tracker inconsistency.

## 8. Deliverables

Create one review report:

`plans/evidence/vision/p13-adversarial-closeout-review-v1.md`

Include:

1. Reviewed commit and parent.
2. Exact scope and files inspected.
3. Verdict: **APPROVE**, **APPROVE WITH CONDITIONS**, or **NEEDS REWORK**.
4. Findings table with severity and file/line.
5. Detailed evidence for every BLOCKER and HIGH.
6. Verification matrix for G3B, G4, W4 evidence, and tracker accuracy.
7. Claims that remain unverified or owner-gated.
8. Minimum remediation plan, ordered by structural importance.

Do not modify code, workflows, Taskfiles, existing evidence, or the canonical tracker. Do not commit, push, create branches, or alter owner/peer work. The review report is the only permitted repository artifact; leave it uncommitted.

## 9. Decision standard

The question is not whether the gates passed once. It is whether they enforce the invariants they claim to enforce.

A successful review must establish that:
- Hermetic execution cannot accidentally use a real DB binding.
- Skip classification is exact and cannot silently rot.
- Required DB tests cannot pass through silent skipping.
- CI and local release gates cannot confuse hermetic proof with DB proof.
- Evidence supports every claimed result and retains honest provenance.
- Owner-only and hosted gates remain visibly open until independently proven.

Escalate only genuine structural blockers or material evidence-integrity failures. Do not recommend broad redesign, additional infrastructure, or endless review cycles.