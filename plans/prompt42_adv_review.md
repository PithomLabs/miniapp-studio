# Prompt42 Adversarial Review — Miniapp Studio CLI Architecture

## 1. Verdict, scope, method

**Verdict: NOT APPROVED.** Four demonstrated P1 findings block safe
live validation: terminal spoofing of the authorization review,
cross-operation approval substitution on rollback, inoperative
live generation mischaracterized as owner-gated, and PTY
completion of the owner ceremony. The underlying architecture
(binding, consumption, isolation, validation depth) is sound and
worth keeping; §14 lists the exact flip conditions.

**Scope reviewed:** `cmd/studio/app*.go`, `spec/`, `generate/`,
`wizard/`, `approve/`, `runner/` (admission, interpreter,
dry-run), `testrun/`, `deploy/` (bundle, broker, consume,
releaser, sprite, receipt, run), `fly/` sprite adapter surface,
`models/`, `secrets/`, `clicontract/`, doctor/sprite-smoke,
Taskfiles, migration surface, and evidence S0–S8 against
`plans/prompt41.md`, `plans/prompt41_addendum.md`,
`plans/config.md`.

**Method:** read-only. Full tree builds; in-scope package tests
pass (10/10 packages). Six adversarial probes in `/tmp/p42probe/`
(P1–P6); five prove findings end-to-end, one proves a diagnostic
divergence. No code modified, no live calls made, no secrets
touched. DB-backed suites were not run (owner-terminal
prerequisite); file-backed paths were executed directly.

## 2. Finding summary

| ID | Severity | Finding | Status |
|----|----------|---------|--------|
| P1-1 | Critical | ANSI/control injection spoofs authorization review | Proven (P1 probe) |
| P1-2 | Critical | Stop approval authorizes rollback (vacuous op check) | Proven (P2 probe) |
| P1-3 | Critical | Live generation inoperative (agent identity never configured) | Proven (P3 probe) |
| P1-4 | Critical | PTY agent completes owner ceremony (TTY ≠ human) | Proven (P6 probe) |
| P2-1 | High | Config contract fragmented across three loaders | Proven (P4/P5 probes) |
| P2-2 | High | Unbounded spec reads (OOM via agent-writable files) | Code-inspected |
| P2-3 | High | run-release: no auth, cross-app, ignores stopped state | Code-inspected |
| P2-4 | High | Unbounded remote reads from untrusted Sprite | Code-inspected |
| P2-5 | High | Test verdicts conflate untested with tested | Code-inspected |
| P2-6 | High | failApp redaction claim false; span table narrow | Code-inspected |
| P2-7 | High | Stop release-drift TOCTOU (narrow window) | Code-inspected |
| P2-8 | High | sprite-smoke lacks owner-presence gate | Code-inspected |
| P3-1…P3-14 | Medium | 14 bounded issues (see §3) | Mixed |

## 3. Findings

### P1-1 — Terminal spoofing of the authorization review (proven)

- **Files:** `spec/validate.go:223,229,329,332,475`
  (no charset/control validation on App.Name, Owner,
  capability Title/Description, page Title);
  `approve/review.go:27-52` (raw `fmt.Fprintf` into the
  review card); `cmd/studio/appreview.go:62-67`
  (`appOwnerError` echoes owner strings into envelopes).
- **Invariant violated:** the owner must review accurate,
  trustworthy authorization evidence; untrusted
  agent-generated spec content must not control the
  review display (§1 objective: safe against untrusted
  agent-generated specifications).
- **Evidence:** P1 probe — a spec with `\r`, `\n`, and
  `\x1b[` sequences in Title/Name **validates clean** and
  renders raw ESC/CR bytes into `RenderCard` output. An
  agent can overwrite displayed lines, fake "Must ask
  before" rows (which embed raw Titles, review.go:91-94),
  or spoof the Tenant line. The ceremony fingerprint
  binds true values, but no human can decode 12 hex —
  the card is the substantive review, and it is
  attacker-controlled.
- **Fix:** reject control characters + ESC in all
  human-displayed spec strings at validation; add a
  render-time sanitizer in review/wizard/ceremony
  displays as defense in depth.

### P1-2 — Stop approval authorizes rollback (proven)

- **File:** `deploy/broker.go:240`
  (`Operation: rec.Binding.Operation` inside
  `verifyRelease`) — the record is compared to itself,
  so the operation check always passes.
- **Invariant violated:** approvals bind the exact
  operation; cross-operation substitution must refuse.
