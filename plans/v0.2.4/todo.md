# Todo Tracker — Miniapp Studio v0.2.4

- **Baseline:** `v0.2.3` tag commit `754ed6a` (release branch head `5cd9365`)
- **Worktree:** `/home/chaschel/Documents/go/worktrees/studio-v0.2.4-impl`
- **Branch:** `release/v0.2.4`
- **Plan:** `plans/v0.2.4/report.md` (owner-approved; OD-24-01..10 dispositioned)
- **Evidence:** `plans/evidence/v0-2-4/<work-unit>/`

## Phase 0 — Baseline and governance
Verdict: PASS (baseline gate exit 0; hygiene gates green)
- [x] [agent] Re-verify baseline gate `task framework:check` on the unmodified v0.2.3 tree (evidence `plans/evidence/v0-2-4/baseline/framework-check-v1.log`, exit 0, sha `754ed6a`)
- [x] [agent] Fix hygiene defects (Taskfile.t1 neon script, Taskfile.op paths, policy.yml filters, AGENTS_FRAMEWORK t1:check, docs/v0.1/gates, admit.HasGoFiles N3, Docker-vs-Neon wording) — gates: admit N3 test PASS, `policy:check` PASS, `dev:test:scripts` PASS, `op:build` PASS, `dev:check` PASS
  - Note: the README/AGENTS/dev-contract wording describes different lanes (root disposable Docker PG18 vs kernel/hosted Neon binding); no governing-doc edit was made. Recorded as a documentation clarification, not a contradiction to fix silently.
- [ ] [agent] Record owner decision register OD-24-01..10 in the tracker
- [ ] [agent] Submit GG-24-1 Growth Gate proposal; draft GG-24-2

## Phase 1 — Production activation
Verdict: IN PROGRESS (cards P1-01..P1-08 committed; final release gate pending)
- [x] [agent] P1-01 fx.Budgets host binding + exhaustion-before-send proof (execb.NewGovernedHost; commit 83ad19c)
- [ ] [agent] P1-02 Reservation reconcile/settle/release operator verbs + Taskfile
- [x] [agent] P1-03 Class A approval host activation + admission rule (execa.NewGoverned; commit 83ad19c)
- [x] [agent] P1-04 Broker minter wiring through fx credential path (fx.BindBrokerCredentials; commit 83ad19c)
- [x] [agent] P1-05 Authenticated actor authority kind (RequestAs + AuthorityAuthenticated; commit 8c6248c; PG18 grants lane 22/0/0)
- [x] [agent] P1-06 Grant-expiry discriminating test (PH4-D3 preserved unless bypass proven) — no automatic bypass found; PH4-D3 preserved; residual R-24-07 recorded (`plans/v0.2.4/grant-expiry-assessment.md`; PG18 grants lane 22 pass/0 fail/0 skip)
- [x] [agent] P1-07 Conformance suite + task lanes + pinned counts
- [x] [agent] P1-08 Receipts-layer hash chain + external signed checkpoints (OD-24-02; kernel untouched; PG18 receipts lane 35/0/0; hermetic gate clean; op:receipts-* lanes) (8 new Taskfile lanes: dev:sprite:lifecycle, budget:activation, classa:approval, broker:integration, attribution:check, grant:revalidate, agentchannel:test, role2a:loop; export golden updated; runtime DB suite green)

## Phase 2 — Role 2a and Sprite lifecycle
Verdict: IN PROGRESS (P2-01/02/03/04 committed; adversarial review returned NEEDS-REWORK - 14 findings remediated in tree, PG18 re-verification running; hosted package pending)
- [x] [agent] P2-01 Authenticated Sprite-to-Core turn transport contract (`runtime/agentchannel`: opaque Core-minted turn token, HMAC keyring, audience/expiry; no signing key in the Sprite)
- [x] [agent] P2-02 Core verifier + grants mapping (`Verifier.Resolver` feeds `runtime/ingress`; K6 replay claim; grants/fx remain the authorization authority)
- [x] [agent] P2-03 Reference Role 2a agent loop (hermetic 3-turn loop `TestResolverIgnoresBodyAndLoop`; hosted Sprite proof remains owner-terminal)
- [x] [agent] P2-04 GG-24-1 checkpoint/restore/fork + isolation verification (commit e437446; 9 tests; proposal plans/v0.2.4/gg-24-1-sprite-lifecycle.md)
- [ ] [agent] P2-05 Adversarial + concurrency rows
- [ ] [agent] P2-06 Hosted proof package (owner-terminal)

## Phase 3 — Growth Gate candidates
Verdict: NOT STARTED
- [ ] [agent] P3-01 Scope spike (GG-24-2 draft only)
- [x] [agent] P3-02 Channel contract design note (`plans/v0.2.4/role2a-transport.md`; GG-24-3 stays draft)
- [x] [agent] P3-03 Watch/memory/approval-card disposition record (`plans/v0.2.4/extraction-dispositions.md`: watch/memory REJECTED, approval-card documented, channel deferred, scope draft)
- [x] [agent] P3-04 Growth Gate proposals complete (GG-24-1 approved + implemented; GG-24-2 draft; `policy:check` passed)

## Phase 4 — Oz integration and release
Verdict: PASS for local release (framework:check + hermetic umbrella green at 248f3b6; tags local); hosted acceptance NOT RUN (owner-terminal)
- [x] [agent] P4-01 Finalize Oz dependency matrix, no Oz modifications (`plans/v0.2.4/oz-dependency-matrix.md`)
- [x] [agent] P4-02 Contract-first integration check (v0.2.4 contract manifest generated+verified; Oz diff executes after release, Oz untouched)
- [x] [agent] P4-03 Release-candidate gates green (`framework:check` exit 0 and `release:gates:hermetic` exit 0 at 248f3b6, clean tree)
- [ ] [owner] P4-04 Hosted acceptance (owner-terminal; **NOT RUN**)
- [x] [agent] P4-05 v0.2.4 release: manifest 7fb0460, modules.lock 47b363b, five tags at 248f3b6 (local)
- [x] [agent] P4-06 Oz pin-bump plan (documented in plans/v0.2.4/oz-dependency-matrix.md; Oz untouched)

