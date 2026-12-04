# Prompt76 todo — live checklist

Target: `main` @ `2b5ce5f` (72 worktree entries at migration). Single live
tracker per `plans/prompt76/todo_plan.md`. A box checks only when its
evidence pointer exists on disk.

## Docs & design (TB0/TB1/TB2/TB5). Verdict: COMPLETE

- [x] [agent] TB0 baseline lock + evidence bundle —
  `plans/evidence/tech-boundary/baseline-v1.log`
- [x] [agent] TB1 normative policy v1 (Owner-approved) —
  `docs/architecture/technology-boundary-policy-v1.md`
- [x] [agent] TB2 ADR-001 Studio adaptation, ratified —
  `docs/adr/0003-dbos-adoption-studio.md` (18/18 substitution coverage)
- [x] [agent] TB5 composition markers under ruled D1 —
  `docs/architecture/minirun-river-composition-v1.md`

## Enforcement (TB3/TB4/TB6/TB7). Verdict: COMPLETE

- [x] [agent] TB3 dependency gate + command — `policy/`,
  `Taskfile.policy.yml`; proven by `plans/evidence/tech-boundary/tb3-v1.log`
  (`task policy:check` green + red-proof)
- [x] [agent] TB4 package-boundary registry + lint — `policy/boundary.go`;
  proven by `plans/evidence/tech-boundary/tb4-v1.log` (real tree zero findings)
- [x] [agent] TB7 endpoint audit + routing + DSN lint —
  `store/pool.go` NewPoolChecked, 7 CLI call sites, prereqs doc; proven
  by `plans/evidence/tech-boundary/tb7-v1.log` (coverage table + hermetic suites green)
- [x] [agent] TB6 admission binding — `admit/substrate.go`, classbind
  split, truthful fixtures; proven by `plans/evidence/tech-boundary/tb6-v1.log` (suite ≡ baseline-7)

## Docs, CI, topology & upstream (TB8/TB9/TB10/TB11). Verdict: COMPLETE
except live legs (BLOCKED on owner env)

- [x] [agent] TB9 doc remediation — `plans/app_category_guidelines-v2.md`,
  canonical pointer, AGENTS §6.4; proven by `plans/evidence/tech-boundary/tb9-v1.log`
- [x] [agent] TB10 CI gates — `.github/workflows/policy.yml`, C7 fix;
  proven by `plans/evidence/tech-boundary/tb10-v1.log` (job simulated green)
- [x] [agent] TB8 topology migration — `Taskfile.kernel.yml` Neon
  targets, Docker retired; proven by `plans/evidence/tech-boundary/tb8-v1.log`
- [ ] [owner] TB8 live legs green — runbook in `plans/evidence/tech-boundary/tb8-v1.log`
  (provision Neon PG16+PG18 branches first).
  Command: `task kernel:db:check && task kernel:test:db`
- [x] [agent] TB11 upstream request filed —
  https://github.com/PithomLabs/miniapp/issues/1 ; proven by
  `plans/evidence/tech-boundary/tb11-v1.log` + precedence test green, no fork
- [ ] [agent] TB11 react to maintainer response (on arrival)

## Review & fix. Verdict: COMPLETE

- [x] [agent] Fresh-reviewer review received (NEEDS-REWORK) + fix pass
  (C1/C2/I1–I3/I5–I8/M4/M5, TDD-verified) — proven by
  `plans/evidence/tech-boundary/review-fixes-v1.log`; suite re-converged
- [x] [agent] Adversarial-review remediation (2 MAJOR + 11 MINOR, owner-amended:
  durable fence gen F1, sweep matrix F2, EffectKey compat) — proven by
  `plans/evidence/tech-boundary/review-fixes-v1.log` incl. Neon live section
  (durable ok 368.6s + river ok 370.0s, 33 PASS, 0 FAIL; PG16 NOT RUN);
  evidence branch deleted, DSN destroyed

## Closeout

