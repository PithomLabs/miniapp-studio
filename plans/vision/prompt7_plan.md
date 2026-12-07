# Remediation Plan: AP1 Adversarial Findings (prompt7)

Implements `plans/vision/prompt7.md` against `plans/evidence/vision/ap1-adversarial-v1.md` (read-only input — never edit it). Planning only; no implementation in this turn.

## 0. Baseline (verified this turn)

- Branch `vision-v2.2` @ `b978ead`; 289 dirty/tracked-modified entries; work stays uncommitted throughout.
- `kernel/`, `t1/` clean; all finding locations exist (`runtime/fx/grantstore.go`, `runtime/fx/fx.go`, `runtime/execb/deliver.go`, `admit/derived.go`, `runtime/operator/contract.go`, `scripts/release/ci-parity.sh`, `.github/workflows/ci.yml`).
- Tracker currently marks AP1-OP/AP1-ACC `[x]` with a completion claim — Phase 1 corrects this first.

## 1. Phase 0 — Baseline, tracker correction, residual registration

Entry: none. Exit: tracker reflects NOT-COMPLETE; residuals registered; no code changed.

1. Capture `git status --short`, `git diff --stat`, branch, HEAD into the phase log; preserve all dirty/untracked files (no clean, no reset, no stash-drop).
2. Read `AGENTS.md`, `AGENTS_TODO.md`, `AGENTS_ZERO_CLI.md`, `plans/vision/todo.md`.
3. Tracker edits (history-preserving, `todo.md` only):
   - Uncheck AP1-OP/AP1-ACC boxes; replace COMPLETE claims with `REMEDIATION IN PROGRESS (prompt7)` + pointer to the adversarial report.
   - Fix M-11 desync items (D-box checkbox vs D-01..D-04 DONE text; stale AP1-B confirmation text).
   - Register F-01..F-05 + KEYLESS-RESIDUAL as open remediation items.
4. Residual edits: expand R-ACC3 (tenant-free grant plane + migration gap; drop "tenant-filtered grants" wording); mark stale caveats (M-12 baseline claim, `ap1-acc-v1.log` readiness) as STALE with pointers to remediation evidence-to-come.
5. Evidence: `plans/evidence/vision/ap1-remediation-p0-baseline.log`.

## 2. F-01 — Tenant-bound authorization (with F-05 migration ownership)

Root invariant to establish: **grant identity = (tenant, subject, object, operation)**; tenant resolved only from trusted runtime context; missing/untrusted tenant fails closed.

1. Trace end to end: tenant resolution points, principal construction, every `Grant()` call site, every grant-relation query, `Allows`/`AllowsTx`, B1 attempt path, Job/Batch/Flow/operator authorization, system-principal + webhook authorization.
2. Decide principal identity model explicitly (tenant-local principals; document why, no naming-convention reliance).
3. Schema: add tenant to `miniapp_effect_grants` (PK + lookups), owned by the F-05 release migrator — do NOT hand-migrate or fan out legacy grants (fail-closed disposition for unscoped rows: quarantine/deny + operator-attested mapping only where authoritative ownership exists).
4. Update `GrantStore` API to require tenant on grant/check/revoke; default-deny on missing context; tenant-local revoke; system-principal scoping per trigger/tenant/operation; B1 linearization against the tenant-scoped row.
5. Fix `TestACC2011TrustedTenant` to assert per-tenant grants; add: same-named principals across tenants (grant A ≠ authorize B), revoke locality, grant manufacture/selection negatives, missing-context fail-closed, webhook/system-principal binding, same-tenant success, concurrent grant/revoke vs authorization linearization, all nine ingresses re-verified.
6. Run against real PG; exercise restricted-role behavior if the role model exists (else record under OQ-3/R-ACC3, do not invent).
7. Evidence: `ap1-remediation-f01.log` (mechanism, root cause, design, tests, commands, limitations).
8. Dependency: needs F-05 migrator for its schema change — sequence F-05 migration framework before F-01's migration, or hold F-01's DDL behind the F-05 cutover (see §7 ordering note).

Risk: call-site blast radius (every `Grant(`/authz check). Mitigate by compiler-driven sweep + existing suite green before new tests.

