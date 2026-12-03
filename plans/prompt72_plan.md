# Prompt72 Implementation Plan — WU-FS1A Residual Remediation (R1–R5)

Target: `main` @ `b06bf98` (verify in Phase 0). Plan only; no code,
no live Fly operations.

## 0. Mission and scope

Implement the five bounded corrections from
`plans/evidence/fly-secrets/independent-review-f1-f7.md` §11 (R1
mandatory closure blocker; R2–R5 hardening), without redesigning the
verified F1–F7 architecture.

Allowed to change:

- `cmd/studio/devsecrets.go` (implementation)
- `cmd/studio/devsecrets_sync_test.go` (regression tests)
- `plans/evidence/fly-secrets/report-fs1a.md`, T3 runbook section
  only (R3 docs)
- New: `plans/evidence/fly-secrets/remediation-r1-r5.md` + versioned
  `.log` evidence (no new source files)

Must remain byte-identical: `fs1a-adversarial-review.md`,
`independent-review-f1-f7.md`, `remediation-f1-f7.md`. No weakening
or deletion of existing tests (one premise update is mandated by R5B;
see WU-R5B). No live Fly reads/mutations, deploys, commits, pushes.
No FS1B/FS2/MCP/Kernel/broker/releaser/rotation/deletion changes. No
unrelated refactoring. Preserve unrelated worktree changes.

Standing principles in force: Taskfile-first (verify via existing
`task dev:*` targets; confirm target names in Phase 0), versioned
`.log` evidence (never overwrite), affected-tests-only with
justification for each run.

## 1. Phase 0 — Baseline and ownership (P0)

1. Record: repo path, branch, HEAD SHA, `go version`, `task
   --version`, complete `git status --porcelain`.
2. Record sha256 of the three frozen evidence files.
3. Re-read current bodies (do not trust review line numbers):
   `runFlyCtx`, `cappedBuffer`, `isAmbiguous`, `ctxFlyError`, sync
   mutation branch (~246–256), activate mutation branch (~339–348),
   `publishIntent`/`finalizeReceipt`, `loadManifest`,
   `classifyRollout`, `publishFileNoReplace`, `activationIntent`,
   `syncReceipt`, `flyListNames` (note the `Name`→`name` fallback at
   ~1090–1094, currently unpinned).
4. Confirm: no in-repo JSON consumers of intent/receipt files exist
   (only test shape assertions) — R5A schema additions are safe;
   `golang.org/x/sys` is already a direct dependency (R5B needs no
   new deps); no Windows build targets exist (Unix `*at` syscalls
   acceptable; re-verify, else stop and report).
5. Reproduce R1 BEFORE any fix: stub mutation emitting ~2 MiB with
   exit 0 → confirm receipt `failed` + empty note. This before-state
   is mandatory evidence (§11 item 4).

## 2. WU-R1 — Typed output-cap error + ambiguity fix (mandatory)

### Root cause (verified in code, not assumed)

1. `runFlyCtx` returns cap-trip as untyped `fmt.Errorf(... "output
   exceeded bound" ...)` from two branches (done-with-trip,
   exceeded-kill).
2. `isAmbiguous` recognizes only `*flyTimeoutError`,
   `*flyCanceledError`, raw ctx errors → cap-trip falls through to
   `failed`.
3. Callers render `firstLine(string(out))`; `out` is nil on the cap
   path → empty note (`import: ` / `deploy: `).

Subprocess-lifecycle fact: stdin is attached before `Start()` and
streams to a live child, so a cap-trip during `secrets import` or
`secrets deploy` is post-send ambiguity — killing the local child
proves nothing about the remote vault. Conversely a cap-trip during
a read-only command implies no mutation.

### Implementation

1. Add `flyOutputCapError{args string, bound int}`, `Error()`:
   `fly <args>: output exceeded <bound>-byte bound`. Value-free by
   construction (argv + bound only; never output bytes). Recognized
   via `errors.As`.
