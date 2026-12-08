# Independent Adversarial Review — Miniapp Studio Phases 1–3 (WU-KLIB, WU-SPEC, WU-ADM, WU-KEFFECT, WU-RTB/C, WU-DRY)

Brief: `plans/prompt64.md`. Review-only; no code modified. Report version: v1.

## 1. Executive verdict — BLOCKED

Ten confirmed HIGH findings block Phase 4. The security gates are bypassable by
construction (H1: approval/deploy never enforce Go admission; H2/H3: Class-D
determinism gate evasions, all reproduced), one frozen K7 contract element is
missing three of its named behaviors (H4), and the flagship Class B/C runners
have crash-recovery and double-execution defects (H5–H8, all reproduced),
including permanent tick wedging, concurrent double execution, silent item loss
on resume, and idempotency-key injection. The effect path has an authorization
gap on every retry/resume (H9) and discards mandatory quarantine evidence
(H10, reproduced). No CRITICAL finding: no live Go execution plane exists yet,
so the gate bypasses are latent rather than remotely exploitable — but the
brief's BLOCKED rule triggers on confirmed HIGH issues and foundational
contract violations regardless.

## 2. Scope inspected

Baseline: branch `main`, HEAD `3123282fe1d1cd3c9082dfacc06af135b43ab72b`.
No prompt64 implementation report exists in the tree; the surface below was
reconstructed from `git status` (11 modified + 12 untracked entries) and
import/call tracing, not from any file list.

- New module `kernel/` (`github.com/PithomLabs/miniapp-kernel`): `doc.go`,
  `identity/`, `tenant/`, `authz/`, `audit/`, `idempotency/`, `journal/`,
  `retry/`, `receipts/`, `pgstore/` (+3 up/down migrations), `kerneltest/`
  (conformance), `minirun/` (tick/batch/DoEffect/cursors), `dryrun/`.
  ~4.5k lines Go. Note: the brief's `minirun/` path assumption is stale;
  the runners live at `kernel/minirun/`.
- New `admit/` (Studio-side, root module): `admit.go`, `summary.go`,
  tests, 5 fixtures.
- Modified: `spec/primitives.go`, `geninput/` (+test), `genbuild/` (+test),
  `cmd/studio/appcontract.go`, `cmd/studio/appreview.go` (+test),
  `Taskfile.yml`, `plans/roadmap8.3_status.md` (strategy prose, no T2 claims).
- New `Taskfile.kernel.yml`, `Taskfile.miniapp1.yml` (stale: target
  `miniapps/leadestimate/` does not exist).
- Integration paths traced beyond the diff: `approve/` (ceremony/binding/
  record), `deploy/` (bundle/shipped files/consume/run), `runner.Admit`,
  `spec` risk/trust enums + autonomous gate, non-denied Studio packages
  (`deploy`, `fly`, `gateway`, `connector`, `secrets`, `control`, …).
- Out of scope, boundary-checked only: `miniapps/mom_n_pop/` (plans only,
  no Go), `plans/prompt63*.md`, mom-n-pop plans. No kernel code touch.

Frozen contracts read first: `plans/roadmap8.3.md` (906 lines),
`plans/roadmap8_plan.md`, `plans/mode.md`, `docs/DBOS.md` (§6–7).

## 3. Architecture compliance

- Eight-primitive closure holds: no ninth primitive, no DBOS/workflow
  engine, no provider/credential code in `kernel/` (O1). `minirun`,
  `dryrun`, and cursors are WU-RTB/C/WU-DRY runtime scaffolding, but
  cursors lack any contract (M7) — the one closure-adjacent smell.
- Kernel self-containment verified: zero `miniapp-studio` imports in
  `kernel/`; externals are `miniapp-kernel/*` + pgx only; the
  `MODULE-BOUNDARY-OK` gate passes; root `go.mod` has no kernel
  replace/require (O2). One canonical `pgstore` pool/migration path.
- Contract completeness fails twice against §3.7.1: K7 is missing
  jitter, Retry-After, and typed failure classes (H4), and K4/K8 lack
  typed fields the contract names (M5). K5's "durable transition
  evidence" is violated by H10.
- The §3.7.5 layered enforcement is half-built: `kerneltest` exists
  but omits the mandated K7 Retry-After suite (H4), omits cursor
  semantics entirely (M7), and never verifies receipt/audit writes on
  the success paths it pins (§9 gaps). Admission exists but is wired
  to nothing that enforces it (H1).

## 4. Security and authority review

- K1/K2 propagation is sound; absence fails closed; the no-ctx-binding
  store design is contract-compliant but gives confused callers zero
  resistance (O3). K3 Check is default-deny with one panic hole (L2).
- Authorization coverage ends at the first attempt: DoEffect checks K3
  once, while `journal.Retry`/`Resolve` and ATTEMPTING recovery are
  unauthenticated primitives with no authorized composition (H9) —
  the brief §J "revocation between attempts" scenario is unhandled.
- Admission (`admit.Check`) is a gate with five reproduced bypasses
  (H2, H3, M8, M9) plus a default-allow deny-list (M13), and — more
  fundamentally — its verdict binds nothing downstream (H1): approval
  binds spec+intent digests only, the ceremony shows no admission
  signal, and Go code is outside the shipped bundle.
- Audit: append-only holds in both sinks, but failure-path evidence is
  swallowed in three places (M4), denial auditing is best-effort, and
  quarantine-resolution evidence vanishes (H10).

## 5. PostgreSQL and concurrency review

- T2 conformance passes on PG 16.16 and 18.7 (executed here, §9); SQL
  is version-safe by inspection (O5). K5 transitions serialize
  correctly (row locks + conditional updates); race suites pin
  single-winner Begin/Decide/Claim.
- K6 has no lease, age, owner, or release: the contract exposes no
  claim timestamp though the schema records one, and the doc-comment
  "drive-timeout" policy is unimplementable (H5, O10). This one root
  cause wedges crashed ticks permanently and lets duplicate batch
  drivers double-execute (H6, reproduced: 2 executions).
- Boot-time `Migrate` has no advisory lock; 3 of 4 concurrent first
  boots fail (M2, reproduced). Down migrations leave phantom version
  rows (L4). Memory/pgstore diverge in unpinned ways (M3).
- Receipt write-once holds both sides; but the Decide→receipt→audit
  chain is three non-atomic writes with no tx composition through
  DoEffect, and crash windows leave decided-but-unreceipted effects
  with no repair path (folded into H9/H10 remediation).

## 6. Class B/C review

- Tick: single-winner + bounded duplicate await + terminal replay all
  hold and are race-tested. Recovery does not: winner crash, pre-run
  audit failure, and empty-actor input all wedge the tickID forever
  (H5). Unstable tickIDs fork effects (documented, caller-owned).
- Batch: MaxItems/duplicate-ID/empty-ID refusal holds pre-effect.
  Resume is position-based and validates length only: reordered or
  substituted same-length lists silently lose items while reporting
  success with inconsistent counts (H7, reproduced). Item keys are
  raw `batchKey + "/" + itemID`: separator injection collides
  distinct (batch, item) pairs, skipping handlers while recording
  Done (H8, reproduced). Cursor Save is a blind upsert, neither
  atomic with item outcomes (brief §I requires atomicity) nor fenced
  (M1); cursors have no Validate/conformance (M7). Abort-resume and
  Continue partial-failure semantics are correct as specified.
- DoEffect order (authz→open→begin→attempt→decide→receipt→audit) is as
  documented, with denial journaling nothing (pinned by test). Gaps:
  no authz on retry/resume (H9), invalid attempt outcomes abandon an
  open attempt (M10, reproduced), receipt/audit never verified by
  conformance (§9).

## 7. Admission and dry-run review

