# Prompt68.2 Execution Plan (planning-only)

**Parent plan:** `plans/prompt68.2_plan.md` (implementation-planning baseline, pending Owner acceptance)
**Repo:** `/home/chaschel/Documents/go/miniapp-studio`
**Authorization:** Planning only. This document sequences and gates execution; it authorizes nothing. Each work unit still requires separate explicit Owner authorization before any code change, migration, credential, live, commit, push, or deploy action.

---

## 1. What this document is

`prompt68.2_plan.md` defines *what* to build (§§4–13) and *how each unit is shaped*. This document defines *how to execute it*: baseline truth, phase order, per-unit entry/exit gates, evidence handling, parallelism rules, and stop conditions. It adds no scope. Where the two appear to conflict, `prompt68.2_plan.md` §0.1 authority order wins, and this document must be amended rather than worked around.

## 2. Baseline record (captured 2026-12-03, read-only)

- Branch of record: `main` @ `b06bf98`. **Reconfirm HEAD at implementation start**; if HEAD moved, re-verify §3 inventory claims at the new commit before scheduling work (§0.3 evidence rule).
- Worktree: 1 modified file (`plans/roadmap8.3_status.md`) + 6 untracked planning docs (`prompt68*.md`, `prompt68_plan_review.md`). All prompt68-related; preserve byte-identical. No implementation worktree dirt.
- Absent paths (confirm gaps, not findings): `docs/adr/`, repo-root `go-plane-prereqs.md`, `mcp/`. `miniapps/` contains only `mom_n_pop` (planning docs per prior inventory).
- Local toolchain: Go 1.27.3, Taskfile 3.48.0.
- Local coding-agent clients installed: `opencode`, `claude`, `amp`. WU-MCP0 can therefore target a primary + second client for real-client compatibility without new installs (versions/config to be recorded in `docs/local-mcp-clients.md` at execution time).

## 3. Phase structure (maps to milestones M0–M9)

Execute in four phases. A phase's exit gate must be met before the next phase's authorization is requested, except where §16 explicitly permits parallelism.

### Phase A — Baseline truth (M0) + MCP boundary (M1)

Units: **WU-0**, **WU-MCP0**. No dependencies. May run in parallel.

- WU-0 exit: N3 note at repo root (verbatim from memory record); `geninput`/`genbuild` call-graph proof + D4 disposition recorded; `roadmap8.3_status.md` corrected only where source-verified. Evidence: file diffs + grep/call-graph transcripts.
- WU-MCP0 exit: MCP boundary ADR in `docs/adr/`; transport decision grounded in a disposable spike against ≥1 real local client (`opencode`/`claude` present); `docs/local-mcp-clients.md` with exact versions, config, auth behavior, smoke test, removal instructions; T3 transport proof recorded.
- Gate M0+M1 before any MCP code (rule §16.1).

### Phase B — MCP read + pull dispatch (M2, M3)

Units: **WU-MCP1** then **WU-MCP2** (strict order per §§16.1–16.2).

- WU-MCP1 exit: read-only tools + `skills.list/get` over canonical services; read-only key cannot mutate (adversarial tests); redaction/pagination/tenant isolation proven; real-client context query passes (T3).
- WU-MCP2 exit: full §4.7 actor × tool matrix enforced with adversarial denial tests (wrong tenant/build/generation, cross-assignment ack, owner-attributed attempts, self-answer, approve/merge/deploy unreachable); real local agent completes claim → heartbeat/progress → cancel-observe/ack → submit-result → lifecycle-advance cycle (T3); exact-duplicate replay vs conflicting-duplicate rejection proven.
- M3 is the first "real agent in the loop" proof. Do not start WU-GEN until M3 evidence exists (§16.3).

### Phase C — Platform path: generation, secrets, introspection, skills, B/C runtime (M4–M7)

Units: **WU-GEN** (needs M3), **WU-SEC**, **WU-INT** (needs WU-MCP1), **WU-SKL** (needs WU-MCP1; execution example needs WU-MCP2), **WU-BC** (independent; may run alongside all of Phase B/C per §16.4).