2. Return it from both cap-trip branches in `runFlyCtx`.
3. Extend `isAmbiguous` to recognize it. Scoping argument (must be
   documented in code + report): `isAmbiguous` is consulted ONLY at
   the two mutation call sites; read-only call sites (`flyListNames`,
   `flyMachineInventory`, `flyVersionString`) never ask it, so a
   preflight cap-trip cannot be misclassified as post-mutation
   ambiguity — pre-mutation failures keep aborting with zero files,
   post-verify failures keep their hardcoded `outcome_unknown`.
4. Preserve precedence: expired-context-wins stays first in the done
   branch; ADD the same ctx check at the top of the `exceeded`
   branch so "expired context always wins" holds uniformly (status-
   neutral — both classes are ambiguous — but deterministic).
5. Add shared `flyFailureNote(verb string, out []byte, err error,
   values []string) string` used by BOTH mutation branches:
   - cap error → `"<verb>: output exceeded <bound>-byte bound
     (outcome unknown; see intent)"` — names the bound, no output
     bytes, no raw `err` passthrough beyond the safe typed message;
   - else → existing `"<verb>: scrubValues(firstLine(out))"`.
   Use it for both `final.Note` and the CLI/joined errors. This
   removes the nil-`out` empty-note defect at the root instead of
   patching each call site.
6. Guarantees to preserve: timeout/cancel precedence, kill-on-exceed
   + reap lifecycle, mutex-guarded concurrent writes, no
   `CombinedOutput` on the flyctl path.

### Tests (stub: deterministic >1 MiB emitter, e.g. 2 MiB of `x`)

- `TestSyncImportOutputCapUnknown`: import emits 2 MiB, exit 0 →
  assert mutation invoked (calls.log), cap killed the child
  (typed error observable; child did not run to normal completion),
  final receipt exists, status `outcome_unknown`, note non-empty +
  names the bound + value-free, intent present, CLI error non-nil
  (never reported success or definite failure).
- `TestActivateDeployOutputCapUnknown`: same matrix for deploy
  (needs `big-deploy` stub mode).
- `TestSyncPreflightOutputCapClean`: pre-list emits >1 MiB → error,
  zero intent, zero receipt (cap before mutation implies nothing).
- Post-verify cap pin: `list2.json` oversized → `outcome_unknown`
  via the existing hardcoded path (pins §7 "post-list" row for the
  cap variant).
- Rerun `TestRunFlyOutputCap/Cancel/TimeoutTyped` unmodified.

Acceptance: the Phase-0 2 MiB repro now yields `outcome_unknown`
with a bound-naming, value-free note; no path reports definite
success/failure for a cap-tripped mutation.

## 3. WU-R2 — Strict bounded manifest loading

### Implementation (single loader `loadManifest`; no second parser)

1. `const maxManifestBytes = 1 << 20` (documented: ~3 orders above
   any legitimate names-and-paths manifest; bounds allocation).
2. Refuse oversized BEFORE unbounded allocation: `Stat` size check
   first, then read through `io.LimitReader(f, cap+1)` and refuse if
   over (covers stat/read races and non-regular files).
3. Strict single-document decode per the `admit.DecodeManifest`
   precedent (`admit/admit.go:232-250`): after the first `Decode`,
   a second `Decode` must return `io.EOF` — second JSON value or
   garbage rejected, trailing whitespace still accepted.
4. Preserve: schema validation, version gate, completeness,
   absolute-path checks, canonicalization/digest contract, existing
   error-message shapes (new: `manifest: trailing data`,
   `manifest: exceeds <n>-byte limit` — both value-free).
5. Grep-verify all staging/sync/activation paths still share this
   one loader.

### Tests

Extend `TestCheckFileVars` domain (no duplicates): trailing
whitespace accepted; second JSON object rejected; trailing garbage
rejected; truncated JSON rejected; oversized (cap+1) rejected;
oversized-by-stat rejected without full read; rejection pre-mutation
(zero files via sync apply); secret-mapping change alters digest
(`Secret` field sensitivity — guest-path already pinned);
activate-side digest recording pin (`--manifest-file` → receipt
`manifest_digest` equals `loadManifestDigest`; `none` default
already pinned). All rejection paths scanned value-free.
`TestManifestDigestStable`/`TestManifestDigestRecorded` stay green
unmodified.

## 4. WU-R5 — Intent schema + parent semantics (before R3/R4)

