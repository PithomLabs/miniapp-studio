# Adversarial Security and Architecture Review — Credential CLI U1–U5

Review of `plans/credential_cli_plan.md` implementation, per `plans/prompt52.md`.
Mode: independent, adversarial, read-only. No source changes were made for this review.

## 1. Executive verdict

**Verdict: APPROVED WITH CONDITIONS.**

The architecture is sound and the security direction of every unit is correct:
audited file reads are genuinely TOCTOU-safe, the tenant-scope refusal sits
inside `Registry.Load`, POST-body-only credential handling is real in both
login and connector paths, and the broker keeps its tenant-scoped,
linearizable-revocation design. I found no P0/P1 compromise, tenant-boundary
bypass, or authentication defeat.

Approval is conditional because (a) the database-backed server authentication
tests were skipped in this environment and remain the outstanding validation
gate, and (b) seven P2 findings need bounded remediation: an unaudited
secrets-file read the U1 migration missed, a multi-source-refusal bypass in
the shared resolver, a dead file-audit branch in cred-doctor, unbounded auth
request bodies, and two symlink/TOCTOU-unsafe secret writers. None is
structural; each has a small, testable fix.

## 2. Review scope and Git baseline

- Repository: `/home/chaschel/Documents/go/miniapp-studio`.
- HEAD: `5e5f41585cfff9923ea45dbc80d2cef54979889e` (`prompt47`), branch `main`.
- Working tree at review time: 46 tracked files modified, 113 untracked
  entries. The tree mixes the U1–U5 credential work with unrelated efforts
  (agentlaunch spool/confinement, control orchestrate/systemdlaunch, genbuild,
  geninput, W0 probes, many `plans/` drafts, two large untracked binaries
  `miniapp-studio` and `studio`). The credential-relevant delta was isolated
  by file path, not by commit, since U1–U5 is uncommitted.
- Baseline documents read: `AGENTS_GUIDELINES.md`, `AGENTS_PROTOCOL.md`
  (no `AGENTS.md` exists at root), `plans/credential_cli_plan.md`,
  `.agents/memory/miniapp-studio/credential-cli.md`,
  `.agents/memory/miniapp-studio/taskfile-first.md`.
- Implementation diff inspected for: `secrets/load.go`, `secrets/registry.go`,
  `secrets/secure.go`, `secrets/dotenv.go`, `server/server.go`,
  `server/login.go`, `server/handlers_connectors.go`, `server/config.go`,
  `cmd/studio/secretload.go` (new), `cmd/studio/configcred.go` (new),
  `cmd/studio/dev.go`, `cmd/studio/migrate.go`, `cmd/studio/provision.go`,
  `cmd/studio/devsmoke.go`, `cmd/studio/devsecrets.go`,
  `cmd/studio/appdeploy.go`, `cmd/studio/apppreflight.go`,
  `cmd/studio/config.go`, `cmd/studio/servecontrol.go`,
  `gateway/keys.go`, `gateway/protocol.go`, `broker/store.go`,
  `broker/kek.go`, `control/control.go`, `control/ops.go`,
  `control/client.go`, `preflight/preflight.go`, `dbenv/binding.go`,
  `tools/ingest.go`, `artifact/secrets.go`, `proxy/proxy.go`,
  `Taskfile.yml`, `Taskfile.cred.yml` (new), `Taskfile.dev.yml`,
  `scripts/cred/*` (new), `docs/credential-rotation.md` (new).
- No credentials were read or created. All test runs used fake values and
  `t.TempDir()` fixtures. `TEST_DATABASE_URL` was unset, so DB-backed tests
  skipped by design (see §9).

## 3. U1–U5 assessment

### U1 — Secure file reader unification: mostly complete, one miss (F-01)

Verified migrated to `secrets.ReadSecureFile` (all read from the audited
descriptor, never re-open): server `loadTokenFile` (`server/server.go:205`),
`loadFrameworkPolicy` keys+grants (`server/server.go:287`), CLI
`loadStrictToken` (`cmd/studio/appdeploy.go:120`), gateway `LoadKeys`
(`gateway/keys.go:23`), dotenv validate/plan via `LoadDotEnvFile`
(`cmd/studio/devsecrets.go:26,78`), preflight connector lister
(`cmd/studio/apppreflight.go:39`), dev-test DSN (`cmd/studio/dev.go:828`).
The reader itself is strong: `O_NOFOLLOW`, regular-file check, owner-only
mode on the open fd, size cap, deterministic TOCTOU test
(`secrets/secure_test.go:46`) plus a 300-iteration swap loop
(`secrets/secure_test.go:92`).

Miss: `studio config validate-secrets` still reads the candidate secrets
file with bare `os.ReadFile` (`cmd/studio/configlist.go:67`) — no symlink,
mode, or opener-level bound checks. The "no remaining direct reads of secret
paths" audit claim is therefore false. See F-01.

