# Implementation Plan: Zero-CLI Owner Experience for W0

Target: [plans/prompt51.md](/home/chaschel/Documents/go/miniapp-studio/plans/prompt51.md)
(259 lines). Base: `Taskfile.w0.yml`, `scripts/w0/` (6 scripts),
`scripts/w0_test.go`, `plans/w0/` records. Interview answer (this
run): a missing credential resolves via one guided setup command
in the owner terminal — everything else the agent does. Nothing
is implemented by this plan.

## Goal

Make W0 completable with zero manual CLI from the owner: the agent
discovers inputs, resolves what is resolvable, and runs all probes
through Taskfile targets — with the single exception of one guided
`task w0:setup` run in the owner terminal when credentials are
missing (masked entry, browser auth steps only). Close the remaining
§5 audit gaps, enforce explicit evidence states, and prove a
no-remote-write boundary, all inside the existing W0 read-only
authorization.

## Success Criteria

- `task w0:doctor` reports full readiness (CLIs, auth, config,
  prerequisites) automatically; `task w0:setup` resolves missing
  inputs with guided interaction and chains into probes when
  complete; no owner shell beyond that one command.
- All four probes run with honest redacted evidence; every check
  carries an explicit state (ok/skipped/failed/unknown) and a
  truthful execution label; cost-latency TBDs fill where measurable.
- `task w0:check` passes including new tests (discovery, setup
  degradation, states, stderr audit, no-remote-write, interrupt
  cleanup); no unrelated tracked file modified; no W1 work, commit,
  migration, provisioning, or remote mutation occurs.
- Final report states completed work, actual live results,
  human-blocked remainder, and the W0 gate verdict.

## Approach

### Key decisions

- D1. Dual-mode setup (interview answer). `w0:setup` detects its
  context: with a TTY it guides (masked credential entry, browser
  auth invocation, single-candidate auto-select, one concise
  question on genuine ambiguity); without one it resolves all
  non-interactive inputs and emits a precise human-action request
  (frozen format), exiting 2. On success it chains into
  `w0:probe`, so the owner runs exactly one command total.
- D2. Slack token stays a 0600 file (existing `SPRITE_TOKEN`-file
  precedent, `secrets/` registry discipline). Broker-backed
  storage (`broker.Enroll`/`Mint`) is the documented W1+ follow-up
  — it needs KEK + Postgres operations the W0 probe cannot assume.
  OpenBao was evaluated and is absent (mentioned only in
  `plans/prompt29.md` + prompt51); no new secret architecture is
  created for this task.
- D3. §5 defects 1–3 are verified-fixed, not re-fixed: Box exit
  code (`probe-box.sh`, real-code capture + 124 branch), GitHub
  status/transport split (`probe-github.sh`, `--include` + meta
  files), portability (`lib.sh` python-based perms/millis,
  `timeout|gtimeout`). Each is regression-locked by existing
  `TestW0*` tests; this plan audits the rest of the §5 list and
  closes only the genuine gaps (below).
- D4. Discovery resolves, never guesses: single valid candidate
  auto-selects; multiple candidates → one question (TTY) or a
  precise request (no TTY). Box-enabled status is confirmed by
  probe evidence (`box_found`), never inferred from names; repo
  identity parses from the git remote; Fly auth evidences via
  read-only inventory success.
- D5. Memory extended in place: zero-CLI addendum to
  `miniapp-studio/taskfile-first.md` (`.agents/memory/`), no
  competing policy document.
- D6. Boundaries restated: no tracked modifications outside this
  plan's files; no commit/push/deploy/migrate/provision/W1; live
  probes run only with authenticated access present; offline and
  live proof stay labeled apart.

### Reuse map

Reuse as-is: `scripts/w0/lib.sh` (+ small additions),
`probe-*.sh` drivers, `box-probe-remote.sh`, `Taskfile.w0.yml`
targets, `scripts/w0_test.go` harness, `plans/w0/` records.
Extend: Taskfile (`w0:doctor`, `w0:setup`), `scripts/w0/`
(+ `doctor.sh`, `setup.sh`, shared discovery lib), tests
(+ discovery/setup/states/no-write coverage), runbook + index
(human surface shrinks to credentials/dashboard/ambiguity),
memory (D5 addendum).

