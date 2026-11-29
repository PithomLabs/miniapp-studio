I recommend one comprehensive adversarial review covering **the original CLI architecture, Prompt41 implementation (S1–S8), and the completed configuration/default-model/Sprite-smoke work**.

The objective is not to generate another architecture proposal. It is to discover whether the implementation actually preserves the contracts we agreed on, identify hidden security or correctness failures, and determine whether the POC is ready for owner-authorized live validation.

# Adversarial Architecture and Implementation Review — Miniapp Studio

## Role

Act as a principal software architect, senior Go engineer, and adversarial application-security reviewer conducting an independent review of the Miniapp Studio repository.

Review the complete evolution from the original CLI-native Studio design through Prompt41 (S1–S8) and the subsequent configuration/default-model/Sprite-smoke implementation.

Be skeptical. Do not accept implementation reports, passing tests, architecture documents, or previous approvals as proof that the actual implementation is correct.

Your responsibility is to establish whether the architecture, code, security boundaries, CLI contracts, deployment lifecycle, and operational behavior agree.

**This is a review, not an implementation task. Do not modify code, rewrite architecture, commit, push, deploy, provision resources, or execute live operations.**

## 1. Review objectives

Establish whether Miniapp Studio is genuinely:

- A local-first, CLI-native control plane and factory for generating and governing business miniapps.
- Usable by non-technical business owners through a conversational OPS experience.
- A stable machine interface that coding agents can use throughout the entire lifecycle.
- Safe against untrusted agent-generated instructions, specifications, workspace artifacts, and execution environments.
- Capable of validating, approving, deploying, executing, monitoring, stopping, and rolling back a miniapp through one coherent lifecycle.
- Honest about the distinction between implemented functionality, simulated behavior, substrate capabilities, and deferred roadmap items.

Identify foundational architectural defects, security vulnerabilities, incorrect assumptions, race conditions, misleading behavior, missing regression tests, and violations of previously agreed invariants.

## 2. Source material to inspect

Read the relevant repository documentation, design decisions, implementation plans, evidence reports, source code, tests, schemas, and configuration.

At minimum inspect:

- Original Studio CLI architecture and product-design documents.
- `plans/prompt41.md` and `plans/prompt41_addendum.md`.
- `plans/app_category_guidelines.md`.
- `plans/hearth.md`.
- `plans/config.md`.
- `docs/secrets.md`, `docs/broker.md`, and relevant development/runbook documentation.
- All available Prompt41 phase evidence reports: S1 through S8.
- All relevant F35 decisions and security dispositions.
- CLI command dispatch, envelope definitions, error codes, spec, generator, wizard, approval, admission, testing, deployment, execution, and configuration packages.
- Taskfiles, scripts, Fly integration, database migrations, service entrypoints, and test fixtures.

Inspect the actual implementation, not just the evidence reports.

Where a document describes a requirement, trace it into the code and tests. Where an evidence report claims something is complete, independently verify the claim.

Do not silently resolve conflicting documents by choosing whichever version is more convenient. Identify the authoritative decision and report unresolved inconsistencies.

## 3. Foundational architecture and product boundaries

Evaluate whether the architecture preserves these distinctions.

### Studio, miniapps, primitives, and agents

- Studio is the trusted factory and governance control plane.
- Miniapps are focused, reusable business capabilities with explicit contracts and permissions.
- Primitives are internal technical building blocks, not business capabilities.
- Coding agents and reasoning systems help generate and operate miniapps but never become authoritative policy or approval engines.

Verify that non-technical owners describe outcomes rather than select triggers, connector operations, transformations, execution classes, database details, or other low-level implementation mechanisms.

Check that Studio resolves business capabilities to registered and validated primitives, rejects unregistered primitive usage, and prevents primitive identifiers from leaking into OPS output.

Inspect whether DEV/agent mode exposes sufficient machine-readable information without compromising authoritative controls.

### Trust and runtime boundaries

Verify the separation between:

- Trusted Studio control plane.
- Local coding-agent workspace.
- Untrusted generated code and agent execution.
- Trusted deployment broker.
- Remote Fly Sprites.
- Authoritative Neon/PostgreSQL persistence.
- Sprites Connector gateway and provider credentials.

A compromised agent or Sprite must not gain authority over Studio, another tenant, another Sprite, approval records, deployment credentials, or authoritative persistence.

Check that agents cannot assign themselves permissions, broaden their scope, approve their own changes, or bypass broker-controlled operations.

