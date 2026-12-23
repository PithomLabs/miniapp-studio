# Miniapp Studio v0.2.7 — release report

- **Release:** v0.2.7 (framework contract `v0.2.7`)
- **Verified source commit `R`:** `526dee007f2ddea92e129525680500e58064c3a9`
- **Release-record commit `E`:** the commit carrying this report and the
  regenerated manifest. `E` differs from `R` only in documentation, evidence
  and the manifest's `source_commit`/self-digest.
- **Tags:** **NONE created.** v0.2.7 tags require separate owner authorization.
- **Baseline:** v0.2.6 tag commit `925c753` (published; untouched).
- **Worktree:** `/home/chaschel/Documents/go/worktrees/studio-v0.2.6-impl`
- **Date:** 2026-12-23
- **Status:** locally verified release candidate at `R`; **not tagged, not
  published**; hosted acceptance NOT RUN.

## 1. Release identity

Option A applies: `R` is the verified source commit, `E` carries the record.
`framework-contract/v0.2.7.json` `source_commit` names `R`, not the record
commit. Content digests are identical at `R` and `E`; only `source_commit` and
the manifest self-digest differ.

## 2. Mandatory gate results at `R`

| Gate | Result | Evidence |
|---|---|---|
| `task framework:check` | **PASS (exit 0)** | `plans/evidence/v0-2-7/final/framework-check-v5.log` |
| `task release:gates:hermetic` | **PASS (15/15)** | `plans/evidence/v0-2-7/final/release-gates-hermetic-v4.log`; transcripts `plans/evidence/v0-2-7/hermetic-v4/` |
| `modules-lock:verify --release v0.2.7` | PASS (`lock is current`) | `plans/evidence/v0-2-7/final/modules-lock-verify-v1.log`; also verified against an archived `R` tree |
| Framework manifest check | PASS (`release-contract v0.2.7 matches canonical sources`) | `plans/evidence/v0-2-7/final/framework-manifest-check-v1.log` |
| Root PG18 lane | PASS (`325 pass / 0 fail / 3 skip`, 7 packages) | `plans/evidence/v0-2-7/root-db/localgate-20261223T051720Z-p2479029/proof.json` |
| Runtime PG18 lane | PASS (`440/0/5`, exact pins) | inside `framework-check-v2.log` |
| Kernel / SDK / T1 / runtime hermetic | PASS (`212/54/7`, `33/0/0`, `217/22/0`, `119/313/5`) | inside `framework-check-v2.log` |

History: successive full-gate runs were superseded as defects were closed:
`b5a4544` (stale module lock), `b23e683` (lock regenerated), `d42eae1` (F6
amendment), `22b1a0f` (F6 verification findings), and finally `526dee0`, which
also records the owner-approved v3 amendment in the frozen-diff allowlist. All
logs are retained; only the runs at `R` are the release record.

## 3. GG-25-3 delivery and review

- **Contract:** `sdk.InvocationIdentity` carries `Kind`/`Strength` (assurance)
  alongside tenant/principal; `runtime/ingress` provides
  `IdentityResolverV2` and assurance-bearing handlers; `execa` projects the
  assurance from the invocation context.
- **Enforcement:** `sdk.Spec.RequiredStrength` (exact token) is carried into
  `Registration`; `execa.checkOp` treats the registry as authority and
  `requireStrength` denies missing/unequal strength through the
  authorization-refusal path before the handler. No ordering is inferred;
  grants remain authoritative.
- **Independent review:** `plans/v0.2.7/gg-25-3-review.md` —
  **APPROVED WITH NON-BLOCKING FINDINGS**.
- **Remediation applied:** async kinds reject `RequiredStrength`; `execb.Invoke`
  reconciles principal as well as tenant; tests for absent assurance,
  satisfied-strength-without-grant and handler-not-run; terminology corrected;
  legacy agent-channel assurance documented.
- **F6 (owner-approved amendment):** the frozen API v3 §3.1 document now
  records `RequiredStrength`, and admission records it as `required_strength`
  (`omitempty`) in the canonical contract, refusing it on async kinds and
  unattestable computed values. The independent chain review
  (`plans/v0.2.7/gg-25-3-f6-review.md`) verified contract → registration →
  executor.

## 4. Module family

Five modules release together at v0.2.7 when authorized: `v0.2.7`,
`kernel/v0.2.7`, `runtime/v0.2.7`, `sdk/v0.2.7`, `t1/v0.2.7`. `modules.lock`
records the family sums and verifies against the archived `R` tree.

## 5. NOT RUN / owner-terminal

| Item | State |
|---|---|
| v0.2.7 tags and publication | **NOT AUTHORIZED / NOT DONE** (`plans/v0.2.7/publication-handoff.md`) |
| Hosted Fly/Neon acceptance | **NOT RUN** |
| Broker KEK custody in deployment | **NOT RUN** (owner operation) |
| Real Sprite fork / full isolation attestation | **UNAVAILABLE** |

## 6. Residuals

- **R25-01** and **R25-02** remain OPEN Studio safeguards for the affected
  reservation-settlement and credential-binding paths.
- `Task`/`Item` contexts carry no assurance (async intake owns its trust
  context).
- Failed-attestation pins and Sprite approval one-shot records are
  process-local; effect-grant projection expiry is host-owned; kernel K4 audit
  remains unchained; the receipts chain is post-migration only.
- Unmetered sends do not accrue spend; the Role 2a turn token is bearer
  authentication, not authorization.
- RG-1 package-level role admission and deployed-host adoption remain deferred.

## 7. Next steps

Owner authorizes tags/publication → the family is tagged at `E` → Oz upgrades
and completes assurance propagation, `/v1/whoami` parity/flip and consequential
Command enforcement. Until then Oz stays on published v0.2.6.