R5 changes contract behavior that R4 pins; implement first.

### WU-R5A — Sync intent per prompt70 §5B

§5B requires: op type, unique op ID, app identity, target scope,
managed names, UTC, safe metadata. Current `activationIntent` lacks
op ID, managed names (sync), and env (sync scope). The review
accepted current `Op` values (`import`/`activate`); keep them —
do not rename.

1. Add `op_id` (both verbs), `managed_names` (sync managed set),
   `env` (sync target scope). Activate keeps `RemoteNames` as its
   staged scope; document the §5B→field mapping in the report.
2. Add `op_id` to `syncReceipt`; generate once per invocation,
   stamp into intent AND final (stability across finalization).
3. Op ID: 128-bit `crypto/rand` hex (32 chars) + UTC in intent.
   No new dependencies.
4. No secret values in any new field (names + IDs only).

Tests: `TestIntentOpIdentity`: run sync apply + activate; assert
intent and final share `op_id`; two invocations differ; format
(32 lowercase hex); sync intent `managed_names` == receipt
`managed` == `sel.managed`; `env` matches flag; JSON round-trip
stable. Value-free scans on both files.

### WU-R5B — Directory-anchored publication, no MkdirAll

Remove `os.MkdirAll` from `publishFileNoReplace`. Parent must
exist; symlinked parent refused; race-resistant by construction.

1. Split path into dir + base; refuse empty/dot/`/`-containing
   base. `Clean` the dir lexically (sound because step 2 rejects
   every symlink, so lexical == physical).
2. Acquire an anchored parent fd by COMPONENT-WISE walk — a single
   `unix.Open(dir, ...|O_NOFOLLOW)` is INSUFFICIENT because
   `O_NOFOLLOW` rejects only a symlink in the final component while
   intermediate components still redirect. Instead:
   - Anchor: absolute dir → `unix.Open("/", O_RDONLY|O_DIRECTORY|
     O_CLOEXEC)`; relative dir → `unix.Open(".", O_RDONLY|
     O_DIRECTORY|O_CLOEXEC)` (single-component opens; no
     multi-component traversal window).
   - Walk each cleaned component with `unix.Openat(dirfd, comp,
     O_RDONLY|O_DIRECTORY|O_NOFOLLOW|O_CLOEXEC)`, closing the
     previous fd on success. Skip `.` components; allow `..`
     (real-directory traversal, still fd-anchored — the threat is
     symlink redirection, not `..`).
   - Any symlink component → ELOOP refuse; missing → ENOENT refuse;
     non-dir → ENOTDIR refuse. Zero-component dir (root itself)
     uses the anchor fd directly.
   (`golang.org/x/sys/unix` — already vendored as a direct dep;
   re-verify no Windows target in Phase 0.)
3. Temp: random name + `unix.Openat(dirfd, O_WRONLY|O_CREAT|O_EXCL|
   O_NOFOLLOW, 0600)` with EEXIST retry; write, fsync, close.
4. `unix.Linkat(dirfd, tmp, dirfd, base, 0)` — the atomic no-replace
   guard (link never follows the destination; EEXIST = lose).
5. `Unlinkat` temp; `Fsync(dirfd)` (hard error preserved).
6. Re-verify via `Fstatat(AT_SYMLINK_NOFOLLOW)`: dev/ino equal to
   temp's fstat + mode exactly 0600.
7. Keep all existing destination semantics (existing file/symlink
   refuse, no overwrite). Document remaining trust assumptions: an
   attacker with directory write can pre-plant (loud EEXIST) or DoS,
   but cannot induce silent overwrite or redirect publication —
   the component-wise anchored walk plus fd-pinning eliminates both
   intermediate-symlink redirection and the check/use TOCTOU window.

Tests:

- Missing parent → refuse (unit + E2E sync/activate with receipt
  in nonexistent dir → pre-mutation, zero mutation).
- Symlinked FINAL parent → refuse; file-as-parent → refuse.
- Symlinked INTERMEDIATE components → refuse: distinct cases for
  `dir/` itself reached through a symlink (e.g. receipt under
  `link/sub/` where `link` is a symlink) and a mid-path symlink
  (`a/link/c/`), absolute and relative receipt paths. Each must
  refuse rather than follow.
