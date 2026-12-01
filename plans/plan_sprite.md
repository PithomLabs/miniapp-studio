# Plan: Robust Sprite Agent Lifecycle + Box Prompts → Plans → Approval

Root: `/home/chaschel/Documents/go/miniapp-studio`. Evidence base:
[plans/rpt.md](/home/chaschel/Documents/go/miniapp-studio/plans/rpt.md) (verdict:
SDK-capable, NOT lifecycle-ready; gaps G1–G16, recommendations R1–R14),
verified against owning code this run. Nothing is implemented by this plan.

## Goal

Close the rpt.md gaps so Miniapp Studio runs a robust built-in sprite agent
lifecycle, then deliver the end-to-end goal on top of it: sprite agents read
user prompts from the Box folder (connector already configured in the Fly
dashboard), Studio produces execution plans for the intent in those prompts,
and the end user approves a plan before anything it authorizes is executed.
Two roles stay separated by construction: Studio-the-orchestrator dispatches,
records, and gates; the sprite agent-the-generator reads, drafts, and builds.

## Success Criteria

- A sprite agent lifecycle (provision → describe → exec → checkpoint →
  destroy, plus attach/session hold) runs through one wired, durable,
  restart-safe controller; every transition is idempotent, receipted in
  Postgres, and observable (slog + SDK request ID).
- Every sprite operation carries an explicit time budget and honors
  cancellation; transient failures retry with backoff honoring Retry-After;
  failed provisions never orphan sprites (destroy-on-failure + reaper).
- Box prompt flow works live: Studio discovers the Box connection, delivers
  its access to the builder sprite, the agent lists/reads prompt files from
  the configured folder, and the frozen prompt bytes are recorded as
  dispatch evidence.
- Plan flow works live: the generator writes a versioned plan artifact for
  the prompt intent, Studio fetches and stores it, and execution of plan
  steps requires a fingerprint-bound user approval that any plan/target/
  permission drift voids.
- Role split holds under test: no generator-side path can self-approve,
  dispatch, or mutate orchestrator state; no orchestrator path generates
  plan content.
- Validation is evidence-first per PRINCIPLES.md: every phase reports
  executed-passed / executed-failed / skipped-with-reasons / not-run-and-why
  with fake-vs-real labeled; no mock result stands in for a live gate.

## Approach

### High level: two roles, one durable spine

Think of the system as an orchestration plane and a generation plane joined
by a durable spine:

- **Studio as orchestration agent** (server/, tools/, deploy/, approve/):
  owns identity, dispatch (sender over `studio.commands`), ingest of gateway
  events, receipts (`studio.sprite_lifecycle_receipts`), approvals and their
  verification (broker), retries, reaping, and all user-visible state. It
  never writes plan content and never executes plan steps itself.
- **Studio as agent generator** (builder sprite + gateway/ resident side +
  OpenCode runtime): owns reading (Box prompts, workspace files), drafting
  (plans, specs, code), and reporting (events, artifacts, file drops). It
  never approves, never dispatches to other agents, and never touches
  orchestrator Postgres directly — everything crosses the signed gateway
  protocol or the file-drop handshake.
- **The durable spine** is the lifecycle controller (fly/lifecycle.go)
  promoted from tested-but-unwired to production-wired, receipts-backed,
  and driven by sender/ingest through an explicit build→sprite key mapping.
  All Box/plan/approval behavior hangs off this spine; that is why
  foundations land before features.

End-to-end flow once built: orchestrator discovers Box connection →
provisions/verifies builder sprite (controller, idempotent) → dispatches a
prompt-read turn with the Box access delivered at provision time → generator
reads prompt files, writes a plan artifact → orchestrator fetches the plan,
presents it, user approves (fingerprint-bound record) → broker verifies the
record before dispatching each authorized execution step.

### Category map (rpt.md gaps → plan phases)

- Controller, durability & drive path (G1, G2, G3, G5) → Phase 1A.
- Time budgets & cancellation (G9, G10) → Phase 1B.
- Identity, vocabulary, auth (G7, G4, G6) → Phase 1C.
- Box ingestion & plan generation (new capability on the spine) → Phase 2.
- Plan approval & role-split enforcement (new capability) → Phase 3.
- Retry, cleanup, observability, races, tests (G8, G12, G13, G11, G15,
  G16, G14-as-observation) → Phase 4.
