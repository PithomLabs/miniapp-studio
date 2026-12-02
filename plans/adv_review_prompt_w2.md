# Independent Adversarial Review — W2 Box and Slack Intake

**Brief:** `plans/prompt_w2_review.md`. Read-only; no fixes implemented.
Baseline: HEAD `94f5577` (== D3 baseline; no checkout needed) + S0 tarball
(`/tmp/w2-s0-baseline-20261202.tar.gz`, SHA-256 verified
`3ccb1426…74a6a`) + 3 untracked inputs (byte-identical in tree and tarball).
Manifest replay: **90/90 pass** on final state (an 84/85 mid-review replay
showed only `latest-box.json` pointer churn; the peer refreshed the
manifest during review and the final replay is clean — the refresh itself
was verified additive, no code hash changed).
**Scope drift found:** (1) manifest grew 85→90 with review-input pins
(brief, plans, neon logs — scope-hygiene note, harmless); (2) brief says
box evidence "5 runs" but 8 `box-*.json` files exist (all reviewed; the
sequence not the count matters); (3) neon1 shows **15** FAIL lines, not
the reported 14 (reporting nit; fix record covers all 15). Tracked diff
stable at review end; no live writers touched code during this review
(all W2 code files predate the brief; only manifest/attribution
bookkeeping moved mid-review, verified content-neutral for code).

## Row verdicts (CLOSE/OPEN with evidence)

1. **R1/R2/R12 scheduler + cursors: CLOSE.** `intake/tick.go:89-160`
   implements the gate-2 tx exactly (SKIP LOCKED due-select → idempotent
   seed → `Acquire` → `Enqueue` → advance, one `InTenantTx`);
   `TestTickClaimsAtomicallyDB` proves one-winner/one-job/lease-match
   under concurrency; busy/backoff/empty legs tested; `interval>0`
   CHECK kills hot-loops; no second `next_poll_at` writer exists.
   Residuals: P3-1 (separator hygiene), Loop unwired (W6 scope, noted).
2. **R2 page bounds: CLOSE with correction + P2-1.** Entry count,
   declared-byte sum, per-file 5MB, and client timeouts enforced and
   tested; `/2.0` paths pinned. Correction: "crash replays at most one
   page" is false under gate-1 settlement — restart is from the
   beginning with per-page idempotent commits (re-downloaded, never
   re-committed); `page_checkpoint` is write-mostly (assembly watermark
   reads it; the worker never resumes from it). Recorded, not a defect.
3. **R4 bridge scope: CLOSE.** Exact-match allow-list + empty-deny +
   nil-surface refusal tested; no-credential property asserted on the
   wire (no `Authorization` sent); bridge serves requests only (no tick);
   outbox is the dispatch record. Box 401/403 → terminal ScopeError,
   never retried or bypassed.
4. **R5/R13 snapshots + retention: CLOSE.** Golden digest + order-
   determinism + tamper refusal; 7-field mutation table (Name/Size/Media/
   Conn/Folder unmutated — extend, observation); `entries_hash`
   independently recomputed; junction FKs both ways; pin predicate +
   positive/negative test; idempotent refreeze. (Sweeper itself is W6;
   predicate + test exist now.)
5. **R6 delivery: CLOSE.** HMAC ref (scope/expiry/128-bit nonce, ≥32B
   key both sides), dedup burn in-tx (rollback unburns), digest binding,
   oversize cap with typed refusal, generator-side verify +
   substitution/mismatch refusals tested, spent-vs-garbage uniform 401
   tested at the HTTP layer.
6. **R7 secrets: CLOSE + P3-3.** Poll/deliver canary audit with positive
   controls; error sanitizer (kind-only) with canary-named-field tests;
   human exemption bounded to clarification text (which carries fewer
   names than its comment claims — safe direction). Gap filed separately.
7. **R8 Slack: CLOSE + P3-2/P3-4-leg/P3-5-leg.** HMAC scheme correct
   (raw-timestamp MAC, constant-time, 5min/-60s window, unconfigured
   refuses); strict-decode + sanitizer; team-in-key bindings with
   cross-team/unknown negatives; definer fn (exact-match, search_path,
   NOBYPASSRLS owner, PUBLIC revoked, EXECUTE scoped) + 000002-
   precedent policies verified; event dedup + idempotent answers;
   broker single-use post tokens (structural proof compiles); attempt
   caps; receiver order (size→HMAC→parse→challenge→actor→ingest→answer)
   with unknown-actor deny. Attempted-future skew boundary probed green.
8. **R9/R10 clarification: CLOSE + P3-6.** Spine-persisted Q+A, stable
   question IDs (no-spam via job dedup), channel/credential routing
   tested end-to-end, empty-config skip behaves (unmarked — see P3-6),
   ambiguity fails to human with zero bundles. Waiter-advance is W3
   (answers journal durably for `ListSince` consumption; no loss).
