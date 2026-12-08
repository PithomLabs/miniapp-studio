# Prompt70 — WU-FS1A Root-Cause Remediation: Secure Activation, Payload Integrity, Durable Receipts and Rollout Verification

## Role

Act as a senior Go platform engineer and application-security architect working on `PithomLabs/miniapp-studio`.

You are authorized to implement a bounded remediation of WU-FS1A based on the independent adversarial review:

`plans/evidence/fly-secrets/fs1a-adversarial-review.md`

The approved design baseline is:

`plans/fly-secrets-sync-plan-v3.md`

Your objective is to eliminate the underlying failure modes identified in F1–F7, preserve the verified invariants, and add regression tests that make those invariants difficult to break in future changes.

This is an implementation task, not another planning-only review.

Do not merely add superficial guards. Investigate root causes, identify the system-level failure modes, implement durable fixes, and prove the resulting invariants with adversarial tests.

## 1. Strict scope

Modify only the existing WU-FS1A implementation and directly necessary supporting code:

- `cmd/studio/devsecrets.go`
- `cmd/studio/devsecrets_sync_test.go`
- `cmd/studio/dev.go`, only if command dispatch needs modification.
- `Taskfile.dev.yml`, only if command documentation or arguments need correction.
- Existing shared security/receipt helpers, only when required by the underlying fix.
- WU-FS1A documentation and evidence.

Explicitly excluded:

- WU-FS1B file-secret delivery.
- WU-FS2 Sprites delivery.
- Fly Machines provisioning.
- MCP implementation or `task mcp:t3`.
- Kernel changes.
- General deployment/releaser redesign.
- Automatic rotation or deletion of remote secrets.

Do not introduce a new secrets manager, deployment broker, persistence adapter, or orchestration subsystem.

## 2. Repository and worktree discipline

Before changing anything:

1. Record exact repository path, branch, HEAD SHA, Go version, Taskfile version, and worktree status.
2. Identify the precise WU-FS1A implementation delta.
3. Preserve all existing user changes and untracked files, including unrelated MCP work.
4. Read the entire current implementation, existing `approve.Ceremony` implementation and call sites, receipt helpers, secure-file helpers, and all WU-FS1A test bodies.
5. Verify the current flyctl behavior used by the implementation without performing live mutations.
6. Record the target commit and file-ownership boundaries.

Never use destructive Git commands. Do not reset, restore, clean, or overwrite unrelated changes.

Taskfile-first: use existing Taskfile commands for repeatable checks wherever available.

## 3. F1 — Fix the activation authorization boundary

**Severity: HIGH. This is the primary closure blocker.**

### Underlying problem

`dev secrets-activate` is a consequential operation that activates staged credentials and restarts Machines.

A separate command name does not establish Owner authorization. Currently, an accidentally mistyped App name can cause an immediate deployment without interactive confirmation.

The root problem is that the activation operation has no enforced human-confirmation boundary.

### Required implementation

Inspect and reuse the existing `approve.Ceremony` pattern. Do not invent an unrelated confirmation framework.

The activation command must enforce:

1. Interactive terminal detection.
2. Refusal when stdin is not an actual usable terminal.
3. A typed challenge bound to the exact requested App identity.
4. Explicit acknowledgement of the Machine activation/restart consequences.
5. Confirmation before any Fly mutation.
6. A test seam for deterministic automated confirmation tests, without a production CLI bypass.

Use a clear challenge such as:

`ACTIVATE <exact-app-name>`

The exact format should follow the existing ceremony conventions where possible.

The challenge must be derived from the validated `--app` argument. The user must type the exact expected value. Case changes, whitespace changes, partial App names, or unrelated values must refuse.

No implicit yes, default confirmation, environment-variable bypass, `--yes`, or agent-provided confirmation token is permitted.

The command must not allow a noninteractive coding agent to silently perform activation.

### Required tests

