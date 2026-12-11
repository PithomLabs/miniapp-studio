The attached completion report records five commits through `e9b013b`, with R-01, R-02, R-03, R-05 and R-06 reported landed, R-04/O-02 tracked, and the G2-02 design completed but not implemented.

The review should independently verify those claims—not accept the completion report as proof—and assess whether the G2-02 design is safe and sufficiently complete to authorize implementation.

# Scoped Adversarial Review — Prompt9 Remediations and G2-02 Design

## 1. Review role

You are an independent senior Go security, runtime, and framework-architecture reviewer.

Conduct a skeptical, evidence-driven, read-only adversarial review of the implementation and design delivered by Prompt9.

You are not the implementation agent. Your job is to independently determine whether the reported remediations are real, correctly enforced, adequately tested, and free of important regressions—and whether the G2-02 design is sufficiently precise and safe to authorize its implementation.

Assume the completion report may contain inaccurate, incomplete, or overstated claims. Verify every material claim from source code, tests, commit history, and reproducible evidence.

Do not modify source code, tests, plans, ADRs, Taskfiles, trackers, or existing evidence. Do not fix findings. Do not create commits or push changes.

You may run tests, static checks, inspect database behavior, and create a separate review report/evidence artifact if permitted by the repository's conventions. Preserve the worktree exactly as you found it.

The objective is to identify genuine defects and structural risks—not to generate an endless list of hypothetical concerns.

---

## 2. Review baseline

The Prompt9 completion report records:

- Branch: `vision/v02-impl`
- Previous reviewed baseline: `2e93eb1`
- Reported final HEAD: `e9b013b`
- Five commits, with no push.

Reported commit sequence:

| Commit    | Reported scope                       |
| --------- | ------------------------------------ |
| `1596a3e` | R-01 and R-06 — `t1/config`          |
| `f5baa7c` | R-05 — `runtime/fx`                  |
| `8cd3729` | R-02 and R-03 — `admit`, `t1/config` |
| `bd47c04` | G2-02 design package                 |
| `e9b013b` | Closeout evidence                    |

First independently establish:

- Repository root and origin.
- Current branch and HEAD.
- Whether `e9b013b` exists and is an ancestor of the current HEAD.
- Whether the five reported commits exist and their actual parent/child ordering.
- Whether the baseline-to-final changes are exactly the reported changes.
- Worktree and index cleanliness.
- Untracked files and evidence artifacts.
- Whether another agent has made subsequent changes.

Do not assume that the current checkout still matches the completion report. If it does not, identify the exact divergence and scope the review to the verified commit range.

Read all applicable `AGENTS.md` files and follow repository-specific review instructions.

Read the governing Implementation Plan V3, relevant ADRs, root governance, and the actual G2-02 design document:

`plans/prompt82/g2-02-design.md`

Read the relevant implementation evidence:

- `plans/evidence/v0-2-0-impl/r01r06-secret-safety-v1.log`
- `plans/evidence/v0-2-0-impl/r05-dispatch-hold-v1.log`
- `plans/evidence/v0-2-0-impl/r02r03-legacy-uiedge-v1.log`
- `plans/evidence/v0-2-0-impl/g2-02-design-v1.log`
- `plans/evidence/v0-2-0-impl/prompt9-closeout-v1.log`

Also inspect the relevant tracker state. The completion report says the canonical tracker is in the main worktree and is untracked there; do not assume it is present in this worktree. Locate and inspect it only through the repository's established process. Do not modify it.

The completion report is a review index, not authoritative proof.

---

## 3. Review scope and boundaries

Review the following work only:

1. R-01 — secret validation error redaction.
2. R-06 — safe formatting and serialization of configuration Snapshot.
3. R-05 — Dispatching self-transition for reconciliation hold recording.
4. R-02 — legacy configuration loader deprecation and admission rule.
5. R-03 — UI/Edge authority-field rejection.
6. R-04 and O-02 — whether their tracked-only disposition is accurate and sufficient.
7. G2-02 design — correctness, completeness, architecture alignment, and implementation readiness.
8. Regressions or interactions introduced by the above commits.

