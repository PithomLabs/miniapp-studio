# Credential CLI Architecture: Tracker vs Studio Verdict + Adoption Plan

Repositories: Miniapp Studio at `/home/chaschel/Documents/go/miniapp-studio`
(plan + implementation target); Tracker at
`/home/chaschel/Documents/go/tracker` (read-only evidence source —
no writes, no credential reads). Keep-or-delete decision:
**KEEP** `tracker/plans/prompt8_plan.md` untouched per the explicit
do-not-delete instruction; it is referenced, never modified.

All claims below come from source read this run (file:line cited);
no prior summary was reused as evidence.

## Goal

Decide, as a security architect, what Miniapp Studio should adopt
from Tracker's credential-management CLI pattern — then implement
exactly that, keeping Studio's existing security architecture
intact.

## Success Criteria

- The verdict names what is retained, what is adopted, and what is
  explicitly rejected, each with source evidence and a reason.
- Every Studio CLI verb and server loader resolves secrets through
  one uniform, tested path; the three current file readers (three
  different strengths) are gone.
- No Tracker weakness is imported: no secret-on-flag, no
  query-string credentials, no unchecked file modes, no
  single-tenant flattening, no silent rotation/revocation gaps.
- Taskfile-first and zero-manual-CLI hold: credential doctor,
  issue, and rotate run as `task` targets with preflight,
  evidence, and exit codes; docs never duplicate procedures.

## Approach: the verdict

**Retain Studio's layered architecture. Adopt Tracker's uniformity
as interface discipline, not as a replacement.**

Studio's system is strictly stronger where it matters (closed
registry with scope/sensitivity metadata, multi-source refusal,
symlink-safe audited reads, tenant-scoped sealed broker with
leased mint and linearizable revocation, delegation tokens with
issue/rotate). Tracker's system is simpler but weaker wherever
the table below marks a Tracker-side gap. What Tracker does
better is uniformity: one credential concept, one resolution
function, one check on every path, one bootstrap verb. The adoption is
therefore surgical: make Studio's *stronger* mechanisms uniformly
reachable, and delete the internal inconsistencies.

### Key decisions

- D1. Adopt the uniform-access shape: one resolution helper used
  by every CLI verb and server loader (flag-naming-a-file → env
  → `_FILE` → dotenv, multi-source refusal, metadata-only
  errors), one `init`-style bootstrap flow, one doctor surface
  built on `Provenance()`. No new secret store, no new crypto.
- D2. Keep the no-secret-on-flag rule (registry law,
  `secrets/load.go:27-29`). Tracker's `--credential TOK` is
  rejected: secret material on argv is visible in process
  listings. Studio flags name *files*, never values.
- D3. Unify the three file readers on `secrets.ReadSecureFile`
  as a security fix inside this plan: server `loadTokenFile`
  (`server/server.go:202`, currently zero checks) and CLI
  `loadStrictToken` (`cmd/studio/appdeploy.go:119`, stat-then-
  read TOCTOU, no symlink defense) both delegate to the audited
  reader. Byte-identical outputs, strictly stronger refusals.
- D4. Retain broker, registry, and delegation tokens unchanged
  in design; surface the broker's existing Enroll/Mint/Revoke/
  leases state through the uniform doctor/diagnostics instead
  of building a parallel one.
- D5. Rotation stays procedural per credential kind (operator
  `token-issue`/`token-rotate`, broker re-enroll + versioning,
  manual DSN steps); this plan inventories and documents the
  mapping, and builds automation only where a gap forces it.
- D6. Taskfile-first delivery: `task` targets for credential
  doctor/issue/rotate/status with preflight, redacted evidence,
  and exit codes; scripts hold logic, Taskfiles orchestrate.

### Evidence: side-by-side from source

