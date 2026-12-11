# Integrated-G2 Adversarial Review — Prompt18

## Review identity

| Field | Value |
|---|---|
| Repository | `PithomLabs/miniapp-studio` |
| Worktree | `/home/chaschel/Documents/go/worktrees/studio-v02-impl` |
| Branch | `vision/v02-impl` |
| Verified HEAD | `a21bbe2` (verified 2026-12-11T10:42Z and again 11:04Z, unchanged) |
| Review range | `ad00da3..a21bbe2` — 19 commits, 73 files, +44,750/−140 |
| Published baseline | `origin/vision/v02-impl` = `ad00da3` |
| Worktree condition | Clean apart from: expected gate-generated `plans/evidence/test-overhaul/localgate-*` evidence; untracked `plans/prompt82/prompt18_subq.md` (this review prompt); a pre-existing uncommitted deletion of the tracked file `plans/prompt82/conversation-2026-12-11-030429.txt` (not created or touched by this review; preserved). |
| Date | 2026-12-11 |
| Method | Independent read-only review: source and full-range diff inspection, cross-check of claims against code/tests, and fresh execution of the mandatory gates. No fixes, commits, pushes or tracker edits. Probe/test containers followed `AGENTS_CONTAINER.md`; final managed-container inventory was empty. |

Range commit inventory verified with `git log ad00da3..HEAD`; matches Prompt18 §2 (plus the docs-only checkpoint commit `a21bbe2`).

---

## Verdict

**PASS WITH REMEDIATIONS.**

The integrated G2 trust chain is substantially sound: the credential-to-Effect path, grant/declaration separation, Mint/Consume placement, P13-01 authorized reconciliation, rotation CAS, KEK dual-read, Consume-time re-Evaluation, custody minimization, RLS, and the five scoped card dispositions all hold up under source scrutiny, and every mandatory gate passed except one.

**One mandatory lane is red:** `task runtime:test:db` FAILS at `a21bbe2` due to a data race in `runtime/execb.TestLifecycleCompositionOrder`. A mandatory-lane failure blocks `APPROVE` until fixed and the lane re-run. The finding is bounded (test synchronization only; no production defect demonstrated), so the correct verdict is PASS WITH REMEDIATIONS, not NEEDS REWORK.

**This verdict does not authorize a push.** Publication requires separate explicit owner approval of the exact commit range (`AGENTS_DEVT.md` §6).

---

## Findings

### F-01 (MAJOR, blocks push/merge of the G2 milestone) — data race in the G2-09d lifecycle composition test

- **Reproduced:** `task runtime:test:db` at `a21bbe2` →
  `WARNING: DATA RACE` and `--- FAIL: TestLifecycleCompositionOrder (0.01s)`, package `runtime/execb` FAIL.