Do not conduct a broad re-review of all previous G1 or G2 work.

F2–F10 were previously reviewed and accepted. Do not reopen them unless the Prompt9 changes introduce a demonstrable regression or new bypass in those controls.

Do not re-review the entire Capability System, Kernel, API v3, Fly integration, or G3 workstreams. Inspect them only as needed to establish a specific dependency or detect an interaction with the reviewed changes or G2-02 design.

G2-02 implementation has **not** been authorized or started. Review the design, not a nonexistent implementation. Do not ask the implementation agent to begin G2-02 as part of this review.

No hosted Neon or Fly operation is part of this review. Do not use owner credentials or modify live infrastructure.

---

## 4. R-01 — Secret validation error redaction

**Reported result:** LANDED.

The completion report states that Secret-field validation errors no longer expose raw or parsed values in either initial configuration loading or Reload. It also claims non-secret diagnostics remain useful.

Independently inspect:

- `t1/config/typed.go`, especially `checkValue`, `checkBounds`, and `checkFormat`.
- Initial-load call paths in `config.go`.
- Reload call paths in `reload.go`.
- All callers and wrappers that propagate validation errors.
- Relevant tests and evidence.

### Adversarial questions

1. Can an invalid Secret field reveal its value through any validation branch?
2. Are raw and parsed forms both withheld?
3. Do bool, integer, port, duration, URL, enum, bounds, and format errors all follow the intended behavior?
4. Does the initial-load path redact correctly?
5. Does the Reload path redact correctly?
6. Can wrapping, joining, formatting, or logging the error reveal the original value?
7. Can a Secret field be misclassified or reach a validation path that assumes it is non-secret?
8. Are non-secret errors still actionable without disclosing values?
9. Do tests use distinctive sentinel secrets and assert that the sentinel is absent from the complete error representation?
10. Is the test proving the production call path, or only testing a helper in isolation?

Check that the negative tests would fail if the redaction code were removed. Inspect the actual diff and test assertions.

**Required verdict:** PASS, REMEDIATION, or BLOCKER.

A redaction test that checks only one error branch is not enough to establish general Secret safety.

---

## 5. R-06 — Snapshot redacting formatters

**Reported result:** LANDED.

The completion report states that `Snapshot.String()`, `Snapshot.GoString()`, and `Snapshot.MarshalJSON()` render only the canonical redacted representation.

It claims that a sentinel secret is absent from:

- `%v`
- `%+v`
- `%#v`
- `%s`
- JSON serialization

It also states that misleading “OPAQUE REFS” wording was corrected and that `Ref()` returns raw configuration values, not broker references.

### Adversarial questions

1. Do all implemented formatter methods use the canonical `Redacted()` representation?
2. Can unexported fields, maps, pointers, nested objects, or helper types still expose raw values?
3. Does `%#v` invoke the intended `GoString()` method?
4. Do formatting paths behave safely for pointers and nil Snapshots?
5. Does JSON serialization use the intended redacted representation?
6. Can an enclosing struct, error, debug helper, or logging path bypass the Snapshot formatter?
7. Are there other exported methods or diagnostic helpers that expose internal Secret values?
8. Does `Ref()` remain usable where required without being incorrectly represented as a safe or opaque reference?
9. Are documentation and code comments consistent with actual behavior?
10. Are tests checking the full representation for a sentinel, rather than merely checking that a formatter method returns a non-empty result?

Do not demand that `Ref()` itself stop returning raw values if its established contract requires that behavior. Instead determine whether its risk is clearly documented and whether callers are prevented from treating it as safe for logging, persistence, evidence, or Role 2a exposure.

Check for regressions in Snapshot behavior and public compatibility.

**Required verdict:** PASS, REMEDIATION, or BLOCKER.

---

## 6. R-05 — Dispatching-to-Dispatching reconciliation hold

**Reported result:** LANDED, with a specific safety restriction.

The implementation reportedly adds Dispatching → Dispatching only for the `EvReconcileFailed` hold-recording edge.

