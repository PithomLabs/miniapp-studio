# P13 adversarial closeout review (v1) — G3B, G4, W4 evidence, release-gate integrity

## 1. Reviewed commit and parent

- Reviewed: `b716a31a35d41079f55f6ddd5a12d2a63bb73299`
  (`docs(closeout): prompt12 verification evidence, tracker reconciliation, owner register`)
- Parent: `164d96226189b4723577d6b9073a892a6984e6d0`
- Ancestry spot: `8426440` (G3B+G4 gate code) directly under parent; HEAD == reviewed commit; `origin/vision-v2.2` == reviewed commit (verified via ls-remote; in sync, no drift).
- `b716a31` diff: 17 files, all evidence/docs/tracker
  (1 JSONL transcript + proof.json, 14 v0-impl gate logs,
  `p12-closeout-v1.md`, `todo.md`). Zero code/workflow/
  Taskfile changes — evidence generated at `164d962`
  remains valid for `b716a31` (docs-only delta).
- `8426440` diff: 25 files (346-file triage context per
  audit log) — gate code, allowlist, classifier + drills,
  CI workflow, parity script, Taskfile split, 6 W4
  bundles (proofs + transcripts), G3B/G4 log, plus 4
  narrow test-compat edits (`mcp/noinvoke_test.go`,
  `scripts/vision/sos_bootstrap_test.go`,
  `testdb/local_live_test.go`, `testdb/template_test.go`).

## 2. Scope and files inspected

Commit diffs (`b716a31`, `8426440`, ancestry to `8d07c8b`
for W4 context); `scripts/ci/hermetic-gate.sh`,
`scripts/ci/skipcheck.py`, `scripts/ci/skip-allowlist.txt`
(439 entries), `scripts/skipcheck_test.go`,
`Taskfile.release.yml`, `scripts/release/gates.sh`,
`scripts/release/gates_lib.sh`, `scripts/release/ci-parity.sh`,
`.github/workflows/ci.yml`, `cmd/studio/dev.go`
(`dbTestPackages`) + `cmd/studio/dev_test.go`
(completeness test), `testdb/testdb.go`, `dbenv/neon.go`
(pool/endpoint/policy), `AGENTS_TODO.md` §2.1,
`plans/vision/todo.md` (closeout/next-sprint),
`plans/evidence/vision/p12-closeout-v1.md`,
`g3b-g4-gate-v1.log`, `w4-followup-evidence-v1.md`;
re-tallied 9 JSONL transcripts against their proofs;
ran: full hermetic wrapper live, skipcheck adversarial
fixtures (/tmp), `ci-parity.sh`, `go test ./scripts/`,
drill suite, plus firsthand reason census (436 skips).
W4 implementation reviewed only for migration/evidence/
closeout claims (no design reopen).

## 3. Verdict: APPROVE WITH CONDITIONS

The closeout's core guarantees hold: hermetic skip
enforcement is exact in both directions on identities,
fail-closed on every realistic truncation/failure path
tested except one narrow tail window; DB/hermetic lane
separation is mechanically enforced where it counts;
all cited evidence recounts exactly with honest
provenance; owner boundaries are respected and
visibly open. No BLOCKER or HIGH findings.

Conditions (must-fix for full acceptance, all small):
M1 pipefail, M2 reason-aware matching (or documented
acceptance of reason-blindness with a drift report),
M3 parity-pattern hardening, M4 nested-DB-lane coverage
map + skip accounting (or explicit owner acceptance of
the current posture). Fast-follows: L1 e2e runner,
L2 classifier drill gaps.

## 4. Findings table

| ID | Severity | Location | Guarantee violated |
|---|---|---|---|
| M1 | MEDIUM | `scripts/ci/hermetic-gate.sh:21` | Truncated/incomplete streams must fail closed |
| M2 | MEDIUM | `scripts/ci/skipcheck.py:97-99` | Reclassified skips must be detected (exact contract) |
| M3 | MEDIUM | `scripts/release/ci-parity.sh:36` | DB lane mechanically barred from CI |
| M4 | MEDIUM | gates architecture (nested lanes) | No omitted test-bearing modules/suites |
| L1 | LOW | `cmd/studio/dev.go:805`, `e2e/` | Exclusion points at a real runner |
| L2 | LOW | `scripts/skipcheck_test.go` | Drill coverage for enforced branches |

No BLOCKER or HIGH findings. §5 therefore records method
rather than detailed blockers.

### M1 — missing `pipefail`: tail truncation passes silently

`go test -json ... | python3 skipcheck.py` discards go's
exit status (`set -u`, no `pipefail`). skipcheck detects
truncation only via stale allowlist entries, so a stream
cut AFTER the last allowlisted skip passes clean. Proven
by fixture: a stream whose `--- FAIL` terminal event was
dropped reports `skipcheck: clean (…0 failures)`, exit 0.
The live window is narrow but real: alphabetically last
allowlisted package is `w1pilot`; `wireschema` and
`wizard` (real test files, zero allowlisted skips) run
after it — SIGKILL/OOM/runner death during those two
packages yields silent green. Fix: `set -o pipefail`
(verified safe in all four exit combos: any nonzero from
either stage fails the gate). Does NOT invalidate existing
PASS claims (all cited transcripts verified complete).

