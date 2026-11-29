Use this as the next coding-agent instruction. It directs the agent to fix the demonstrated root causes, preserve the approved architecture, and provide reproducible proof rather than superficial patches.

# Prompt42 Remediation — Fix Root Causes, Preserve Architecture

## Role

You are the senior Go engineer and security architect responsible for remediating the findings in:

`plans/prompt42_adv_review.md`

Your task is to correct the demonstrated P1 and P2 defects in Miniapp Studio without redesigning the architecture or expanding the product scope.

The existing architecture is APPROVED. The current implementation is NOT APPROVED.

This is a targeted remediation increment, not another architecture exercise.

## 1. Governing instructions

**Solve the underlying problems, not merely their immediate symptoms.**

For every finding:

1. Reproduce the reported behavior independently.
2. Trace the complete execution path to identify the root cause.
3. Determine which architectural invariant has been violated.
4. Implement the smallest durable correction at the correct architectural boundary.
5. Add regression tests that would have caught the original defect.
6. Test relevant failure paths, concurrency and adversarial inputs.
7. Verify that the correction does not weaken another security boundary.
8. Record implementation evidence and any remaining limitations.

Do not implement superficial workarounds such as:

- Adding another check at one CLI call site while leaving the underlying API vulnerable.
- Hiding unsafe output without correcting validation and rendering.
- Disabling a security check to make generation work.
- Adding a TTY check and claiming it authenticates a human.
- Replacing one configuration loader with another duplicated loader.
- Truncating unbounded remote output after it has already been buffered.
- Adding tests that merely reproduce the expected implementation rather than demonstrate the security invariant.

Do not redesign sound components, replace existing architectural decisions, introduce new frameworks, or expand the roadmap.

## 2. Scope and authority

The authoritative finding register is `plans/prompt42_adv_review.md`.

Address all four P1 findings and all eight P2 findings.

P3 findings should remain in the existing register unless they directly undermine a remediation, create a newly discovered security issue, or must be corrected to make a P1/P2 fix genuinely effective. Do not turn this increment into a general technical-debt cleanup.

Permitted:

- Source-code and documentation changes necessary for remediation.
- Focused regression and adversarial tests.
- Safe local builds, static analysis and non-destructive tests.
- Fake-backed and isolated filesystem-based verification.

Strictly forbidden without separate owner authorization:

- Live Fly Sprite provisioning, deployment, execution, stop, rollback or destruction.
- Live Connector operations.
- Live OpenCode, OpenRouter or other external model calls.
- Secret rotation or credential modification.
- Database migrations and destructive database testing.
- Commits, pushes or deployments.

Preserve the existing no-live-operation boundary.

## 3. P1 remediation — mandatory

### P1-1: Terminal/control injection in authorization review

Root cause: agent-controlled specification strings can contain terminal control characters and are rendered directly into an authorization review.

Files identified in the report include:

- `spec/validate.go`
- `approve/review.go`
- `cmd/studio/appreview.go`

Required correction:

1. Identify every user-controlled field that can reach the review card, wizard, ceremony, error messages or other terminal-facing output.
2. Reject prohibited control characters in fields where they are not valid, including ESC and carriage-return/newline injection in single-line identity and display fields.
3. Ensure multiline fields, where supported, cannot inject terminal commands or spoof surrounding review sections.
4. Add a shared, appropriate rendering-safety boundary so untrusted values are never written as raw terminal control sequences.
5. Apply the same protection to owner names, tenant information and error messages.
6. Preserve legitimate Unicode and ordinary business text.

Do not rely exclusively on validation. Rendering must remain safe even when input originates from an unexpected source.

The owner must receive an accurate representation of the specification being authorized.

Tests must include ESC/CSI/OSC sequences, CR/LF injection, malicious titles, descriptions, names, entity labels and attempts to spoof permission or tenant rows.

Acceptance criterion: the original P1 probe must fail, and no attacker-controlled specification value can alter the structure or visual meaning of the authorization review.

### P1-2: Stop approval authorizes rollback

Root cause: `deploy/broker.go` contains a vacuous operation comparison in `verifyRelease`, comparing the approval operation against itself.

Required correction:

1. Verify the approval against the operation the caller is actually requesting.
2. Ensure rollback requires a rollback authorization and stop requires a stop authorization.
3. Inspect every broker operation for equivalent caller-controlled or self-referential binding checks.
4. Preserve full digest, target, release, tool-version and permission verification.
5. Add cross-operation refusal tests for both directions.

