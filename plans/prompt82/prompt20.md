# Prompt20 — Miniapp Studio v0.2.0: Execute G3 Enforcement + Conformance

## 1. Mission and authority

Execute the complete **G3 — Enforcement + Conformance** milestone of Miniapp Studio v0.2.0, implementing every required G3 card in the adopted Implementation Plan V3.

This is an execution assignment, not a planning-only exercise. Switch to Build/Execution mode and implement the approved work. Do not return another implementation proposal and wait for approval.

**Standing authority:** `AGENTS.md` §6 and `AGENTS_DEVT.md` §§2–5 authorize autonomous implementation, bounded remediation, local commits, evidence, tracker updates, and progression through all unblocked cards.

Do not ask the owner to approve individual cards, routine engineering decisions, test choices, or bounded fixes. Stop only at the mandatory post-G3 independent adversarial review, a genuine structural blocker, or an owner-controlled action.

The objective is not to make the tests green superficially. G3 must make the framework's contracts **discoverable, enforceable, testable, digest-bound, and difficult for coding agents to bypass accidentally**.

---

## 2. Verified starting point

Repository: `PithomLabs/miniapp-studio`

Canonical worktree:

`/home/chaschel/Documents/go/worktrees/studio-v02-impl`

Canonical tracker:

`plans/miniapp-studio-v0.2.0/todo.md`

Governing implementation plan:

`plans/prompt82/miniapp-studio-v0.2.0-implementation-plan-v3.md`

Other governing documents:

- `AGENTS.md`
- `AGENTS_DEVT.md`
- `AGENTS_CONTAINER.md`
- `AGENTS_GUIDELINES.md`
- `AGENTS_TODO.md`
- `PLANS/prompt82/capability.md` — use the actual lowercase repository path `plans/prompt82/capability.md`.
- Relevant ADRs, especially ADR-0017.
- Existing policy, admission, Skill, SDK, provenance, and Capability evidence.

### G2 integration baseline

PR #14 is merged:

`https://github.com/PithomLabs/miniapp-studio/pull/14`

Verified merge commit:

`0fef0668d5c99e0e76b4493abcafdcd5f788ee78`

Reviewed G2 source commit:

`6406f4d5c2e5fa676ec829a06e169d4d4a58e628`

The G2 source commit is a parent of the merge commit. G2 is accepted and closed.

The remote `vision/v02-impl` branch is currently absent after the merge. Do not assume it still exists remotely.

### Initial repository checks

Before editing:

1. Verify the canonical worktree and repository root.
2. Inspect `git status`, current branch, local HEAD, index, and untracked files.
3. Fetch `origin` and verify `origin/main` is at the expected merge commit or a legitimate descendant.
4. Verify that the local implementation branch contains the reviewed G2 commit.
5. Confirm that the G2 merge commit contains the reviewed G2 source history.
6. Re-read the canonical V3 plan and current tracker, rather than relying on this prompt for their full detail.
7. Inspect the actual implementation, current tests, existing evidence, and source package ownership before deciding that something is missing.

Use the existing canonical local implementation branch if it remains available at the reviewed G2 base. Do not create, switch, rename, or rebase branches without explicit owner authorization. If the canonical worktree or branch does not meet these conditions, report the exact mismatch and preserve all work.

**Never reset, clean, stash, overwrite, or discard the existing worktree.** In particular, preserve the previously recorded uncommitted `AGENTS_CONTAINER.md` modification, `CONTAINERS.md`, `prompt19_post.md`, and any existing local gate/evidence artifacts if still present. Record their initial state and keep them out of implementation commits unless separately authorized.

The V3 plan is the specification. The canonical tracker is the live status record. Neither historical tracker copies nor old reports supersede them.

---

## 3. G3 scope — all ten cards are required

G3 is complete only when every card below has met its complete acceptance criteria.

Do not reduce G3 to the first few registry or admission slices. Implement the full workstream and its integration.

### G3-01 — EX policy registry site + schema

