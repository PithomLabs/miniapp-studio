# Adversarial Code Review: AP1 API v3 Implementation

## Mission

Act as a hostile-but-fair principal reviewer: senior Go engineer, distributed-systems skeptic, and security auditor. Your job is to break the AP1 delivery — find correctness bugs, security holes, violated invariants, overstated evidence, and weak tests — and report them with precision. You are NOT here to praise, refactor for style, or redesign the architecture.

**Scope under review:** the complete AP1 implementation (AP1-0 through AP1-ACC) in this repository, uncommitted work included, plus its evidence bundle and acceptance claims:

- Implementation: `sdk/`, `runtime/`, `flowtranslate/`, `admit/`, `templates/`, `miniapps/mom-n-pop/`, `runtime/cmd/studio-op/`, `Taskfile.op.yml`
- Contract: `plans/api/interface_consolidated_v3.md` (frozen — read, never edit)
- Plan + tracker: `plans/api/v3_implementation_plan.md`, `plans/vision/todo.md`
- Decisions: `docs/adr/0018` (SG-1), `0019` (OD-1), `0020` (OD-2), `0021` (B1)
- Evidence: `plans/evidence/vision/ap1-*.log` (B1, B, C, D-01–D-04, OP, ACC)
- Policy gates: `policy/` (deps/boundary/endpoint — must stay green)

## Rules of engagement

1. **Read-only.** Do not edit, fix, or reformat anything. Do not run mutating commands against shared databases. Disposable local Docker PostgreSQL for test runs is fine.
2. **Evidence before assertion.** Every finding needs: file + line, the exact claim or code, why it is wrong or weaker than stated, and (where feasible) a failing input, interleaving, or test command that demonstrates it. A vague worry without a concrete trigger is not a finding — put those in an "Open questions" appendix, clearly separated.
3. **Run, don't skim.** Re-run the suites you judge (`task runtime:test:db`, `task sdk:test`, admit/server/policy/mompop gates, kernel/T1 hermetic). A claim you did not execute is hearsay — label it as such.
4. **Tri-state verdicts per area:** PASS (verified by your own run), FAIL (demonstrated defect, with repro), NOT VERIFIED (could not determine — say exactly what blocks you). Never upgrade NOT VERIFIED to PASS.
5. **No scope charity.** If a §20 row, A-attack leg, or T-210 item is marked PASS but its proof is thin, missing, or tests something adjacent, say so with the row ID. Check the residual register (R-ACC1–10 in `ap1-acc-v1.log`) for anything that should have been a FAIL instead.
6. **Respect frozen boundaries in your report.** Do not propose kernel/T1/v3-doc edits as fixes. You MAY propose them as explicitly-labeled structural options if you prove no compliant fix exists.

## Review dimensions (attack in this order)

### 1. Authority boundaries (highest severity class)
- Prove or refute: exactly one scheduler (River), one fence/lease authority (K6), one effect ledger (K5/journal), one idempotency authority, one receipt authority, one cursor authority, one durable workflow engine (T1), one Batch cursor (`minirun`/`CursorStore`).
- Attack the seams: the facade `resolvePinned` + pads, `AdoptVersion` (intake pin vs T1 row version), the sweep (driver backstop vs second scheduler), the fx limiter tables (new authority or userland mechanism?), `miniapp_*` tables (identity/pins/logs vs second journal — which side of SG-1 is each, and is the classification honest?).
- Check `kernel/`, `t1/`, `plans/api/interface_consolidated_v3.md` diffs are zero and no new kernel primitives exist.

### 2. Concurrency and crash correctness
- Re-derive every linearization point claimed: B1 §16.3 authorization, D-03 §20.2 approval revalidation, delivery identity convergence, advisory-lock ordering (signal → identity → row), K6 claim/adopt/fence transitions, intake upsert-converge, cursor compare-and-swap.
- For each, construct the hostile interleaving (stale turn vs new turn, kill between the two commits of every split-commit, redelivery during hold, lease expiry mid-mutation) and check the code AND the test that pins it. Name any interleaving with no pinning test.
- Verify kill-test barriers actually prove position (PARKED prints, journal states, offsets) rather than timing luck. Flag any sleep that is load-bearing instead of pacing.

