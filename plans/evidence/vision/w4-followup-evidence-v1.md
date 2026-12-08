# W4-followup evidence (v1) — 2026-12-07

Target SHA (work base): `d8dc089fdad4004990f708825f0327d56fed0164`
(`vision-v2.2`; implementation landed on top — see log commit.)

Scope: F1–F4 + F6 (000064 link-ordered verifier + corpus),
000065 lock-ordered head writer fix (owner-authorized on
reproducible contradictory evidence), G2 message fix, G1/G5
process rules, G6 app-role legs. F5 canonicalization SKIPPED
(owner condition: no trigger change without new contradictory
evidence; review §A5: no live divergence). G3/G4 NOT
implemented (owner fork decision pending — see report).

## Updated verification matrix (F6; supersedes review §A6 rows as noted)

| Case | Verdict | Reason / note |
|---|---|---|
| Empty chain | CLEAN | no rows, no breaks |
| Sequential appends | CLEAN | recompute + single root/tip |
| Id-inverted linear chain (pair, two-pair, reversed) | CLEAN | order-independent by construction (was: false-positive linkage breaks) |
| Concurrent appends (16×5 race) | CLEAN ×5 runs | writer fixed: lock-order chaining, no forks possible |
| Modified content | `content mismatch (updated?)` | exact string pinned |
| Interior delete | `dangling link: row N prev <8>... matches nothing` (+ disconnected + tip rows) | exact dangling string pinned |
| Tip delete, head intact | `head mismatch: ...` | CHANGED from plan: owner-mandated head cross-check catches single-tamper truncation |
| Tip delete + head doctored | CLEAN (pinned) | NARROWED residual: superuser-only (DELETE revoked from app); anchoring still future work |
| Careful fork (valid recomputes) | `fork: 2 roots [...]` | exact string pinned |
| Crude second root | `fork: ...` + `content mismatch` | both pinned |
| Duplicate hash | `duplicate hash <8>... on rows [...]` | exact string pinned |
| NULL prologue | CLEAN | suffix-root rule (0 roots + 1 dangling = prologue) |
| NULL mid-chain hole | `dangling link` on successor | holes are not prologues |
| Prev-pointer swap (true reorder) | `content mismatch` on both swapped rows | CHECK resolved: prev IS hashed, so reorder ⟺ content break (no linkage-only reorder shape exists) |
| Cross-tenant tamper | isolated | existing test kept |
| Writer-failure atomicity | CLEAN | existing test kept |
| GUC-set app role | chains + verifies | RLS-visible (new leg) |
| GUC-less app role | INSERT refused, 0 rows | fail-closed pinned (new leg) |
| Counter-schedule C,B,A (asc alloc) | edges 102→99, 101→102, 100→101; head tracks | deterministic regression test |
| Same-txn multi-insert | linear, clean | txn visibility chains |
| Rollback | head + row retract together | atomicity pinned |
| Concurrent separate tenants | both linear, heads independent | per-tenant locks |
| Forked history at upgrade | migration REFUSES naming tenant | backfill fail-closed pinned |

## Gated transcripts (proof.json each: counts + endpoint + exit)

Endpoint for all: local Docker `postgres:18-alpine`
(PG 18.7, UTC, pgcrypto+plpgsql). Command form:
`task dev:test:focused -- --pkgs ./store/... [--run …]`.

Corpus + race, 5 consecutive (exit criteria):

- `localgate-20261207T154100Z-p511351` — 31/0/0, exit 0
- `localgate-20261207T154121Z-p512268` — 31/0/0, exit 0
- `localgate-20261207T154131Z-p513046` — 31/0/0, exit 0
- `localgate-20261207T154141Z-p513812` — 31/0/0, exit 0
- `localgate-20261207T154151Z-p514586` — 31/0/0, exit 0

Full store gate (incl. migrate cycle/down round-trip over
000064+000065, privilege parity with new head grant):

- `localgate-20261207T154252Z-p515391` — 108/0/4, exit 0
  (4 skips = honest T2/Neon-bound tests, named in proof)

RED baseline (corpus vs 000062, pre-fix):

- `localgate-20261207T151650Z-p492791` — 4/9/0, exit 1:
  inversion ×3 fail with the production 2-break signature;
  6 taxonomy tests fail on reason strings; content/tip/
  app-role pass (documents pre-existing behavior).

## Exit-criteria checklist (Part 1)

- [x] 000064 applied clean on fresh Docker DBs (every gate
  template build, v62→v65 incl. 000063 promotions).
- [x] Upgraded-DB leg: v64 + live chain → v65, old rows
  verify, head backfilled from graph
  (`TestAuditChainUpgrade64to65`, in the 31).
- [x] New corpus green over 5 consecutive gated runs (above).
- [x] Race green over the same 5 runs (in the 31 each time).
- [x] Down/up round-trip green (`TestMigrateDownRoundTrip`,
  in the 108; exercises 000065 down verbatim bodies).
- [x] `VerifyAuditChain` Go doc updated (residuals disclosed).
- [ ] Tracker W4 proof-BLOCKED cleared by owner-linking the
  new evidence (this file + transcripts above). ← OWNER

## Deviations from the plan (all toward strictness, all reported)

1. F5 skipped (owner condition + review's own "not a live
   defect"); only salvage is a jsonb-order note in 000064's
   header. Epoch-float canonicalization unchanged.
2. Tip deletion now REFUSES (head mismatch) instead of the
   planned clean-pin — entailed by the mandated head
   cross-check. Residual narrowed to tip+head doctoring;
   anchoring still future. Matrix + test updated together.
3. F4's "explicit-id multi-pair" is unreachable as linear
   chains (3rd explicit insert forks by max-id-tip rule);
   multi/non-adjacent inversions use deterministic sculpt
   (id-reassign + rechain) instead. Mechanism documented
   in-test.
4. F4's reorder CHECK answered: prev IS hashed → reorder
   ⟺ content break (no linkage-only reorder shape exists).
   Test pins the theorem, not the plan's guess.
5. 000062-on-shared-Neon: UNVERIFIED (no binding in this
   session). Pre-application sequence recorded in 000065's
   header (verify 000062 → apply 000064 → probe tenants →
   apply 000065; stop on forked tenants). No Neon touched.

## G2/G5/G6 delivery (this turn)

- G2: `bindingSkipMessage` 3-site routing + `dbenv.
  NeonBindingAttempted` + `testdb/skipmsg_test.go` (3 cases)
  + gate sample-set extension (2→3 flagged). Bare-run
  message verified changed on a live bare run.
- G5: AGENTS_TODO.md §2.1 (command contract + linkage rule);
  verbatim Part 3 tracker text applied (W4 PROOF BLOCKED,
  W9 audit note, 2 follow-up items left open for owner
  linkage).
- G6: app-role chaining + GUC-less refusal legs in the
  corpus (green in the 31).
- G1: command contract lives in the same §2.1 edit.
- G3/G4: NOT implemented — owner fork decision pending
  (Option A: Docker gate in CI vs B: skip-budget; hosted
  posture while Actions dark). Analysis in report.
