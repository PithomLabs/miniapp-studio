# Prompt 80 — Live milestone gates (milestone 3 contract)

Date: 2026-12-08. Authority for the B0–B5 strip, superseding the
2026-11-27 baseline snapshot (see ui-contract.md amendment note).
Owner-commissioned derivation rules: explicit and frozen here, never
ad-hoc inference. States: passed | blocked | incomplete | unverified.

## Discovery result

No gate/milestone/maturity table exists in Studio (all migrations
000001–000065 searched). `server/projectstate.go` is the closest
precedent: it derives blockers from live row predicates rather than
a gates table. This contract follows that precedent.

Project-scoped sources exist ONLY for B0 and B1. Everything else
resolves to unverified-with-cause — that is the truthful output,
not a gap to fill with proxies (tenant-wide bridge state or
apps-lineage rows must never pose as project gates).

## Predicates (evaluated per project, timeless — no wall-clock input)

### B0 — Task and conversation management

Sources: intents, plans, approval_requests (all project-scoped).

- passed ⟺ latest intent is approved AND latest plan is approved.
  Evidence: intent + plan ids/versions/states, deciding approvals'
  decided_at. Timestamp: latest decision instant.
- blocked ⟺ not passed AND (a pending approval exists (any expiry)
  OR a denied approval exists). A lapsed pending request with no
  successor needs attention — expiry does not clear the gate.
  Evidence: pending/denied request ids, subjects, expires/decided.
- incomplete ⟺ otherwise (no intent; submitted; draft/proposed
  without approval activity). Evidence: latest intent/plan states.
- unverified ⟺ (reserved) source unavailable. Note: page loads are
  all-or-nothing, so source failure surfaces as the 503 page, not
  per-milestone unverified. Unverified here means no query path,
  which cannot occur for B0 while LoadFeed succeeds.

### B1 — Local development loop

Sources: validation_runs + validation_checks (project-scoped).

- Latest run by (started_at DESC, id DESC) — total, deterministic.
- passed ⟺ latest run passed. blocked ⟺ latest run failed.
  incomplete ⟺ no runs, or latest queued/running.
  unverified ⟺ (reserved, same note as B0).
- Evidence: run id/state/set/snapshot short digest, per-check
  verdicts, started/finished timestamps. Timestamp: finished_at
  when present, else started_at.

### B2 — Remote Builder Sprite

unverified — cause: "bridge and sprite state is tenant/sprite
scoped (bridge_lifecycle, sprite_lifecycle_receipts); no project
gate exists." No proxy from tenant-wide state. Ever.

### B3 — Application Preview

unverified — cause: "deployments are apps-lineage; no project
mapping (R5)." No proxy.

### B4 — Logs and troubleshooting

unverified — cause: "no gate predicate defined for diagnostics."
Row-counting audit events is not a gate.

### B5 — Staging and production

unverified — cause: "promotions are tenant-scoped; no project
gate." No proxy.

## Display contract

Each strip entry shows: milestone id + canonical name, state chip
(passed green / blocked red / incomplete amber / unverified dim),
one evidence line, the deciding timestamp (or checked-at for
unverified), and a details expander (predicate, sources, counts,
row refs). The `baseline 2026-11-27` copy is fully removed.

## Test contract

- Unit: full derivation matrix per milestone incl. boundaries
  (lapsed pending → blocked; denied-then-approved → passed;
  tie-broken latest run; empty sources → incomplete).
- Integration (mirror): seeded rows render the exact expected
  strip states; seed uses explicit distinct started_at values so
  B1-latest is deterministic.
- Gate runner: prohibitions check asserts structural live-strip
  semantics (all six gates, state chips, no baseline copy). It
  must NOT assert seed-specific states — B0-blocked etc. are valid
  only where seeded; other environments derive different (valid)
  states. Seed determinism (B0 blocked, B1 passed, B2–B5
  unverified) is proven by self-test observation, not the gate.