- Missing TTY: refuse before any Fly subprocess invocation.
- Input redirected from a file or pipe: refuse.
- Incorrect typed challenge: zero Fly calls.
- Empty confirmation: zero Fly calls.
- EOF or terminal read error: zero Fly calls.
- Correct typed challenge: proceed through the normal activation flow.
- App identity changed after confirmation: refuse.
- Confirmation cannot be reused for another App.
- Confirmation failure cannot write a successful activation receipt.

Tests must establish zero mutations, not merely check the returned error.

## 4. F2 — Fix the Fly import payload representation at its source

**Severity: MEDIUM.**

### Underlying problem

The local dotenv parser accepts characters that the Fly CLI's quoted `NAME=VALUE` import format cannot necessarily round-trip.

The existing filter admits carriage returns and other control characters. Formatting with `%q` does not make every Go-escaped string valid Fly import input.

This creates a potential silent credential corruption problem: the value stored remotely may differ from the configured local value.

### Required implementation

Create or strengthen one dedicated validator for values sent through the Fly import protocol.

Establish the accepted value domain explicitly from the actual supported flyctl parser behavior.

At minimum:

- Require valid UTF-8.
- Refuse newline and carriage return.
- Refuse tabs, NUL, DEL, C0/C1 control characters, and all other non-printable characters.
- Refuse any character combinations that the installed Fly import parser cannot preserve exactly.
- Preserve valid printable values, including permitted punctuation and Unicode.
- Never echo rejected values in errors.

Do not broaden the accepted domain simply because Go can encode the value.

Ensure the value validator and payload encoder agree on the exact supported representation.

If a value cannot be represented losslessly through the supported stdin protocol, fail closed before invoking flyctl.

### Required tests

Include:

- CR, LF, TAB.
- NUL and other C0 characters.
- DEL and C1 control characters.
- Invalid UTF-8.
- Empty values.
- Quotes and backslashes.
- Printable punctuation, including `#`, `=`, and spaces where supported.
- Printable Unicode.
- Boundary-length values.

For every refusal, assert:

- No Fly mutation occurred.
- Secret values do not appear in errors, stdout, stderr, or receipts.

For every accepted value, assert exact byte-level preservation through the payload encoder.

## 5. F3 — Replace unsafe receipt writes with durable, no-clobber receipt handling

**Severity: MEDIUM.**

### Underlying problem

Current receipt writes can destroy pre-existing evidence and can leave torn files after interruption.

A successful `os.WriteFile` does not establish durable, atomic receipt creation or safe no-overwrite behavior.

More importantly, remote Fly mutations and local receipt writes cannot be treated as one atomic transaction. A remote mutation might succeed even when receipt finalization fails.

The fix must address both filesystem integrity and remote-operation outcome ambiguity.

### Required implementation

First inspect existing repository secure-file and atomic-write patterns. Reuse them if they satisfy the requirements.

Implement a receipt lifecycle that provides:

**A. Safe path reservation**

- Validate the destination.
- Refuse an existing receipt by default.
- Prevent concurrent commands from claiming the same receipt path.
- Refuse symlinks and unsafe paths.
- Never overwrite unrelated evidence.
- Ensure all receipt files have owner-only permissions (`0600`).

**B. Durable intent before mutation**

Before issuing an irreversible Fly mutation, durably record the operation intent.

The intent must include:

- Operation type: `staged` or `activated`.
- Unique operation ID.
- App identity.
- Target operation scope.
- Managed secret names only.
- UTC creation time.
- Relevant safe metadata.

It must contain no plaintext, base64-encoded secret material, credentials, or process arguments containing values.

**C. Outcome finalization**

Record the actual remote outcome.

Distinguish at least:

- `pending`
- `succeeded`
- `failed`
- `outcome_unknown`

A failure before the remote mutation is invoked must be distinguishable from a failure after the request was sent.

If the remote operation may have succeeded but the local process cannot establish the result, retain an explicit pending/unknown record that requires reconciliation. Never claim a definite failure or success without evidence.

