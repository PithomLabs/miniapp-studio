# Patterns from four Fly-deployed miniapps — and what Miniapp Studio must absorb

**Status:** proposal (critique, not a build order).
**Goal:** make Miniapp Studio the best way to write Go miniapps: the author writes
business logic, the framework owns everything else — workflow plumbing, AI robustness,
and security at every layer.
**Direction of fit:** we do NOT adapt the four apps to Studio. We change Studio until
writing each of these apps in it is mostly writing `policy.go` + `steps/` + tests.

## 0. Scope and method

Read end-to-end (READMEs, architecture docs, core modules, tests) in December 2026:

| App | Stack | Shape | Core loop |
|---|---|---|---|
| `airlock-main` | Python, stdlib only, ~1,700 lines, 2 Sprites | Untrusted docs in, filed-or-quarantined out | chamber extract → agent proposes → `policy.decide()` disposes → Box / approval / quarantine |
| `Doppel-main` | Node, zero npm deps, one process | Sketchy code in, verdict + clean output out | Checkpoint Zero → detonate → diff → quarantine → rewind → connector pipeline |
| `station-of-one-main` | Python, jinja2 only | Hourly machine-edited newscast + 24/7 music | 13 named steps, `COMMANDS` registry, fixed-menu failure manager |
| `spriteguard-main` | Python 3.12, stdlib only | Spend-guarding agent | propose → remember → `evaluate()` → receipt |

And Studio itself: `kernel/` (K1–K8, `pgstore`, `minirun`, `kerneltest`, `dryrun`),
`server/`, `cmd/studio`, `Taskfile*.yml`, `plans/miniappspec_v4.md`.
Prior descriptive notes exist at `plans/doppel-main.md` and `plans/spriteguard-main.md`
("how X works"). This document is the inverse: **what Studio must become**.

Caveat: the four apps are Python/Node, Studio is Go. All findings below are stated as
language-agnostic mechanisms with a Go-shaped absorption proposal. Where I cite a file
I did not open line-by-line, the claim comes from that repo's own README/ARCHITECTURE —
flagged as such.

## 1. TL;DR

All four apps independently converged on one thesis:

> **The model proposes; deterministic code disposes. Every refusal is a record.
> Every secret lives outside the blast radius. Every run can be rewound and replayed.**

They each hand-rolled ~14 mechanisms to implement that thesis (Section 2).
Studio's kernel already owns 5 of them durably — and better than any app does
(Section 3). The critique is that Studio owns the *hard distributed-systems* half
(journal, fences, RLS, HMAC envelopes) but **not the half every miniapp author
actually rewrites**: verdict/policy adjudication, typed AI answers with thresholds,
gateway client + tool loop + budgets, canaries, checkpoint/rewind scopes, step
pipelines with repair menus, adversary evals, small-app auth, and evidence records
(Section 4). Until those are framework primitives with conformance tests and a
<500-line golden template, Studio is a platform you deploy *around* miniapps, not a
framework you write them *in*.

## 2. Pattern catalog: what the four apps converged on

### P1. Verdict enums + pure `decide()` — the model's labels can only tighten

- Airlock `ctrl/policy.py:decide()`: `AUTO / APPROVAL / QUARANTINE`. Docstring states
  the contract: the model's `suspicious` flag and confidence can only make the outcome
  stricter. `validate()` rejects malformed proposals to QUARANTINE first.
- SpriteGuard `agent/policy.py:evaluate()`: `ALLOW / WARN / BLOCK`, seven sub-checks,
  worst-wins aggregation (`_RANK`), reason = join of binding checks.
- Station `station/steps/rundown.py:select()`: code applies `Thresholds` to typed
  judgments; "A language model never chooses what airs" (README).
- Doppel: 5-invariant release contract + deterministic risk rules before any LLM
  explanation (per its README).

**Rule:** policy is a pure function `(proposal, evidence, thresholds) -> (verdict, reasons)`.
No I/O, no model calls, no clock except injected. That purity is what makes it testable.

### P2. The only answer path is a closed schema

- Airlock `ctrl/agent.py`: three tools only — `search_memory` (read-only),
  `run_python` (chamber jail), `submit_extraction` (closed enum `doc_type`, required
  fields). "The only way to answer."
- Station: Jev answers five *typed questions with probabilities* per post; code owns
  thresholds (`station/config.py:Thresholds`, consumed by `steps/rundown.py`).
- SpriteGuard manager analogue: `station/manager.py` demands
  `{"action": "<fixed-menu>", "note": "<one sentence>"}` and rejects unknown actions
  to the default.

