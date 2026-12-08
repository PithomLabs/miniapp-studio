# Scoped Adversarial Review — Credential Remediation F-01–F-07

Per `plans/prompt52.2.md`. Scope: the seven P2 findings only, their
regressions, the binary-overwrite incident, and the DB validation
boundary. F-08–F-16 and wider architecture explicitly out of scope.

Note on output path: prompt §8 names `plans/adv_review_prompt52.1.md`;
the user's direct instruction named `plans/adv_review_prompt52.2.md`.
The user's path wins; this file is that report.

Mode: independent, adversarial, read-only. No source, test, Taskfile,
or documentation file was modified for this review, and no binary was
built or overwritten (verification builds used explicit `/tmp/` output
paths throughout).

## 1. Baseline

- Repository: `/home/chaschel/Documents/go/miniapp-studio`, branch
  `main`, HEAD unchanged at
  `5e5f41585cfff9923ea45dbc80d2cef54979889e`.
- Read: `AGENTS_GUIDELINES.md`, `AGENTS_PROTOCOL.md`,
  `.agents/memory/miniapp-studio/` (untouched by remediation — all
  mtimes predate it), `plans/credential_cli_plan.md`,
  `plans/prompt52.1.md`, `plans/prompt52.1_plan.md`,
  `plans/adv_review_prompt52.md`.
- No completion-report file exists in `plans/` (only the prompt and
  the plan). Every validation claim below was therefore verified from
  code and executed tests directly, not from a report.
- Tracked tree: 50 files changed vs HEAD (46 at the original review).
  The delta is exactly the four remediation files —
  `cmd/studio/configlist.go`, `cmd/studio/configlist_test.go`,
  `cmd/studio/devserve.go`, `cmd/studio/devserve_test.go` — with hunks
  confined to the fixes (verified hunk-by-hunk).
- Untracked additions from remediation: `cmd/studio/opsfilelock_unix.go`,
  `cmd/studio/opsfilelock_other.go`, `cmd/studio/provision_test.go`.
  Untracked U1–U5 files edited in place (no git baseline; reviewed by
  current content): `secretload.go`, `secretload_test.go`,
  `configcred.go`, `configcred_test.go`, `authpaths_test.go`, plus
  further edits to tracked `provision.go`, `login.go`,
  `handlers_connectors.go`. All other untracked growth is non-remediation
  (`prompt52*.md`, my prior report, two unrelated plan drafts).
- `secrets/`, `broker/`, `Taskfile.cred.yml`,
  `docs/credential-rotation.md`, memory: untouched (mtimes predate
  remediation; tenant guard re-verified at `secrets/load.go:29`).

## 2. Per-finding verdicts (F-06 first, per review priority)

### F-06 — Operators-file upsert: FIXED

- **Files:** `cmd/studio/provision.go:140-184`,
  `cmd/studio/opsfilelock_unix.go:1-27`,
  `cmd/studio/opsfilelock_other.go:1-16`,
  `cmd/studio/provision_test.go:1-105`.
- **Original defect fixed:** yes. The read-modify-write now (1) acquires
  a blocking `LOCK_EX` flock on the `path + ".lock"` sidecar before any
  read, (2) reads via `secrets.ReadSecureFile` (O_NOFOLLOW, regular-file,
  owner-only, 1 MiB cap), (3) treats only `fs.ErrNotExist` as empty-doc
  (correct `errors.Is` through the wrapper — the old `os.IsNotExist`
  would have been wrong here), (4) preserves/replaces entries as before,
  (5) publishes via tmp-file + same-dir rename through the existing
  `writeFileNoClobber(path, raw, true)`, which creates the replacement
  0600, and (6) releases via `defer` immediately after acquisition,
  covering every success and failure path. Tmp files use `CreateTemp`
  (random, O_EXCL) with deferred removal.