- Adversarial negative control: same layouts WITHOUT symlinks
  succeed, proving the refusals come from symlink rejection and
  not from walk breakage.
- Parent-swap stress: publisher racing a goroutine renaming the
  parent between two real dirs → every attempt either succeeds
  wholly in exactly one dir (correct bytes, 0600) or refuses
  loudly; assert no torn/misplaced/lost content across N rounds.
- `TestPublishConcurrentWriters` stays green unmodified.
- MANDATED premise update (not a weakening): `TestPublishNoReplace`
  publishes into nonexistent `dir/sub/` — R5B requires refusal
  there, so pre-create `sub/` in the test; all assertions
  (no-replace, byte-identical, 0600) unchanged. Record this single
  authorized test-premise change in the report.

## 5. WU-R3 — Rollout semantics (docs + receipt note)

Doc target: ONLY the `## Owner-terminal T3 runbook` section of
`plans/evidence/fly-secrets/report-fs1a.md`. No other doc edits.

1. Add a `### Rollout semantics` subsection defining: exact meaning
   of `rollout_complete` (every machine in the complete post-deploy
   inventory classified started or stable-stop); deploy-command
   success vs rollout coverage as separate axes; accepted states;
   stable-stop; unknown/missing/unhealthy/uncorrelated treatment;
   empty-inventory pin (zero-detail coverage, not delivery proof);
   no per-machine byte-delivery proof claimed + why readback is
   prohibited; T3 must characterize the dev app's actual machine
   set. Do NOT execute T3.
2. Receipt note: on the classify path set `final.Note` from the
   existing structure — `rollout coverage: <detailsSummary>
   (<n> machines, <verdict>)` — no schema expansion.
3. Tests: `TestRolloutReceiptConsistent`: `rollout_complete` ⟺ all
   `Machines[].Result == verified`; Note counts match the detail
   array; empty inventory → complete + zero-detail note. Extend
   `TestClassifyRollout` domain only if a new boundary appears;
   otherwise new test only.

## 6. WU-R4 — Coverage pins (last: pins final behavior)

Every test below must fail under deliberate invariant violation
(negative control: break the invariant, watch it fail, restore).
No duplicate cases: R1/R2/R5 tests already own their matrices —
reference, don't repeat.

### F2 — extend `TestFlyValueAgreement` battery (no new test)

Add: invalid UTF-8, further C0 (`\x01`, `\x1f`), C1 (`\u0080`,
`\u009f`), `=`, zero-length (already), one-byte, large value
(64 KiB, accepted + byte-exact stdin). Predicate/encoder agreement
structural — battery proves it per value.

### Sync E2E

- Cancel during import: needs a `flyParentCtx` package-var seam in
  `runFly` (default `context.Background()`; mirrors the existing
  `activateStdin`/`activateTerminal` seam precedent). Test: run
  sync-apply in a goroutine against `sleep-import`; test goroutine
  cancels the parent ctx upon observing `secrets import` in
  calls.log → assert import started, receipt `outcome_unknown`,
  note value-free, intent preserved. Deterministic by the
  multi-second sleep window (no tight race).
- Import cap E2E: owned by WU-R1 — reference only.
- Intent publication failure E2E: pre-seed `<receipt>.pending` →
  run apply → assert zero mutation calls, error names refusal.
- Finalize failure AFTER mutation: sleep-import + plant-goroutine
  creates the final receipt path upon observing import start →
  assert mutation attempted, post-list ran, joined error names
  both import-success/finalize-failure, intent preserved. Restore
  nothing (TempDir-owned paths).

### Activation E2E

- Deploy timeout: `sleep-deploy` stub mode + `flyTimeout` override
  (mirrors `TestSyncImportTimeoutIsUnknown`) → `outcome_unknown`.
- Deploy cancel: same seam design as sync-cancel → unknown.
- Deploy cap: owned by WU-R1 — reference only.
- Secrets-list preflight failure: `fail-secrets-list` (inventory
  leg already pinned) → zero files, zero mutation.
- Intent + finalize failures: mirror the two sync designs.

### Parsing / manifest