- Migrations, rollout, runbooks, monitoring → Phase 5.
- Phase 0 spikes de-risk the two unknowns first: the live Box snippet
  shape (U2-adjacent) and the approval surface + plan contract.

### Key decisions

- D1. Foundations before features: Phases 1A–1C land before Phase 2/3
  behavior. Rationale: prompt→plan→approval needs exactly-once dispatch
  and durable receipts; building it on the unwired controller repeats
  G1–G3. Rejected: feature-first with in-memory lifecycle (fails the
  restart-safety success criterion by construction).
- D2. Reuse, don't fork: sender commands, gateway envelope, fetch_artifact
  egress, approve.* ceremony+binding, deploy.SpriteBackend file discipline
  (WriteFile + fixed-arg Exec, no shell, validated paths). New code is new
  commands/kinds/records on existing rails, not parallel rails.
- D3. Plans are versioned artifacts bound into approvals by digest, mirroring
  how spec digests bind deploy approvals (deploy/broker.go). A plan change
  voids its approval exactly like a spec change voids a deploy approval.
- D4. Power stays observational (G14): sleep/wake are Describe-driven
  observations; SetPower keeps refusing. Agent-process states
  (starting/attached/detached/degraded) arrive via migration + contract
  change, with `degraded` blocked until its source is decided (U3).
- D5. Box wire specifics stay conditional until spike S0 reads the live
  GatewaySnippet in the owner terminal. The plan commits to the discovery
  procedure and the delivery mechanism, not to unobserved Box API shapes.
- D6. Assumption (reversible, confirmed in S2): plan approval reuses the
  approve.Ceremony pattern (interactive owner terminal + Verify gate in
  the dispatch path). If S2 picks an in-band/UI surface instead, Phase 3
  keeps the binding+Verify core and swaps only the ceremony transport.

## Steps

### Phase 0 — Spikes & contracts (design outputs only, no behavior change)

- S0. Box discovery spike (owner terminal; live Fly read, no writes).
  Run `ListConnections(provider="box")` via a throwaway go run (or the
  existing connectors test harness against live creds) and record: the
  connection ID, access-policy bounds, transport, and the exact
  GatewaySnippet shape. Decide the folder identity input (folder ID vs
  path) and where it is configured (tenant config, never code).
  Output: `plans/box-spike.md` with redacted evidence + the snippet
  contract Phase 2 implements against. If Box is absent or the snippet
  cannot list/read a folder, stop: Phases 2–3 replan.
- S1. Plan artifact contract. Define `studio-plan/v1`: envelope fields
  (plan ID, prompt digest, prompt source, generator identity, created-at,
  step list with effects/permissions per step), size caps (mirror
  artifact/contract.go), and storage (new `studio.plans` table vs
  `studio.artifacts` new kind — recommendation: new table, since plans
  bind approvals and need their own lifecycle; decide here).
  Output: contract doc + migration sketch (specified here, applied in
  Phase 2).
- S2. Approval surface decision. Confirm D6 or pick the alternative:
  (a) CLI ceremony on plan digest + broker Verify before execution
  dispatch (deploy precedent); (b) in-band approval event through the
  gateway callback with the same binding+Verify core. Output: decision
  record + ceremony transcript sketch. Blocks Phase 3 only.

### Phase 1A — Wire the controller with durable exactly-once (G1, G2, G3, G5)

- 1A.1. Construct `NewLifecycle` in exactly one production site: server
  wiring next to server/server.go:190 (not per-request), backed by the
  real `AdapterLifecycleProvider` (fly/lifecycle_adapter.go:33-46) and a
  new receipts-backed recorder implementing the MemoryRecorder interface
  (fly/lifecycle.go:175-198) over `SaveLifecycleReceipt` /
  `LatestLifecyclePosition` (store/lifecycle_receipts.go:42-91). Keep the
  single-mutex discipline (fly/lifecycle.go:233).
- 1A.2. Define the build→sprite key mapping (G5) before driving anything:
  specify and test how `requireBuild/transitionBuild` (tools/build.go)
  resolve a `build_id`-scoped event to a sprite identity + idempotency
  key; only then add the Lifecycle call sites to tools/ingest.go and the
  sender settle path (today zero references). `gateway_turn` is the
  acknowledged position persisted via LatestLifecyclePosition.
