# W2 Implementation Plan v2 — Box and Slack Intake

**Version:** v2 (this file: `plans/w2-implementation-plan-v2.md`).
**Prior:** `plans/w2-implementation-plan-v1.md` — preserved unchanged.
**Date:** 2026-12-02.
**Changes from v1 (Senior Director review, 5 corrections + D3):**
(1) recurring scheduler made concrete — Studio-side tick with atomic
due-cursor claim (`next_poll_at` + SKIP LOCKED + `orch` lease), W1
confirmed to provide no scheduler loop (sender ticker is a dispatch
pump, not a due-row scheduler); (2) page-level atomic checkpoints
replace the single folder-wide commit, with explicit page/byte/tx
bounds; (3) `orch_leases` is the single lease authority (no lease
columns in `poll_cursors`) and blob retention is pinned by a
`prompt_bundle_blobs` junction table that GC must respect; (4) the
manifest digest covers the full canonical manifest (IDs, versions,
tenant/connection, grouping, policy/skill refs), with the sorted
entry list as one component; (5) Slack receiver lands on the Studio
control-plane HTTPS endpoint with an authoritative actor-binding
table and broker-delivered `chat:write` token; D3 resolved per the
recommendation (hash-based attribution, no bulk commit). All other
v1 sections unchanged in intent; affected paragraphs rewritten below.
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
- D3 RESOLVED (director recommendation adopted): no bulk commit of
  the 114-entry tree. S0 captures the tracked diff, the untracked-
  file inventory, and SHA-256 content hashes of every file; every
  later slice records before/after hashes plus W2-attributed patches
  per touched file. Pre-existing work is preserved byte-identical;
  the reviewer replays the W2 patch set onto the recorded baseline.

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

**Scheduler (Studio-owned, concrete).** W1 provides no recurring
scheduler loop: `server/sender.go:loop` is an in-process ticker pump
over `studio.commands` (dispatch pump, no due-row notion), and orch
exposes claim primitives but no tick. The smallest addition is a
Studio-side tick in `intake/` following the sender `loop`/`PollOnce`
shape (ticker + deterministic single-pass entry for tests). Each pass
runs ONE transaction per due cursor batch: `SELECT ... FROM
poll_cursors WHERE next_poll_at <= now() AND (backoff_until IS NULL
OR backoff_until <= now()) ORDER BY next_poll_at FOR UPDATE SKIP
LOCKED LIMIT N` → `orch.Acquire(kind="cursor", id=connection/folder)`
→ `orch.Enqueue` one poll job → `UPDATE poll_cursors SET
next_poll_at = now() + interval` (interval from row config; the
provisional default is 30 s pending R11 measurement). Claim+enqueue
are atomic: a crash loses at most one tick, and SKIP LOCKED keeps
multi-instance ticks collision-free (sender precedent). The Bridge
Sprite never schedules; it only executes dispatched poll jobs.

**Box flow (page-checkpointed, bounded):** claimed poll job → verify
cursor lease → dispatch to the connection's bridge → bridge pages the
folder (page cap: ≤200 entries or ≤25 MB of file bytes per page,
whichever binds first; Box `limit` ≤ 200 with marker pagination) →
orchestrator commits ONE tx PER PAGE: page events + page blobs +
page checkpoint (`box_page_token`, counts, page digest) → next page
continues from the checkpoint. A large folder therefore cannot build
an unbounded tx and a crash replays at most one page. After the final
page, a SEPARATE bundle-assembly tx groups the frozen pages per
`prompt-bundle.md` and writes the manifest row. Per-tx budget: ≤200
file rows, ≤25 MB bytes, statement timeout 30 s (fail-closed:
timeout → page replay, never partial commit). Rate-limit/transient:
backoff with jitter, cursor unmoved, attempt journaled. Bridge sees
only its allow-listed folder; credentials never leave the gateway.