### M2 — reason-blind allowlist matching

Matching is identity-only (`(pkg, test)`); reasons print
but never gate. Proven by fixture: an allowlisted test
skipping with reason `docker daemon exploded` is accepted,
exit 0. A systematic environment regression that changes
skip reasons while preserving identities (or a test that
begins skipping for a new, wrong reason) passes silently;
only human reading of 436 lines would catch it. The
allowlist header's CLASS comments document reasons the
checker cannot see. Fix options: extend entries with an
expected reason-class token and match it (preferred), or
record a reasons baseline and fail on drift. Mitigating
fact (why MEDIUM not HIGH): every one of the 436 live
reasons was audited firsthand in this review and is
binding/env/tool-gated and defensible; blast radius is
diagnostic signal + future drift, and the DB lane (where
coverage actually lives) is unaffected.

### M3 — parity DB-lane assertion is literal-substring only

`grep -q 'task release:gates:db'` is evaded by `task␣␣
release:gates:db` (shell word-splitting runs it identically),
quoting variants, env indirection, or direct invocation
`go run ./cmd/studio dev test --db-only` (no task name at
all). "Mechanically prevents" overstates a canonical-
spelling check; a bad CI edit (accidental or hostile)
could provision hosted DB work from CI undetected.
Current tree verified clean (no such invocation exists).
Fix: assert absence of the normalized tokens
(`release:gates:db` bare, `dev test --db-only`,
`db-only`) in `ci.yml` in addition to the exact string.

### M4 — nested-module DB suites run in no automated lane

`kernel:test:db`, `t1:test:db`, `mompop:test:db` appear in
neither CI job nor any `release:*` task (verified by
exhaustive grep). Root `release:gates:db` covers root
`dbTestPackages` only, by construction. Relatedly, the
G3B skip contract is root-module-only while nested
hermetic legs (`kernel:test`, `t1:test`, `mompop:test`)
silently skip their DB legs with no skip accounting —
a nested suite could rot to all-skip without any gate
noticing. Mitigating facts (why MEDIUM, and pre-existing
rather than introduced): kernel/t1 are frozen with
historical proofs; all three `:db` legs are
credential-gated (Neon/owner-terminal URLs) so CI
*cannot* run them today; nested-db CI covers
`runtime:test:db` + `mompop:host:test` (self-provisioning).
Minimum fix: publish the explicit coverage map (which
suite runs in which lane), add skip-count assertions to
nested hermetic legs (or pin expected counts), and file
owner-terminal `:db` transcripts per release.

### L1 — e2e exclusion points at a nonexistent runner

`dev.go:805` says e2e "runs under dev:test-full only" —
no such task exists (verified); `e2e/boundary_b` has one
allowlisted skip and no lane that ever runs it. The
allowlist makes the non-coverage explicit (good), but
the comment misdirects. Pre-existing. Fix: create the
task or reclassify e2e as manual/owner-run with a
runbook pointer.

### L2 — classifier drill gaps

`scripts/skipcheck_test.go` covers clean/unclassified/
stale/fail/build-fail/empty-stream but not the
whole-package branches (`allow_pkg` accept,
`unclassified_pkg`, whole-package-ran staleness) nor
malformed-line tolerance. The code paths were proven
correct by this review's fixtures; add 3–4 canned cases
so regressions fail in-suite instead of only live.

## 5. Detailed evidence for BLOCKER and HIGH

None exist — no BLOCKER or HIGH findings were raised.
Method note (so the absence is credible, not assumed):
every prompt-§6 counterexample was attempted — unexpected
skip (live dirty-tree run: detected), stale entry
(fixture + suite: detected), duplicate identity (keying
verified `(pkg,test)`; cross-package collision impossible
by construction), malformed stream (fixture: partial
tolerance proven, full truncation fails via staleness),
package-exits-clean-while-DB-skips (impossible without
allowlist match; verified live), alternate-DSN bypass
(all DSN reads traced: TEST_DATABASE_URL forced,
TEST_DBOS unread anywhere, NEON_* policy-only, STUDIO_*
CLI-only, MOM_* nested-module; pools parse only the
forced URL — verified in `dbenv/neon.go:298-303`),
omitted DB package (completeness test + direct-dial grep:
only fixtures outside the set), CI bypass of parity
(M3 — the one that succeeded), hermetic-PASS-as-acceptance
(impossible by task names, gate banner, report, and
tracker language — all verified).

## 6. Verification matrix

