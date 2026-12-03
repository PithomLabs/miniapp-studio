# WU-INT roll-up — unified WU-MCP2 + WU-BC integration

Date: 2026-12-03. Integrator: WU-INT (main checkout, no isolation).
No commit, no push. All changes below are uncommitted working-tree state.

## 1. SHAs, worktrees, ownership

- Starting SHA: `0a2edcaaffec1127e1178e7ae5f311dba347175a` (`main`, `0a2edca`).
- Final SHA: `0a2edcaaffec1127e1178e7ae5f311dba347175a` (unchanged — nothing committed).
- MCP2 worktree (retained): `.muse/worktrees/subagent-v2-01a22fe5-a765-73c2-b392-638253d9e599-01a23b44-d50e-7741-b233-03ec27c37949` @ `0a2edca` (detached).
- BC worktree (retained): `.muse/worktrees/subagent-v2-01a22fe5-a765-73c2-b392-638253d9e599-01a23b44-dbd6-7543-b84f-f8353aadbf93` @ `0a2edca` (detached).
- `git worktree list` confirms both worktrees present; both bases equal main HEAD.

### Diff-vs-HEAD reconciliation (per workstream)

- MCP2 worktree: 12 modified + 8 new paths (incl. 2 new dirs), `499+/72-`.
  Every reported `files_changed` entry verified present; evidence dir holds exactly
  the 6 reported logs; skill dir holds exactly the 2 reported files; 3 new
  `scripts/mcp/t3-agent-*.sh` are executable. RECONCILED.
- BC worktree: 26 modified + 9 new paths (incl. 4 new dirs), `1254+/132-`.
  Every reported `files_changed` entry verified present; evidence dir holds exactly
  the 3 reported md files; 3 new `admit/testdata/*classbind*` dirs present among
  pre-existing testdata. RECONCILED.

### Ownership-overlap check

- MCP2 touched: `Taskfile.mcp.yml`, `cmd/studio/mcp.go`, `docs/local-mcp-clients.md`,
  `mcp/**`, `scripts/mcp_test.go`, `scripts/mcp/t3-agent-*.sh`,
  `skills/catalog/studio-agent-worker/**`, `tools/**`.
- BC touched: `Taskfile.kernel.yml`, `admit/**`, `approve/**`, `kernel/**`, `runner/**`.
- Same-file overlap: NONE. No merge performed on any file; all copies are
  ownership-disjoint whole-file copies preserving repo-relative paths.
- Every copied file verified byte-identical to its worktree source
  (`cmp` per file, `diff -r` per new dir); script exec bits preserved (`cp -p`).
- Evidence copied to `plans/evidence/wu-mcp2/` (6 logs) and `plans/evidence/wu-bc/`
  (3 md files), both byte-identical to worktree sources.
- Pre-existing main-checkout state left untouched: `M plans/roadmap8.3_status.md`,
  `?? plans/prompt74*.md`, `?? plans/evidence/wu-mcp2-wu-bc/baseline.md`
  (baseline.md read for context, never modified).

## 2. Files changed per workstream (merged into main)

### WU-MCP2 (27 paths)

`Taskfile.mcp.yml`, `cmd/studio/mcp.go`, `docs/local-mcp-clients.md`,
`mcp/agent.go` (new), `mcp/agent_test.go` (new), `mcp/auth.go`,
`mcp/integration_test.go`, `mcp/mcp.go`, `mcp/mcp_test.go`, `mcp/server.go`,
`scripts/mcp_test.go`, `scripts/mcp/t3-agent-check.sh` (new),
`scripts/mcp/t3-agent-run.sh` (new), `scripts/mcp/t3-agent-setup.sh` (new),
`skills/catalog/studio-agent-worker/SKILL.md` (new),
`skills/catalog/studio-agent-worker/skill.json` (new),
`tools/agent.go` (new), `tools/agent_test.go` (new), `tools/register.go`,
`tools/tools.go`, `tools/tools_test.go`,
`plans/evidence/wu-mcp2/{start-notes.md,t1-mcp-v1.log,t1-tools-v1.log,t2-blocked-v1.log,t3-blocked-v1.log,build-redaction-v1.log}`.

### WU-BC (43 paths)

