# v0.2.8 final independent release review (record)

- **Reviewer:** independent general subagent, fresh context, read-only, no part in the implementation
- **Re-anchored reviewed commit:** `R` = `c219d967b492be0eb50e9ecec8548d55d43bca95`
- **Verdict:** APPROVED WITH NON-BLOCKING FINDINGS
- **Earlier round:** NOT APPROVED at `1e5dfbc` (stale runtime export golden); RB-1 and NB-9 closed at `c7aff3e`/`c219d96`
- **Remaining findings:** NB-1…NB-8, NB-10, NB-11 recorded as non-blocking residual risks

The re-anchored review is recorded verbatim below.

---

# Re-anchored final v0.2.8 release review

**Reviewed commit:** `c219d967b492be0eb50e9ecec8548d55d43bca95` (current HEAD, `release/v0.2.6` worktree)
**Prior review target:** `1e5dfbc` (NOT APPROVED, one release-blocking finding)
**Baseline:** v0.2.7 = tag `c32b5871` → `428e7f3`
**Delta since prior review:** `git diff 1e5dfbc c219d96` touches exactly 2 files / 2 lines: `runtime/testdata/exports.txt` and `modules.lock`. No GG-25-4/F1 source changed, so the design conclusions from the first review carry forward unchanged. No migration file differs from v0.2.7 at `c219d96` (verified), and no `kernel/` or `t1/` source changed.

## Verdict

**APPROVED WITH NON-BLOCKING FINDINGS**

All release-blocking identity findings are closed:

- **RB-1 (closed):** runtime export freeze passes. `framework-check-v3.log` shows `runtime:test` clean (119/315/5); I also verified `TestExportFreeze` passes directly on the archived `c7aff3e` tree and fails on `1e5dfbc`.
- **NB-9 (closed):** `moduleslock -root <archived c219d96 tree> -release v0.2.8 -verify` → `lock is current`, exit 0. The runtime sum is now `h1:LFWy5k…`, matching the corrected export golden.

Gate evidence at the re-anchored commit (`plans/evidence/v0-2-8/final/framework-check-v3.log`, complete, exit 0):

| Lane | Result |
|---|---|
| framework manifest | OK (release-contract v0.2.8 matches canonical sources) |
| kernel | 212 pass / 54 skip / 7 pkg-skip |
| sdk | 33 / 0 / 0 |
| runtime (hermetic) | 119 / 315 / 5 |
| t1 | 217 / 22 / 0 |
| root PG18 (`dev:test`) | 325 pass / 0 fail / 3 skip |
| runtime PG18 (`runtime:test:db`) | 442 / 0 / 5 |

No `v0.2.8` tag exists (0 tags matching `v0.2.8*`), so the release remains at the OV-28-02 stop point.

## Remaining findings (all non-blocking, unchanged from the first review)

NB-1 refusal receipt omits documented `Kind`/`Strength` provenance (`sdk/business.go:45-55`, `grants/refusal.go:49-54`) · NB-2 tenant-GUC equality not test-discriminating (`grants/grant_test.go:377-384`) · NB-3 “EvaluateTx writes no receipt” not pinned · NB-4 fail-closed constructor/typed-nil wiring untested (`runtime/execa/execa.go:177-184`) · NB-5 Command-side K3/strength ordering and canceled-context receipt path code-verified only · NB-6 `refusalReason` truncation/redaction untested · NB-7 domain check precedes dedup convergence (safe direction, undocumented) · NB-8 host must map `grants.DeniedError` → `sdk.ErrDomainDenied`; otherwise 503, unhelped/undocumented · NB-10 `framework-contract/v0.2.8.json:5` still names `source_commit: 466a2f8`; the `E` record must regenerate it with `source_commit: R` (digest changes; per OV-28-03) · NB-11 evidence hygiene: gate headers say “tree: clean” while one tracked evidence file is modified; `docs/release-v0.2.8.md` still references the not-yet-existing `plans/v0.2.8/release-report.md`; the final review verdict should be recorded as an `E` artifact.

## Pending / not verified

- `release:gates:hermetic` at `c219d96`: **PENDING** — `release-gates-hermetic-v2.log` is still running (only fmt/vet/build recorded at review time). The prior run at `c7aff3e` (`release-gates-hermetic-v1.log`) completed green, with the database lane excluded by design.
- Hosted Fly/Neon acceptance, broker KEK custody, real Sprite fork/isolation: NOT RUN (owner-terminal, per OV-28-04 and the release doc).
- No tag/release exists yet, so module sums in `modules.lock` cannot be checked against published archives until the owner creates the tags.

## Residual risks

- **R25-01/R25-02 remain OPEN** (aggregate-effect reservation settlement; `BindCredentials` minter-clearing edge).
- **Refusal-receipt volume:** every domain denial appends to the per-tenant receipts chain and serializes on its head; an authenticated principal able to trigger denials can bloat/serialize its own tenant’s chain. No rate limit is in this delta.
- **Host-trusted seam:** the authorizer receives the live transaction (in Command the dynamic handle also exposes `Exec`); “authorization only” is a host convention, not enforced.
- **Error passthrough:** the host reason is returned unbounded in the error (`execa.go:281`); only the receipt copy is bounded/redacted.
- **Allow evidence:** allow decisions through `EvaluateTx` are not receipted by the framework; Query refusals carry no correlation identity beyond the operation.
- **No live acceptance:** hosted deployment behavior for v0.2.8 is unproven; only local PG18 and hermetic lanes are evidenced.
- Kernel K4 audit remains unchained; effect-grant projection expiry is host-owned (release-doc limitations).