**Snapshot flow:** assembler groups frozen pages (explicit refs →
conventions → folder relations → agent NL reading; settling window
groups arrival, never meaning) → writes manifest row + junction pins
(§7) → generator path receives manifest ID/digest + expiring fetch
reference only → generator fetches and re-verifies digest pre-consume;
mismatch = typed refusal + UNKNOWN + human-visible pause. **Manifest
integrity:** the bundle digest is SHA-256 over the FULL canonical
manifest JSON — tenant + connection identity, per-file Box file ID,
version/etag, content digest, size, media type, retrieval timestamp,
grouping record (rule applied + inputs), policy/skill ID+version+
digest refs, and intake context. The sorted `path:digest:size` entry
list from `prompt-bundle.md` is retained as one named component
(`entries_hash`) inside that manifest, so the frozen rule is honored
and completed, not contradicted. Ambiguous grouping → Slack
clarification + Box record, task waits on the spine (Class D).

**Slack flow (control-plane receiver):** the Events receiver is a
public HTTPS endpoint on the Studio control-plane service — NOT a
Bridge Sprite endpoint (director recommendation adopted; sprites stay
credential-free job executors). The receiver verifies URL challenge,
HMAC signature, and timestamp freshness BEFORE accepting any event;
maps actor→tenant/task against the authoritative
`slack_actor_bindings` table (§7, owner-seeded, deny-closed: unknown
actor → refusal, never a default tenant); dedups by event ID in
`orch_dedup`; and only then enqueues Class A. Authorization precedes
every resulting action: a clarification answer advances a waiter only
after the actor is proven bound to that waiter's tenant/task. Outbound
`chat:write` uses the existing credential architecture — token held in
the secrets registry, delivered to the poster via broker leases (no
new credential species, no env/config-file token). Notifies go through
the outbox (Class B retry) with per-tenant rate accounting via
budgets. No raw prompt bytes, snippets, tokens, or secret-bearing
paths in any Slack payload, log, or receipt.

## 6. Ordered implementation slices

Dependencies only; no step starts until its deps are green.

- **S0 — Baseline + scaffolding.** Record tree baseline: full
  tracked diff + untracked inventory + SHA-256 of every file (D3
  procedure, §2 — no bulk commit); `intake/` skeleton; Taskfile
  targets (`w2:check`, `w2:probe:*`); per-slice file-attribution log
  opened (before/after hashes + W2 patches per touched file). Dep: GO.
- **S1 — Migrations 000045–047** (authored agent-side, applied
  owner-terminal): `poll_cursors`, `prompt_bundles` + junction pins,
  `slack_actor_bindings` + RLS + least-privilege grants incl.
  negative-control test. Dep: S0.
- **S2 — Scheduler tick + cursors.** Studio tick (`loop`/`PollOnce`
  shape) with atomic due-claim (§5: `next_poll_at` + SKIP LOCKED +
  `orch.Acquire` + `Enqueue` in one tx); busy-guard; backoff/
  journaling; due-claim atomicity + crash/overlap/restart tests with
  fake bridge surface. Dep: S1.
- **S3 — Bridge Box poller.** Folder list/marker-pagination/version/
  download through gateway proxy within page caps (§5: ≤200 entries
  or ≤25 MB per page); page-checkpoint commit per page; folder-scope
  enforcement test (bridge cannot escape allow-list);
  transient/rate-limit mapping to backoff. Dep: S2 (fake-bridge legs
  can parallel S2).
- **S4 — Snapshots.** Separate bundle-assembly tx over frozen pages
  per grouping rules; manifest row + junction pins; FULL-manifest
  digest goldens (§5, incl. `entries_hash` component);
  ambiguous-grouping → clarification stub (wired in S6). Dep: S1;
  needs S3 for live legs.
- **S5 — Delivery command + fetch verification.** New sender command
  kind; expiring scoped fetch reference (issue/verify/expiry/nonce);
  gateway-signed; generator-side verify helper + mismatch-refusal
  tests; oversized-bundle caps. Dep: S4.
- **S6 — Slack.** Control-plane receiver (challenge/HMAC/replay
  BEFORE accept; actor-binding authz BEFORE action) + broker-leased
  poster + clarification-state spine wiring + rate accounting. Dep:
  S1 (bindings table), S2 (spine), S4 (ambiguity source). Needs owner
  Slack reconfig (§11) for live legs only; fake-Slack legs earlier.
