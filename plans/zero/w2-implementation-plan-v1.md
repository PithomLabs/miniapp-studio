# W2 Implementation Plan v1 — Box and Slack Intake

**Version:** v1 (this file: `plans/w2-implementation-plan-v1.md`;
first version, no prior). **Date:** 2026-12-02.
**Authority:** prompt57 — investigation + plan only. No implementation,
migrations, provisioning, live operations, spend, commits, or pushes
were performed or are authorized by this plan. **W2 implementation
requires a separate explicit owner GO.**

**Governing sources (all read, facts verified in-tree):**
roadmap v2.1 §9.4 (+ §9.9 matrix); W0 exit report + six artifacts
(`scheduler-bridge.md`, `scope-policy-envelope.md`, `prompt-bundle.md`,
`w0p-deferral.md`, `prompt-transport.md`, `j-scenario.md`) + supporting
records (`class-review.md`, `contracts.md`, `threat-model.md`,
`cost-latency.md`); `prompt56_completion_report.md` (W1 COMPLETE);
`w1-implementation-plan-v1.md`; `w1-g-matrix-v2.md`;
`w1-locking-note-v1.md`; W1 packages (`envelope/`, `orch/`,
migrations 000036–044); `gateway/`, `server/sender*.go`,
`store/artifacts.go`, `artifact/`, `connector/`; evidence logs
devtest3/4/5.

## 1. Scope and explicit exclusions

**In scope (roadmap §9.4):** durable scheduled Box polling through
the orch spine + dispatched bridge jobs; per-connection/folder cursors
with lease ownership; pagination/rate-limit/transient/restart/overlap/
duplicate handling; transactional cursor+event commit; folder-scoped
gateway-only bridge access; immutable content-addressed snapshots with
manifest digest + expiring authorized fetch reference + pre-consume
digest verification; two-way Slack (notify/clarify/reject/revise/
cancel/status) with signature verification, replay protection, actor
authz, rate limits, durable dedup, and spine-persisted clarification
state; ambiguity → human pause. Poll interval (30 s) and transport
expiry (5 min) stay provisional until W2 measures them.

**Excluded:** W3 plan-generation/approval lifecycle (no approval
binding, no agent dispatch on bundles); webhooks as correctness path
(polling-only stands; webhooks only if W0-grade support is later
proven — none exists); Composio/new queues/DBOS/new authority stores
(§5 of prompt57); Box/Slack credential creation or rotation mechanics
beyond using already-provisioned connectors; production rollout
(W6); any commit/push/merge.

## 2. Baseline

- Commit: `8df9d32` ("prompt52"); tree carries **114 uncommitted
  entries** across the v4, WU, W0, and W1 tracks (verbatim status in
  the P7 report Appendix A). W2 implementation MUST record its own
  file-attribution log from day one: every created/modified file
  listed per slice, so the eventual review can isolate the W2 diff
  from the multi-track tree (§12).
- W1 prerequisite accepted COMPLETE per the P7 report; its review
  findings stay closed. Reopen only on a concrete W2 dependency
  defect — none was found (§4).

## 3. What exists vs what is missing (observed, not assumed)

### 3.1 Genuinely operational — W2 composes these, rebuilds none

| Need | Existing implementation | Consume as |
|---|---|---|
| Content-addressed bytes | `studio.artifact_blobs` (mig 000021; RLS; 50 MB cap) + tx-atomic write in `server/sender_fetch.go` settleTx + `store/artifacts.go:LoadBundle` | Snapshot blob rows |
| Bundle identity discipline | `artifact/` (pure: canonical digests, path validation, size caps) | Manifest hashing rules |
| Cursor ownership | `orch.Acquire/Verify/Release` (leases + fencing) | One-owner-per-cursor |
| Poll dispatch | `orch.Enqueue/Claim/Done/Fail` (transactional outbox) | Due-poll rows |
| Event collapse | `orch.TryInsert/Get` (dedup) + `DedupKey` | Provider-event + file-identity keys |
| Backoff/attempt state | `orch` journal (`Append/ListSince`) + leases | Attempt history, wake state |
| Ambiguous outcomes | `orch.Record/Reconcile/ListOpen` (UNKNOWN) | Unclear poll/fetch results |
| Bridge identity | `orch.Register/CheckConnection` + allow-lists | Per-connection folder scope |
| Quota guard | `orch.TryConsume` (budgets) | Poll/Slack rate accounting |
| ID generation | `orch.StudioID` | Cursor/bundle/fetch-reference IDs |
| Sprite push transport | `server/sender.go` (SKIP LOCKED dispatch) + `gateway/` signed protocol (`Sign/Verify`, outbox, deliver) | Poll-job commands + delivery commands (new KINDS, §6) |
| Slack shape validation | `envelope/slack.go` (RT0, 57-test suite) | Event/command envelope parsing |
| Frozen designs | scheduler tick + commit shape, bundle semantics, transport properties, class table (poll tick = B, cursor state = D, clarification wait = D) | Normative behavior |