- 1A.3. Restart safety: `Reconcile` (fly/lifecycle.go:379-394) consults
  durable receipts in addition to `provider.Describe`; extend the
  `ConcurrentSameKey` proof (fly/lifecycle_contract_test.go:240) with a
  restart-replay case (persist → drop in-memory state → replay → assert
  single provider effect).
- Tests: contract suite unchanged-green; new parity cases for
  receipts-backed recorder (fake Postgres or test DB per local-postgres
  rule); restart-replay test; ingest→Lifecycle mapping unit tests.

### Phase 1B — Time budgets & cancellation (G9, G10)

- 1B.1. Explicit deadline on every adapter verb: wrap call sites with
  `WithTimeout` (hello uses 30s: plans/test/hello-sprites/main.go) at
  the Studio call site; document that SDK-default 30s HTTP timeout and
  Timeout-0 streams are backstops, never the policy.
- 1B.2. `WriteFile` (fly/sprites.go:221-225) moves to the Context
  filesystem variants (`WriteFileContext`, ctx MkdirAll) and drops
  `_ = ctx`; add a cancellation test (cancel mid-transfer → error
  surfaces, no hang).
- Tests: per-verb deadline tests with scripted slow doubles; cancellation
  test for WriteFile and one streaming verb.

### Phase 1C — Identity, vocabulary, auth (G7, G4, G6)

- 1C.1. Identity key (G7): replace the 8-hex truncation
  (tools/build_provision.go builderScope) with ≥128-bit digest, namespace
  the empty-appID case explicitly, export (or move to fly/) so the
  controller and provision paths share one implementation; correct the
  "collision-resistant" comment to state actual bits. Keep the
  `studio-bld-<t>-<a>` shape so existing builders keep resolving —
  migration path for already-provisioned names is specified here, not
  improvised at deploy time.
- 1C.2. Agent-process states (G4): new migration (000026+) widening the
  CHECK from 000025 plus the contract change in fly/lifecycle.go:45-50;
  power states stay observational per D4. `degraded` waits for the U3
  source decision; ship starting/attached/detached first if U3 is open.
- 1C.3. Per-transition authorization (G6): extend DecisionAuthorizer with
  a revocation check independent of the B2-08 server boundary; gate the
  1A.2 call sites through it. Refusals are typed and operator-actionable.
- Tests: identity golden tests (incl. empty-appID + collision-bit
  documentation test); migration up/down on scratch DB; authorizer
  allow/revoke unit tests; state-machine transition table test.

### Phase 2 — Box prompts in, plans out (new capability on the spine)

Depends on: S0 (snippet contract), S1 (plan contract), Phases 1A–1C.

- 2.1. Connector discovery & delivery. Studio lists the Box connection
  (`ConnectorManager.ListConnections(ctx, "box")`), validates its access
  policy bounds (least-privilege: the prompt folder only), and delivers
  the GatewaySnippet to the builder sprite at provision/upgrade time
  (provision bundle extension in tools/build_provision.go; snippet bytes
  travel the existing provisioned-secret path, never logs). No snippet
  bytes are persisted in Postgres beyond a reference (connection ID +
  snippet digest for drift detection).
- 2.2. Prompt-read turn. New gateway turn kind (or assign variant —
  decide in implementation against gateway/server.go command table):
  the generator lists/reads prompt files from the configured Box folder
  using the delivered snippet and reports back file identities +
  content digests (content itself returns via artifact egress if large,
  inline if small — cap decided in S1 style, default 64KiB mirroring
  MaxQuestionBytes). Sender's resolvePrompt gains the Box source with
  the same freeze discipline (frozen bytes + `frozen_prompt_src`
  evidence); callbacks ingest through build.ingest_event like today.
- 2.3. Plan generation & fetch. Generator writes the `studio-plan/v1`
  artifact to the workspace; orchestrator fetches it over the
  fetch_artifact precedent (extend or add a plan kind), verifies
  envelope/size/digest, and stores it per S1. Plan steps carry
  effects/permissions so approval can bind them (feeds Phase 3).
- Tests: snippet-delivery unit tests (redaction: no snippet bytes in
  logs/receipts); scripted-double turn tests for prompt-read + plan
  emit; fetch/store round-trip tests; frozen-prompt evidence tests.
  Live gate (owner terminal, Phase 5): real Box folder read + real
  plan artifact from a builder sprite.

### Phase 3 — Plan approval & role-split enforcement (new capability)

Depends on: S2 (surface decision), Phase 2 (plan artifacts to approve).