## 3. F-02 — Keyless effect state machine

Root invariant: **for `NoProviderIdempotency`, a repeated mutating Call happens only after definitive NotApplied or independent reconcile evidence of safety** — across normal retry AND crashed-OPEN adopt/re-entry.

1. Map every re-call path: `runAttemptLoop` retry, `AdoptAndRun`/crashed-OPEN recovery, restore/resume, retention interplay; check declaration inspection at each.
2. Design: gate re-call on (a) definitive NotApplied in journal, else (b) reconcile evidence establishing safety, else hold; persist the prohibition rationale so later adoption cannot forget it; keep retention rules effective across adoption; never treat absent finite window as safety proof; no second retry ledger (K5–K8 stay authoritative).
3. Regression: keyless stub that does NOT dedupe by EffectID; script apply → response loss → pre-record kill → independent-process adopt; assert applied-external-mutations == 1, Held/reconciliation state, NotApplied-allows-retry, Applied-returns-existing, UNKNOWN-held, expired-window-no-blind-resend. Assert real-world mutations, not internal records.
4. Register KEYLESS-RESIDUAL now; close only on green proof.
5. Evidence: `ap1-remediation-f02.log`.

Risk: frozen kernel adopt behavior must be worked with, not changed — design the gate in runtime userland over journal state.

## 4. F-03 — Engine-enforced approval serialization

Root invariant: **no stale subject is accepted or applied, regardless of Miniapp locking discipline** — engine-enforced, plus apply-time revision check in the applying Tx.

1. Trace: BindTo capture → delivery revalidation → acceptance → signal consumption → Wait consumption → reshow → business-Tx application; identify both race windows (revalidate→accept, accept→apply).
2. Design (smallest generic, frozen-compatible): candidate per review is SERIALIZABLE delivery tx with 40001→redelivery→stale-reject+reshow, PLUS mandatory apply-time subject-revision check in the same applying transaction. Prove the exact interleavings; a level change alone without demonstrated stale rejection is insufficient. Mechanically enforce (admission/delivery fail-closed for declarations that cannot meet the contract); no parallel journal, no new authz authority.
3. Tests: keep locking-BindTo leg; add non-locking-BindTo race leg (real domain mutation vs delivery, both commit orders, repeated runs); post-acceptance subject change → applying-Tx rejects; reshow presents new View; delivery-boundary kills (no loss/double-consume); retain self-approval/duplicate/expiry/wrong-tenant negatives. The race leg must fail pre-fix against a non-locking binder.
4. Correct false `FOR SHARE`/lock-capability comments.
5. Evidence: `ap1-remediation-f03.log`.

Risk: highest design risk in the batch (prompt7 warning). If no frozen-compatible enforceable contract exists, document the precise conflict as a structural escalation and continue everything else.

## 5. F-04 — B/C schema identity and compatibility

Root invariant: **same-Version incompatible wire-schema changes are detected and held before handler execution**; additive-compatible changes still flow.

1. Inventory what shapes the persisted wire format: registration input types, JSON paths, persisted Job/Batch inputs, SG-1 results + schema IDs, capability request/response schemas, source/cursor contracts, version comparison, ContractDiff, worker resolution.
2. Design: deterministic schema derivation from the wire contract (JSON tags, pointers, nesting, aliases, custom marshalers, omissions); capture input + result schema identity at bind; include site/Effect/capability schemas + serialization version in derived contract + fingerprints; persist the identity needed to interpret old work; compare deployed vs recorded before executing pending items (hold incompatible); fail closed on opaque/custom serialization; preserve genuinely additive compatibility.
3. Regression matrix: renamed/removed/type-changed/retagged/nested-changed input fields, added required field, result-schema change, Effect schema change, compatible additive, version bump without migration, in-flight old payload vs new worker. Prove hold-before-handler + no zero-value semantic substitution.
4. Update derived-contract depth + ContractDiff tests.
5. Evidence: `ap1-remediation-f04.log`.

## 6. F-05 — Release migration ownership

Root change: **a real versioned release/runtime migrator replaces `MigrateTestDB`-as-deployment**; test setup and release migration separate.