- `admit.Check` correctly rejects its fixtures, fails closed on
  toolchain loss and parse errors, and justifies escapes sanely. It is
  nevertheless bypassable five ways, each reproduced: `**`/unmatched/
  non-recursive Files globs skip determinism silently (H2),
  `rand.Method()` calls and dot-imports evade the AST check (H3),
  symlinked package dirs are compiled but unscanned (M9), and the
  module prefix match admits `mod-evil` under allow `mod` (M8).
  Transitive helper-module imports are never inspected (M8).
- Manifest handling: trailing JSON garbage accepted, any read error
  degrades to valid `no_manifest`, manifest owner/id never cross-
  checked against spec/caller (M11). Crash-test presence is gated but
  "must be green" is enforced nowhere and globs may name non-tests
  (M14). Wiring: only `app validate` calls Check, only when
  `miniapp.json` exists; `review`/`approve`/deploy never do (H1, M12).
- Dry-run: memory-only by construction (good), deterministic
  run-twice-identical (pinned). But Plan drops all evidence payloads,
  all cursor state, and all ordering (M6): golden files prove
  control-flow only and cannot see receipt/provider-ref drift, error-
  text drift, or decision-order changes. `dryrun` is not in the T1
  gate task (L1). Current crypto/rand rule recorded in O4.

## 8. Findings register

Evidence grades: [C] confirmed by code inspection, [R] reproduced by a
safe test, [I] inferred but not reproduced, [U] unverifiable here.
All [R] probes ran in `/tmp/adv64/` (throwaway modules with `replace`
directives) and, for pg probes, disposable `advreview-pg16/18`
containers on ports 5566/5567, removed afterwards. The repo was not
modified.

### [HIGH] H1 — Go admission binds nothing: approval and deploy never enforce it

- **Affected area:** `cmd/studio/appreview.go` (`appValidate`,
  `appReview`, `approveBinding`), `deploy/bundle.go`, `approve/`.
- **Evidence:** `admit.Check` has exactly one production caller:
  `appreview.go:99`, reached only when `miniapp.json` reads cleanly;
  otherwise the envelope reports `State: valid, Admission:
  no_manifest` (`appreview.go:112-114`). `appReview` never calls
  Check (only `Summarize`, line 173). `approveBinding`
  (`appreview.go:293-353`) calls `admittedSpec` (spec only) +
  `deploy.Build`; no admission input. `shippedFiles`
  (`deploy/bundle.go:37`) is `miniappspec.json` + `intent.md` only —
  no manifest, no Go code. `approve.Binding`/`Record`
  (`approve/approve.go:50-60,110-115`) carry spec + bundle digests
  only; the ceremony display (lines 125-130) shows no admission
  signal. [C]
- **Invariant violated:** mode.md §5 (admission refuses violating
  code — a refusal nothing consumes is not enforcement);
  roadmap8.3 §3.7.5(5) gate binding; brief §K (backward-compatible
  bypass; staleness after mutation).
- **Failure scenario:** (a) omit `miniapp.json` from a Go workspace:
  `validate` reports valid, `review`/`approve`/deploy proceed, zero
  admission findings possible. (b) keep a manifest that fails
  admission: `validate` fails, but `approve --operation deploy`
  succeeds anyway — it never re-checks. (c) validate, then mutate Go
  code: approval binds no code digest, so the mutation is
  undetectable downstream.
- **Impact:** The M1 rails are advisory. Any Go execution — local
  runs now, any future execution plane — bypasses every WU-ADM rule
  by deleting one file or by using the approve verb directly.
- **Why existing tests miss it:** `TestAppValidateAdmission` pins
  validate-time behavior only; no test exercises approve/deploy with
  a failing or absent manifest, and none asserts Go code is in the
  approval binding.
- **Required correction:** Define the enforcement point: either Go
  workspaces require admission-pass recorded into the approval
  binding (manifest + code digests bound, staleness rejected), or —
  if no Go execution plane exists yet — record admission as
  currently unenforced and gate the future plane on this finding.
  Distinguish `os.IsNotExist` from other read errors (fail closed).
- **Regression evidence required:** CLI tests proving approve/deploy
  refuse (i) a workspace whose manifest fails admission, (ii) Go
  code mutated after validate, and (iii) `.go` files present with
  no manifest — or an owner decision, recorded, that Go admission is
  intentionally unenforced until the execution plane lands.

### [HIGH] H2 — Class-D determinism silently skipped on unmatched / non-recursive globs

- **Affected area:** `admit/matchAny` (`admit.go:370-382`),
  `checkDeterminism` (`admit.go:230-245`).
- **Evidence:** `filepath.Match`/`Glob` do not support `**`; the
  `/*` special-case covers one level only. A `Files` glob matching
  zero files produces no finding (contrast `checkCrashTests`, which
  fails closed on unmatched globs, lines 307-319). [R] probes:
  `files: ["**/*.go"]`, `files: ["nonexistent/*.go"]`, and nested
  `sub/flow.go` with `files: ["*.go"]`, each containing
  `time.Now()` in Class D — all admitted with 0 findings.
- **Invariant violated:** mode.md §5 (admission rejects class-D
  nondeterminism); brief §K (determinism bypass resistance;
  fail-closed).
- **Failure scenario:** Author (or compromised generator) declares
  `files: ["**/*.go"]` — the natural recursive spelling — or omits a
  subdirectory; all `time.Now`/`math/rand` package calls in the
  uncovered files pass admission.
- **Impact:** Determinism gate void for any multi-directory Class D
  workflow or any `**` user; replay-unsafe workflows admitted.
- **Why existing tests miss it:** every fixture uses top-level
  `*.go` matching its files; no test covers `**`, unmatched, or
  nested globs.
- **Required correction:** Unmatched `Files` globs must be findings
  (parity with crash_tests), and coverage must be defined
  (recursive `**` support or an explicit error rejecting it).
- **Regression evidence required:** Fixture tests for `**`,
  unmatched-glob rejection, and nested-dir coverage (finding
  present), plus a positive test that `**` actually covers nested
  files once supported.

### [HIGH] H3 — Determinism check evaded by method calls and dot-imports

- **Affected area:** `admit/checkDeterminism` selector logic
  (`admit.go:264-287`), `nondetCalls` (`admit.go:219-225`).
- **Evidence:** Only `SelectorExpr` on a package-named ident is
  inspected. `r := rand.New(...); r.Intn(3)` (method on a value)
  and dot-imported `Now()` (no selector) never match. [R]: both
  probes admitted with 0 findings. Positive control (repo fixture:
  `time.Now` + `rand.Intn`) still flags, proving the bypass is in
  the matcher, not the harness.
- **Invariant violated:** Same as H2; the check's own stated scope
  ("no wall-clock or math/rand calls", `admit.go:9-10`).
- **Failure scenario:** `import . "time"` + `Now()`, or
  `rand.New(rand.NewSource(seed)).Intn(n)`, in a covered Class D
  file: admitted, replay-nondeterministic.
- **Impact:** Trivial, natural-spelling evasions of a security gate
  within its documented scope.
- **Why existing tests miss it:** `fail-determinism` exercises only
  direct package-selector calls.
- **Required correction:** Detect `math/rand` typed values' methods
  (or forbid the import in Class D bodies) and dot-imported
  nondeterministic idents; or narrow the documented rule with an
  explicit residual-risk statement.
- **Regression evidence required:** Fixture tests pinning findings
  for method-call and dot-import forms (and any other accepted
  spelling), failing before the fix.

### [HIGH] H4 — K7 missing jitter, Retry-After, and typed failure classes

- **Affected area:** `kernel/retry/retry.go`, `kernel/kerneltest`
  `CheckRetry` (`effects.go:189-275`).
