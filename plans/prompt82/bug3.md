## What actually happened (from the transcript)

The run **did not fail a test — it was killed by its own outer ceiling**:

- 18:34:57Z machine launched (`shared-cpu-1x`/1024MB, iad) → 2700s ceiling = **19:19:57Z**
- 18:35–18:45 cold compiles: toolchain download, vercheck, vet warmup (~5m), guard compile (~3m)
- 18:45:17–19:11:10 **T2: all 9 shards PASS** (`RUNNER_T2_EXIT=0`) — 26 min same-region (sleep-bound semantics, not RTT)
- decision1 then ran *fast* per-test (Completes 2.56s, RestartRecovery 7.14s, SignalWake 6.44s vs 465s cumulative direct) but its cold t1 compile pushed it past 19:19:57 → `wait failed (124)`, machine destroyed mid-`TimerSweepWakes`. Verdict for decision1: **NOT RUN**, not failed.
- Two defects hid this: the fetched remote log section is only ~100 lines (fly-logs tail window — shards 1–8 output lost), and my g6 marker grep anchored `^RUNNER_` against timestamp-prefixed lines, printing the misleading "infrastructure failure before remote legs."

## Fly upgrade research (live `fly platform vm-sizes`)

| Size | CPU | RAM (default) | Note |
|---|---|---|---|
| shared-cpu-1x (current) | 1 shared | 256MB (we override 1024) | compile-throttled, noisy |
| shared-cpu-8x | 8 shared | 2048MB | cores cheap, RAM tight for parallel `-race` links |
| performance-1x | 1 dedicated | 2048MB | |
| **performance-2x** | **2 dedicated** | **4096MB** | sweet spot candidate |
| performance-4x | 4 dedicated | 8192MB | compile parallelism ×4 |

Upgrade fixes the ~10.5 min compile phase (→ est. 3–4m at 2x, ~2m at 4x) — **not** the 26 min sleep floor, and not the ceiling arithmetic that actually killed the run. Hence the architect prompt:

---

## Architect prompt (copy/paste)