Deliberate non-migrations correctly left alone: gateway binaries, dev-serve
marker JSON, Neon branch bindings (identities, not secrets), dispatch-asset
comparisons. `server/config.go` `mustFile` audits then stores paths, but the
consuming reads re-audit on open, so the early check is fail-fast only —
no TOCTOU.

### U2 — Shared `loadCLISecret` resolution: correct shape, bypassable (F-02, F-07)

The three production callers (`devDSN`, `migrate`, `provision`) all route
through `loadCLISecret` with constant names, and the old silent
flag-wins-over-env override is gone for the flag+env pair. Flags name files;
`readSecretFlagFile` reads via the audited opener.

Two defects: (1) when flag + env + `_FILE` are all set, the
`err == nil &&` guard (`cmd/studio/secretload.go:36`) skips the conflict
refusal and silently returns the flag file — a multi-source-refusal bypass
(F-02). (2) Any unregistered name falls into the env-only bootstrap path
(`cmd/studio/secretload.go:27-32`), voiding unknown-variable refusal for
future callers; only `TEST_DATABASE_URL` is intended (F-07). The helper also
cannot honor dotenv at all (no `DotEnv` parameter despite the comment
claiming dotenv support), and `TEST_DATABASE_URL_FILE` is silently ignored
(zero references repo-wide) — availability traps (F-08).

`dev sprite-smoke` now resolves its token-file path through `Registry.Load`
with `FlagSet` (config-class, so allowed) — correct.

### U3 — Credential doctor and Taskfile operations: good core, dead audit (F-03)

`config cred-doctor` resolves metadata only via `Provenance`, never values;
broker row reports booleans via `CredentialState` (no KEK, no ciphertext
leaves the DB). `Taskfile.cred.yml` is root-included, thin, with 0/1/2/3/4
exit-code discipline; `doctor.sh` gates on
missing/conflict/failed/unknown and writes enveloped, redact-checked
evidence. `issue`/`rotate` refuse overwrite/missing-target respectively and
emit fingerprints only.

Defect: the `_FILE`-config-target mode audit never runs — `credFileSource`
compares `prov == "env"` but `sources()` returns `"environment"`
(`cmd/studio/configcred.go:92` vs `secrets/load.go:99`), so `_FILE` config
vars (operators/keys/grants/token paths) report `ok` without any file audit
(F-03). No test covers this branch.

### U4 — POST-body-only authentication: real fix, unbounded bodies (F-04)

`server/login.go:50` and `server/handlers_connectors.go:69-70` now read
credentials from `r.PostForm` only; the diff is exactly the two-line change
plus tests. Route inventory (`server/routes.go:17-66`) shows no other
credential-taking endpoint: logout takes no credential, gateway callback
authenticates by HMAC envelope (bounded by `MaxBytesReader`), session auth
is cookie-only. No query/header credential handling exists anywhere; error
logging records `r.URL.Path` without the query string
(`server/errors.go:17`).

Defect: both auth handlers call raw `r.ParseForm()` with no `MaxBytesReader`
bound, unlike every other form handler (`parseFormBounded`) and the gateway
callback — an unauthenticated remote party can OOM the server via `/login`
(F-04). The DB-backed end-to-end query-rejection tests skip offline and are
the outstanding gate (§9); the DB-free tests are mutation-sensitive and pass.

### U5 — Rotation inventory and documentation: honest, two imprecisions (F-13)

`docs/credential-rotation.md` matches reality: `store.RotateAppRole` exists,
broker re-enroll/revoke/leases verbs exist, `token-issue`/`token-rotate`
semantics match, and the two genuine gaps (owner-DSN automation, HMAC-root
rotation) are named as gaps, not capabilities. Static entries are correctly
classified. Imprecisions: broker re-enroll "revokes prior" (it actually
clears `revoked_at` and supersedes by version bump), and "ad-hoc env reads
are banned by audit" (no grep-audit test exists, and F-01 violates it).

## 4. Findings ranked by severity

No P0 or P1 findings. Seven P2, nine P3. Each finding carries the nine
required fields, compressed to bullets.

### F-01 (P2) — `config validate-secrets` reads secrets via unaudited `os.ReadFile`

- **File/line:** `cmd/studio/configlist.go:67`.
- **Violated invariant:** U1/D3 — every secret-file read delegates to
  `secrets.ReadSecureFile` (symlink-safe, owner-only, bounded).
- **Failure scenario:** an owner validates a world-readable or symlinked
  candidate file and gets `secrets file valid`, while production
  (`serve-control`, `server.Load`) refuses the same file — a false-valid
  verdict causing deploy-time outage or normalizing 0644 secret files.
  A symlinked path is silently followed.
- **Root cause:** the U1 migration missed this reader; the grep audit was
  not run or not enforced by test.