Do not assume a Sprite URL is authentication or that platform-level isolation automatically protects application-level endpoints.

## 4. CLI contract and lifecycle

Review all 14 live `studio app` verbs and the surrounding `dev` commands.

Verify:

- Stable JSON envelopes and additive compatibility.
- Predictable exit codes and typed error handling.
- Correct `next_action` semantics.
- Pure JSON stdout in machine mode.
- Diagnostic and conversational output separated appropriately.
- OPS and DEV/agent experiences remain distinct.
- No verb reports success before its operation actually succeeds.
- Invalid transitions and incomplete operations fail clearly.
- State derivation does not invent success from missing evidence.
- Commands behave consistently under retries, interruption, cancellation, EOF, malformed input, and process restart.
- Scripts and agents can invoke the CLI without relying on undocumented terminal behavior.
- CLI contract evolution does not silently break existing consumers.

Examine all lifecycle transitions:

`init → generate → validate → test → review → approve → deploy → run → status → logs → stop → rollback`

Check for inconsistent state, missing transitions, stale evidence, incorrect retries, misleading status, and operations that can bypass required predecessors.

Verify the standalone `generate` behavior, initialization requirements, overwrite protection, and failure semantics.

## 5. Specification, generation, and capability integrity

Inspect the MiniappSpec contract and its complete lifecycle.

Verify:

- Strict parsing and validation.
- Canonical hashing and digest stability.
- Provenance and generator-version recording.
- Exactly one correctly named generation artifact.
- Digest and artifact identity verification.
- Rejection of malformed, oversized, ambiguous, duplicate, or unexpected artifacts.
- Correct timeout, cancellation, and failed-session handling.
- Credential redaction before prompt embedding.
- Secret scanning of generated output.
- Generator input/output boundaries.
- Deterministic behavior where determinism is claimed.

Confirm that generation uses the existing gateway builder lane rather than an undocumented parallel LLM path.

Check whether agent questions, ambiguous requests, and incomplete generation are surfaced correctly to the OPS wizard and machine interface.

Verify the difference between declarative miniapp generation and executable-code generation. The current POC is declaration-first; do not incorrectly assume arbitrary generated Go is already supported.

## 6. Execution classification and policy enforcement

Inspect the Class A–D execution model.

Verify that:

- Class A: synchronous request operation.
- Class B: independently retryable one-shot background job.
- Class C: bounded batch or multistep operation.
- Class D: durable business workflow.

Execution classification must remain independent of:

- Effect/consequence risk.
- Trust mode.
- Placement.
- Tenant and capability scope.

Test whether the system rejects attempts to collapse these dimensions into one another.

In particular, verify that a Class-A write can still require approval, and a Class-D read-only operation does not automatically require effect approval.

Confirm that admission decisions are deterministic and authoritative rather than delegated to an LLM.

## 7. Approval and authorization security

Adversarially examine the complete D3 approval implementation.

Verify that approval binds the exact:

- Application identity.
- Specification digest.
- Executable bundle/artifact digest where applicable.
- Deployment target.
- Operation.
- Canonical effective permissions.
- Relevant tool/version inputs.

Check:

- TTY requirement.
- Independent workspace-owner verification.
- Exact confirmation matching.
- Single-attempt behavior.
- Missing, corrupt, tampered, replaced, or overwritten owner records.
- Approval invalidation on every material change.
- Verification against live inputs, not cached or caller-controlled assertions.
- Cross-application and cross-target approval substitution.
- Approval replay.
- Concurrent approval consumption.
- Failed verification behavior.
- Flock and cross-process serialization.
- Atomic verify-and-consume semantics.
- Failure receipts and claim-burning behavior.
- Race conditions and time-of-check/time-of-use gaps.

A failed attempt must never authorize a later unintended operation.

Distinguish TTY presence from actual owner authentication. A malicious process running under the same UID remains a documented residual in the Tracker F-01 class; assess its actual implications without inventing a new authentication project.

## 8. Testing, dry-run, and evidence integrity

Inspect the complete `testrun` implementation.

Verify:

- Workflow-by-fixture execution.
- Value-based expectation comparison.
- Workflow-scoped fixture correctness.
- Hand-verified golden expectations.
- Empty-result and loop behavior.
- Dry-run action listings.
- Failure diagnostics.
- Report persistence and permission modes.
- Specification-digest freshness.
- Stale report detection.
- Coverage gap reporting.
- Verdict semantics.

