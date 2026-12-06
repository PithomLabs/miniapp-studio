# Isolated Miniapp Application API track (`api/`)

This directory will hold the developer-facing Miniapp Application API
as a SEPARATE Go module (`miniapp-api`) — a facade over frozen Kernel
K1–K8, the locked T1 catalogue, River, and the PG-native Class D
engine. It is NOT a Studio control-plane API, NOT a runtime refactor,
and NOT a second execution authority.

Current state: PLAN ONLY (prompt78). The only artifacts are:

- `IMPLEMENTATION_PLAN.md` — the implementation plan (§§A–K).
- This README (track pointer).

No `go.mod`, no Go source, no implementation — all FORBIDDEN until
ALL of: (1) v0.1.0 remediation reaches approved completion, (2) the
plan is owner-ratified, (3) implementation is separately approved,
(4) owner decisions OD-1 + OD-2 are recorded (before Class D phases).

Tracking: `plans/prompt78/todo.md` (live) + `plans/evidence/api-plan/`.
Isolation rules: mandate `plans/prompt78/prompt.md` §2 (10 rules) —
in particular: nothing under `api/` may import `miniapp-studio`
(root); no absolute replaces; root build/test output must stay
byte-identical to the pre-api baseline.