- 3.1. Approval record for plans. Extend the approve pattern (not fork
  it): plan binding = (app/tenant, plan digest, prompt digest, target,
  operation-per-step, permissions summary); ceremony (S2 surface)
  produces a fingerprint-bound record; records persist 0600 like
  approve.WriteFile. Any plan/target/permission drift voids approval
  via Verify against a live-assembled binding.
- 3.2. Broker gate before execution. Every execution dispatch of an
  approved plan step passes a Verify gate in the dispatch path
  (deploy/broker.go precedent: ConsumeLocked + Verify immediately
  before the effect). No Verify, no dispatch — including retries and
  recovery rows (recovery re-verifies; a voided approval fails the row
  terminally with operator-actionable detail, never silently).
- 3.3. Role-split enforcement. By construction + by test: generator-side
  code paths (gateway resident, adapter, file-drop) hold no approval
  capability (no ceremony, no record-write, no Verify-bypass flag);
  orchestrator paths never synthesize plan content (plans are only
  fetched, stored, presented, verified). Add negative tests: a forged
  in-band "approved" event is refused; a generator process cannot reach
  the approvals store (uid/permission test mirroring the inbox
  AgentUID/IOGID discipline).
- Tests: binding/Verify table tests (each drift axis voids); broker-gate
  tests incl. recovery-row re-verify; negative role-split tests above.
  Live gate (owner terminal, Phase 5): real ceremony → approved dispatch
  executes; mutated plan → Verify refuses with the cause named.

### Phase 4 — Production hardening (G8, G12, G13, G11, G15, G16)

Depends on: Phases 1–3 (hardens shipped paths, not paper).

- 4.1. Retry over typed errors (G8): one retry helper over asNotFound
  (fly/sprites.go) + APIError predicates + GetRetryAfterSeconds,
  honoring Retry-After on 429/creation-rate-limit/concurrent-limit;
  propagate RequestID into errors/logs. Sender's durable attempts stay
  the outer loop; this helper is the inner policy for direct adapter
  calls. No retry on deterministic refusals (auth, terminal, desync —
  mirror sender's fail-fast list).
- 4.2. Cleanup (G12): destroy-on-failed-provision in the adapter
  (generalize the devsmoke.go:111 defer-delete) + a periodic orphan
  reaper for sprites with no live owner record (dry-run mode first,
  then enforced; reaper decisions logged with owner-record evidence).
- 4.3. Observability (G13): slog in fly/ + deploy sprite paths (sprite,
  transition, idempotency key, latency, SDK RequestID); receipts (1A.1)
  are the queryable history. No secret/plan-content bytes in logs —
  digests and IDs only.
- 4.4. Residual races (G11, G15): checkpoint IDs captured server-side at
  creation (or per-sprite creation mutex backstop); Attach-hold renewal
  before 30m expiry (B2-05 scope); probe SetPower-refusal + Tasks-hold
  against real sprites (U2) before relying on emulated sessions.
- 4.5. Test backfill (G16): extend the parity suite to each newly wired
  verb; failure-injection (429/409/500/410, truncated streams) and
  cancellation tests for Exec/service/checkpoint/policy paths; mirror
  hello's 409-tolerant ensure-create in provision races (reuse the
  tools/deploy.go:50 idempotent-attach pattern).
- Tests: each item ships its own; plus a chaos pass (scripted doubles:
  flaky 429s, mid-stream truncation, restart mid-transition) asserting
  no double-apply, no orphan, no hang past budgets.

### Phase 5 — Deployment & rollout (design → live, staged)

