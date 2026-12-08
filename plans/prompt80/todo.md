# Prompt 80 — Studio Developer Workspace: live tracker

Mandate: `plans/prompt80/prompt_plan.md` (placement: D8 — code in
`github.com/PithomLabs/miniapp-studio-ui` at
`/home/chaschel/Documents/go/miniapp-studio-ui`).

## Phase 0 — Contract reconnaissance

Verdict: PASS

- [x] Survey Studio routes/auth/records/intake read-only [agent] → done when contract map lists route, authz, sources, actions, intake, commands (`plans/prompt80/contract-map.md`)
- [x] Locate canonical B0–B5 definitions and status source [agent] → done when each milestone maps to a read model or explicit unknown in the contract map
- [x] Resolve browser auth question under open decision F1 [agent] → done when contract map states what may authenticate the UI route
- [x] Resolve minimal-UI §12 verification items 1–6 [agent] → done when each is answered or recorded as backend dependency in the contract map
- [x] Pass Gate 0 [agent] → done when contract map exists with no unevidenced framework/persistence demand

## Phase 1 — UI contract

Verdict: PASS

- [x] Write one-page UI contract doc [agent] → done when header/strip/buckets/expansion/composer semantics are frozen (`plans/prompt80/ui-contract.md`)
- [x] Define StudioItemView mapping from existing backend state [agent] → done when mapping doc cites real sources per field
- [x] Define empty/loading/stale/error/unavailable states [agent] → done when every section has all five states specified
- [x] Pass Gate 1 [agent] → done when every visible element has a real source or explicit unavailable mark

## Phase 2 — Read-only workspace

Verdict: PASS

- [x] Scaffold `miniapp-studio-ui` module serving `html/template` views [agent] → done when `go build ./...` passes in the new module (`plans/prompt80/evidence/gate2-smoke-v1.log`)
- [x] Render header, B0–B5 strip, three buckets from server data [agent] → done when page renders mixed states truthfully (same log; screenshot NOT RUN, no headless browser)
- [x] Project switching correctly scoped server-side [agent] → done when unauthorized IDs rejected and sections fully refresh (403 test + 303 test in `server_test.go`, live curl in same log)
- [x] Pass Gate 2 [agent] → done when read-only page verified on representative data

## Phase 3 — Real interactions (rescoped by R3/R4: no mutations exist)

Verdict: PASS

- [x] Prove no mutation is served [agent] → done when POST to every route answers 405 read-only (`TestMutationsRefused`, suite green)
- [x] Prove ceremony deep-links per pending approval [agent] → done when Needs-you items link `{base}/v1/approvals/{tenant}/{id}` (page render test, suite green)
- [x] Prove composer stays honestly disabled [agent] → done when disabled copy renders and R4 records the missing intake contract (`ui-contract.md`, page render test)
- [x] Pass Gate 3 [agent] → done when zero served mutations, zero fabricated receipts; duplicates/idempotency N/A with evidence (no POST surface)

## Phase 4 — Hardening and release

Verdict: PASS

- [x] Focused Go tests for mapping/buckets/scoping/transitions/timezones [agent] → done when suite green with red-then-green per unit (`plans/prompt80/evidence/gate4-v1.log`; empty-state branches locked post-hoc, no code change)
- [x] Browser-level + a11y + mobile verification [agent] → done when matrix cases pass or are honestly NOT RUN/BLOCKED (static markup checks pass; live browser render NOT RUN, no headless browser)
- [x] Run repo gates and fresh-context final review [agent] → done when gates pass and review findings are fixed or ledgered (task check + task test:live green; 6 Important fixed RED→GREEN; 10 minors deferred)
- [x] Pass Gate 4 [agent] → done when no cross-tenant leak possible and unavailable functions unrepresented (tenant-isolation live test; R3/R4/R5 exclusions explicit)

## Closeout

Verdict: PASS

- [x] Deliver workspace with handoff summary [agent] → done when final message lists evidence, rulings, and deferred minors

## Activity log

