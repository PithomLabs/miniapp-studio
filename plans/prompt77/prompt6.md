# Prompt — Scoped Adversarial Review of Prompt5 SB1/SB2 Remediation

## Mission

Conduct an independent, hostile, read-only code review of the completed Prompt5 remediation (S0–S6).

The reported outcome is:

**FIXED — LOCAL DOCKER GREEN.**

The two defects identified by the previous adversarial review have reportedly been corrected:

- SB1 [BLOCKER]: serving process exited 0 immediately because River's non-blocking `Client.Start` was treated as a blocking lifetime operation.
- SB2 [MAJOR]: the independence probe emitted malformed JSON because Bash `%q` was incorrectly used as a JSON encoder.

The local Docker-first verification reportedly passes. Neon is unlocked, but the release remains BLOCKED pending the owner-terminal S5 sequence.

Your responsibility is to independently establish whether:

1. SB1 and SB2 are genuinely fixed at their root causes.
2. Their regression tests prove the relevant guarantees.
3. The Docker-first evidence is authentic, complete and reproducible.
4. The changes have not weakened or disturbed previously verified architecture and release boundaries.
5. No new structural blocker remains before S5.

Do not trust summaries or green checkboxes. Inspect actual code, diffs, tests, generated artifacts and execution evidence.

This is a review only. Do not implement fixes.

## 1. Review authority and source material

Read:

- `plans/prompt77/adv_review_v0.1.0.md` — original SB1/SB2 findings.
- `plans/prompt77/todo.md` — canonical tracker, including S0–S6.
- `plans/evidence/v0-impl/sb-s0-v1.log`
- `plans/evidence/v0-impl/sb-s1-v1.log`
- `plans/evidence/v0-impl/sb-s2-v1.log`
- `plans/evidence/v0-impl/sb-docker-v1.log`
- `plans/evidence/v0-impl/sb-fix-v1.md`
- The actual code, test files, scripts, Taskfiles and pinned dependency source referenced by those records.

Also inspect the previous review and Prompt3 remediation evidence only where necessary to establish that the new changes have not regressed previously verified behavior.

The canonical tracker is the source of execution status. Evidence files are the source of proof. Current implementation is the source of truth.

Do not create another tracker or rewrite historical reviews.

## 2. Preserve the repository

Before reviewing, record:

- Current HEAD and branch.
- Full staged, unstaged and untracked worktree state.
- The exact diff since the relevant baseline, identifying concurrent changes.
- The seven reported SB1/SB2 implementation paths.
- Existing test and evidence artifacts.

Do not assume HEAD remains `9278e64`, or that the worktree is clean.

Preserve all existing user and concurrent-agent modifications. Do not reset, clean, stash, overwrite, delete or revert anything.

Do not modify:

- Application code.
- Tests.
- Migrations.
- Taskfiles or CI.
- Release documentation.
- The canonical tracker.
- Existing remediation and review evidence.

You may create a separate review report and sanitized review transcripts under `plans/evidence/v0-impl/`.

No commits, tags, pushes or deployments.

## 3. SB1 — serve lifecycle: BLOCKER remediation

Reported correction:

- River `Start` is handled synchronously.
- Listener binding happens before announcing service readiness.
- New `httpbound` `Serve`, `ServeTLS` and `Shutdown` mechanisms are used.
- The application drains correctly on both server and cancellation exits.
- Seven serve tests reportedly passed RED→GREEN.
- Race-enabled verification is reportedly clean.

### Adversarial investigation

Independently inspect:

1. The complete production `serve` execution path.
2. The pinned River version and exact `Client.Start`/`Stop` semantics.
3. HTTP listener creation and binding.
4. HTTP and TLS server startup.
5. Worker startup and readiness.
6. Main process lifetime and error propagation.
7. Cancellation and signal handling.
8. Graceful server shutdown.
9. River worker draining and shutdown.
10. Resource cleanup and goroutine lifetime.

### Attack scenarios

Determine whether the implementation remains correct under:

- River starts successfully but returns immediately.
- River startup returns an error.
- HTTP port is already occupied.
- Listener binding fails.
- TLS configuration or certificate setup fails.
- Server fails immediately after readiness.
- Server fails after serving requests.
- Context cancellation during startup.
- Context cancellation after the server becomes live.
- Concurrent server failure and cancellation.
- River worker failure during serving.
- Shutdown while requests or worker jobs are active.
- Repeated startup/shutdown where supported.
- Cleanup failures.

Verify that no race, deadlock, goroutine leak, lost error or false-success exit remains.

### Required proof

Independently assess whether the seven RED→GREEN tests establish real behavior.

At minimum, verify that tests prove:

- The actual serving process remains alive after River `Start` returns.
- The listener is bound.
- A real HTTP request succeeds.
- The process does not exit 0 immediately.
- An occupied port produces an honest startup failure.
- Graceful shutdown terminates within a bounded deadline.
- Relevant `httpbound` and serve tests pass under `-race`.

A mocked lifecycle test is not sufficient to prove actual process liveness.

Do not accept a log line, a nil return value or an exit code as a substitute for real listener and HTTP evidence.

Check that the new `httpbound` methods reuse the existing T1 contract appropriately and do not introduce a second lifecycle authority or catalogue expansion.

## 4. SB2 — machine-readable evidence serialization

Reported correction:

- The original `%q` misuse was removed.
- Evidence emission uses a Python 3 JSON encoder.
- Counts are derived from actual check results.
- Publication is atomic.
- Relative source-path handling was corrected.
- Emit-failure handling was hardened.
- Parser regression tests reportedly pass.

### Adversarial investigation

Inspect the full probe and evidence-generation path, including:

- Every JSON output branch.
- Every `%q` or manual JSON construction site.
- Python 3 invocation and dependency assumptions.
- Relative source-path handling.
- Count derivation.
- Atomic publication.
- Temporary-file handling and permissions.
- Partial-run behavior.
- Failure and exit-status propagation.
- Downstream evidence consumers.

Do not assume that fixing the original `%q` line fixed all serialization paths.

### Attack scenarios

Test or inspect behavior with:

- Ordinary alphanumeric timestamps and identifiers.
- Empty strings.
- Paths with spaces.
- Quotes and backslashes.
- Newlines and control characters.
- Unicode.
- Failed checks.
- Partially completed probes.
- Missing optional values.
- Invalid or missing source paths.
- JSON encoder process failure.
- File write or rename failure.
- Stale pre-existing evidence files.

### Required proof

Independently parse the actual emitted evidence artifact with a JSON parser.

Check:

- JSON syntax and schema.
- Correct JSON types.
- Counts equal the actual executed results.
- No false PASS values.
- Failure evidence is valid JSON.
- Partial runs cannot look complete.
- An emission failure cannot leave a stale artifact appearing to be fresh successful evidence.
- The probe's exit code agrees with the actual result.
- Python 3 availability is an explicit, honestly checked runtime prerequisite.

The test must validate the real artifact, not only a separately tested serializer function.

## 5. Docker-first verification and Neon unlock decision

This is a critical part of the review.

The standing order is:

**All feasible local PostgreSQL testing must pass against Docker Postgres before Neon is touched.**

Prompt5 reports the following evidence:

| Verification | Reported result |
|---|---|
| Estimator | 66/66 PASS, zero skips, PG16.16 and PG18.7 |
| Kernel pgstore | Race-enabled suites green on both versions |
| Release umbrella | 12/12, exit 0 |
| T1 catalogue | 15/15 |
| Standalone export | 10/10 |
| Full Docker independence probe | 13/13 |
| Evidence JSON | Independently parsed |
| Neon | Not touched |

### Independent review requirements

Verify these results against the actual transcripts and artifacts.

For database-backed tests:

- Confirm the actual server versions.
- Confirm disposable test databases were used.
- Verify the test connection targets through safe metadata.
- Ensure Neon was not accessed.
- Ensure secrets and DSNs are absent from review logs.
- Verify that expected tests actually ran and were not silently skipped.

For the independence probe:

- Verify all 13 checks are represented by actual executed evidence.
- Confirm serve-dependent checks now exercise the corrected production serving path.
- Independently parse the resulting JSON.
- Verify pass/fail counts and exit status.
- Check that the exported application is exercised outside the Studio checkout.
- Ensure the probe does not accidentally rely on source-tree files.

For the release umbrella:

- Inspect the actual gate composition.
- Confirm exit status reflects individual failures.
- Verify that the umbrella's reported success does not conceal skipped or unexecuted checks.

### T1-live skips

The tracker reports T1-live legs skip honestly because they are Neon-only under the frozen contract and are covered by R3-NEON.

Verify that these skips are genuinely explicit and correctly classified. Do not demand that Neon-only tests be falsely run against Docker.

However, confirm that no Docker-feasible PostgreSQL test has been mislabeled as Neon-only to bypass the local gate.

### Neon boundary

**Do not run S5. Do not connect to Neon.**

The reviewer must not:

- Resolve or test a Neon DSN.
- Create a Neon branch.
- Run Neon SQL.
- Apply migrations.
- Execute R3-NEON, R4-PROBE or R10-LIVE.
- Perform any remote mutation.