- **Impact/paths:** owner-terminal only; all four registry secrets
  validated through this verb.
- **Evidence:** `raw, err := os.ReadFile(path)` on a secrets-bearing path;
  contrast `servecontrol.go:169` reading the same file shape via
  `ReadSecureFile`. Size is still bounded downstream by `ParseDotEnv`
  (64 KiB), so symlink + mode are the gap, not bounds.
- **Corrective direction:** replace with
  `secrets.LoadDotEnvFile(path, reg)` and drop the separate parse call.
- **Regression test:** 0644 file, symlinked file, valid 0600 file table
  asserting refuse/refuse/accept — mirroring
  `server/secretfile_read_test.go:21`.

### F-02 (P2) — Flag + env + `_FILE` triple silently resolves to the flag value

- **File/line:** `cmd/studio/secretload.go:34-40`, guard at line 36.
- **Violated invariant:** D1 multi-source refusal — the same key from more
  than one source must fail closed, never silently resolve.
- **Failure scenario:** `STUDIO_OWNER_DATABASE_URL=x` (stale) +
  `STUDIO_OWNER_DATABASE_URL_FILE=y` + `migrate --dsn-file z` returns z's
  contents with no error, masking the env/`_FILE` conflict the operator
  needs to see. The pre-U2 silent-override class survives in this corner.
- **Root cause:** `if prov, err := reg.Provenance(...); err == nil && prov
  != ""` — when `Provenance` reports the env+`_FILE` conflict as an error,
  the guard is false and execution falls through to the flag read.
- **Impact/paths:** `migrate`, `provision` (registered secrets). The
  bootstrap path is unaffected (it checks its two sources directly).
- **Evidence:** static path analysis; existing tests cover flag+env but no
  test sets flag+env+`_FILE` together (`cmd/studio/secretload_test.go:28`).
- **Corrective direction:** return the `Provenance` error when non-nil
  instead of falling through.
- **Regression test:** flag+env+`_FILE` triple must error containing
  `multiple sources`; flag+`_FILE` pair likewise.

### F-03 (P2) — Cred-doctor `_FILE`-target audit is dead code

- **File/line:** `cmd/studio/configcred.go:88-98` (line 92) vs
  `secrets/load.go:93-110` (line 99).
- **Violated invariant:** doctor verifies file-resolved state, not just
  presence; `_FILE` config targets get mode-audited.
- **Failure scenario:** `STUDIO_OPERATORS_FILE=/etc/x/ops.json` (0644, or
  a symlink, or dangling) via env reports `ok via environment` with no
  audit of the target — "ready when only the path is present". Same for
  keys/grants/sprites-token/operator-token paths.
- **Root cause:** string mismatch — `sources()` emits `"environment"`,
  `credFileSource` tests `prov == "env"`, so the branch never fires.
- **Impact/paths:** `config cred-doctor` text+JSON rows and the
  `task cred:doctor` gate for all five `_FILE` config vars. The server
  still refuses bad files at boot, so this is preflight blindness, not a
  production bypass.
- **Evidence:** `TestConfigCredDoctorFileStates` covers only `NAME_FILE`
  companions, never a `_FILE` config var; no test sets
  `STUDIO_OPERATORS_FILE` to a loose file.
- **Corrective direction:** match `"environment"` (and `"dotenv"` for
  dotenv-provided paths), audit the `Load`-returned path with
  `CheckFileMode`.
- **Regression test:** `_FILE` config var via env pointing at 0644 and
  symlinked targets must yield `failed`; 0600 target yields `ok`.

### F-04 (P2) — Auth endpoints parse unbounded request bodies

- **File/line:** `server/login.go:45`, `server/handlers_connectors.go:58`.
- **Violated invariant:** AGENTS_GUIDELINES 4.2 — bound request body size;
  the codebase's own `parseFormBounded` precedent
  (`server/handlers_apps.go:18`) and gateway callback bound
  (`server/gateway_callback.go:27`).
- **Attack scenario:** unauthenticated remote POST to `/login` with a
  multi-gigabyte urlencoded body — Go's `ParseForm` reads the whole body
  for non-multipart forms — buffers toward OOM; supervisor restarts,
  attack repeats: control-plane outage. Authenticated variant against
  `/connectors/custom/*`.
- **Root cause:** U4 changed the credential source but not the parser;
  the two auth handlers predate the bounded-parse helper.
- **Impact/paths:** availability of the multi-tenant control plane; no
  credential confidentiality impact.
- **Evidence:** `r.ParseForm()` with no preceding `MaxBytesReader`, vs
  every sibling handler using `parseFormBounded`.
- **Corrective direction:** route both through a small bound (e.g. 1 MiB
  login, existing `maxFormBytes` connectors) via `http.MaxBytesReader`
  before `ParseForm`.
- **Regression test:** oversized-body POST must fail fast without
  proportional memory growth; happy-path tests unchanged.

