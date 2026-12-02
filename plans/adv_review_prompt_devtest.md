# Adversarial Review — W1 Spine Implementation (P6) — Report v1

**Brief:** `plans/prompt_devtest.md`. Scope: W1 only (v4, WU-1/2/4/5, W0 have
their own reports). Read-only; no fixes implemented.
**Path note:** the brief names `plans/w1-adversarial-review-report-v1.md`;
the user's direct instruction named this file instead. User path wins.

## 1. Baseline and exact scope reviewed

- HEAD `8df9d32`, branch `main`. Final state: 99 status entries; tracked
  diff 43 files (+445/−969). Untracked W1 additions: `envelope/` (7 files),
  `orch/` (19 files), `store/migrations/000036–000043` (up/down ×8),
  `scripts/w1/` ×4 + `scripts/w1_test.go`, `Taskfile.w1.yml`,
  `fly/w1spine_test.go`, three W1 plan docs, `plans/devtest.log`,
  `plans/w1/evidence/` (19 files).
- **Mid-review tree growth (process incident, see §7):** the tracked diff
  grew 41→43 files during this review (epoch-verified). Late additions:
  `cmd/studio/migrate.go` (+`--db-name`/target resolution) and
  `docs/taskfile.md` (+4 doc lines), saved ~8 min after the brief was cut;
  the brief's scope list omits them. Reviewed below as adjacent scope.
  A peer `go test` DB re-run also started mid-review (PID 207745, dSNs
  untouched by me); its results are not in-tree and not used here.
- All findings below were verified against the final (43-file) state;
  the six post-brief files were re-read after the growth was detected.
  No further drift at report time.

## 2. Findings

### W1-P1 (P1) — `hold-renew.sh` certifies renewal on failed cycles

- **Files:** `scripts/w1/hold-renew.sh` (verified computation); contributing:
  `scripts/w1_test.go:96-177` (stub never 409s; no stuck-renew case).
- **Violated invariant:** G15 renewal verification — exit 0 iff the hold was
  actually re-created with non-backwards expiry.
- **Scenario:** DELETE fails remotely (HTTP 500, or 200-ignored) with the
  hold intact → POST 409s (already exists) → read-after shows the OLD hold
  → `after >= before` tie passes → `verified_renewed: true`, exit 0. The
  script's own evidence records `post_status: 409`, but nothing gates on it
  (nor on delete status). The orchestrator/scheduler then believes a fresh
  30-minute hold exists while the old one expires underneath it.
- **Root cause:** the shell re-implements `RenewCycle` instead of calling it,
  and dropped its two load-bearing checks: Go tolerates delete failure only
  after a gone-confirming re-read, and fails create errors outright; the
  script ignores both HTTP statuses. The "ties pass" rule (correct for
  second-precision delete+recreate) becomes a false-positive rule on no-op
  cycles. The stub masks it twice over: stub POST always 201s (never 409s,
  contradicting the proven live behavior), and no test runs renew against a
  stuck hold.
- **Reproduction:** DB-free. In a scratch copy, extend the stub so POST
  returns 409 when state exists; run renew with `STUB_STUCK_HOLD=1` →
  current script exits 0 (must exit 1). Not executed here (would modify
  test files); logic-verified by reading the `verified` expression.
- **Required invariant + test:** verified-renewed requires POST ∈ {201}
  AND DELETE ∈ {204, 404-absent} AND read-after present AND
  after ≥ before; faithful stub (409-on-existing) + stuck-renew case
  asserting exit 1. No live G15 run satisfies the procedure until this
  lands (prior live renews were true positives — del 204 + post 201 +
  advanced — so recorded evidence stands).

### W1-P2 (P2) — `orch_leases` lacks DELETE: `Release()` broken as `studio_app`

- **Files:** `store/migrations/000038_orch_leases.up.sql` (grant line);
  `orch/leases.go:74-80`.
- **Violated invariant:** grant minimality must still cover every API path;
  documented APIs must work under production grants.