- WU-GEN exit: real local agent turns an approved digest-bound spec into a collected, admitted Go Miniapp artifact; no secrets in agent env; digests approval-bound (T3: real agent + real harness path).
- WU-SEC exit: fresh generated app completes setup→doctor→validate→plan→dry fly-sync with fixture values; `git status` + log redaction scans prove zero value leakage. `fly-sync` targets Fly App/Machine only — never labeled Sandbox.
- WU-INT exit: §7 example queries return contracted shapes over registered connections with read-only grants, bounds, redaction, audit; external cron reports `unknown` unless telemetry is explicitly connected; dev-scope only.
- WU-SKL exit: skill format spec + digest/provenance validator + one multi-skill DAG example executed as bounded invocations with evidence; catalog discoverable via WU-MCP1 tools.
- WU-BC exit: **every applicable §10.5 runtime row** re-derived from source/tests at the target commit and complete on Memory + PG16 + PG18 + `-race`, including K3 entry gates (D1 default: enforce), durable tick/batch cancellation in `minirun`/cursor layer only (D2 default), MaxDuration/deadline bounds, class binding (spec/manifest/PermissionsOf/approval/review), and the adversarial matrix (overlap, crash/adopt, stale-writer zero-write, revocation, cancel races, UNKNOWN reconciliation, tenant isolation). Forward migrations only; shipped files untouched.
- M5 (`B/C RUNTIME COMPLETE`) is computed **only** from §10.5 runtime rows. It does not wait for WU-GEN/WU-SEC/WU-INT/WU-SKL/WU-MNP.
- M7 (WU-MNP A/B/C demo) needs WU-GEN + WU-BC + WU-SEC + WU-INT + WU-SKL; D labeled planned/not-implemented until WU-RTD is implemented.

### Phase D — Class D design finalization + optional Sandbox (M8, M9)

Units: **WU-RTD (design only)**, **WU-SBX (optional, separate auth)**.

- WU-RTD design may proceed in parallel with WU-BC at any time. **Implementation** requires: M5 complete + verified WU-KEFFECT/WU-RTB/C + frozen-boundary fit + separate explicit Owner authorization. Never gated on WU-MNP.
- WU-SBX requires: WU-GEN admission/digest contract + verified Sandbox provider capability (ephemeral run, limits, isolation, network policy, evidence retrieval, teardown, scoped secret mechanism or explicit no-secrets mode) + separate Owner authorization. Fixture-only default; Fly App secrets never substituted.

## 4. Per-unit execution cards

Common contract for every unit (from §13 + §15): target commit SHA + dirty-worktree summary recorded first; exact files changed mapped to the unit; commands + exit statuses; pass/fail/skip counts with every skip explained; T1/T2/T3 result or explicit N/A-with-reason; migration/DB evidence where applicable; adversarial tests named with the invariant each proves; redaction scan where secrets involved; gaps/decisions listed; no green claim from partial runs. Rollback per §13 (docs revert / route disable / generator removal / grant revoke / per-change revert; schema changes need forward-safe rollback, no destructive data loss).

| Unit | Entry conditions | T1 / T2 / T3 | Exit = Milestone |
|---|---|---|---|
| WU-0 | None | T1 docs audit / T2 N/A / T3 N/A (no external boundary) | M0 |
| WU-MCP0 | None | T1 contract tests / T2 N/A unless disposable DB needed / **T3 real-client connect required** | M1 |
| WU-MCP1 | WU-MCP0 (ADR + transport) | T1 `-race` handler/auth tests / T2 disposable PG reads / **T3 real-client reads** | M2 |
| WU-MCP2 | WU-MCP1 | T1 state/auth/idempotency/fencing/denial `-race` / T2 disposable claim/result/lease / **T3 real-agent full cycle** | M3 |
| WU-GEN | WU-MCP2 | T1 contract/admission / T2 disposable local-DB build+tests / **T3 real-agent generation+submission** | M4 |
| WU-SEC | None (live `wizard.Scaffold` path; not D4) | T1 parser/registry/security / T2 N/A unless disposable app DB / T3 interactive setup in clean temp workspace (no live Fly mutation) | M6 (part) |
| WU-INT | WU-MCP1 | T1 view/handler/security / T2 read-only PG16/PG18 + Studio test DB / **T3 real-client queries local test Miniapp** | M6 (part) |
| WU-SKL | WU-MCP1 (+WU-MCP2 for exec example) | T1 schema/digest/permission / T2 N/A / T3 real-client skill retrieval + one bounded fixture task | M7 (part) |
| WU-BC | None (parallel-safe) | **T1** Memory conformance/adversarial `-race` / **T2** PG16+PG18 migrations/adapter/isolation/cancel/recovery / T3 N/A (runtime boundary; generated-app integration is WU-MNP) | **M5** |
| WU-MNP | WU-GEN+WU-BC+WU-SEC+WU-INT+WU-SKL | T1 unit / T2 disposable PG16/PG18 / **T3 real-agent generation + fixture execution** | M7 |
| WU-RTD | Design: none (parallel OK). **Code: M5 + verified WU-KEFFECT/WU-RTB/C + boundary fit + separate Owner auth** | Per §15 at implementation time | M8 (design now; demo after impl) |
| WU-SBX | WU-GEN + admission/digest + verified provider capability + separate auth | T1 policy/binding / T2 N/A unless app PG needed / **T3 real ephemeral Sandbox run** | M9 |