Acceptance criterion: a genuine stop approval must never authorize rollback, and a rollback approval must never authorize stop. Both valid operations must continue to work with their own correct approvals.

### P1-3: Live generation cannot succeed

Root cause: `wizard.NewLocalAgent` does not configure the supervisor agent identity required by `gateway.Supervisor.Start`.

Relevant locations:

- `wizard/wizard.go`
- `gateway/supervisor.go`
- `cmd/studio/appnew.go`

Required correction:

1. Trace the complete agent construction and supervisor startup path.
2. Establish the intended trusted local-operator identity and how it is obtained.
3. Correctly configure the supervisor identity or route generation through the existing configured gateway service.
4. Preserve the supervisor's same-user spawn protections.
5. Do not disable identity checks or assign an arbitrary identity merely to make `Start` succeed.
6. Ensure model configuration and credentials reach the actual consumer through the approved configuration contract.
7. Add an integration test using the production adapter construction path and a controlled process/session boundary, not just a fake Agent implementation.
8. Correct S3/S4 evidence wording so an inoperative path is never described as merely owner-gated.

Acceptance criterion: the real local agent startup path is demonstrably configured and usable, with its security checks intact. Live OpenCode calls remain owner-gated and must not be made during remediation.

### P1-4: PTY agent completes the owner ceremony

Root cause: terminal presence and knowledge of a displayed fingerprint do not establish human authorization. An agent controlling a PTY can read and submit the confirmation.

This is a fundamental authorization-boundary issue.

Required correction:

1. Investigate whether the repository or host environment already provides an independent, trustworthy human-authorization mechanism.
2. Establish an out-of-band approval channel that is independent of the agent-controlled PTY and cannot be completed merely by reading and typing terminal output.
3. Ensure the out-of-band authorization is bound to the exact operation, application, specification digest, bundle digest, target and permissions.
4. Preserve the existing approval fingerprint, verification and atomic consumption guarantees.
5. Make the trusted broker require the independent authorization before performing live mutations.
6. Apply the same authorization boundary to other consequential live operations, including Sprite smoke provisioning.

**Do not claim this finding is fixed by adding another TTY check, confirmation phrase, delay, hidden input, random challenge or second prompt in the same PTY.**

Do not build an enterprise authentication framework or introduce an unrelated authentication project.

If no trustworthy, existing out-of-band mechanism is available, fail closed:

- Keep live mutating operations disabled.
- Document the precise missing owner action or mechanism.
- Identify which operations remain prohibited.
- Record P1-4 as unresolved.
- Do not claim implementation approval or live readiness.

The same-UID residual documented in Tracker F-01 remains an explicit residual unless independently resolved.

Acceptance criterion: a PTY-controlled agent must not be able to create a valid owner authorization without independent human participation.

## 4. P2 remediation — configuration, execution and evidence

### P2-1: Configuration loading fragmentation

Root cause: model resolution, doctor and runtime configuration use different resolution paths, bypassing the canonical secrets registry.

Required correction:

- Establish `secrets.Load` as the authoritative configuration resolution mechanism.
- Make model resolution consume centrally resolved configuration rather than independently reading `os.Getenv`.
- Remove duplicated precedence logic from doctor.
- Ensure dotenv, environment, `_FILE` and defaults behave consistently.
- Preserve conflict detection and fail-closed behavior.
- Verify how the actual OpenCode process receives the resolved API credential.
- Either implement a secure, narrowly scoped handoff for `_FILE`-resolved credentials or reject configurations the consumer cannot actually use.
- Make doctor accurately reflect real consumer behavior.
- Keep database-only operations independent of missing LLM credentials.

Add tests proving that conflicting sources fail, `_FILE` configurations work or fail explicitly, dotenv values reach the intended consumers, and doctor cannot report green when the actual operation cannot run.

Do not introduce yet another configuration loader.

### P2-2: Unbounded specification reads

Root cause: several CLI and deployment paths use unbounded reads of agent-writable specification files.

Required correction:

- Establish one authoritative `MaxSpecBytes` limit.
- Apply bounded reads in review, validation, status, bundle creation and all other specification entrypoints.
- Use bounded streaming reads, detecting oversize input before decoding.
- Do not rely exclusively on file metadata or a prior size check.
- Preserve clear, typed errors for oversized input.