1. Implement: ordered immutable versions, durable applied-history, content checksums, transactional apply where PG permits, migrator locking, checksum-drift detection on applied migrations, fail-closed on unknown state, deterministic verify/check command, upgrade path from every supported version.
2. Reference host: mom-n-pop main path consumes prepared schema; fails clearly on missing/incompatible schema; test helpers may reuse definitions, never own production migration.
3. Drift: either wire real deterministic checksum verification into release tooling + CI or remove unsupported checksum claims (no caller-less functions presented as gates).
4. Own the F-01 grant-tenancy migration through this mechanism (prompt7 ordering note).
5. Tests: fresh install, single + multi-version upgrades, idempotent rerun, concurrent migrators, tampered-history checksum, missing/malformed history, stale-schema startup refusal, correct-schema startup, F-01 legacy disposition, failure rollback, drift detection. Never touch Neon/production/shared DBs.
6. Correct the three false statements (mom precedent, AP1-A-03 checksum gate, AP1-A-03 versioned migrations) in evidence/comments.
7. Evidence: `ap1-remediation-f05.log`.

## 7. Execution order and dependencies

Follow prompt7 §11 with two sequencing constraints:

1. P0 baseline/tracker/residuals (this plan §1).
2. F-05 migrator framework first (needed to own the F-01 DDL safely).
3. F-01 (tenant grants + migration through F-05).
4. F-02, F-03 (independent of each other; F-03 is the design-risk item — start its investigation early, park on structural conflict only).
5. F-04 (independent workstream; may parallelize with F-02/F-03).
6. F-05 remainder (host correction, drift, claim corrections) + M-batch in dependency order: M-11 immediately in P0; M-04 before F-02 test alignment (shared marker literal); M-08 with F-03 (reshow comments); M-14 with final CI validation; M-02/M-03/M-05/M-06/M-07/M-16/M-17, M-01/M-09/M-10, M-12/M-13/M-15/M-18 per prompt7 text.
7. Residual + OQ reconciliation (OQ-1..OQ-6; convert to defects only on demonstrated failure, else NOT VERIFIED/owner-terminal).
8. Targeted adversarial re-verification of corrected areas (dims 2–4 narrow, not a full second cycle).
9. Acceptance reassessment per prompt7 §13 (no COMPLETE until all gates hold).

Parallelism allowed only for non-conflicting workstreams with separate evidence files.

## 8. Testing and evidence protocol (every phase)

- Every fix ships a regression test that fails pre-fix (verify by running against the pre-fix tree where feasible: stash-free check via `git stash` is acceptable for read-only verification runs only if restored immediately; never leave stashed state).
- Real disposable Docker PostgreSQL only; `-race` for concurrency; state-observed barriers; both commit orders; independent-process restarts for recovery.
- Suites per phase: affected package suites + `task runtime:test`, `task runtime:test:db`, `task sdk:test`, `task mompop:host:test`, admit/server, kernel/T1 hermetic where touched, `task policy:check`, `./scripts/release/ci-parity.sh`, bidirectional drift, offline SDK/host builds, CI workflow validation.
- Evidence per finding under `plans/evidence/vision/ap1-remediation-*.log`: mechanism, root cause, design, tests, exact commands + results, limitations, residual disposition. Never overwrite the adversarial report or prior logs.
- Statuses: PASS/FAIL/UNPROVEN/UNRUN/STALE/BLOCKED only; timeouts are UNPROVEN; convention-dependent passes do not prove engine guarantees.

## 9. Stop and escalation rules

- Stop and escalate (in-report, then continue independent work) only for: genuine frozen-boundary conflicts (kernel/T1/contract change required), genuine missing owner authority, or credential-gated actions.
- Never: weaken the contract, delete/narrow tests, convert checks to warnings, add undocumented exceptions, or touch Neon/production/shared DBs.
- No commits/pushes/merges/tags/releases/deployments/prod migrations. Preserve all dirty/untracked files; no destructive git commands.

## 10. Closeout

Final report per prompt7 §15 (10 items), tracker synchronized, no second tracker, no new planning cycle. AP1 readiness restored only after independent verification of each corrected guarantee.
