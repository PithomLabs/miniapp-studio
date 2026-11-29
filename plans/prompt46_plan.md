# Prompt46 Plan — Agent-Driven Factory: Preflight to Business Outcome

## 0. Objective

Prove Miniapp Studio works as an agent-driven factory by manufacturing its
first product — the GitHub Actions Failure Investigator as an **independent
miniapp outside the Studio source tree** — while implementing only the
genuinely missing **generic** platform layer: dependency discovery and
preflight. No Investigator logic enters Studio. This plan is concrete and
action-oriented; on GO, execution runs the phases below to a working result.

## 1. Researched baseline (what exists today)

**Lifecycle (all 14 verbs live, `cmd/studio/app*.go`):** `init`, `new`,
`generate`, `validate`, `test`, `review`, `approve`, `deploy-request`,
`status`, `runs`, `logs`, `stop`, `rollback`, `run-release`. Machine-readable
envelopes throughout; golden-path E2E pattern exists (`appe2e_test.go`).

**Workspace + generation:** `init --app-id --dir` scaffolds
`<dir>/<id>/intent.md` (`wizard.Scaffold`); `generate --intent-file` runs the
builder lane. Live generation requires the `opencode` binary on PATH plus
`OPENROUTER_API_KEY` materialized for the child — both owner-gated; tests use
fakes/script doubles. Default model resolves via `models.Resolve`
(`openrouter/free` unless overridden).

**Doctor (`dev doctor --surface db|llm|sprite|all`):** PASS/FAIL checks with
details, dotenv-aware, but surface-oriented (DB/LLM/Sprite) — not
application-aware. No connector surface.

**Connectors:** generic `connector.Registry` interface (ID→provider binding,
never credentials) plus Fly `ConnectorManager`: `ListConnections(provider)`,
Custom API create/test/update. `Connection` carries provider, access policy
(allowed/blocked endpoints), and account ID. **No GitHub provider integration
exists in Studio**; a GitHub connection could only exist as an owner-configured
server-side Fly connection, discoverable via live `ListConnections` (needs Fly
token). `TestCustomAPI` verifies stored credentials for Custom API only.

**Deployment:** broker with atomic approval consumption, local filesystem
backend (`deploy.NewLocalBackend`), `SpriteDouble` for rehearsal, and
unconditional `ErrLiveDisabled` on live Sprite paths (P1-4 intact).

**Gap analysis (prompt46 §2 A–D):**

| Preflight need | Status |
|---|---|
| A. Model readiness (resolvable default/selected, credential presence by consumer, conflicts) | Partial: `models.Resolve` + doctor llm checks exist; no per-request readiness verdict |
| B. Connector readiness (supported, exists, tenant-correct, ops/scopes, auth *verified*, missing items) | Missing as unified preflight; primitives exist (`ListConnections`, access policy) |
| C. Workspace readiness (writable, unique identity, manageable) | Missing (logic scattered in `init` errors) |
| D. Runtime readiness (target supported/configured, policy permits, genuinely available vs blocked) | Missing as preflight; P1-4 refusal exists as enforcement |
| Result contract (`ready`/`missing`/`misconfigured`/`insufficient_permissions`/`unverified`/`blocked` + remediation) | Missing |

## 2. Questions for the owner (execution branches on these)

**Q1 — Independent workspace location.** The agent sandbox can write only under
the Studio root and `/tmp`. A stable home outside the source tree (e.g. a
sibling directory) needs either an owner-created directory or a one-time
escalated approval. Options: (a) owner confirms a stable path and creation
method [recommended]; (b) build under `/tmp` and the owner moves it on
completion (ephemeral risk); (c) keep it under the repo temporarily
(rejected: violates independence).

**Q2 — Live model authorization for real generation.** Live `generate`
requires `OPENROUTER_API_KEY`, which the agent must never see — ruling out
agent-held dotenv/key files. Options: (a) owner runs the exact live
`generate` commands in the owner terminal at the prepared handoff point, then
hands the workspace back [recommended: real intelligence, secrets never
exposed]; (b) scripted builder double for CLI mechanics only, honestly
labeled as such (proves orchestration, not the intelligent factory).

**Q3 — Live GitHub/Fly connector check.** Verifying a GitHub connection
requires a Fly token (same never-see-secrets rule). Options: (a) owner runs
one exact read-only check command and pastes back the redacted verdict
[recommended]; (b) preflight reports connector `unverified`, and the
Investigator proceeds fixture-backed as the explicitly labeled alternative
(prompt46 §2 permits this; it is not live proof).

If Q2/Q3 resolve to (b), factory orchestration is still fully demonstrated;
live intelligence and live GitHub reads become precise remaining-work items,
not claims.

## 3. Execution phases

### P0 — Recon and resolutions (no Studio changes)

1. Record Q1/Q2/Q3 resolutions.
2. Recon (read-only, secret-safe): `opencode` on PATH? `OPENROUTER_API_KEY`
   *presence* (name only, never value)? Fly token presence? `apps/` note:
   the repo's `apps/` is a Go package — independent workspaces must use an
   explicit `--dir`, never the default.
3. Freeze the dependency-discovery input format: preflight takes
   `--intent-file` plus a small dependency declaration (provider, operations,
   scopes, target) supplied by the agent from the business intent — discovery
   stays agent-side, verification stays Studio-side (deterministic).

### P1 — Implement generic preflight (Studio-side, additive only)

Design: new `studio app preflight` verb + `preflight` package (or nearest
existing home if reuse dictates; decide at implementation from the repo's
verb/package conventions).