**D. Atomicity and durability**

- Use an appropriate same-filesystem atomic-write strategy.
- Prevent no-overwrite races.
- Flush file content before publishing the receipt.
- Flush directory metadata where the platform supports it.
- Verify final file mode.
- Never silently fall back to a weaker write path.

If a portable, race-safe, durable no-clobber mechanism cannot be established using supported repository/platform capabilities, stop and report the precise limitation.

Do not silently downgrade to ordinary `os.WriteFile`.

### Required tests

- Existing receipt refuses without modification.
- Two concurrent invocations cannot claim the same receipt path.
- Symlink receipt path refuses.
- Permission mode is exactly owner-only.
- Crash or interruption during preparation leaves no false complete receipt.
- Crash during finalization leaves a recoverable state.
- Pre-mutation failure does not claim a remote mutation occurred.
- Post-invocation failure cannot silently lose the fact that a mutation may have occurred.
- Receipt creation/finalization errors are not swallowed.
- Existing evidence remains byte-identical.

Test staging and activation receipts independently.

## 6. F4 — Make activation verification truthful and machine-aware

**Severity: MEDIUM.**

### Underlying problem

A successful `fly secrets deploy` response proves that the CLI accepted the deployment operation. It does not necessarily prove that every intended Machine received the configuration.

Some Machines may not be managed by the same deployment mechanism. Rolling updates may also be incomplete when the command returns.

The current activation receipt overstates what has been verified.

### Required implementation

Before deployment:

1. Capture the intended App identity.
2. Discover the relevant Machine inventory using supported read-only Fly interfaces.
3. Record Machine IDs and safe pre-activation state.
4. Establish which Machines are covered by the selected Fly activation mechanism.
5. Identify unmanaged or unsupported Machines explicitly.

After deployment:

1. Re-query the Machine inventory.
2. Correlate intended Machines with post-deployment observations.
3. Record available lifecycle state, configuration generation, image/release identifiers, and timestamps where supported.
4. Establish whether each intended Machine reached the expected running/healthy state.
5. Record missing, failed, replaced, unmanaged, or unobservable Machines separately.

Inspect the actual flyctl/Machines API capabilities before implementing the verification logic. Do not invent fields or assume a status field proves secret delivery.

### Receipt semantics

The activation receipt must distinguish:

- Vault activation accepted.
- Machine rollout observed.
- Machine rollout complete.
- Machine rollout incomplete.
- Machine rollout unknown.

A successful CLI exit must never be represented as proof that all target Machines received the new secrets.

Do not read secret plaintext back.

Where the platform cannot expose sufficient evidence, record `unknown` or `incomplete`, explain why, and refuse to claim full rollout completion.

### Required tests

- Deploy succeeds and all intended Machines are observed healthy.
- Deploy succeeds but one intended Machine is missing.
- Deploy succeeds but one Machine is unhealthy.
- A Machine is replaced and the new identity is correlated correctly.
- An unmanaged `fly machine run` Machine is excluded or clearly marked unsupported.
- Post-deploy list failure produces unknown verification, not false success.
- A successful vault operation with incomplete rollout does not produce a `rollout_complete` receipt.

Use fake/stub responses for all automated tests. No live deployment.

## 7. F5 — Pin all critical failure paths and response contracts

**Severity: MEDIUM.**

### Underlying problem

The existing fake Fly CLI supports failure injection, but many failure paths are not pinned by regression tests.

A test suite that proves only successful paths allows future changes to silently introduce false receipts, incorrect call order, or unsafe recovery behavior.

### Required implementation

Keep failure behavior explicit and test the complete operation lifecycle.

At minimum, test:

**Sync**
- Initial list failure.
- Import failure before any confirmed completion.
- Import process timeout.
- Import process cancellation.
- Import output too large.
- Post-import list failure.
- Post-import managed-name mismatch.
- Receipt intent creation failure.
- Receipt outcome-finalization failure.

