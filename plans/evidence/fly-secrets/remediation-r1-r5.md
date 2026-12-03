# WU-FS1A Residual Remediation Report — R1–R5 (prompt72)

Implements: `plans/prompt72.md` against `plans/prompt70.md` +
`plans/prompt70_plan.md` + `plans/fly-secrets-sync-plan-v3.md`.
Source findings: `plans/evidence/fly-secrets/independent-review-f1-f7.md`
§11. No live Fly operations; no commits, pushes, or deploys.

## 1. Starting repository state and baseline

- Repo `/home/chaschel/Documents/go/miniapp-studio`, branch `main`,
  HEAD `b06bf98` (= plan target).
- Go `go1.27.3`, Taskfile `3.48.0`.
- Starting `git status --porcelain`: 11 modified + 32 untracked,
  all pre-existing (FS1A + MCP + Kernel + Miniapp + plans work).
  This session changed only: `cmd/studio/devsecrets.go` (M),
  `cmd/studio/devsecrets_sync_test.go` (??, owned),
  `plans/evidence/fly-secrets/report-fs1a.md` (R3 runbook section
  only), plus new evidence below. Temporary P0/after-repro probe
  files were created, executed, and removed; no new source files
  remain.
- Frozen-file sha256 (P0 and end-of-session identical):
  - `fs1a-adversarial-review.md`: `241553d0…eb0e0`
  - `independent-review-f1-f7.md`: `ecefe3ad…33eee`
  - `remediation-f1-f7.md`: `813b56cc…7d66b`
- Pre-existing confirmations re-verified: no in-repo JSON consumers
  of intent/receipt files (tests only); `golang.org/x/sys v0.50.0`
  already a direct dependency; no Windows build targets.

## 2. Root-cause analysis of R1

Full lifecycle trace for a mutating flyctl call (`runFlyCtx`):

1. `WithTimeout(Background, flyTimeout)`; `exec.CommandContext`.
2. Stdin attached pre-`Start` (`bytes.Reader`); bytes stream to a
   live child — from here the command is mutation-capable in flight.
3. Stdout+stderr multiplexed into mutex-guarded `cappedBuffer`
   (1 MiB combined); trip closes `exceeded` exactly once.
4. On trip: `Kill` + reap, return error. On normal exit with trip
   already recorded: return error. Otherwise return bytes + exit err.
5. Callers (`flyImport`/`flyDeploy` branches) classify via
   `isAmbiguous`, render `final.Note` from captured `out`, finalize.

Two interacting defects (both confirmed in code, P0-reproduced):

1. Cap-trip errors were untyped `fmt.Errorf`, so `isAmbiguous`
   (timeout/cancel/ctx only) missed them → `failed`.
2. Callers rendered `firstLine(string(out))` with `out == nil` on
   the cap path → empty note (`import: ` / `deploy: `).

A killed-overgrown child proves nothing about the remote vault
(stdin reached a live process; the 2 MiB repro exited 0), so
`failed` was a false definite. Killing local ≠ remote failed.

## 3. Typed error and ambiguity classification

- New `flyOutputCapError{args, bound}`; message text kept identical
  to pre-R1 wording (`output exceeded bound`) so existing tests
  stand; recognized via `errors.As`; value-free by construction
  (argv + bound, never output bytes); distinct from timeout, cancel,
  and nonzero exit.
- `isAmbiguous` recognizes it. Scoping (code-documented): the
  predicate is consulted ONLY at the two mutation call sites, so a
  cap-trip during a read-only preflight cannot become post-mutation
  ambiguity — pre-mutation trips abort with zero files; post-verify
  trips hit the hardcoded `outcome_unknown` path.
- Precedence preserved and completed: expired-context-wins was
  first in the done branch; the same check was added atop the
  `exceeded` branch (status-neutral — both classes ambiguous —
  deterministic diagnostics).
- Shared `flyFailureNote(verb, out, err, values)` used by BOTH
  mutation branches for `final.Note` and CLI/joined errors:
  cap → `…output exceeded 1048576-byte bound (outcome unknown; see
  intent)`; timeout/cancel → analogous cause-naming notes (same
  nil-`out` defect class, completed under R4 note-quality); only
  definite fast failures render subprocess output, scrubbed. Raw
  output is never rendered for ambiguous outcomes.