| Area | Check | Result |
|---|---|---|
| G3B allowlist integrity | 439 entries = 436 test + 3 bare pkg; no dups/inline comments/malformed lines | PASS |
| G3B both directions | unclassified + stale enforced (suite + fixtures) | PASS |
| G3B fail/skip confusion | fail/build-fail/pkg-fail paths drilled + fixture-verified; mirror suppression correct | PASS |
| G3B truncation | fails closed EXCEPT post-last-skip tail window (wireschema/wizard) | M1 |
| G3B reason exactness | identity-exact; reasons unenforced | M2 |
| G3B DB isolation | all test-DB paths funnel through forced URL; no bypass env; RLS/policy fail before dial; no external dials in tests (httptest/loopback only) | PASS |
| G3B reproducibility | wrapper conditions == CI verify job (URL set, no binding, pinned image, git+docker+non-root); live dirty-tree run reproduced run-4 pattern exactly (1 peer FAIL + 7 unclassified, 436 allowed, 0 stale) | PASS |
| G3B reason census | all 436 live reasons binding/env/tool-gated (409+11+10+3+1+1+1), counts match g3b log exactly | PASS |
| G4 delegation | hermetic umbrella → exact wrapper path; CI verify same | PASS |
| G4 DB set | 20 pkgs == dbTestPackages; completeness test + direct-dial grep clean | PASS (root scope) |
| G4 no-silent-skip | 22/22 skips classified T2/toolchain, zero binding skips; runner provisions or fails | PASS |
| G4 reporting | 1151/0/22 re-tallied exactly; endpoint PG18 localhost; exit 0; command recorded | PASS |
| G4 CI invocation | release job runs hermetic umbrella only; parity re-ran 17/17 green | PASS (modulo M3) |
| G4 retired name | live refs: none (comment + frozen v0.1 docs only) | PASS |
| G4 no-confusion | task names/descs, gate banner, report, tracker all separate lanes explicitly | PASS |
| G4 nested modules | kernel/t1/mompop :db legs in no lane; nested hermetic skips uncounted | M4 |
| W4 bundles | all six re-tallied exactly (5×31/0/0, 108/0/4); proofs: exit 0, PG18, Docker endpoints, head d8dc089, dirty=true, fp 18418d9c | PASS |
| W4 provenance | historical/dirty status stated in report + tracker, never as clean-checkout | PASS |
| W4 attribution | devseedui.go untracked + imports dbenv (verified); intake files untracked; run-4 pattern reproduced live | PASS (direct); transient-race sub-claim plausible, unwitnessed |
| Tracker accuracy | statuses/evidence-pointers/owner-gates verified; W10 + owner TODOs open with runbooks; no inferred approvals | PASS |
| Owner boundaries | OD-2/OD-5/000062/W9/W10/CI all [ ] with runbooks; AGENTS rules + task gating (owner-terminal) intact | PASS |

## 7. Claims remaining unverified or owner-gated

- Owner acceptance of W4/W4-followup linkage (2026-12-08,
  recorded in tracker): accepted on record; owner
  utterances live outside the repo and cannot be
  independently confirmed from artifacts. The review
  treats them as asserted, not proven.
- Transient mid-write race during the W4-turn gate run:
  consistent with gate mechanics (build failure → fail
  events → exit 1, proven by fixture) but no transcript
  was filed; plausible, unwitnessed.
- Hosted CI (any flavor): NOT RUN. 000062-on-shared-Neon:
  UNVERIFIED. Neon T2 legs: NOT RUN. W10: NOT RUN +
  dependency-gated. Policy-survives-restore: UNPROVEN.
  OD-2/OD-5 decisions: open. All correctly recorded as
  such; none block this verdict but all block release.
- PG 19.0 service-image version string in g3b log:
  uncorroborated (no pull performed); immaterial — no
  connection is attempted in the hermetic lane under
  any image version.

## 8. Minimum remediation plan, ordered

1. M1: add `set -o pipefail` to `hermetic-gate.sh`
   (one line); optionally assert stream package
   completeness. Re-run wrapper once.
2. M2: extend allowlist entries with a reason-class
   token and enforce it in `skipcheck.py` (or record
   a reasons baseline + drift check); keep human-
   readable report output.
3. M3: extend `ci-parity.sh` with normalized-token
   assertions (`release:gates:db` bare, `dev test
   --db-only`, `db-only`) against `ci.yml`.
4. M4: publish the lane-coverage map (root DB lane,
   nested hermetic legs, owner-terminal :db legs);
   add skip-count assertions to nested hermetic legs;
   file owner-terminal `:db` transcripts per release
   (or record explicit acceptance of the gap).
5. L2: add whole-package + malformed-stream cases to
   `scripts/skipcheck_test.go`.
6. L1: create `dev:test-full` or reclassify e2e with
   a runbook pointer; fix the stale comment.
7. Re-run: hermetic wrapper + `ci-parity.sh` +
   affected suites; no new evidence bundles required
   beyond transcripts of the changed gates.

No redesign, no new infrastructure, no further review
cycles proposed: the conditions above close every
finding, and the core closeout (exact identity-matched
skips both directions, lane separation, verified
evidence with honest provenance, open owner gates)
stands as proven.
