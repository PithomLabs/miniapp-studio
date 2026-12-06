# v0.1.0 release ledger (v1)

Candidate: `1bad563` (release-v0.1.0-closeout). Last material change:
`8750215` (shard pattern); every commit since is docs/evidence-only
(verified: `git diff 8750215..HEAD` empty on `*.go`, `scripts/**`,
`Taskfile*`). Evidence fingerprints at or before the candidate with
empty executed-code deltas are current; anything else is called out
per row. No inferred passes.

| Requirement | Status | Evidence | Commit/source fingerprint | Notes |
|---|---|---|---|---|
| Kernel hosted timing | PASS | sb5-r10-kernel-v24/v25/v26.log: 53/53 ×3 (S1 11, S2 11, S3 2, S4 29), 0 fail/race/panic, cleanup verified each leg | 8750215 (executed) → 1bad563 (evidence-only delta, verified empty) | perf-2x iad runner; shard maxes 45/6/112/48s (5-120x margins); BUG-C tests in S2 |
| SetVersion bounded commit | PASS | migratedb pkg 27/27 incl. proxy/blackhole battery, race-clean, 0 skip, on HEAD | 1bad563 (re-run, current) | Battery + unit re-executed this session; pre-existing vb-adv-v1.log superseded |
| MCP T2 | PASS | t2-tools-hosted-v2.log: 25/25 names+timings; t2-mcp-hosted-v1.log: 7/7 names; 0 fail/race/panic; cleanup verified | 7e11444 (tools) / c2bb9f7 (mcp) → 1bad563 (T2-surface deltas verified empty) | Unchanged argv (no inflation/sharding); owner-terminal v5 RED was cumulative-timeout infra, superseded |
| Local Docker gate | PASS | localgate-20261206T014637Z: pass=961 fail=0 skip=19 pkgs=19, proof.json exit 0 | 1bad563 (re-run, current) | Docker PG18; template-built schema via real migrator |
| Race gates | PASS | release:gates race-kernel/race-t1/race-mompop + kernel pgstore race 153/0 + migratedb race 27/27 | 1bad563 (current) | Zero data races observed anywhere |
| Release umbrella | PASS | gates-20261206T013959Z.log: 12/12 hermetic gates | 1bad563 (current) | fmt/vet/build/unit/race×3/mcp/policy/scripts/admit/deploy |
| CI parity/dry-run | UNPROVEN | ci-parity.sh PASS (exit 0); NO executed CI result exists | n/a | Actions silent repo-wide since Nov 27 (main red/stale); cannot trigger (no workflow_dispatch); parity half passes, result half unobtainable — environmental |
| Migration compatibility | PASS | Fresh/versioned/round-trip migrates green on Docker (dev:test) + Neon run-DBs ×30+ (hosted T2 v2, kernel v24-26); SetVersion migration tests green | 1bad563 (current) | Property proven across substrates; standalone shared-branch dev:migrate UNRUN (owner-terminal per gate defs + shared-state mutation — needs explicit GO, not required for the compat property) |
| Security/policy | PASS | release:gates policy gate (canonical `task policy:check` mirror) | 1bad563 (current) | policy.yml CI not executed (see CI row); local canonical entry green |

## Out-of-§8 tracks (no ledger rows by spec; stated for honesty)

- Mom-n-Pop / T1 Neon legs: hermetic race gates PASS (above);
  Neon legs last green at SB5 (Dec 4), STALE by f37f03c/af777ab
  (Dec 5). Re-proof is owner-terminal per gate defs
  (`mompop:test:db`, `mompop:indep:probe`, `t1:test:db` with
  bound DSNs). Recommend re-running before promotion; NOT
  blocking §8 (out of its defined scope).
- BUG-C fix + H5/T2 hosted proofs: all evidence above the
  candidate line; prior v13–v18 mixed-size/shared-CPU runs
  superseded (kept on disk, not cited as current).

## Candidate registry (executed-code identity)

- Kernel-executed surface (`kernel/`, dispatch, remote-run, lib,
  kernel-shards): unchanged since 8750215 (BW-HOST fingerprint).
- T2-executed surface (dispatch-t2, remote-run-t2, t2 argv,
  tools/, mcp/): unchanged since 7e11444.
- Go/tree-wide: `dev:test`, `release:gates`, battery re-ran on
  1bad563 itself.
- This ledger filed in a docs-only commit on top (hash below);
  re-verify `git diff 1bad563..LEDGER` empty on code surfaces.

Ledger filed with the V4 evidence batch (`git log -- ledger-v1.md`
names the filing commit; candidate stays 1bad563 — this filing is
docs/evidence-only).