`Taskfile.kernel.yml`, `admit/admit.go`, `admit/admit_test.go`,
`admit/classbind.go` (new), 9 files under 3 new `admit/testdata/*classbind*/` dirs,
`approve/approve.go`, `approve/approve_test.go`, `approve/review.go`,
`approve/review_test.go`, `kernel/dryrun/dryrun_test.go`,
`kernel/kerneltest/{authz,bounds,compose}.go` (new),
`kernel/kerneltest/{evidence,evidence_test,fences,lifecycle,memory_test,redrive,runners,surface_test}.go`,
`kernel/minirun/authzops.go` (new),
`kernel/minirun/{batch,context,effect,lifecycle,tick}.go`,
`kernel/pgstore/{atomic_test,pgstore_test}.go`,
`runner/{dryrun_test,interpreter,interpreter_test}.go`,
`plans/evidence/wu-bc/{implementation.md,k3-tx-gap.md,rows-rereeived.md}`.

### WU-INT (this roll-up)

`plans/evidence/wu-mcp2-wu-bc/report.md` (this file) + 14 `int-*.log` versioned
rerun logs (see §4) + dated appendix in `plans/roadmap8.3_status.md` (§6 note).

## 3. Implementation summary (per workstream result)

### WU-MCP2 — agent loop over MCP (M3 track)

Control-plane authz verified from source as framework `auth.Policy.Authorize` +
tenant-scoped queries + RLS + state machines; `grants.Store.Evaluate`
(`grants/grant.go:470`) has zero production callers (K3 production binding still
gated), so no grants wiring was invented. All four owner ops
(`conversation.create`/`message.send`/`build.create`/`build.cancel`) verified
canonical in `tools/tools.go` + `register.go` + handlers. Agent-worker role
denies `conversation_list`/`activity_list` (tenant-wide enumeration unscopable).
New: `mcp/agent.go` + `tools/agent.go` agent-worker/owner surfaces (claim,
heartbeat, ack, progress, submit, assignment status), §4.7 key-class authz
matrix in MCP server/auth, envelope idempotency keys, worker skill
(`skills/catalog/studio-agent-worker/`), T3 agent scripts + runbook
(`docs/local-mcp-clients.md` WU-MCP2 section). Conservative calls: heartbeat
input generation advisory with writes enforcing exact epoch; claim transitions
`assigned→running` (gateway-owned excluded); submit reuses `buildIngestEvent`
via synthetic same-tx `ToolCall` (`ingest.go` untouched); no migration, no SQL
in `mcp/`, no new primitive, `server/**` + `store/**` untouched.

### WU-BC — B/C runtime conformance (M5 track)

28/28 rows re-derived at `0a2edca`. Shipped: K3 entry gates + adopt/re-claim/
per-item rechecks + decide-boundary re-verify via threaded entry policy
(`kernel/minirun/authzops.go`, `tick.go`, `batch.go`, `context.go`); required
bounds (`MaxDuration`/`ItemTimeout`/`MaxPayloadBytes`/`MaxConcurrency==1`,
earlier-wins deadlines, `Tick/Batch/ItemTimeoutError`); class binding
(`PermissionsOf` effective class+placement, `RenderCard` Execution section,
runner `requireClassA`, admit `CheckOptions.SpecRaw` + fixtures); 12 new
adversarial `kerneltest` Checks (see §6); `-race` added to both `kernel:test:db`
legs (`Taskfile.kernel.yml`, closes harness gap); concurrent-drivers
over-assertion fixed test-only. STOPPED at rows 6/19 (+ cancel-evidence
sub-parts of 11/23): K3-tx atomicity gap — `tick.cancel`/`batch.cancel` cannot
be authorized in the same DB transaction as the lifecycle transition (opaque
userland `Policy` in `kernel/authz/authz.go:50-58` vs SQL-only tx in
`kernel/pgstore/atomic.go:37-165`; no grant table in migrations). Six
resolutions evaluated, none implemented; Owner ADR decision specified in
`plans/evidence/wu-bc/k3-tx-gap.md`. Final rows: complete 22
(1,2,3,4,5,7,8,9,10,12,13,14,15,16,17,18,20,21,22,24,25,26); missing 2 (6,19);
partial 2 (11,23 cancel-evidence sub-parts); N/A 2 (27,28).

## 4. Integrator reruns in main checkout (exact commands + exits + counts)

All run at `0a2edca` + merged trees, 2026-12-03. Logs: `int-*.log` in this dir.

