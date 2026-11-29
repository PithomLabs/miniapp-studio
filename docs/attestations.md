# Attestations + receipts (Increment 4)

## Attestations

Connector attestations were verified live but never stored. The
`studio.attestations` ledger records each claim durably: subject
(today: provider connections by ID), attester, identities-only
evidence note, bounded validity (required expiry, default 24h,
max 720h), and revocation. Rows are append-only except the
revocation flag; superseding means revoke + record anew.

Capability refresh consumes live rows as its second authoritative
source: matching connection entries gain `attested` + provenance,
while attestations for connections absent from the live list
publish as failed drift entries (symmetric with tool drift).
Attestations describe verification — they grant nothing and gate
no execution path (pinned by `TestRefreshGrantsNothing`).

Operator use (`TENANT`/`PROVIDER`/`REF`/`BY` have no defaults):

```
task dev:attest-record TENANT=<t> PROVIDER=<p> REF=<conn> BY=<op> [-- --evidence NOTE --ttl-hours N]
task dev:attest-list TENANT=<t>
task dev:attest-revoke TENANT=<t> ATTEST_ID=<id>
```

## Receipts (P11)

F0 lifecycle facts append to the framework audit ledger
(`app.audit_events`) through the `receipts` adapter — Studio
operates the ledger, the framework owns its schema. No parallel
ledger was built: framework audit (events), effects (effect
records), and approvals (human decisions) already exist and are
reused as-is.

Emitted actions (exact vocabulary, each with an allowlisted
detail set enforced fail-closed):

- broker: `credential.enrolled`, `credential.revoked`,
  `credential.auto-revoked`, `lease.minted`, `lease.consumed`
- invite: `invitation.created/accepted/revoked/resent`
- capability: `snapshot.published`
- operator: `operator.offboarded`

Service methods emit inside their own transactions
(`WithEmitter`; nil preserves old behavior), so each receipt
commits or rolls back with the state it describes. The offboard
verb emits post-commit (loud on failure — the single-statement
helper owns no tx to join). Uniform refusals and validation
failures are deliberately NOT emitted: failed probes are
indistinguishable by design, and emitting them would create an
oracle-by-volume plus replay flood. Details carry identities
only — canary tests pin zero token bytes in audit rows.
Authority is `owner-terminal/local-operator` until session-bound
server handlers exist to bind real bindings.
