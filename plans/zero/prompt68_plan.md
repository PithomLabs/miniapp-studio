# Prompt68 Consolidated Implementation Plan (planning-only)

Repo root: `/home/chaschel/Documents/go/miniapp-studio`. No code changes authorized by this plan; implementation needs separate Owner authorization per work unit.
Research refs: prior results 1–6 (full data + notes read; preserved per-section below).

## 1. Executive recommendation

**Reuse (existing, verified in source):** Kernel v0 K1–K8 + `pgstore` canonical adapter + `kerneltest` conformance + `minirun` Class B/C runners + `dryrun` golden harness (ref 4); declaration-only generation lane `generate.Generate` + `spec.Validate` + Go admission `admit.CheckEx` + digest-bound approval ceremony (ref 6); 29 Miniapp ClassA tools + gateway dispatch + HMAC callback ingest as the canonical MCP delegation surface (ref 2); `secrets/` + `secretspan/` + `agentenv/` + `Taskfile.cred.yml`/`scripts/cred/` as the per-Miniapp secrets template (ref 3); Studio Neon vs Miniapp PG table inventory + read APIs as the introspection contract base (ref 5); frozen roadmap8.3 architecture, plan v2 work-unit decomposition, prompt67 clearance (ref 1).

**Build new (minimal):** MCP adapter as thin wrappers over canonical tools (read-first, then scoped writes); per-Miniapp secrets scaffold generator (registry manifest → registry + setup script + doctor + Fly sync); bounded read-only Miniapp-PG introspection (allowlisted views, read-only cred); skill artifact format + DAG composition docs; Class B/C narrow remediations (K3-on-tick decision, batch cancel, class-mismatch refusal); WU-RTD PG-native waits (planning only here).

**Defer:** remote MCP transport/OAuth, Vault/Bao, second PG adapter, DBOS, 9th primitive, full 16-skill port, live provider credentials, UI, post-handoff monitoring (boundary change), geninput/genbuild lane (wire-or-delete decision).

**Decisions needed from Owner:** (D1) K3 authorization on tick/batch entry: add gate vs document attributed-but-unauthorized; (D2) batch cancel API + `canceled` cursor status (migration + CHECK change); (D3) WU-RTD implementation authorization (planning only here); (D4) geninput/genbuild lane disposition; (D5) N3 repo-path record placement (memory record exists; repo path unfilled).

## 2. Verified current-state inventory

### Kernel (ref 4 — kernel/go.mod, kernel/README.md, minirun/, idempotency/, journal/, retry/, receipts/, audit/, pgstore/, kerneltest/, dryrun/)
- Symbols: `Tick`, `runWinner`, `awaitOrAdopt`, `startRenewal`, `Store{Claim,Complete,Fail,Lookup,Adopt,Renew}`, `Fence.Check`, `Runner`, `OutcomeForClass`, `DoEffect`, `AdoptAndDecide`, `DecideAtomic` (memory + pg tx), `DoRetry/DoResolve/DoResume/ResumeEffect/DoReconcile`, `RunBatch`, `acquireItem`, `runItem`, `itemsDigest`, `Cursor`, `MemoryCursor`, `Join`, `ProviderKey`, `AttemptCtx`, receipt/audit stores.
- Migrations 000001–000006: audit+idempotency, effects+attempts+receipts, cursors, fences (generation/lease_until), cursor version+digest, typing (object/correlation/provenance/digest, actor/digest).
- Tests: `CheckTick/Batch/DoEffect`, `CheckFencedLeases/TickRedrive/DoEffectFences`, `CheckBatchRedrive/Cursor/BatchKeyIsolation`, `CheckAuthorizedLifecycle/AtomicRace/AtomicCrash/SuccessReadbacks/EvidenceFailure`, PG legs on PG16:5546+PG18:5547, `TestAdoptSQLUsesDBTime`, `TestTickClosedPool`, `TestNoSilentEvidence`. T1 `kernel:test`, T2 `kernel:test:db`; **no T3 task exists**.
- Gaps: Class D absent (explicit, minirun.go:12); K3-on-tick missing; batch cancel/revoke missing; T3 undefined; suite-green not re-run (read-only task).