The four evidence levels must remain distinct:

1. Fixture.
2. Read-only.
3. Dry-run.
4. Live-effect.

A fixture result must never be represented as a live observation.

Verify that the dry-run engine has no unintended network or consequential-operation path.

Confirm that the CLI accurately reports unavailable read-only testing and G-01-blocked live effects.

Do not elevate the known `rows:null` cosmetic issue into a foundational blocker unless it demonstrates an actual semantic correctness problem.

## 9. Local artifact packaging and deployment broker

This is a critical security review.

Inspect the actual S7/S8 implementation rather than assuming the Hearth model was correctly transferred.

Verify:

- Deterministic packaging from the actual local workspace.
- Inclusion of eligible uncommitted and untracked files.
- Git being optional rather than a hidden deployment dependency.
- Strict allowlisted packaging.
- Exclusion of credentials, `.git`, owner records, approvals, sessions, and unrelated workspace data.
- Correct artifact and bundle digests.
- Per-file verification.
- No symlink or path traversal attacks.
- No shell interpolation of untrusted data.
- Fixed argv in the Sprite backend.
- Target and path validation.
- Trusted broker ownership of deployment credentials.
- Agent-facing deployment requests separated from actual remote mutations.
- Serialization of deployments per target.
- Immutable release directories.
- Atomic release activation.
- Correct service registration.
- Identity-aware health checks.
- Failure-stage receipts.
- Stop and rollback bound to actual deployed release records.
- Kill-switch operation remaining possible despite subsequent workspace drift.
- Correct recovery after partial deployment, failed health checks, interruption, and concurrent requests.

Determine whether a broker can be tricked into transferring or activating a different artifact than the one approved.

Inspect whether the exact artifact being executed is the artifact that was authorized.

The POC intentionally ships declarations (`miniappspec.json` and `intent.md`), not arbitrary Go executables. Confirm the implementation and evidence consistently reflect this limitation.

The machine deployment target has no driver and must fail honestly.

## 10. Remote execution and service lifecycle

Inspect `run-release` and its runtime contract.

Verify that:

- The deployed release identity is independently checked.
- Release bytes hash to the released digest before interpretation.
- Tampering is rejected before execution.
- The spec, release manifest, admission decision, and fixture inputs cannot silently diverge.
- Unknown releases, workflows, fixtures, and malformed inputs fail safely.
- Run identifiers and history are trustworthy.
- Status derives lifecycle state from authoritative evidence and receipts.
- Remote Sprite status limitations are clearly communicated.
- Logs and runs correspond to actual run records rather than fabricated output.
- Stop and rollback remain correctly bound to deployed releases.

Do not describe fixture-backed interpretation as live arbitrary-code execution.

## 11. Sprites and deployment architecture

Check whether the implementation follows the agreed deployment model:

- Studio and its trusted broker remain outside the untrusted Sprite execution environment.
- Local code is packaged by Studio and transferred directly to the intended Sprite.
- GitHub is optional source control, not a mandatory deployment intermediary.
- Fly Sprite credentials remain in the trusted broker.
- Sprites do not receive broad organization credentials or raw provider credentials.
- The Sprite does not independently control authoritative Studio state.
- Hearth-inspired release identity, atomic activation, and health checks are preserved.
- Application-level security is not delegated solely to a private Sprite URL or edge authentication.

Distinguish the implemented local filesystem/SpriteDouble proofs from actual live Fly deployment.

No live Sprite operation is authorized by this review.

## 12. Configuration, secrets, default model, and Sprite smoke

Review the completed configuration implementation and `docs/secrets.md` against the actual source code.

### Secrets registry

Verify the single-registry, single-parser, single-loader contract.

Check:

- Variable registration and uniqueness.
- Deployment versus tenant scope.
- Secret versus ordinary configuration sensitivity.
- Rotation classification.
- Consumer and environment declarations.
- Structural rejection of secret defaults.
- Source precedence.
- Duplicate-source conflict rejection.
- Secret CLI-flag refusal.
- Strict dotenv parsing and size limits.
- File permission enforcement.
- Fail-closed handling of legacy insecure files.
- Secret values never printed in diagnostics, receipts, reports, or logs.

Inspect the real redaction boundaries. `redactDSN` and `RedactSpans` are scoped redactors, not universal secret detectors. Ensure no component relies on them for guarantees they do not provide.

