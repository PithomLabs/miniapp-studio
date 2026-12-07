# NF-03 + AP1 Publication Adversarial Review (v1)

## 1. Executive verdict

**PASS — NF-03 CLOSED AND AP1 PUBLICATION VERIFIED.**

Binding-order-independent approval admission is enforced by
verified code with independently reproduced red-then-green
proofs; the exact intended commit is present on
`origin/vision-v2.2`; its 346-file scope is clean of
unrelated work, binaries, and secrets; the isolated commit
passes the full gate battery; the six publication
corrections retain their strength; held-out work is
preserved; frozen boundaries are byte-identical. No
material findings. This verdict covers NF-03 and source
publication only — not merge, deployment, or production
operation.

## 2. Repository and remote baseline

- Branch `vision-v2.2`, HEAD `aa439e8` =
  `aa439e84f0f8ed0b53ea21020dc28179ed9bc505`
  ("feat(api): AP1 v3 runtime + prompt7 remediation +
  NF-03 (remediation-verified)", 2026-12-07).
- Parent `b978ead` (pre-AP1 HEAD); tree
  `8f3fb3f9ed80dc0e9588e238c6a6e5905d2ddad`; single-commit
  ancestry, no rewrite.
- `origin/vision-v2.2` = same full SHA (via read-only
  `git ls-remote`); local and remote in sync, no
  ahead/behind. No fetch/pull performed.
- Worktree: 306 entries (273 untracked files + 33
  modified, `--untracked-files=all`; 218 collapsed).
  No staged changes, no deletions, HEAD/tags/refs
  untouched by this review.
- Count reconciliation: 215 held-out (collapsed
  methodology at push) reconciles EXACTLY —
  218 now minus 3 post-push collapsed additions
  (`plans/prompt79/`, `prompt10.md`, finalized audit
  log, all mtime-verified post-commit). 346 committed
  files recomputed exactly (§6). 643 triaged paths is
  approximately consistent (346 + ~297 expanded
  held-out) with a ±4 residue: no triage manifest
  exists, so the exact figure cannot be reconstructed
  — stated limitation, not a finding (the
  security-relevant counts are exact).
- Logs read in full: `ap1-publication-audit-v1.log`
  (74 lines, uncommitted-held-out as required),
  `ap1-nf03-fast-follow.log` (117 lines, committed).
  Both treated as claims; everything below re-verified.

## 3. NF-03 invariant verification

Claim: every (flow-version, approval) pair validated
regardless of binding order. VERIFIED with one precise
restatement: the implementation additionally requires
≥1 flow version before any approval/signal binding
("bound to unbound flow" refusal), so the enforced
property is — every REGISTERED pair was validated by
the second bind to land; approval-before-any-flow is
refused rather than admitted unchecked. No invalid
pair is registrable in any order.

- **BindFlow** (`runtime/execb/flow.go`, committed ==
  worktree == reviewed): holds `flowsMu` write lock
  across defined-check + lineage scan + reciprocal
  check + insert; iterates `h.signals[name]` directly
  (no helper-under-lock), filters `IsApproval`,
  invokes shared `requireApplyingTx(name, ver, bf,
  sig)`; rejection precedes the single map insert
  (partial state impossible — `bf` is a local value).
- **BindApproval** (`signals.go`): pure preamble
  (decl/mirror/binder, no lock) + ONE atomic write-lock
  section (flow reads + mark check over every bound
  version + signals insert, all direct access).
  Rejection precedes insert. Same lock as BindFlow —
  concurrent binds serialize; second-to-land validates.
- **BindSignal:** same discipline (preamble + atomic
  section, flow-existence + subscription checks). The
  flow-must-exist-first requirement is sound (a signal
  to a nonexistent flow is meaningless) and consistent
  across both bind paths; green suite proves no test
  depended on signal-first binding.
- Multi-version coverage: v1+approval, then v2 (marked
  or not) is checked against ALL bound approvals;
  second approval checked against ALL bound versions.
  No removal API exists (maps grow only), so no
  invalidation path. DefinitionFor freezes (late binds
  refused); it performs no validation itself, which is
  correct since every pair was validated at bind time.

## 4. Lock and concurrency audit

- Exhaustive `h.signals` audit (every access found by repo-wide grep):
  2 writers (`BindSignal`, `BindApproval`) under write
  lock; `BindFlow` reciprocal read under write lock;
  4 worker/delivery readers via `lookupSignal`
  (`signals.go:413` delivery, `taskverbs.go:405`
  apply-time, `wait.go:95` timeout, `wait.go:148`
  park) under RLock. Zero unguarded accesses.
- `lookupSignal` returns `*boundSignal` used past
  unlock — SAFE: fields written once at insert, never
  mutated after (verified by assignment grep — only
  reads). No caller mutates through the pointer.
- No nesting: bind/define paths use direct access
  only; `requireApplyingTx`/`eraseKey`/`longestFlow`
  are pure (verified bodies); readers never hold a
  lock across `lookupSignal` (checked all 4 call
  chains — turns/workers/delivery hold none).
- No cross-package cycle: sdk-registry lock
  (`SignalDeclOf`, preamble) never spans `flowsMu`,
  and sdk never calls back into execb (leaf module —
  verified no back-imports). Single-lock design; no
  lock ordering to violate.
- No DB/blocking work under `flowsMu` (map ops +
  pure checks only); `tdurable.Define` is a pure
  builder. Callbacks constructed, never invoked,
  under lock.
- No interval admits an invalid pair: validation and
  insertion share one critical section on both paths;
  RLock readers observe only committed pairs; monotonic
  growth removes TOCTOU between check pairs.
- Conclusion: no deadlock, no data race (plus `-race`
  green), no partial-registration path. The claimed
  lock-safety proof is accurate in every checkable
  assertion.

## 5. Regression test quality and TDD evidence

`runtime/execb/bind_order_test.go` (7 legs, hash-verified
identical in commit): all 7 required cases present with
exact assertions — flow-first reject/accept, approval-first
(v1+approval+v2) reject/accept with "applying"-naming
refusal checks, no-trace (map entry absent + v1 intact +
DefinitionFor works), valid-after-invalid (v3 marked
accepted + present), concurrent barrier race (8 goroutines,
each refusal must name "applying", registry exactly {v1},
v1 intact). The barrier test asserts OBSERVABLE outcomes
(BindFlow return values + final map state), uses a start
barrier with zero sleeps, and cannot pass by universal
rejection (valid legs + naming checks prove admission
works and refusals are for the right rule).

TDD RED independently reproduced (disposable `/tmp`
archive copy with ONLY the reciprocal loop neutralized;
original untouched): EXIT=201 with EXACTLY the 4
approval-first legs failing ("ADMITTED an unmarked v2",
"unmarked v2 admitted", concurrent "unmarked version
admitted") while the 3 flow-first/valid legs passed —
matching the log's red account precisely, including
the unusual exit code (now explained: task's failure
code, reproduced). GREEN 7/7 (EXIT=0) on committed code.

F-03 safety net intact: apply-time check present 3× in
COMMITTED `taskverbs.go` (`git show` verified); both
race orderings + void/clean + admission + marks +
registry-race + adopt + schedule neighbors 10/10 green
rerun. The binding fix does not weaken F-03.

## 6. Published commit and path-scope audit

- Full SHA `aa439e8…bc505`; parent `b978ead`; message
  accurate to contents.
- Changed paths recomputed: EXACTLY 346 files (333
  added, 13 modified, zero deleted/renamed).
- Area split: admit 106, runtime 92, plans 56,
  miniapps 40, sdk 20, templates 8, docs 4 (ADRs
  0018–0021), cmd 4, flowtranslate 3, wireschema 2,
  scripts 2, policy 2, 5 Taskfiles, .gitignore,
  .github. No other top-level areas.
- 13 modified files all in-scope (CI, Taskfiles,
  admit v3 surface ×2, cmd main, 3 tech-boundary
  redaction logs, todo tracker, policy audit,
  ci-parity script, .gitignore).
- plans/ scope exact: api/ 11, evidence/vision 34 +
  tech-boundary 3, vision/ 8 (prompts 5–9 + 2 plans
  + todo). No prompt76-78, wu-*, localgate, or other
  non-AP1 plans.
- Exclusions verified by content scan: zero paths
  under mcp/orch/skills/store/server/approve/
  envelope/grants/dbenv; zero binaries (numstat has
  no `-` entries; both held-out binaries absent by
  name); zero localgate artifacts; zero live secrets
  (only English-word regex false positives and
  `[REDACTED]` placeholders).
- NF-03 implementation + battery + fast-follow log +
  all AP1 evidence/acceptance records present in
  commit (hash-verified samples). Migrations: 16/16
  in commit, matching the manifest.
- "346 individually triaged": established to measure
  committed changed paths (exact). Whether a human
  reviewed each file is a process claim beyond
  artifact verification — this audit's independent
  per-area scope review found zero mis-scoped paths,
  which is the stronger check.

## 7. Remote publication verification

- `origin/vision-v2.2` == `aa439e8…bc505` via
  read-only `ls-remote` — identical to local HEAD.
- Commit reachable from the remote branch by
  definition (ref points at it); ancestry is the
  single known commit on the known parent — no
  unexpected commits, no rewrite (parent equals the
  pre-push HEAD `b978ead`).
- No refs altered by this review (no fetch/push).
- Remote equality is reported as publication fact
  only — explicitly NOT a merge or deployment
  approval.

## 8. Isolated commit gate results

Isolated tree materialized via `git archive aa439e8`
(byte-verified: sample blob hash identical to the
commit object) plus a disposable `git clone
--no-hardlinks` for git-dependent tests. Original
checkout and its Git metadata untouched. All with
true exit codes (no masking pipelines):

| Gate | Result |
|---|---|
| `go build ./...` | EXIT=0 |
| `go vet ./...` | EXIT=0 |
| admit/flowtranslate/wireschema | EXIT=0, all ok |
| `task sdk:test`, `task sdk:offline` | EXIT=0 |
| `task runtime:test` | EXIT=0 (8 ok) |
| `task runtime:test:db` (-race) | EXIT=0 (8 ok, 0 FAIL/SKIP) |
| `task mompop:host:test` | EXIT=0 (incl. refusal legs) |
| `task policy:check` | EXIT=0 |
| `ci-parity.sh` | EXIT=0, 15 PASS |
| `task kernel:test` / `task t1:test` | EXIT=0 (5 / 15 ok) |
| NF-03 focused (`-run=TestNF03`) | EXIT=0, 7/7 |
| golden + mom-n-pop module tests | EXIT=0 |
| deploy/cmd/policy suites | EXIT=0 (see note) |
| contract CLI MISMATCH repro | exact diagnostic reproduced |

Note: `cmd/studio` initially failed 3 tests in the
tar archive ("not inside the repository checkout") —
an artifact of archiveless isolation, not a
publication defect: the audit's worktree method
preserves `.git` context. Re-ran in the disposable
clone: full `cmd/studio` suite EXIT=0. This also
corroborates the audit's isolation choice.

No gate depends on uncommitted worktree files (none
were present in the archives). No Neon/production
systems touched (disposable Docker only).

## 9. Publication-correction audit

- **A. Server/MCP entanglement — COHERENT.** Held-out
  `server/approval.go` (+tests) genuinely reference
  `mcp.Approval*` types living in held-out MCP2-track
  files (verified both sides) — the exclusion has a
  real technical cause, not a pretext. Committed tree
  contains zero `mcp.Approval` references and builds/
  tests green standalone. Held-out closure present in
  worktree (server 24, approve/envelope/grants files).
- **B. MCP/orch/skills/store tracks — FULLY EXCLUDED.**
  Zero commit paths under those trees (verified);
  none of the 13 modified files touches them. No
  partial subset. Parent-tree versions remain, which
  is correct (exclusion = parent retained, not
  deleted).
- **C. M-18 drift relocation — EQUIVALENT.** Relocated
  `assertVendorDrift` is BYTE-IDENTICAL to the held-out
  original (verified by diff); both vendor trees
  covered by the two test entry points; reverse leg +
  empty allowlist intact; both drift tests rerun green
  in the isolated tree (admit suite). The "retire or
  re-home" follow-up is recorded in the audit.
- **D. Wireschema vet split — EQUIVALENT-OR-STRONGER.**
  StructOf-built duplicate-tag type exercises real
  `encoding/json` annihilation (marshal a value,
  compare derived vs emitted key sets) PLUS an
  explicit exactly-`[kept]` pin — dual assertions
  against the same behavior the static fixture
  covered. Vet-clean rationale sound (vet rejects dup
  tags in source; StructOf is invisible to it with
  identical runtime semantics). Runs in gates (green).
- **E. Canary literal split — SOUND.** Fragments
  reconstruct the exact xoxb-shaped value by plain
  concatenation; a `MatchSecretSpan` guard fails the
  test if the canary ever stops matching (cannot
  silently neuter); redaction + 422 + correlation-ID
  assertions unchanged and green; synthetic token
  only (no real credential); documented transparently.
  Push protection is not weakened for real secrets
  (repo-wide secret scan in §6 found none).
- **F. Tech-boundary redaction — ACCURATE.** Exactly
  4 changed lines across the 3 stated files
  (`USER:PASS` placeholders → `[REDACTED]`); required
  by the committed policy evidence gate (verified
  green); no subsystem added; no live credentials
  involved. Caveat (disclosed, not a finding): this
  edits historical evidence logs — justified here
  (placeholders only, commands/outputs unchanged)
  and explicitly recorded.

## 10. Held-out worktree preservation audit

All audit-listed categories verified present with
expected identities: mcp 14, orch 4, skills 26,
store 15, server 24, approve 4, envelope 4,
grants/envelope.go, dbenv provision, cmd glue ×2,
governance (AGENTS/README/docs/skills-authored/
scripts incl. `t2-run.sh`), version.txt, 2 binaries
(`mom-n-pop-host`, `miniapp-demo-b`), non-AP1 plans
(202 entries), uncommitted publication audit log.
Zero deletions in worktree status. Only expected
post-push touches found by mtime scan: todo.md
append + 7 new files (finalized audit log,
`plans/prompt79/` ×5, `prompt10.md`) — all additive,
none destructive. Commit contains none of the above
(§6 exclusion scans).

Limitation (stated, not a finding): no pre-push
content hashes exist, so byte-level "unchanged" is
attested by mtime + zero-deletion + process analysis
(commit/push/test-runs cannot edit these paths; the
only worktree edits in the window were the committed
redactions + additive artifacts) rather than by hash
comparison. Nothing observed contradicts preservation.

## 11. Frozen-boundary audit

- `kernel/`, `t1/`: zero diffs in commit AND zero
  worktree diffs (verified both).
- No new Kernel primitive / K1–K8 change; no T1
  catalogue expansion (frozen trees untouched;
  `t1/identity` use is consumption).
- No second authority: NF-03 added locks + checks
  only (no stores); remediation-era `migrate/` is the
  first (not second) migration authority;
  `miniapp_approval_accepts` is an immutable pin
  record. K5–K8/minirun, River-as-delivery,
  RunBatch/CursorStore ownership intact.
- v3 digest `4fbbd83b…ff8e` re-verified IDENTICAL,
  including on the committed blob itself.
- No production migrations/deployments (no evidence
  of any; HEAD/tags clean; gates disposable-local).

## 12. Material findings

NONE. No Critical/Major/Minor correctness, safety,
synchronization, or publication-scope defects found.
Two non-blocking observations (no action required
for this verdict):

1. `.gitignore` binary patterns don't cover the
   actual host binary path (`host/mom-n-pop-host`
   vs the listed module-root pattern) — held out
   regardless; hygiene only.
2. The 643-triage figure carries a ±4 methodological
   residue (no triage manifest); the operative counts
   (346 committed, 215 held-out) reconcile exactly.

## 13. Explicit production prerequisites (unchanged)

Not gates for this verdict; preserved as outstanding:
Neon/live-role validation; live T1 validation;
production least-privilege role design + restricted-
role validation; one real hosted Actions run of the
nested-db job; R-ACC1 drain/migrate. The audit,
tracker, and committed acceptance records disclose
all of them; nothing in the publication represents
production approval.

## 14. Final acceptance rationale

NF-03 closes its invariant completely: reciprocal
validation makes every registrable
(flow-version, approval) pair checked by the second
bind to land, under a single verified lock
discipline with no deadlock, race, or partial-state
path — proven by implementation audit plus
independently reproduced red-then-green (EXIT=201 →
EXIT=0, exact leg split). The published commit is
exactly the audited scope (346/346 paths verified,
zero mis-scoped content, zero secrets/binaries),
present on `origin/vision-v2.2`, green across the
full isolated gate battery, with all six
publication corrections retaining their strength
and held-out work preserved. Frozen boundaries are
byte-identical and production prerequisites stay
honestly disclosed.

**PASS — NF-03 CLOSED AND AP1 PUBLICATION VERIFIED.**

*End of report. Read-only review; this file is the
sole deliverable. No merge, deployment, production
migration, or production operation is approved or
implied.*

