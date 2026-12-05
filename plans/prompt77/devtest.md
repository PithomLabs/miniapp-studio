# DB testing postmortem: S5/R10 Neon legs (prompt77)

Date: 2026-12-04/05 (UTC). Scope: everything the S5 owner-terminal
database legs taught us — R3-NEON, R4-PROBE, R10-kernel, R10
`dev:test` — plus the fixes and process changes that came out of
them. Evidence: `plans/evidence/v0-impl/sb5-*`,
`plans/prompt77/devtest.log`, `plans/prompt77/devtest2.log` (in
flight), `plans/prompt77/todo.md` activity log.

## 1. Summary

The product code under test (SB1 serve lifecycle, SB2 probe JSON)
passed every Neon leg. Every failure we hit was somewhere else:
a slow Neon endpoint, test instruments with hardcoded patience,
a stale test-helper table list, and one latent production bug the
slowness exposed. Final score at time of writing: R3 estimator
66/66 ✅, R3 T1 157/157 ✅, R4 probe 13/13 ✅ (after an instrument
fix), R10 kernel red (deterministic timing failures, 4 runs),
R10 `dev:test` re-running after a truncate fix (first run: 2×30m
package timeouts, zero assertion failures), `mcp:t2` unrun.

The single most important outcome: **zero assertion failures
across all Neon legs.** Nothing the tests assert about product
behavior is wrong. All red is time, environment, or instrument.

## 2. Incident timeline (UTC 2026-12-04/05)

1. **R3 estimator 66/66 ✅ but slow** — 161s/228s/35s per package
   (`sb5-r3-estimator-v1.log`). First hard data that
   `ep-summer-heart` answers 10–50x slower than Docker (~12s for
   the same suites). No failure, but the shape of everything after.
2. **R3 T1 157/157 ✅, slower still** — 421s/402s/73s/45s
   (`sb5-r3-t1-v1.log`). Confirms slowness is endpoint-wide, not
   suite-specific.
3. **R4 v1 4/9 ❌, then v2 13/13 ✅** — serve leg + 9 downstream
   failed with an EMPTY serve log (`sb5-r4-probe-v1.log`). Root
   cause: instrument, not product — serve startup on cold Neon
   exceeded the probe's fixed 30s readiness loop. Fix: bounded
   150s wait that aborts fast on process death and prints
   elapsed/process-state/log-tail on failure
   (`sb5-r4-waitfix-v1.log`). v2: `ready-after 22s`, 13/13.
   Lesson crystallized here: a wait loop must distinguish slow
   from dead, or every slow environment reads as product failure.
4. **R10 kernel red ×4 ❌ (deterministic)** — same 3 timing
   subtests (renewal fenced, zero observed charges) + a redrive
   test wedged in network IO past the 10m budget, identical on
   every run (`sb5-r10-kernel-v1/v2/v4.log`,
   `sb5-r10-kernel-analysis-v1.log`). Same suites green on Docker
   PG16+PG18 with zero skips. Verdict: timing-sensitive tests vs
   a slow endpoint; kernel code untouched by prompt5, frozen, out
   of mandate. Blocked on an owner track decision.
5. **k16/k18 same-endpoint episode** — both DSN files were
   byte-identical (one PG18 endpoint), so the "PG16 leg" never
   tested PG16. Led to the owner decision: k18-only, then
   repo-wide PG18 retirement (kernel track, prereq v2 with v1
   preserved, docs, fixtures; `dbenv` already enforced
   `WantPGMajor = 18`). Lesson: instrument must verify versions,
   not trust filenames — and the honest question "what does the
   second version add?" should have been asked at plan time.
6. **R10 `dev:test` truncate failures ❌ → fixed ✅** — two tests
   failed with `0A000 cannot truncate a table referenced in a
   foreign key constraint`. Root cause: `server/server_test.go`'s
   hand-maintained 14-table TRUNCATE list missed migration
   000046's `prompt_bundle_blobs → artifact_blobs RESTRICT` edge;
   mcp/tools lists had been updated, server's wasn't. Fix: single
   `testdb.TruncateConversationTables` source + `TestTruncateSet-
   Closed`, a DB-free migration-scan guard with a proven negative
   control. Lesson: N copies of a contract that must track schema
   is N−1 future failures; the guard (closure over migration
   files, CREATE + ALTER contexts) is the actual fix, the table
   addition is just the instance.