- [ ] [owner] Commit decision: review + commit the worktree.
  Command: `git log --oneline -1` shows the new commit
- [ ] [owner] Required-status enablement: branch protection → require
  `policy / check` (dashboard step; noted in `plans/evidence/tech-boundary/tb10-v1.log`)
- [ ] [owner] 7 pre-existing admit reds — fix or accept. Cause: fixture
  modules lack go.sum so transitive verification fails (verified red at
  pristine HEAD; see `plans/evidence/tech-boundary/tb6-v1.log`). Fix sketch
  (not attempted): complete go.mod/go.sum pairs per fixture + matching
  allow_modules updates; naive `go mod tidy` pollutes requires (proven).
- [x] [agent] Deferred minors polish (M1–M3/M6–M11/I4-docstring) —
  proven by `plans/evidence/tech-boundary/polish-v1.log` (gofmt/build/
  policy-gate/admit-convergence re-verified)
- [ ] [owner] DB-backed suite re-runs with Neon env (gateway/server/store/
  migratedb live legs never ran in agent sessions: no TEST_DATABASE_URL).
  Commands: export TEST_DATABASE_URL + NEON_* per
  `docs/architecture/neon-branch-prerequisites-v1.md`, then
  `go test ./cmd/studio/ ./server/ ./store/ ./migratedb/ -count=1`
- [ ] [owner/optional] Scratch-branch CI dry-run for policy.yml (agent
  has no push auth; job simulated green in `plans/evidence/tech-boundary/tb10-v1.log`).
  Commands (after the commit item): `git checkout -b ci/policy-dryrun &&
  git push -u origin ci/policy-dryrun`, watch the policy job, delete it
- [x] [RT-track] `river/` adapter delivery (unblocks B-River pending) —
  recorded in `docs/architecture/minirun-river-composition-v1.md` §4;
  live-proven by `plans/evidence/tech-boundary/rt5-live-v1.log` (4/4 Neon green)
- [x] [WU-RTD] PG-native Class D runtime (unblocks D pending) —
  recorded in `docs/architecture/minirun-river-composition-v1.md` §4;
  live-proven by `plans/evidence/tech-boundary/rtd5-live-v1.log` (10/10 Neon green)
- [ ] [T2-track] ADR-007 Fly-native CI (owns CI service replacement) —
  recorded in `plans/evidence/tech-boundary/tb8-v1.log`

## Activity log (append-only, one line each)

- 2026-12-03: prompt76 planned (inline plan, `go` received).
- 2026-12-03: v1 implementation plan written (695 lines, 12 TB units).
- 2026-12-03: v2 written with Owner D1/D2/D3 rulings; v1 preserved.
- 2026-12-03: GO implementation; TB0–TB2+TB5 done; stopped at approval gate.
- 2026-12-03: approvals recorded (`go`); TB3–TB11 executed with evidence.
- 2026-12-03: fresh-reviewer NEEDS-REWORK received; fix pass done, green.
- 2026-12-03: tracker migrated here from
  `plans/tech-boundary_progress.md` (retired); this file is live.
- 2026-12-03: minors polish done (M1–M3/M6–M11/I4-docstring, green);
  upstream #1 still OPEN with zero comments; no river/ yet.
- 2026-12-03: owner todos added per zero-CLI rule (DB suite re-runs,
  optional CI dry-run); reds item enriched with diagnosis.
- 2026-12-04: decision1.md received (RT GO + WU-RTD GO userland-first);
  decision1-plan-v1.md written; executing, RT first.
- 2026-12-04: RT1 done — river×3 pinned v0.51.2, pgx-compat proven, gate green.
- 2026-12-04: RT2 done — river/ adapter (fencing/enqueue/runner/migrate),
  13 hermetic tests; root→kernel edge + replace-allowlist (R24).
- 2026-12-04: RT3 done — 15 hermetic conformance tests (isolation, fencing,
  passthrough); live paths deferred to RT5 with runbook.