- Non-cap rendering is text-identical to before; all existing
  assertions hold unmodified.

## 4. Before/after reproduction of the R1 scenario

Reviewer's exact probe: stub mutation emits ~2 MiB, otherwise
exits 0.

- BEFORE (`r1-repro-before-v1.log`, temporary probe, since
  removed): `status = failed`, `note = "import: "`,
  `cli err = secrets-sync: import: ` — defect confirmed.
- AFTER (`r1-repro-after-v1.log`, same probe shape):
  `status = outcome_unknown`,
  `note = "import: output exceeded 1048576-byte bound (outcome
  unknown; see intent)"` — corrected.
- Permanent pins: `TestSyncImportOutputCapUnknown`,
  `TestActivateDeployOutputCapUnknown` (mutation invoked, child
  provably killed pre-completion via finish-marker absence,
  receipt + intent present, bound named, value-free scans),
  `TestSyncPreflightOutputCapClean` (zero files, zero mutation),
  `TestSyncPostListOutputCapUnknown` (hardcoded unknown path).
- Negative control executed: `isAmbiguous` cap recognition
  deliberately removed → cap test fails with `status:failed`;
  restored. (Violation run, not committed.)

## 5. R2 strict decoding and size policy

- `const maxManifestBytes = 1 << 20`, documented (~1000× above any
  legitimate names-and-paths manifest).
- Oversize refused before unbounded allocation: `Stat` size gate,
  then `io.LimitReader(f, cap+1)` (covers stat/read races and
  non-regular files). Boundary pinned: exactly-cap accepted,
  cap+1 refused.
- Strict single document per the `admit.DecodeManifest` precedent:
  second `Decode` must be `io.EOF`; second value → `manifest:
  trailing data`; garbage → `manifest: invalid`; trailing
  whitespace accepted. All errors value-free.
- No second parser: grep proves one `json.NewDecoder` in the
  manifest path; sync cross-check, sync digest, and activate digest
  all funnel through `loadManifest`.
- Tests: `TestLoadManifestStrict` (9 accept/reject cells + size
  boundary), `TestManifestSecretMappingSensitivity`,
  `TestActivateManifestDigestRecorded` (receipt + intent digests),
  `TestSyncInvalidManifestPreMutation` (zero files, zero mutation).

## 6. R3 documented rollout semantics

- Doc change restricted to the `## Owner-terminal T3 runbook`
  section of `report-fs1a.md`: new `### Rollout semantics`
  subsection defining `rollout_complete` (every inventoried machine
  started or stable-stop), Status-vs-Rollout axes, accepted states,
  missing/unexpected-stop/unknown/uncorrelated treatment,
  empty-inventory pin (zero-detail coverage, not delivery proof), no
  byte-delivery claim + why readback is prohibited, and the T3
  requirement to characterize the dev app's machine set. T3 NOT
  executed (separately authorized).
- Receipt note on the classify path (existing `note` field, no
  schema expansion): `rollout coverage: <detailsSummary>
  (<n> machines, <verdict>)`.
- Test: `TestRolloutReceiptConsistent` (complete/incomplete/empty:
  `rollout_complete` ⟺ all-verified, note counts match detail
  array, empty → zero-detail complete).

## 7. R4 requirement-to-test coverage matrix

