The review should independently challenge the implementation, especially the shared credential resolver, tenant-scope enforcement, secure file reads, and POST-only authentication. It should also treat the skipped database tests as an outstanding validation gate—not as passing tests.

# Adversarial Security and Architecture Review — Credential CLI U1–U5

**Repository:** `/home/chaschel/Documents/go/miniapp-studio`\
**Implementation plan:** `plans/credential_cli_plan.md`\
**Review mode:** Independent, adversarial, read-only.

## Objective

Perform an independent senior-level security and architecture review of the completed U1–U5 credential CLI implementation.

Do not trust the implementation report or its green validation summary. Verify every material claim against the actual code, tests, configuration, Taskfiles, and Git diff.

Your objective is to find vulnerabilities, security regressions, incomplete migrations, architectural inconsistencies, and misleading validation claims before approving the implementation.

Think like an attacker attempting to bypass credential protections and tenant boundaries, not like the engineer who implemented the changes.

## 1. Establish the review baseline

Read the repository's `AGENTS.md`, project memory, relevant architecture documentation, and `plans/credential_cli_plan.md`.

Inspect:

- Git HEAD and working-tree status.
- All staged, unstaged, and untracked changes.
- The complete implementation diff.
- The relevant existing credential registry, broker, secure-file, server authentication, and Taskfile implementations.

Preserve all existing user changes. Do not reset, checkout, clean, restore, reformat, or overwrite anything.

Treat the implementation report as an assertion to verify, not evidence of correctness.

## 2. Adversarial review areas

### A. U1 — Secure file reader unification

Verify that all seven migrated secret readers actually delegate to `secrets.ReadSecureFile`.

Challenge:

- Symlink and path traversal protections.
- TOCTOU resistance.
- File ownership and permission enforcement.
- File type and size validation.
- Reading from the validated file descriptor rather than reopening an untrusted path.
- Error handling without exposing secret contents.
- Platform portability.
- Trailing newline, empty-file, and encoding behavior.
- Whether every caller preserves its required behavior.

Inspect the server token, keys, grants, CLI strict-token, DSN, dotenv, preflight, and gateway HMAC paths.

Search for remaining direct reads of sensitive files, including disguised or indirect reads.

Determine whether any newly migrated caller accidentally weakens validation or changes security-sensitive behavior.

### B. U2 — Shared `loadCLISecret` resolution

Treat this as a critical security boundary.

Verify that every migrated CLI verb uses the shared resolver and the registry's authoritative metadata.

Attack the following possibilities:

- Direct secret values accepted through CLI flags.
- Secrets exposed in process listings.
- Multiple-source ambiguity bypasses.
- Unexpected environment-variable precedence.
- `_FILE` resolution bypassing secure file validation.
- Dotenv behavior bypassing registry policy.
- Unregistered variables becoming accepted.
- Sensitivity or provenance being discarded.
- Development-bootstrap paths bypassing production restrictions.
- Errors, debug output, and diagnostics exposing secret material.

Specifically inspect the migration of `dev`, `migrate`, `smoke`, and `provision` DSN paths.

Verify that dotenv display uses `Provenance()` without accidentally resolving or printing the actual value.

### C. Tenant-scope enforcement

Independently verify the claim that tenant scope is enforced inside `Registry.Load` itself.

Do not accept caller-side checks as sufficient.

Attempt to identify:

- Cross-tenant credential resolution.
- Missing or ambiguous tenant context.
- Broker fallback that bypasses registry scope.
- Scope confusion between projects and tenants.
- Inconsistent enforcement between local files and broker-backed credentials.
- Callers that can still obtain a credential without the required scope.
- Any regression in sensitivity, provenance, or revocation semantics.

Verify that broker access follows the intended authorization direction and refuses unauthorized access.

### D. `TEST_DATABASE_URL` and `FlySecrets()`

Examine this deliberate exception closely.

Verify that `TEST_DATABASE_URL` remains unregistered and cannot accidentally enter `FlySecrets()`.

Check that preserving `FlySecrets()` completeness does not create a different path through which arbitrary environment variables, DSNs, or unregistered credentials can enter deployment configuration.

Verify the actual registry inventory and its completeness invariant.

Do not recommend registering the test variable merely to simplify configuration.

### E. U3 — Credential doctor and Taskfile operations

Review `studio config cred-doctor` and `Taskfile.cred.yml`.

Verify that:

- Doctor checks metadata and permission state without resolving secret values.
- Broker inspection does not expose sealed material or plaintext.
- Presence does not get misrepresented as successful authentication.
- `issue` and `rotate` do not silently overwrite or invalidate credentials.
- Preflight checks are meaningful and fail safely.
- Exit codes are consistent.
- Evidence is useful, atomic, and redacted.
- Scripts reuse the existing W0 library safely without introducing hidden coupling.
- Root Taskfile inclusion and task dependencies work correctly.
- The targets do not bypass existing approval or authorization requirements.

Review the real execution paths, not just the stubbed test results.

### F. U4 — POST-body-only authentication

Review every affected login and connector authentication endpoint.

Verify that query-string credentials are rejected everywhere, including:

- Legacy route handlers.
- Alternate authentication middleware.
- Compatibility endpoints.
- Redirects and fallback handlers.
- Connector-specific handlers.
- Shared request parsing code.

Verify:

- Credentials are accepted only in the intended POST body.
- Request bodies are appropriately bounded.
- Unsupported content types are rejected.
- Missing, malformed, and invalid credentials fail safely.
- Authentication comparisons are performed safely.
- Request logging and error reporting never expose credential values.
- Reverse-proxy and application logging cannot reintroduce query-credential leakage.

Independently verify the request-level tests and mutation-test evidence. Determine whether the tests would actually fail if query-string acceptance were reintroduced.

