# NF-03 Fast-Follow Implementation Plan (prompt9_plan v1) — PLANNING ONLY

Target: `plans/vision/prompt9.md` (NF-03: binding-order-dependent
forced-mark admission). No implementation authorized by this plan.

## 1. Background and defect statement

F-03 established forced-mark admission: every bound flow version
consuming an approval must mark ≥1 applying Tx AFTER the approval's
Wait site (`requireApplyingTx`, `runtime/execb/signals.go:250`).
The follow-up adversarial review
(`plans/evidence/vision/ap1-remediation-adversarial-review.md`, NF-03)
found the check runs ONLY from `BindApproval` over currently-bound
flows (`signals.go:206`), while `BindFlow` performs no reciprocal
validation. Binding approval-first then an unmarked flow therefore
admits a combination that bypasses the mandatory apply-time
subject-revision check (window-2; window-1 delivery lock unaffected).

Required invariant: **binding order must never change whether an
invalid approval/flow combination is accepted.**

Scope envelope (from prompt9): minimal fix + deterministic regression
tests + `plans/evidence/vision/ap1-nf03-fast-follow.log`. Do NOT touch
NF-01, NF-02, NF-04; do NOT reopen F-01–F-05, other M-items, or accepted
architecture unless NF-03 exposes a concrete blocking dependency.
Do NOT modify the adversarial report (historical record).

Standing constraints carried forward: Taskfile-first zero-CLI rule;
TDD red-then-green; tri-state verdicts; frozen kernel/T1/v3 boundaries
(no new primitives, no second authorities); no commits/pushes/merges/
deploys/prod migrations; disposable Docker PG only; preserve all dirty
worktree entries; never `git stash`; `plans/vision/todo.md` sole
tracker (append-only dated lines; flip boxes only on proven completion).

## 2. Phase 1 — Investigation checklist