| prompt72 R4 requirement | Test(s) | Mode |
|---|---|---|
| F2 invalid-UTF8/C0/C1/`=`/zero/one-byte/large + byte-exactness | `TestFlyValueAgreement` (extended battery, additive only) | executed |
| Sync E2E cancel during import | `TestSyncImportCancelUnknown` (new `flyParentCtx` seam + call-log watcher; deterministic via sleep window) | executed |
| Sync E2E cap during import | R1 `TestSyncImportOutputCapUnknown` | referenced |
| Sync intent publication failure | `TestSyncIntentPublishFailureClean` (pre-seeded pending → zero mutation) | executed |
| Sync finalize failure | `TestSyncFinalizeFailureAfterMutation` (plant-goroutine; joined error; intent preserved; planted bytes intact) | executed |
| Activate E2E deploy timeout | `TestActivateDeployTimeoutUnknown` (new `sleep-deploy` stub mode) | executed |
| Activate E2E deploy cancel | `TestActivateDeployCancelUnknown` | executed |
| Activate E2E cap during deploy | R1 `TestActivateDeployOutputCapUnknown` | referenced |
| Activate secrets-list preflight failure | `TestActivateSecretsListPreflightClean` (inventory leg pre-existed) | executed |
| Activate intent/finalize failures | `TestActivateIntentPublishFailureClean`, `TestActivateFinalizeFailureAfterMutation` | executed |
| Manifest malformed/version/incomplete/relative/trailing/size | R2 tests + pre-existing `TestCheckFileVars` cells | referenced |
| Secrets-JSON lowercase fallback | `TestFlyListNamesLowercaseFallback` (pins `Name`→`name`) | executed |
| Secret-mapping sensitivity / activate digest | R2 tests | referenced |
| Receipt destinations (pre-intent/pre-final/symlink/dir/missing-parent/symlink-parent) | `TestSyncReceiptDestinationRefusals` (5 sub), `TestActivateReceiptDestinationRefusals` (3 sub); mechanics in R5B unit tests | executed |
| Concurrent one-winner | pre-existing `TestPublishConcurrentWriters` (unchanged) + caller-level pre-seeded pins above | referenced |

Every new E2E asserts invocation sequence, mutation attempted?,
stdin/receipt state, note quality, and secret absence. 57 tests
total (34 pre-existing all green unmodified except one R5B-mandated
premise update, + 23 new).

Production enablers added for R4 (minimal, reviewed): `flyParentCtx`
seam (mirrors `activateStdin` precedent); timeout/cancel branches
in `flyFailureNote`; joined error on the sync success-path
finalize failure (`import succeeded but receipt finalize failed…`,
parity with activate); `sleep-deploy` + `STUB_SLEEP_SECS` stub modes.

## 8. R5 intent schema and filesystem changes

### R5A — prompt70 §5B fields

`activationIntent` gains `op_id` (both verbs), `managed_names` +
`env` (sync scope); `syncReceipt` gains `op_id` (`omitempty`;
dry-run carries none — no intent exists to correlate). `Op` values
(`import`/`activate`) kept per the review's acceptance. Op ID =
128-bit `crypto/rand` hex, generated once per mutating invocation,
stamped into intent AND final. No values in new fields.
Test: `TestIntentOpIdentity` (format, intent⟺final stability,
cross-invocation uniqueness, managed/env equality, JSON round-trip).

### R5B — anchored publication, parent must exist

`publishFileNoReplace` rewritten: no `MkdirAll`; parent acquired by
component-wise anchored walk (`/` or `.` anchor, per-component
`openat O_NOFOLLOW|O_DIRECTORY`, explicit symlink stat for precise
ELOOP diagnostics — the atomic guard remains the `openat` flags);
temp/link/unlink/fsync/verify all fd-anchored (`*at`); link stays
the atomic no-replace guard; dev/ino + 0600 re-verified. No new
dependencies (`golang.org/x/sys` already direct). Remaining trust
assumption (documented in code): directory-write attackers can
pre-plant (loud EEXIST) or DoS, but cannot induce silent overwrite
or redirect — walk + fd-pinning close both the intermediate-symlink
and TOCTOU windows.
Tests: `TestPublishParentSemantics` (missing/file/symlinked-final/
symlinked-intermediate/dir-dest/relative + no-symlink negative
controls), `TestPublishParentSwapStress` (50-round churn: always-
refuse through swapping symlink; rename-churn successes land
exactly once with exact bytes).
ONE authorized test-premise update (mandated by R5B, not a
weakening): `TestPublishNoReplace` pre-creates its `sub/` dir;
all assertions unchanged. Negative control executed: symlink
guards deliberately removed → semantics test fails with
`symlinked final parent accepted`; restored.

## 9. Files/functions changed