The completion report claims that:

- The transition runs the state-guarded CAS UPDATE.
- The reconciler owner and verdict evidence are persisted.
- A stale hold returns `won=false`.
- A stale hold cannot overwrite a completed record.
- Dedicated PG18 tests prove the stale-hold behavior.
- No production `ReconcileDispatch` caller was added.
- D-02 remains deferred to G4.

This is one of the most important parts of this review.

Inspect:

- `runtime/fx/dispatch.go`, especially the legal transition check and CAS UPDATE.
- Reconciliation verdict and transition mapping.
- The `EvReconcileFailed` path.
- The focused transition tests.
- `TestReconcileDispatchDB`.
- The new PG18 test leg.
- All production callers of `ReconcileDispatch`.
- All event/transition paths that might benefit from the new self-transition.

### Adversarial questions

1. Is Dispatching → Dispatching permitted only for the intended reconciliation hold?
2. Can an ordinary dispatch caller exploit the new self-transition to perform an otherwise illegal transition?
3. Is the transition guarded by the expected current state and version/owner/generation conditions?
4. Can a stale reconciler overwrite a terminal or otherwise advanced record?
5. Does the CAS report `won=false` correctly when another worker has already advanced the record?
6. Does a successful hold persist enough information to establish why the operation was held?
7. Is the reconciler owner recorded consistently?
8. Is the verdict evidence durable and associated with the correct Effect?
9. Are transaction boundaries and rollback behavior correct?
10. Can a concurrent dispatch and reconciliation operation create a lost update?
11. Can the new self-transition make an UNKNOWN or ATTEMPTING outcome eligible for redispatch?
12. Does the hold preserve the no-blind-redispatch guarantee?
13. Are Dispatching + ATTEMPTING and Dispatching + UNKNOWN both explicitly tested?
14. Does the PG18 test exercise the real SQL/CAS path rather than only a mock or helper?
15. Are tests deterministic and robust under race/concurrency execution?
16. Was production reconciliation wiring genuinely left untouched?

### Critical safety invariant

The new self-transition must mean:

> Persist a bounded reconciliation hold decision while the operation remains Dispatching.

It must **not** mean:

> Permit arbitrary Dispatching self-transitions or make an uncertain operation dispatchable again.

Do not accept a broad allowlist change without proving the caller, event, state, and persistence conditions.

### D-02 boundary

Verify that no production reconciler caller has been added. The design and tracker must continue to say that production reconciliation wiring is deferred to G4.

Do not treat the existence of the reconciliation function or its tests as proof that automatic production reconciliation is operational.

**Required verdict:** PASS, REMEDIATION, or BLOCKER.

Any path that can blindly redispatch an operation with an ambiguous external outcome is a BLOCKER.

---

## 7. R-02 — Legacy configuration loader disposition and admission rule

**Reported result:** LANDED.

The completion report states:

- Legacy `Load` and `LoadEnv` are marked Deprecated.
- There are zero production callers.
- A new admission rule `config/no-legacy-load` rejects legacy loader use in Miniapp code.
- Import-qualifier resolution is implemented.
- Four rejection fixtures pass.
- The strict configuration path passes.
- Same-name packages from other import paths, receiver methods, `admit:allow`, and `_test.go` files do not cause false positives.
- `TestFrameworkDotenvClean` continues to pass for SDK/runtime/T1/Kernel framework packages.
- Disabling the admission rule causes the negative proof to fail.

Independently inspect the source, AST analysis, rule registration, fixtures, test wiring, and documentation.

### Adversarial questions

