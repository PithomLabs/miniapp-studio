# AP1 Remediation Adversarial Review (v1) — Scoped Verification

## 1. Executive verdict

**PASS — AP1 COMPLETE REMEDIATION-VERIFIED**

F-01–F-05 independently verified resolved at invariant level;
M-01–M-18 all accounted for and closed; R-ACC/OQ dispositions
accurate within stated bounds; frozen boundaries intact; all
gates independently rerun green with true exit codes. Four new
Minor findings (NF-01–NF-04, all non-blocking, none invalidating
a remediated invariant) and three evidence nits are recorded
below with minimal directions. Owner-terminal production gates
remain correctly classified as prerequisites, not completions.

## 2. Scope and baseline

- Branch `vision-v2.2`, HEAD `b978ead82fc78731ca14bdf9cdbe706bf1506e81`
  (unchanged before/after review; no tags; no commits).
- Worktree: 638 status entries at baseline AND at close (247→
  untracked growth vs the prior review is the remediation
  itself; my review added nothing yet except this file).
  Staged: none. No stash/reset/clean/checkout used.
- `kernel/`, `t1/`: zero tracked diffs (verified).
- Remediation evidence present and read in full:
  `ap1-remediation-p0-baseline.log`,
  `ap1-remediation-f01..f05.log`, `ap1-remediation-minor.log`,
  `ap1-remediation-reconcile.log`, `ap1-remediation-reassess.log`.
- Prior report `ap1-adversarial-v1.md` (696 lines) treated as
  claims-to-verify, not as baseline; every check below
  re-inspected current code/tests and re-ran proofs.
- Boundaries: local disposable Docker PG18 only; no Neon,
  production, or shared systems touched; hosted Actions run
  outstanding (accepted limitation, verified disclosed).
- Method note: early piped gate runs masked exit codes
  (`| tail`/`| grep`); every gate below was re-confirmed
  with true exit codes (`EXIT=$?`, `FAIL`-line scans).

## 3. F-01 through F-05 matrix

### F-01 tenant-scoped authorization — PASS (resolved)

- **Schema** (`runtime/fx/migrations/000003_grant_tenancy.sql`):
  PK `(tenant, subject, object, operation)`; `CHECK
  (tenant <> '')` (schema-level fail-closed incl. direct
  SQL writers); pre-tenancy rows QUARANTINED to
  `*_quarantine` (preserved, authorize nothing); re-runnable
  (quarantine gated on missing column; CHECK add guarded;
  PK drop/re-add atomic per-file). No fan-out, fallback, or
  naming-convention reliance. Verified by reading.
- **API** (`runtime/fx/grantstore.go`): `Grant/Revoke(ctx,
  tenant, …)` require explicit tenant; `CheckTx(Versioned)`
  enforces explicit tenant + confused-deputy mismatch-deny;
  `Allows/AllowsTx` resolve ambient tenant and deny on
  absence. Linearization preserved per tenant row
  (FOR UPDATE vs revoke UPDATE).
- **Channel** (`runtime/internal/tenantctx`): single ambient
  channel over frozen `t1/identity`; `Resolve` denies on
  absent/invalid; `VerifyInstall` denies on contradiction,
  installs explicit on absence. No second channel.
- **Install-site audit (all non-test sites):** execa
  InvokeQuery/Command (ingress args, deny on mismatch);
  writer-Start (hook tenant) + StartDetached (static
  binding; trigger worker verifies binding BEFORE install,
  webhook uses static cfg — both verified); fx.Execute
  (Call tenant, HeldError on mismatch); B1/batch/flow
  workers (AFTER intake-gate row+fp match — verified at
  `execb.go:498`, `batch.go:358`, `flow.go:1274`);
  Invoke/DriveFlow/installTurnIdentity (row/intake
  authority). Delivery + AuthorizeAttempt use
  explicit-tenant checks. Single `fx.Execute` caller
  (execb effect) — chain intact. Principals tenant-local
  incl. `trigger:*` (no global/wildcard tenant exists).
- **Legacy:** quarantine covers migration; re-grant explicit
  per-tenant. RLS limitation honestly separated (F-01 is
  authorization-plane; RLS stays in R-ACC3/OQ-3).