- **Scenario:** any caller of `orch.Release` under the app role gets
  `permission denied for table orch_leases`. Blast radius today is zero
  (no production callers), but the API is documented, tested, and will be
  wired — silently broken on arrival.
- **Root cause:** grant line grants SELECT/INSERT/UPDATE only; every other
  orch table's grants were matched to its API except this one. Masked
  because DB tests run as the owner role, which bypasses grants.
- **Reproduction:** DB-gated (needs Neon): run any `Release` call as
  `studio_app`. Unavailable here; verified by grant/API cross-check
  (all 8 tables audited; this is the sole mismatch).
- **Required invariant + test:** every orch API verbecutable as `studio_app`;
  add `GRANT DELETE` via a NEW migration (000036–043 already applied in run
  DBs; never edit them) + a least-privilege test executing each verb as the
  app role (or a grant-audit test mapping verbs→grants).

### W1-P3a (P3) — Envelope decode: no duplicate-key detection, no size bound

- **Files:** `envelope/envelope.go:56-68` (+ all five validators by use).
- **Issue:** unlike the house standard (`spec/v4validate.go` token walk),
  duplicate JSON keys resolve last-wins silently; decode input has no
  documented size cap. Frozen drafts don't require either; no producers or
  callers exist yet, so blast radius is zero — but approval commands are the
  highest-stakes envelope and the gap should close before the first caller.
- **Required:** dup-key walk + documented max decode size at first caller;
  refusal tests mirroring the v4 suite.

### W1-P3b (P3) — Latent `global` namespace collision (identity + journal)

- **Files:** `orch/identity.go:12` (`EmptyScopeNamespace`), `orch/lifecycle.go:29`.
- **Issue:** a tenant literally named `global` (nothing forbids it — no
  tenant registry/format found) collides with empty-scope `StudioID`s and
  would read control-plane `JournalRecorder` rows (sprite names, all tenants)
  as its own via `ListSince`. No readers exist today.
- **Required:** reserve `global` as a tenant ID (or use a non-colliding
  marker) before any journal/identity reader lands; negative test.

### W1-P3c (P3) — Reaper retention vs G2 exactly-once is undocumented; purge-all pinned

- **Files:** `orch/reaper.go`, `orch/store_test.go:446-482`.
- **Issue:** (1) purging dedup/outbox keys bounds "same key → single effect"
  to an unstated retention window (a post-purge redelivery re-executes);
  no minimum retention vs redelivery horizon is documented. (2) Negative
  `olderThan` (purge everything terminal) is pinned as intended test
  behavior — a production caller bug of that shape would destroy fresh
  terminal evidence.
- **Required:** documented retention ≥ max redelivery horizon + claim TTL;
  refuse non-positive `olderThan` in purge paths (adjust test to seed
  genuinely old rows).

### W1-P3d (P3) — Bridge states lack a transition matrix

- **Files:** `orch/bridge.go:55-65`; migration `000043` (state CHECK only).
- **Issue:** `retired` is documented terminal but `SetState` permits any
  transition incl. retired→ready resurrection. No callers yet.
- **Required:** allowed-edges enforcement (Go + test); terminal states terminal.

### W1-P3e (P3) — Generator DB guard is direct-import-only, claims "through nothing"

- **Files:** `store/provision_guard_test.go:TestNoGeneratorDBImport`.
- **Issue:** current tree is genuinely clean (verified: generate→tools is
  `RedactSecretSpans` only; no package-level pools; no dbenv/pgx in
  generate*/gateway/schemaeval), but the guard can't catch a future
  transitive call or a `dbenv` import. Stated invariant exceeds enforcement.
- **Required:** add the `dbenv` needle + scope note, or graduate to a
  symbol-level check.

### W1-P3f (P3) — Checkpoint mutex comment overclaims cross-instance safety

