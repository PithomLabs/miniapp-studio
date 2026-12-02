# Independent Re-review — W2 Hardening Patch (changed files only)

You are the independent reviewer confirming closure of the 9 findings
in `plans/adv_review_prompt_w2.md` (verdict: APPROVED WITH
CONDITIONS). Same reviewer as round 1 preferred for continuity; the
only hard rule is reviewer-separation from the implementer.

Read:
- `plans/adv_review_prompt_w2.md` (the 9 findings P2-1, P3-1–P3-8
  with file:line pins — verify each closure below against code).
- `plans/w2-neon4.log` (owner Neon re-run of affected tests; confirm
  by reading, do not re-run Neon yourself).
- `plans/w2/s0-baseline/attribution.md` ("Hardening patch" section)
  + `plans/w2/s0-baseline/w2-manifest.sha256` (exact changed set).

## Scope (patch files only — W2 round-1 verdicts stand otherwise)

24 files, no migrations (all fixes are code/test/script):
`intake/box.go`, `box_test.go`, `page.go`, `page_test.go`,
`worker.go`, `worker_test.go`, `tick.go`, `snapshot.go`,
`snapshot_test.go`, `assemble.go`, `assemble_test.go`,
`slack.go`, `slack_test.go`,
`slackflow_test.go`, `logic_test.go`, `tx.go` (new), `runner.go`,
`deliver.go`, `gateway/bundle.go`, `bundle_test.go`,
`server/slack_events.go`, `slack_events_test.go`,
`scripts/w2/env.sh`, `Taskfile.w2.yml`.
Re-snapshot via `git status` at start; report drift.

## Per-finding closure checks

1. **P2-1** — chunkEntries splits by count+bytes (empty page still
   commits checkpoint); over-cap files parked (one journal row ever,
   re-polls silent, excluded from assembly, never downloaded);
   fatals → 1h backoff + terminal + ONE stable UNKNOWN per
   (cursor,class) across repeated scans; commit errors requeue
   (cap-bounded); SET LOCAL statement timeout on tick/page/freeze
   txs with lock-contention proof; assemble cap 5000 with narrowing
   message. Confirm: no folder shape wedges; UNKNOWN bounded.
2. **P3-7** — ValidateConventions rejects empty task/subpath;
   catch-all branch removed; invalid conventions fail assembly
   loudly. Confirm typo'd config cannot silently group.
3. **P3-3** — slack-event enqueue deleted (no claimer, no rows —
   confirm zero slack-event rows test); Slack canary test pins
   confinement; secretspan-refusal phrase reconciled in writing.
   Confirm the confinement rationale is sound (not merely recorded).
4. **P3-1** — scopeID escaping (lease/thread IDs), hashed pollJobKey
   + question IDs; collision tests for all three join sites; simple
   IDs unchanged in shape. Confirm no raw join of untrusted parts
   remains in the patch set.
5. **P3-2** — multi-tenant actor denied (401 ambiguous); multi-scope
   same-tenant still works; W3 warning recorded. Confirm the rule
   cannot misfire on legitimate single-tenant actors.
6. **P3-4** — commit/token failures requeue (cap-bounded);
   attempts() propagates errors; injection test proves requeue +
   counting. Confirm no silent-failure path remains.
7. **P3-5** — bounded default clients (30s post / 60s fetch);
   nil-client paths tested. Confirm no unbounded client remains in
   the W2 surface (spot-check beyond the patch).
8. **P3-6** — comment corrected (Done-row + absent-post as the
   record, with the no-lease rationale); empty-config branch
   tested. Confirm honesty (no phantom marker claim remains).
9. **P3-8** — eval removed (indirect + quoted export, digit-start
   names rejected); sh gate added to `w2:check`. Confirm + run the
   gate yourself.

Attempt at least one adversarial case per finding in `/tmp` scratch
— never in the tree. Re-run DB-free suites yourself. Confirm the
folded observations (negative-size refusal, mutation extension,
runner comment) are correct but do not expand scope into the
remaining observations (they stay scheduled).

## Explicit conditions (verify, do not re-litigate)

- w2-neon4.log: affected-tests green (confirm names + clean finish).
- No migration in this patch (verify: 000045–049 untouched since
  acceptance; no 000050).
- Tree-wide suite otherwise green except pre-existing
  `TestNoProdDbenvImport` (confirm identical, not misattributed).
- Box-live still NOT RUN (external); this re-review does not cover it.

## Operating boundaries

- Read-only review. No source/test/doc/plan changes, commits,
  pushes, migrations, or remote operations.
- No credentials. No Neon unless an owner-authorized disposable
  environment is already explicitly available. No live operations;
  evidence files only.
- Preserve all working-tree state. No reset/restore/clean.
- Builds to `/tmp` only. Distinguish inspection, executed,
  race, live, skipped, not-run evidence.

## Deliverable

`plans/adv_review_prompt_w2_v2.md`

Include: baseline + exact scope reviewed (with drift, if any);
per-finding CLOSED/OPEN with justifying evidence; new findings if
any (P0–P3 format); final verdict (APPROVED, APPROVED WITH
CONDITIONS, or CHANGES REQUIRED) stating explicitly whether the
production-intake conditions (P2-1/P3-3/P3-7) and pre-W3 conditions
(P3-1/P3-2) are satisfied.

Do not implement fixes. Stop after delivering the report.
