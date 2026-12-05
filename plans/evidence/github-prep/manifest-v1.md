# GitHub publication manifest — v1 (PREPARATION ONLY)
date-utc: 2026-12-04. Basis: main@9278e64 (prompt76), clean HEAD.
NO commit, push, tag, or deploy performed or authorized by this file.

## 1. Proposed mechanics (after owner approves this manifest)
- Branch from HEAD: `git checkout -b testing-overhaul-p7 main`
- Apply commits C1–C7 below in order (each: stage listed files/
  hunks, verify per-commit gate, commit with given message).
- Push: `git push -u origin testing-overhaul-p7` (expect possible
  push-protection stops on §3 fixtures → dismiss as test fixtures
  in GitHub UI, then re-push). Never push to main from this flow.

## 2. Inventory (221 entries at snapshot; +3 prep files since)
- 134 tracked-modified/renamed/deleted + 87 untracked.
- Full list: `status-221.txt`; stat: `diffstat.txt` (both in
  plans/evidence/github-prep/). Large-group diffs reproduced via
  the `git diff HEAD -- <paths>` commands in §5 (too large to
  inline); small-group diffs: `small-groups.diff`.

## 3. Publication-safety audit: PASS with two owner actions
- REAL SECRETS: none found. All DSN values are `***`-redacted
  (DBOS framework redaction, verified structurally) or short
  fixtures; no private keys, no token/DSN/pem/key/secret files
  in repo; plans/*.env ignored + reference-only; evidence logs
  contain hostnames/metadata only (runner passwords are 32-hex,
  never persisted; structural scan found zero).
- PUSH-PROTECTION RISK (fixtures shaped like secrets — owner
  must expect + dismiss): AKIA+16 in spec/connection_test.go,
  tools/agent_test.go, tools/scrub_test.go(×2); RSA PRIVATE KEY
  block in secretspan/secrets_test.go; sk-proj/sk-live shapes in
  secretspan/sandbox/proxy/app/artifact/ingest tests; xoxb shapes
  in tools/scrub_test.go, spec/v4_test.go, scripts/w0_test.go
  (most already split-literal hygiene; scrub canary is the most
  realistic). All verified fixture-context (redaction/pattern
  tests). If GitHub blocks: use the bypass/allowlist flow per
  file, do NOT rewrite tests to dodge (would weaken redaction
  coverage).
- Temp/local artifacts: root *.log + miniapp-studio binary exist
  but are gitignored (never staged); /tmp scratch outside repo;
  dev-neon.json + *.dsn absent from repo (config-home only).
- Evidence completeness: 31MB test-overhaul (13 gate runs, max
  file 2.6MB — under all limits, pointers intact), 628K v0-impl,
  60K api-plan/v0-plan. KEEP ALL (pruning breaks log pointers).

## 4. Exclusions (do NOT commit)
- `version.txt` (root): single line "v0.1.0", unreferenced
  anywhere, unexplained provenance. EXCLUDE pending owner word.
- Nothing else excluded: `.stubs/` dirs ARE required fixtures
  (fixture go.mods `replace` onto them — verified); deleting
  or excluding them breaks admit tests on fresh clones.

## 5. Commit sequence (dependency order; verify each)
- C1 `chore(t1): extract T1 support library module`
  t1/** (new + durable/*→t1/durable + river/*→t1/river moves),
  Taskfile.t1.yml, go.mod/go.sum pruning, Taskfile.yml t1 line,
  Taskfile.live.yml note. New files commit whole at primary
  era (E/SB2 hunks cohabit in t1/httpbound with no base to
  split against; final state verified). Verify: (cd t1 &&
  go build ./...).
- C2 `feat(admit): admission remediation + crash fixtures`
  admit/** (incl. .stubs, go.sums), deploy/bundle_h1_test.go.
  Verify: go test ./admit/.
- C3 `feat(miniapp): Mom-n-Pop Golden Path reference`
  miniapps/** (estimator 64, spec, specbuild, go.mod, Taskfile,
  PLAN/NOTE; new files whole at primary era per C1 caveat),
  Taskfile.mompop.yml (E-phase hunks only — see splits),
  Taskfile.miniapp1.yml (non-image hunks only),
  Taskfile.yml mompop line. Verify: mompop build+test.
- C4 `feat(release): v0.1.0 gates, policy, CI, docs`
  Taskfile.release.yml, scripts/release/*, scripts/*gates*/
  prompt_discipline tests+testdata, scripts/lib/prompt.sh,
  .github/*, policy/*, testrun/*, docs/v0.1/*, Taskfile.yml
  release line, estimator SB1/R10 + t1/httpbound + probe/S5
  hunks (single-session evolution with C3 files — final
  states verified, unrecoverable separately; stated, not
  hidden), scripts/mompop/* (E+SB2+S5 as one tested unit).
  Also: docs/architecture/neon-branch-prerequisites-v2.md
  (new, S5), kernel/README.md (PG18 line, S5),
  Taskfile.kernel.yml (S5 PG18 cutover), cmd/studio/{dev_test,
  appreview}_test.go (earlier eras, P7-untouched verified),
  R10 truncate set (testdb/truncate* + server/mcp/tools
  call sites). Verify: release:gates umbrella.
- C5 `fix: gateway ctx threading + dead code removal`
  gateway/server.go (ctx hunks), gateway ctx_h3_test.go (new),
  gateway/deliver_client.go deletion, mcp/agent.go
  classAllows deletion. Provenance inferred-from-content
  (H3 test + zero references + green build) — OWNER to
  confirm these were intentional before this commit lands.
  Verify: go build + gateway/mcp tests.
- C6 `feat(test): P7 Docker-first overhaul + task cutover`
  PURE-P7 files: dbenv/{neon,binding,template*}, testdb/
  {testdb,truncate*,template*,local*,live_proof*},
  store/{pool,migrate,pool_test}, cmd/studio/{dev,
  devtestlocal*,devtestneon*,dsncheck,migrate,dsncheck_test,
  gateway_test,studio_test,devsecrets_sync_test},
  Taskfile.dev.yml (P7 hunks only), broker/invite/attest/
  intake/tools test fixes, kernel task PG18 already in C4?
  NO — Taskfile.kernel.yml PG18 = S5-era → belongs in C4
  (verify hunk), NOT C6. Plus hunk splits (§6).
  Verify: task dev:check + dev:test green.
- C7 `docs: prompt77/78 plans, evidence, memory`
  plans/** (prompt77, prompt78, evidence/*, interface_*,
  fail3/4, security.md), api/ (plan-only, no code),
  .agents/memory/zero-cli-transcripts.md. Verify: links
  resolve (spot-check), no code behavior change (docs-only).

## 6. Required hunk splits (shared files, exact)
- Taskfile.mompop.yml: E-phase (export/probe) → C3; neon:*
  tasks (S5) → C4. Split by task block.
- Taskfile.miniapp1.yml: non-image hunks → C3; PG18 image
  line (S5) → C4.
- AGENTS.md: kernel-T2 PG18 rows (S5) → C4; test-gate row
  (P7) → C6.
- README.md: v0.1.0 table/bullets → C3/C4 by hunk;
  PG16→PG18 line (S5) → C4; testing paragraph (P7) → C6.
- AGENTS_ZERO_CLI.md: base doc → C4 (zero-CLI era);
  §3.4 + §4 transcript rules (P7) → C6.
- studio-ops SKILL.md: base → C4; §2 capture rule (P7) → C6.
- store/provision_guard_test.go: R6-era hunks → C4;
  allowlist entries + 3 P7 guard tests → C6.
- miniapps primitives plan + api plan PG18 one-liners: ride
  with their files (C3/C7); the single-line S5 origin noted
  here instead of a microscopic split.
- R10 truncate set (testdb/truncate* + server/mcp/tools call
  sites): created pre-P7 under R10 authorization → C4; P7-4
  verifyClosure addition to truncate.go → C6 (split by hunk).

## 7. Per-commit verification (run at apply time, record results)
Each commit: `gofmt -l`, `go build ./...` (+ nested modules for
C1/C3), the commit's test gate (listed above), `policy:check`
for C1–C6. Stop on any red; do not `--amend` past it. The full
`task release:gates` + `task dev:test` re-run on the final
branch state before push.

## 8. Open items for owner before apply
1. Approve branch name + this manifest (then: apply, verify,
   push feature branch only).
2. Confirm C5 (gateway/mcp deletions) was intentional work.
3. Decide version.txt (propose: leave untracked, out of push).
4. Expect + handle GitHub push-protection stops on §3 fixtures
   (dismiss-as-fixture flow; no test rewrites).
5. kernel/README.md 2-line PG18 note → C4 (S5-era, verified).
