# AGENTS_FRAMEWORK.md — Miniapp Studio Framework Governance, Release, and Consumption Standard

**Document ID:** MS-FRAMEWORK-OPS-001  
**Version:** 1.0  
**Status:** Ready for owner adoption  
**Scope:** Miniapp Studio framework source, public contracts, nested Go modules, GitHub development and publication, official releases, release provenance, and every Miniapp consuming Studio as a dependency.

> **Core rule:** Miniapp Studio must be developed, verified, released, and consumed as one identifiable, reproducible framework product. A developer's checkout, a local worktree, a cached binary, a branch name, or a passing application test is not an official framework release.

This document is a normative companion to the repository's root `AGENTS.md`. Once adopted, the root `AGENTS.md` must link to it in its authoritative companion standards list. It supplements rather than replaces `AGENTS.md`, `AGENTS_ZERO_CLI.md`, `AGENTS_GUIDELINES.md`, `AGENTS_TODO.md`, `PRINCIPLES.md`, `AGENTS_PROTOCOL.md`, the `studio-ops` skill, approved ADRs, the Technology Boundary Policy, and release plans.

---

## 0. Authority, precedence, and mandatory language

The words **MUST**, **MUST NOT**, **SHOULD**, **SHOULD NOT**, and **MAY** are normative.

Apply the following precedence:

1. Explicit owner authorization and human-authority boundaries.
2. Ratified ADRs, approved architecture, active technology policy, frozen release plans, and explicit task instructions.
3. Root `AGENTS.md` and this `AGENTS_FRAMEWORK.md`.
4. `AGENTS_ZERO_CLI.md`, `AGENTS_GUIDELINES.md`, `AGENTS_TODO.md`, `PRINCIPLES.md`, `AGENTS_PROTOCOL.md`, and applicable Skills.
5. General engineering conventions.

A narrower rule may strengthen a higher-level rule. It may not silently weaken or bypass it. If two governing documents genuinely conflict, identify the exact conflict and evidence, preserve the current state, and escalate only the decision that cannot safely be resolved within existing authority.

This document does not authorize a push, merge, branch deletion, tag, release, production deployment, credential operation, live provider mutation, or destructive data operation. Those actions remain subject to the owner-authority rules in `AGENTS_ZERO_CLI.md` and the current explicit authorization.

## 1. Product boundary and framework ownership

### 1.1 What Miniapp Studio is

Miniapp Studio is a Go framework, SDK, runtime, toolchain, policy and conformance system for authoring, validating, operating, and delivering Miniapps. It is not a hosted control plane, Builder, coding-agent workspace, or third application runtime role.

The two Miniapp application roles remain:

- **Role 2a:** bounded conversational/agent runtime, on its approved Fly Sprite target.
- **Role 2b:** deterministic application authority and durable Core, on its approved Fly Machine target.

Browser/UI/edge code is presentation and ingress, not an additional authority role. External coding agents work in their own development environments; they are not deployed Studio roles.

### 1.2 Studio owns generic infrastructure; Miniapps own business domains

Studio owns generic, reusable mechanisms for arbitrary Miniapps, including API contracts and execution classes, SDK/runtime machinery, capability and authorization mechanisms, lifecycle and isolation, admission, validation, conformance, evidence, budgets, provider integration mechanisms, and deployment/operations tooling.

Each Miniapp owns its business entities, domain schemas, rules, workflows, business approvals, customer/operator behavior, and domain-specific integrations.

Before adding a framework abstraction, apply the A–E filter in ADR-0017:

- **A — Generic:** Does this govern arbitrary Miniapp development or operation?
- **B — Application-owned:** Could this be ordinary Miniapp domain logic?
- **C — Necessary:** Is cross-Miniapp need demonstrated rather than anticipated?
- **D — Existing mechanism:** Can an existing contract, capability, policy, template, validator, or extension point solve it?
- **E — Minimal:** Is this the smallest reusable abstraction that meets the demonstrated need?

A one-Miniapp requirement is not sufficient justification for a Studio-wide abstraction. Missing generic framework functionality must go through the Framework Growth Gate; it must not be hidden in a private Miniapp workaround.

### 1.2.1 v0.2.12 framework freeze and extension-only providers

The v0.2.12 framework is frozen: Kernel, Runtime, SDK, T1, core lifecycle,
authorization, effects, execution machinery, existing provider-neutral APIs,
and extension boundaries accept only reproducible bug fixes, security fixes,
necessary reliability/compatibility corrections, and documentation corrections
that match behavior. v0.2.12 closes G-01 (stale `PENDING` effect ownership)
within the existing K5/K6 contracts. Every future core change must have a demonstrated defect
or regression, a reproduction test, a focused correction, regression coverage,
and relevant compatibility and release-gate evidence.

New framework capabilities, general-purpose abstractions, external provider
integrations in core, convenience APIs, speculative features, alternative
implementations of existing lifecycle/effect/authorization/scheduling/persistence
machinery, and architecture-changing refactors without a demonstrated defect
are not accepted. External provider integrations MUST be delivered through
independently versioned Go library extensions using existing Studio public
contracts. The normative policy is
`docs/architecture/freeze-guidance.md`; the extension contract is
`docs/architecture/library-extensions.md`; the current provider inventory and
migration sequence are in `docs/architecture/provider-integrations.md`.

### 1.3 API v3 is the universal application boundary

Every Miniapp business operation MUST use the supported Miniapp API v3 registration and execution machinery, the correct execution class, T1, Kernel K1–K8, and applicable framework facilities.