### F-05 (P2) — `dev serve-init` secret writer is stat-then-write without O_EXCL

- **File/line:** `cmd/studio/devserve.go:94-102`.
- **Violated invariant:** AGENTS_GUIDELINES 4.1 — `O_EXCL` for creation
  that must never overwrite; never follow symlinks for secret writes.
- **Failure scenario:** a same-UID process (agent sharing the owner UID
  per Amendment B) plants a symlink at the target path between the
  `os.Stat` and `os.WriteFile`, diverting generated app passwords, login
  tokens, or keys/grants content to an attacker-chosen path or clobbering
  a victim file with random hex.
- **Root cause:** `os.Stat`-then-`os.WriteFile` instead of the `O_EXCL`
  pattern already used by `broker-init-kek` (`cmd/studio/devbroker.go:41`)
  and `reserveTokenFile` (`cmd/studio/devinvite.go:58`).
- **Impact/paths:** `dev serve-init` generated files. Same-UID threat
  model bounds confidentiality impact; integrity is the live edge.
- **Evidence:** static; sibling writers in the same CLI prove the intended
  pattern.
- **Corrective direction:** open with `O_WRONLY|O_CREATE|O_EXCL, 0600` and
  write through the descriptor.
- **Regression test:** pre-created symlink at target must refuse without
  touching the link target; pre-created file must refuse.

### F-06 (P2) — Operators-file upsert follows symlinks and has no locking

- **File/line:** `cmd/studio/provision.go:141-173` (`os.ReadFile` at 145,
  `os.WriteFile` at 167).
- **Violated invariant:** secret-adjacent files never follow untrusted
  paths; concurrent writers must not lose entries.
- **Failure scenarios:** (1) symlinked operators path → provision reads a
  victim file (DoS) or truncates a victim file with JSON (clobber).
  (2) Two concurrent provisions for different tenants interleave
  read-modify-write → one tenant entry silently dropped → operator
  lockout and framework-credential unbinding.
- **Root cause:** plain `os.ReadFile`/`os.WriteFile`; no `O_NOFOLLOW`
  audit, no file lock, no atomic rename.
- **Impact/paths:** `provision`, `dev serve-init`. Contents are hashes +
  credential names (not plaintext), bounding confidentiality; integrity is
  the live edge.
- **Evidence:** static; contrast `writeFileNoClobber`
  (`cmd/studio/config.go:108`) which does tmp+link/rename correctly.
- **Corrective direction:** read via `ReadSecureFile`, write via tmp-file
  + rename, take an `flock` around the read-modify-write.
- **Regression test:** symlink target untouched + refusal; concurrent
  upserts for distinct tenants both present afterwards.

### F-07 (P2, latent) — `loadCLISecret` accepts ANY unregistered name via bootstrap

- **File/line:** `cmd/studio/secretload.go:27-32`.
- **Violated invariant:** U2 — unregistered variables are refused; only
  `TEST_DATABASE_URL` is excepted, per the helper's own comment.
- **Failure scenario (latent):** a future caller passing a user-influenced
  name turns any process env var into an accepted "secret", bypassing
  registry policy. No such caller exists today — all three callers pass
  constants (verified by search).
- **Root cause:** else-branch falls through to `loadBootstrapSecret` for
  every lookup miss instead of allowlisting `TEST_DATABASE_URL`.
- **Impact/paths:** none live today; footgun for the next verb.
- **Evidence:** `if _, ok := reg.Lookup(name); ok { registered } return
  bootstrap` — no name check.
- **Corrective direction:** return an unknown-variable error for any
  bootstrap name other than `TEST_DATABASE_URL`.
- **Regression test:** `loadCLISecret(reg, "EVIL_UNREGISTERED", ...)` with
  the env var set must error.

### F-08 (P3) — `TEST_DATABASE_URL_FILE` ignored; dotenv unsupported on DSN verbs

- **File/line:** `cmd/studio/secretload.go:51-63`; zero repo references to
  `TEST_DATABASE_URL_FILE` (verified by search).
- **Violated invariant:** U2 "flag-file → env → `_FILE` → dotenv" uniform
  precedence; memory comment claiming dotenv support in the helper.
- **Failure scenario:** operator sets `TEST_DATABASE_URL_FILE` (consistent
  with every registered var) and gets `set TEST_DATABASE_URL or
  --dsn-file` — silent non-support; same for dotenv-based DSN supply on
  `dev`/`migrate` verbs.
- **Root cause:** bootstrap path checks env + flag only; helper signature
  has no `DotEnv` parameter.
- **Impact/paths:** availability/confusion on all `devDSN` consumers.
- **Evidence:** grep for `TEST_DATABASE_URL_FILE` returns nothing.
- **Corrective direction:** honor `_FILE` via `ReadSecureFile` in the
  bootstrap path (with triple-source refusal); either thread dotenv
  through or correct the comment.