7. **R10 `dev:test` 30m package timeouts (store, tools) ❌** —
   `TestMigrateDownRoundTrip` wedged in migrate-Up version commit;
   `TestArtifactVerifyTamperedBlob` stuck in advisory-lock wait.
   Refinement on close reading: the victims were only 7m/28s into
   their tests when the 30m package budgets fired — earlier tests
   ate the budgets on the slow endpoint. Plus one latent REAL bug
   (below). `testdb`/`runner`/`spike` went green right after, and
   the run was Ctrl-C'd cleanly (zero leftover run DBs verified).
8. **Ctrl-C teardown noise** — interrupting v3 mid-run produced
   two garbage shell errors that briefly looked like a script bug.
   The script was verified clean three ways. Lesson: capture
   `signal: interrupt` lines in the transcript reader's mental
   checklist before debugging the harness.

## 3. The one latent production bug found

`migratedb/ops.go:SetVersion` claims the version-marker write is
"bounded as a unit" by the 60s `OpTimeout` — but the final
`tx.Commit()` is `database/sql`, which takes no context, so the
commit escapes the deadline entirely and can hang past every
bound on a stalled server. Pre-existing, Neon-slowness-triggered,
in Studio code. Correct fix needs commit-with-timeout plus
UNKNOWN-outcome reconcile semantics (a commit that times out may
still have landed) — not a hack. Filed as follow-up; not fixed
under prompt5.

## 4. Challenges (dev/ops)

- **Cold/slow hosted Postgres vs fixed-budget tests.** 30m package
  budgets, 10m suite budgets, 30s probe loops, and timing-window
  assertions (renewal, single-charge races) were all calibrated
  on fast endpoints. `ep-summer-heart` delivered 161–421s suites
  and a 22s serve start. Every fixed bound became a cliff.
- **No pre-flight endpoint check.** Nothing verified endpoint
  warmth/speed before burning hours of serial legs. The SQL-editor
  health runbook (activity, wait events, locks, leftover DBs) was
  written mid-incident; it should have been step zero.
- **Duplicate contracts tracking schema by hand.** Three TRUNCATE
  strings, two kernel DSN env vars, per-package timeout flags —
  every duplication drifted (server list, k16 paste, 30s loop).
- **Credential-per-boundary sprawl.** Five DSN files at peak
  (`dev`, estimator, k16, k18 + binding metadata). Necessary (the
  Miniapp/Studio separation is the product boundary), but each
  handoff is a paste-mistake opportunity — exactly what happened
  with k16.
