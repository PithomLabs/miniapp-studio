# Bug5 — Recurring local-gate flake diagnosis (TestDevTestConcurrentRunsIsolated)

Status of this file: diagnosis prompt for the coding agent. No fix
has been attempted for the flake yet; band-aids (rerun-until-green,
skip, sleep) have been used only to continue other work and are
recorded here as evidence, not as resolution.

AMENDED 2026-12-13 per owner prompt review (PASS WITH AMENDMENTS):
the four "Additional review amendments" below are binding and
inserted into the relevant sections. Authorization scope for this
dispatch: INDEPENDENT READ-ONLY DIAGNOSIS ONLY — no implementation,
no commits of code, no push. Local reproduction construction
(ephemeral containers the diagnostician creates and cleans up) is
the only execution permitted; no full gate reruns.

---

## Prompt for the coding agent (copy/paste)

```
You are the diagnosing coding agent for Miniapp Studio v0.2.0.
Diagnose the recurring local-gate failure below at root cause and
specify (and, only if the owner separately approves implementation,
land) the smallest sound fix at the owning component. Start with
a read-only diagnosis report back before touching code unless the
owner's dispatch instruction says otherwise. Inspect source, call
paths, tests, and transcripts yourself; do not trust summaries.

NO BAND-AIDS (hard rules):
- No rerun-until-green as a fix, no added sleeps/polling delays
  without a mechanism, no test skips/narrowing, no weakened
  assertions, no loosened timeouts without a measured model.
- No claiming a fix from a single green run: acceptance needs a
  load reproduction loop (below) staying green.
- Preserve all other worktree state. NOTE: this worktree has
  UNCOMMITTED flag-shift fix edits (Taskfile.dev.yml conditional
  --org, cmd/studio/flybind.go equals-form mint args + leading-
  dash refusal, flybind_test.go regression) from the immediately
  preceding task — they are unrelated to the flake; do not revert,
  stash, or sweep them into unrelated commits. Preserved dirt
  (AGENTS_CONTAINER.md, cmd/studio/devtestreap*.go,
  scripts/runtime/test-db.sh, localgate artifacts) is untouched
  by policy: never stage/commit/reset it.

CONTEXT
- Worktree: /home/chaschel/Documents/go/worktrees/studio-v02-impl
- HEAD: e55a2f3 (origin vision/v02-impl == a72c252; local range
  3bc6b25..e55a2f3 unpushed mint-inside-bind work).
- The flake: TestDevTestConcurrentRunsIsolated in
  github.com/PithomLabs/miniapp-studio/cmd/studio, exercised by
  `task dev:test` (local Docker PG18 gate, ephemeral managed
  containers) inside `task framework:check`.

FAILURE CORPUS (verbatim signature, 4 occurrences)
"studio: dev test: endpoint guard: dbenv: server version check:
failed to connect to `user=postgres database=postgres`:
127.0.0.1:<ephemeral-port> (127.0.0.1): failed to receive
message: read tcp ...: read: connection reset by peer"
--- FAIL: TestDevTestConcurrentRunsIsolated (~4-7s)
Transcripts (localgate-*/go-test.jsonl under
plans/evidence/test-overhaul/):
- localgate-20261212T175722Z-p3280312 (FAIL, bug2 closeout attempt 1)
- localgate-20261212T175836Z-p3289858 (FAIL, attempt 2, same signature)
- then PASS on settled rerun + in framework:check
  localgate-20261212T180704Z-p3326387 (257/0/3)
- localgate-20261213T052902Z-p3831568 (FAIL, mint-inside-bind gates)
- localgate-20261213T053606Z-p3859401 (PASS rerun, 260/0/3)
- localgate-20261213T055129Z-p3890910 (FAIL, flag-shift gates)
- localgate-20261213T055848Z-p3917373 (partial: run aborted by
  owner mid-flight; result unknown — do not cite as pass/fail)
Plus ~6 interleaved full-gate PASSes at 257-260/0/3.
Pattern: fails under load immediately after heavy local gate/
compile activity (back-to-back framework:check or tally runs);
passes after a settle pause. Standalone `go test -run
TestDevTestConcurrentRunsIsolated` SKIPS in 0.008s without the
gate harness env — reproduction requires the dev:test harness
path (scripts/runtime/test-db.sh ephemeral containers + hermetic
env), not a bare go test.

ROOT-CAUSE EVIDENCE REQUIREMENT (binding, item 1):
A TCP connection reset alone does NOT establish a PostgreSQL
startup/readiness race. Correlate each failure timestamp with:
Docker container state and restart count; container creation/
start/health events; PostgreSQL logs at the exact failure
timestamp; host-port mappings and container IDs for BOTH
concurrent runs; PostgreSQL readiness state at the moment of
the failed version check; available CPU/memory/disk-I/O pressure
evidence. Explicitly distinguish, with discriminating evidence:
  - PostgreSQL readiness race (container alive, readiness flips
    around the failed check)
  - Container lifecycle failure (restart/exit/OOM/destruction
    around the failure)
  - Port allocation/mapping race (conflicting or misattributed
    host-port mappings)
  - Concurrency/resource pressure (correlated host/Docker daemon
    pressure WITHOUT container replacement evidence)
  - Guard timing defect (guard runs before its documented
    readiness prerequisite)
Do not select a hypothesis without discriminating evidence; do
not infer readiness from failure-after-heavy-compile correlation.
Do not default the fix to dbenv merely because the error
surfaces in the endpoint guard — establish which component
(guard, harness lifecycle, container readiness) violates its
contract.

RED/GREEN ACCEPTANCE PROTOCOL (binding, item 1 fix acceptance):
- Deterministic RED reproduction of the original failure BEFORE
  any fix is proposed as sufficient.
- After an independently approved fix: >=20 CONSECUTIVE successful
  executions of the ACTUAL harness-enabled
  TestDevTestConcurrentRunsIsolated under controlled parallel
  compilation load. SKIP never counts as success — the test must
  actually execute and pass every iteration.
- Isolated fresh resources per iteration; cleanup verified per
  iteration. No automatic retries, sleeps, or hidden recovery
  loops. Any failure resets the consecutive-success count.
- Retain per-iteration results (not only an aggregate count).
- Afterwards run full `task dev:test` and
  `task framework:check` at the same source revision.

DIAGNOSE (verdict + mechanism file:line + discriminating evidence
+ fix specification per item)

1. FLAKE ROOT CAUSE (primary).
   Trace the exact path: TestDevTestConcurrentRunsIsolated ->
   concurrent `dev test` runs -> managed ephemeral PG container
   lifecycle (scripts/runtime/test-db.sh + cmd/studio devtest*)
   -> dbenv endpoint guard server-version check (locate the
   dial/version query and its retry/readiness semantics).
   Answer with evidence, not vibes:
   a. What exactly resets the connection? (PG still starting and
      rejecting, container restarting/dying, port allocation race
      between concurrent runs, socket backlog overflow under
      load, or guard racing container readiness by design?)
   b. Is there a readiness wait anywhere (container health/pg_isready
      equivalent, poll loop) and does the version check run before,
      during, or after it? Cite lines.
   c. Does the failure correlate with system load (CPU/disk) via a
      mechanism (slow container start -> check fires before listen
      socket ready -> reset instead of refused?) — pgx dial errors
      differ: connection refused vs reset by peer vs EOF; explain
      which state produces THIS signature.
   d. Owning component verdict: test harness lifecycle (missing/
      racy readiness), dbenv guard robustness (single-shot check
      where a bounded readiness poll belongs), endpoint-guard
      test-provisioning code, or environment (Docker/host).
   e. Reproduction: deterministic local repro WITHOUT the full
      gate — e.g. fault-injected listener that resets the first
      N connections, or delayed-start container shim — RED first.
      Then fix at owning component and prove: loop the repro +
      the real test under load (parallel compile load) >=20 runs
      green, plus full dev:test + framework:check green.
   Fix-spec constraints: readiness polling must be bounded with
   measured rationale (not sleep-and-hope); no assertion changes
   to the isolation property under test; no skip.

EVIDENCE COMPLETION SEMANTICS (binding, item 2):
Every execution gets a unique attempt directory. Distinguish
IN_PROGRESS / PASS / FAIL / ABORTED explicitly. A completed
result records its actual command, source revision, exit status,
terminal marker, and transcript reference. Completed evidence is
promoted ATOMICALLY from a temporary artifact only after
completion; an unfinished attempt retained as IN_PROGRESS or
ABORTED is identifiable through the ABSENCE of its completion
marker even if the process died before writing one. Never
overwrite a previous completed result (pass OR fail) with an
incomplete rerun. This is documentation/process ONLY unless an
existing evidence-retention script is proven to own the defect.

2. GATE-EVIDENCE HYGIENE (secondary, bounded).
   The flag-shift framework rerun was aborted mid-flight by the
   owner; plans/evidence/v0-2-0-impl/g6-zerocli-flagshift-
   frameworkcheck-v1.log currently retains the FIRST failed
   attempt (055129Z) while a partial second transcript exists.
   Assess: what should the re-run/retained-log protocol be so an
   aborted gate never leaves misleading evidence (header exit vs
   body mismatch, partial transcript dirs)? Specify the minimal
   convention (e.g. header written only on completion, tmp+rename,
   or explicit ABORTED marker) — documentation/process only,
   no code unless a script owns the retention path.

FLAG-SHIFT CLASSIFICATION RULES (binding, item 3):
Classify against the ACTUAL expanded argv semantics and the
invoked CLI's parser. A bare optional flag at command end is NOT
automatically safe (an option without its required value may
error); a following positional argument is NOT automatically
safe either (it may be consumed as the option's value — the
fly-bind failure mode). House rule:
- Optional flag + value: conditionally include BOTH together.
- Equals-form (--flag=value): only where empty-value semantics
  are intentional AND parser behavior is verified.
- Required value: guarantee nonempty default or fail before
  invocation.
- Boolean flags: never attach optional string variables as
  their values.
This audit is read-only; do not modify other Taskfiles during it
and do not touch the existing fly-bind correction.

3. FLAG-SHIFT CLASS AUDIT (tertiary, quick).
   The fly-bind bug (empty {{.FLY_ORG}} shifting --force into
   --org's value) was fixed locally (uncommitted, see Context).
   Audit all Taskfile*.yml for the same class: bare optional-value
   flags (e.g. `--flag {{.VAR}}` where VAR may be empty) followed
   by another flag; list every occurrence with file:line and
   verdict (safe-because-next-token-is-value-position/terminal,
   or exposed). Specify the house pattern (conditional {{if}}
   inclusion or equals-form) per exposed site. No drive-by fixes.

DELIVERABLE (diagnosis report first):
- Per item: verdict (test-harness defect / product-code defect /
  environment / process), mechanism with file:line citations,
  discriminating evidence (what observation separates the
  hypotheses — especially 1a/1c), fix specification at the owning
  component, reproduction + acceptance criteria (load loop counts,
  gate streaks), residuals.
- Explicitly state what you could NOT reproduce and what extra
  evidence (logs, timing, container state) would settle it.
- Do not commit fixes, push, or touch the preserved-dirt files
  without the owner's separate implementation instruction.
```

---

## Execution plan after diagnosis

1. Coding agent returns the diagnosis report (read-only first).
2. Owner approves/rejects the fix spec per item.
3. Implement at owning component with RED→GREEN load-loop proof; gates (`dev:test` streak, `framework:check` retained log naming the correct transcript, secret scan).
4. Focused commits + evidence; the in-flight uncommitted flag-shift edits are committed separately on their own merits (they are not part of this diagnosis except item 3's audit may touch the same Taskfile line).
5. Stop before any push/hosted rerun — publication remains owner-gated as before.