**Rule:** free text from a model never crosses a decision boundary. Typed struct in,
thresholds in code, verdict out.

### P3. Untrusted-data framing + memory hygiene

- Airlock `ctrl/agent.py:SYSTEM`: document arrives in `<document>` tags, declared
  untrusted; memory hits arrive in `<past_reviews>`; tool output in
  `<untrusted_tool_output>`. `pipeline._remember()` stores only the *reviewer's* note
  plus flattened field values — never doc free text, never the issuer of a rejected
  file ("so an approved document cannot poison memory").
- SpriteGuard: repeat attacks match stored *refusals* (memory of decisions, not of
  attacker text), per README.

**Rule:** tag every untrusted span at the boundary; write memory only from reviewed
decisions.

### P4. Budgets and caps as code, with warn zones

- Airlock: `MAX_LLM_CALLS_PER_DOC`, `MAX_RUN_PYTHON_PER_DOC` (3), daily LLM cap via
  `db.spend_llm_call`, confidence floor 0.85, 8 MB intake cap, 10-page read cap.
- SpriteGuard `agent/policy.py`: $25/tx cap, $100/day, warn zone at 80% (`warn_bps`)
  so near-limit spends route to the owner *before* hitting the wall. Integer cents
  everywhere ("No floats anywhere near money").
- Doppel: per-run timeouts, `MAX_RUNS`, watch limits, output size caps (per README).

**Rule:** every scarce or dangerous resource has a numeric cap enforced outside the
model, and caps have an early-warning band, not a cliff.

### P5. Fail closed, loudly, with the queue halted — never skip forward

- Airlock `ctrl/pipeline.py`: `ensure_clean()` (dirty chamber → one reset → else
  `HALT` + requeue); `reset()` in `finally`; any exception quarantines; review claims
  atomically (`awaiting_approval → filing`) so double-clicks can't double-apply.
- SpriteGuard `agent/guard.py`: unpriced spend-shaped calls → WARN (held, $0 moves);
  unknown recipient with non-empty allowlist → WARN/BLOCK. "Fail closed, never
  silently pass."
- Station `station/manager.py`: unknown manager action → default fallback; manager
  unreachable → default + note. `build.py`: stale-lock recovery, lock always released.
- Doppel `src/server.js`: `try { detonate → diff → quarantine → stage } finally
  { rewind + parity proof }`.

**Rule:** the error path must be the safe state, and the safe state must be visible
(HALT banner, held spend, `repaired`/`failed` run-log entry) — never a silent skip.

### P6. Keys never on the untrusted side; the gateway is the vault

- Airlock: chamber Sprite has **zero connector grants + `deny *` egress**; ctrl holds
  no provider keys either — the Sprites gateway injects them (ARCHITECTURE.md).
- Station `station/gateway.py`: "no key ever exists here and no Authorization header
  is sent"; connector absence is a fail-closed `GatewayError` telling the operator
  what to grant.
- Doppel: payload env built from a literal object, never `process.env` (per README);
  admin token in a 0600 file the isolation layer hides; connector creds live in the
  Fly control plane only.
- Airlock's hard lesson (README): the gateway trusts the *whole Sprite*, and
  `/.sprite/api.sock` is world-writable — so untrusted work gets a *separate Sprite*,
  not a separate process.

**Rule:** enumerate who holds which key (Doppel's README has the table; copy the
habit). Anything the payload can reach must be worthless when stolen.

### P7. Canaries and honeytokens as tripwires, with encoded-exfil detection

- Airlock: root-owned decoy creds, atime checked after every job (the jail can't reset
  atime); canary string in any tool-call argument aborts the run (`ctrl/agent.py`,
  `ctrl/pipeline.py`).
- Doppel: 9 fresh `dplhoney_*` tokens per run; matches after URL/base64/hex decoding
  across stdout, files, and recorded calls, attributed per variable; outputs
  containing a token are quarantined even from `workspace/output/`
  (`src/server.js:quarantineHoneytokenOutputs`, per README).
- Doppel `checkpointEngine.js:BASELINE_FILES`: canary `.bashrc`/`.ssh`/connector-config
  files; any mutation = tampering evidence.

**Rule:** don't just block exfil — *detect the attempt* and make the detection part of
the verdict and the evidence record.

### P8. Checkpoint / rewind as a primitive, verified, always in `finally`

- Doppel `src/checkpointEngine.js`: Checkpoint Zero (full copy + SHA-256 Merkle
  manifest) → run → diff → rewind → manifest parity proof. Native Sprite checkpoints
  reserved for whole-machine restore (`src/spriteControl.js`) since they would kill
  the runner mid-run — a subtlety worth stealing as documentation.
