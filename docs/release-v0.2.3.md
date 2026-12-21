# Miniapp Studio v0.2.3 — release documentation

Status: release preparation. Framework contract frozen at **v0.2.3**
(Owner-approved, conditional on the release gates and independent review).
Canonical source commit for the release input:
`e18bd0265ea18fd9e7129028d8a09eef7c65d3da`; the release tags point at the
final merge commit, which is the complete shipped tree.

Previous release: [v0.2.2](https://github.com/PithomLabs/miniapp-studio/releases/tag/v0.2.2).

## Release notes (what v0.2.3 ships)

- **Agent-ready capability contract and admission**: the descriptive
  contract (`studio contract emit/verify/check`) is generated from real
  declarations, carries no authorization authority, and the admission rules
  validate agent-exposed work.
- **Payload-bound Effect authorization**: canonical request digest bound to
  the effect identity on the attempt path and re-checked on replay;
  same identity with a different payload is an explicit conflict.
- **Durable approvals**: Execb Flow approval binding, delivery revalidation,
  immutable acceptance, apply-time subject revalidation and the
  Owner-approved apply-time grant recheck; the Class A reference approval
  policy remains available (not host-activated).
- **Execution evidence**: one read-only `Evidence` record correlating
  operation, flow, decisions, approvals, effects, revisions, retries and
  readback metadata (never payloads), a deterministic operator `Report`, and
  a receipt integrity verifier (`studio-op verify-receipts`).
- **Budget enforcement**: `studio.broker_budgets` remains the sole authority.
  Provider attempts now reserve atomically before the send, settle exactly
  once on apply, release on a confirmed no-send, and retain the hold on an
  unknown outcome. A missing cap row fails closed. The reservation table is
  part of the same authority, not a second ledger.
- **Read-only Load**: Load handlers run in a PostgreSQL READ ONLY
  transaction; the step marker commits separately (a crash only re-runs a
  read).
- **Interoperability and Standard**: `docs/architecture/framework-interoperability-v1.md` and
  the Agent-Ready Durable Miniapp Standard (ARD-1..13).
- **Skills catalog**: strict, stdlib-only metadata loader in `policy`; the
  framework contract exposes the installed skills.

## Module family

Five modules ship together at v0.2.3:

| Module | Tag |
|---|---|
| Root (`github.com/PithomLabs/miniapp-studio`) | `v0.2.3` |
| Kernel | `kernel/v0.2.3` |
| Runtime | `runtime/v0.2.3` |
| SDK | `sdk/v0.2.3` |
| T1 | `t1/v0.2.3` |

`modules.lock` is generated (`task release:modules-lock -- --release v0.2.3`)
and verified (`task release:modules-lock:verify -- --release v0.2.3`).

## Operations pointers

- Release gates (hermetic): `task release:gates:hermetic`
- Database gate: `task release:gates:db -- --evidence-dir plans/evidence/agent-ready-durable-miniapps`
- Runtime module on Docker PG18: `task runtime:test:db`
- Full framework gate: `task framework:check`
- Module lock: `task release:modules-lock -- --release v0.2.3`
- Framework manifest: `go run ./cmd/frameworkgen -root . -check`

## Migration guide (v0.2.2 → v0.2.3)

- **No module path changes.** Existing imports keep working.
- **Additive runtime API.** The export surface grew (approval, evidence,
  budget reservation, receipt verification); no consumer is required to
  change.
- **Root `go.mod`** now requires the in-repo `sdk` module (replace `./sdk`)
  and `golang.org/x/tools`.
- **Broker migration `000003_budget_reservations`** adds `reserved_minor` and
  the reservation table. Apply it with the normal broker migration path before
  deploying a host that reserves budgets.
- **`modules.lock` and the framework manifest** move to v0.2.3; regenerate
  them rather than editing by hand.
- **Behavior change**: an effect send with no broker budget row now fails
  closed when the reservation authority is bound (previously the scope was
  unbounded). Adopt cap rows for any host that sends provider effects. A nil
  `fx.Budgets` remains unchecked and is a documented activation prerequisite.
- **Runtime source compatibility**: `fx.AuthorizeAttempt` gained a required
  `requestDigest string` parameter (ADR-0023 payload binding). External hosts
  calling it directly must pass the canonical request digest; the driver
  callers inside the runtime need no change.
- **Admission contract version**: `admit.AdmitVersion` moved from `1.0.0` to
  `1.1.0` (schema drift guard and strict runtime-profile policy). Re-run
  admission after upgrading.

## Known limitations (honest)

- No production host binds `fx.Budgets` in this repository; the activation
  ratchet guards new hosts but does not demonstrate production budget
  enforcement.
- Reservations retained after a crash or an unknown outcome require operator
  reconciliation; there is no settle/release CLI yet.
- Kernel audit has no tamper-evident hash chain; coordinated multi-row
  rewrites are undetectable (unilateral tampering is detected by the
  receipt verifier).
- Class A approval is implemented and tested but not activated by an
  in-repo host.
- Broker integration and RG-1 remain deferred (`R-6` / role-scoped
  admission).
- Grant expiry remains a decision-layer fact; `fx` has no expiry column.
- Live Neon/Fly hosted acceptance remains owner-terminal and was **NOT RUN**
  for this release; it is not claimed.
- The external-agent demonstration used a fresh subagent of the same vendor
  and a Role 2b Class A Miniapp; third-party vendor compatibility and a
  Role 2a agent loop are not demonstrated.
- Carried from the frozen contract manifest (not new to this release): DBOS
  runtime, a PG19 lane, EX-05 provider egress enforcement, EX-11 rolling
  update/rollback mechanics, and Layer-2 provider Capability operations
  remain deferred; see `framework-contract/v0.2.3.json` `deferred`.

## Verification

The release evidence under `plans/evidence/agent-ready-durable-miniapps/`
records the final runs against the release commit: `task framework:check`
(the composed framework gate, including both Docker PG18 database legs), the
hermetic release gate umbrella, the framework manifest check and
`task release:modules-lock:verify -- --release v0.2.3`. A check that was not
executed is reported as NOT RUN or SKIP, never as PASS; owner-only Neon/Fly
hosted acceptance is NOT RUN for this release.