Pay particular attention to `*_FILE` variables: the variable may contain an ordinary path, but the file it references contains sensitive data. Verify the actual file provisioning, permission auditing, ownership, lifecycle, and Fly behavior rather than confusing path sensitivity with file-content sensitivity.

### Fly mapping

Independently verify that every registry entry has a correct deployment destination.

Check that:

- Every secret is explicitly mapped to the appropriate Fly secret mechanism.
- Ordinary config is plain environment configuration.
- Mounted secret files are actually provisioned and secured as documented.
- No local-only file assumption breaks Fly boot.
- Environment-only boot tests genuinely exercise all relevant consumers.
- No required setting is silently omitted from production configuration.

### Default model

Verify:

- `STUDIO_DEFAULT_MODEL` is registered and has one authoritative default.
- `models.Resolve` and `Valid` are correct.
- All applicable generation/build/agent entrypoints resolve missing model input through one choke point.
- Stored model identifiers are never unintentionally empty.
- Explicit `--model` overrides work.
- Invalid model identifiers fail before work begins.
- The OpenRouter API key is optional for unrelated database-only operations.
- Requested and actual model identity are not confused.

`openrouter/free` is a router, not a fixed model. Do not claim a guaranteed actual model, context length, latency, or availability merely because the router has advertised capabilities.

The requested-versus-actual model capture is documented as a follow-up where no inference response path exists. Confirm this is represented honestly.

### Doctor and Sprite smoke

Verify the `dev doctor --surface db|llm|sprite|all` behavior.

Missing credentials for one surface must not unnecessarily block unrelated surfaces.

Diagnostics must identify missing configuration and actionable remediation without disclosing values.

Verify `dev sprite-smoke`:

- Provisions a uniquely named Sprite.
- Executes the expected command.
- Checks exact output.
- Destroys only the Sprite created by that invocation.
- Destroys it even after failure.
- Produces a secret-free receipt.
- Has adequate fake-backed sequence and failure tests.
- Cannot accidentally become an unguarded production deployment path.

Live smoke execution remains a separate owner-terminal authorization.

## 13. Database, tenancy, and persistence boundaries

Review whether the CLI and its integrations preserve existing Neon/PostgreSQL authority.

Verify:

- Tenant isolation.
- RLS and tenant-resolution assumptions.
- Authoritative writes remain Studio-controlled.
- Sprite execution cannot directly mutate authoritative governance data.
- Approval, deployment, activity and evidence records remain trustworthy.
- Existing F35 and other frozen security boundaries have not been bypassed.
- No accidental dependency on a file-backed Sprite state store has replaced authoritative Neon persistence.

Do not redesign the database or introduce new infrastructure merely because another approach is possible.

## 14. Operational correctness and regression risk

Look beyond individual package tests.

Identify:

- Dead code and obsolete stubs.
- Duplicate implementations.
- Divergent sources of truth.
- Hidden environmental dependencies.
- Incorrect error handling.
- Resource leaks.
- Missing cancellation propagation.
- Permission and ownership inconsistencies.
- Unreliable service restarts.
- Non-atomic filesystem operations.
- Unsafe cleanup behavior.
- Unbounded retries.
- Misleading receipts.
- Inadequate recovery after crashes.
- Cross-platform assumptions.
- Test doubles that do not faithfully model production behavior.

Review Taskfiles and developer workflows to ensure commands are safe, predictable, and do not unexpectedly execute live operations.

Check whether tests genuinely exercise the relevant security invariant or merely test an implementation helper in isolation.

## 15. Mandatory adversarial scenarios

At minimum, reason through and test where safe:

- Agent attempts to expose a primitive through OPS output.
- Agent generates an unregistered primitive.
- Agent submits an invalid or oversized specification.
- Agent submits multiple artifacts or a wrong artifact path.
- Agent embeds credential-shaped content in intent or output.
- Workspace is modified after approval.
- Bundle contents change after approval.
- Approval is replayed across operations or targets.
- Two deployment requests race to consume one approval.
- A failed verification is retried.
- A malicious local process attempts same-UID interference.
- A symlink points outside the approved workspace.
- A filename contains traversal or unexpected control characters.
- A remote transfer is incomplete or corrupted.
- An activated release fails its health check.
- A deployment crashes between transfer and activation.
- A kill switch is invoked after workspace contents change.
- Rollback references a missing or replaced release.
- An attacker tries to make status report success using incomplete receipts.
- A fixture result is presented as live evidence.
- Missing OpenRouter credentials break a database-only command.
- Conflicting environment, dotenv, and file sources are silently accepted.
- A secret-bearing file has permissive mode bits.
- A smoke failure leaves an orphaned Sprite.
- A model resolver silently stores an empty or invalid model.