1. Are the legacy APIs clearly marked Deprecated in their actual public declarations?
2. Is the compatibility behavior documented honestly?
3. Does the admission rule resolve imported package qualifiers by actual import path rather than matching method or identifier names?
4. Can aliases of the legacy configuration package bypass the rule?
5. Can multiple imports or dot imports bypass the rule?
6. Does the rule distinguish a real imported function from a method with the same name?
7. Does it reject direct calls to both `Load` and `LoadEnv`?
8. Can indirect or qualified call forms bypass it within the rule's stated scope?
9. Are unsupported alias/function-value cases honestly documented as residual limitations?
10. Does the rule handle parse errors and missing imports safely?
11. Does the rule apply to Miniapp production source rather than indiscriminately rejecting framework internals?
12. Are `_test.go` exceptions narrowly scoped and justified?
13. Can an application hide a prohibited call in a file or package that admission omits?
14. Does `admit:allow` bypass behavior remain visible and governed?
15. Are fixture assertions strong enough to prove both rejection and allowed cases?
16. Does removing the new rule from the rule registry make the intended negative test fail?
17. Is the rule included in the actual production admission path and relevant CI gates?
18. Are all real production call sites absent, or are there indirect import paths not captured by the reported grep?

### Important distinction

The disposition is compatibility deprecation plus admission prohibition, not necessarily physical removal of the legacy API.

Determine whether that is a safe and clearly enforced compatibility policy. Do not demand API removal merely because deprecation was chosen, but identify any path that lets Miniapp production code continue using the non-strict loaders.

**Required verdict:** PASS, REMEDIATION, or BLOCKER.

A false positive that blocks framework internals or ordinary tests is a meaningful DX defect. A false negative that allows a Miniapp production call is an enforcement defect.

---

## 8. R-03 — UI/Edge role authority rejection

**Reported result:** LANDED.

The completion report states that `CheckRole` now rejects Authority fields for `ui-edge`, while the empty-role legacy skip remains documented. It also says no artificial G4 role signal was introduced.

Inspect:

- `t1/config/spec.go`, particularly `CheckRole`.
- Relevant tests, including the pinned role tests.
- The configuration declarations that carry Authority fields.
- Current G4 role-manifest dependency documentation.

### Adversarial questions

1. Does `ui-edge` reject every Authority field that is prohibited by the two-role architecture?
2. Is its behavior consistent with Role 2a's authority restrictions?
3. Are there alternate spellings, empty values, defaults, or normalization paths that bypass rejection?
4. Does the empty-role legacy behavior remain limited to the intended compatibility case?
5. Can a malformed or unknown role accidentally fall through as non-authoritative?
6. Are tests proving both rejected and allowed configurations?
7. Does the code accidentally introduce an admission role field or runtime signal that has not been approved?
8. Is the G4 role-manifest dependency preserved rather than falsely declared complete?

**Required verdict:** PASS, REMEDIATION, or BLOCKER.

UI/Edge must remain non-authoritative. Do not approve any change that allows it to acquire Role 2a or Role 2b authority by configuration accident.

---

## 9. R-04 and O-02 — Tracked-only findings

The completion report says R-04 and O-02 remain tracked-only.

### R-04 — provenance digest delimiter ambiguity

Verify that the design and tracker accurately state the residual issue:

- The provenance digest's encoding may be ambiguous where values contain delimiter or newline content.
- The issue has not been represented as fixed.
- Its impact is properly scoped to provenance/evidence binding.
- No security guarantee incorrectly depends on collision-free behavior if the encoding remains ambiguous.

Determine whether this is still appropriately low priority or whether the actual current code shows a security-relevant integrity bypass.

Do not demand a broad redesign. If a low-cost, unambiguous encoding is necessary to protect an actual security boundary, explain why and classify the issue accordingly.

### O-02 — strict allowed-key set

Verify the documented constraint:

- Strict configuration paths must use the complete allowed-key set.
- An empty or nil allowed-key set must not accidentally be used in a way that disables unknown-key checking.
- The G2-02 design must not introduce such a call.
- Any remaining unsafe call sites are identified and correctly tracked.

Do not report the issue as fixed unless the source and tests prove it.

**Required verdict for each:** CLOSED, TRACKED ACCEPTABLY, REMEDIATION, or BLOCKER.

---

## 10. G2-02 design review

**Reported artifact:**

`plans/prompt82/g2-02-design.md`