- **S7 — Secret-absence + digest-integrity hardening.** Log/receipt/
  payload/checkpoint scrub audit + tests (§8); end-to-end fake-surface
  journey (poll → snapshot → deliver → clarify → settle). Dep: S5, S6.
- **S8 — Live verification + measurements.** Owner-terminal Box poll
  probe, Slack round-trip, expiry/interval measurements to revisit
  the 30 s / 5 min provisionals. Dep: S7 + §11 owner actions.

## 7. Migration design (minimum: three)

- **000045 `poll_cursors`**: `(tenant_id, connection_id, folder_id)`
  identity; `cursor` opaque text (provider page token); `next_poll_at`
  TIMESTAMPTZ NOT NULL (due scheduling; indexed per tenant);
  `interval_seconds` INT NOT NULL (default 30, provisional);
  `backoff_until`, `attempts`, `page_checkpoint` JSONB (last page
  token/counts/digest), `updated_at`. **No lease columns:**
  `orch_leases` is the single lease authority — cursor ownership is
  the lease row `(kind='cursor', id=connection/folder)` acquired and
  `Verify`d around every claim/commit; duplicating owner/epoch here
  is forbidden. RLS tenant policy; `studio_app` gets
  SELECT/INSERT/UPDATE only (no DELETE — cursors advance, never
  vanish).
- **000046 `prompt_bundles` + `prompt_bundle_blobs`**: bundles
  `(tenant_id, manifest_id)` PK; `manifest` JSONB (full §5 schema);
  `digest` (full-manifest SHA-256); `status`
  (candidate/frozen/clarify/superseded). A JSONB manifest cannot FK
  its blob list, so retention is pinned relationally:
  `prompt_bundle_blobs(tenant_id, manifest_id, digest)` with FKs to
  BOTH `prompt_bundles` and `artifact_blobs(tenant_id, digest)`,
  written in the same tx as the manifest row. **GC rule:** a blob is
  collectible only when no junction row references it (plus the
  W1 reaper retention horizon); the reaper gains a bundle-pin-aware
  predicate, tested by a pin-then-sweep negative test. RLS on both;
  app gets SELECT/INSERT/UPDATE, no DELETE (invalidation = status
  change).
- **000047 `slack_actor_bindings`**: `(tenant_id, slack_user_id)` PK;
  `task_scope` (tenant-wide vs named tasks); `created_by/created_at`;
  owner-seeded (dashboard/API record, never self-asserted by an
  event). The single authoritative actor→tenant/task map for §5.
  RLS; app gets SELECT only at runtime (writes are owner/admin
  operations).
- Slack event dedup reuses `orch_dedup`; clarification waits reuse
  journal+leases; no further tables.
- **Rollback:** all three ship down files (table drops) for dev/run
  DBs only; the persistent branch moves forward-only — rollback
  there means a compensating migration, never a dirty version edit
  (000036–044 precedent). Down files are exercised in run-DB tests,
  never against the persistent branch.

## 8. Test cases (map to §8 exit criteria)

Each names the proving test shape; DB-backed legs run owner-terminal
Neon, fake-surface legs run anywhere. No mock-only claim proves a
live leg — evidence is labeled `fake-surface`, `neon`, or `live`.

- Due-claim atomicity: concurrent ticks → one winner per cursor
  (SKIP LOCKED + lease); claim+enqueue atomic (no orphan jobs, no
  unclaimed dues after crash).
- Cursor-crash: kill between bridge result and commit → re-poll
  replays, single effective commit (fake bridge + Neon tx test).
- Page-checkpoint resume: kill mid-folder → replay resumes from the
  last page checkpoint; committed pages never re-fetched; assembly
  runs once over frozen pages.
- Page bounds enforced: oversized page refused/split (≤200 entries,
  ≤25 MB, 30 s statement timeout — timeout legs fail closed).
- Cursor/event transactionality: per-page commit shape asserted
  (page events + blobs + checkpoint atomic; partial states
  unobservable); assembly tx asserted separately.
- Pagination: multi-page folder collapses to one complete event set.
- Rate-limit/transient: 429/5xx/timeout → backoff+jitter, cursor
  unmoved, attempt journaled, no burn on wake-only waits.