- **Cross-process serialization (the priority question):** proven.
  The repo test (`TestUpsertOperatorsConcurrent`, barrier-synced,
  no sleeps, 8 goroutines, distinct tenants, all-present assertion)
  exercises the real flock path — each upsert performs its own open,
  and flock locks the open file description, so it serializes
  same-process openers too — but it is still single-process. I closed
  the gap with an independent `/tmp` probe replicating the exact
  primitive sequence across 8 separate processes with a widened race
  window: `counter=8 want=8` with the lock, and a no-lock control at
  `counter=1 want=8`, proving both serialization and probe sensitivity.
  Linux flock semantics do the rest: separate opens in separate
  processes are mutually exclusive under `LOCK_EX`, and a crashed
  holder releases on close.
- **Non-Unix fallback:** fails closed with an explicit error — stricter
  than the `deploy/lock_other.go` process-local-mutex precedent, and
  exactly what the review prompt requires. (In practice unreachable:
  `secrets/secure.go` already needs `syscall.O_NOFOLLOW`, so
  `GOOS=windows go vet` fails on pre-existing code before reaching the
  fallback; `GOOS=darwin` vets clean. See O3.)
- **Lock-path stability:** both writers (`provision`, `dev serve-init`)
  funnel through `upsertOperatorsFile`, so the sidecar convention is
  single-sourced. A hostile symlink pre-planted at the `.lock` path
  cannot desynchronize writers (one path resolves to one target for
  both); worst case is fail-closed. Readers need no lock: tmp+rename
  means they observe old-or-new, never partial.
- **Tests vs old code:** the symlink test fails pre-fix (old code
  followed the link and rewrote the victim); the sequential test pins
  append/replace/0600; the concurrent test fails pre-fix with near
  certainty under the barrier (lost updates) and passed `-race
  -count=3` here.
- **Observations (not findings):** read/audit errors are labeled
  `parse %s` (O2, misleading on 0644/symlink inputs); crash litter is
  a 0600 `.lock` sidecar plus 0600 tmp files holding hashes only (O4,
  acceptable); the helper duplicates rather than reuses `deploy.Lock`
  (O8, justified — different lock-path scheme).

### F-02 — Multi-source refusal: FIXED

- **Files:** `cmd/studio/secretload.go:39-50`,
  `cmd/studio/secretload_test.go:70-89`.
- **Original defect fixed:** yes. A `Provenance` error now returns
  immediately (line 44-45) instead of falling through to the flag read.
  Flag+env+`_FILE` triple and flag+`_FILE` pair both refuse naming
  multiple sources; no path returns flag bytes while a conflict exists.
- **Tests vs old code:** `TestLoadCLISecretTripleConflict` fails pre-fix
  (old guard skipped on `Provenance` error and returned flag bytes).
  `TestLoadCLISecretFlagFilePair` passes pre-fix too — it pins already
  correct behavior rather than proving the fix (my original finding
  imprecisely implied the pair was broken; only the triple was). Kept
  as characterization coverage; the triple test is the true regression
  test. See O1.

### F-03 — Doctor `_FILE` audit: FIXED

- **Files:** `cmd/studio/configcred.go:88-101`,
  `cmd/studio/configcred_test.go:112-185`.
- **Original defect fixed:** yes. `credFileSource` now matches the real
  `sources()` labels `"environment"` and `"dotenv"`, resolves the path
  through `Load` with the caller's options, and audits it with
  `CheckFileMode`. The resolved path — not the variable name — is
  checked; only `_FILE`-suffixed config vars reach the branch (a
  file-shaped secret remains structurally impossible per the registry
  audit test). Doctor stays metadata-only.
- **Five-var coverage:** confirmed — all five `_FILE` vars
  (`STUDIO_OPERATORS_FILE`, `MINIAPP_KEYS_FILE`,
  `MINIAPP_GRANTS_FILE`, `STUDIO_SPRITES_TOKEN_FILE`,
  `STUDIO_OPERATOR_TOKEN_FILE`) are asserted `ok` on 0600 targets and
  `failed` on 0644 targets; symlink and missing targets are covered on
  two representatives through the same shared `CheckFileMode` path.
- **Tests vs old code:** fail pre-fix (old code reported `ok via
  environment` for every loose target).
- **Observation:** the `"dotenv"` arm is currently unreachable —
  cred-doctor passes empty options and has no `--dotenv` flag — but both
  call sites are consistently empty, so resolution stays coherent (O6).