The completion report describes it as a design-only package covering the G2-02 source audit, trust-boundary sequence, typed interface proposal, persistence/transaction boundaries, authorization matrix, failure matrix, test plan, card map, and dependencies.

The report also records:

- `c4-credentials-v1.log` was missing.
- C4 was sourced from Implementation Plan V3 §12 and `prompt4.md:330-350`.
- Proposed interfaces are distinguished from existing interfaces and reference source locations.
- `fx.Conn` was not modified.
- A proposed `CredentialMinter` seam is the next implementation-ready direction.
- G2-02 implementation remains not started.

Read the entire design document. Independently verify each reference to source code and governing documents. Do not accept an interface as existing merely because its name resembles an existing type.

### 10.1 C4 principal × credential × target

Verify that the design uses the actual established C4 model and does not invent or alter its meaning.

Inspect V3 §12 and `prompt4.md:330-350` directly.

Determine whether the design accurately separates:

- Trusted principal identity.
- Tenant identity.
- Credential/Connection identity.
- Provider and capability.
- Target identity and scope.
- Grant and policy authority.
- Effect identity.

Check that it prevents substitution across principal, credential, tenant, provider, capability, or target.

The missing `c4-credentials-v1.log` must be disclosed. Confirm that the alternative source material is sufficient to support the design. Do not treat the missing log as proof of an architecture defect if the canonical plan and source record adequately establish the contract.

### 10.2 Trust boundary and role separation

Verify that the sequence design:

- Keeps all authority in Role 2b.
- Treats Role 2a requests as proposals.
- Does not give Role 2a raw credentials or Mint authority.
- Does not allow UI/Edge to bypass Core.
- Performs authorization before consequential execution.
- Revalidates relevant authority at the appropriate runtime boundary.
- Uses the existing Effect protocol for consequential external work.

Identify any point where trust is assumed rather than established.

### 10.3 Credential custody and the configuration `Ref()` distinction

This point is mandatory.

The reviewed implementation establishes that configuration `Snapshot.Ref()` returns a raw value, not an opaque broker reference.

Verify that the design:

- Does not use configuration `Ref()` as a broker credential handle.
- Does not log, serialize, persist, or pass raw configuration values to Role 2a.
- Separates configuration secrets from broker-managed provider credentials.
- Describes the actual existing Broker Mint and credential resolution path.
- Identifies where raw provider credential material is held and how it is passed to provider adapters.
- Avoids storing raw access tokens or refresh tokens in Effect payloads, logs, receipts, evidence, or diagnostics.
- Clearly distinguishes existing behavior from proposed behavior.

If the existing broker does not yet satisfy a custody requirement, the design must identify that as a gap or dependency rather than writing as though it is already implemented.

### 10.4 `CredentialMinter` seam and `fx.Conn`

The completion report says the design proposes an `fx.CredentialMinter` seam, while `fx.Conn` remains untouched.

Verify:

- Whether the proposed package and interface placement respect Role 2b ownership.
- Whether the seam is actually needed rather than duplicating existing interfaces.
- Whether its trust inputs are typed and cannot be supplied by Role 2a as authoritative facts.
- Whether it separates request intent from authorization.
- Whether the returned object can accidentally expose or retain raw credentials.
- Whether the interface has an unambiguous lifetime, cancellation, cleanup, and error contract.
- Whether it integrates with existing Effect execution without introducing a parallel dispatch path.
- Whether the proposed seam is compatible with the current `fx.Conn` contract.
- Whether the design has correctly left `fx.Conn` unchanged until implementation authorization.

Do not recommend changing `fx.Conn` merely to make the design more abstract. Demonstrate a real contract need before proposing public API changes.

### 10.5 Persistence and transaction boundaries

Check whether the design distinguishes application-owned persistence from framework-provided store logic.

Verify that:

- The Miniapp owns its database and tenant data.
- No hidden central Studio database is introduced.
- Broker-managed credentials and Connections have a clear ownership model.
- Effect and dispatch-attempt persistence is consistent with the existing protocol.
- Raw credentials are never persisted in durable Effect payloads or evidence.
- Idempotency and concurrency constraints are explicit.
- Cross-database or external-provider atomicity is not falsely implied.
- Recovery from crashes between persistence and provider calls is described.
- The design respects `dbenv.Pool`, Neon/Postgres, and `sslmode=verify-full` requirements.

