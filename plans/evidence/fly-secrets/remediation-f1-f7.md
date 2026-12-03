# WU-FS1A Remediation Report — F1–F7 (prompt70)

Target: `main` @ `b06bf9820393018ae99a39c09ab25970a41919e3`
(File ownership: `cmd/studio/devsecrets.go`, `cmd/studio/devsecrets_sync_test.go`,
`cmd/studio/dev.go` usage/dispatch only, `Taskfile.dev.yml` only if a verb changes,
evidence under `plans/evidence/fly-secrets/`.)

## Design record (written before code; review intent vs diff)

### F1 — `ACTIVATE <app>` confirmation (adapts approve.Ceremony mechanism)
- New `confirmActivate(w, r io.Reader, isTTY bool, app string, staged fingerprint)`.
  Render: app, operation (`secrets-activate`), consequences line
  ("restarts Machines"), managed-secret count + staged-set digest (names
  listed, never values). Challenge: exact `ACTIVATE <app>` line,
  `TrimRight \r\n` only.
- Refusals: non-TTY, redirect/EOF/empty, case/whitespace/partial/unrelated
  mismatch — all before any flyctl call. TTY detection via
  `term.IsTerminal` behind package `var` seams (stdin + terminal check),
  mirroring `appreview.go:36-38`; no env/flag bypass exists.
- Post-confirmation: re-assert record app == requested app before flyctl.
- Order in activate: validate flags → pre-list inventory (read-only) →
  confirm → publish `pending` intent → deploy → finalize.
- Record bound into receipt: app, staged-set digest, confirmed-at.

### F2 — value predicate (single function, shared by validator + encoder)
- Accept iff: non-empty AND `utf8.ValidString` AND every rune
  `unicode.IsPrint` AND none of `"`, `\`. (`IsPrint` admits quote/
  backslash and is true for RuneError — hence the extra conjuncts.)
- Encoder unchanged (`NAME="value"`, `#`/space-safe per flyctl docs);
  no arbitrary size cap; boundary tests prove byte-exactness.

### F3 — receipt lifecycle (link-published intent + final)
- Paths: `<receipt>.pending.json` (intent) and `<receipt>.json` (final),
  derived from the single `--receipt-file` stem.
- Publish primitive: temp file in same dir (0600) → fsync file →
  `link(temp, dest)` (EEXIST = another writer won) → remove temp →
  fsync dir → verify mode. `Lstat` pre-flight refuses symlinks and
  non-regular destinations; inode identity re-checked post-link.
- No-overwrite: pre-existing destination refuses, no flag overrides.
  Leftover `pending` forces explicit operator reconciliation.
- States: intent always `pending`; final ∈ {`succeeded`, `failed`,
  `outcome_unknown`}. Post-send ambiguity (timeout/cancel/parse) →
  `outcome_unknown`. Refusals before mutation leave zero files.
- Dir-fsync failure is a hard error (Linux-tested, documented).

### F4 — machine inventory over the full universe
- Intended set = every machine in `fly machine list --json`. No
  status-view scoping, no out-of-scope bucket.
- Per-machine: present pre/post, state in documented healthy set,
  else `unknown`. `rollout_complete` iff every inventoried machine
  verified healthy post-deploy; anything else →
  `rollout_incomplete`/`rollout_unknown`. Unknown strings/fields ⇒
  `unknown`, never healthy. Values never read back.

### F5 — failure matrix over the stub (extended: sleep/timeout,
### oversized-output, cancel behaviors via fixture files)

### F6 — bounded runner: 1 MiB combined cap, kill-on-exceed, timeout
### retained; no `CombinedOutput` remains on the flyctl path.

### F7 — manifest digest: canonical JSON (decode → re-encode recursive
### sorted keys) → sha256 hex; staging receipt stores path-as-given +
### digest + version; activate `--manifest-file` (optional) independently
### validated and recorded, or explicit `manifest: none`.

## F1–F7 → files/functions → regression tests

All implementation in `cmd/studio/devsecrets.go`; all regression
tests in `cmd/studio/devsecrets_sync_test.go`. No other source file
was modified in this session (`cmd/studio/dev.go` dispatch and
`Taskfile.dev.yml` needed no change: no verb added, `--manifest-file`
flows through existing flag parsing and `CLI_ARGS` passthrough).