Add regression tests using oversized and concurrently modified files.

### P2-3: `run-release` authorization and application isolation

Root cause: the exposed execution path does not adequately enforce application ownership, authorization and deployed lifecycle state.

Required correction:

- Require explicit application identity.
- Verify the release belongs to that application and its tenant.
- Apply the appropriate owner and authorization checks.
- Ensure a release stopped through the kill switch cannot silently execute again.
- If diagnostic fixture execution must remain possible independently of deployment state, distinguish it explicitly from execution of a deployed release.
- Ensure Sprite backend namespaces cannot allow one application to execute another application's releases.
- Preserve fixture-backed execution limitations and honest evidence labels.

Add cross-application, cross-tenant, stopped-release, unauthorized and unknown-release regression tests.

### P2-4: Unbounded remote Sprite reads

Root cause: remote execution output is accumulated without a size bound.

Required correction:

- Establish a strict output limit at the Sprite adapter or transport-reading boundary.
- Enforce the limit while reading, not after unlimited buffering.
- Cover stdout and stderr.
- Cancel or terminate the operation safely when the limit is exceeded.
- Return a typed, diagnosable error without exposing secrets.

A 1 MB default is the initial review recommendation; inspect actual payload requirements before finalizing it.

Test oversized, truncated and malicious remote responses.

### P2-5: Test verdicts conflate untested with tested

Root cause: suites with zero meaningful expectations can appear successful, and corrupt reports can appear as `not_run`.

Required correction:

- Distinguish fully tested, failed, incomplete and insufficient-evidence outcomes.
- A workflow/fixture combination with zero meaningful expectations must never earn a green passed verdict merely because no mismatch occurred.
- Corrupt or unreadable reports must produce an explicit integrity/error state, not silently become `not_run`.
- Preserve the established machine contract through an additive, documented change if a new state is necessary.
- Ensure review cards and status output display the distinction honestly.

Add tests for zero-expectation suites, partial coverage, corrupted JSON, missing reports and stale reports.

### P2-6: Incorrect and incomplete redaction guarantees

Root cause: error handling claims redaction that is not actually applied, while existing span patterns cover only a limited set of credential formats.

Required correction:

- Trace every application error path to its actual terminal and JSON output boundary.
- Correct the inaccurate `failApp` redaction claim and wire applicable scoped protection into the real path.
- Add carefully scoped recognition tests for the credential formats identified in the review, including PostgreSQL DSNs, `sk-proj-` keys, PEM blocks and bearer tokens.
- Do not claim universal secret detection.
- Preserve the distinction between known structural credential handling and heuristic span redaction.
- Ensure sensitive input is not echoed through agent-mediated questions, error messages or diagnostics.
- Inspect `intent.md` before packaging because it travels with the deployment bundle. Reject or safely handle detected credential material without printing the matched value.

Prefer structural prevention over increasingly broad regular expressions.

Acceptance criterion: no known credential format in the tested scope is disclosed through the relevant application error, prompt, transcript or packaging paths.

### P2-7: Stop release-drift TOCTOU

Root cause: stop approval consumption and the selection of the latest deployed release occur across separate lock scopes.

Required correction:

- Identify the correct per-target synchronization boundary.
- Ensure approval verification/consumption, release selection and stop mutation cannot race with deployment of another release.
- Preserve correct lock ordering and avoid introducing deadlocks.
- Bind the stop operation to the exact authorized release.
- Keep receipts consistent with the release actually stopped.

Add deterministic concurrency tests that reproduce the reported interleaving and prove that a newer, unauthorized release cannot be stopped.

Do not merely add an unrelated second read without establishing the complete synchronization invariant.

### P2-8: Sprite smoke lacks an owner-presence gate

Root cause: access to a token file is sufficient to provision a billable live Sprite, without independent owner authorization.

Required correction:

- Apply the same independent owner-authorization boundary established for P1-4.
- Require explicit authorization for the provisioning operation and target.
- Keep credentials out of arguments, logs and receipts.
- Retain strict secure-file reading and permission checks.
- Destroy only the Sprite created by that invocation.
- Preserve cleanup on failure and report cleanup failure accurately.
- Never run live smoke automatically as part of ordinary doctor, build or test flows.