### Generation + admission (ref 6 — generate/, geninput/, genbuild/, wizard/, cmd/studio/app*.go, spec/, runner/, admit/, testrun/, approve/, deploy/)
- Live lane only: `wizard.Run` → `generate.Generate` (one attempt, `collectOne` exactly-one-file, provenance stamp, re-validate, ContentHash). `BuildCorrectionPrompt` has no caller. genbuild lane has zero production callers (dead).
- `CapabilityOp.ExecutionClass` declared+validated (`checkAxes`: class enum, risk none|read only until G-01, autonomous gate) but **never read at runtime** (`readOp` checks GET+read+allowlist only); class/placement not bound into `PermissionsOf`; review card shows no class.
- Go admission: D-only determinism + crash presence + M14 crash proof; transport/kernel/coverage/module checks all-class; B/C have no distinct checks. Manifest enum enforced; `curatedSDKs` empty.
- Tests: axes tests, admit enum/determinism/transport/kernel/crash-proof matrix (12 subcases), generate redaction/identity tests, runner admission tests. Gaps: class/behavior mismatch undetected; agent prohibitions prompt-level in this layer; `Summarize` counts non-recursive vs admission recursive; Go code never runs (`RunRelease` = `DryRun` on spec; service entry verify-only).

### MCP / interaction (ref 2 — plans/roadmap_mcp.md, tools/, server/, gateway/, agentlaunch/, agentenv/, intake/, approve/, deploy/, orch/)
- **No MCP exists**: zero `mcp|MCP` hits in Go code, no SDK dep, no stdio/JSON-RPC/SSE. Roadmap: interop-not-authority, read+scoped-write surface, approval/deploy unexposed, 8 security rules, sequence canonical-API → read-only → scoped mutations.
- Canonical surface: 29 tools via `server/invoke.go` choke point; gateway HMAC envelope + durable commands + outbox; local B0/B1 manual bridge; `approve.Ceremony` interactive-only; `TestArtifactDecideNotRegistered` pins human boundary.
- Gaps: no MCP adapter; no MCP result-submission path (gateway uses HMAC callbacks, local B0 retired); agent must not self-answer `question.answer` (attribution); no plan-revision tool; no local transport/daemon; no OAuth (file-bound creds only).

### Secrets (ref 3 — secrets/, secretspan/, agentenv/, cmd/studio/config*.go, secretload.go, devsecrets.go, devserve.go, servecontrol.go, scripts/bootstrap.sh, scripts/cred/, Taskfile.cred.yml, Taskfile.dev.yml, docs/provisioning-runbook.md)
- Registry: `Variable` metadata-only, `NewRegistry` validation (no secret defaults, no secret `cli` consumer, ≥1 env), `FlySecrets()` structural rule, 14 pinned Studio entries / 4 secrets. Loader precedence flag>env>_FILE>dotenv>default with multi-source refusal; `Provenance` shares `sources()`. Strict dotenv parser with bounds; `OpenSecure` O_NOFOLLOW+0600; reference renderer with fail-closed placeholders; DSN + 14-pattern span redactors; `agentenv.Build` fresh-env with secret/credential-name refusal.
- Flows: `task ops:bootstrap` (TTY, no-echo, atomic 0600), `task dev:secrets-validate`, `task cred:doctor` (verb exits 0, wrapper gates), issue/rotate with fingerprints, restart-is-rotation, manual `fly secrets set` (no automation).
- Gaps for per-app: singleton `StudioRegistry()` + hardcoded `agentenv.checkName`; no registry manifest input; no per-app setup script (`wizard.Scaffold` emits only intent.md); doctor iterates Studio registry; env separation declared but unstored; Fly Sandbox injection entirely missing; `deploy/bundle.go` refuses credential-shaped content (guardrail to keep).

### Operational metadata (ref 5 — store/migrations/, kernel/pgstore/, tools/build.go, server/, cmd/studio/appops.go, broker/, orch/, receipts/, dbenv/, Taskfiles, ADR-016)
- Studio Neon: runs, deployments, builds/turns/questions, commands queue, approvals, conversation_stream, automations, orch_journal/outbox/leases/dedup/freeze/budgets/unknown, bridge_lifecycle, poll_cursors, sprite receipts, grant ceremonies, capability grants, workload bindings (definer fns only), attestations, broker credentials/leases.
- Miniapp PG (kernel tables): audit events, idempotency (+generation/lease), effects+attempts+receipts, cursors (+version/digest). Read APIs are point-lookups only (`Lookup/Attempts/List/Load`), no list-all.
- Gaps: no scheduler/cron table (scheduling external); question/register approval tools, some migrations, gateway status, invoke/callback, orchestrate/intake paths not opened; `studio Neon` vs Miniapp PG authority split is the binding constraint.

