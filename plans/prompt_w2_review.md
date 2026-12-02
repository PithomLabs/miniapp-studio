# Independent Adversarial Review — W2 Box and Slack Intake

You are the independent senior security and Go architecture reviewer
for W2. The only hard rule is that you must not be the implementer
of the changes under review. W1 reviewers are welcome for continuity,
but W1 itself is out of scope (below).

Read (verify every implementer claim against these; take none on faith):
- `plans/w2-implementation-plan-v2.md` (§§1–14; R1–R13 matrix is §10,
  review boundary §14 — this brief implements that boundary).
- `plans/w2/s0-baseline/attribution.md` + `plans/w2/s0-baseline/w2-manifest.sha256`
  (the W2-attributed patch set; D3 baseline HEAD `94f5577` + snapshot
  `/tmp/w2-s0-baseline-20261202.tar.gz` — reviewer reconstructs via
  checkout + extract, then replays the manifest).
- `plans/w2/s1-settlement.md` (gates 1–3 + schema settlement).
- `plans/prompt56_completion_report.md` (W1 COMPLETE context only).
- `plans/w2-neon1.log`, `plans/w2-neon2.log`, `plans/w2-neon3.log`
  (owner Neon batches: 14 FAIL → 7 FAIL → 7/7 PASS; confirm the
  closure story from the logs, do not re-run Neon yourself).
- `plans/w2/evidence/box-*.json` (5 runs, all gateway-403 — the
  external-blocker evidence) and `plans/w2/evidence/slack-*.json`
  (auth green).

## Scope (the W2 patch set only)

Re-snapshot scope at start via `git status`; the manifest is
advisory — report any drift found. Files (see manifest for exact
hashes): new `intake/` package (tick, box, page, worker, snapshot,
fetch, deliver, serve, slack, assemble, runner), migrations
000045–000049, `orch` additive hunks ONLY (`ClaimKind` W2-F1,
`JournalObserved` W2-F2, `orch/w2_test.go`), gateway additive hunks
(box/download/bundle commands + transports + tests), server additive
hunks (fetch/slack endpoints, key wiring, routes, tests),
`dbenv` mirror tiers + `store` parity rows, `cmd/studio/dev.go`
package-list line, `Taskfile.w2.yml`, `scripts/w2/`.

W1 internals are OUT of scope unless you demonstrate a concrete W2
dependency defect. The two W2-F1/F2 orch hunks ARE in scope (they are
W2-attributed) — confirm they change no existing W1 behavior.

## Review rows (R1–R13 + gates; CLOSE or OPEN each with evidence)

1. R1/R2/R12 scheduler + cursors: atomic due-claim (SELECT FOR
   UPDATE SKIP LOCKED + Acquire + Enqueue + advance in one tx);
   exactly-one-winner under concurrency; backoff/busy-guard/empty
   legs; `next_poll_at` advancement; no second scheduling authority.
2. R2 page bounds: ≤200 entries / 8MB per page / 30s statement
   timeout (reconciled down from the v2 draft 25MB — confirm the
   transport-cap rationale holds); page-checkpoint resume; crash
   replays at most one page.
3. R4 bridge scope: folder allow-list enforcement (exact match,
   empty-deny), no-credential client (assert the test), bridge
   never schedules, outbox (not sender rows) as dispatch record.
4. R5/R13 snapshots + retention: FULL-manifest digest coverage
   (mutate-every-field test), golden stability, entries_hash
   component, junction-pin FKs both ways, GC-collects-only-unpinned
   predicate + negative test, idempotent refreeze.
5. R6 delivery: ref scope/expiry/single-use-nonce (dedup burn),
   HMAC verification, pull-form rationale, generator-side verify
   + substitution/mismatch refusals, oversize cap, spent-vs-garbage
   indistinguishability.
6. R7 secrets: canary blast radius (bytes in blobs only; names in
   tenant-RLS rows only; outbox clean), job-payload shape pins,
   error-string sanitizer (strict-decode echo fix), human-surface
   exemption precisely bounded (clarification text only).
7. R8 Slack: HMAC+freshness verify-before-accept, team-in-key
   bindings, definer-function RLS story (grant AND policy),
   event dedup, idempotent answers, broker-minted single-use post
   tokens, attempt caps, unknown-actor deny.