## Steps

### U1 — `w0:doctor` (new: automatic readiness inspection)

- New `scripts/w0/doctor.sh` + `w0:doctor` target. Checks, each
  emitting ok/failed/skipped with evidence (never secrets): CLI
  presence (sprite/gh/fly/curl/jq/python3/timeout|gtimeout),
  Sprite CLI auth (`sprite list` success) + sprite inventory
  (names only; Box-enabled left to probe evidence per D4),
  `gh auth status` (method/scopes redacted form), repo identity
  from `git remote get-url origin`, Fly auth via read-only
  inventory success, Slack token file presence/mode (never
  content), Box folder/file/branch/PR/app inputs presence.
- Doctor never writes credentials, never mutates remote state,
  exits 0 with a readiness report or 2 listing precisely what
  `w0:setup` must resolve. Output is both human-readable and a
  JSON evidence document (`doctor-<UTC>.json` via lib writer).
- Tests: stub-CLI matrix (all-present / each-auth-missing /
  multi-sprite inventory shapes incl. unparseable output →
  honest unknown); no network, no creds.

### U2 — `w0:setup` (new: guided resolution, dual-mode)

- New `scripts/w0/setup.sh` + `w0:setup` target. Order: run
  doctor logic internally; auto-resolve (single sprite/repo/app
  candidates, defaults for folder/branch); then, only with a
  TTY: masked credential entry (`read -s`, no echo/logging/args,
  0600 persist outside the repo, verify by re-reading metadata
  only) and auth-flow invocation (`sprite login` browser flow,
  `gh auth login` browser flow — owner completes only the
  browser step); one concise question per genuine ambiguity
  (multi-candidate selection with material consequences).
- No-TTY mode: resolve everything non-interactive, then print
  the frozen human-action request (missing capability, why only
  the owner can supply it, the exact non-CLI or single-command
  step) and exit 2. Resume is re-running `w0:setup` (idempotent:
  resolved inputs are detected, never re-asked).
- On full resolution: chain into `task w0:probe` in-process so
  the owner command count stays at one; print the evidence paths.
- Replace the `probe-github.sh` auth hint ("run: gh auth login")
  with a pointer to `w0:setup` (zero-CLI violation in current
  text); audit all probe/task output for similar imperative
  phrasing.
- Tests: stub-CLI auto-paths (single-candidate selection,
  default inference); piped-stdin masked entry (value lands
  0600, transcript contains no value); no-TTY degradation
  (request format + exit 2 + idempotent resume); ambiguity
  question recorded, never guessed.

### U3 — Probe hardening gaps (§5 remainder)

Verified already-fixed (D3, regression-locked, no work): Box
exit codes, GitHub status/transport split, portability helpers.
Close the rest:
- Explicit per-check states: every probe result check carries
  `state: ok|skipped|failed|unknown` (missing-optional →
  skipped with reason; failed-required → failed with evidence;
  unreached-provider → unknown). Update shapers + fixtures.
- stderr audit: prove probe stderr paths cannot leak secrets
  (box driver prints sprite CLI errors — bound to 5 lines of
  IDs-only command context; assert in tests with a
  secret-echoing stub).
- Interrupt/atomicity: trap audit (EXIT covers INT/TERM for
  temp cleanup); evidence writer already atomic + tested;
  add a kill-mid-run test asserting no partial evidence file
  and no temp leftovers.
- Rate-limit posture (documented, not retried in W0): 429/5xx
  recorded honestly with status + Retry-After where present;
  retry policy stays deferred to W1 per base-plan R6.
- No-remote-write proof: stub CLIs log invocations; test
  asserts only allowlisted read verbs ran (`list`, `status`,
  `api` GET paths, `auth status`, read-only exec of the
  audited payload); static audit asserts the remote payload
  contains no POST/PUT/DELETE, data-upload flags, or shells
  beyond its allowlist.
- Tests: state-coverage per probe; stderr-leak negatives;
  kill-mid-run cleanup; invocation-log allowlist; payload
  static audit.

### U4 — Memory + docs (no duplication)

- Extend `miniapp-studio/taskfile-first.md` with the zero-CLI
  addendum (agent executes; owner acts only on credentials,
  dashboard, ambiguity); no new policy file.