### Docs / boundaries / reference (ref 1 — roadmap8.3.md, roadmap_mcp.md, mom_n_pop_primitives_plan_v2.md, adv_review_prompt67_clearance.md, roadmap8.3_status.md, Mom-n-Pop-Skills-main, prompt68.md)
- Frozen: product boundary, three-plane/two-loop, authority model, K1–K8 set, 21 invariants, Phase 0–6; changes need Owner amendment (+ §3.7.6 for Kernel). Plan v2: Kernel v0 sufficient, per-op class, one Miniapp for 16 skills, WU decomposition, PG-native WU-RTD (not DBOS). Clearance: CLEARED, N1+M4 closed, N2 aligned, N3 correctly unimplemented.
- Mom-n-Pop checkout accessible: 16 skills, 3793 SKILL.md lines (wc-verified); slices nominated (estimate=A, voicemail-tick=B, CSV-import=C, approval-wait+payment=D).
- **N3 status exactly as found:** RECORDED in `personal_project:miniapp-studio/go-plane-prereqs.md` ("NOT implemented in the N1/M4/N2 clearance pass — this note is the record"; HasGoFiles must propagate walk errors + symlink-loop regression test before any Go plane); repo-root `go-plane-prereqs.md` does NOT exist (clearance §G repo path still unfilled). Non-blocking.

## 3. Target interaction architecture

Two directions (ref 1 §9, ref 2 §3). Agent→Studio: requests (context/state queries, work submission, progress/result reports, revision follow-ups). Studio→agent: durable command dispatch + lifecycle (assign/continue/cancel/status/fetch) with exactly-once rows and gateway acks. MCP mirrors this: tools submit/query; results arrive as events/ingest, never direct state writes.

```
agent ──MCP tools──▶ Studio canonical tools ──▶ PG (Neon) state machines
  │                        │ invokeToolTenant (tenant+cred+idempotency)
  │                        ▼
  │                 sender loop ──HMAC commands──▶ gateway/harness
  │                        ▲
  └────events/stream◀── ingest_event (dedup) ◀──HMAC callbacks──┘
```

State boundary: Studio Neon owns workflow/approval/dispatch state; Miniapp PG owns K5/K6/K8/K4 evidence; no unified post-handoff log (ref 1 §1.4). Credential boundary: MCP resolves actor/tenant/client from operators/keys files per request; never forwards bearer tokens; agents get `agentenv.Build` env + proxy token only (refs 2, 3). Human boundary: approval/merge/deploy and `artifact.decide` never exposed (refs 2, 6).

## 4. MCP implementation

- Minimal tools: context (`build.packet`, `conversation.stream`, `spec.get`), state (`build.status`, `conversation.get/list`, `artifact.status`, `activity.list`), submission (`conversation.create`, `message.send`, `build.create`, eligible `build.cancel`), result intake (new thin authenticated equivalent of HMAC `ingest_event` writing `attempt_result` + artifacts through existing verify — not raw SQL), revision via defined `message.send` follow-up mapping.
- Resources/schemas: build status view (build+turn+open questions+commands+approvals), unified stream with `after_seq`, evidence bundle (artifacts+verifications+runs+decisions+spec), strict-decode inputs (unknown fields rejected), keyset pagination, secret scrubbing on read.
- Local transport + auth: Streamable HTTP first on loopback `net/http` server (multi-client fan-out; no stdio code exists); stdio later only if a bundled client needs subprocess launch. AuthN: operators/keys files → actor/tenant/client per request (loopback-bound or owner-only socket/secret); remote OAuth deferred per prompt68.
- Read vs scoped-write: reads delegate to canonical read tools; writes only through state-machine-guarded tools with `IdempotencyKey` + dedup + lease/freeze/revocation/budget gates (`orch.*`); approval/deploy tools absent.
- Lifecycle ops: task create/status/cancel mirrored on `transitionBuild` edge table; gateway-owned builds ineligible for local ops (B0 rule).
- Idempotency: `IdempotencyKey` per Invoke + payload-fingerprint conflict, `(tenant,build,event_id)` ingest dedup, gateway claim dedup with stored-response replay.
- Vendor neutrality: official Go MCP SDK, 2026-07-28 protocol, stateless handlers delegating to canonical services; no direct Neon/SQL/shell/FS/Fly tools; MCP independently versioned, never a K2/roadmap prerequisite.

