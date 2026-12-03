# Final Closure-Gate Review — WU-FS1A (R1–R5)

Brief: `plans/prompt73.md`. Implements: `plans/prompt72_plan.md` against
`plans/prompt70.md` + `plans/fly-secrets-sync-plan-v3.md`. Read-only;
one new artifact (this file). No live Fly operations.

## 1. Executive verdict

**PASS — NO STRUCTURAL BLOCKERS — READY FOR CLOSURE**

R1–R5 independently verified against code, tests, and fresh
probes. No §3 structural blocker established. All 14 preserved
invariants hold. Recommend closing the WU-FS1A
implementation/remediation workstream; Owner-terminal T3 remains
as the separate operational acceptance step (§9).

## 2. Review scope and baseline

- Repo `/home/chaschel/Documents/go/miniapp-studio`, `main` @
  `b06bf98`; Go 1.27.3, Taskfile 3.48.0, flyctl v0.5.21
  (read-only `--help` only).
- Initial/final status identical (11 modified + 33 untracked,
  all pre-existing); test runs created zero repo files.
- Frozen hashes re-verified at start AND end — all three
  byte-identical (`241553d0…eb0e0`, `ecefe3ad…33eee`,
  `813b56cc…7d66b`).
- Delta reviewed: `devsecrets.go`, `devsecrets_sync_test.go`,
  `report-fs1a.md` runbook section only (mtime + content
  confirmed; `dev.go`/Taskfiles untouched this pass). No new
  source files. All 8 materials read in full; all 1105-line
  implementation and 34-test suite bodies read, not sampled.

## 3. Diff and worktree integrity

Patch is minimal and in-scope: R1 typed error + note builder +
call-site wiring; R2 loader bounds/strictness; R5A intent/
receipt fields + opID; R5B fd-anchored publication rewrite;
R3 note line + runbook subsection; 23 tests + F2 extension +
stub modes + the single authorized `TestPublishNoReplace`
premise update (pre-created dir; assertions unchanged).
No FS1B/FS2/MCP/Kernel/broker/dispatch changes. No test
weakening: every pre-existing assertion stands and passes.

## 4. Focused R1–R5 verification