- **Regression test:** `_FILE`-only bootstrap resolves; env+`_FILE`
  refuses.

### F-09 (P3) — `dev test` file-DSN silently overrides env DSN

- **File/line:** `cmd/studio/dev.go:828-852`.
- **Violated invariant:** multi-source refusal on DSN resolution.
- **Failure scenario:** `--dsn-file` plus ambient `TEST_DATABASE_URL` →
  file wins silently in the child env (appended later), no refusal.
- **Root cause:** bespoke DSN read bypassing `loadCLISecret`/conflict
  check. Owner-terminal test runner; low blast radius.
- **Impact/paths:** `task dev:test` / `dev:test-full` child env.
- **Evidence:** `cmd.Env = append(os.Environ(), "TEST_DATABASE_URL="+dsn,
  ...)` with no prior-env check.
- **Corrective direction:** refuse when both are set, or resolve via the
  shared helper.
- **Regression test:** both-set invocation errors mentioning multiple
  sources.

### F-10 (P3) — Provenance/Load tenant-scope divergence pinned by test

- **File/line:** `secrets/load.go:65-88` (no scope check) vs `:29-31`
  (refusal); pinned by `secrets/secrets_test.go:261-276`.
- **Violated invariant:** `load.go:67-68` comment — "doctor and diagnostics
  share Load's semantics".
- **Failure scenario (future):** first tenant-scoped entry lands; doctor
  reports `ok via environment` for a value `Load` refuses — presence
  misreported as usable. No tenant entries exist today, so no live gap.
- **Root cause:** deliberate carve-out, but the comment overclaims.
- **Impact/paths:** future tenant entries; doctor rows.
- **Evidence:** test asserts `Provenance == "environment"` where `Load`
  errors.
- **Corrective direction:** either refuse tenant scope in `Provenance`
  (matching `Load`) or narrow the comment and make doctor render
  tenant-via-env as a distinct `broker-required` state.
- **Regression test:** tenant var via env yields the chosen state, not
  bare `ok`.

### F-11 (P3) — Secret-as-path echoes in errors

- **File/line:** `secrets/secure.go:26` (`open %q`), via
  `cmd/studio/secretload.go:66-68` and all `_FILE` handling.
- **Violated invariant:** errors name keys, never values.
- **Failure scenario:** operator mistakes `--dsn-file` for a value flag
  (`--dsn-file 'postgres://u:pw@h/db'`) → the full DSN prints in the
  error to terminal/transcripts. Same if a `_FILE` var holds a value.
- **Root cause:** path-in-error design assumes paths are never secrets.
- **Impact/paths:** terminal output on operator misuse; not persisted to
  evidence by current Taskfiles.
- **Evidence:** static; no redaction on the open-error path.
- **Corrective direction:** on open failure, emit a shape-based message
  (or `RedactDSNText` over the path) when the path is not an existing
  file.
- **Regression test:** value-shaped flag input errors without echoing the
  password span.

### F-12 (P3) — Dotenv values untrimmed while env/file values trimmed

- **File/line:** `secrets/load.go:59` (raw `dotVal`) vs `:36-37,57`
  (`TrimSpace`); `secrets/dotenv.go:62`.
- **Violated invariant:** one credential resolves identically regardless
  of source.
- **Failure scenario:** trailing-space value works via env/`_FILE` but
  fails via dotenv (or vice versa for leading space) — source-dependent
  auth mismatch confusion.
- **Root cause:** `ParseDotEnv` preserves padding (pinned by test);
  `Load` trims only two of three sources.
- **Impact/paths:** any dotenv-supplied secret (llm/sprite/serve paths).
- **Evidence:** `TestParseDotEnvStrictSubset` expects `" s3cret value"`.
- **Corrective direction:** trim at `Load` return for dotenv (document),
  or reject padded values at parse.
- **Regression test:** padded dotenv value resolves equal to trimmed
  env value.

### F-13 (P3) — Rotation-doc imprecisions

- **File/line:** `docs/credential-rotation.md:28,43-44`.
- **Violated invariant:** docs describe actual behavior (AGENTS_GUIDELINES
  §9).
- **Issues:** (1) broker re-enroll "revokes prior" — code clears
  `revoked_at` and supersedes by version bump (`broker/store.go:109-116`);
  a revoked-compromised credential silently un-revokes on re-enroll.
  (2) "ad-hoc env reads are banned by audit" — no grep-audit test exists;
  F-01 and `devserve`'s bespoke `readSecret` violate the letter.
- **Root cause:** prose written ahead of enforcement.
- **Impact/paths:** operator mental model; re-enroll-after-compromise
  footgun is the sharper half.
- **Evidence:** `ON CONFLICT ... revoked_at = NULL, version + 1`;
  `audit_test.go` checks classification only.
