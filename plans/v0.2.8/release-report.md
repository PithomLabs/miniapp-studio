# Miniapp Studio v0.2.8 — release report

- **Release:** v0.2.8 (framework contract `v0.2.8`)
- **Verified source commit `R`:** `c219d967b492be0eb50e9ecec8548d55d43bca95`
- **Release-record commit `E`:** the commit carrying this report, with the manifest regenerated at `R`. No v0.2.8 tag exists.
- **Baseline:** v0.2.7 tag commit `428e7f3` (published; immutable). Previous public release: v0.2.7.
- **Worktree:** `/home/chaschel/Documents/go/worktrees/studio-v0.2.6-impl`
- **Date:** 2026-12-23
- **Status:** locally verified release candidate; **NOT tagged, NOT published**; hosted
  acceptance NOT RUN. Publication requires separate owner authorization (OV-28-02).

## 1. Release identity (Option A)

A commit cannot contain its own SHA. `R` is the verified source and release
content; `E` carries evidence, the final review and the manifest regenerated at
`R`. `framework-contract/v0.2.8.json` `source_commit` names `R`
(`c219d96`), not the record commit `E`. Final manifest digest:
`sha256:464a24e30295c4abd9e61347b1efeb434d442ccdaf1c3c69835fb2fa2a23d6a6`.

## 2. Mandatory gate results at `R`

| Gate | Result | Evidence |
|---|---|---|
| `task framework:check` | **PASS (exit 0)** | `plans/evidence/v0-2-8/final/framework-check-v3.log` |
| Framework manifest | PASS | `-check` at `R` and at `E` |
| `task release:gates:hermetic` | **PASS (15/15)** | `plans/evidence/v0-2-8/final/release-gates-hermetic-v2.log`; transcripts `plans/evidence/v0-2-8/hermetic-v2/` |
| `modules-lock:verify --release v0.2.8` | PASS (`lock is current`) | verified on the worktree and an archived `R` tree |
| Root PG18 lane | PASS (`325 pass / 0 fail / 3 skip`, 7 packages) | `plans/evidence/v0-2-8/root-db/localgate-20261223T075121Z-p3031865/proof.json` |
| Runtime PG18 lane | PASS (`442/0/5`, exact pins) | inside `framework-check-v3.log` |
| Kernel / SDK / T1 / runtime hermetic | PASS (`212/54/7`, `33/0/0`, `217/22/0`, `119/315/5`) | inside `framework-check-v3.log` |

The three root DB skips are the hosted-only T2 tests. Superseded runs are
retained (`framework-check-v1.log` failed at the stale runtime golden;
`-v2.log` preceded the final module-lock regeneration).

## 3. Migration compatibility

`git diff --name-only v0.2.7 R -- '*migrations*'` is empty: no migration file
changed. The PG18 gate applies all lineages on a fresh template (grants v2,
broker v4, framework v6) and passes; a v0.2.7 deployment upgrades with no new
SQL. No `kernel/` or `t1/` source changed.

## 4. GG-25-4 delivery and reviews

- **Seam:** `sdk.DomainRequest`/`DomainAuthorizer`/`ErrDomainDenied`,
  `execa.Config.Domain`, executed inside the executor after K3 and
  `RequiredStrength`, under the advisory locks, before approval and handler.
- **`grants.EvaluateTx`:** shared decision core, caller's tenant-armed tx
  (GUC equality), no receipt.
- **Durable refusals:** rollback before the canonical `grant.refused` receipt
  (own transaction), 403 only after it commits, 503 on failure, provenance
  (tenant, principal, kind/strength, operation, attempt, redacted reason).
- **Review history:** initial GG review APPROVED WITH NON-BLOCKING FINDINGS;
  F1-resolution review NOT APPROVED (goldens/evidence, receipt design) →
  fixed → APPROVED WITH NON-BLOCKING FINDINGS; final release review
  NOT APPROVED at `1e5dfbc` (stale runtime golden) → fixed (`c7aff3e`,
  `c219d96`) → **APPROVED WITH NON-BLOCKING FINDINGS** at `R`
  (`plans/v0.2.8/final-review.md`).

## 5. Residual risks (explicit)

- **R25-01/R25-02 remain OPEN** (aggregate-effect reservation settlement;
  `BindCredentials` minter-clearing edge).
- **Hosted Fly/Neon acceptance NOT RUN**; broker KEK custody NOT RUN; real
  Sprite fork/full isolation unavailable and unproven.
- Refusal receipts append to the per-tenant chain and serialize on its head;
  volume is not rate-limited in this delta.
- The domain authorizer receives the live transaction; "authorization only" is
  a host convention, not an enforced property.
- The host reason is returned unbounded in the error; only the receipt copy is
  bounded/redacted.
- Allow decisions through `EvaluateTx` are not receipted by the framework;
  Query refusals carry no correlation identity beyond the operation.
- `modules.lock` names v0.2.8 tags that do not exist yet, so its sums cannot be
  checked against published archives until the owner creates the tags.
- Kernel K4 audit remains unchained; effect-grant projection expiry is
  host-owned; `Task`/`Item` carry no assurance; unmetered sends do not accrue
  spend.

## 6. Stop point

Per OV-28-02, no v0.2.8 tag (local or remote) and no GitHub Release were
created. Publication is owner-terminal. The five-module family
(`v0.2.8`, `kernel/v0.2.8`, `runtime/v0.2.8`, `sdk/v0.2.8`, `t1/v0.2.8`)
will be tagged only on separate owner authorization.