### 3.2 Missing — the actual W2 build

1. **No Box client code exists** (word-boundary grep: zero hits
   outside probe scripts/tests). New: bridge-side poller (folder
   list, pagination, versions/etags, download) speaking through the
   Sprites gateway proxy the owner already configured; orchestrator
   tick claiming due rows and settling commits.
2. **No Slack code exists** beyond envelope shape validation. New:
   Events receiver (URL verification, HMAC signature, timestamp
   replay window, idempotent ingest), chat poster, actor→tenant/task
   authorization mapping, clarification-state read/write on the
   spine.
3. **No prompt-bundle manifest rows.** `studio.artifacts.kind` is a
   closed CHECK list bound by FK to `studio.builds`; pre-build
   intake bundles do not fit it. New table required (§7).
4. **No poll-cursor rows.** New table required (§7).
5. **No Studio→Sprite delivery command.** W0 proved `fetch_artifact`
   is Sprite→Studio egress and cannot be reused; the new delivery
   command (manifest ID/digest + expiring fetch reference) is a new
   sender command kind + gatewayocking + fetch-verify endpoint.
6. **No generator-side digest check.** The seam (fetch API + verify
   helper + typed refusal) is W2's; the generator is its first
   consumer, tested via fake.

## 4. W1 interfaces consumed (exact)

`orch.Acquire/Verify/Release`, `orch.Append/ListSince/LatestSeq`,
`orch.Enqueue/Claim/Done/Fail`, `orch.TryInsert/Get/DedupKey`,
`orch.Record/Reconcile/ListOpen`, `orch.Register/SetState/
CheckConnection/ValidateAllowList`, `orch.SetCeiling/TryConsume`,
`orch.IsFrozen/CheckFrozen`, `orch.StudioID`, reaper
`DryRun*/Purge*` for retention; `envelope` Slack/receipt validators;
`gateway.Sign/Verify` + sender dispatch for transport. No W1 source
change is anticipated; any required change is a finding, not a quiet
edit (W1 findings stay closed per prompt57 §2).

## 5. Architecture and data flow

New package `intake/` (Box poller, tick scheduler glue, snapshot
assembler, Slack receiver/poster, fetch-reference issuer/verifier).
Placement per class table: poll tick = Class B one-shot jobs claimed
from the outbox; cursor rows + clarification waits = Class D durable
spine state; webhook-style ingest (Slack Events; Box later if ever) =
Class A verify+enqueue with no waits.

**Box flow:** tick (orch-owned schedule) → `Claim` due poll row →
lease cursor (`Acquire`) → dispatch poll job to the connection's
bridge sprite (sender command, gateway-signed) → bridge lists via
gateway proxy, downloads changed files → orchestrator commits ONE tx:
`UPDATE poll_cursors` + `INSERT` normalized events (deduped by
provider event ID + Box file ID/version) + blob rows + bundle manifest
row → settle outbox row (`Done`; `Fail` + backoff state on transient).
Crash anywhere before commit replays the poll; dedup + cursor make it
effective-once. Overlap collapses by dedup key. Rate-limit/transient:
backoff with jitter, cursor unmoved, attempt journaled. Bridge sees
only its allow-listed folder; credentials never leave the gateway.

**Snapshot flow:** assembler groups frozen files per `prompt-bundle.md`
(explicit refs → conventions → folder relations → agent NL reading;
settling window groups arrival, never meaning) → writes blobs +
manifest row (sorted `path:digest:size` hash, file IDs, versions,
sizes, digests, policy/skill refs, intake context) → generator path
receives manifest ID/digest + expiring fetch reference only →
generator fetches and re-verifies digest pre-consume; mismatch =
typed refusal + UNKNOWN + human-visible pause. Ambiguous grouping →
Slack clarification + Box record, task waits on the spine (Class D).