### 10.6 Authorization matrix

Verify that the design covers the required cases, including:

- Role 2a requesting an operation.
- Role 2a attempting direct Mint.
- Role 2b without a grant.
- Expired or revoked grant.
- Cross-tenant credential.
- Wrong provider.
- Insufficient capability or scope.
- Unauthorized target.
- Fully valid principal, credential, grant, and target.
- Credential revoked during an in-flight Effect.
- Stale generation/fenced caller.
- Missing or ambiguous provider outcome.

For each case, determine whether the expected outcome and enforcement location are sufficiently explicit.

### 10.7 Failure and uncertainty matrix

Verify the distinction between definite failure and unknown external outcome.

The design must cover:

- Mint failure.
- Missing Connection or credential.
- Invalid or revoked grant.
- Provider authentication failure.
- Rate limiting.
- Timeout before dispatch certainty is established.
- Timeout after the provider may have received the request.
- Duplicate worker.
- Stale generation.
- Cancellation.
- Process restart.
- Sprite suspend/wake.
- Database transaction failure.
- Unknown provider outcome.
- Credential rotation during execution.

Most importantly, UNKNOWN must not be classified as an automatic retry.

Determine whether the design's state transitions, retry classifications, and reconciliation obligations are consistent with the existing Effect model and the R-05 hold semantics.

### 10.8 Rotation and revocation

Verify that the design does not overstate the implementation status of rotation.

It must distinguish:

- What G2-02 defines.
- What G2-03 must implement or ratify.
- What G2-05 must resolve.
- What G2-06 must implement.
- What depends on later G4 reconciliation and role wiring.

Specifically inspect the stated dependencies:

- D-01 — G4 role manifest.
- D-02 — G4 production reconciliation wiring.
- D-03 — credential rotation and in-flight revocation residuals.
- G2-03 — grant-to-Connector mapping ratification.
- G2-05 — broker residual guarantees.
- G2-06 — Neon enforcement and rotation execution.

A design that silently assumes those dependencies are already complete is not implementation-ready.

### 10.9 Tests and implementation sequence

Verify that the proposed tests are concrete enough to implement and identify:

- Positive tests.
- Negative tests.
- Cross-tenant and cross-provider tests.
- Concurrency and race tests.
- Fencing tests.
- Revocation and rotation tests.
- Failure-injection tests.
- UNKNOWN/no-blind-redispatch tests.
- PG18 integration tests.
- Hermetic tests.
- Hosted Fly/Neon tests reserved for owner-controlled release work.

Tests must be classified as planned, previously run, or not run. Do not let a design document imply that proposed tests have already passed.

Verify that the G2-02 card breakdown is bounded and that G2-03 through G2-09 responsibilities have not been silently pulled into G2-02.

### 10.10 Design readiness verdict

Give one of these verdicts:

- **DESIGN ACCEPTED — IMPLEMENTATION MAY BE AUTHORIZED:** the design is sufficiently precise and has no structural blocker.
- **DESIGN ACCEPTED WITH BOUNDED REMEDIATIONS:** implementation can be authorized only after clearly identified narrow prerequisites.
- **DESIGN NOT READY:** a material contract or trust-boundary gap prevents safe implementation.
- **STRUCTURAL BLOCKER:** the design conflicts with a locked architecture or introduces an unacceptable authority or safety defect.

Do not confuse design acceptance with owner authorization. The owner separately controls whether G2-02 implementation begins.

---

## 11. Integration and regression review

Review the changes as a coherent set, not only as isolated patches.

Check for interactions such as:

- R-01 redaction combined with Snapshot formatting.
- Reload errors passing through a formatter or logger.
- Snapshot MarshalJSON behavior inside enclosing structs.
- `Ref()` use accidentally reintroduced by new design examples or code.
- R-02 admission rules interfering with framework package checks or API v3 admission.
- R-03 UI/Edge checks interacting with the existing Role 2a authority rules.
- R-05 new CAS self-transition interacting with dispatch, retry, recovery, fencing, or terminal-state transitions.
- R-05 hold evidence surviving transaction and worker races.
- G2-02 design assuming an automatic reconciler that is not wired.
- G2-02 design treating proposed interfaces as implemented interfaces.
- G2-02 design introducing a second provider credential or Effect dispatch path.

Only raise interaction findings that are supported by source paths, executable tests, or a concrete contract contradiction.

---

## 12. Verification strategy

Use the repository's pinned Taskfile commands and existing test conventions.

Inspect the Taskfiles before running commands. Do not invent replacement commands simply to avoid intended gates.

At minimum, consider running the relevant gates:

- `task t1:test`
- `task runtime:test`
- `task runtime:test:db`
- `go test ./admit/`
- The relevant pinned hermetic gate, including `./scripts/ci/hermetic-gate.sh` if it remains the canonical entry point.

Run only what is relevant and feasible. Do not spend time rerunning untouched modules without a concrete reason.

For PostgreSQL integration:

- Use the approved disposable local Docker PostgreSQL 18 test environment.
- Do not use hosted Neon.
- Do not use Fly infrastructure.
- Record whether the PG18 tests actually ran.
- If unavailable, mark them NOT RUN and explain why.
- Do not claim an SQL/CAS path is verified by hermetic or mocked tests alone.

For concurrency-sensitive tests:

- Inspect whether the tests exercise real concurrency.
- Use the prescribed race gate where applicable.
- Be attentive to nondeterminism, scheduler assumptions, and tests that pass without executing the relevant branch.

Keep verification targeted. The review is not permission to change code to make tests pass.

### Evidence classification

For every reported test, classify it as one of:

- **PASS:** executed during this review and passed.
- **FAIL:** executed and failed.
- **SKIP:** test framework intentionally skipped it.
- **NOT RUN:** not executed during this review.
- **CARRIED:** only supported by prior committed evidence, not rerun now.

Do not combine these classifications.

A previously committed transcript can support a CARRIED result, not a new PASS.

---

## 13. Finding severity and decision criteria

Classify findings as:

### BLOCKER

A demonstrated structural or security defect that makes the reviewed behavior unsafe or violates a locked architectural contract.

Examples:

- Secret values can still leak through ordinary error/logging paths.
- A role outside Core can obtain consequential authority.
- An ambiguous external outcome can be blindly redispatched.
- A stale reconciler can overwrite a completed or advanced Effect.
- Miniapp production code can bypass the legacy-loader admission rule.
- The G2-02 design gives Role 2a raw credentials or Mint authority.
- The G2-02 design authorizes external effects without Core grant/effect checks.
- The proposed Mint seam creates a second durable dispatch authority.

### REMEDIATION

A bounded, demonstrable defect that can be corrected without changing the architecture.

Examples:

- A missing relevant negative test.
- Incomplete redaction on one specific path.
- A narrow admission-rule false negative.
- Missing persistence evidence for a valid reconciliation hold.
- A design omission that has a straightforward resolution within the locked contracts.

State whether the remediation blocks implementation or can be handled within a later card.

### OBSERVATION

A real limitation, edge case, or documented technical debt that does not undermine the accepted contract.

Do not elevate a theoretical concern to REMEDIATION without identifying a concrete path or a missing required guarantee.

### ACCEPTED DEFERRED DEPENDENCY

A dependency intentionally assigned to a later card or workstream. Confirm it is accurately recorded and not falsely represented as completed.

Use this for D-01, D-02, D-03, and other properly deferred work.

---

## 14. Required report format

Produce a single focused report with these sections.

### A. Review identity

Repository, branch, HEAD, baseline, commit range, worktree condition, and review date.

### B. Executive verdict

One of:

- PASS.
- PASS WITH REMEDIATIONS.
- BLOCKED.