| # | Command | Exit | Result (log) |
|---|---|---|---|
| 1 | `task mcp:test` (`go test ./mcp/ -race -count=1`) | 0 | 51 pass (28 top-level) / 4 skip / 0 fail (`int-mcp-t1-v1.log`, `int-mcp-t1-verbose.log`) |
| 2 | `go test ./tools/ -race -count=1` | 0 | 49 pass (21 top-level) / 93 skip / 0 fail (`int-tools-t1-v1.log`, `int-tools-t1-verbose.log`) |
| 3a | `task kernel:test` (1st run) | 1 (task wrapper 201) | `--- FAIL: TestItemSingleChargeMemory` (see §4.1); all other packages ok (`int-kernel-t1-v1.log`) |
| 3b | `task kernel:test` (2nd run, unchanged tree) | 0 | all packages ok, no FAIL lines (`int-kernel-t1-v2.log`) |
| 4 | `task kernel:test:db` | 0 | PG16 `:5546` -v: 44 top-level pass / 0 fail (1 pre-existing `quarantine` subtest skip); PG18 `:5547`: ok / 0 fail (`int-kernel-t2-v1.log`) |
| 5 | `go build ./...` | 0 | clean (`int-build-v1.log`) |
| 6a | `go vet ./mcp/ ./tools/ ./scripts/ ./cmd/studio/ ./admit/ ./approve/ ./runner/ ./spec/...` | 0 | clean (`int-vet-v1.log`) |
| 6b | `go vet ./...` (in `kernel/`, separate module) | 0 | clean (`int-vet-kernel-v1.log`) |
| 7 | `gofmt -l` over touched trees | 0 | empty = clean (`int-gofmt-v1.log`) |
| 8 | `go test ./spec/... ./admit/ ./approve/ ./runner/ -count=1` | 0 | 183 top-level pass (333 incl. subtests) / 3 skip / 0 fail (`int-root-suites-v1.log`, `int-root-suites-verbose.log`) |
| 9 | `go test ./cmd/studio/ -run TestMCP` | 0 | 3 pass / 0 fail (`int-cmd-mcp-v1.log`) |
| 10 | `bash -n` × 3 new T3 scripts + exec-bit + no-`set -x` check | 0 | `SCRIPTS-SYNTAX-OK`, `NO-SET-X` (observed, not logged to file) |

Skip inventory (all pre-existing-pattern, honest):
`TestLiveAgentCycle`, `TestLiveAgentTenantIsolation`, `TestLiveReadDelegation`,
`TestLiveTenantIsolation` (MCP: `NEON_PROJECT_ID` unset); 93 tools DB skips
(same cause); `TestEvidenceFailurePostgres/quarantine` subtest;
`TestRunnerInvokeEndToEnd`, `TestRunnerRejectsInvalidSpec`,
`TestRunnerRejectsTenantMismatch` (live-Neon). Not run: MCP T2 owner-DB legs,
MCP T3 real-client runs (owner-terminal, see §8); kernel 5x/10x stress (not
required for integration — single full runs + flake loops below suffice).

### 4.1 NEW FINDING (WU-INT): `TestItemSingleChargeMemory` flakes in main

Failing signature (`int-kernel-t1-v1.log`):
`memory_test.go:211: memory: resumed={Total:1 Completed:0 Failed:0 Done:[] Errors:map[]} dup=false err=kernel: batch aborted at "i-0": kernel: effect failed: previously failed (retry via journal.Retry with no-effect evidence)`.
Characterization (unchanged tree, single-test isolation):
no-`race` 9 pass / 8 fail over 17 runs (~47% fail);
`-race` 15 pass / 2 fail over 17 runs (~12% fail);
full `task kernel:test`: 1 fail + 1 green over 2 runs.
Versioned loops: `int-flake-norace-v1.log` (6/8 ok), `int-flake-race-v1.log`
(6/6 ok). NOT merge damage: `diff -r` of `kernel/` main-vs-BC-worktree =
IDENTICAL, and BC self-reported a `-race` transient (1 FAIL/49 PASS, detail
lost) — this is that flake, now with a name and signature. No fix attempted
(workstream code is frozen to the integrator); BC T1 evidence is DOWNGRADED
to FLAKY and the flake is carried as an unresolved item in §8.
Row 16 (item single-charge) conformance therefore rests on the PG legs +
green runs, not on a stable Memory-leg gate.

