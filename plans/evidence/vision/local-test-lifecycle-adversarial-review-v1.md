# Adversarial Review — Local Test Lifecycle and Container-Sprawl Prevention

Target: `936354b` on `vision-v2.2` ("ops(containers): orphan reaping,
digest-pinned PG18+Go images, SIGKILL regression").
Review date: 2026-12-08. Method: 5-angle research workflow (commit
identity, ownership map, adversarial lifecycle, strategy inventory,
evidence verification) + independent critic + stdlib follow-up, with
all decisive claims re-verified by the reviewer against source.
Read-only: no code modified, no containers stopped/removed, no peer
files touched (see §10 for the one protocol note).

## 1. Verdict: BLOCKED (narrow; minimal unblock criteria below)

Decisive reasons (both small, bounded fixes — this is a "one fix +
one run" block, not a redesign):

1. **Confirmed red-exit leak in the commit's core guarantee.**
   `cmd/studio/devtestlocal.go:305-306` calls `os.Exit` on gate
   failure, which skips the deferred `reap()` at `:208`; the
   goroutine backstop (`:209-212`) fires only on `ctx.Done()`
   (signal), so no signal means no cleanup. Every failing gate
   leaks its container until the next preflight sweep. The
   commit's central promise — bounded lifecycle on all exit
   paths — fails on the most common abnormal path. (Finding F1.)
2. **Zero proof on the reviewed tree.** Both in-commit proofs
   record `git_head 02734352` (the parent) + `worktree_dirty`,
   not the target `936354b`. The sweep, labels, prune, and
   SIGKILL test are all new behavior with no green run on their
   own tree. (Finding F9.)

Unblock criteria (all): (a) reap-before-exit on the red path +
deterministic regression test; (b) one fresh local-gate run on
the exact clean target tree with DURING/AFTER/prune transcripts.
Medium/low follow-ups (F2–F8) are recorded and do not block.

## 2. Commit identity and reviewed scope

- Branch: `vision-v2.2` (current worktree branch, verified).
- Local HEAD: `936354b05a34241b36259d4cea225fe0a5c405ce`; HEAD
  contains the target (HEAD IS the target).
- Remote: `git ls-remote origin refs/heads/vision-v2.2` →
  `936354b05a34241b36259d4cea225fe0a5c405ce`. Local == remote
  byte-for-byte: despite the recreation, no drift; authoritative
  scope is exactly this commit on its parent.
- Parent: `02734352d46c224aef1da809611d8864942e37bb` (single).
- Diff: 13 files, +4582/−10. Behavioral files:
  `cmd/studio/devtestlocal.go` (+35/−9),
  `cmd/studio/devtestreap.go` (new, 215),
  `cmd/studio/devtestreap_test.go` (new, 300),
  `Taskfile.dev.yml` (+5, `test:prune`),
  `.github/workflows/ci.yml` (PG18 digest swap),
  `server/sandbox_test.go` (digest-form pins),
  `server/validate.go` (Go image digest pin),
  `scripts/ci/skip-allowlist.txt` (SIGKILL-test class).
  Bulk: 2× go-test.jsonl + 2× proof.json + evidence md (new).
- Confirmed untouched by the commit: no seed-UI/peer files, no
  migrations, no `devseedui.go`, no peer tests.

## 3. Lifecycle ownership map

### Managed lane (in commit scope — the local gate)

| Path | Owner process | Create | Cleanup |
|---|---|---|---|
| `task dev:test` / `dev:test:focused` → `studio dev test` (`Taskfile.dev.yml:345,350` → `cmd/studio/dev.go:835-846` → `devtestlocal.go:135-309`) | the `dev test` process (label PID is `os.Getpid()` of the running image, `:369` — see §4 note on `go run`) | `:221` `dockerRunPG`: `studio-devtest-pg18-<pid>` (`:56-58`), digest-pinned PG18 (`:47`), `--rm` + `studio.devtest.{managed,pid,startns}` labels (`:366-370`) | `sync.Once` reap via defer + signal backstop (`:198-212`), pre-run dead-owner sweep (`:168-172`) |
| `task dev:test:prune` → `dev test --prune [--force]` | invoking shell user | n/a | `runPrune` (`devtestreap.go:106-117`): safe default; `--force` adds live + legacy-prefix (`name=^studio-devtest-pg18-`, `:194`) |

### Bypass lanes (NOT covered by the sweep — label/prefix invisible)

| # | Path | Container | Cleanup mechanism | Strand vector |
|---|---|---|---|---|
| B1 | server dockerSandbox (`server/validate.go:77,123-133`) | anonymous (`--rm`, no name/labels) | daemon `--rm` on exit; 3m inner timeout | CLI kill strands until inner timeout; tests skip w/o docker |
| B2 | `sandbox.Runner` (`sandbox/runner.go:26,324,328,337-341`) | `phase-d-run-<hex>` (`--rm`, own naming) | `defer rm -f` + timeout kill | SIGKILL/timeout of test binary strands it |
| B3 | migratedb shared PG (`migratedb/pgproxy_test.go:327,352-354,381-387`) | fixed `vb-ambiguity`, `postgres:18-alpine` | `sync.Once` + `TestMain` final `rm -f` | timeout-kill/`os.Exit` skips TestMain cleanup |
| B4 | PG16 probe (`testdb/local_live_test.go:39-47`) | `studio-versionprobe-<nano>` | pre-rm + `t.Cleanup rm -f` | go-test timeout kill bypasses cleanup |
| B5 | `scripts/runtime/test-db.sh:14-38` (`runtime:test:db`, `mompop:host:test`) | `ap1-pg18-$$` (`--rm`) | `trap cleanup EXIT` | SIGKILL bypasses trap |
| B6 | `scripts/vision/sos-bootstrap.sh:8-12` | `vision-sos-bootstrap-$$` | `trap cleanup EXIT INT TERM` | SIGKILL bypasses trap |
| B7 | miniapp1 `db:up/down` (`Taskfile.miniapp1.yml:28-36`, PARKED) | `leadestimate-pg` | human runs `db:down` | forgotten `db:down` |
| B8 | hostexec broker (`hostexec/exec.go:268-279`, `policy.go`, `serve.go:451-498`) | `studio-test-*` via own manager | verified-name sweep + best-effort sweep on timeout | partial-sweep UNKNOWN state; tests use fakes only |

Absent surfaces (verified by grep): no Testcontainers/testify-docker
usage, no Compose execution (`docker-compose.yml` appears only as an
artifact-denylist string), no docker dep in go.mod. Read-only probes
only: `vision.go:71-73` (`LookPath`), `testrunner/netcheck.go:79-80`
(socket stat), `od5prove` digest resolve over HTTPS.

## 4. Lifecycle state analysis (managed lane)

1. **Before a run:** every run sweeps safe-mode before create
   (`devtestlocal.go:168-172`). Creations after the list are not
   listed (TOCTOU accepted; next run reconciles).
2. **Creation:** pid-unique name, digest-pinned image, owner
   labels (pid + `/proc` starttime, `"unknown"` fallback).
   Owner-PID note: `STUDIO` is `go run ./cmd/studio`, but
   `os.Getpid()` executes in the final process image, so the
   label names the true long-lived gate process under either
   spawn model (child pid or exec'd pid). No wrapper bug. No
   PID-namespace detection anywhere (assumes single namespace;
   no repo evidence for/against split-namespace deployment).
   Pre-remove at `:358` deletes a same-named container WITHOUT
   an ownership check (F3).
3. **Normal execution:** ownership stable; concurrent runs get
   distinct pid-names (collision only via pid reuse inside the
   same tick window — accepted, next sweep reconciles).
4. **Successful exit:** deferred `reap()` removes container +
   run dir. Zero-after-completion holds on the green path.
5. **Failure:** **LEAKS** — `os.Exit` at `:305-306` skips the
   deferred reap; backstop needs a signal that never arrives
   (F1). Setup/creation failure returns through defers (clean).
   Docker command failure inside `dockerRm` is swallowed
   (`:353-355`, no error, no ctx/timeout — F2).
6. **SIGINT/SIGTERM:** first signal cancels ctx; `CommandContext`
   SIGKILLs the `go test` child; reap runs via defer/backstop.
   **Second and later signals are IGNORED** (stdlib one-shot
   `NotifyContext`, verified against go1.27.3 source; reap runs
   before `stop()` per LIFO, so signals stay swallowed during
   reap). A hung daemon + `dockerRm` with no timeout = hang
   forever; only SIGKILL escapes (F2).
7. **SIGKILL/abrupt death:** in-process cleanup impossible by
   definition. Contract (stated plainly): the orphan is removed
   **at the next preflight sweep or manual prune — never
   immediately; there is no independent supervisor.** Proven by
   `TestDevTestReapsSigkilledOrphan` (kill `:255-258`, vacuity
   `:259-261`, reaped+kept `:294-299`) with in-gate PASS.
8. **Manual prune:** safe default removes only verified-dead
   managed containers (empty-pid kept with warning; EPERM/
   unknown kept; ownName never removed). `--force` removes live
   managed + legacy prefix. Abort-fast on first rm failure
   leaves residue to the next run with no partial report (F4).
9. **Repeated runs:** managed orphans do not accumulate across
   recurring runs (each preflight bounds to one cycle); they
   persist only if runs stop recurring. Bypass lanes (B1–B8)
   accumulate indefinitely on abnormal termination (no sweep
   covers their names).

`/proc` parsing (`devtestreap.go:55-72`) anchors on the LAST `)`
then field 22 — spaces/parens in comm handled correctly.

## 5. Local testing strategy assessment

**Inventory (canonical commands):**
Hermetic/unit: `scripts/ci/hermetic-gate.sh` (fail-closed both
directions via `skipcheck.py` + 496-line allowlist; forced
bogus `TEST_DATABASE_URL`). Local integration: `task dev:test`
(full) / `dev:test:focused` (Docker PG18, proof-bound,
never-overwrite evidence, leak scans). DB-backed: testdb-guarded
suites (19 pinned pkgs, PG18-only via `WantPGMajor`, prod
refused). Narrow hosted: `dev:test:neon` (exact-tree fresh-proof
gate), `mcp:t2` legs, `kernel:test:db` (notably UNGUARDED raw
env DSN + TRUNCATEs — owner-only by convention, worth a guard).
Sandbox/build: digest-pinned images, docker-gated skips.
Owner-infra only: release/neon/T3/live probes/sprite-smoke/
serve/seed-ui/boundary. Skips: every skip names its
precondition; no silent-skip coverage found.

**Gaps:**
- Bypass lanes (B1–B8) have no reconciliation story; the
  strategy's "bounded lifecycle" claim covers the managed lane
  only. (Medium, strategy-level follow-up, not a finding
  against this commit's diff.)
- Mutable tags remain outside the pinned core: `postgres:18-
  alpine` in `Taskfile.miniapp1.yml:29`, mom Taskfile, both
  shell provisioners, `pgproxy_test.go:354`; `debian:stable-
  slim` in `testrunner/Containerfile`; `miniapp-phase-d-
  toolchain:local` (id-resolved at use). (Low; pin or allowlist.)
- `kernel:test:db` has no endpoint/prod guard (raw env DSN,
  TRUNCATEs). Pre-existing, out of diff scope; recommend a
  guard. (Medium, pre-existing.)
- **Peer-blocked dependency (NOT a finding on this commit):**
  hermetic unit-root blocked per evidence md:62-66
  (`TestNoProdDbenvImport` vs peer `devseedui.go` dbenv import;
  unallowlisted skips). Count note: evidence claims 8 skips;
  a researcher verified 7 skipping tests (1 TestSeedUI + 6
  TestIntakeSubmit) and could not identify an 8th — possible
  stale count; peer files left untouched per instructions.

## 6. Adversarial test matrix

| Scenario | Required invariant | Result |
|---|---|---|
| Normal successful run | Owned containers gone after exit | PASS (defer reap; mechanism + green-path evidence) |
| Test assertion failure | No avoidable container remains | **FAIL** (F1: `os.Exit` skips reap) |
| Setup/creation failure | Partial resources cleaned/reconciled | PASS (early returns run defers; pre-existing corpse pre-removed) |
| SIGINT / SIGTERM (first) | Bounded shutdown and cleanup | PASS (cancel → child SIGKILL → reap) |
| Second SIGINT/SIGTERM | Bounded kill / escape | **FAIL** (ignored; F2) |
| Daemon hang during reap | Bounded | **FAIL** (no ctx/timeout on `dockerRm`; F2) |
| SIGKILL | Orphan reaped at documented point | PASS (next-preflight sweep; both legs proven) |
| Live owner | Never reaped (safe mode) | PASS (units + SIGKILL-test marker leg) |
| PID reuse | Stale owner not mistaken live | PASS (starttime match required) |
| Unknown identity | Fail-safe, no foreign deletion | **FAIL** (split: EPERM/unknown-start KEEP, but unparsable pid REAPS, contradicting the header; F6) |
| Concurrent runs | Isolation | PASS (pid-unique names; TOCTOU reconciled next run) |
| Repeated interrupted runs | No accumulating managed orphans | PASS iff runs recur (preflight bound); bypass lanes NOT covered |
| Safe prune | Only confirmed-stale removed | PASS (units pin behavior) |
| Force prune | Explicit, cannot happen accidentally | PASS (`--force` flag + legacy pass force-only) |
| Docker unavailable | Clear failure, no false success | PASS (preflight refuses; no fallback) |
| Image verification | Local == CI digest | PASS (PG18 triple-match; Go pin + tests) |
| `--keep` then next run | Kept container preserved | **FAIL** (no keep exemption; F5) |
| rm failure mid-sweep | Best-effort completeness + report | **FAIL** (abort-fast, no partial report; F4) |
| Pre-create name collision | Live other's container kept | **FAIL** (pre-rm without ownership check; F3) |
| DURING=1 / AFTER=0 probes | Proven by artifact | NOT TESTED (no transcript artifact) |
| Prune `0,0` literal | Proven by artifact | NOT TESTED (no transcript artifact) |
| testdb 20 standalone | Proven by artifact | NOT TESTED (no bundle artifact) |
| Cross-PID-namespace | Documented assumption | NOT TESTED (no repo evidence either way) |

## 7. Findings

- **F1 — High (in-diff): red-exit leak.** `devtestlocal.go:305-
  307` vs `:208`, `:209-212`. Invariant violated: bounded
  lifecycle on every exit path. Scenario: any failing gate
  exits via `os.Exit` (no defers run), no signal arrives, the
  backstop never fires → `studio-devtest-pg18-<pid>` persists
  until the next preflight or manual prune. Repro: run the gate
  against a tree with one failing test, then `docker ps -a`.
  (Verified by reviewer read.)
- **F2 — High (in-diff): uninterruptible hang.** `:353-355`
  (`dockerRm`, no ctx/timeout) + `:189-190`/`:208` (LIFO
  reap-before-stop) + stdlib one-shot NotifyContext.
  Invariant: bounded shutdown. Scenario: daemon hangs during
  reap → gate hangs forever; repeated Ctrl-C swallowed; only
  SIGKILL escapes, stranding the container to next preflight.
  (Verified: callsite read + go1.27.3 stdlib read.)
- **F3 — Medium (in-diff): pre-remove without ownership.**
  `:358`. A pid-reused colliding live container (same
  `studio-devtest-pg18-<pid>` name, different owner) is
  removed without an `ownerAlive` check. Narrow window, real
  wrong-kill shape. (Verified by read.)
- **F4 — Medium (in-diff): abort-fast residue.** `:178-180`,
  `:207-209` + `runPrune :106-117`. N orphans with rm#1
  failing → #2..N never attempted; error carries no
  removed/kept/failed breakdown. (Verified by read.)
- **F5 — Medium (in-diff): `--keep` vs sweep.** `:200-202`
  skips reap but sweep has no keep exemption, so next-run
  preflight reaps the kept debug container once its owner
  exits. Either a bug or an undocumented single-run-only
  semantic. (Verified by read.)
- **F6 — Medium (in-diff): fail-safe inconsistency.**
  Header `:15-16` promises unparsable-PID→KEEP, but
  `ownerAlive :79-82` returns false (reap); safe mode keeps
  only empty-pid (`:168-172`), so malformed non-empty pids
  reap — inconsistent with the EPERM/unknown→KEEP posture
  (`:84-90`). Decide one rule; code and header disagree
  today. (Verified by read.)
- **F7 — Low (in-diff): non-/proc claim without mechanism.**
  Header `:24-25` claims sweeping is skipped off-`/proc`,
  but `sweepManagedOrphans` has no platform branch; the only
  degradation is `start="unknown"`→KEEP. (Verified by read.)
- **F8 — Low (evidence doc): wrong identifiers.**
  `container-sprawl-evidence-v1.md:80-81` cites
  `studio.io/managed=true` (actual: `studio.devtest.managed`,
  `:38`) and prefix `studio-devtest-*` (actual:
  `studio-devtest-pg18-`, `:56-58`, `:194`). Copy-paste from
  the doc matches nothing. (Verified by read.)
- **F9 — Medium (process): no exact-tree proof.** Both
  in-commit proofs record parent `02734352` + dirty, not
  target `936354b`. (Verified by read.)

## 8. Evidence assessment

**Proven:** SIGKILL both legs + vacuity check + in-gate PASS
(2.75s sweep log) with red-then-green history; safe/force/own-
protection units; PG18 digest triple-match (local const, CI,
resolved image id — independently re-read); Go sandbox pin +
tests; PG16 refusal control correctly scoped (on-demand,
`studio-versionprobe-*` prefix, skips loudly); `cmd/studio`
339/0/4 and `server` 145/0/0 by recount (exit 0, PG 18.7);
hermetic scripts-lane PASS; unit-root `TestNoProdDbenvImport`
FAIL (peer-blocked, separate dependency).
**Asserted-only (no artifact):** DURING=1/AFTER=0 probes
(DURING command unspecified), `testdb` pass=20 (corroborated
only by counting 20 Test funcs), prune `removed 0, kept 0`
literal, "50 removed (prior session)", foreign-untouched
(the md names 3 foreign containers; at review time only
`bmark-pg` exists — the other two are gone by unattributed
means; `bmark-pg` itself untouched, verified read-only).
**Contradicted:** "8 peer-test skips" (7 verified; 8th
unidentified — possible stale count).

## 9. Minimal remediation recommendations

- **R1 (unblocks):** reap before `os.Exit` (or return the code
  through defers); add deterministic test: failing gate leaves
  zero managed containers.
- **R2:** `CommandContext`+timeout on `dockerRm`; second-signal
  escape (stop + re-raise/exit); tests: hung-daemon bounded,
  second Ctrl-C exits.
- **R3:** `ownerAlive` check before pre-rm (or unique suffix
  beyond pid); test: colliding live same-name kept.
- **R4:** continue-on-rm-error with removed/kept/failed report;
  test: N orphans, first rm fails → rest attempted.
- **R5:** keep-label exemption in sweep, or document `--keep`
  as single-run-only; test kept survives next preflight.
- **R6:** reconcile header vs code (`:15-16`, `:24-25`) and the
  evidence-md label/prefix; decide malformed-pid rule with a unit.
- **R7 (unblocks):** one fresh local-gate run on the exact
  clean target tree + DURING/AFTER/prune/testdb transcripts.

## 10. Direct answers

**A. Does the implementation prevent Studio-owned container
accumulation across the complete local testing lifecycle,
including abnormal termination and repeated runs? What exact
residual cleanup window remains?**

For the managed lane: yes while gate runs recur, with one hole
— red exits, SIGKILLs, hang-then-SIGKILLs, and abort-fast
residue each leave 1..N containers until the next preflight
sweep or manual `--prune`. If runs stop, residue persists
indefinitely. So the exact contract is **cleanup-at-next-
reconciliation, not immediate cleanup** — there is no
independent supervisor and the evidence must not be read as
claiming one. For the 8 bypass lanes: no — abnormal
termination there strands containers with no sweep covering
them (indefinite window); that is a strategy follow-up, not a
defect in this commit's diff.

**B. Is the local testing strategy sufficiently complete,
deterministic, repeatable, and safe to validate the whole
product lifecycle locally? If not, what is the smallest set of
structural changes and regression tests required?**

Mostly, for the managed lane: deterministic (bounded poll +
membership assertions), repeatable (pid-unique names,
fingerprint-bound proofs), safe (own-protection, label
boundary, fail-closed skips). Not complete: bypass lanes lack
reconciliation; red-path/hang/signal/residue behaviors lack
regression tests; several evidence claims lack transcripts;
`kernel:test:db` lacks an endpoint guard (pre-existing). The
smallest set is R1–R4 + R6 + R7 above (reap-before-exit,
bounded rm + signal escape, pre-rm ownership, rm-error
tolerance, header/doc reconciliation, fresh exact-tree proof
with transcripts), plus tests: red-reap, rm-partial, keep
preservation, collision, malformed-KEEP, hang-timeout.

## 11. Review-discipline notes

- No code modified; no containers touched beyond one read-only
  `docker ps -a`; no foreign containers used as fixtures; no
  foreign images pulled or removed.
- Peer-blocked hermetic unit-root recorded as a separate
  dependency (§5), not a finding; peer files untouched.
  Protocol note: one research child reported line reads of
  peer `devseedui.go` against the no-touch instruction while
  another declined; the reviewer did not open peer files and
  treats the 7-vs-8 skip count as an unresolved dependency
  detail — it does not affect the verdict either way.
- No tests were re-run for this review; all verdicts rest on
  inspected bodies (reviewer re-read every decisive file:line)
  plus the in-commit proof artifacts. Nothing already accepted
  was reopened.
