# Scoped Adversarial Code Review — G2-01 Factor III and G1 Remediation Closure

## 1. Assignment and objective

Act as an independent senior Go systems architect, application-security engineer, and adversarial code reviewer.

Conduct a focused, evidence-driven review of:

1. The completed **V0-G2-01 — Factor III configuration closure**.
2. The claimed completion of the ten G1 adversarial-review remediations, F1–F10.
3. Whether the resulting implementation provides a sound, secure foundation for proceeding to **V0-G2-02 — Mint-caller design and Role 2b effect-boundary wiring**.

The implementing agent reports that G2-01 and all ten G1 remediations have been completed and committed. Independently verify the actual implementation, commit lineage, tests, pinned test-count gates, and evidence.

This is a bounded review. It is not a redesign of the framework, a repeat of the complete G1 review, or a full V3 adversarial review.

**Your review is read-only. Do not modify source code, tests, configuration, Taskfiles, CI, documentation, trackers, or evidence. Do not commit, push, merge, deploy, provision resources, or issue credentials.**

Your final purpose is to answer:

- Is G2-01 actually complete against V3?
- Are F1–F10 genuinely corrected, tested, and protected against regression?
- Does the new configuration implementation introduce security or compatibility weaknesses?
- Is the G2-01-to-G2-02 handoff architecturally sound?
- Can implementation proceed to G2-02 without further human intervention?

## 2. Governing project architecture

The governing implementation baseline is:

**Miniapp Studio v0.2.0 — Implementation Plan V3**

Supporting design specification:

**`capability.md` — Miniapp Studio Capability and Framework-Managed Operations Guidelines**

Also use the repository's current canonical `AGENTS.md`, relevant role-boundary instructions, ADR-0017, Kernel K1–K8 documentation, approved G1/G2 implementation cards, and the current tracker.

V3 supersedes V2 as the implementation baseline. V1 and V2 remain historical records. The owner-approved PG18-only decision remains in force; PG19 is deferred.

### 2.1 What Miniapp Studio is

Miniapp Studio is a reusable, framework-only Go project. It provides typed APIs, application lifecycle facilities, Capabilities, durable Effect mechanisms, configuration, credential boundaries, admission, policy enforcement, deployment adapters, and conformance.

It is not:
- A hosted Studio control plane.
- A hosted coding-agent platform.
- A Builder or remote coding workspace.
- A third numbered application role.
- An application-owned business database or hosted credential service.

External coding agents work in their own normal development environments. They are not Role 2a.

### 2.2 Application roles and authority

There are exactly two numbered application roles:

**Role 2a — bounded conversational-agent runtime**
- Interprets customer language and produces proposals.
- Uses only approved model access and explicitly declared tools.
- Has no direct database access, unrestricted business-provider credentials, grant-minting authority, or business-effect authority.
- Uses a dedicated persistent Fly Sprite when deployed.

**Role 2b — deterministic business authority/Core**
- Owns authoritative Miniapp business state.
- Owns authorization of consequential operations.
- Controls database access, grants, broker, provider Connections, durable Effects, fencing, budgets, receipts, and reconciliation.
- Runs on Fly Machines with Neon PostgreSQL when deployed.

**UI/Edge** is non-authoritative ingress and presentation. It has no direct database or business-effect authority.

The framework itself is not a numbered role.

### 2.3 Framework Capability System

The framework-provided operating model has three distinct layers:

- **Layer 1 — Framework-managed lifecycle:** configuration, bootstrap, database-pool lifecycle, readiness, telemetry, graceful shutdown, River worker lifecycle, and explicit administrative migration facilities.
- **Layer 2 — Typed Capabilities:** discoverable, versioned, governed operations requested through supported APIs. A declaration describes what is available; it does not grant authorization.
- **Layer 3 — Durable Effects:** the existing Effect protocol for consequential, asynchronous, externally dispatched, or uncertain operations.