- **Corrective direction:** reword to "supersedes prior generation
  (clears revocation — re-enroll only after confirming compromise
  scope)"; add the grep-audit test or soften the ban claim.
- **Regression test:** classification test asserting no `os.ReadFile` on
  secret shapes outside `secrets/` (allowlist-based).

### F-14 (P3) — `issue.sh` comment claims a redact-check that does not exist

- **File/line:** `scripts/cred/issue.sh:3-5` (and `rotate.sh` symlink).
- **Violated invariant:** scripts do what their headers claim.
- **Issue:** header says "this script additionally redact-checks the
  transcript" but no `w0_redact_check` call exists. No leak results —
  the transcript (which holds the full registration hash by design) is
  never persisted; only the fingerprint enters evidence.
- **Root cause:** aspirational comment.
- **Impact/paths:** reviewer trust only.
- **Evidence:** full 49-line script contains no `w0_redact_check`.
- **Corrective direction:** delete the claim or add the check on `$RES`.
- **Regression test:** existing stub E2E already pins evidence shape;
  extend with a secret-present stub asserting refusal if the check is
  added.

### F-15 (P3, future) — `FlySecrets()` will sweep future tenant secrets into env

- **File/line:** `secrets/registry.go:120-129`.
- **Violated invariant:** tenant-scoped values must arrive brokered, never
  ambient (registry rule, `load.go:27-31`).
- **Failure scenario (future):** first tenant-scoped secret added →
  automatically required in `serve-control`'s ambient secrets file and
  Fly env (`servecontrol.go:177`), contradicting the broker direction.
- **Root cause:** rule is sensitivity-only, scope-blind.
- **Impact/paths:** none today (zero tenant entries).
- **Evidence:** loop filters on `SensitivitySecret` alone.
- **Corrective direction:** filter to `ScopeDeployment`, or assert-fail
  when a tenant secret exists until the broker path is wired.
- **Regression test:** registry with a tenant secret → `FlySecrets`
  excludes it (or constructor test pins the intended rule).

### F-16 (P3) — Gateway `LoadKeys` 16 KiB whole-file cap is a fleet ceiling

- **File/line:** `gateway/keys.go:24` (`MaxValueBytes` for a multi-key
  fleet file).
- **Violated invariant:** bounds fit the data shape (single-value bound
  reused for a fleet document).
- **Failure scenario:** fleet growth past 16 KiB of keys JSON → gateway
  refuses all keys (fail-closed outage, loud not silent).
- **Root cause:** bound reuse for convenience.
- **Impact/paths:** gateway key loading at fleet scale; fine today.
- **Evidence:** `ReadSecureFile(path, secrets.MaxValueBytes)` on a JSON
  map of many builds.
- **Corrective direction:** dedicated `MaxKeysFileBytes` (e.g. 1 MiB,
  matching operators-file scale).
- **Regression test:** 100-key file loads; oversize still refuses.

## 5. Tenant-isolation and credential-flow assessment

Tenant isolation holds, structurally and (for the parts that exist)
verifiably. The layers, innermost first:

1. **Registry refusal is inside `Load`, not callers** (`secrets/load.go:29-31`,
   tested at `secrets/secrets_test.go:261`). Every `Registry.Load` caller
   inherits it. No caller can resolve a tenant-scoped var through the
   environment loader, including `MaterializeForChildren`, preflight, and
   `dev doctor`.
2. **Zero tenant entries exist.** `StudioRegistry` holds 14
   deployment-scoped entries; `audit_test.go:43-56` pins the exact secret
   set. Cross-tenant resolution through the registry is impossible today
   for lack of tenant values, and refused by construction tomorrow.
3. **Broker is tenant-keyed end to end.** `Enroll/Mint/Consume/Revoke/
   CredentialState/Leases` all take explicit tenant and run inside
   `store.InTenantTx` (`broker/store.go`). Mint re-checks credential
   generation under row lock after exchange; revoke serializes against it
   (linearizable). No broker path consults ambient env.
4. **No broker fallback bypasses registry scope.** The registry never
   falls back to the broker (it refuses tenant scope outright), and the
   broker never falls back to env. The two systems are disjoint by
   construction; the seam (server resolving a tenant secret via broker)
   does not exist yet because no tenant secrets exist.
5. **Server tenant context is server-derived.** HTTP tenant comes only
   from the session cookie (`server/middleware.go:32-53`); gateway
   callback tenant comes from the HMAC-signed envelope
   (`gateway/protocol.go:78-81` signs `workspace_id`) **and** must pass
   the tenant-scoped build lookup
   (`tools/ingest.go:123`, `WHERE id = $1 AND tenant_id = $2`) plus the
   per-tenant framework-credential check (`server/gateway_callback.go:50`).
   A compromised builder key can forge `workspace_id` bytes but cannot
   make another tenant's build row appear. Background workers
   (`provisionAsync`, `cancelAllBuilds`) inherit tenant from the
   authenticated request or DB rows, never from user input.
