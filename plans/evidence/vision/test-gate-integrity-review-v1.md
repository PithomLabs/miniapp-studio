# Test-Gate Integrity Review (v1, Finding B)

Read-only review. Verdict: **CONFIRMED as a structural gap
with known-but-unenforced status** — mechanism proven,
compounding factors verified, historical impact bounded
and itemized below.

## B1. Skip mechanism (exact, code-verified)

All database-test skipping funnels through 5 call sites in
`testdb/testdb.go` (the complete surface — verified by grep;
no other `t.Skip` in test helpers):

| Helper | Condition 1 → message | Condition 2 → message |
|---|---|---|
| `RunDSN` (:101/:104) | policy error while URL present → `TEST_DATABASE_URL unset` | any binding/policy error → `live Neon proof pending: …` |
| `ScratchDSN` (:180/:185) | URL empty → `TEST_DATABASE_URL unset` | policy error → `live Neon proof pending: …` |
| `Policy` (:257) | (single) policy error → `live Neon proof pending: …` | — |

Resolution order (`provisionRunDB` → `policyForTest`):
local binding file (`STUDIO_TEST_LOCAL_BINDING`) wins;
else Neon env (`PolicyFromEnv`); else error. Production
bindings fail LOUDLY (`RefuseProductionBranch` → `t.Fatal`,
never skip) — verified in code.

Demonstrated behaviors (firsthand, this review):
- Bare `go test ./store/` (no env): **63 SKIP / 27 PASS /
  0 FAIL → package `ok`** (0.47s).
- Bare `go test ./server/`: **81 SKIP → package `ok`**.
- Bare-run skip message is ALWAYS the Neon one
  (`live Neon proof pending: …NEON_PROJECT_ID…`) because
  the policy check fails before the URL check matters.
- CI configuration reproduced locally (valid reachable
  URL, no binding): identical SKIP + `ok`. The CI `verify`
  job therefore skips every policy-gated DB test by
  construction, while provisioning a database service
  those suites never use.

## B2. The misleading message (confirmed sub-finding)

`live Neon proof pending` fires for Docker-capable tests
(audit chain, store suites) whenever no binding exists —
naming Neon as the missing piece when ANY database
(Docker included) would do. A developer seeing skips
attributed to Neon reasonably concludes "hosted-only,
fine" and moves on. The message is accurate ONLY for
genuinely Neon-only proofs (T2 legs). Minimal fix:
distinguish "no database binding at all" (Docker would
satisfy) from "Neon-only proof pending" (hosted-only).

## B3. CI configuration audit (verified by reading + reproduction)

- `verify` job: `gofmt`/`vet`/`build` + bare
  `go test -p 1 ./...` with `TEST_DATABASE_URL` set and
  NO binding → all policy-gated root DB suites SKIP.
  Proven by config reading + §B1 reproduction.
- `modules` job: hermetic gates only (comment acknowledges
  "DB legs skip without bindings").
- `nested-db` job: `runtime:test:db` + `mompop:host:test`
  self-provision Docker — these DO run (the one CI path
  that executes DB suites; nested modules only).
- `release` job (`release:gates`): `unit-root` runs bare
  `go test ./...` (skips); DB suites appear ONLY as
  `echo` lines under "owner-terminal (NOT RUN here)".
- NOTHING in CI or release:gates executes `task dev:test`
  (the local Docker gate that actually runs root DB
  suites). Root-package DB enforcement rests entirely on
  manual gate invocation + filed evidence.
- Compounding, verified via `gh run list` (read-only):
  NO Actions runs since 2026-11-27 (latest: failure /
  cancelled / failure on main). CI is doubly dark for
  DB suites: misconfigured AND not executing.

## B4. Rules baseline (cited, not paraphrased-away)

- `AGENTS_ZERO_CLI.md`: "Never claim success when a check
  was skipped, blocked, or not run. A partial run never
  supports a green claim; flaky-once-green is not green."
