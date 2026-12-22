# Miniapp Studio v0.2.4 — release report

- **Release:** v0.2.4 (framework contract `v0.2.4`)
- **Release commit:** `248f3b62c15ed5d40e78e1d8ab5b73405ee03a56` (branch `release/v0.2.4`)
- **Tags (local, annotated):** `v0.2.4`, `kernel/v0.2.4`, `runtime/v0.2.4`, `sdk/v0.2.4`, `t1/v0.2.4` — all at `248f3b6`
- **Baseline:** v0.2.3 tag commit `754ed6a` (release branch head `5cd9365`, contract source `e18bd02`)
- **Worktree:** `/home/chaschel/Documents/go/worktrees/studio-v0.2.4-impl`
- **Date:** 2026-12-22
- **Status:** release candidate verified locally; **hosted acceptance NOT RUN**; publication is owner-terminal.

## 1. Mandatory gate results (all at the release commit unless noted)

| Gate | Result | Evidence |
|---|---|---|
| Baseline `task framework:check` on unmodified v0.2.3 (`754ed6a`) | PASS (exit 0) | `plans/evidence/v0-2-4/baseline/framework-check-v1.log` |
| Final `task framework:check` (`248f3b6`, clean tree) | **PASS (exit 0)** | `plans/evidence/v0-2-4/final/framework-check-final-v2.log` |
| Hermetic release umbrella `task release:gates:hermetic` (`248f3b6`) | **PASS (exit 0)** | `plans/evidence/v0-2-4/final/release-gates-hermetic-v1.log` |
| Framework manifest `go run ./cmd/frameworkgen -root . -check` | PASS (release-contract v0.2.4 matches canonical sources) | included in `framework:check` |
| Module lock `task release:modules-lock:verify -- --release v0.2.4` | PASS ("lock is current") | operator run, 2026-12-22 |
| Hermetic skip allowlist | PASS (66 classified skips, 0 failures) | `framework:check` / `release:gates:hermetic` |
| Runtime PG18 suite | PASS (11 packages, exit 0) | included in `framework:check` (`runtime:test:db`) |
| Root PG18 lane | PASS (included in `framework:check` `dev:test`) | `framework-check-final-v2.log` |

A first final-gate attempt failed only on the runtime count pins (`100/298` vs the new `116/304`); the pins were curated and re-verified before the passing v2 run (`plans/evidence/v0-2-4/final/framework-check-final-v1.log` preserves the honest failing run).

## 2. Delivered workstreams

| Workstream | Delivered | Commits |
|---|---|---|
| Phase 0 hygiene / baseline | Dead Taskfile target removed, `op:*` paths fixed, policy workflow filters, `HasGoFilesErr` (N3), stale doc references | `ef62cab` |
| W1 production activation | `execb.NewGovernedHost`, `execa.NewGoverned`, `fx.BindBrokerCredentials`; reservation reconcile/settle/release operator verbs + `op:budget-*`; authenticated actor (`RequestAs` + `AuthorityAuthenticated`); grant-expiry assessment (PH4-D3 preserved, R-24-07) | `83ad19c`, `8c6248c`, `78abf9d` |
| W2 Role 2a / Sprite | `runtime/agentchannel` Core-minted opaque turn tokens, K6 replay, ingress resolver, reference loop; GG-24-1 checkpoint/restore on the real adapter (fork fake-only) with pre-effect isolation attestation | `fc758f3`, `e437446` |
| W3 integrity | Receipts-layer hash chain + external ed25519 checkpoints; kernel untouched | `53c7fd7` |
| W4 Growth Gate | GG-24-1 proposal approved and implemented; GG-24-2 draft; channel deferred; watch/memory rejected; approval-card documented | `e437446`, plan docs |
| W5 Oz integration | Studio–Oz dependency matrix; Oz untouched and on v0.2.3 | plan docs |
| W6 release | v0.2.4 manifest, modules.lock, release notes, tags | `7fb0460`, `47b363b`, `248f3b6` |
| Adversarial review | Two review rounds, 14+ findings, all remediated and re-verified | `cdc1cad`, `8f642b6` |

## 3. Owner decisions applied