- **Evidence:** P2 probe — a genuine `stop` approval
  record (correct fingerprint, correct tool version)
  drove `Broker.Rollback` to full execution
  (`post: rel-probe-001 running`). Reachable via
  `--approval <stop-record>` or a renamed record file
  (the `FindApproval` prefix filter is filename-only).
  Impact is bounded to stop↔rollback swaps for the same
  app/target/release — but it breaks a core binding the
  whole ceremony exists to enforce.
- **Fix:** one line — `Operation: "rollback"` in
  `verifyRelease`; add a cross-operation refusal test.

### P1-3 — Live generation cannot succeed (proven)

- **Files:** `wizard/wizard.go:298-307` (`NewLocalAgent`
  never sets `Supervisor.Agent`); `gateway/supervisor.go:116`
  (refuses unset identity); `cmd/studio/appnew.go:36`
  (always uses this path).
- **Invariant violated:** the flagship live path works
  when authorized; evidence must describe reality.
- **Evidence:** P3 probe — `Start` on the production
  agent fails with "agent identity unconfigured
  (refusing same-user spawn)". S3/S4 evidence frames
  this as "owner-gated (Part 2)" / "fake-backed only,
  per boundary" — but even with owner GO it fails
  closed. The fail-closed direction is correct; the
  missing wiring plus the mischaracterization is not.
- **Fix:** configure an explicit local-operator agent
  identity (documented same-user acknowledgment) or
  route CLI generation through the configured gateway
  service; correct the evidence wording.

### P1-4 — PTY agent completes the owner ceremony (proven)

- **File:** `approve/approve.go:120-147`
  (`term.IsTerminal` gate + typed 12-hex confirmation).
- **Invariant violated:** owner-gating must resist the
  agents the product is built around — the TTY check
  authenticates the terminal, not a human.
- **Evidence:** P6 probe — a script driving a PTY read
  the displayed fingerprint and typed the confirmation;
  a valid approval record was created with zero human
  involvement (exit 0, `deploy-<fp>.json` on disk).
  Coding agents routinely operate through PTYs, so this
  is the normal case, not an edge.
- **Fix:** plan out-of-band confirmation for production
  (separate channel/approver); until then, record the
  PTY residual honestly instead of claiming agent-proof
  gating. No small code fix fully closes this.

### P2-1 — Configuration loading bypasses the registry (proven)

- **Files:** `models/models.go:46-59` (reads
  `os.Getenv` directly); `cmd/studio/dev.go:466-480`
  (`secretSource` reimplements precedence differently);
  dotenv consumed only by the validator, never by any
  loader (`server/config.go:71` passes empty `LoadOpts`).
- **Invariant violated:** the config plan's single
  loader contract (precedence order, conflict
  fail-closed, dotenv/_FILE support).
- **Evidence:** P4 probe — `_FILE`-only model config
  silently falls back to `openrouter/free`; env+file
  conflict resolves silently. P5 probe — `dev doctor
  --surface llm` reports "all checks pass" for a
  `_FILE`-only key that **no consumer can read**
  (opencode inherits env only; nothing materializes
  `_FILE` into child environments).
- **Fix:** route `Resolve` and doctor through
  `secrets.Load`; either materialize `_FILE` for agent
  children or make doctor refuse `_FILE`-only LLM
  config.

### P2-2 — Unbounded spec reads (OOM)

- **Files:** `cmd/studio/appreview.go:44`
  (`admittedSpec`), `appops.go:131` (status),
  `deploy/bundle.go` (build reads) — all `os.ReadFile`
  with no cap; `generate` already caps at 1MB,
  proving the pattern exists.
- **Invariant violated:** robustness against
  agent-writable inputs; every verb re-reads on each
  invocation, so one huge file persistently DoSes the
  CLI (JSON unmarshal multiplies memory ~10x).
- **Fix:** shared `MaxSpecBytes` + bounded reads at
  every spec entry point.

### P2-3 — run-release bypasses authorization and app binding

- **Files:** `deploy/run.go:39`, `cmd/studio/appops.go`
  (run-release verb: no owner check, no approval, no
  `--app-id`; ignores stopped state).
- **Invariant violated:** lifecycle predecessors and
  app/tenant scoping; the Sprite backend root is shared
  across apps, so any release present is executable by
  anyone reaching the verb.
- **Fix:** require app-id + verify `id.AppID`, add
  owner check, honor stopped state (or document
  explicit test-run semantics), namespace sprite
  backend per app. Bounded today by fixture-only
  execution — must not survive first live effects.

### P2-4 — Unbounded remote reads from untrusted Sprite

- **File:** `fly/sprites.go` `Exec` (`bytes.Buffer`,
  no cap); consumed by broker health/manifest reads.