- Airlock: chamber restored to baseline after *every* document; ctrl polls `/health`
  until `dirty: false`.
- Station: checkpoint at `finish`; rebuild replaces `run_log.json` with a fresh log
  (previous kept as `.prev`).

**Rule:** snapshot → mutate → diff → rewind → prove parity. The rewind lives in
`finally`/defer, and "clean" is re-verified, not assumed.

### P9. One pipeline, many entry points (CLI step == build step == API step)

- Station `station/build.py`: "Each step is the same function the CLI runs by hand, so
  a build is exactly the hand steps in a row." `COMMANDS` registry in
  `station/__main__.py` is the single dispatch table for CLI, build, and retry.
- Airlock: `pipeline.process()` driven by the web worker thread *and* `ctrl/cli.py`.
- Doppel: browser, CLI, MCP server, agent hook, cron all talk to one HTTP API
  (`src/server.js`); one serialized cycle function.
- SpriteGuard: `handle(tool, args, task)` behind `demo` / `propose` / `serve`
  (per `plans/spriteguard-main.md`).

**Rule:** the pipeline is one function; UIs are thin adapters. Anything else drifts.

### P10. Serialize shared mutable state at the cheapest correct level

- Airlock: `CHAMBER_LOCK` (one chamber cycle at a time) + `DRILL_LOCK`.
- Doppel `src/server.js:serialize()`: promise chain; "runs share one workspace, so
  cycles are strictly serialized."
- Station `build.py:acquire_lock()`: `O_CREAT|O_EXCL` file lock + stale-age recovery.
- SpriteGuard: lock-guarded SQLite ledger (per its README/plans note).
- Airlock `ctrl/db.py`: one SQLite connection, every query under a lock (per
  ARCHITECTURE.md).

**Rule:** pick the cheapest level that is actually correct (mutex → file lock →
  fenced claim), and make crashes recoverable by rule (stale age, adoption), never by
hand SQL.

### P11. Evidence-first observability: every refusal is a record

- Airlock: `db.event(doc_id, kind, **data)` for intake/extract/llm/run_python/alarms/
  policy/filed/review/remembered/reset — the UI renders the event log per document.
- Station `station/runlog.py`: `RunLog.step(name, tool)` context manager records
  status/counts/seconds/notes; "The control room reads it."
- Doppel: full run record + forensic certificate, report permalinks, per-subject
  badges, behavior-memory vectors (per README).
- SpriteGuard: every verdict *including BLOCK* filed to Box + local receipts dir.
  "A BLOCK is a record, not a log line that scrolls away."

**Rule:** the evidence store is the product surface (control room, report link,
receipt vault) — not an afterthought log. If a decision isn't in the store, it didn't
happen.

### P12. Adversary evals ARE the safety claim (not a feature list)

- SpriteGuard `eval/adversary.py`: 15 attacks through the *real guard*, attacker take
  $0.00, 2 legit controls allowed (so "the guard is not a brick wall"); re-run log in
  `evidence/`; vendored guard passes 56/56 tests (per README).
- Airlock: red-team drill as a **production button** — hostile code runs in the real
  chamber, trips the canary, chamber restores. The drill never reaches model/Box/
  Pinecone, is rate-limited (12/hour), one at a time (`ctrl/web.py`,
  `ctrl/pipeline.py:REDTEAM_SCRIPT`).
- Airlock `tests/test_policy.py`: table-driven decide() tests including adversarial
  OCR confusions (`1T60…`, `lT60…`, lowercase/spaced identifiers) and hostile text.

**Rule:** ship the attack suite with the app, run it against production code paths,
and publish the take ($0.00) — not prose about safety.

### P13. Graceful degradation that labels itself

- Station `gateway.py`: retry on {429, 500, 502, 503, 504, 529} with backoff honoring
  `Retry-After`; network failure → typed `GatewayError`.