OD-24-01 scope W1–W6 · OD-24-02 receipts chain + external checkpoints (no kernel change) · OD-24-03 PH4-D3 preserved (no bypass proven) · OD-24-04 RG-1 deferred · OD-24-05 GG-24-1 approved, GG-24-2 draft · OD-24-06 no channel/watch/memory/approval-card primitives · OD-24-07 hosted acceptance owner-terminal · OD-24-08 Oz on v0.2.3 until release · OD-24-09 KEK custody owner operation · OD-24-10 tagging authorized on green gates.

## 4. NOT RUN / owner-terminal

- **Hosted Fly/Neon acceptance** (V24-H01…H06): NOT RUN. Never claimed. Requires owner-terminal credentials and genuine infrastructure.
- **Broker KEK custody** in a deployed environment: owner operation.
- **Publication** of the five tags: owner action (no push authority from an agent session).
- **Oz pin bump** to v0.2.4: after publication, in the Oz repository (out of scope here).

## 5. Residuals carried (honest)

- Deployed-host adoption of the governed constructors; no in-repo production host exists by design.
- RG-1 package-level role admission deferred.
- Kernel K4 audit remains unchained; the receipts chain covers post-migration receipts and a checkpoint anchors only to its seq.
- Effect-grant projection expiry is host-owned (R-24-07).
- Reservation settlement is aggregate-effect based; the no-send proof is attempt-authorization based.
- GG-24-1 isolation attestation is exercised by the deterministic fake only; no real Sprite provider implements `IsolationVerifier` yet.
- Role 2a hosted Sprite proof is owner-terminal.
- Failed-attestation pins are process-local across a restart.
- The `miniapp` version skew in Oz is an Oz-side owner decision.

## 6. AR remediation (post-tag)

The independent adversarial release review (`plans/v0.2.4/adversarial-release-review.md`)
approved the tagged artifact with non-blocking findings AR-01…AR-14. Two remediation rounds followed
(`plans/v0.2.4/ar-remediation.md`), each verified on the Docker PG18 lanes and followed by an
independent re-review. The second re-review required a third round of fixes (correlation identity,
fork one-shot/tenant, isolation-contract narrowing, budget-authority ordering, stale schema golden,
owner-terminal enforcement), all applied.

Post-remediation verification (final state):

| Gate | Result | Evidence |
|---|---|---|
| `task framework:check` | **PASS (exit 0)** | `plans/evidence/v0-2-4/final/framework-check-ar-v6.log` (sha `55d3212`, clean tree) |
| `modules-lock:verify -- --release v0.2.4` | PASS ("lock is current") | regenerated after the AR changes |
| Runtime hermetic pins | 118 pass / 307 skip / 5 package skips | `Taskfile.runtime.yml` |
| Runtime DB pins | 433 pass / 0 skip / 5 package skips | `Taskfile.runtime.yml` |
| Root PG18 lane | PASS (inside the final gate) | v6 log |

Honest residuals after remediation: hosted acceptance V24-H01…H06 is NOT RUN; fork has no real
provider; isolation attestation is bounded to labels + network policy on the adapter; failed-attestation
pins are process-local; settlement is at most once per effect but the amount is operator-evidenced;
effect-grant projection expiry is host-owned; kernel K4 audit remains unchained.

## 7. Release identity and the AR remediation

The five tags remain at `248f3b6` (owner direction, 2026-12-22). The
independent adversarial release review approved that artifact with
non-blocking findings (AR-01…AR-14); the remediation commits on
`release/v0.2.4` come AFTER the tag and are therefore NOT part of the tagged
artifact. A second independent review and a full gate re-run are required
before the owner decides whether to retag v0.2.4 or issue v0.2.5.
`framework-contract/v0.2.4.json` `source_commit` is generation provenance,
not release identity.

## 7. Release identity

The five module tags are local at `248f3b6`. To publish, the owner pushes the tags (`v0.2.4`, `kernel/v0.2.4`, `runtime/v0.2.4`, `sdk/v0.2.4`, `t1/v0.2.4`) and, if desired, runs the hosted acceptance matrix before or after publication. No CLI target is provided for publication because it is owner-terminal authority.