The Miniapp supplies business semantics and typed operation definitions. Studio supplies admission, authorization enforcement, lifecycle, capability execution, durable Effects, persistence/transaction mechanisms, idempotency, fencing, budgets, audit/evidence, recovery, and runtime integration where the framework owns those guarantees.

Miniapps MUST NOT build competing dispatchers, schedulers, effect engines, authorization frameworks, persistence adapters, outboxes, receipts, or other infrastructure already supplied by Studio. Internal domain functions may compose business logic, but they must not create unregistered or privileged side doors around API v3.

Skills and prompts teach correct use; they are not enforcement. Enforce requirements through code, typed contracts, static checks, admission, runtime checks, conformance, and release gates.

---

## 2. Repository identity and source-of-truth rules

### 2.1 One authoritative Git repository

The official repository is `PithomLabs/miniapp-studio`, with `main` as the protected integration and release source of truth.

The repository's Git history, merged `main`, release tags, GitHub Releases, and verified module archives define published framework identity. A local checkout or patch is not an official source revision until its change is merged into the authoritative repository.

Agents MUST record, before modifying source:

- Repository URL and exact checkout path.
- Current branch and full commit SHA.
- `origin` URL and fetched `origin/main` SHA.
- Dirty/staged/untracked state.
- Go toolchain version and effective `GOWORK`/`GOFLAGS` context when relevant.
- Active plan, ADR, policy, and applicable `AGENTS.md` files.

Never assume a branch name or abbreviated SHA identifies the reviewed source. Resolve full object IDs.

### 2.2 Worktrees and clones

- Use an isolated branch/worktree for each independent framework change or release preparation.
- Never overwrite, reset, clean, or repurpose an existing worktree with unknown or valuable state.
- Preserve historical integration worktrees and review snapshots as evidence when a new forward-port is created.
- A patch created from a no-Git source snapshot MUST be applied and verified against a genuine Git checkout before it can be published.
- Record the exact base commit, resulting commit/tree, diff statistics, changed-file inventory, and patch digest.
- Use repository-relative patch paths. Absolute workstation paths, local secrets, caches, generated binaries, and unrelated files MUST NOT enter a publication patch.

### 2.3 Source snapshots are not releases

A copied source tree, downloaded archive, local replacement, development worktree, or cached admission binary is not an official framework version. It may be used for explicit development and testing, but must be labelled as such and must not be confused with release-mode provenance.

### 2.4 Preserve history and evidence

Accepted reviews, prior patches, versioned evidence, and superseded releases are historical records. Do not rewrite them to make a later result appear cleaner. Corrections are recorded as new evidence and, where needed, dated supersession notes that preserve the original statement.

---

## 3. Framework module catalog and dependency topology

### 3.1 Discover the actual module set

Do not maintain a guessed list of modules. Derive the official module catalog from the repository's actual `go.mod` files and release policy.

For each Go module, record:

- Canonical module path.
- Repository-relative module root.
- Whether it is independently versioned/released.
- Its direct framework dependencies.
- Its compatibility relationship with the root release.
- The tag namespace used for its release.
- Required tests and release gates.

The current repository has a root module and separately versioned nested modules, including `kernel`, `t1`, `runtime`, and `sdk`. This list MUST be revalidated against the actual release candidate. New or retired modules require an explicit catalog update in the same change that introduces or removes the module.

### 3.2 Nested modules are independent Go modules

Go nested modules have independent module versions and checksums. A parent module's `replace` directives do not propagate to consumers of that parent module. The root and each nested module therefore require explicit dependency and release treatment.

A release MUST identify every module that is part of the supported framework release. It MUST NOT assume that publishing the root module alone publishes or pins nested module content.

### 3.3 Dependency policy

Before adding or changing a dependency:

1. Read the active Technology Boundary Policy and relevant ADRs.
2. Run the required dependency-policy Taskfile gate.
3. Establish why the dependency is needed and why existing Studio mechanisms are insufficient.
4. Identify the exact package boundary where the dependency belongs.
5. Record version, checksum, license/security considerations, and compatibility impact.
6. Obtain owner approval when the policy reserves the decision.

Provider SDKs belong in Miniapp-owned packages where permitted, not framework core packages prohibited by policy. River/DBOS and other execution dependencies may be imported only in the centralized adapters and classes authorized by the active policy. No new database, queue, workflow engine, provider substrate, or Kernel primitive is permitted without its required policy/ADR approval.

---

## 4. Framework development lifecycle

Every framework change MUST follow this lifecycle, scaled to its risk. Small, isolated fixes do not require unnecessary ceremony; changes to trust boundaries, public contracts, persistence guarantees, or release identity require the stronger gates below.

### 4.1 Classify the change before implementation

Classify each change as one or more of:

- Internal implementation change with no public contract impact.
- Bug/security/correctness fix.
- Public Go API or SDK change.
- API v3 wire-contract or execution-class change.
- Kernel/T1 contract or module-boundary change.
- Capability, authorization, credential, or Effect change.
- Persistence, migration, transaction, RLS, idempotency, fencing, or recovery change.
- Admission, policy, manifest, provenance, or conformance change.
- Generator, template, Skill, scaffold, or developer-workflow change.
- Deployment, release, or operational contract change.
- Technology-boundary or framework-architecture change.

The classification determines the required ADR, tests, review, version impact, migration plan, and release gates. Do not label a trust-boundary change as a routine refactor to avoid review.

### 4.2 Investigate the underlying problem first

For defects, regressions, and review findings:

