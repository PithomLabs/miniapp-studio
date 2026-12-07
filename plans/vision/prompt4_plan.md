# Execution plan for `plans/vision/prompt4.md` (P0–P6)

**Status:** PLAN ONLY — no implementation until owner
approves this plan. This is an execution-sequencing plan,
not a re-review: it maps prompt4's P0–P6 onto the approved
plan2 work items, defines gates/evidence/labeling, and
names the few genuine decision points. It introduces no
new requirements and reopens no frozen decisions.

## 0. Pre-verification (done, read-only)

| Fact | Result |
|---|---|
| plan2 Phase 1–4 items | V2P1-01–10, V2P2-01–08, V2P3-01–08, V2P4-01–08 all specified; `todo.md` already tracks them — no new tracker |
| Frozen API v3 | `plans/interface_consolidated_v3.md` (1921 lines); P2 admission implements its §3.3 |
| SG-1 / OD-1 / OD-2 requirements | NO dedicated requirements doc exists — referenced only as gates (plan2 §Phase 6, vision2.2 §14.4/§15). P4/P5 must first establish what the gates require (see §4) |
| Mom n Pop state | Substantial estimator app (own go.mod: lead, pricing, worker, server, persist); no API v3 class structure yet — P3 maps, not replaces |
| Prompt3 side effects on P0 evidence | prompt3 changed `mcp/framework.go` (Policies value) + both skills after V2P0-06/07/12 evidence was filed; mcp suite re-ran green post-change (7/7 harness + full suite) |

## 1. Execution mapping

| Priority | plan2 items + new work | Owner-deferred within |
|---|---|---|
| P0 foundation check | Reconcile V2P0-01–12 + V2P0-14 files-vs-evidence; record post-prompt3 mcp green as current proof; complete any missing agent-owned scrap (none expected) | V2P0-13 stays pending; Phase 0 labeled "agent-complete, owner-gated" |
| P1 authority workflow | V2P1-01–09 in dependency order (workspace → intent → plan → approval/O1-WebAuthn → state/resume → skills → budget → dry-run → red-team) | V2P1-10 stays pending; Phase 1 labeled accordingly |
| P2 API v3 + security (highest) | V2P2-01–05 in MANDATORY order (admission → derived-contract → Verify@admit/ → code.register → validate.run/details); untrusted execution in disposable sandboxes/Sprites per O2 matrix | None in 01–05; V2P2-06–08 ride with P3 |
| P3 Class A/B + Mom n Pop | V2P2-06 (generic A template + SDK) → V2P2-07 (A golden) → V2P3-01 (B jobs) → Mom n Pop A then B through the full Studio process; corpus stays a regression suite | V2P2-08, V2P3-07/08 stay pending |
| P4 Class C | SG-1 requirement ADR → proof vs frozen Kernel/T1 (`minirun` Batch/CursorStore authoritative) → Class C surface → real Mom n Pop Batch. Unprovable → STOP + escalate (prompt4 §6) | Credential/prod steps as they arise |
| P5 Class D | OD-1/OD-2 requirement ADR → replay-history + tx-participation proofs on the PG-native path → Class D API → real Mom n Pop workflow. Unprovable → STOP + escalate | Same |
| P6 A–D closeout | Coherent Mom n Pop A–D + full §9 closeout report (7 statuses + blockers) | All deferred owners listed; no phase marked complete while gated |

Out of scope for this mandate: V2P3-02–06 (PR/promotion/provision/deploy/handoff) except as P3/P6 dependencies require — flag: plan2 sequences these in Phase 3 BEFORE golden runs; prompt4's P3–P6 need PR/deploy only at P6 evidence time. Recommendation: implement V2P3-02–06 in Phase-3 order when P3 reaches them (they are agent-owned except 07/08), but do not let them delay P2 or the A/B demonstrations.

## 2. Gates and evidence (per priority)

- Every work item: §6 work loop (read → root-cause →
  smallest durable fix → regression tests → narrow suite
  → broader gates if shared contracts touched →
  evidence → todo update).
- Evidence: `plans/evidence/vision/<stem>-vN.log|.md`,
  append-only; statuses PASS/FAIL/UNPROVEN/UNRUN/STALE/
  BLOCKED, honestly applied (§8).
- Phase-boundary reports per §9 (agent-done, remaining,
  deferred owners, gates, test results, next critical
  task) with autonomous continuation — no routine
  approval pauses.
- Phase verdicts never "complete" while owner acceptance
  or technical proofs are outstanding (§2 rule 7).

## 3. Dependencies / critical path

P0 → P1 (workspace/intent/plan/approval before anything
consumes them) → P2 (validators before templates/generation,
strict) → P3 (A template → A golden → B → Mom n Pop A/B)
→ P4 (SG-1 ADR → proof → C) → P5 (OD ADR → proofs → D) →
P6. Largely serial by design; no parallel tracks (one
checkout, shared contracts).

## 4. Genuine decision points

1. **SG-1 / OD-1 / OD-2 requirement ADRs.** No
   requirements doc exists, so P4/P5 cannot "prove"
   against nothing. Agent drafts short requirement ADRs
   from vision2.2 §14.4/§15 + frozen Kernel/T1
   interfaces as the first P4/P5 step; each needs owner
   ratification BEFORE its proof implementation starts
   (consequential architectural decisions — the honest
   approval points in this mandate).
2. **P2 sandbox backend.** O2 forbids the local host for
   untrusted code; Sprite execution needs deferred Fly
   credentials. Approach: sandbox abstraction with a
   locally-provable disposable backend now + Sprite
   backend behind the credential grant, labeled
   honestly. Reversible; proceed without asking.
3. **Mom n Pop class mapping.** Agent inspects at P3 and
   picks the smallest legitimate A/B/C/D slices.
   Reversible; proceed without asking.

## 5. Boundaries (prompt4 §4/§5/§7 + standing)

- Frozen: API v3, T1, K1–K8 (no K9), minirun/K5–K8
  authority, River-as-delivery, PG-native Class D path,
  T0 authorization, human GitHub merge, exact-digest
  acceptance, fail-closed unknowns.
- ADR-0017 throughout: no domain logic in Studio, no
  one-Miniapp features in core, generic templates.
- Owner rules: never impersonate/approve/merge/deploy;
  never touch owner MCP config or credentials; owner
  tasks stay visible + pending.
- Zero-CLI/Taskfile-first; single `todo.md`; secrets
  redacted; dirty/untracked owner work preserved; no
  reset/clean/stash/broad staging.
- **No commit, push, merge, tag, release, or deploy**
  without separate authorization (§7).

## 6. Open questions (with recommendations)

1. P0 reconciliation depth — recommend files-vs-evidence
   reconciliation with NO re-execution of proven work,
   except the already-recorded post-prompt3 mcp green.
   Any other re-run needs a concrete reason (tree
   changed under the evidence).
2. Requirement-ADR ratification gates (§4.1) — recommend
   owner ratifies each of the SG-1 / OD-1·OD-2 ADRs
   before its proof implementation; this is the only
   planned approval pause inside P0–P6.

End of `prompt4_plan.md` v1.
