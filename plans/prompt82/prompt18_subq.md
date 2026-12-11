# Integrated-G2 Adversarial Review — Prompt18 (checkpoint)

## 1. Review role

You are an independent senior reviewer. Conduct a skeptical, evidence-driven, **read-only** integrated-G2 review of the complete trust chain landed since the published baseline `ad00da3`, plus adversarial verification of the five "CLOSED as scoped" G2 card dispositions recorded in `plans/evidence/v0-2-0-impl/g2-closeout-audit-v1.log`. Assume closeout claims may be inaccurate — especially any *deferred* remainder used to justify closure. Verify from source, diffs, and fresh execution. Do not modify, fix, commit, or push anything. Disposable probe containers must follow `AGENTS_CONTAINER.md` (canonical labels/lanes, recorded IDs, verified removal). Preserve the worktree exactly. This review evaluates the integrated chain, not isolated unit tests (`prompt_onboard.md` §10).

## 2. Baseline (establish independently)

- Repo `PithomLabs/miniapp-studio`, worktree `/home/chaschel/Documents/go/worktrees/studio-v02-impl`, branch `vision/v02-impl`, remote `origin/vision/v02-impl` at `ad00da3` (last pushed; nothing after it is independently reviewed — that is the point of this checkpoint).
- Review range: `ad00da3..HEAD` (18 commits at authoring, HEAD `9f5bd14`, plus this checkpoint's docs-only commit):

| Commit | Reported scope |
|---|---|
| `954cb3e` `6c1306e` `111d99a` | G2-07: Factor IV rule, Factor XI scrubbing, Factor VIII doctrine + closeout |
| `1c2fd50` | Owner-supplied worktree inputs (docs only) |
| `3be4bfc` `533f053` | G2-08: identity fence + BusinessAuthorizer seam; scoped closeout |
| `a8558ad` | G2-09 s1: P13-01 authorized-path credentialed reconcile |
| `f7594d3` `6ef6183` `4a1840a` `06c7214` `5e3fb1e` | G2-09 a–d: read-cap bounds, deadline/cancel legs, observability, readiness/lifecycle |
| `fe64cd7` `818a7af` | G2-03 s2: MapRegistry + fx cross-check; exports golden chore |
| `baa3745` | G2-04: token-provider seam, default-deny synthesis, redaction |
| `9443d3e` `be29d4a` | G2-05 a/b/c: rotation CAS, attribution/failure receipts, Consume re-Evaluate, KEK keyring |
| `9f5bd14` | Docs: milestone5, Prompt17 onboarding, gap assessment |

Independently establish HEAD/ancestry/diff scope and worktree condition (expected dirt: gate-generated `plans/evidence/test-overhaul/localgate-*` only — excluded by standing order). Read `adv_review_prompt13.md` (P13-01..07), `adv_review_prompt14.md` + `adv_review_prompt15.md` (F-findings, R15-01), `plans/prompt82/g2-02-design.md` (as amended `538b6ce`), `g2-03-design.md`, `g206-forced-rls-design.md`, `g207-factor8-doctrine.md`, `v3-roadmap-status-assessment.md`, the canonical tracker `plans/miniapp-studio-v0.2.0/todo.md`, and evidence logs `g203-*`, `g204-*`, `g205-*`, `g206-*`, `g209*`, `g207-*`, `g208-*`, `g2-closeout-audit-v1.log`.

## 3. Scope — the integrated trust chain

Verify end-to-end, from source and reproduced behavior, not log claims:

1. **Trusted principal + tenant:** entry identity fence (`forged-identity` denials), oracle-resolved `subjectType` (grants lookup; workload→operator only on subject-denial), tenant reachability of every new tx path (incl. broker keyring/rotation, fx re-Evaluate, `HandleReady`).
2. **Declaration vs grant:** descriptor gate at Mint, `BindCapability` name==Ref().ID fail-fast, `Targets` resource gate, MapRegistry cross-check — unknown/mismatched/missing ConnectionID deny pre-Mint with zero provider contact.
3. **Credential custody:** per-send Mint/Consume placement after `AuthorizeAttempt`+budget; `broker.WithPrincipal` attribution on success AND failure receipts (class-only details, no token material — grep the receipt detail values); ConnectorClient token custody (https-or-loopback, no redirects, escaped-echo redaction, `ClearAccessToken` semantics, default-deny synthesis + `AllowAll` refusal).
4. **Rotation + KEK (new in `9443d3e`/`be29d4a` — scrutinize hardest):** rotation-persist CAS on presented ciphertext; `RotateKEK` CAS on (ct, kek_id), current-key switch only on success/idempotent paths (try to break: unknown old kek_id, concurrent rotation, tenant/provider confusion, wrong-key open); dual-read by stored `kek_id`; unknown `kek_id` fail-closed; nil-KEK fail-closed preserved; receipt `credential.rotated` atomicity; `devbroker.go` callers unaffected.
5. **Consume-time re-Evaluate:** revocation between Mint and Consume binds at Consume (flip-evaluator leg); residual Consume→send window honestly bounded.
6. **P13-01 (explicit, mandatory):** authorized-path credentialed reconcile — reconcile must Mint/Consume through `mintAndConsume` before `Cap.Reconcile`, retries bounded, unauthorized path still fail-closed, no double-send. The superseded fail-closed guard (`9d7fd19`) must not be mistaken for the contract.
7. **Effect/dispatch/budget:** crash windows (mint-not-consumed expires; consumed-unconfirmed holds; consumed-may-have-reached UNKNOWN), metered `SpendMinor>0` requirement, zero-spend unmetered-only, dispatch certainty/fencing unchanged by G2-09 adapters.
8. **Adapters + lifecycle:** read-capability ctx threading + output bounds, deadline/cancel hold legs, fx observability wrapper (no credential material in spans/events), `HandleReady` semantics (503 pre-ready/draining, 200 ready), composition order (starters → Ready/Claim gate → stop-intake → runner-stop → pool-close).
9. **Database isolation:** Forced RLS still intact after `ad00da3` (catalog pins, F-01 provisioning order, exact `sweep_select` role-set) — spot-verify, prompt14/15 coverage stands unless touched.
10. **Closeout dispositions (challenge each):** G2-03 (type-split/GrantStore/structured-Grants deferrals), G2-04 (only hosted leg + wiring remain), G2-05 (keyring host wiring → G4; bulk sweep future verb), G2-06 (policy-v2 → G5-03/G5-07 owner track; template boot seam-only; hosted → G6-02), G2-09 (zero prod Capability impls claim — re-verify by inventory; "supported by evidence" typed ops). For each: is the remainder genuinely owned downstream, or agent-now work mislabeled as deferred?
11. **Tracker integrity:** missing-card-line reconciliation (G3-01..06, G4-01..07, G5-01..05, G6-01..03 added); three tracker copies (`plans/miniapp-studio-v0.2.0/todo.md`, `plans/prompt82/todo.md`, main-worktree mirror) — note any divergence you find as an observation (sync policy is owner-directed; do not "fix" it).

Out of scope: G3+ design/implementation, hosted Neon/Fly legs (NOT RUN — owner-terminal, G6-02/G6-03), charter PG18/PG19 amendment (owner action before G6).

## 4. Required gates (freshly executed by you; label exactly)

- `task dev:test` (P7) — **must run**; report counts + transcript. Author's fresh run at `9f5bd14`: PASS 249/0/3 (do not carry it — reproduce or label CARRIED).
- `task runtime:test:db` — **must run to completion** (full PG18 lane; a timeout is FAIL, not skip).
- `task kernel:test` and broker focused lane (`task dev:test:focused PKGS='./broker/...'`) — run fresh.
- `task policy:check` — run fresh (golden chore `818a7af` in range).
- Targeted legs as needed: rotation CAS race, KEK dual-read/tamper, Consume re-Evaluate flip, P13-01 routing, lifecycle composition.
- Container inventory after your runs per `AGENTS_CONTAINER.md` §8.3: created/removed/kept accounting; no newly orphaned managed containers.

No carried result may be presented as newly observed. A gate you cannot run is NOT RUN with reason, never PASS.

## 5. Deliverable

File `plans/prompt82/adv_review_prompt18_subq.md` containing:

- **Review identity:** repo, branch, verified HEAD, range, worktree condition, date, method.
- **Verdict:** `APPROVE` (G2 integrated chain sound; G2-03/04/05/06/09 scoped closures stand; execution auto-resumes at G3 under the mandate) / `PASS WITH REMEDIATIONS` (bounded, enumerated findings with owners) / `NEEDS REWORK` / `BLOCKER`.
- **Per-claim disposition:** each §3 item + each G2 card closure CLOSED or OPEN with `file:line` evidence and, for OPEN, the concrete failure reproduced.
- **Gate results:** exact commands, PASS/FAIL/SKIP/NOT RUN/CARRIED labels, counts, transcript paths.
- **Unverifiable list** (hosted legs, owner-terminal items) and **residual risks** carried into G3.

Judge by reproduced behavior, not log claims. Note: an APPROVE here does **not** authorize push — publication requires separate explicit owner approval of the exact range (AGENTS_DEVT.md §6).



I reviewed Prompt18. It establishes the integrated-G2 review requirements, including fresh P7, full PG18 integration, Kernel, broker and policy gates, targeted security tests, and mandatory container inventory accounting.

I recommend giving the coding agent the following as a **permanent testing and verification addendum** to Prompt17, subordinate to `AGENTS.md`, `AGENTS_DEVT.md`, and `AGENTS_CONTAINER.md`.

# Prompt17 Addendum — Testing Discipline, Container Lifecycle and Adversarial-Review Readiness

## 1. Purpose and authority

This addendum governs how you implement, test, verify, and prepare Miniapp Studio v0.2.0 for independent adversarial review.

It supplements:

- `AGENTS.md`
- `AGENTS_DEVT.md`
- `AGENTS_CONTAINER.md`
- Implementation Plan V3
- The canonical implementation tracker
- Existing architecture decisions and ADRs.

These documents remain authoritative. This addendum clarifies their practical application.

Your objective is to deliver reliable implementation with high-quality verification while avoiding:

- Unnecessary repeated test execution.
- Excessive Docker container creation.
- Orphaned or unmanaged test containers.
- Inconsistent test environments.
- Misleading green results.
- Test-count manipulation.
- Concurrent review and implementation interference.

The goal is **maximum verification confidence with minimum unnecessary execution and environmental waste**.

## 2. Testing principles

### 2.1 Test according to change impact

Do not automatically run every project test suite after every commit.

Determine the affected:

- Go modules.
- Packages.
- Public interfaces.
- Database migrations and stores.
- Runtime execution paths.
- Security boundaries.
- Infrastructure adapters.
- Generated artifacts and manifests.

Choose the smallest test set that provides adequate confidence for the changed behavior.

Use this progression:

1. Focused unit and regression tests.
2. Relevant package or module tests.
3. Relevant integration tests.
4. Cross-module conformance tests where contracts are affected.
5. Full milestone acceptance gates at designated checkpoints.

A documentation-only change normally does not justify repeating database integration suites.

A database policy, transaction, migration, tenant-isolation, or concurrency change requires the appropriate PG18 integration tests.

A public API or cross-module contract change requires relevant consumer and compatibility tests.

A security-boundary change requires both positive and negative tests.

A concurrency or fencing change requires race and concurrency tests where applicable.

### 2.2 Do not repeat successful tests without a reason

Before running a test suite, inspect its latest evidence.

A successful result may be reused when:

- The tested commit or source content is unchanged.
- Its dependencies and relevant configuration are unchanged.
- No new finding invalidates the earlier result.
- The current acceptance gate does not explicitly require a fresh execution.

Rerun when:

- Relevant source or dependencies changed.
- The previous result failed or timed out.
- The environment or database contract changed.
- A new regression test has been added.
- A mandatory review checkpoint requires fresh execution.
- The previous evidence cannot establish the current claim.

Do not repeat a large suite merely to produce another identical transcript.

Conversely, never use an old green result to conceal a newly introduced failure.

### 2.3 Exact evidence labels

Every test result must use one of these classifications:

| Label   | Meaning                                                                                  |
| ------- | ---------------------------------------------------------------------------------------- |
| PASS    | Executed against the stated revision and passed.                                         |
| FAIL    | Executed and failed.                                                                     |
| SKIP    | Intentionally skipped by the test framework.                                             |
| NOT RUN | Not executed, with reason.                                                               |
| CARRIED | Supported by previously committed evidence, not rerun in the current verification cycle. |

A timeout is FAIL, not SKIP.

A partial test run cannot be represented as a complete gate PASS.

A test that used a superuser cannot establish application-role RLS enforcement.

A mocked provider result cannot establish actual provider behavior.

Record the exact commit SHA, command, relevant environment, counts, and transcript/evidence location.

## 3. Canonical testing environment

The locked database strategy remains:

- Local integration database: PostgreSQL 18.
- Canonical service image: the immutable digest defined by the repository lifecycle contract.
- Hosted database: Neon, only during owner-authorized hosted acceptance.
- Fly.io remains the exclusive PaaS/compute provider.

Do not introduce:

- PostgreSQL 19 test lanes.
- Mutable PostgreSQL image tags.
- Alternative PostgreSQL service images for convenience.
- An additional local database lifecycle manager.
- Unmanaged sidecar or service containers.
- Persistent test containers with ambiguous ownership.

Use the existing Taskfile-first interfaces and canonical test scripts.

Before adding a new test lane, inspect the existing lifecycle manager and identify whether an established test helper can be reused.

## 4. Mandatory container-sprawl prevention

Read and follow the current root `AGENTS_CONTAINER.md` in full.

The normative lifecycle implementation and contracts take precedence over remembered examples or historical review findings.

### 4.1 Container ownership

Every test-created container must be attributable to the process that created it.

Use the canonical ownership mechanism, including its managed label and owner identity metadata.

Where the current lifecycle contract uses the five-label schema, preserve the exact values and construction semantics:

- `studio.devtest.managed`
- `studio.devtest.pid`
- `studio.devtest.startns`
- `studio.devtest.boot`
- `studio.devtest.lane`

Use the actual creating process PID, verified process start time, boot identity, and lane.

Do not invent a second label schema or leave test containers without ownership metadata.

### 4.2 Safe owner classification

The governing invariant is:

**Only a positively verified dead owner may be automatically reaped in safe mode.**

Positive evidence includes the conditions authorized by the canonical lifecycle contract, such as:

- ESRCH.
- PID/start-time mismatch.
- Boot-ID mismatch.
- Verified owner disappearance.

Unknown ownership must be preserved.

Examples of Unknown:

- EPERM.
- Unexpected signal or process-inspection errors.
- Missing or unparseable identity.
- Unverifiable PID namespace or boot domain.
- Ambiguous owner status.

Never translate inability to verify an owner into proof that it is dead.

Never kill a live or foreign resource merely because its name resembles a test container.

### 4.3 Container creation

Every new container-creating lane must:

1. Use a unique name.
2. Apply the canonical ownership labels.
3. Use the digest-pinned PostgreSQL 18 image when it requires PostgreSQL.
4. Use the canonical lifecycle manager or approved shell wrapper.
5. Register bounded cleanup.
6. Participate in common reconciliation.
7. Have tests proving its ownership and cleanup behavior.

Fixed container names are forbidden outside explicitly isolated tests.

Blind pre-removal by name is forbidden.

Never use `docker rm -f` as an automatic way to make a test start successfully.

`--rm` does not replace lifecycle ownership or orphan reconciliation.

### 4.4 Cleanup requirements

On normal exit:

- Reap only resources created by the current run.
- Use a bounded cleanup context independent of the canceled test context.
- Continue accounting for other resources when an individual removal fails.
- Include cleanup failures in the gate result.

On test failure:

- Preserve the original failing result.
- Execute deferred cleanup.
- Never allow failed cleanup to produce a misleading green result.

On first signal:

- Cancel test work.
- Stop the test child using the prescribed lifecycle.
- Reap and report its resources.

On SIGKILL or abrupt owner death:

- Do not claim immediate cleanup.
- Ensure ownership metadata allows the next preflight reconciliation to identify the orphan.

There is no assumed independent supervisor.

### 4.5 Preflight and final inventory

Container-creating test gates must perform safe preflight reconciliation through the canonical mechanism.

At milestone boundaries and after container-creating review/test sessions, record:

| Category        | Required accounting                                        |
| --------------- | ---------------------------------------------------------- |
| Baseline        | Containers present before execution                        |
| Created         | Containers created by the execution                        |
| Removed         | Containers safely reaped                                   |
| Kept            | Live, foreign or Unknown containers deliberately preserved |
| Failed          | Containers whose cleanup was attempted but failed          |
| Final inventory | Containers remaining after execution                       |

The final inventory must distinguish pre-existing foreign containers from newly created managed containers.

Never use:

- `docker system prune`.
- Blanket container cleanup.
- Unverified name-based deletion.
- Broad cleanup of resources belonging to other developers or agents.

Do not remove a pre-existing foreign container simply because it appears stale.

### 4.6 Explicit keep and force

`--keep` must follow the canonical lifecycle semantics and leave ownership information intact.

Force pruning is an explicitly destructive operation. It requires the authorization specified by the owner-controlled cleanup contract.

The normal test and cleanup path must never silently escalate into force mode.

### 4.7 Adding or modifying test lanes

Before creating a new lane, determine whether an existing lane can cover the required behavior.

If a new lane is genuinely necessary:

- Add ownership labels at creation.
- Use unique names.
- Pin the image digest.
- Register cleanup and common-sweep discovery.
- Add lifecycle and coverage tests.
- Document prerequisites and skip behavior.
- Update exact count and skip pins where applicable.

Do not add new database lanes simply to duplicate coverage already available in the canonical PG18 environment.

## 5. Security testing requirements

### 5.1 Forced RLS

All RLS acceptance tests must use the actual restricted application role.

Never establish RLS correctness using only:

- PostgreSQL superuser.
- Table owner.
- Migration role.
- A role with BYPASSRLS.
- A role with unintended membership privileges.

Test:

- ENABLE and FORCE RLS.
- Missing tenant context.
- Wrong-tenant reads.
- Wrong-tenant writes.
- Tenant-local transaction GUC behavior.
- Connection-pool reset behavior.
- Application-role privilege boundaries.
- SECURITY DEFINER ownership and execution grants.
- Catalog detection of weakened policies.

Retain literal tenant predicates in the application as defense in depth.

### 5.2 Credential and grant security

For credentialed operations, test the actual Role 2b path.

Verify:

- Trusted principal and tenant derivation.
- Capability and declaration binding.
- Grant evaluation.
- Mint and Consume.
- Credential injection.
- Revocation behavior.
- Connector custody.
- Token redaction.
- Retry and uncertainty classification.
- Reconciliation.

Raw credentials must never appear in:

- Logs.
- Error text.
- Evidence.
- Receipts.
- Spans or telemetry.
- Durable Effect payloads.
- Role 2a responses.

Use sentinel values and negative assertions in security tests.

### 5.3 Authorization and admission

Every security control should have both:

- A positive test proving permitted behavior works.
- A negative test proving forbidden behavior is rejected.

Where practical, use mutation tests to prove that removing or weakening an enforcement rule causes the expected test to fail.

Do not weaken validators, catalog checks, role boundaries, or test assertions to achieve a green result.

### 5.4 Failure and concurrency

Test the actual state transition and persistence behavior for:

- Duplicate requests.
- Concurrent workers.
- Stale generations.
- Revocation races.
- Process restarts.
- Timeouts.
- Ambiguous provider outcomes.
- Database failures.
- Credential rotation.
- Reconciliation.

UNKNOWN must not become automatic redispatch.

Do not claim concurrency safety solely from a sequential unit test.

## 6. Required gates at the integrated-G2 adversarial checkpoint

Prompt18 defines the integrated-G2 review requirements. Preserve them.

When G2-03, G2-04, G2-05, G2-06 and G2-09 are genuinely complete, stabilize the implementation range and prepare the independent review.

The reviewer must freshly execute:

1. `task dev:test` — P7 local PG18 gate.
2. `task runtime:test:db` — complete PG18 runtime lane.
3. `task kernel:test`.
4. Broker-focused PG18 lane, preferably `task dev:test:focused PKGS='./broker/...'` where supported.
5. `task policy:check`.
6. Targeted integration tests covering the changed security and durability boundaries.

The exact current Prompt18 requirements and repository Taskfile definitions govern command forms.

Additional targeted coverage must include:

- Rotation persistence CAS.
- KEK dual-read and tamper rejection.
- Consume-time grant re-evaluation.
- P13-01 authorized credentialed reconciliation.
- Concurrent Mint and redelivery.
- Lifecycle composition and readiness.
- Failure and crash-window semantics.

The complete review must inspect the whole credential-to-effect chain, not merely verify that each package has a passing unit test.

A timeout or failure in a mandatory lane blocks an APPROVE verdict until resolved.

Do not repeatedly run these gates before the checkpoint if the relevant source has not changed and existing evidence is valid. However, the independent reviewer must execute the mandatory fresh gates required by Prompt18.

## 7. Stable review snapshot and shared-worktree discipline

The implementation worktree is shared by project agents.

Before an independent adversarial review:

1. Finish the intended implementation batch.
2. Commit the reviewed source changes.
3. Record the exact HEAD and commit range.
4. Verify the intended review range has no uncommitted source changes.
5. Freeze implementation writes during the independent review.

The reviewer must inspect a stable snapshot.

Do not allow the implementation agent to continue changing source code, tracker status, or the commit range during the review.

If urgent work changes the range:

- End the current review snapshot.
- Record the new HEAD.
- Establish a new review range.
- Do not silently mix two different code states in one verdict.

The independent reviewer may create test-overhaul transcripts and its own review report where authorized, but must not modify implementation source or existing evidence.

## 8. Test execution ownership

Avoid unnecessary concurrent test processes that create duplicated databases or contend for the same local Docker resources.

For the canonical worktree:

- Coordinate a single primary implementation writer.
- Do not launch duplicate full PG18 lanes for the same unchanged source.
- Reuse a live lane only when the test lifecycle explicitly supports safe reuse.
- Otherwise use isolated database names and the canonical container lifecycle.
- Do not share mutable test databases between unrelated lanes.
- Never assume separate agent processes imply separate Docker or PostgreSQL resources.

Independent adversarial reviewers must use their own disposable databases and canonical lifecycle ownership.

## 9. Evidence and countcheck discipline

Maintain versioned test evidence under the existing repository evidence convention.

For each important gate, preserve:

- Exact command.
- Tested HEAD.
- Result classification.
- Pass/fail/skip counts.
- Relevant PG18 image digest.
- Application role used, where applicable.
- Transcript path.
- Container inventory accounting when containers were created.
- Any environmental limitation.

Respect exact module countcheck pins and the skip allowlist.

When tests are added or removed:

- Update pins mechanically through the established procedure.
- Inspect the diff.
- Ensure both directions of the skip allowlist remain exact.
- Never loosen counts to conceal missing coverage.

A changed pin is not itself proof of correctness.

## 10. Testing versus adversarial review

Normal implementation testing is the responsibility of the coding agent.

Independent adversarial review is reserved for the agreed security and architecture checkpoints.

The implementation agent must not:

- Declare its own independent adversarial review completed.
- Treat its own adversarial checklist as independent approval.
- Convert a test suite PASS into an adversarial review PASS.
- Repeatedly request review for ordinary implementation cards.

The next mandatory review remains integrated G2 after all required G2 cards and remainders are complete.

Post-G3 and pre-G6 review checkpoints remain mandatory.

A new critical trust boundary may justify a separate focused review, but explain the material risk rather than requesting redundant reviews.

## 11. Failure handling and escalation

When a test fails:

1. Determine whether the failure is new or pre-existing.
2. Establish the affected package and actual failing behavior.
3. Reproduce with the smallest relevant test.
4. Correct the defect within the approved scope.
5. Add a regression test.
6. Re-run the relevant gates.
7. Record the result.
8. Continue.

A failed test is not automatically an owner escalation.

Stop only when:

- The approved architecture cannot safely satisfy a required guarantee.
- An owner-reserved decision is genuinely needed.
- Privileged/live infrastructure access is required.
- An irreversible/destructive operation is required.
- A mandatory adversarial review finds an unresolved structural blocker.

Do not weaken tests, RLS, security policies, retry guarantees, or container ownership checks to bypass a failure.

## 12. Final execution requirements

During the remaining V3 implementation:

- Prefer existing canonical test and lifecycle mechanisms.
- Test changed behavior, not the entire codebase indiscriminately.
- Keep every created container owned and recoverable.
- Keep all PG18 service images digest-pinned.
- Make test cleanup failures visible.
- Preserve restricted application-role testing.
- Maintain stable review snapshots.
- Keep the canonical tracker and evidence synchronized.
- Continue local implementation without waiting for routine approvals.
- Keep GitHub pushes gated by independent adversarial-review approval of the exact commit range.

**The desired outcome is not the highest number of test executions. It is the highest defensible confidence in each change, with reproducible evidence, controlled test infrastructure, and zero unmanaged container growth.**

### **My additional direction**

The key adjustment I want the coding agent to internalize is: **test proportionately during implementation; test comprehensively at milestone boundaries.**

For Prompt18 specifically, the full required gate set is mandatory at integrated-G2 review. But there is no value in repeatedly running P7, all PG18 lanes, Kernel, and broker tests after an unrelated documentation change.

I will evaluate the two adversarial-review results you attach later against this protocol, particularly whether the agent:

- Chose appropriate tests without excessive reruns.
- Preserved actual PostgreSQL application-role verification.
- Avoided container sprawl and cleanup shortcuts.
- Distinguished fresh PASS from carried evidence.
- Reached the review checkpoint with a stable commit range and complete evidence.