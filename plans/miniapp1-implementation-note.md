# Miniapp 1 implementation note: lead intake + qualification + draft estimate

Step B selection (prompt63). Requirement source: prompt38 §§4–5
(13-step lead→cash scenario, steps 1–6; business-capability list)
+ prompt46 ("lead qualification assistant" as architectural test).
No CRM/payroll rulebooks exist on disk — all business policy is
operator config, never invented rules.

## Purpose

Accept a sales inquiry once, persist it durably, qualify it against
operator-configured thresholds, and compute a draft estimate from an
operator-configured rate card. CLI-first, local-first, zero external
runtime dependencies.

## Users / inputs / outputs

- User: the workspace operator running local automation.
- Input: inquiry JSON (contact, description, line items requested)
  via file/stdin/args + idempotency key (required).
- Outputs: persisted inquiry record, qualification verdict +
  reasons, draft-estimate line totals + grand total (JSON to stdout,
  durable rows in Miniapp Postgres).
- External deps: NONE (`dependencies: []`). Postgres runs in a
  Miniapp-owned local container (owned infrastructure, not a
  provider; never Studio Neon).

## Acceptance criteria

1. Valid inquiry persists and returns qualification + draft totals.
2. Same idempotency key twice ⇒ same result, single business record.
3. Invalid input ⇒ actionable error, nothing persisted.
4. Kill/restart mid-run ⇒ safe re-execution, no duplicate records.
5. Rate card / thresholds live in config files; sample values are
   marked SAMPLE and carry no legal/financial authority.
6. Every estimate is labeled DRAFT; no send/pay/schedule path exists.
7. `task miniapp1:<dev|build|test|run>` reproduces everything.

## Key assumptions (explicit, reversible)

- A1: domain UNIQUE constraints + append-only domain event table are
  ordinary schema design, not a K6/K4 reimplementation (no generic
  framework is built; see Kernel posture).
- A2: sample rate card / thresholds are illustrative placeholders
  the operator replaces; computation mechanics (not prices) are
  what's tested.
- A3: single-operator CLI — no auth boundary needed; tenant is the
  configured workspace (`tenant context` = config value, documented).

## Exclusions (NOT in this slice)

- Sending estimates, approvals surface, calendar, invoicing,
  payments, review requests (prompt38 steps 7–13: external deps).
- Any UI. Any Studio linkage at runtime (no Studio imports, no
  Studio Neon, no live Studio calls post-handoff).

## Kernel posture (prompt63 §5 missing-capability clause)

The Miniapp-facing Kernel v0 library does not exist in-repo (zero
packages; status doc directs validating through actual Miniapps).
This slice is shaped to need none of K5/K6/K8: no external effects
(no journal), no retries (no remote calls; DB errors surface to the
operator for re-run), dedup via domain UNIQUE keys only. Recorded
dependency: when the Kernel library lands, this Miniapp adopts K4/K6
contracts without semantic change (its event log + idempotency keys
are shaped for that swap). No Kernel semantics are forked.

## Generation path (prompt63 §8C)

The repo generator emits validated specs; no Go emitter exists and
building one is a platform project, out of slice scope. Honest path:
(1) author the business intent; (2) run it through the real
`generate/` lane if local OpenCode is usable, else record the model
step NOT RUN and validate a hand-authored `miniappspec.json`
through `genbuild` + `spec` validators; (3) implement the Go CLI as
the harness against that spec with the spec digest pinned in
provenance; (4) Taskfile targets make every step reproducible.

## Verification (T1→T2→T3)

T1: unit + `go vet` + build. T2: disposable Miniapp Postgres
(docker) — CRUD, dedup, kill/restart recovery, invalid input.
T3: full slice regression + honest evidence table
(PASS/FAIL/SKIP/NOT RUN; live-provider N/A by construction).
