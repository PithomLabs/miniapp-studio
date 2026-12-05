# Miniapp Studio v0.1.0 release notes

Coherent foundation release: locked T1 support layer, working
Class A–D reference Miniapp (AI-disabled), complete Studio
lifecycle with acceptance evidence, operational hardening, and
release gates.

## What's in

- **T1 catalogue (15 packages, LOCKED)**: approvals, config,
  durable, evalkit, evidence, httpbound, identity, lifecycle,
  observe, policy, providerkit, resilience, river, runlib,
  webauth — plus the minirun slot satisfied directly by frozen
  `kernel/minirun` (see `t1/MINIRUN.md`).
- **Golden Path reference Miniapp** (`miniapps/mom_n_pop/estimator/`):
  lead lookup (A), River follow-up (B), bounded contact import
  (C), durable estimate approval (D); six-screen UI + CLI +
  webhook over canonical use cases; independence battery.
- **Studio lifecycle**: eight stages with per-stage acceptance
  (see `plans/evidence/v0-impl/studio-matrix-v1.md` in-repo),
  runtime-creep audit clean, 18 pre-existing reds fixed
  (admission closure-scope product fix + fixture drift).
- **Hardening**: dead-code audit with gated removals,
  error-semantics pass, ctx-propagation fix, race suites,
  crash-matrix completion, migration/bootstrap audit with
  fresh-bootstrap fixes, secret/PII sweep with TLS serve path.
- **Gates**: `task release:gates` umbrella with per-gate
  evidence; CI parity for all hermetic module gates.
- **Adversarial remediation** (prompt3): 2 blockers, 4
  majors, 4 minors closed with root-cause fixes and
  red-then-green tests (atomic Decide+Signal,
  UNKNOWN/reconcile paths, vendored export, honest
  umbrella exits, SoD approval policy, durable
  state/TTL); evidence in `plans/evidence/v0-impl/rem-*.log`.

## Deferred (with promotion conditions)

`aillib` + `toolbound` (first AI-enabled Miniapp), `blobkit`
(first document-ingesting Miniapp), plus §13 FW backlog items.
S0 never defers for schedule; any item promotes the moment its
condition fires, even mid-release.

## Known limitations

- Only webauth sessions are in-memory in the reference
  Miniapp (restart forces re-login; all approvals, evidence,
  and domain state persist on Miniapp-owned Postgres).
- River live delivery, Neon legs, loopback serve probe, and CI
  dry-run are owner-terminal (transcripts pending).
- `scripts` PTY race structurally closed (R7-m3: echo
  disabled before the prompt read); the old flake note is
  superseded.

## v0.1.x maintenance rules (active from freeze)

- Critical fixes only (S0 correctness/security/data-integrity).
- No features, catalogue expansion, redesign, new primitives,
  opportunistic deps, or optional-capability fold-in without
  an Owner decision.
- T1 catalogue changes need ADR + need + cross-Miniapp reuse
  justification (`scripts/release/catalogue-lock.sh` enforces).
- Every fix ships with regression evidence in
  `plans/evidence/v0-impl/`.
