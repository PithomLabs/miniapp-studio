# Patterns from five Fly-deployed miniapps — and what Miniapp Studio must absorb

**Status:** proposal (critique, not a build order). Revision 2: adds Hearth.
**Goal:** make Miniapp Studio the best way to write Go miniapps: the author writes
business logic, the framework owns everything else — workflow plumbing, AI robustness,
and security at every layer.
**Direction of fit:** we do NOT adapt the five apps to Studio. We change Studio until
writing each of these apps in it is mostly writing `policy.go` + `steps/` + tests.

**What changed from `plans/patterns.md`:** Hearth (`Hearth-main`, the largest of the
five: ~23k-line Python backend + no-build web client) was read end-to-end and
consolidated where net-valid. It confirms P1–P14, forces a nuance on P15 (size
discipline), and contributes twelve new patterns (P16–P27: approval lifecycle, effect
classification, untrusted-evidence escalation, HTTP boundary, worker pools,
claim-then-deliver scheduler, undo/restore barrier, status/stale, model routing,
skills-as-playbooks, automation safety, evidence culture). Gaps grow from G1–G10 to
G1–G12; the roadmap and acceptance criteria are updated accordingly.

## 0. Scope and method

Read end-to-end (READMEs, architecture/security docs, core modules, tests) in
December 2026:

| App | Stack | Shape | Core loop |
|---|---|---|---|
| `airlock-main` | Python, stdlib only, ~1,700 lines, 2 Sprites | Untrusted docs in, filed-or-quarantined out | chamber extract → agent proposes → `policy.decide()` disposes → Box / approval / quarantine |
| `Doppel-main` | Node, zero npm deps, one process | Sketchy code in, verdict + clean output out | Checkpoint Zero → detonate → diff → quarantine → rewind → connector pipeline |
| `station-of-one-main` | Python, jinja2 only | Hourly machine-edited newscast + 24/7 music | 13 named steps, `COMMANDS` registry, fixed-menu failure manager |
| `spriteguard-main` | Python 3.12, stdlib only | Spend-guarding agent | propose → remember → `evaluate()` → receipt |
| `Hearth-main` | Python (~23k lines `hearth/`), no-build Preact client | Full personal-agent workspace: chat, skills, approvals, timeline, memory, scheduler, automations, voice | turn → route → tools (+workers) → classify → approve → execute → receipt/undo |

And Studio itself: `kernel/` (K1–K8, `pgstore`, `minirun`, `kerneltest`, `dryrun`),
`server/`, `cmd/studio`, `Taskfile*.yml`, `plans/miniappspec_v4.md`.
Prior descriptive notes exist at `plans/doppel-main.md` and `plans/spriteguard-main.md`
("how X works"). This document is the inverse: **what Studio must become**.

Caveat: the five apps are Python/Node, Studio is Go. All findings below are stated as
language-agnostic mechanisms with a Go-shaped absorption proposal. Where I cite a file
I did not open line-by-line, the claim comes from that repo's own README/docs —
flagged as such.

## 1. TL;DR

All five apps independently converged on one thesis:

> **The model proposes; deterministic code disposes. Every refusal is a record.
> Every secret lives outside the blast radius. Every run can be rewound and replayed.**

They each hand-rolled ~27 mechanisms to implement that thesis (Section 2).
Studio's kernel already owns 5 of them durably — and better than any app does
(Section 3). The critique is that Studio owns the *hard distributed-systems* half
(journal, fences, RLS, HMAC envelopes) but **not the half every miniapp author
actually rewrites**: verdict/policy adjudication, human approval lifecycles, typed AI
answers with thresholds, gateway client + tool loop + budgets, canaries,
checkpoint/rewind scopes, step pipelines with repair menus, worker pools, scheduler
delivery journals, adversary evals, HTTP boundary discipline, small-app auth, and
evidence records (Section 4). Until those are framework primitives with conformance
tests and a <500-line golden template, Studio is a platform you deploy *around*
miniapps, not a framework you write them *in*.

Hearth sharpens this critique in both directions. It is the existence proof that the
patterns scale to a full workspace (approvals, workers, scheduler, undo, skills,
automations — all governed). It is also the cost-of-non-absorption exhibit: with no
framework to absorb them, the mechanisms accrete into a 23k-line backend with a 2,434-
line `agent.py` — and Hearth's own design review (finding D07) records the team
extracting the duplicated tool loop into shared code after the fact. **The framework's
job is to make D07 unnecessary by shipping the shared code first.**

## 2. Pattern catalog: what the five apps converged on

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
- Hearth `hearth/approvals.py:needs_approval()`: multi-category match with
  any-ask-wins (`any(policy[state][item] == "ask" ...)`), plus forced-ask in scheduled
  runs and untrusted-evidence turns (P18).

**Rule:** policy is a pure function `(proposal, evidence, thresholds) -> (verdict, reasons)`.
No I/O, no model calls, no clock except injected. That purity is what makes it testable.

### P2. The only answer path is a closed schema

- Airlock `ctrl/agent.py`: three tools only — `search_memory` (read-only),
  `run_python` (chamber jail), `submit_extraction` (closed enum `doc_type`, required
  fields). "The only way to answer."
- Station: Jev answers five *typed questions with probabilities* per post; code owns
  thresholds (`station/config.py:Thresholds`, consumed by `steps/rundown.py`).
- Station `station/manager.py`: demands `{"action": "<fixed-menu>", "note": "<one
  sentence>"}` and rejects unknown actions to the default.
- Hearth: worker assignments validated to `{title, instructions, tools?}` with length
  caps and tool-subset rules (`hearth/workers.py:validate_tasks`); skill front matter
  validated to exactly `{name, description, when_to_use, tools}` (+`tags`)
  (`hearth/skills.py:parse`); automation prompts run with tools disabled and return
  structured results (per docs).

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
- Hearth `hearth/tool_calls.py:result_message()`: successful recall/search/browser/
  gateway/artifact/worker results are tagged `{"untrusted": True}` and flip the turn's
  `untrusted_evidence` flag; mail/memory excerpts, attachments, web results, and worker
  findings are "reference data outside the model's system instructions"
  (`docs/security.md`). Nightly memory review proposes dedup/contradiction fixes for
  human decision rather than auto-merging (per README).

**Rule:** tag every untrusted span at the boundary; write memory only from reviewed
decisions. Hearth adds the enforcement half: the tag *changes policy* (P18).

### P4. Budgets and caps as code, with warn zones

- Airlock: `MAX_LLM_CALLS_PER_DOC`, `MAX_RUN_PYTHON_PER_DOC` (3), daily LLM cap via
  `db.spend_llm_call`, confidence floor 0.85, 8 MB intake cap, 10-page read cap.
- SpriteGuard `agent/policy.py`: $25/tx cap, $100/day, warn zone at 80% (`warn_bps`)
  so near-limit spends route to the owner *before* hitting the wall. Integer cents
  everywhere ("No floats anywhere near money").
- Doppel: per-run timeouts, `MAX_RUNS`, watch limits, output size caps (per README).
- Hearth `hearth/workers.py`: per-worker 75 s from queue, ≤4 tool calls, ≤5 model
  rounds, 2,048 output tokens/round, batch ≤6, pool cap 1–6; uploads 20 MiB/file,
  8 MiB audio; JSON bodies 24 KB; skill Markdown 12 KB; chat search `q` 2–200 chars;
  result previews 12 KB; parent context 128 KB (P24).

**Rule:** every scarce or dangerous resource has a numeric cap enforced outside the
model, and caps have an early-warning band, not a cliff. Hearth shows the corollary:
caps compose — per-tool, per-worker, per-turn, per-day — and each layer has its own
number.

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
- Hearth: a tool with no approval policy *raises* (`approvals.py:classify` end:
  "This tool has no approval policy") — unclassifiable tools don't run; unknown
  gateway routes get all categories (P17); restore barrier blocks restores that could
  erase delivery evidence (P21); unconfirmed provider outcomes say "verify with the
  provider before requesting again," never auto-retry (per docs).