- `AGENTS_TODO.md`: "Checkbox states are tri-state honest:
  PASS (observed green output), BLOCKED, NOT RUN…
  Skipped, timed-out, or env-missing tests are never PASS."
- `AGENTS.md`: "No test weakening (skips, narrowed runs,
  deleted/edited assertions) to obtain green."
- Tracker (W8 entry) already records: "plain `go test`
  SKIPS all testdb suites (no binding) — gates must run
  via task dev:test*". The gap is therefore
  KNOWN-but-UNENFORCED, which bounds this finding's
  novelty but not its severity: no mechanism compels
  the mandated path.

## B5. Historical evidence audit + reclassifications

Method: each claim checked for (a) filed transcript,
(b) recorded counts incl. skips, (c) endpoint/binding
attribution. Proof schema (`proof.json`) verified sound:
pass/fail/skip + endpoint + git head + exit code + tasks.

| Claim | Evidence found | Reclassification |
|---|---|---|
| p2-validate PASS (runs + sandboxed execution) | Cited transcripts present on disk; spot-verified `4/0/0`, Docker endpoint, exit 0 | **PASS STANDS** |
| W6-followup server+admit 318/0/0 | Transcript content-matched (`318/0/0`, server+admit tasks) | **STANDS** (attribution by content-match, not explicit link — note, don't penalize) |
| Full gate 1031/0/21 (12-06) | Transcript present with counts incl. 21 disclosed skips | **STANDS as recorded** (skips disclosed in proof) |
| W4 "suites green" (tracker, commit ba7b3be) | NO transcript in commit (5 files: todo+code+migration only); none linked | **UNVERIFIABLE → proof status UNPROVEN** (implementation reviewed separately; the concurrency test is additionally nondeterministic, so a single green would prove little) |
| W9 "Docker rehearsal green" | Era transcripts containing promotion tests exist but are UNLINKED to the claim | **UNVERIFIABLE-AS-ATTRIBUTED** (plausible, not proven) |
| W6 "78/80, 2 red" | Transcript not located in worktree | **REPORTED-NOT-VERIFIED** (consistent with this review's observed flake rate; not independently confirmed) |

No evidence of deliberate misrepresentation found; the
pattern is missing-linkage + missing-transcript process
gaps, plus one misleading message. The proof.json schema
itself is honest wherever it is filed and linked.

## B6. Cross-finding interactions (with A)

1. A's reproduction is INDEPENDENT of B: every A
   experiment ran with bindings (proofs show endpoints +
   skip≈0 for focused runs; failures observed are real
   executions) or in raw SQL outside Go entirely. B
   neither causes nor masks the audit-chain defect.
2. B AMPLIFIES A's proof gap: W4's "proven" rested on an
   unfiled, nondeterministic run — exactly the failure
   mode B describes (unverifiable green).
3. Superuser test-blindness (new, from A's RLS probe):
   DB tests run as superuser/BYPASSRLS, so RLS-gated
   behaviors (USING-as-WITHCHECK fail-closed on GUC-less
   inserts — proven in §A2) are INVISIBLE to the suite.
   An app-role (non-bypass) chain leg is missing and
   belongs in the follow-up plan.

## Verdict

Finding B CONFIRMED as stated, with scope precisely
bounded: the skip mechanism is proven and quantified
(63+81 skips → `ok` demonstrated); CI-as-configured
cannot execute root DB suites (proven by config +
reproduction); enforcement is manual-only (proven by
absence in CI and release:gates); the skip message
misattributes Docker-capable skips to Neon (proven);
Actions liveness compounds it (verified: silent since
Nov 27). Mitigating facts: team-aware (tracker NOTE),
proof schema honest where filed, nested-module CI
sound, no fabrication found. Remediation belongs in
the follow-up plan (minimal command contract, CI
binding, skip-budget/message fixes, evidence-linkage
rule, app-role leg) — see
`w4-followup-and-test-gate-plan-v1.md`.