Do not conflate a Capability with a grant, Effect, provider adapter, permission string, package import, or the `spec/primitives.go` primitive-kind registry.

A consequential Capability uses the existing Effect authority. No second dispatch, outbox, workflow, or execution engine is permitted.

### 2.4 Infrastructure and Kernel constraints

- Fly.io is the approved compute/PaaS provider.
- Neon is the hosted PostgreSQL provider.
- Docker PostgreSQL 18 is the required local DB lane.
- PG19 is deferred and must not be reintroduced as a v0.2.0 requirement.
- Fly Managed Postgres and other PaaS/DBaaS providers remain prohibited.
- `sslmode=verify-full` and the approved `dbenv.Pool` path remain mandatory.
- Kernel K1–K8 is closed. No K9, second persistence adapter, or provider-specific Kernel behavior.

## 3. Review target and reported commit history

Inspect the actual worktree:

`/home/chaschel/Documents/go/worktrees/studio-v02-impl`

Expected branch:

`vision/v02-impl`

Do not assume the expected HEAD. Record the actual repository root, remote, branch, HEAD, dirty worktree, and current tracker location before reviewing.

The reported implementation commits are:

### G2-01
- `8666cea` — Factor III configuration closure, 16 files.

### G1 remediations
- `0b72fed` — F1/F2: dispatch reconciliation and legal state-transition enforcement.
- `b521485` — F5/F10: identity site-string coverage and host-bind version enforcement.
- `abe25b5` — F6/F7/F4/F9: Kernel root freeze, SDK enumeration, alias-proof River gate, catalogue-lock correction.
- `2e93eb1` — F3/F8: sweep disposition and Kernel import pin wired into CI.

### Earlier G1 context
- `690044f` — API versioning scheme.
- The original G1 implementation and G1-11 Capability contract are in the history preceding these remediation commits.

Verify the actual commit ancestry and changed files. Do not assume the commit descriptions accurately characterize the code.

## 4. G2-01 — Factor III configuration closure

V3 §9 requires the complete Factor III configuration contract. The implementation owner is `t1/config`.

The implementing agent reports all 14 items complete, including:

- Versioned configuration specifications with strict semantic-version validation.
- `PREFIX_NAME` UPPER_SNAKE naming with `__` nested configuration.
- Seven typed field kinds, including enum, bounds, and format validation.
- Typed getters.
- Unknown-key rejection.
- Opaque secret references.
- Provenance records with a redacted-only digest.
- Explicit Reload allowlist.
- Downgrade refusal.
- Role 2a authority prohibition through `CheckRole`.
- Cross-field validation.
- Admission rules for app-local `.env` files and secret defaults.
- A framework self-guard.

The reported implementation also states:
- `Get` refuses secret values.
- `Ref` passes opaque references to the broker/grants boundary.
- Item-12's role-sensitive admission binding awaits the G4 manifest role because no authoritative role signal exists yet. This dependency is declared rather than fabricated.

### 4.1 Inspect the complete configuration contract

Use the canonical V3 §9 and V0-G2-01 card as the authoritative checklist for all 14 items. Do not replace the approved checklist with a newly invented interpretation.

Inspect the actual implementation in `t1/config`, its callers, tests, admission code, and relevant runtime consumers.

Verify the following areas:

**A. Schema versioning and compatibility**
- `Spec.Version` has strict semantic-version validation.
- Malformed versions, ambiguous forms, unsupported versions, and invalid downgrade transitions fail closed.
- Compatibility and downgrade behavior is deterministic.
- Schema-version handling is not confused with API generation or per-operation versions.
- Error reporting does not leak secret values.

**B. Naming and environment mapping**
- Environment names obey the UPPER_SNAKE contract.
- `__` nesting is interpreted unambiguously.
- Invalid names are rejected.
- Case changes, duplicate mappings, ambiguous nesting, and collisions cannot silently produce unexpected configuration.
- The application reads process environment through the approved loader.
- The launcher/tooling may project a local `.env` file, but an application must not silently merge `.env` itself.

