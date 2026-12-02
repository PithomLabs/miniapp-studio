# MiniappSpec v4 — Six-Stage Completion Report

**Authorization:** owner six-stage authorization (AGENTS_GUIDELINES §2.3 + Stages 1–6).
**Base:** `main` at `8df9d32` (prompt52); tree was clean except expected untracked plans.
**Date:** 2026-12-01. **Verdict: all six stages complete; gates green except
pre-existing items recorded below. No commit or publish (not authorized).**

## 1. Stage results

- **§2.3 revision — applied, one hunk only.** `AGENTS_GUIDELINES.md` diff is a
  single hunk (+10/−4): MiniappSpec v4 = canonical user-intent record; Studio
  subsystems own execution classes, authority, deployment. (A stray
  trailing-newline hunk from the draft application was reverted so the diff is
  exactly the authorized section.)
- **Stage 1 — spec/v4 read/validate core: green.** `spec/v4.go`,
  `spec/v4validate.go`, `spec/v4io.go`: strict decode, ID/timestamp/speaker
  checks, duplicate-key walk, bounded secure read/write, canonical
  serialization. Suites: round-trip, canonical, refusals, speaker.
- **Stage 2 — generator + provenance + redaction: green.**
  `tools/v4snapshot.go`: verbatim ID/actor/timestamp copies, deterministic
  order, actor-required fail-closed, secret-span redaction, migration-report
  writer. Provenance suites green on fixtures; DB loader test skips without DB
  (see §5).
- **Stage 3 — wave-1 (adjusted scope): complete.** Scoping proved v1 consumers
  cannot migrate to nonexistent landing zones: `render/` was verified dead
  (zero code importers; only prose mentions) and **deleted** (4 files, −771);
  `geninput/` verified clean (only generic `spec.GenerateForContract` + one
  comment; no model types) and left untouched; `wizard/` left untouched
  (no v1-model dependency found in sweep). Dual-sweep grep audit + sample
  re-verification on record.
- **Stage 4 — wave-2 authority hardening: green.** `deploy/run.go` version gate:
  only `miniappspec/v1` executes; anything else (incl. v4 records) fails
  closed at dispatch, before hashing. Boundary tests: `TestV1RejectsV4Shape`
  (spec), `TestRunReleaseRefusesV4` + happy-path `TestRunReleaseExecutes`
  (deploy), `TestSpecSaveRefusesV4` (DB-gated, registry path),
  `TestSpecValidateRefusesV4` (DB-free, proves the same tools-layer boundary
  via pure `specValidate`). `runner/` admission, `approve/` bindings,
  `tools/` version storage keep v1 bindings pending D6 (§4).
- **Stage 5 — manifest/R0 audit + v3 annotation: complete.**
  `contract.MiniappManifest` is external (`github.com/PithomLabs/miniapp/contract`);
  none of its consumers touched — NO CHANGE. `r0/` untouched (git clean,
  stdlib-only imports) — R0 confirmation re-run PASS. v3 doc annotated
  superseded-by-v4 with pointer, kept for history (D4). §2.3 contradiction
  closed by the authorized revision. Execution-class home stays
  owner-deferred: plan §11 keeps all `spec/` v1 types until cutover approval;
  removal is its own later proposal, never part of migration.
- **Stage 6 — rehearsal + rollback: complete.** Forward scratch clone (exact
  stage layer on HEAD): full suite green except one pre-existing failure
  (below). Rollback scratch clone (pristine HEAD): full suite green except the
  same failure — rollback target verified. Race subset (`spec`, `deploy`,
  `tools`) clean. v1 readers `Validate`/`ValidateSpec` marked
  deprecated-but-retained in comments (no behavior change).

## 2. v4 §16 acceptance checkoff (eleven bullets)

1. Conversation-only purpose — v4 types/generator; PASS.
2. Shape = `schemaVersion` + `messages`/six fields — strict decode; PASS.
3. Human vs agent distinguishable — `speaker` enum + tests; PASS.
4. Identity/timestamps from Studio records — verbatim copy, fail-closed
   actor (D6 caveat: human actorId unresolved, generator refuses); PASS
   as designed.