## 5. Cross-cutting execution rules

1. **Per-unit authorization.** Owner authorizes work units explicitly, individually or as a named set. A phase assignment is not blanket authorization; stop at each unit boundary and report.
2. **Evidence bundle.** Every unit completion report follows §15 verbatim (SHA, files, commands, counts, tiers, migrations, adversarial tests, redaction scans, gaps). Store transcripts under `plans/evidence/<unit>/` (new directory; keep it outside implementation trees).
3. **Gate vocabulary.** Use only `B/C RUNTIME COMPLETE`, `A/B/C GENERATED-APP DEMO COMPLETE`, `ALL-FOUR-CLASS DEMO COMPLETE`. Never unqualified "B/C complete".
4. **Frozen-boundary stop rule.** Any step appearing to need a K5/K6 outcome change, new primitive, second adapter, frozen-roadmap change, or public Kernel contract change → stop that unit immediately, document the precise gap, prepare ADR/Owner decision. No local-convenience workarounds.
5. **No silent scope moves.** B/C gaps stay in WU-BC (never WU-RTD); approval/merge/deploy stay out of MCP; post-handoff monitoring stays out of WU-INT; Sandbox secret injection stays unproven until WU-SBX proves it.
6. **Worktree hygiene.** Reconfirm HEAD + dirty inventory at each unit start; preserve the 6 planning docs and the `roadmap8.3_status.md` modification; no destructive Git; Taskfile-first commands for all repeatable operations.
7. **Preemption order inside WU-BC.** Re-verify §10.5 rows first (step 1) before writing code — several rows may flip to complete on re-verification alone, shrinking the implementation delta. Record row-by-row evidence.

## 6. Assumptions, risks, open items

- Assumption: `main` remains the branch of record; Owner acceptance of `prompt68.2_plan.md` as baseline precedes any implementation authorization.
- Assumption: `opencode` (primary) + `claude` (second) are acceptable WU-MCP0 targets; versions pinned at execution. If the Owner prefers a different client set, say so before WU-MCP0.
- Risk: WU-BC row re-verification may surface larger deltas than §10.5 implies (several rows are "reported" rather than re-opened). Mitigation: step-1 verification gate before any WU-BC code.
- Risk: Fly Sandbox provider capability may not exist (WU-SBX T3). Mitigation: capability proof precedes implementation; unsupported/deferred is an accepted outcome.
- Open (non-blocking): exact `miniapps/mom_n_pop/` target layout for WU-MNP (decide in WU-GEN, keep planning docs separate from generated code).
- No routine Owner questionnaire. The D1–D5/D7 defaults in §1.3 stand unless explicitly overridden.

## 7. First actions after GO (concrete)

1. Owner authorizes a first unit set (recommended: WU-0 + WU-MCP0; optionally WU-BC verification step 1 in parallel).
2. Agent reconfirms HEAD + worktree inventory, records target SHA, and opens the cited sources/tests at that commit.
3. WU-0: place N3 note, prove `geninput`/`genbuild` call graph, reconcile status doc only where verified → report + stop.
4. WU-MCP0: write ADR, run disposable transport spike against real client(s), record `docs/local-mcp-clients.md` → report + stop.
5. Owner reviews evidence, then authorizes the next unit(s).
