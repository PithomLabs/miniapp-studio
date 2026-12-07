# Delegated decisions D1 + D5 (record v1) — 2026-12-07

Decided by the coding agent under prompt2 owner delegation
("choose the most conservative technically sound option").
This record is the decision artifact; no signature is fabricated.
Owner may still amend — amendment reopens the cited phases.

## D1: Class A transaction-bound policy values — RATIFIED AS PROPOSED

Values (sdk/policy/profile.json v1 + Default()):
default 30s / max 5m / statement 10s / lock 5s; result cap 1MiB;
tombstone floor 90d.

Rationale: Class A is local-PG-tx-only OLTP; healthy handlers
complete in milliseconds (all in-repo handlers are single-digit
queries). 30s bounds pathological plans/cold starts without
masking wedges; 10s/5s statement/lock canaries fail loudly with
retryable taxonomy; 5m ceiling forces genuinely heavy work into
B/C/D (the v3 §17.1 intent) while permitting bulk-adjacent
Commands. 1MiB results enforce snapshot-by-reference (§6.2).
90d terminal-identity floor covers audits/redrive windows with
storage bounded by business-key cardinality.

Evidence of soundness: enforcement MECHANISM proven
(ap1-execa-v1.log: overall-deadline + statement-timeout legs,
ErrTimeout taxonomy, GUC order). Values themselves are judgment
within a safe envelope — the fail-closed direction (shorter is
safer; the max caps overrides).

Rejected alternatives: longer defaults (mask wedges, weaken the
B/C/D forcing function); per-operation knobs (forbidden by v3
§17.1 — Spec must not carry bounds); unbounded-with-monitoring
(rejected by v3 outright).

Consequences: R12 startup refusal is live; all AP1-A proofs
stand on these values. Residual: revisit after the first
production workload evidence (review trigger, not a blocker);
deployment overrides allowed only within max.

## D5 (P-1): policy-version derivation — DECIDED

Rule: authorization/signal policy identity is an EXPLICIT
developer-declared `PolicyVersion string` on the signal/policy
declaration (non-empty, admission-checked, pinned in the derived
contract per §14.2). Semantic change ⇒ version bump ⇒ pending-
signal compat evaluation (B/C: drain/migrate/hold; D: evaluate
under the pinned version or refuse/hold if unavailable — never
silently under new semantics).

Rationale: Go closures have no stable identity (verified: no
language mechanism exists); build-provenance fingerprints are
fragile across toolchains and inscrutable to reviewers;
explicit versions are reviewable, diffable, and fail closed.
This is the most conservative option satisfying §10.7/§14.2.

Rejected: provenance fingerprinting (fragile, opaque); no
versioning with always-latest evaluation (violates §10.7 —
silent new-semantics evaluation of old approvals).

Consequences: AP1-X admission lints presence; AP1-D-03 wires
evaluation + pinning + the refuse/hold fallback. Residual: none
structural; developer discipline (bump on change) is enforced
by contract-diff on redeploy.