1. Reproduce the defect on the unmodified or recorded baseline where practical.
2. Identify the violated invariant and the mechanism that allowed the defect.
3. Trace all relevant callers, entrypoints, package/module boundaries, process boundaries, persistence, authorization, retries, and recovery paths.
4. Determine the owning component. Fix the invariant at that boundary.
5. Search for equivalent paths that share the same failure mechanism.
6. Add a regression test that fails before the fix and passes after it.
7. Add positive and negative tests. For security changes, attempt to bypass the correction.
8. Run the relevant gates and record residual uncertainty honestly.

A green test is not the goal; a correct invariant is. Never suppress a finding, broaden an allowlist, weaken an assertion, add an arbitrary retry, or change expected behavior merely to obtain a green result.

### 4.3 Public contract and architecture changes

Changes to exported APIs, API v3 schemas, operation registration rules, module ownership, Kernel K1–K8, T1 contracts, capability/Effect contracts, policy registries, manifests, provenance, or supported deployment contracts MUST:

- Identify all consumers and compatibility obligations.
- Include a version/migration/deprecation strategy.
- Update source-derived contracts and generated artifacts using the canonical toolchain.
- Add compatibility and negative tests.
- Update Skills, templates, scaffolds, docs, and conformance as applicable.
- Receive the required independent review when a public contract or trust boundary materially changes.

Never manually edit a generated manifest, lock, or derived contract if the canonical source and generator own it. Regenerate through the approved Taskfile workflow and verify the resulting diff.

### 4.4 ADR and framework-growth requirements

An ADR or versioned policy amendment is required when a change:

- Alters a locked architecture or ownership boundary.
- Adds/removes/changes a framework-wide primitive or capability model.
- Changes security, credentials, tenancy, role, or trust boundaries.
- Adds a technology substrate or changes an approved dependency boundary.
- Changes public versioning, compatibility, module topology, or release provenance.
- Changes deployment or lifecycle guarantees.

Use the Framework Growth Gate and ADR-0017 A–E filter. A new generic mechanism must demonstrate cross-Miniapp value and must not centralize business-domain logic.

### 4.5 Implementation and commit discipline

- Work from an isolated branch based on verified `origin/main`.
- Keep changes bounded, coherent, and reviewable.
- Commit completed work in focused commits under the standing owner authorization for local commits.
- Do not push, merge, tag, release, delete remote branches, or deploy without explicit authorization.
- Do not amend or rewrite published history.
- Preserve unrelated dirty changes and existing worktree state.

---

## 5. Tests, verification, and evidence

### 5.1 Taskfile-first and zero-CLI

Taskfiles are the canonical repeatable operational interface. Scripts carry operational logic; Taskfiles orchestrate. CI mirrors the repository's canonical Taskfile gates.

Agents must run operations themselves. Do not ask the owner to assemble shell commands, paste credentials, run tests, or create transcripts. Owner-terminal actions are provided as one approved Taskfile action after all agent-side work is complete.

Every new repeatable human operation MUST be exposed through a repository-owned script and Taskfile target before it is documented as a manual procedure.

### 5.2 Affected tests and full gates

Run the narrowest sufficient test set for each increment, then the required package/module/integration/conformance gates for its risk class. Carry forward prior greens only when the tested source and dependencies are unchanged.

At minimum, use the repository's current approved gates as applicable:

- `task policy:check` for dependency/policy changes.
- `task kernel:check` and `task kernel:test` for Kernel changes.
- `task t1:test` (hermetic) and `task t1:test:db` (live legs) for T1 changes.
- `task sdk:test` for SDK changes.
- `task runtime:test` for runtime changes.
- `task dev:check` for static/build checks.
- `task dev:test` for the approved local PG18 database lane where applicable.
- `task release:gates:hermetic` for the hermetic release gate.
- `task release:gates:db` for the distinct local PG18 database gate.
- `task release:gates:ci-parity` for CI parity.
- `task framework:check` for the complete framework gate when required by the release plan.

The exact task names and scope MUST be discovered from the current repository. This list is not authority to invent a task or claim a gate passed when absent or not run.

### 5.3 Evidence classification

Every acceptance statement must be classified accurately:

- **Code-verified:** source inspection establishes the path/invariant.
- **Unit-tested:** isolated code/tests, possibly using fakes.
- **Integration-tested:** collaborating real components in a controlled environment.
- **Live-tested:** the actual external provider, platform, or deployed environment was exercised.
- **NOT RUN / BLOCKED / UNVERIFIED:** not executed or not proven.

A fake provider does not prove a live provider. A compile does not prove runtime behavior. An HTTP 202 does not prove deletion. A unit test does not prove a database constraint or RLS behavior unless the real database is exercised.

### 5.4 Database lanes and owner-terminal proof

Follow the current `docs/dev-contract.md`, ADRs, and active policy. At the current baseline, PG18 is the approved database major; use the prescribed local Docker PG18 lane and separate owner-authorized Neon/hosted lanes according to the repository's actual task map. Do not use Fly Managed Postgres. Do not introduce PG19 release gates unless a new approved policy explicitly changes the standard.

A skipped or unavailable DB lane is NOT RUN or BLOCKED. Never label it PASS or imply that a hermetic gate covered it. Production databases are never test targets for an agent session.

### 5.5 Evidence retention

- Every evidence-producing task writes a versioned evidence log under the work unit's evidence directory.
- Include timestamp, target commit/tree SHA, toolchain, exact Taskfile target, exit code, pass/fail/skip counts, and environment class.
- Never overwrite prior evidence. Use the next version or a dated append-only addendum according to `AGENTS_TODO.md`.
- Redact secrets before retaining evidence. Verify that logs, JSON, test output, build metadata, and diffs contain no secrets.
- Link tracker items and PR claims to evidence artifacts.

