# Miniapp Studio v0.2.4 — independent adversarial release review

- **Reviewed artifact:** commit `248f3b62c15ed5d40e78e1d8ab5b73405ee03a56`
  (branch `release/v0.2.4`), tags `v0.2.4`, `kernel/v0.2.4`, `runtime/v0.2.4`,
  `sdk/v0.2.4`, `t1/v0.2.4` (all annotated, all peeling to `248f3b6`).
- **Baseline:** v0.2.3 (`754ed6a`). Delta: 73 files, +7748/−116.
- **Worktree:** `/home/chaschel/Documents/go/worktrees/studio-v0.2.4-impl`
  (HEAD is the later docs commit `e7d3131`; source files are identical to
  `248f3b6`).
- **Reviewer stance:** independent, adversarial, read-only. No source file
  was modified and no tag was moved or rewritten. The only file written is
  this review.
- **Date:** 2026-12-22.

## Verdict

**APPROVED WITH NON-BLOCKING FINDINGS.**

The mandatory local gates reproduce independently at this commit, the
release identity is internally consistent, and I found no release-blocking
defect. I did find several Medium/Low weaknesses that should be
dispositioned before any production host is activated on the new seams, and
one class of documentation-vs-executable-behavior gaps that must not be
papered over. Hosted acceptance is **NOT RUN** and remains owner-terminal
(§4). This verdict approves the *locally verified release artifact*, not a
claim of complete V3 delivery or of live Sprite/Fly/Neon capability.

## 0. Independent verification (not accepted from the release report)

| Check | How I verified | Result |
|---|---|---|
| Tag identity | `git rev-parse <tag>^{commit}` for all five tags | all `248f3b6` |
| Source tree at review target | `git diff 248f3b6 HEAD` | only `plans/` + release report; no source delta |
| Module lock | extracted `git archive 248f3b6` to a scratch dir and ran `moduleslock -root <scratch> -verify --release v0.2.4` | `lock is current` (lock matches the **tagged tree**, not just the working tree) |
| Hermetic release umbrella | re-ran `task release:gates:hermetic` with evidence redirected outside the repo | all 15 gates **PASS** (`fmt`, `vet`, `build`, `unit-root`, `race-kernel`, `race-t1`, `runtime-unit`, `receipts`, `policy`, `scripts`, `admit`, `admit-check`, `catalogue-lock`, `frozen-diff`, `deploy`) |
| Pinned counts | read from the re-run transcripts (kernel/runtime/t1/skipcheck) and from `final/framework-check-final-v2.log` (sdk) | kernel `212/54/7`, runtime `116/304/5`, t1 `217/22/0`, sdk `29/0/0`, skip allowlist `66 classified skips, 0 failures` — all equal to the release report |
| Root PG18 lane | re-ran `task dev:test -- --db-only --evidence-dir /tmp/...` | `pass=321 fail=0 skip=3 pkgs=7`, exit 0; the 3 skips are exactly the hosted-only `testdb` T2 tests (`TestLiveBranchBindingDB`, `TestLiveSuspendScopeDocuments`, `TestLiveTLSVerifiedConnectionDB`) |
| Runtime PG18 lane | re-ran `task runtime:test:db` | 11 packages `ok` including `agentchannel`, `execa`, `execb`, `fx`, `migrate`, `operator`, `ingress`; exit 0 |
| Release v1 failing log | read `final/framework-check-final-v1.log` | honestly fails only on runtime count pins (`116/304` observed vs `100/298` pinned), exit 201 |

Conclusion: the core claims of `plans/v0.2.4/release-report.md` §1 are
reproducible. That does **not** validate the features the gates cannot
discriminate (see AR-02/03/06/13).

## 1. Release-blocking defects

**None found.**

No defect was found that corrupts tenant data, bypasses authorization to a
provider send, breaks the kernel/t1 boundary, or makes the mandatory local
gates fail.

## 2. Security or correctness weaknesses requiring remediation

### AR-01 (Medium) Aggregate-effect settlement can double-charge one send and can write false "ok" audit records