8. R9/R10 clarification: spine-persisted Q+A, stable question IDs
   (no spam on repeat), channel/credential routing, empty-config
   explicit skip, ambiguity fails to human (no auto-task).
9. R3/R11: polling-only stands (no webhook code path); 30s/5min
   carried as provisional with measurement method defined (not
   measured — Box live blocked).
10. Migrations/grants: 000045–049 forward-only discipline (000048/49
    evidence-forced additions recorded in attribution, not a plan
    revision — judge whether that was the right call); least-
    privilege verbs incl. withheld DELETEs; down files dev-only;
    mirror tiers exact (parity test extended — confirm no invented
    verbs); definer function EXECUTE scoping.
11. Grouping conservatism: unmatched-vs-conventions ambiguity rule,
    flat-folder scope honesty (no descent), NL reading correctly
    deferred to W3+.
12. LIVE (special handling — read carefully): Slack auth leg is
    green (evidence file). Box LIVE legs are NOT RUN: five evidence
    runs show gateway 403 "request is not supported by this
    connector" with dashboard Test OK, fresh post-reconnect token,
    allow_all, root_readwrite, and W0-identical setup green 13h
    earlier. Confirm from the evidence that (a) the blocker is
    genuinely external (no code path the implementer could change),
    (b) the fault-isolation sequence was sound (differential,
    surface inventory, reconnect), (c) no workaround was smuggled
    in. Do NOT demand live Box legs and do NOT run any.
13. W3-smuggle gate (mandatory): grep the W2 set for approval
    binding, agent dispatch, and auto-deliver-on-freeze — W2 must
    contain none. Report any hit as a finding.

Attempt at least one adversarial case per row in `/tmp` scratch
copies — never in the tree. Re-run DB-free suites yourself
(`go build`/`go vet` to `/tmp`, focused `go test`, `gofmt` check).

## Explicit conditions (verify current state, do not re-litigate)

- Neon: w2-neon3 closes the last 7 (fetch round-trip, slack ingest,
  journey, page, secrets, serve-fetch, resolve-actor); w2-neon1/2
  show the fail→fix→pass arc with named tests. Confirm by reading.
- `store.TestNoProdDbenvImport` still fails identically on pristine
  HEAD (pre-existing, unrelated). Do not misattribute it.
- W2-F1/F2 are additive (new func/const/case); W1 suites stay green.
- The v2 plan's "minimum three" migrations became five through
  evidence (000048 journal CHECK + lookup grant, 000049 manifest
  BYTEA + lookup policy) — judge the discipline, not the count.
- Flat-folder intake, pull-form delivery, and outbox-based poll
  dispatch are recorded reconciliations — confirm each is sound and
  honestly documented, not scope creep.

## Operating boundaries

- Read-only review. Do not change source, tests, docs, or plans.
- Do not commit, push, migrate, or perform remote operations.
- Do not read, request, expose, or rotate credentials.
- Do not run database tests unless an owner-authorized disposable
  Neon environment is already explicitly available.
- Do not run live Sprite/Box/Slack operations; evidence files are
  the only live source.
- Preserve all working-tree changes and untracked files. No `git
  reset`, `restore`, `clean`, or destructive cleanup.
- All builds to disposable paths under `/tmp`; never write binaries
  into the repo.
- Distinguish inspection, executed-test, race, live, skipped, and
  not-run evidence. SKIP≠PASS; Box-live NOT RUN must stay NOT RUN
  in your ledger (never PASS, never FAIL-against-code).

## Deliverable

`plans/adv_review_prompt_w2.md`

Include: baseline + exact scope reviewed (with drift, if any);
per-row CLOSE/OPEN with justifying evidence; new findings if any
(P0–P3 format: files, scenario, root cause, invariant, regression
test); the W3-smuggle grep results; a final verdict (APPROVED,
APPROVED WITH CONDITIONS, or CHANGES REQUIRED) that states
explicitly how the Box-live external blocker affects acceptance
(e.g. conditions with Box-live as the named blocking condition vs
acceptance of everything provable without it — recommend one).

Do not implement fixes. Stop after delivering the report.
