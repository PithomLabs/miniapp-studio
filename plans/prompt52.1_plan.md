# Implementation Plan: Remediate P2 Findings F-01–F-07

Target: [plans/prompt52.1.md](/home/chaschel/Documents/go/miniapp-studio/plans/prompt52.1.md)
(50 lines incl. the acceptance/invariants addendum), remediating
the seven
P2 findings in [plans/adv_review_prompt52.md](/home/chaschel/Documents/go/miniapp-studio/plans/adv_review_prompt52.md)
(675 lines, APPROVED WITH CONDITIONS). Nothing is implemented by
this plan.

## Goal

Fix F-01 through F-07 with root-cause corrections plus regression
tests that demonstrate each original failure and its corrected
invariant — then report per finding (fixed/blocked, files, tests,
evidence), outstanding DB-backed validation, remaining risks, and
final Git status. P3 findings (F-08–F-16), cleanup, docs polish,
and rotation redesign stay explicitly out.

## Success Criteria

- Each finding is closed by its acceptance criteria below, with a
  regression test that fails on the pre-fix code and passes after.
- `go test` (affected packages), `go vet`, `gofmt`, and full build
  are green; the final diff contains only the listed files with no
  new secret-read or secret-write bypasses.
- DB-backed twins (§9 items 1–2) and the package suites behind
  `testdb.RunDSN` are either green on an approved disposable Neon
  branch (owner-run via existing Taskfile targets) or honestly
  reported as the outstanding gate — never claimed passing while
  skipped.
- No credentials read/created/rotated, no remote mutations, no
  commits or pushes; unrelated working-tree changes preserved
  byte-for-byte.

## Approach

### Key decisions

- D1. Follow the review's dependency order: resolver fixes first
  (F-02+F-07 share one edit site), then doctor (F-03),
  validate-secrets (F-01), body bounds (F-04), writers (F-05+F-06),
  then validation/report. Each unit is independently reviewable.
- D2. Reuse existing primitives only: `secrets.ReadSecureFile` /
  `LoadDotEnvFile` / `CheckFileMode` for reads;
  `O_EXCL`-descriptor writes (precedent: `devbroker.go:41`,
  `devinvite.go:58`); tmp+rename replacement (precedent:
  `config.go:108`); advisory `flock` (precedent:
  `deploy/lock_unix.go` + `lock_other.go` fallback);
  `http.MaxBytesReader` (precedent: `handlers_apps.go:18`,
  `gateway_callback.go:27`).
- D3. Bounds: 1 MiB for login (generous-by-design DoS bar, not
  input validation), existing `maxFormBytes` for the connector
  wizard — exactly the review's direction, no invented sizing.
- D4. No new secret storage, crypto, infrastructure, or registry
  changes; tenant/broker/provenance semantics untouched.
- D5. Tests use fake credentials and `t.TempDir()` fixtures only;
  concurrency tests synchronize deterministically (barriers/
  WaitGroups), never by sleep.

### Safe file-operation invariants (binding for this work)

- **I-1 Audited opens:** every secret-file read goes through
  `secrets.ReadSecureFile` (O_NOFOLLOW, regular-file, owner-only
  on the open fd, size cap). Bare `os.ReadFile`/`os.Stat` on
  secret paths is a defect wherever found.
- **I-2 Exclusive creation:** files that must never be
  overwritten are created `O_WRONLY|O_CREATE|O_EXCL, 0600`;
  pre-existing paths and symlinks refuse without side effects.
- **I-3 Atomic replacement:** updates are tmp-file + rename
  within the target directory; readers never observe partial
  content.
- **I-4 Locked read-modify-write:** multi-step file mutations
  hold an advisory lock across the whole sequence; lock files
  follow the `deploy/lock_unix.go` (+`lock_other.go` fallback)
  pattern.
- **I-5 Bounded intake:** request bodies are capped with
  `http.MaxBytesReader` before parsing; file reads carry
  explicit size caps.
- **I-6 Refuse-before-use:** permission, symlink, size, and
  conflict checks happen before any byte is trusted or any
  effect runs — never advisory, never after.
- **I-7 Silent-value discipline:** errors and evidence name
  paths/keys/checks, never secret bytes; transcripts are
  asserted value-free in tests.

## Steps

### R1 — Resolver refusal + bootstrap allowlist (F-02, F-07)