- **Locations:** `broker/budget.go:252-292` (`Settle` returns `nil` for an
  already-settled reservation without comparing `actualMinor`),
  `broker/budget.go:294-328` (`Release` likewise), `runtime/operator/budget.go:189-207`
  (`recommendReservation`: any `CONFIRMED` effect recommends `settle`),
  `runtime/operator/budget.go:247-290` and `:292-354` (operator audits `ok`
  with the caller's `actual`/`evidence` after the broker call).
- **Failure scenario:** a crash on `attempt-1/try-1` leaves a hold; the
  adopted/retried work sends on `attempt-2/try-1` and the effect becomes
  `CONFIRMED`. `budget-reconcile` reports **both** holds with
  recommendation `settle`, because it correlates only the aggregate effect,
  never the try that actually sent. Settling both at the metered amount
  charges the budget twice for one provider send. Separately, a second
  `budget-settle` with a different `-actual` after the first returns success
  (broker no-op) and writes an `op.budgetsettle ok actual=N` audit row that
  never happened.
- **Evidence:** code path above; `runtime/operator/budget_test.go`
  (`TestBudgetSettle`) asserts re-settle returns nil but never checks the
  audit record or two-holds-one-effect. `Reserve`/`Settle` row locks make the
  state machine itself race-safe; the defect is the correlation and auditing.
- **Impact:** budget over-counting (availability; legitimate work pauses),
  false accounting evidence. It cannot overspend the cap.
- **Correction:** correlate a hold to the attempt-authorization evidence
  (`miniapp_effect_attempt_authz`) and refuse/flag holds older than the
  confirming attempt; return the prior settlement state/amount from
  `Settle`/`Release` and audit `already-settled`/`no-op` distinctly instead of
  `ok`; add a two-holds-one-confirmed-effect regression.

### AR-02 (Medium) Every new targeted verification lane passes vacuously if its test is renamed

- **Locations:** `Taskfile.dev.yml:169-242` (all eight new lanes use
  `go test ... -run '<regex>'` with no count guard).
- **Failure scenario:** rename or remove a test (or mistype the regex); the
  lane prints `ok ... [no tests to run]` and exits 0. This is not theoretical
  in this release: round-2 finding F-05 was exactly a regex that selected the
  wrong set, and it was fixed only by editing the regex.
- **Evidence (executed):**
  `go -C runtime test ./agentchannel/ -run 'TestDefinitelyNotAName' -count=1`
  → `ok ... [no tests to run]`, exit 0; the same for
  `go test ./fly/ -run 'TestDefinitelyNotAName' -count=1`.
- **Impact:** a green lane can prove nothing after a rename; verification
  trust erodes silently.
- **Correction:** add `-json | countcheck --expect-pass N` (or assert `-v`
  output lists the expected test names, or compare `go test -list` to a
  pinned set) to every targeted lane.

### AR-03 (Medium) The runtime PG18 lane is unpinned for skips, so a silently skipped DB test is invisible

- **Locations:** `Taskfile.runtime.yml:18-20` (`test:db` runs
  `test-db.sh` → plain `go test -p 1 ./... -race`), `scripts/runtime/test-db.sh`.
- **Failure scenario:** a DB-gated test stops running (env var renamed,
  binding check changed, early `t.Skip` added). The package still reports
  `ok`, the hermetic lane's totals (`116/304/5`) are identity-blind and can
  stay unchanged, and the DB lane has no count at all. Both lanes stay green.
- **Evidence:** the lane's output is only package `ok` lines; no pass/skip
  tally exists in the release log, so the release report cannot know whether
  every DB test executed. Contrast the root lane, which prints and proofs
  `pass/fail/skip` (`proof.json`).
- **Impact:** DB-only coverage can silently disappear; this is precisely the
  class the root skip allowlist exists to prevent.
- **Correction:** run the DB lane as `go test -json ... | countcheck
  --label runtime-db --expect-pass N --expect-skip M`, or extend the skip
  allowlist to the runtime module.

### AR-04 (Medium) `fly.Lifecycle` authorization is shape-only, approvals are reusable, and nothing binds a sprite to a tenant

- **Locations:** `fly/lifecycle.go:118-159` (`Authorizer`,
  `DecisionAuthorizer`), `fly/lifecycle.go:97-120` (`AuthDecision` has no
  tenant and no nonce), `fly/lifecycle_checkpoint.go:59-114,120-210`,
  `fly/lifecycle_adapter.go:66-74` (per-tenant naming explicitly future
  work).
- **Failure scenario:** the only shipped `Authorizer` validates that a
  caller-supplied struct has non-empty approver/reference, the matching
  transition and sprite, and a future expiry. Any in-process caller that can
  reach a `Lifecycle` can fabricate that struct and self-approve a
  restore/fork (the AGENTS invariant "agents never self-approve" is not
  enforced here). The same decision value is reusable for unlimited distinct
  intentions until expiry — the shipped test itself uses one decision for
  checkpoint `cp-1` and `cp-2` (`fly/lifecycle_checkpoint_test.go:59-88`).
  Because neither the decision nor `Lifecycle` carries a tenant, a host that
  shares one controller and uses bare sprite names has no tenant boundary:
  a decision approved for tenant A's `sprite-1` authorizes tenant B's
  `sprite-1`.
- **Evidence:** code-verified; `TestCheckpointReplayAndReceipt` exercises the
  approval reuse. `SpriteContract` provides per-`(app,tenant)` names, but
  `Lifecycle` does not require it.
- **Impact:** the authorization gate on non-idempotent filesystem
  restore/fork is only as strong as the host's own `Authorizer`; a default
  wiring is unsafe.
- **Correction:** ship a governed constructor that refuses the shape-only
  authorizer; bind tenant, idempotency key and a one-shot nonce into the
  approval; make `DecisionAuthorizer` explicitly dev/test-only and ratchet it
  out of production wiring; tenant-qualify sprite identity in the API or
  require a tenant label attested by the verifier.

### AR-05 (Medium) GG-24-1 is executable only against the fake: the real lifecycle provider exposes no checkpoint, fork or isolation capability

- **Locations:** `fly/lifecycle_adapter.go:17-27` (`AdapterLifecycleProvider`
  is the real `LifecycleProvider`; it implements only
  Provision/Destroy/Describe/SetPower/Attach/Detach/Name),
  `fly/lifecycle_checkpoint.go:38-55` (optional interfaces),
  `fly/sprites.go:284-344` (`SpriteAdapter` has checkpoint create/restore, but
  the wrapper does not forward them; no `ForkSprite` exists anywhere in
  `fly/`), `fly/lifecycle_fake.go:165-242` (the only complete implementation).
- **Failure scenario:** a host wires `NewAdapterLifecycleProvider` and calls
  `Checkpoint`, `Restore` or `Fork`; all three return `*UnsupportedError`
  before any effect. The release notes' Known limitations mention only that
  restore/fork lack an `IsolationVerifier`; they do not say checkpoint is
  equally unavailable, nor that fork has no provider at all.
- **Evidence (executed):** `go doc ./fly AdapterLifecycleProvider` lists no
  checkpoint/fork/isolation methods; `grep` finds `ForkSprite` only in the
  interface and the fake.
- **Impact:** the delivered GG-24-1 contract cannot be used against a real
  Sprite; only the deterministic fake proves the mechanics. This is
  fail-closed, so it is a capability/documentation gap, not a safety hole.
- **Correction:** forward the adapter's checkpoint methods and implement a
  real `IsolationVerifier` (or explicitly state "fake-only" in the release
  notes and GG proposal); record `plans/evidence/v0-2-4/gg-24-1/` (currently
  absent) or drop the reference.

### AR-06 (Low) The round-2 RLS fix in `noSendProof` has no discriminating regression test

- **Locations:** `runtime/operator/budget.go:161-185` (correctly reads via
  `pgutil.InTenantTx`), `runtime/operator/op_test.go:60-105` (the test world
  is built from the raw `TEST_MINIAPP_DATABASE_URL`, i.e. the postgres
  superuser in `runtime:test:db`), `runtime/internal/mtest/mtest.go` (`DSN`
  returns the raw DSN).
- **Failure scenario:** revert `noSendProof` to a bare `o.pool.Query`; the
  test still passes because a superuser bypasses the forced RLS that the fix
  is about. The regression the review round found can silently return.
- **Evidence:** code-verified; compare `runtime/fx/rls_test.go`, which proves
  RLS with `mtest.AppDSN`, `EnsureAppTestRole` and `GrantAppTestDML`.
- **Impact:** coverage gap only; the current code is correct.
- **Correction:** run the no-send leg on an app-role pool, or add a
  structural assertion that the authz read is inside `InTenantTx`.

### AR-07 (Low) `VerifyChainCheckpoint` anchors an unverified checkpoint

- **Locations:** `receipts/chain.go:249-260` (`VerifyChainCheckpoint` takes a
  bare `Checkpoint`, validates fields, never verifies the signature);
  `receipts/cmd/receipts-checkpoint/main.go:196-199` (the CLI does verify
  first).
- **Failure scenario:** a caller uses the library directly with an
  attacker-supplied checkpoint whose seq/hash match a readable chain row and
  treats `CheckpointOK` as proof of a signed anchor. The signature is the
  only thing that makes an anchor meaningful against a full chain rewrite.
- **Evidence:** code-verified; documented in `checkpoint.go:16-24` and
  `docs/architecture/execution-evidence-v1.md`.
- **Impact:** API footgun; the shipped operator path is correct.
- **Correction:** accept `SignedCheckpoint` + public key and verify inside,
  or rename to `VerifyChainAnchor` and state it carries no signature trust.

### AR-08 (Low) `BindCredentials` replaces the whole binding registry, not one entry

- **Locations:** `runtime/fx/credential.go:530-553`
  (`d.credBindings = cp`), doc comment says "Re-binding an ID replaces its
  entry".
- **Failure scenario:** a host binds capabilities incrementally; the second
  call drops every earlier binding. Sends then fail closed ("no credential
  binding") even though the host believes they are bound.
- **Evidence:** code-verified.
- **Impact:** availability/deployment surprise; no bypass (omission denies).
- **Correction:** merge per capability ID, or document replace-all semantics
  explicitly and test it.

### AR-09 (Low) Two independent budget authorities can be armed at once

- **Locations:** `runtime/fx/fx.go:93-125` (`Budgets` and `Budget` fields),
  `runtime/fx/fx.go:764-771` (legacy `Budget` charge before authz),
  `:828-915` (reservation/settle).
- **Failure scenario:** a host sets both `Driver.Budget` (a closure over the
  budget ledger) and `BindBudgets`; one provider attempt is charged twice
  (once by the closure, once by `Settle`).
- **Evidence:** code-verified; no current production caller sets `Budget`
  (`NewGovernedHost` arms only `Budgets`), so this is latent.
- **Impact:** double spend accounting when a host arms both.
- **Correction:** refuse construction with both armed, or document the
  mutually-exclusive contract and test it.

### AR-10 (Low) A released reservation ID can wedge crash recovery for that attempt

- **Locations:** `broker/budget.go:176-186` (a released/settled ID refuses a
  new hold), `runtime/fx/fx.go:604-653` (K7 loop restarts at try 1 on
  adoption).
- **Failure scenario:** try-1 fails definitively and is released; the process
  crashes during try-2. On adoption the loop starts at try-1 again and
  `Reserve` refuses "already released", so the attempt cannot proceed until
  the journal is reconciled/retried to a new attempt sequence.
- **Evidence:** code-verified.
- **Impact:** liveness; manual reconciliation needed. Safe (no resend).
- **Correction:** include an adoption/process generation in the reservation
  ID, or permit re-holding a released ID with the release's no-send proof.

### AR-11 (Low) The gate harness treats exit 125 as neutral "SKIP" and still prints "all green"; `release:gates:db` omits the runtime DB suite

- **Locations:** `scripts/release/gates_lib.sh:20-27`, `:36-44`;
  `Taskfile.release.yml:14-17`.
- **Failure scenario:** a future gate exits 125 (a common test-framework skip
  code) and the umbrella reports `SKIP` plus `gates: all green`, exit 0. And
  an owner running `task release:gates:db` gets only the root module's DB
  packages, not `runtime:test:db`, despite the umbrella footer presenting it
  as the database lane.
- **Evidence:** code-verified; the v0.2.4 hermetic evidence contains no SKIP,
  so the current verdict is unaffected.
- **Impact:** release-verification integrity (silent skip) and operator
  confusion (partial DB proof).
- **Correction:** fail the release umbrella on SKIP; compose both DB lanes in
  `release:gates:db` or rename it `gates:db:root`.

### AR-12 (Low) Admission ratchets are file-granular, and only budget binding is ratcheted

- **Locations:** `admit/fxbudget_activation_test.go:175-234`.
- **Failure scenario:** a file containing two hosts, one governed and one
  using `execb.NewHost`, passes because any `BindBudgets`/`Budgets = ...`
  anywhere in the file satisfies every constructor in it. There is no
  equivalent ratchet for `execa.New` (approval-less Class A) or for the
  legacy unmintered fx mode; `NewGoverned`, `NewGovernedHost` and
  `BindBrokerCredentials` are constructive only.
- **Evidence:** code-verified; the scanner's own fixture tests do not cover
  the two-hosts-one-file case.
- **Impact:** the "cannot forget" property is weaker than claimed for future
  hosts.
- **Correction:** per-call-site (or at least per-function) dataflow, and add
  ratchets for the Class A approval and broker credential modes.

### AR-13 (Low) The tracker and approved plan are inconsistent at tag time

- **Locations:** `plans/v0.2.4/todo.md:34` (`P2-05 Adversarial + concurrency
  rows` unchecked), `:38` (`Phase 3 Verdict: NOT STARTED` while P3-02..04 are
  checked), `plans/v0.2.4/report.md:214` (`growth:check` planned, not
  implemented). No concurrent settle/release, cap-race reserve, or
  concurrent approval-consume tests exist (`grep` over `broker/budget_test.go`,
  `runtime/execa/approval_test.go`).
- **Failure scenario:** a reader believes the V3 test matrix is complete
  because the release is tagged, while the tracker's own P2-05 is open.
- **Impact:** acceptance/coherence, not a proven code defect. The mechanisms
  I inspected (row locks, single-tx state changes) are sound.
- **Correction:** either close P2-05 (V24-C01/C03/C04 are cheap to add) or
  record an explicit owner waiver; update the tracker verdicts; add
  `growth:check` or record it superseded by `policy:check`.

### AR-14 (Low) Release identity and provenance are split across the tag and a later commit

- **Locations:** `framework-contract/v0.2.4.json:5` (`source_commit` is
  `cdc1cad`, not the release commit; `cmd/frameworkgen/main.go` deliberately
  excludes `source_commit` from check-mode comparison), `docs/release-v0.2.4.md:97`
  (tells the owner to run `task live:v024:acceptance`, which does not exist),
  `plans/v0.2.4/report.md:214` (maps it to a nonexistent
  `scripts/live/v024-acceptance.sh`), `plans/v0.2.4/report.md` (untracked).
- **Failure scenario:** a consumer checks out `v0.2.4` and cannot find the
  release report, final evidence logs, or the plan; the frozen contract names
  a pre-release commit as its source; the owner cannot execute the documented
  hosted acceptance command.
- **Evidence (executed):** `git ls-tree -r 248f3b6` contains
  `plans/v0.2.4/todo.md` but not `release-report.md` or
  `plans/evidence/v0-2-4/final/`; `scripts/live/` contains only
  `decision1.py`.
- **Impact:** provenance and owner-operability; no runtime effect.
- **Correction:** regenerate the manifest at the release commit (or document
  `source_commit` as generation provenance), decide whether to retag at
  `e7d3131` before publication so the release record is inside the tag,
  create or remove the `live:v024:acceptance` instruction, and commit the
  approved plan.

## 3. Non-blocking limitations that must remain explicit

These are real limits of what v0.2.4 proves. They should stay in the release
notes in roughly this language; none of them is a defect by itself.

1. **No real Sprite isolation attestation (and no real checkpoint/fork wiring).**
   `IsolationVerifier` is implemented only by `FakeLifecycleProvider`
   (`fly/lifecycle_fake.go:228-242`), and `AdapterLifecycleProvider` does not
   even expose `CheckpointProvider`/`ForkProvider`. The fake's attestation is
   existence + injected failure; it checks no credential, label, network or
   permission inheritance. Real-provider restore/fork is unsupported, not
   merely unattested.
2. **Failed-attestation pins are process-local.** `Lifecycle.failed` is an
   in-memory map; a restart loses it (the comment at
   `fly/lifecycle.go:261-264` still wrongly says `Reconcile` clears it, while
   `:426-436` says it does not). Recovery is provider `Describe` + reconcile +
   a fresh key; for restore the state cache must be reconciled first.
3. **Effect-grant projection expiry is host-owned (R-24-07).** `miniapp_effect_grants`
   has no expiry column and `checkTxVersioned` reads only `revoked_at`/`version`
   (`runtime/fx/grantstore.go`). Canonical expiry is enforced by `grants`
   (`grants/grant.go` `Evaluate`), so there is no automatic bypass, but a host
   that mints projections without revoking them can authorize after canonical
   expiry. `plans/v0.2.4/grant-expiry-assessment.md` records this correctly.
4. **Reservation settlement is aggregate-effect based and unmetered sends
   never accrue spend.** A hold is settled against the effect's aggregate
   state, not the try that sent (AR-01). For `BindingUncredentialed` or
   `Metered=false`, `ReserveAll` holds the remaining cap but `Settle(0)`
   returns it, so a cap bounds concurrency, not cumulative cost; a true cost
   bound requires a metered binding with an accurate `SpendMinor`.
5. **Kernel K4 audit remains unchained.** The receipts chain is a parallel,
   tenant-scoped record; it cannot detect tampering of `app.audit_events`
   itself, and a coordinated chain rewrite plus head update is detectable
   only against an external checkpoint whose key custody is the operator's.
   Pre-migration receipts are not covered. `VerifyChainCheckpoint` carries no
   signature trust by itself.
6. **The turn token is a bearer credential, not a request binding.**
   `Claims.Operation`/`AuthStrength` are never enforced by `Verify` or the
   ingress resolver; a token is usable for any operation the principal is
   granted, by anyone who holds it, until expiry/first use. The K6 claim is
   consumed before downstream work completes, so a post-claim failure burns
   the turn (a new token is required). These are documented bearer semantics,
   not bugs, but they bound what "authenticated Sprite turn" means.
7. **`fly.Lifecycle` has no tenant binding** (AR-04) and no checkpoint-origin
   binding: `Restore(sprite, checkpointID)` trusts the provider to reject a
   checkpoint from another sprite; the fake does, a real provider contract
   does not yet state it.
8. **Chain `recorded_at` is `now()` (transaction start), not append time**, so
   it can be non-monotonic relative to `seq` for concurrent appends. It is
   hashed and detected if changed, but it is not a trustworthy ordering signal.
9. **Skip/coverage honesty:** the root hermetic allowlist is exact and
   identity-based; the runtime module is pinned only by totals (AR-03), and
   the new targeted lanes can pass vacuously (AR-02).

## 4. Hosted acceptance items requiring owner intervention

None of these has been executed; none may be claimed from local green.

| Item | State | Owner action |
|---|---|---|
| V24-H01 Neon PG18 migrations + RLS for changed schemas | **NOT RUN** | `task dev:test:neon` on a bound branch |
| V24-H02 Fly Sprite lifecycle, checkpoint/restore, isolation | **NOT RUN** | `g6:*` / `live:*`; requires a real `IsolationVerifier` first (AR-05) |
| V24-H03 Role 2a loop against hosted Core | **NOT RUN** | `live:v024:acceptance` is **not implemented** (AR-14); the owner must create/fix it or use another documented path |
| V24-H04 Broker KEK custody and lease mint in deployment | **NOT RUN** | owner-terminal KEK custody (OD-24-09) |
| V24-H05 Oz on v0.2.4 after pin bump | **NOT RUN** | Oz-side, after publication; this review did not touch Oz |
| V24-H06 Restore drill | **NOT RUN** | `g6:restore-drill` |
| Publication of the five tags | **LOCAL ONLY** | owner push authority; consider whether to retag at `e7d3131` first so the release record is inside the tag (AR-14) |

## 5. Assessment of the acknowledged residuals

| Residual | Independent assessment |
|---|---|
| No real Sprite `IsolationVerifier` | **Confirmed and stronger:** no real provider wiring for checkpoint/fork either (AR-05). The gate is fail-closed, so a restore/fork cannot run unattested against the real adapter; it simply cannot run at all. |
| Process-local failed-attestation pins | **Confirmed.** The pin prevents same-process retry; a restart requires reconcile + a fresh key. The stale comment claiming `Reconcile` clears it should be corrected. |
| Host-owned Effect-grant expiry | **Confirmed.** No automatic bypass in framework code; the projection lifetime is a host obligation (R-24-07). The canonical decision layer enforces expiry on DB time. |
| Aggregate-effect reservation settlement | **Confirmed, with a consequence the release notes do not state:** multiple retained holds for one confirmed effect can all be settled, double-charging the budget (AR-01). |
| Unchained kernel K4 audit | **Confirmed.** The receipts chain is parallel evidence, not protection of the audit ledger; external checkpoint custody is the only anti-rewrite anchor. |
| Unexecuted hosted acceptance | **Confirmed.** All six hosted legs are NOT RUN; the documented acceptance task is missing. |

## 6. What would change the verdict

- Re-review is required if any of AR-01…AR-05 is remediated (the fix's own regression must be verified).
- AR-05 and AR-13 become **release-blocking** if the owner intends to claim GG-24-1 live capability or complete V3 delivery rather than a local release candidate.
- AR-14 must be resolved before publication if the tags are expected to contain their own release record.
- Hosted acceptance remains outside this verdict until genuine owner-terminal evidence exists.

## 7. Review hygiene

- No source file was modified; no tag was moved, rewritten or deleted.
- The only file created by this review is this document.
- Independent runs wrote evidence outside the repository (`/tmp/opencode/...`); no repository evidence was overwritten.
- The Oz repository was not accessed or modified.
