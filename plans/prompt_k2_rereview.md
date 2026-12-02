# K2 Remediation Re-review Brief (reviewer-separate session)

## Role

Act as the independent adversarial re-reviewer for the K2 grant-model
remediation. You did not write this code. Verify the implementer's
claims against the actual diff and the Neon evidence — do not take
the implementation report at face value.

Repository: `PithomLabs/miniapp-studio`, branch `main`, HEAD `7136424`.
All K2 work is UNCOMMITTED in the working tree; review the tree as-is.

## Baseline documents (read first, in order)

1. `plans/adv_review_k2.md` — the original verdict (APPROVED WITH
   CONDITIONS) and its 7 findings (K2-H1/H2/M1/M2/M3/L1/L2).
2. `plans/prompt61.1_plan_v3.md` — the frozen remediation plan.
3. `plans/k2-remediation-report.md` §§A–I — the implementer's
   finding-by-finding claims and evidence tables.
4. `plans/k2-neon-remediation-plan-v2.md` +
   `plans/k2-neon2-remediation-plan-v1.md` — the two migration-fix
   cycles (both APPROVED, both GO-executed).

## Evidence logs (read-only, authoritative for DB behavior)

- `plans/k2-neon3.log` — the GREEN batch under review (zero FAILs).
- `plans/k2-neon2.log`, `plans/k2-neon.log` — history of the two
  migration failures (v53 postcondition, v53 42501); confirm the
  claimed root causes match the logged errors.
- `plans/k1-neon.log`, `plans/k1-neon6.log` — pre-remediation K2
  baseline (preserved history, not re-litigated).

You have NO Neon access in review: DB behavior is verified from
these logs plus code inspection only. No live, secret, or credential
operations. No implementation, no fixes — findings only.

## Review scope (exact — nothing else is K2)

New files: `grants/grant.go` (552 lines), `grants/grant_test.go`
(1226 lines), `store/migrations/000053_ceremony_ledger.{up,down}.sql`,
`store/migrations/000054_audit_append_only.{up,down}.sql`.
Tracked hunks: `cmd/studio/dev.go` (+1), `dbenv/provision.go` (+11/−3),
`receipts/receipts.go` (+12), `store/migrate_diag_test.go` (+294),
`store/privilege_parity_test.go` (+25/−1),
`store/provision_guard_test.go` (+33).
Out of scope (other tracks, do not review as K2): the authorized
`server/` + `e2e/` deletions/modifications churning in the same tree,
all `roadmap8*` / `prompt61*` / `decision_note*` plans, and the
pre-existing `TestNoProdDbenvImport` failure (`cmd/studio/configcred.go`,
prompt52 track).

## Finding-by-finding verification

For EACH of H1/H2/M1/M2/M3/L1/L2: confirm the defect existed as
described, the correction is the smallest durable one, the regression
tests genuinely prove the invariant (not merely exercise the path),
and the k2-neon3.log result for those tests is PASS. Pressure points:

- **H1**: is the ORDER BY a true total order (no flapping under any
  timestamp collision)? Is the refusal taxonomy truthful when rows
  mix (esp. `pending+expired ⇒ state`)? Does the determinism test
  observe the winner independently (audit grant ids)?
- **H2**: does `ceremony_consume` REALLY serialize concurrent
  consumption (FOR UPDATE + re-read semantics under READ COMMITTED)?
  Is the fingerprint recompute-and-compare meaningful (what does it
  add over the SQL equality checks)? Is `RegisterCeremony`'s
  owner-only posture enforced by privilege (not convention)? Does
  the tamper test prove ROLLBACK (unconsumed + pending) or only
  refusal? Is purpose-extensibility (`read-only` rejected) sound?
- **M1**: does `notFoundOr` cover every transition lookup (no
  remaining conflation)? Is `Evaluate`'s deny-on-error exclusion
  justified and preserved?
- **M2**: is `asserted` honest (no path claims authentication)?
  Are ALL FIVE grant actions attributed (incl. `evaluated` as
  system)? Is `created_by` validated at every entry (no bypass)?
  Confirm zero `local-operator` in production code.
- **M3**: is the impact analysis complete (every reader/writer —
  re-check framework `audit.Service`, reaper, test seeds/TRUNCATEs
  yourself)? Is the down migration's non-reversibility justified?
  Do parity rows verify EFFECTIVE privileges?
- **L1/L2**: NULL-expiry documented where claimed? Idempotent Settle
  truly side-effect-free (version, audit)? Expired-activation
  refusal on DB time with the dedicated error (not misreported)?
  Full structs from Revoke/Settle (field-complete)?
- **Migration privilege arc**: 000053 applied only after two fixes —
  confirm the final ACL shape matches the proven 000051 pattern
  (REVOKE + dynamic GRANT inside SET ROLE), the owner-EXECUTE
  postcondition is meaningful, and `TestMigrationFunctionOwnerACLDiscipline`
  enforces the invariant with justified, re-proved grandfather
  entries (13) — challenge any entry whose repair evidence is weak.
- **K3 boundary**: verify zero production callers of `grants.Store`
  (tests + owner-pool helpers only), no admission/dispatch
  scaffolding, no new authorization entry points.

## Verdict options

- **APPROVED** — all Highs closed, Mediums fixed or explicitly
  deferred with rationale, tests prove their invariants, evidence
  reconciles; K2 ready for owner approval.
- **APPROVED WITH CONDITIONS** — list each condition with its
  blocking/non-blocking status and exact re-proof required.
- **CHANGES REQUIRED** — list each defect with file/line, violated
  invariant, and required correction + test.

## Deliverable

Write `plans/adv_review_k2_rereview.md`: verdict, per-finding
disposition table (claim / verified? / gap), evidence reconciliation
against k2-neon3.log (every named test with its logged outcome),
K3-boundary confirmation, and any new findings with severity. Do not
modify code, run tests, touch Neon, commit, or push. Preserve the
tree exactly as found.