**Slack flow:** Events receiver verifies URL challenge/HMAC/timestamp,
maps actor→tenant/task (deny-closed), dedups by event ID in
`orch_dedup`, enqueues Class A → clarification answers advance waiting
spine rows; outbound notifies (post/clarify/reject/revise/cancel/
status) go through the outbox (Class B retry) with per-tenant rate
accounting via budgets. No raw prompt bytes, snippets, tokens, or
secret-bearing paths in any Slack payload, log, or receipt.

## 6. Ordered implementation slices

Dependencies only; no step starts until its deps are green.

- **S0 — Baseline + scaffolding.** Record tree baseline (commit +
  status hash); `intake/` skeleton; Taskfile targets
  (`w2:check`, `w2:probe:*`); file-attribution log opened. Dep: GO.
- **S1 — Migrations 000045–046** (authored agent-side, applied
  owner-terminal): `poll_cursors`, `prompt_bundles` + RLS + least-
  privilege grants incl. negative-control test. Dep: S0.
- **S2 — Cursors + tick.** Cursor claim/commit helpers on
  leases+outbox+journal; tick claiming due rows; busy-guard;
  backoff/journaling; crash/overlap/restart tests with fake bridge
  surface. Dep: S1.
- **S3 — Bridge Box poller.** Folder list/pagination/version/download
  through gateway proxy; folder-scope enforcement test (bridge
  cannot escape allow-list); transient/rate-limit mapping to
  backoff. Dep: S2 (fake-bridge legs can parallel S2).
- **S4 — Snapshots.** Assembler per frozen grouping rules; blob+
  manifest commit; manifest-hash/golden tests; ambiguous-grouping →
  clarification stub (wired in S6). Dep: S1; needs S3 for live legs.
- **S5 — Delivery command + fetch verification.** New sender command
  kind; expiring scoped fetch reference (issue/verify/expiry/nonce);
  gateway-signed; generator-side verify helper + mismatch-refusal
  tests; oversized-bundle caps. Dep: S4.
- **S6 — Slack.** Receiver (challenge/HMAC/replay/dedup/authz) +
  poster + clarification-state spine wiring + rate accounting. Dep:
  S2 (spine), S4 (ambiguity source). Needs owner Slack reconfig (§10)
  for live legs only; fake-Slack legs run earlier.
- **S7 — Secret-absence + digest-integrity hardening.** Log/receipt/
  payload/checkpoint scrub audit + tests (§8); end-to-end fake-surface
  journey (poll → snapshot → deliver → clarify → settle). Dep: S5, S6.
- **S8 — Live verification + measurements.** Owner-terminal Box poll
  probe, Slack round-trip, expiry/interval measurements to revisit
  the 30 s / 5 min provisionals. Dep: S7 + §10 owner actions.

## 7. Migration design (minimum: two)

- **000045 `poll_cursors`**: `(tenant_id, connection_id, folder_id)`
  identity; `cursor` opaque text; `lease_owner/epoch/expires`
  (or FK discipline to `orch_leases` — decide at implementation,
  leases reuse preferred); `backoff_until`, `attempts`, `updated_at`;
  RLS tenant policy; `studio_app` gets SELECT/INSERT/UPDATE only
  (no DELETE — cursors are never deleted, only advanced).
- **000046 `prompt_bundles`**: `(tenant_id, manifest_id)` PK;
  `manifest` JSONB (frozen §3 schema); `digest` (manifest hash);
  `status` (candidate/frozen/clarify/superseded); FK-friendly refs
  to `artifact_blobs(tenant_id, digest)` (no cascade FROM blobs —
  bundles pin bytes); RLS; app gets SELECT/INSERT/UPDATE, no DELETE
  (invalidation = status change, never row loss).
- Slack dedup reuses `orch_dedup`; clarification waits reuse
  journal+leases; no new tables for them.
- **Rollback:** both migrations ship down files (table drops) for
  dev/run DBs only; the persistent branch moves forward-only —
  rollback there means a compensating migration, never a dirty
  version edit (000036–044 precedent). Down files are exercised in
  run-DB tests, never against the persistent branch.

## 8. Test cases (map to §8 exit criteria)

Each names the proving test shape; DB-backed legs run owner-terminal
Neon, fake-surface legs run anywhere. No mock-only claim proves a
live leg — evidence is labeled `fake-surface`, `neon`, or `live`.