`cmd/studio/devsecrets.go`: `flyOutputCapError` (new),
`isAmbiguous` (cap recognition + scoping contract),
`flyFailureNote` (new, both mutation branches),
`runFlyCtx` (typed cap returns + uniform ctx-wins),
`flyParentCtx` (new seam), `loadManifest` (size gate + strict
second decode), `maxManifestBytes` (new), `activationIntent`
(+`op_id`/`managed_names`/`env`), `syncReceipt` (+`op_id`),
`newOpID` (new), `publishFileNoReplace` (anchored rewrite),
`openParentFD`/`parentErr`/`createTempAt` (new; `syncDir` folded
in), classify-path `Note`, sync success-path finalize join.
`cmd/studio/devsecrets_sync_test.go`: 23 new tests, F2 battery
extension, stub modes (`big-*`, `sleep-deploy`,
`STUB_SLEEP_SECS`, finish markers), one R5B premise update.
`report-fs1a.md`: R3 runbook subsection only.

## 10. Commands executed and exact results

- `gofmt -l` (changed files): clean. `go vet ./cmd/studio/
  ./secrets/`: clean. `go build ./...`: ok. `task --list`: parses.
- `go test ./cmd/studio/ -count=1 -race`: **ok 29.5s**
  (`task-dev-test-r1-r5-v1.log`), all 57 tests.
- `go test ./secrets/ -count=1`: **ok**
  (`task-secrets-test-r1-r5-v1.log`).
- R1 before/after repro logs: `r1-repro-before-v1.log`
  (`failed` + empty note), `r1-repro-after-v1.log`
  (`outcome_unknown` + bound note).
- Negative-control violation runs: both target tests failed as
  required; code restored; full battery re-ran green after.
- Per-work-unit targeted `-race` runs during implementation: all
  green (see session transcript; final battery supersedes).

## 11. Mapping of all 14 preserved invariants

Per independent-review §8, each re-verified against final code +
rerun tests: (1) sync cannot activate — `TestSecretsSyncApply`;
(2) `--apply-now` rejected pre-subprocess —
`TestSecretsSyncRejectsApplyNow`; (3) literal staged import —
call-log assertion; (4) activate separate/no dotenv —
`TestSecretsActivate`; (5) selection predicate —
`TestSelectManagedClauses`; (6) tenant never ambient —
synthetic-registry test; (7) `*_FILE` cross-check —
`TestCheckFileVars` (+R2 strictness); (8) stdin-only values —
byte-exact stdin test; (9) no values in outputs — scrub + leak
scans incl. new cap/cancel/timeout notes; (10–11) drift
names-only/non-destructive + unmanaged reported —
`TestDriftNames` + dry-run; (12) no plaintext readback —
grep-clean, no such path; (13) Taskfile dry default — defs
untouched; (14) distinct receipts/identities — shape tests +
R5A `op_id` correlation (strengthened). All HOLD.

## 12. Remaining limitations and assumptions

- Machine-list JSON shapes still grounded in docs/`--help`, never
  live output; parser fails closed (unchanged).
- `rollout_complete` ≠ byte-delivery proof; staged digest bound at
  confirm without post-confirm re-list; empty→complete pinned
  (all now documented in the runbook per R3).
- Definite fast failures with empty captured output (e.g. exec
  start failure) keep a terse note by design; only ambiguous
  outcomes were in scope for note completion.
- R5B assumes a Unix runtime with `*at` syscalls (verified: no
  Windows targets; `x/sys` already depended upon).
- Owner-terminal T3 live acceptance still outstanding (separate
  authorization; explicitly not executed).

## 13. Final per-finding status for R1–R5

| Finding | Status | Basis |
|---|---|---|
| R1 | FIXED | End-to-end 2 MiB repro corrected (`failed`+empty → `outcome_unknown`+bound note); typed error, classification, notes, 4 tests + negative control |
| R2 | FIXED | Size-bounded strict single-document loader; boundary + rejection + sensitivity + pre-mutation tests |
| R3 | FIXED | Runbook semantics subsection; explicit receipt coverage note; consistency test |
| R4 | FIXED | 11 new pins + F2 extension + 3 referenced matrices; requirement→test table above; distinct-boundary rule kept |
| R5 | FIXED | §5B `op_id`/scope in intent + stable final; anchored no-MkdirAll publication with symlink/churn tests |

**REMEDIATION COMPLETE — READY FOR INDEPENDENT RE-REVIEW**

WU-FS1A is NOT declared closed here. Independent re-review of this
diff and the separately authorized Owner-terminal T3 live
acceptance remain required.
