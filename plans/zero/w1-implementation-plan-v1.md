# W1 Implementation Plan v1

**Version:** v1 (this file: `plans/w1-implementation-plan-v1.md`; first version).
**Status:** active under prompt56 autonomy (no approval pause per prompt56 §1).
**Basis:** prompt56; roadmap v2.1 §§9.3/9.9/10; review overlay ΔW1 + review
§§F/G/I; W0 exit records; roadmap8.md Phase 1.
**Base:** `main` at `8df9d32`; tree carries uncommitted v4 + WU + W0-exit work,
all preserved and untouched by W1 except where specified below.
**Scope:** W1 spine only (prompt56 §3 priorities 1–8 + §2 gate). W2+, RT-track
build-out beyond the §2 gate, production, deployment, merges, credential ops
out of scope. Tree stays uncommitted.

## 1. Reconciliation inventory (exists / reuse / greenfield)

| Surface | Verdict | Evidence |
|---|---|---|
| Lifecycle controller | EXISTS unwired | `fly/lifecycle.go:243` constructs; zero callers in `cmd/`/`server/`/`fly/` |
| Lifecycle provider verbs | EXISTS (bounded) | `fly/lifecycle_adapter.go:8-22`: provision/destroy/existence real; attach/detach via exec; SetPower refused |
| Attach/detach hold | EXISTS | `fly/lifecycle_adapter.go:66-110`: fixed hold `studio-mgmt`, 30m expiry, exec curl create/delete |
| Hold renewal | GREENFIELD | Renewal explicitly out of scope (`lifecycle_adapter.go:70`: B2-05 scope); renew verb unproven |
| Gateway sessions/claims | EXISTS, insufficient | `gateway/session.go:19-203` file-based `SessionManager`; `gateway/recover.go:28,87` file recovery — no tx atomicity with Postgres writes; reuse recovery patterns only |
| Tool-call idempotency | EXISTS (adjacent) | `server/invoke.go:19-82` form keys; `registry.ToolCall` EntityKey/EffectToken; orchestrator event dedup greenfield |
| Ingest dedup log | REUSE precedent | `store/migrations/000013_command_event.up.sql`: deduped log keyed by (build, event_id) |
| Credential leases | REUSE precedent | `store/migrations/000028_broker.up.sql` (`broker_leases`); different domain from orchestrator leases |
| Orchestrator journal/outbox | GREENFIELD | No tables; no tx outbox writer |
| Postgres leases/fencing | GREENFIELD | `deploy/lock_unix.go` is file flock (different domain); no advisory-lease tables |
| Revocation in-path | GREENFIELD | Revocation exists only for broker credentials (`000032`); execution-path checks absent |
| Freeze switches | GREENFIELD | Only kill-switch precedent comments (`server/console_stop.go:16`); no switches |
| Budgets | PARTIAL | In-memory generation byte-budgets (`control/orchestrate.go:71-108`, `control/ops.go:138`); no durable records, caps, or boundary spine |
| Reaper/orphans | GREENFIELD | Best-effort orphan-sprite removal (`tools/deploy.go:130`) + comments only; no durable reaper |
| UNKNOWN/quarantine | GREENFIELD | Quarantine mentions only in `r0/policy.go` + `sandbox/runner.go` (artifact context); no orchestrator store |
| Tenant isolation | EXISTS | RLS (`000004`/`000016`) + `store.InTenantTx` + cross-tenant negatives; harden + prove, don't rebuild |
| Bridge lifecycle | GREENFIELD | `deploy/sprite.go` provisions miniapp Sprites via owned surface; per-boundary Bridge identity/lifecycle absent |
| Class model | EXISTS (external) | `github.com/PithomLabs/miniapp` pinned (`go.mod:6`), `contract.Class*` used by `runner/`+`tools/` manifests |
| DBOS/River | CONSTRAINED | `w1pilot/` bounded pilot (must not grow); doctrine: A=Go+Neon tx, B=River+Neon, C=River-first, D=Postgres-native |

## 2. G1–G16 derivation (each G cites sources; G15 fixed)

Gaps are derived exclusively from: findings B.6/F/G/I (+D6 classes-stand,
D7 locking-fixed), roadmap §9.3 + W1 exit, overlay ΔW1, `roadmap8.md` Phase 1
items 1–10 + Phase 1 gate, prompt56 §3. No G without a citation.

