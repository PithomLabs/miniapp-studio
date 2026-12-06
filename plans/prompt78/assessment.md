# Assessment: safety of implementing the prompt78 Application API plan

To: Architect. From: implementation agent. Date: 2026-12-04 (UTC).
Question: is it safe to begin implementing `api/IMPLEMENTATION_PLAN.md`
given the pending testing state and the current codebase state?

## Verdict: NOT SAFE TO IMPLEMENT YET

This is not a criticism of the plan — it was ratified with no
structural blockers. It is a readiness verdict: the plan's own
authorization gate fails 2 of 3 conditions, live verification is
mid-flight, the worktree has no clean baseline, and two Class D
owner decisions plus the adversarial review are still outstanding.
Starting implementation now would violate the ratified plan's
explicit terms and entangle a new track with an unfinished release.

## 1. The plan's own gate forbids starting

`api/IMPLEMENTATION_PLAN.md:13-15` states implementation is
forbidden until ALL of: (a) v0.1.0 remediation completes, AND
(b) this plan is ratified, AND (c) implementation is separately
approved.

| Condition | Status | Evidence |
|-----------|--------|----------|
| (a) v0.1.0 remediation complete | NOT MET | S5 partial: R3✅, R4✅, R10-kernel FAILED (deterministic timing failures, 4 runs), `dev:test` re-run in flight, `mcp:t2` unrun. Release verdict BLOCKED (`plans/prompt77/todo.md`). |
| (b) Plan ratified | MET | Ratified 2026-12-04, no structural blockers; 2 spec corrections reconciled (`plans/prompt78/todo.md` P6). |
| (c) Separate implementation approval | NOT MET | No such authorization exists; P6 records implementation NOT authorized, gates stand. |

Beginning work now would breach the ratification the track depends on.

## 2. Pending testing state: too much in flight

- `task dev:test` (19 packages, Neon) is RUNNING (fresh run after the
  server-truncate fix; `devtest2.log` has only the header so far).
  The previous run showed store + tools 30m timeouts from endpoint
  slowness — the re-run result is unknown.
- `task mcp:t2` has never run in S5. It is an explicit R10 leg.
- R10-kernel is red for reasons outside SB1/SB2 (timing-sensitive
  tests vs a slow endpoint, confirmed across 4 runs on PG18) plus
  one latent real bug found during diagnosis (`migratedb` SetVersion
  commit escapes the 60s deadline — `database/sql` Commit takes no
  context). The owner decision (dedicated timing-tolerance track vs
  conditioned deferral) is still open, and it blocks GO.
- The Neon endpoint (`ep-summer-heart`) is currently healthy-but-idle
  per SQL-editor diagnostics (no contention, no leftovers) yet
  demonstrated 10–50x slowdowns all day (161–421s suites, 22s serve
  start, 10m/30m timeouts). Any new track's §H Docker-first work is
  insulated, but shared attention and shared branches are not.

Starting a 24-work-unit implementation while the release battery is
red and running guarantees attribution confusion: the next failure
will be arguable between the new track and the unfinished release.

## 3. Codebase state: no baseline for a new track

- HEAD `9278e64`, branch `main`: **180 dirty entries** (86 modified,
  18 renamed, 8 renamed+modified, 1 deleted, 67 untracked), zero
  commits. Everything — SB1/SB2 fixes, S5 wiring, truncate fix,
  PG18 upgrade, prompt78 plan — sits uncommitted in one tree.
- Prompt78's own non-interference proof (worktree diff vs the P0
  163-entry snapshot) is already stale: the tree grew by ~17 entries
  after P0 (SB1/SB2 implementation, S5 scripts/tasks, testdb
  truncate helper + guard, PG18 migration including `api/
  IMPLEMENTATION_PLAN.md` itself). A re-snapshot is required before
  any new track can prove non-interference again.
- Concrete collision surface if implementation starts now: the plan
  assumes a stable engine to map against (§C, 24 rows grounded in
  file:line), but the engine is still moving — the truncate helper
  just refactored three suites' setup, PG18 changed kernel-track
  tasks and fixtures, and the pending timing-tolerance track (if
  authorized) will touch migrate/lock paths the plan cites. An
  implementation begun today would chase a moving target.

## 4. Undecided inputs the implementation needs

- **OD-1 (GAP-1, Flow-function shape) and OD-2 (GAP-2, D-Tx
  semantic)**: undecided. PH6 (Class D) is explicitly BLOCKED on
  both (`IMPLEMENTATION_PLAN.md:512-525`). PH0–PH5 could
  theoretically start without them, but the plan's dependency graph
  funnels through PH6 → PH7 → PH8; a partial start strands the
  track mid-graph.
- **WU-RTD**: Class D depends on WU-RTD composition, and WU-RTD was
  never authorized (it stands refused across the remediation
  record). PH6 has no engine to compose with until that changes.
- **Adversarial review**: `prompt_adv.md` exists and is sharp (14
  attack points, file:line ground rules, C-row re-check quota), but
  no review has been executed — `plans/evidence/api-plan/` holds
  only the six planning logs. The ratification covered plan
  structure, not adversarial survival. Running it is cheap and it
  is the last independent check before code exists.

## 5. What "safe to start" requires (all must flip)

1. R10 closes: `dev:test` green on Neon, `mcp:t2` green, kernel
   timing failures dispositioned (fixed-track authorized with its
   own mandate, or explicitly deferred with conditions recorded).
2. Release verdict promotes to GO (or CONDITIONAL GO with the api/
   track named as post-release work, not concurrent work).
3. Tree baselined: commit the v0.1.0 work (separate authorization),
   or at minimum take a fresh immutable worktree snapshot and
   re-prove prompt78 non-interference against it.
4. Separate implementation authorization issued for the api/ track.
5. Adversarial review executed per `prompt_adv.md`; BLOCKER/MAJOR
   findings cleared or converted to plan amendments.
6. OD-1 and OD-2 decided before PH6 starts (PH0–PH5 may start after
   1–5 without them); WU-RTD status resolved before any Class D
   work unit.

## 6. Recommended sequencing

Do not interleave. Finish the release first (it is close: two green
legs, one leg in flight, two legs + one decision outstanding), then
run the adversarial review during the natural pause before
authorization, then open the api/ track on a baselined tree with
OD-1/OD-2 scheduled ahead of PH6. The plan is well-formed and will
keep; the risk is entirely in starting it on an unfinished,
unbaselined, partially-red foundation.