**Rule:** the error path must be the safe state, and the safe state must be visible
(HALT banner, held spend, `repaired`/`failed` run-log entry) — never a silent skip.
Hearth's addition: **the absence of a policy is itself a deny.**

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
- Hearth: provider credentials supplied by the gateway; connector settings select
  connection IDs only; scheduler/proactivity ticks require a separate tick token;
  share-service publish/revoke requires a publisher credential; signed reminder links
  are occurrence-bound capabilities, not sessions (P26; `docs/architecture.md`,
  `hearth/reminders.py`).

**Rule:** enumerate who holds which key (Doppel's README has the table; copy the
habit). Anything the payload can reach must be worthless when stolen. Hearth's
addition: separate credentials per plane (edge auth, tick token, publisher
credential, capability links) so one leak doesn't cross planes.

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
- Hearth: no canary primitive — and its design review says so honestly: finding D11
  ("Secrets and retention") is **Deferred**, citing "broader synthetic secret
  canaries" as remaining work (`DESIGN-REVIEW.md`). The gap is acknowledged, not
  accidental.

**Rule:** don't just block exfil — *detect the attempt* and make the detection part of
the verdict and the evidence record. Hearth's contribution here is negative but
valuable: it shows what happens without the primitive (a deferred finding), which
strengthens the case for framework ownership (G4).

### P8. Checkpoint / rewind as a primitive, verified, always in `finally`

- Doppel `src/checkpointEngine.js`: Checkpoint Zero (full copy + SHA-256 Merkle
  manifest) → run → diff → rewind → manifest parity proof. Native Sprite checkpoints
  reserved for whole-machine restore (`src/spriteControl.js`) since they would kill
  the runner mid-run — a subtlety worth stealing as documentation.
- Airlock: chamber restored to baseline after *every* document; ctrl polls `/health`
  until `dirty: false`.
- Station: checkpoint at `finish`; rebuild replaces `run_log.json` with a fresh log
  (previous kept as `.prev`).
- Hearth `hearth/checkpoints.py`: dual backends behind one interface — local snapshots
  of `live/` (dev) and `sprite-env checkpoints` (prod). Local restore is atomic with
  rollback: stage the snapshot, rename `live/` aside, rename staged into place, and on
  `OSError` rename the backup back. Checkpoint IDs are format-validated before use
  (32-hex local, `vN...` Sprite).

**Rule:** snapshot → mutate → diff → rewind → prove parity. The rewind lives in
`finally`/defer, and "clean" is re-verified, not assumed. Hearth adds: the restore
itself must be atomic (never a half-restored `live/`), and native whole-machine
restore needs a *barrier* when evidence lives inside the snapshot (P21).

### P9. One pipeline, many entry points (CLI step == build step == API step)

- Station `station/build.py`: "Each step is the same function the CLI runs by hand, so
  a build is exactly the hand steps in a row." `COMMANDS` registry in
  `station/__main__.py` is the single dispatch table for CLI, build, and retry.
- Airlock: `pipeline.process()` driven by the web worker thread *and* `ctrl/cli.py`.
- Doppel: browser, CLI, MCP server, agent hook, cron all talk to one HTTP API
  (`src/server.js`); one serialized cycle function.
- SpriteGuard: `handle(tool, args, task)` behind `demo` / `propose` / `serve`
  (per `plans/spriteguard-main.md`).
