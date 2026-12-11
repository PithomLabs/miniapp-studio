# G1 Exit Adversarial Review — Miniapp Studio v0.2.0

## A. Review identity

- Repository/worktree: `/home/chaschel/Documents/go/worktrees/studio-v02-impl` (origin `https://github.com/PithomLabs/miniapp-studio`)
- Branch: `vision/v02-impl`
- HEAD: `690044f21a72caae6c2e185dc35cb201d2d5aa3e` (re-verified independently by all 8 reviewers; no HEAD movement during review)
- Working-tree status: 1 modified (`localgate-latest.txt`) + 17 untracked `localgate-*` dirs — all pre-existing Dec-10 test-output churn, no code dirty; reviewers left zero new artifacts
- Tracker: canonical `/home/chaschel/Documents/go/miniapp-studio/plans/miniapp-studio-v0.2.0/todo.md` (absent from worktree by design; worktree copy does not exist)
- Reviewed range: G0 base through HEAD; card commits `4eacfa1`, `41714c7`, `d50bf03`, `ad5fe69` (+`0582a07`), `14ee8a9`, `b5b6810`, `d07c291`, `edcb8b3`, `5550494`, `690044f` (=HEAD), `5e71cc5`, plus `5b81323`, `25682d7` (G0)
- Method: 8 independent reviewers (34–84 tool calls each, full bodies inspected, focused suites re-run green at HEAD) + synthesis; governing docs read first (prompt7, V3 793 lines, capability.md 688 lines, ADR-0017, AGENTS.md, Kernel README)

## B. Executive verdict

**PASS WITH REMEDIATIONS** — no structural blockers; G2-01 may proceed.

G1 substantively delivers its exit statement: the dispatch-certainty machine holds safe (Unknown/Dispatching hold, Dispatched replays, no blind redispatch); River is the sole queue behind a sole constructor with pinned inserts; fencing is DB-time single-winner with stale refusal; budgets pause pre-send; exports are frozen including the full Capability contract; API v3 generation lockstep is real with per-operation routing intact; and the Capability descriptor is a genuine fail-closed contract, not documentation. Ten bounded remediations (F1–F10) were found across G1-01/02/03/05/10; every one is a contained defect or evidence gap with a small fix, every reviewer flags blocks-G2 no, and none matches any §9 blocker example. The required discipline is sequencing, not redesign: repair F1–F10 before declaring G1 closed, and land F1/F2/F5/F10 before any new dispatch, identity, or bind callers appear.

## C. G1 card assessment

| Card | Commit/evidence | Code inspected | Tests/evidence verified | Verdict | Finding/reference |
|---|---|---|---|---|---|
| G1-01 | `4eacfa1` | dispatch machine + gates | battery + hold/replay/concurrency green | REMEDIATION | F1, F2 |
| G1-02 | `41714c7` | seam + 5 anchors + tenant | 3 seam tests + fx green | REMEDIATION | F3, F4 |
| G1-03 | `d50bf03` | ids, sdk sites, admit rule, flow | goldens + admit + flow green | REMEDIATION | F5 |
| G1-04 | `ad5fe69` | fences, pgstore, broker, fx budgets | all DB legs green at HEAD | PASS | observations |
| G1-05 | `14ee8a9` | 5 freezes, allowlists, M13, seals | freeze/guard suites green | REMEDIATION | F6–F9 |
| G1-06 | `b5b6810` | supervisor + EX-04 | 7-test battery + suite green | PASS | 1 observation |
| G1-07 | `d07c291` | removal + surviving path | surviving suites green | PASS | — |
| G1-08 | `edcb8b3` | boundary + substrates | empty-gate + policy green | PASS | 1 observation |
| G1-09 | `5550494` | registry + M13 | dapr + connector + M13 green | PASS | 3 observations |
| G1-10 | `690044f` | consts, routing, binds, goldens | agreement/floor/freeze green | REMEDIATION | F10 (+F7) |
| G1-11 | `5e71cc5` | descriptor + thread | descriptor + live thread green | PASS | 1 observation |

## D. G0 prerequisite assessment