Create one canonical, versioned, machine-readable registry for EX-01 through EX-13.

Requirements:

- Re-read the canonical EX-01..EX-13 definitions and their provenance from the existing policy design evidence, including `d3-policy-v1.log`.
- Choose the correct canonical home (`policy/` or `admit/`) based on current package ownership and dependency direction.
- Each policy record must carry the V3-required information:
  - Stable policy ID and version.
  - Invariant and purpose.
  - Applicable LC stages.
  - Applicable roles and targets.
  - Severity and guarantee class.
  - Enforcement binding and responsible authoritative layer.
  - Executable negative-test reference.
  - Skill/documentation reference.
  - Remediation guidance.
  - Exception owner.
  - Rollout/tightening metadata.
- Bind all EX-01..EX-13 records to actual enforcement mechanisms, not merely documentation.
- Integrate registry consumption with admission and the generated Skill/documentation pipeline.
- Produce the LC × EX and Twelve-Factor × EX traceability matrices.
- Validate schema, uniqueness, references, versions, digests, and completeness.
- Unknown, duplicate, malformed, or unbound policy entries must fail closed.

There must be **one policy source of truth**. Do not create a policy engine, policy service, parallel authorization registry, or duplicate policy semantics in the Capability catalog.

A policy entry without an executable negative proof and a real enforcement binding cannot be represented as enforced.

### G3-02 — Skill generation + drift CI

Make the retained Skill/catalog system generated from canonical framework sources.

Requirements:

- Inspect whether `mcp/skills.go` or its successor remains part of the retained framework contract after G0's hosted MCP/product removals.
- Preserve the framework Skill/catalog behavior without reintroducing the removed hosted MCP or coding-agent product.
- Generate Skills from canonical API, policy, Capability, validator, and framework-version data.
- Include stable versions and digest-bound metadata.
- Make generation deterministic.
- Add a drift check that fails when checked-in generated Skills differ from their canonical inputs.
- Give coding agents actionable diagnostics and remediation.
- Ensure Skills teach the correct supported implementation path but never act as an authorization or security boundary themselves.
- Ensure generated examples compile against the actual retained API v3 SDK.

Do not hand-maintain generated Skill content as a second source of truth.

### G3-03 — Manifest role/target extension + EX-08 matrix

Extend the canonical application contract/manifest with the V3 role and target requirements.

Requirements:

- Inspect the surviving manifest/spec types and existing role/target binding contracts before modifying them.
- Preserve exactly the two numbered application roles:
  - Role 2a: bounded, non-authoritative conversational runtime.
  - Role 2b: deterministic authority and durable Core.
- UI/Edge remains ingress and presentation, not another numbered role.
- Represent supported role/target combinations explicitly and consistently.
- Integrate the EX-08 target/role requirements into the canonical registry and admission path.
- Ensure incompatible role/target combinations, missing declarations, unknown targets, forged identities, and post-admission changes fail at the correct authoritative boundary.
- Preserve G1 identity and export contracts.
- Add positive and negative tests for the role × target matrix.

Do not invent a third role, create a generic provider-selection framework, or weaken existing role/package boundaries.

### G3-04 — CI meta-tests + divergence fixture

Prove that the framework rejects missing enforcement and conflicting sources of truth.

Add deterministic meta-tests and mutation fixtures proving that CI fails when, for example:

- A policy record loses its required enforcement binding.
- A referenced negative test disappears.
- A Skill or documentation reference becomes stale.
- A policy or catalog digest changes without corresponding generated outputs.
- A Capability references an unknown or unsupported policy.
- A manifest diverges from canonical role/target data.
- A required generated artifact is absent.
- A canonical check is removed from the composed framework gate.
- A declaration becomes malformed or unparseable.
- A policy, Skill, template, or Capability catalog diverges from its canonical input.

A clean repository passing the checks is not sufficient. Demonstrate that deliberately introduced divergence causes the expected gate to fail.