- `cmd/studio/secretload.go`: in `loadRegisteredSecret`, return
  the `Provenance` error when non-nil instead of falling through
  to the flag read (fixes flag+env+`_FILE` triple and flag+`_FILE`
  pair). In `loadCLISecret`, restrict the bootstrap branch to
  `TEST_DATABASE_URL`; all other unregistered names fail closed
  as unknown variables.
- Callers (`devDSN`, `migrate`, `provision` — constants only,
  verified) need no changes; behavior changes are strictly
  fail-closed (previous silent resolutions now error).
- Tests (`cmd/studio/secretload_test.go`, new cases): triple
  set errors containing `multiple sources`; flag+`_FILE` pair
  errors; unknown name with env set errors; existing
  registered/bootstrap matrices stay green.
- F-02 acceptance: triple and pair both refuse naming multiple
  sources; no path returns flag bytes while a conflict exists.
- F-07 acceptance: unregistered name + set env refuses as
  unknown; `TEST_DATABASE_URL` still resolves via both sources.

### R2 — Cred-doctor `_FILE` audit (F-03)

- `cmd/studio/configcred.go` `credFileSource`: match the real
  `sources()` labels (`"environment"`, plus `"dotenv"` for
  dotenv-provided paths), then audit the `Load`-returned path
  with `CheckFileMode`. No other logic changes.
- Tests (`cmd/studio/configcred_test.go`, new cases): `_FILE`
  config var (e.g. `STUDIO_OPERATORS_FILE`) via env pointing
  at 0644 → `failed`; symlinked target → `failed`; missing
  target → `failed`; 0600 target → `ok`.
- F-03 acceptance: all five `_FILE` config vars exercise the
  audit branch (prove by covering at least operators + one
  more); loose/symlinked/missing targets yield `failed`;
  valid yields `ok`; no row reports `ok` unaudited.

### R3 — Validate-secrets audited read (F-01)

- `cmd/studio/configlist.go` `runConfigValidateSecrets`: replace
  the bare `os.ReadFile` + separate `ParseDotEnv` with
  `secrets.LoadDotEnvFile(path, reg)` (audited open + strict
  parse in one call, mirroring `devsecrets.go:26,79`).
- Preserve output shape (names + verdicts, values never printed)
  and the missing-secret detection logic that follows.
- Tests (`cmd/studio/configlist_test.go`, extend): 0600 valid
  file passes; 0644 refuses; symlinked path refuses without
  touching the link target; existing cases stay green.
- F-01 acceptance: the refusal table (0600 accept / 0644 refuse
  / symlink refuse) passes; no `os.ReadFile` remains on this
  secrets-bearing path (grep audit).

### R4 — Auth body bounds (F-04)

- `server/login.go` `login` and `server/handlers_connectors.go`
  `parseCustomForm`: wrap `r.Body` with `http.MaxBytesReader`
  before `ParseForm` (1 MiB login; existing `maxFormBytes`
  connectors), following the `parseFormBounded` /
  gateway-callback precedent. Oversized bodies fail fast with
  400; POST-body-only credential behavior unchanged.
- Tests (`server/`, alongside the auth-path tests): oversized
  body POST to `/login` and the wizard endpoint fails fast
  (assert status + bounded handling, not memory metering);
  existing happy-path and query-rejection tests unchanged.
- F-04 acceptance: multi-megabyte bodies rejected without
  proportional buffering; valid logins and wizard submissions
  (incl. query-credential rejections) behave exactly as before.

### R5 — Safe writers (F-05, F-06)

- F-05 `cmd/studio/devserve.go` `writeSecretFile` (4 call sites:
  app password, login token, keys, grants): replace
  stat-then-write with `O_WRONLY|O_CREATE|O_EXCL, 0600`
  descriptor open + write-through-descriptor (precedents:
  `devbroker.go:41`, `devinvite.go:58`), preserving the
  refuse-to-overwrite message and the 0700 parent-dir creation.
  Existing `TestWriteSecretFile` must stay green.
- F-06 `cmd/studio/provision.go` `upsertOperatorsFile` (callers:
  `provision`, `dev serve-init`): read via `ReadSecureFile`
  (missing file = empty doc, as today), write via tmp-file +
  rename in the target dir, and hold an advisory `flock`
  across the read-modify-write (mirror
  `deploy/lock_unix.go`, incl. the `lock_other.go` fallback
  pattern for non-unix builds).