## 5. Generated Miniapp secrets experience

- Registry: per-app manifest (TOML/JSON: name, sensitivity, rotation, consumers, environments, note, defaults) validated by reused `NewRegistry` rules → emitted `<App>Registry()` constructor; generated completeness tests (FlySecrets pin, no-secret-cli, no file-shaped secrets). Parameterize `agentenv.checkName` over the emitted registry.
- Interactive script: per-app `setup.sh` from portable core — TTY check, iterate `list-secrets`/`list-secret-files`, no-echo prompts, `validate-secrets` on temp file, atomic 0600 install; no systemd/users/sudo. Dev path: `dev serve-init` O_EXCL-0600 generation pattern.
- Storage: local 0600 dotenv + secret files; hosted Fly vault (inject at boot, never readable back); tenant credentials future broker leases only (scope + loader refusal already structural).
- Validation/readiness: `config template|validate-secrets|list-secrets|list-secret-files|cred-doctor` verb set (names-only output); doctor row states `ok|missing|conflict|failed|skipped|unknown`, verb exits 0, Taskfile wrapper gates.
- Rotation: explicit re-entry + restart (no hot reload); token issue refuses overwrite, rotate requires existing; dev password rotation explicit-flag only.
- Env separation: manifest per-var environment scope; per-env dotenv paths + plan checks (prod requires Fly secrets, dev allows local files); loader unchanged (env-agnostic); `secrets-plan --env` local-only.
- Taskfile targets (EXACT user commands): `task <app>:setup` (interactive install), `task <app>:doctor` (readiness gate), `task <app>:validate` (strict parse + FlySecrets presence), `task <app>:plan -- <env>` (per-env key plan, local only), `task <app>:fly-sync -- <fly-app>` (validated `fly secrets set` from local file via file args + `[env]` render; never `echo`), `task <app>:issue` / `task <app>:rotate` (delegation tokens, `CRED_OUT` required).
- Fly Sandbox injection: least-privilege — only the app's `FlySecrets()` names, only after admission+tests pass, recorded digests (`fly secrets list` names+digests), disposable sandbox, no Studio/Neon/Box/unrelated secrets; insertion point is `wizard.Scaffold`.
- Redaction/agent isolation: keep bundle credential scan (refuse-to-ship), placeholder fail-closed parsing, multi-source/secret-flag refusal, `TEST_DATABASE_URL`-style carve-out for dev-only vars; agents get `agentenv.Build` env (secret names, `_FILE` siblings, credential segments refused, 8KB cap) — values never in code/Git/logs/MCP/plans/PRs/agent env.

## 6. Operational metadata + MCP introspection

- Minimal contract on EXISTING tables (no new tables): Studio side — builds/turns/questions status, commands queue state, approvals decisions, orch_journal/unknown/freeze/budgets booleans, runs/deployments; Miniapp side — kernel audit events, idempotency outcomes, effect states+attempts, receipts, cursor offset/status/report. Expose via small generated allowlisted views + existing point-lookup APIs composed into bounded list endpoints (keyset, limits, deadlines).
- Example NL queries → structured returns: "is build X done?" → `{status, turn, open_questions[], approvals[]}`; "what failed in batch Y?" → `{cursor:{offset,status}, report:{total,completed,failed,errors{...}}}`; "is effect Z decided?" → `{state, attempt, receipt_digest}`; "anything quarantined?" → `{unknown:[{key,since}]}`. All redacted (`RedactSecretSpans`, `RedactDSNText`), audited, paged.
- Auth boundaries: explicit identity+env per request; owner-registered connection only; read-only credential (app role zero table privileges, definer fns); allowlisted views; no arbitrary schema crawl or SQL tools; no K5–K8 duplication; Studio plan approval ≠ Miniapp business approval (distinct IDs/semantics).
- Handoff/dev-vs-post-handoff split: introspection scoped to local dev/troubleshooting over the registered connection; any ongoing post-handoff Studio monitoring is a product-boundary change requiring Owner amendment (ref 1 T1 guard).