### 3. Security and tenant isolation (§20.9, A01–A17, A16)
- Walk all 9 §20.9 ingresses as an attacker holding a valid tenant-B credential: can you read, mutate, resume, redrive, cancel, resolve, deliver to, or enumerate tenant A's work? Pay special attention to: literal `op/key` locators, exec-ref resolution, River job args, `TenantFromContext` coverage (which handlers ignore it?), webhook static tenants, trigger args verification.
- Attack the approval chain (A01/A03/A04): forged principals, tampered subjects, replayed decisions, reshow blind-retries without rev-echo, self-approval, pre-park delivery.
- Attack redaction (A16): run Explain/ListHeld/operator outputs and MCP activity surfaces over canary-seeded data; grep logs, errors, and evidence for secret-shaped leakage; verify HMAC secrets and DSNs never appear in any output, error string, or committed file.
- Attack the operator surface: unauthenticated/unauthorized action attempts, missing actor/reason, cross-tenant refs, redrive of terminal/UNKNOWN work, resolve without evidence, cancel erasure (business rows + CONFIRMED effects must survive — verify, don't trust).

### 4. Spec fidelity (§20.1–20.13, §21–23, §26)
- Walk every §20 row and confirm the cited test proves THAT row (not an adjacent one). Call out citation drift precisely ("row X cites test Y, but Y asserts Z").
- Check the two non-PASS items are honestly scoped: §20.5 branch vacation (ADR-0019 — is static exclusion really airtight?) and rule-21 RLS deferral (is the trustee model accurately described, and is the pre-prod risk stated plainly?).
- Verify the "never misrepresent" rules: split-transaction recovery is never labeled atomic/single-transaction (grep the claim); slices never claim full conformance (NON-claims present where behavior is partial).

### 5. Test rigor and evidence honesty
- For each battery (B/C/D-01–D-04/OP/ACC/fx/acc/operator), judge: are the tests deterministic (barriers on observed state, no timing-dependent PASS)? Do kill tests prove the kill landed where claimed? Do negative tests fail for the asserted reason (not incidentally)? Is any assertion vacuous (e.g., tautological counts, tests that pass on empty setup)?
- Spot-check evidence logs against reality: pick at least 5 specific claims across `ap1-*.log` files and re-verify each by running the named test yourself.
- Check the delegated decisions (SG-1, D1/D5/D6, OD-1/OD-2, D3, D4/D-OP series): rationale present, alternatives genuinely rejected (not strawmen), consequences and residuals stated.

## Deliverable

Write your report to `plans/evidence/vision/ap1-adversarial-v1.md` (new file; do not modify existing evidence). Structure:

1. **Verdict table** — one row per review dimension (§1–5 above): PASS / FAIL / NOT VERIFIED, one line each.
2. **Findings** — numbered, each with: severity (Critical/Major/Minor), location (file:line), claim-or-code quoted, defect demonstrated (repro, interleaving, or command + observed output), and the §20/A/T-210 item it affects.
3. **Residual challenges** — any R-ACC item (or slice residual) you believe understates its risk, with your reasoning.
4. **Open questions** — worries without concrete triggers, clearly labeled as unproven.
5. **Commands run** — every suite/command you executed and its outcome, so the owner can reproduce.

Severity guide: Critical = data loss, corruption, duplication, tenant breach, or silent wrong-behavior reachable in production. Major = broken invariant, overstated PASS, or missing proof on a load-bearing claim. Minor = unclear docs, weak diagnostics, non-load-bearing gaps.

## Constraints

- Do not approve, merge, commit, push, deploy, or migrate anything. Do not modify frozen docs, ADRs, policy gates, or existing evidence.
- Do not invent failures: if an area holds up under attack, say PASS and move on. An adversarial review that finds nothing in a strong area is a successful review, not a failed one.
- Budget awareness: this is a large surface. Prioritize dimensions 1–3 (authorities, concurrency, security) over exhaustive re-verification of every §20 citation; sample dimension 4–5 intelligently and state your sampling.
- When finished, stop and report. Do not start implementing fixes — the owner decides dispositions.