- **G0-08: PASS.** Drift gate inspected in full (24 sources, 34 needles, 12 anchored exceptions — each anchor verified against its justification); both tests re-run green. One observation: its evidence log claims "30 banned phrases" while the code holds 34 needles — the gate is stronger than claimed, log count only.
- **G0-09: PASS (owner action pending, explicitly non-blocking).** PG18-only respected in code (`WantPGMajor=18`; no PG19 image/job/pin/matrix). Charter history intact (13 PG19 mentions preserved); versioned amendment draft exists canonical-side with unchecked approval block, recorded as required pre-G6 action. No silent edits.
- **G0-10: PASS.** `capability/` absent with zero dangling references; extraction verified field-for-field identical (`capability.go:58-87` vs `connector/availability.go:33-61`); spec/admit/skills/policy survivors inventoried; every responsibility carries a disposition in the audit log. Two stale pre-v0.2.0 docs phrase PG19 as live (outside the gated set; observation only).

## E. Findings

**F1 — REMEDIATION.** V0-G1-01 reconcile paths. [dispatch.go](/home/chaschel/Documents/go/worktrees/studio-v02-impl/runtime/fx/dispatch.go:105): Unknown/Dispatching exits are defined but have zero production callers (tests only); crashed-Dispatching — including the journal-confirmed crash window between decide and finish-mark — holds forever. Impact is liveness-only (safe direction, journal backstop, never double-executes). Fix: add `ReconcileDispatch` with journal cross-check + DB legs, or ratify and test an operator runbook. Blocks G2: no.

**F2 — REMEDIATION.** Illegal-by-construction overclaim. [dispatch.go](/home/chaschel/Documents/go/worktrees/studio-v02-impl/runtime/fx/dispatch.go:222): exported `CasDispatch` validates state names, not transition legality — it would permit e.g. Unknown→NotDispatched to a future caller (current 2 call sites verified legal). Fix: enforce the (from,to) allowlist inside `CasDispatch`. Blocks G2: no.

**F3 — REMEDIATION.** G1-02 split completeness. [resume.go](/home/chaschel/Documents/go/worktrees/studio-v02-impl/t1/river/resume.go:125) vs [sweep.go](/home/chaschel/Documents/go/worktrees/studio-v02-impl/runtime/execb/sweep.go:117): two sweep workers (fenced durable-sweep; tenantless miniapp-flow-sweep) are undispositioned by the ruling — kinds/queues differ so no live collision and nothing is wired yet. Fix: record the production owner (or prove disjointness) + pin registration before G4 wiring. Blocks G2: no.

**F4 — REMEDIATION.** Construction-test evasion. [riverseam_test.go](/home/chaschel/Documents/go/worktrees/studio-v02-impl/runtime/riverseam_test.go:55): the needle matches literal `river.NewClient(`, so an aliased import evades the sole-constructor gate. Fix: mirror the import-path-scoped pattern from the insert test. Blocks G2: no.

**F5 — REMEDIATION.** Identity bypass (highest-impact bounded finding). [admit.go](/home/chaschel/Documents/go/worktrees/studio-v02-impl/admit/admit.go:782): the site-literal rule inspects only `Site()`/`SiteFor()` calls, but verb hooks take plain `site string` — a computed raw-string site in Job/Command/Batch compiles, runs, and evades every rule (Flow alone is covered), silently splitting one logical effect into two EffectIDs. Normal-path coverage (sdk panic + R4 + goldens) is solid, which keeps this bounded rather than structural. Fix: extend `checkIdentity` to verb string args or brand the site type (natural G3-07 home); land before new identity-sensitive callers. Blocks G2: no.

**F6 — REMEDIATION.** Unfrozen export. [doc.go](/home/chaschel/Documents/go/worktrees/studio-v02-impl/kernel/doc.go:23): public `kernel.Version` is excluded from the freeze and its skip comment is false. Fix: add `"."` + regen golden. Blocks G2: no.

**F7 — REMEDIATION (G1-05+G1-10 dedup).** [sdk freeze test](/home/chaschel/Documents/go/worktrees/studio-v02-impl/sdk/export_freeze_test.go:24): no go-list package-enumeration leg, so a new sdk subpackage escapes silently (sdk is invisible to root M13). Current 2/2 verified complete. Fix: copy the t1/runtime leg. Blocks G2: no.

