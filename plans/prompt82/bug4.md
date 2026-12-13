Bug4 run finished: T2 exit=1 (2 shards), decision1 exit=0 (all 5 shards). The bug3 machinery (derived ceiling, leg independence, complete transcripts) all worked — what failed is new, introduced by the bug3 compile-dedup itself. Below is a paste-ready architect prompt grounded in the exact v2 transcript, plus the owner-directed machine upgrade already applied.

---

## Architect prompt (copy/paste)

```
You are the reviewing architect (independent of the implementer) for Miniapp
Studio v0.2.0 G6. Diagnose the v2 same-region Fly run below at root cause
and specify fixes. DO NOT write code — diagnosis + fix specification only.
Inspect source/transcripts yourself; do not trust summaries.

NO BAND-AIDS: no timeout/ceiling inflation without measured duration model;
no sleeps/retry-until-pass; no weakened/skipped assertions; fixes at the
owning component; every claim reproducible from transcript lines or local
fixtures. Sequential shards on the shared scratch branch stand. One owner
Taskfile invocation stands. Leases/test semantics stand (bug3 §4).

CONTEXT
- Worktree /home/chaschel/Documents/go/worktrees/studio-v02-impl, branch
  vision/v02-impl, candidate eae786fef2b88a3e95c87c26ddcc41908cbfb985
  (pushed; machine clones origin at fingerprint). Bug3 remediation in
  5213098/4143acf/bc5046b; diagnosis g6-bug3-diagnosis-v1.log.
- Runner: scripts/hosted-runner/{dispatch,remote-run,lib,neon-lib}.sh,
  scripts/kernel/shards.py (single -race binary model, bc5046b),
  scripts/live/decision1.py (same model, no -race), scripts/g6/hosted-neon.sh.
- Transcripts: plans/evidence/v0-2-0-impl/hosted/neon-03-fly-dispatch-v2.log
  (wrapper) and neon-03-kernelt2-fly-v2.log (1019 lines, COMPLETE first
  streamed capture: remote section lines ~25-1000).

RUN ANATOMY (UTC 2026-12-12, verified in transcript)
- Wrapper 19:58:13Z; machine kleg-20261212T195813Z wait-start 19:58:47Z;
  vm=performance-4x mem=8192MB (bug3 default ALREADY applied), image
  golang:1.27.3-bookworm@sha256:dc0963f3... ceiling=2890s header present.
- 19:58:58 vercheck-done (11s; pinned toolchain, no download).
- Guard binary build -> T2-start phase 19:59:25 (guard compile ~26s @4x,
  cf. 185s link + 290s vet @1x in v1). Peak RSS lines printed
  "unavailable (/usr/bin/time missing)" in BOTH runners (golang image
  has no /usr/bin/time — bug3 §2 measurement spec unmet in-machine).
- T2 shards 19:59:25-20:04:28 (~303s): shards 2-7,9 exit=0; shard 1
  exit=1, shard 8 exit=1 (signatures below). RUNNER_T2_EXIT=1.
- D1 20:04:28-20:06:45 (~137s incl. 2 builds): all 5 shards exit=0,
  RUNNER_D1_EXIT=0. Machine wall total ~8min (v1: 46min killed at ceiling).
- Completeness assertion WORKED: "T2 shards 9/9, D1 shards 5/5 present";
  per-leg verdicts recorded independently (T2 fail did not discard D1
  pass and vice versa). Interim polling sections present in transcript.
- COSMETIC PARSE BUG: wrapper shows "leg kernel:test:db (fly): exit=11"
  and "exit=00" — dispatch.sh verdict echo uses
  ${t2:+exit=$t2}${t2:-NOT RUN} double-expansion (exit=1 + "1").
  Overall exit codes were correct (AND logic on raw values); the
  printed leg lines are wrong-looking. Confirm mechanism from source.

FAILURES (verbatim signatures)
1. TestAdoptSQLUsesDBTime (0.00s): pgstore_test.go:136
   "open pgstore.go: no such file or directory". Unit test reading
   pgstore.go source relative to cwd.
2. TestDownThenMigrateConverges (0.47s): migrate_down_test.go:34
   "read migrations/000008_rls.down.sql: open migrations/000008_rls.down.sql:
   no such file or directory". Reads migrations/ relative to cwd.
Context: both passed for the suite's whole history under `go test`
(cwd = package dir kernel/pgstore). Bug3 dedup execs the test binary
directly with cwd=kernel_dir (scripts/kernel/shards.py run loop).
Hypothesis to prove/refute: cwd contract change, not test regressions.
decision1.py execs with cwd=t1 (module root) — same latent class;
D1 passed this run, but durable/river tests with package-relative
reads would fail identically if added. Inventory ALL relative-path
reads in pgstore/durable/river/kerneltest suites (grep evidence).

DIAGNOSE (verdict + mechanism file:line + fix spec + acceptance per item)
1. CWD REGRESSION. Owning component choice: (a) runners exec binary
   with cwd=package dir (kernel/pgstore resp. t1/durable|river) —
   restores go-test contract exactly; (b) tests resolve via
   runtime.Caller — touches many call sites, changes long-stable
   tests for a runner convenience. Evaluate (a) vs (b) incl. hidden
   assumptions (testdata/, fixture files, -testdata flags) across ALL
   THREE packages; specify the inventory method (grep patterns) the
   implementer must run and its expected hit list. Acceptance: local
   binary-exec reproduction RED (exec from kernel/ fails both tests),
   GREEN from package dir; full memory lane unaffected.
2. VERDICT ECHO BUG. Confirm double-expansion mechanism; fix spec for
   the leg lines (single expansion; NOT RUN when marker absent);
   fixture: extend verdict-fixture.sh to assert printed leg lines for
   (0,0), (1,0), (124,absent) marker combos. Note overall exit was
   correct — classify severity honestly (evidence defect, not verdict).
3. PEAK-RSS MEASUREMENT GAP. /usr/bin/time absent in golang image
   (both runners printed unavailable): bug3 §2 acceptance unmet
   in-machine. Options: python resource.getrusage(RUSAGE_CHILDREN)
   delta in runners (no image dep) vs procps in custom image vs drop
   measurement. Recommend one; note getrusage semantics (max of
   children, not per-build if multiple builds per process — design
   per-build deltas or per-build subprocess isolation).
4. WALL-COLLAPSE EXPLANATION + RE-DERIVATION. Same-region T2 went
   1553s (v1, go-test model, 1x) -> ~303s (v2, binary model, 4x).
   Itemize from the COMPLETE v2 transcript per-test durations:
   how much is dedup (per-shard go-test tool/vet/link overhead x9),
   how much is 4x hardware, how much was misattributed in bug3 §4's
   "sleep floor"? Re-derive per-leg budgets + outer ceiling from v2
   measured sums with stated margin (current 2200/450/2890 may now be
   ~5-7x over-provisioned — is that acceptable hang protection or
   owner-wall waste? state the tradeoff arithmetic). Also: shards.json
   bins derive from DIRECT-mode durations — same-region shard sums now
   ~30s each; does rebinning matter given leg total ~300s, or is bin
   granularity now only failure-isolation value? Recommend.
5. MACHINE SIZE (owner-directed upgrade already applied post-run:
   dispatch defaults performance-4x/8192 -> performance-8x/16384).
   Validate or refute with v2 data: guard compile was ~26s @4x —
   what does 8x buy (compile ~15s?) vs cost (~2x per-second)?
   If refuted, spec the revert (default back to 4x) with the numbers
   that would change your mind (e.g. compile >180s trigger from bug3).
   Include: does 8x change any timing-sensitive test determinism
   (CPU contention, parallel GC) vs 4x/1x baselines?
6. RESIDUAL HYGIENE. Scan the complete v2 transcript for anything
   else anomalous (interim sections sane? leak check clean? secret
   removal + machine-gone lines present? header budgets line
   accurate post-upgrade?). List defects found with severity, or
   state clean per check.

DELIVERABLE per item: verdict (production/test-fixture/harness-budget/
observability/environment), mechanism with file:line, discriminating
evidence, fix specification at owning component, duration model where
budgets involved, acceptance gates (local binary-exec RED->GREEN for
item 1 incl. inventory; verdict fixture extensions; rerun = one owner
invocation, complete transcript, independent verdicts, cleanup
verified), non-goals, owner decisions needed (VM class re-confirmation
belongs here).
```

---

## Execution plan after the architect replies

1. **Machine upgrade (already applied by owner direction)**: `dispatch.sh` defaults `performance-4x`/8192 → `performance-8x`/16384 (env override retained; audit green). Architect item 5 validates or specs the revert — no silent double-down.
2. **cwd fix** per item 1 spec (expected: runners exec from package dirs + inventory grep recorded in evidence), local binary-exec RED→GREEN on both named tests, full memory lane unaffected.
3. **Verdict-echo fix** + extended verdict fixture (marker combos incl. printed-line assertions).
4. **Peak-RSS** per item 3 (expected: `getrusage` in runners, per-build deltas, no image dep), proven locally (lines present).
5. **Ceiling/budget re-derivation** per item 4 arithmetic in code comments (measured v2 sums × stated margin) — no naked numbers.
6. **Fixture/local gates**: `bash -n`, `hosted:audit`, `wait-test`, `tally-test` (+extended fixtures), guards, `framework:check` EXIT 0; push (fingerprint); owner single `task g6:hosted-neon` rerun; verify complete transcript + independent verdicts + cleanup; freeze-record update + Prompt39-equivalent commission; stop (no merge/tag/release).