- Hearth: parent chat and workers share one tool-call module (`hearth/tool_calls.py`:
  "shared by chat and workers") — but only after design-review finding D07 ("Agent
  size and duplicate tool loops") forced the extraction (`DESIGN-REVIEW.md`, Run 52).
  The duplication happened first; the review caught it; the extraction fixed it.

**Rule:** the pipeline is one function; UIs are thin adapters. Anything else drifts.
Hearth's D07 is this rule's in-vivo proof: without a framework owning the shared
path, even a disciplined team duplicates it and pays a review cycle to reunify.

### P10. Serialize shared mutable state at the cheapest correct level

- Airlock: `CHAMBER_LOCK` (one chamber cycle at a time) + `DRILL_LOCK`.
- Doppel `src/server.js:serialize()`: promise chain; "runs share one workspace, so
  cycles are strictly serialized."
- Station `build.py:acquire_lock()`: `O_CREAT|O_EXCL` file lock + stale-age recovery.
- SpriteGuard: lock-guarded SQLite ledger (per its README/plans note).
- Airlock `ctrl/db.py`: one SQLite connection, every query under a lock (per
  ARCHITECTURE.md).
- Hearth: `state.lock` coordinates file writes across threads *and processes*; email
  delivery uses a dedicated cross-process lock with retry state; per-thread FIFO
  queues serialize turns within a thread while threads run concurrently
  (`DESIGN-REVIEW.md`, `docs/architecture.md`).

**Rule:** pick the cheapest level that is actually correct (mutex → file lock →
fenced claim), and make crashes recoverable by rule (stale age, adoption), never by
hand SQL. Hearth's per-thread FIFO is the refined form: serialize where state is
shared (a thread), parallelize where it isn't.

### P11. Evidence-first observability: every refusal is a record

- Airlock: `db.event(doc_id, kind, **data)` for intake/extract/llm/run_python/alarms/
  policy/filed/review/remembered/reset — the UI renders the event log per document.
- Station `station/runlog.py`: `RunLog.step(name, tool)` context manager records
  status/counts/seconds/notes; "The control room reads it."
- Doppel: full run record + forensic certificate, report permalinks, per-subject
  badges, behavior-memory vectors (per README).
- SpriteGuard: every verdict *including BLOCK* filed to Box + local receipts dir.
  "A BLOCK is a record, not a log line that scrolls away."
- Hearth: Timeline records tool activity, approvals, decisions, and outcomes; every
  approval persists a decision *and* an execution receipt "to guard against repeat
  approval"; automation runs (including hourly-limit skips) are Timeline entries;
  worker snapshots restore the Workers card after reload and yield one Timeline entry
  per worker (`docs/approvals-and-tasks.md`, `docs/architecture.md`).

**Rule:** the evidence store is the product surface (control room, report link,
receipt vault) — not an afterthought log. If a decision isn't in the store, it didn't
happen. Hearth's receipts add idempotency to evidence: the record is what prevents
the second approval.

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
- Hearth: `tests/test_untrusted_content.py` (Run 50 fixtures: AgentMail inbox, Exa,
  Browserbase, imported mail in later chats, worker consuming tool results),
  `tests/test_http_boundaries.py` (Run 55), `tests/test_worker_faults.py` (Run 53:
  queue/start/finish faults), `tests/test_reminder_delivery.py`, plus per-run
  verification logs in `docs/run-NN.md` and a QA report with a 90-second demo script
  (`QA-REPORT.md`).

**Rule:** ship the attack suite with the app, run it against production code paths,
and publish the take ($0.00) — not prose about safety. Hearth extends the rule from
*policy* attacks to *fault* attacks: storage failures mid-worker-lifecycle are
adversaries too, with regression tests to prove the lifecycle survives them.

### P13. Graceful degradation that labels itself

- Station `gateway.py`: retry on {429, 500, 502, 503, 504, 529} with backoff honoring
  `Retry-After`; network failure → typed `GatewayError`.
- Station `manager.py`: `--tools ""` gives the repair model no tools ("it can answer
  but never act"); model output parsed defensively (regex-extract JSON).
- SpriteGuard: no gateway → mock mode that *labels itself* and never pretends a model
  spoke; Pinecone unreachable → local keyword memory labelled `mock` (per plans note
  + `sprite_agent.py` grep).
- Hearth: Mock brain is explicit and pinnable (`Settings → Brain`); Box recall retains
  cached sources on refresh failure and marks views **Stale** after two consecutive
  failures (P23); automation email summaries degrade to Inbox handoff for scheduled
  workers; worker fault paths surface *sanitized* errors (never raw tracebacks to the
  model or user).

**Rule:** degraded modes must be explicit in outputs (`mode: mock`), never silent.
A fallback that lies about provenance is a vulnerability. Hearth's sanitized-error
rule is the sharp edge: degradation must not leak internals while degrading.

### P14. Sleep-aware scheduling + restart recovery

- Airlock `pipeline.keep_awake()`: holds a Sprites Task so ctrl doesn't pause
  mid-document; `web.main()` sweeps `processing → queued`, `filing → awaiting_approval`
  on boot.
- Doppel `src/watches.js`: in-process timer + `POST /api/watches/tick` so any external
  cron can wake the Sprite and run due watches.
- Station: Cloudflare Worker cron → Sprites exec API (GitHub Actions schedule skipped
  slots — documented in `docs/decisions/`); `hold("build")` during builds; lock stops
  overlap.
- Hearth: installer registers web + scheduler services; both claim due reminders
  under the workspace lock; tick returns after *claims*, delivery runs in background;
  external tick wakes the Sprite with browsers closed; scheduler catches up once after
  sleep; startup reconciles journaled delivery receipts; interrupted workers marked
  failed on restart (`docs/architecture.md`, `docs/approvals-and-tasks.md`).

**Rule:** on Sprites, the scheduler is part of the app: hold-while-working,
wake-from-outside, sweep-on-boot. Document which external cron you chose and why.
Hearth's refinement: separate *claim* (fast, under lock, tick returns) from
*delivery* (slow, outside lock, journaled) — the tick endpoint never waits on a
provider (P21).

### P15. Dependency and size discipline (the meta-pattern) — with Hearth's nuance

Airlock: stdlib only. SpriteGuard: stdlib only. Doppel: zero npm deps. Station: one
dep (jinja2). Each is small enough for one person to audit in an afternoon, and each
README explains the whole security story in one page. **This is not asceticism —
it is the auditability budget.**

Hearth is the counterexample that proves the rule's cost function: a full workspace
(chat, voice, office docs, browser QA) pulls in real deps (`requirements.txt`:
Pillow, lxml, openpyxl, playwright, …) and ~23k backend lines — and its own D07
finding shows the resulting duplication tax. The nuance for Studio: the discipline
applies to the **trust core** (policy, boundary, journal, auth), not to feature
surface. Hearth's trust core (`approvals.py`, `tool_calls.py`, `http_requests.py`,
`checkpoints.py`, `delivery_journal.py`) is small, strict, and heavily tested; the
bulk is features. **The framework's job is to keep every app's trust core small by
owning it** — which is exactly the G1–G12 list.

### P16. Human approval lifecycle: categories, policies, expiry, receipts (new, Hearth)

P1 covers code adjudication; Hearth contributes the *human* half, the most complete
in the corpus (`hearth/approvals.py`, `docs/approvals-and-tasks.md`):

- **Categories as the unit of policy:** Send, Spend, Publish, Delete, Skills, Create
  goals — each `ask` (default) or `allow`. Multi-category actions need review if *any*
  category asks. Read and local tools are explicitly classified as no-approval, so the
  default-deny surface is enumerated, not assumed (`READ_TOOLS`, `LOCAL_TOOLS`,
  `DELETE_TOOLS`).
- **Executable proposals:** cards show target + preview (recipients, subject, body),
  support Edit-where-allowed, Approve/Decline, 24-hour expiry, and schedule previews
  with Confirm for recurring tasks.
- **Decision + execution receipts** persist per approval "to guard against repeat
  approval" — the receipt is the idempotency key for human decisions (P11).
- **Policy changes are transactional:** `approvals.settings()` updates policy +
  approval-preference note + catalog atomically with rollback on `OSError` — a human
  never sees a half-applied policy change.

**Rule:** human approval is a lifecycle (classify → propose → edit → decide → expire →
receipt → execute-once), not a boolean. The receipt closes the loop: without it, a
retry or a double-click re-asks or double-executes.

### P17. Effect classification with a conservative default (new, Hearth)

`hearth/approvals.py:connector_effects()` classifies *arbitrary* gateway requests
(provider, method, path, body) into effect categories — and its structure is the
pattern: safe methods return only spend-if-paid; known routes get narrow effects
(AgentMail `/send` → send; Box shared-link/collaboration → send+public; Slack
`chat.postMessage` → send+public); **everything else returns all categories**
(line 85: `return set(CONNECTOR_CATEGORIES)`), with the comment "The raw gateway
cannot infer the behavior of an arbitrary endpoint." DELETE on non-Box providers
likewise yields everything. Browse sessions with write steps yield everything; pure
reads yield spend only.

**Rule:** classify what you know narrowly; classify what you don't know as
*everything*. An unknown effect must trigger every policy, not none. (Compare P5's
"absence of policy is a deny" — this is its classification twin.)

### P18. Untrusted-evidence escalation + tool-less runs (new, Hearth)

Hearth closes the loop P3 leaves open: the `untrusted` tag *changes enforcement*
(`hearth/tool_calls.py:result_message`, `docs/security.md`):

- Any successful recall/search/browser/gateway/artifact/worker result flips the turn's
  `untrusted_evidence` flag.
- In flagged turns, approval-category actions require confirmation **even with "Allow
  without asking"** — the user's standing permission is suspended for the contaminated
  turn.
- In flagged turns, a raw gateway request in the Send category must match a gateway
  command the user entered directly *in the current turn* — the model cannot launder
  a send through retrieved text.
- Email recipients are restricted to user-entered (recent chat), saved delivery
  recipients, or approved-task instructions — never to addresses found in retrieved
  content.
- Inbox classification and email-triggered summaries run with an **empty tool list**
  (Station's `--tools ""` idea, generalized: the model may read and judge, never act).

**Rule:** provenance must be enforceable, not decorative. A turn that touched
untrusted data runs under stricter policy for its remainder, and classification-only
models get zero tools. (Hearth honestly defers *persistent* provenance across
summaries — `docs/security.md` — which is the correct residual to name.)

### P19. HTTP boundary as code: registry, strict shapes, layered auth (new, Hearth)

Hearth's HTTP boundary (`hearth/http_requests.py`, `hearth/http_routes.py`, `hearth/
server.py`, `docs/architecture.md`, Run 55) is the strictest in the corpus and a
direct template for G12:

- **Route registry:** every method+path pair declared; unknown path → 404; known path
  + wrong method → 405 with `Allow`. No accidental surface.
- **Declared writes:** each write route declares body format, schema, and byte limit.
  JSON routes require a UTF-8 object, reject duplicate keys (`unique_fields`) and
  undeclared fields (`JSONShape`: required ⊆ keys ⊆ all). Invalid framing/fields →
  400; oversize → **413 before the body is read** (length checked from headers first).
- **Layered auth:** Sprite edge auth for the workspace + origin/Fetch-Metadata checks
  on browser writes and SSE + separate tick token for scheduler/proactivity routes +
  publisher credential for the share service + signed expiring capability links for
  reminder actions (P26).
- **Degraded-mode routing:** during filesystem restore, only static assets, `/health`,
  `/api/status`, `/api/state`, `/api/home` serve; everything else → 503 with
  `Retry-After: 2` *after* auth checks (no auth oracle in the status code).
- **Per-route operability:** the `Route` dataclass carries `lock_timeout`,
  `during_restore`, `tick_token`, `storage_error` — operability is route metadata, not
  scattered conditionals.

**Rule:** the HTTP boundary is a declaration (routes, shapes, limits, auth, degraded
behavior), validated mechanically, with auth checked before availability is
reported. Hearth's `tests/test_http_boundaries.py` + `tests/test_edge_auth.py` prove
it by regression, not by review.

### P20. Bounded parallel delegation: worker pools with budgets (new, Hearth)

`hearth/workers.py` + `docs/architecture.md` ("Parallel workers") is the corpus's only
parallel-agent pattern, and it is careful where it matters:

- One batch of ≤6 independent assignments per turn; a shared thread pool serves all
  chats and recurring tasks in queue order; user cap 1–6 (default 4).
- Each worker: separate model conversation + tool state, tools inherited from the
  parent (including the skill allowlist) with optional narrower per-assignment lists,
  75 s from queue, ≤4 tool calls, ≤5 model rounds, 2,048 output tokens/round. The
  parent receives structured findings in assignment order and writes the final reply.
- Workers pause on the normal approval card (which names the worker); scheduled
  workers hand approval to the task's Inbox notification; **Stop withdraws pending
  proposals** and prevents subsequent steps.
- Lifecycle fault-tested (`tests/test_worker_faults.py`, Run 53): queue/start persist
  status *before* registering or reserving slots; finish releases the slot and wakes
  waiters **even if the terminal write fails**; reconciliation reloads the last
  durable snapshot and withdraws orphaned approvals; restart marks interrupted workers
  failed. A storage failure ends the assignment with a sanitized error — never a
  wedged pool slot.

**Rule:** parallel delegation needs four things: per-worker budgets (time, tools,
rounds, tokens), tool-subset inheritance, stop-means-withdraw, and a lifecycle that
releases resources on every path including storage failure. The last one is what most
implementations miss; Hearth tests it.

### P21. Claim-then-deliver scheduler + out-of-snapshot journal + restore barrier (new, Hearth)

Hearth's scheduler (`hearth/scheduler.py`, `hearth/reminders.py`, `hearth/
delivery_journal.py`, `docs/approvals-and-tasks.md`) is P8+P10+P14 at their most
sophisticated — and the sharpest comparator for Studio's `minirun`:

- **Claim, then deliver:** web + standalone schedulers claim due occurrences under
  one workspace lock; the tick endpoint returns after claims (`fired`,
  `queued_deliveries`, `next_due`); delivery runs afterward, outside the state lock,
  under a dedicated delivery lock, ≤12 records/pass.
- **The journal lives outside the snapshot:** `reminder-delivery.json` sits at the
  data root, *outside* `live/`, fsynced on write (including an `fsync` of the
  directory). Local restore replaces `live/` but the journal survives, so startup and
  scheduler passes reconcile receipts and reuse the original occurrence ID and
  provider idempotency key.
- **Honest ambiguity:** 8 s provider timeout inside a 20 s attempt budget; a late
  transport leaves the attempt `pending_reconcile` and holds the lock until it
  returns so the late receipt lands; automatic retries stop after a 22-hour
  reconciliation window; unconfirmed outcomes say "verify with the provider," never
  blind-retry (the spriteguard UNKNOWN rule, rediscovered).
- **Restore barrier:** restore closes the scheduler claim gate across processes and
  gives active jobs 2 s to drain; active polls/tasks/automations can veto; **native
  Sprite restore is blocked when it could erase journaled delivery evidence or a
  delivery is pending reconciliation** — because native restore rewinds the journal
  itself. Catch-up runs once after sleep; failed runs retry once.

**Rule:** journal the *delivery*, not just the decision — and put the journal where
restore can't eat it. If your snapshot can rewind your evidence, the restore needs a
barrier that can say no. (Studio journals decisions well — K5 — but has no delivery
journal and no restore barrier; see Section 3.)

### P22. Undo per item type + honest snapshot boundaries (new, Hearth)

Checkpoints rewind files; users think in *items*. Hearth bridges both
(`docs/architecture.md`):

- Snapshot-backed actions (side-chat deletion, approved sends) use checkpoints; note
  edits keep before/after text for in-place undo/redo; reminders, recurring-task
  deletions, page edits, artifact changes, and skill versions each have their own
  reversal path; Box restores can write a *new* version when prior bytes exist.
- And the honesty clause, stated plainly: **"Provider sends and writes persist
  outside the filesystem snapshot"** — mail sent stays sent, Box uploads stay up.
  Automation docs repeat it per action type ("A file already uploaded to Box stays in
  Box, and mail already sent stays delivered").

**Rule:** ship reversal at the granularity the user acts (item undo), back it with
snapshots where that fits, and state in the docs exactly what rewind *cannot* take
back. An undo story that implies sent mail can be unsent is a lie the framework
should make hard to tell.

### P23. Status/stale observability: per-subsystem health with sanitized codes (new, Hearth)

`hearth/subsystem_status.py` + `docs/architecture.md` ("Status and stale data"):

- `/health` = process liveness + checkpoint mode. `/api/status` = per-subsystem
  records (`http`, `scheduler`, `box_recall`, …) with last success/failure times,
  **sanitized failure codes**, and process-local failure counts.
- Failed background refreshes keep the last good content; after **two consecutive
  failures** the heading shows **Stale** with Offline/Disconnected/Server-error; the
  next success (even a `304`) clears it. Box recall saves the last full success with
  its snapshot, separate from the listings cache.

**Rule:** health is per-subsystem with last-success/last-failure timestamps and
sanitized codes; readers keep last-good data and say STALE instead of showing nothing
or showing failure as success. (The "two failures then stale" threshold is the
warn-zone idea from P4 applied to observability.)

### P24. Model routing by intent + performance, and context budgeting (new, Hearth)

Two halves of multi-model robustness, both in `hearth/`:

- **Routing** (`hearth/router.py`, `DESIGN-REVIEW.md`): turn types (quick, tool,
  reasoning, planning, code, multilingual, vision, side) + model tags (speed, cost,
  tools, context, multilingual) + recent model performance order the candidate pool;
  the agent can try another model on failure — but **avoids replay after a tool has
  changed state** (retry the call, never re-execute the world).
- **Context budgeting** (`hearth/tool_calls.py:parent_context`): 128 KB parent limit
  measured the way the gateway measures (ASCII-safe JSON with escaping + tool
  declarations); over-budget tool results truncated largest-first (newer evidence
  wins ties); truncation **preserves the `untrusted` flag** so fitted content keeps
  its provenance; result previews capped at 12 KB with explicit `{"truncated": true}`.

**Rule:** route by (intent, capability tags, recent performance); never replay past a
state change; budget context in the gateway's own units; and never let truncation
strip provenance — fitted untrusted data must stay marked untrusted.

### P25. Skills as versioned, tool-scoped playbooks (new, Hearth)

`hearth/skills.py` + `docs/skills.md` (per README/architecture): user-approved Markdown
playbooks with teeth:

- YAML front matter validated to exactly the known fields; **anchors and aliases
  rejected** (bounded parsing); `tools` must be a list of supported tool names (or
  `[]`); Markdown capped at 12 KB; NUL bytes rejected.
- The tool list is enforced as an **allowlist while the skill is active** ("Its tools
  list limits what you can call while using it"); at most one skill per turn; the
  agent must `skill_load` before acting and read the playbook before other tools
  (`tool_calls.check_available` raises otherwise).
- Skill creation/editing requires explicit user request and goes through the Skills
  approval category; built-ins match by regex (dinner-party, weekly-brief,
  research-and-compare, draft-email); versions kept with history and Timeline undo.

**Rule:** a capability package is (trigger, instructions, tool allowlist, version
history) with the allowlist enforced by the runner — not suggested in prose. The
front-matter validator is the trust boundary: unknown fields, unbounded YAML, and
undeclared tools all fail loudly.

### P26. Automation safety: loop guards + capability links (new, Hearth)

Event automations (`hearth/event_automations.py`, `docs/approvals-and-tasks.md`) and
reminder links (`hearth/reminders.py`):

- **Loop guards:** events deduplicated; ≤10 runs per rule per rolling hour (skips are
  Timeline entries, not silent); generated reminders/cards carry the chain of rules
  that already ran so those rules can't refire in the chain; the agent's own outbound
  mail never triggers rules; automation creation needs a direct user request +
  confirmation; pausing/editing a rule stops queued runs and cancels pending
  approvals; a declined/expired/failed action stops remaining steps.
- **Capability links:** reminder Done/Snooze links are signed, expiring tokens bound
  to (occurrence, operation), recomputed and constant-time-compared on use, with
  duplicate application guarded in state (`hearth/reminders.py:token`).

**Rule:** every automation needs a recursion budget (rate cap + chain memory +
self-trigger exclusion) with visible skips — and every unauthenticated action link
needs to be a bound, expiring, single-application capability, not a guessable URL.

### P27. Evidence culture: run logs + review tables with honest residuals (new, Hearth)

Hearth's process artifacts are themselves a pattern Studio should steal:

- `docs/run-NN.md`: one log per verification run (~40 of them), each recording what
  was checked, on which Sprite, with what result — the spriteguard `evidence/` habit
  scaled to a whole project.
- `DESIGN-REVIEW.md`: findings D01–D17 in a table with Status (**Done / Partial /
  Deferred**), commit refs, scope, and follow-ups. Partial/Deferred entries name the
  remaining gap (off-Sprite journal, persistent provenance, credential rotation,
  canaries) instead of closing the finding.
- `QA-REPORT.md` (with a 90-second demo script), `REAL-USER-TEST.md`, `UX-AUDIT.md`:
  verification aimed at a human judge, not just CI.

**Rule:** keep a per-run verification log; track design findings in a table where
Partial and Deferred are first-class states with named residuals; write the demo
script down. A "Done" that hides a known gap is worse than a "Deferred" that names
it — the deferred D11 (canaries) is more useful to this document than a silent
absence would have been.

## 3. What Studio already gets right (coverage map)

Credit where due: Studio's kernel owns the *durable distributed-systems* half of the
above better than any of the five apps. The mapping:

| Pattern | Studio's answer | Assessment |
|---|---|---|
| P5 fail-closed, atomic claims | `minirun.DoEffect` (K3 authz → K6 fenced claim → K5 open/begin → attempt → decide → K8 receipt → K4 audit); `EffectUnknownError` forces reconcile-never-blind-retry | Stronger than any app. Keep. |
| P10 serialization + crash recovery | K6 leases with adopt-past-expiry; `Tick`/`TickPolicy` (Await/Lease/MaxDuration separated); `cancel.go`, `lease.go` | Correct and well-factored. The "adoption by rule, never raw SQL" line is exactly P10 grown up. |
| P6 keys outside blast radius | `HandlerCtx` sealed: reflect-asserted to expose no Store/pool/tx (`minirun/context.go`); per-build HMAC envelope; Gateway/agent OS-user separation; RLS enabled+forced; secrets leave Builder Sprites | Genuinely good. The sealed-context idea is P6 applied to framework internals. |
| P11 evidence records | K4 audit + K5 journal + K8 receipts composed in DoEffect; write-path secret sanitization with canary tests; `readyz` schema gate | Good bones. Missing the *product surface* half (see G7). |
| P15 dependency discipline | Kernel is its own module, stdlib + pgx only (`kernel/README.md`: "requiring it adds no Studio dependency, ever") | Exactly right. This matches the zero-dep pattern and must be defended. |
| P9 one pipeline | Taskfile-first ops: tasks orchestrate canonical `studio dev` subcommands, "never reimplement application logic" (`Taskfile.yml`) | Right instinct at the ops layer. Missing at the *miniapp* layer (see G5). |
| P12 evals as claims | `kerneltest` conformance suites: memory + Postgres run the SAME suites; `dryrun` golden-plan harness | Excellent — for kernel. No equivalent exists for miniapp authors (see G6). |
| Transport auth | Headless-only `server/routes.go` (health/readyz/HMAC callback/single-use intake/signed Slack events, JSON 404 catch-all); no session-login surface on Studio itself | Right for Studio-the-control-plane. Miniapps need their own story (see G8, G12). |

Hearth adds three sharp comparisons worth stating explicitly:

1. **Scheduler: Studio journals the decision, Hearth journals the delivery.** K5 +
   `Tick` give Studio first-winner claims, adoption, and terminal outcomes — a better
   *claim* story than Hearth's workspace lock. But Hearth's `delivery_journal.py`
   (journal outside the snapshot, idempotency-key reuse, pending-reconcile states,
   22-hour window, restore barrier) covers the *delivery* half Studio has nowhere:
   what happens between "effect CONFIRMED" and "provider actually did it," and what
   survives a restore in between. DoEffect's UNKNOWN outcome is the right hook; the
   delivery journal + restore barrier are the missing building (G5).
2. **Approvals: K3 and Hearth answer adjacent questions, and neither answers the
   business one.** K3 asks "may actor A do P?" Hearth's `approvals.py` asks "which
   effect categories does call C touch, and what does the human's per-category policy
   say?" Both are necessary; neither is P1's "what should happen to proposal X given
   evidence E?" Studio needs all three layers with clean seams: K3 (actor
   permission) → policy.Evaluate (business adjudication, G1) → approvals lifecycle
   (human decision + receipt, G11).
3. **D07 is the framework's charter.** Hearth duplicated its tool loop across chat
   and workers, caught it in design review, and extracted `tool_calls.py`. Studio's
   kernel exists precisely so miniapp authors never pay that cycle for journaling,
   fencing, or receipts. G1–G12 extend the same logic to the other eleven mechanisms:
   every item below is a D07 waiting to happen in the next miniapp.

So the critique is precise, not sweeping: **Studio hardened the platform and the
primitives, but left the miniapp-authoring layer — the code every app in Section 2
rewrote — almost entirely unowned.** Section 4 lists the gaps in impact order.

## 4. Gaps: constructive critique, ordered by impact

Each item: what the apps hand-rolled, what's missing in Studio, and a concrete
absorption proposal with a Go sketch. Kernel additions must respect the
stdlib+pgx-only invariant; anything needing an LLM SDK or HTTP framework belongs in a
userland module, not `kernel/`.

### G1. No policy/verdict primitive — every app invents `decide()` (P1, P2, P4, P17)

**Symptom.** Airlock's `policy.py` (210 lines), SpriteGuard's `policy.py` (216 lines),
Station's `rundown.py` + `Thresholds`, and Hearth's `approvals.classify()` +
`connector_effects()` are the same idea written four times: pure adjudication over
typed proposals with worst-wins/any-ask aggregation and numeric thresholds. K3 `authz`
answers a different question ("may actor A do P?"), not "what should happen to
proposal X given evidence E?" Business-policy adjudication has no home — and neither
does Hearth's conservative-default classification for calls nobody wrote a rule for.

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

// Classify maps an arbitrary call to effect categories. Unknown calls map to
// ALL categories (Hearth's connector_effects default) — never to none.
func Classify(call Call, known []RouteRule) []Category
```

Plus a contract: `Evaluate` functions must be pure (no I/O, no time, no model calls —
enforce by review + a `go vet`-style test that fails on banned imports), and a
table-test scaffold generator (`studio app new --with-policy` emits `policy_test.go`
with allow/review/deny/adversarial rows prefilled). Migrate the spriteguard/airlock
rule shapes (caps, warn zones, allow/block lists, unknown→REVIEW) and Hearth's
known-route narrowing table as worked examples, not as framework magic.

### G2. No typed-AI-answer path: gateway + tool loop + budgets + router (P2, P4, P13, P24, P25)

**Symptom.** Station's `gateway.py` (96 lines: list-cached bases, retry statuses,
`Retry-After` backoff, fail-closed missing-connector error), Airlock's `agent.py`
tool loop (call caps, per-tool caps, canary scan of args, `<untrusted_tool_output>`
framing), Hearth's `router.py` (intent × tags × recent performance) and
`tool_calls.parent_context` (gateway-unit context budgeting preserving `untrusted`),
and Hearth's skill allowlists are the minimum viable robust-LLM-call — and every
future miniapp will rewrite them badly. `kernel/retry` is pure backoff with no store
and no HTTP; there is no connector-gateway client, no tool-loop runner, no budget
ledger, no router, no context fitter anywhere in Studio.

**Proposal.** A userland `aillib` module (NOT kernel — it does HTTP and JSON):

- `gateway.Client`: `Base(provider)`, `JSON(method, provider, path, body)` —
  Station's `gateway.py` ported, with injectable clock/sleep/transport for tests.
  Missing connector = typed error naming the dashboard grant (fail closed, actionable).
- `toolloop.Runner`: fixed tool set, `MaxCalls`, per-tool call caps, arg scanner hook
  (see G4), mandatory terminal tool (the `submit_extraction` shape: exactly-once
  closed-schema answer), every turn appended to an event sink (see G7). Supports
  **empty-tool runs** for classification/summarization (P18) and **per-skill tool
  allowlists** enforced by the runner (P25).
- `budget.Ledger`: daily/per-run call caps + spend caps with warn zones (P4), backed
  by K6-style claims so two replicas can't double-spend the budget.
- `router`: turn-type × model-tag × recent-performance ordering with a "never replay
  past a state change" rule (P24).
- `context.Fit`: gateway-unit budgeting, largest-first truncation, provenance-
  preserving fits, explicit truncated markers (P24).
- Prompt-framing helpers: `frame.Untrusted(tag, body)` producing the
  `<document>`/`<past_reviews>`/`<untrusted_tool_output>` convention so authors don't
  improvise tag names (P3).

Conformance: a `kerneltest`-style suite running the runner against a scripted fake
model (malformed args, unknown tool, no-submit-within-limit, canary-in-args,
over-budget context, skill-allowlist violation) that every miniapp's loop must pass.
This is the highest-leverage test asset Studio could ship.

### G3. No memory-hygiene guard (P3, P18)

**Symptom.** Airlock's `_remember()` rule (reviewed decisions only; never raw doc text;
never rejected issuers) is a three-line comment carrying the entire anti-poisoning
story; Hearth's `untrusted_evidence` flag + recipient restrictions + empty-tool runs
are the enforcement half. Nothing in Studio helps the next author get either right;
`secretspan` sanitizes *secrets*, not *provenance*.