- **Evidence:** The frozen contract requires "typed failure
  classes, deadline/cancellation propagation, exponential backoff
  with jitter, and `Retry-After` support" (roadmap8.3 §3.7.1 K7;
  §3.7.5(3) mandates Retry-After conformance). The implementation
  has bounds/deadline/cancel only: no jitter parameter (the package
  doc, lines 4-6, claims jitter "takes an explicit caller-supplied
  source" — no such API exists), no Retry-After input, no failure-
  class vocabulary. `CheckRetry` pins none of the three. [C]
  (API absence; no execution needed.)
- **Invariant violated:** roadmap8.3 §3.7.1 (K7 row), §3.7.5(3),
  and the WU-KEFFECT scope the brief assigns to K7.
- **Failure scenario:** Every Miniapp invents its own retryability
  vocabulary; provider `Retry-After: 120` is unrepresentable, so
  adapters either ignore it (hammering providers) or sleep outside
  the policy (unbounded, untestable). No jitter API → correlated
  thundering herds after shared outages.
- **Impact:** Frozen-contract violation; the "ambiguous outcome is
  UNKNOWN, not retryable" rule (§3.7.1) has no Kernel vocabulary to
  stand on.
- **Why existing tests miss it:** `CheckRetry` was written against
  the implementation, not the contract row; it asserts delays,
  exhaustion, deadline, cancel — never the three missing elements.
- **Required correction:** Complete the K7 surface per the frozen
  row (or owner-ratify a reduced K7 — a contract change, not a
  review concession), and extend the conformance suite to the
  §3.7.5(3) list.
- **Regression evidence required:** Conformance tests pinning
  jittered schedules (seeded/deterministic), Retry-After honoring
  (delay ≥ header, capped by policy), and typed retryable/terminal/
  ambiguous classification flowing into K5 outcomes.

### [HIGH] H5 — Crashed or audit-failed ticks wedge forever (K6 has no lease/age/release)

- **Affected area:** `kernel/minirun/tick.go`, `kernel/idempotency/`
  contract, `kernel/pgstore/pgstore.go` K6 store.
- **Evidence:** `Outcome` carries no timestamp, owner, or lease;
  no release/adopt API exists. The doc promise ("callers treat
  InProgress older than their own drive-timeout as retryable",
  `idempotency.go:45-47`) is unimplementable — age is not exposed
  (the schema records `created_at/updated_at`, the contract does
  not return them). `Tick` emits `tick.started` after `Claim`
  (`tick.go:38-48`): any emit failure (DB blip, empty actor —
  actor is never validated pre-claim) wedges the key. [R]: claim
  then simulate crash → every redrive errors `tick still in
  progress`; no API recovers it.
- **Invariant violated:** roadmap8_plan W1/W2 posture (leases/
  fencing for at-least-once drivers) and brief §E ("a failed or
  incomplete claim becomes permanently wedged") / §H ("a crash at
  every execution boundary has a defined recovery result").
- **Failure scenario:** Winner crashes between Claim and Complete;
  cron redrives each fire: duplicates spin to `Await` then error,
  forever, for that tickID. A reused tickID (e.g. `nightly`)
  wedges all future fires. Same wedge from one audit outage or one
  empty-actor call.
- **Impact:** Class B flagship is crash-intolerant — the exact
  scenario the Kernel exists to survive. Recovery requires manual
  SQL against a "closed" contract.
- **Why existing tests miss it:** `CheckTick` covers happy/
  replay/race/terminal-fail only; no winner-crash, no audit-
  failure, no input-validation-ordering test.
- **Required correction:** A defined InProgress recovery rule:
  leases with fencing (or age-gated adoption with single-winner
  repair), exposed claim age, pre-claim input validation, and an
  operator story that is not raw SQL. Any second executor must be
  fenced, not merely hopeful (see H6).
- **Regression evidence required:** Crash-injection tests (claim,
  drop without decide, redrive → defined outcome, exactly-once
  effect), audit-failure tests, and empty-actor rejection before
  claim — on memory and pg.

### [HIGH] H6 — Concurrent duplicate batch drivers execute the same item twice

- **Affected area:** `kernel/minirun/batch.go:146-170` (InProgress
  redrive path).
- **Evidence:** A loser observing `!held` + InProgress cannot
  distinguish "crashed" from "running now" — no lease, heartbeat,
  or fencing — and proceeds to run the handler while the winner
  runs it. [R]: two drivers, one item, 300ms handler → 2
  executions. The loser's `Complete` then fails ("already
  recorded") after its side effect executed. [R]
- **Invariant violated:** Brief §I (concurrent batch execution
  must not duplicate effects); the runner's own "at-least-once
  per item" guarantee becomes at-least-twice under duplication.
- **Failure scenario:** Two cron hosts, one redelivered trigger,
  or a resume racing a still-running driver: both execute a
  non-idempotent item handler concurrently.
- **Impact:** Duplicate external effects — double charges, double
  messages — from the path documented as the safe redrive.
- **Why existing tests miss it:** No concurrent-driver batch test
  exists (`CheckBatch` is single-driver; only Claim/Begin/Tick
  have race tests).
- **Required correction:** Fence the redrive: single-driver lease
  per batch, or per-item attempt fencing through K5 (BeginAttempt
  already single-wins — route items through it), plus a documented
  multi-instance story.
- **Regression evidence required:** Concurrent-driver test
  asserting one handler execution per item (slow handler,
  N drivers, memory + pg), and a crash-then-resume test proving
  redrive still works once fenced.

### [HIGH] H7 — Position-based resume silently loses items; success report is inconsistent

- **Affected area:** `kernel/minirun/batch.go:110-126` (shape
  check), `139-140` (offset loop).
- **Evidence:** Resume validates `rep.Total != len(items)` only —
  never item identities or order — then applies the stored offset
  positionally. [R]: `[a,b,c]` aborting at `b`, resumed as
  `[b,a,c]`, returns `err=nil`, status completed,
  `Done:[a c]` — `b` never completed, appears in neither Done nor
  Errors, and `Completed(2)+Failed(0) != Total(3)` unflagged.
- **Invariant violated:** Brief §I (shape changes rejected before
  fast paths; counters correct across retries); the "exactly-once
  per committed outcome" runner promise.
- **Failure scenario:** Caller bug, reordered query, or new item
  list of the same length on resume: skipped-prefix items vanish
  from the report while the batch reports success.
- **Impact:** Silent work loss presented as success; downstream
  consumers trust a complete report missing items.
- **Why existing tests miss it:** `CheckBatch` tests resume only
  with a different-LENGTH list (`items(5)` vs `items(4)`) — the
  one shape change the Total check catches.
- **Required correction:** Verify the skipped prefix (at minimum)
  — ideally the full ordered ID list — before resuming; refuse
  mismatches loudly; assert count coherence on the terminal path.
- **Regression evidence required:** Resume tests for reordered,
  substituted, and prefix-shifted same-length lists (all refused),
  plus a report-coherence assertion
  (`Completed+Failed == Total` whenever `err == nil`).

### [HIGH] H8 — Batch item-key injection via raw "/" concatenation

- **Affected area:** `kernel/minirun/batch.go:141`
  (`batchKey + "/" + it.ID`); `idempotency.Key.Validate` (no
  separator rule).
- **Evidence:** Distinct pairs collide: `("a/b","c")` and
  `("a","b/c")` share key `a/b/c`. [R]: completing batch `a/b`
  item `c`, then running batch `a` item `b/c`, skips the second
  handler entirely (`ran=0`) while recording Done. Item IDs
  commonly contain `/` (paths, URLs, URNs).
- **Invariant violated:** Brief §E (different operations must not
  share keys) / §I (per-item keys stable and correctly scoped).
- **Failure scenario:** Two batches whose key/item strings differ
  only in separator placement — or one batch with path-like item
  IDs — cross-dedup: handlers skipped, foreign outcomes replayed.
- **Impact:** Skipped effects recorded as done; wrong-outcome
  replay across unrelated batches/tenants sharing a namespace.
- **Why existing tests miss it:** Fixture IDs are `i-%d` (no
  separators); no adversarial key-shape test.
- **Required correction:** Collision-free key composition
  (escaping, length-prefixing, or structured multi-column keys —
  tenant/namespace already are columns) plus validation rejecting
  or neutralizing separators.
- **Regression evidence required:** Collision-pair test (both
  orders, plus `/`-bearing item IDs) proving independent
  execution and independent outcomes, memory + pg.

### [HIGH] H9 — Retry/resume/reconcile paths bypass K3; revocation between attempts unchecked

- **Affected area:** `kernel/minirun/effect.go` (`DoEffect`),
  `kernel/journal` (`Retry`, `Resolve`, ATTEMPTING recovery —
  raw unauthenticated primitives).
- **Evidence:** DoEffect checks K3 exactly once, before first
  `BeginAttempt` (`effect.go:63`). No re-check at Decide; no
  authorized retry/resume composition exists at all: `Retry`,
  `Resolve`, and crash-recovery `Decide` are bare store methods,
  so any userland retry of an irreversible effect necessarily
  bypasses K3. ATTEMPTING-after-crash is unrecoverable through
  DoEffect ("already in progress", line 80) — callers must
  hand-roll fencing outside the authz path. Decide→receipt→audit
  are three non-atomic pool writes; pgstore exposes `Pool()` for
  tx composition but DoEffect accepts no tx, so atomicity is
  unachievable through the composed API. [C]
- **Invariant violated:** Brief §J (revocation during a wait or
  between attempts; "an authorization check that happened once in
  the past is not automatically valid at the time of a resumed or
  retried irreversible effect"); roadmap §3.6 rule 5 enforcement
  in the Miniapp's trusted path.
- **Failure scenario:** Grant revoked after first attempt fails;
  userland retries via `journal.Retry` + provider call: effect
  executes with no authorization question asked. Crash between
  Decide and receipt: op CONFIRMED, paper trail missing, replay
  never repairs it.
- **Impact:** Authorization bypass by construction on every
  non-first attempt; crash windows misrepresent what happened.
- **Why existing tests miss it:** `CheckDoEffect` pins first-
  attempt allow/deny/replay only; no revocation-mid-flight, no
  retry-authz, no crash-between-writes test; receipts/audit are
  never read back on success paths.
- **Required correction:** An authorized effect lifecycle: authz
  (re-)evaluation on retry/resume/resolve-or-explicit-policy,
  DoEffect-level crash recovery, and atomic-or-reconcilable
  decide+receipt+audit composition.
- **Regression evidence required:** Revocation-between-attempts
  test (revoke → retry refused), authorized-retry success test,
  crash-injection between each write pair with defined recovery,
  and success-path receipt+audit read-back assertions.

### [HIGH] H10 — K5 Resolve evidence accepted but persisted nowhere (both stores)

- **Affected area:** `journal.Memory.Resolve`
  (`kernel/journal/journal.go:242-264`), `JournalStore.Resolve`
  (`kernel/pgstore/effects.go:202-223`), schema `kernel_effects`
  (no resolve-evidence column).
- **Evidence:** Both implementations validate evidence non-empty,
  then set state/version only — the string is dropped. [R]
  (memory): after Resolve with `"describe: charge present"`,
  `Lookup` + `Attempts` show no trace of it. pg identical by
  inspection (UPDATE lists state/version/updated_at only). The
  two implementations agree, so conformance is blind to the loss.
- **Invariant violated:** roadmap8.3 §3.7.1 K5 ("durable
  transition evidence"); brief §D (evidence "silently omitted").
- **Failure scenario:** Operator reconciles UNKNOWN→CONFIRMED
  with provider proof; months later the ledger shows the
  transition with no surviving justification — quarantine
  accountability void.
- **Impact:** Evidence-integrity hole in the quarantine path;
  disputes/audits cannot reconstruct why an ambiguous effect was
  settled.
- **Why existing tests miss it:** `CheckJournal` asserts Resolve
  succeeds and state flips, but no read API exposes resolve
  evidence — so no test can observe its absence. The missing
  surface IS the defect.
- **Required correction:** Persist resolve evidence durably
  (column + attempt/lookup surface, both stores) and pin it in
  conformance.
- **Regression evidence required:** Resolve-then-read-back test
  asserting evidence round-trips identically on memory and pg.

### [MEDIUM] M1 — Cursor Save is blind last-writer-wins; advancement not atomic with outcomes

- **Affected area:** `CursorStore` contract + `MemoryCursor.Save`
  (`kernel/minirun/minirun.go:115-120`), `pgstore/cursors.go:38-45`,
  `RunBatch` save points (`batch.go:134-138,178,184,194,198`).
- **Evidence:** Save is an unconditional upsert with no version,
  generation, or precondition; each item completion is two separate
  writes (idempotency Complete, then cursor Save). Concurrent
  drivers interleave arbitrarily: offsets regress, terminal
  statuses are overwritten by stale running saves. [C] (+H6 repro
  shows the concurrent-driver premise is live).
- **Invariant violated:** Brief §I ("cursor advancement is atomic
  with the relevant item outcome"; "concurrent batch execution
  cannot corrupt cursor state").
- **Failure scenario:** Driver A completes the batch
  (`completed@N`); driver B, holding a stale cursor, saves
  (`running@M` or `aborted@M`) afterwards: terminal state
  resurrected, completion report replaced by a partial one.
- **Impact:** Corrupted batch position/status under exactly the
  multi-instance duplication the runners invite; re-execution or
  misreported completion.
- **Why existing tests miss it:** Single-driver tests only; no
  cursor contract test; no fencing/version exists to test.
- **Required correction:** Versioned/fenced cursor writes (or
  cursor+outcome atomicity per the brief), defined concurrent-
  driver semantics.
- **Regression evidence required:** Interleaved-driver test
  asserting monotonic offsets and terminal-state stability, plus
  crash-between-Complete-and-Save recovery proof.

### [MEDIUM] M2 — Concurrent boot-time Migrate fails (no advisory lock)

- **Affected area:** `Store.Migrate` (`kernel/pgstore/pgstore.go:61-105`).
- **Evidence:** No session lock; concurrent first boots race on
  version-table creation and per-version INSERTs. [R]: 4 parallel
  migrators on a fresh database → 3 fail (`duplicate key ...
  pg_type_typname_nsp_index` at table creation; the version-row
  INSERT race follows by inspection — both pass the SELECT-absent
  check, one dies on PK conflict). "Miniapps run it at boot"
  (line 60) with no single-runner requirement stated.
- **Invariant violated:** Brief §C (migration integrity; safe
  multi-instance behavior).
- **Failure scenario:** Two Miniapp replicas boot simultaneously
  against a fresh database: one fails to start.
- **Impact:** Multi-instance boot flake; crash-loop risk on scaled
  fresh deploys.
- **Why existing tests miss it:** `TestMigrateIdempotent` is
  sequential re-run only; no concurrent-boot test.
- **Required correction:** Advisory-lock the migration run (or
  otherwise serialize first boot) and document the boot contract.
- **Regression evidence required:** Concurrent-Migrate test (N
  parallel, fresh DB) proving all succeed and the schema converges.

### [MEDIUM] M3 — Memory/pgstore divergences unpinned by conformance

- **Affected area:** `journal.Memory` vs `JournalStore`;
  `audit.Memory.Events`; `receipts.Memory.List`; `MemoryCursor`.
- **Evidence:** (a) Retry/Resolve evidence checks differ:
  Memory rejects whitespace-only (`TrimSpace`, `journal.go:223,249`),
  pg accepts it (`== ""`, `effects.go:158,209`). (b) Memory
  `Events`/`List`/cursor `Load` return structs sharing live
  Details/Evidence maps and Report slices with the store;
  pg returns fresh copies. [R]: mutating one returned audit
  Details entry corrupts the sink's subsequent reads. (c) pg
  `Attempts` on a known op with zero attempts returns `(nil, nil)`;
  Memory returns a non-nil empty slice. [C/R as noted]
- **Invariant violated:** The kernel's own conformance rule
  ("memory and Postgres run the SAME suites; green on both =
  contract holds", `kernel/README.md:19-20`); brief §C ("the memory
  implementation does not conceal weaker Postgres semantics" —
  here each side conceals the other's quirks).
- **Failure scenario:** Tests pass on memory while pg rejects (or
  vice versa); a Miniapp tested against memory corrupts its own
  in-process sink via a returned map, or branches on nil-vs-empty.
- **Impact:** Contract ambiguity; test-harness infidelity in both
  directions.
- **Why existing tests miss it:** No conformance case covers
  whitespace evidence, returned-value aliasing, or nil-vs-empty.
- **Required correction:** Pin one behavior per case in
  conformance (deep-copy returns; one evidence rule; one empty
  representation) and conform both implementations.
- **Regression evidence required:** Conformance additions for all
  three, green on both stores.

### [MEDIUM] M4 — Failure-path evidence swallowed despite mandatory-evidence rule

- **Affected area:** `tick.go:51-53` (`Fail` + `tick.failed` emit
  both `_`-ignored), `effect.go:64-65` (denial emit ignored),
  `batch.go:172-173,178,181` (item-failed emit, abort save,
  Continue `Fail` ignored).
- **Evidence:** `emit`'s contract says "audit failure fails the
  enclosing operation (evidence is mandatory, not best-effort)"
  (`minirun.go:122-124`) — honored on success paths, ignored on
  every failure path, including the security-relevant
  `effect.denied` event. [C]
- **Invariant violated:** Brief §B-K4 ("whether denials and
  failures are correctly recorded"; "can succeed while required
  evidence silently disappears" — here the worse twin: failures
  that vanish).
- **Failure scenario:** Audit store outage during an attack
  probe: denials unrecorded; batch/tick failure records lost;
  post-incident trail has holes exactly where it matters.
- **Impact:** Silent evidence loss on failure/denial paths;
  inconsistent contract (mandatory vs best-effort by path).
- **Why existing tests miss it:** No audit-failure injection
  test on any runner path.
- **Required correction:** One consistent rule: fail the
  operation on evidence-write failure everywhere, or explicitly
  downgrade with a recorded residual risk — and never silently.
- **Regression evidence required:** Failing-sink tests for tick/
  batch/effect failure and denial paths asserting loud errors
  (or the ratified degraded behavior).

### [MEDIUM] M5 — K4/K8 lack typed contract fields; actor missing from receipts

- **Affected area:** `audit.Event` (`audit.go:24-31`),
  `receipts.Receipt` (`receipts.go:49-53`), DoEffect receipt
  construction (`effect.go:102-108`).
- **Evidence:** K4 promises "actor/workload, tenant, action,
  object, time, correlation/provenance, and digest fields"
  (§3.7.1) — object, correlation/provenance, digest are absent
  (only an untyped Details map). K8 promises "actor/workload and
  tenant context, ... result digest" — actor and digest are
  absent; DoEffect writes `Evidence: {"evidence": evidence}` with
  no actor, no digest. [C]
- **Invariant violated:** roadmap8.3 §3.7.1 (K4/K8 rows), §3.7.5(3)
  (K8 receipt completeness).
- **Failure scenario:** Incident correlation across Miniapp
  effects has no typed correlation ID; receipt tampering/
  substitution has no digest to check; "who did it" is absent
  from the per-attempt paper trail by default.
- **Impact:** Evidence completeness gap; cross-effect tracing
  and tamper-evidence rest on unenforced map conventions.
- **Why existing tests miss it:** Conformance asserts the
  implemented shape, not the contract row; no correlation/
  digest/actor round-trip case exists.
- **Required correction:** Add the contracted typed fields (or
  owner-ratify their removal — a contract change), and record
  actor+digest on the DoEffect path.
- **Regression evidence required:** Conformance round-trip of
  every contracted field, memory + pg, including DoEffect-written
  receipts.

### [MEDIUM] M6 — Dry-run plans drop evidence, cursors, and order

- **Affected area:** `kernel/dryrun/dryrun.go` (`Plan`,
  `Snapshot`, 62-126).
- **Evidence:** Plan keeps states/counts/keys/outcomes only:
  receipt evidence, attempt close-evidence, audit details, and
  idempotency results are dropped; cursor offsets/statuses/
  reports are never snapshotted; audit is order-sorted before
  compare, so decision-order changes pass. Key rendering
  (`tenant/namespace/key` with `/`) collides ambiguously (same
  family as H8, cosmetic here). [C]
- **Invariant violated:** Brief §L (plans "stable and complete";
  "golden comparisons detect meaningful drift").
- **Failure scenario:** Handler result bytes change, provider
  refs change, error texts change, or authz-after-journal
  ordering regresses: golden still passes. A batch whose cursor
  semantics break shows no plan diff.
- **Impact:** Golden "proof" covers control-flow only; payload
  and ordering regressions ship green.
- **Why existing tests miss it:** Drift test tampers only with a
  state string — the one axis plans observe.
- **Required correction:** Snapshot the decision-relevant
  payload (or document the control-flow-only boundary with per-
  axis residual risks); add cursor state; compare audit in order
  (or justify order-insensitivity).
- **Regression evidence required:** Drift tests proving goldens
  catch evidence/result/cursor/order changes — or a recorded
  narrowing of what plans claim to prove.

### [MEDIUM] M7 — CursorStore has no contract: no Validate, no conformance

- **Affected area:** `minirun.CursorKey/CursorStore`
  (`minirun.go:63-92`), both implementations, `kerneltest/`
  (no cursor suite), migration `000003_cursors`.
- **Evidence:** Every other store validates keys and runs a
  shared conformance suite; cursors do neither. pg enforces
  `status IN (...)` + `offset >= 0` CHECKs; Memory accepts any
  status/negative offset. Neither implementation validates
  `CursorKey` (empty tenant/batch storable). [C]
- **Invariant violated:** §3.7.5(3) conformance posture; brief
  §I (cursor semantics must be pinned, incl. atomicity — see M1).
- **Failure scenario:** Miniapp tested on memory stores status
  `"paused"`; production pg rejects at runtime. Empty-batch keys
  collide across callers that forgot the batch name.
- **Impact:** Unpinned runtime semantics for Class C position —
  the exact state whose corruption loses work (H7).
- **Why existing tests miss it:** `CheckBatch` exercises cursors
  only incidentally through the happy/abort paths.
- **Required correction:** `CursorKey`/`Cursor` validation +
  a `CheckCursor` conformance suite (both stores), including
  invalid-status/offset refusal and overwrite semantics.
- **Regression evidence required:** New cursor conformance suite
  green on memory + pg16 + pg18.

### [MEDIUM] M8 — Module allowlist: prefix-boundary bypass + transitive imports unchecked

- **Affected area:** `admit/checkModules` (`admit.go:327-368`).
- **Evidence:** `strings.HasPrefix(mod, a)` with no `/` boundary:
  [R] allow `example.com/mod` admits `example.com/mod-evil`
  (fake-toolchain probe, 0 findings). Transitive scope: only
  module paths from `go list -m all` are inspected — a permitted
  helper module importing `miniapp-studio/store` is never
  examined. [C]
- **Invariant violated:** Brief §K (module allowlist soundness;
  "aliases, wrappers, indirect calls" bypass exploration).
- **Failure scenario:** Owner reviews `allow_modules:
  ["example.com/mod"]`; the build resolves `example.com/mod-
  evil` (typosquat-adjacent) or a helper whose own code reaches
  across the handoff boundary. Admitted either way.
- **Impact:** Dependency-scope gate bypassable; owner review of
  the allow-list can be defeated by lookalike names.
- **Why existing tests miss it:** `TestAdmitModulesDenied` uses
  one unrelated evil module; no boundary (`mod` vs `mod-evil`)
  or transitive-import case.
- **Required correction:** Segment-boundary prefix matching +
  either transitive package-import inspection or a documented
  residual (owner must vet helper-module contents) with
  `go mod graph`/`go list -deps` evidence.
- **Regression evidence required:** Boundary fixture
  (`mod-evil` denied while `mod/sub` allowed) and a transitive-
  import fixture with the ratified behavior pinned.

### [MEDIUM] M9 — Symlinked package dirs evade scanning but are compiled

- **Affected area:** `admit/goFiles` (`admit.go:132-154`).
- **Evidence:** `filepath.Walk` does not descend into symlinked
  dirs. [R]: `linkw/real -> ../linkreal`, `real/evil.go`
  importing denied `miniapp-studio/store`, imported by `main.go`:
  admit reports 0 findings while `go build` errors inside
  `real/evil.go` — proving the toolchain compiles what admit
  never scans.
- **Invariant violated:** Brief §K (symlink bypass exploration;
  fail-closed scanning).
- **Failure scenario:** Denied imports, Class-D nondeterminism,
  or any checked pattern hidden one symlink away in an
  otherwise-clean tree.
- **Impact:** Complete file-content gate bypass via a standard
  filesystem feature.
- **Why existing tests miss it:** No symlink fixture; walk
  behavior untested.
- **Required correction:** Resolve (or explicitly reject)
  symlinks during the walk, with a loop/depth policy, and scan
  what the toolchain would compile.
- **Regression evidence required:** Symlink fixture proving the
  hidden import is flagged (or symlinks rejected loudly).

### [MEDIUM] M10 — DoEffect abandons an open attempt on non-terminal attempt outcome

- **Affected area:** `DoEffect` (`effect.go:94-99`).
- **Evidence:** An attempt func returning an atypical outcome
  string errors out AFTER `BeginAttempt` with no `Decide` —
  the op stays ATTEMPTING. [R]: `("BOGUS","",nil)` → error;
  Lookup shows ATTEMPTING; a second DoEffect is refused
  ("already in progress"). Recovery requires hand-rolled
  journal surgery with a recovered attempt number.
- **Invariant violated:** Brief §J (crash/bug at every boundary
  needs a defined recovery result); K5 "exactly one terminal
  outcome" posture.
- **Failure scenario:** Buggy or dishonest userland adapter
  returns a mistyped outcome after performing a real provider
  call: side effect executed, ledger open forever via this API.
- **Impact:** Wedged op via the composed API; executed-but-
  undecided ledger gap.
- **Why existing tests miss it:** No invalid-outcome DoEffect
  test; `CheckJournal` pins refusal at the primitive level
  (where manual Decide remains possible) — not the DoEffect
  abandonment.
- **Required correction:** Quarantine on caller bugs: Decide
  UNKNOWN (the attempt ran; the outcome is ambiguous) before
  returning, or validate-then-decide terminally — never leave
  an open attempt.
- **Regression evidence required:** Invalid-outcome test
  proving the op lands quarantined (not ATTEMPTING) with the
  attempt's evidence preserved.

### [MEDIUM] M11 — Manifest strictness and cross-binding gaps

- **Affected area:** `admit.Check` manifest decode
  (`admit.go:96-103`), `appValidate`/`appReview` manifest reads
  (`appreview.go:98,172`), owner/id handling (none).
- **Evidence:** (a) Single `dec.Decode`: [R] trailing garbage
  after a valid JSON object is accepted. (b) Any `ReadFile`
  error (permission, is-a-directory, transient I/O) degrades to
  valid `no_manifest` — only `NotExist` should. (c) Manifest
  `id`/`owner` are never cross-checked against the spec, the
  appID, or the calling tenant: a foreign-owned manifest passes
  and renders. [C/R as noted]
- **Invariant violated:** "Strict JSON" claim (`admit.go:35-37`);
  brief §K (strict decoding; backward-compat bypass).
- **Failure scenario:** Corrupt-manifest-with-valid-prefix
  admitted; unreadable manifest silently downgrades a Go
  workspace to unadmitted-valid; mismatched owner attribution
  in review.
- **Impact:** Parsing-lane bypass + misleading review
  attribution; I/O failures fail open.
- **Why existing tests miss it:** Bad-manifest cases cover
  unknown fields/empty/missing-dir only; no trailing-data,
  no read-error-class, no cross-binding test.
- **Required correction:** Reject trailing JSON; fail closed
  on non-NotExist read errors; cross-check manifest id/owner
  (or record them as self-declared with no authority).
- **Regression evidence required:** Trailing-data rejection,
  read-error-class matrix, and owner/id-mismatch tests at both
  admit and CLI layers.

### [MEDIUM] M12 — Review surface never runs admission; invalid declarations unflagged

- **Affected area:** `appReview` (`appreview.go:137-181`),
  `admit.Summarize/RenderSummary` (`summary.go`).
- **Evidence:** Review calls `Summarize`, never `Check`: class
  `Z`, unknown fields aside, renders as a clean "Class Z" row
  with default approvals — visible but unflagged. JSON review
  (`review_ready`) and approve (`approved`) envelopes omit the
  `Admission` field validate sets, so JSON consumers cannot see
  admission status from review/approve at all. Approval rows
  derive from declarations without validity marking; high-risk
  spec combos are contained only because `admittedSpec`
  validates first (autonomous gate at `spec/validate.go:340-341`
  verified) — `Summarize` itself trusts its inputs. [C]
- **Invariant violated:** mode.md §4 (the manifest is the review
  surface — it must not launder invalid declarations); brief §K
  (summary must reflect the executable manifest).
- **Failure scenario:** Reviewer approves a workspace whose Go
  declarations are invalid — the card never says so; JSON
  pipeline gates on review/approve envelopes with no admission
  field to check.
- **Impact:** Human and machine review both blind to admission
  state at the decision point.
- **Why existing tests miss it:** Summary test pins the clean
  render only; no invalid-class, no envelope-parity test.
- **Required correction:** Review must surface the admission
  verdict (run or re-verify Check; flag invalid classes), and
  envelope schemas must carry admission consistently.
- **Regression evidence required:** Invalid-manifest review
  test (flagged, loudly) + envelope-parity test across
  validate/review/approve JSON.

### [MEDIUM] M13 — Control-plane deny-list is default-allow with no completeness rule

- **Affected area:** `studioControlPlane` (`admit.go:75-85`) vs
  ~60 root-module packages.
- **Evidence:** 9 denied substrings; everything else allowed,
  including authority-adjacent `deploy` (`Broker.Deploy/Stop/
  Rollback`), `fly` (`ConnectorClient.CreateCustomAPI/
  UpdateCustomAPI`), `gateway`, `connector`, `control`,
  `runner`, `hostexec`, `agentlaunch`, `secrets` (file/env
  secret loaders + inventory metadata). No test pins the list;
  every future Studio package is Miniapp-importable until
  someone remembers to deny it. (`internal/` is structurally
  safe — Go enforces that boundary.) [C]
- **Invariant violated:** roadmap8.3 §3.6 rule 5 / §3.7.2 ("not
  available through Miniapp-facing imports"); brief §K
  (control-plane import restrictions must be complete).
- **Failure scenario:** Generated Miniapp (separate module able
  to resolve Studio via replace/publish) imports an unlisted
  authority package and operates with ambient Studio
  credentials/paths in a shared environment.
- **Impact:** Handoff boundary fails open by design; coverage
  decays with every new package.
- **Why existing tests miss it:** Tests pin one denied import +
  one escape; nothing enumerates authority-bearing packages
  against the list.
- **Required correction:** Invert to default-deny (allow only
  contract language + kernel) or adopt a pinned completeness
  rule with a test that fails when a new authority-capable
  package appears; document the threat assumption (ambient
  authority in Miniapp environments).
- **Regression evidence required:** Completeness test over the
  Studio package set + a boundary test importing each listed
  authority package (all flagged).

### [MEDIUM] M14 — Crash-test "must be green" enforced nowhere; globs may name non-tests

- **Affected area:** `checkCrashTests` (`admit.go:295-321`).
- **Evidence:** Presence-only by design ("quality is proven by
  running them (the suite must be green for admission)",
  lines 292-294) — but nothing runs them: no admit runner, no
  CLI/Taskfile invocation. Matched files need not be `_test.go`
  (a workflow can name its own `flow.go`). [C]
- **Invariant violated:** mode.md §5 (Class D requires
  crash-boundary tests — presence without execution proves
  nothing); the gate's own stated rule.
- **Failure scenario:** `crash_tests: ["flow.go"]`, or stale
  red tests: Class D admitted, crash behavior entirely
  unproven.
- **Impact:** Crash-recovery gate is nominal; Class D ships
  without executed kill/restart evidence.
- **Why existing tests miss it:** Only missing/unmatched cases
  tested; no non-test-file or red-suite case.
- **Required correction:** Either run the suites at the
  enforcement point (see H1) or downgrade the claim; require
  `_test.go` matches at minimum.
- **Regression evidence required:** Non-test-file rejection
  test + executed-green proof wired to the gate (or a recorded
  downgrade).

### [LOW] L1 — T1 gate omits dryrun; `cmd -v` typo; no -race in gates

- **Affected area:** `Taskfile.kernel.yml:27-48`,
  `Taskfile.miniapp1.yml:12-17`.
- **Evidence:** T1 `test` runs `kerneltest` + five primitive
  packages but not `./dryrun/` (which has real tests); both
  `env` tasks run `cmd -v go docker psql` (`cmd` is not a Unix
  command — the check always fails); no gate runs `-race`
  though the suites are race-containing by design. [C]
- **Invariant violated:** Gate completeness (tests that never
  run prove nothing).
- **Failure scenario / impact:** dryrun regressions skip the
  gate; env checks mislead; races untested in CI.
- **Why existing tests miss it:** Gate composition is itself
  untested. (I ran dryrun + `-race` manually: green, §9.)
- **Required correction:** Add `./dryrun/` (and `./...`) to T1,
  fix `cmd` → `command`, add `-race` to the memory suites.
- **Regression evidence required:** Gate output showing dryrun
  + race suites executing.

### [LOW] L2 — Typed-nil policy panics through Check's nil guard

- **Affected area:** `authz.Check` (`authz.go:63-78`),
  `StaticPolicy.Allows` (pointer receiver, line 104).
- **Evidence:** `Check` tests `pol == nil` (untyped only); a
  typed-nil `*StaticPolicy` passes the guard and panics on
  `p.grants`. Same exposure in DoEffect's `s.Authz == nil`
  check (`effect.go:60`). [C]
- **Invariant violated:** K3 "any error denies" fail-closed
  posture (a panic is not a denial).
- **Failure scenario / impact:** Caller bug (declared-but-
  unassigned policy) crashes the Miniapp instead of denying.
  Limited: requires caller-side nil, crashes closed.
- **Why existing tests miss it:** Nil-policy test uses untyped
  nil only.
- **Required correction:** Reflect-free typed-nil guard or
  value-receiver policy; panic-free denial.
- **Regression evidence required:** Typed-nil policy test
  asserting denial, not panic.

### [LOW] L3 — geninput "matches spec.rxIdent exactly" overclaims length parity

- **Affected area:** `geninput/geninput.go` rxIdent comment;
  `spec/validate.go:51`.
- **Evidence:** spec allows unbounded `[A-Za-z0-9_]*`; geninput
  caps at 64 total. Direction is fail-closed (input lane
  stricter) and pinned by `TestIdentCharsetMatchesSpec`, so
  this is doc accuracy only. [C]
- **Required correction:** Reword to "same charset, stricter
  length cap (input-lane hygiene)".
- **Regression evidence required:** None (comment fix).

### [LOW] L4 — Down migrations leave phantom version rows

- **Affected area:** `kernel/pgstore/migrations/*.down.sql`,
  `Migrate` (`pgstore.go:77-103`).
- **Evidence:** Downs drop tables but never delete from
  `kernel_schema_migrations`; a subsequent `Migrate` skips the
  version as applied while the tables are gone. Nothing
  executes downs today (not embedded, no runner), so impact is
  manual-operator only. [C]
- **Required correction:** Delete version rows in downs (or
  document downs as unsupported).
- **Regression evidence required:** Down-then-migrate test on
  scratch DB proving schema convergence.

### [LOW] L5 — Decide permits empty evidence; pg attempt-row update unchecked

- **Affected area:** `Decide` (both stores), `effects.go:134-139`.
- **Evidence:** Unlike Retry/Resolve, Decide accepts empty
  evidence — UNKNOWN quarantine without a recorded reason is
  legal. pg's attempt-row UPDATE ignores `RowsAffected`: a
  missing/pre-closed attempt row (today only via out-of-band
  SQL) would advance the op while the attempt list disagrees.
  [C]
- **Required correction:** Require decision evidence (or record
  why empty is legal); assert the attempt-row update.
- **Regression evidence required:** Empty-evidence Decide test
  with the ratified behavior; row-count assertion in code.

### [LOW] L6 — Stray empty brace-expansion dirs; stale miniapp1 Taskfile

- **Affected area:** `kernel/{identity,tenant,authz,audit,
  idempotency,pgstore/migrations,kerneltest}` (empty),
  `Taskfile.miniapp1.yml` (targets absent `miniapps/leadestimate/`).
- **Evidence:** Literal brace names from an unexpanded shell
  command; Taskfile references a directory that does not exist.
  Hygiene only; no code impact. [C]
- **Required correction:** Remove the stray dirs; fix or park
  the miniapp1 Taskfile.
- **Regression evidence required:** None.

### [OBSERVATION] O1 — Stop conditions hold: no ninth primitive, no DBOS, no Mom-n-Pop code

Eight K-numbered packages only; minirun/dryrun/cursors carry no
K-number and match WU-RTB/C/WU-DRY scope. No workflow engine
adopted (DoEffect is single-attempt; retry is caller-composed
K7). `miniapps/` holds plans only. [C]

### [OBSERVATION] O2 — Kernel self-containment verified

Zero `miniapp-studio` imports in `kernel/`; externals are
`miniapp-kernel/*` + pgx; `MODULE-BOUNDARY-OK` gate passes in
`kernel/`; single pool, single migration path, one adapter. [C]

### [OBSERVATION] O3 — No tenant binding in stores is contract-compliant — and resistanceless

K2 (§3.7.1) states tenant context "is not an authorization
boundary"; RLS is "where used". Kernel stores therefore
correctly accept tenant as a plain parameter. Consequence: a
confused caller reads/writes/countersigns another tenant's
journal, idempotency, receipts, cursors, and audit rows with
zero kernel resistance, and the shipped schema has no RLS.
Consider an optional ctx-binding helper for Miniapps that want
defense in depth. [C]

### [OBSERVATION] O4 — crypto/rand carry-forward: current rule and limits (no broadening)

Current rule: `crypto/rand` is allowed in Class D bodies by
exclusion from `nondetCalls` (`admit.go:219-225`; "randomness
from the OS is deterministic-safe", line 217-218) — pinned by
the aliased-import arm of `TestAdmitDeterminism`. Limitation:
OS randomness consumed INSIDE a replayed workflow body makes
replays diverge; the allowance is sound only for values
generated outside replayed bodies and persisted. Per the brief,
Phase 4 must set that boundary; this review records the status
quo without implementing it. Note H3's evasion also applies to
`crand` method forms, though those are allowed by rule. [C]

### [OBSERVATION] O5 — T2 green on PG 16.16 + 18.7; SQL version-safe

Executed here on disposable containers (§9). SQL uses only
long-stable features (BIGSERIAL, JSONB, TIMESTAMPTZ,
ON CONFLICT, FOR UPDATE, RETURNING, CHECKs) — compatible by
inspection with both versions. [R/C]

### [OBSERVATION] O6 — Green baselines: T1 (+race), root packages, vet, fmt

`go build/vet/gofmt` clean in both modules; kernel T1 green
including `-race` on kerneltest/dryrun; `admit/geninput/
genbuild/spec` + `cmd/studio` targeted tests green. Green does
not imply safe (see H1–H10). [R]

### [OBSERVATION] O7 — No implementation report exists

The brief cautions against trusting "the implementation
report's file list" — no prompt64 completion report exists in
the tree. Scope here was reconstructed from git + tracing. [C]

### [OBSERVATION] O8 — mode.md API names predate the Kernel

mode.md §4–5 cites `dbos.Recv`, `WaitUntil`,
`framework.Idempotent`, `effects.Intent` — none exist in the
tree. The rail-guarding PRINCIPLES (agent proposes class,
framework validates, admission rejects mismatches) remain the
binding reading; the API spellings are drift. [C]

### [OBSERVATION] O9 — miniapps/ and prompt63 untouched except boundary check

`miniapps/mom_n_pop/` is plans-only with no kernel imports in
code (one plan doc mentions kernel paths in prose);
prompt63/mom-n-pop plans were not reviewed per stop conditions.
[C]

### [OBSERVATION] O10 — K6 "drive-timeout" policy is unimplementable as specified

`idempotency.go:45-47` invites callers to treat old InProgress
claims as retryable, but `Outcome` exposes no age — the policy
cannot be built on the contract. Either expose claim age (M3
adjunct) or remove the invitation when H5 is remediated. [C]

## 9. Tests and verification

Executed (repo unmodified; binaries never written to the repo):

- Kernel static: `go build ./...`, `go vet ./...`, `gofmt -l .`
  in `kernel/` — clean. Same for root
  `admit/spec/geninput/genbuild/cmd/studio` — clean.
- T1: `go test ./...` in `kernel/` — ok (kerneltest, dryrun;
  pgstore SKIPped honestly without DSN); plus
  `go test -race ./kerneltest/ ./dryrun/` — ok, no races.
- T2 (this review's disposable PG16.16/PG18.7 containers,
  removed after): full `./pgstore/` suite green on BOTH
  versions — the adapter conformance claims hold as far as the
  suites reach (which excludes H4/H10/M1/M3/M7 axes).
- Root: `go test ./admit/ ./geninput/ ./genbuild/ ./spec/` —
  ok; `go test ./cmd/studio/ -run 'TestAppValidate|TestAppReview'`
  — ok. `MODULE-BOUNDARY-OK` gate passes in `kernel/`.
- Adversarial probes (`/tmp/adv64/`, thrown away with the
  containers' data): 5/5 admit determinism evasions reproduced
  (H2×3 shapes, H3×2); symlink evasion + toolchain-compiles
  proof (M9); trailing-garbage + prefix-boundary (M11/M8);
  tick wedge (H5); concurrent double-exec (H6); reorder
  silent-skip with 2/3-success report (H7); key-injection skip
  (H8); Resolve-evidence loss (H10); invalid-outcome
  abandonment (M10); audit aliasing (M3); 4-way Migrate race
  3-fail (M2).

NOT RUN: full-root `go test ./...` (unrelated suites, time);
Neon/production (prohibited — none attempted); interactive
`approve` ceremony (requires a live terminal; H1 rests on call-
graph inspection, which is dispositive); crash-test execution
(no runner exists — M14).

Conformance/test gaps established (missing assertions, not
implementation bugs per se): no K7 Retry-After/jitter/typed-
class cases (H4); no cursor suite (M7); CheckBatch same-length
resume (H7); CheckTick crash/audit cases (H5); concurrent-
driver batch (H6); key-shape cases (H8); receipt/audit
read-back on ANY success path (CheckDoEffect/CheckTick/
CheckBatch never read them — a DoEffect that skipped both
would still pass); Resolve-evidence read-back (H10);
whitespace/aliasing/nil-empty (M3); revocation-mid-flight
(H9); admit fixture gaps for H2/H3/M8/M9/M11; approve/deploy
admission tests (H1).

## 10. Residual risks and limitations

- No live-Neon verification was permitted or attempted; pg
  behavior rests on disposable PG16/18 runs plus inspection.
- H1's approve-path analysis is static (ceremony needs a
  terminal) — but the call graph (approveBinding → admittedSpec
  + Build, no admit input) leaves no alternative path.
- The M13 exploitability judgment assumes Miniapps can resolve
  the Studio module (replace/publish) and share ambient
  authority; both are environment-dependent.
- Whether Go admission is MEANT to be enforced today or only
  when a Go execution plane lands is an owner decision this
  review cannot make (H1 offers both closures).
- No implementation report existed to cross-check; if Phase
  1–3 scope lives partly outside git status (it does not
  appear to), it was not reviewed.
- Probes were single-shot, not flake-hunted, except the race
  suites which ran green repeatedly (T1, T2×2, -race).

## 11. Required remediation sequence

Dependency order (no implementation authorized here):

1. H1 owner decision FIRST — it determines whether H2/H3/M8/
   M9/M11/M13/M14 gate anything. If admission stays advisory,
   record it and gate the future execution plane on items 2–3.
2. Admit soundness: H2 (glob fail-closed + coverage), H3
   (matcher), M9 (symlinks), M8 (prefix + transitive rule),
   M11 (strictness), M13 (deny→allow or pinned completeness),
   M14 (green-proof or downgrade), M12 (review runs Check).
3. Kernel recovery/fencing core: H5 (InProgress rule — the
   root), H6 (redrive fencing), H7 (resume identity check),
   H8 (key composition), M1+M7 (versioned cursor contract +
   suite), M10 (quarantine on caller bugs), M2 (migrate lock).
4. Contract completion: H4 (K7 trio + conformance), H10
   (resolve evidence surface), M5 (K4/K8 fields), M6 (plan
   completeness or narrowed claim), M3 (pin divergences),
   M4 (evidence-failure rule), L1–L5 hygiene.
5. Re-verification: full T1+T2 (pg16+pg18) + `-race`, the §9
   gap cases added to conformance, and a re-run of every [R]
   probe in this report as regression tests.

## 12. Phase 4 readiness decision

WU-RTD must NOT be considered for authorization. Preconditions,
all required: H1 resolved (enforcement point defined and
wired, or recorded advisory with the future plane gated);
H2–H4 closed (sound gate, complete K7 — durable waits cannot
be built on an unsound admission lane or a contract-violating
retry primitive); H5/H6/H9/H10 closed (leases/fencing,
authorized retry, quarantine evidence — the direct substrate
of any durable runner); M1/M2/M7/M9/M13/M14 closed; and the §9
conformance gaps added green on memory + pg16 + pg18. H7/H8/
M3–M6/M10–M12/L1–L6 may trail only with explicit owner
acceptance per item and no RTD dependence on the affected
paths — H7/H8 touch exactly the resume/key machinery RTD
would inherit, so in practice they block too.




