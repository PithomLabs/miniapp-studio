# Plan — Implement prompt81/prompt2 (unified local test lifecycle)

Planning-only deliverable. No code changes made. Awaiting owner approval
before implementation.

## 0. Base verification (done during planning)

- Branch `vision-v2.2`; local HEAD = remote HEAD = `936354b05a34` ✓
  (`936354b` is still the applicable base).
- Worktree: 522 dirty entries — peer-owned (plans/* deletions, seed-UI
  `dev.go`/`devserve.go`/Taskfile hunk, untracked peer files). No staged
  changes; my `936354b` tree is fully committed. Implementation must use
  surgical staging and never touch peer files.
- Peer-blocked hermetic unit-root stands as a separate dependency
  (review §5: `TestNoProdDbenvImport` vs peer dbenv import; 7-vs-8 skip
  count unresolved). It does not gate this work.
- Reviewer-verified facts adopted as ground truth (re-verified where the
  plan depends on them): F1 red-exit `os.Exit` at
  `cmd/studio/devtestlocal.go:305-306` skipping deferred reap (`:208`);
  one-shot `signal.NotifyContext`; `dockerRm` without ctx/timeout;
  pre-remove without ownership check (`dockerRunPG`); abort-fast sweep;
  no `--keep` exemption; header/code fail-safe split (F6/F7); B1–B8 file
  inventory (all 8 paths re-confirmed present this session).
- Exit plumbing: `cmd/studio/main.go` already maps a typed `*silentExit`
  error to an exit code — the R1 fix needs no new pattern.

## 1. Design decisions (owner-visible; recommendations included)

- **D1 — Shared primitive location.** B2 (`sandbox/`), B3 (`migratedb/`
  test), B8 (`hostexec/`) live in packages that cannot import `cmd/studio`
  internals. Recommendation: extract ONLY the label schema + owner-identity
  check + sweep-result types into a small importable package
  (`internal/testlifecycle`, stdlib-only, no Docker client dependency —
  shell-out stays at call sites via the existing `dockerRunner` seam).
  `devtestreap.go` re-exports or delegates to it. No daemon, no framework.
- **D2 — Malformed identity rule (F6).** Recommendation: ONE rule —
  unverifiable identity (empty, malformed, EPERM, unknown, non-/proc)
  is ALWAYS kept in safe mode; only a positively-verified dead owner
  (ESRCH, or pid-alive-but-starttime-mismatch) is reaped. `--force`
  remains the explicit escape. Header, code, and docs updated together.
- **D3 — `--keep` semantics (F5).** Recommendation: persistent keep-label
  (`studio.testlifecycle.keep=true`) set at creation under `--keep`;
  sweep (preflight AND safe prune) always exempts keep-labeled resources;
  release paths: explicit `rm`, or `--force` prune. Documented in the
  strategy doc, not just a flag string.
- **D4 — Boot identity.** Evaluate `/proc/sys/kernel/random/boot_id`
  (Linux) recorded alongside pid+starttime. Recommendation: include it
  (cheap, closes the reboot-collision window); degrade to pid+starttime
  where unreadable, documented. If evaluation shows it complicates the
  non-/proc story, record the residual instead of gold-plating.
- **D5 — Naming.** Recommendation: collision-resistant names
  (`studio-devtest-pg18-<pid>-<rand6>`) + ownership-verified pre-remove
  ONLY for exact-name matches (defense in depth); creation fails closed
  on collision with a live foreign container. Kill-test updated to
  discover-by-label rather than assume exact pid-name equality.

Approving this plan approves D1–D5 as recommended unless the owner
rules otherwise.

## 2. Work breakdown (dependency order; focused tests after each group)

### G1 — Lifecycle contract + shared primitive (prompt §2, R6)

- Create `internal/testlifecycle` (D1): label schema, owner-identity
  verdict type (`live`/`dead`/`unknown`), `ownerAlive` with the D2 rule,
  sweep result type (`removed`/`kept`/`failed`), platform support matrix
  (Linux+/proc full; elsewhere explicit safe-degrade, no false claims).
- Migrate `devtestreap.go` onto it with zero behavior change except D2;
  update header docs; fix evidence-md identifiers (F8) in the NEW v2
  report (do not rewrite the v1 historical artifact).
- Contract doc: `plans/evidence/vision/local-test-lifecycle-contract-v1.md`
  (identity, ownership, cleanup/reconciliation policy, keep policy,
  bounded-cleanup + observability rules, exact next-reconciliation
  guarantee — never "immediate SIGKILL cleanup").
- Tests: malformed/empty/EPERM/unknown → keep; ESRCH/start-mismatch →
  reap; boot-id mismatch → reap; non-/proc degrade path.

### G2 — Red-exit structural fix (prompt §3, R1/F1)

- Refactor `runDevTestLocal`: return a typed exit-code error (existing
  `silentExit` pattern) instead of `os.Exit`; defers always run; `main()`
  performs the single process exit. Audit sibling `os.Exit` call sites
  in `cmd/studio` for lifecycle ownership (notably `dev.go:889` neon
  path — verify it owns no container; fix or record).
- Regression: gate run against a tree with one failing test →
  proof exit≠0 AND zero managed containers after (state-before/after
  assertions, not call assertions).

### G3 — Bounded shutdown (prompt §4, R2/F2, R4/F4)

- `dockerRm` (and all sweep removals) get ctx + timeout on a cleanup
  context independent of the cancelled test ctx; continue-on-error with
  removed/kept/failed accounting surfaced in output and proof; nonzero
  result when cleanup fails (never swallowed green).
- Second-signal escape: first SIGINT/SIGTERM → graceful cancel; second →
  documented immediate exit path (stop + re-raise/exit), cleanup
  abandonment explicitly reported.
- Tests (injected runners, no timing luck): hung-rm bounded; second
  signal escapes; N orphans with rm#1 failing → rest attempted +
  complete report; partial setup failure; cleanup after assertion
  failure; docker-unavailable → clear failure.

### G4 — Naming/ownership hardening (prompt §5, R3/F3, R5/F5, F7)

- D5 names; ownership-verified pre-remove; D3 keep-label end to end
  (creation labels → sweep exemption → release paths); non-/proc real
  mechanism-or-degrade with truthful comments.
- Tests: deliberate collision with live differently-owned container →
  preserved; `--keep` survives next preflight; keep released via
  documented paths only.

### G5 — Bypass-lane coverage (prompt §6, B1–B8)

Revalidate each lane against the tree at implementation time, then:

- B1 `dockerSandbox`: named + labeled containers, discoverable by the
  common sweep; preserve 3m timeout semantics.
- B2 `sandbox.Runner`: adopt the label schema + owner identity; keep
  existing execution/defer semantics; register runs as sweepable.
- B3 `pgproxy_test.go`: replace fixed `vb-ambiguity` with per-run
  labeled names; TestMain cleanup stays, sweep becomes the backstop.
- B4 PG16 probe: keep on-demand exception; add labels + ownership so
  stranded probes reconcile.
- B5/B6 shell provisioners: emit the same label set
  (`--label` flags, pid + starttime + boot-id captured in-sh);
  document trap as best-effort with sweep as the guarantee.
- B7 miniapp1 tasks: classify PARKED (no lifecycle change) with an
  explicit activation precondition (must adopt the contract first),
  or bring under contract if activation is in scope — default PARKED.
- B8 hostexec: gap-check its manager against the contract; integrate
  only where a real gap exists (partial-sweep UNKNOWN handling).
- Mutable-tag hygiene (review §5, low): pin or explicitly allowlist
  each remaining mutable reference; no silent drift.
- Tests: per-lane discoverability (each lane's container found by
  reconciliation); abandonment drill per lane family.

### G6 — Testing strategy + endpoint guard (prompt §7)

- Canonical strategy doc `plans/evidence/vision/local-testing-strategy-v1.md`:
  6 categories × (canonical command, prerequisites, allowed deps, owner,
  cleanup contract, skip rules, expected evidence). Hermetic/db separation
  preserved; no new skips; no CI provisioning.
- `kernel:test:db` endpoint guard: enforceable refused-endpoint check
  (reuse the existing database endpoint policy/test infra; refuse
  production/shared; fail closed when identity is unverifiable) —
  before any TRUNCATE-capable test runs. Regression: prod/shared DSN →
  refusal, not execution.

### G7 — Regression suite completion (prompt §8)

- Fill any invariant from the 18-item list not already covered by
  G1–G6 (notably: concurrent runs non-interference; repeated
  interrupted runs without accumulation; force narrowly scoped;
  image pins — largely exists, re-verify; all-lanes discoverable).
- Subprocess-based signal/death tests; fakes for error injection;
  a SMALL number of true Docker-backed lifecycle tests; every test
  asserts resource state before/after.

### G8 — Fresh evidence + verification (prompt §9, R7/F9)

- Evidence report `plans/evidence/vision/local-test-lifecycle-evidence-v2.md`
  with all 13 required items, generated from the exact final target tree
  (clean-tree proof run; DURING/AFTER/prune/testdb transcripts captured
  as artifacts, not prose).
- Minimum executions: new lifecycle suite; focused tests per changed
  package; hermetic gate; canonical local Docker gate; standalone
  db-backed path; policy + endpoint-guard checks. Peer-blocked unit-root
  reported separately with exact failure + skip count (recount the
  7-vs-8 discrepancy read-only).

## 3. Completion mapping (prompt §10)

| Criterion | Satisfied by |
|---|---|
| 1. Red-exit cleanup structural | G2 (typed exit error, no mid-lifecycle `os.Exit`) |
| 2. Bounded observable shutdown | G3 (timeouts, second-signal, failure accounting) |
| 3. Every active lane under contract | G5 (B1–B6+B8 integrated, B7 classified) |
| 4. Safe reconciliation | G1+G4 (D2 rule, ownership-verified removal) |
| 5. Persistent keep semantics | G4 (D3 keep-label) |
| 6. Documented enforceable strategy | G6 (strategy doc + endpoint guard) |
| 7. Deterministic regression coverage | G1–G5 unit/integration tests + G7 fill |
| 8. Fresh exact-tree evidence | G8 (clean-tree proofs + transcripts) |

## 4. Boundaries (will not do)

- No peer files (`devseedui.go`, seed-UI hunks/tests), no foreign
  containers/images, no global prune, no T1 CI changes, no production/
  shared-Neon mutations, no shared-image cleanup, no daemon/framework.
- No trigger/migration work; no reopening of accepted W4/W8/W9/G3B/G4
  decisions without contradictory evidence.
- Commit + push only `vision-v2.2` with surgical staging; verify remote
  SHA after push. Final verdict COMPLETE / PARTIALLY COMPLETE / BLOCKED
  in the prompt's exact response shape.

## 5. Key risks

1. Peer dirt (522 entries) complicates clean-tree proofs — mitigate by
   fingerprint-bound proofs + surgical staging; the "clean target tree"
   is clean of MY changes with peer dirt preserved and disclosed.
2. Docker-daemon timing in subprocess signal tests — mitigate with
   injected runners for determinism + few real-daemon tests.
3. B7 activation scope — default PARKED unless owner directs otherwise.
4. shell-lane (B5/B6) label capture portability — keep POSIX-sh
   compatible; starttime via /proc where present, documented degrade.
