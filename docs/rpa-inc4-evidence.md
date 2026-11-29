# RPA Increment 4 (ledger + receipts + attestations) — evidence

Scope: platform roadmap §6.16 item 2, owner-selected 2026-11-28.
Survey-first discipline applied: event, effect, and decision
ledgers all VERIFIED EXISTING (framework `app.audit_events` +
`audit.Service`, framework effects + `app.effect_records`,
`studio.approvals` + framework approvals) — no parallel ledger
was built. The genuine gaps were durable attestations (verified
live, never stored) and F0 lifecycle emission into the framework
ledger. Both closed below.

## Files

New: `store/migrations/000033_attestations.{up,down}.sql`,
`attest/attest.go`, `attest/{db,attest}_test.go`,
`receipts/receipts.go`, `receipts/receipts_test.go`,
`cmd/studio/devattest.go`, `cmd/studio/devattest_test.go`,
`docs/attestations.md`.
Modified: `broker/store.go` (+emitter, 5 emission points),
`invite/invite.go` (+emitter, 4 emission points),
`capability/capability.go` (+emitter, +attestation join,
Entry Ref/Attested fields), `cmd/studio/{dev,devbroker,
devinvite,devrefresh}.go` (emitter wiring, attest dispatch,
offboard post-commit receipt, attested print),
`cmd/studio/devinvite_test.go` (unchanged — no new cases needed),
`dbenv/provision.go` (+attestations, noDelete),
`store/privilege_parity_test.go` (+attestations, noDelete, /33),
`store/provision_guard_test.go` (devattest allowlist, same
`studio dev` surface precedent), `Taskfile.dev.yml` (+3 tasks,
+3 vars), `docs/{taskfile,capabilities}.md`.

## Contracts

- Attestations: append-only ledger (revocation is a flag),
  required bounded expiry (default 24h, max 720h), tenant RLS +
  FORCE, no DELETE grant (F35-14 posture for new tables),
  evidence refused when credential-shaped
  (`artifact.MatchSecretSpan` + DSN shape, owning boundary).
- Receipts: 11-action fixed vocabulary with per-action detail
  allowlists enforced fail-closed; tx-coupled emission
  (`EmitTx`) inside service transactions (receipt rolls back
  with state); offboard emits post-commit, loud on failure.
  Uniform refusals/validation failures deliberately unemitted
  (no oracle-by-volume, no replay flood). Authority is
  `owner-terminal/local-operator` until session-bound handlers
  exist. Details identities-only (canary-pinned).
- Refresh join: live attestations back matching connection
  entries (`attested` + provenance); attestations for vanished
  connections publish as failed drift entries; read failures
  block publish (consistent point-in-time collection).
  Grants-nothing invariant preserved (scan green).

## Gates (this session, local)

- `gofmt -l .`: clean. `go build ./...`, `go vet ./...`: pass.
- `go test ./... -count=1`: **496 pass / 352 skip / 0 fail**.
  Baseline-diff verified additive-only (zero flips): +4 pass =
  ownership-discipline (prompt36 incident fix) + receipts
  allowlist + attest hygiene + attest verbs; +10 skip =
  4 attest + 2 broker emission + 2 invite emission +
  2 capability (join + emission).
- `go test -race` on secrets/broker/invite/capability/attest/
  receipts/store/dbenv: 8/8 ok (DB paths skip locally).
- Taskfile smoke: new tasks parse; preconditions fail cleanly.

## Adversarial review (this increment)

- Evidence free-text secret risk → enforced refusal at
  `attest.Record` (span table + DSN shape) with unit proof.
- Framework RLS compatibility for cross-package audit writes:
  verified same `app.tenant_id` key as `InTenantTx`
  (miniapp `internal/store`); live run proves it.
- Entry JSON additive-only (Ref/Attested omitempty):
  existing snapshots unmarshal cleanly.
- Emission failure fails the op by construction (closure
  returns); offboard post-commit loud by message.
- No new abstractions beyond the two required surfaces
  (`attest`, `receipts`); no framework changes; F35-08
  untouched per the carried boundary.

## Pending: live Neon verification (owner terminal)

Migration 000033 unapplied; 10 new DB tests never executed.

```
task dev:init
task dev:test -- -- -run 'TestAttest|TestBrokerEmits|TestBrokerFailedMint|TestInviteEmits|TestInviteFailedAccept|TestCapabilityEmits|TestCapabilityAttestation|TestPrivilegeParity' -timeout 20m -count=1
```

## Live results (in progress)

- `task dev:init`: v33 clean (per owner run 2026-11-28).
- capability package: GREEN, 409.534s — all 8 tests incl.
  attestation join + emission receipt, after fixing a brittle
  JSONB-substring assertion (re-serialization spacing; parsed
  comparison now).
- invite re-run (RLS-context fix verification): GREEN, 600.474s
  — accept emission works with the tx-scoped context fix.
- attest/broker-emission/parity: GREEN as part of the
  coordinated gate below.

## Coordinated live gate — EXECUTED GREEN (v34)

`task dev:test -- -- -run
'TestAutomation|TestResolve|TestCredentialState|TestPrivilegeParity|
TestAttest|TestBroker|TestInvite|TestOffboard|TestCapability'
-timeout 60m -count=1`

| Package | Result | Duration |
|---|---|---|
| store (parity) | ok | 221.897s |
| broker | ok | 514.773s |
| invite | ok | 600.474s |
| capability | ok | 333.767s |
| attest | ok | 215.660s |
| automation (parallel line) | ok | 455.933s |
| availability (parallel line) | ok | 210.635s |
| all others | ok, no tests to run | — |

Zero failures. 000033+000034 both apply cleanly (proven by the
fresh run-DB migrations inside these suites). Increment 4 is
closed; its live verification is complete.

## Coordinated gate with parallel R1 work (read-only review)

Parallel work landed during this increment (`automation/`, `r0/`,
`availability/`, `clicontract/`, migration 000034, all untracked,
none authored here). Verified without modification: tree builds +
vets clean, full unit suite green, 000034 is ownership-safe plain
DDL (no SET ROLE needed; down drops trigger+function+table),
mirror/parity/test-package lists already extended by that line of
work, DB tests use the standard harness. Shared `dev:init` now
applies 000033+000034 (expect v34). No file conflicts observed;
shared-list edits merged additively.

Expected: `studio_dev_ui` clean at v33; attest/emission/join
tests + parity green. Then (optional verb smoke):

```
task dev:attest-record TENANT=<t> PROVIDER=<p> REF=<conn> BY=<op>
task dev:capability-refresh TENANT=<t>
```

## Live incident: invite emission vs audit RLS (fixed)

First live gate failed `TestInviteEmitsReceipts`: Accept returned
uniform-invalid with the emitter wired. Root cause: `Accept` runs
context-less by design (unauthenticated token endpoint), but
`app.audit_events` RLS enforces `tenant_id = current_setting(...)`
on write — the receipt insert was denied and the accept rolled
back. Fix: arm tx-scoped tenant context from the verified token
(function output, never client input) before emitting; single
statement, rolls back with everything. All other emission paths
already run inside tenant-armed transactions (verified by audit);
offboard emits via the framework's self-arming `Record`.

## Residuals

- Server-handler session binding for receipt authority (verbs
  use `local-operator` honestly until handlers exist).
- Attestation subject kinds beyond `connection` (schema CHECK
  enumerates; extend deliberately).
- HTTP attest endpoints (verbs only, per increment scope).