- **Files:** `fly/sprites.go` (`chkMu` + `CreateCheckpoint` comment).
- **Issue:** fix is correct in-process (verified: single-key, no nesting,
  race-tested); comment claims concurrent creators "cannot misattribute"
  without the in-process qualifier — two instances racing the same sprite
  still can. Single-server deployment makes this latent.
- **Required:** qualify the comment; fence cross-instance checkpointing
  before multi-instance use.

## 3. Verified sound (adversarial pass, no finding)

- **Envelope COMPLETIONs:** all 30 comment flags + header list checked
  against `plans/w0/contracts.md`, I-S6 (`scope-policy-envelope.md:45`),
  and roadmap8 §10.1 (24 states, exact match). I-S6 units/digests are frozen
  content (flag is over-cautious, safe direction). Key-name inventions
  (bundle keys, slack proofs) and open vocabularies are flagged for
  architect confirmation with no producers to break. UTC-only timestamps and
  binding-exclusivity are fail-closed strictness (recommend COMPLETION tags
  for precision). No approved content altered. Goldens + 40-case refusal
  tables green; zero production importers (leaf holds).
- **Leases/fencing:** single-statement atomic acquire (exactly-one-winner
  under concurrency via WHERE-recheck), renew keeps epoch, ErrHeld mapping,
  Verify fail-closed, expiry-vs-epoch semantics per locking note; Release
  delete+recreate window analyzed safe (same-owner benign, cross-owner fenced).
- **Journal/outbox/dedup/unknown/budgets/revoke:** append-only + grants,
  claim exactness (SKIP LOCKED + expiry reclaim + attempts), first-wins,
  reconcile-once, atomic budget increments, revocation fail-closed —
  all correct by inspection; `make_interval(secs => $N)` + float64 conversions
  correct (the U-fix for the devtest pgx encode failures; pinned DB-free by
  `TestIntervalParamEncoding`).
- **Freeze design:** world-readable SELECT + tenant-scoped writes + CHECK
  constraints make the global row visible yet API-unwritable — the RLS trap
  this design could have fallen into is explicitly avoided. Legal.
