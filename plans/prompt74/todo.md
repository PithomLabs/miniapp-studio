# Prompt74 todo — live checklist

Target: `main` @ `0a2edca`. Single live tracker per
`plans/prompt74/todo_plan.md`. A box checks only when its evidence
pointer exists on disk.

## M3 — real local-agent loop. Verdict: COMPLETE

- [x] [agent] MCP2 T1 green — `plans/evidence/wu-mcp2/t1-mcp-v1.log`,
  `t1-tools-v1.log` (51 + 49 pass, `-race`)
- [x] [agent] `required:null` schema fix + `TestServedSchemasStrictValid`
  — `mcp/server.go`, `mcp/mcp_test.go`; proven by
  `t3-agent-check-v3.log` (both servers connected)
- [x] [agent] Claim `FOR UPDATE OF b` fix (0A000) — `tools/agent.go`;
  all other `FOR UPDATE` sites audited single-table
- [x] [agent] O0 seed step + `agent_json_in` transcript parsing —
  `scripts/mcp/t3-agent-run.sh` (script gates green)
- [x] [owner+agent] T3 full cycle green —
  `plans/evidence/wu-mcp2/t3-agent-run-v5.log` (7 steps, zero
  errors, zero cost)
- [x] [owner] T2 legs green — `t2-tools-v3.log` (25/0) +
  `t2-mcp-v1.log` (4/4, 0 skips) via `task mcp:t2`, owner terminal
- [x] [agent] T2 evidence filed + M3 verdict recorded —
  `plans/evidence/wu-mcp2/m3-closeout.md` (M3 COMPLETE; header-
  staleness note + follow-ups inside)

## M5 — B/C runtime. Verdict: COMPLETE

- [x] [agent] 22/26 §10.5 rows complete, Memory/PG16/PG18/`-race` —
  `plans/evidence/wu-mcp2-wu-bc/report.md`,
  `plans/evidence/wu-bc/rows-rereeived.md`
- [x] [agent] K3-tx Phase A+B: code grounding + `authz.TxPolicy` /
  `CheckTx` + unit tests (green)
- [x] [agent] K3-tx Phase C: minirun cancel core — tick/batch
  surgery (gated claim/adopt, record bundles, typed replay),
  `authz.ErrDenied` deny/infra split, white-box + `CheckCancelLifecycle`
  (13 subtests) Memory-green, `task kernel:test` (T1 `-race`) green
- [x] [agent] K3-tx Phase D: pgstore tx bundles + migration 000007 +
  PG policy fake + PG conformance legs — `task kernel:test:db`
  green (PG16+PG18 `-race`)
- [x] [agent] K3-tx Phase E: rows 6/19 + 11/23 re-verified COMPLETE
  (`plans/evidence/wu-bc/rows-6-19-11-23-reverify.md` + `k3tx-{t1,
  db, race}-v1.log`) → §10.5 rows 26/26; M5 still BLOCKED solely on
  the single-charge flake (separate item below)
- [x] [agent] `TestItemSingleChargeMemory` flake fix + row-16
  re-proof — ancestor-cancel stand-down in `DoEffect`/
  `AdoptAndDecideOwned` + deterministic regression subtest (both
  legs); 100/100 Memory + 20/20 PG16/PG18 `-race`; T1/T2/check
  green. Evidence: `plans/evidence/wu-bc/row16-reproof.md` +
  `flake-*-v1.log`. M5 recalculated COMPLETE (26/26 rows, stable
  green, no blockers).
- [x] [agent] F1 remediation (adversarial review BLOCKED → closed):
  C1–C4 runner edits (fenced→redrive mapping, detached record ctx,
  Canceled gates) + 6 shared regression subtests, red-then-green
  per subtest + same-arm proof; T1/T2/check green; F2/F4 docs
  applied, F3 verified no-op. Evidence:
  `plans/evidence/wu-bc/f1-remediation-plan.md`,
  `f1-completion.md`, `f1-{t1,db}-v1.log`, `f1-repro-v1/`. M5
  restored COMPLETE, no blockers.

## Closeout

- [x] [agent] Roadmap reconciliation appended —
  `plans/roadmap8.3_status.md` (verified present, history intact)
- [x] [owner+agent] Worktree retention: owner decided remove —
  both retained isolated worktrees deleted via `git worktree
  remove --force` + `prune` (2026-12-04); `.muse/worktrees/` empty,
  only `main` worktree remains.
- [x] [agent] `t2-run.sh` UX follow-up: stream redacted output to the
  terminal during legs — line-streamed `mcp_redact`, stderr tee
  (stdout stays machine-clean), fail-closed redactor canary;
  streaming/canary/exit-propagation proven, scripts suite green

## Activity log (append-only, one line each)

- 2026-12-03: workflow launched (BASE → MCP2 ∥ BC → INT), no commits.
- 2026-12-03: BASE COMPLETE (28/28 rows confirmed, suites green).
- 2026-12-03: MCP2 PARTIAL (T1 green; T2/T3 written, unexecuted).
- 2026-12-03: BC BLOCKED (22/26 rows; K3-tx STOP + flake); INT merged
  clean, roll-up written.
- 2026-12-03: T3 check failed both servers; fixed `required:null`
  (server.go + regression test); check v3 green.