- **A. Model:** reuse `models.Resolve` + secrets registry (presence-only,
  never values) + doctor llm check logic; verdict per requested model.
- **B. Connector:** `ConnectorManager.ListConnections(provider)` through the
  existing interface (fake-backed in tests; live only via owner-held token);
  match connection → tenant/owner, required operations against
  `AccessPolicy` allowed/blocked endpoints, scopes sufficiency; auth state
  `verified` only on positive proof (`TestCustomAPI` success or equivalent
  positive signal — never "configured ⇒ verified").
- **C. Workspace:** parent writable, identity valid (`wizard.CheckAppID`) and
  unused, scaffold-safe.
- **D. Runtime:** target known/supported; authorization policy evaluation
  ending in `blocked` with the exact P1-4 reason for live Sprite targets;
  local/double targets `ready` for rehearsal.
- **Contract:** one JSON + human-readable row per dependency with the six
  statuses; every non-ready row carries owner explanation + structured
  agent remediation; provider names/scopes live in dependency metadata, never
  in the business-capability registry; no credential values/tokens/paths ever
  printed.
- **Tests:** preflight engine proven across at least two unrelated providers
  and business domains (e.g. GitHub/read-actions + box/read-files), all six
  statuses, remediation presence, and secret-safety (no credential echo even
  on failure paths). Existing contract tests must pass unmodified.

### P2 — Business intent → plan → init → generate (CLI-driven)

1. Business intent (prompt46 §3 verbatim) recorded in the workspace as the
   miniapp's own plan (business capability + required generic primitives).
2. `studio app preflight` against the declared dependencies; act on the
   verdict (ready → proceed; missing/unverified → the Q-resolved branch).
3. `studio app init --app-id github-actions-failure-investigator --dir
   <Q1-path>`; `studio app generate --intent-file` (live per Q2a at the
   owner handoff, else Q2b labeled double).
4. `studio app validate`; fix diagnostics in the miniapp workspace; repeat.

### P3 — Develop and fix in the independent workspace

Agent-owned loop, Studio-governed: validate → diagnose → fix → test → repeat
until the miniapp's acceptance criteria pass. Miniapp fixtures for all nine
§4 scenarios live in the miniapp workspace (the relocated
`plans/ref/prompt44-matrix/` samples may be *copied as data* into the
miniapp's own fixtures — reference use, not a Studio dependency). Read-only
operations only; facts vs inferences separated; confidence assigned; no
fabricated evidence. If a generic primitive is genuinely missing: add it to
Studio only with two unrelated use cases and independent tests; otherwise the
need belongs to the miniapp.

### P4 — Dry-run, review, approval, rehearsal

`test` → dry-run evidence (labeled fixture vs live-observed) → `review` →
`approve` → `deploy-request` → local-backend + SpriteDouble rehearsal →
`status`/`runs`/`logs`. Live Sprite paths must refuse via P1-4 (assert the
refusal; never bypass). Produce the deployment-readiness report (§5 fields:
identity, digests, runtime config, connector deps, target, authz status,
exact P1-4 block reason, remaining steps).

### P5 — Owner notification + evidence + stop

Persist the consolidated result in the miniapp workspace + terminal summary
(§6 fields; no external notifications). Write
`docs/prompt46-mvp-evidence.md` with the four final verdicts (factory,
business application, connector readiness, deployment readiness) and the
precise remaining-work list for the first real Fly Sprite deployment. Stop.

## 4. Studio-change discipline (§7)

Allowed only: generic dependency declarations, connector discovery/readiness
checks, preflight result contracts, safe dependency resolution, agent
orchestration interfaces, missing reusable primitives, remediation
instructions — each with a generic use case beyond the Investigator.
Prohibited: Investigator implementation, GitHub-specific interpreter/workflow/
OPS/report branches, hardcoded capability branches, provider credentials in
agent workspaces, parallel connector frameworks, new workflow engines, and any
general expression engine. Additive contracts only; frozen docs untouched.

## 5. Standing boundaries

No commits or pushes. No destructive DB operations or migrations. No live
model/provider/Connector/Fly calls without the applicable owner authorization;
non-mutating live checks only within existing conditional authorization and
documented safety bounds. P1-4: all live Sprite mutations refuse
unconditionally. Never request, print, or persist secrets. Owner-terminal-only
for any step requiring credentials the agent must not see.

## 6. Risks and branch plan

| Risk | Handling |
|---|---|
| Q2b/Q3b (no live model/connector) | Factory path fully demonstrated; live steps become exact-command remaining work, honestly labeled — never faked |
| Preflight finds GitHub missing | Report + stop dependent live workflow per §2; fixture-backed alternative only if explicitly chosen and labeled |
| Generation output needs heavy correction | That *is* the P3 loop; evidence records iterations, not just the final pass |
| Scope creep into Studio | §4 discipline + per-change genericness proof (two unrelated use cases) |
| Workspace-location sandbox block | Q1 resolution before P2; no work starts homeless |

## 7. Acceptance (maps to §9 + §10 deliverables)

- [ ] Generic `preflight` capability implemented, tested across unrelated
      providers/domains, contracts unchanged.
- [ ] Independent Investigator workspace exists outside the Studio tree,
      built through CLI verbs, with its own plan/spec/fixtures/report.
- [ ] Nine-scenario fixtures pass; fixture vs live evidence distinguished.
- [ ] Review/approval/local-rehearsal exercised; P1-4 refusal asserted.
- [ ] Deployment-readiness report + owner notification complete.
- [ ] `docs/prompt46-mvp-evidence.md` with four verdicts + remaining-work list.
- [ ] No Investigator logic in Studio; no live/secret/commit violations.