- Cursor-crash: kill between bridge result and commit → re-poll
  replays, single effective commit (fake bridge + Neon tx test).
- Cursor/event transactionality: commit shape asserted (cursor +
  events + blobs + manifest atomic; partial states unobservable).
- Pagination: multi-page folder collapses to one complete event set.
- Rate-limit/transient: 429/5xx/timeout → backoff+jitter, cursor
  unmoved, attempt journaled, no burn on wake-only waits.
- Restart: orchestrator restart mid-poll → resume from committed
  cursor, no loss, no dup.
- Overlapping polls: concurrent ticks on one cursor → busy-guard,
  one winner; poll/event overlap → dedup collapse to one task.
- Duplicate polling/events: same provider event twice → single
  effect (dedup key = provider ID + file ID/version).
- Snapshot digest: manifest hash golden; tampered blob → generator
  verify refuses with typed evidence; fetch of wrong-digest bundle
  fails closed.
- Authorized fetch: reference scope/expiry/nonce enforced on
  receipt; replay outside window fails; oversized bundle refused.
- Box auth: wrong/missing connector identity → refusal, no local
  fallback attempted (negative test: no credential env read).
- Slack auth: bad HMAC → 401 path; stale timestamp → replay refusal;
  event-ID redelivery → single effect; unknown actor → deny-closed;
  cross-tenant event → isolation refusal.
- Clarification state: wait survives restart (spine-persisted);
  answer advances exactly one waiter; expiry/supersede rules.
- Tenant isolation: A never reads/acts on B's cursors, bundles,
  Slack threads (RLS + negative tests).
- **Secret-absence:** scrub audit over logs, receipts, outbox
  payloads, checkpoints, Slack payloads, error strings — seeded
  canary tokens/secret spans must appear NOWHERE (negative
  assertions + `secretspan` refusal at intake boundaries).
- **Digest-integrity:** every consumer re-verifies (assembler,
  storer, fetcher, generator seam); golden vectors for the manifest
  hash.

## 9. Taskfile-first commands

- `task w2:check` — fmt/vet/build/unit/race over new+touched pkgs.
- `task w2:probe:box` / `w2:probe:slack` — read-only live probes
  (list folder; auth test), redacted evidence to `plans/w2/evidence/`.
- `task w2:live:poll` / `w2:live:slack-roundtrip` — separately
  authorized live legs (§10), evidence auto-collected.
- Owner DB legs reuse `task dev:migrate` / `task dev:test -- -run`
  with affected-tests-only scoping (standing principle).
- Every human-required CLI step gets a script + target before it is
  run; no manual command sequences.

## 10. Requirement traceability matrix

Roadmap §9.4 requirement → code → test → evidence (evidence kind in
brackets). All rows must close before W2 exit; a row closes only on a
named test + artifact.

| # | Requirement (§9.4) | Code | Test | Evidence |
|---|---|---|---|---|
| R1 | Durable scheduled polling via orch + bridge jobs | `intake/tick.go`, sender cmd kind | Cursor-crash, restart, overlap | Neon log [neon] + live probe [live] |
| R2 | Pagination/rate/transient/overlap/cursor-tx | `intake/poller.go`, mig 000045 | Pagination, 429/5xx, busy-guard, commit-shape | Neon log [neon] |
| R3 | Webhooks only if proven; poll = correctness | (no code: polling-only stands) | Overlap-collapse (poll/poll; poll/event if Slack) | Design record + tests |
| R4 | Folder-scoped gateway-only bridge | `intake/bridge.go` + `orch.CheckConnection` | Scope-escape negative, no-fallback negative | Suite [fake-surface] + live [live] |
| R5 | Immutable snapshots in artifact store | `intake/snapshot.go`, mig 000046, blobs | Manifest golden, tamper-refusal | Suite + Neon log |
| R6 | Manifest ID/digest + expiring fetch ref; verify pre-consume | `intake/fetch.go`, sender cmd kind | Scope/expiry/nonce/replay, generator-seam verify | Suite [fake-surface] + Neon |
| R7 | Secrets out of logs/receipts/dispatch | scrub call sites + `secretspan` | Canary-nowhere audit | Audit log + suite |
| R8 | Two-way Slack + sig/replay/authz/ratelimit/dedup | `intake/slack.go` | HMAC/timestamp/redelivery/actor/tenant negatives | Suite [fake-surface] + live round-trip [live] |
| R9 | Durable clarification state on spine | journal+leases rows | Wait-survives-restart, single-advance | Neon log [neon] |
| R10 | Ambiguity → human, never guessed | `intake/group.go` routes + Slack/Box record | Ambiguous-grouping pauses (no auto-task) | Suite + live |
| R11 | Interval/expiry measured (30 s / 5 min provisional) | measurements, config knob | Poll-latency/cost sampling | `plans/w2/evidence/` measurements [live] |