5. No derived/authority claims — no summarization in generator; PASS.
6. Secrets redacted — redaction suites; PASS.
7. Authority outside spec — deploy gate + boundary tests; PASS.
8. Manifest/R0 reconciled, no duplicate languages — §1 Stage 5; PASS.
9. v1/v3 preserved, no fabrication — v1 byte-identical, v3 annotated,
   honest `unavailable`; PASS.
10. Consumer changes mapped + tested — §4 rows below; PASS.
11. Plan + rollback + approval before code — prompt8 approved pre-code,
    rollback rehearsed; PASS.

## 3. §4 consumer rows disposition

| Row | Disposition |
|---|---|
| render/ | Implemented: deleted as dead code (zero importers) |
| geninput/ | Closed: verified clean, no change needed |
| wizard/ | Closed: no v1-model dependency, no change |
| runner/ admission | Deferred past D6: v1 bindings kept, fail-closed intact |
| approve/ bindings | Deferred past D6: v1 ContentHash bindings kept |
| deploy/run digests | Implemented: v1-only version gate + tests |
| tools/ spec versions | Implemented: v4 refused at validate+save; v1 storage kept |

## 4. Decisions recorded this session

- **D6 (open, owner):** human `actorId` has no source record; generator fails
  closed. Blocks production v4 generation. Options: migration adding author
  records, v4 amendment, or owner-named source.
- Residual "canonical application specification" claims in `README.md:19,266`,
  `SKILLS.md:74`, `tools/provisiondata/builder.md:41` were **audited, not
  edited**: they contradict approved §2.3 but sit outside the surgical
  §2.3 authorization and Stage 5's named scope. Owner wording call.
- `specSave` validates after a DB-backed `requireApp`, so its boundary test
  is DB-gated by construction; the DB-free `specValidate` test covers the
  same boundary everywhere.
- PG baseline: `dbenv.WantPGMajor = 18` — D5 (PG18) matches test infra; older
  "PG19" notes are stale.

## 5. Evidence and live-vs-stubbed split

**Ran live (this session):** `go build ./...`, `go vet ./...`, `gofmt` clean,
full `go test ./...`, `-race` on spec/deploy/tools, forward + rollback
scratch-clone suites, §13 grep audits (no v1-model refs in new v4 code; no
print/log in new/changed code; explicit version equality, no sniffing).
**Live failures: one** — `store.TestNoProdDbenvImport`
(`cmd/studio/configcred.go` imports `dbenv`); reproduced identically on
pristine HEAD, pre-existing and unrelated to these stages. Left untouched
per no-unrelated-changes.
**Stubbed/skipped (sandbox has no host-DB path; broker install blocked):**
all DB-backed tests incl. `TestSpecSaveRefusesV4`, `TestLoadV4SourceMessages`,
`TestSpecSaveGet`. Exact rerun (owner terminal, PG18 at the allowlisted
endpoint):
`TEST_DATABASE_URL='<owner-held>' go test ./tools/ ./spec/ -count=1`
and for the two boundary tests:
`TEST_DATABASE_URL='<owner-held>' go test ./tools/ -run 'TestSpecSaveRefusesV4|TestLoadV4SourceMessages' -v -count=1`.

## 6. Change inventory (uncommitted, as authorized)

Tracked: `AGENTS_GUIDELINES.md` (+10/−4, one hunk), `deploy/run.go` (+6),
`deploy/run_test.go` (+14), `plans/miniappspec_v3.md` (+6/−1),
`spec/validate.go` (+7 comments), `tools/registry_test.go` (+43),
`render/` ×4 deleted (−771). New: `spec/v4.go`, `spec/v4validate.go`,
`spec/v4io.go`, `spec/v4_test.go`, `tools/v4snapshot.go`,
`tools/v4snapshot_test.go`, `plans/miniappspec_v4.md`, `plans/prompt8_plan.md`,
this report. Pre-existing untracked plans
(`prompt53.md`, `prompt53_plan.md`, `miniapp-studio-ultimate-roadmap-v2.md`)
untouched. No other files changed; frozen R0/S1 and legacy v1 artifacts intact.