- **Tests rerun green:** 7/7 battery
  (`TestGrantTenantIsolation/RevokeLocality/
  SystemPrincipalBinding/AttemptTenantBinding/
  EmptyTenantRejected/ConcurrentRevokeIsolation/
  TenancyMigrationQuarantine` — read in full; assertions
  directly prove the invariants incl. zero cross-tenant
  rows and legacy-authorizes-nothing) + B1 9/9 re-proof
  (both committed orders, both live interleavings,
  dispositions, rewritten two-grant
  `TestACC2011TrustedTenant`). Quarantine test runs the
  REAL `schema000003` bytes (same file the migrator
  embeds — verified shared source).
- Prior vulnerable test replaced (two per-tenant grants).
  R-ACC3/§20.9/§20.12 re-verdicts supported.

### F-02 keyless retry/adopt safety — PASS (resolved)

- **Gate** (`runtime/fx/fx.go` `runAttemptLoop` entry):
  for `NoProviderIdempotency`, a pre-send authz row for
  THIS sequence refuses outright (UNKNOWN + persisted
  rationale); fresh sequences proceed; unreadable state
  holds. No second ledger (authz record doubles as the
  possibly-sent signal).
- **Seq-alignment proof (the load-bearing subtlety):**
  `PriorAttemptAuth` is seq+principal scoped
  (`authorize.go`), and kernel `AdoptAndDecideOwned`
  re-invokes WITHOUT a new journal row (verified in
  frozen `kernel/minirun/effect.go`) — so adopt
  re-derives the crashed try's exact seq and the gate
  fires. Principal matches (same spec.Perm). Reconcile/
  restore paths move to NEW sequences via journal growth
  (verified), so permitted retries never false-trip.
  In-loop retry needs no re-gate (only `tryRetryable`
  ← NotApplied+RetryableError continues — verified
  construction; adapter verdicts trusted per R-ACC7).
- **Retention interplay:** rebid feeds `retentionHold`;
  expired-holds + unexpired-proceeds (verified code).
- **recordedResponse fix:** latest-attempt-CONFIRMED ⇒
  CloseEvidence wins, else ResolvedEvidence (verified
  correct across fresh/resolve/retry-then-confirm paths).
- **Kill proof** (`TestFxKeylessKillAdoptHolds`, read in
  full): real child + SIGKILL; barrier on triple real
  state (provider applied==1 AND journal ATTEMPTING AND
  authz row==1); post-kill ATTEMPTING re-verified;
  independent-process adopt → Held with calls==0 (pins
  the GATE — any re-call would increment) and provider
  applied==1. Stub never dedupes (verified `keylessCap`).
  Both adopt shapes covered white-box too.
- **Battery rerun:** 8/8 + pin green. Honors control
  (`TestFKillAmbiguousEffect` still 2 sends/1 effect)
  confirmed in full-suite green — gate ignores Honors.
- KEYLESS-RESIDUAL closure supported.

### F-03 approval serialization — PASS (resolved)

- **Delivery** (`deliver.go` `revalidateApproval`): engine
  holds the PINNED subject row FOR SHARE (via
  `approval_lock.go`) BEFORE re-running BindTo, through
  accept-commit. Both commit orderings covered
  (mutation-first sees-locked-state → stale-reject+reshow;
  delivery-first legitimately accepts). Advisory→row lock
  order preserved (mutations never take advisory locks).
- **Lock builder** (`approval_lock.go`, read in full):
  strict identifier regexes + double-quoting (no quote
  chars post-validation) + parameterized values;
  string/int-only keys with overflow/non-integral
  refusal; missing row → fail-closed reject. Injection
  battery (`TestApprovalLockRefValidation`, 8 bads +
  value-layer) rerun green.
- **Coordinates:** declared per call (`Lock{Table, Key}`),
  pinned at wait-park (missing ⇒ terminal
  approval-inadmissible, verified), NULL self-heal
  (unlocked learn + same-ID requirement + lock +
  authoritative re-read — mutation between reads
  surfaces as digest difference, verified), malformed ⇒
  reject. Accepts table pins accepted truth immutably
  (verified; ON CONFLICT unreachable-but-defensive given
  the upstream identity gate).
- **Apply** (`txVerb` + `checkApprovalApply`): marked
  applying Tx re-locks + re-reads + compares vs ACCEPTS
  in the applying tx BEFORE fn; drift/missing ⇒ terminal
  ApprovalVoidError with revision evidence (never
  redriven); lock held through commit (no accept→apply
  window); replay short-circuits before the check
  (verified ordering). Forced-mark admission refuses
  unmarked approval flows; translator recognizes forms;
  runtime/pin mirror skew ⇒ DivergenceError (verified).