- Station `manager.py`: `--tools ""` gives the repair model no tools ("it can answer
  but never act"); model output parsed defensively (regex-extract JSON).
- SpriteGuard: no gateway → mock mode that *labels itself* and never pretends a model
  spoke; Pinecone unreachable → local keyword memory labelled `mock` (per plans note
  + `sprite_agent.py` grep).

**Rule:** degraded modes must be explicit in outputs (`mode: mock`), never silent.
A fallback that lies about provenance is a vulnerability.

### P14. Sleep-aware scheduling + restart recovery

- Airlock `pipeline.keep_awake()`: holds a Sprites Task so ctrl doesn't pause
  mid-document; `web.main()` sweeps `processing → queued`, `filing → awaiting_approval`
  on boot.
- Doppel `src/watches.js`: in-process timer + `POST /api/watches/tick` so any external
  cron can wake the Sprite and run due watches.
- Station: Cloudflare Worker cron → Sprites exec API (GitHub Actions schedule skipped
  slots — documented in `docs/decisions/`); `hold("build")` during builds; lock stops
  overlap.

**Rule:** on Sprites, the scheduler is part of the app: hold-while-working,
wake-from-outside, sweep-on-boot. Document which external cron you chose and why.

### P15. Dependency and size discipline (the meta-pattern)

Airlock: stdlib only. SpriteGuard: stdlib only. Doppel: zero npm deps. Station: one
dep (jinja2). Each app is small enough for one person to audit in an afternoon, and
each README explains the whole security story in one page. **This is not asceticism —
it is the auditability budget.** Every dependency is a standing invitation to the
threat model.

## 3. What Studio already gets right (coverage map)

Credit where due: Studio's kernel owns the *durable distributed-systems* half of the
above better than any of the four apps. The mapping:

| Pattern | Studio's answer | Assessment |
|---|---|---|
| P5 fail-closed, atomic claims | `minirun.DoEffect` (K3 authz → K6 fenced claim → K5 open/begin → attempt → decide → K8 receipt → K4 audit); `EffectUnknownError` forces reconcile-never-blind-retry | Stronger than any app. Keep. |
| P10 serialization + crash recovery | K6 leases with adopt-past-expiry; `Tick`/`TickPolicy` (Await/Lease/MaxDuration separated); `cancel.go`, `lease.go` | Correct and well-factored. The "adoption by rule, never raw SQL" line is exactly P10 grown up. |
| P6 keys outside blast radius | `HandlerCtx` sealed: reflect-asserted to expose no Store/pool/tx (`minirun/context.go`); per-build HMAC envelope; Gateway/agent OS-user separation; RLS enabled+forced; secrets leave Builder Sprites | Genuinely good. The sealed-context idea is P6 applied to framework internals. |
| P11 evidence records | K4 audit + K5 journal + K8 receipts composed in DoEffect; write-path secret sanitization with canary tests; `readyz` schema gate | Good bones. Missing the *product surface* half (see G7). |
| P15 dependency discipline | Kernel is its own module, stdlib + pgx only (`kernel/README.md`: "requiring it adds no Studio dependency, ever") | Exactly right. This matches the zero-dep pattern and must be defended. |
| P9 one pipeline | Taskfile-first ops: tasks orchestrate canonical `studio dev` subcommands, "never reimplement application logic" (`Taskfile.yml`) | Right instinct at the ops layer. Missing at the *miniapp* layer (see G5). |
| P12 evals as claims | `kerneltest` conformance suites: memory + Postgres run the SAME suites; `dryrun` golden-plan harness | Excellent — for kernel. No equivalent exists for miniapp authors (see G6). |
| Transport auth | Headless-only `server/routes.go` (health/readyz/HMAC callback/single-use intake/signed Slack events, JSON 404 catch-all); no session-login surface on Studio itself | Right for Studio-the-control-plane. Miniapps need their own story (see G8). |

So the critique is precise, not sweeping: **Studio hardened the platform and the
primitives, but left the miniapp-authoring layer — the code every app in Section 2
rewrote — almost entirely unowned.** Section 4 lists the gaps in impact order.

## 4. Gaps: constructive critique, ordered by impact

Each item: what every app hand-rolled, what's missing in Studio, and a concrete
absorption proposal with a Go sketch. Kernel additions must respect the
stdlib+pgx-only invariant; anything needing an LLM SDK or HTTP framework belongs in a
userland module, not `kernel/`.

### G1. No policy/verdict primitive — every app invents `decide()` (P1, P2, P4)

**Symptom.** Airlock's `policy.py` (210 lines), SpriteGuard's `policy.py` (216 lines),
Station's `rundown.py` + `Thresholds` are the same idea written three times: pure
adjudication over typed proposals with worst-wins aggregation and numeric thresholds.
K3 `authz` answers a different question ("may actor A do P?"), not "what should happen
to proposal X given evidence E?" Business-policy adjudication has no home.

**Proposal.** A small `policy` package (kernel or userland — pure logic, no store, so
it *could* live in kernel):

```go
// Verdict is closed: ALLOW, REVIEW (route to human), DENY.
type Verdict int // + String, MarshalJSON
type Check struct { Name string; Verdict Verdict; Reason string }
type Evaluation struct { Verdict Verdict; Reason string; Checks []Check }

// WorstWins aggregates sub-checks: DENY > REVIEW > ALLOW.
func WorstWins(checks ...Check) Evaluation
// Zone reports where amount sits against (limit, warnBps): ok | warn | over.
func Zone(amount, limit int64, warnBps int) (Verdict, string)
```

Plus a contract: `Evaluate` functions must be pure (no I/O, no time, no model calls —
enforce by review + a `go vet`-style test that fails on banned imports), and a
table-test scaffold generator (`studio app new --with-policy` emits `policy_test.go`
with allow/review/deny/adversarial rows prefilled). Migrate the spriteguard/airlock
rule shapes (caps, warn zones, allow/block lists, unknown→REVIEW) as worked examples,
not as framework magic.

### G2. No typed-AI-answer path: gateway client + tool loop + budgets (P2, P4, P13)

**Symptom.** Station's `gateway.py` (96 lines: list-cached bases, retry statuses,
`Retry-After` backoff, fail-closed missing-connector error) and Airlock's `agent.py`
tool loop (call caps, per-tool caps, canary scan of args, `<untrusted_tool_output>`
framing) are the minimum viable robust-LLM-call — and every future miniapp will
rewrite them badly. `kernel/retry` is pure backoff with no store and no HTTP; there is
no connector-gateway client, no tool-loop runner, no budget ledger anywhere in Studio.