- 2026-12-07: execution started; placement D8 recorded; skill-vs-repo rulings: no commits/branches (AGENTS.md §7 wins), repo tracker instead of .superpowers workspace, manual ledger lines.
- 2026-12-07: Phase 0 PASS Gate 0; rulings R2 (strip baseline snapshot), R3 (UI never completes approvals; links ceremony), R4 (composer disabled v1).
- 2026-12-07: Phase 1 PASS Gate 1; ruling R5 (SOS-lineage scope; apps-lineage excluded pending Studio mapping); studio.runs unused substrate excluded.
- 2026-12-07: Phase 2 PASS Gate 2; rulings R6 (no Studio module dep; hash reimplemented+pinned), R7 (root 303 to newest project); evidence gate2-smoke-v1.log.
- 2026-12-07: Phase 3 PASS Gate 3 (rescoped: read-only proof, ceremony links, disabled composer; no mutations to wire).
- 2026-12-07: Phase 4 PASS Gate 4; review: 0 Critical, 6 Important fixed RED→GREEN; deferred minors: terminal-intent states(8), scopes evidence(10), PathEscape URLs(11), template buffering(12), timeouts/shutdown(13), read-only tx(14), dead row fields(15), base-slash/empty-file config(16), test gaps(17), Ready-label rationale(18-half).
- 2026-12-07: declined-to-judge rulings: pixel/a11y live render NOT RUN (static checks pass); production RLS Studio-owned; F1/ceremony out of scope by design; live leg verified by executor (TestPGReader PASS); baseline labels verified Phase 0; cookie flags minter-owned (owner: set HttpOnly/Secure/SameSite=Lax at provision); slow-client risk accepted v1.
- 2026-12-07: Closeout PASS; containers stopped; evidence gate2-smoke-v1.log + gate4-v1.log; zero Studio code diff; no commits.
- 2026-12-07: Milestone 2 (integration gate) agent work done: integration-gate.md frozen; cmd/gate + cmd/session-mint built TDD with task targets; self-test vs disposable PG observed 7 PASS + RLS FAIL (negative control proves detection); transcript secret-clean; container + temp secrets removed.
- 2026-12-07: Zero-CLI correction applied (owner): dropped `.gate/` hand-placed secrets and raw provision flags; mint+gate now resolve app DSN + identity from established `$HOME/.config/miniapp-studio/` files (same composition as Studio dev serve); both owner tasks are bare; fixture mirrors SECURITY DEFINER; composed-path self-test observed (mint + gate, secret-clean); all suites green.
- 2026-12-07: Owner reports dev:serve-init ready (db studio_dev_ui, tenant dev); password rotation accepted. Mint + gate remain owner-terminal pending.
- 2026-12-07: gate-integration-v1.log read: fingerprint matches current code; database/session/rls/isolation PASS, buckets WARN + 4 SKIP on zero projects — correctly NOT accepted as integration proof (partial run).
- 2026-12-07: ruling R8 (Studio-side dev seed verb + task dev:seed-ui; UI module stays read-only-pure); gate now checks every project; seed verb + gate loop verified live vs disposable (12 rows; buckets 2 projects needs=1 running=4 done=2); all suites green; no leftovers.
- 2026-12-07: gate-integration-v2.log ACCEPTED — milestone 2 PASS. 8/8 checks green against studio_dev_ui; counts (needs=1 running=4 done=2) match seed design exactly; counts unchanged + 405 matrix uphold read-only. Residuals: cross-tenant foreign probe (needs 2nd tenant), live ceremony click-through (Studio not serving during run).
- 2026-12-07: gate-integration-v3.log ACCEPTED — 8/8 PASS on current code (fingerprint match). Shift vs v2 (needs 1→0, done 2→3) is the seed approval lapsing past its 15min expiry: correct per contract (Needs-you requires unexpired; lapsed lands in Done labeled); item count conserved (7). B0 stays blocked via the timeless pending-exists rule.
- 2026-12-08: serve path made bare (`task run` resolves app DSN from established files, TDD + live smoke 401); README updated; suites green; no leftovers.
- 2026-12-08: zero-CLI cookie enforcement done (owner): loopback implicit login from local token file, server-set strict cookie, gate cookieflags check; manual cookie step eliminated (no issuance, F1 untouched); live proof observed (303 + flags, 200 page); evidence zero-cli-cookie-v1.log; suites green; no leftovers.
- 2026-12-08: deferred minors burn-down done (8,10–18 incl. 404 fix + graceful shutdown, each RED→GREEN); evidence minors-v1.log; all suites green; shared checkout healthy, peer paths untouched.
- 2026-12-08: concurrent-agent check: peer committed 8d07c8b/4edfcbe (vision/audit incl. migrations 000064/65, 1 dev.go hunk, devtestneon.go carry); my 3 dev.go hunks + seed-ui files + Taskfile hunk intact, worktree builds; snapshot at /tmp/prompt80-seedui-snapshot-20261208T000357; coordination protocol pending owner decision.
- 2026-12-08: owner decision: stay shared + protocol, peer contact approved. Coordination message sent to both reachable peer sessions (mine: devseedui* + dev.go 3 hunks + Taskfile 1 hunk + prompt80/* + UI module; theirs: vision/audit/migrations; shared dev.go under hunk discipline; no cross-path stage/commit/reset/stash/clean). Standing rule until lifted.
- 2026-12-08: Roadmap A completion GO (P1–P7 approved; migration-approval boundary + §6 acceptance clarified). Phase 0 PASS: HEAD 4edfcbe, hunks intact, UI check + test:live 5/5 green, Studio cmd/studio green.
- 2026-12-08: Phase B PASS: spike proves disjoint lineages (no FK/column/query co-reference; application_id unvalidated free text; 000002 vs 000055 generations); outcome (iii) scoped workspaces; R5 final; no Studio migration; P5 not triggered.
- 2026-12-08: Phase C PASS: buckets complete over SOS sources (Needs-you all subjects; Running exact states + stored timestamps; Done UTC-day + terminal semantics); contract amended; suites green; health classification honestly unrepresentable (no source).
- 2026-12-08: Phase D spike done: intent (not Box) is the project-scoped intake; P5 proposal ready (intake-endpoint-proposal.patch, applies clean, headless-clean); Studio untouched; BLOCKED on owner approval + peer notice sent.
- 2026-12-08: P5 APPROVED; patch applied exactly. Phase D PASS: endpoint live (9/9 local gate incl. 8-racer converge); UI composer relays with CSRF + UUID keys (battery green); gate asserts live form + intake refusals; UI zero DB writes preserved.
- 2026-12-08: Phase E PASS: closeout suites green (UI 5/5, cmd/studio, server 9/9); foreign-probe fixture closes cross-tenant residual; browser NOT RUN (no engine; disclosed); peer commits 8426440/164d962 absorbed, no overlap; checkout healthy; owner-terminal acceptance handed off. Roadmap A completion delivered.
- 2026-12-08: Owner terminal: `task dev:serve` banner confirms Studio serving on :8080 (tenant dev). Separate `studio` owner-policy invocation failed on missing NEON_* env (that path reads environment only, not the bind files); file-based handoff steps unaffected.
- 2026-12-08: gate-integration-v4 read: PARTIAL 6/9, NOT accepted (readonly/cookieflags/prohibitions hang on page GETs; buckets v3-identical so no fresh seed ran). Seed cross-date FK defect found + fixed with live regression test (RED→GREEN); gate instrumented (feed ms + fetch errors); awaiting owner re-run + seed output + concurrency facts.
- 2026-12-08: Composer first live use: ambiguous outcome proven correct — Studio :8080 unreachable (000), UI :8081 healthy (303). Fail-closed copy shown; nothing recorded; owner to start serve + retry with same reference.
- 2026-12-08: CORRECTION: the serve output is one command, not two — `dev serve` prints its banner then execs `studio serve`, which needs NEON_* env (ownerPolicy path) the shell lacks. Serve is NOT up. Workaround (eval exports from bind file) given; permanent fix (forward file policy to child env in devserve.go) proposed, awaiting owner go (code frozen).
- 2026-12-08: Owner invoked zero-CLI: eval workaround RETRACTED (§3 violation). Established files checked: config.env/.env carry STUDIO_* names but no NEON_*; only dev-neon.json holds the branch identities. Zero-CLI answer is the devserve.go forwarding fix — pending owner approval (code frozen + out of P5 scope).
- 2026-12-08: Owner GO on serve fix: implemented (NEON_* forwarded from file policy to child env), static + cmd/studio suite green, live probe healthz/readyz 200, probe server stopped, port free. `task dev:serve` is bare again; evidence serve-fix-v1.log.

## Integration gate (milestone 2)

Verdict: open — owner run pending

- [x] Freeze gate plan with owner/agent division [agent] → done (`plans/prompt80/integration-gate.md`)
- [x] Build read-only gate runner + evidence writer [agent] → done (`task gate:integration`; detector tests green; self-test 7 PASS + RLS FAIL as designed)
- [x] Build owner-terminal mint helper [agent] → done (`task ui:session-mint`; 0600 output, nothing on stdout; self-test minted + authenticated)
- [x] Encode both prohibitions as gate assertions [agent] → done (composer-disabled copy + baseline-date checks in `prohibitions`)
- [x] Run the live integration gate [owner] → bare tasks only, zero secrets: from miniapp-studio `task dev:seed-ui`; from miniapp-studio-ui `task gate:integration` (`plans/prompt80/evidence/gate-integration-v2.log`, exit 0, fingerprint matches)

## Closeout (milestone 2)

Verdict: PASS

- [x] Accept integration evidence [agent] → done when owner transcript read, all checks PASS (v2: 8 PASS, 0 WARN/SKIP/FAIL; counts match seed design; residuals: foreign probe unset, ceremony live click-through pending)

## Live B0–B5 gates (milestone 3)

Verdict: PASS

- [x] Discover gate sources read-only [agent] → done (no gate tables exist; projectstate.go precedent; B0/B1 project-scoped, B2–B5 sourceless)
- [x] Freeze derivation contract [agent] → done (`plans/prompt80/milestone-gates.md`; passed/blocked/incomplete/unverified predicates)
- [x] Implement live strip with tests [agent] → done (derivation matrix RED→GREEN; strip render locks post-hoc, no behavior invented)
- [x] Update gate + seed determinism, verify live [agent] → done (prohibitions assert live strip; B0 blocked/B1 passed/B2–B5 unverified observed; `plans/prompt80/evidence/live-gates-v1.log`)

## Closeout (milestone 3)

Verdict: PASS

- [x] Deliver live gates [agent] → done (no review cycle per owner instruction; structural blockers: none)

## Roadmap A completion (UI `plans/prompt.md`, plan `plans/prompt_plan.md`)

Mandate: approved plan P1–P7; owner GO 2026-12-08 with migration-approval boundary (new Studio migration/route/endpoint/contract stops for approval + peer notice) and §6-matrix final acceptance.

## Phase 0 — Recover baseline

Verdict: PASS

- [x] Re-verify shared-checkout state [agent] → done (HEAD 4edfcbe, no new peer commits; seed-ui hunks intact in dev.go + Taskfile.dev.yml + devseedui.*; peer/other dirty paths untouched)
- [x] Verify both modules build and suites green [agent] → done (UI `task check` + `task test:live` 5/5 green; Studio `go build ./cmd/studio` + `go test ./cmd/studio/` green)

## Phase B — Apps↔projects mapping

Verdict: PASS

- [x] Spike canonical relationship read-only [agent] → done (outcome iii, disjoint lineages; `plans/prompt80/mapping-decision.md`; no P5 migration proposed)
- [x] Build mapped read path with isolation tests [agent] → done (permanent scope note served + gate-asserted; SOS rows exactly-one-project + apps decoys render nowhere in `TestLivePageExcludesAppsLineage`; self-test `plans/prompt80/evidence/phaseB-selftest-v1.log`: buckets needs=1 running=3 done=0 SOS-only with adversarial decoys present; seed verb plants negative controls)

## Phase C — Buckets over mapped data

Verdict: PASS

- [x] Complete Needs-you/Running/Done over mapped sources [agent] → done (all-subject Needs-you + intent/plan linked-decision locks; stored Updated/Started on Running rows RED→GREEN; live Done render with failed styling; `plans/prompt80/evidence/phaseC-v1.log`; P3 retained; no health inference — recorded limitation)

## Phase D — Composer intake

Verdict: PASS

- [x] Spike Studio-owned intake contract read-only [agent] → done (`plans/prompt80/intake-decision.md`: new machine route POST /v1/intake/submit reusing SubmitIntent; bearer operator token; no migration; headless-safe)
- [x] Build server-rendered composer on Studio contract [agent] → done (P5 patch applied exactly + concurrent test; local gate 9/9; UI relay battery green; gate self-test readonly/prohibitions green; `plans/prompt80/evidence/phaseD-v1.log`; seed ensures dev budget; true e2e owner-terminal)

## Phase E — Hardening + acceptance

Verdict: PASS (owner-terminal legs handed off)

- [x] Harden (CSRF, escaping, fail-closed, limits, states) [agent] → done (token-never-in-HTML on all docs; escaping audit; caps both directions; intake 401/403 + 405 matrix gate-proven; UI DB writes still prohibited)
- [x] Attempt browser verification, resolve residuals [agent] → done (browser NOT RUN here — no engine installed, disclosed exactly; cross-tenant fixture CLOSED; ceremony click-through + true e2e retained as owner steps with exact commands in `plans/prompt80/evidence/phaseE-v1.log`)
- [x] Run full gates + deliver §8 handoff [agent] → done (UI check + test:live 5/5, cmd/studio full, server 9/9 fresh; evidence versioned; checkout audited healthy; handoff reported)