---

## 6. Independent review and security gates

### 6.1 When independent adversarial review is mandatory

Independent review is required at the checkpoints already mandated by root `AGENTS.md`, and additionally whenever a change introduces or materially changes:

- A trust boundary or principal/role authority.
- Credential minting, custody, exchange, or provider-effect access.
- Tenant isolation or RLS enforcement.
- Public API/SDK contracts or compatibility rules.
- Kernel/T1 dependency seals or module provenance.
- Durable Effect, idempotency, fencing, retry, receipt, or recovery guarantees.
- Admission, policy, manifest, or release identity.
- Deployment authorization, artifact trust, or rollback guarantees.

Do not commission a separate adversarial review for every ordinary task. Use focused reviews for bounded risks and integrated reviews for combined authority systems.

### 6.2 Reviewer independence and method

Where possible, use a reviewer/session independent of the implementation author. The reviewer must inspect the actual source, call paths, configuration, fixtures, binary/build identity, and evidence—not just the implementation summary.

A review prompt must specify:

- Exact base/head/source identity and changed files.
- Threat model and trust boundaries.
- Load-bearing invariants.
- Positive and negative attack cases.
- Commands/Taskfile targets and required environment.
- Read-only rule for the reviewer.
- Finding severity and required evidence.
- Explicit verdict: APPROVE, APPROVE WITH BOUNDED FINDINGS, or REJECT.

Findings require file/symbol or path/line, reproduction, impact, severity, blocking status, and smallest root-cause correction.

### 6.3 Review outcomes

- **APPROVE:** continue to the next approved step.
- **APPROVE WITH BOUNDED FINDINGS:** fix findings within existing architecture, add regression evidence, and perform focused re-review when the finding affects the reviewed trust boundary. Track non-blocking residuals.
- **REJECT / structural blocker:** stop the affected workstream, preserve source and evidence, establish root cause, and escalate only the actual architectural/authorization conflict.

A bounded finding is not a reason to restart the whole project or redesign unrelated systems. A security bypass is not a bounded cosmetic issue.

---

## 7. GitHub development and PR process

### 7.1 Branch and repository policy

- `main` is the authoritative integration and release branch.
- Work occurs on short-lived topic branches based on the latest verified `origin/main`.
- No direct development commits to `main`.
- No force-push to shared branches.
- No history rewrite after a branch has been reviewed or merged.
- Delete merged topic branches only after unique commits/evidence have been integrated and verified.
- Protect `main` with required PR review and required status checks to the extent supported by the GitHub plan and repository configuration. Verify actual settings; do not claim protection exists based on this document alone.

### 7.2 PR requirements

Every framework source change intended for `main` MUST enter through a pull request unless an explicit emergency procedure is authorized and documented.

A PR must contain:

1. Clear title and bounded objective.
2. Root cause or motivation, not just symptom description.
3. Scope and non-goals.
4. Changed modules and public contracts.
5. Compatibility/version impact.
6. Security/trust-boundary analysis where applicable.
7. Migration/deprecation/rollback plan where applicable.
8. Taskfile gates executed and their evidence links.
9. Exact test pass/fail/skip results and NOT RUN items.
10. Independent review result when required.
11. Known residuals and owner-only steps.
12. Confirmation that generated artifacts, manifests, module metadata, Skills, docs, and conformance were updated when required.

PR authors MUST NOT describe checks as green if they were skipped, not run, or carried from a different source tree without a valid unchanged-source basis.

### 7.3 Merge conditions

A PR may be merged only when:

- The diff is scoped and all changed files are accounted for.
- Required CI and Taskfile gates pass.
- Required independent reviews pass.
- All blocking findings are closed.
- Non-blocking findings are recorded with owner/agent disposition and follow-up.
- Required ADR/policy/contract updates are merged.
- The merge target is the intended `main` and the branch is not stale in a way that invalidates tests.

Owner authorization is required for the merge under the current authority model unless a separately approved automation policy explicitly delegates it. Merging does not authorize tagging, release publication, or deployment.

### 7.4 After merge

Record the merge commit SHA and resulting tree. Verify the PR changes are present on `origin/main`, inspect the final diff, and ensure no unmerged implementation/evidence commits remain on topic branches. A merged PR is not itself a framework release.

---

## 8. Framework versioning and compatibility

### 8.1 Separate version identities

Do not conflate:

- Git commit SHA.
- Root framework Go module version.
- Nested Go module versions.
- API v3 contract version.
- Framework manifest/contract digest.
- SDK/runtime/T1 compatibility versions.
- Admission tool binary identity.
- Miniapp artifact version.
- Deployment revision.

Every release and consumer must be able to identify the exact combination it uses.

### 8.2 SemVer rules

Use Semantic Versioning for each published Go module and the framework release family.

- **Patch:** backward-compatible bug fixes, security corrections, and documentation/tooling changes with no public contract break.
- **Minor:** additive functionality and compatible contracts. While a module is `0.y.z`, the minor version may still carry breaking changes under SemVer's pre-1.0 rules; therefore every such change MUST explicitly document compatibility impact and migration requirements.
- **Major:** stable API/contract incompatibility requiring a new major module path or other Go-compatible major-version transition.

Never put a breaking public API or wire-contract change into a patch release. The module version and API v3 contract version are distinct: an API contract version changes only through its approved versioning process.

### 8.3 Root and nested module release family