- Restart: orchestrator restart mid-poll → resume from committed
  cursor, no loss, no dup.
- Overlapping polls: concurrent ticks on one cursor → busy-guard,
  one winner; poll/event overlap → dedup collapse to one task.
- Duplicate polling/events: same provider event twice → single
  effect (dedup key = provider ID + file ID/version).
- Snapshot digest: FULL-manifest hash goldens (mutate each covered
  field — file ID, version, tenant, grouping, policy ref — and the
  digest MUST change; `entries_hash` component golden); tampered
  blob → generator verify refuses with typed evidence; fetch of
  wrong-digest bundle fails closed.
- Blob GC respects pins: sweep over pinned + unpinned blobs removes
  only unpinned (junction-aware predicate negative test).
- Authorized fetch: reference scope/expiry/nonce enforced on
  receipt; replay outside window fails; oversized bundle refused.
- Box auth: wrong/missing connector identity → refusal, no local
  fallback attempted (negative test: no credential env read).
- Slack auth: bad HMAC → 401 path; stale timestamp → replay refusal;
  event-ID redelivery → single effect; unknown actor (no binding
  row) → deny-closed; cross-tenant event → isolation refusal;
  verify-before-accept and authz-before-action ordering proven
  (spy: no enqueue before signature pass, no waiter advance before
  binding match).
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
  authorized live legs (§11), evidence auto-collected.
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
| R1 | Durable scheduled polling via orch + bridge jobs | `intake/tick.go`, sender cmd kind | Due-claim atomicity, cursor-crash, restart, overlap | Neon log [neon] + live probe [live] |
| R2 | Pagination/rate/transient/overlap/cursor-tx | `intake/poller.go`, mig 000045 | Pagination, page-resume, page-bounds, 429/5xx, busy-guard, commit-shape | Neon log [neon] |
| R3 | Webhooks only if proven; poll = correctness | (no code: polling-only stands) | Overlap-collapse (poll/poll; poll/event if Slack) | Design record + tests |
| R4 | Folder-scoped gateway-only bridge | `intake/bridge.go` + `orch.CheckConnection` | Scope-escape negative, no-fallback negative | Suite [fake-surface] + live [live] |
| R5 | Immutable snapshots in artifact store | `intake/snapshot.go`, mig 000046, blobs, junction pins | Full-manifest goldens, tamper-refusal, GC-respects-pins | Suite + Neon log |
| R6 | Manifest ID/digest + expiring fetch ref; verify pre-consume | `intake/fetch.go`, sender cmd kind | Scope/expiry/nonce/replay, generator-seam verify | Suite [fake-surface] + Neon |
| R7 | Secrets out of logs/receipts/dispatch | scrub call sites + `secretspan` | Canary-nowhere audit | Audit log + suite |
| R8 | Two-way Slack + sig/replay/authz/ratelimit/dedup | `intake/slack.go` (control-plane receiver), mig 000047, broker token | HMAC/timestamp/redelivery/actor/tenant negatives + ordering proofs | Suite [fake-surface] + live round-trip [live] |
| R9 | Durable clarification state on spine | journal+leases rows | Wait-survives-restart, single-advance | Neon log [neon] |
| R10 | Ambiguity → human, never guessed | `intake/group.go` routes + Slack/Box record | Ambiguous-grouping pauses (no auto-task) | Suite + live |
| R11 | Interval/expiry measured (30 s / 5 min provisional) | measurements, config knob | Poll-latency/cost sampling | `plans/w2/evidence/` measurements [live] |
| R12 | Studio scheduler tick (due-claim, multi-instance safe) | `intake/tick.go` (`loop`/`PollOnce`) | Due-claim atomicity, tick-crash (≤1 lost tick) | Suite + Neon log |
| R13 | Blob retention pinned by bundles | junction table, pin-aware reaper predicate | GC-respects-pins negative | Suite + Neon log |

## 11. Live verification and owner-only actions

1. **Apply migrations** 000045–047 (`task dev:migrate`) — owner-
   terminal, before any Neon leg. Forward-only on the persistent
   branch.
2. **Neon DB legs** (`task dev:test -- -run '<affected>'`) —
   owner-terminal; scoped per standing principle.