| Dimension | Tracker (source) | Studio (source) | Verdict |
|---|---|---|---|
| Creation | `init` mints 24B rand hex, 0600 file, 0700 dir, refuses re-init, prints token once (`service.go:30-63`, `main.go:179-192`) | `token-issue` mints into new 0600 file; `token-rotate` replaces + fingerprint (`config.go:47-70`); bootstrap provisions service files | Keep Studio; adopt Tracker's single-verb discoverability in Taskfile surface |
| Storage | One flat file `.tracker/credential` | Registry inventory + 0600 files + KEK-sealed broker rows (`broker/store.go:100-122`) | Keep Studio (scoped, sealed, receipted) |
| Permissions | Set 0600 at creation; **never verified on read** (`store.go:152` plain `ReadFile`) | `OpenSecure`: O_NOFOLLOW + fstat + owner-only on the open fd, no TOCTOU (`secure.go:23-42`) | Keep Studio; fix D3 stragglers |
| Discovery | None (presence assumed; `Open` errors "not initialized") | `Provenance()` reports supplying source without values, sharing `Load` semantics (`load.go:64-83`) | Keep + wire into doctor (U3) |
| Uniform CLI access | One `credential()` (`--credential` flag → env) + one `authed()`/`check()` on every path (`main.go:82-161`) | Fragmented: registry `Load` + `loadStrictToken` + `loadTokenFile` + ad-hoc reads | **Adopt Tracker's uniformity** over Studio's primitives (U2) |
| Flags | `--credential TOK` carries the secret on argv (ps-visible) | Secrets via flags refused structurally (`load.go:27-29`, `registry.go:85-91`) | Reject Tracker's form; flags name files only (D2) |
| HTTP auth | Header `X-Tracker-Credential` **or `?credential=` query** (log/proxy leakage) (`http.go:56-69`) | Operator hash verification (`server/login.go:41`); no query credentials found | Reject query form; audit + unify server checks (U4) |
| Rotation | None found (no matches) | Operator `token-rotate`; broker versioning on re-enroll; registry `Rotation` metadata | Keep Studio; inventory per-kind procedures (U5) |
| Revocation | None found | Linearizable `Revoke` + auto-revoke on invalid grant + receipts (`broker/store.go:260-296`) | Keep Studio |
| Broker integration | N/A (no broker) | Sealed enroll, leased short-lived mint, generation re-check, exchanger-gated (`store.go:100-155`) | Keep Studio; expose state via doctor, don't duplicate |
| Multi-tenancy | None (one credential per root) | Tenant-scoped broker rows + `InTenantTx`; `ScopeTenant` declared (currently unused in canonical inventory) | Keep Studio; no flattening |
| Operational simplicity | One concept, one verb, one file | Richer but fragmented surfaces | Adopt simplicity of *access* (D1), not of *model* |

## Steps

### U1 — Unify file readers on `ReadSecureFile` (security fix)

- Replace the bodies of server `loadTokenFile`
  (`server/server.go:202`) and CLI `loadStrictToken`
  (`cmd/studio/appdeploy.go:119`) with delegation to
  `secrets.ReadSecureFile` (keep signatures + callers;
  preserve the trailing-newline trim and empty-file errors).
- Result: O_NOFOLLOW, fstat-on-fd, owner-only, and size-cap
  checks apply on all three paths; outputs byte-identical,
  refusals strictly stronger.
- Tests: symlink refusal, group-readable refusal, empty file,
  oversize file, missing file (each names path, never bytes);
  regression: valid 0600 reads unchanged.
- Validation: `go test ./secrets/ ./server/ ./cmd/studio/`
  targeted runs; grep audit proves no remaining direct
  `os.ReadFile` of secret paths outside `secrets/`.

### U2 — Uniform CLI resolution (adopt Tracker's shape)

- Audit every ad-hoc secret read in `cmd/` and server loaders
  (`os.Getenv`/`os.ReadFile` on registry names); route each
  through `Registry.Load` / `Provenance` with the owning
  variable's metadata (flag-file → env → `_FILE` → dotenv,
  multi-source refusal, key-only errors).
- Add one shared CLI helper (new small file in `cmd/studio/`,
  tested) mirroring Tracker's `credential()`+`authed()`
  uniformity: resolve-then-verify in one call per verb, with
  file-path flags only (D2 upheld — no value flags).
- Tests: precedence matrix, multi-source refusal, secret-flag
  refusal, dotenv opt-in, unknown-variable refusal; each
  migrated verb keeps a passing happy-path test.
- Validation: targeted `go test`; grep audit (no secret
  values in flag definitions; no bypass reads).

### U3 — Taskfile doctor/setup surface

- Inventory existing coverage (`dev:secrets-validate`,
  `dev:secrets-plan`, `ops:doctor`, `studio config doctor`)
  to avoid duplication; add a new `Taskfile.cred.yml`
  (root-included, `Taskfile.w0.yml` precedent) with only
  the missing targets (`cred:doctor` presence/mode/auth-proof
  via `Provenance` + broker `CredentialState`;
  `cred:issue`/`cred:rotate` thin wrappers with preflight +
  evidence).