6. **Control plane `Owner` is agent-supplied but credential-free.**
   `GenerateDispatchPayload.Owner` flows into prompts, provenance, and
   launch jobs, never into secret selection: the launcher allowlist
   forbids secrets, and `mapSecrets` holds only deployment secrets.
   No tenant-keyed credential store is reachable from this field.

Cross-cutting scenarios 1, 11, 14 (tenant confusion, broker scope escape,
worker bypass): no plausible code path found; each tenant input is either
maintainer-level already (dev `--tenant` flags, where the DSN itself grants
full row access) or verified server-side. Scenario 12 (doctor false-ready):
partly realized via F-03 for `_FILE` config targets; the broker row itself
is honest (enrolled/revoked booleans only). Scenario 7 (secret in
error/evidence): realized only in the misuse corner F-11; all designed
outputs (doctor, readiness, receipts, redaction helpers) are value-free.

## 6. `TEST_DATABASE_URL` and `FlySecrets()` assessment

- `TEST_DATABASE_URL` is unregistered (absent from `StudioRegistry`,
  registry size pinned at 14, `FlySecrets` pinned to the four production
  secrets). It resolves only through the bootstrap path (`devDSN` →
  `loadCLISecret`), env or `--dsn-file`, never `_FILE`/dotenv (F-08).
- `FlySecrets()` is structural over the registry map
  (`secrets/registry.go:120-129`): only registered secrets, nothing else.
  No code path injects unregistered names — verified by inspection of all
  four call sites (`servecontrol.go:177`, `configlist.go:77`, tests).
- `serve-control` requires completeness over exactly this set and refuses
  to boot otherwise — the invariant the test var must not pollute holds.
  Scenario 9 (test DSN enters deployed secrets): no path found.
- The exception is correctly scoped but under-documented in code: the
  bootstrap branch accepts any name (F-07) rather than the one intended
  exception. Do not register the test var (agreed — registration would
  force it into `serve-control` completeness and Fly env).
- Future trap F-15 noted: scope-blind `FlySecrets()` vs broker direction.

## 7. Authentication and query-credential assessment

- **Login** (`server/login.go:44-93`): POST-only route, `PostForm`-only
  token read, SHA-256 + full-list constant-time compare, identical 401
  page for unknown tenant vs bad token vs unprovisioned operator, session
  cookie `HttpOnly+Secure+Lax`. No query/header/cookie credential intake.
- **Connector wizard** (`server/handlers_connectors.go:57-85`):
  `PostForm`-only credential + refresh reads; memory-only handling (no
  log/persist/render); attestation carries IDs only. `opkey` still reads
  `r.Form` (query allowed) — acceptable, it is idempotency not
  authentication, and CSRF rides the Origin check.
- **Route inventory:** no legacy/compat/auth-alt handlers take
  credentials. Session middleware is cookie-only; gateway callback is
  HMAC-envelope-only with a 1 MiB bound; `safeNext` confines redirects
  to same-origin paths (query-bearing `next` can persist
  attacker-supplied query strings through the login redirect, but the
  server never generates credential-bearing URLs and never reads
  credentials from `next` — hardening note, not a finding).
- **Logging:** `renderError` logs method+path only, never query
  (`server/errors.go:17`); no `RequestURI`/query logging found
  repo-wide. Reverse-proxy logs can only capture attacker-supplied
  query strings the attacker already knows.
- **Body bounds:** missing on both auth handlers (F-04). Content types:
  `ParseForm` accepts multipart in addition to urlencoded — tolerated
  (parsed then ignored beyond the token field), not a finding.
- **Tests:** DB-free tests are genuinely mutation-sensitive —
  reverting to `r.Form` panics `TestLoginPostFormOnly` (nil session
  store use) and flips `TestParseCustomFormPostFormOnly` to parse
  success. Not executed as a mutation (read-only review), but the code
  path analysis is conclusive. DB-backed end-to-end twins skip offline
  (§9). Scenario 8 (query credential via untested route): no such route
  found.

## 8. Test-quality and validation evidence

**Ran in this environment (fake fixtures only, all green):**

- `gofmt -l` over touched packages: clean.
- `go vet ./secrets/ ./gateway/`: clean.
- `go test ./secrets/ -count=1`: ok (precedence, refusal, tenant-scope,
  dotenv strictness, TOCTOU, provenance-match).
- `go test ./gateway/ -run 'TestFileKeys|TestLoadKeys|TestReloadingKeys|
  TestDeriveKey'`: 5/5 pass.
- `go test ./cmd/studio/ -run 'TestLoadCLISecret|TestConfigCredDoctor'`:
  12/12 pass.
