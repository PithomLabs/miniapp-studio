# WU-FS1A Adversarial Review — Fly Secrets Sync and Activation Separation

Brief: `plans/prompt69.md`. Baseline: `plans/fly-secrets-sync-plan-v3.md`.
Read-only review; no code, tests, Taskfiles, or evidence modified. No live
Fly operations performed.

## 1. Executive verdict — BLOCKED

One HIGH finding blocks closure: `dev secrets-activate` restarts
Machines with no interactive confirmation, TTY check, or typed
challenge (F1), against plan v3 §3.2's "Owner-terminal confirmation"
and brief §3's explicit confirmation-semantics requirement. No
BLOCKER findings: activation separation, selection, confidentiality,
and drift/non-destruction all verify at source level with genuine
tests. T3 live proof remains outstanding independently.

## 2. Repository truth and worktree status

- Path: `/home/chaschel/Documents/go/miniapp-studio`; branch `main`;
  HEAD `b06bf9820393018ae99a39c09ab25970a41919e3` (brief said not to
  assume it — reconciled: it IS still HEAD; parent `3123282`).
- Go `go1.27.3`, Taskfile `3.48.0`, installed flyctl `v0.5.21`
  (matches the report's claim; used for read-only `--help` only).
- Worktree: 9 modified + 32 untracked, all preserved. FS1A delta vs
  HEAD: `cmd/studio/devsecrets.go` (+417), `cmd/studio/
  devsecrets_sync_test.go` (new), `cmd/studio/dev.go` (dispatch),
  `Taskfile.dev.yml` (2 targets), `plans/evidence/fly-secrets/`
  (report + 3 logs). `go.mod`/`main.go`/`tools/` changes are
  unrelated MCP work, excluded. `secrets/` supporting code is
  pre-existing (unmodified) and was read, not assumed.

## 3. Scope inspected and excluded

Inspected: both verbs end-to-end, Taskfile targets, registry/
dotenv/secure-open/redaction/receipt helpers on these paths, the
10-test T1 suite, evidence logs, and the T3 runbook. Verified no
FS1B/FS2 code exists (no file-secret verbs) and neither verb
depends on it. Excluded per brief: FS1B, FS2, general Fly
deployment, MCP work.

## 4. Activation-separation proof

- Sync call graph: `runDevSecretsSync` reaches `flyListNames`,
  `flyImport` (`--stage` hardcoded literal), `flyVersionString`
  only. `flyDeploy` has exactly one caller:
  `runDevSecretsActivate` (`devsecrets.go:261`); no Machine
  update/start/deploy path is reachable from sync, helpers,
  deferred paths, or Taskfile wrappers (single dispatch caller
  each; no MCP/tool alternate path).
- `--apply-now` does not exist as a flag: verified by execution
  that the unknown-flag parse error fires before any
  subprocess. Independent sentinel-`fly` binary probe: rejected
  invocation produced zero flyctl calls.
- `--stage` is load-bearing and literal: flyctl docs confirm
  un-staged import restarts Machines while `--stage` "saved but
  no Machines are updated". The flag is a hardcoded argv element,
  unreachable from CLI_ARGS/Taskfile injection (those feed
  studio flags, never flyctl argv).
- Activate is structurally import-free: loads no dotenv, builds
  no payload, sends zero stdin bytes (probe-verified: 0 bytes
  on list/version/deploy), calls list → deploy in order, binds
  one regex-validated `--app` across list/deploy/receipt.
- Gaps: no confirmation step (F1 HIGH); no post-deploy
  verification (F4 MEDIUM).

## 5. Registry-selection proof

`selectManaged` implements the full predicate (deployment +
secret + env-declared + present); missing managed values hard-
fail; tenant+secret present entries skip with reason (zero
tenant entries exist yet — branch pinned by synthetic-registry
test); deployment+config lands in the explicit names-only
`[env]` set; all other combos skip with reason. `FlySecrets()`
(sensitivity-only) is correctly NOT used on this path. Loader
refuses unknown/duplicate/empty/oversize keys through the
audited opener (O_NOFOLLOW, regular-file, mode check, 64KB
cap). `Names()` sorted → deterministic payload order. `*_FILE`
vars are registry deployment+config entries; `checkFileVars`
requires a strict-schema v1 manifest with absolute guest paths
and exact value match, else hard refusal. Consumers printed per
secret with a shared-App fan-out warning that states fan-out
fact without implying Fly enforcement. Rotation displayed only,
never interpreted.

## 6. Secret-confidentiality proof

Value flow: `ReadSecureFile` → strict parse → `selectManaged` →
`buildImportPayload` → stdin-only `exec.CommandContext` (no
shell, fixed argv + validated app name). Verified: no value in
argv (pinned test + probe), stdout (leak scans), errors
(scrubbed first-line on the import path; list/deploy error
paths structurally value-free since they send no stdin),
receipts (names/metadata only), or evidence logs (scanned —
no `shhh`/DSN strings). No temp value files; no env
materialization (`MaterializeForChildren` uncalled here).
`%q` framing is CORRECT for flyctl (help confirms double-quote
unwrapping and `#`-in-quotes safety; test pins `A="v#1"`).
Refusal set (`\n`, `"`, `\`) matches flyctl framing hazards.
Gap: `\r` and other control characters pass the filter while
`%q` escapes them into bytes flyctl cannot round-trip (F2).
Unbounded `CombinedOutput` noted (F6 LOW).

## 7. Drift and receipt proof

Drift is names-only (`Name`/`name` defensive parse; unparsable
output fails closed), sorted, and non-destructive (unmanaged
reported, never deleted; empty-name entries skipped safely).
Post-import re-list requires every managed name present or
errors with no receipt (probe-verified, including receipt
absence). No plaintext verification is claimed anywhere.
Receipts are 0600, names-only, mode-accurate
(`dry-run`/`staged`/`activated` with matching `deployed`
flag), and written only after success. Gaps: writes are
non-atomic `os.WriteFile` and silently overwrite existing
files (demonstrated: prior evidence destroyed, exit 0) — F3;
manifest identity absent from staging receipt (F7 LOW).

## 8. Taskfile/user-workflow proof

`task --list` parses; `--dry` print confirms exact delegation.
Default task path is dry-run (list-only at Fly); `--apply`
requires `--receipt-file` enforced in Go (Taskfile cannot
bypass); `APP` has no default (empty fails pre-subprocess);
flag exclusivity and unknown-flag rejection enforced by Go
parsing regardless of CLI_ARGS origin. Descriptions accurately
state mutation/restart behavior. Runbook's three commands
match Taskfile vars/flags exactly, including the activate
step carrying no env/dotenv inputs.

## 9. Tests executed

- `go test ./cmd/studio/ -run 'TestSelectManaged|TestCheckFileVars|TestDriftNames|TestBuildImportPayload|TestSecretsSync|TestSecretsActivate|TestDevSecrets' -race -count=1` — ok.
- `go test ./cmd/studio/ -count=1` — ok (8.9s). `go test
  ./secrets/ -count=1` — ok.
- `go vet ./cmd/studio/ ./secrets/` clean; `gofmt -l` clean.
- `task --list` + `task dev:secrets-sync --dry` (parse-only).
- `fly secrets import|deploy|list --help` (read-only surface
  verification; no Fly calls).
- Independent /tmp binary + sentinel-`fly` probes (removed):
  P1 `--apply-now` zero-call rejection; P2/P3 bad-app zero-
  call; P4 dry-run list-only; P5 post-verify refusal without
  receipt; P6 activate list→deploy, zero stdin, 0600 receipt;
  P7 silent receipt overwrite.
- NOT RUN: live Fly (prohibited); `task mcp:t3` (prohibited).
  Stub evidence is T1 only, never live acceptance.

## 10. Findings

### F1 [HIGH] — Activate has no confirmation for a machine-restarting live op

- Location: `runDevSecretsActivate` (`cmd/studio/
  devsecrets.go:237-266`) — straight-line list → deploy.
- Scenario: `task dev:secrets-activate APP=prod-typo -- \
  --receipt-file r.json` (or an accidental Enter) deploys
  staged secrets and restarts Machines immediately. Three
  deliberate tokens (command + `--app` + `--receipt-file`)
  exist, but no TTY check, typed-app challenge, or explicit
  acknowledgment; brief §3 states a separate command name
  alone is insufficient, and plan v3 §3.2 requires
  "Owner-terminal confirmation".
- Fix: gate deployment behind interactive confirmation reusing
  the repo's `approve.Ceremony` pattern (terminal check +
  typed token), with a seam for stub-driven tests.
- Regression test: non-TTY refuses with zero flyctl calls;
  wrong confirmation refuses; correct confirmation proceeds
  (stub asserts deploy).

### F2 [MEDIUM] — Payload filter admits CR/control chars `%q` cannot round-trip

- Location: `buildImportPayload` (`devsecrets.go:395`).
- Scenario: dotenv value containing `\r` (brief §5 names it
  explicitly) or another control byte passes `ContainsAny(v,
  "\n\"\\")`; `%q` emits backslash escapes flyctl's parser
  cannot map back, storing bytes ≠ operator intent (silent
  vault mismatch → auth failures). Loader strips only edge
  whitespace, so embedded controls survive.
- Fix: refuse values containing any non-printable rune
  (`!unicode.IsPrint`), subsuming `\r`.
- Regression test: `\r`, `\t`, `\x01` values refused without
  echo, alongside the existing four cases.

### F3 [MEDIUM] — Receipts non-atomic and silently overwritten

- Location: `writeSyncReceipt` (`devsecrets.go:442-450`).
- Scenario: demonstrated — activating with `--receipt-file`
  pointing at existing evidence exits 0 with prior content
  destroyed. Crash mid-write tears the file (no temp+rename,
  no fsync). Brief §7 requires atomicity and no silent
  overwrite of unrelated receipts.
- Fix: refuse-if-exists unless an explicit `--force` (or
  namespaced receipt names) + write-temp-and-rename (+fsync).
- Regression test: pre-existing receipt refuses by default;
  torn-write simulation leaves either old or complete file.

### F4 [MEDIUM] — No post-deploy verification in the activation receipt

- Location: `runDevSecretsActivate` (`devsecrets.go:250-266`).
- Scenario: `fly secrets deploy` exits 0 while skipping
  machines it doesn't manage (`fly machine run` instances are
  never touched per flyctl docs) or mid-rolling states; the
  receipt records pre-deploy names + `deployed: true` with no
  post-state. Exit-code truthfulness holds; coverage
  truthfulness is unverified.
- Fix: re-list after deploy, record post names/status counts
  in the receipt, refuse the success receipt on verification
  failure.
- Regression test: stub deploy success + post-list showing a
  missing name → error, no success receipt.

### F5 [MEDIUM] — Failure-path receipt behavior untested despite stub support

- Location: `devsecrets_sync_test.go` (stub supports
  `fail-<sub>` files; zero tests use them).
- Gap vs brief §3 probes 6–8: import failure → no receipt;
  list failure → no activate; deploy failure → no receipt;
  partial-failure evidence — all true by inspection but
  unpinned. Also unpinned: unparsable list JSON, lowercase-
  `name` fallback, manifest unknown-fields/incomplete/
  non-absolute rejections, receipt 0600 mode assertion.
- Fix: add the fail-file tests (deploy/list/import failure →
  assert error + receipt absence + call log), plus the
  small-case pins above.

### F6 [LOW] — Stale `--apply-now` doc comment + unbounded subprocess output

- `devsecrets.go:134-138` still documents activation "only
  with --apply-now" (flag removed). `runFly` has a 120s
  timeout but no output-size bound (`CombinedOutput`
  unbounded). Fix: correct the comment; cap output reads.

### F7 [LOW] — Staging receipt omits manifest identity

- The `*_FILE` cross-check result is unprovable later: receipt
  records neither manifest path nor digest. Fix: record both
  (names/paths only — no values).

## 11. Owner-terminal T3 status and remaining acceptance steps

T3 is OUTSTANDING (no live logs in evidence; report honestly
marks NOT RUN). The runbook commands are syntactically valid
and semantically ordered (dry-run → staged apply → separate
activate). Owner must still prove live: correct App identity;
managed names staged; machines untouched after step 2 (check
`fly status`/release timestamps before step 3); step 3
deploys + restarts; no values in output/transcripts; plus
T3-only observations for F4 (post-deploy machine coverage)
and flyctl null-stdin prompting behavior (activation sends no
stdin — if flyctl ever prompts, T3 will reveal it). A green T1
does not close any of this.

## 12. WU-FS1A closure recommendation

Do not close: F1 (HIGH) requires a confirmation gate, and T3
live proof is outstanding. After F1–F5 fixes with regression
tests green plus a witnessed T3 transcript, FS1A can close
without re-review of the unchanged separation/selection/
confidentiality core.

## Evidence matrix

| Invariant | Source evidence | Test evidence | Status |
|---|---|---|---|
| Sync cannot activate | `flyDeploy` sole caller is activate:261; `--stage` literal; parse-first rejection | `TestSecretsSyncApply` (no-deploy call-log), `TestSecretsSyncRejectsApplyNow` + P1/P5 probes | HOLD |
| Activate is a separate operation | Distinct verb/flags/Taskfile/receipt; zero-stdin, no dotenv/manifest inputs | `TestSecretsActivate` (order, no-import, receipt shape) + P6 probe | HOLD (confirmation missing — F1) |
| Registry selection is correct | Full predicate + hard-fail missing + tenant skip + envSet + manifest cross-check | `TestSelectManagedClauses`, `TestCheckFileVars`, refusal tests | HOLD |
| Secret values stay out of argv/output | Stdin-only exec, no shell, scrubbed import errors, leak-scan tests | Byte-exact stdin + argv/stdout/receipt scans; evidence logs value-free | HOLD (control-char gap — F2) |
| Drift is names-only and non-destructive | Names-only parse, sorted sets, never-delete, post-verify gate | `TestDriftNames`, dry-run/apply tests + P4/P5 probes | HOLD |
| Receipts are secure and truthful | 0600, names-only, success-gated writes, mode-accurate flags | Shape assertions + P6/P7 probes | PARTIAL (atomicity/overwrite F3, post-verify F4) |
| Taskfile workflow preserves boundaries | Parse-checked, dry default, Go-enforced rules, accurate descs | `task --list`/`--dry` + CLI refusal tests | HOLD |