**F8 — REMEDIATION.** `kernel:check` unwired to CI and weaker than its name (absence-check only, not stdlib+pgx-only). Fix: wire into CI and/or add a Go import pin; may track as G3 `framework:check` follow-up. Blocks G2: no.

**F9 — REMEDIATION.** `catalogue-lock.sh` fails at HEAD on the G1-05-added `t1/testdata` dir (false positive; unwired so CI unaffected). Fix: exclude non-package dirs or retire in favor of the Go test. Blocks G2: no.

**F10 — REMEDIATION (LOW).** Job/Batch host binds ([start.go](/home/chaschel/Documents/go/worktrees/studio-v02-impl/runtime/execa/start.go:131), [execb.go](/home/chaschel/Documents/go/worktrees/studio-v02-impl/runtime/execb/execb.go:256), [batch.go](/home/chaschel/Documents/go/worktrees/studio-v02-impl/runtime/execb/batch.go:120)) lack the registry-match + Version floor that `BindFlow` has; only divergent-literal binds slip (normal path fails fast in sdk + admit R4; execution stays consistent). Fix: mirror the flow checks in the 5 bind funcs + tests. Blocks G2: no.

**Observations (17 total, all non-blocking):** G1-01 race-loser coverage wish + InProgress-marking precision note; G1-02 header drift, boundary comment, stale log sentence; G1-03 log count + 2 stale pre-v0.2.0 docs + accepted transient-exclusion honesty; G1-04 stale-SHA evidence hygiene (nil impact — HEAD reruns supersede), one untranscripted carry claim, cooperative-model residual, one comment reword; G1-05 runtime-dep pin wish, rule wording, header wording, undefined "double-import" term, planning-count hygiene; G1-06 zero-IOGID relaxation on a path with no production deployment; G1-09/10 implicit remote-config row, descriptive metadata names, 3 stale comments, accepted downstream-skew residual; G1-11 committed-bundle transcript gap closed live by the reviewer.

No structural blockers were identified.

## F. G2-01 readiness

- **Is G1 safe to close?** Yes, once F1–F10 are repaired — all are bounded, none reopens architecture.
- **Can V0-G2-01 Factor III start?** **Yes — proceed immediately.** Every finding self-flags blocks-G2 no, confirmed.
- **Narrow prerequisites:** none blocking. Guardrail: land F1/F2/F5/F10 before any new dispatch, identity, or bind callers appear; F5's home may be G3-07 with that guardrail documented.
- **Guarantees G2-01 may assume:** hold-safe dispatch (no blind redispatch); DB-time single-winner fencing with stale refusal and Unknown quarantine; pause-not-notify budgets pre-send; pure-hash EffectID + goldens + admit literal rule (modulo F5); sole River queue via sole constructor + pinned inserts; no second outbox/engine; frozen exports incl. Capability contract v1 + APIVersion 3 lockstep; skew-parking per-op routing; fail-closed stdlib-only Capability descriptor with live proof.
- Already routed residuals (not G1 debt): spend/Mint → V0-G2-02, takeover policy → downstream split, expiry/authz → G2-08, catalog → G3-08, TB-policy v2 → G0-06/G5.

## G. Review limits and unverified claims

- G1-01/02/03 DB legs not re-executed by those reviewers (mitigated: hermetic legs green at HEAD, byte-identical since the 14ee8a9 full-DB-green, plus fresh PG18 legs in G1-04/G1-11 scope).
- G1-03/G0-08 mutation probes not executed (read-only rule respected); detection verified by full-body inspection plus green gates.
- Live CI execution unobserved by all reviewers (wiring verified statically only).
- One B4 draft log absent from the worktree (row provenance judged against V3 prose + direct absence-from-code search).
- Negative APIVersion-skew run not performed (read-only); fail-closed verified by assertion inspection + green run.
- Downstream takeover/hand-back policy out of Studio scope per the V3 split; framework mechanics verified.
- No operator runbook for manual Unknown/Dispatching recovery found (folded into F1).
- Recon agent's structured data was unavailable at synthesis; mitigated — all 8 reviewers independently re-verified identity, HEAD, commits, and doc locations.
- I did not independently re-execute tests; execution evidence rests on the reviewers' recorded focused runs (commands + results cited per finding). Nothing NOT-RUN is presented as PASS above.
