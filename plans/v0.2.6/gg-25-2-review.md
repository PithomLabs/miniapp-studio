# GG-25-2 independent adversarial review (record)

- **Reviewer:** independent general subagent, fresh context, read-only, no part in the implementation
- **Round 1 verdict:** NOT APPROVED (3 blocking, 5 non-blocking)
- **Final verdict:** APPROVED
- **Final candidate:** `9f1cceaef82700c9f0c6089f51038d1527db5dbe`
- **Dispositions:** `plans/evidence/v0-2-6/gg-25-2-identity-v1.log`

The final verdict is recorded verbatim below. Remaining non-blocking items were
dispositioned: evidence committed with this record; the proposal evidence
reference now resolves; the hermetic umbrella passed 15/15; `sdk.Run` remains
out of the owner's binding scope; the accessor compatibility caveat is in the
proposal Criterion 7.

---

# Final verdict: APPROVED

Verified at `9f1cceaef82700c9f0c6089f51038d1527db5dbe` (branch `release/v0.2.6`, clean tracked tree apart from unrelated evidence files).

## What I independently verified

- **Runtime hermetic pin:** re-ran the pinned shape myself: `countcheck[runtime]: pass=119 skip=313 pkskip=5 (expected 119/313/5) — clean`. The one extra pass is the new `tenantctx.TestVerifyInstallIdentityMatrix`; the two extra skips are the new DB-gated execa tests.
- **Taskfile pins at HEAD:** `Taskfile.runtime.yml` carries `119/313/5` and `RUNTIME_DB_EXPECT_PASS=440`; commit `9f1cea` changes only those two lines.
- **`framework-check-v5.log`:** header SHA matches HEAD, complete log, ends `# exit: 0`, with every sub-gate clean: kernel 212/54/7, sdk 33, runtime 119/313/5, t1 217/22/0, root local gate 325 pass/0 fail/3 skip, runtime DB 440/0/5, manifest OK.
- **DB-lane arithmetic:** 437 (4 identity tests) + 2 (principal-mismatch, Command) + 1 (tenantctx matrix) = 440; consistent with the measured fresh-container run.
- **SQLSTATE assertion:** `runtime/execa/identity_test.go` now requires `*pgconn.PgError` with code `42501` for the cross-tenant INSERT, not merely any error.
- **`VerifyInstallIdentity`:** unit matrix added in `tenantctx_test.go` and the package doc now states the both-field reconciliation rule. The tenant predicate is unchanged from `VerifyInstall` (same `id.Tenant != "" && id.Tenant != tenant` deny), and the principal predicate is strictly stricter than the previous overwrite; my earlier overlay matrix confirmed tenant contradiction still denies independently.
- **Query identity test:** the same `handler` closure is now registered and invoked.
- **No regression in the core properties:** identity remains a read-only value on the four sealed contexts, no runtime code consumes it for authorization, and grants/`app.tenant_id`/forced RLS remain independent.

## Remaining non-blocking items for the release record

1. **Evidence not committed:** `framework-check-v3/v4/v5.log`, `release-gates-hermetic-v1.log` and `hermetic/` are untracked in the worktree; commit them with the release evidence.
2. **Proposal evidence reference:** `plans/v0.2.6/gg-class-a-invocation-identity.md:101` still cites `plans/evidence/v0-2-6/gg-25-2-identity-v1.log`, which does not exist; point it at `framework-check-v5.log` or create the named log.
3. **Release umbrella pending:** `task release:gates:hermetic` is still running (log shows fmt/vet/build PASS, unit-root in progress); record its final exit when it completes.
4. **Run context excluded:** `sdk.Run` does not expose `Identity()` (documented in `identityCarrier`); the owner's binding scope was Reader/Writer/Task/Item.
5. **Compatibility caveat:** `TenantOf`/`PrincipalOf` signatures changed from `Task` to `any`; source-compatible for calls, but function-value uses would break. Worth a release-note line.
6. **Environment note:** the PG18 container at `127.0.0.1:55441` stopped accepting connections during this review, so I could not re-run the DB lane myself; the fresh-container 440/0/5 result rests on the v5 log, which I cross-checked for completeness and consistency.
