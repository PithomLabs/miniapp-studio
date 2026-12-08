# SUPERSEDED 2026-12-03 — live tracking moved to `plans/prompt74/todo.md`
# per `plans/prompt74/todo_plan.md`. This file is frozen as history; do
# not update it.
#
# Prompt74 unified execution — progress tracker (RETIRED)

**Mandate:** `plans/prompt74.md` (WU-MCP2 + WU-BC, gates M3 + M5).
**Plan:** `plans/prompt74_plan.md`.
**Target:** `main` @ `0a2edca`.
**Rule:** this file is the single common progress record. It is updated
at every phase boundary (baseline done, each workstream done, integration
done) and whenever a workstream hits a §9 stop/blocker. Timestamps in UTC.

## Phase status

| Phase | State | Updated (UTC) | Note |
|---|---|---|---|
| WU-BASE (baseline, shared checkout) | COMPLETE | 2026-12-03 | HEAD 0a2edca confirmed; MCP1 T1 re-green; 28/28 BC rows confirmed (4/15/7/2); PG16+PG18 green |
| WU-MCP2 (isolated worktree) | PARTIAL | 2026-12-03 | T1 green (51 mcp + 49 tools, -race); T2/T3 written but UNEXECUTED — owner DB + real-client runs outstanding |
| WU-BC (isolated worktree) | BLOCKED | 2026-12-03 | 22/26 rows complete w/ Memory/PG16/PG18/-race; rows 6/19 + 11/23 sub-parts blocked on K3-tx ADR; one T1 flake |
| WU-INT (merge + roll-up) | COMPLETE | 2026-12-03 | Merged to main checkout, no conflicts, suites re-run, roll-up + status reconciliation written |

## Gate verdicts (independent)

- M3 (MCP2 real local-agent loop): PARTIAL — T3 CLOSED (v5 full cycle green); needs only owner T2 DB run (`task mcp:t2`)
- M5 (B/C runtime complete): BLOCKED — needs K3-tx Owner ADR (rows 6/19) + flake fix

## Blockers / Owner decisions (§9 only)

1. MCP2 T2: run `task mcp:t2` (both legs, redacted versioned evidence;
   needs `task dev:bind` files first). Raw commands preserved for reference
   in `plans/evidence/wu-mcp2/t2-blocked-v1.log`.
2. MCP2 T3: CLOSED 2026-12-03 (`t3-agent-run-v5.log`) — full 7-step
   real-client cycle green (seed/claim/progress/cancel/ack/submit/verify),
   zero errors, zero cost. Fixes landed along the way: required:null
   schema fix + regression test, FOR UPDATE OF b fix, O0 seed step,
   JSON transcript parsing.
3. BC K3-tx: ADR decision per `plans/evidence/wu-bc/k3-tx-gap.md` —
   (A) kernel-owned `minirun_grants` table + Grant/Revoke API (recommended)
   or (B) tx-capable K3 extension at the cancel boundary. Unblocks rows
   6/19 + 11/23 sub-parts. No workaround exists within the frozen boundary.
4. BC flake: `TestItemSingleChargeMemory` determinism fix + row-16 Memory
   re-proof (returned to owning unit).

## Evidence pointers

- `plans/evidence/wu-mcp2-wu-bc/baseline.md` (WU-BASE)
- `plans/evidence/wu-mcp2/` (WU-MCP2: start-notes, t1/t2/t3 logs)
- `plans/evidence/wu-bc/` (WU-BC: rows-rereeived, implementation, k3-tx-gap)
- `plans/evidence/wu-mcp2-wu-bc/report.md` (WU-INT roll-up + per-gate detail)
- `plans/roadmap8.3_status.md` (dated reconciliation appended; history intact)

## Activity log

- 2026-12-03 ~06:00 UTC: plan approved by launch authorization; workflow
  launched (baseline → parallel workstreams → integration).
- 2026-12-03: workflow completed. BASE COMPLETE; MCP2 PARTIAL (T2/T3 owner
  runs outstanding); BC BLOCKED (K3-tx ADR + flake); INT merged + roll-up
  written. No commits made; isolated worktrees retained with work applied
  to main checkout.
- 2026-12-03: owner T3 check failed both servers ("Failed to get tools").
  Root cause: `withEnvelopeKey` re-emitted nil Required as
  `"required":null` for conversation_create (new MCP2 owner tool); strict
  opencode validation rejects the whole list. Fixed in mcp/server.go +
  TestServedSchemasStrictValid (negative-controlled); mcp -race suite
  green; fixed binary verified null-free. Check re-run now green on both
  servers (t3-agent-check-v3.log); T3 run + clean still pending.
- 2026-12-03: T3 W1 claim failed deterministically (v1+v3)
  `studio: unavailable`. Root cause via temp SQLSTATE probe (reverted):
  claim SELECT used bare FOR UPDATE over a LEFT JOIN — PG forbids
  locking the nullable side (0A000). Fixed to FOR UPDATE OF b +
  rationale comment (tools/agent.go); all other FOR UPDATE sites
  audited single-table. tools+mcp -race green; probe left zero
  leases. Owner re-runs setup + run; W1 itself proves the fix.
- 2026-12-03: v4 run clean but assigned:false — tenant dev has zero
  builds (verified) and setup seeds none, while W1 needs a B1 to
  claim. Added O0 seed step (owner creates conversation+build) and
  replaced regex transcript scraping with JSON parsing
  (agent_json_in: step-scoped, completed-only, fails loud).
  Verified on real transcript bytes; script gates green.