- 2026-12-04: RT4 done — B/C+river pending flipped to marker checks;
  suite re-converged exactly-baseline-7 (D pending retained for RTD4).
- 2026-12-04: RT5 written (4 live tests, skip-verified) — BLOCKED on Neon
  env; runbook in rt5-v1.log. RT track code-complete pending live proof.
- 2026-12-04: RTD1 done — durable-runtime-design-v1.md (userland, 9 INCLUDE
  / 6 DEFER / 2 NEVER covered, self-reviewed vs mandate).
- 2026-12-04: RTD2 done — durable/ runtime + memory/pg stores + v1
  migrations + river glue (11 runtime / 10 conformance / 9 glue tests,
  -race clean; 2 live SKIP); M13 durable pinned; admit ≡ baseline-7;
  proven by `plans/evidence/tech-boundary/rtd2-v1.log`.
- 2026-12-04: RTD3 done — 13 recovery/fencing/reconcile proofs
  (-race clean) + R25 evidence split + CAS stand-down fixes; mandate
  §4 hermetic legs covered; proven by
  `plans/evidence/tech-boundary/rtd3-v1.log`.
- 2026-12-04: RTD4 done — D+pgnative pending → marker checks (manifest
  + code legs, dual extended); withoutPending deleted; 4 fixtures + 9
  tests new; 12 victims triaged (de-substrate/de-class, sources
  pristine); framework divergence pinned (owner follow-up); admit ≡
  baseline-7; proven by `plans/evidence/tech-boundary/rtd4-v1.log`.
- 2026-12-04: RTD5 written (9 durable + 1 river live tests,
  skip-verified) — BLOCKED on Neon env; runbook in rtd5-v1.log. KNOWN
  DEFECT found pre-live: signal lost on crash between consume and
  checkpoint (µs window, sender-retry mitigated, RED-pinned, RTD6
  opener with fix sketch in `plans/evidence/tech-boundary/rtd5-v1.log`).
- 2026-12-04: decision1 closeout — build/policy/admit(≡baseline-7)
  green; kernel+w1pilot untouched; no Docker/DSN strings; parent
  [RT-track]/[WU-RTD] boxes stay open until live proof lands.
- 2026-12-04: RTD6 done — signal crash-window fixed (consumed-step
  recovery: pointer-scoped redelivery, migration v2, 4 new proofs,
  -race clean; SKIP pin retired); proven by
  `plans/evidence/tech-boundary/rtd6-v1.log`.
- 2026-12-04: RTD5/RT5 LIVE GREEN on Neon PG 18 (ephemeral branch,
  deleted after) — durable 9/9 (incl. pg conformance + UNKNOWN),
  river 5/5 (RT5 4/4 + D1 e2e); 3 live-found issues fixed (pg CAS
  terminal guard, µs timer parity, e2e poll budget) with hermetic
  RED→GREEN each; `task live:decision1` added; parent [RT-track] +
  [WU-RTD] boxes CHECKED with live evidence.
- 2026-12-04: MVP closeout — §3 matrix verified (D1/R25/isolation/
  fencing/fail-closed, w1pilot untouched, no fork); build/policy/
  admit(≡baseline-7) green; zero residue (branch deleted, DSN
  destroyed). No blockers remain on the RT/RTD scope.
- 2026-12-04: adversarial-review remediation (prompt.md 2 MAJOR +
  11 MINOR, owner-amended) implemented: F1 durable fence generation
  (idempotent install as linearization point), F2 sweep matrix +
  MaxAttempts=50, EffectKey compat verified; hermetic gates green.
- 2026-12-04: remediation live battery GREEN on fresh Neon PG 18
  branch (durable ok + river ok, 33 PASS / 0 FAIL; PG16 NOT RUN);
  branch agent-review2-20261204-060651 deleted, DSN destroyed;
  `review-fixes-v1.log` live section appended. Review & fix COMPLETE.