Inspect current source (do NOT trust the review's line numbers):

1. `BindApproval` (`runtime/execb/signals.go`): full body — order of
   flow-existence check, `subscribedUnion` check, mirror check, binder
   presence, `requireApplyingTx` loop over `flowSnapshot(op)`, and the
   `h.signals[op][name]` insert. Confirm all validation precedes the
   insert (no partial state today).
2. `BindFlow` (`runtime/execb/flow.go`): validation phase vs locked map
   phase (`flowsMu.Lock`), defined-check, lineage scan, `boundFlow`
   construction, insert. Identify the exact insertion point for the
   reciprocal check (after `boundFlow` is built, before insert).
3. `requireApplyingTx`: confirm it is pure (inputs: op, ver, boundFlow
   value, signal name; reads only `bf.manifest.Sites`; no registry or
   lock interaction) — safe to call under a held lock from either path.
4. `flowsMu` discipline (`runtime/execb/execb.go` struct comment + all
   holders): enumerate every `Lock`/`RLock` site and confirm the
   no-helper-under-lock rule (Go RWMutex self-deadlock). Critical for
   Phase 2: `BindApproval` currently calls RLock-taking helpers
   (`flowBound`, `subscribedUnion`, `flowSnapshot`).
5. `h.signals` guard status: confirm it is UNGUARDED (M-15 covered only
   the flow maps). Enumerate all readers/writers of `h.signals`
   (bind-time and worker/delivery-time) to scope the lock extension.
6. `boundSignal` shape: confirm `decl.IsApproval` reliably distinguishes
   approvals from general signals (needed so `BindFlow` checks only
   approval entries; fail closed if ambiguous).
7. Forced-mark representation end-to-end: translator mark
   (`flowtranslate` TxApproval/site `Approval` field) → manifest →
   runtime admission (`requireApplyingTx`) → apply-time check (F-03
   marked-Tx revalidation). Confirm which layers already pin the mark
   and that the apply-time check is untouched by this fix.
8. Call-site census: all `BindApproval`/`BindFlow` callers (repo-wide
   grep incl. `miniapps/`, `server/`, `cmd/`). Review asserts all
   approval call sites are test-only and flow-first and mom has no
   approvals — RE-VERIFY, do not assume.
9. Existing forced-mark tests: `approval_enforce_test.go` + reshow legs;
   record names for the Phase 4 must-stay-green list.

Phase 1 exit: a written statement of (a) the classification rule for
"flow requires apply-time revalidation", (b) where that requirement is
represented at bind time, (c) confirmation both bind APIs can enforce
the same invariant with existing state + `flowsMu` and no contract
change — or a concrete BLOCKED dependency with evidence.

## 3. Phase 2 — Design

### 3.1 Recommended design (single-lock symmetric admission)

Extend the existing `flowsMu` discipline to cover the approval side of
the bind pair. No new mutex, no new registry, no new authority, no
public-contract change:

- `BindFlow` (already holds `flowsMu.Lock` for its map phase): after
  building the new `boundFlow` value and BEFORE insert, iterate
  `h.signals[op]` directly (lock already held — no helper call);
  for each entry with `decl.IsApproval`, run
  `requireApplyingTx(op, ver, newBoundFlow, signalName)`; on error
  return WITHOUT inserting (no partial state).
- `BindApproval`: take `flowsMu.Lock` for ONE atomic critical section
  covering the bound-flows read AND the `h.signals` insert (this closes
  the check-then-act race a split RLock/Lock would leave). Inside the
  section use DIRECT map access only (no `flowBound`/`subscribedUnion`/
  `flowSnapshot` helper calls — self-deadlock rule); replicate their
  read logic inline (existence check, subscribed-union membership,
  version snapshot for the `requireApplyingTx` loop).
- `BindSignal` (general signals): assess in Phase 1 whether its
  `h.signals` write needs the same Lock for map safety once `BindFlow`
  reads `h.signals[op]`. If yes, apply the same direct-access-under-Lock
  refactor (no semantic change; pure guard extension). Worker/delivery
  `h.signals` readers: read-only post-wire-up — document why they need
  no change (or guard them if Phase 1 finds a concurrent-mutation path).
- `requireApplyingTx` itself: UNCHANGED (already the shared pure
  predicate — this satisfies "equivalent shared validation mechanism"
  with zero duplication).

Why this closes NF-03 at the invariant level: with both binds serialized
by one lock and each bind validating the pair it completes, EVERY
(flow-version, approval) pair is checked by whichever bind lands second,
in every order and every interleave. There is no intermediate state in
which an invalid combination is registered, hence none in which it is
usable (`DefinitionFor`/resolve only see inserted state).

### 3.2 Lock-safety argument (must be re-verified during implementation)

- Single lock (`flowsMu`); no lock ordering to violate; no second mutex.
- No helper-called-under-lock anywhere on the bind paths after refactor
  (audit every call inside the new critical sections: pure functions +
  direct map access only).
- No DB, no I/O, no closures executed under the lock (closures built in
  `BindFlow` run later, as today).
- `DefinitionFor` already holds `Lock`; it must not call the refactored
  bind paths (verify — it doesn't today).

### 3.3 Rejected alternatives (record rationale in the evidence log)

- Split RLock-then-Lock in `BindApproval`: leaves a check-then-act race
  against concurrent `BindFlow` (invalid pair admitted between snapshot
  and insert). Rejected — fails requirement 85.
- Separate approval mutex: introduces lock ordering (`flowsMu` ↔ new
  mutex) across two bind paths for one defect. Rejected — larger
  deadlock surface than extending the existing single lock.
- Runtime-only (resolve-time) rejection without bind-time refusal:
  violates the prompt's bind/admission-time rejection requirement.
  Rejected (apply-time check stays as defense-in-depth, untouched).

### 3.4 Edge cases to nail down in implementation

- Approval bound for a flow with NO versions yet: `BindApproval`'s
  flow-existence check fails today ("bound to unbound flow") — Sequence B
  therefore needs flow-exists-but-unmarked vs approval-before-ANY-flow
  distinguished in tests; the reciprocal fix covers approval-then-flow
  where the flow bind is what completes the pair. Test B3/B6 accordingly
  (bind approval against an already-bound MARKED flow, then attempt the
  unmarked version/second flow — or relax-and-check per Phase 1 findings;
  do NOT silently change the unbound-flow refusal).
- Multi-version: check applies per version (`requireApplyingTx` takes
  ver + boundFlow); re-binding an identical version stays idempotent.
- Failed bind purity: validate-before-insert on both paths; on error the
  registry must be byte-identical to pre-call (assert in tests via
  `flowSnapshot`/`flowVersion` reads + a follow-up valid bind).

## 4. Phase 3 — Regression tests

Location: `runtime/execb/` following existing conventions
(`newFlowWorld`-style harness, real disposable PG via `task
runtime:test:db`, deterministic — barriers/channels, NO sleeps).
Each test states why it fails pre-fix:

1. Flow-first rejects unmarked (Seq A3): bind unmarked flow → bind
   approval → expect `requireApplyingTx` error. (Pre-fix: PASSES —
   guards against refactor regressions of the existing direction.)
2. Flow-first accepts marked (Seq A6): bind marked flow → bind approval
   → success. (Pre-fix: passes; pins no-valid-config-breakage.)
3. Approval-first rejects unmarked (Seq B3): bind approval → attempt
   unmarked flow bind → expect rejection naming the missing mark.
   (Pre-fix: FAILS — flow admitted; THE NF-03 proof.)
4. Approval-first accepts marked (Seq B6): bind approval → bind marked
   flow → success. (Pre-fix: passes; pins the valid order.)
5. No partial state: after each rejection in (1)/(3), assert registry
   shows no trace (flow version absent / approval absent via read
   helpers) and `DefinitionFor` behavior unchanged.
6. Valid-after-invalid: rejected attempt followed by corrected bind
   succeeds (both orders). (Catches poisoned-state bugs.)
7. Forced-mark layers intact: existing translator reject + apply-time
   revalidation legs re-run green (cite names from Phase 1.9; no new
   test needed if coverage exists, else add the missing pin).
8. Concurrency (required IF concurrent binding is supported — Phase 1
   decides; `flowsMu` + the M-15 race test suggest it is): deterministic
   barrier test spawning N `BindFlow` (mixed marked/unmarked versions)
   × M `BindApproval` goroutines with a shared start gate; join; assert
   (a) no panic/race under `-race`, (b) every ADMITTED pair passes
   `requireApplyingTx`, (c) at least the invalid combos were rejected.
   Assert on observable registry state, not helper internals.

TDD order: write (3) first, watch it FAIL pre-fix (RED evidence), then
implement, then the rest green. Capture exact commands + exit codes.

## 5. Phase 4 — Verification gates (in order)

1. Focused: `GOFLAGS='-v -run=<NF-03 tests> -race -count=1`
   `task runtime:test:db` (proves the fix; exit code recorded raw, no
   outcome-masking pipes — capture to file, then grep the file).
2. Approval/signal/flow neighbors: F-03 battery (`approval_enforce`
   tests), `signals_test.go`, `TestFlowRegistryConcurrentBindAndServe`
   under `-race` (both original race orderings protected).
3. `flowtranslate` suite: `go test ./flowtranslate/ -count=1` (translator
   mark layer untouched — confirm green).
4. `task runtime:test` (hermetic: gofmt + vet + unit).
5. `task runtime:test:db` FULL (required — changed code is on execb's
   execution path; also catches M-batch-style cross-test interference).
6. `task policy:check`.
7. `./scripts/release/ci-parity.sh` — warranted only if CI/task surface
   changes; else record "not warranted: no CI/task change" explicitly.
8. Frozen-boundary checks: v3 digest
   (`sha256sum plans/api/interface_consolidated_v3.md` ==
   `4fbbd83b…ff8e`), `git status --short kernel/ t1/` empty, grep that
   no new Kernel primitive/authority was added.
9. `task sdk:test` / mom host: NOT warranted (no sdk/miniapp surface
   change) — record the rationale, do not run for ceremony.

Verify explicitly: F-03 race tests green; both race orderings protected;
apply-time revalidation still mandatory (untouched code path + legs
green); no new race/deadlock (full `-race` suite); digest unchanged;
kernel/t1 untouched.

## 6. Risks and mitigations

- `h.signals` concurrent readers on worker paths: if Phase 1 finds any
  serve-time mutation path, scope grows slightly (guard readers with
  RLock). Mitigation: census in Phase 1.5 before writing code.
- `BindSignal` refactor churn: same-file, same-pattern change; keep the
  diff to lock + direct-access only, zero semantic change.
- Test-harness gaps for approval-first sequencing (unbound-flow refusal
  interplay, §3.4): resolve in Phase 1 by reading the current refusal
  order; encode the resolved semantics in tests, never weaken a refusal
  to make a test pass.
- Full-suite time (~3 min execb): acceptable; run once at the end, not
  per iteration (targeted legs during development).

## 7. Deliverables and completion criterion

1. Minimal fix (expected: `runtime/execb/signals.go`,
   `runtime/execb/flow.go`, possibly `runtime/execb/execb.go` comment
   updates for the extended discipline).
2. Deterministic regression tests (§4 list).
3. `plans/evidence/vision/ap1-nf03-fast-follow.log` with: root cause,
   files changed, invariant, both-order results, concurrency findings,
   exact commands + true exit codes, race results, digest + frozen
   checks, remaining limitations.
4. Final concise report: changed-file list, invariant-level explanation,
   test evidence, worktree-preservation confirmation, `PASS`/`FAIL`/
   `BLOCKED` verdict, push-readiness note (AP1 changes needing a
   reviewed commit — WITHOUT staging/committing).

Complete only when: both orders enforce the same invariant, invalid
combos cannot become usable, apply-time revalidation stays mandatory,
and regression + race tests pass. Then STOP — no NF-01/02/04, no Git
publication.