**R1 — VERIFIED.** Both cap branches return typed
`flyOutputCapError` (value-free: argv + bound); `isAmbiguous`
recognizes it via `errors.As`; consulted ONLY at the two
mutation sites (grep-proven; read-only paths use hardcoded
outcomes); expired-context-wins uniform in both select
branches; `flyFailureNote` names bound/timeout/cancel causes
and renders scrubbed output solely for definite fast
failures. Independently reproduced: pre-fix shape yields
`failed` + empty note (matches implementer's before-log);
post-fix yields `outcome_unknown` + bound note + preserved
intent + stable op_id. Closure criterion met: a cap-killed
mutation can no longer read as definite failure. New tests
(finish-marker kill proof, preflight zero-files, post-list
unknown) executed green.

**R2 — VERIFIED.** 1 MiB cap enforced Stat-first then
`LimitReader(cap+1)` (race-safe ordering); strict single
document (second value/garbage refused, trailing whitespace
accepted — executed); one loader shared by cross-check and
both digest paths (grep-proven single manifest decoder);
rejections pre-mutation with zero files (executed). Manifest
values cannot leak (name/path-only errors; scans executed).

**R5 — VERIFIED (highest scrutiny applied).** `op_id` 128-bit
rand hex generated once per mutating invocation, stamped in
intent AND final (executed stability + uniqueness + format
test); sync intent carries `managed_names` + `env` (executed
equality test); no values in new fields. Publication:
component-wise fd-anchored walk (single-component `/`/`.`
anchor, per-component `O_NOFOLLOW|O_DIRECTORY`, `..`
fd-pinned, symlink/missing/non-dir refuse), temp via
`O_EXCL|O_NOFOLLOW|0600`, write→fsync→`linkat` (EEXIST =
lose) → unlink → dir-fsync (hard error) → dev/ino +
0600 re-verify. No `MkdirAll`. Existing bytes
unoverwriteable; concurrent writers resolve to exactly one
winner (executed 8-way + E2E plant tests).

**R3 — VERIFIED.** Runbook subsection defines
`rollout_complete`, Status-vs-Rollout axes, accepted states,
all non-verified buckets, empty-inventory pin (zero-detail,
not delivery proof), no-readback rationale, and the T3
machine-set characterization mandate. Receipt note derives
from the same classification structure (executed consistency
test incl. empty case).

**R4 — VERIFIED.** Tested boundaries match the plan matrix:
F2 extension (invalid-UTF8/C0/C1/`=`/one-byte/64KiB +
byte-exactness), sync/activate cancel + deploy timeout
(seamed, deterministic), intent/finalize failure E2E both
verbs, lowercase fallback, manifest strictness/sensitivity/
recording, destination refusals both verbs, swap stress.
Every E2E asserts sequence/state/notes/secrecy/recovery —
spot-verified bodies, no string-only assertions found.

## 5. Intermediate-symlink and parent-race assessment

The planned intermediate-symlink defect class is eliminated
by construction, not by blacklist: EVERY path component
traverses a pinned fd with `O_NOFOLLOW`, so a symlink at any
level (final, intermediate, or swapped mid-walk) fails the
open — there is no lexical path string for the kernel to
redirect after pinning. Verified: final-parent, mid-path,
and relative-path symlink fixtures refuse without writing
(executed); negative controls succeed on identical
non-symlink layouts; 50-round swap stress refuses every
round through a churning symlink with zero misplaced bytes;
rename-churn successes land exactly once with exact bytes.
Parent-swap cannot redirect an in-progress publication (all
`*at` ops are fd-relative) nor duplicate content (temp names
unique, link no-replace). Pre-existing-final/intent and
directory destinations refuse pre-mutation at command level
(executed both verbs). No TOCTOU bypass found: the advisory
pre-stats inform messages only; atomicity rests on
`O_NOFOLLOW` opens + `linkat` EEXIST, both race-immune.

## 6. Test and build results

- `go build ./...` ok. `go vet ./cmd/studio/ ./secrets/`
  clean. `gofmt -l` clean. `task --list` parses.
- Full `go test ./cmd/studio/ -count=1 -race` ok (30.5s).
- `go test ./secrets/ -count=1` ok.
- Focused R1/R2/R5/R3/R4 selections incl. swap stress ok.
- Independent /tmp binary probes (removed): accept-side
  byte-exactness (unicode/`=`/16KiB), R1 after-state
  (`outcome_unknown` + bound note + intent + op_id match).
- NOT RUN: live Fly (prohibited); full-root suite
  (unrelated). Evidence logs spot-checked value-free; no
  transcript cited as proof — every claim above is mine.

## 7. Fourteen-invariant verification table

| Invariant | Current implementation | Regression test | Verdict |
|---|---|---|---|
| 1 Sync cannot activate | `--stage` literal; sole deploy caller | `TestSecretsSyncApply` call-log | PASS |
| 2 `--apply-now` rejected pre-subprocess | No such flag; parse-first | `TestSecretsSyncRejectsApplyNow` | PASS |
| 3 Literal staged import | Hardcoded argv | Call-log assertion | PASS |
| 4 Activate separate, no dotenv | Distinct verb; zero stdin | `TestSecretsActivate` | PASS |
| 5 Selection predicate | `selectManaged` unchanged | `TestSelectManagedClauses` | PASS |
| 6 Tenant never ambient | Skip branch unchanged | Synthetic-registry test | PASS |
| 7 `*_FILE` cross-check | Shared strict loader | `TestCheckFileVars` + R2 pins | PASS |
| 8 Stdin-only values | `exec` + `bytes.Reader`, no shell | Byte-exact stdin tests + probe | PASS |
| 9 No values in outputs | Scrub + names-only + value-free notes | Leak scans incl. new notes | PASS |
| 10–11 Drift names-only, unmanaged kept | `driftNames`, never-delete | `TestDriftNames` + dry-run | PASS |
| 12 No plaintext readback | No such path (grep-clean) | Structural (no code path) | PASS |
| 13 Taskfile dry default | Defs untouched | `--dry` print | PASS |
| 14 Distinct receipts/identities | Separate verbs/paths/modes + op_id | Shape + op-identity tests | PASS |

## 8. Remaining accepted limitations

Non-blocking observations (no action required for closure):
staged digest bound at confirm time without post-confirm
re-list (concurrent-vault-writer skew needs an already-
privileged attacker); post-confirm AppID re-check
structurally vacuous (defense in depth; reuse impossible by
design); intent pre-check vs concurrent same-path runs can
theoretically double-invoke then loudly refuse (no false
success); fifo manifest path could block (operator-supplied
path, self-DoS only); one-fd leak on tmp-close-error path
(negligible, short-lived CLI); F2 battery lacks MUST-ACCEPT
assertions (accept side closed by this review's binary
probe); evidence logs are summaries (independent runs
supersede).

## 9. Separate T3 operational acceptance status

OUTSTANDING and unchanged: no live Fly operations performed
or authorized in any review or remediation session. Runbook
commands remain valid; T3 must additionally characterize the
dev app's machine set per the new R3 subsection and observe
the interactive ceremony + pending/final receipt pair live.
Absence of T3 is not an implementation defect.

## 10. Final closure recommendation

Close the WU-FS1A implementation/remediation workstream. No
structural security, correctness, reliability, or
invariant-preservation defect remains. No further
implementation round or review cycle recommended. T3 proceeds
as the separate owner-authorized operational step.

**PASS — NO STRUCTURAL BLOCKERS — READY FOR CLOSURE**
