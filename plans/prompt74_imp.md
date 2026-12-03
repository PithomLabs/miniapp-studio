The unified WU-MCP2 + WU-BC execution is complete. All work finished through the merge and roll-up, with everything reconciled into the tracker and evidence on disk verified.

## Gate verdicts

- **M3 — PARTIAL.** The full §4.7 actor×tool matrix and all six `agent.*` operations are implemented with adversarial denial coverage, and T1 is green (51 `mcp/` + 49 `tools/` tests under `-race`). The T2 disposable-DB suite and T3 real-client cycle are written and statically reviewed but **unexecuted** — both need owner-terminal runs (below). No DB or real-client evidence exists yet, so M3 stays open.
- **M5 — BLOCKED.** 22 of 26 applicable §10.5 rows are now independently complete with Memory/PG16/PG18/`-race` evidence: K3 tick/batch entry gates plus revocation rechecks, positive deadlines and bounds, class/placement approval binding with A-interpreter refusal, 12 new adversarial checks, and `-race` added to the PG leg (closing the known harness gap). Rows 6/19 (durable B/C cancel) plus cancel-evidence sub-parts of rows 11/23 are correctly **stopped** on a genuine frozen-boundary conflict (below). One T1 flake also needs a determinism fix, so BC T1 is marked FLAKY.

## Workstream outcomes

- **WU-BASE — COMPLETE.** HEAD `0a2edca` confirmed; MCP1 T1 re-ran green; all 28 BC rows reconfirmed (4/15/7/2); kernel Memory/race and PG16+PG18 suites green; file ownership declared; no source modified.
- **WU-MCP2 — PARTIAL** (isolated worktree, 27 paths). Verified from source that control-plane authz is framework `auth.Policy` + tenant scoping + RLS (K3 production binding still gated, correctly left alone — no authorization invented). Claim/heartbeat/progress/submit/ack/status all delegate to canonical services; no MCP SQL, no parallel queue, no migration. Conservative calls recorded (e.g. agent-worker denied tenant-wide enumeration; gateway-owned builds unclaimable).
- **WU-BC — BLOCKED** (isolated worktree, 43 paths). Frozen boundary intact throughout: K5/K6 vocabularies grep-clean, no new primitive/adapter/contract, no new dependencies, shipped migrations byte-identical, Miniapp-local cancel never conflated with Studio `build.cancel`.
- **WU-INT — COMPLETE.** Zero same-file overlap; merge byte-verified with no damage; all affected suites re-run in the main checkout; roll-up and roadmap reconciliation written. No commits made anywhere.

## Your 4 decisions (§9 only)

1. **MCP2 T2:** run the owner-DB commands in `plans/evidence/wu-mcp2/t2-blocked-v1.log` (needs Neon binding; log slots reserved).
2. **MCP2 T3:** `task dev:bind` + `dev:serve-init`, then `task mcp:t3-agent:setup/check/run` with `MCP_T3_MODEL=<cheapest>`, then `task mcp:t3:clean`.
3. **BC K3-tx ADR** (`plans/evidence/wu-bc/k3-tx-gap.md`): cancel authorization must share the lifecycle transaction, but the K3 grant store is an opaque userland `Policy` that can't join the SQL transaction. Six resolutions evaluated; none workable frozen. Decide: (A) kernel-owned `minirun_grants` table + Grant/Revoke API (recommended) or (B) tx-capable K3 extension at the cancel boundary.
4. **BC flake:** `TestItemSingleChargeMemory` determinism fix + row-16 Memory re-proof (returned to owning unit).

## Where everything lives

- Progress tracker (single record, current): [prompt74_progress.md](/home/chaschel/Documents/go/miniapp-studio/plans/prompt74_progress.md)
- Roll-up with per-gate detail: [report.md](/home/chaschel/Documents/go/miniapp-studio/plans/evidence/wu-mcp2-wu-bc/report.md)
- MCP2 bundle: `plans/evidence/wu-mcp2/` (start-notes, T1 logs, T2/T3 blocked runbooks)
- BC bundle: `plans/evidence/wu-bc/` (rows-rereeived, implementation, k3-tx-gap)
- Roadmap reconciliation appended to `plans/roadmap8.3_status.md` (history intact)
- Merged implementation sits uncommitted in the main checkout (61 entries); isolated worktrees retained

Recommended next step: decide the K3-tx ADR first — it gates M5 and is the only true architectural fork. The two MCP2 owner runs are mechanical and can follow in either order.