**Activation**
- Confirmation refusal.
- Pre-activation list failure.
- Deploy failure.
- Deploy timeout.
- Deploy cancellation.
- Post-deploy list failure.
- Machine inventory mismatch.
- Receipt intent creation failure.
- Receipt finalization failure.

**Parsing and validation**
- Invalid JSON.
- Empty or malformed list.
- Both documented remote name field spellings where the implementation intentionally accepts them.
- Unknown manifest fields.
- Incomplete manifest.
- Relative guest paths.
- Invalid App identity.
- Duplicate names.
- Invalid receipt destinations.

For every test assert:

- Exact subprocess call sequence.
- Which operations were and were not attempted.
- Exact stdin behavior.
- Secret absence from all outputs.
- Correct receipt state or documented absence before any mutation.
- No false success indication.
- Recovery/reconciliation requirements after uncertain outcomes.

Do not assume an error return means no remote side effect occurred.

## 8. F6 — Bound subprocess output and remove stale documentation

**Severity: LOW.**

### Underlying problem

`CombinedOutput` can allocate unbounded memory if a compromised or malfunctioning subprocess emits an excessive amount of output.

The removed `--apply-now` flag also remains in documentation, which misleads future users and implementers.

### Required implementation

- Replace unbounded output collection with bounded stdout/stderr capture.
- Enforce a fixed, documented output limit.
- Ensure limit violations terminate or safely cancel the subprocess and return a bounded error.
- Preserve enough sanitized diagnostic information for troubleshooting.
- Redact output before it enters user-visible errors or receipts.
- Keep existing execution timeouts.
- Correct every stale reference to `--apply-now`.
- Search source, tests, Taskfiles, and documentation for obsolete flag references.

### Required tests

- Oversized stdout.
- Oversized stderr.
- Output-limit behavior under race tests.
- Timeout and cancellation with active output.
- Secret-shaped output redaction.
- No unbounded allocation from subprocess output.

## 9. F7 — Bind staging evidence to the exact activation manifest

**Severity: LOW.**

### Underlying problem

The staging receipt does not record the identity of the manifest used for the `*_FILE` consistency check. Later operators cannot establish which guest-path mapping was validated when secrets were staged.

### Required implementation

Record:

- Canonical manifest identifier/path where appropriate.
- Stable digest of the canonicalized manifest.
- Manifest schema/version.
- Validated App identity.
- Guest paths and secret names only, as permitted by the existing evidence contract.

Do not record values or encoded secret content.

The digest must be deterministic regardless of JSON object key ordering or irrelevant formatting. Reject invalid manifest data before computing or recording its identity.

The activation receipt must independently identify the manifest it consumed, where applicable.

### Required tests

- Same semantic manifest with different JSON formatting produces the same digest.
- Changed guest path changes the digest.
- Changed secret mapping changes the digest.
- Unknown or invalid manifest fields refuse before Fly mutation.
- Receipt records contain no secret values.

## 10. Preserve already-verified invariants

The independent review verified these existing properties. Preserve them and ensure the remediation tests continue to prove them:

1. `dev secrets-sync` cannot activate Machines.
2. `--apply-now` remains rejected before subprocess execution.
3. Staging uses literal `fly secrets import --stage`.
4. `dev secrets-activate` remains separate and does not import or read dotenv values.
5. Registry selection enforces deployment scope, sensitivity, environment, and value presence.
6. Tenant-scoped credentials never enter ambient Fly environment delivery.
7. `*_FILE` values require the approved activation-manifest cross-check.
8. Secret values travel through stdin only.
9. No secret values enter argv, errors, stdout, stderr, receipts, logs, or evidence.
10. Drift remains names-only and non-destructive.
11. Unmanaged remote secrets are reported, never silently deleted.
12. Fly values are never read back or claimed to be plaintext-verified.
13. Taskfile defaults remain dry-run.
14. Staging and activation continue to produce distinct receipts and operation identities.