**Proposal.** A userland `aillib` module (NOT kernel — it does HTTP and JSON):

- `gateway.Client`: `Base(provider)`, `JSON(method, provider, path, body)` —
  Station's `gateway.py` ported, with injectable clock/sleep/transport for tests.
  Missing connector = typed error naming the dashboard grant (fail closed, actionable).
- `toolloop.Runner`: fixed tool set, `MaxCalls`, per-tool call caps, arg scanner hook
  (see G4), mandatory terminal tool (the `submit_extraction` shape: exactly-once
  closed-schema answer), every turn appended to an event sink (see G7).
- `budget.Ledger`: daily/per-run call caps + spend caps with warn zones (P4), backed
  by K6-style claims so two replicas can't double-spend the budget.
- Prompt-framing helpers: `frame.Untrusted(tag, body)` producing the
  `<document>`/`<past_reviews>`/`<untrusted_tool_output>` convention so authors don't
  improvise tag names (P3).

Conformance: a `kerneltest`-style suite running the runner against a scripted fake
model (malformed args, unknown tool, no-submit-within-limit, canary-in-args) that
every miniapp's loop must pass. This is the highest-leverage test asset Studio could
ship.

### G3. No memory-hygiene guard (P3)

**Symptom.** Airlock's `_remember()` rule (reviewed decisions only; never raw doc text;
never rejected issuers) is a three-line comment carrying the entire anti-poisoning
story. Nothing in Studio helps the next author get this right; `secretspan`
sanitizes *secrets*, not *provenance*.

**Proposal.** `memory.WriteReviewed(ctx, entry)` where `entry` must carry
`Provenance: {Verdict, Reviewer, Note}` and the writer *rejects* entries sourced from
unreviewed proposals or raw tool output. Make the safe path (`WriteReviewed`) shorter
than the raw path (`Write`, which requires an explicit `UnsafeReason` string — greppable
in review). Document the Airlock rule verbatim as the package doc.

### G4. No canary/honeytoken primitive (P7)

**Symptom.** Three of four apps plant tripwires (atime canaries, per-run honeytokens,
canary config files) and scan for them in args/outputs/files after decoding. Studio
has nothing: no issuer, no planter, no scanner.

**Proposal.** A `canary` package:

```go
// Issue mints a per-run canary; Plant writes decoy files; Check verifies atime/content.
func Issue() Canary
func (c Canary) ScanText(s string) bool        // raw + base64/hex/URL-decoded match
func (c Canary) ScanArgs(args json.RawMessage) bool
```

Wire `ScanArgs` into the G2 tool loop as a default (abort + verdict DENY + evidence
entry on hit), and `ScanText` into the output-release path (Doppel's quarantine rule:
any staged artifact containing a token is withheld and logged as hostile mutation).
Keep the Doppel subtlety documented: canary values never enter persisted run records
except as truncated previews.

### G5. No step-pipeline runner with repair menus (P9, P10, P13, P14)

