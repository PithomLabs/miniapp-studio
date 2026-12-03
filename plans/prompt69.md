# Prompt — Adversarial Code Review: WU-FS1A Fly Secrets Sync and Activation Separation

## Role

Act as an independent principal Go engineer and application-security reviewer. Review the actual WU-FS1A implementation adversarially against its approved design and security invariants.

You are the reviewer, not the implementer. Do not modify source code, tests, Taskfiles, migrations, credentials, Fly resources, or existing evidence.

Your job is to establish whether WU-FS1A is genuinely correct, secure, and ready for its outstanding owner-terminal acceptance test—not merely whether its reported tests pass.

## 1. Scope and boundaries

Review only:

- `dev secrets-sync`
- `dev secrets-activate`
- Their Taskfile targets.
- Supporting registry, dotenv, Fly CLI execution, receipt, redaction, validation, and helper code directly involved in these two commands.
- WU-FS1A tests and evidence.
- The approved baseline `plans/fly-secrets-sync-plan-v3.md`.

Explicitly exclude implementation review of WU-FS1B and WU-FS2. Do not start either work unit, modify their interfaces, or expand this review into a general Fly deployment review.

The central invariant is:

**Staging secrets and activating staged secrets are two independent operations with separate authorization boundaries, command paths, and receipts.**

## 2. Establish actual repository truth first

At review start:

1. Record repository path, branch, exact HEAD SHA, Go version, Taskfile version, and worktree status.
2. Preserve every pre-existing modification and untracked file.
3. Identify the exact WU-FS1A implementation changes relative to their actual base.
4. Inspect the complete implementations, not only diffs or test summaries.
5. Read the actual test bodies and relevant evidence reports/runbooks.
6. Verify that the WU-FS1A implementation does not depend on unfinished FS1B/FS2 code.

Do not assume `b06bf98` is still HEAD. Reconcile the current repository state before reviewing.

If the intended implementation diff cannot be identified confidently, report the limitation rather than guessing.

## 3. Critical invariant A — activation separation

This is the highest-priority part of the review.

Prove from source and adversarial tests that:

### `dev secrets-sync`

- Default invocation is read-only: it plans, checks drift, and displays names/statuses only.
- `--apply` performs only staged Fly secret import.
- It never calls `fly secrets deploy`, `fly deploy`, Machine update, Machine start, or another activation mechanism.
- The removed `--apply-now` flag is rejected by argument parsing.
- Rejected `--apply-now` invocation causes zero Fly CLI mutations.
- No hidden helper, deferred callback, error-recovery path, or Taskfile wrapper can activate secrets.

Inspect all reachable call paths. A test checking only the top-level command is insufficient if another helper can perform activation.

### `dev secrets-activate`

- It is a distinct command with an independent authorization boundary.
- Its exact sequence is inspected and verified: names-only remote listing, validation, explicit deployment/activation, and independent activation receipt.
- It cannot accidentally invoke the sync/import path.
- It cannot activate an unintended App.
- The App identity is explicitly supplied and validated.
- The receipt path and existing receipt behavior cannot silently overwrite unrelated evidence.
- Failures are surfaced without exposing secret values.
- The command does not claim that plaintext values were verified.

Inspect whether the command has adequate confirmation semantics for an Owner-terminal live operation. A separate command name alone is not sufficient proof of independent authorization.

### Required adversarial probes

Verify or add to the review report existing-test coverage for:

1. `--apply-now` rejected before any subprocess mutation.
2. `--apply` never invokes deployment.
3. Dry-run never invokes import or deployment.
4. Activation never imports or changes secret values.
5. Wrong App or invalid receipt inputs are refused.
6. Failure before deployment does not produce a successful activation receipt.
7. Deployment failure does not produce a false success receipt.
8. Repeated invocation and partial failure do not create misleading evidence.

Do not create tests or alter code during this review. Identify any missing regression tests as findings.

## 4. Critical invariant B — registry and selection correctness

Independently verify the complete selection predicate:

- `Scope == deployment`
- `Sensitivity == secret` for App Secrets.
- Target environment is declared in `Variable.Environments`.
- Required values are present.
- Unknown, missing, conflicting, and extra inputs fail closed as specified.
- Tenant-scoped values are never selected for ambient Fly delivery.
- Non-secret configuration values are handled through the explicit `[env]` output contract, never silently treated as App Secrets.

Verify that `FlySecrets()` is not incorrectly treated as sufficient because it filters sensitivity only.

Check that each secret's declared consumers are surfaced in the shared-App fan-out warning. Ensure that the implementation does not imply Fly enforces those consumer restrictions.

Verify that `*_FILE` dotenv entries are cross-checked against the FS1B activation manifest and that absent or mismatched mounts cause a hard refusal.

Do not implement file-secret delivery. FS1B owns it.

## 5. Critical invariant C — value confidentiality

Trace secret values from secure dotenv loading to the Fly subprocess.

Verify:

- Dotenv input uses the existing secure file-opening and permission checks.
- Values travel to `fly secrets import` through stdin only.
- Secret values never appear in process arguments, shell command strings, stdout, stderr, returned errors, receipts, Taskfile output, or evidence.
- No temporary plaintext value files are created.
- No unnecessary environment-variable materialization occurs.
- Subprocess output is safely scrubbed before propagation.
- Error messages identify variable names and failure context without revealing values.
- Newline, carriage-return, empty-value, or malformed-value cases are refused where they could corrupt the stdin protocol.
- Receipts contain names and safe metadata only, use owner-only permissions, and do not contain plaintext or encoded secret material.

Pay special attention to command construction. Verify that no value can enter `exec.Command` arguments or shell interpolation indirectly.

Review redaction failure cases, including values echoed by a stub or failing subprocess.

## 6. Critical invariant D — drift and mutation safety

Verify that:

- Remote secret listing is names-only.
- Drift distinguishes managed, unmanaged, missing, and extra names correctly.
- Unmanaged remote secrets are reported but never silently deleted.
- The command does not pretend to verify remote plaintext values.
- `Rotation` metadata is interpreted as a policy class, not proof that a credential is stale or due for rotation.
- Staged apply does not trigger activation.
- Remote App identity is consistently bound to the intended target across listing, import, verification, and receipts.
- A failed or interrupted import cannot create a false successful receipt.

Inspect subprocess exit handling, context cancellation, standard-input closure, timeouts, partial writes, and output-size bounds.

## 7. Critical invariant E — receipt correctness

Review both receipt types independently.

**Staging receipt:**
- Clearly records staged/apply mode.
- Includes App identity, timestamp, managed names, and safe command outcome metadata.
- Does not claim that Machines were activated.
- Does not contain secret values.
- Is written atomically and securely, with mode `0600`.
- Does not overwrite unrelated receipts without an explicit policy.

**Activation receipt:**
- Has distinct activation semantics.
- Records names-only remote state and deployment outcome.
- Is written only after the required activation result is established.
- Does not reuse staging state as proof of activation.
- Does not claim values were read back or verified.

Test and inspect receipt failure behavior. An audit-record failure must not be silently reported as successful completion.

## 8. Taskfile and user workflow review

Inspect the actual Taskfile targets and command delegation.

The documented workflow is:

1. `task dev:secrets-sync` — dry-run.
2. `task dev:secrets-sync -- --apply` — staged import.
3. `task dev:secrets-activate` — separate Owner activation.

Verify exact syntax against Taskfile conventions.

Check that:

- The default Taskfile path does not accidentally apply or activate.
- CLI arguments cannot bypass the command-level safety rules.
- Task descriptions accurately describe whether a command mutates the Fly vault or activates Machines.
- Errors and logs remain value-free.

Do not assume Taskfile wrappers are safe merely because the underlying Go commands have tests.

## 9. Verification

Independently run safe local checks where possible:

- Targeted WU-FS1A tests with `-race`.
- Full `cmd/studio` package tests.
- `go vet`.
- `gofmt` check.
- Relevant Taskfile parsing/list checks.
- Existing redaction, command-argument, and receipt tests.

Use stub/fake flyctl for all automated tests.

Do not call real Fly APIs, apply secrets, deploy, restart Machines, provision resources, or use credentials.

Do not run `task mcp:t3` or any unrelated workflow.

Report all skipped checks and why they were skipped. Do not count a stub test as real Fly acceptance.

## 10. Owner-terminal live acceptance boundary

The actual live Fly proof is outstanding and must remain Owner-terminal.

Review `plans/evidence/fly-secrets/` and the current T3 runbook. Verify that its three-command workflow accurately matches the implementation:

1. Dry-run.
2. Staged apply.
3. Separate activation.

Check that the runbook has enough information for the Owner to verify:

- Correct App identity.
- Correct managed secret names.
- Successful staged import.
- No Machine activation during staging.
- Separate activation outcome.
- No secret values in terminal output or saved transcripts.

Do not execute any of these live operations yourself.

Explicitly distinguish:
- Source-level correctness.
- T1 automated test evidence.
- Real Fly live acceptance.

A green T1 suite does not close the live acceptance requirement.

## 11. Findings format and severity

Classify findings:

- **BLOCKER:** security violation, unauthorized activation, secret-value leak, wrong-App mutation, false success receipt, or broken staged/activation boundary.
- **HIGH:** material failure-path, drift, selection, or confidentiality gap that can cause incorrect production behavior.
- **MEDIUM:** missing regression coverage, weak diagnostics, or non-critical operational inconsistency.
- **LOW:** maintainability or documentation improvement.

Every finding must include:

1. Exact source file and function/line reference.
2. Reproducible scenario or concrete failure path.
3. Why the current implementation fails the invariant.
4. Smallest underlying fix—not a workaround.
5. Regression test required to prove the fix.

Do not manufacture findings merely to appear adversarial. Mark a requirement complete where source and tests prove it.

## 12. Required report

Create:

`plans/evidence/fly-secrets/fs1a-adversarial-review.md`

The report must contain:

1. Executive verdict: APPROVED, APPROVED WITH NON-BLOCKING FINDINGS, or BLOCKED.
2. Exact repository commit and worktree status.
3. Scope inspected and explicitly excluded.
4. Activation-separation proof.
5. Registry-selection proof.
6. Secret-confidentiality proof.
7. Drift and receipt proof.
8. Taskfile/user-workflow proof.
9. Tests executed with exact commands and results.
10. Findings with severity and evidence.
11. Owner-terminal T3 status and exact remaining acceptance steps.
12. WU-FS1A closure recommendation.

Use an evidence matrix:

| Invariant | Source evidence | Test evidence | Status |
|---|---|---|---|
| Sync cannot activate | | | |
| Activate is a separate operation | | | |
| Registry selection is correct | | | |
| Secret values stay out of argv/output | | | |
| Drift is names-only and non-destructive | | | |
| Receipts are secure and truthful | | | |
| Taskfile workflow preserves boundaries | | | |

## 13. Stop conditions

- Do not modify implementation or tests.
- Do not fix findings in this task.
- Do not perform live Fly operations.
- Do not touch WU-FS1B or WU-FS2.
- Do not perform MCP T3 or resume unrelated work.
- Preserve all existing uncommitted work and evidence.
- Do not commit, push, deploy, or alter credentials.

If a structural blocker is discovered, explain it precisely and stop the review at that finding if further inspection would risk crossing a boundary.

## Final decision standard

Recommend WU-FS1A closure only when:

- No BLOCKER or HIGH findings remain.
- Source-level activation separation is proven.
- T1 and relevant local checks are green.
- The Owner-terminal live Fly proof is clearly identified as pending or completed based on actual evidence.

Do not declare WU-FS1A fully accepted while its required live proof is outstanding.

The purpose is to establish whether the implementation is safe and ready for Owner-terminal acceptance—not to reopen the design, expand scope, or begin another work unit.