## 5. T1/T2/T3 outcomes per gate

### M3 (WU-MCP2 — real local agent loop)

- T1: GREEN in main. MCP `task mcp:test` 51/4/0 `-race`; tools 49/93/0 `-race`;
  `cmd/studio` TestMCP 3/0/0; build/vet/gofmt/scripts-syntax all exit 0.
  Reproves the workstream claim exactly (same counts, same 4 skips).
- T2: NOT RUN — blocked in the workstream sandbox (testdb neon-first;
  `NEON_PROJECT_ID`/`TEST_DATABASE_URL` unset; loopback refused) and not
  runnable by the integrator either (same missing binding; credentials must not
  be provisioned by agents). 15 `tools/agent_test.go` DB tests + 2 MCP live
  tests written and statically reviewed, awaiting the owner commands in
  `plans/evidence/wu-mcp2/t2-blocked-v1.log`.
- T3: NOT RUN — `mcp:t3-agent:setup` needs a Neon binding the agent must not
  provision, and the 6 model-spending opencode runs are owner-terminal by
  mandate. Scripts + runbook + evidence slot ready
  (`docs/local-mcp-clients.md`, `t3-blocked-v1.log`).

### M5 (WU-BC — B/C runtime)

- T1: FLAKY in main (downgraded from workstream green). `task kernel:test`
  failed once on `TestItemSingleChargeMemory` (§4.1), green on rerun; root
  suites 183/3/0 green; `task kernel:check`-equivalent (gofmt+vet+boundary)
  green. Workstream claim "50/0/0, 5x 250/250" does NOT reproduce stably.
- T2: GREEN in main. `task kernel:test:db` exit 0: PG16 44 top-level/0 fail,
  PG18 ok/0 fail, both `-race` (harness gap closed by the workstream).
  Reproves the workstream claim exactly.
- T3: N/A (unchanged). WU-BC boundary is runtime + disposable DB; generated-app
  integration belongs to WU-MNP/M7 (row 27 untouched, non-blocking).

## 6. Named adversarial tests + invariants (carried from workstream results)