## 7. Agent skill model

- Minimal artifact format: `SKILL.md` + frontmatter (name, version, description/purpose, inputs/outputs, permissions, acceptance criteria, risk/trust/placement axes) + optional `scripts/` + `references/` (per observed Mom-n-Pop layout, ref 1 §6).
- Lifecycle/provenance/versioning: versioned files, content digests pinned in plan/approval tuple (skill digests binding per roadmap8.3 §5.4); provenance = source repo + commit + digest; upgrades opt-in via re-approval (drift voids approval).
- DAG composition: skills are one-task-per-agent UNIX units; Studio outer loop composes via typed commands and phase DAG (isolated worktrees, concurrency where independent); no monolithic agent, no marketplace, no orchestration platform; skills guide harness reasoning only — never authority, never Miniapp workflows, never Kernel.
- Multi-skill workflow example: lead-to-payment master flow composes `grasshopper-voicemail-monitor` (tick → lead) → `crm-lite` (record) → `estimator-engine` (price) → owner approval checkpoint → `stripe-payments` (collect link) → `quickbooks-online` (invoice) → `outlook-graph` (follow-up email): each step a bounded skill invocation with frozen inputs, evidence outputs, and human approval at the money boundary.

## 8. Class A–D generation + guardrails

Per class — runtime behavior / artifacts / persistence / admission / tests / agent forbiddens / human review:

- **Class A (sync read/compute):** interpreter `runner.Execute` over admitted spec; artifacts intent.md + miniappspec.json; no persistence beyond run records; admission = all-class checks (transport/kernel/modules/coverage); tests = fixture dry-runs + axes tests; agents may not write code (structural: `collectOne` single-file) nor touch secrets (Studio-owned); review = capability card + fingerprint ceremony.
- **Class B (tick/one-shot):** `minirun.Tick` claim→renew→run→decide with crash-adopt; artifacts + tick audits (`tick.started/completed/failed/fenced/adopted/redriven`); persistence = K6 row (generation/lease_until/result); admission = enum + all-class checks (no B-specific rules today); tests = `CheckTick`, `CheckTickRedrive` (7), `CheckFencedLeases`; agents may not self-schedule (scheduler external) nor bypass `Lease>0`/actor gates; review sees tick identity + redrive history (needs surfacing — remediation R2).
- **Class C (batch/cursor):** `RunBatch` with digest identity + versioned cursor + abort/continue policies; artifacts + `BatchReport` + item audits; persistence = K6 item rows + `kernel_cursors` (offset/status/report/version/digest); admission = enum + all-class checks; tests = `CheckBatch`, `CheckBatchRedrive` (7), `CheckCursor`, `CheckBatchKeyIsolation`; agents may not mutate cursor directly (conditional-save only), exceed `MaxItems`, or reorder items (resume refuses); review sees batch report + partial-failure detail (needs surfacing — R2). Cancel/revoke: MISSING (R3).
- **Class D (durable waits):** absent; WU-RTD plans PG-native waits over K5/K6/K7/K8 via canonical pgstore (timers, checkpoints, restart resume, cancellation). Agents may not invent adapters/engines (frozen exclusions); review = approval checkpoint semantics + recovery evidence. Planning only here.
- Cross-class guardrails: fix class/behavior mismatch (R1: `readOp` refuses non-A; spec-vs-manifest cross-check; inverse D-indicator probe); bind class+placement into approvals if enforced; wire-or-delete genbuild lane; count parity in `Summarize`.

## 9. WU-RTD plan (planning only — implementation NOT authorized)

