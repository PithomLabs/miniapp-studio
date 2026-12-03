# Prompt74 Execution Plan — Unified WU-MCP2 + WU-BC

**Mandate:** `plans/prompt74.md` (single execution set, two
independently gated workstreams: M3 MCP2, M5 BC).
**Authority order:** Roadmap8.3 frozen → Owner decisions →
`prompt68.2_plan.md` → `prompt68.2_exec_plan2.md` → source/tests at
target commit → status docs as leads only.
**Target:** `main` @ `0a2edca` (reconfirmed 2026-12-03; plan-time
baseline was `b06bf98` — §1 records the delta).

## 1. Baseline delta at 0a2edca (verified, not assumed)

- `git diff --stat b06bf98..0a2edca`: 99 files, +16628/−6. The ONLY
  changes under `kernel/|spec/|admit/|approve/|runner/|server/|
  store/|tools/` are `tools/register.go` (+12, additive `InputSchema`
  accessor) and `tools/tools_test.go` (+5/−1, truncate-list fix).
- Consequence: the WU-BC 28-row verification (`rows.md` at b06bf98:
  4 complete / 15 partial / 7 missing / 2 N/A) carries forward
  structurally; WU-BASE still re-runs every cited suite at 0a2edca
  before any row is relied upon.
- WU-MCP1 committed as implemented (T1 19 pass, T2 closed
  owner-terminal, T3 closed opencode). WU-BASE re-runs its T1 suite
  at 0a2edca; T2/T3 transcripts carry as evidence (leads, re-proven
  where MCP2 depends on them).
- Worktree at plan time: `M plans/roadmap8.3_status.md`,
  `?? plans/prompt74.md` (+ this plan when written). Near-clean;
  preserve both.
- Environment: Go 1.27.3, Taskfile 3.48.0, docker with
  `kernel-pg16`/`kernel-pg18` RUNNING, `opencode` + `claude`
  installed. NO `TEST_DATABASE_URL`/`NEON_*`/`KERNEL_TEST_DATABASE_URL`
  in agent env (must not be sought; see §4 decision trees).
- Transport: stdio default per ADR-0002 (opencode 1.19.6, claude
  2.1.233 proven); T3 harness exists (`Taskfile.mcp.yml`,
  `scripts/mcp/t3-*.sh`, `docs/local-mcp-clients.md`).

## 2. Work units and file ownership (rule 8)

| Unit | Owns (exclusive write) | Must not touch |
|---|---|---|
| WU-BASE (read-only) | `plans/evidence/wu-mcp2/`, `plans/evidence/wu-bc/`, `plans/evidence/wu-mcp2-wu-bc/` (create + baseline report) | all source |
| WU-MCP2 | `mcp/**`, `cmd/studio/mcp*.go`, `Taskfile.mcp.yml`, `scripts/mcp/**`, `docs/local-mcp-clients.md` (append), skills catalog entries (read-only additions), + DECLARED canonical service additions (listed in start report) | `kernel/**`, `spec/**`, `admit/**`, `approve/**`, `runner/**`, `miniapps/**` |
| WU-BC | `kernel/minirun/**`, `kernel/pgstore/**` (forward migrations only), `kernel/kerneltest/**`, `kernel/authz/**` (use; extend only if K3-tx gap absent), `spec/**`, `admit/**`, `approve/**`, `runner/**`, `Taskfile.kernel.yml` (race leg) | `mcp/**`, `server/**`, `store/**` (Studio-side), `miniapps/**`, `skills/**` |
| WU-INT | merge + `plans/evidence/wu-mcp2-wu-bc/report.md` + `roadmap8.3_status.md` dated reconciliation appendix | source except mechanical merge |

Shared-file protocol: `Taskfile.yml` (include lines), `go.mod`/
`go.sum`, `cmd/studio/main.go` (dispatch), `cmd/studio/dev.go`
(registry lines) — MCP2 owns if needed and declares exact hunks in
its start report; BC adds NO dependencies and touches NONE of these
(a BC need here is a §9 ownership stop). `tools/register.go`:
MCP2-only. Overlap detected at merge → stop, report, serialize;
never concurrent same-file edits.

## 3. WU-MCP2 (§5) — entry: WU-BASE MCP1 confirmation

1. Verify the canonical Studio authorization path + K2/K3 authority
   (`grants.Store.Evaluate` and acceptance state) from source. If
   unresolved → implement + test fail-closed, NO write path, report
   as §9 blocker.
2. Implement §4.7 matrix FIRST (all three key classes incl.
   owner-control tools IF canonical ops exist — resolve from source:
   `conversation.create`, `message.send`, `build.create`,
   `build.cancel`; if a canonical op is absent, fail-closed + report,
   do not invent authorization), then the six `agent.*` ops per
   §§4.2–4.3 (canonical services only, no MCP SQL/Neon, no parallel
   queue; gateway-owned builds unclaimable).
3. Invariants: atomic single-winner claim, server-derived identity,
   lease generation/fencing, bounded heartbeat/backoff, stale-gen
   denial, exact-duplicate replay vs conflicting-duplicate reject +
   audit, intake/verification routing, Owner-requested cancel +
   agent ack, no Owner impersonation/self-answer/build/approve/merge/
   deploy; owner-control credentials never in agent env.