```
You are the reviewing architect (independent of the implementer) for Miniapp
Studio v0.2.0 G6. Diagnose the same-region Fly run below at root cause and
specify fixes. DO NOT write code — diagnosis + fix specification only.
Inspect source/transcripts yourself; do not trust summaries.

NO BAND-AIDS: no timeout/ceiling inflation without measured duration model;
no sleeps/retry-until-pass; no weakened/skipped assertions; fixes at the
owning component; every claim reproducible from transcript lines or local
fixtures. Sequential-shard constraint on the shared scratch branch remains
unless you prove a parallel-safe alternative.

CONTEXT
- Worktree /home/chaschel/Documents/go/worktrees/studio-v02-impl, branch
  vision/v02-impl, candidate ae30c3ccf49d2f7efb8a261f8cdcbb7274c4167a
  (pushed; machine clones origin at fingerprint).
- Bug2 remediation already landed (g6-bug2-remediation-v1.log): Fix1
  deadline classification, §1 10s leases, §2a lease-wait, §3 nine 600s-ceiling
  shards (direct-duration bins), §4 decision1 sharded -v.
- Runner: scripts/hosted-runner/{dispatch,remote-run,lib,neon-lib}.sh +
  scripts/g6/hosted-neon.sh (picker-attested DSN via JIT Fly secret).
  Transcripts: plans/evidence/v0-2-0-impl/hosted/neon-03-fly-dispatch-v1.log
  (wrapper) and neon-03-kernelt2-fly-v1.log (dispatch; remote section
  lines 25-126 only).

RUN ANATOMY (UTC 2026-12-12, all verified in transcript/live logs)
- 18:34:57 launch shared-cpu-1x/1024MB iad golang:1.27-bookworm (301MB,
  cold caches). Outer ceiling 2700s (dispatch.sh CEILING_SECS) -> 19:19:57.
- 18:35:43 go1.27.3 toolchain download; 18:37:09 PG18+TLS+stamp-host OK.
- 18:37:09-18:41:59 vet warmup (4m50s); ->18:45:04 guard go test -list
  compile (3m05s); cold distinct builds: vercheck go run, pgstore vet,
  pgstore -list testbin, per-shard -race testbin builds, t1 vet warmup,
  decision1 testbins.
- 18:45:17-19:11:10 T2 shards 1-9 ALL PASS (RUNNER_T2_EXIT=0 at 19:11:10);
  direct-mode modeled 3114s became 1553s same-region.
- decision1: Completes PASS 2.56s, RestartRecovery 7.14s, SignalWake 6.44s
  (direct cumulative was >=465s for 6 tests); killed RUNNING
  TimerSweepWakes ~19:20:48 by outer wait timeout 124 -> hr_run_job fetched
  logs, destroyed machine, exit 1. TenantIsolation/UnknownReconciles/river
  NOT RUN. No test failed anywhere in this run.
- Evidence defects: (a) fetched remote log = ~100-line tail window (fly logs
  limit): shards 1-8 per-test output ABSENT from transcript; (b) g6 wrapper
  grep '^RUNNER_(T2|D1)_EXIT=' misses fly-log-prefixed lines -> falsely
  reported "infrastructure failure before remote legs"; (c) no remote
  visibility until terminal fetch (owner saw nothing for 45min).

DIAGNOSE (verdict + mechanism file:line + fix spec + acceptance per item)
1. CEILING ARITHMETIC. Outer 2700s predates the 9x600s T2 + 5x480s decision1
   shard structure: worst-case sum >> ceiling, so the ceiling kills healthy
   runs by construction; and one combined machine verdict discards a green
   T2 when decision1 overruns. Derive a principled model: measured
   same-region phase durations (bootstrap/compile, T2 sum, decision1 sum)
   x margin -> outer ceiling? Or per-leg machines with independent
   ceilings/verdicts (extra boot ~2m each)? Or per-leg exit files on one
   machine surviving outer kill? State the arithmetic; arbitrary raises
   are band-aids and will be rejected.
2. MACHINE SIZING. Live sizes: perf-1x 1CPU/2GB, perf-2x 2/4GB, perf-4x 4/8GB;
   shared-8x 8/2GB. Compile phase is parallelism+memory bound (-race links
   on 1GB); compute phase is sleep-bound (unaffected). Quantify expected
   compile wall at 2x vs 4x dedicated, shared-vs-dedicated variance,
   MEM floor for parallel Go builds, cost/run order-of-magnitude
   (per-second billing, ~15-45min runs). Recommend ONE default
   (dispatch HOSTED_RUNNER_VM/MEM) with numbers.
3. COMPILE REDUNDANCY + CACHE. Enumerate every cold build in the run and
   which are eliminable (vet warmups? vercheck via psql/pg_isready?
   guard -list vs first shard compile overlap?). Evaluate Fly VOLUME
   persistence for GOCACHE/GOMODCACHE across ephemeral machines
   (content-addressed cache safety, go.sum verification, volume
   lifecycle/cost, stale-cache poisoning story) vs baked-image layers vs
   status quo bigger VM. Recommend with failure modes.
4. SLEEP FLOOR. T2 same-region still 1553s: itemize from a COMPLETE
   transcript (note defect above: current file lacks shards 1-8 lines -
   specify how the rerun must capture them). Which waits are semantics
   (lease expiry, tick timers) vs RTT-era sizing artifacts (e.g. §1 10s
   leases chosen for 200ms RTT; same-region renewal ~10ms — should lease
   sizing be RTT-derived/env-knobbed in kerneltest, or is fixed 10s the
   honest shared contract across memory/direct/Fly contexts?). Give a
   post-fix wall-clock budget per leg with the arithmetic.
5. LOG COMPLETENESS + OBSERVABILITY. fly logs fetch truncation (limit/
   pagination flags in lib.sh hr_machine_logs), marker format robust to
   log prefixes (both dispatch parse AND g6 grep), and whether dispatch
   should stream/poll logs during the run (owner blindness vs complexity).
   Acceptance: transcript contains EVERY shard's per-test PASS/FAIL lines.
6. PARALLELISM (evaluate, default no). Sequential shards assumed for
   shared-scratch-branch safety. Same-region changes nothing about DB
   contention — is there a provably safe parallel design (per-shard
   databases on one branch? per-shard Neon branches + stamp cost/time?)
   or does sequential stand? Proof burden on the proposer.

DELIVERABLE per item: verdict (production/harness-budget/observability/
environment), mechanism with file:line, discriminating evidence, fix spec
at owning component, duration model with numbers, acceptance gates
(target: whole owner task <=15min wall, ceiling >=3x modeled wall or
per-leg independence, compile <=3min, complete transcripts, secret +
machine cleanup verified), non-goals, owner decisions needed (VM spend
class is owner org billing — flag explicitly).
```

---

## Execution plan after the architect replies

1. **Immediate one-liners regardless of verdict** (in build mode, after your go-ahead): fix g6 marker grep (unanchored), raise log-fetch completeness (`fly logs` limit), drop the redundant vet warmups if item 3 confirms, set dispatch VM/MEM defaults to the recommended size.
2. **Ceiling restructure** per item 1 arithmetic — derived number in code comments with the measured sums cited, never a naked raise.
3. **Sleep-floor work** only if item 4 identifies artifact waits (env-knobbed lease sizing with the shared-contract argument documented).
4. **Fixture/local gates**: `bash -n`, `hosted:audit`, `wait-test`, `tally-test`, guards, `framework:check` EXIT 0; push (fingerprint), then your single `task g6:hosted-neon` rerun; verify complete v-next transcripts (every shard line present), freeze-record update, Prompt39.

One decision for you, embedded in prompt item 2: the VM class bills your Fly org per-second — the prompt asks the architect to recommend with numbers rather than presuming `performance-2x` vs `4x`.