Keep mutation fixtures hermetic and ensure every mutation is restored safely.

### G3-05 — Provenance + tightening semantics

Complete the v0.2.0 provenance and policy-tightening contract using existing canonical mechanisms.

Inspect and extend the existing:

- `admit/verify.go` and snapshot verification.
- `admit/derived.go`.
- `admit/policy.go`.
- Existing source, artifact, policy and Capability digest mechanisms.
- Existing T1 evidence/provenance structures.

Required provenance shape:

1. Build record: source identity, toolchain, dependencies.
2. Artifact identity: immutable artifact digest.
3. Admission record: source snapshot, framework contract identity, policy-registry version and digest, Capability catalog identity, and admission findings.
4. Deployment provenance contract: artifact, configuration version/digest, target, and grant identity.
5. Audit evidence with appropriate correlation and authority.

G3 must establish the admission/provenance contract. G4 owns provider lifecycle/deployment integration; G6 owns final hosted acceptance. Do not claim hosted deployment provenance is proven before those gates.

Implement and test the five V3 tightening classes:

- `warn`
- `block-new`
- `rebuild-required`
- `bounded-grandfather` with explicit expiry
- `revoke-stop` for critical cases

No silent grandfathering.

Verification must be inseparable from the immutable source snapshot and the correct policy/Capability identity. A validation result must not be reusable against different source bytes or different contract digests.

Do not introduce a second verification authority, provenance service, or independent mutable audit ledger.

### G3-06 — Conformance suites

Build the reusable conformance suite families required by V3.

At minimum, cover:

- Restart/recovery behavior.
- Fencing and stale-owner rejection.
- Lease and concurrency behavior.
- Residue and cleanup behavior.
- Egress behavior per supported target, using local/fake-provider tests where live infrastructure is not authorized.
- Credential rotation races and failure windows.
- Upgrade and contract-compatibility behavior.
- Capability positive/negative behavior.
- API v3 authoring/admission and derived-contract behavior.
- Runtime policy and authorization obligations that static checks cannot prove.

Use existing canonical test harnesses, lifecycle contracts, and provider fakes. Do not create another test-container lifecycle manager or an alternative database lane.

Every test must identify what it proves and what it cannot prove. Hosted Fly/Neon behavior remains `NOT RUN` until separately authorized.

Where a test exercises Docker, follow `AGENTS_CONTAINER.md` exactly. No fixed names, blind removal, alternate PostgreSQL image tags, or untracked containers.

### G3-07 — API v3 agent-authoring enforcement

Deliver the full API v3 coding-agent authoring and admission contract.

Requirements:

1. Confirm the actual supported SDK signatures in `sdk/sdk.go`, `sdk/sites.go`, `sdk/task.go`, and retained packages.
2. Establish the SDK discovery/scaffold contract using actual public APIs. No invented examples or signatures.
3. Strengthen import-aware registration extraction in `admit/v3register.go`.
4. Ensure malformed, dynamic, ambiguous, aliased, or unparseable registrations are denied where their meaning cannot be proven.
5. Cover all existing static rule families in `admit/v3rules.go`:
   - Permission.
   - LogicalKey.
   - Unkeyed Query.
   - Version.
   - CapabilityRef.
   - Site Uses.
   - Class A provider restrictions.
   - Batch source.
   - Signal.
   - Flow handler.
   - Class manifest.
   - Registration.
6. Derive application contract facts from source using `admit/derived.go`.
7. Compare derived facts against declared `miniapp.json`; mismatch or omission fails closed.
8. Bind admission to the immutable source snapshot and policy/Capability identities through the canonical Verify authority.
9. Make runtime-policy obligations explicit and preserve enforcement through the actual runtime boundary.
10. Provide actionable diagnostics with source location, violated requirement, reason, and remediation.
11. Provide compiled positive and deliberately invalid Miniapp fixtures.

Required negative fixtures include, at minimum:

- Private Studio imports.
- Database handles or database access in Role 2a.
- Direct provider SDK/raw HTTP access where a declared Capability is required.
- Unknown/unsupported Capability IDs or versions.
- Capability declaration without a valid grant.
- Dynamically constructed or unresolved references.
- Missing or mutated LogicalKey.
- `miniapp.json` mismatch.
- Malformed registration.
- Provider use by Class A.
- Unsupported target.
- Uncertain external operation bypassing Effect.
- Stale callback.
- Removed or altered policy/Skill/catalog binding.

Each must fail at its named authoritative layer.

**Do not claim static Go analysis proves arbitrary Go code safe.** Static analysis proves only the explicitly implemented source/AST/import/registration constraints. Grants, targets, tenant scope, dynamic references, runtime policy, Effect semantics, fencing, and infrastructure controls require their actual authoritative runtime/admission layers.

No weakening of existing rules, rule IDs, package boundaries, or Kernel K1–K8 is allowed as a workaround.

### G3-08 — Capability catalog + conformance

Deliver the complete eight-area Capability and lifecycle catalog using the existing `plans/prompt82/capability.md` design as supporting source material.

The eight required areas are:

1. Foundation.
2. Database.
3. Background execution.
4. Security.
5. Infrastructure.
6. Execution.
7. Observability.
8. Developer experience (DX).

Preserve the three cooperating layers:

- **Layer 1:** framework-managed lifecycle composition.
- **Layer 2:** explicit typed, versioned Capabilities.
- **Layer 3:** the existing durable Effect authority.

For every concrete catalog item, record:

- Stable name and purpose.
- Layer or layer combination.
- Reusable framework responsibility.
- Actual surviving implementation.
- Owner package/public API.
- Role and target compatibility.
- Required policy IDs/digests and LC stages.
- Effect requirements and outcome semantics.
- Lifecycle, deadlines, cancellation, cleanup and restart requirements.
- Conformance tests and negative proofs.
- Compatibility, maintainer and support status.
- Evidence and implementation card.

Requirements:

- Build from canonical surviving APIs and code, not directory names or aspirational documentation.
- Map catalog entries to canonical EX IDs and LC stages.
- Do not duplicate policy semantics.
- Distinguish lifecycle facilities from typed Capabilities and durable Effects.
- Validate stable IDs and supported API versions.
- Validate role/target, effects, grants, lifecycle, implementation ownership and tests.
- Unknown/unsupported IDs and versions fail closed.
- Capability declarations never become grants.
- No arbitrary runtime plugin discovery, marketplace, or unbounded provider integrations.
- A Capability without a real implementation, policy binding and executable negative proof cannot be marked supported.

**Carry-forward from G2:** the integrated-G2 audit honestly recorded zero production Capability implementations. Do not conceal that fact or invent supported provider operations to fill a catalog. Catalog the actual surviving mechanisms and classify absent capabilities as unsupported, deferred, or gaps with assigned follow-up cards. Ensure the G6 representative-Miniapp requirement remains explicit.

### G3-09 — Framework contract manifest + public-surface freeze

Create the canonical release-contract manifest:

`framework-contract/v0.2.0.json`

It must be generated from retained canonical sources, not manually duplicated.

The manifest must identify at least:

- Release source identity.
- Go modules and public API versions.
- API v3 identity.
- Kernel K1–K8 contract identity.
- T1 catalog and runtime class identity.
- Roles and supported target matrix.
- Capability catalog references and digests.
- EX policy registry version and digest.
- Skills and template versions/digests.
- Validators and static/admission/runtime enforcement identities.
- Configuration/spec/manifest schema identity.
- Fly and Neon assumptions.
- PG18-only local DB commitment and Neon hosted DB contract.
- Compatibility, migration, and deprecation constraints.
- Deferred and unsupported features.
- Required provenance identity.

Requirements:

- Establish exact canonical source inputs and deterministic generation.
- Define what bytes are hashed and how the manifest digest is represented; avoid self-referential hashing.
- Produce module, public export, API, package, role, and dependency snapshots.
- Ensure any retained discovery response is a projection of this manifest, not a parallel source of truth.
- Add `task framework:check` as the composed contract/release gate.
- Integrate existing `dev:check`, `policy:check`, `kernel:check` and Kernel inventory, `sdk:offline`, API v3 admission/derived-contract checks, Capability catalog/conformance, role/package/dependency checks, export snapshots, Skills/template drift, manifest integrity, evidence/provenance checks, and applicable local PG18 checks.
- The task must fail when required checks disappear or a required binding, proof, test, schema, digest, snapshot, or generated artifact is missing.
- Add mutation proof that missing checks and contract drift are detected.

The manifest and snapshots prepared in G3 are release-contract candidates. **Do not claim the final v0.2.0 freeze has occurred.** The actual release freeze is owner-approved at G6 after G0–G6 exit requirements.

`task framework:check` must compose canonical existing checks. It must not become a second policy engine or duplicate individual test logic.

### G3-10 — Framework Growth Gate + drift meta-tests

Implement the permanent Framework Growth Gate defined in V3 §26.

Create a versioned proposal template/checklist that requires all eight criteria:

1. Generic framework responsibility.
2. Evidence from independent Miniapps/workload classes or a cross-cutting safety invariant.
3. Existing-mechanism search.
4. Minimal public surface and explicit exclusions.
5. Authority, roles, credentials, targets, enforcement and proof.
6. Correct package/layer/role placement.
7. Versioning, compatibility, migration, rollback and tightening semantics.
8. Complete implementation: API, canonical mechanism, Skills/scaffold/docs, enforcement, tests, evidence and framework-check integration.

Require the ADR/plan/owner-approval path for public contract, Capability, dependency, provider, target, or architectural expansion.

Add deterministic negative tests demonstrating that policy, Skill, template, catalog and manifest divergence is detected.

The Growth Gate is a governance and review contract supported by deterministic repository checks. It is **not** a policy service, semantic approval engine, autonomous agent, or new runtime authorization mechanism.

Agents may prepare proposals; they may not self-approve public contract expansion, waive policies, introduce providers/targets/dependencies, or add Kernel primitives.

---

## 4. Integration requirements across all G3 cards

Do not implement ten disconnected features. Wire them into one coherent enforcement chain:

**Canonical framework sources → EX policy registry → role/target and API v3 contracts → source-derived admission → immutable-snapshot verification → Capability catalog → generated Skills/docs → provenance → conformance → framework:check.**

The complete integration must establish:

- One canonical policy registry.
- One canonical Capability catalog/discovery source.
- One canonical framework contract manifest.
- Generated Skills/docs from canonical data.
- Deterministic admission and source-derived contracts.
- Immutable source-snapshot verification.
- Explicit separation of static, admission, runtime, and infrastructure enforcement.
- Executable positive and negative conformance tests.
- Drift and missing-check detection.
- A governed Growth Gate for future public framework changes.

No parallel registry, duplicate rule semantics, arbitrary plugin system, new workflow/queue/scheduler, policy engine, third role, DB adapter, or Kernel primitive.

Preserve the approved architecture:

- Exactly Role 2a and Role 2b.
- UI/Edge is ingress/presentation only.
- Fly.io is the exclusive PaaS/compute.
- Neon PostgreSQL is the deployed database.
- Docker PostgreSQL 18 is the local test database.
- PG19 remains deferred for v0.2.0.
- `sslmode=verify-full`.
- Existing `dbenv.Pool` and approved DB construction.
- Kernel K1–K8 remains frozen. No K9 or second persistence adapter.
- Existing durable Effects remain the sole authority for consequential or uncertain external operations.
- DBOS runtime remains deferred.
- No business-domain behavior moves into Studio.

Apply ADR-0017 A–E to every proposed abstraction. Missing framework functionality must be documented and routed through the Growth Gate, not bypassed through private imports, raw provider clients, raw HTTP/SQL escape hatches, or validator circumvention.

