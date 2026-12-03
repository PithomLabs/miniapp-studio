# WU-MCP1 completion report — read-only MCP adapter + skill discovery

Target: `main` @ `b06bf9820393018ae99a39c09ab25970a41919e3` (reconfirmed at unit start).
File ownership (rule 8): new `mcp/` tree, `cmd/studio/mcp.go` + `main.go`
dispatch lines, `Taskfile.mcp.yml` + root include line, `skills/catalog/`
placeholder, one additive function in `tools/register.go`, one registry
line in `cmd/studio/dev.go`. No other active unit; no contention.

## Files changed by this unit

- `mcp/mcp.go` (new): Invoker interface, key classes, Principal.
- `mcp/auth.go` (new): keys-file load/validate (0600 audited open),
  credential resolve (exactly-one-of file/env), constant-time auth,
  tenant-read-only class gate.
- `mcp/tools.go` (new): 8-tool canonical read table (underscore names),
  strict decode, schema-key validation against canonical schemas,
  delegation with server-derived tenant + fresh idempotency key.
- `mcp/skills.go` (new): file-backed allowlisted skill catalog
  (`skill.json` strict + `SKILL.md`, digest-pinned, traversal-proof).
- `mcp/server.go` (new): SDK server builder (10 tools), stdio runner,
  Streamable HTTP constructor (unexposed; reuse-proven by test).
- `mcp/mcp_test.go`, `mcp/skills_test.go` (new): T1 suite.
- `mcp/integration_test.go` (new): T2 suite (skips without
  TEST_DATABASE_URL, repo convention).
- `tools/register.go`: additive `InputSchema` accessor only.
- `cmd/studio/mcp.go` (new) + `cmd/studio/main.go` (dispatch lines):
  `studio mcp serve` (stdio; builds full Server, no sender loop),
  with `--dev` mode assembling `STUDIO_*` from dev binding files
  (mirrors `dev serve`; added per Taskfile-first correction —
  no manual exports anywhere in the T3 path).
- `cmd/studio/mcp_test.go` (new): `--dev` flag gating unit tests.
- `scripts/mcp/t3-*.sh` are file-driven (`t3-setup` resolves dev
  binding paths, no `STUDIO_*` precondition); verified working
  (`t3-setup-v3.log`), no secrets in logs/configs (paths only).
- `cmd/studio/dev.go`: `./mcp/...` added to `dbTestPackages` (registry
  completeness test demanded it).
- `Taskfile.mcp.yml` (new) + `Taskfile.yml` include line:
  `task mcp:test`, `task mcp:serve`.
- `skills/catalog/README.md` (new): placeholder; WU-SKL populates.
- `go.mod`/`go.sum`: `github.com/modelcontextprotocol/go-sdk v1.8.0`
  (same version proven in the WU-MCP0 spike).

## Design decisions (within authorized scope)

- Delegation only: handlers call `Invoker` (production: `Server.RunTool`);
  zero SQL/Neon/shell/FS/Fly surface in `mcp/` (verified by inspection;
  only catalog file reads + key-file reads exist).
- Auth: keys file `{key_sha256, tenant, class, label}` + one credential
  source; WU-MCP1 honors `tenant-read` only, refuses other classes
  explicitly (no silent downgrade). Stdio process = single principal.
- Schemas reused from canonical `toolDefs` via accessor; a conformance
  test fails on any drift. MCP-layer key validation + canonical
  re-validation (defense in depth).
- Skill catalog is file-backed with strict `skill.json` (no new YAML
  dep); format spec remains WU-SKL's. Empty/missing root serves nothing.
- MCP resources deferred: all §4.6 reads work fully as tools; adding a
  parallel resource surface now would double tests for no acceptance
  gain. Handlers are pure request/response, resource-ready later.
- Transports: stdio served; HTTP constructor built + httptest-covered
  but unexposed per ADR-0002 (no client needs it yet).

## Test results (fresh)

- `task mcp:test` (`go test ./mcp/ -race -count=1`): **19 pass, 2 skip,
  0 fail**. Skips: `TestLiveReadDelegation`, `TestLiveTenantIsolation`
  (T2; `TEST_DATABASE_URL` unset in this environment — honest skip via
  `testdb.RunDSN`, repo convention).