Follow the repository's established root plus nested-module tag convention. For the current release family this has included a root tag and independently versioned nested module tags for `kernel`, `runtime`, `sdk`, and `t1`.

Before each release, regenerate the module catalog from actual `go.mod` files and the approved release set. Publish tags for every independently consumed module included in the release. Do not invent tags for nonexistent modules or omit a module used by a supported release configuration.

For a lockstep release, all included module tags MUST resolve to the same approved release commit unless a documented module-specific release policy explicitly says otherwise. The root GitHub Release page represents the release family; nested module tags remain ordinary Git tags unless the release policy states otherwise.

### 8.4 Immutable tags

- Release tags MUST be created only on the exact verified merged `main` commit.
- Use annotated tags; use signed tags when the repository's signing identity and verification policy are configured.
- Never move, force-update, or silently delete/recreate a published tag.
- If a release is wrong, publish a new corrective version and clearly document the supersession. Do not repair published history by retargeting tags.
- Verify tag objects peel to the intended commit. Verify all root and nested tags before publication.

---

## 9. Official release process

A release is a governed sequence, not a `git tag` command issued against whichever checkout happens to be open.

### 9.1 Release candidate preparation

Create a release plan and one canonical tracker. Record:

- Proposed version and SemVer rationale.
- Exact candidate `main` SHA.
- Root and nested module catalog.
- API/SDK/runtime/T1 compatibility matrix.
- Go toolchain and dependency policy identity.
- Framework manifest and contract digests.
- Migration and deprecation impact.
- Required release gates.
- Required independent review.
- Release notes and rollback guidance.
- Outstanding owner-authorized operations.

Release preparation occurs on an isolated branch/PR. Do not tag the branch or an unmerged commit.

### 9.2 Release gates

The release plan MUST define the relevant gates and distinguish hermetic, database, hosted, and live platform evidence. At minimum, as applicable:

- Dependency policy and module catalog checks.
- Formatting, vet, build, package tests, and race tests for touched packages.
- Kernel and T1 module gates.
- SDK and runtime module gates.
- API v3 and wire contract checks.
- Admission, provenance, module-boundary, policy, and conformance checks.
- Generator/scaffold/template/Skill consistency checks.
- Framework manifest regeneration and digest verification.
- Hermetic release gate.
- Local PG18 database release gate.
- CI parity and clean-checkout verification.
- Independent adversarial review at required checkpoints.
- Fresh consumer test using published module versions without local Studio replacements.

Hosted Neon, Fly, OAuth, connector, or production checks remain separate owner-authorized lanes. Their absence MUST be recorded as NOT RUN/BLOCKED; they must not be implied by local green tests.

### 9.3 Release provenance manifest