- **MigrateOnce:** DSN-keyed memo correct (no same-DSN recreation exists —
  run DBs are process singletons, scratch DBs uniquely named, drops are
  cleanup-only); failures retry; race benign (migrate's own lock serializes);
  all 14 conversions are converge-to-latest (version-staging callers kept
  `migrateTo`; production verbs kept fresh `Migrate`).
- **G13 wiring:** single construction site (guard-enforced), test injection
  seam, nil-without-token documented; `JournalRecorder` 5s-bounded with loud
  logged failures; controller currently uninvoked (construction, not behavior
  — matches specified scope; noted, not graded).
- **Lifecycle authz:** single `doLocked` choke point for all six verbs —
  one-verb test proves it; malfunction→RefusalError fail-closed; decision
  shape/expiry/binding checks complete. In-memory replay map restart loss is
  pre-existing and documented (B2-01B).
- **Hold core (Go):** `RenewCycle` crash windows all resume correctly
  (delete-tolerant-only-if-gone, create-fail loud, ties-pass on verified
  delete+create); `ParseHoldState` fails closed on shape drift; margin logic
  table-tested. (The live path is the scripts, not this code — see P1.)
- **dev 30m default:** correctly scoped (DB-only), override intact,
  4-case matrix green; `./orch/...` added to DB packages (rotation-safe:
  list has an anti-rot test).
- **Secret hygiene:** sweep clean across new code/tests/scripts/evidence/
  migrations/plans; hold bodies carry names/timestamps only; evidence files
  0600 + redact-checked; `migrate --db-name` prints names, redacts DSNs.
- **R0/S1/v4/WU intact:** zero W1 diff in `r0/`, v4, WU, or secretspan files;
  manifest untouched. `plans/w0/` edits predate W1 (exit bookkeeping, out of
  scope, noted).
- **U1–U5 reconstruction:** no defining document exists in-tree; mapped from
  `devtest.log` failures to current fixes: interval casts (9 failing tests),
  dedup compare semantics, canary/timeout handling, MigrateOnce, 30m default.
  All mapped failures have corresponding current-tree remediations, verified
  by inspection (execution re-proof pending with the DB gate).

## 4. G15 live evidence review

Procedure runs reconstructed (all times UTC Dec 1): 409-on-reassert proven
(21:11:22 attach body + 21:11:26 renew `post_status 409`); 30m default proven
twice (20:55:24→21:25:24, 21:15:38→21:45:38); delete+recreate renew with true
advance (21:15:45: del 204 + post 201, +5s); delete→404-absent; 60s-hold
expiry→404-absent; idempotent detach labeled. Create/observe/renew/delete/
expiry legs all evidenced. Limitations: renew ran ~5s post-attach (near-expiry
timing unit-covered only); no live failure-injection (fake-covered);
post-expiry USE refusal unprovable without a hold consumer; early artifacts
use an older evidence shape (proof table should cite new-shape runs).
No live run hit the P1 false positive (all new-shape renews were genuine
advances) — it remains latent, not triggered.

## 5. Evidence classification

- **Inspection:** every new/changed W1 file line-read; SQL-vs-migration
  cross-check (all 8 tables: RLS/CHECK/grants/indexes/downs); loader-equivalent
  call-graph sweeps; evidence-timeline reconstruction; brief-vs-tree scope audit.
- **Executed (DB-free):** envelope (9 suites), orch logic+hold (20 tests),
  scripts/w1 (5 incl. stub E2E), fly spine (3), store guards (5 incl. 2 new),
  cmd/studio dev (3), full `go build` ×2 to `/tmp`, `go vet ./...`, `gofmt`,
  `-race` on envelope/orch/fly selections — all green.
- **Race-tested:** as above (selected suites).
- **Skipped:** all 14 orch DB tests + server/tools DB suites (no Neon path).
- **Not run:** owner DB re-run (in flight via peer PID 207745 at review time —
  untouched, results not in-tree); persistent-branch migration application.
- **Pre-existing failures (unchanged):** `TestNoProdDbenvImport` (identical
  signature); server-suite slowness follow-up (per brief, out of verdict).
- **Live verification:** G15 evidence files as analyzed above (third-party
  generated, independently reconstructed).

## 6. Verdict

**CHANGES REQUIRED.**

- W1-P1 blocks G15 acceptance: the live renewal procedure can certify failure.
  Fix the verified computation + faithful-stub regression test, then re-run
  the §7 procedure live.
- W1-P2 blocks orch rollout: `Release` cannot work under production grants.
  Add the DELETE grant via a new migration (000036–043 already live in run
  DBs; do not edit), plus least-privilege verb coverage.
- W1-P3a–f are individually non-blocking but must be dispositioned
  (fix/schedule/owner-accept with rationale) before W2 intake lands, since
  W2 is the first real caller of several latent paths.
- DB behavior across orch remains unverified pending the owner re-run
  (in flight, not usable here); its PASS is required before any
  production reliance, independent of this verdict.

## 7. Blocked work (precise)

1. G15 closure: P1 fix + live re-proof (procedure run, not stub-only).
2. Orch lease API rollout: P2 grant migration + app-role verb test.
3. All orch DB suites: owner Neon re-run PASS (14 tests + neighbors).
4. Persistent branch: application of 000036–043 (+ grant fix) via owner
   `task dev:migrate` (run-DB-only to date).
5. W2 intake: P3a–f dispositions; first real callers of envelope/orch APIs.
6. D6, landing zones, WU-3/RV, production generation/cutover: unchanged,
   still blocked per their own reports.
7. Process note: two files (`cmd/studio/migrate.go`, `docs/taskfile.md`,
   coherent `--db-name` follow-up, reviewed as adjacent scope) landed
  ~8 min after the review brief was cut while a peer DB run started;
  future reviews should re-snapshot scope at start and treat brief scope
  lists as advisory. No evidence of interference with reviewed content —
  all W1 files predate the brief and re-verified stable.