9. **R3/R11: CLOSE.** Zero Box-webhook code (grep-verified); 30s/5min
   carried provisional with the probe scripts as the measurement
   method (unmeasured — Box blocked). Note: `w2:live:*` targets from
   plan §9 don't exist as tasks (probes do); method adequate, name
   the gap.
10. **Migrations/grants: CLOSE.** 000045–049 forward-only; 000048/049
    judged the RIGHT call (plan said "minimum three"; Neon-forced;
    recorded with rationale; persistent branch untouched). Least-
    privilege verbs exact per table incl. withheld DELETEs; downs
    honest + dev-only; mirror tiers byte-exact vs live grants; definer
    EXECUTE scoped to app + test roles. Parity test audits live AND
    mirror via `has_*_privilege` (true dual audit, not self-check).
11. **Grouping conservatism: CLOSE + P3-7.** Unmatched→ambiguous,
    flat-folder honesty (observed-never-descended), NL deferred, all
    tested incl. multi-root and convention-split paths.
12. **LIVE: Slack-auth GREEN (verified); Box NOT RUN (external blocker
    CONFIRMED).** (a) External: 403 "not supported by this connector"
    on plain AND fields variants of the usage-snippet-documented call,
    same handle (`569a8383e929`) as W0's 200s 13h earlier, allow_all +
    root_readwrite + fresh post-reconnect token all in-evidence; no
    Studio code path (URL shape, auth, allow-list) can change a
    connector-capability refusal. (b) Isolation sound: differential →
    error-shape capture → surface inventory → reconnect → known-good
    comparison. (c) No workaround: no direct-Box path exists (gateway
    base only; ScopeError terminal; wire test pins no-auth-headers).
    Per boundaries: Box-live stays NOT RUN (never PASS/FAIL-against-code).
13. **W3-smuggle gate: CLEAN.** No approval binding (no `approve/`
    imports in intake), no agent dispatch, no auto-deliver (FreezeBundle
    writes rows+journal only; `DeliverKind` enqueued only in tests;
    `bundle_deliver` needs an explicit commander call). Comment-only
    mentions.

## Findings

**P2-1 — Oversized pages wedge folders: refusal without split/park/timeout**
(`intake/box.go:151-153`, `intake/worker.go:105-110`). A folder whose
200-entry page declares >8MB refuses terminally every 30s tick forever
(no split, no skip, no backoff on fatal), each cycle burning a listing
+ an UNKNOWN row (UNKNOWN has no purge path — unbounded growth), with
no operator recourse (unlike the 100k assemble cap, which documents
narrowing). Separately, the promised 30s *statement* timeout does not
exist anywhere (only HTTP client timeouts) — page-commit txs run
unbounded. Invariant: no folder shape causes unbounded terminal spam;
page commits bounded by split/park + statement timeout. Regression:
fixture folder exceeding the cap → bounded behavior (split or parked
with backoff, ≤1 UNKNOWN); timeout test with lock-contention injection.

**P3-1 — Ambiguous string-join IDs** (`tick.go:51`, `tick.go:126` lease
`conn+"/"+folder`, `assemble.go:133-141` comma join). Demonstrated in
`/tmp`: lease alias ("a/b"+"c" vs "a"+"b/c"), question-ID collision
across different file sets (silent clarification dedup → stranded
files), job-key colon collision. Triggers need out-of-shape IDs
(operator-seeded cursor IDs are free-form TEXT — the plausible one).
Fix: NUL-joins (house `DedupKey` precedent) or ID charset CHECKs +
collision tests (my `/tmp` cases port directly).

**P3-2 — Multi-tenant actor ambiguity** (`000047`, `server/slack_events.
go:49-52`). Same team+user enrolled under two tenants resolves to an
ORDER BY scope row with undefined tenant pick; "by construction" claim
is unenforced. No in-scope exploit (W2 only journals; W3 acts) — must
resolve (UNIQUE or explicit rule + test) before W3 consumes answers.

**P3-3 — Outbox-cleanliness gap** (`intake/slack.go:168`,
`secrets_test.go`). Raw Slack event text lands in never-consumed,
never-reaped `slack-event` outbox rows outside the canary audit's
coverage; no `SlackEventKind` claimer exists (unbounded queued growth);
plan's "secretspan refusal at intake boundaries" is unimplemented AND
unreconciled (confinement-not-refusal is defensible — record it).
Fix: canary-cover the Slack path, decide consume-vs-drop for the jobs,
reconcile the plan phrase.

**P3-4 — Transient-infra failures go terminal** (`worker.go:109`
commit errors, `slack.go:446-449` token errors) + `attempts()` swallows
read errors (cap defeated → unbounded retries). Fix: requeue-with-
backoff on infra errors (cap still bounds poison), propagate attempts
errors fail-closed. Tests: injected tx-failure → requeued, not terminal.