The purpose of this review is to determine whether the reported Docker-first evidence legitimately unlocks the existing owner-terminal S5 sequence.

If any required Docker-backed test fails, has an unexplained skip, targets the wrong database or lacks adequate evidence, the Neon gate must be considered NOT SATISFIED.

## 6. Scope and non-regression verification

The report claims changes were confined to seven SB1/SB2 paths, with previously verified areas untouched.

Independently inspect the complete diff.

Verify:

- Exactly the intended SB1/SB2 implementation and test files changed.
- No unrelated application changes were introduced.
- No changes were made to frozen Kernel contracts.
- No T1 catalogue expansion occurred.
- No changes were made to `w1pilot/`.
- No production database boundary or TLS requirement was weakened.
- No Prompt3 remediation work was accidentally reverted.
- B1/B2/M2/M3/M4 and m1–m4 changes remain intact.
- Existing release evidence is preserved.
- No API redesign or new execution authority was introduced.

Do not reopen previously verified findings without a concrete regression or structural dependency.

### Reported non-recursive formatting gate residual

Prompt5 records one intentional residual: the umbrella formatting gate is non-recursive and was left out of scope.

Independently assess:

1. What exactly does the current formatting gate inspect?
2. Which relevant Go packages or directories might it omit?
3. Does the omission undermine the claim that the release umbrella provides complete formatting verification?
4. Is it a genuine release-integrity blocker, or a bounded accepted limitation?
5. Can its impact be established from the current repository without broadening the review?

Do not fix or expand the formatting gate during this review.

If it is a genuine structural release blocker, report it. If it is not, explain precisely why the remaining limitation does not invalidate this review's verdict.

## 7. Review evidence

Create:

`plans/evidence/v0-impl/sb-adv-review-v1.md`

Store sanitized transcripts and any parser/reproduction artifacts alongside it.

The report must contain:

1. Review scope and evidence inspected.
2. Initial HEAD, branch and worktree state.
3. Actual SB1 diff and lifecycle analysis.
4. SB1 test assessment and independently reproduced liveness result.
5. Actual SB2 diff and serialization analysis.
6. SB2 parser/schema assessment and independently parsed output.
7. Docker PG16.16 and PG18.7 verification assessment.
8. Release-gate, export and independence-probe evidence assessment.
9. Confirmation that Neon was not accessed.
10. Seven-path scope and non-regression assessment.
11. Formatting-gate residual severity and disposition.
12. Concrete findings with file/line references.
13. Final verdict and rationale.
14. Exact owner-terminal next action.

Preserve the existing `adv_review_v0.1.0.md` and `sb-fix-v1.md` as historical records. Do not rewrite them.

Do not update the canonical tracker or mark S5 complete.

## 8. Severity discipline

Report only demonstrable issues.

- **BLOCKER:** serving, durability, security, authorization, recovery or release evidence is fundamentally unreliable.
- **MAJOR:** a material correctness or conformance guarantee is violated.
- **MINOR:** a bounded issue that does not invalidate the release or owner-verification gate.
- **OBSERVATION:** improvement opportunity without a demonstrated defect.

For every finding provide:

- Exact file and line.
- Violated invariant.
- Concrete failure scenario.
- Reproduction evidence.
- Release impact.
- Smallest root-cause correction.

Do not produce cosmetic or speculative findings. Do not manufacture findings simply to appear adversarial.

## 9. Verdict

Return exactly one verdict:

**APPROVE — READY FOR S5**

No structural blockers remain in the scoped review. SB1 and SB2 are genuinely fixed, the Docker-first evidence is credible and complete, and the owner-terminal S5 sequence may proceed.

This does not mean release GO. It only approves proceeding to S5.

**NEEDS-REWORK**

A concrete remediable structural issue or material evidence gap remains. Neon stays locked until the issue is corrected and reviewed.

**REJECT**

A frozen architectural, security, execution or release-integrity guarantee is violated, or the remediation cannot support the claimed release.

Do not promote the official release verdict to GO under any circumstances in this review.

## 10. Review discipline

This is a scoped review, not another opportunity to restart the entire architecture review.

- No code changes.
- No fixes.
- No new API design.
- No unrelated refactoring.
- No full re-review of already closed Prompt3 findings unless a concrete regression is found.
- No Neon interaction.
- No commit, tag, push or deploy.
- No alteration of prior evidence or historical findings.

Concentrate on structural correctness, actual runtime behavior and trustworthy proof.

**The decisive question is whether the current application really serves, whether its evidence is trustworthy, and whether every required local Docker test has genuinely passed before Neon is unlocked.**

Finish with the verdict, structural findings if any, Docker-first gate assessment and exact next owner action.