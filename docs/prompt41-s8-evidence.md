# S8 evidence — golden-path E2E + final POC report

## Built

- `deploy/run.go`: `RunRelease` (identity-proofed execution of a
  deployed release: release.json vs spec bytes vs admission, then
  fixture-backed interpretation), `ListRuns`/`ReadRun` (prefix
  match, ambiguity refused). Tamper, unknown-release/fixture/
  workflow, and empty-runs cases tested on double + real FS.
- CLI: `run-release` (envelope with `run_id`, additive S1-safe
  key), `status` (lifecycle derivation: spec/test/approvals/
  release/service/runs/last-op; sprite degrades to receipts +
  `--live` note), `runs`, `logs`, `generate` (init-first,
  refuses overwrite). All 14 verbs live; stub machinery retired.
- `TestGoldenPathE2E`: init → generate → validate → test →
  review → approve → deploy → run → status → logs → stop →
  second release → rollback, asserting every envelope, the
  release identity at each step, and the receipt trail.

## Success criteria — mapping

- Full lifecycle via `studio app` with stable machine contract:
  DONE (14 verbs, frozen envelope + additive keys, E2E green).
- §7 pain points mapped: see matrix below; 22 built, 2 substrate,
  3 residual.
- Hearth adopted/not-inherited: DONE (S7 evidence; app auth +
  Neon authority preserved, no creds to agent/sprite).
- A–D execution semantics + independent axes: DONE (S2, enforced
  with negative tests).
- Owner approval genuine + digest-bound + invalidating: DONE
  (S5 ceremony + S7 consumption; same-UID residual documented).
- Zero credential exposure + boundaries: DONE (0600 files, TTY
  gates, no live calls in POC; live sprite/connector owner-gated).

## §7 matrix — final

Built: kind-of-agent, describe-task, one-or-many (single app),
auto-classify, behavior preview (S4); safe permissions, approval
timing/scope-memory, change-mind, more-powerful, data location
(S5 card); no-real-data testing, meaningful-test labels (S6);
connect guidance via broker CLI (existing) + one-step deploy,
plain-terms copy, stop, undo/rollback (S7); running status,
failure explanation with step cause, repeat-assurance via
idempotency + receipts, crash recovery via DBOS substrate (S8).
Substrate-complete/UX-partial: repeat-action, crash recovery.
Residual (post-POC): spend estimates, CLI integration catalog
(console covers), multi-app composition (P1), full A–D routes
(P1), machine target, live connector reads in CLI (server owns).

## Deliberate POC limits (not gaps)

- Execution is fixture-backed; live connector reads stay
  server-owned (residual, labeled in every report).
- Bundle ships declarations (spec + intent), not arbitrary Go
  (Phase-D pipeline separate, per review direction).
- Live sprite + live connector + live OpenCode: implemented
  against, never executed — owner runbook items with exact
  gates (TTY, token file, per-operation GO).
- Same-UID forgery residual documented (Tracker F-01 class);
  no new auth project per review direction.

## Gates (this session)

- `gofmt`/`go vet ./...` clean; `go build ./...` green.
- All 11 suites PASS (incl. E2E + 14-verb inventory).
- Binary rebuilt at repo root (`miniapp-studio`, gitignored).
