# WU-FS1A completion report — stdin-only staged sync

Target: `main` @ `b06bf98` (reconfirmed at unit start; unchanged).
Plan: `plans/fly-secrets-sync-plan-v3.md` §3.2 + §4 (WU-FS1A only;
FS1B/FS2 explicitly not started).

## Files changed by this unit

- `cmd/studio/devsecrets.go`: `dev secrets-sync` verb (selection,
  `*_FILE` manifest cross-check, drift, staged stdin import, receipt)
  plus separate `dev secrets-activate` verb (list + deploy + own
  receipt; sync can never invoke it), activation-manifest schema +
  validation, flyctl runner with timeout, value scrubbing.
- `cmd/studio/devsecrets_sync_test.go` (new): T1 suite with stub
  flyctl (8 tests).
- `cmd/studio/dev.go`: dispatch case + 2 usage strings.
- `Taskfile.dev.yml`: `dev:secrets-sync` task.
- `plans/evidence/fly-secrets/`: this report, `go-test-fs1a-v1.log`
  (non-race), `go-test-fs1a-v2.log` (T1 `-race`, authoritative).

## Behavior implemented

- Modes: default dry-run (plan + names-only drift, zero writes);
  `--apply` (staged stdin import + re-list verify + receipt);
  `--apply-now` (apply, then `fly secrets deploy` + receipt).
  `--apply`/`--apply-now` exclusive; receipt required on apply paths.
- Selection: scope=deployment AND sensitivity=secret AND env-declared
  AND present; missing managed value is a hard error; tenant/config
  entries skipped with explicit reasons; unknown dotenv keys already
  refused by the loader.
- `*_FILE` vars require `--manifest-file` whose guest paths match
  dotenv values exactly, else hard error (no local paths shipped).
- Payload: `NAME="value"` lines over stdin; empty values and values
  containing newline/quote/backslash refused (installed-flyctl
  quoting semantics unverified for those; corruption risk).
- Drift: managed-not-remote + unmanaged-remote reported; nothing ever
  deleted. Verification is names + deployment status only.
- Per-secret consumer warnings printed (shared-App fan-out explicit).
- `[env]` set emitted names-only for operator review.
- Receipt (0600): UTC, app, env, mode, managed/skipped/env-set names,
  drift sets, flyctl version, deployed flag, redaction attestation.
  Values never in stdout, errors (first-line + scrubbed), or receipt.
- flyctl surface verified against installed v0.5.21 `--help`:
  `secrets import` (stdin), `--stage`, `secrets deploy`,
  `secrets list --json` (array of `{Name, ...}`; lowercase `name`
  accepted defensively).

## Test results (fresh)

- T1 `-race`: 8/8 new tests PASS (`go-test-fs1a-v2.log`); full
  `cmd/studio` package green (8.5s); `go vet` + `gofmt` clean.
- T2: N/A (no database boundary).
- T3-equivalent: NOT RUN — owner-terminal live sync against a dev app
  (`task dev:secrets-sync APP=<dev-app> ... --apply` with receipt).
  See runbook below.

## Adversarial coverage (each a named test)

Unknown/missing/extra selection clauses; tenant exclusion;
manifest mismatch/missing/badv-version; drift unmanaged reporting;
stdin byte-exactness + argv cleanliness; staged default with deploy
never invoked; apply-now import→verify→deploy ordering; secret-value
refusals without echo; receipt/stdout/argv leak scans; flag-exclusivity
and receipt-required refusals.

## Gaps / decisions

- T3 live proof outstanding (owner terminal; runbook below).
- Values containing newline/quote/backslash are refused (see
  Behavior); rotating to compatible values is an operator action.
- `dev secrets-sync` without `--apply` still calls `fly secrets list`
  (drift needs remote names); purely offline planning remains
  `dev secrets-plan`.
- No frozen-boundary contact. Rollback: delete the verb + task +
  tests (single-purpose additive code).

## Addendum — activation separation (review finding, same session)

The as-built `--apply-now` flag invoked `fly secrets deploy` from
inside `dev secrets-sync`, violating the approved staged/activated
separation. Corrected: `--apply-now` removed (its presence now fails
flag parsing, pinned by `TestSecretsSyncRejectsApplyNow`); new `dev
secrets-activate --app APP --receipt-file PATH` verb performs
list → deploy with its own independent receipt (mode `activated`,
remote names, no sync state). `secrets-sync --apply` provably never
invokes deploy (call-log assertion in `TestSecretsSyncApply`); new
`dev:secrets-activate` Taskfile target. T1 `-race` re-verified green
(`go-test-fs1a-v3.log`, 12/12); full `cmd/studio` package green.

## Owner-terminal T3 runbook (WU-FS1A live proof)

```sh
task dev:secrets-sync APP=<dev-app> ENV_FILE=./dev.env ENV=dev 2>&1 | tee plans/evidence/fly-secrets/task-dev-secrets-sync-dry-v1.log
task dev:secrets-sync APP=<dev-app> -- --receipt-file plans/evidence/fly-secrets/receipt-staged-v1.json --apply 2>&1 | tee plans/evidence/fly-secrets/task-dev-secrets-sync-apply-v1.log
task dev:secrets-activate APP=<dev-app> -- --receipt-file plans/evidence/fly-secrets/receipt-activated-v1.json 2>&1 | tee plans/evidence/fly-secrets/task-dev-secrets-activate-v1.log
```

Expect: dry-run prints plan + drift with zero writes; apply writes
staged secrets, re-lists names equal, receipt recorded; machines
untouched until the separate activate step, which deploys and writes
its own receipt. Paste verdicts back.

### Rollout semantics (R3 — read before running T3)

`rollout_complete` means: **every machine in the complete
post-deploy inventory was classified into an accepted
healthy/started or stable-stop state.** It is a coverage verdict
over the inventory returned by `fly machine list --json`, not
per-machine byte-delivery proof — byte delivery is unobservable
without reading secret values back, which remains prohibited, so no
such claim is made.

- Deployment-command success (`Status: succeeded`) and rollout
  coverage (`Rollout: rollout_complete|rollout_incomplete|
  rollout_unknown`) are separate receipt axes. A successful deploy
  with an unverifiable machine still exits nonzero.
- Accepted machine states: `started` (verified), and `stopped`
  ONLY when the pre-deploy state was also `stopped` (stable-stop:
  the machine was already stopped and stayed stopped).
- `missing` (in pre, absent post) and `unexpected-stop` (running
  pre, stopped post) force `rollout_incomplete`. Any other
  post-deploy state (blank, foreign, future strings), or an ID
  seen only post-deploy (`uncorrelated` — replacement is never
  assumed), forces `rollout_unknown` unless an incomplete signal
  dominates.
- Empty inventory → `rollout_complete` with a zero-detail receipt.
  This is pinned defined semantics: zero machines to cover, not
  proof of delivery to an existing machine.
- The receipt `note` carries the human-readable coverage summary
  (`rollout coverage: <per-result counts> (<n> machines,
  <verdict>)`); the `machines` array carries the per-machine
  detail. Both derive from the same classification.

T3 acceptance MUST characterize the dev app's actual machine set:
record the pre/post inventories from the T3 receipts and confirm
the machine count and states match the app's known Machines. An
empty inventory at T3 proves nothing about delivery — investigate,
do not rubber-stamp.
