# P13 remediation evidence (v1) — M1–M4 + L1–L2

Owner ruling: APPROVED WITH CONDITIONS, GO 2026-12-08.
Scope: P13 findings only. Boundaries held: no new CI DB
provisioning, no test weakening (zero allowlist additions
except reason tokens on existing entries), no OD-2/OD-5/
Neon/W9 decisions, owner-terminal legs stay explicit,
W10 closed, hosted CI NOT RUN.

## M1 — pipeline truncation (`scripts/ci/hermetic-gate.sh`)

- Change: `set -o pipefail` + comment (exit-code contract).
- Regression: `TestHermeticGateScript` wants-list extended
  with `pipefail` (fails if the line is ever dropped).
- Proof: synthetic producer-death pipeline —
  without pipefail exit 0 on empty stream (silent green);
  with pipefail exit 1; clean stream still exit 0.
  All four exit combos verified correct by construction
  (go✓/py✓→0; anything else nonzero).
- Live: full hermetic run fails loudly on the dirty tree
  (peer FAIL + unclassified), never silently — see
  `p13-remediation-hermetic.log` (exit 1, 436 allowed,
  0 stale, 0 drift).

## M2 — reason-aware allowlist matching

- Allowlist: 13 `# CLASS` headers carry `[expect: TOKEN]`
  (full observed reason strings; also repairs 4 headers
  truncated mid-word in-file). Zero entry additions,
  zero removals, zero count changes (439 = 436 + 3).
- Checker (`scripts/ci/skipcheck.py`): parses sections,
  enforces per-section entry counts (misfiling fails),
  enforces token-in-reason per allowed skip, new
  `REASON DRIFT` failure section with expected-vs-
  observed. Readable output preserved (reasons still
  printed; drift shows both sides).
- Regression: `TestSkipcheckReasonDrift` (absurd reason
  fails), `TestSkipcheckReasonMatch` (exact reason
  passes + readable line), `TestSkipcheckSectionCount`.
- Proof: drill suite green; live dirty-tree run shows
  436/436 reasons matching (0 drift) — tokens calibrated,
  detector armed.

## M3 — CI parity hardening (`scripts/release/ci-parity.sh`)

- Lane check now scans `run:` lines only (comments
  stripped): whitespace-tolerant task form
  (`task\s+["']?release:gates:db`) + `--db-only` runner
  flag (direct invocation). `CI_YML`/`POLICY_YML` env
  overrides added for fixtures (defaults unchanged).
- Regression: `scripts/ciparity_test.go` — clean tree
  passes; double-space, double-quote, single-quote,
  direct-runner, and flagged direct-runner fixtures
  fail with `FAIL ci-lane:`; comment-only fixtures pass.
- Proof: 3 tests / 7 legs green; live `ci-parity.sh`
  17/17 PASS exit 0. Old-vs-new predicate comparison
  recorded: old literal missed all 4 evasion classes,
  new patterns catch all 4.

## M4 — nested-lane skip accounting

- New `scripts/ci/countcheck.py`: test2json → exact
  pass/skip/pkskip pins (any drift either direction
  fails; failures fail; empty/truncated streams fail
  unless all pins are zero).
- Wired into 5 nested hermetic tasks with observed pins:
  kernel 198/52/8, t1 178/22/1, mompop 103/15/0,
  runtime 45/230/6, sdk 27/0/0. (`mcp:test` is
  root-module, already covered by root allowlist
  identities — 4 entries verified.)
- Regression: `scripts/countcheck_test.go` (exact/
  drift/failure/truncation); `TestNestedCountcheckWired`
  pins counter presence in all 5 Taskfiles;
  `TestKernelT1GateShape` updated to the new shape
  (whole-module + race + counter) — strengthening,
  not weakening (it caught this change mid-work).
- Coverage map: published as normative `AGENTS_TODO.md`
  §2.2 (every DB-capable suite in exactly one lane;
  owner-terminal legs require filed transcripts).
- Proof: all five tasks run green with exact counts;
  full `go test ./scripts/` green.

## L1 — e2e runner reference

- `cmd/studio/dev.go` comment (1 hunk, clear of the 3
  peer-owned hunks): e2e exclusion now states
  owner-terminal/manual classification with a pointer
  to the runbook instead of the nonexistent
  `dev:test-full`.
- `e2e/boundary_b/doc.go`: lane classification +
  run procedure (BOUNDARY_DSN_FILE + BOUNDARY_DIR +
  exact command) + transcript rule. No new command
  invented, per the ruling's preference.

## L2 — classifier drill gaps

- `TestSkipcheckWholePackage` (allowlisted accept,
  unclassified fail, ran-stale fail),
  `TestSkipcheckMalformedLines` (garbage tolerated
  iff terminal events prove the verdict).
- Full drill suite: 12/12 green (`go test ./scripts/
  -run 'TestSkipcheck|TestHermeticGateScript'`).

## Verification summary (all firsthand, true exit codes)

- `scripts` suite (incl. all new tests): green.
- `ci-parity.sh`: 17/17 green.
- 5 nested tasks with pins: green with exact counts.
- Full hermetic wrapper on dirty tree: exit 1 with
  exactly the known peer findings (1 FAIL + 9
  unclassified), 436/436 allowed, 0 stale, 0 drift.
- `gofmt`/`go vet`/`bash -n` clean on all touched files.
- Pre-existing PASS claims intact: no allowlist entry
  added/removed/renamed; no test weakened (one guard
  test strengthened); hermetic 12/12 + DB 1151/0/22
  evidence untouched. No contradictory evidence found.

## Files changed (implementation)

- `scripts/ci/hermetic-gate.sh` (+pipefail)
- `scripts/ci/skipcheck.py` (reason + section enforcement)
- `scripts/ci/skip-allowlist.txt` (13 comment-only headers)
- `scripts/ci/countcheck.py` (new)
- `scripts/release/ci-parity.sh` (lane check + overrides)
- `scripts/skipcheck_test.go` (+5 drills)
- `scripts/ciparity_test.go` (new)
- `scripts/countcheck_test.go` (new)
- `scripts/kernel_gate_test.go` (shape pin update + wiring pin)
- `Taskfile.{kernel,t1,mompop,runtime,sdk}.yml` (counter wiring)
- `cmd/studio/dev.go` (1 comment hunk; peer hunks untouched)
- `e2e/boundary_b/doc.go` (lane classification + runbook)
- `AGENTS_TODO.md` (§2.2 coverage map)
- This log + `p13-remediation-hermetic.log` (evidence)
