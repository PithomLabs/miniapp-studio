# Miniapp Studio v0.2.6 — release report

- **Release:** v0.2.6 (framework contract `v0.2.6`)
- **Verified source commit `R`:** `16bd59281b67f979dbacb2008ab0f5e8fc59db62`
- **Tagged release-record commit `E`:** the commit carrying this report,
  tagged `v0.2.6` (five coordinated tags). `E` differs from `R` only in
  documentation, evidence and the manifest's `source_commit`/self-digest.
- **Tags (local, annotated):** `v0.2.6`, `kernel/v0.2.6`, `runtime/v0.2.6`,
  `sdk/v0.2.6`, `t1/v0.2.6` — all at `E`.
- **Baseline:** v0.2.5 tag commit `517bd26` (published; untouched).
- **Worktree:** `/home/chaschel/Documents/go/worktrees/studio-v0.2.6-impl`
- **Date:** 2026-12-23
- **Status:** locally verified release candidate at `R`; **hosted acceptance
  NOT RUN**; publication is owner-terminal.

## 1. Release identity (Option A, OV-26-05)

A commit cannot contain its own SHA. `R` is the verified source and release
content; `E` carries the evidence, the final review, the manifest regenerated
at `R`, and this report. `framework-contract/v0.2.6.json` `source_commit`
identifies `R`, the commit every mandatory gate verified, not the tag commit
`E`. Content digests are identical at `R` and `E`; only `source_commit` and
the manifest self-digest differ.

## 2. Mandatory gate results at `R`

| Gate | Result | Evidence |
|---|---|---|
| `task framework:check` | **PASS (exit 0)** | `plans/evidence/v0-2-6/framework-check-v6.log` |
| Framework manifest `frameworkgen -root . -check` | PASS (`release-contract v0.2.6 matches canonical sources`) | inside `framework-check-v6.log`; standalone check re-run |
| `task release:gates:hermetic` | **PASS (15/15)** | `plans/evidence/v0-2-6/release-gates-hermetic-v2.log`; transcripts `plans/evidence/v0-2-6/hermetic-v026/` |
| `task release:modules-lock:verify -- --release v0.2.6` | PASS (`lock is current`) | verified at `R`; re-verified against the tag tree |
| Root PG18 lane | PASS (`325 pass / 0 fail / 3 skip`, 7 packages) | `plans/evidence/v0-2-6/root-db/localgate-20261223T012527Z-p1867223/proof.json` |
| Runtime PG18 lane | PASS (`440/0/5`, exact pins) | inside `framework-check-v6.log` |
| Kernel / SDK / T1 / runtime hermetic | PASS (`212/54/7`, `33/0/0`, `217/22/0`, `119/313/5`) | inside `framework-check-v6.log` |

The three root DB skips are the hosted-only T2 tests. Intermediate logs are
preserved (`framework-check-v1..v5.log`): v1/v2/v4 were honest failures or
superseded runs, v3 was stopped once the pin drift was known.

## 3. Migration compatibility

- `git diff v0.2.5 R -- '*migrations*'` is empty: v0.2.6 changes no migration
  file. The broker `000004_reservation_settlement` chain shipped in v0.2.5.
- The PG18 gate applies all lineages on a fresh template (grants v2, broker
  v4, framework v6) and passes; a v0.2.5 deployment upgrades by consuming the
  new module versions with no new SQL to apply.
- No `kernel/` or `t1/` source change from v0.2.5.

## 4. Final combined independent adversarial review

`plans/v0.2.6/final-review.md` records the review verbatim.
**Verdict: APPROVED WITH NON-BLOCKING FINDINGS.** It reviewed GG-25-1 and
GG-25-2 together at `R` and found no way to spoof the release root through the
module graph, no read of `modules.lock` before root authentication, no way for
Miniapp code to override runtime identity or use it for authorization, and no
tenant/authorization regression.

### Dispositions

| ID | Finding | Disposition |
|---|---|---|
| F1 | Bare `go mod download` records only the `go.mod` checksum | **Documentation corrected:** release notes and GG proposal now name the working commands (`...@vX` or `all`) and the tick checksum requirement |
| F2 | `go mod tidy` drops an unimported root requirement | **Documented:** Go `tool` directive is the tidy-stable retention mechanism (Oz uses one) |
| F3 | Real `go list -m` command path untested | **Carried follow-up** (injected graph pinned; command path code-reviewed) |
| F4 | Principal reconciliation asymmetric outside Class A | **Release-note claim scoped to Class A**; other entry points are a carried follow-up (benign in-tree) |
| F5 | Task/Item absence not tested | **Carried follow-up** (constructors cannot produce absence) |
| F6 | `Sum == ""` / `Dir == ""` branches not independently discriminated | **Carried follow-up** (downstream checks still reject) |
| F7 | Vendored/offline consumers refused | **Documented limitation** |
| F8 | Manifest `source_commit` stale at `R` | **Closed in `E`:** regenerated at `R` |
| F9 | Release report referenced but absent | **Closed in `E`:** this report |
| F10 | Gate evidence uncommitted | **Closed in `E`:** logs and transcripts committed |
| F11 | Worktree carries generated evidence modifications | **Noted:** generated gate artifacts are excluded from the release record; the tracked source tree is clean |

No finding is release-blocking. The source-level follow-ups (F3/F4/F5/F6) are
non-blocking test/consistency improvements for the next framework change.

## 5. Growth Gate delivery

- **GG-25-1** (`a17146e`, fixes `c67112b`): release-mode admission authenticates
  the root from the module graph. Independent review: APPROVED WITH
  NON-BLOCKING FINDINGS (`plans/v0.2.6/gg-25-1-review.md`).
- **GG-25-2** (`20af03e`, fixes `4a9b12c`/`9f1ccea`): Class A invocation
  identity. Independent review: NOT APPROVED → APPROVED
  (`plans/v0.2.6/gg-25-2-review.md`).
- SDK export golden regenerated deliberately; count pins curated from measured
  runs (`sdk 33`, runtime hermetic `119/313/5`, runtime DB `440/0/5`).

## 6. NOT RUN / owner-terminal

| Item | State |
|---|---|
| Hosted Fly/Neon acceptance | **NOT RUN** |
| Broker KEK custody in deployment | **NOT RUN** (owner operation) |
| Real Sprite fork / full isolation attestation | **UNAVAILABLE** (fork fake-only; isolation is labels + network policy) |
| Publication of the five tags | **OWNER ACTION** (`plans/v0.2.6/publication-handoff.md`) |

## 7. Residuals carried

- **R25-01** (concurrent/duplicate reservation settlement) and **R25-02**
  (`BindCredentials` minter clearing) remain **OPEN**; v0.2.6 does not fix
  them.
- Failed-attestation pins and Sprite approval one-shot records are
  process-local.
- Effect-grant projection expiry is host-owned (R-24-07).
- Kernel K4 audit remains unchained; the receipts chain is post-migration only.
- Aggregate settlement and unmetered provider cost remain as documented.
- RG-1 package-level role admission and deployed-host adoption remain deferred.

## 8. Publication

The five tags are local at `E` and are not pushed. The owner controls
publication; exact commands, verification and remaining NOT RUN legs are in
`plans/v0.2.6/publication-handoff.md`.
