# Golden Path reference Miniapp (v0.1.0)

`miniapps/mom_n_pop/estimator/` is the working reference: a
Mom-n-Pop service estimator proving execution Classes A–D with
AI disabled, a six-screen UI, and full Studio independence.

## What it proves

| class | slice | mechanism |
|---|---|---|
| A sync read | lead lookup | `httpbound` ingress → identity ctx → Miniapp-local authz → one PG tx |
| B async effect | customer follow-up | River enqueue → fenced worker → `DoEffect` (K5/K6/K8) |
| C bounded batch | contact import | stable batch id + input digest, per-record idempotency, durable cursor, resume-without-reprocessing |
| D durable workflow | estimate approval | validate → price → propose → park on human approval → issuance (exactly-once LOGICAL outcome per op via K5; ambiguous provider outcomes journal UNKNOWN + reconcile; provider-side safety via stable idempotency keys) → receipts |

Every adapter (UI, CLI, webhook, River worker, durable wake)
calls the same canonical operations in `usecase/` — see the
convergence tests. Evidence: `plans/evidence/v0-impl/golden-v1.log`,
`golden2-v1.log`.

## Run it

Prerequisites: Go 1.27+, a Miniapp-owned Postgres (Neon for
proof; any PG18+ for local), `task`.

```sh
task mompop:build              # standalone build
task mompop:test               # hermetic suite (-race; DB legs skip)
ESTIMATOR_TEST_DATABASE_URL=... task mompop:test:db   # persist suite
ESTIMATOR_DATABASE_URL=... ESTIMATOR_OPERATOR_TOKEN=... \
ESTIMATOR_WEBHOOK_TOKEN=... task mompop:indep:probe   # independence battery
```

Serve (UI + workers):

```sh
ESTIMATOR_DATABASE_URL=... ESTIMATOR_OPERATOR_TOKEN=... \
ESTIMATOR_WEBHOOK_TOKEN=... ./estimator-pro serve
# UI: http://127.0.0.1:8080 (HTTPS with ESTIMATOR_TLS_CERT/KEY)
```

CLI: `price --request FILE --key KEY`, `show --key KEY`.
Full variable list: `estimator-pro help` and the
[estimator README](../../miniapps/mom_n_pop/estimator/README.md).

## UI map

Leads → Lead detail (+follow-up) → Estimates → Estimate
detail (+request approval) → Approvals inbox (approve/deny) →
Imports → Receipts. Login mints a `webauth` session; tenant and
principal flow from the session into every operation.

## Known limitations (v0.1.0)

- Approvals, evidence, durable state, and all domain rows
  persist on Miniapp-owned Postgres; only webauth sessions
  are in-memory (a restart forces re-login, loses nothing).
- Approval requires separation of duties: the requesting
  principal cannot decide (log in as a second operator to
  approve). Requests expire with the estimate window.
- Ambiguous provider outcomes park for explicit reconcile
  (ops/API path; no UI button in v0.1.0).
- River live delivery and Neon legs are owner-terminal
  (proved by transcript, not by agent run).
- Simulated provider default; live providers need owner
  credentials and are NOT RUN.
