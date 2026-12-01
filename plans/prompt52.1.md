This prompt targets only the seven P2 findings (F-01–F-07). It excludes P3 cleanup, documentation polish, and unrelated redesign.

# Remediation: Adversarial Review P2 Findings Only

**Repository:** `/home/chaschel/Documents/go/miniapp-studio`\
**Source review:** `plans/adv_review_prompt52.md`

Act as the senior security engineer. Remediate the seven confirmed P2 findings, F-01 through F-07, from the adversarial review.

## Scope — Fix only these findings

1. **F-01 — Unchecked secret-file read:** Replace the `os.ReadFile` path in `cmd/studio/configlist.go` with the existing audited `secrets.LoadDotEnvFile` mechanism. Add tests proving valid 0600 files pass while 0644 and symlinked files fail.
2. **F-02 — Multi-source resolution bypass:** Correct `loadCLISecret` in `cmd/studio/secretload.go`. Any `Provenance()` conflict must fail immediately, including flag + environment + `_FILE` combinations. Never silently fall through to another source. Add conflict regression tests.
3. **F-03 — Dead credential-doctor audit:** Correct the provenance-source mismatch in `cmd/studio/configcred.go`. Ensure environment- and dotenv-supplied `_FILE` paths are actually audited. Test valid, loose-permission, symlinked, and missing files.
4. **F-04 — Unbounded authentication bodies:** Apply bounded request parsing to login and connector authentication handlers using the existing server conventions. Add oversized-body tests and preserve valid POST-body-only authentication behavior.
5. **F-05 — Unsafe secret creation:** Replace the stat-then-write sequence in `cmd/studio/devserve.go` with exclusive, restrictive file creation using `O_EXCL` and descriptor-based writes. Test pre-existing files and symlink attacks.
6. **F-06 — Unsafe operators-file upsert:** Harden `cmd/studio/provision.go` against symlink attacks and concurrent lost updates. Use audited reads, appropriate file locking, and safe atomic replacement. Add symlink and concurrent-upsert regression tests.
7. **F-07 — Unrestricted bootstrap fallback:** Restrict the unregistered-variable bootstrap path in `loadCLISecret` to the explicitly permitted `TEST_DATABASE_URL`. All other unknown names must fail closed. Add a regression test.

## Engineering requirements

- Investigate the underlying cause; do not merely patch symptoms.
- Preserve existing security architecture, tenant isolation, registry metadata, provenance, broker behavior, and credential semantics.
- Reuse existing secure-file and atomic-write primitives wherever appropriate.
- Preserve unrelated user modifications.
- Do not introduce new secret storage, crypto, or infrastructure.
- Use fake credentials and temporary fixtures only.
- Every fix must have a regression test demonstrating the original failure and the corrected invariant.
- Run relevant tests, `go test`, `go vet`, `gofmt`, and build checks.
- Audit the final diff to ensure no new secret-read or secret-write bypasses were introduced.

## Execution boundaries

Follow the repository's Taskfile-first rule. Any owner-required CLI operation must be exposed through an existing or new repository-owned Taskfile target. Never give the owner manually assembled shell commands.

Do not read, create, or rotate real credentials. Do not perform remote mutations, Neon migrations, Fly operations, GitHub writes, commits, or pushes.

After remediation, investigate the outstanding database-backed tests identified in §9 of the review. Run them only when an approved disposable Neon test environment is already available through the existing secure Taskfile workflow. Otherwise, report them honestly as an outstanding validation gate. Never use production credentials or databases.

## Explicit exclusions

Do not address F-08 through F-16 in this task. Do not perform P3 cleanup, documentation polishing, rotation redesign, or unrelated refactoring. Preserve those as separate follow-ups.

## Completion report

Report each F-01–F-07 as fixed or blocked, with changed files, regression tests, and validation evidence. Include outstanding database-backed tests, remaining risks, and final Git status.

Stop after remediation and reporting. Do not commit or publish.

Add explicit acceptance criteria for each findingDefine the safe file-operation invariants