Add further cases where the implementation suggests additional attack surfaces.

## 16. Execution rules

This review is read-only.

Permitted:

- Inspect repository files, source, documentation, tests, schemas, history, and local test results.
- Run non-destructive local formatting checks, builds, static analysis, and safe focused tests.
- Use isolated temporary test fixtures when necessary.

Forbidden without explicit owner authorization:

- Live Fly Sprite provisioning, deployment, execution, stop, rollback, or destruction.
- Live Connector operations.
- Live OpenCode/OpenRouter requests.
- Secret rotation or credential modification.
- Database migrations or destructive DB tests.
- Commits, pushes, deployments, or modifications to the working tree.
- Any operation that changes external state.

Never print, expose, copy into reports, or otherwise disclose secret values.

If a verification requires external access or owner action, document the exact missing proof and the safest way to obtain it. Do not perform it.

Do not modify files to make tests pass. Do not repair issues during the review.

## 17. Finding classification

Classify findings:

- **P0 — Critical:** Immediate compromise, cross-tenant exposure, unauthorized consequential operations, or fundamental corruption of authority.
- **P1 — High:** Serious security, correctness, integrity, or lifecycle failure that prevents safe production/live validation.
- **P2 — Medium:** Material defect, missing invariant, unreliable behavior, or significant regression risk with bounded impact.
- **P3 — Low:** Non-blocking technical debt, cosmetic issue, documentation mismatch, or deferred usability improvement.

For every finding provide:

1. Unique finding ID.
2. Severity.
3. Exact source location (file and line).
4. Violated architectural or security invariant.
5. Concrete failure or attack scenario.
6. Reproduction steps or a specific missing regression test.
7. Actual impact.
8. Smallest durable remediation.
9. Confidence: proven, strongly indicated, or unverified.

Do not report generic best practices as findings.

Do not inflate severity. A hypothetical attack without a reachable path is not a proven vulnerability.

Distinguish actual defects from intentionally documented POC limitations.

## 18. Final deliverables

Produce a review report with these sections:

1. Executive verdict.
2. Architecture integrity assessment.
3. CLI and lifecycle contract assessment.
4. Security and trust-boundary assessment.
5. Generation, specification, and capability/primitive separation.
6. Approval and deployment-broker assessment.
7. Runtime, testing, and evidence-integrity assessment.
8. Configuration, secrets, default-model, and Sprite-smoke assessment.
9. Regression and test-coverage assessment.
10. Prioritized findings register.
11. Verified invariants and supporting evidence.
12. Unverified claims and owner-gated live checks.
13. Intentionally accepted POC limitations.
14. Minimum remediation plan, ordered by dependency and severity.
15. Final go/no-go recommendation.

Include a traceability matrix mapping:

- Original architectural requirements.
- Prompt41 success criteria.
- S1–S8 phase requirements.
- Configuration-plan success criteria.
- Actual code locations.
- Tests proving each requirement.
- Verification status.

## 19. Final decision

Give two separate verdicts:

**A. Implementation integrity**

Is the local POC internally coherent, correctly implemented, secure within its documented trust model, and supported by credible regression evidence?

**B. Live-validation readiness**

Is the system safe to begin separately owner-authorized live OpenCode, Sprite, and Connector validation?

Use one of:

- GO.
- CONDITIONAL GO — with explicitly enumerated blocking conditions.
- NO-GO — foundational or security blockers remain.

Do not equate passing tests with live integration proof.

Do not recommend redesigning the architecture unless a demonstrated foundational defect makes the existing architecture unsound.

Do not introduce additional features, abstractions, frameworks, infrastructure, or roadmap scope as a substitute for fixing actual defects.

**Guiding principle: Solve the underlying problem, not merely the immediate symptom. Preserve sound architectural decisions. Identify root causes, prove invariants, and recommend the smallest durable correction.**

The goal is an honest, evidence-based adversarial assessment of the Studio implementation as it exists today.

### **My recommendation**

Have the coding agent produce the report first, without making fixes. Then review the P0/P1 findings before authorizing any live operations.

One especially important area is the distinction between **declarative fixture-backed execution and actual live executable behavior**. The review must preserve that distinction rather than allowing the complete lifecycle test to create a false impression of production readiness.