**Proposal.** `memory.WriteReviewed(ctx, entry)` where `entry` must carry
`Provenance: {Verdict, Reviewer, Note}` and the writer *rejects* entries sourced from
unreviewed proposals or raw tool output. Make the safe path (`WriteReviewed`) shorter
than the raw path (`Write`, which requires an explicit `UnsafeReason` string — greppable
in review). Document the Airlock rule verbatim as the package doc. Add turn-level
provenance to the G2 loop: results from recall/search/browser/gateway carry
`untrusted: true`, the flag suspends standing allow-policies for the turn (P18), and
classification-only passes take zero tools.

### G4. No canary/honeytoken primitive (P7)

**Symptom.** Airlock and Doppel plant tripwires (atime canaries, per-run honeytokens,
canary config files) and scan for them in args/outputs/files after decoding; Hearth
*doesn't* — and its deferred D11 finding ("broader synthetic secret canaries ...
remain open") is the receipt for the missing primitive. Studio has nothing: no
issuer, no planter, no scanner.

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
except as truncated previews. Close Hearth's D11 by reference when this ships.

### G5. No step-pipeline / worker / scheduler runtimes (P9, P10, P13, P14, P20, P21, P26)

**Symptom.** Station's `build.py` (named `STEPS`, one lock, one hold, `on_failure`
fixed-menu repair) + `COMMANDS` registry + `manager.py` (model picks action+note from
a fixed menu; code applies it; unreachable-manager defaults) is the shape every
scheduled miniapp needs — and Hearth's `workers.Pool` (bounded parallel delegation),
claim-then-deliver scheduler, delivery journal, and automation loop guards are the
shapes every *delegating* and *recurring* miniapp needs. `minirun` has
`Tick`/`Batch`/`Cancel`/`DoEffect` — excellent verbs, but no *pipeline noun*: no
named-step runner, no per-step status/counts/notes record, no CLI-dispatch registry
convention, no repair-menu pattern, no hold-while-working helper, no external-cron
tick convention, no worker pool, no delivery journal, no restore barrier, no
recursion budget.