- **Rejected SERIALIZABLE alternative:** documented with
  concrete grounds (caller-tx atomicity tests named);
  row lock is deterministic and strictly stronger for
  the stated windows. Accepted.
- **Matrix rerun:** 20/20 green (13 new incl. both race
  orderings ×3 with non-locking binder + void/clean/
  crash-atomic + 7 negatives, + 7 kept suites).
  `TestSignalRace202NoLock` genuinely discriminates
  (dual barrier; pre-fix shape deterministically stale-
  ACCEPTS per the log's quoted failure string, which
  matches the test's assertion text).
- New Minors from this review (non-blocking, see §9):
  NF-01 (int64 PK >2⁵³ JSONB precision), NF-02 (reshow
  keeps stale coords on subject-ID change → reject
  wedge), NF-03 (forced-mark admission is bind-order
  dependent — approval-first bindings bypass; zero
  production wirings affected, all call sites test-only).

### F-04 wire-contract compatibility — PASS (resolved)

- **Derivation** (`wireschema/`, read in full): mirrors
  encoding/json (tags/`-`/`,string`/untagged/promotion
  with depth/tie annihilation/unexported rules — all
  verified against encoding/json semantics); custom
  marshalers/takeovers/cycles/func/chan/interfaces →
  OPAQUE by type ID; number unification sound (fractional
  mismatches error loudly at decode); map non-string
  keys conservative-opaque. Compat rule sound for
  old-bytes-into-new-type (removed allow, added-pointer
  allow, added-value HOLD, kind/nullability/`,string`/
  length HOLD, opaque-identical allow, any-target allow,
  any-source HOLD, version HOLD).
- **Capture:** bind-time input shapes (Job/Batch/Flow),
  Start-persisted `intake.input_shape` (000005),
  marker `shape` (000006, value-derived), effect
  envelopes (`\x1fFxEnv1` + capID + Resp shape, atomic
  with decide — no side-table window), capResp registry
  (covers type-erased calls).
- **Enforcement before execution:** B/batch workers hold
  (exact `VersionHoldSnooze`) BEFORE decode; StepRecorded
  + M-02-converged bytes pass `checkMarkerReplay`
  (verified both call sites); `recordedResponse` unwraps
  + compares (legacy unframed grandfathers); corrupt
  frames error (never reinterpret).
- **Static:** type-argument prints + Serialization const
  + absence-tolerant compare + ContractDiff type-swap
  breaking + same-version-fingerprint backstop
  (verified code). Re-record churn (6 fixtures + mom +
  golden) is the §14.2 process working, with drift gate
  catching the F-03 sdk drift (verified claim chain).
- **Matrix rerun:** 15 leaves + parent = 16/16 green
  (renamed/removed-flows/type-changed/retagged/
  added-required/added-optional/nested/result-hold+flow/
  grandfather/time/erased/batch/effect-direct+additive);
  hold legs assert exact snooze + handler-never-ran
  probes. Wireschema hermetic + `TestV3TypePrints` +
  `TestOperatorContractDiff` green.
- Residuals as disclosed: NULL/unframed grandfathering,
  flow fast-path/signal/flow-input O1 scope, cursor
  formats implementor-owned, same-type MarshalJSON
  blindness, shared snooze duration. No silent
  reinterpretation path found in B/C scope.

### F-05 release migration ownership — PASS (resolved)

- **Migrator** (`runtime/migrate/migrate.go`, read in
  full): registry (filename/version/dense-from-1/empty/
  unknown-module/CONCURRENTLY rejects), history table
  with checksums + baselined/actor/reason, session
  advisory lock across processes, Verify-first (drift /
  unknown-applied / pre-history — all fail closed),
  per-migration tx (DDL + history atomic), attested
  Baseline (empty-history-only), checked-in manifest +
  pin test. 10/10 tests rerun green (fresh/ rerun/
  concurrent/drift/pre-history/baseline/rollback/
  unknown/manifest/registry).
- **Host correction:** mom `main.go` + `jobs.go`
  MigrateTestDB → `requirePreparedSchema` (Verify +
  completeness, refuse-with-direction, never migrates —
  verified); mom tests prepare via real `Migrate`;
  kernel/River keep their own migrators (subsystem
  ownership respected). Zero non-test `MigrateTestDB`
  callers repo-wide (verified by grep).
- **Drift gate:** `studio-migrate` CLI (builds, --help
  clean) + `task runtime:migrate:{up,check,status}` +
  CI hermetic pin line; refusal legs
  (`TestHostRefusesStaleSchema/Drift`) green in mom
  suite (rerun EXIT=0).
- **Claim corrections:** ap1-acc CORRECTION appended
  (3 withdrawals, original preserved); execa/schema.go
  comment rewritten to name real gates; ap1-moma
  CORRECTION appended. All verified in place.
- **Manifest:** 16 entries matching the migration dirs
  exactly (fx 4, execa 6, execb 6). NOTE: f05 log says
  "14 entries" — stale count (the two drop migrations
  landed after; evidence nit, mechanism unaffected).
- Forward-only/downgrade policy unstated (no down
  migrations by construction; the two DROPs make it
  load-bearing) — Minor documentation observation.

## 4. M-01 through M-18 matrix

14 leg-bearing items rerun green in one consolidated run
(all with -race via `task runtime:test:db`); 4 closed by
construction/inspection/migration/CI as noted. No omissions.

| ID | Remediation verified | Proof rerun | Verdict |
|---|---|---|---|
| M-01 | No-read gate walks repo root (skips .git/vendor/third_party/testdata), allowlists only `fx/authorize.go` + fx DDL | `TestNoAuthzReadsOnDecidePaths` PASS | PASS |
| M-02 | 23505→converged re-read in steps/taskverbs/wait (identity/schema/result verified; genuine conflicts fail closed) | 4 legs PASS (`TestRecordMarkerConverges`, `TestClaimExecuteCompleteConverge`, `TestSignalDeliverConverge/Conflict`) | PASS |
| M-03 | `nextAttemptSeq` propagates genuine errors; `ErrNoEffect`→seq 1 as authoritative-empty (code read + reassess RED/GREEN account coherent) | `TestFxAttemptSeqFailureHolds` PASS (+ deny leg in full suite) | PASS |
| M-04 | `noSendMarker` single const; LIKE parameterized; pin test | `TestNoSendMarkerPinned` PASS | PASS |
| M-05 | 2× boundary burst DECLARED + pinned (`allowed == 2*max` asserted); `miniapp_fx_conc.active` dropped via fx 000004 | `TestFxRateBurstDeclared` PASS; migration in manifest | PASS |
| M-06 | Dead `status` column dropped via execa 000006; lifecycle = records + River-unique (worker comment + code match) | Migration + full suite green | PASS |
| M-07 | `TestSnoozeLeaseCoupling` pins `JobSnooze ≥ 5× lease`, `VersionHoldSnooze > JobSnooze` on effective symbols | PASS | PASS |
| M-08 | 000002 header intact (verified stale text present); 000005 header is the corrected record; immutability constraint honored | File inspection | PASS |
| M-09 | max+1 read → 413; exactly-one-value + trailing-EOF check (code read) | `TestBodyStrictness` + `TestBodyBoundary` PASS | PASS |
| M-10 | `sanitizeMessage` maps infra→stable strings, business→RedactSpans; slog redaction with request IDs (code read) | `TestBusinessCanaryRedacted` PASS; broad redaction suite exists. NOTE: "(10 files)" count loose (6 canary-worded + wider redaction files) — wording nit, coverage real | PASS |
| M-11 | AP1-D box CHECKED; AP1-B stale text corrected with dated note (both verified in tracker) | Tracker inspection | PASS — but remediation introduced NEW staleness (NF-04: OP box open vs COMPLETE; AP1-D "under remediation" text) |
| M-12 | `v3-baseline-v1.log` records SHA256 + method; digest independently re-computed IDENTICAL (`4fbbd83b…ff8e`) | `sha256sum` match | PASS |
| M-13 | Comment matches audited graph: runtime→{flowtranslate, wireschema, secretspan (all stdlib-only, verified), admit (+spec+x/mod, verified), secrets (stdlib-only, verified)}; zero back-imports (verified) | Import-graph inspection | PASS |
| M-14 | `sdk:offline` task (fresh cache + GOPROXY=off build/vet/test) green; ci.yml nested-db job (`runtime:test:db` + `mompop:host:test`) + release needs; ci-parity 15/15 rerun green | All rerun; hosted Actions run outstanding per accepted limitation | PASS |
| M-15 | `flowsMu` RWMutex + locked helpers; BindFlow/DefinitionFor write-locked; ALL readers via helpers (verified exhaustive grep — zero unguarded accesses); race test hammers write-write + 8×50 worker reads under -race | `TestFlowRegistryConcurrentBindAndServe` PASS (-race) | PASS |
| M-16 | Dead `retryable` return removed (verified new signature) | Compile + suite green | PASS |
| M-17 | Per-source error collection + progress accounting; partial failure still enqueues others (verified code) | `TestSweepSourceIndependent` PASS | PASS |
| M-18 | Reverse drift leg + empty allowlist; `profile_test.go` removed from BOTH trees (verified absent); rogue-extra RED claimed with matching assertion text | Drift legs green in server suite (Phase 5) | PASS |

14/14-vs-18 reconciliation: the 14 legs cover the 10
leg-bearing items (M-01, M-02×4, M-03, M-04, M-05, M-07,
M-09×2, M-10, M-15, M-17). M-06/M-08/M-11/M-12/M-13/M-14/
M-16/M-18 close by migration, corrected record, tracker
edit, baseline file, comment audit, CI wiring, deletion,
and drift-gate runs respectively — the minor log does not
claim 18 race tests, and neither do I.

## 5. R-ACC1 through R-ACC10 reconciliation

- **R-ACC1 (AMENDED — accurate):** River retention verified
  against v0.51.2 sources (completed/cancelled 24h,
  DISCARDED 7d — the log's "24h post-terminal" shorthand
  is imprecise for discarded; bounded either way) with
  zero overrides in our clients (verified by grep).
  Zero Miniapp-row deletion paths (verified). Held work
  operator-visible incl. version-held intakes (ListHeld
  "uncreated" source — verified). No-miniapp-bound +
  O(held) + drain/migrate-future stated explicitly. PASS.
- **R-ACC2:** unchanged, accepted (declared-bounds
  enforcement verified under F-02 scope).
- **R-ACC3 (REWRITTEN — accurate):** (a) grants fixed —
  TRUE per F-01 PASS; (b) zero RLS on runtime migrations
  — verified by grep (only store/* has RLS, different
  subsystem); (c) no least-privilege role/DDL —
  consistent with OQ-3 evidence (nothing found);
  (d) superuser test posture — verified in test-db.sh;
  (e) owner-terminal gate retained. PASS. NOTE: no
  pointer FROM ap1-acc TO this superseding register —
  a reader of ap1-acc alone sees stale wordings
  (evidence-navigation nit, folded into NF-04).
- **R-ACC4–R-ACC9:** unchanged as challenged; spot
  re-verified where touched (R-ACC9 vacation intact;
  KEYLESS-RESIDUAL closure supported by F-02 kill
  proof). PASS.
- **R-ACC10:** owner-terminal legs (Neon/live roles, T1
  live) remain NOT RUN with no completion claims found
  anywhere (verified by grep for completion wording
  across new logs). PASS.

## 6. OQ-1 through OQ-6 reconciliation

- **OQ-1:** RESOLVED as R-ACC1 (verified above). No defect.
- **OQ-2:** RESOLVED. `TestFlowAdoptMidFlight` (rerun
  green) proves parked-mid-flight adoption v1→v2:
  completes, provider hits stay 1 (no re-execution),
  pin moves 1→2. Within-step equivalence argument is
  sound (positional lineage enforced at bind +
  version-free StepID record homes shared across
  versions — both verified). No defect.
- **OQ-3:** OWNER-TERMINAL, accurately recorded (no role,
  no RLS, superuser tests, no restricted-role legs —
  each verified). Not a defect (no normative AP1
  guarantee names the role). Retained gate.
- **OQ-4:** CONVERTED, FIXED, PROVEN. Nanosecond mint
  verified in code; `TestScheduleSubSecondDistinct`
  (live 2Hz scheduler, fires==intake convergence —
  would permanently trail under wall-second mint)
  and `TestScheduleArgsForgery` (mismatch→terminal
  cancel, zero jobs) both rerun green. Residual note
  (occurrence ≈ tick time; §13 approximated honestly)
  accurate — River's periodic factory exposes no
  scheduled-tick time (verified API shape by the
  mint-at-fire code).
- **OQ-5:** RESOLVED, no defect. `NewConn` fails closed
  on nil client / non-positive Timeout / non-positive
  body bound (verified); fence-loss-mid-read analysis
  sound (Background read, side-effect-free contract,
  commit fails post-cancel); signals.go:345 Background
  covers a local statement-timeout-bounded PG lookup
  (verified); AP1-X follow-up comment still present
  (verified).
- **OQ-6:** CLOSED. §20.1 + B1 race legs rerun green
  (incl. tenant-mirror fidelity fix — LiveRace legs
  green post-F-01); OP redrive/cancel + C source +
  T-210 claims sampled-credible (zero tenant setters
  and zero non-test MigrateTestDB callers re-verified
  by grep). §20.6 CLI proof: /tmp/bcli scratch
  SURVIVED — independently reproduced MISMATCH with
  the EXACT claimed diagnostic on a copy, and the
  recorded manifest fingerprint matches the claimed
  MATCH prefix (`58b9…`) byte-for-byte. Literal MATCH
  execution corroborated (manifest IS the MATCH
  artifact) but not re-executed (pre-mutation source
  unrecoverable) — sufficient: the detection property
  is what matters and it is proven.

## 7. Gate verification (all independently rerun, true exit codes)

| Gate | Command | Result |
|---|---|---|
| runtime:test:db | `task runtime:test:db` | EXIT=0, 8 ok, 0 FAIL/SKIP lines |
| runtime:test | `task runtime:test` | EXIT=0 |
| sdk:test / sdk:offline | `task sdk:test`, `task sdk:offline` | EXIT=0 both |
| mompop:host:test | `task mompop:host:test` | EXIT=0 (incl. refusal legs) |
| admit/flowtranslate/wireschema | `go test` | EXIT=0, all ok |
| server/deploy/cmd | `go test` | EXIT=0, all ok (incl. bidirectional drift) |
| policy:check | `task policy:check` | EXIT=0 |
| kernel:test | `task kernel:test` | EXIT=0, 5 ok |
| t1:test | `task t1:test` | EXIT=0, 15 ok |
| ci-parity | `./scripts/release/ci-parity.sh` | EXIT=0, 15 PASS |
| v3 digest | `sha256sum` vs baseline log | IDENTICAL `4fbbd83b…ff8e` |
| contract CLI | `studio contract check` on /tmp/bcli copy | MISMATCH wording exact |

Plus focused reruns: F-01 battery 7/7 + B1 9/9; F-02
8/8+pin; F-03 20/20; F-04 16/16 + static legs;
M-legs 14/14; OQ-2/OQ-4 legs; migrator 10/10. No
Neon/production/shared systems touched (disposable
Docker only; DSNs set solely by test helpers).
Self-correction recorded: early piped runs masked exit
codes; every gate above was re-confirmed unmasked.

## 8. Frozen-boundary audit

- `kernel/`, `t1/`: zero tracked diffs (verified).
- No new Kernel primitive / K1–K8 change (frozen
  interfaces called, never modified — verified across
  all remediation call sites).
- No T1 catalogue expansion (t1 clean; `t1/identity`
  use is consumption, not expansion).
- No second authority: `tenantctx` (ctx helpers),
  `wireschema` (pure functions), `migrate` (FIRST
  migration authority filling the F-05 vacuum — not a
  duplicate), `miniapp_approval_accepts` (immutable pin
  record, same classification as markers — read at
  apply by design), `TxApproval` (dispatches to the
  SAME `txVerb`, verified). K5–K8/minirun ownership,
  River-as-delivery, RunBatch/CursorStore all intact
  (no competing scheduler/ledger/fence/cursor/journal
  introduced — verified by import + call-graph review).
- v3 contract digest identical (verified).
- HEAD unchanged (`b978ead`), no tags, no commits/
  pushes/merges/releases/deployments/migrations by
  this review (read-only; worktree count 638 before
  and after, modulo this report file).

## 9. Findings (new — all Minor, none blocking)

No Critical/Major defects found. No regression in any
previously repaired invariant. Four new Minors:

- **NF-01 (Minor): int64 PK >2⁵³ corrupts through the
  subject-key JSONB round-trip.** `canonicalKey`
  (`runtime/execb/approval_lock.go:64-68`) folds
  float64 integrals back to int64; values beyond
  float64 precision (|v| > 2⁵³) survive the
  `t == float64(int64(t))` check LOSSY (round-trip
  stable but wrong). Delivery would then lock the
  wrong subject row (or miss → reject). No test pins
  the boundary. Unreachable in practice (no real PK
  nears 9e15; UUID PKs are strings) but fail-open in
  theory for that range. Direction: reject non-exact
  magnitudes in `canonicalKey`/`encodeSubjectKey`
  (one bound check + leg).
- **NF-02 (Minor): reshow preserves stale coordinates
  on subject-ID change → permanent reject wedge.**
  `revalidateApproval`'s reshow UPDATEs
  id/rev/digest/view but not `subject_table/key`
  (`deliver.go`). If a subject legitimately re-points
  (e.g., re-drafted row identity), every future
  delivery locks the old row, re-reads the new ID,
  and rejects again — the approval can never
  complete (fail-closed availability wedge, narrow
  trigger). Direction: NULL the coordinates on
  ID-mismatch reshow to force re-adoption.
- **NF-03 (Minor): forced-mark admission is
  bind-order dependent.** `requireApplyingTx` runs
  only from `BindApproval` over currently-bound flows
  (`signals.go:205-209`); `BindFlow` performs no
  reciprocal check (verified zero references), and no
  doc/test pins the order. Approval-first wirings
  admit unmarked flows (window-2 apply check
  bypassed; window-1 delivery lock unaffected).
  LATENT: all in-repo call sites are test-only and
  flow-first; mom has no approvals. Direction:
  reciprocal check in `BindFlow` + approval-first
  order test (5 lines).
- **NF-04 (Minor): tracker/evidence hygiene.**
  (a) AP1-OP box still `[ ]` REMEDIATION IN PROGRESS
  while AP1-ACC declares COMPLETE RESTORED — operator
  suite rerun green here, so this is stale wording,
  not unverified work; re-check the box.
  (b) AP1-D text still says claims are "under prompt7
  remediation" post-completion — refresh.
  (c) No pointer FROM `ap1-acc-v1.log` TO the
  superseding reconciled register — a reader sees
  stale R-ACC wordings; add one line.

Evidence nits (no numbers; wording only): f05 log
"14 entries" vs actual 16 (drops landed after);
M-10 "(10 files)" count loose (coverage itself
verified real); R-ACC1 "24h post-terminal" shorthand
vs discarded-7d (bounded either way); forward-only
migration policy unstated (structurally true —
document it, given the two DROP migrations).

## 10. Remaining owner-terminal obligations (prerequisites, not defects)

Correctly classified and NOT represented as complete
(verified no completion wording across new logs):
- Neon/live-role validation + live T1 validation
  (R-ACC10) — NOT RUN by design.
- Production least-privilege role design/provisioning
  + restricted-role legs (R-ACC3/OQ-3) — undefined;
  production MUST NOT run on the test posture (stated).
- One real hosted GitHub Actions run of the nested-db
  CI job (M-14 limitation — parity + local runs are
  explicitly not equivalent; stated).
- R-ACC1 drain/migrate future (bounded-characterized,
  no row-count bound claimed).

## 11. Final acceptance rationale

The remediation repaired every reported defect at its
invariant level — tenant-scoped grant identity with a
trusted-context channel and full install-site chain;
keyless re-call gating on the authz-row signal with a
real kill proof asserting provider-side exactly-once;
engine-held subject locks plus immutable accept pins
plus apply-time revalidation with both race orderings
proven under a non-locking binder; wire-schema capture
and pre-execution holds across inputs/results/effects
with a 16-leg matrix asserting non-execution; and a
real versioned migrator with history/checksums/locking
consumed verify-only by the host. All eighteen minors
closed with proofs I re-executed; residuals and open
questions reconciled against verified facts with
explicit bounds; frozen boundaries byte-identical;
every gate rerun green with true exit codes.

The four new findings are Minor, narrow, and latent —
none invalidates a remediated invariant, none is
structural, and each carries a minimal direction. The
owner-terminal gates are honestly bounded prerequisites.
Per the verdict rules (all F-items resolved, every
M-item accounted for, accurate R-ACC/OQ dispositions,
no structural blocker or material safety defect, frozen
boundaries intact, no production-readiness overstatement):

**PASS — AP1 COMPLETE REMEDIATION-VERIFIED.**

Recommended fast-follows (non-blocking): NF-01 bound
check, NF-02 coord-nulling reshow, NF-03 reciprocal
bind check + order test, NF-04 tracker refresh +
register pointer, forward-only policy sentence.
Then the standing futures: R-ACC1 drain/migrate and
one hosted Actions run of nested-db — before
production, not before this verdict.

*End of report. Read-only review; this file is the sole
deliverable. No approval of production deployment is
given or implied — owner-terminal gates still apply.*