**C. Seven typed field kinds**
- Inspect all seven actual field kinds and their parser/validator implementations.
- Verify correct type conversion and validation for each.
- Check enum membership, numeric/string bounds, formats, duration, URL, port, and other applicable constraints.
- Reject malformed input rather than silently coercing or substituting values.
- Ensure zero values, empty values, defaults, and missing values have deliberate semantics.
- Verify that invalid values cannot bypass validation through an alternate getter or loader path.

**D. Typed getters and unknown keys**
- Getter type safety is enforced.
- Wrong-type access fails predictably.
- Unknown configuration keys are rejected.
- No silent acceptance of misspelled or unsupported configuration keys.
- Getter errors and validation errors do not reveal secrets.

**E. Secret references and custody**
- Secret values cannot be retrieved through ordinary `Get`.
- `Ref` exposes only an opaque reference, not a secret value.
- Resolution is deferred to the authorized broker/grants boundary.
- Role 2a cannot receive Neon credentials or unrestricted business-provider credentials.
- There is no accidental secret fallback, stringification, formatting, logging, serialization, or digest leakage.
- Secret fields cannot have unsafe defaults.
- A declaration/reference does not itself grant permission or resolve a credential.

**F. Provenance and digest**
- Provenance includes the applicable schema version, environment/profile, source, and non-secret digest as required by V3.
- Digest derivation uses only the approved redacted/non-secret representation.
- Secret plaintext and sensitive credential material never enter provenance, logs, task payloads, or evidence.
- The digest is deterministic for the same approved configuration state.
- The implementation does not create a low-entropy secret-hash oracle or leak sensitive values through error messages.
- Provenance accurately distinguishes configuration source and schema identity.

**G. Reload and rotation**
- Reload is disabled by default except for an explicit allowlist.
- Non-allowlisted settings cannot be hot-reloaded.
- Policy identity, workload identity, fencing identity, and other security-critical settings are not silently hot-reloaded.
- Reload cannot create partially updated snapshots or inconsistent readers.
- Rotation uses the approved broker/reference resolution path.
- The connection pool is re-resolved, drained, and refreshed according to the approved lifecycle.
- Fencing keys remain unrotated as specified.
- Cancellation, concurrent reload, failed resolution, and rotation races do not leave a partially applied state.

**H. Role-specific authority**
- `CheckRole` correctly rejects Role 2a configuration that declares DB access or other prohibited authority.
- UI/Edge remains non-authoritative.
- Role 2b's required configuration remains expressible through the canonical contract.
- Do not accept a caller-supplied role string as authenticated identity.
- Distinguish authoring-time declarations from authenticated runtime identity and grants.

**I. Cross-field validation and readiness**
- Cross-field constraints are actually executed by the approved validation path.
- All applicable errors are reported without leaking secrets.
- Invalid configuration prevents readiness.
- Validation order and results are deterministic.
- Partial configuration cannot create an invalid state that bypasses a cross-field rule.

**J. Admission and source hygiene**
- `config/no-dotenv` rejects application-owned `.env` usage through the intended enforcement path.
- `config/no-secret-default` rejects secret-bearing defaults through the intended enforcement path.
- Static analysis inspects the correct source tree/module scope.
- Known aliases or indirections do not trivially bypass a rule where the rule claims to detect them.
- Malformed/unparseable configuration constructs fail closed when required.
- Framework self-guard is actually wired into the relevant test or policy gate.
- Do not treat a test helper or documentation assertion as enforcement.

### 4.2 Item-12 and the G4 manifest role dependency

The implementing agent states that item-12's role-sensitive admission binding is deferred until the G4 manifest role exists.

Independently verify:

1. No authoritative role signal currently exists at the relevant admission stage.
2. The implementation has not invented a fake role or inferred identity unsafely.
3. The role-sensitive part is explicitly tracked as a dependency of the G4 role/manifest work.
4. The existing `CheckRole` and other present checks provide only the guarantees they can actually establish.
5. G2-01 is not falsely represented as having completed the deferred role-sensitive admission binding.
6. The remaining requirement will be tested in G4 and included in G3/G4/G6 release evidence as appropriate.

Do not recommend an unsafe early role signal merely to make the card appear complete.

Classify this accurately as completed, partially completed with a named dependency, or a genuine blocker. A planned future binding is not current proof.

## 5. G1 remediation closure — F1 through F10

The previous G1 exit adversarial review returned PASS WITH REMEDIATIONS and identified F1–F10. The implementing agent now reports all ten have landed in the four commits listed above.

Do not repeat the complete original G1 review. Verify that the precise defect identified by each finding has been corrected and that the fix remains protected at the current HEAD.

### F1 — ReconcileDispatch

Reported correction:
- Journal cross-check.
- Landed dispatch → replay.
- Never-seen dispatch → safe-to-dispatch.
- Unknowable dispatch → hold.
- Lost-race reload.
- Seven-leg PG18 battery green.

Verify:
- The journal and database evidence are reconciled correctly.
- A crash between decision and finish-mark is recoverable.
- A journal-confirmed operation is not redispatched.
- A truly never-seen operation can be safely dispatched.
- Unknowable state remains held.
- Lost CAS races reload current state and re-evaluate safely.
- Production callers use the correct reconciliation behavior.
- No blind redispatch or permanent silent hold is introduced.

### F2 — CasDispatch transition allowlist

Verify:
- `(from,to)` transition legality is enforced inside `CasDispatch`.
- Illegal transitions such as `Unknown → NotDispatched` are rejected.
- Callers cannot bypass the transition allowlist.
- Tests cover both legal and illegal transitions.

### F3 — River sweep split disposition

Reported correction:
- Sweep split recorded in the ruling.
- Kinds, queues, shapes, and current unwired status are pinned.
- A scan hole was discovered and fixed.

Verify:
- The durable-sweep and miniapp-flow-sweep responsibilities are explicitly distinguished.
- The ruling is accurate against the actual code and registration graph.
- Their different kinds, queues, tenant semantics, and payload shapes are not treated as interchangeable.
- Tests prevent accidental overlap when future production wiring is introduced.
- G4 cannot accidentally wire two workers for the same responsibility or leave work without an owner.

### F4 — Aliased River constructor gate

Verify:
- The River construction scan recognizes aliased imports, not merely literal `river.NewClient(` text.
- The import-path-scoped detection is consistent with the proven insert-gate approach.
- The deliberate alias fixture is rejected.
- The gate cannot silently be bypassed by renaming an import.

### F5 — Identity site-string bypass

Reported correction:
- Identity rule covers all 13 verb site arguments.
- Nineteen fixtures cover the rule.

Verify:
- Job, Command, Batch, and other affected verb hooks are included.
- Computed raw-string site values cannot bypass the intended logical identity rule.
- The rule preserves stable business identity and stable call-site identity.
- The fixtures demonstrate both accepted and rejected cases.
- No regression allows two logically identical operations to silently produce divergent Effect identities.

### F6 — Kernel root freeze

Verify:
- The Kernel root public package is included in its frozen surface.
- `kernel.Version` is covered.
- The previous skip/comment issue is corrected.
- The golden snapshot now detects an added or removed root export.

### F7 — SDK package enumeration

Verify:
- The SDK package-enumeration leg catches new subpackages.
- It is not invisible to root M13 or another package-count completeness gate.
- A deliberately added package would be detected by the check or its test fixture.
- Existing SDK public export snapshots remain complete.

### F8 — Kernel import pin and CI