- Rewrite the runbook human surface: targets table gains
  `w0:doctor`/`w0:setup`; human steps shrink to the D1
  exception set; evidence section unchanged in shape.
- Update `00-index.md` (setup-first flow, exit checklist
  references evidence states) and `cost-latency.md` method
  note (UNKNOWN markings + resolving probe per measurement).
- Validation: docs diff review (no shell procedures reappear
  outside `task` invocations); memory file read-back.

### U5 — Autonomous execution pass (§4/§6/§9)

- Agent runs in its own session to the credential boundary:
  `w0:check`, `w0:doctor`, stub-E2E, negative suites; records
  offline proof with explicit labels.
- Live execution happens where credentials exist: owner runs
  the single `task w0:setup` (chains to probes on success).
  Agent then reads `plans/w0/evidence/latest-*.json` from the
  shared checkout, fills cost-latency measured values (UNKNOWN
  + resolving probe where unmeasurable), updates the index
  checklist honestly (no premature green), and reports per §9:
  completed work, actual live results, human-blocked remainder,
  W0 gate verdict.
- Final gate: `task w0:check` green; git status + diff review
  proving unrelated tracked work untouched; no W1 artifacts.

## Validation Plan

- U1: `task w0:doctor` against stub-CLI matrix (new `TestW0Doctor*`
  in `scripts/w0_test.go`); human-readable + JSON outputs agree;
  no secrets in either (redact-check over both).
- U2: stub auto-paths green; piped-stdin entry lands 0600 with a
  secret-free transcript; no-TTY run prints the frozen request
  format and exits 2; resume idempotency (second run asks nothing
  new); `task w0:setup --dry-run`? No — setup takes no dry-run
  flag; its read-only discovery half is `w0:doctor`.
- U3: extended `TestW0*` (states per probe, stderr-leak negatives
  with secret-echoing stubs, kill-mid-run cleanup, invocation-log
  allowlist, payload static audit); `bash -n`, no-trace, and
  executable-bit gates cover new scripts automatically.
- U4: docs diff review; memory read-back; runbook contains no
  shell procedures outside `task` invocations (grep audit).
- U5: offline proof recorded with explicit labels; live evidence
  (post-owner-run) validated against the §9 report shape;
  cost-latency TBDs either filled with measured values or marked
  UNKNOWN with resolving probes; index checklist matches evidence.
- Cross-cutting: `gofmt`/`go vet` clean; full `go test ./scripts/`
  green (no regressions in shared package); git status review —
  only this plan's files added/modified.
- Highest-risk validation: **masked-entry + no-TTY degradation
  paths** — the only behavior that cannot be fully proven without
  a live TTY; covered by piped-stdin tests + a strict TTY-presence
  contract (`[ -t 0 ]` gate, never assume).

## Risks / Open Questions

- RISK: `sprite list` output shape for inventory parsing is
  unverified (no fixture yet). Mitigation: tolerant parse (names
  extraction with fallback); unparseable → honest unknown, never
  a guessed sprite; first live run hardens the parser.
- RISK: `sprite login` / `gh auth login` browser flows vary by
  environment (no browser, device-code fallback). Mitigation:
  setup detects TTY + raw output cues, prefers device-code path
  where offered, and degrades to the precise human-action
  request rather than hanging (bounded waits only).
- RISK: Scope creep into broker-backed secrets or W1 retry
  policy. Mitigation: D2 + U3 rate-limit posture explicitly
  defer both with named follow-ups; no new secret architecture.
- RISK: Owner-terminal/sandbox split confuses evidence
  provenance. Mitigation: envelope gains `executor` field values
  `owner-terminal` vs `agent-sandbox` (extends the mode label,
  no shape break for existing readers).
- OPEN: None. The one material question (missing-credential
  resolution) was asked and answered (single guided setup
  command); all other unknowns resolved to reversible defaults
  above or to W0-owned discovery at runtime.
- Non-goals: W1 work; broker/DB-backed credential storage;
  Slack posting or any remote write; changing probe semantics
  beyond the U3 gap list; committing or publishing anything.

If publish is later requested, units U1–U5 are separate
publication units in order; shared-file hunks go to the
earliest unit they serve.
