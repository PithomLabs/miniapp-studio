# Prompt12 closeout (v1) — 2026-12-08

Target SHA: `164d96226189b4723577d6b9073a892a6984e6d0`
(`vision-v2.2`, verified remote HEAD before acting; local
HEAD matched — no drift).
Worktree provenance: clean worktree `/tmp/p12-clean` at the
verified SHA for all verification runs below (main checkout
left dirty-but-undisturbed: peer/owner files preserved).

## Commands, exits, counts

All run in the clean checkout unless noted. Endpoint for DB
work: local Docker `postgres:18-alpine` (127.0.0.1).

| # | Command | Exit | Result |
|---|---|---|---|
| 1 | `task release:gates:hermetic` | 0 | 12/12 legs PASS (fmt vet build unit-root race-kernel race-t1 race-mompop mcp policy scripts admit deploy) |
| 2 | `task release:gates:ci-parity` | 0 | all PASS incl. hermetic-umbrella mapping + DB-lane-absent-from-CI |
| 3 | `task release:gates:db` | 0 | 1151 pass / 0 fail / 22 skip, 20 pkgs, 342s |
| 4 | `./scripts/ci/hermetic-gate.sh` (dirty main checkout, comparison) | 1 | 436 allowed + 1 failure + 6 unclassified (all peer-owned; see below) |

## Hermetic lane detail (run 1)

Transcript: `plans/evidence/v0-impl/gates-20261207T171230Z.log`
(+ per-leg `gates-20261207T171230Z/` dir), committed herewith.
unit-root leg: `skipcheck: clean (436 classified skips,
0 failures)` — every observed skip allowlisted, zero stale
entries (both-directions verification complete).

## DB lane detail (run 3)

Transcript: `plans/evidence/test-overhaul/
localgate-20261207T172644Z-p1162473/` (`go-test.jsonl` +
`proof.json`), committed herewith. Tasks executed:
`go test -json -p 1 -count 1 -timeout 30m` over the 20
dbTestPackages. The 22 skips: 11 toolchain-image-absent
(env-gated: image needs explicit local build), 11 T2/hosted
(Neon/owner-terminal bound). Zero binding skips (gate
provided Docker PG). No DB PASS is claimed from any skip;
no hermetic result is represented as a DB result.

## devseedui comparison (dirty vs clean)

- Dirty main checkout (peer's uncommitted `server/
  intake_submit*.go` + `cmd/studio/devseedui.go` present):
  hermetic wrapper exits 1 with `store
  TestNoProdDbenvImport` FAIL (dbenv imported by peer file)
  plus 6 unclassified skips (`server TestIntakeSubmit*`,
  their in-flight tests). Both findings are peer-owned;
  their files were not read-beyond-failure-lines, never
  edited. The gate behaved exactly as designed: new
  unclassified work fails loudly in real time.
- Clean checkout at the same SHA: 12/12 green (above).
- Original W4-turn failure retained as history: a mid-write
  race (seed-ui files landing during a gate run) produced a
  transient `undefined: runDevSeedUI` build failure; the
  gate exited 1 with firstError set (verified — no parser
  bug; counts/exit verified consistent).

## W4 evidence linkage — owner-accepted 2026-12-08

The six bundles were verified present on remote
`vision-v2.2`, each with `proof.json` + `go-test.jsonl`,
and each proof's counts re-tallied from its transcript
(all CONSISTENT, exit 0, local Docker endpoints):

- `localgate-20261207T154100Z-p511351` — 31/0/0
- `localgate-20261207T154121Z-p512268` — 31/0/0
- `localgate-20261207T154131Z-p513046` — 31/0/0
- `localgate-20261207T154141Z-p513812` — 31/0/0
- `localgate-20261207T154151Z-p514586` — 31/0/0
- `localgate-20261207T154252Z-p515391` — 108/0/4 (4 honest T2)

Recorded provenance (preserved, not rewritten): base
`d8dc089`, dirty worktree, shared source fingerprint
`18418d9ca0853b01`. These are historical gated runs, NOT
clean-checkout runs — never represented otherwise.
F5 canonicalization was SKIPPED under the existing owner
condition (no trigger change without new contradictory
evidence); not implemented, not claimed.

## G3B/G4 reconciliation (observed, per §4)

- Implementation complete + pushed: `8426440` (gate code),
  `164d962` (tracker) — PASS (this turn verified both
  present on remote).
- Clean-checkout hermetic verification: PASS (12/12, exit
  0, transcript above).
- Local PostgreSQL DB verification: PASS (1151/0/22, exit
  0, transcript above; skips all T2/env-honest).
- Hosted Fly-native CI verification: NOT RUN (no runner
  exists; Actions dark — see owner register).

## Outstanding owner TODOs (register in tracker)

OD-2 (Tier-2 accept/decline), OD-5 (`task od5:prove`
owner-terminal run), 000062-on-shared-Neon verification +
000064/000065 pre-application sequence, W9 audit-continuity
acceptance, W10 dependency gate (closed), hosted Fly-native
CI proof (NOT RUN; prerequisite per ADR-007/010/011: T2
controller provisioned with GitHub App + Neon project keys
+ a live §13 matrix run). Full text with reasons and
runbook/evidence refs lives in the canonical tracker
(`plans/vision/todo.md` owner items).

## Honest NOT RUN / UNPROVEN

- Hosted CI (any flavor): NOT RUN — no successful hosted
  run exists; nothing in this report implies otherwise.
- 000062-on-shared-Neon: UNVERIFIED (no binding in agent
  sessions); pre-application sequence recorded, never
  executed by the agent.
- Neon T2 legs (dry-run, rehearsal, compat, set-repair):
  NOT RUN here (skip-honest); owner-terminal only.
- W10: NOT RUN, dependency-gated, untouched.
- Policy-survives-restore: UNPROVEN (no mechanism exists).