- Minimal runtime: PG-native wait table + state machine (PENDING→FIRED/CANCELED) + claim-due runner (single-winner Adopt shape from `batch.go`) + cancellation/revocation (fresh-K3-per-transition, `DoReconcile` quiescence shape) + due-sweep scheduler integration + dryrun wait section.
- Deps: WU-KEFFECT (K5/K7/K8) + WU-RTB/C (claim-due/cursor patterns) + canonical pgstore; no 9th primitive, no B/C/orchestrator duplication, no DBOS (re-evaluation triggers stand).
- Files: new `kernel/wait/` (or minirun-adjacent) state machine + runner, `pgstore/waits.go` conditional SQL, one new migration (template: 000003/000005 cursor pattern), `kerneltest/waits.go` conformance, dryrun Plan extension.
- DB changes: single `kernel_waits`-style table (key, state CHECK, sleep_until, version, evidence) — one migration, down-stack convergence test.
- Acceptance (Mom-n-Pop lead→estimate→approval→payment→reconciliation): lead in → estimate computed → proposal persisted + owner-approval checkpoint waits → approval resumes → simulated payment effect → UNKNOWN-quarantine path exercised → reconciliation resolves → receipts + audit complete; kill/restart resume, duplicate-approval + cancel races fenced single-winner.
- Recovery tests: crash-mid-wait redrive, lease-expiry adopt, renewal-stand-down zero-provider-calls, version-fence stale-writer zero-writes, cancel-vs-fire race, Memory+PG16+PG18 legs, `-race`.

## 10. Minimal Mom-n-Pop scope

- Representative ops: A = estimator-engine calculation (+CRM lookup alt); B = ONE voicemail-poll tick (IMAP poll → deduped lead create; alt payment-status check); C = bounded CSV import (per-row upsert, resume cursor, partial-failure report; alt contact batch upsert); D = owner-approval wait + simulated payment with UNKNOWN quarantine (WU-RTD acceptance, §9).
- Explicit NOT-ported: remaining 12 skills' full behavior; 16 deployables; inter-Miniapp framework; live Stripe/QB/Outlook/Mailchimp/Graph/Grasshopper credentials, transactions, customer comms (fixtures + deterministic fakes only); methodology docs as behavior (transformation, website-spec, hermes-ops); standing-policy engine; DBOS; 9th primitive; 2nd adapter; live Box/Slack/Sprites/GitHub/Fly integration; real payments/comms.

## 11. Dependency-ordered work units

- **WU-0 Records:** purpose: place N3 record at repo path + wire-or-delete genbuild decision record. Reuse: memory note. Files: `go-plane-prereqs.md` (repo root, Owner-placed), decision note. Deps: none. Steps: copy memory text verbatim; record D4. Acceptance: file exists, tests unaffected. T1: n/a (docs). Taskfile: none. Rollback: delete file. Deferred: none.
- **WU-MCP1 read-only MCP:** purpose: Streamable-HTTP read tools over canonical readers. Reuse: §4 readers, strict decode, scrub, keyset. Files: new `mcp/` adapter package + route wiring. Deps: none (canonical tools exist). Steps: SDK setup → handlers → authN via operators/keys → redaction → conformance tests. Acceptance: every read delegates (no direct SQL), unauthenticated refused, pagination bounded. T1: handler unit tests; T2: PG-backed read tests; T3: defined-or-dropped per D6. Taskfile: `task mcp:test`, `task mcp:serve`. Rollback: remove routes. Deferred: stdio, OAuth.
- **WU-MCP2 scoped writes:** purpose: submission + intake + cancel tools with state-machine guards. Reuse: transitionBuild, ingest dedup, orch gates. Files: `mcp/` write handlers. Deps: WU-MCP1. Steps: per-tool guard mapping → idempotency tests → attribution tests (agent cannot self-answer). Acceptance: illegal edges refused, dedup proven, approvals/deploy unreachable. T1/T2 as above. Rollback: disable write tools flag. Deferred: plan-revision tool (map to message.send for now).
- **WU-SEC secrets scaffold:** purpose: manifest → registry + setup.sh + doctor + fly-sync template. Reuse: §5 components. Files: generator additions at `wizard.Scaffold` insertion point, parameterized agentenv/doctor. Deps: D4 (lane decision). Steps: manifest schema → emit → generated-app test (validate/doctor/fly-plan). Acceptance: fresh app runs `setup→doctor→validate→plan→fly-sync(dry)` green; values never in Git/logs. Taskfile: `task <app>:{setup,doctor,validate,plan,fly-sync,issue,rotate}`. Rollback: remove generator. Deferred: Vault/Bao, per-env value store beyond dotenv paths.
- **WU-INT introspection:** purpose: allowlisted views + read-only cred + MCP query tools. Reuse: §6 contract. Files: migration(s) for views (Studio + Miniapp sides separate), read handlers. Deps: WU-MCP1. Steps: views → grants → handlers → redaction/audit tests. Acceptance: example queries return §6 shapes; arbitrary SQL impossible; dev-scope only. Rollback: revoke grants. Deferred: post-handoff monitoring (amendment required).
- **WU-SKL skills:** purpose: artifact format spec + DAG composition guide + lead-to-payment example. Reuse: Mom-n-Pop layout. Files: docs + example skills. Deps: none. Steps: write spec → validate 16-skill frontmatter → example walkthrough. Acceptance: example runs as bounded invocations with evidence. Rollback: docs revert. Deferred: marketplace/orchestration (forbidden).
- **WU-BC remediation (R1–R3):** purpose: close B/C end-to-end gaps from matrix. Reuse: minirun, admit, runner. Files: `runner/interpreter.go` (refuse non-A), spec↔manifest cross-check, D-indicator probe, review surfacing, cancel API + migration (D2), K3-on-tick gate (D1). Deps: D1, D2 decisions. Steps: per-remediation implement → kerneltest/admit/runner tests → PG16+18. Acceptance: matrix rows flip to complete; verdict B/C COMPLETE. Rollback: per-change revert. Deferred: none (blocks verdict).
- **WU-RTD (planning only):** purpose: §9 design finalized; implementation awaits Owner auth. Deps: WU-KEFFECT, WU-RTB/C (done per status — verify-elsewhere). Steps: design review → ADR-free confirmation (no §3.7.6 trigger) → auth request. Acceptance: plan approved, D-only scope held. Deferred: implementation.