State separately whether the G2-02 design is accepted, conditionally accepted, or not ready.

### C. Scope and verification coverage

List what was actually inspected, what tests were run, what was not run, and what was only carried from earlier evidence.

### D. Finding summary

Use a compact table:

| ID | Area | Severity | Finding | Blocks G2-02 implementation? |
| -- | ---- | -------- | ------- | ---------------------------- |

Keep finding IDs stable and distinct from the old R-01–R-06 remediation IDs.

### E. Detailed findings

For each finding include:

- Exact file and function or line range.
- Reproduction path or test evidence.
- Expected behavior.
- Actual behavior.
- Why it matters.
- Minimal recommended correction.
- Whether it blocks G2-02 implementation.
- Whether it requires an owner decision.

Do not make a finding based on a code location alone. Explain the reachable behavior.

### F. R-01 through R-06 disposition

Explicitly classify each as:

- CLOSED.
- CLOSED WITH OBSERVATION.
- REMEDIATION OPEN.
- BLOCKER.
- TRACKED ACCEPTABLY.

For R-05, explicitly state whether F1 can now be considered closed or whether a residual F1 issue remains.

For R-04 and O-02, state whether tracked-only remains acceptable.

### G. G2-02 design verdict

Assess each major design area:

- Source audit.
- C4 trust model.
- Principal/credential/target binding.
- Role 2b Mint caller.
- Credential custody.
- Effect integration.
- Persistence and transactions.
- Authorization matrix.
- Failure/UNKNOWN behavior.
- Rotation and revocation.
- Testing plan.
- G2-03 through G2-09 dependency boundaries.
- Interface ownership and `fx.Conn` compatibility.

Identify any assumptions that need to be resolved before implementation.

### H. Deferred dependencies

Confirm D-01, D-02, D-03, G2-03, G2-05, and G2-06 remain correctly tracked, with no accidental claims of completion.

### I. Recommended next action

Choose exactly one:

- Authorize G2-02 implementation.
- Authorize G2-02 implementation after specified bounded remediations.
- Request a narrowly scoped design amendment.
- Stop because of a structural blocker.

Do not write implementation code or silently authorize implementation.

### J. Evidence index

List the source files, tests, commit SHAs, and evidence logs that support the verdict.

---

## 15. Review discipline

- Be skeptical but proportionate.
- Verify claims against executable code, not comments alone.
- Trace callers and data flow rather than judging isolated snippets.
- Inspect both positive and negative tests.
- Verify that tests would fail if the relevant enforcement were removed.
- Distinguish intended behavior from actual behavior.
- Do not infer hosted safety from local tests.
- Do not call skipped tests passed.
- Do not create fixes during review.
- Do not re-open accepted historical findings without new evidence.
- Do not broaden scope into G3 or G4 design.
- Do not turn missing documentation into a blocker if the actual code and canonical contract establish the behavior.
- Do not approve a design that relies on authority, storage, or runtime behavior that does not exist.
- Do not ask the owner to make engineering decisions that are already determined by V3 or the ADRs.

The review should identify the smallest set of changes necessary to make this work safe and implementation-ready.

## 16. Final boundary

The expected outcome is an independent verdict on:

1. Whether Prompt9's reported remediations are genuinely complete.
2. Whether F1 is now fully closed after R-05.
3. Whether the new R-02 and R-03 enforcement is sound without damaging framework DX.
4. Whether R-04 and O-02 are appropriately tracked.
5. Whether `plans/prompt82/g2-02-design.md` is safe and complete enough for a new coding agent to implement.
6. Whether the owner can authorize G2-02 implementation without another broad architecture review.

The review is read-only. No code changes, no commits, no pushes, no hosted operations, and no G2-02 implementation.

Finish with a decisive verdict and evidence—not a generic recommendation for another review cycle.

**My review boundary recommendation:** Treat a clean result as sufficient to authorize the G2-02 implementation card, subject to the owner's explicit go-ahead. Do not require another broad architecture review before implementation; reserve the next full integration adversarial review for the planned post-G3 boundary.