- `go build ./...`: clean. `go vet` on `mcp/ tools/ cmd/studio`: clean.
  `gofmt`: clean.
- `go test ./tools/`: ok (additive change safe).
- `go test ./cmd/studio/`: ok after adding `./mcp/...` to
  `dbTestPackages` (registry completeness test caught the new
  testdb-importing package; fixed same-session).
- `studio mcp bogus` → usage error, exit 1. Unconfigured
  `studio mcp serve` → config error naming variables (never values),
  exit 1.

## Adversarial coverage (each a named test)

Wrong/empty/case-flipped credential, non-read key classes, malformed/
permissive/missing keys file, both/neither credential sources,
caller-supplied tenant ignored + not delegated, unknown fields,
trailing data, malformed JSON, missing required keys, canonical
failure shaping (tool context, no input excerpts), schema-drift
conformance, unknown/mutation tool names refused
(`message_send`, `build_cancel`, `question_answer`, `artifact_decide`,
`deploy_provision`, `spec_save`), skill traversal/unknown/malformed/
empty-catalog denials.

## Tiers

- T1: PASS (19 tests, `-race`).
- T2: tests written and compiling; SKIPPED here (no TEST_DATABASE_URL).
  They run wherever the standard studio test DB env exists.
- T3: **CLOSED 2026-12-03** (owner terminal,
  `t3-opencode-run-v2.log`). Real opencode client invoked
  `studio_activity_list(limit=2)` end to end: status completed, 2 real
  tenant audit events returned with cursor, details redacted, model
  summarized correctly, exit 0, no secret material in the transcript.
  (v1 transcript recorded the tenant-credential miss that motivated
  the setup-time tenant check; history preserved.)
  Later T3 iterations, if any, take the next log version.

## Gaps / decisions

- T3 owner run outstanding (see above); WU-MCP1 exit otherwise met.
- T2 attempt v1 (`task-dev-test-live-v1.log`, owner terminal): FAIL —
  not product code. `setupLive` truncate list predates migration
  000046, whose `prompt_bundle_blobs → artifact_blobs` FK makes plain
  `TRUNCATE ... artifact_blobs` fail with SQLSTATE 0A000. Full FK audit
  (all `REFERENCES` in `store/migrations/*.up.sql`) shows this as the
  only gap. Fixed in `mcp/integration_test.go` (both prompt tables join
  the same statement); T1 re-verified green. Owner re-run command below
  produces v2.
- DISCOVERED DEFECT (fixed under follow-up owner GO, same session):
  `tools/tools_test.go` carried the identical stale truncate list.
  Same one-line fix applied (prompt tables join the statement).
  Verified: gofmt/vet clean, `go test ./tools/` 18 pass / 79 honest
  skips (no Neon env here) / 0 fail. Live proof still needs
  owner-terminal `task dev:test`.
- T2 owner run outstanding (review verdict 2026-12-03): the T2 tests
  require a bound Neon branch (`NEON_PROJECT_ID/BRANCH_ID/ENDPOINT_HOSTS`
  + `TEST_DATABASE_URL` maintainer DSN); this agent session carries
  none of that configuration and must not seek credentials. Owner
  command (terminal with Neon env configured):
  `go test ./mcp/ -run 'TestLive' -count=1 -v`.
  Expected: both live tests PASS (skips would indicate missing env,
  not code failure). Append the transcript to this bundle on success.
- T2 CLOSED 2026-12-03 (owner terminal, `task-dev-test-live-v2.log`,
  258 lines): `TestLiveReadDelegation` PASS (202.25s),
  `TestLiveTenantIsolation` PASS (27.95s), `ok .../mcp 230.210s`,
  zero FAIL lines, no task-failure trailer. The run compiled the
  truncate fix: pre-fix code fails deterministically at setup (v1
  evidence), so this PASS proves the fixed binary. All other db
  packages report no-tests-to-run under the filter, as expected.
- MCP resources deferred to WU-MCP2-or-later (documented above).
- No frozen-boundary contact. Rollback: delete `mcp/`, `cmd/studio/mcp.go`,
  Taskfile include, catalog placeholder; revert the 4 small shared-file
  hunks (`main.go` dispatch, `dev.go` registry line, `InputSchema`).