### G. U5 — Rotation inventory and documentation

Audit `docs/credential-rotation.md` against actual implementation.

Verify every registry rotation classification against its real procedure.

Pay particular attention to:

- Operator tokens.
- Broker-backed credentials and re-enrollment.
- DSN rotation.
- Gateway HMAC keys.
- Revocation and credential versioning.
- Static credentials incorrectly described as rotating.
- Missing automation or undocumented operational dependencies.

Check that named gaps are genuine and not silently represented as completed capabilities.

## 3. Cross-cutting attack scenarios

At minimum, attempt to reason through these scenarios:

1. A tenant requests another tenant's credential by manipulating task or project context.
2. A caller supplies both an environment variable and a credential file to exploit precedence.
3. A symbolic link is substituted between validation and file access.
4. An attacker passes a secret through a command-line argument.
5. A malformed dotenv entry bypasses registry restrictions.
6. A development-bootstrap path is invoked in a production context.
7. A credential appears in an error, debug trace, or evidence JSON.
8. A query-string credential reaches authentication through an untested route.
9. A test database DSN enters the deployed Fly secret inventory.
10. A credential rotation invalidates an active service or leaves an old credential usable.
11. A broker-backed credential is accessed outside its permitted tenant scope.
12. A doctor reports a credential as ready when only its file is present.
13. An interrupted rotation or deployment leaves an ambiguous security state.
14. A background task or worker can bypass the same credential-resolution and authorization rules applied to CLI commands.

For each relevant finding, identify the concrete exploit path or failure scenario. Avoid hypothetical criticism without a plausible path through the code.

## 4. Regression and validation audit

Independently inspect the tests.

Determine whether they establish the intended invariants or merely test the implementation's current behavior.

Check for:

- Missing negative tests.
- Weak assertions.
- Tests that share the implementation's assumptions.
- Fixtures that accidentally bypass production code paths.
- Tests that do not verify the actual file descriptor or permission behavior.
- Incomplete tenant-scope coverage.
- Secret leakage through test output.
- Incomplete request-level authentication tests.
- Missing error-path and interruption coverage.

Re-run appropriate offline tests and static checks in the agent environment where practical.

Use fake credentials and disposable temporary fixtures only.

**Database-backed server tests are an explicit outstanding gate.**

The implementation report says these tests were skipped in the sandbox. Do not report them as passing.

Inspect the existing supported test-database workflow and determine exactly how the skipped tests can be executed safely against an approved, disposable Neon test branch with verified TLS.

Do not create or modify Neon infrastructure, request credentials in chat, read production credential files, or run tests against production.

The owner-facing database validation must be exposed through an existing repository-owned Taskfile target or a proposed Taskfile-first follow-up. Never give the owner a sequence of manually assembled CLI commands.

Report the exact tests that remain unverified and what evidence would close the gap.

## 5. Review boundaries

This is a read-only review.

- No source-code changes.
- No formatting or cleanup.
- No credential reads or modifications.
- No credential rotation or issuance.
- No remote mutations.
- No Neon branch creation or migration.
- No Fly changes or deployment.
- No GitHub writes.
- No commits or pushes.
- No changes in the Tracker repository.
- Use fake fixtures for any tests requiring credential material.

Do not modify the implementation simply to make the review pass.

When a defect is discovered, document it with evidence and let the owner decide whether to authorize remediation.

## 6. Required findings format

Classify findings using:

- **P0 — Critical:** Immediate security compromise or fundamental isolation failure.
- **P1 — High:** Exploitable credential exposure, tenant-boundary bypass, authorization failure, or serious integrity risk.
- **P2 — Medium:** Material security weakness, incomplete invariant, or meaningful operational failure.
- **P3 — Low:** Limited defect, maintainability issue, or documentation inconsistency.

For every finding provide:

1. Finding ID and severity.
2. Exact file and line references.
3. The violated invariant.
4. Concrete attack or failure scenario.
5. Root cause.
6. Impact and affected execution paths.
7. Evidence demonstrating the finding.
8. A durable corrective direction.
9. A regression test that would prove the fix.

Do not classify a theoretical risk as a confirmed vulnerability without evidence. Clearly distinguish confirmed defects, suspected weaknesses, and improvement suggestions.

## 7. Final deliverable

Produce an adversarial review report containing:

1. Executive verdict.
2. Review scope and Git baseline.
3. U1–U5 assessment.
4. Findings ranked by severity.
5. Tenant-isolation and credential-flow assessment.
6. `TEST_DATABASE_URL` and `FlySecrets()` assessment.
7. Authentication and query-credential assessment.
8. Test-quality and validation evidence.
9. Database-backed tests still requiring an approved Neon test environment.
10. Required remediation, ordered by dependency.
11. Final approval recommendation.

Choose exactly one verdict:

- **APPROVED:** No structural or material security blockers; all required evidence is sufficient.
- **APPROVED WITH CONDITIONS:** No critical architectural defect, but named validation or bounded remediation gates remain.
- **REJECTED:** A structural, security, authorization, or integrity defect prevents approval.

Do not let green offline tests conceal missing database-backed integration evidence.

Do not claim the implementation is production-ready merely because all available sandbox tests pass.

## 8. Stop condition

Finish the review report, preserve the repository exactly as found, and stop.

Do not start remediation or the owner-side database run without a separate explicit authorization.

The purpose is to independently establish whether the credential architecture is actually secure, tenant-safe, consistent, and operationally defensible—not merely whether the implementation compiles.

**My recommendation:** Require the adversarial review to return `APPROVED WITH CONDITIONS` at most until the skipped Neon-backed server tests have passed in an approved test environment. A green offline suite alone is insufficient evidence for the server authentication and credential paths.