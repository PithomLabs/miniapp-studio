# WU-BASE baseline — unified WU-MCP2 + WU-BC execution

Target: `main` @ `0a2edcaaffec1127e1178e7ae5f311dba347175a` (expected `0a2edca` — CONFIRMED, no move).
Date: 2026-12-03. Read-only: no source file modified; only this evidence tree created.

## 1. Environment record

- Branch: `main`. HEAD: `0a2edcaaffec1127e1178e7ae5f311dba347175a`.
- `git status --porcelain` (FULL): `M plans/roadmap8.3_status.md`, `?? plans/prompt74.md`, `?? plans/prompt74_plan.md` (+ this untracked evidence tree). Preserved; nothing reset/cleaned.
- Go: `go1.27.3 linux/amd64`. Taskfile: `3.48.0`.
- Docker: `kernel-pg16` Up (postgres:16-alpine), `kernel-pg18` Up (postgres:18-alpine).
- Clients: `opencode` present, `claude` present.
- Env presence only (no values sought): `TEST_DATABASE_URL`=SET, `KERNEL_TEST_DATABASE_URL`=SET, `NEON_*`=0 vars. Consequence: MCP T2 live legs skip honestly on missing `NEON_PROJECT_ID` branch binding; kernel PG legs run (local disposable containers).
- `plans/roadmap8.3_status.md` dirty delta: appended `## 2026-12-03 17:00` narrative section (~600 lines: WU-FS1A note, Prompt68.2 nine-milestone summary, planes/loops, frozen boundaries) after the WU-0 historical-record tail. No source claims altered; historical entries untouched.

## 2. Parent-diff confirmation (b06bf98..0a2edca)

`git diff --stat b06bf98..0a2edca -- kernel/ spec/ admit/ approve/ runner/ server/ store/ tools/` → ONLY `tools/register.go` (+12 additive `InputSchema` accessor) and `tools/tools_test.go` (+5/−1 truncate-list fix for migration 000046 FK). Bodies read in full; both match the WU-MCP1 report. NO kernel/spec/admit/approve/runner/server/store logic touched. Rows below therefore re-verified against unchanged code + fresh test runs.

## 3. Test commands + results (exact, this session, at 0a2edca)

| # | Command | Exit | Result |
|---|---|---|---|
| 1 | `task mcp:test` (= `go test ./mcp/ -race -count=1`) | 0 | 19 pass / 2 skip / 0 fail. Skips: `TestLiveReadDelegation`, `TestLiveTenantIsolation` — `dbenv: Neon branch metadata unset: NEON_PROJECT_ID (no project binding)` (honest skip; credentials not sought) |
| 2 | `task kernel:test` (gofmt + `go vet ./...` + `go test ./... -race -count=1` in `kernel/`) | 0 | gofmt clean, vet clean; `kerneltest` 32 top-level PASS / 0 fail / 0 skip, `-race` green; `dryrun`, `pgstore` (no-env legs) ok |
| 3 | `task kernel:test:db` (PG16 `:5546` -v + PG18 `:5547` legs) | 0 | `ok pgstore 5.6s` (PG16, 25 top-level PASS, 0 fail/skip) + `ok pgstore 5.3s` (PG18, 0 fail). Known harness gap stands: no `-race` on this leg |
| 4 | `go build ./...` | 0 | clean |
| 5 | `go vet ./mcp/ ./tools/ ./cmd/studio/` | 0 | clean |

## 4. WU-MCP1 re-verification at HEAD

- T1: RE-RUN GREEN HERE — 19/2/0 under `-race`, identical to the report. CONFIRM.
- T2: transcript carries (`task-dev-test-live-v2.log`: both live tests PASS at b06bf98); here both skip honestly (no Neon binding). Code path unchanged since (diff touches only schema accessor + truncate fix, both T2-compatible). FLAG FOR MCP2: MCP2's own T2 must re-prove claim/lease/result on disposable DB; do not treat MCP1's v2 transcript as MCP2 evidence.
- T3: transcript carries (`t3-opencode-run-v2.log`: real opencode `studio_activity_list` cycle). FLAG FOR MCP2: MCP2's T3 is a different, larger cycle (claim→heartbeat/progress→cancel ack→submit→lifecycle); MCP1 T3 proves transport+read path only.

## 5. BC 28-row re-derivation at 0a2edca (rows.md = lead; each row re-checked)

Method: parent diff proves no logic change in cited areas; each row's load-bearing claim re-grepped or re-read at HEAD (citations below), and every cited suite re-ran green in §3.

