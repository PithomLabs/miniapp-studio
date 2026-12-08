This review should verify that all seven P2 findings are genuinely closed, with particular scrutiny of F-06's cross-process locking and the accidental binary overwrite. It should not reopen the wider architecture review or expand into P3 cleanup.

# Scoped Adversarial Review — Credential Remediation F-01–F-07

**Repository:** `/home/chaschel/Documents/go/miniapp-studio`\
**Implementation plan:** `plans/prompt52.1_plan.md`\
**Original findings:** `plans/adv_review_prompt52.md`\
**Review output:** `plans/adv_review_prompt52.1.md`

## Objective

Independently verify that the seven P2 findings from the original adversarial review have been correctly remediated.

This is a read-only adversarial review, not another implementation task.

Do not trust the completion report or green test summary. Inspect the actual implementation, regression tests, execution paths, and Git changes.

Focus exclusively on:

- F-01 through F-07.
- Regressions introduced by their remediation.
- The disclosed accidental binary overwrite.
- The outstanding database-backed validation boundary.

Do not expand this into a review of F-08–F-16 or unrelated architecture.

## 1. Establish the actual baseline

Read:

- `AGENTS_GUIDELINES.md`
- `AGENTS_PROTOCOL.md`
- `.agents/memory/miniapp-studio/`
- `plans/credential_cli_plan.md`
- `plans/prompt52.1_plan.md`
- `plans/adv_review_prompt52.md`

Inspect Git HEAD, branch, staged changes, unstaged changes, and untracked files.

Compare the actual working tree with the state described in the implementation report.

Preserve every existing user change. Do not run cleanup, restore, checkout, reset, reformat, or commands that overwrite untracked files.

## 2. Verify each remediation independently

### F-01 — Audited secret-file reading

Inspect `cmd/studio/configlist.go`.

Verify:

- `runConfigValidateSecrets` uses `secrets.LoadDotEnvFile`.
- The old bare `os.ReadFile` path is gone.
- Strict parsing, permission checking, symlink protection, and size limits apply.
- Existing missing-secret detection and output semantics remain correct.
- Secret contents never appear in errors or output.

Verify regression coverage for valid 0600, invalid 0644, and symlinked files.

### F-02 — Multi-source credential conflict refusal

Inspect `cmd/studio/secretload.go` and its callers.

Verify:

- `Provenance()` errors are returned immediately.
- Flag + environment + `_FILE` combinations refuse.
- Flag + `_FILE` combinations refuse.
- No fallback silently selects a source after a conflict.
- Registered and bootstrap credential behavior remains correct.

Inspect the tests to ensure they would fail against the previous defective implementation.

### F-03 — Credential doctor file auditing

Inspect `cmd/studio/configcred.go`.

Verify:

- Actual provenance labels are handled correctly.
- Environment- and dotenv-provided `_FILE` paths are audited.
- The resolved path, rather than an unrelated variable name, is checked.
- Missing, symlinked, and improperly permissioned files cannot report ready.
- Doctor remains metadata-oriented and never resolves or displays secret values.

Confirm tests cover all five `_FILE` configuration variables, not merely two representative examples.

### F-04 — Authentication request-body bounds

Inspect:

- `server/login.go`
- `server/handlers_connectors.go`

Verify:

- `http.MaxBytesReader` is applied before request parsing.
- Login uses the specified 1 MiB bound.
- Connector authentication uses the established `maxFormBytes`.
- Oversized request bodies are rejected without proportional memory consumption.
- Valid POST-body authentication remains unchanged.
- Query-string credential rejection remains enforced.
- Error handling does not expose credentials or produce misleading responses.

Check that the bounds cannot be bypassed through alternate parsing paths.

### F-05 — Exclusive secret-file creation

Inspect `cmd/studio/devserve.go`.

Verify:

- Secret creation uses `O_WRONLY|O_CREATE|O_EXCL` and restrictive permissions.
- Writes use the validated open descriptor.
- Existing files and symlinks are refused without touching their targets.
- Parent-directory permissions remain correct.
- Partial-write and failed-write cleanup are safe.
- All four call sites use the corrected implementation.

Check existing compatibility and overwrite-refusal behavior.

### F-06 — Operators-file upsert

This is the highest-risk area. Perform a deeper review.

Inspect:

- `cmd/studio/provision.go`
- New platform-specific lock implementations.
- `deploy/lock_unix.go`
- `deploy/lock_other.go`
- All callers of `upsertOperatorsFile`.

Verify the complete read-modify-write operation:

1. Acquires the intended advisory lock.
2. Safely reads the existing file.
3. Validates ownership, file type, permissions, and symlink protections.
4. Handles a missing file correctly.
5. Preserves existing tenant entries.
6. Writes a complete replacement to a temporary file in the target directory.
7. Uses safe atomic replacement.
8. Applies correct file permissions and ownership.
9. Releases the lock on every success and failure path.
10. Cleans up temporary files after interruption or failure.

**Cross-process serialization is mandatory.**

Do not accept goroutine-only synchronization as proof that `flock` protects separate processes. Determine whether independent processes operating on the same lock path are actually serialized on supported Unix platforms.

Verify the non-Unix fallback fails closed if it cannot provide the required inter-process guarantee. A process-local mutex must never be represented as equivalent to `flock`.

Examine lock-file creation for symlink and permission attacks. Verify that the lock path itself is stable and that all writers use the same locking convention.