- `go test ./server/ -run 'TestLoginPostFormOnly|
  TestParseCustomFormPostFormOnly|TestLoadTokenFile|TestLoadFramework'`:
  5/5 pass.
- `go test ./scripts/ -run 'TestCred'`: 5/5 pass (syntax, no-trace,
  executable, stub E2E incl. missing-`CRED_OUT` exit 2).
- `go build ./...`: clean.

**Proven skipped (outstanding gate, not passing):**

- `go test ./server/ -run 'TestLoginIgnoresQueryToken|
  TestConnectorIgnoresQueryCredential'`: both
  `SKIP: live Neon proof pending: dbenv: Neon branch metadata unset`.
- `go test ./broker/`: ok offline (unit-level; DB-backed broker tests
  skip the same way where they need `RunDSN`).

**Test-quality judgment:** the new tests assert invariants, not just
behavior — refusal tables, symlink/0644/oversize/empty matrices, conflict
cases, never-prints-values assertions, stub-E2E with exit codes. Gaps that
matter: no flag+env+`_FILE` triple test (F-02), no `_FILE`-config-var
doctor test (F-03), no unknown-name bootstrap test (F-07), no oversize-body
auth test (F-04), no validate-secrets refusal test (F-01), no
concurrency test for operators upsert (F-06). The `Provenance` tenant test
pins a divergence rather than the invariant (F-10). Pre-existing suites
for broker linearizability, gateway protocol, and redaction were not
re-run beyond the packages above; nothing in the diff touches their
logic.

## 9. Database-backed tests still requiring an approved Neon test environment

The following are **unverified in this review** — skipped, never passing:

1. `server.TestLoginIgnoresQueryToken` — end-to-end query-token rejection
   through a live login + session store.
2. `server.TestConnectorIgnoresQueryCredential` — end-to-end
   query-credential rejection through the wizard POST path.
3. The full `server` package suite behind `testdb.RunDSN` (session,
   conversation, build, deploy, sender, console flows) — regression
   coverage for the files U4 touched.
4. `broker`/`store` DB-backed suites — revocation linearizability,
   generation re-check, `InTenantTx` scoping under a real PG.
5. `testdb` singleton/provisioning tests that need a bound branch.

**How to close the gap (Taskfile-first, owner terminal only):** bind once
via `task dev:bind`, then run `task dev:test` (DB-touching packages
serially) or `task dev:test-full` (complete suite); both consume the
binding + 0600 DSN files by path and never print credentials. Evidence
closing the gate: the `dev test` transcript showing items 1–2 PASS (not
SKIP) on a disposable Neon branch with verified TLS, plus a green
package summary. Per review boundaries, no Neon or Fly mutations were
made or are proposed here beyond the owner running those existing
targets; no manual CLI sequences are given.

## 10. Required remediation, ordered by dependency

1. F-02 (resolver refusal) + F-07 (bootstrap allowlist) — one small edit
   to `cmd/studio/secretload.go` plus triple/unknown-name tests. No
   dependencies; unblocks truthful U2 claims.
2. F-03 (doctor `_FILE` audit string) — one-line fix plus file-state
   tests. Independent; restores `cred:doctor` meaning.
3. F-01 (validate-secrets via `LoadDotEnvFile`) — two-line fix plus
   refusal table. Independent; closes the U1 gap.
4. F-04 (auth body bounds) — wrap the two handlers; add oversize tests.
   Independent; needs the §9 live run to confirm no behavior change.
5. F-05 (O_EXCL writer) + F-06 (upsert hardening) — small rewrites with
   symlink/concurrency tests. Independent of 1–4.
6. F-08 through F-16 (P3s) — doc corrections, `_FILE`/dotenv support
   decision, `FlySecrets` scope filter, keys-file bound. Fold into the
   same change or a fast follow-up; F-13's reword and F-10's comment fix
   are zero-risk.
7. Owner-side `task dev:test` / `task dev:test-full` on an approved
   disposable Neon branch (§9) — the final evidence gate, after 1–6.

## 11. Final approval recommendation

**APPROVED WITH CONDITIONS.** The credential architecture is secure in
design, tenant-safe in enforcement placement, and consistent in its
core flows; the U1–U5 work moves every touched path in the right
direction and the honest rotation inventory plus named gaps show
operational seriousness. Conditions for lifting to full approval:

- (a) P2 findings F-01 through F-07 remediated with their named
  regression tests green;
- (b) `task dev:test` (or `test-full`) passes on an approved disposable
  Neon branch with items §9.1–§9.2 explicitly PASS, run owner-side;
- (c) P3 doc-code mismatches (F-10, F-13, F-14) corrected so the next
  reader is not misled.

A green offline suite alone remains insufficient evidence for the server
authentication and credential paths — this review does not claim
production-readiness on that basis. No remediation was started; the
repository is preserved exactly as found. Awaiting owner instruction.