- Tests: extend `cmd/studio/devserve_test.go` (F-05:
  pre-created symlink refuses with the link target
  byte-identical; pre-created file refuses; existing
  `TestWriteSecretFile` stays green); new
  `cmd/studio/provision_test.go` (F-06: symlink refuses,
  concurrent distinct-tenant upserts via barrier-synced
  goroutines both present afterwards, sequential
  replace/append preserved).
- F-05 acceptance: symlink + pre-existing targets refuse with
  zero bytes written anywhere; all four call sites covered by
  existing + new tests.
- F-06 acceptance: symlink attack leaves victim untouched;
  concurrent distinct-tenant upserts lose no entries across
  repeated runs; single-tenant replace/append unchanged.

### R6 — Validation, DB gate, and report

- Run per unit, then jointly: `go test` on affected packages
  (`secrets`, `server`, `cmd/studio`), `go vet`, `gofmt -l`,
  full `go build ./...`.
- Re-run the security grep audits: no `os.ReadFile`/`os.Stat`
  on secret paths outside `secrets/`; no secret values in
  flag definitions; no secret reads outside the audited
  helpers. Any new match fails the unit.
- Final diff audit: `git status` + `git diff --stat` proving
  only the listed files changed and unrelated working-tree
  modifications are byte-identical (spot-check with
  `git diff` on at least two unrelated dirty files). Never
  revert or alter unrelated user changes: any unexpected
  collateral modification stops the work and is reported,
  not repaired.
- DB gate (§9 items 1–2 + package suites): run only when an
  approved disposable Neon test environment is already
  available through the existing secure Taskfile workflow
  (`task dev:test` / `task dev:test-full`, owner terminal).
  Otherwise report honestly as the outstanding validation
  gate with the exact commands for the owner to run.
- Completion report per finding (fixed/blocked, files, tests,
  evidence), DB-gate status, remaining risks, final Git
  status. Then stop; no commit or publish.

## Validation Plan

- Per unit: focused `go test -run` on new + neighboring tests
  first (fast feedback), then the full affected package.
- Joint gates, in order: `go test ./secrets/ ./server/
  ./cmd/studio/ ./scripts/`; `go vet` on the same set;
  `gofmt -l` clean; `go build ./...`; `task cred:check`
  and `task w0:check` (shared-helper regressions).
- Security grep audits re-run green (secret reads, secret
  flags, symlink-unsafe writes); diff audit proves only
  listed files changed (7 source files + 6 test files
  expected: `secretload.go`, `secretload_test.go`,
  `configcred.go`, `configcred_test.go`, `configlist.go`,
  `configlist_test.go`, `login.go`, `handlers_connectors.go`,
  `server/authpaths_test.go`, `devserve.go`,
  `devserve_test.go`, `provision.go`, `provision_test.go`).
- DB gate: `task dev:test` (or `test-full`) on an approved
  disposable Neon branch, owner terminal, with §9 items 1–2
  explicitly PASS — else honestly outstanding.
- Highest-risk validation: **F-06 concurrency** (flock +
  atomic rename under parallel upserts) — mitigated by
  barrier-synced goroutine tests run with `-race -count`
  repetition, plus a strict no-sleep rule in test sync.

## Risks / Open Questions

- RISK: Dirty tree (130+ entries at plan time) hides
  collateral edits. Mitigation: file allowlist above;
  `git diff --stat` reviewed before reporting; unrelated
  hunks reverted on sight.
- RISK: `MaxBytesReader` error paths render oddly through
  existing `renderError`/400 handling. Mitigation: assert
  exact status codes in tests; keep messages generic.
- RISK: flock semantics on non-unix builds. Mitigation:
  mirror the `lock_other.go` fallback precedent; unit-test
  the unix path, compile-check the fallback.
- RISK: F-04 bound too tight for legitimate wizard bodies.
  Mitigation: 1 MiB login is ~1000× a real login form;
  connectors reuses the existing sibling bound; happy-path
  tests prove no regression.
- OPEN: None. All corrective directions are quoted from the
  review and verified against current code; no owner choice
  is outstanding.
- Non-goals: F-08–F-16, P3 cleanup, docs polish, rotation
  redesign, unrelated refactoring, any Tracker work.

If publish is later requested, units R1–R6 are separate
publication units in order; shared-file hunks go to the
earliest unit they serve.