| Finding | Functions | Regression tests |
|---|---|---|
| F1 | `confirmActivate`, `digestNames`, `activateStdin`, `activateTerminal`, `runDevSecretsActivate` | `TestConfirmActivateExact`, `TestConfirmActivateRefusals`, `TestActivateRefusalMakesNoMutation`, `TestSecretsActivate`, `TestSecretsActivateRefusals` |
| F2 | `flyValueOK`, `buildImportPayload` | `TestFlyValueAgreement`, `TestBuildImportPayload` |
| F3 | `publishFileNoReplace`, `syncDir`, `publishIntent`, `finalizeReceipt`, `intentPath`, `activationIntent` | `TestPublishNoReplace`, `TestPublishRefusesSymlink`, `TestPublishConcurrentWriters`, `TestPublishIntentRefusesWhenFinalExists`, `TestSyncDryRunPublishesNoIntent`, plus intent assertions in `TestSecretsSyncApply`/`TestSecretsActivate` |
| F4 | `flyMachineInventory`, `classifyRollout`, `detailsSummary`, `machineState`, `machineVerdict` | `TestClassifyRollout`, `TestFlyMachineInventoryParsing`, `TestActivateRolloutIncomplete` |
| F5 | `isAmbiguous`, `flyTimeoutError`, `flyCanceledError`, `ctxFlyError`, sync/activate failure branches | `TestSyncPreMutationFailureLeavesCleanState`, `TestSyncImportFailure`, `TestSyncImportTimeoutIsUnknown`, `TestSyncVerifyFailuresAreUnknown`, `TestActivatePreMutationFailureLeavesCleanState`, `TestActivateDeployFailure`, `TestActivatePostInventoryUnknown` |
| F6 | `runFlyCtx`, `runFly`, `cappedBuffer`, `flyTimeout`, `flyOutputCap` | `TestRunFlyOutputCap`, `TestRunFlyCancel`, `TestRunFlyTimeoutTyped` |
| F7 | `loadManifest`, `loadManifestDigest`, `canonicalDigest` | `TestManifestDigestStable`, `TestManifestDigestRecorded`, `TestCheckFileVars` |

Stub capabilities added (test-only, same file): `machine list`
serving `machines.json`, post-mutation alternates `list2.json` /
`machines2.json`, `sleep-import` timeout mode, `fail-<sub>` forcing
(includes `fail-machine-list` / `fail-secrets-deploy`).

## Deviations from the design record (intentional, bounded)

1. F3 paths are `<receipt>` + `<receipt>.pending` as given, not
   stem-derived `<receipt>.json` / `<receipt>.pending.json`:
   `--receipt-file` is a full path in the existing CLI and tests.
2. F7 canonical form is a sorted mount slice hashed through fixed
   struct field order, not recursive map-key re-encoding: the v1
   schema is flat (version + mounts), so struct order is already a
   complete canonicalization. Order-only rewrites digest equal
   (proven by `TestManifestDigestStable`).
3. F4 healthy set is `started`, plus `stopped` only when pre-deploy
   state was also `stopped` (stable-stop). Anything else post-deploy
   (`""`, foreign strings, id-less rows rejected at parse) lands in
   `unknown`/`unexpected-stop`, never `verified`.
4. Activate receipt `Mode` stays `activated` (baseline value quoted
   by the preserved review); no rename.
5. `report-fs1a.md` (prior-phase evidence) still describes the
   pre-remediation baseline (no ceremony, no intent files). It is
   left as the historical record; this report documents the deltas.

## Fixed/not-fixed table (prompt70 §14, one line per finding)

| Finding | Verdict | Evidence |
|---|---|---|
| F1 | Fixed | Exact `ACTIVATE <app>` challenge, TTY gate, staged-digest binding, post-confirm AppID re-check; refusal-before-mutation proven (`TestActivateRefusalMakesNoMutation`: no deploy call, no intent, no receipt) |
| F2 | Fixed | Single `flyValueOK` shared by validator and encoder; 13-value agreement battery proves accept ⟺ predicate, byte-exact, value-free errors |
| F3 | Fixed | Link-based atomic no-replace publish with Lstat symlink refusal, inode-identity re-check, 0600 verification, dir fsync; exactly-one-wins concurrency test; intent/final separation with terminal statuses |
| F4 | Fixed | Complete `machine list --json` universe, no out-of-scope bucket; 9-case classification matrix; unverifiable machines block `rollout_complete`; per-machine detail in receipt |
| F5 | Fixed | 7-test failure matrix: pre-mutation failures leave zero files; import/deploy failures → `failed`; timeout/cancel/unreadable-verify/missing-name/post-inventory-loss → `outcome_unknown`; failure notes value-scrubbed |
| F6 | Fixed | 1 MiB kill-on-exceed bound, retained 120 s timeout, typed timeout/cancel errors with expired-context-wins normalization; no `CombinedOutput` on the flyctl path (grep-clean); cap/cancel/timeout regression tests |
| F7 | Fixed | Canonical manifest digest (sorted mounts, fixed key order, sha256); order-stability and content-sensitivity tests; digest recorded in staging and activation receipts, `none` default; single shared loader |

**REMEDIATION COMPLETE — READY FOR INDEPENDENT REVIEW**

WU-FS1A is NOT declared closed. Still required: the independent
adversarial code review of this diff and the Owner-terminal live Fly
acceptance against a dev App (no live Fly operations were performed
or authorized in this session).

## Verification evidence

- `go build`, `go vet`, `gofmt -l` (clean): `cmd/studio` package.
- `go test ./cmd/studio/ -count=1`: full package PASS (19.0 s).
- Targeted `-race` run over all secrets/confirmation/receipt/
  inventory/runner/manifest tests: PASS (11.5 s).
- Adversarial review `fs1a-adversarial-review.md`: never opened for
  edit in this session; sha256
  `241553d02f2c11281fc9555a30e332b0a1acdc29e359cbc1b83202ae435eb0e0`
  recorded for the independent reviewer to re-verify.
- Worktree: single checkout, `main` @ `b06bf98` (plan target).
  Implementation (baseline + remediation) remains uncommitted for
  review, per standing authorization. Pre-existing unrelated working-
  tree changes were left untouched.
- No Kernel, MCP, broker, releaser, FS1B/FS2, rotation/deletion,
  commit, push, deploy, or live Fly mutation/read in this session.