## 11. Live verification and owner-only actions

1. **Apply migrations** 000045–046 (`task dev:migrate`) — owner-
   terminal, before any Neon leg. Forward-only on the persistent
   branch.
2. **Neon DB legs** (`task dev:test -- -run '<affected>'`) —
   owner-terminal; scoped per standing principle.
3. **Slack app reconfig** (dashboard, owner-only): enable Events API,
   set Request URL to the authorized receiver endpoint, add
   `chat:write` (+ `users:read` iff actor mapping needs it —
   justify at implementation), keep least privilege otherwise.
   Signing secret already present ✓. Current state (events OFF, no
   URL, read-only scopes) CANNOT support R8 live legs — this is
   condition C1 in §14.
4. **Box folder allow-list**: confirm the intake folder ID(s) per
   connection for `orch.Register` allow-lists. Connector itself
   already works (W0 probe) — no new Box app needed.
5. **Live legs** (`w2:live:*`, each separately authorized): Box poll
   probe (list + paginate a real folder), Slack round-trip
   (post → event → dedup → reply), measurement sampling for R11.
6. **W2 implementation GO** — this plan authorizes nothing beyond
   itself.

## 12. Exit ledger (to be filled at implementation end)

| Row | PASS | FAIL | SKIP | NOT RUN |
|---|---|---|---|---|
| R1–R11 (§10) | | | | NOT RUN (plan only) |
| Gates (fmt/vet/build/unit/race) | | | | NOT RUN |
| Live legs (§11.5) | | | | NOT RUN |

SKIP≠PASS. A mock-only success is labeled `fake-surface` and never
closes a `live` row.

## 13. Acceptance criteria, risks, unresolved decisions

**Acceptance:** R1–R11 closed with named tests + kind-labeled
evidence; gates green; independent adversarial review APPROVED (or
APPROVED WITH CONDITIONS with all blockers closed); tree preserved
uncommitted; no W3 lifecycle smuggled in (approval binding absent by
grep); provisionals either measured or explicitly carried with
rationale.

**Risks:** (a) 114-entry uncommitted tree — W2 diff attribution must
be airtight or review integrity suffers (mitigation: S0 baseline +
per-slice file log; owner may require a commit boundary first).
(b) Slack Request URL needs a publicly reachable receiver — endpoint
choice (Fly app vs sprite URL) is an owner decision with security
review surface. (c) Bridge sprite wake latency vs poll overlap —
busy-guard + no-burn-on-wake rules cover it, but live timing is
unmeasured until S8. (d) Box connector rate limits unknown until
measured — R11 sampling may force a longer interval + documented SLO.

**Unresolved owner decisions:** D1: Slack receiver endpoint + scope
additions (§11.3). D2: intake folder allow-list per connection
(§11.4). D3: whether the multi-track tree needs a commit boundary
before W2 implementation starts. D4: production poll interval + fetch
expiry after S8 measurements (no pre-commit to 30 s / 5 min).

## 14. Readiness verdict and review boundary

**Verdict: CONDITIONALLY READY.** No code blocker exists — every
durable primitive W2 needs is implemented, reviewed, and Neon-proven.
Conditions: C1 owner Slack reconfig for live R8 legs (fake-surface
legs proceed regardless); C2 owner GO + migration application;
C3 baseline/attribution discipline for the uncommitted tree (D3).

**Independent review boundary (for the eventual implementation):**
reviewer-separate session over the W2-attributed diff only (S0 log
defines it); scope = R1–R11 closures, new-command threat review
(fetch-reference auth/expiry/nonce, Slack receiver auth), secret-
absence audit rerun, migration/grant least-privilege check, and live-
evidence verification. W1 internals are out of scope unless a W2
dependency defect is demonstrated. W3-smuggle check (approval/dispatch
grep) is a mandatory review gate.


