# Integrated-G2 Adversarial Review — Prompt18 (checkpoint)

## 1. Review role

You are an independent senior reviewer. Conduct a skeptical, evidence-driven, **read-only** integrated-G2 review of the complete trust chain landed since the published baseline `ad00da3`, plus adversarial verification of the five "CLOSED as scoped" G2 card dispositions recorded in `plans/evidence/v0-2-0-impl/g2-closeout-audit-v1.log`. Assume closeout claims may be inaccurate — especially any *deferred* remainder used to justify closure. Verify from source, diffs, and fresh execution. Do not modify, fix, commit, or push anything. Disposable probe containers must follow `AGENTS_CONTAINER.md` (canonical labels/lanes, recorded IDs, verified removal). Preserve the worktree exactly. This review evaluates the integrated chain, not isolated unit tests (`prompt_onboard.md` §10).

## 2. Baseline (establish independently)

- Repo `PithomLabs/miniapp-studio`, worktree `/home/chaschel/Documents/go/worktrees/studio-v02-impl`, branch `vision/v02-impl`, remote `origin/vision/v02-impl` at `ad00da3` (last pushed; nothing after it is independently reviewed — that is the point of this checkpoint).
- Review range: `ad00da3..HEAD` (18 commits at authoring, HEAD `9f5bd14`, plus this checkpoint's docs-only commit):

| Commit | Reported scope |
|---|---|
| `954cb3e` `6c1306e` `111d99a` | G2-07: Factor IV rule, Factor XI scrubbing, Factor VIII doctrine + closeout |
| `1c2fd50` | Owner-supplied worktree inputs (docs only) |
| `3be4bfc` `533f053` | G2-08: identity fence + BusinessAuthorizer seam; scoped closeout |
| `a8558ad` | G2-09 s1: P13-01 authorized-path credentialed reconcile |
| `f7594d3` `6ef6183` `4a1840a` `06c7214` `5e3fb1e` | G2-09 a–d: read-cap bounds, deadline/cancel legs, observability, readiness/lifecycle |
| `fe64cd7` `818a7af` | G2-03 s2: MapRegistry + fx cross-check; exports golden chore |
| `baa3745` | G2-04: token-provider seam, default-deny synthesis, redaction |
| `9443d3e` `be29d4a` | G2-05 a/b/c: rotation CAS, attribution/failure receipts, Consume re-Evaluate, KEK keyring |
| `9f5bd14` | Docs: milestone5, Prompt17 onboarding, gap assessment |

Independently establish HEAD/ancestry/diff scope and worktree condition (expected dirt: gate-generated `plans/evidence/test-overhaul/localgate-*` only — excluded by standing order). Read `adv_review_prompt13.md` (P13-01..07), `adv_review_prompt14.md` + `adv_review_prompt15.md` (F-findings, R15-01), `plans/prompt82/g2-02-design.md` (as amended `538b6ce`), `g2-03-design.md`, `g206-forced-rls-design.md`, `g207-factor8-doctrine.md`, `v3-roadmap-status-assessment.md`, the canonical tracker `plans/miniapp-studio-v0.2.0/todo.md`, and evidence logs `g203-*`, `g204-*`, `g205-*`, `g206-*`, `g209*`, `g207-*`, `g208-*`, `g2-closeout-audit-v1.log`.

## 3. Scope — the integrated trust chain

Verify end-to-end, from source and reproduced behavior, not log claims:

1. **Trusted principal + tenant:** entry identity fence (`forged-identity` denials), oracle-resolved `subjectType` (grants lookup; workload→operator only on subject-denial), tenant reachability of every new tx path (incl. broker keyring/rotation, fx re-Evaluate, `HandleReady`).
2. **Declaration vs grant:** descriptor gate at Mint, `BindCapability` name==Ref().ID fail-fast, `Targets` resource gate, MapRegistry cross-check — unknown/mismatched/missing ConnectionID deny pre-Mint with zero provider contact.
3. **Credential custody:** per-send Mint/Consume placement after `AuthorizeAttempt`+budget; `broker.WithPrincipal` attribution on success AND failure receipts (class-only details, no token material — grep the receipt detail values); ConnectorClient token custody (https-or-loopback, no redirects, escaped-echo redaction, `ClearAccessToken` semantics, default-deny synthesis + `AllowAll` refusal).
4. **Rotation + KEK (new in `9443d3e`/`be29d4a` — scrutinize hardest):** rotation-persist CAS on presented ciphertext; `RotateKEK` CAS on (ct, kek_id), current-key switch only on success/idempotent paths (try to break: unknown old kek_id, concurrent rotation, tenant/provider confusion, wrong-key open); dual-read by stored `kek_id`; unknown `kek_id` fail-closed; nil-KEK fail-closed preserved; receipt `credential.rotated` atomicity; `devbroker.go` callers unaffected.
5. **Consume-time re-Evaluate:** revocation between Mint and Consume binds at Consume (flip-evaluator leg); residual Consume→send window honestly bounded.
6. **P13-01 (explicit, mandatory):** authorized-path credentialed reconcile — reconcile must Mint/Consume through `mintAndConsume` before `Cap.Reconcile`, retries bounded, unauthorized path still fail-closed, no double-send. The superseded fail-closed guard (`9d7fd19`) must not be mistaken for the contract.
7. **Effect/dispatch/budget:** crash windows (mint-not-consumed expires; consumed-unconfirmed holds; consumed-may-have-reached UNKNOWN), metered `SpendMinor>0` requirement, zero-spend unmetered-only, dispatch certainty/fencing unchanged by G2-09 adapters.
8. **Adapters + lifecycle:** read-capability ctx threading + output bounds, deadline/cancel hold legs, fx observability wrapper (no credential material in spans/events), `HandleReady` semantics (503 pre-ready/draining, 200 ready), composition order (starters → Ready/Claim gate → stop-intake → runner-stop → pool-close).
9. **Database isolation:** Forced RLS still intact after `ad00da3` (catalog pins, F-01 provisioning order, exact `sweep_select` role-set) — spot-verify, prompt14/15 coverage stands unless touched.
10. **Closeout dispositions (challenge each):** G2-03 (type-split/GrantStore/structured-Grants deferrals), G2-04 (only hosted leg + wiring remain), G2-05 (keyring host wiring → G4; bulk sweep future verb), G2-06 (policy-v2 → G5-03/G5-07 owner track; template boot seam-only; hosted → G6-02), G2-09 (zero prod Capability impls claim — re-verify by inventory; "supported by evidence" typed ops). For each: is the remainder genuinely owned downstream, or agent-now work mislabeled as deferred?
11. **Tracker integrity:** missing-card-line reconciliation (G3-01..06, G4-01..07, G5-01..05, G6-01..03 added); three tracker copies (`plans/miniapp-studio-v0.2.0/todo.md`, `plans/prompt82/todo.md`, main-worktree mirror) — note any divergence you find as an observation (sync policy is owner-directed; do not "fix" it).

Out of scope: G3+ design/implementation, hosted Neon/Fly legs (NOT RUN — owner-terminal, G6-02/G6-03), charter PG18/PG19 amendment (owner action before G6).

## 4. Required gates (freshly executed by you; label exactly)

- `task dev:test` (P7) — **must run**; report counts + transcript. Author's fresh run at `9f5bd14`: PASS 249/0/3 (do not carry it — reproduce or label CARRIED).
- `task runtime:test:db` — **must run to completion** (full PG18 lane; a timeout is FAIL, not skip).
- `task kernel:test` and broker focused lane (`task dev:test:focused PKGS='./broker/...'`) — run fresh.
- `task policy:check` — run fresh (golden chore `818a7af` in range).
- Targeted legs as needed: rotation CAS race, KEK dual-read/tamper, Consume re-Evaluate flip, P13-01 routing, lifecycle composition.
- Container inventory after your runs per `AGENTS_CONTAINER.md` §8.3: created/removed/kept accounting; no newly orphaned managed containers.

No carried result may be presented as newly observed. A gate you cannot run is NOT RUN with reason, never PASS.

## 5. Deliverable

File `plans/prompt82/adv_review_prompt18.md` containing:

- **Review identity:** repo, branch, verified HEAD, range, worktree condition, date, method.
- **Verdict:** `APPROVE` (G2 integrated chain sound; G2-03/04/05/06/09 scoped closures stand; execution auto-resumes at G3 under the mandate) / `PASS WITH REMEDIATIONS` (bounded, enumerated findings with owners) / `NEEDS REWORK` / `BLOCKER`.
- **Per-claim disposition:** each §3 item + each G2 card closure CLOSED or OPEN with `file:line` evidence and, for OPEN, the concrete failure reproduced.
- **Gate results:** exact commands, PASS/FAIL/SKIP/NOT RUN/CARRIED labels, counts, transcript paths.
- **Unverifiable list** (hosted legs, owner-terminal items) and **residual risks** carried into G3.

Judge by reproduced behavior, not log claims. Note: an APPROVE here does **not** authorize push — publication requires separate explicit owner approval of the exact range (AGENTS_DEVT.md §6).