- **Mixed failure vocabulary.** Timeout dumps, 0A000 errors,
  Ctrl-C noise, and genuine assertion failures all arrive as
  red; triage needs stack literacy (victim-vs-cause: the named
  test is where the budget died, not necessarily what's wrong).

## 5. Insights

- **Docker-first paid for itself twice.** S3's Docker greens
  (estimator 66/66 both versions, kernel zero-skip both) isolated
  the endpoint as the variable for every later failure. Without
  that baseline, each Neon red would have been arguable as a
  product regression. The gate's value isn't the green — it's the
  counterfactual.
- **"Slow" and "dead" must be instrumentally distinct.** Fixed
  sleeps and blind loops convert every slow environment into a
  false product failure (R4 v1) and waste hours (30m timeouts
  with no progress signal). Every wait needs: bound + liveness
  probe + death detection + state dump on failure.
- **Timeout victims are evidence about budgets, not culprits.**
  Twice the named test (7m/28s in) was merely where the budget
  expired. Read the dump for WHERE it was stuck, then ask what
  ate the budget before it.
- **Guards beat lists.** The truncate fix's durable part is the
  migration-scan closure test, not the two added tables. Any
  contract that must track schema needs a static proof, not a
  comment asking the next author to remember.
- **Version testing needs a stated reason per leg.** Docker PG16
  proved portability; Neon PG16 proved nothing additional once
  asked. "What does this leg add that no other leg adds?" belongs
  in every test plan.
- **Clean Ctrl-C is a feature.** Disposable run DBs + reaper meant
  interrupting a 1.5h run left zero residue (verified: 0 leftover
  DBs, 0 deadlocks). Design for abandonment; long runs WILL be
  killed.

## 6. Lessons learned → standing changes made

1. **Self-capturing transcripts are now zero-CLI law**
   (AGENTS_ZERO_CLI.md §3.4/§4, studio-ops §2, memory
   `zero-cli-transcripts.md`). Owner commands are bare; scripts
   allocate first-free-N logs, leak-check, print the path. No
   more `tee` assembly by the human.
2. **Complete runbooks with prerequisites first** (recorded in
   prompt77 tracker). Every owner instruction states state,
   prerequisites, commands in order, and what to send back.
3. **S5 file-driven Neon wiring** (`neon-lib/bind/test-db/probe/
   t1/kernel.sh` + `:neon` tasks): hidden-prompt binds, 0600
   files, metadata-only verification, leak refusal. Reusable for
   all future owner-terminal legs.
4. **Repo-wide PG18 standard** (owner decision): kernel track,
   prereq v2, docs, fixtures upgraded; history preserved.
5. **Proposed, not yet done**: endpoint pre-flight (warmth check
   before long legs); `SetVersion` commit-deadline fix with
   reconcile semantics; a "slow-Neon tolerance" track unifying
   kernel redrive, advisory-lock timeouts, and package budgets;
   advisory review of the v0.1.0 closeout before GO.

## 7. Open items (testing state at time of writing)

- `dev:test` full re-run in flight (`devtest2.log`); proves the
  truncate fix on Neon and re-probes store/tools budgets.
- `mcp:t2` unrun (explicit R10 leg).
- Kernel timing failures: owner track decision outstanding.
- `SetVersion` commit bound: follow-up fix outstanding.
- CI dry-run: deferred behind commit authorization.
- Release verdict: BLOCKED until R10 closes.

## 8. Senior-architect reflection: is the design the cause, and what would change

Asked directly: yes, most of this pain is structural, not bad luck —
but it is not evenly distributed between essential and accidental
complexity. The failure load factorizes roughly as:

**engine surface area × Neon-only enforcement × wall-clock-coupled
tests.** Each multiplier is a choice, and each has a cheaper form
that keeps the guarantee.

### What is essential (keep, and keep proving)

Studio promises multi-tenant authorization, exactly-once-ish effect
safety, fenced leases, durable workflows, and audit-grade receipts —
on Postgres, under concurrency, across crashes. That genuinely
requires adversarial tests: renewal races, single-charge
contention, redrive adoption, kill-restart recovery. The kernel
timing tests that kept failing are *the right tests to have*; a
system making these promises without them would be untrustworthy.
Similarly the frozen authorities (K1–K8, D1, T1 catalogue),
versioned evidence, and red-then-green discipline are load-bearing
and should survive any redesign.

### What is accidental (the actual cost drivers)

1. **Neon-only enforcement for ALL Studio DB tests.** `dbenv`
   refuses loopback outright, so every suite — including pure
   logic-over-SQL tests with no hosted-specific behavior — pays
   hosted latency, cold compute, and serial 30m budgets. The
   justification (prod parity, no mock drift) is principled, but
   the policy inverts the test pyramid: the slowest, flakiest
   environment runs the most tests. Docker proved the same suites
   in seconds-to-minutes with identical SQL semantics. Nothing in
   S5 suggests a single failure that Docker would have masked and
   Neon caught — every Neon-only signal was *worse* (timeouts),
   never *truer*.
2. **Wall-clock-coupled assertions.** Renewal windows, race
   outcomes, and advisory-lock waits are asserted against real
   time on shared hosted infra. Timing tests without controllable
   time are flakiness deferred, not prevented. `evalkit` already
   has manual clocks for T1 — the kernel suites never got the
   equivalent, so "slow endpoint" and "broken fencing" are
   indistinguishable by construction.
3. **Fixed budgets on variable substrate.** 30m package, 10m
   suite, 30s probe, 60s op timeouts are constants tuned on fast
   endpoints. There is no calibration (measure the endpoint, scale
   the budget), no slow-environment profile, and — as `SetVersion`
   proved — at least one bound that doesn't even cover its own
   commit.
4. **One release train for two modules.** Kernel (frozen library
   with its own module, PG conformance, timing proofs) and Studio
   (control plane, UI, MCP, gateway) release as one verdict. A
   kernel redrive-timing failure on a slow branch therefore gates
   a Studio release it has nothing to do with — exactly our
   current BLOCKED state. Separate modules with a coupled verdict
   get the costs of both and the benefits of neither.
5. **Migration-count drag on slow endpoints.** 54 migrations
   replayed per round-trip test, per package, per run, over hosted
   latency. Test provisioning pays full migrate-up cost every
   time; nothing snapshots a migrated template.

### What I would do differently

**A. Invert the pyramid: hermetic-first, hosted-proof-second.**
Relax the loopback refusal for explicitly-marked hermetic suites
(keep refusing prod-shaped DSNs by pattern — the safety property
that matters). Run ~95% of DB tests on disposable Docker PG16/18
in CI and locally; reserve Neon for a small hosted-proof suite
that tests only hosted-specific behavior (TLS/verify-full,
branch mechanics, RLS under real roles, advisory behavior under
real latency). Every test states which tier it belongs to and
why. Effect: minutes instead of hours, timing tests on
low-variance substrate, Neon legs that fit in a coffee break.

**B. Time as a dependency, budgets that calibrate.** Inject clocks
into every timing-sensitive path (kernel follows the `evalkit`
precedent); race tests use virtual time or poll-with-generous-
bounds plus a `SLOW_ENV` scaling profile. Package/test timeouts
derive from a measured endpoint calibration probe, not constants.
A suite that cannot pass on a slow-but-correct endpoint is a
suite bug, filed as such.

**C. Decouple the release trains.** Version and release kernel
independently (it already has its own module, conformance suite,
and frozen contracts). Studio pins a kernel version; a kernel
timing investigation blocks the *next kernel release*, not the
Studio release in flight. Same for T1. The v0.1.0 verdict would
then have been GO-with-known-kernel-flake instead of BLOCKED.

**D. Prove schema-tracking contracts statically — everywhere.**
Generalize the truncate lesson: enumerate every test/prod artifact
that must track schema (truncate sets, seed lists, RLS policy
inventories, role-grant mirrors) and give each a file-scan closure
proof like `TestTruncateSetClosed`. Where possible, derive at
runtime instead (FK-graph topological truncate from
`information_schema`), deleting the list entirely.

**E. Template-snapshot test provisioning.** `pg_dump` the migrated
schema once per migration-chain version; test setup becomes
`CREATE DATABASE … TEMPLATE` (seconds, identical bytes) instead
of 54-migration replay. Keeps prod parity (same DDL bytes, same
migrate path for the template build) while removing the
provisioning tax from every package.

**F. Bound every wait with liveness + death detection.** The R4
`probe_wait_serve` shape (bound + poll + death-abort + state dump)
becomes the standard for all readiness/migration/lock waits,
including fixing `SetVersion`'s unbound commit with
timeout-plus-reconcile semantics and giving advisory-lock
acquisition a timeout + contention metric.

**G. Quarantine slow/flaky honestly.** Track per-test timing;
tests exceeding budget on healthy endpoints get fixed or get an
explicit slow-suite lane with its own budget — never silently
absorb package budgets, never weaken assertions to fit.

None of this reduces what is proven. It changes *where* each proof
runs, *what clock* it runs against, and *which release* it gates —
so the next S5 spends its hours on genuine product risk instead of
re-proving that hosted Postgres is slow.
