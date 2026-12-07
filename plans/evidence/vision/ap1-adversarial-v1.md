# AP1 Adversarial Review (v1) — Miniapp Application API v3 implementation

**Reviewer posture:** hostile-but-fair; read-only; no fixes implemented.
**Baseline:** branch `vision-v2.2` @ `b978ead` + 286 dirty entries
(247 untracked paths, 39 modified tracked files, +1745/-219).
All AP1 work (P1→AP1-ACC) is UNCOMMITTED. `kernel/` and `t1/`
tracked diffs are ZERO (verified via `git status`). `plans/api/`
has NO git history on any branch — the v3 contract has no
tracked baseline (M-12). Canonical tracker
`plans/vision/todo.md` confirmed. All 22 `ap1-*.log` evidence
files + 4 decision ADRs (0018–0021) present as untracked files.

**Sampling disclosure (Dims 4–6):** full reads of ADRs,
`ap1-acc-v1.log`, fx driver, SG-1 steps/taskverbs, delivery/
wait/sweep/adopt/limits/grantstore/ingress/operator-resolve;
executed 9 suites independently (below); §20 rows spot-audited
via cited-test reads (§20.2 race, §20.5/§20.7 texts, kill
barriers, translator rejects, drift gate). Unsampled areas are
listed as Open Questions, never assumed.

**Severity line used:** engine-alone defect (any Miniapp exposed
with zero author error) → Critical; engine gap requiring
Miniapp-side omission → Major.

## 1. Executive verdict

**Overall: NOT COMPLETE — DEFECTS FOUND.**

1. **AP1 acceptance criteria: NOT MET as stated.** The
   `ap1-acc-v1.log` readiness declaration ("AP1 COMPLETE and
   ACCEPTED", "no material correctness gaps") is invalidated by
   two Critical and three Major demonstrated defects, plus
   overstated PASS rows (§20.2 conditional proof presented as
   unconditional; §20.7 B/C input row undetectable; §20.9
   excluding the authorization plane; §24.6 migration ownership
   absent).
2. **Entire v3 normative contract (§§0–27): NOT COMPLETE.**
   Against the unamended text: branching Flows unimplemented
   (authorized amendment, valid); §11 keyless-resend rule
   violated on adopt (F-02); §14.2 schema depth absent (F-04);
   §16.1 tenant-bound authorization absent (F-01); §10.4
   engine-side serialization absent (F-03); §24.6 release
   migration ownership absent (F-05).
3. **Explicitly amended/deferred (valid):** §8 straight-line
   subset + §20.5 branch vacation (ADR-0019, delegated D3);
   OD-2 split-commit intent-vs-letter (ADR-0020, delegated D4);
   RLS/database roles R-ACC3 (owner-gated deferral — BUT
   understates risk: omits F-01 and F-05); TTL/lease revocation
   (valid residual); B/C drain/migrate hold-disjunction
   (textually valid, R-ACC1).
4. **Cannot be claimed for production:** per-tenant
   authorization isolation; stale-approval immunity for
   non-locking BindTo Minipapps; keyless-provider
   exactly-once-under-crash; breaking-input-change rejection
   for B/C; versioned release migrations; CI enforcement of
   nested suites.

The implementation's strengths are real (frozen boundaries
intact, single authorities throughout, state-based kill
batteries, honest split-commit labeling, genuine translator
reject battery, shapes-only operator outputs) — but they do
not compensate for the defects below.

## 2. Verdict table

| Dimension | Verdict | Basis |
|---|---|---|
| 1 Authority boundaries | PASS | Single scheduler (River), fence (K6), ledger (K5–K8), idempotency, receipts, cursors (RunBatch/CursorStore), D engine (t1/durable) verified; kernel/t1 diffs zero; limiter/sweep/markers/pins honestly classified. Sub-item NOT VERIFIED: v3-doc zero-diff (no baseline, M-12). |
| 2 Concurrency/transaction/crash | FAIL | B1/SG-1/OD-2 cores sound; F-02 (keyless adopt-rerun duplicates) + F-03 (§20.2 conditional proof) demonstrated. |
| 3 Security/tenant isolation | FAIL | F-01 (tenant-free authorization plane) demonstrated; ingress/trigger/HMAC/operator scoping otherwise sound. |
| 4 Spec fidelity §§0–27 | FAIL | F-02 (§11), F-03 (§10.4/§20.2), F-04 (§14.2/§20.7 B/C input), F-05 (§24.6); valid amendments (§8/§20.5/OD-2-split) accepted. |
| 5 Test rigor/evidence | PASS | 9 suites executed green incl. -race kill batteries; barriers state-based; skips honest; drift gate real. Coverage gaps charged to D4, not rigor. |
| 6 Module/offline architecture | PASS | Deviations owner-authorized and correctly implemented; offline builds re-proven; direction one-way; ids contained. M-13/M-14/M-18 noted. |
| 7 Architecture/acceptance | FAIL | F-05 + readiness overclaim + tracker desync (M-11); planes/MEI/domain-purity/no-invoke otherwise hold. |

## 3. Findings

### F-01 — CRITICAL — Tenant-free authorization plane (Dims 1/3)