4. T1: auth/state/fencing/idempotency/adversarial denial, `-race`.
   T2: disposable DB claim/lease/result/lifecycle (see §4 tree).
   T3: REAL client full cycle claim→heartbeat/progress→cancel
   observe/ack→submit→lifecycle advance (see §4 tree). Mocks alone
   fail M3. Duplicate replay/conflict proof mandatory.

## 4. Environment decision trees (no stalling, no credential seeking)

- **MCP2 T2:** attempt repo-harness disposable DB first
  (`testdb` convention). If a Neon branch binding is required and
  env is absent → T2 BLOCKED; deliver exact owner-terminal command
  + versioned log slot in `plans/evidence/wu-mcp2/`; M3 stays open.
  T1 + local proofs still complete.
- **MCP2 T3:** attempt headless `opencode run` with project MCP
  config reusing `scripts/mcp/t3-*.sh` (cheapest configured model,
  bounded prompts, record usage; restore/remove all client config
  afterwards per the WU-MCP0 removal protocol). If client auth or
  MCP execution is unavailable → T3 BLOCKED + exact owner runbook;
  M3 stays open. Second client (claude) desirable; if unavailable,
  one real client + protocol conformance + recorded limitation.
- **BC T2:** `kernel-pg16/18` running → full PG16+PG18 legs via
  Taskfile-first targets; CLOSE the known harness gap by adding
  `-race` to the PG leg, or record a technically justified
  alternative before claiming M5 (prompt74 §6, normative).
- Every skip: exact reason, counted NOT RUN/BLOCKED, never PASS.

## 5. WU-BC (§6) — entry: WU-BASE matrix

Step 1 (no code): re-derive all 28 §10.5 rows at 0a2edca with
row-by-row evidence; expected carry-forward 4/15/7/2 modulo
re-runs, but NOTHING is assumed — prior classifications are leads.
Step 2: implement ONLY verified gaps, in dependency order:
(a) K3 entry gates B+C + revocation rechecks (rows 7, 20, 8);
(b) durable cancel B+C in minirun/cursor layer only (rows 6, 19;
§10.2 verbatim; K5/K6 vocabularies frozen — any pressure to change
them is an immediate §9 stop); (c) MaxDuration/deadlines/bounds,
sequential C (rows 2, 13); (d) class binding spec/manifest/
PermissionsOf/approval/review + A-interpreter refusal (rows 25,
26); (e) close partials (5, 9, 10, 11, 14, 15, 16, 17, 18, 21, 22,
23, 24) with adversarial tests; (f) forward migrations only.
T1 Memory + adversarial `-race`; T2 PG16+PG18 (+race leg per §4);
T3 N/A (runtime boundary; generated-app row stays WU-MNP).
M5 requires EVERY applicable row independently source-verified +
green across Memory/PG16/PG18/race. B/C gaps never move to WU-RTD;
K3-tx atomicity gap → stop that slice + document (no TOCTOU
workaround); Studio `build.cancel` vs Miniapp cancel never
conflated (separate domains §2.2).
Gate vocabulary: `B/C RUNTIME COMPLETE` only; never unqualified
"B/C complete".

## 6. Integration, evidence, report

- Vehicle: isolated worktrees for WU-MCP2 and WU-BC (parallel);
  shared checkout for WU-BASE (read-only) and WU-INT (merge).
  NO commits anywhere; merge by enumerating worktree diffs and
  applying to the main checkout (ownership makes this
  conflict-free; any same-file overlap → §9 stop, serialize).
- Evidence: `plans/evidence/wu-mcp2/`, `plans/evidence/wu-bc/`
  (per-unit bundles per §15: SHA, files, commands+exits,
  pass/fail/skip counts, T1/T2/T3, adversarial tests, migrations,
  redaction scans, gaps); roll-up
  `plans/evidence/wu-mcp2-wu-bc/report.md` per prompt74 §10 with
  independent M3/M5 verdicts (`M3 — REAL LOCAL AGENT LOOP
  COMPLETE` / `M5 — B/C RUNTIME COMPLETE` / `BLOCKED` / `PARTIAL`).
- Versioned `.log` for every terminal command; Taskfile-first for
  all repeatable ops; affected-tests-only with justification.
- Close with a source-verified dated reconciliation appended to
  `plans/roadmap8.3_status.md` (no history rewrites).

## 7. Ask/stop triggers (ONLY these reach the Owner)

Prompt74 §9 verbatim: frozen Kernel/Roadmap8.3 change needed; K3
not enforceable atomically; shared-file ownership conflict; required
credential/live env unavailable; new primitive/adapter/engine or
unauthorized public contract change needed; unexplained/unsafe test
failure. Per §3: ordinary implementation choices → decide
conservatively, record, continue. One workstream's blocker never
stops the other. Each blocker: source location, invariant, attempted
resolution, evidence, smallest Owner decision required.
Out of scope (stop, do not drift): WU-GEN/WU-MNP/WU-RTD-impl/WU-SBX/
Box/unrelated cleanup/issues/trackers.