- Conventions: read-only probes exit 0 with states
  (`ok/skipped/failed/unknown`); evidence JSON + latest
  pointers; exit codes 0/1/2/3/4 per `scripts/w0/lib.sh`
  precedent; no-TTY degradation with frozen request format.
- Tests: extend `scripts/w0_test.go` patterns (new test file
  for cred targets): stub-E2E, redaction fixtures incl.
  deliberate secret-present cases, preflight exit codes.
- Validation: `task --list` shows targets; targets green on
  stubs; live runs owner-terminal only with explicit labels.

### U4 — Server auth-path audit + uniform check

- Inventory every server route/middleware that verifies
  operator credentials (starting at `server/login.go:41`);
  confirm each funnels through one verification helper with
  constant-time compare; unify divergences (no behavior
  change beyond refusal strength).
- Explicitly assert: no query-string credentials anywhere
  (Tracker's `?credential=` anti-pattern is banned by test —
  grep audit over route registration + a request-level test).
- Tests: valid/invalid/missing credential per surface;
  compare-helper unit test (unequal lengths, empty input,
  mismatch all refuse via constant-time compare);
  unknown-route default-deny where applicable.
- Validation: targeted `go test ./server/`; audit list in
  the final report.

### U5 — Rotation inventory + docs + memory

- Map every registry `Rotation` value to its real procedure
  (operator `token-rotate`, broker re-enroll/versioning,
  manual DSN steps); gaps become named follow-ups, not
  silent `static` labels.
- Update runbook + registry reference output if variables
  change (none expected); record the verdict + D1–D6 in
  project memory (extend, don't duplicate, existing notes).
- Validation: docs diff review; memory read-back; reference
  output regenerates byte-identical unless vars changed.

## Validation Plan

- U1: `go test ./secrets/ ./server/ ./cmd/studio/` targeted
  (new refusal tests + existing suites green); byte-identical
  outputs proven by golden round-trips on valid 0600 files;
  grep audit: no `os.ReadFile`/`os.Stat`-then-read of secret
  paths outside `secrets/`.
- U2: precedence/refusal matrix green; every migrated verb
  keeps a happy-path test; grep audit: no secret values in
  flag definitions, no `os.Getenv` on registry secret names
  outside the helper + registry.
- U3: `task --list` shows new targets; stub-E2E + redaction
  fixtures (incl. deliberate secret-present) green; preflight
  exit codes verified; live runs owner-terminal only.
- U4: targeted `go test ./server/`; query-credential ban
  proven by grep + request test; audit list (every route →
  helper) attached to the final report.
- U5: rotation map complete (every `rotating` value →
  procedure or named follow-up); docs/memory diffs reviewed.
- Cross-cutting: `gofmt`/`go vet` clean; full affected
  packages green; git review — miniapp-studio only, no
  tracker writes; no commits without a separate ask.
- Highest-risk validation: **U1 behavior preservation** —
  the readers sit in live server/CLI paths; mitigated by
  golden round-trips plus strictly-additive refusal tests
  (valid inputs behave identically, invalid ones newly refuse).

## Risks / Open Questions

- RISK: Symlink refusal breaks a legitimate deployment
  (K8s-style secret mounts). Mitigation: already the
  documented `OpenSecure` tradeoff (mount real files);
  U1 surfaces any in-repo reliance before changing it.
- RISK: Verb-by-verb migration misses an ad-hoc reader.
  Mitigation: the U2 grep audit is a gate, not an
  afterthought; any unclassified read fails the unit.
- RISK: Scope creep into broker rollout or registry
  redesign. Mitigation: D4/D5 bound the work to surfacing
  and inventory; new machinery needs its own plan.
- OPEN: None. This file already follows the `plans/`
  convention; all technical unknowns resolve via the audits
  above.
- Non-goals: replacing broker/registry/delegation design;
  adopting `--credential TOK` or `?credential=` forms;
  multi-tenancy changes; tracker modifications of any
  kind; committing or publishing anything.

If publish is later requested, units U1–U5 are separate
publication units in order; shared-file hunks go to the
earliest unit they serve.
