# M3 — REAL LOCAL AGENT LOOP — closeout verdict: COMPLETE

Date: 2026-12-04. MCP2 T1+T2+T3 all green; no blockers remain.

## Leg results

- **T1** (carried green): `t1-mcp-v1.log`, `t1-tools-v1.log`
  (51 + 49 pass, `-race`).
- **T2 leg 1 (tools)**: `t2-tools-v3.log` — 25 PASS, 0 FAIL.
  Path: v1 (3 first-run findings) → root-caused + fixed →
  v2 (2/3 green, 1 deeper schema-first landmine behind the
  Fatalf) → fixed → v3 green. Fixes, all in-tree at run time:
  claim-round swapped test locals (`agent_test.go`); progress
  oversize + submit oversize-summary/artifact-overflow schema-vs-
  code error channels (test expectations + no-write proofs);
  submit cross-tenant denied→not-found impl reorder
  (existence-before-authz, `agent.go`); bad-outcome nil-artifacts
  key omission. No regressions (T2-v1 was these tests' first
  execution; T1 skips them without Neon).
- **T2 leg 2 (mcp)**: `t2-mcp-v1.log` — 4 PASS
  (`TestLiveAgentCycle` 327s, `TestLiveAgentTenantIsolation`,
  `TestLiveReadDelegation`, `TestLiveTenantIsolation`), 0 FAIL,
  0 skips (412s live-Neon execution). Header verified correct:
  `utc 00:32:33Z` is 08:32 local = leg start (mtime 08:39 end),
  target `2b5ce5f` = run HEAD. (An earlier draft of this note
  misread the header as stale; corrected after timezone check.
  No evidence file was altered — this note is the correction.)
- **T3** (carried green): `t3-agent-run-v5.log` (7-step full
  cycle, zero errors, zero cost) + `required:null` schema fix,
  `FOR UPDATE OF b` fix, O0 seed + JSON transcript parsing.

## Run target

HEAD `2b5ce5f` ("M5 complete", 2026-12-04) plus uncommitted tree
including the T2 fixes (`tools/agent.go`, `tools/agent_test.go`
deltas) and session evidence. Both T2 legs executed against
exactly this tree in the owner terminal via `task mcp:t2`
(owner-terminal boundary: live Neon binding).

## Verdict

M3 — REAL LOCAL AGENT LOOP COMPLETE is met: real database legs
with disposable-Neon proof (T2), unit safety (T1), and a real
local coding-agent loop (T3), all evidenced on disk. Remaining
prompt74 items are closeout only (`t2-run.sh` streaming UX,
worktree-retention owner decision).