## 12. Milestones + acceptance

- M1 Records + MCP read (WU-0, WU-MCP1): N3 repo record exists; `task mcp:test` green; evidence: test output + unauth-refused probe log.
- M2 MCP writes (WU-MCP2): scoped tools green with dedup/attribution proofs; evidence: adversarial test log (illegal edges, double-submit, self-answer refused).
- M3 Secrets scaffold (WU-SEC): generated app completes setup→fly-sync(dry) with zero value leaks; evidence: transcript + `git status` clean of values + redaction scan.
- M4 Introspection (WU-INT): §6 queries return contracted shapes; evidence: query/response fixtures + grant audit.
- M5 B/C COMPLETE (WU-BC): matrix verdict flips on source evidence; evidence: kerneltest+admit+runner suites green on Memory+PG16+PG18.
- M6 Skills + RTD plan (WU-SKL, WU-RTD): skill spec + example accepted; RTD implementation authorized-or-parked; evidence: review sign-off.

## 13. Boundary review (prompt68 §13 vs frozen architecture)

Each item verified against refs 1–6; no silent changes. T1 (Miniapp-PG introspection vs no-post-handoff-ops): held via dev-scope-only + amendment tripwire — no ADR now; ADR required if monitoring proposed. T2 (Sandbox trusted-eligible vs quarantine): held via admission+tests+isolation+minimal-secrets+digests — no ADR now. MCP interop (ADR 'without authority duplication' per roadmap_mcp — needed, non-freeze-reopening). Secrets-in-userland, skills-separate, per-op classes, one-Miniapp, PG-native RTD (no §3.7.6: no new primitive/adapter/dep): all consistent, no ADR. Local-first execution: strategy only, phases/gates unchanged. Prompt68 §5 principles preserved: no secret-to-agent, no MCP-to-Neon, separate DB authority, no self-approval, no hidden post-handoff ownership, no Kernel dup/2nd adapter, no unbounded tasks, no unsafe sandbox creds; N3 stays recorded prerequisite. Needed: MCP ADR (new), D1/D2 decision records, D4 lane disposition, N3 repo placement (WU-0).

## 14. Risks + genuine blockers only