Depends on: Phases 0–4 (each phase's tests green; live gates scheduled here).

- 5.1. Migrations & config. Apply 000026+ (1C.2) and the plans-table
  migration (S1/Phase 2) through the existing migrate path
  (store/migrate.go) on a scratch DB first, then local Postgres per the
  local-postgres rule; each migration ships up + down + a verify query.
  New config (Box folder identity, snippet reference, reaper schedule,
  budgets) rides existing config surfaces (tenant config / flags, never
  code); document every knob in the runbook.
- 5.2. Staged rollout. Shadow (new paths run beside old, effects
  disabled, diffs logged) → single tenant with live Box folder →
  all tenants. Each stage has an entry gate (prior stage evidence
  green) and an exit gate (stage success predicates observed live).
  Rollback per stage is specified before the stage starts (migrations
  down, flags off, old dispatch path intact until cutover is declared).
- 5.3. Live gates (owner terminal; agent hands back exact commands +
  expected evidence, runs nothing live itself): real sprite provision →
  Box prompt read → plan artifact → approval ceremony → approved-step
  execution → voided-approval refusal; restart mid-transition replays
  exactly once; reaper dry-run report reviewed before enforcement.
- 5.4. Runbooks & monitoring. Provisioning/runbook updates
  (docs/provisioning-runbook.md pattern): Box connector rotation (snippet
  digest drift → re-deliver), approval record recovery, orphan triage,
  reaper review cadence. Monitoring: dispatch lag, retry burn, approval
  voids by cause, orphan count, budget overruns — alert thresholds set
  from shadow-stage baselines, not guesses.

## Validation Plan

Per-phase commands (run from the repo root; DB-backed tests use local
Postgres, never a duplicated store):

- Phase 0: S0 evidence file present with redacted snippet contract;
  S1 contract doc + migration sketch reviewed; S2 decision recorded.
  Highest-risk validation in the whole plan: **S0** — if the live Box
  snippet cannot list/read the folder, Phases 2–3 are invalid.
- Phase 1A: `go test ./fly/ ./store/ ./tools/ ./server/` (contract +
  parity + restart-replay + mapping tests); `go vet ./...`.
- Phase 1B: `go test ./fly/ -run 'Timeout|Cancel|Deadline'` + scripted
  slow-double tests; manual: cancel mid-transfer, observe clean error.
- Phase 1C: `go test ./tools/ ./fly/` (identity goldens, transition
  table, authorizer); migration up/down + verify queries on scratch DB.
- Phase 2: `go test ./gateway/ ./server/ ./tools/ ./fly/` (turn,
  freeze-evidence, fetch/store, redaction tests); grep audit that no
  snippet bytes can reach logs/receipts; live gate in 5.3.
- Phase 3: `go test ./approve/ ./deploy/ ./server/ ./gateway/`
  (binding/Verify table, broker gate, negative role-split tests);
  live ceremony gate in 5.3.
- Phase 4: full `go test ./...` + chaos pass; retry/reaper/observability
  assertions against scripted doubles; log redaction audit.
- Phase 5: migration verify queries executed (counts quoted, no
  unexecuted-SQL claims); stage entry/exit predicates checked off with
  observed evidence; runbook commands dry-run where safe.
- Every phase reports per PRINCIPLES.md: executed-passed /
  executed-failed / skipped-with-counts-and-reasons / not-run-and-why,
  fake-vs-real labeled. A phase is done only when its tests are green
  on real paths (doubles where the seam demands it, live where the
  criterion demands it) — never on skipped DB coverage.

## Risks / Open Questions

- RISK: Box snippet shape unknown until S0 (carried as D5). Mitigation:
  Phase 2 starts only on S0 evidence; provision-delivery mechanism is
  snippet-shape-agnostic (opaque bytes over the secret path).
- RISK: Already-provisioned `studio-bld-*` names vs the widened identity
  digest (1C.1). Mitigation: 1C.1 specifies the migration path (alias
  map vs re-provision) before any rename; no flag day.
- RISK: `degraded` state source undecided (rpt U3). Mitigation: ship
  without `degraded`; R9-equivalent step (1C.2) notes the explicit
  deferral and its unblock condition.
- RISK: Live Fly/Box behavior differs from doubles (U2). Mitigation:
  5.3 live gates are mandatory, owner-terminal, with expected evidence
  stated up front; shadow stage catches divergence before cutover.
- OPEN (superseded by S2 at plan time): approval surface — CLI ceremony
  (recommended default, deploy precedent) vs in-band/UI approval with
  the same binding+Verify core. Phase 3 is written to survive either.
- OPEN: plans storage — new `studio.plans` table (recommended) vs new
  `studio.artifacts` kind; decided in S1, implemented in Phase 2.
- Non-goals: model routing/selection (models/ owns it; OpenRouter stays
  configuration); new sandbox backends (Docker stays; sprites are the
  agent substrate, sandbox stays the untrusted-artifact substrate);
  multi-Box-folder fan-out (one configured folder; generalize later);
  UI work beyond what S2's surface decision requires.

If publish is later requested, each phase above is one publication unit,
in order; files spanning phases split at the hunk level to the earliest
phase they serve.