Every release family MUST publish a machine-readable release identity record (for example `modules.lock` or the repository's approved equivalent) with at least:

- Release family version.
- Exact Git commit and tree identity.
- Canonical module paths.
- Exact module versions.
- Go module `h1:` sums for each independently published module.
- Module tag names and peeled target commit.
- Go toolchain version.
- API/SDK/runtime/T1 compatibility identifiers.
- Framework manifest/contract digest.
- Required dependency/policy identity.

The record must be generated from repository/module metadata and validated by a release gate. It must not be hand-maintained in a way that can silently drift.

**No self-referential checksum:** a root module cannot authenticate its own archive by embedding its own archive checksum inside that same archive. The root module archive checksum must be anchored externally by the consuming module's verified `go.sum`/Go module checksum process and, where required, an operator-supplied release lock or signature/attestation. A shipped lock may enumerate nested module sums and release identities, while its own integrity is bound by the externally verified root module checksum. The operator lock may further restrict the shipped manifest; it MUST NOT weaken or override it to allow an unapproved module.

### 9.4 Build identity and admission-tool identity

Admission and validation binaries MUST be bound to the exact framework release they enforce.

- Verify Go build metadata (`debug.ReadBuildInfo` or equivalent) against the approved module lock.
- Verify module path, exact version, expected checksum, and absence of unapproved replacements.
- Verify relevant framework sources/build inputs and toolchain identity.
- Derive cache keys from content/build identity, not modification time alone.
- A stale binary MUST NOT be able to mask a changed admission rule.
- The trusted framework root or module provenance MUST be resolved using the supported release-mode identity mechanism, not a floating local path.
- Admission and build MUST use the same effective Go workspace/module graph, toolchain, relevant environment, and build tags. Never set `GOWORK=off` for admission while allowing the build to honor a different `go.work` graph.

### 9.5 Clean consumer verification

Before release, create a disposable clean consumer outside the Studio repository/workspace.

It MUST:

- Require exact official module versions.
- Have no local `replace` to a developer checkout.
- Have no accidental `go.work` redirection.
- Download modules from their official tags/archives.
- Verify checksums and module integrity.
- Build and run relevant admission/contract checks using the same module graph as compilation.
- Prove that nested module dependencies are available under their own version tags.
- Verify module provenance without relying on directory ancestry in the module cache.

A test that passes only because it sees a local checkout is not evidence that the published release is consumable.

### 9.6 Merge and publication sequence

The normal sequence is:

1. Complete release candidate PR and all required reviews.
2. Owner authorizes and merges the release PR to `main`.
3. Fetch `origin/main` and verify the exact merged SHA and tree.
4. Recompute the release identity and all module lock/checksum data against that exact SHA.
5. Run the final pre-tag guard: `origin/main` must still equal the chosen release SHA; otherwise abort and recalculate.
6. Create all required annotated root/nested module tags on that exact SHA.
7. Verify local tag objects and peeled targets.
8. Push all release tags in one controlled operation through the approved release Taskfile/script.
9. Create the root GitHub Release for the exact root tag/commit, with curated release notes, compatibility/migration notes, and evidence links.
10. Re-fetch and verify GitHub tags, release target, published state, and module downloadability.
11. Record the final release SHA, tag object IDs, peeled commit IDs, module sums, release URL, and evidence.

The tag/release operation requires explicit owner authorization. A script's guard is mandatory but does not itself grant authorization.

### 9.7 GitHub Release contents

A GitHub Release MUST state:

- What changed and why.
- Security/correctness fixes.
- Public API or compatibility changes.
- Root and nested module versions included.
- Required consumer migration actions.
- Known limitations and unrun hosted gates.
- Framework manifest/contract identity.
- Evidence and provenance references.
- Rollback/recovery guidance.

Generated notes may supplement curated notes; they must not be the only explanation for a framework release with meaningful contract or security changes.

---

## 10. GitHub Actions and supply-chain controls

### 10.1 CI must validate the same contracts as local Taskfiles

CI should call or faithfully mirror the canonical Taskfile gates. CI parity is itself checked by a repository-owned gate. Do not maintain one test definition for local use and a divergent one for GitHub Actions.

CI must report separate hermetic, database, and owner-terminal lanes. It must not claim hosted Neon/Fly proof when the workflow did not execute those operations.

### 10.2 Least privilege

- Use the minimum GitHub Actions permissions required by each workflow.
- Pin third-party Actions to immutable commit SHAs according to repository policy.
- Do not expose release credentials to untrusted pull requests.
- Separate build/test workflows from tag/release publication workflows.
- Use protected environments and owner approval for publication credentials where available.
- Prefer short-lived OIDC/workload identity over long-lived secrets when supported and approved.
- Never place tokens, DSNs, signing keys, connector credentials, or private data in artifacts, logs, source, or commit messages.

### 10.3 Release artifact integrity

- Verify source commit, tag object, Go module checksums, build inputs, and manifest digest.
- Do not publish binaries built from a dirty tree or unidentified worktree.
- If binaries or archives are attached, record SHA-256, target platform, toolchain, source commit, and build procedure.
- Keep generated caches and local build products out of release source and patches.
- Preserve immutable evidence and release attestations according to repository retention policy.

---

## 11. Miniapp dependency and consumption contract

A Miniapp MUST consume a named, versioned, verified Studio release. It must never rely on whichever local Studio checkout happens to be present.

### 11.1 Official release mode

In release/CI/production-consumption mode:

- Pin every directly consumed Studio Go module to an exact official semantic version.
- Retain and verify `go.sum` entries for all consumed modules.
- Do not use local filesystem `replace` directives for Studio modules.
- Do not allow an unapproved `go.work` to redirect framework modules.
- Verify the release manifest/module lock and build metadata against the expected release identity.
- Run `go mod verify` or the repository's approved equivalent.
- Run framework contract/admission checks using the same dependency graph as the actual application build.
- Fail closed on missing, ambiguous, replaced, mismatched, or unverifiable framework modules.

Do not require every Miniapp to directly import every Studio module. Direct requirements should match the actual packages it uses and the officially documented module compatibility set. The release lock records the complete supported release family; the Miniapp lock records its actual dependency graph.

### 11.2 Explicit local development mode

A Miniapp may use a local Studio checkout for active framework development only through an explicit, documented development mode.

Requirements:

- The developer/operator opts in explicitly (for example, a dedicated `-dev-studio-root` or approved Taskfile variable).
- The tool prints/records `UNRELEASED DEVELOPMENT FRAMEWORK` and the exact source tree/commit/digest.
- Canonical module roots and provenance are still verified; a path string alone grants no trust.
- The effective `go.work`, `go.mod` replacements, environment, build tags, and dependency graph are recorded.
- Admission and build resolve the exact same graph.
- Development results are not labelled official release conformance or production provenance.
- There is no silent fallback from release mode to development mode.

### 11.3 No floating defaults or moving worktree references

Prohibited in authoritative release configuration:

- A default absolute path to a developer's machine or worktree.
- A branch name or `latest` reference as a substitute for an exact version.
- A cached admission binary trusted only because it exists or is newer by mtime.
- A local replacement hidden in a tools submodule while the application uses published modules, or vice versa.
- Different `go.work`/`GOWORK`/`GOFLAGS` contexts for admission and compilation.

Explicit local development overrides are allowed only under §11.2 and must not leak into release builds or published module metadata.

### 11.4 Miniapp architecture and business logic

Every Miniapp consumer must:

- Use API v3 and the supported execution class for each operation.
- Use framework-provided Kernel, T1, SDK, runtime, Capability, Effect, authorization, lifecycle, evidence, and deployment mechanisms as applicable.
- Keep business entities, domain schemas, workflows, rules, and business approvals in the Miniapp.
- Keep plumbing and generic infrastructure in Studio.
- Respect Role 2a/Role 2b separation and all credential/tenant boundaries.
- Pass admission, static, dependency, policy, contract, and conformance checks.
- Treat Skills as guidance, not security enforcement.

A passing import/build does not establish that a Miniapp follows the framework architecture. Admission and conformance are required.

### 11.5 Upgrade process for consumers

A Miniapp upgrades Studio in a dedicated, reviewable dependency change:

1. Select a published release, not a branch or local snapshot.
2. Review release notes, compatibility matrix, migration notes, and known residuals.
3. Update all directly consumed root/nested module versions coherently.
4. Update `go.sum` and the Miniapp's expected release lock/manifest identity.
5. Remove obsolete local replacements and unintended workspace redirects.
6. Rebuild admission tooling from the new verified modules.
7. Run contract, admission, module, unit, integration, database, and conformance gates appropriate to the affected modules.
8. Inspect generated manifests and API v3 contract diffs.
9. Test migration/rollback compatibility where persisted state or wire contracts changed.
10. Commit the dependency upgrade separately from unrelated business changes.

Never upgrade only one nested module if the release compatibility matrix requires a coherent release family. Never downgrade silently to make tests pass. Keep an explicit rollback version and migration compatibility record.

### 11.6 Consumer CI and deployment attestation

The Miniapp's CI and release workflow should record:

- Studio release family and exact module versions.
- Exact module sums and lock identity.
- API v3/manifest contract digest.
- Toolchain and effective workspace identity.
- Admission result and evidence.
- Built artifact digest and source revision.
- Target environment and deployment revision.

A deployed Miniapp must be traceable back to the exact Studio modules used to compile and admit it. A deployment using local or unverified framework code MUST be clearly classified as development and MUST NOT be represented as an official production build.

---

## 12. Deployment boundaries

### 12.1 Framework publication is not Miniapp deployment

Publishing Miniapp Studio to GitHub (merge, Go module tags, GitHub Release) and deploying a Miniapp to Fly are separate lifecycles with separate authorization.

Miniapp Studio itself remains a framework/toolchain and is not a hosted control plane. A GitHub Release publishes framework source/module identities and release evidence; it does not deploy a Miniapp or authorize production use.

### 12.2 Miniapp deployment

A Miniapp deployment must use an immutable, admitted, versioned artifact and the approved Studio deployment workflow.

- Role 2a belongs on the dedicated Fly Sprite execution target where required by the approved architecture.
- Role 2b durable Core/services belong on Fly Machines.
- The browser is not an authority role.
- Provider/connector credentials remain in the approved connector/operator custody boundary; Miniapp runtimes receive scoped references/capabilities, not raw production credentials.
- Deployment, activation, and authorization are distinct operations.
- Staging/preview evidence does not prove production readiness.
- Rollback identifies the exact prior artifact and configuration; it does not blindly reverse external business effects.

### 12.3 Promotion and production authority

Production deployment, live Neon mutations, credential issuance/rotation, OAuth consent, real provider effects, and production activation remain owner-controlled unless an explicit approved policy delegates a specific operation.

Agents MUST complete all local/fake and non-live work before handing over an owner action. Provide one consolidated owner action through the approved Taskfile/dashboard mechanism, not a sequence of hand-assembled CLI commands.

---

## 13. Framework release and consumer readiness gates

A framework release is ready only when all applicable gates pass or are honestly classified as owner-terminal/NOT RUN with explicit release-policy disposition.

### 13.1 Framework source gate

- Source is on the intended branch and commit.
- Working tree is clean for the release candidate.
- Every file in the diff is accounted for.
- No local secrets, caches, temporary files, or generated binary artifacts are included.
- All required ADRs, policy, docs, Skills, templates, manifests, and generated outputs are aligned.

### 13.2 Contract and enforcement gate

- API v3 contract and compatibility checks pass.
- Module boundary and dependency policy checks pass.
- Admission/provenance checks pass on real dependency graphs.
- Negative controls prove forbidden behavior remains denied.
- Capability/Effect authorization and lifecycle guarantees are covered.
- Framework manifest and lock are generated from authoritative sources and match their expected digest.
- No parallel infrastructure or bypass path was introduced.

### 13.3 Runtime and data gate

As applicable:

- Unit, race, integration, crash, concurrency, and recovery tests pass.
- Database migrations and constraints are exercised on approved PG18 lanes.
- RLS, grants, tenancy, idempotency, fencing, receipts, and transaction boundaries are verified at the real database boundary.
- River/durable workflow and Effect behavior is tested under interruption and duplicate delivery.
- Hosted Neon and live Fly lanes are recorded separately and only run with owner authorization.

### 13.4 Consumer gate

- Clean consumer uses exact published module versions.
- No Studio local replace in release configuration.
- Module downloads/checksums verify.
- Admission and build use the same module/workspace graph.
- Framework identity and binary identity agree.
- A representative Miniapp builds, admits, and passes contract/conformance tests from the published artifacts.

### 13.5 Release publication gate

- Required PR merged to `main`.
- Release SHA is the exact fetched `origin/main` tip selected for the release.
- Root and nested module tags are absent before creation and all point to that exact commit after creation.
- Tags are annotated (and signed where configured) and immutable.
- GitHub Release targets the root release tag and exact commit.
- Release notes, checksums, module lock, evidence, and migration/rollback notes are present.
- Post-publication module download and clean consumer verification passes.

No release is declared complete based solely on local package tests or a successful PR merge.

---

## 14. Release correction, incident, and rollback policy

### 14.1 Defective release

If a published release has a defect:

1. Establish the affected versions, commits, modules, artifacts, and consumers.
2. Assess severity, exploitability, data impact, and compatibility.
3. Publish an advisory/issue and record known impact.
4. Prepare a corrective release from the current authoritative `main`.
5. Preserve the defective tag and historical evidence; do not move it.
6. Mark the old release as superseded/yanked/deprecated only through supported GitHub and Go module mechanisms and with accurate guidance.
7. Provide upgrade and mitigation instructions.
8. Verify the corrective version with the same release gates.

Never force-push a new target to an existing release tag.

### 14.2 Consumer rollback

Consumers must pin the prior known-good version and preserve migration compatibility information. Rollback of code is distinct from database rollback and external-effect compensation. Never imply that changing a module version undoes already-executed business operations.

### 14.3 Root-cause and systemic review

For every release incident, identify the violated invariant and why prevention failed. Search for equivalent issues in other modules, scripts, entrypoints, CI jobs, and consumer integrations. Add regression tests and update this standard or the owning policy when the process itself allowed the failure.

---

## 15. Agent execution, communication, and owner TODOs

### 15.1 Autonomous engineering within authority

Agents are authorized to investigate, edit, test, document, create focused local commits, and advance the approved plan within the repository's standing mandate. A completed card is a reason to advance, not to ask for another prompt.

Agents must not claim background execution when the environment only supports active turns. When a session limit is reached, write a complete resumable checkpoint and continue when the next supported execution session is active.

### 15.2 Owner-reserved actions

The following remain owner-controlled unless explicitly delegated by a ratified policy:

- Pushes and merges.
- Tag creation and release publication.
- Production deployment and promotion.
- Live Neon/Fly mutations or provisioning.
- Credential issuance, rotation, revocation, and rescoping.
- OAuth/MFA/dashboard consent.
- Real external effects or model spend beyond authorized scope.
- Destructive data/infrastructure changes.

Agents must complete all independent work first and record an `OWNER-TODO` with the exact action, why it is owner-only, the affected gate, what remains unblocked, and the evidence needed after the action. Use the single-action zero-CLI handoff in `AGENTS_ZERO_CLI.md`.

### 15.3 Communication

Report meaningful milestones, not routine activity. Each checkpoint states:

- Completed tasks and exact commit/tree IDs.
- Gates executed, results, pass/fail/skip counts, and evidence links.
- Reviews and findings.
- Remaining dependencies and owner-only actions.
- Whether the work is code-verified, unit-tested, integration-tested, or live-tested.

Do not report a release, merge, deployment, or live verification that has not actually occurred.

---

## 16. Required repository integration

When this file is adopted:

1. Add `AGENTS_FRAMEWORK.md` to the authoritative companion standards list in root `AGENTS.md`.
2. Add a short cross-reference in the release Taskfile/Taskfile documentation pointing to this standard.
3. Ensure release checks validate the module catalog, release lock, nested tags, no-worktree-replacement consumer mode, build/admission graph identity, and clean consumer verification.
4. Ensure Miniapp consumer templates/scaffolds include the version-pinning and no-local-replace rules.
5. Ensure Skills and agent-facing guidance point to the same rules without duplicating or contradicting them.
6. Treat this file as governing only after the owner-approved adoption PR is merged. Prior behavior is not retrospectively reclassified as compliant merely because the document is added.

Any change to this standard must itself go through a reviewed PR. Changes to release trust, module provenance, versioning, or authorization require an ADR/policy amendment and targeted adversarial review.

---

## 17. Definitive operating checklist

### Framework change

- [ ] Correct repository, branch, baseline SHA, and worktree state recorded.
- [ ] Governing AGENTS, ADRs, policy, and plan inspected.
- [ ] Change classified; A–E framework-growth filter applied where relevant.
- [ ] Root cause and affected paths established.
- [ ] Correct owning component changed; no duplicate framework mechanism introduced.
- [ ] Positive, negative, concurrency/failure, and integration tests added as relevant.
- [ ] API/manifest/module/Skill/template/docs outputs regenerated from authoritative sources.
- [ ] Taskfile gates executed; evidence versioned and secret-free.
- [ ] Required independent adversarial review completed.
- [ ] Focused local commit created; no unauthorized push/merge.

### Framework release

- [ ] Candidate is based on current verified `main`.
- [ ] PR merged and merge commit/tree verified.
- [ ] Root and nested module catalog regenerated.
- [ ] SemVer and compatibility decisions documented.
- [ ] Release module lock and checksums generated and verified.
- [ ] No self-referential checksum design.
- [ ] Build/admission tools bound to exact release identity.
- [ ] Clean consumer build uses official versions and no local replacements.
- [ ] Required hermetic, DB, policy, conformance, and security gates passed or honestly dispositioned.
- [ ] Release SHA guard passes immediately before tagging.
- [ ] All required annotated root/nested tags peel to exact release commit.
- [ ] GitHub Release targets the exact root release tag/commit.
- [ ] Post-publication module download and consumer tests pass.
- [ ] Evidence, release notes, migration notes, rollback guidance, and residuals recorded.

### Miniapp consumption

- [ ] Exact official Studio module versions selected.
- [ ] `go.sum` and release lock verified.
- [ ] No local Studio replacements in release configuration.
- [ ] No unapproved workspace redirection.
- [ ] Admission and build use the same effective module graph and toolchain.
- [ ] Framework identity and admission-binary identity verified.
- [ ] API v3 used for all business operations.
- [ ] Studio owns plumbing; Miniapp owns domain logic.
- [ ] Admission, policy, contract, conformance, and security gates pass.
- [ ] Artifact/deployment evidence records exact Studio module identities.

---

## Final rule

**Develop once in the authoritative framework repository; review and verify the exact source; publish immutable, checksummed module versions; and require every Miniapp to consume those exact versions through a reproducible, admitted dependency graph.**

No local path, branch, stale binary, copied source snapshot, unverified tag, or successful application test may substitute for official framework identity. When a defect occurs, investigate the underlying mechanism and fix it at the owning boundary. Preserve evidence, compatibility, and authorization throughout the full lifecycle.