---

## 5. Execution order and dependency management

Start with G3-01 and derive a concrete dependency DAG from the V3 plan and actual repository.

A sensible topological sequence is:

1. G3-01 — establish the canonical EX registry and schema.
2. G3-03 — role/target manifest and EX-08 bindings.
3. G3-07 — API v3 authoring/admission enforcement.
4. G3-08 — Capability catalog and conformance metadata.
5. G3-02 — generate Skills from the canonical policy/API/Capability sources.
6. G3-05 — complete admission and policy-tightening provenance.
7. G3-04 — implement cross-source and missing-proof CI meta-tests.
8. G3-06 — complete cross-cutting conformance suites.
9. G3-09 — generate the framework manifest, snapshots, and composed framework check.
10. G3-10 — finish the Growth Gate and its drift meta-tests.

Adjust this sequence only when source inspection proves a dependency requires it. Record the actual dependency graph and rationale in the evidence/tracker. Do not change V3 card scope.

Complete each card's full acceptance criteria before marking it complete. A slice, design note, scaffold, or first green test is not card completion.

If a card exposes a missing dependency in another G3 card, implement the prerequisite in the correct order rather than building a workaround.

---

## 6. Testing and verification discipline

The standing testing rule is:

**Test narrowly during implementation; test broadly at acceptance boundaries.**

Do not run every full suite after every individual change.

During implementation:

- Run focused tests for changed behavior.
- Use `-race` for concurrency-sensitive code.
- Run affected package/module integration tests where DB or lifecycle behavior changes.
- Add red-then-green regression tests for defects.
- Run mutation tests for fail-closed and drift claims.
- Reuse carried evidence only when the relevant code and contract are unchanged.
- Do not rerun G2 suites merely because G3 is starting.
- Do not inflate `-count`, increase timeouts to hide races, weaken assertions, alter skip pins casually, or remove race detection.

At the G3 acceptance boundary:

- Run the completed `task framework:check` to completion.
- Run the prescribed full static/admission/policy/SDK/Kernel/Capability/conformance gates not already composed by that task.
- Run the relevant local PG18 DB gates where G3 changes touch database/runtime contracts or the acceptance matrix requires them.
- Run the complete G3 conformance matrix.
- Verify all meta-tests and negative fixtures.
- Verify that container inventory is clean according to `AGENTS_CONTAINER.md`.
- Report exact counts, commands, exit codes, transcript/evidence paths, and PASS/FAIL/SKIP/NOT RUN/CARRIED/BLOCKED classifications.

Do not pretend a skipped or unavailable gate passed.

Use `task framework:check` as the integrated composed gate once it exists; do not create a placeholder task and mark it accepted.

Live Neon/Fly/provider operations are not authorized by this prompt. Use fakes and local proofs. Mark live behavior `NOT RUN` or `OWNER ACTION` as appropriate.

---

## 7. Evidence, tracker and commit discipline

For every card:

1. Inspect and record the exact starting HEAD and relevant source state.
2. Implement the complete card.
3. Add the required positive, negative, mutation, failure, concurrency and conformance tests.
4. Run the relevant focused checks.
5. Inspect the complete diff.
6. Record exact commands, outputs, counts, exit codes and limitations.
7. Update the canonical tracker.
8. Create a focused local commit.
9. Advance to the next unblocked card automatically.

Evidence directory:

`plans/evidence/v0-2-0-impl/`

Use stable, versioned evidence names for each G3 card and one integrated G3 evidence index.

Tracker requirements:

- Update only the canonical `plans/miniapp-studio-v0.2.0/todo.md`.
- Follow existing V3 tracker conventions and evidence references.
- Keep statuses honest: complete, complete-as-scoped, partial, deferred, blocked, or not started as appropriate.
- Do not mark a card complete without its full acceptance evidence.
- Preserve historical tracker and review records.
- Do not synchronize old `plans/prompt82/todo.md` or former-worktree copies.
- Inspect `todo_plan.md` before changing it; do not replace its historical planning workflow blindly.