**Location:** `runtime/fx/grantstore.go:48-110`;
`runtime/fx/migrations/000001_fx_authz.sql:12-18`;
`runtime/execa/execa.go:371-375`; `runtime/fx/authorize.go:43-83`.

**Normative:** v3 §16.1 ("checks the operation's declared
Permission **under the trusted tenant**"); §16.3 ("system
principal **bound to that trigger/tenant/operation**");
§20.9 (isolation through every ingress); §20.12 (revocation
semantics). Code's own contract
(`execa.go:371-373`: "Tenant scoping lives in the POLICY
(via TenantFromContext)").

**Mechanism:** `miniapp_effect_grants` PK is
`(subject, object, operation)` — no tenant column.
`GrantStore.Allows/AllowsTx` never consult `TenantFromContext`
(which has exactly ONE caller in the tree: test
`acc_test.go:743`; zero production callers) and issue no
tenant filter. Subjects are bare strings (`"u1"`,
`"trigger:wh1"`, `"demo-owner"` — no tenant-prefix convention
anywhere; verified across all `Grant(` call sites). The
tested/production model is multi-tenant single Miniapp DB
(tenant_id on all other tables; tenA/tenB share one pool in
tests; V2P3-04 provisions per-Miniapp, not per-tenant).
`fx.Driver` and execb host take `*GrantStore` CONCRETE —
no substitution possible on the B/C/D effect path.

**Reproduction:** grant `("u1","op:x","p")` once; invoke as
`("tenA","u1")` and `("tenB","u1")` — both authorize. This is
literally what `TestACC2011TrustedTenant`
(`acc_test.go:738-770`) asserts as CORRECT (one grant, two
tenants, both succeed). Revoke symmetric: tenant A's revoke
denies tenant B's same-named principal (cross-tenant DoS);
B1 attempt-authz linearizes against the global row, so
revocation crosses tenants.

**Impact:** cross-tenant authorization bypass + cross-tenant
revocation DoS; single-tenant-per-DB deployments unaffected.
**Invalidates:** §20.9 PASS (authorization plane untested:
zero cross-tenant grant tests — verified by grep),
§20.12-as-per-tenant-property, R-ACC3 "disciplined filtering"
(no filter exists on grants), `execa.go:372` comment (false).

**Remediation direction:** tenant-scope grant rows (PK +
lookups include the trusted tenant) + cross-tenant
grant/revoke negative tests + fix `TestACC2011TrustedTenant`
to prove per-tenant grants. ALTERNATIVE (bigger): formally
adopt DB-per-tenant (state it, rescope V2P3-04, enforce by
provisioning) — currently stated nowhere.

### F-02 — CRITICAL — Keyless adopt-rerun duplicates external effects (Dim 2/4)

**Location:** `runtime/fx/fx.go:431-445` (`oneProviderTry`
re-calls without consulting the idempotency declaration);
`runtime/fx/fx.go:385-400` (`retentionHold` skips
non-finite kinds); kernel adopt-and-run re-invokes the
attempt func for crashed-OPEN attempts (frozen behavior,
relied upon).

**Normative:** v3 §11 (line 1222): "**`NoProviderIdempotency`
does not authorize blind retry. Repeated calls are permitted
only after a definitive NotApplied outcome or evidence that
establishes safety.**" `CapabilityMutatingEffect` MUST use
`ProviderHonorsEffectID` or `NoProviderIdempotency`
(line 1211) — keyless mutating effects are legal declarations
the engine must handle safely.

**Mechanism:** a crashed-OPEN keyless attempt (provider
applied, response lost, process died before the journal
decision — the exact window `TestFKillAmbiguousEffect`
parks in) is adopted and RE-CALLED with neither a
definitive NotApplied outcome nor safety evidence.
`retentionHold` returns `(false,"")` for non-finite
retention, so no gate interposes. For a keyless provider
the same-EffectID re-call is a second real-world effect
(double charge/SMS). The kill test EXPECTS 2 sends and
passes only because its stub honors IDs; the same test
against a keyless stub asserting `applied==1` would fail
with `applied==2`.

**Impact:** duplicate irreversible external mutation via a
proven-reachable crash window. **Invalidates:** §20.4
"no blind resend" for keyless providers; the "no material
correctness gaps" readiness clause. Disclosed ONLY in
`ap1-dhost-v1.log:110` (KEYLESS-RESIDUAL) — absent from
R-ACC1–10 and from the acceptance caveats; the
"No §20 row requires it" claim ignores §11's normative rule
(§20 is not the whole contract).

**Remediation direction:** in `runAttemptLoop` entry (and
adopt path), refuse re-call for `NoProviderIdempotency`
decls unless the journal shows definitive NotApplied or
reconcile evidence establishes safety — reconcile-or-hold
instead; add a keyless kill-test leg asserting one applied
effect.

### F-03 — MAJOR — §20.2 linearization conditional on unenforced Miniapp locking (Dim 2/4)

**Location:** `runtime/execb/deliver.go:186-236`
(`revalidateApproval`: plain SELECTs, no row locks);
`runtime/execb/signals.go:6` + `:260` (false "FOR SHARE
locking read" / "lock-capable" engine claims);
`TestSignalRace202` (`runtime/execb/signals_test.go:871-935`)
whose binder locks (`signals_test.go:97-105`).

**Normative:** v3 §10.4 ("explicit serialization against
concurrent subject mutation"); §20.2 ("race a subject
mutation against delivery and prove the result is
linearizable").

**Mechanism:** the engine takes NO lock on the approval
subject (verified: no `FOR SHARE`/`FOR UPDATE` anywhere in
the delivery path; advisory locks serialize deliveries
against each other and timeout checks, never against
domain mutations). With a non-locking BindTo (plain
SELECTs — the natural implementation the SDK invites via
`ReadOnlyDB` + raw SQL passthrough, `sdk/signals.go:178`),
a domain mutation committing between BindTo's SELECT and
the accept INSERT is invisible (READ COMMITTED per-statement
snapshots): the delivery accepts shown-rev-N while current
is rev-N+1. No consume/apply-time revision recheck exists
(verified: zero revision references in flow consume paths)
— the stale approval is consumed AND applied silently.

**Impact:** silent approval of never-shown content for any
Miniapp whose BindTo doesn't lock; nothing requires,
checks, or documents the locking obligation (contract says
"lock-capable", never "must lock"). **Invalidates:** §20.2
PASS as stated (the race test proves "works WHEN BindTo
locks" — conditional proof presented as unconditional);
`signals.go:6` comment (facade-over-claim: presents
Miniapp discipline as engine mechanism). Upgrade to
Critical for any deployed non-locking BindTo Miniapp.

**Remediation direction:** smallest engine-side fix is a
SERIALIZABLE delivery tx (SSI aborts on the rw-conflict
with a concurrent mutation; map 40001→redelivery, which
then sees the new rev and stale-rejects+reshows); keep
BindTo locking as defense-in-depth; correct the comments;
add a non-locking-BindTo race leg proving abort-then-reshow.

### F-04 — MAJOR — B/C input-shape breaking changes undetectable (Dim 4)

**Location:** `admit/derived.go` (405 lines, zero schema
fields); `runtime/operator/contract.go` `ContractDiff`
(compares permission/KeyPrint/SourcePrint/Version/sites only).

**Normative:** v3 §14.2 (site → capability + schemas +
declaration fingerprint); §20.7 ("Breaking Job/Batch
**input**, step, effect binding, source, or cursor changes
are rejected unless Version/disposition rules are
satisfied").

**Mechanism:** no input/result/request/response schemas
exist anywhere in the derived contract, manifest, or diff.
A same-version breaking input-shape change passes
admission and `ContractDiff` silently; in-flight B/C work
then replays recorded marker bytes into new Go types
(`encoding/json` leniency: missing fields → zero values,
SILENT; only type mismatches error loudly). Version skew
holds (proven) but only triggers WHEN the version was
bumped — the platform cannot enforce the bump it cannot
detect. D is covered by its own rows (manifest-fp identity;
Go-body blindness is v3-tolerated per O1) — this gap is
B/C-input-specific.

**Impact:** silent reinterpretation of in-flight work after
undeclared breaking deploys. **Invalidates:** §20.7 B/C
"never reinterpret" parenthetical as stated (true for
bumped versions, false for undetected ones); the plan's
"PARTIAL vs §14.2" was never closed yet acc claims §20.7
PASS without residual.

**Remediation direction:** capture reflect-based input/result
shape fingerprints at bind time into the deployed contract;
compare on worker resolve (skew → hold like versions);
register the interim gap in R-ACC.

### F-05 — MAJOR — Migration ownership unimplemented + false precedent claims (Dim 7/4)

**Location:** zero `.sql` files under `miniapps/`;
`MigrateTestDB` wired into reference-host main paths
(`miniapps/mom-n-pop/host/main.go:92`,
`host/jobs.go:130,134`); `runtime/execa/schema.go:4-9`
(comment claims); `ap1-acc-v1.log` §22 text.

**Normative:** v3 §24.6 (migration/bootstrap belongs to
release/runtime tooling).

**Mechanism:** no versioned release migration path exists
for any `miniapp_*` table (no versions, checksums, downs;
`MigrateTestDB` is idempotent DDL apply). Three false
claims: (1) acc §22 "mom ships release migrations as the
precedent" — mom ships `MigrateTestDB` calls + an honest
demo comment, zero `.sql` files; (2) `schema.go:7` "drift
detected by checksum in AP1-A-03" — no checksum test
exists (verified: "checksum" appears only in that
comment; `Schema()` has zero callers); (3) implied AP1-A-03
coverage — `ap1-moma-v1.log` never mentions checksum/
release/versioned migrations. The gap is half-disclosed
("generic prod migrator = release track") but absent from
R-ACC1–10.

**Impact:** Miniapp DBs cannot evolve schemas safely
(shipped-file edits like the 000002 ALTERs have no upgrade
semantics for existing DBs); acceptance misstates the
precedent. **Remediation direction:** versioned release
migrator + `Schema()`-checksum drift gate + correct the
three claims + register the residual.

### Minor findings (verified, non-load-bearing)

- **M-01** `runtime/fx/fx_test.go:509`: no-read gate walks
  `fx/` only; ADR-0021 claims "any decide path". Holds
  repo-wide today (verified by grep: zero non-test readers
  outside `authorize.go`) — widen the gate or narrow the ADR.
- **M-02** `runtime/execb/steps.go:90,106` +
  `taskverbs.go:239-243,309-313`: benign races (marker
  committed between read and INSERT/claim) surface as
  23505 errors and false "store corruption?" alarms. Each
  self-heals via redelivery (marker-first short-circuit;
  can fire at most once per step — verified by protocol
  analysis). Should re-read the marker before alarming.
  Related inconsistency: `wait.go` swallows `CompleteStep`
  errors while `loadVerb`/`txVerb` propagate them (both
  converge; `wait.go` is quieter and more correct —
  marker-first makes Complete best-effort).
- **M-03** `runtime/fx/fx.go:476-482`: `nextAttemptSeq`
  journal-read error → seq 1, colliding with an existing
  row → `ON CONFLICT DO NOTHING` + re-read attributes a
  STALE version in evidence (grant check itself was fresh;
  audit fidelity only).
- **M-04** `runtime/fx/fx.go:392-394`: `LIKE
  '%provider_calls=0%'` hardcodes the `noSendMarker`
  literal — drift risk if the const changes (no shared
  reference, no pinning test).
- **M-05** `runtime/fx/limits.go:71-106,149-200`: fixed
  windows admit a bounded 2× boundary burst (inherent,
  undocumented — state it or tighten); `miniapp_fx_conc.active`
  is write-only (decisions use `count(*)`; verified zero
  readers) — dead column risks future misuse.
- **M-06** `miniapp_job_intake.status`: never updated
  (verified zero writers) — dead column; DDL comment
  ("worker claims and transitions it") and
  `execb.go:451` ("worker's claim half") describe a
  nonexistent mechanism. Convergence actually holds via
  records + River-unique (verified) — correct the comments.
- **M-07** `runtime/execb/execb.go:408`: "guard test pins
  the coupling" (JobSnooze ≫ lease) — no such test exists
  (verified by grep). Values hold today (30s ≫ 5s); pin it.
- **M-08** `runtime/execb/migrations/000002_delivery.sql`:
  approval-bindings comment claims "never updated" + "re-park
  re-binds"; code is first-wins (`wait.go` ON CONFLICT DO
  NOTHING) + reshow-UPDATEs (`deliver.go:225`). Semantics
  sound (verified convergent); comment doubly wrong.
- **M-09** `runtime/ingress/ingress.go:68-74`: oversized/
  multi-value bodies silently truncated (LimitReader +
  single Decode, no trailing-data check) instead of
  rejected. Read volume is capped (no DoS) — strictness gap.
- **M-10** `runtime/ingress/ingress.go:77`: raw `err.Error()`
  to HTTP clients (unsanitized PG/business text incl. `Key
  (...)=...` DETAILs). No demonstrated secret leak (not
  claimed as one); harden + extend canaries. Related:
  "canary legs" (plural) claimed; exactly ONE canary test
  exists (`op_test.go:170-196`, Explain only).
- **M-11** Tracker/evidence desync: `todo.md:305` AP1-D box
  UNCHECKED while its own text claims D-01..D-04 DONE and
  acc declares AP1 COMPLETE; `todo.md:230-231` AP1-B text
  ("confirmation awaits C proofs") stale vs line 321
  (SG-1 FULLY CLOSED). The canonical tracker does not
  reflect the readiness declaration.
- **M-12** "v3-doc diffs: zero" unverifiable: `plans/api/`
  has no git history on any branch (verified `git log
  --all` empty; absent from `main`). Content reviewed
  as-is; restate the claim honestly.
- **M-13** `runtime/go.mod` comment ("Main module for
  flowtranslate ONLY") stale: runtime also imports
  `admit` (+ transitive `secrets`/`secretspan`/`spec`).
  All are leaf packages (verified no server/store
  imports) — comment-only fix.
- **M-14** Nested suites (`runtime:test(:db)`, `sdk:test`,
  `mompop:host:test`) absent from `ci.yml` and the
  `ci-parity.sh` gate despite the explicit instruction
  (`plans/api/prompt2:224-228,236`). Taskfile side done;
  CI side missing. Compounded by repo-wide Actions
  UNPROVEN (pre-existing, out of AP1 scope — noted).
- **M-15** `execb.Host.flowVersions`/`definedFlows`: plain
  maps, no mutex; safety is lifecycle-based (bind →
  freeze → serve) and undocumented. A runtime bind races
  fatally (Go map panic). Document startup-only or guard.
- **M-16** `runtime/fx/fx.go:306`: `runAttemptLoop`
  `retryable` return is always false and the caller
  ignores it — dead signature element.
- **M-17** `runtime/execb/sweep.go:137-185`: single-tick
  fail-fast couples the three wake sources (an expiries
  error starves timer/stuck backstops until next tick;
  partial ticks delay the rest). Safe (idempotent) but
  fragile; sweep sources independently.
- **M-18** `server/v3loop_test.go:190-240`: drift gate is
  one-directional (sdk→vendor; vendor extras escape).
  Check both directions.

## 4. Requirement completeness matrix (v3 §§0–27, sampled per budget note)

Scale: PASS (verified) / FAIL (defect) / NOT VERIFIED
(sampled out or env-limited) / N-A. Sampling: full reads
for §§3,4,7,8,10,11,14,16,20,24 + cited-test verification;
structural skim + targeted greps elsewhere.

| v3 area | Verdict | Location / proof status |
|---|---|---|
| §0 design rules (17 decisions) | PASS (sampled) | Identity/canonical rules in `runtime/internal/ids` + goldens (suite green); rules 13–17 hold structurally. |
| §1 goals/non-goals | PASS | No queue/pool/scheduler API in sdk (verified surface); non-goals hold. |
| §2 classes/forms | PASS | 5 forms × sealed contexts in sdk; B≠D (no Wait/Sleep in Task/Item — verified `task.go`). |
| §3 registration/admission | PASS | admit 12-rule subset + 15 fixtures green; translator closed allowlist + 33 rejects (executed). |
| §4 identity model | PASS (1 residual) | H() domain-framed + goldens green; no-NFC residual accepted (presentation-layer, correctly scoped). |
| §5 contexts/determinism | PASS (sampled) | LoadReader.Now/NewID recorded (verified `taskverbs.go`); Read inside tx (OQ-5). |
| §6 verbs/sites | PASS (sampled) | SiteFor canonicalization tested; Tx+marker atomic (B) / split-commit (D, labeled). |
| §7 B/C re-entry | PASS | SG-1 markers + kill-between-pairs green; marker-PK backstop verified sound. |
| §8 Flow replay | PASS-WITH-AMENDMENT | Straight-line subset (authorized ADR-0019); replay cursors + divergence fail-closed verified in structure + kill tests. Full function-replay (branching) NOT implemented — amended out, valid. |
| §9 Start/Deliver | PASS | Same-tx intake+enqueue+attribution (`start.go`); delivery atomic in caller tx. |
| §10 signals/approvals | FAIL | F-03 (no engine-side subject serialization); matrix + reshow + one-shot/expiry verified sound otherwise. |
| §11 capabilities/providers | FAIL | F-02 (keyless adopt-rerun); limiter/retention/Uses/kind enforcement otherwise verified. |
| §12 Batch/source/cursor | PASS (sampled) | RunBatch/CursorStore authority preserved (no second store — verified imports); tenant-bound resolution tested. |
| §13 triggers/ingress | PASS (sampled) | Webhook static-tenant + HMAC + constant-time bearer verified; schedule path NOT VERIFIED (OQ-4). |
| §14 compat/versioning | FAIL | F-04 (B/C input schemas absent); KeyPrint/SourcePrint/permission/site/version diffs verified present; D manifest-fp pins verified. |
| §15 operators | PASS (sampled) | 7 actions over same authorities; shapes-only outputs; attested Resolve/Cancel; CLI trust-root coherent (DSN possession). |
| §16 authorization | FAIL | F-01 (no tenant in grant plane). B1 tx-linearization itself verified sound vs §16.3's explicit allowance. |
| §17 Class A bound/db-only | PASS (sampled) | R12 profile + tx bound enforced (`setupTaskTx`); Uses empty for A tested; ambiguous-commit reconcile verified in code. |
| §18 enforcement limits | PASS | Static/runtime split honest; no sandbox claim (NONCLAIMS + acc text verified). |
| §19 errors/outcomes | PASS (sampled) | Taxonomy mapped (Held/Failed/Business/transient); UNKNOWN→reconcile-or-hold verified in fx. |
| §20 conformance | FAIL | See §5 below: §20.2/§20.7(B/C-input)/§20.9(authz)/§20.12(per-tenant) overstated; rest sampled-PASS. |
| §21 maximal-engine test | PASS (sampled) | T-210 responsibility map credible; spot-verified no K6/K7/lease/queue surface in sdk. |
| §22 out-of-API | FAIL | F-05 (migrations unowned in practice); all other exclusions verified (no pool/lease/cursor/cred surfaces). |
| §23 tradeoffs | PASS | A-db-only, Load-snapshot, B/C≠D, Unknown-engine/operator, no-sandbox all verified as implemented. |
| §24 frozen/gates | PASS (1 gap) | SG-1/OD-1/OD-2 gated by delegated ADRs (valid); no new primitive/T1 expansion (zero diffs); no second authority (verified inventory). Gap charged to F-05 (§24.6). |
| §25 dependency order | PASS | Order followed (B1→B/C→D→OP→ACC per evidence chain). |
| §26 rules 1–22 | PARTIAL | Rules 1–20,22 as §20 above; rule 21 PARTIAL-as-stated (RLS deferred, R-ACC3 — but R-ACC3 understates: omits F-01/F-05). |
| §27 approval boundary | N-A (process) | Delegations recorded without fabricated signatures (verified wording in ADRs/prompt2). |

## 5. §20 acceptance audit (row → cited proof → independent status)

- **§20.1** PASS (sampled): convergence/conflict tests exist
  and were executed green within `runtime:test:db`; EffectID
  stability + fencing legs credible. Full row-by-row
  assertion audit NOT VERIFIED (sampled 3 of 8 sub-rows).
- **§20.2** FAIL (overstated): matrix legs + crash-Deliver
  credible (executed green); the LINEARIZABILITY race
  (`TestSignalRace202`) proves the conditional property
  only (test binder locks; engine doesn't) — F-03.
- **§20.3** PASS: every-pair kills with state barriers
  (verified `kill_test.go` design: PARKED + provider-hits +
  journal/marker polls, no sleep-barriers) executed green;
  oversize leg cited + bound verified in code.
- **§20.4** PASS-WITH-INTERPRETATION: 7 flow kills executed
  green; `TestFKillAmbiguousEffect` re-calls with same ID
  (documented "coordinated sense" reading of "no blind
  resend" — accepted for honoring providers; keyless
  providers FAIL it — F-02).
- **§20.5** PASS-WITH-VACATION: 4.5 rows via translator
  rejects (33 executed) + backdoor divergence fixtures;
  branch-change vacation textually valid (§20.5 names
  "branch/site order/verb/schema" — 3 of 4 proven).
- **§20.6** PASS (sampled): matrix executed green; cursor
  authority preserved; source_fingerprint CLI proof cited
  (not re-executed — accepted on battery green).
- **§20.7** PARTIAL: disjunction "drains, migrates, or
  holds" textually satisfied by hold (verified v3 text);
  D pins/routing/missing-handler verified in code+tests.
  FAILING SUB-ROW: B/C breaking-INPUT detection — F-04.
- **§20.8** PARTIAL: allowlist/kind/custody/limits/retention/
  revocation legs verified or executed green. FAILING
  SUB-ROW: keyless safety — F-02.
- **§20.9** PARTIAL: 8 of 9 ingresses sampled-pass (HTTP/
  schedule-bind/webhook-static/Start-inherit/signal-xref/
  operator-ref/batch-source/replay-row). FAILING: the
  authorization plane is tenant-blind — F-01 (no cited
  test covers it; `TestACC2011TrustedTenant` bakes in
  the vulnerable behavior).
- **§20.10** PASS (sampled): serialization + release +
  crash + no-lock-parked legs executed green (incl.
  `pg_locks` verification); external-effect exclusion
  structural (verified fx uses HTTP/K6, no agglock).
- **§20.11** PASS (sampled): capability separation +
  translator closed list + R12 + ambiguous legs executed
  green; `Uses` empty for A tested.
- **§20.12** PARTIAL: single-tenant revocation mechanics
  (RevokeWins/AuthorizeWins/LiveRace/Converge) executed
  green; protocol sound vs §16.3. FAILING AS PER-TENANT
  PROPERTY: grant rows global — F-01.
- **§20.13** PASS (sampled): static rejects (33 executed)
  + runtime Uses + SiteFor + Now/NewID replay legs green.

Citation-drift verdict: no fabricated citations found;
drift takes the form of CONDITIONAL proofs cited as
UNCONDITIONAL (§20.2, §20.9-authz) and SILENTLY NARROWER
scope (§20.7-input, §20.8-keyless).

## 6. Decision/ADR audit

- **ADR-0021 (B1, D6):** VALID design, faithfully
  implemented (`authorize.go` matches the decided
  protocol; no-read gate holds; TTL residual honest).
  Sound vs §16.3's explicit in-flight allowance. Scope
  note: linearizes GLOBALLY (F-01 intersects — the ADR
  never mentions tenants; TxPolicy substitution clause
  cannot fix what the reference gets wrong).
- **ADR-0018 (SG-1, D2):** VALID and well-evidenced
  (interface citations check out: K6 no-tx-join verified
  true by design review). Implementation faithful
  (marker-first + PK backstop STRONGER than the ADR's
  telling). M-02 noise + M-06/M-08 comment staleness
  do not undermine it. Alternatives honestly rejected.
- **ADR-0019 (OD-1, D3):** VALID amendment instrument.
  t1/durable forward-only characterization verified
  plausible (citations specific; engine untouched per
  zero-diff). Straight-line subset + definition-order
  comparison basis is coherent; translator default-deny
  + manifest-fp binding verified in code. Vacation
  narrow and textually grounded. P-3 caveat properly
  gated (race proof deferred to D-03 — which then
  proved the CONDITIONAL version; F-03 intersects).
- **ADR-0020 (OD-2, D4):** VALID R2 reading (three
  reasons genuinely persuasive; R1 recorded as
  rejected). Intent-vs-letter accounting EXACT and
  honored (labeling audit in `ap1-dtx` + my independent
  grep: zero D-Tx atomicity overclaims). Recovery
  protocol (marker-first + still-expected pointer)
  verified in `prepareStep`/`currentRecorded`; kill
  battery executed green. Bounded-skew residual honest.
- **D1/D5 (`ap1-d1d5-v1.md`, 63 lines):** tx-bound
  values + P-1 explicit-version rule — read; reasonable,
  narrowly scoped; no independent verification beyond
  policy-suite green. Accept as recorded.
- **Delegation validity:** `plans/api/prompt2` items D1–D6
  + deviation dispositions are explicit owner text
  (verified); ADRs record "delegated, no signature
  fabricated" honestly. The delegation AUTHORIZES the
  amendments; it does not make F-01/F-02/F-04/F-05
  disappear (those are implementation defects, not
  delegated judgments).

## 7. Residual challenge register

| ID | Stated scope | Challenge verdict |
|---|---|---|
| R-ACC1 B/C drain/migrate | Hold satisfies the letter; drain/migrate future. | ACCEPTED as letter-valid (verified disjunction). Challenge: held work rots with no sweeper (OQ-1); register should name the accumulation bound. |
| R-ACC2 deployment-stricter bounds | No profile knob; declared==effective. | ACCEPTED (honest; enforcement of declared verified). |
| R-ACC3 RLS/database roles | Trustee model: pool role + filtering + trusted arrival. | UNDERSTATED — must also disclose F-01 (grants unfilterable by construction) and that "pool role" names no least-privilege role (OQ-3). The filtering claim is otherwise verified per-table except grants. |
| R-ACC4 MCP/server operator serving | CLI+Taskfile is the AP1 interface. | ACCEPTED (CLI trust-root verified coherent). |
| R-ACC5 every-pair kill coverage | Boundary kinds covered (B 2/2, C 4 points). | ACCEPTED (barrier design verified state-based; literal all-pairs fairly characterized as mechanical). |
| R-ACC6 dynamic-site caller contract | Batch-only; flows literal-only. | ACCEPTED (translator enforces literal-only — verified rejects). |
| R-ACC7 classify/declaration trust | Adapter-owned, engine enforces declared semantics. | ACCEPTED (matches v3 O5; NONCLAIMS #10 consistent). |
| R-ACC8 evidence sufficiency human-judged | Gate is non-empty + attested + audited. | ACCEPTED (resolve path verified: enum + kernel transition + audit). |
| R-ACC9 branch vacation | Straight-line subset. | ACCEPTED (valid amendment, narrow, textually grounded). |
| R-ACC10 owner-terminal legs | T1 live + Neon NOT RUN by design. | ACCEPTED (out of agent scope; must gate production, not this review). |
| Slice: TTL/lease revocation | UNPROVEN, narrowing only. | ACCEPTED (ADR-0021 honest; gate tests single-mechanism). |
| Slice: provisional numerics | K7/lease/snooze values flagged. | ACCEPTED (M-07: one coupling unpinned — minor). |
| Slice: KEYLESS-RESIDUAL | Slice-log only; "no §20 row requires it". | REJECTED as registered — F-02: must enter R-ACC with Critical severity; the §20-only framing ignores normative §11. |
| Slice: no-NFC | Presentation-layer. | ACCEPTED (correctly scoped). |
| Slice: per-delivery agglock scope | Never claimed whole-execution. | ACCEPTED (matches §20.10 letter). |
| Slice: multi-Start lock ordering | Deadlock fails loud. | ACCEPTED (no deadlock path found in review scope). |
| MISSING from register | — | F-01 (grant tenancy), F-03 (BindTo condition), F-04 (input schemas), F-05 (migrations), M-14 (CI). The acc parenthetical "(provisional numerics, lease pacing, per-delivery scope, no auto-migration, provider-seq ordering)" matches NONE of the actual slice residuals verbatim — stale list. |

## 8. Architecture/module-boundary audit

**Authority inventory (all verified in code):** scheduler
River only (sweep is a River-scheduled backstop inserting
unique resumes — never executes turns); fence/ownership K6;
effect lifecycle K5–K8/minirun; idempotency K8; receipts
kernel; cursors RunBatch/CursorStore (C driver imports only,
no second store); D engine t1/durable (+ translator maps
declared sites 1:1 to Definition steps — verified
`DefinitionFor`/`runResolvedStep`; no parallel workflow
engine); provider limiter = policy enforcement over
userland tables (no frozen owner exists — honest
classification); signals/delivery = facade validation +
T1 signal store (decision record vs mechanics separated);
operator recovery = same authorities (DoResolve/ResumeArgs/
AdoptVersion paths shared, verified). Start/Deliver ride
caller-tx atomic composition (`InsertTx`/`InsertSignalTx`
precedents). No authority hidden behind adapters (import
graph audited: runtime→{kernel/*, t1/{durable,river},
admit, flowtranslate, sdk, secrets, secretspan, spec} —
all leaves, zero server/store/control-plane imports).

**`miniapp_*` table classification:** identity
(intake PK, exec_refs, delivery_identities — all
convergence linearization points, verified); pins
(callee_version/def_fp, approval_bindings, adoptions
trail — routing truth is intake-only, verified);
markers (step_markers result records, wait_expiries
sweep index); audit/evidence (attribution, attempt_authz
— write-only on decide paths, verified); policy state
(grants reference, fx_rate/conc/slots). All consistent
with SG-1/OD-1/OD-2 classifications EXCEPT grants
tenancy (F-01).

**Module audit:** sdk stdlib-only (go.mod has zero
requires — structural proof) + never imports runtime
(verified); runtime→sdk one-way ✓; ids in
`runtime/internal/ids` with zero external consumers
(verified); nested mom-host module tested via
`mompop:host:test` ✓; offline builds re-proven (sdk +
mom main, empty cache + GOPROXY=off) ✓; vendor sync
via recursive drift gate (green) ✓; replaces all
relative ✓ (old estimator's absolute replace is
pre-existing, out of AP1 scope). Gaps: M-13 (stale
comment), M-14 (CI), M-18 (one-directional drift).

## 9. Open questions (not findings — no reproducible defect)

- **OQ-1:** B/C version-held work snoozes forever with no
  drain/migrate/sweeper. Leecher-row accumulation bound?
  (R-ACC1 names the future; no interim bound stated.)
- **OQ-2:** AdoptVersion vs in-flight turn: frontier proofs
  can go stale mid-adoption; safety then rests solely on
  the replay-divergence net (sampled sound; full proof
  not re-derived here).
- **OQ-3:** Production Miniapp DB role model: R-ACC3's
  "pool role" names no least-privilege role; tests run
  as superuser. What role do runtime pools use in prod?
- **OQ-4:** Schedule-trigger tenant/occurrence binding
  (code not read; webhook path verified, schedule path
  sampled only via cited tests).
- **OQ-5:** Load provider-Reads hold a PG tx during
  network I/O with `context.Background()` (verified
  `taskverbs.go:75`); fence loss can't abort the read
  (harmless per side-effect-free contract, wasteful);
  transport timeouts not audited here.
- **OQ-6:** Sampling gaps (Dims 4–6): §20.1 full 8-row
  assertion audit; B1 live-race leg internals; C source
  driver internals; OP redrive/cancel leg internals;
  T-210 item-by-item; §20.6 CLI proof re-execution.
  Nothing sampled suggested further defects, but these
  were not independently re-derived.

## 10. Commands run (all read-only; disposable Docker PG only)

Baseline: `git branch --show-current` (vision-v2.2),
`git rev-parse --short HEAD` (b978ead), `git status
--short` (286 entries), `git status kernel/ t1/` (clean),
`git log --all -- plans/api/` (empty — M-12),
`git show main:plans/api/...` (absent — M-12).

Independently executed (all green):
`task runtime:test:db` (acc/execa/execb/fx/ingress/ids/
operator incl. -race kill batteries; execb 155.9s);
`task sdk:test`; `task policy:check` (+ `policy/cmd/check`
gate); `task mompop:host:test`; `task t1:test`;
`task kernel:test` (kerneltest 146.4s);
`go test ./flowtranslate/ ./admit/ -count=1`;
`task dev:test:focused PKGS='./server/' -- --run
'Drift|drift|Vendor'` (2/2);
`./scripts/release/ci-parity.sh` (PASS — but covers
none of the nested suites, M-14).
Offline: `GOMODCACHE=<empty> GOPROXY=off go build/vet
./...` in `sdk/` ✓; same + `go test -mod=mod ./...`
in `miniapps/mom-n-pop` ✓.
No Neon/production/shared DB touched (no credentials
used; `TEST_*_DATABASE_URL` set only by the Docker
helpers for their child processes). No files modified
except this report (verified composer discipline;
`git status` re-check recommended by owner, not run
to avoid any accidental state question — report file
itself is the only intended addition).

Skips: none silent — the only `t.Skip` sites are
DSN-unset honest skips; DSNs were set in every run
above. No `t.Parallel` in runtime tests (shared-DB
serial discipline holds).

## 11. Recommended dispositions

Unblock acceptance (all required for a COMPLETE verdict):
1. Tenant-scope the grant plane (F-01) + per-tenant
   grant/revoke tests + correct `TestACC2011TrustedTenant`
   + amend ADR-0021's scope note. (Alternative: formally
   adopt DB-per-tenant — state it, rescope V2P3-04,
   enforce in provisioning; heavier.)
2. Keyless adopt discipline (F-02): refuse re-call for
   `NoProviderIdempotency` without definitive NotApplied
   or reconcile evidence; add the keyless kill leg;
   register in R-ACC as closed-or-accepted.
3. Engine-side delivery serialization (F-03): SERIALIZABLE
   delivery tx + 40001→redelivery; correct `signals.go`
   comments; add non-locking-BindTo race leg.
4. Bind-time input/result shape fingerprints + skew-hold
   (F-04); register interim gap until shipped.
5. Versioned release migrator + `Schema()`-checksum drift
   gate (F-05); correct the three false claims; register
   until shipped.
6. Re-run the affected batteries + this review's
   dimensions 2–4 over the fixes (narrow re-review, not
   a full second cycle).

Accepted as-is (no action): R-ACC1/2/4–10 as challenged
above (R-ACC3 needs the F-01/F-05 amendment); slice
residuals except KEYLESS; the §8/§20.5/OD-2 dispositions;
module deviations (already correct).

Minor batch (one hygiene pass, no re-review needed):
M-01–M-18 except M-11 (tracker sync — do immediately,
it costs nothing and the canonical tracker currently
contradicts the readiness claim).

What CAN be claimed today: frozen boundaries intact;
single authorities throughout; B/C/D crash recovery
for honoring providers*; straight-line Flow replay with
fail-closed divergence; conditional approval-race
linearization (locking BindTo only); single-tenant
revocation mechanics; shapes-only operator surfaces;
offline-capable modules. (*Keyless excluded per F-02;
multi-tenant authorization excluded per F-01.)

**End of report. No approval given; no fixes implemented;
no further action taken. Owner decides dispositions.**