Verify:
- Kernel's allowed production import set is actually enforced as stdlib + Kernel's own packages + pgx, according to the approved dependency contract.
- The check is wired into CI rather than existing as an unused local task.
- A forbidden import is rejected.
- `kernel:check` does not claim a broader guarantee than it actually enforces.

### F9 — catalogue-lock testdata correction

Verify:
- The G1-05-added `t1/testdata` directory no longer causes a false package-catalogue failure.
- The correction does not make catalogue-lock ignore legitimate Go packages.
- Either the check is correct and wired, or the obsolete check has been deliberately retired in favor of a canonical replacement.
- No silent weakening of package-inventory completeness occurs.

### F10 — Host-bind registry/version checks

Verify:
- All five relevant host bind functions perform registry-match and per-operation Version-floor checks.
- Flow, Job, Batch, and other applicable binding paths have consistent semantics.
- Contract generation and per-operation Version remain separate dimensions.
- Skew tests use faithful registry setups rather than accidentally failing for unrelated reasons.
- A mismatched registry or unsupported operation version fails/parks as specified.
- The implementation has not invented a global version ceiling.

## 6. Pinned test-count and evidence integrity

The implementing agent reported that previous count-pin arrears were reconciled and that all relevant suites now pass through the repository's pinned Taskfile tasks rather than bare `go test`.

Reported counts:

- Kernel: 202
- T1: 211
- Runtime: 55/242 as recorded in the relevant count-check outputs
- SDK: 29
- P7: 242/0/3
- Hermetic: 49/0

The agent also reports:
- 30/30 `t1/config` tests under `-race`.
- Full T1 and admission suites green.
- Seven-leg PG18 dispatch-reconciliation battery green.
- Full execa and execb PG18 suites green.
- F4/F6/F7/F9 mutation-proven.
- Kernel import pin wired into CI.

Independently inspect:
- Exact Taskfile targets used.
- Countcheck scripts and expected totals.
- Whether every claimed suite passed through the pinned task.
- Whether skip/fail/pass counts are interpreted correctly.
- Whether evidence paths and SHA references match current HEAD or an unchanged implementation commit.
- Whether CI wiring includes the new Kernel import pin.
- Whether narrow test claims are distinguished from complete module/test-gate claims.

A bare `go test` result is not a substitute for a pinned countcheck gate where the repository requires the latter.

Do not rerun every test in the repository without a reason. Run focused tests or pinned task targets when existing evidence is missing, stale, inconsistent, or tied to a different source state.

Distinguish:
- Hermetic/unit tests.
- Race tests.
- PG18 integration evidence.
- Static/admission tests.
- CI wiring verified statically versus CI actually observed.
- Hosted Neon/Fly evidence.

Do not claim hosted behavior based on local or fake-provider tests.

## 7. G2-02 readiness — design boundary

The next planned task is:

**V0-G2-02 — Mint-caller design and Role 2b effect-boundary wiring.**

V3 §12 and §19 establish that:
- Previous Mint callers were removed during G0.
- G2-02 must design the authoritative Mint caller at the Role 2b Effect boundary.
- The seven-row principal × credential × target matrix in the C4 credentials evidence governs the design.
- Broker/grants/lease tables live in the Miniapp's own database, operated by Role 2b.
- The framework supplies reusable table shapes and store logic over an injected pool.
- There is no Studio database or hosted credential service in v0.2.0.
- Role 2a does not receive raw business-provider credentials or broad infrastructure credentials.
- A declaration is not a grant; authorization is checked at the actual use/effect boundary.
- Do not introduce a second grant registry, broker, policy engine, Effect dispatcher, or execution authority.

For the G2-02 handoff, assess whether G2-01 provides reliable configuration primitives and secret-reference boundaries for that design.

Specifically inspect:
- Whether opaque secret references are usable by the trusted Role 2b broker/grant path without exposing secret values to app code or Role 2a.
- Whether config provenance and profile/environment semantics provide enough context for a trusted effect-boundary operation.
- Whether configuration reload/rotation behavior is compatible with grants, Connector credentials, pool refresh, and in-flight work.
- Whether any configuration state is improperly treated as proof of identity, role, authorization, or a valid grant.
- Whether G2-02 can proceed without requiring a redesign of G2-01.