Commit each card or cohesive implementation unit separately using repository conventions. Local commits are authorized.

Do not stage or commit pre-existing unrelated work. Before each commit, inspect `git status`, the staged path list, and the actual diff.

No push, merge, branch operation, history rewrite, release, tag, deployment, or hosted infrastructure mutation is authorized by this prompt.

---

## 8. G2 carry-forward observations

Preserve the Prompt18/Prompt19 review records and all G2 acceptance.

Carry forward the following observations without reopening G2:

- O-01: broker hardening observation.
- O-02: authority taxonomy observation.
- O-04: TB policy-v2/document approval remains assigned to G5.
- O-05: no production Capability implementations existed at G2 closeout; G3-08 must honestly classify the catalog.
- O-06: internal conversation transcript excluded from the unpublished history; do not reintroduce it.
- O-07: framework manifest work assigned to G3-09.

Resolve or carry each item to its assigned G3/G5/G6 owner. Do not reopen G2 without concrete regression evidence.

Also verify the V3 adoption evidence (`v3-adoption-v1.log`). The tracker and `AGENTS.md` treat V3 as the governing implementation authority, while the historical plan header contains an earlier Proposed status. Do not silently rewrite the V3 plan. If the wording remains inconsistent, document the exact provenance and route the documentation/status correction through the proper versioned process, preferably G5. This metadata issue must not become an excuse to omit authorized G3 implementation.

---

## 9. Mandatory post-G3 adversarial checkpoint

After all ten G3 cards and the integrated acceptance matrix are complete:

1. Freeze a stable local review snapshot.
2. Record exact G2 base SHA, G3 head SHA, ancestry, and complete commit range.
3. Prepare the review evidence packet:
   - Changed-file summary.
   - Per-card implementation/acceptance mapping.
   - Policy registry and EX-01..EX-13 traceability.
   - Role/target and EX-08 matrix.
   - API v3 authoring/admission coverage.
   - Source-derived contract and immutable-snapshot proof.
   - Capability eight-area catalog and supported/deferred inventory.
   - Skills generation and drift evidence.
   - Provenance/tightening evidence.
   - Conformance results.
   - Framework manifest and public-surface snapshots.
   - `task framework:check` result.
   - Growth Gate and mutation-test results.
   - Complete test command/status/count evidence.
   - Known residuals and owner-only actions.
4. Create a narrow, independent adversarial-review prompt covering the whole post-G3 integrated system. Require the reviewer to inspect source, call paths, tests and evidence, not summaries.
5. Request independent review and preserve its report.
6. If findings are bounded and within approved scope, fix them autonomously and commission only the necessary focused re-review.
7. If a genuine structural blocker exists, preserve the worktree and report the exact conflict.

The post-G3 review is mandatory. Do not commission a broad review after every individual card.

**Stop at the post-G3 checkpoint after presenting the independent review report for assessment.** Do not begin G4 until the checkpoint is approved.

---

## 10. Explicit stop boundary

This prompt authorizes:

- All G3 implementation work.
- Bounded in-scope remediation.
- Local tests and conformance work.
- Versioned evidence and canonical tracker updates.
- Focused local commits.
- Preparation of the post-G3 independent review.

It does not authorize:

- GitHub push.
- PR creation if it requires an unapproved branch operation.
- Merge to `main`.
- Branch creation, switching, renaming, or rebasing.
- Release tagging or publication.
- Live Neon/Fly resource or credential operations.
- Production database changes.
- Any change to V3, locked ADRs, role model, Kernel primitives, provider scope, or product direction.

At completion, provide a milestone report with exact SHAs, all ten card dispositions, evidence links, test results, remaining observations, and the post-G3 review verdict.

**Do not stop after G3-01 or ask for another prompt to continue. Complete the entire G3 workstream, then stop only at the mandatory post-G3 independent review checkpoint.**