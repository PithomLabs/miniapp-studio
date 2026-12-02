# S1 Design Settlement (hard-stop release record)

Date: 2026-12-02. The director's hard stop bars migration application
until the transaction, Slack identity, and schema designs are settled.
This record settles all three. Authored agent-side; migrations apply
owner-terminal only after the S2 gate-2 proof test lands (§4).

## Gate 1 — cursor vs marker: SETTLED

Adopted the recommendation verbatim. Meanings, now frozen:

- There is NO durable Box change-feed cursor in W2. Change detection
  = Box file ID + version/etag compared through `orch` dedup.
- `poll_cursors.page_checkpoint` holds the list `marker` for the
  in-flight scan only; it is NULL whenever no scan runs and MUST
  never be read as a position. Each poll restarts the listing from
  the beginning.
- `stream_position` (Box Events API) is unused; polling-only stands.
- `poll_cursors` carries scheduling state (`next_poll_at`,
  `interval_seconds`, `backoff_until`, `attempts`) plus scan
  accounting (`last_scan_at`, `last_scan_files`).

## Gate 2 — atomic tx composition: DESIGN SETTLED, proof in S2

`orch.DBTX` abstracts pool and tx by design
(`orch/orch.go:67-73`), and `store.InTenantTx` is the proven
composition pattern. The tick's claim tx is therefore one
`InTenantTx` body: due-select `FOR UPDATE SKIP LOCKED` → cursor
`INSERT` (idempotent seed) → `orch.Acquire(kind='cursor')` →
`orch.Enqueue` poll job → `next_poll_at` advance. No API opens its
own tx. The executable proof (`TestTickClaimsAtomicallyDB`: concurrent
ticks, one winner, no orphans) lands in S2 BEFORE any migrate.

## Gate 3 — Slack identity mapping: SETTLED

`slack_actor_bindings(tenant_id, slack_team_id, slack_user_id,
task_scope)` — team identity in the key (cross-team user IDs match
nothing); `'*'` = tenant-wide, else one named task; `credential`
names the broker-held outbound token per tenant+team installation
(bytes never in the row); owner-seeded; empty table denies all;
runtime role SELECT-only.

## Schema: SETTLED

000045 `poll_cursors` (no lease columns — `orch_leases` is the single
authority), 000046 `prompt_bundles` + `prompt_bundle_blobs` junction
(FKs both ways; GC collects only unpinned blobs), 000047 bindings.
All RLS + least-privilege; DELETE withheld everywhere (cursors
advance, bundles status-change, pins await a W6 retention slice —
recorded, not silent).

## S2 handoff

Author the tick + gate-2 proof test next. Owner migrates only after
that test exists and the S2 Neon legs pass.