**Proposal.**

- `pipeline.Runner`: `steps []Step` where `Step` = the same function the CLI invokes
  (enforce P9 by construction: the CLI and the runner share one registry type).
  Per-step records persisted (Airlock `db.event` / Station `RunLog` shape — see G7).
  `OnFailure(step, err, run) Decision` with a fixed `{retry, skip}`-style menu type;
  skip semantics declared per step (Station's `SKIP_MEANS`); unknown/unreachable
  decider → declared default + note (fail closed, P5).
- `workers.Pool`: batch ≤N assignments, shared queue, per-worker budgets (time,
  tools, rounds, tokens), tool-subset inheritance from the parent (including skill
  allowlists), stop-withdraws-proposals, persist-before-register, release-on-every-
  path lifecycle with fault tests (P20 — port Hearth's `test_worker_faults.py` cases).
- `delivery.Journal`: out-of-snapshot intent+receipt journal with fsync, idempotency-
  key reuse, pending-reconcile states, bounded reconciliation window, and a restore
  barrier that vetoes restores threatening journaled evidence (P21). Hang it off
  DoEffect's UNKNOWN outcome: UNKNOWN opens a journal row; reconcile closes it.
- `sprite.Hold(name)` (Airlock `keep_awake` / Station `hold`): Task-hold helper with
  no-op off-Sprite, plus a documented external-cron → tick-endpoint recipe (Doppel
  `/api/watches/tick`, Station's Cloudflare Worker note) including *why* (Sprite
  sleep kills in-process timers). Tick returns after claims, never after delivery.
- `automate` loop guards: event dedup, per-rule rate caps with visible skips,
  chain-carried rule memory, self-trigger exclusion (P26).
- Serialization ladder doc + helpers: in-process mutex → `O_EXCL` file lock with
  stale recovery → K6 fenced claim, with a decision table for when to climb. Don't
  force K6 for single-process miniapps; do make K6 the obvious next step. Hearth's
  per-thread FIFO is the model for "serialize where shared, parallelize where not."

### G6. No adversary-eval harness for miniapps (P12, P27)

**Symptom.** The strongest pattern in the corpus — SpriteGuard's 15-attack eval with
$0.00 take, Airlock's production drill button, Hearth's fault-injection suites
(`test_worker_faults`, `test_untrusted_content`, `test_http_boundaries`,
`test_reminder_delivery`) and ~40 run logs — has zero framework support. Studio has
`kerneltest` (kernel conformance) and `dryrun` (golden plans), but a miniapp author
gets no attack-suite scaffold, no drill-endpoint convention, no fault-injection
scaffold, and no guardrail ensuring drills can't touch prod connectors.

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
- `fault` package: storage-failure injection at lifecycle seams (queue/start/finish/
  reconcile), ported from Hearth's Run 53 cases — every pool, journal, and runner
  must prove it releases resources and reconciles on every fault path.
- Shared adversarial fixture corpus (OCR confusions, paraphrased injections,
  encoded-exfil strings, untrusted-content fixtures à la Hearth Run 50) that all
  miniapps run — the P12 analogue of `kerneltest`.
- Adopt P27 for Studio itself: per-absorption run logs + a findings table with
  Done/Partial/Deferred states and named residuals. Section 6 below is the seed.

### G7. Evidence records exist but have no product contract (P11, P22, P23)

**Symptom.** K4/K5/K8 persist audit/journal/receipts — but each app still hand-rolled
its *read* side: Airlock's per-doc event log UI, Station's control room over
`RunLog`, Doppel's report permalinks + badges, SpriteGuard's Box receipts, Hearth's
Timeline + per-subsystem status + Stale indicators. Studio retired its own UI
(headless), which is fine for Studio — but miniapps still need the control-room
shape, and without a standard run-record schema every miniapp invents
`db.event`/`RunLog`/run-record again, incompatible with the others. Nobody owns undo
semantics or health contracts either.

**Proposal.** Define the miniapp run-record schema (run id, step/tool entries with
status/counts/seconds/notes, verdict + reasons, model usage, canary outcomes,
artifact refs) as a versioned contract, with:

- a writer used by the G5 runner and G2 loop (one call per step/turn — as easy as
  Station's `with log.step(...)`),
- a JSON rendering convention + a minimal static report template (Doppel's permalink
  report as the model) so every miniapp gets drill-down evidence pages for free,
- the SpriteGuard rule as law: **refusals are records** — DENY/REVIEW verdicts persist
  with the same fidelity as ALLOW, including reason strings and triggering check
  names; receipts double as idempotency keys for human decisions (Hearth P16),
- an `undo` contract: per-item reversal paths + the honesty clause (P22) — the
  framework should make "mail sent stays sent" the default documentation, not a
  discovery,
- a `status` contract: `/health` (liveness) + `/api/status` (per-subsystem last
  success/failure + sanitized codes), keep-last-good + STALE-after-N-failures reader
  semantics (P23).

### G8. No small-app auth story for miniapps (P6 web half)

**Symptom.** Airlock `ctrl/web.py` (219 lines) is a complete small-app auth story:
HMAC-signed password cookie (`HttpOnly; Secure; SameSite=Strict`), `X-Airlock: 1`
CSRF header on POSTs, CSP/`nosniff`/`no-store` headers, request size caps, login
rate-limit via sleep, public-readonly mode with drill rate limits. Studio's server is
headless-only — correct for the control plane, but miniapps serve browsers, and each
will now hand-roll `web.py` with fresh mistakes. (The strict transport half —
registry, shapes, tokens — is G12; this gap is the session/human half.)

**Proposal.** Miniapp HTTP middleware (userland): HMAC session cookies, CSRF-header
check, security headers, body-size caps, per-IP rate limiting, and an explicit
public-demo mode (`PublicReadOnly` + allowlisted safe actions + rate budget) matching
Airlock's semantics. If Studio won't own a UI framework, it should at least own the
auth-and-headers layer every miniapp UI sits behind.

### G9. The long tail of unowned micro-plumbing (P4, P10, P14)

**Symptom.** Across the five apps, the same ~50-line helpers recur: intake validation
(extension allowlist, size cap, SHA-256, filename sanitize — Airlock `intake()`,
Doppel input-path regex + runId charset, Hearth upload type/size caps + memory path
allowlist + symlink rejection), atomic file writes (Doppel `writeJsonAtomic`, Station
`runs.write_json`, Hearth `storage.atomic_write` with tmp+fsync+replace), restart
sweeps (`processing → queued`), single-flight drill guards, ID formats (with Hearth's
checkpoint-ID format validation as the strict form). None is hard; all are easy to
get slightly wrong (path traversal via filename, partial-write corruption,
double-apply on retry). Hearth also contributes release hygiene (content-addressed
releases + `current` symlink, data/config outside the release) to the tail.

**Proposal.** A `miniapp` stdlib package of boring helpers: `intake.Validate(name,
size, allowExt)`, `store.WriteAtomic`, `ids.NewRunID` (+ `ids.Validate` for
externally supplied IDs), `singleflight.Guard`, restart-sweep recipe on top of K6
claims, release-layout convention. Success metric: the next miniapp's diff contains
zero hand-rolled versions of these (enforce by code review checklist, not by magic).

### G10. The complexity-asymmetry risk (P15 vs. Studio's surface) — Hearth cuts both ways

**Symptom — the deepest critique.** Four deployed apps are 1.7k–4k lines, zero-dep,
and auditable in an afternoon with a one-page README security story. Hearth is the
fifth data point and it cuts both ways: it proves the patterns compose to a full
governed workspace — and it proves the cost of composing them *without a framework*:
~23k backend lines, a 2,434-line `agent.py`, an 1,819-line `server.py`, and a design
review that spent a finding (D07) re-extracting what should have been shared from the
start. Studio's kernel alone (K1–K8 + pgstore + minirun + kerneltest + dryrun), plus
`server/`, plus ~60 files in `cmd/studio`, plus ~200 files in `plans/`, is already
more machinery than any miniapp it hosts. A framework that costs more to learn and
audit than the app it hosts will be routed around: authors will copy-paste `policy.py`
instead of learning K3/K5/K6/K8 — and end up with Hearth's line count anyway.

**Proposals (process, not code):**

1. **Golden-path template <500 lines.** One `studio app new` template implementing
   propose → typed-answer → `decide()` → receipt + table tests + attack eval, green
   out of the box. If the template exceeds 500 lines of author-visible code, the
   framework — not the template — is wrong. (Hearth's trust core, not its feature
   bulk, is the size model.)
2. **Docs layering.** `plans/` (~200 files) is an archive, not a learning surface.
   Ship three layers: 5-minute quickstart → per-primitive guides (one page each, with
   the threat-model table) → `plans/` as history. Every guide opens with "what you no
   longer hand-roll" (the G1–G12 list). Adopt Hearth's P27 habits: per-absorption run
   logs and a findings table with Done/Partial/Deferred + named residuals.
3. **Defend the kernel's stdlib+pgx-only invariant** (`kernel/README.md`). It is the
   Go expression of P15. LLM SDKs, HTTP routers, and template engines stay in
   userland modules forever.
4. **"Time to first governed miniapp" as the top framework metric**, measured on a
   new engineer, quarterly. Second metric: lines of non-business code per miniapp
   (target: trending to the template floor). Third, from Hearth: count of D07-style
   "duplicate-then-extract" findings per review (target: zero — the framework ships
   the shared code first).
5. **Anti-generality rule:** a new kernel primitive ships only when it replaces ≥2
   hand-rolled copies in real miniapps (cite them). The G1–G12 list above clears this
   bar four to five times over; future additions must clear it too.

### G11. No human approval lifecycle primitive (P16, P1-human-half) (new, Hearth)

**Symptom.** Only Hearth implements the human half of adjudication — categories,
per-category ask/allow policies, executable proposal cards with edit support, 24-hour
expiry, scheduled-run forcing, decision + execution receipts, transactional policy
changes — in ~130+ lines of `approvals.py` plus docs. Every future miniapp with a
human in the loop (which is every consequential miniapp) will rewrite it, and the
failure modes are silent: double-execution without receipts, half-applied policy
changes, standing permissions that survive contaminated turns (P18).

**Proposal.** An `approvals` package (userland; needs a store, so it sits on K5/K8 or
the app's store):

```go
// Category is the unit of policy: send, spend, publish, delete, skills, goals...
type Category string
type Policy map[Category]Ask // Ask = ask-always | allow-with-exceptions
type Proposal struct { ID, Categories, Target, Preview, EditableFields, ExpiresAt }
type Receipt struct { ProposalID, Decision, DecidedBy, DecidedAt, ExecutedAt }
```

Semantics owned by the framework: any-ask-wins across categories; forced-ask in
scheduled runs and untrusted-evidence turns; expiry sweeps; decision+execution
receipts as the execute-once key (double-click safe); transactional policy updates
with rollback; editable-fields allowlist per proposal type (Airlock's
`EDITABLE_FIELDS` + required-note rule folds in here). The G1 `Classify` output feeds
G11's `needs_approval` — one seam: categories.

### G12. No HTTP boundary primitive for miniapps (P19, P26-links) (new, Hearth)

**Symptom.** Hearth's `http_requests.py`/`http_routes.py` (route registry, strict JSON
shapes, 404/405/400/413-before-read, layered auth, degraded-mode routing, per-route
operability metadata) + `test_http_boundaries.py` + `test_edge_auth.py` is ~200 lines
of trust core no other app has — which means every other app's boundary is weaker
than it should be, and every future miniapp starts from zero. Studio's own server
shows the control-plane half (HMAC envelopes, single-use refs); miniapps need the
full product half.

**Proposal.** An `httpbound` package (userland):

```go
type Route struct {
    Method, Path string        // Path may be an exact match or full-match pattern
    Shape  *JSONShape          // required ⊆ keys ⊆ all; nil = no JSON body
    Limit  int64               // 413 before reading when Content-Length exceeds
    Auth   AuthFunc            // edge/session/tick/capability checks
    Degraded func() (int, string) // e.g. 503 + Retry-After during restore
}
func (r *Registry) ServeHTTP(w, h) // 404 unknown, 405+Allow wrong method
```

Plus: `JSONShape` validation (UTF-8 object, duplicate-key rejection, undeclared-field
rejection), origin + Fetch-Metadata guard middleware, tick-token auth for
machine routes, and a `capability` package for signed expiring single-application
action links (P26: bound to (object, operation), constant-time compare, duplicate
guarded in state). Conformance: a boundary test-suite port of Hearth's Run 55 cases
(wrong method, dup keys, undeclared fields, oversize-before-read, auth-before-
availability) that every miniapp registry must pass.

## 5. Suggested absorption roadmap

Phased by leverage (security value × repetition killed), each phase independently
shippable with conformance tests + a worked example ported from one of the five apps:

| Phase | Ships | Kills the rewrite of | Proves itself by |
|---|---|---|---|
| P0 — decide + approve + eval | G1 `policy` (verdicts, worst-wins, zones, purity contract, conservative-default `Classify`, table-test scaffold) + G11 `approvals` (categories, policies, expiry, receipts) + G6 attack-eval scaffold + fault-injection + shared fixture corpus | `policy.py` × 2, `rundown.py` thresholds, `approvals.py` classify/policy, `tests/test_policy.py`, `eval/adversary.py` | SpriteGuard's 15 attacks + Airlock's decide tables + Hearth's approval semantics run as Go tests against the framework types |
| P1 — robust AI calls | G2 `gateway` + `toolloop` (incl. empty-tool runs + skill allowlists) + `budget` + `frame` + `router` + `context.Fit` (+ conformance suite vs. scripted fake model) | `gateway.py`, `agent.py`, `connectorsPipeline` discovery, `router.py`, `parent_context`, skill tool-scoping | Airlock's agent loop re-expressed: same caps/framing, half the code, fake-model suite green |
| P2 — tripwires + runtimes | G4 `canary` + G5 `pipeline` + `workers.Pool` + `delivery.Journal` + restore barrier + `sprite.Hold` + `automate` loop guards + serialization ladder | canary/honeytoken code × 2 (+Hearth D11), `build.py` + `manager.py` + `COMMANDS`, `workers.py`, scheduler + `delivery_journal.py`, `keep_awake`, lock helpers | Station's build + one Doppel cycle + one Hearth worker batch running on the runners with identical run records |
| P3 — evidence + boundary + auth + tail | G7 run-record contract + report template + `undo` + `status` contracts, G12 `httpbound` + `capability`, G8 miniapp auth middleware, G9 stdlib micro-plumbing | `db.event`/`RunLog`/run-record × 5, `http_requests.py`/`http_routes.py`, `web.py` auth, intake/atomic/ID helpers | A new miniapp's control-room page + login + intake + undo + health with zero hand-rolled plumbing |
| P4 — template + docs | G10 golden template (<500 lines), layered guides, P27 run logs + findings table, framework metrics dashboard | The learning cliff itself | A new engineer ships a governed miniapp in a day; non-business LOC at template floor; zero D07 findings |

Explicit non-goals (things Studio should NOT absorb): model selection/prompts (app
business logic), per-app threshold values (config, not framework), whole-machine
Sprite checkpoints (document the Doppel subtlety, don't wrap it), Box/Pinecone
domain schemas (app-owned), feature surface (office docs, voice, feeds — Hearth's
bulk stays app-side; only its trust core is absorbed).

## 6. How to know it's working (acceptance for this critique)

1. Each P0–P3 primitive cites the ≥2 hand-rolled copies it replaced (file + lines).
2. The golden template stays <500 author-visible lines while passing policy tables +
   attack eval + fake-model loop suite + boundary suite.
3. A "second implementation" test: reimplement one app's core (e.g. SpriteGuard's
   guard, or Hearth's approval lifecycle) on Studio primitives and diff non-business
   LOC before/after — target ≥60% reduction with identical verdicts on the shared
   attack corpus.
4. No new kernel dependency, ever (CI gate on `kernel/go.mod`: stdlib + pgx only).
5. `plans/patterns2.md` stays current: each absorption PR updates the coverage map in
   Section 3 (pattern → Studio answer) until Section 4 is empty. Track it as a P27
   findings table: Done/Partial/Deferred with named residuals — no silent closes.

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

**Hearth** (`/home/chaschel/Documents/go/Hearth-main`):
`hearth/approvals.py` (P1-any-ask, P16 lifecycle, P17 conservative classification),
`hearth/tool_calls.py` (P3 untrusted tags, P9 shared loop, P24 context budget),
`hearth/http_requests.py` + `hearth/http_routes.py` (P19 boundary; routes file per
docs), `hearth/workers.py` + `tests/test_worker_faults.py` (P20, P12-faults),
`hearth/scheduler.py` + `hearth/reminders.py` + `hearth/delivery_journal.py` (P21),
`hearth/checkpoints.py` (P8 atomic restore, dual backends),
`hearth/event_automations.py` + `LIMIT` (P26 loop guards),
`hearth/reminders.py:token` (P26 capability links), `hearth/router.py` (P24 routing),
`hearth/skills.py` (P25 playbooks), `hearth/storage.py:atomic_write` (P8/G9),
`hearth/subsystem_status.py` (P23, per docs), `docs/security.md` (P18 escalation,
deferred residuals), `docs/approvals-and-tasks.md` (P16/P21/P26 semantics),
`docs/architecture.md` (P19/P20/P22/P23 + storage/release map),
`DESIGN-REVIEW.md` (D01–D17 table, D07 extraction, D11 deferred canaries),
`docs/run-NN.md` + `QA-REPORT.md` + `REAL-USER-TEST.md` (P27), `tests/
test_untrusted_content.py` + `tests/test_http_boundaries.py` +
`tests/test_reminder_delivery.py` (P12/P18/P19/P21).

**Studio** (`/home/chaschel/Documents/go/miniapp-studio`):
`kernel/README.md` (K1–K8 map + stdlib-only invariant), `kernel/minirun/{effect,
tick,context}.go` (P5/P10/P6), `kernel/{authz,journal,idempotency,receipts,audit}/`
+ `pgstore/` (durable P5/P10/P11), `kernel/kerneltest/` + `dryrun/` (P12-for-kernel),
`server/routes.go` (headless transport auth), `secretspan/` (write-path sanitization),
`Taskfile.yml` (P9-at-ops-layer), `plans/miniappspec_v4.md` (app spec),
`plans/patterns.md` (rev. 1, four apps), `plans/doppel-main.md` +
`plans/spriteguard-main.md` (prior descriptive notes).