- `loadManifest` pins owned by WU-R2 — reference only.
- Lowercase fallback pin: `flyListNames` serves `[{"name":"a"}]`
  → `a` listed (pins the existing `Name`→`name` fallback).
- Malformed/unknown-version/incomplete/relative: extend
  `TestCheckFileVars` only for uncovered cells (bad version,
  missing manifest, mismatch already covered).

### Receipt destinations E2E (caller-level transitions)

Pre-existing intent / pre-existing final / symlink dest / directory
dest → run sync AND activate → assert zero mutation + refusal
error + pre-existing bytes untouched. Missing parent / symlinked
parent → owned by WU-R5B (reference). Concurrent one-winner → unit
exists; add caller-level pin only: pre-seeded final + apply →
zero mutation.

### Assertion checklist (every new E2E)

Stub invocation sequence, mutation attempted?, stdin bytes,
mutation-capable start, receipt presence/absence + state, note
quality (non-empty, bound/cause-naming, value-free), secret
absence in stdout/stderr/evidence, recovery semantics
(intent preserved iff mutation may have occurred).

## 7. Cross-cutting review (§9 Q1–Q10)

After R1–R5, answer each with code pointer + test pointer; any
"yes/can" is a new defect to fix, not a note:

1. Cap-trip post-mutation → `failed`? (must be no: typed error +
   `isAmbiguous` + note builder)
2. Cap-trip pre-mutation → `unknown`? (must be no: read-only sites
   never consult `isAmbiguous`)
3. Timeout/cancel reclassified as cap? (must be no: ctx-wins order
   in both branches)
4. New diagnostic leaks? (must be no: bound+argv only; scans)
5. Manifest bypass via second loader? (must be no: grep proves one
   loader)
6. Sync/activate digest skew? (must be no: shared function)
7. Op ID stable? (must be yes: generated once, pinned by test)
8. Parent substitution redirects? (must be no: component-wise
   anchored walk rejects intermediate + final symlinks; fd-pinned
   `*at` ops eliminate TOCTOU)
9. New failure loses pending intent? (must be no: intent precedes
   every mutation; finalize failures join, never erase)
10. All 14 invariants hold? (map each per review §8 to code + test)

## 8. Verification (§10)

Via existing Taskfile targets (confirm names in P0); versioned logs
under `plans/evidence/fly-secrets/` (e.g.
`task-dev-test-r1-r5-v1.log`); never overwrite:

- Targeted FS1A `-race` (all 34 existing + new tests).
- Full `go test ./cmd/studio/`, `go test ./secrets/`.
- `go build ./...`, `go vet ./cmd/studio/ ./secrets/`,
  `gofmt -l` on changed files, `task --list` parse check.
- R1 before/after repro demonstration (P0 artifact vs final).
- Full diff + worktree review: only allowed files changed;
  frozen three byte-identical (sha256 re-verified).

## 9. Evidence — `remediation-r1-r5.md` (§11, all 13 items)

1. Starting state + baseline (P0 record). 2. R1 root-cause
lifecycle trace. 3. Typed error + classification design
(incl. read-only scoping argument + precedence). 4. Before/after
R1 repro. 5. R2 size policy + strictness. 6. R3 semantics.
7. R4 requirement→test matrix. 8. R5 schema + fs changes
(incl. the one authorized test-premise update + trust
assumptions). 9. Files/functions changed. 10. Commands + exact
results. 11. 14-invariant mapping. 12. Limitations/assumptions.
13. Per-finding status (FIXED / PARTIALLY FIXED / NOT FIXED /
NOT VERIFIED).

## 10. Completion

Exactly one of **REMEDIATION COMPLETE — READY FOR INDEPENDENT
RE-REVIEW** / **REMEDIATION INCOMPLETE — WU-FS1A REMAINS OPEN**.
F1–F7 intact, 14 invariants intact, no unrelated changes, no T3
execution. Stop after report; WU-FS1A closure is not declared here.

## 11. Explicit non-goals (stop-and-ask triggers)

Byte-delivery proof, secret readback, post-confirm re-list, second
manifest parser, new source files, dispatch/Taskfile changes,
Windows support work, any §9 answer that fails.