| Row | Requirement | Prior | Now | Verdict + HEAD evidence |
|---|---|---|---|---|
| 1 | B claim/lease/fencing/single winner | complete | complete | CONFIRM. Claim gate `tick.go:57-59` re-read; `CheckTick` replay body `runners.go:22-44` re-read; 16-way adopt `fences.go:144-160` re-read; green in Memory(32) + PG16/18(25) runs here |
| 2 | B bounded handler execution | missing | missing | CONFIRM. `MaxDuration` absent from all of `kernel/minirun`; `TickPolicy{Await,Lease}` only (`tick.go:13-26` re-read) |
| 3 | B duplicate invocation and replay | complete | complete | CONFIRM. `awaitOrAdopt` replay path unchanged (diff-clean); `CheckTick` bodies re-read; green here |
| 4 | B crash/restart and adoption | complete | complete | CONFIRM. `tick.adopted` emit `tick.go:145` re-read; `CheckTickRedrive` green Memory+PG here |
| 5 | B retry/exhaustion | partial | partial | CONFIRM. `tick.go` has no retry loop (only await `for` at :132); `OutcomeForClass` consumed only by `kerneltest` (grep); gaps (a)(b)(c) stand |
| 6 | B timeout/cancellation | missing | missing | CONFIRM. `RequestTickCancel` absent repo-wide in `kernel/`; no tick-control record |
| 7 | B K3 at tick entry | missing | missing | CONFIRM. Zero `authz` refs in `tick.go`; bare `actor` string (`tick.go:54-56`); `authz.Check` only in `effect.go`/`lifecycle.go` |
| 8 | B K3 before effect/revocation | partial | partial | CONFIRM. `DoEffect` pre-claim K3 `effect.go:99-101` re-read; `AtomicDecision` (`atomic.go:15-27` re-read) carries no policy/perm → mid-flight revocation gap stands |
| 9 | B rerun w/o duplicate effect | partial | partial | CONFIRM. `CheckDoEffect` tests `DoEffect` standalone; no Tick∘DoEffect composition test (grep) |
| 10 | B tenant isolation | partial | partial | CONFIRM. No cross-tenant tick/claim test (grep over `kerneltest/`) |
| 11 | B status/audit/evidence | partial | partial | CONFIRM. `tick.*` emits re-read (`tick.go:70-150`); cancel/timeout events impossible until rows 2/6/7 |
| 12 | C batch/item identity | complete | complete | CONFIRM. `itemsDigest` `minirun.go:247` re-read; `CheckBatchKeyIsolation`+`TestJoinComposition` green here |
| 13 | C bounded count/bytes/time/concurrency | partial | partial | CONFIRM. `MaxItems`+`Lease` only (`batch.go:24-36,124-150` re-read); no `MaxConcurrency`/`ItemTimeout`/`MaxDuration`; `Item.Payload []byte` unbounded |
| 14 | C cursor integrity/resume | partial | partial | CONFIRM. Versioned `Save`, `errItemDecided` path (`batch.go:236-247,309-340` re-read); no crash-between-Complete-and-save test (subtest-name scan) |
| 15 | C partial success/error policy | partial | partial | CONFIRM. `OnErrorContinue` exercised single-run only (`runners.go:168`, `evidence.go:122-135`); no Continue-resume; partial-report persistence via `Bundle.BatchReport` (`bundle.go:84-85,125`) untested for abort |
| 16 | C per-item idempotency | partial | partial | CONFIRM. `acquireItem`/`runItem` unchanged; item-level provider single-charge + duplicate-delivery tests absent |
| 17 | C crash/restart/concurrency/fencing | partial | partial | CONFIRM. `concurrent-drivers`/`crash-adopt` green here; no `runItem` renewal-failure test; PG-`-race` harness gap confirmed in `Taskfile.kernel.yml:35-40` (no `-race` flag) |
| 18 | C effect/receipt/cursor ordering | partial | partial | CONFIRM. Cursor advances on handler-nil (`batch.go:280-284`, unchanged); ordering is handler convention, unenforced |
| 19 | C cancellation | missing | missing | CONFIRM. `CancelBatch` absent repo-wide in `kernel/`; cursor states `running/completed/aborted` only in Go (`minirun.go:87-89`) AND SQL CHECK (`000003_cursors.up.sql:13`) |
| 20 | C K3 at batch entry/item boundaries | missing | missing | CONFIRM. Zero `authz` refs in `batch.go`; bare `actor` (`batch.go:130-132`) |
| 21 | C duplicate batch submission | partial | partial | CONFIRM. Replay/shape-refusal green here; conflicting-different-input concurrent submit untested |
| 22 | C tenant isolation | partial | partial | CONFIRM. Tenant-scoped keys verified; no cross-tenant cursor/`BatchReport` probes (grep) |
| 23 | C status/report/audit | partial | partial | CONFIRM. `batch.*` emits re-read (`batch.go:198-299`); cancel/timeout/revocation evidence impossible until rows 13/19/20 |
| 24 | B/C persistence/migration/adapters | partial | partial | CONFIRM (narrowed delta). Migrations `000001`-`000006` up+down present; PG16+PG18 RE-RAN GREEN HERE (closes rows.md "not re-run" caveat); remaining: PG-`-race` leg + minor raw-SQL CHECK-enforcement test |
| 25 | B/C admission/class behavior | missing | missing | CONFIRM. 0 `class` refs in `runner/interpreter.go` + `runner/admission.go`; `mom_n_pop/` holds `plans/` only; `admit.go` `minirun` refs are rule/allowlist strings only; no `Tick`/`RunBatch` consumers outside `kernel/` |
| 26 | B/C approval/review binding | missing | missing | CONFIRM. `permEntry` binds connection/paths/effect/risk/trust only (`approve.go:84-118` re-read); `RenderCard` shows no class/placement (`review.go:27-53` re-read) |
| 27 | Generated-app demonstration | N/A | N/A | CONFIRM. Excluded per §10.5 (WU-MNP); no generated Go Miniapp in tree |
| 28 | Pure-op K5/K6/K8 use | N/A | N/A | CONFIRM. 0 journal/receipt refs in `tick.go`+`batch.go`; sealed `HandlerCtx` unchanged (diff-clean) |

