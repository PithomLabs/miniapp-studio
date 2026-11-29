# Prompt44 execution plan — GitHub Actions Failure Investigator

## Goal

Build the first useful business miniapp (M1): given a repo and failed
workflow run, Studio generates an investigator that reports what
failed, which job/step, log evidence, likely cause (as hypothesis),
and next actions — read-only, through existing architecture, with
fakes now and an owner-run live procedure after.

## Success Criteria

- OPS wizard collects repo/run/outcome in plain language; no API
  paths, classes, primitives, or SQL leak to OPS.
- Generated MiniappSpec is generic (no hardcoded repo/run), valid,
  capability-oriented, read-only scoped.
- `init → generate → validate → test → review → run → status → logs`
  passes locally via real CLI contracts.
- Investigation reports label every finding with source and
  confidence; missing/inaccessible logs reported, never invented.
- All 8 fixture cases + §6 security matrix green; P1/P2 invariants
  preserved; live mutations still refused.
- `docs/prompt44-mvp-evidence.md` per §8, incl. the exact owner-run
  live-validation procedure.

## Approach

Reuse-first: MiniappSpec, generator, wizard, validator, admission,
review/approval, testrun labels, broker receipts all exist. Three
gaps need deliberate design (rest is wiring + fixtures + tests):

- **D1 — Run inputs (the one interpreter extension).** Verified:
  `execRead` uses static `s.Operation`/`s.Path`; no run-input
  mechanism exists, so one spec cannot investigate arbitrary
  runs. Smallest safe extension: declared workflow `inputs`
  (repo, run_id) + `${input.*}` interpolation into step paths
  *before* the existing `NormalizePath` + `PathAllowed` checks.
  Injection collapses safely (traversal → normalize reject;
  off-scope → allowlist mismatch, both fail closed). Rejected:
  per-run spec generation (defeats genericity) and raw string
  interpolation without allowlisting.
- **D2 — GitHub reads via Connectors gateway.** New `ReadClient`
  implementation calling
  `https://api.sprites.dev/v1/gateway/<provider>/<connection>/<path>`
  (verified in Fly docs; deny-by-default policy). Credentials
  never enter specs/prompts/Sprites/logs — server holds only
  the Fly token via existing secrets. Minimal op set: run
  metadata, jobs list, logs download (exact GitHub paths
  verified against api.github.com docs during implementation).
  Fake-backed now; server→gateway auth shape re-verified from
  official sources before the owner live run (gateway docs
  describe Sprite-identity auth — server posture is the item
  to confirm, with owner procedure as fallback).
- **D3 — Facts vs inference in the report model.** Finding
  records carry `{source, kind: observed|inferred, confidence}`;
  templates render observed facts and hypotheses in separate
  sections; uncertainty language mandatory when evidence is
  ambiguous. Enforced by fixture assertions, not prose.
- **D4 — Capability mapping.** One business capability
  (`investigate-failed-run`) → connector-operation primitives
  only (GET/read); wizard/review stay capability-language;
  primitives unnameable in OPS (existing D9 machinery).
- **D5 — Evidence honesty.** New `read-only` (live observation)
  checks join the testrun taxonomy beside fixture; reports
  state level + provenance; fixture never presented as live.

## Steps

1. **Spec extension (D1).** Declared inputs + interpolation +
   runtime allowlist enforcement; validator rules for input
   declarations; red/green tests incl. traversal + off-scope
   injection attempts.
2. **GitHub primitives.** Connection + minimal read-only ops
   (metadata/jobs/logs) with allowlisted paths; admission
   rejects any write/effectful variant; permission scope
   documented.
3. **ReadClient + fakes.** Gateway-backed `ReadClient`
   implementation; scripted fake serving the §5 matrix
   (success, multi-job failure, rich logs, missing logs,
   malformed responses, credential-shaped logs, oversized,
   ambiguous); unknown-fixture fail-closed.
4. **Investigator workflows + report.** Spec authoring via
   generator (real CLI); log-extraction + cause-ranking
   steps; fact/inference report template; redaction of
   secret-shaped log content through existing patterns.
5. **Wizard + review.** OPS prompts for repo/run/outcome;
   review card shows read-only scope + data provenance; approval
   flow unchanged.
6. **E2E + security matrix.** Full lifecycle test; §6 cases
   (write-scope rejection, isolation, missing inputs,
   provider errors/timeouts, bounds, redaction, malicious
   logs, provenance, partial results); P1-4 refusal intact.
7. **Evidence + owner procedure.** `docs/prompt44-mvp-evidence.md`
   per §8; exact live-validation runbook (prereqs, commands,
   expected outputs, cleanup); Fly-deployment remaining steps.

## Validation Plan

- `gofmt`, `go vet ./...`, `go build ./...`, full suite green.
- New focused suites per step; golden E2E through real CLI;
  adversarial input tests (traversal, oversize, malicious
  logs, secret-bearing logs).
- Contract check: no new envelope keys except additive ones;
  P1-4 live-mutation refusal re-verified (existing tests).
- Live validation itself is owner-run, separately authorized —
  never from this session.

## Risks / Open Questions

- Server→gateway auth posture for non-Sprite callers: verify
  against official Fly sources in Step 3; if server-side calls
  are unsupported, the owner procedure runs the live read from
  an authorized Sprite instead (fallback, same evidence bar).
- Exact GitHub API paths/fields: verify against api.github.com
  docs during Step 2; no hardcoded assumptions.
- Live repo/run selection is owner-decided at validation time.
- None blocking: no clarifying questions needed.