### F-01 — Audited validate-secrets read: FIXED

- **Files:** `cmd/studio/configlist.go:56-82`,
  `cmd/studio/configlist_test.go:77-108`.
- **Original defect fixed:** yes. Bare `os.ReadFile` + separate parse is
  gone (the `os` import is removed); the verb uses
  `secrets.LoadDotEnvFile` — audited open plus strict parse in one call.
  Symlink/mode/size protections apply; missing-secret detection and the
  names-only output shape are preserved; errors name paths and keys,
  never values.
- **Tests vs old code:** `TestConfigValidateSecretsRefusals` (0644
  refuses, symlink refuses with target byte-identical) fails pre-fix;
  pre-existing happy-path/missing/placeholder cases stay green.

### F-04 — Auth body bounds: FIXED

- **Files:** `server/login.go:44-52`,
  `server/handlers_connectors.go:57-62`,
  `server/authpaths_test.go:115-149`.
- **Original defect fixed:** yes. `http.MaxBytesReader` wraps `r.Body`
  before `ParseForm` in both handlers — 1 MiB for login (new
  `maxLoginBytes`), existing `maxFormBytes` (~1.06 MiB) for the wizard.
  `parseCustomForm` took a `w` parameter; both call sites and all three
  test call sites updated. No alternate parsing path reaches these
  routes. PostForm-only credential reads untouched; query rejection
  intact.
- **Boundedness:** enforced structurally — `ParseForm` reads through the
  capped reader, so excess fails during intake, not after buffering.
  Memory proportionality is not unit-assertable; status + unchanged
  happy paths are, and are.
- **Tests vs old code:** both oversize tests fail pre-fix — the login
  one panics (nil session store reached with a valid token), the wizard
  one parses successfully. The 2 MiB pads exceed both bounds.

### F-05 — Exclusive secret creation: FIXED

- **Files:** `cmd/studio/devserve.go:93-114`,
  `cmd/studio/devserve_test.go:151-189`.