Review concurrent tests for deterministic synchronization, no sleeps, and meaningful lost-update assertions. Determine whether they prove separate-process behavior or only goroutine behavior.

Check temporary-file collisions, rename semantics, cleanup, and failure recovery.

### F-07 — Bootstrap allowlist

Inspect `loadCLISecret`.

Verify:

- Only `TEST_DATABASE_URL` is allowed through the unregistered bootstrap path.
- All other unknown variable names fail closed.
- Caller-controlled or future variable names cannot inherit bootstrap privileges.
- Existing bootstrap behavior remains intact.

Verify that tests exercise a populated unknown environment variable, not merely an unset variable.

## 3. Cross-cutting regression checks

Check for defects introduced by the seven fixes:

- Credential values exposed through errors, stdout, stderr, or evidence.
- Any new direct secret-file read or unsafe secret-file write.
- Permission weakening during atomic replacement.
- Lock bypasses or inconsistent lock paths.
- Unbounded input or file operations.
- Changes to tenant scope, registry metadata, provenance, broker behavior, or credential rotation.
- Changes to unrelated users' files or behavior.
- Build-tag and platform compilation regressions.
- Tests that pass because they bypass production code.

Run appropriate offline tests with fake credentials and temporary fixtures only.

Inspect the actual test code and execution evidence. Do not equate successful compilation with proof of security behavior.

## 4. Special incident review — overwritten Linux binary

The implementation report discloses that a Darwin cross-compilation overwrote an existing untracked Linux binary named `studio`, whose original bytes are unrecoverable.

Review this incident explicitly.

Determine:

- The exact binary path affected.
- Whether the current binary is a Linux executable for the intended architecture.
- Whether it was rebuilt from the current source tree.
- Whether the reported execution verification is supported by evidence.
- Whether the binary is ignored, untracked, or otherwise part of the existing user working tree.
- Whether any other binary or artifact was overwritten.
- Whether the final report accurately identifies the lost original artifact.

Do not attempt to reconstruct the original binary or silently replace it again.

Do not claim the original working tree is byte-identical. Its original binary bytes are known to be unrecoverable.

Assess the proposed preventive rule: all future cross-compilation checks must use an explicit output path under `/tmp/` or another disposable location.

No additional binary builds are necessary for this review.

## 5. Validation evidence

Verify the reported offline validation:

- Tests for `secrets`, `server`, `cmd/studio`, `gateway`, and `scripts`.
- `go vet`.
- `gofmt`.
- `go build ./...`.
- `task cred:check`.
- `task w0:check`.
- Security grep audits.
- F-06 race tests, including the reported three repetitions.

Run suitable checks where practical, without overwriting binaries or unrelated artifacts.

The skipped database-backed tests remain outstanding:

- `TestLoginIgnoresQueryToken`
- `TestConnectorIgnoresQueryCredential`

Do not access production Neon, request credentials, create branches, migrate, or execute remote operations.

Do not run the owner-side database gate during this review. Record the exact remaining validation requirement: the two tests must explicitly PASS through the approved disposable Neon workflow using the existing `task dev:test` or `task dev:test-full` targets.

A SKIP is not a PASS.

## 6. Scope and safety boundaries

This review is read-only.

- Do not modify source code or tests.
- Do not edit Taskfiles or documentation.
- Do not rotate, issue, read, or create credentials.
- Do not modify the Tracker repository.
- Do not mutate Neon or Fly resources.
- Do not perform GitHub writes.
- Do not commit or push.
- Do not overwrite or rebuild any binaries.
- Do not revert or clean unrelated working-tree changes.

Any unexpected change discovered during inspection must be reported, not repaired.

## 7. Required findings format

For every finding provide:

1. Finding ID and severity.
2. Exact file and line references.
3. Whether the original defect is fixed.
4. Concrete failure or attack scenario if it remains.
5. Root cause.
6. Evidence from implementation and tests.
7. Required corrective direction.
8. Regression test that proves the invariant.

Use:

- P0 — Critical.
- P1 — High.
- P2 — Medium.
- P3 — Low.

Distinguish confirmed defects, suspected weaknesses, and unverified claims.

Do not invent findings just to produce a longer report.

## 8. Final verdict

Choose exactly one:

- **APPROVED:** All seven P2 findings are fixed, no material regression exists, and available evidence is sufficient.
- **APPROVED WITH CONDITIONS:** The seven fixes are sound, but named validation or bounded issues remain.
- **REJECTED:** A P2 defect remains, a new P0/P1 defect was introduced, or a foundational security invariant is broken.

Explicitly assess F-01 through F-07 individually.

The report must separately state:

- What was verified by code inspection.
- What was unit-tested.
- What was race-tested.
- What remains unverified because database-backed tests were skipped.
- The binary-overwrite incident and its consequence.

Save the report at `plans/adv_review_prompt52.1.md`.

## 9. Stop condition

Complete the report, verify its full contents, and stop.

Do not begin remediation, rerun the implementation work, or request owner-side database execution without separate authorization.

The purpose is to determine whether the seven P2 fixes genuinely close the original vulnerabilities while preserving existing security guarantees and unrelated working-tree state.

**My review priority:** F-06 first, then F-02 and F-03. The F-06 report must establish actual inter-process locking—not just race-free goroutines. The binary incident must also be reported as an acknowledged loss, not concealed under a claim that nothing else changed.