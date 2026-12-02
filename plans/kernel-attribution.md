# Kernel Implementation Attribution Log

Running file record for Workstream B (K0–K6), mirroring the W2 D3
procedure in compact form: every implementation slice lists created/
modified files with post-slice SHA-256. Baseline: HEAD `94f5577`
(+ the uncommitted W2 tree, tracked separately in
`plans/w2/s0-baseline/attribution.md` — kernel entries below cover
kernel-attributed files only).

## K0 — reconciliation (2026-12-02, planning only, RATIFIED)

No code. `plans/k0-contract-reconciliation-v1.md` (+ §7 director
guardrails). Owner ratified same session; K1 authorized unbundled.

## K1 — workload identity (2026-12-02, code-complete; Neon proof pending)

Owner-provisioned bindings + token identities mirroring the
operator-sessions precedent (definer-only, app zero grants,
PUBLIC revoked). CLI `workload-bind` + cred task. Mirror + parity
extended. Tests: round-trip/audit, refusal table, spoof/revoke
idempotency, tenant binding, definer-only negatives.

| File | Change | SHA-256 (after) |
|---|---|---|
| `store/migrations/000050_workload_identity.up.sql` | created | `ae61044b9c7e5559ef33fe19b249d31a93b67ba108f6670cdbdfda40bcba321e` |
| `store/migrations/000050_workload_identity.down.sql` | created | `709511c5baf987a50f37e59c51e6d6f601ceb5fcb78cfae85d9d89adfd8023f5` |
| `store/workload.go` | created (issue/lookup/revoke+audit) | `c1c68149f6b73f5a9d4b8235a7cd328c5ec2190b02fdb545644d8f1321f8f6d4` |
| `store/workload.go` | tenant-scoped txs (drop bespoke helper) | `c275a4a5194b726351cad517d79573c55555ccdf2af429b3cff1c8dbec663842` |
| `store/workload_test.go` | created (5 DB tests) | `2e6407a164bd28b6feb1e54a98800b5d08636d2a22b796befb39d6908f5c8d99` |
| `store/sessions.go` | +emit field (additive) | `79a7697f910d0fedb339a91f5a91dd5079cb31c5757835a0dd53860cb0f974b8` |
| `store/provision.go` | +UpsertWorkloadBinding | `1304c850ebc45a8e9d028fd64a877c56523813fce0b7eb48970d4bf83394a24e` |
| `store/store_test.go` | +truncate tables | `94f43f6c6d1f6269f5b27e9d9a5be7277df47508c701bdd119a71034e33b981a` |
| `store/privilege_parity_test.go` | +workload rows | `3d229d1f6350f353aa7cee6a29d165bfd8556338daeda8b85c841edaa8e32242` |
| `receipts/receipts.go` | +ToolWorkload + 2 actions | `67a0455606dafcea890d97afd2023f0abe4da77e83bcad507fe4f86d145e6e33` |
| `dbenv/provision.go` | +3 fn EXECUTEs | `adb051cdf7fb68eb9388e967fe92ed798cf0324d65fb84e53bf4d994e3b68e80` |
| `cmd/studio/workload.go` | created (workload-bind CLI) | `8fbe5602968085f7bdac7f1b8525e33ec0ad1f850cbc4d23251fd129464da44f` |
| `cmd/studio/workload_test.go` | created (usage test) | `5727cd072fa0b61e4705248794d2b12e7d3b34d1005c10fd9a3b5f797da5aa9d` |
| `cmd/studio/main.go` | +dispatch + usage | `cba4cf82fe691dc9deb3920e82101e0bd8daa37224720f57b610a82569662931` |
| `Taskfile.cred.yml` | +workload-bind task | `6a80c87104165372c3c360d990c45a4ea2de3072cb674488c40bba89a4effeec` |
| `scripts/cred/workload-bind.sh` | created | `51c51d7db7a511dbd0b5ecf30d78c51dada585517598c7c91f605c60f1d098d8` |
| `scripts/cred_test.go` | +coverage for new script | `4577efe2f34f2aa0d2bf2500091e3343e4bac3ce72cb13ccaf7445e020c5c3d1` |

Gates: fmt/vet/build clean; cred gates green; CLI usage test
green; tree-wide green except pre-existing dbenv. Awaiting owner
Neon batch (k1-neon1).

## K1-remediation — k1-neon1 privilege failures (2026-12-02)

Root causes (see remediation plan §7): my 000047/000050 repeated
the pre-000027 mistake — function ACLs executed by the migrating
owner as a mere member are permitted-but-ineffective, leaving
PUBLIC EXECUTE + dropping direct grants; plus a genuinely missing
INSERT/UPDATE table grant for the bindings upsert body. Repair:
000051 (table grant as migrator-owner; function ACLs under
SET ROLE studio_lookup with postconditions incl. two trigger
functions; intentionally non-operative down file per guardrail).
Parity hardened with explicit no-PUBLIC assertions (the old rows
passed vacuously via PUBLIC inheritance). No GO-side changes.

| File | Change | SHA-256 (after) |
|---|---|---|
| `store/migrations/000051_function_acl_repair.up.sql` | created | `9dae07f91cf1b676014e1807b9e5c92500bf455cf703b9dbff72eba56ff6531c` |
| `store/migrations/000051_function_acl_repair.down.sql` | created (intentional no-op) | `c8e85e2c7bd61250faf7ec0e12101e6a99006b817b0d304631765b27c398259b` |
| `store/migrations/000051_function_acl_repair.up.sql` | trigger REVOKE moved to owner context (k1-neon3 fix) | `33ee827c9149c95bc45d8a68a710361093264b491fc2cf4a134e4ba9755f2223` |
| `store/migrations/000051_function_acl_repair.down.sql` | count comment corrected (seven) | `a25f42dd3070913a91805cf7b77597e8362f33f473262eb4761fa27171432e3e` |
| `store/privilege_parity_test.go` | +no-PUBLIC loop | `735d4c3221acf13abd7125b2709cda4a27e08a9e3e0dda7c45506aebfc98242d` |
| `plans/k1-neon1-remediation-plan-v1.md` | +§7 investigation record | (planning doc; unhashed) |

Gates: fmt/vet/build clean; compiles. Awaiting owner Neon batch
(k1-neon2: workload + parity + trigger safety-net).