Do not weaken any of these invariants to make tests pass.

## 11. Required implementation sequencing

Use this order to reduce rework:

**Phase 1 — Security and state model**
- Inspect `approve.Ceremony`.
- Design and implement the activation confirmation boundary.
- Define receipt lifecycle and failure semantics.
- Define the exact Fly import accepted-value domain.
- Define truthful activation/rollout statuses.

**Phase 2 — Implementation**
- Implement F1 confirmation.
- Implement F2 payload validation.
- Implement F3 durable no-clobber receipts.
- Implement F4 post-deployment observations.
- Implement F5 failure-path tests.
- Implement F6 bounded subprocess handling.
- Implement F7 manifest identity binding.

Shared helpers should be implemented once. Do not duplicate confirmation, receipt, subprocess, or validation logic across sync and activation.

**Phase 3 — Adversarial verification**
- Re-run the targeted tests with `-race`.
- Run the complete `cmd/studio` suite.
- Run related `secrets` tests.
- Run `go vet`.
- Verify formatting.
- Inspect the final diff for accidental scope changes.
- Re-run the exact tests that failed before remediation to prove the original defects are eliminated.

## 12. Evidence requirements

Update the existing WU-FS1A evidence directory:

`plans/evidence/fly-secrets/`

Record:

- Target commit SHA.
- Modified files and rationale.
- Commands and exit codes.
- Test counts, failures, and skips.
- Activation TTY/challenge probes.
- Payload rejection probes.
- Receipt concurrency and interruption probes.
- Subprocess output-bound probes.
- Post-activation verification fixtures.
- Redaction scans.
- Outstanding limitations.

Evidence must be value-free.

Keep the original adversarial review byte-identical. Add a remediation report that maps F1–F7 to implementation commits/files and regression tests.

Do not claim live Fly acceptance.

## 13. Owner-terminal and live-operation restrictions

This task authorizes implementation and local automated tests only.

Do not:

- Execute real `fly secrets import`.
- Execute `fly secrets deploy`.
- Activate or restart Machines.
- Provision or delete Fly resources.
- Read, rotate, or modify live credentials.
- Run `task mcp:t3`.
- Start WU-FS1B or WU-FS2.
- Commit, push, or deploy.

The owner-terminal T3 procedure remains a separate acceptance step after code review. Preserve its runbook, updating it only to reflect the new confirmation ceremony and receipt semantics.

## 14. Final report and stop condition

Report each finding separately:

| Finding | Required disposition |
|---|---|
| F1 | Fixed / not fixed, with terminal adversarial test evidence |
| F2 | Fixed / not fixed, with byte-level validation evidence |
| F3 | Fixed / not fixed, with atomicity and no-overwrite evidence |
| F4 | Fixed / not fixed, with honest Machine-level verification semantics |
| F5 | Fixed / not fixed, with failure matrix |
| F6 | Fixed / not fixed, with bounded-output evidence |
| F7 | Fixed / not fixed, with deterministic manifest digest evidence |

Conclude with one of:

- **REMEDIATION COMPLETE — READY FOR INDEPENDENT REVIEW**
- **REMEDIATION INCOMPLETE — BLOCKERS REMAIN**

Do not declare WU-FS1A closed. The independent adversarial code review and Owner-terminal live Fly acceptance are still required.

Stop after the bounded remediation and report. Do not begin another work unit.

## Engineering standard

Solve the underlying problem, not the immediate symptom.

The desired end state is not simply a command that asks the Owner to type an App name. It is a secrets-delivery operation with:

- Explicit human authority for consequential activation.
- Lossless input representation.
- Durable, non-destructive operation evidence.
- Correct handling of uncertain remote outcomes.
- Honest Machine rollout verification.
- Bounded resource consumption.
- Reproducible adversarial regression coverage.

Minimal architecture, strong invariants, no hidden side effects.