| G | Gap | Sources |
|---|---|---|
| G1 | Durable journal + transactional outbox | §9.3; Ph1:2; I (I-S13 executed-only, I-S5 receipted refusals) |
| G2 | Dedup + idempotency + same-key no-double-effect | §9.3; Ph1 gate; ΔW1 |
| G3 | Postgres leases + fencing epochs authoritative | §9.3; I/D7; Ph1:4 |
| G4 | Locking-hierarchy note + crash-window tests + Fly idempotency audit | Overlay §I; W1 exit line |
| G5 | Revocation checks in execution path | §9.3; Ph1:6 |
| G6 | Freeze switches global/per-tenant | §9.3; I-S12 (via ΔW1 remainder) |
| G7 | Budgets + per-tenant/principal caps | §9.3; W0 cost ceilings; RT2 caps (aligned) |
| G8 | Stale-work reaper + failure cleanup + orphans, dry-run first | §9.3; Ph1:8 |
| G9 | Restart-safe recovery + restart/replay proof | §9.3; Ph1:2,5; Ph1 gate |
| G10 | UNKNOWN outcomes + quarantine + provider reconciliation, no blind retry | §9.3; Ph1:5; Ph1 gate |
| G11 | Tenant/workspace/connection isolation + negatives | Ph1 gate; existing RLS |
| G12 | Bridge provisioning/lifecycle, per-boundary identity, isolated Sprite, gateway-only RO | §9.3; B.6 |
| G13 | Exactly-one production `NewLifecycle` wired into server runtime | Ph1:1 |
| G14 | Identity mapping ≥128-bit + empty-scope namespace + migration/alias plan | Ph1:3; ΔW1 remainder |
| G15 | Attach/Tasks-hold renewal (FIXED scope: review §F verbatim) | Review §F; W1 exit; §9.3 |
| G16 | Execution-path hardening: per-transition authz (Ph1:6), deadlines/cancel/Retry-After/request-IDs (Ph1:8), observational power state (Ph1:7), WriteFile ctx + checkpoint race (Ph1:9), signed-gateway invariant (Ph1:10) | Ph1:6,7,8,9,10 |

## 3. RT0-gate reconciliation (§2: five W0 envelopes)

The mandatory first gate implements executable validators for exactly:
`studio-task/v1`, `studio-plan/v1`, approval commands, Slack event envelope,
receipt envelope (frozen shapes: `plans/w0/contracts.md`). Requirements per
envelope: strict decode, unknown-field rejection, exact `schemaVersion`,
malformed-input suites, goldens proving byte-compatibility with the frozen
drafts. Envelope changes take a new version + architectural justification,
never a quiet edit. Nothing in P4+ depends on a contract until its tests pass.
Roadmap-RT0 remainder maps: effect ledger → G10 rows; trust modes →
G16 authz rows; blast-radius limits → G7 rows; sync envelope + task/policy
classification → explicit OUT OF SCOPE with reason (W2/RT-track surfaces;
no W1 consumer). No silent expansion, no silent drops.

## 4. Substrate choices (each cites doctrine)

- New leaf package `envelope/` (stdlib-only): the five §2 validators +
  goldens + tests. Leaf position enforces "nothing depends until tests pass".
- New package `orch/` (one package, one file per concern): journal, outbox,
  leases, dedup, freeze, budgets, unknown, reaper, recover, bridge, hold.
  Single package keeps cross-concern tx helpers shared; files keep concerns
  separate. (Alternative package-per-concern rejected: tx plumbing would
  duplicate; premature.)
- Class A paths (validate, admit, verify-before-effect): Go handler + Neon
  tx, no queue (doctrine).
- Class B paths (poll ticks, notify fan-out, outbox dispatch): River + Neon
  with transactional enqueue (doctrine). River job definitions live in `orch/`.
- Class C/D: Postgres-native records first (durable progress, waits as rows);
  DBOS allowed only inside `w1pilot/`'s existing bounded scope. No new
  authority store of any kind.
- Migrations `000036`–`000043` (authored in P4, applied owner-terminal via
  `task dev:migrate`): journal, outbox, leases, dedup, freeze, budgets,
  unknown-quarantine, bridge-lifecycle. Convention: `studio` schema, RLS
  policies per table (follow `000004`/`000016`), CHECK state enums, down
  migrations, PG18-only features where needed (`WantPGMajor = 18` enforced).

## 5. Work breakdown (prompt56 §3 priority order)