- **Original defect fixed:** yes. Stat-then-write is replaced by
  `O_WRONLY|O_CREATE|O_EXCL, 0600` descriptor open plus
  write-through-descriptor. On Linux, `O_CREAT|O_EXCL` refuses all
  pre-existing directory entries including dangling symlinks (the old
  code's diversion case), without touching targets. Parent-dir 0700
  creation, the refuse-to-overwrite message, and all four call sites
  are preserved; pre-existing `TestWriteSecretFile` stays green.
- **Test qualification:** `TestWriteSecretFileSymlink` (symlink to an
  existing victim) passes pre-fix too — the old `Stat` also refused
  that shape. It pins safe behavior but does not discriminate; a
  dangling-symlink case would (old code created the target). The fix
  itself is verified by code inspection against documented `O_EXCL`
  semantics. See O1. Partial-write leaves a partial 0600 file
  (unchanged from before; operator deletes — O5).

### F-07 — Bootstrap allowlist: FIXED

- **Files:** `cmd/studio/secretload.go:27-37`,
  `cmd/studio/secretload_test.go:91-102`.
- **Original defect fixed:** yes. Only `TEST_DATABASE_URL` reaches the
  bootstrap path; every other unregistered name fails closed as an
  unknown variable. The echoed name is a key, never a value, consistent
  with registry error discipline. Existing bootstrap behavior
  (env-only, flag+env refusal, missing) unchanged.
- **Tests vs old code:** `TestLoadCLISecretUnknownName` uses a populated
  env var (`EVIL_UNREGISTERED=s3krit`), both with and without a flag
  file — fails pre-fix on both arms, satisfying the populated-variable
  requirement.

## 3. Cross-cutting regression checks

- **New secret reads/writes:** grep over the five remediated CLI files
  shows no `os.ReadFile`/`os.WriteFile` on secret paths. Remaining
  direct ops are the F-05 `O_EXCL` open (the fix) and marker-file
  read/write (non-secret JSON, pre-existing, out of scope).
- **Permissions:** replacements land 0600 (tmp chmod before rename;
  lock sidecar 0600; no chmod-weakening anywhere).
- **Locking:** single convention, single site, no nesting, no second
  writer bypassing it (both operators-file writers funnel through the
  locked helper).
- **Bounds:** no new unbounded intake; file reads carry explicit caps.
- **Untouched surfaces:** tenant scope, registry metadata, provenance
  semantics, broker behavior, rotation docs, Taskfiles, memory — all
  verified unchanged (mtimes predate remediation; guard spot-checked).
- **Platforms:** `GOOS=darwin go vet` clean (unix-tag path compiles);
  `GOOS=windows` fails only on pre-existing `secrets/secure.go`
  (`syscall.O_NOFOLLOW`), unrelated to remediation.
- **Production-path fidelity:** every new test drives the production
  function (no re-implemented helpers, no sleeps — barrier/WaitGroup
  sync throughout).

## 4. Special incident review — overwritten `studio` binary

- **Exact path:** `/home/chaschel/Documents/go/miniapp-studio/studio`
  (repo root). Untracked and NOT git-ignored (only `/miniapp-studio`
  is ignored) — it was part of the user's working tree.
- **Current state:** valid Linux executable for the intended
  architecture: ELF 64-bit x86-64, `GOOS=linux GOARCH=amd64`,
  `CGO_ENABLED=1`, go1.27.3, path
  `github.com/PithomLabs/miniapp-studio/cmd/studio`, mtime Dec 1
  18:25 (after the 18:21 remediation files). It executes: `./studio
  --help` reaches main dispatch (usage error, exit 0).
- **Rebuilt from current source?** UNVERIFIED, and unverifiable from
  the artifact: `GOFLAGS=-buildvcs=false` in this environment means no
  VCS revision is stamped, so the binary cannot be tied to a source
  state. Mtime/size/BuildID are consistent with a post-remediation
  rebuild but prove nothing about content.
- **Execution verification:** no completion-report file exists, so no
  reported verification claim could be checked; my own `--help` run
  above is the only execution evidence in this review.
- **Other artifacts:** `miniapp-studio` untouched (mtime Nov 29 22:09,
  git-ignored). No other binary or artifact overwritten — full-tree
  executable/newer-file sweep found nothing else; my verification
  builds all used explicit `/tmp/` outputs and `studio`'s mtime is
  unchanged by this review.
- **Consequence:** acknowledged, unrecoverable loss of the original
  `studio` bytes. The working tree is NOT byte-identical to its prior
  state, and no claim otherwise is made. The current binary is a
  functional Linux replacement of unverified provenance — usable, but
  the owner should treat it as untrusted until rebuilt deliberately.
- **Preventive rule:** endorsed — all future cross-compilation (and any
  `go build` of a main package in this repo) must use an explicit
  output path under `/tmp/` or another disposable location. Bare
  `go build ./...` in the repo root writes `studio` into the working
  tree and must be considered a destructive command here. This review
  followed the rule throughout.

## 5. Validation evidence (all re-run in this review)

- `gofmt -l` over `secrets/ server/ cmd/studio/ gateway/ scripts/
  deploy/`: clean.
- `go vet` over `secrets/ server/ cmd/studio/ gateway/ scripts/`:
  clean.
- `go test ./secrets/ ./gateway/`: ok.
- `go test ./cmd/studio/` (full suite): ok, including all new
  F-01/F-02/F-03/F-05/F-06/F-07 tests (each verified passing by name).
- `go test ./server/` (full suite): ok, including both F-04 oversize
  tests and all pre-existing auth/file tests.
- `go test ./scripts/`: ok.
- `task cred:check`, `task w0:check`: green (targets run `go test`
  only; no repo writes).
- F-06 race: `TestUpsertOperatorsConcurrent -race -count=3`: green.
- Safe build: `go build -o /tmp/f6verify/studio-check ./cmd/studio`:
  ok (no repo binary touched).
- Security greps: no secret-path `os.ReadFile`/`os.WriteFile`
  outside `secrets/`; no secret values in flag definitions; F-05/F-06
  writers confirmed `O_EXCL`/locked.
- Cross-process lock proof: independent `/tmp` probe, 8 processes,
  `counter=8 want=8`; no-lock control `counter=1 want=8`.
- **Skipped, not passing (outstanding gate):**
  `TestLoginIgnoresQueryToken`, `TestConnectorIgnoresQueryCredential`
  both SKIP (`live Neon proof pending`). A SKIP is not a PASS. Closure
  requires the owner-side approved disposable Neon workflow via the
  existing `task dev:test` or `task dev:test-full` targets — not run in
  this review, per boundaries. No manual CLI sequences are given.

## 6. Observations (not findings — no severity, no reopen)

- **O1 — Two tests pin rather than prove.** `TestLoadCLISecretFlagFilePair`
  and `TestWriteSecretFileSymlink` pass pre-fix as well as post-fix
  (pair refusal and symlink-to-existing refusal predate the fixes).
  The true regression proofs are the triple test (F-02) and code
  inspection against `O_EXCL` semantics (F-05). Suggested hardening:
  add a dangling-symlink case to the F-05 test, which old code fails.
- **O2 — Misleading `parse` label.** `upsertOperatorsFile` wraps
  read/audit failures (0644, symlink, oversize) as `parse %s`, sending
  operators hunting for JSON errors. Cosmetic; consider `read %s`.
- **O3 — Non-Unix fallback is unreachable.** Correct fail-closed design,
  but the module is already unix-only (`secrets/secure.go` breaks
  Windows builds pre-existing). No action needed.
- **O4 — Crash litter.** A killed upsert can leave a 0600 `.lock`
  sidecar or 0600 `.token-*` tmp holding hashes only. Acceptable.
- **O5 — F-05 partial write.** A failed `Write` leaves a partial 0600
  file; same as before, operator deletes. Acceptable.
- **O6 — F-03 dotenv arm dormant.** Unreachable until cred-doctor gains
  dotenv input; both call sites consistently empty today. No action.
- **O7 — No completion-report file.** Remediation claims were verified
  from code and executed tests only.
- **O8 — Lock helper duplicated, not reused.** `opsfilelock_*` mirrors
  `deploy/lock_*` with a different path scheme instead of sharing code.
  Justified (per-file sidecar vs per-workspace lock); note the two
  conventions for future maintainers.

## 7. Findings

No new findings. No P0/P1/P2/P3 is raised by this review: all seven
original P2 defects are verified fixed, no regression was introduced,
and the observations above are test-strength and cosmetic notes that do
not reopen any finding.

## 8. Final verdict

**APPROVED WITH CONDITIONS.**

- F-01: fixed. F-02: fixed. F-03: fixed. F-04: fixed. F-05: fixed.
  F-06: fixed, including genuine inter-process locking. F-07: fixed.
- The single condition is inherited, not caused by remediation: the
  owner-side database gate (`TestLoginIgnoresQueryToken` and
  `TestConnectorIgnoresQueryCredential` explicitly PASS via `task
  dev:test` / `task dev:test-full` on an approved disposable Neon
  branch). It stays open exactly as the original review left it.
- The binary incident is an acknowledged loss with an endorsed
  preventive rule; it does not affect the verdict on the seven fixes.

Evidence classification, as required:

- **Verified by code inspection:** all seven fixes' logic and wiring;
  lock acquisition/release on every path; both `parseCustomForm` call
  sites; dotenv-label coherence; fallback fail-closed behavior;
  cross-cutting scope confinement (diff hunk review); binary ELF,
  GOOS/GOARCH, ignore status, and execution.
- **Unit-tested (re-run here):** every new regression test plus the
  full `secrets`, `server`, `cmd/studio`, `gateway`, `scripts` suites;
  `task cred:check`; `task w0:check`.
- **Race-tested:** `TestUpsertOperatorsConcurrent -race -count=3`
  green; plus the independent two-process flock probe (8/8, control
  1/8).
- **Unverified (DB gate):** the two auth end-to-end twins, still SKIP;
  broader `RunDSN` package suites likewise.
- **Binary incident:** original `studio` bytes unrecoverable; current
  Linux binary executes but its source provenance is unverifiable.

Report complete. Repository preserved as found; no remediation started.
Awaiting owner instruction.