**Do not implement G2-02. Do not design a new mint architecture during this review.** Identify prerequisites and any concrete contract gaps only.

## 8. Review boundaries

### In scope
- G2-01 Factor III code, tests, and evidence.
- G1 F1–F10 remediation code and regression protection.
- Pinned test-count integrity and CI gate wiring relevant to these changes.
- Configuration/secret/reference interactions with the planned G2-02 handoff.
- The explicit G4 role-manifest dependency for item-12.
- Whether the existing implementation can safely proceed to G2-02.

### Out of scope
- Repeating the full G1 architectural review.
- Re-reviewing G1-01 through G1-11 beyond the exact F1–F10 fixes and their interactions.
- Implementing G2-02.
- Reviewing or implementing G2-03 through G2-09.
- Full Capability catalog/admission/conformance review.
- Full API v3 agent-adherence review.
- Implementing the G3 framework contract manifest or Growth Gate.
- A full G3 integrated adversarial review.
- Downstream Miniapp business logic.
- Cosmetic refactoring, style preferences, speculative abstractions, or unrelated optimization.
- Hosted Fly/Neon operations or destructive resource changes.

The next full integrated adversarial review remains scheduled after G3. This scoped review must not duplicate it.

## 9. Adversarial approach

Do not merely read code and confirm that expected function names exist.

Try to falsify the claims through code paths and test evidence:
- Can invalid configuration be accepted through an alternate path?
- Can a secret value escape through a getter, error, formatter, provenance record, or digest?
- Can unknown fields or invalid versions pass?
- Can an unsafe setting be hot-reloaded?
- Can a downgrade create an incompatible snapshot?
- Can a Role 2a configuration declare DB or authority access?
- Can `.env` loading occur inside application code?
- Can a secret default bypass the admission rule?
- Can a computed identity site bypass the revised analyzer?
- Can an aliased River import bypass the sole-constructor gate?
- Can an illegal dispatch transition occur through `CasDispatch`?
- Can reconciliation turn an unknowable dispatch into a new dispatch?
- Can a future SDK package evade package enumeration?
- Can Kernel import a forbidden package despite CI?
- Can a bind skip registry matching or Version-floor checks?
- Can configuration/secret-reference behavior undermine the G2-02 effect-boundary mint?

Use only legitimate, non-mutating inspection and existing tests. Do not introduce mutation probes in the reviewed worktree or alter fixtures. If a mutation-based proof is necessary but cannot be run read-only, report the exact missing proof instead of modifying the repository.

Every finding must point to a concrete source file, function, test, task, CI workflow, or evidence record.

## 10. Finding severity

Use the following classifications:

**BLOCKER — structural or security-critical**

A demonstrated violation or missing guarantee that makes G2-01 unsafe, invalidates a frozen contract, exposes secrets, creates authority confusion, or makes G2-02 unsafe to start.

Examples:
- Secret plaintext can be retrieved or leaked through the public configuration API.
- Role 2a can acquire DB or business-provider credential authority.
- A required config validation or downgrade rule can be bypassed.
- Unknown dispatch can be blindly redispatched or illegal state transitions remain possible.
- Identity site strings can still bypass the required identity guarantee.
- A supposedly frozen package/export or dependency boundary can silently drift.
- G2-01 cannot support the approved G2-02 broker/effect-boundary integration without architectural rework.

**REMEDIATION — bounded defect or evidence gap**

A real issue that can be fixed within the accepted architecture without changing public ownership or adding a new subsystem.

State whether it must be fixed before G2-02 or may be tracked for a later gate.

**DEPENDENCY — explicitly deferred work**