## Owner decisions (binding)
- OD-24-01 approve scope W1-W6
- OD-24-02 receipts-layer chain + external signed checkpoints; no kernel change
- OD-24-03 preserve PH4-D3 unless executable bypass evidence
- OD-24-04 RG-1 deferred
- OD-24-05 GG-24-1 approved; GG-24-2 draft only
- OD-24-06 channel/watch/memory/approval-card not approved
- OD-24-07 hosted acceptance via documented Taskfile on genuine infrastructure only
- OD-24-08 Oz stays on v0.2.3 until release
- OD-24-09 broker KEK custody owner operation
- OD-24-10 final tagging/publication authorized once all mandatory gates pass

## Activity log
- 2026-12-22: worktree `studio-v0.2.4-impl` created from `v0.2.3` (`754ed6a`); branch `release/v0.2.4`; tracker created.
- 2026-12-22: baseline PASS; hygiene ef62cab; governed constructors 83ad19c; GG-24-1 e437446; P1-05 8c6248c; P1-02 78abf9d; Role 2a transport fc758f3; lanes 29d7647; receipts chain 53c7fd7; adversarial review launched.
- 2026-12-22: adversarial review 1 (ef62cab..53c7fd7) = NEEDS-REWORK, 14 findings; all fixed in tree (plans/v0.2.4/adv-review-remediation.md); runtime PG18 re-run v4 in progress.
- 2026-12-22: focused re-review verdict NEEDS-REWORK; round-2 fixes applied (F-01 RLS, F-02 ordering, F-03 pin lifetime, F-04 remaining constructors, F-05 lane, F-07 audits, F-08 root preconditions); hermetic gate clean; runtime PG18 v5 running; final clean-HEAD evidence pending (F-11).
- 2026-12-22: FINAL - framework:check exit 0 and release:gates:hermetic exit 0 at 248f3b6 (clean); modules.lock verified; tags v0.2.4 + four module tags created locally; hosted acceptance NOT RUN; publication owner-terminal. See plans/v0.2.4/release-report.md.

## AR remediation (adversarial release review, 2026-12-22)
Verdict: IN PROGRESS
- [x] [agent] AR-01 reservation correlation / double settle / no-op audit (SettleResult/ReleaseResult, attempt correlation, distinct audits; PG18 pending)
- [x] [agent] AR-04 tenant-bound one-shot Sprite lifecycle authorization (AuthDecision.Tenant required, one-shot refs for checkpoint/restore/fork, NewGovernedLifecycle refuses the shape authorizer)
- [x] [agent] AR-05 real provider checkpoint forwarding + isolation verifier (adapter forwards checkpoint/restore; VerifyIsolation attests labels+network policy only; fork narrowed to fake-only)
- [x] [agent] AR-02 non-vacuous targeted lanes (countcheck guards on all lanes; 7 hermetic lanes verified)
- [x] [agent] AR-03 pinned runtime DB lane (measured 430 pass / 0 skip / 5 package skips; silent skip now fails)
- [x] [agent] AR-06 RLS no-send test with application roles (structural AST regression: noSendProof must read inside InTenantTx, never the bare pool)
- [x] [agent] AR-07 signed checkpoint verification (VerifySignedChainCheckpoint; old API deprecated)
- [x] [agent] AR-08 credential binding merge semantics (per-ID merge; test)
- [x] [agent] AR-09 exclusive budget authority (both armed refuses before send; test)
- [x] [agent] AR-10 reservation recovery generation (released hold may be re-held after proven no-send; settled still refuses; PG18 test)
- [x] [agent] AR-11 gate SKIP handling + runtime DB in release:gates:db (125 fails the umbrella; gates:db composes runtime:test:db)
- [x] [agent] AR-12 per-function admission ratchets (+ Class A / broker) (per-function AND rules, execa approval and broker custody ratchets, reasoned exemptions)
- [x] [agent] AR-13 concurrency tests + tracker reconciliation (cap-race reserve, concurrent settlement, concurrent approval consume)
- [x] [agent] AR-14 release provenance + real owner-terminal hosted task (`live:v024:acceptance` + script; provenance documented; plan/review committed)
- [x] [agent] Second independent adversarial review: NEEDS-REWORK on the first remediation; round-3 fixes applied:
  AR-01 correlation by resolved effect identity + at-most-one settlement per effect; AR-04 fork one-shot/tenant and failure consume + production authorizer ratchet; AR-05 isolation contract narrowed + fail-closed test; AR-09 exclusivity before any charge; AR-13 pgutil schema golden re-pinned to broker v4 (keep-drill failure was environmental: stale kept containers; after force-prune `./cmd/studio/...` = 206/0/0); AR-14 TTY+confirmation enforced and leg labels fixed.
- [ ] [agent] Final full gate re-run after round-3 fixes + updated release report
- 2026-12-23: AR round-3 corrections: re-settle of the same hold remains an idempotent no-op (self-settled short-circuit); duplicate-hold invariant tested on one confirmed effect; concurrent approval test now asserts runtime convergence + single handler/consume; pgutil golden re-pinned; keep-drill failure proven environmental (stale kept containers) and the lane re-ran 206/0/0. Runtime DB re-verification running.