3. **Slack app reconfig** (dashboard, owner-only): enable Events API,
   set Request URL to the Studio control-plane receiver endpoint
   (D1 adopted per director recommendation — never a sprite URL),
   add `chat:write` (+ `users:read` iff actor mapping needs it —
   justify at implementation), keep least privilege otherwise.
   Signing secret already present ✓. Current state (events OFF, no
   URL, read-only scopes) CANNOT support R8 live legs — this is
   condition C1 in §14.
4. **Box folder allow-list**: confirm the intake folder ID(s) per
   connection for `orch.Register` allow-lists. Connector itself
   already works (W0 probe) — no new Box app needed.
5. **Seed `slack_actor_bindings`** (owner/admin operation): insert
   the authorized Slack-user → tenant/task rows before S6 live
   legs; empty table = all actors refused (fail-closed start).
6. **Live legs** (`w2:live:*`, each separately authorized): Box poll
   probe (list + paginate a real folder), Slack round-trip
   (post → event → dedup → reply), measurement sampling for R11.
7. **W2 implementation GO** — this plan authorizes nothing beyond
   itself.

## 12. Exit ledger (to be filled at implementation end)

| Row | PASS | FAIL | SKIP | NOT RUN |
|---|---|---|---|---|
| R1–R13 (§10) | | | | NOT RUN (plan only) |
| Gates (fmt/vet/build/unit/race) | | | | NOT RUN |
| Live legs (§11.5) | | | | NOT RUN |

SKIP≠PASS. A mock-only success is labeled `fake-surface` and never
closes a `live` row.

## 13. Acceptance criteria, risks, unresolved decisions

**Acceptance:** R1–R13 closed with named tests + kind-labeled
evidence; gates green; independent adversarial review APPROVED (or
APPROVED WITH CONDITIONS with all blockers closed); tree preserved
uncommitted; no W3 lifecycle smuggled in (approval binding absent by
grep); provisionals either measured or explicitly carried with
rationale.

**Risks:** (a) 114-entry uncommitted tree — mitigated by the D3
hash-attribution procedure (§2), no bulk commit. (b) Control-plane
receiver is new public HTTPS surface — its threat review (challenge,
HMAC, replay, binding authz) is a mandatory S6 + review gate. (c)
Bridge sprite wake latency vs poll overlap — busy-guard + no-burn-
on-wake rules cover it, but live timing is unmeasured until S8. (d)
Box connector rate limits unknown until measured — R11 sampling may
force a longer interval + documented SLO. (e) Page-cap values
(≤200/≤25 MB/30 s) are design bounds, not measurements — S8 must
confirm or revise them with observed latencies.

**Owner decisions:** D1 RESOLVED (control-plane endpoint adopted per
director recommendation; scope additions still need owner dashboard
action, §11.3). D2 OPEN: intake folder allow-list per connection
(§11.4). D3 RESOLVED (hash attribution, no bulk commit, §2). D4 OPEN:
production poll interval + fetch expiry after S8 measurements (no
pre-commit to 30 s / 5 min).

## 14. Readiness verdict and review boundary

**Verdict: CONDITIONALLY READY (v2 revision — all 5 director
corrections + D3 incorporated; no code or live action taken).** No
code blocker exists — every durable primitive W2 needs is
implemented, reviewed, and Neon-proven. Conditions: C1 owner Slack
reconfig for live R8 legs (fake-surface legs proceed regardless);
C2 owner GO + migration application; C3 S0 hash-attribution executed
as specified (D3 procedure, not a bulk commit).

**Independent review boundary (for the eventual implementation):**
reviewer-separate session over the W2-attributed patch set only (S0
baseline + per-slice hashes define it; reviewer replays onto the
recorded baseline); scope = R1–R13 closures, new-command threat
review (fetch-reference auth/expiry/nonce, control-plane Slack
receiver auth, scheduler due-claim), secret-absence audit rerun,
migration/grant least-privilege check (incl. junction + bindings
tables), page-bound/GC-predicate verification, and live-evidence
verification. W1 internals are out of scope unless a W2 dependency
defect is demonstrated. W3-smuggle check (approval/dispatch grep) is
a mandatory review gate.