A requirement intentionally assigned to a later gate, such as the role-sensitive admission binding awaiting the G4 manifest role.

Verify that it is genuinely assigned, has an owner/card/dependency, and cannot be mistaken for completed proof. A dependency is not automatically a blocker, but it must not disappear from the release criteria.

**OBSERVATION — non-blocking**

A useful note that neither violates the approved design nor justifies reopening completed work.

Do not inflate stylistic concerns, hypothetical risks, or preferences into blockers.

## 11. Required report

Return a concise but evidence-rich report in this structure.

### A. Review identity
- Repository/worktree:
- Remote:
- Branch:
- HEAD:
- Working-tree status:
- Canonical tracker:
- Reviewed commits:
- Review method and tools:

### B. Executive verdict

Choose exactly one:

- **PASS** — G2-01 and F1–F10 satisfy the reviewed criteria; proceed to G2-02.
- **PASS WITH REMEDIATIONS** — no structural blocker; list bounded remediations and clearly state whether G2-02 may proceed.
- **BLOCKED** — a demonstrated structural/security issue prevents safe progression.

Explain the verdict directly.

### C. G2-01 Factor III assessment

Provide a table covering all 14 canonical items from the approved card:

| Item | Requirement | Code inspected | Test/evidence | Verdict | Finding |
|---|---|---|---|---|---|

Do not collapse the 14 items into a single generic PASS. Use PASS, REMEDIATION, DEPENDENCY, BLOCKED, or NOT VERIFIED.

Include a separate explicit assessment of:
- Secret-reference custody.
- Provenance/digest safety.
- Reload/rotation semantics.
- Role 2a authority rejection.
- Admission rule effectiveness.
- Item-12/G4 manifest dependency.

### D. F1–F10 remediation assessment

Provide:

| Finding | Fix commit | Corrected code inspected | Regression protection | Verdict | Finding/reference |
|---|---|---|---|---|---|

State explicitly whether each original defect has been removed, not just whether a new test was added.

### E. Test-count and evidence assessment

Report actual pinned tasks, test totals, race results, PG18 evidence, countcheck status, CI wiring, and any mismatch between reported and independently verified results.

Do not label unavailable or unobserved evidence as PASS.

### F. Findings

For every finding provide:
- ID and severity.
- Exact file/function/test/task/evidence reference.
- V3 requirement.
- Concrete defect or missing evidence.
- Impact on G2-01 or G2-02.
- Smallest recommended correction.
- Whether it blocks G2-02.

If none, explicitly state that no structural blockers were identified.

### G. G2-02 readiness

Answer these questions directly:

1. Is G2-01 complete, partially complete with a deferred dependency, or blocked?
2. Are all F1–F10 remediations actually closed?
3. Can the implementation agent begin G2-02 immediately?
4. Which configuration and secret-reference guarantees can G2-02 safely depend on?
5. Are there any narrowly scoped prerequisites that must be resolved before G2-02?
6. Does the G4 role-manifest dependency remain correctly tracked?

### H. Review limits and unverified claims

Identify precisely which tests, CI executions, provider behaviors, concurrency conditions, or evidence could not be independently verified.

Never convert NOT-RUN or unavailable evidence into PASS.

## 12. Final instruction

The objective is autonomous, evidence-driven completion of Miniapp Studio v0.2.0.

The agent has already completed substantial G1 and G2-01 work. Preserve valid completed work and do not reopen accepted architecture without concrete evidence of a defect.

Focus on real security, correctness, compatibility, authority, and enforcement guarantees.

Do not cause unnecessary human escalation. Do not repeat broad reviews. Escalate only when a genuine owner decision or structural issue requires it.

If the review passes, explicitly recommend proceeding to:

**V0-G2-02 — Mint-caller design and Role 2b effect-boundary wiring.**

The review agent must remain read-only and must not implement G2-02.

The expected result is a precise, independently supported verdict that either clears the next task or identifies the smallest necessary correction.