- R-a (blocker if unfixed): D1/D2 undecided blocks WU-BC completion and B/C COMPLETE verdict.
- R-b (blocker): WU-RTD implementation unauthorized — Class D slice cannot start; planning only here by design.
- R-c (risk): status-doc implementation claims (ref 1 unresolved) treated as verify-elsewhere — WU deps on "done" units need code-truth confirmation before scheduling.
- R-d (risk): `curatedSDKs` empty + provider API shapes from SKILL.md only — live legs stay fixtures until Owner authorizes + shapes verified.
- No other blockers: MCP SDK, transports, and PG matrix are all available; no §3.7.6 trigger in this plan.

## Addendum A. Class B/C coverage matrix (source evidence only)

| Req | Implementation files | Tests + failure modes proven | Status | Work unit + deps + acceptance |
|---|---|---|---|---|
| B claim/fence/lease | minirun/tick.go:Tick, lease.go:startRenewal, pgstore/pgstore.go Claim (now() DB-time) | CheckFencedLeases (live-refusal, 16-way single-winner), TestTickClosedPool (fail-closed), TestAdoptSQLUsesDBTime | complete | none |
| B bounded execution | tick.go TickPolicy{Await,Lease}, awaitOrAdopt 100ms poll | CheckTickRedrive pause-before-check, still-in-progress loud error | complete | none |
| B retry | K7 Runner + OutcomeForClass; DoRetry new-key/effect-level (no in-tick loop, by design) | CheckRetry (K7), CheckDoEffect typed replays | partial | none (by design; document) |
| B crash recovery | awaitOrAdopt Adopt + tick.adopted audit gate + runWinner redriven | CheckTickRedrive crash-adopt/gen-2, renewal-stand-down zero-calls | complete | none |
| B K3 on tick | MISSING on entry; only inside-handler via DoEffect | deny-journals-nothing (effect-level only) | missing | WU-BC/D1: gate added + tests, or documented accept |
| B tenant isolation | K6 PK (tenant,namespace,key), ProviderKey, Join | isolation probes + joined-keys cross-tenant test | complete | none |
| B status/audit | tick.* audits, TickResult replay, M4 Join | CheckEvidenceFailure tick-*, CheckSuccessReadbacks | complete | none |
| C batch/item identity | minirun.go itemsDigest, batch.go Join composition | CheckBatchKeyIsolation alias groups | complete | none |
| C bounds | MaxItems>=1 pre-refusal, Lease>0 | CheckBatch bound refusal | complete | none |
| C cursor/resume | Cursor{Offset,Status,Report,Version,Digest}, pgstore/cursors.go conditional save | CheckCursor version/terminal, CheckBatchRedrive reorder/substitute/digest-tamper refusals, abort-resume 1/2/1 | complete | none |
| C partial success | OnErrorAbort (UNDECIDED+aborted→redrive), OnErrorContinue (Fail+Errors) | CheckBatch continue-partial, coherence refusal | complete | none |
| C per-item idempotency | acquireItem fresh/decided/adopt/conflict, runItem final-Renew proof | CheckBatchRedrive concurrent single-winner, crash-adopt gen-2, keyless UNKNOWN zero-calls | complete | none |
| C effect-receipt-cursor order | batch Adopt driver-only; DoEffect atomic bundle; cursor-after-item | keyless-redrive zero-provider-recall test | complete | none |
| C cancel/revoke | MISSING: no cancel API, no canceled status (CHECK running\|completed\|aborted), no K3 on batch | ctx-cancel aborts run only, no durable state | missing | WU-BC/D2: cancel API + migration + tests |
| C status evidence | batch.started/item.* audits, BatchReport | CheckEvidenceFailure batch-item, dryrun cursor section | complete | none |
| B/C generation class binding | ExecutionClass validated but never read at runtime; PermissionsOf omits class/placement | axes tests pin validation only, no enforcement | partial | WU-BC/R1: readOp refuses non-A + cross-checks + D-probe |
| B/C review surfacing | RenderCard capability-only; Summarize has class text (Go lane) with count-parity bug | no mismatch tests | partial | WU-BC/R2: surface class/report + matchGlob parity |

**Verdict: B/C NEED REMEDIATION** — kernel B/C mechanics are complete on source evidence, but end-to-end B/C is not: missing K3-on-tick (D1), missing batch cancel/revoke (D2), and advisory-only class binding with no mismatch refusal (R1/R2). WU-BC closes exactly these; WU-RTD stays D-only. Verdict derives from the matrix above, not from any status report.