Counts: complete 4 · partial 15 · missing 7 · N/A 2 — identical to rows.md. Zero FLAGs; every prior classification reconfirmed at HEAD with fresh evidence.

## 6. File-ownership map reconfirmed (prompt74_plan.md §2)

- WU-BASE: `plans/evidence/wu-mcp2/`, `plans/evidence/wu-bc/`, `plans/evidence/wu-mcp2-wu-bc/` — created; this report written. No source touched: reconfirmed via `git status` (§1).
- WU-MCP2 owns: `mcp/**`, `cmd/studio/mcp*.go`, `Taskfile.mcp.yml`, `scripts/mcp/**`, `docs/local-mcp-clients.md` (append), skills catalog additions, + declared canonical-service hunks. Must not touch `kernel/**`, `spec/**`, `admit/**`, `approve/**`, `runner/**`, `miniapps/**`.
- WU-BC owns: `kernel/minirun/**`, `kernel/pgstore/**` (forward migrations only), `kernel/kerneltest/**`, `kernel/authz/**` (extend only if no K3-tx gap), `spec/**`, `admit/**`, `approve/**`, `runner/**`, `Taskfile.kernel.yml` (race leg). Must not touch `mcp/**`, `server/**`, `store/**`, `miniapps/**`, `skills/**`.
- Shared-file protocol: `Taskfile.yml`, `go.mod`/`go.sum`, `cmd/studio/main.go`, `cmd/studio/dev.go`, `tools/register.go` — MCP2-only if needed, declared hunks; BC touches none. No overlap exists at baseline (no implementation started).

## 7. Read record

Fully read: `plans/prompt74.md`, `plans/prompt74_plan.md`, `plans/prompt68.2_exec_plan2.md` (all 107 lines), `plans/evidence/wu-mcp1/report.md`, `plans/evidence/wu-bc-verify/rows.md`, `docs/adr/0002-mcp-boundary.md`. Read `plans/prompt68.2_plan.md` §§4.2–4.7, §8, §10 (incl. 10.5 matrix), §13 WU-MCP2/WU-BC cards, §15, §16 (+§§11,17,18.3 for gate context).

## Verdict

**BASELINE COMPLETE.** HEAD `0a2edca` confirmed; all suites green (MCP T1 19/2/0 `-race`; kernel Memory 32/0/0 `-race`; PG16+PG18 25/0/0 each; build+vet clean); 28/28 BC rows re-derived (4/15/7/2, zero flags); MCP1 T1 re-verified with T2/T3 carry-over flagged for MCP2 re-proof; ownership map reconfirmed; no blockers for WU-MCP2/WU-BC entry.