- **Invariant violated:** broker must handle malicious
  Sprite responses; a compromised Sprite can OOM the
  broker with a single oversized `cat` response.
- **Fix:** bounded reader (e.g., 1MB) in the adapter
  or at broker call sites.

### P2-5 — Test verdicts conflate untested with tested

- **Files:** `testrun/testrun.go:85` (verdict never
  distinguishes zero-expectation suites);
  `cmd/studio` `loadTestStatus` (corrupt report reads
  as `not_run` instead of erroring).
- **Invariant violated:** evidence honesty — an
  expectation-free suite displays identically to a
  fully pinned one, rewarding minimal suites with the
  same green-with-gaps verdict.
- **Fix:** verdict/test-status must flag
  zero-expectation suites and surface corrupt reports
  distinctly.

### P2-6 — failApp redaction claim is false; span table narrow

- **Files:** `cmd/studio/appcontract.go:148-150`
  (comment claims DSN redaction; zero call sites on
  the app path — verified by search);
  `artifact/secrets.go:18-32` (8 patterns; misses
  postgres DSNs, `sk-proj-`, PEM blocks, bearer tokens).
- **Invariant violated:** secrets never in
  diagnostics (§12); prompt/transcript hygiene.
- **Evidence:** `RedactDSNText` is called only from
  `migrate.go` and `dbenv/neon.go`. Agent-mediated
  echo (e.g., acceptance questions quoting pasted
  secrets) reaches terminal output unredacted.
- **Fix:** wire redaction into `failApp`; extend or
  honestly scope the span table; scan intent content
  before bundling (intent.md ships to Sprite storage).

### P2-7 — Stop release-drift TOCTOU (narrow window)

- **File:** `deploy/broker.go:110-160` — Consume
  releases the workspace lock, then Stop re-acquires
  and re-reads `LatestDeploy`; a deploy completing
  its receipt write in that window makes Stop kill a
  release newer than the approved one.
- **Fix:** hold one lock across consume+mutate, or
  re-verify the binding after the re-read. Kept at
  P2 for the authorization-scope implication despite
  the small window.

### P2-8 — sprite-smoke has no owner-presence gate

- **File:** `cmd/studio/devsmoke.go:22-48` — provisions
  billable live resources on token-file access alone;
  no TTY or confirmation gate, unlike deploy-request.
- **Fix:** require terminal + explicit acknowledgment,
  matching the deploy-request bar for live mutations.

### P3 (medium, bounded)

- **P3-1** Fragile string-matched error mapping
  (`deploy.go` "already consumed"; `appgenerate.go`
  "wizard:" prefix) — silent behavior change on
  rewording; use sentinel errors.
- **P3-2** Static envelope fields claim untested
  states: stop/rollback/run-release report
  `validation: "passed"` without checking
  (`appdeploy.go`, `appops.go`).
- **P3-3** `loadStrictToken`
  (`cmd/studio/appdeploy.go`) reimplements file audit
  with check-then-read + symlink-following `Stat`
  while `secrets.ReadSecureFile` exists; use it.
- **P3-4** Approval/receipt/run files lack integrity
  protection; `--approval` accepts foreign paths and
  failure-burning writes markers beside them —
  same-UID cross-app DoS. Constrain records to the
  workspace approvals dir.
- **P3-5** Non-atomic no-clobber races (scaffold,
  generate, owner record): concurrent inits can
  interleave; crash can wedge a workspace. Use
  O_EXCL creation.
- **P3-6** `appGenerate` leaves scaffold `intent.md`
  diverging from the generating `--intent`
  (provenance drift in shipped bundles).
- **P3-7** `stopped.json` is write-only (nothing
  reads it); `ListRuns` hides backend errors as
  empty; error-path lifecycle string has a leading
  space.
- **P3-8** RelID varies with git state for identical
  bytes (duplicate release dirs); `git`/opencode
  resolved via PATH (same-UID hijack class).
- **P3-9** `newRunID` falls back to a fixed ID on
  rand failure (silent evidence overwrite — return
  the error instead).
- **P3-10** `models.Valid` allows whitespace and
  unbounded length; env trimmed but explicit flag
  is not.
- **P3-11** `secrets.Load` empty-handling differs
  across env/dotenv/flag/_FILE (empty file content
  silently yields ""); unify or document.
- **P3-12** Agent workdir is the apps parent dir,
  not the app dir (bounded by same-UID residual;
  scope it anyway).
- **P3-13** Review card and ceremony never display
  permission details (connections/paths); owners
  approve blind to the sensitive specifics.
- **P3-14** Dry-run evaluation errors map to usage
  exit codes; subset comparison silently ignores
  unexpected outputs (document explicitly).