If P1-4 remains unresolved, sprite-smoke must refuse live provisioning.

Fake-backed tests must cover authorization refusal, provisioning, execution, exact-output checking, cleanup and failed cleanup.

## 5. P3 treatment

Do not attempt to resolve all fourteen P3 findings in this increment.

Maintain them in a residual register with their severity, impact, affected subsystem and recommended disposition.

A P3 finding must be escalated only when investigation shows that it:

- Undermines a P1/P2 correction.
- Violates an existing security invariant.
- Causes an actual correctness failure in the remediation scope.

Do not silently discard or reclassify findings.

## 6. Required implementation discipline

Implement in dependency order:

1. Baseline verification and reproduction of the existing probes.
2. P1-1 authorization-display integrity.
3. P1-2 exact operation binding.
4. P1-3 live agent initialization.
5. P1-4 independent owner authorization or an explicit fail-closed block.
6. P2-1 unified configuration.
7. P2-2 and P2-4 bounded local and remote reads.
8. P2-3 application and execution isolation.
9. P2-5 honest test evidence.
10. P2-6 actual redaction and packaging hygiene.
11. P2-7 stop/deploy synchronization.
12. P2-8 live Sprite smoke authorization.

Adjust ordering only when a real dependency requires it. Explain the dependency rather than silently changing scope.

For each correction:

- Keep the diff narrow.
- Preserve stable contracts where possible.
- Introduce no unnecessary abstraction.
- Reuse existing security primitives.
- Add tests at the correct package and integration boundaries.
- Retain the original adversarial probe as a permanent regression test where practical.

## 7. Mandatory verification

Use the six existing probes from `/tmp/p42probe/` as the initial regression baseline.

Do not rely on these temporary probes alone. Convert their essential invariants into permanent repository tests.

For every P1/P2:

- Demonstrate the original failure before the fix where safe.
- Demonstrate refusal or correct behavior after the fix.
- Test relevant negative and adversarial cases.
- Verify that normal legitimate behavior still works.

Run:

- `gofmt`
- `go vet ./...`
- `go build ./...`
- All affected package suites.
- The complete non-destructive repository test suite where feasible.
- Existing CLI contract and golden tests.
- Relevant race tests.
- The full original six-probe regression set.
- Additional regression tests for newly discovered root causes.

No DB-backed destructive tests, migrations or external operations.

Report pre-existing flakes honestly; do not hide them by weakening tests or repeatedly rerunning until green.

## 8. Evidence and documentation

Produce:

`docs/prompt42-remediation-evidence.md`

For each finding include:

- Finding ID and original severity.
- Root cause.
- Actual files changed.
- Architectural invariant restored.
- Tests added.
- Original adversarial reproduction result.
- Post-fix reproduction result.
- Verification commands and results.
- Remaining limitations.
- Whether the finding is genuinely closed.

Update relevant evidence or runbooks when earlier wording was inaccurate.

Do not rewrite the original adversarial report. Preserve it as the historical record of the defects discovered.

## 9. Final acceptance criteria

The remediation is complete only when:

- All four P1s are genuinely fixed or P1-4 remains explicitly unresolved with live mutations blocked.
- All eight P2s are fixed and independently verified.
- No correction bypasses or weakens existing security controls.
- All original adversarial probes pass against the corrected implementation.
- New permanent regression tests prove the underlying invariants.
- Existing legitimate workflows remain functional.
- The CLI, approval, configuration, deployment and execution contracts remain coherent.
- The architecture has not been redesigned or unnecessarily expanded.
- No live operations, commits, pushes or deployments have occurred.

Give two independent final verdicts:

**Implementation integrity:** APPROVED or NOT APPROVED.

**Live-validation readiness:** GO, CONDITIONAL GO or NO-GO.

Do not approve live operations merely because all local tests pass. P1-4 requires genuine independent human authorization, not another successful PTY test.

## 10. Final instruction

The objective is to make the existing Miniapp Studio implementation trustworthy, not to create a different Miniapp Studio.

Protect the architecture. Fix the causes. Prove the invariants.

**Do not patch symptoms. Do not weaken security. Do not expand scope. Do not claim success without evidence.**

My recommendation is to have the agent execute this increment and return the evidence report **before any live Sprite, Connector, or OpenCode authorization**. In particular, P1-4 must remain a hard stop until independent human authorization is genuinely established.