| # | Work | Location | Invariant | Tests | Evidence | Acceptance |
|---|---|---|---|---|---|---|
| 1 | Journal + outbox | `orch/journal.go`, `orch/outbox.go`, mig 36–37 | append-only; transitions verify lease+epoch; outbox claimed exactly once; journal records executed-only effects | unit + tx-atomicity + crash-replay fault-injection | suite + migration report | gate green; goldens stable |
| 2 | Dedup + idempotency | `orch/dedup.go`, mig 39 | same key → same single effect; provider event IDs collapse | same-key no-double-effect (incl. concurrent) | suite + race | Ph1 gate item proven |
| 3 | Leases + fencing | `orch/leases.go`, mig 38 | PG advisory/table leases authoritative; epochs monotonic; every transition verifies owner+epoch; per-Sprite mutex optimization-only, never global | crash-window tests (kill mid-hold, stale-owner fenced out) | suite + fault logs | multi-instance proof |
| 4 | Revocation/freeze/budgets | `orch/revoke.go`, `orch/freeze.go`, `orch/budgets.go`, mig 40–41 | revoked/frozen/over-budget → refuse with receipt before any effect | negative-path suites | suite | refusals receipted |
| 5 | Recovery + reaping | `orch/recover.go`, `orch/reaper.go` | restart resumes from committed position; reaper dry-runs first, then reaps stale only | restart/replay fault-injection; reaper dry-run vs execute | suite + drill logs | Ph1 gate item proven |
| 6 | UNKNOWN + quarantine | `orch/unknown.go`, mig 42 | ambiguous provider result → UNKNOWN record, never blind retry; reconcile on evidence | crash-after-send drill; quarantine-before-release | suite + drill logs | zero unsafe retries |
| 7 | Isolation + Bridge | RLS hardening; `orch/bridge.go`, mig 43 | tenant A never reads/acts on B; Bridge per-boundary identity, isolated Sprite, gateway-only RO | cross-tenant negatives; allow-list tests | suite | isolation matrix green |
| 8 | G15 renewal | `orch/hold.go` + `scripts/w1/hold-*.sh` + `Taskfile.w1.yml` | renewal before 30-min expiry; restart-safe; owner-tied; expired observable, never implies health | fault-injection (failure/detach/cancel/restart/long) + live run §7 | suite + live evidence or precise blocker | §F closure |

Locking-hierarchy note (G4) is written before any P4 production wiring; Fly
provider-idempotency audit (which calls accept keys) is evidence, not
assumption. Wiring `NewLifecycle` (G13) and identity mapping (G14) land inside
priority 5/7 work with their own tests.

## 6. G1–G16 matrix skeleton (P3 completes pre-implementation)

Columns per G: work item + owning package | regression/fault-injection test |
live-verification yes/no | evidence artifact | exit criterion. Rows: G1–G16
per §2 (G15 carries review §F verbatim scope). Rule: a row is complete only
when its test exists and its evidence is collected or its live step is
owner-scheduled with a pre-registered procedure. "Covered by leases" (or any
broad hardening claim) never closes a row — rows close on named tests.

## 7. G15 live procedure (pre-registered, I-S9 shape)

Top unknown (honest): the vendor Tasks API renew verb is unproven — the
adapter today only creates/deletes the `studio-mgmt` hold via exec curl.
Renewal design = re-assert before expiry + verification read-back where the
API allows; the live run proves or refutes the exact call shape. Fallback if
re-assert is refused: delete + recreate inside one fenced window with
double-hold detection. Expiry observability uses the same read-back; if the
API exposes no hold state, expiry is proven by clock + failed-use evidence.
Proven 2026-12-01: single GET returns a flat object, list GET returns
{"tasks": [...]}; responses carry expires_at while requests send expire;
POST create returns 201; default expiry is exactly 30m. POST re-assertion
over an existing hold returns 409 ("already exists") without refreshing,
so renewal is delete + recreate with read-back verification on both ends
(ties pass: second-precision timestamps); re-assert-only is refuted.

- Prereqs: owner-authorized Sprite (attach rights), owner terminal, synchronized
  clock, `Taskfile.w1.yml` targets (`w1:hold:attach|status|renew|detach`) +
  `scripts/w1/hold-*.sh` (read-only except the explicit renew/detach verbs).
- Commands: attach → status (hold present, expiry timestamp) → renew →
  status (expiry advanced, single hold) → detach → status (absent).
- Expected outputs: expiry timestamps advance monotonically; exactly one hold
  at all times; detach removes it; post-expiry use fails observably.
- Known answers: hold name `studio-mgmt`; default expiry 30m; longer hold only
  on measured session-duration evidence.
- Fault-injection (no live access needed): renewal failure, detach, cancel,
  orchestrator restart mid-hold, long-session simulation against a fake
  Tasks surface. If live authorization/spend is unavailable: precise blocker
  (what is missing + safest next action), never weakened proof.

## 8. Review points, evidence, stops

- RV-W1 (reviewer-separate, owner-scheduled, prompt54 mechanics): adversarial
  review of the actual implementation + evidence with P0–P3 findings and a
  verdict; security-sensitive and cross-package slices get explicit focus.
  Implementer remediates with regression tests; no self-approval anywhere.
- Evidence discipline: PASS/FAIL/SKIP/NOT RUN with SKIP≠PASS; redacted
  evidence under `plans/w1/evidence/`; builds to `/tmp`; Taskfile-first human
  procedures; DB suites owner-terminal (`task dev:test`), migrations
  owner-applied (`task dev:migrate`); tree uncommitted.
- Stop conditions (prompt56 §5): genuine architectural conflict, boundary
  violation, unavailable required external authorization, or material
  cost/risk outside scope — report the precise blocker + safest next action.
- Non-goals restated: W2+, RT-track build-out beyond §2, production,
  deployment, merges, credential ops, MiniappSpec changes, `w1pilot/` growth.