- **Race evidence:** read of `events` by the test goroutine at `runtime/execb/lifecycle_compose_test.go:87` and `:97` (guarded by the test-local `mu`), concurrent write by `(*fakeRunner).record()` at `:31` (`*f.events = append(...)` guarded by `fakeRunner.mu`). Two different mutexes guard the same slice, so the race detector is correct.
- **Second defect in the same test:** the expected order `[start-hook, runner-start-launched, runner-start, ...]` assumes the parent records `runner-start-launched` before the spawned goroutine records `runner-start`. Goroutine scheduling does not guarantee that; the event-count poll masks but does not remove the flake.
- **Contradicts evidence:** `plans/evidence/v0-2-0-impl/g209d-lifecycle-v1.log` claims "TestLifecycleCompositionOrder PASS PG18" and says an "initial len>=2 race [was] caught and fixed". The remaining race was not caught because the fix addressed only the polling threshold, not the mutex mismatch. The addendum rule applies: judge by reproduced behavior, not log claims.
- **Owner:** implementation agent (G2-09d).
- **Required remediation:** use one mutex for `events` across test and `fakeRunner` (e.g., pass the test's `record` closure into `fakeRunner`, or have both lock the same `*sync.Mutex`), replace the poll with a deterministic barrier/channel, then re-run `task runtime:test:db` to completion. The finding closes with a green full lane.
- **Impact:** blocks the integrated-G2 APPROVE and the G2 milestone merge/push. The production lifecycle code itself (`t1/lifecycle`, `t1/httpbound.HandleReady`) is not implicated.

### Observations (non-blocking, no verdict impact)

| ID | Observation | Location |
|---|---|---|
| O-01 | `RotateKEK` calls `setCurrent()` inside the transaction closure after the CAS but before commit; a commit failure would switch the in-memory current key while the rotation rolls back. Dual-read keeps this safe (reads use the row's stored `kek_id`), but the "switch only on success" claim is not strictly true for commit failure. | `broker/store.go` `RotateKEK` |
| O-02 | Broker receipts attribute workload principals with `AuthorityKind: AuthorityOwner` and `AuthorityID: <principal>`. The ID is now correct; the kind taxonomy may warrant a design decision. | `broker/store.go` `receipt` |
| O-03 | Dead assignment `_ = curID` in the Mint rotation block (curID is used immediately after). Cosmetic. | `broker/store.go` `Mint` |
| O-04 | G2-06's V3 text says "Managed exclusion (admit + docs)"; the docs remainder is mapped to G5-03/G5-07. Defensible because TB-policy v2 needs owner approval, but no draft text was produced. Owner should confirm at the G2 merge review. | closeout audit §G2-06 |
| O-05 | G2-09 closes with **zero** production Capability implementations (verified: only generic declarations in `runtime/fx/fx.go:139` and `runtime/execb/execb.go:201`; no non-test binders). Acceptable only under V3's "supported by evidence" reading; the G3-08 catalog / §25.7 representative-Miniapp acceptance must own the rest. | `g2-closeout-audit-v1.log` §G2-09 |
| O-06 | Worktree has an uncommitted deletion of tracked `plans/prompt82/conversation-2026-12-11-030429.txt`. Not mine; preserved per §4.1. Owner may want to confirm intent. | worktree |
| O-07 | `runtime/go.mod` gains a direct `t1` require and OTel indirect modules (via `t1/observe`). `task policy:check` passes, so it is within policy; recorded because it is a dependency-graph change inside the range. | `runtime/go.mod` |

---

## Per-claim disposition (Prompt18 §3)

| # | Claim | Disposition | Evidence |
|---|---|---|---|
| 1 | Trusted principal + tenant; identity fence; oracle subjectType; tenant reachability | **CLOSED** | `runtime/fx/fx.go:245-262` entry fence (`Perm.Subject != Actor` refuse before journal/dispatch); `TestExecuteForgedIdentityRefused` (`runtime/fx/credential_test.go:779`); oracle order workload→operator with fallback only on `DeniedSubject` (`runtime/fx/credential.go:318-333`, `grants/grant.go:37-39`); every new tx path (broker keyring/rotation, fx re-Evaluate, `loadVerb`) uses tenant-scoped `InTenantTx`/`tenantctx`. |
| 2 | Declaration vs grant: descriptor gate, `BindCapability`, `Targets`, MapRegistry cross-check | **CLOSED** | Descriptor gate before grant/Mint (`runtime/fx/credential.go` `mintAndConsume`); `BindDescriptors` key==ID + `Validate()` fail-fast (`runtime/fx/credential.go:533`); `MapRegistry` validated/immutable (`connector/registry.go`); cross-check denies missing/unresolvable/provider-mismatched `ConnectionID` pre-Mint with `noSendMarker`; `TestRegistryCrossCheckDenials` proves zero mints/hits for all three denials (`runtime/fx/credential_test.go:1006-1052`). |
| 3 | Credential custody: per-send Mint/Consume placement; attribution; token custody; redaction; default-deny | **CLOSED** | `oneProviderTry` order: `AuthorizeAttempt` → budget → `mintAndConsume` → `Cap.Call` (`runtime/fx/fx.go`); `WithPrincipal` on both Mint and Consume (`runtime/fx/credential.go`); failure receipts class-only, allowlist in `receipts/receipts.go` (`lease.mint`, `lease.consume`, `credential.rotated` = provider/kek_id); token provider per call, https-or-loopback, redirects rejected, raw+query/path-escaped redaction, `ClearAccessToken` contradiction refused (`fly/connectors.go`); `allow_all` always serialized and explicit `AllowAll` refused on create/update; `TestCustomAPI` redacts supplied access token. |
| 4 | Rotation + KEK (scrutinized hardest) | **CLOSED with O-01/O-03** | Mint rotation UPDATE CAS on presented `refresh_ct` + `kek_id=current` (`broker/store.go` `Mint`); loser gets `ErrCredentialSuperseded`; `RotateKEK` CAS on `(refresh_ct, kek_id)`, fail-closed on unknown stored `kek_id`, wrong-key open fails authentication, dual-read by stored `kek_id` (`refreshFor`), unknown `kek_id` fail-closed, nil-KEK preserved (`currentKey`), receipt atomic in tx; `NewWithKeyRing` validates ring/fingerprints/current. Tests: `TestBrokerRotationCASPins`, `TestBrokerKEKRotationDualRead`, `TestBrokerReceiptAttributionAndFailures` (`broker/rotation_test.go`). `devbroker.go` callers unaffected (`broker.New` ring-of-one). |
| 5 | Consume-time re-Evaluate | **CLOSED** | `ConsumeLease` re-runs `resolveGrant` before `broker.Consume` (`runtime/fx/credential.go:283-305`); `TestConsumeReevaluateDenies` flip evaluator: Mint allowed, Consume denied, zero sends (`runtime/fx/credential_test.go:1073`); residual Consume→send window documented in code. |
| 6 | P13-01 authorized-path credentialed reconcile | **CLOSED** | `reconcileOnce` now gates budget → seq → `mintAndConsume` → `Cap.Reconcile(ctx=injected)`; refusal returns `HeldError` before adapter invocation (`runtime/fx/fx.go:376-430`); `TestCredentialedReconcileAuthorizedPath` proves Bearer on both reconcile provider calls and `mints==2` (`runtime/fx/credential_test.go:709`); legacy no-minter path unchanged; no double-send (reconcile is not inside the send try; spend is not recorded). The old fail-closed guard `9d7fd19` is superseded and not mistaken for the contract. |
| 7 | Effect/dispatch/budget crash windows | **CLOSED** | Mint-not-consumed lease expires (TTL); Consume failure → `tryUnknown` hold, no re-mint; adapter ambiguity → reconcile-or-hold, `UNKNOWN` never blind-redispatched (`reconcileOnce` outcome switch); metered bind requires `SpendMinor>0` and unmetered forbids it (`runtime/fx/credential.go:138-146`); spend recorded once only on applied send (`runtime/fx/fx.go` `oneProviderTry`); `dispatch.go` unchanged by the range. |
| 8 | Adapters + lifecycle | **OPEN (F-01)** | Read-cap ctx threading is real (`loadReader.invCtx = workCtx`, fence-cancelled): `runtime/execb/taskverbs.go:218-261`; output bounds + `wireschema` at the adapter boundary; observability span attrs carry tenant/op/capability/site/effect only, no credential material (`runtime/fx/fx.go` `Execute`); `HandleReady` implements 503 pre-ready/draining, 200 ready (`t1/httpbound/httpbound.go`). Composition-order test is racy under `-race` (F-01), so the lifecycle claim is not reproducibly proven yet. |
| 9 | Database isolation (RLS intact after ad00da3) | **CLOSED (spot-verified)** | `git diff --name-only ad00da3..HEAD` touches no RLS/migration/role files, so the Prompt14/15 APPROVE and R15-01 exact `sweep_select` pin stand unchanged. Application-role harness remains `runtime/rls_catalog_test.go` + `runtime/rls_freshdb_test.go`. |
| 10 | Closeout dispositions (challenge each) | **CLOSED AS SCOPED (G2-03/04/05/09), CALL-OUT (G2-06)** | G2-03: type split genuinely needs the G4 role/attestation source (decision record `g2-03-design.md`), structured Grants → G3-08. G2-04: no non-test `NewConnectorClient` callers exist (verified), hosted leg → G6-03, wiring → G4. G2-05: only non-test `broker.New` callers are `cmd/studio/devbroker.go` dev verbs (verified), so host keyring provisioning → G4; bulk sweep is a future operator verb. G2-09: zero production Capability impls verified by inventory; catalog/representative Miniapp → G3-08/G6. G2-06: docs clause moved to G5-03/G5-07 (O-04). No mislabeled agent-now work found. |
| 11 | Tracker integrity | **CLOSED with O-06** | Missing V3 card lines (G3-01..06, G4-01..07, G5-01..05, G6-01..03) were added at `a21bbe2`; three tracker copies (`plans/miniapp-studio-v0.2.0/todo.md`, `plans/prompt82/todo.md`, main-worktree mirror) are byte-identical (md5 `4236d1f7…`). Divergence: none among copies; unrelated uncommitted deletion of the conversation doc noted (O-06). |

---

## Gate results (freshly executed at `a21bbe2`)

| Gate | Exact command | Result | Counts / detail | Transcript |
|---|---|---|---|---|
| P7 local gate | `task dev:test` | **PASS** | pass=249 fail=0 skip=3 pkgs=5, 57s; container + rundir removed | `plans/evidence/test-overhaul/localgate-20261211T104416Z-p2109927/` (`go-test.jsonl`, `proof.json` exit 0) |
| Runtime full PG18 lane | `task runtime:test:db` | **FAIL** | `runtime/execb` FAIL: DATA RACE in `TestLifecycleCompositionOrder`; `runtime/fx` ok 16.241s, `runtime/ingress` ok, `runtime/internal/ids` ok, `runtime/migrate` ok, `runtime/operator` ok | shell transcript `sh_264ba9e530012cf5VmVr7NT2OY` (this session) |
| Kernel T1 | `task kernel:test` | **PASS** | pass=203 skip=54 pkskip=7 (exact pin, clean) | shell transcript `sh_264bf283a001tBTMIkpY4whi54` |
| Broker focused PG18 | `task dev:test:focused PKGS='./broker/...'` | **PASS** | pass=32 fail=0 skip=0 pkgs=1, 5s; container removed | `plans/evidence/test-overhaul/localgate-20261211T110019Z-p2125969/` |
| Policy gate | `task policy:check` | **PASS** | deps+boundary+endpoint gates passed | shell output (this session) |

Targeted coverage exercised inside the above lanes: rotation CAS race, KEK dual-read/tamper, Consume re-Evaluate flip, P13-01 routing, registry cross-check denials, forged identity, readiness handler (hermetic), lifecycle composition (racy → F-01).

**Container accounting (AGENTS_CONTAINER §8.3):** containers created by this review's gates were the P7 lane, the runtime lane, and the broker-focused lane. All were removed by their owning workflows; final `docker ps -a --filter label=studio.devtest.managed=true` inventory is **empty**. Baseline/kept/failed: none remaining. No probe containers were created.

---

## Unverifiable items

- Hosted Neon/Fly behavior and credentials: **NOT RUN** (owner-terminal; G6-02/G6-03).
- Live provider exchange semantics (e.g., cross-Effect refresh invalidation): **NOT RUN** (no provider access); the CAS residual is documented by the implementation.
- The `ClearAccessToken` wire key is docs-derived and unverified against the live Fly endpoint (stated honestly in source).
- Main-worktree mirror state beyond the tracker file identity: not inspected in depth (out of scope; canonical worktree is the source of truth).
- The uncommitted deletion in O-06: intent unknown; preserved untouched.

## Residual risks carried into G3

1. **F-01 must be fixed and `runtime:test:db` re-run green** before the integrated-G2 checkpoint can close or the G2 range can be approved for push/merge.
2. Broker rotation commit-failure window (O-01) and receipt authority taxonomy (O-02) remain observations, not guarantees.
3. G2-06 policy-v2 documentation is not authored (O-04); the owner-approved TB-policy v2 and charter amendment remain owner actions before G6.
4. Zero production Capability implementations (O-05): the Capability System's usable surface is not demonstrated until G3-08/G6.
5. `runtime/go.mod` dependency additions (O-07) are policy-clean today but belong in the next framework-manifest snapshot.
6. Uncommitted owner/agent work in the shared worktree (O-06) must be resolved before any push range is frozen.