**P3-5 — HTTP clients without timeouts** (`slack.go:326-327` default-
client fallback, `gateway/bundle.go:29-31,75` explicit DefaultClient).
Fix: 30s default (GatewayBoxClient precedent) + test asserting bounded.

**P3-6 — Empty-config clarify skip unmarked + untested**
(`slack.go:260-280`): comment promises an "explicit unposted effect"
row that is never written; no test covers the branch. Fix: journal the
marker (or correct the comment) + test.

**P3-7 — Convention validation gap** (`snapshot.go:145-164`): empty
`Subpath` silently matches everything (demonstrated); omitted-field
typo becomes catch-all grouping → mis-grouped bundles flow to
generation. Fix: `ValidateConventions` (reject empty subpath/task, or
document catch-all) + tests.

**P3-8 — `eval` command substitution in `scripts/w2/env.sh`**: values
from the operator-owned 0600 file execute under `eval`. Local-only
blast radius, but the safe form (`${!_k}` + quoted `export`) is
trivial. Fix + `bash -n` gate for `scripts/w2/` (currently ungated).

Observations (no severity): poll `attempts` counter unread; cursor
provisioning path undocumented (owner SQL only); negative declared
sizes accepted; duplicate BoxIDs both hashed; FreezeBundle trusts
caller pins + errors (loudly) on concurrent dup; `readAssembledSeq`
swallows errors (bounded by idempotency); `thread_ts:""` always sent
(external evidence says tolerated → plain message; still omit-when-
empty + verify on first live post); runner aborts pass on infra error
(by design); `runner.go` intent/comment mismatch (credential, not job
key); mutation table extension (Name/Size/Media/Conn/Folder);
`TestPollJobKeyUniquePerCycle` doesn't cover separators (covered by
P3-1's cases); neon1 "14 FAIL" is actually 15 (count nit);
`deliver` fail() stringly-typed reason; unknown-field strict decode
needs refusal alerting (Slack ships new fields often).

## Explicit conditions (verified, not re-litigated)

- Neon arc confirmed from logs: neon1 15 FAIL (CHECK/42501/key-drift
  signatures all match attribution causes A/B/C) → neon2 7 FAIL
  (D–G signatures match) → neon3 7/7 PASS, same 7 names, run completes
  clean. Failed-only scoping documented and honored.
- `store.TestNoProdDbenvImport` re-run: identical pre-existing failure
  (`cmd/studio/configcred.go`); untouched by W2; not misattributed.
- W2-F1/F2 additive verified by diff (new func/const/case only);
  `orch`, `gateway`, `server` suites green; W1 findings stay closed
  (no W1 behavior dependency defect found — W1 internals untouched
  except the two additive hunks).
- "Minimum three" → five migrations: judged RIGHT (floor, not ceiling;
  evidence-forced; forward-only; recorded). Flat-folder, pull-form,
  outbox-dispatch reconciliations each verified in code + tests as
  sound and honestly documented.

## Evidence ledger

Inspection: every W2 file line-read (intake ~4k lines, gateway/server/
dbenv/store hunks, all migrations, all scripts). Executed DB-free:
`task w2:check` green (fmt/vet/build/unit/race), gateway+orch suites
green, 22 intake unit PASS. Adversarial `/tmp` battery (9 cases):
separator collisions ×3 demonstrated, skew/expiry boundaries green,
error-brevity green, exact-match green, catch-all demonstrated.
Race: intake suite green under `-race`. Live: Slack auth green
(evidence file); Box NOT RUN (external 403, confirmed). Skipped: all
DB tests here (no Neon path in sandbox); Not-run: live Box legs,
live Slack round-trip/post shapes, W6 sweeper (nonexistent).

## Verdict: APPROVED WITH CONDITIONS

Box-live affects acceptance as follows (my recommendation): **accept
everything provable without it** — code, Neon suites, fake-surface
proofs, Slack-auth leg — with Box-live legs as the named **blocking
condition for live closure only**, not for code acceptance. The
blocker is proven external; demanding it here would gate reviewed code
on Fly's fix schedule.

- Blocking: P2-1 (before live Box intake of real folders); P3-3,
  P3-7 (data/retention correctness before production intake).
- Non-blocking (schedule with rationale): P3-1, P3-2 (must close
  before W3 acts on answers), P3-4, P3-5, P3-6, P3-8.
- Blocking-external: Box-live legs (R1/R4-live/R8-live-roundtrip/
  R11-measured) pending Fly connector fix; re-run `w2:probe:box`
  then the live legs when green.
- Carried, unchanged: dbenv pre-existing failure; W1 stays closed;
  WU-3/RV/D6/production out of scope and uncleared.