## 4. CLI contract and lifecycle

The 14-verb surface, shared flag parser, tri-state
output, envelope schema, and exit-code taxonomy are
coherent and well-tested. Text/JSON parity holds for the
envelope; human-only lines stay out of JSON mode.
Lifecycle ordering is conventional, not enforced:
approve requires no prior review/test record, and
deploy-request trusts the approval record alone —
acceptable only because the ceremony re-verifies live
digests, but review/test predecessors should gate or at
least warn (feeds §7). Findings: P2-2 (unbounded reads
in admit/status/build paths), P3-1 (fragile error
mapping), P3-2 (static envelope claims), P3-5 (init
races), P3-6 (intent drift).

## 5. Spec, generation, and capability separation

Validation depth is genuinely good: closed enums,
duplicate-ID rejection, per-version bounds, secret
tripwires, content-hash verification, strict decode.
Generation is deterministic, validates output, pins
provenance, bounds artifacts (1MB), and redacts intent
before prompt embedding (within the span table's
limits). Capability/primitive separation is enforced by
type + tripwire + scan tests. Gaps: P1-1 (display
strings unvalidated — the one validation hole that
matters), P2-6 (redaction scope), P2-2 (no spec size
cap on read paths), P3-10 (model-id hygiene),
P3-6/P3-14 (provenance/output semantics).

## 6. Classification and admission

`Admit`/`Revalidate` is a model boundary: tenant
binding, hash pinning, fresh-decode semantics, and
revalidation before execution. The v1 read-only
enforcement (`EffectRead`-only, risk gates) is real,
which makes the review card's static read-only claims
accurate — verified, not assumed. The interpreter's
fixture gating is structural (fixture present ⇒ dry
read path; defense-in-depth re-check in `readOp`),
with no expression language to inject into. No
findings beyond P1-1's reach into displayed entity
data (entity names are identifier-safe; titles are
not — the validation gap is precisely scoped).

## 7. Approval security

The binding design is strong: full-field fingerprint,
O_EXCL consumption markers, flock-serialized claims,
claim-burning on failure, tool-version pinning,
constant-time confirmation compare, TTY gating, and
per-operation filename namespacing. Findings cut
around it, not through it: P1-2 (rollback op check
vacuous — one-line fix), P1-4 (PTY defeats the TTY
gate — needs an OOB plan), P1-1 (spoofed review
feeding the ceremony), P3-4 (record integrity is
filesystem-trust), P3-13 (permissions never
displayed), P3-3 (token-file audit weaker than the
in-house primitive). Approval does not require or
record review/test predecessors — flag as a lifecycle
decision to make explicit, not a bug to assume away.

## 8. Testrun and evidence

Verdict semantics are honest about known gaps
(read-only/live-effect) but blind to two things:
zero-expectation suites (P2-5) and report corruption
(degrades to `not_run`). Dry-run isolation is
structural and tested. Run records are complete and
honestly labeled. The evidence chain's weak link is
provenance: agent-writable local files with no
integrity binding (P3-4 class), acceptable for POC
only with the Neon-backed evidence story from the
roadmap kept explicit.

## 9. Packaging and deployment broker

Bundle determinism (sorted keys, digest-verified,
digest-compared at consume) correctly defeats
workspace TOCTOU/symlink games — verified by trace,
including the admit-then-rebuild window. The double
workspace lock has a benign gap for deploy (in-memory
bundle) but a real one for stop (P2-7). Findings:
P1-2 (rollback op), P2-7 (stop drift), P2-4
(unbounded remote reads), P3-7 (stopped marker
write-only), P3-8 (RelID git instability), plus the
P2-6 note that intent.md ships un-scanned.

## 10. Run-release and execution

Fixture-only execution is real (no registry/client
wired in dry-run paths). But run-release as an
exposed verb has no owner check, no approval, no
app binding, ignores stopped state, and runs against
a backend root shared across apps on Sprite (P2-3).
Per-run identity proof covers spec digest + relID
only, not the full manifest (P3, extend coverage).
`newRunID` fallback must error instead (P3-9).

## 11. Deployment architecture

LocalBackend and SpriteBackend share one `Releaser`
contract; fixed remote argv with charset/`..` checks;
service registration with explicit entrypoints; URL
never constructed client-side. Residuals: no base
confinement in `checkRemote` (P3), `ln -sfn`
non-atomic window (P3), unbounded `Exec` capture
(P2-4), symlink-component traversal inside roots
(P3, same-UID bounded). The sprite-smoke lifecycle
(provison→prove→destroy, unique names, warning on
failed cleanup) is careful; it only lacks the human
gate (P2-8) and a length guard on the name slice
(P3-8 class).