MCP2 adversarial T1 (all green in main, §4 #1–2): full §4.7 matrix denials per
class (tenant-read × agent+owner ops; owner × agent ops incl. owner-key-as-worker;
worker × owner ops incl. self-answer/`message_send`/`build_cancel`/
`conversation_create`); identity injection (`caller agent_id`/`tenant` rejected
pre-delegation); assignment scoping (own/foreign/unscopable-list+activity/
scope-error/no-assignment); envelope idempotency keys; agent-schema drift pin;
human-only boundary unreachable for ALL classes
(approv/merge/deploy/answer/decide/attest/provision/upgrade/ingest). Every
denial asserts tool-error text + ZERO delegation + exactly one audit line
naming tool+reason with no input/secret excerpts.
MCP2 invariants: claim single-winner (`FOR UPDATE SKIP LOCKED` + agent-kind
mark + `orch.Acquire` + `assigned→running` in one tx; gateway-owned excluded);
reclaim on expired lease at gen+1; heartbeat holder-only renew; writes verify
owner + exact epoch + digest; submit delegates to canonical intake (MCP writes
no lifecycle); redelivery = framework replay-without-reexecution + `KeyConflict`.

BC adversarial Checks (12 new; green except the §4.1 flake):
tick-effect composition single-charge; tenant isolation both classes;
crash-mid-chunk decided-skip; selective retry + report persistence; item
single-charge (`CheckItemSingleCharge` — the flaky Memory leg); duplicate
delivery; item stand-down; conflict converge; conflicting lists;
runner-ENFORCED ordering (`effectTracker` + `UnconfirmedEffectError` in
`runItem` AND `runWinner`); exhaustion report; no-hidden-retry race pin;
raw-SQL CHECK test (11 CHECKs + tenant PKs); pure zero-row proof +
journal-free pin. Plus: K3 entry/adopt/re-claim/per-item rechecks +
decide-boundary re-verify with audited denials + zero-state-on-deny; required
bounds with earlier-wins deadlines; class binding with change-invalidation.
BC invariants: claim single-winner incl. 16-way distinct-key race;
reclaim at gen+1 with stale holder fenced; holder-only renew; exact-epoch
writes; effect-before-cursor ordering runner-enforced; K5 independence
(pure ops use no journal/receipts).

## 7. Migration + PG evidence

- MCP2: NO migration (explicit invariant; none shipped, none required).
- BC: NO migration (all changes policy/API/test-level; cancel schema stopped
  with the cancel slice). Shipped `000001`–`000006` byte-identical; down-stack
  convergence re-verified on both legs `-race` (`TestDownThenMigrateConverges`,
  `TestMigrateConcurrentFirstBoot`, green in §4 #4).
- PG legs in main: disposable `kernel-pg16` (`postgres:16-alpine`, `:5546`) +
  `kernel-pg18` (`postgres:18-alpine`, `:5547`) containers; `task kernel:test:db`
  exit 0 (§4 #4). No shared/local PG used; no credentials provisioned, sought,
  or stored by the integrator.

## 8. Remaining gaps / blockers / Owner decisions

1. (MCP2/M3, from workstream, unchanged) T2 owner-DB run: run the exact
   commands in `plans/evidence/wu-mcp2/t2-blocked-v1.log` from repo root with a
   Neon binding provisioned; fill log slots `t2-tools-v1.log` + `t2-mcp-v1.log`.
2. (MCP2/M3, from workstream, unchanged) T3 real-client run: `task dev:bind` +
   `dev:serve-init`, then `task mcp:t3-agent:setup/check/run` with
   `MCP_T3_MODEL=<cheapest provider/model>`, then `task mcp:t3:clean`. One real
   client (opencode 1.19.6) + in-memory protocol conformance is the recorded
   floor; a second client (claude) is desirable.
3. (BC/M5, from workstream, unchanged) K3-tx atomicity gap BLOCKS rows 6, 19
   (+ cancel-evidence sub-parts of 11, 23). Owner decision required: SS3.7.6
   ADR ratifying (A) kernel-owned `minirun_grants` table + Grant/Revoke API
   (recommended) or (B) optional tx-capable K3 extension required at the cancel
   boundary. Full record: `plans/evidence/wu-bc/k3-tx-gap.md`.
4. (BC/M5, NEW from WU-INT) `TestItemSingleChargeMemory` flakes at ~12%
   (`-race`) / ~47% (no-race) in single-test isolation (§4.1, logs
   `int-kernel-t1-v1.log`, `int-flake-norace-v1.log`, `int-flake-race-v1.log`).
   Owner decision: return to the owning unit for a determinism fix (test-only
   preferred) and re-proof of row 16 on the Memory leg. Integrator did not
   touch workstream code per protocol.
5. (BC/M5, from workstream, unchanged, non-blocking) Admit `SpecRaw` CLI wiring
   lives in forbidden `cmd/studio` + `deploy/` — needs the owning unit's
   one-line `opts` addition (callers: `cmd/studio/appreview.go`
   `goCheckOptions`, `deploy/broker.go`).
6. (BC/M5, from workstream, unchanged, non-blocking) `kernel/dryrun/dryrun_test.go`
   policy-wiring lines are cross-boundary (D1-forced, no `dryrun.go` change) —
   flagged for Owner review.

## 9. Independent integrator verdicts (exact)

- WU-MCP2 / M3: PARTIAL — T1 green in main with exact-count reproduction
  (51/4/0 MCP, 49/93/0 tools, all `-race`); T2 written-but-unexecuted and T3
  scripts-ready-but-unrun, both blocked on owner-provisioned Neon binding and
  owner-terminal model runs. M3 — REAL LOCAL AGENT LOOP COMPLETE is NOT met:
  the loop has no database or real-client evidence yet.
- WU-BC / M5: BLOCKED — rows 6, 19 missing + rows 11, 23 partial
  (cancel-evidence sub-parts), K3-tx Owner decision outstanding (§8.3); PLUS
  the §4.1 Memory-leg flake downgrades T1 to FLAKY, so the "all green" premise
  no longer holds even for the shipped rows. M5 — B/C RUNTIME COMPLETE is NOT
  met. No gap moves to WU-RTD.
- Overall: NO overall success claimed — neither gate is complete. The merge
  itself is clean (ownership-disjoint, byte-identical, no conflicts, no
  hand-merging) and every runnable suite was re-run in main with versioned
  logs; remaining work is the six Owner items in §8.