**Symptom.** Station's `build.py` (named `STEPS`, one lock, one hold, `on_failure`
fixed-menu repair) + `COMMANDS` registry + `manager.py` (model picks action+note from
a fixed menu; code applies it; unreachable-manager defaults) is the shape every
scheduled miniapp needs. `minirun` has `Tick`/`Batch`/`Cancel`/`DoEffect` — excellent
verbs, but no *pipeline noun*: no named-step runner, no per-step status/counts/notes
record, no CLI-dispatch registry convention, no repair-menu pattern, no hold-while-
working helper, no external-cron tick convention.

**Proposal.**

- `pipeline.Runner`: `steps []Step` where `Step` = the same function the CLI invokes
  (enforce P9 by construction: the CLI and the runner share one registry type).
  Per-step records persisted (Airlock `db.event` / Station `RunLog` shape — see G7).
  `OnFailure(step, err, run) Decision` with a fixed `{retry, skip}`-style menu type;
  skip semantics declared per step (Station's `SKIP_MEANS`); unknown/ unreachable
  decider → declared default + note (fail closed, P5).
- `sprite.Hold(name)` (Airlock `keep_awake` / Station `hold`): Task-hold helper with
  no-op off-Sprite, plus a documented external-cron → tick-endpoint recipe (Doppel
  `/api/watches/tick`, Station's Cloudflare Worker note) including *why* (Sprite
  sleep kills in-process timers).
- Serialization ladder doc + helpers: in-process mutex → `O_EXCL` file lock with
  stale recovery → K6 fenced claim, with a decision table for when to climb. Don't
  force K6 for single-process miniapps; do make K6 the obvious next step.

### G6. No adversary-eval harness for miniapps (P12)

**Symptom.** The strongest pattern in the corpus — SpriteGuard's 15-attack eval with
$0.00 take, Airlock's production drill button — has zero framework support. Studio has
`kerneltest` (kernel conformance) and `dryrun` (golden plans), but a miniapp author
gets no attack-suite scaffold, no drill-endpoint convention, and no guardrail ensuring
drills can't touch prod connectors.

**Proposal.**

- `studio app eval --scaffold` emits `eval/policy_attack_test.go`: table of attacks
  (over-cap, daily-breach, blocklisted, frozen, zero/negative, injection × 2,
  unpriced-shaped, smuggled-in-script, unknown-recipient, warn-zone) plus legit
  controls (the "not a brick wall" test) — i.e. SpriteGuard's 15 rows as the default
  corpus, editable per app. Report format: `attacks_stopped/total, attacker_take,
  controls_allowed` — numbers, not prose.
- `drill` package: `drill.Run(policy, fixtures)` executes the *production* decide path
  with connectors stubbed and asserts zero prod-connector calls (Airlock's "drill never
  reaches the model, Box or Pinecone" as an enforced invariant, not a hope).
  Document the rate-limit + one-at-a-time + keep-latest-only conventions from
  `ctrl/web.py:public_drill_allowed` for prod drill buttons.
- Shared adversarial fixture corpus (OCR confusions, paraphrased injections,
  encoded-exfil strings) that all miniapps run — the P12 analogue of `kerneltest`.

### G7. Evidence records exist but have no product contract (P11)

**Symptom.** K4/K5/K8 persist audit/journal/receipts — but each app still hand-rolled
its *read* side: Airlock's per-doc event log UI, Station's control room over
`RunLog`, Doppel's report permalinks + badges, SpriteGuard's Box receipts. Studio
retired its own UI (headless), which is fine for Studio — but miniapps still need the
control-room shape, and without a standard run-record schema every miniapp invents
`db.event`/`RunLog`/run-record again, incompatible with the others.

**Proposal.** Define the miniapp run-record schema (run id, step/tool entries with
status/counts/seconds/notes, verdict + reasons, model usage, canary outcomes,
artifact refs) as a versioned contract, with:

- a writer used by the G5 runner and G2 loop (one call per step/turn — as easy as
  Station's `with log.step(...)`),
- a JSON rendering convention + a minimal static report template (Doppel's permalink
  report as the model) so every miniapp gets drill-down evidence pages for free,
- the SpriteGuard rule as law: **refusals are records** — DENY/REVIEW verdicts persist
  with the same fidelity as ALLOW, including reason strings and triggering check names.

### G8. No small-app auth story for miniapps (P6 web half)

**Symptom.** Airlock `ctrl/web.py` (219 lines) is a complete small-app auth story:
HMAC-signed password cookie (`HttpOnly; Secure; SameSite=Strict`), `X-Airlock: 1`
CSRF header on POSTs, CSP/`nosniff`/`no-store` headers, request size caps, login
rate-limit via sleep, public-readonly mode with drill rate limits. Studio's server is
headless-only — correct for the control plane, but miniapps serve browsers, and each
will now hand-roll `web.py` with fresh mistakes.

**Proposal.** Miniapp HTTP middleware (userland): HMAC session cookies, CSRF-header
check, security headers, body-size caps, per-IP rate limiting, and an explicit
public-demo mode (`PublicReadOnly` + allowlisted safe actions + rate budget) matching
Airlock's semantics. If Studio won't own a UI framework, it should at least own the
auth-and-headers layer every miniapp UI sits behind.

### G9. The long tail of unowned micro-plumbing (P4, P10, P14)

**Symptom.** Across the four apps, the same ~50-line helpers recur: intake validation
(extension allowlist, size cap, SHA-256, filename sanitize — Airlock `intake()`,
Doppel input-path regex + runId charset), atomic file writes (Doppel
`writeJsonAtomic`, Station `runs.write_json`), restart sweeps
(`processing → queued`), single-flight drill guards, ID formats. None is hard; all are
easy to get slightly wrong (path traversal via filename, partial-write corruption,
double-apply on retry).

**Proposal.** A `miniapp` stdlib package of boring helpers: `intake.Validate(name,
size, allowExt)`, `store.WriteAtomic`, `ids.NewRunID`, `singleflight.Guard`, restart-
sweep recipe on top of K6 claims. Success metric: the next miniapp's diff contains
zero hand-rolled versions of these (enforce by code review checklist, not by magic).

### G10. The complexity-asymmetry risk (P15 vs. Studio's surface)

**Symptom — the deepest critique.** Each deployed app is 1.7k–4k lines, zero-dep, and
auditable in an afternoon with a one-page README security story. Studio's kernel alone
(K1–K8 + pgstore + minirun + kerneltest + dryrun), plus `server/`, plus ~60 files in
`cmd/studio`, plus ~200 files in `plans/`, is orders of magnitude more machinery than
any miniapp it will host. A framework that costs more to learn and audit than the app
it hosts will be routed around: authors will copy-paste `policy.py` instead of
learning K3/K5/K6/K8.

**Proposals (process, not code):**

1. **Golden-path template <500 lines.** One `studio app new` template implementing
   propose → typed-answer → `decide()` → receipt + table tests + attack eval, green
   out of the box. If the template exceeds 500 lines of author-visible code, the
   framework — not the template — is wrong.
2. **Docs layering.** `plans/` (~200 files) is an archive, not a learning surface.
   Ship three layers: 5-minute quickstart → per-primitive guides (one page each, with
   the threat-model table) → `plans/` as history. Every guide opens with "what you no
   longer hand-roll" (the G1–G9 list).
3. **Defend the kernel's stdlib+pgx-only invariant** (`kernel/README.md`). It is the
   Go expression of P15. LLM SDKs, HTTP routers, and template engines stay in
   userland modules forever.
4. **"Time to first governed miniapp" as the top framework metric**, measured on a
   new engineer, quarterly. Second metric: lines of non-business code per miniapp
   (target: trending to the template floor).
5. **Anti-generality rule:** a new kernel primitive ships only when it replaces ≥2
   hand-rolled copies in real miniapps (cite them). The G1–G9 list above clears this
   bar four times over; future additions must clear it too.

## 5. Suggested absorption roadmap

Phased by leverage (security value × repetition killed), each phase independently
shippable with conformance tests + a worked example ported from one of the four apps:

| Phase | Ships | Kills the rewrite of | Proves itself by |
|---|---|---|---|
| P0 — decide + eval | G1 `policy` (verdicts, worst-wins, zones, purity contract, table-test scaffold) + G6 attack-eval scaffold + shared fixture corpus | `policy.py` × 2, `rundown.py` thresholds, `tests/test_policy.py`, `eval/adversary.py` | SpriteGuard's 15 attacks + Airlock's decide tables run as Go tests against the framework types |
| P1 — robust AI calls | G2 `gateway` + `toolloop` + `budget` + `frame` (+ conformance suite vs. scripted fake model) | `gateway.py`, `agent.py`, `connectorsPipeline` discovery, `db.spend_llm_call` | Airlock's agent loop re-expressed: same caps/framing, half the code, fake-model suite green |
| P2 — tripwires + pipelines | G4 `canary` + G5 `pipeline` + `sprite.Hold` + serialization ladder | canary/honeytoken code × 3, `build.py` + `manager.py` + `COMMANDS`, `keep_awake`, lock helpers | Station's build + one Doppel cycle running on the runner with identical run records |
| P3 — evidence + auth + tail | G7 run-record contract + report template, G8 miniapp auth middleware, G9 stdlib micro-plumbing | `db.event`/`RunLog`/run-record × 4, `web.py` auth, intake/atomic/ID helpers | A new miniapp's control-room page + login + intake with zero hand-rolled plumbing |
| P4 — template + docs | G10 golden template (<500 lines), layered guides, framework metrics dashboard | The learning cliff itself | A new engineer ships a governed miniapp in a day; non-business LOC at template floor |

Explicit non-goals (things Studio should NOT absorb): model selection/prompts (app
business logic), per-app threshold values (config, not framework), whole-machine
Sprite checkpoints (document the Doppel subtlety, don't wrap it), Box/Pinecone
domain schemas (app-owned).

## 6. How to know it's working (acceptance for this critique)

1. Each P0–P3 primitive cites the ≥2 hand-rolled copies it replaced (file + lines).
2. The golden template stays <500 author-visible lines while passing policy tables +
   attack eval + fake-model loop suite.
3. A "second implementation" test: reimplement one app's core (e.g. SpriteGuard's
   guard) on Studio primitives and diff non-business LOC before/after — target ≥60%
   reduction with identical verdicts on the shared attack corpus.
4. No new kernel dependency, ever (CI gate on `kernel/go.mod`: stdlib + pgx only).
5. `plans/patterns.md` stays current: each absorption PR updates the coverage map in
   Section 3 (pattern → Studio answer) until Section 4 is empty.

## Appendix A. File index (where each pattern lives)

**Airlock** (`/home/chaschel/Documents/go/airlock-main`):
`ctrl/policy.py` (P1), `ctrl/agent.py` (P2, P3), `ctrl/pipeline.py` (P5, P8–P10, P14),
`ctrl/web.py` (P6 web, P12 drill, P14 sweep), `ctrl/chamber.py` + `chamber/worker.py`
(P6–P8, per ARCHITECTURE.md), `ctrl/db.py` (P10–P11, per ARCHITECTURE.md),
`tests/test_policy.py` (P12), `ARCHITECTURE.md` (threat model), `README.md` (two-Sprite
rationale).

**Doppel** (`/home/chaschel/Documents/go/Doppel-main`):
`src/server.js` (P5 finally-rewind, P9–P10 serialize, P7 quarantine, P6 token custody),
`src/checkpointEngine.js` (P8 manifest+parity, P7 baseline canaries),
`src/sandboxDetonator.js` (P6 fresh env, P7 honeytokens+shims, per README),
`src/isolation.js` (probed isolation ladder, per README), `src/watches.js`
(behavior fingerprint + tick wake), `src/store.js` (atomic JSON), `src/spriteControl.js`
(whole-machine checkpoints), `src/connectorsPipeline.js` (gateway discovery + stages,
per README).

**Station** (`/home/chaschel/Documents/go/station-of-one-main`):
`station/build.py` (P9–P10, P14), `station/__main__.py:COMMANDS` (P9),
`station/gateway.py` (P6, P13), `station/manager.py` (P2 fixed-menu, P5 defaults, P13
no-tool model), `station/runlog.py` (P11), `station/steps/rundown.py` (P1–P2),
`station/steps/judge.py` (typed probabilities), `station/sprite.py` (hold),
`station/config.py` (thresholds), `docs/decisions/` (why-docs: cron choice, player,
photos — a habit worth copying).

**SpriteGuard** (`/home/chaschel/Documents/go/spriteguard-main`):
`agent/policy.py` (P1, P4 integer cents + warn zones), `agent/guard.py` (P5
fail-closed spend detection + script gate), `agent/sprite_agent.py` (P9 `handle()`,
P13 labelled mock), `eval/adversary.py` + `evidence/` (P12, per README),
`agent/connectors.py` + `agent/memory.py` (gateway use + decision memory, per plans
note).

**Studio** (`/home/chaschel/Documents/go/miniapp-studio`):
`kernel/README.md` (K1–K8 map + stdlib-only invariant), `kernel/minirun/{effect,
tick,context}.go` (P5/P10/P6), `kernel/{authz,journal,idempotency,receipts,audit}/`
+ `pgstore/` (durable P5/P10/P11), `kernel/kerneltest/` + `dryrun/` (P12-for-kernel),
`server/routes.go` (headless transport auth), `secretspan/` (write-path sanitization),
`Taskfile.yml` (P9-at-ops-layer), `plans/miniappspec_v4.md` (app spec),
`plans/doppel-main.md` + `plans/spriteguard-main.md` (prior descriptive notes).