## 12. Configuration, secrets, models, smoke

The secrets primitives are excellent (O_NOFOLLOW
audited reads with swap-loop tests, strict dotenv,
thoughtful DSN redactor, registry invariants) — and
mostly bypassed: single production `Load` caller,
env-only model resolution, duplicate doctor loader,
validator-only dotenv, unusable `_FILE` LLM path
(P2-1, proven). Model default pinning is tested;
`Valid` needs trimming/caps (P3-10). Smoke receipt
is secret-free; token handling uses the secure
reader (correct — contrast P3-3). Secrets docs
match implementation but thereby document the
contract drift (`[env]`-only model loading).

## 13. Database and migrations

No prompt41 work adds tables, RLS policies, or grant
changes (latest migration remains the pre-existing
pilot set) — correctly so, since the app surface is
file-backed. Consequently there is nothing to verify
for migration safety, rollback, or privilege parity
in this increment; the DB-backed credential broker
it will eventually call is out of this review's
executed scope (Neon suites not run — owner
terminal prerequisite, unchanged).

## 14. Implementation-integrity and live-readiness verdicts

**Implementation integrity: NOT APPROVED.** Four
critical findings are demonstrated, not hypothetical:
an authorization-UX spoof, an approval-substitution
execution, an inoperative flagship live path, and a
ceremony bypass. Each has a concrete fix except P1-4,
which needs an explicit residual + OOB plan. The
eight P2s are all bounded and fixable without redesign.

**Live readiness: NOT READY.** P1-3 alone blocks live
validation (generation cannot run); P1-4 blocks
trustworthy owner gating; P2-8 blocks safe live
Sprite operations. Flip conditions, in order: (1) fix
P1-2 (one line + test); (2) add display-string
validation + render sanitizing (P1-1); (3) wire agent
identity or gateway-routed generation (P1-3);
(4) record the PTY residual + OOB roadmap (P1-4);
(5) close P2-1, P2-2, P2-3, P2-5, P2-6, P2-8;
(6) re-run this probe set green.

**What is approved:** the architecture and contract
design — approval binding model, consumption
protocol, fixture isolation, validation depth,
envelope/CLI contract, evidence discipline, and the
secrets primitives — all survive this review and
should be kept.

## 15. Traceability matrix

| Requirement area | Implementation | Tests | Evidence | Result |
|---|---|---|---|---|
| CLI contract (14 verbs, envelope, exits) | `cmd/studio/app*.go` | contract tests pass | S0–S1 | Holds; P3-1/P3-2 nits |
| Spec validation depth | `spec/validate.go` | fixture matrix passes | S2 | Holds except P1-1 charset gap |
| Capability/primitive split | types + tripwire + scan | scan tests pass | S2/addendum | Holds |
| Generation determinism/provenance | `generate/` | lane tests pass | S3 | Holds; live lane broken (P1-3) |
| Classification/admission | `runner/admission.go` | admission tests pass | S2 | Holds |
| Approval binding/consumption | `approve/`, `deploy/consume.go` | ceremony tests pass | S5 | Holds except P1-2, P1-4 |
| Human ceremony | `approve.Ceremony` | TTY tests pass | S5 | Fails vs PTY agents (P1-4) |
| Testrun verdicts | `testrun/` | verdict tests pass | S6 | Gamed by empty suites (P2-5) |
| Bundle determinism | `deploy/bundle.go` | digest tests pass | S7 | Holds |
| Broker lifecycle | `deploy/broker.go` | double tests pass | S7 | Holds except P1-2, P2-7 |
| Run-release isolation | `deploy/run.go` | run tests pass | S8 | Fixture-only holds; auth missing (P2-3) |
| Sprite adapter | `fly/sprites.go`, `deploy/sprite.go` | fake/parity pass | S7 | Holds except P2-4; live unproven |
| Secrets registry/loader | `secrets/` | strong unit tests pass | S1/config | Primitives hold; adoption fails (P2-1) |
| Model default | `models/` | pin test passes | config plan | Bypasses registry (P2-1) |
| Doctor surfaces | `cmd/studio/dev.go` | surface tests pass | config plan | Diverges from behavior (P2-1) |
| Sprite smoke | `cmd/studio/devsmoke.go` | fake tests pass | config plan | Lifecycle holds; no human gate (P2-8) |
| Review UX honesty | `approve/review.go` | leak-scan passes | S4 | Spoofable display (P1-1) |
| Migrations/DB | (none added) | n/a | n/a | No-op, correctly |
| Full suite | repo-wide | 10/10 in-scope pkgs green | logs | Green; gaps are behavioral, not red |