- 2026-12-03: T3 W1 claim failed (0A000 FOR UPDATE over JOIN); fixed
  to FOR UPDATE OF b; suites green.
- 2026-12-03: v4 assigned:false (zero builds); added O0 seed step +
  JSON transcript parsing; gates green.
- 2026-12-03: T3 CLOSED (v5 full 7-step cycle green, zero cost).
- 2026-12-03: `task mcp:t2` created (zero-CLI T2); verified
  plumbing + redaction with fake binding.
- 2026-12-03: tracker reorg per `todo_plan.md`; this file is live,
  `prompt74_progress.md` retired.
- 2026-12-03: T2 leg 1 running (owner terminal); K3-tx Option B
  decision filed in `decision.md`, awaiting owner GO.
- 2026-12-03: K3-tx ADR drafted (`docs/adr/kernel/0001-...`); awaiting
  owner ratification before any implementation (decision.md step 1).
- 2026-12-03: ADR amended per owner review (decisions 7–10 + evidence
  record `adr-0001-amendment.md`); returned for ratification again.
  Still no implementation.
- 2026-12-03: ADR amended v3 (Memory+K6 bundle, static deployment
  requirements, Subject provenance, shared race criteria); awaiting
  ratification. Still no implementation.
- 2026-12-03: ADR amended v4 (decision 10 rewritten: transition map,
  linearization point, recovery-first rule, decided-ahead, failure
  pairs, crash/rollback proofs); awaiting final ratification. Still
  no implementation.
- 2026-12-03: ADR amended v5 (decision 10 gains (h): atomic lifecycle
  gating of 4 claim/adopt ops; (g) consistency fix); awaiting final
  ratification. Still no implementation.
- 2026-12-03: ADR amended v6 (10(h) extended: absent-cursor
  create-if-absent via PK conditional insert, both win directions,
  race + rollback tests); awaiting final ratification. Still no
  implementation.
- 2026-12-03: ADR RATIFIED (v6). K3-tx implementation GO (steps
  2–4). HEAD 0a2edca reconfirmed; worktree preserved (68 entries).
- 2026-12-03: T2 leg 1 finished FAIL (t2-tools-v1.log, exit 1);
  t2-mcp leg not run yet. Awaiting owner paste; triage is separate
  from K3-tx track.
- 2026-12-03: K3-tx Phase C COMPLETE (Memory cancel core green,
  T1 `-race` gate green). Fixes: bundle-seam adopt gate, split
  cursor seam (fault-injection preserved), Mutex assume-held rule,
  dryrun wiring. Single-charge in-suite failure confirmed flake
  (5/5 isolated, green on re-run). Phase D next (PG bundles).
- 2026-12-03: K3-tx Phase D COMPLETE (PG tx bundles + 000007 +
  advisory-lock policy fake + rollback/denial/M4 twins;
  `task kernel:test:db` green PG16+PG18, T1 re-green). Retired 2 PG
  injection legs (semantically removed by atomicity) + 1 PG wrapper
  subtest (native twin), all documented. Phase E next (M5 recalc).
- 2026-12-03: K3-tx Phase E COMPLETE (rows 6/19/11/23 re-verified,
  §10.5 26/26; M5 recalc: rows complete, gate still BLOCKED on the
  single-charge flake only). K3-tx program COMPLETE; flake fix is
  the next and sole M5 item.
- 2026-12-03: Flake fix COMPLETE (owner GO): ancestor-cancel
  stand-down root cause + deterministic regression (red-then-green
  proven); Row 16 re-proved; M5 recalculated COMPLETE (26/26,
  stable T1/T2 `-race`, no blockers). WU-RTD still separately gated.
- 2026-12-03: F1 remediation COMPLETE (owner GO on plan): C1–C4
  runner edits + 6 shared regression subtests (red-then-green per
  subtest, same-arm proof); T1/T2/check green; F2/F4 docs applied,
  F3 verified no-op. M5 restored COMPLETE. Evidence:
  `plans/evidence/wu-bc/f1-completion.md` + `f1-{t1,db}-v1.log`.
- 2026-12-03: T2 leg 1 triaged from `t2-tools-v1.log` (3 first-run
  findings, no regressions): claim-round swapped test locals (test
  fix), progress/submit oversize schema-vs-code error channel
  (test expectations + no-write proofs), submit cross-tenant
  denied-vs-not-found (impl reorder: existence before authz
  detail). T1 + tools unit green. Awaiting owner `task mcp:t2`
  re-run (both legs) for live proof.
- 2026-12-03: T2 leg 1 v2 triaged (2/3 fixed green): one deeper
  schema-first landmine behind the Fatalf (nil artifacts → explicit
  JSON null rejected before the outcome check; test now omits the
  key). T1 + tools unit green. Awaiting owner `task mcp:t2` re-run
  (leg 1 verify + leg 2 first run).
- 2026-12-04: T2 COMPLETE both legs (tools v3: 25/0; mcp: 4/4, 0
  skips) → M3 filed COMPLETE (`m3-closeout.md`; header note
  corrected after timezone verification). `t2-run.sh` streaming
  follow-up done (line-streamed redact + stderr tee + canary,
  all proven). Only prompt74 item left: owner worktree-retention
  decision.
