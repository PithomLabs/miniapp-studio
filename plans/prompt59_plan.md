# Prompt59 Execution Plan — Kernel/Userland v3 → v4 Revision

**Objective:** revise `plans/kernel-userland-architecture-plan-v3.md`
into `plans/kernel-userland-architecture-plan-v4.md` per prompt59:
a scope correction keeping the kernel on core platform authority and
pushing integration design to Miniapp implementation. **This plan
authorizes nothing beyond itself; v4 drafting starts only on owner
GO.** Design-only throughout; no code, migrations, live ops, commits,
or pushes at any stage.

## 1. Inputs (status)

- v1 (475 lines), v2 (149), v3 (185): **read in full** during the
  adversarial review.
- `plans/adv_review_kernel_userland_connectors.md` (333 lines):
  **read in full** (authored this session; ten demands A1–H3 §"What
  would have to be true").
- Repo ground truth: partial recon done (below); full citation pass
  is step P1 — v4 must cite only contracts verified in-tree, never
  invented responsibilities (prompt59 §5).

## 2. Repo ground-truth checklist (P1)

Confirm and cite exact paths before drafting; if a responsibility has
no in-tree anchor, v4 must present it as a to-be-built kernel
contract (explicitly marked), not as existing:

- Identity/tenancy: `server/middleware.go:TenantOf`,
  `store/tenant.go:TenantOf`, RLS `app.tenant_id` policies.
- Approval ceremony: `approve/` (`approve.go`, `review.go`,
  `owner.go`); approval command envelope `envelope/command.go`.
- Revocation pattern: `broker/store.go:Revoke` (+ `markRevoked`
  versioning); credential state model.
- Audit trail: `receipts/`; journal `orch/` (leases/journal/outbox).
- Lifecycle authz: `fly/lifecycle.go` (G13 single controller);
  Sprite provisioning surfaces.
- Grants: v1 §6.3 grant record is PROPOSED (verify no existing
  Miniapp-capability grant table — if one exists, cite it; else v4
  specifies it as new kernel schema).
- Legacy-path check (prompt59 §3 ¶7): grep for duplicate kernel
  authorization paths (e.g. operator checks vs grant checks,
  session vs token paths). Outcome honestly TBD: sunset section if
  found, N/A-with-reason if not. Do not invent one.

## 3. Section-by-section revision map (P2 — the v4 draft)

v4 §§1–10 per prompt59 §4, sourced as follows (cut vs carry):

1. Purpose/scope/decision ← prompt59 §1 verbatim + v3 §0 context.
   One paragraph: why v4 exists (scope correction, not redesign).
2. Kernel responsibilities/non-responsibilities ← prompt59 §1 lists
   (binding); each responsibility cites its P1 anchor or is marked
   to-be-built. Non-responsibilities listed with the userland owner.
3. Core contracts (identity, tenancy, authorization, grants,
   admission, lifecycle) ← carried from v1 §6.3/§9 + v2 §4 rows
   that are already kernel-side; PURGED of connector/account/endpoint
   specifics (those move to §7 as deferred obligations, never
   re-specified).
4. Trust boundaries/guarantees ← prompt59 §2 (kernel enforces only
   what passes its boundary) + v2 §4 table **reduced to kernel rows**
   (Fly-enforced rows deleted, not rewritten).
5. Revocation/freshness/audit (kernel scope) ← prompt59 §3
   principles: durable deny of kernel-authorized actions without
   provider availability; freshness bounds for kernel decisions;
   server-side audit path. Explicit non-claim: no promise about live
   Miniapp external access (userland obligation, §7).
6. Kernel independence ← structural proof: §§1–5 must read
   coherently with zero connector/Composio references; state the
   all-no scenario as the base case.
7. Userland boundary + deferred obligations ← the mirror image:
   every cut connector topic listed with its required proof
   (non-bypassable execution, corroborated receipts, canaries,
   quotas, test-call contracts, refresh mechanics). Deferred =
   open, never resolved-bytes.
8. Demand-disposition matrix ← §4 below, all ten demands.
9. Acceptance + future-design conditions ← v1 §17 kernel-applicable
   gates only (reworded); conditions the Miniapp design must meet.
10. Carry-forward ← v1 §§1–4 evidence, v2 discovery-model
    correction (as historical context for §7, not kernel content),
    v3 honesty fixes preserved as rationale.

Explicit bans while drafting: no Fly labels, no
connection-per-operation, no Composio options, no broker/proxy
design, no endpoint/egress policy, no canary/test-call/quota design
anywhere in §§1–6/9 (a single grep for `label|composio|endpoint|
canary|quota|egress|Discover\(|Invoke\(` outside §7/§10 must return
only "deferred to Miniapp implementation" sentences).

## 4. Proposed demand dispositions (for correction before drafting)

| # | Demand | Proposed class | v4 handling |
|---|---|---|---|
| 1 | Enforcement canary | Miniapp impl | v4 requires tests/verification for kernel invariants only; connector canaries deferred with proof obligation (§7). |
| 2 | Outage-proof revocation + reconcile-most-restrictive | Split | Kernel: durable deny of kernel-authorized actions/admissions without provider (§5). Fly-policy writer, drift job, reconcile direction: userland (Studio must not own Fly config per §1). |
| 3 | Label issuance authority | Split | Kernel: platform identity + tenant binding issuance. Fly-label mapping non-spoofability: userland proof obligation. |
| 4 | Receipt corroboration | Split | Kernel: server-side audit of kernel decisions (existing receipts/journal path). Miniapp receipts labeled self-reported telemetry; corroboration design deferred. |
| 5 | Quotas/budgets | Split | Kernel: platform admission/resource governance (cite existing). Provider quotas/spend: userland. |
| 6 | All-no base case | Kernel | v4 §§1–6 demonstrably connector-free; integrations are optional consumers (§6). |
| 7 | Legacy sunset | TBD by P1 evidence | Sunset requirements if duplicate kernel paths found; else N/A with reason. Never invented. |
| 8 | Forced-update/staleness | Split | Kernel: freshness bounds + revocation guarantees for kernel decisions. Runtime refresh mechanics: userland. |
| 9 | Test-call safety | Miniapp impl | Provider test-call contracts deferred wholesale; kernel grant may carry opaque verification-evidence refs (no semantics). |
| 10 | Rename a gateway | Kernel | v4 uses unambiguous Studio-core names; introduces no gateway architecture. |

Plus: W2 Box 200→403 characterized in §7 as availability/
compatibility + enforcement-stability concern (NOT unauthorized
access); operational mitigation assigned to userland.

## 5. Verification gates (P3, before reporting done)

- G1: v1/v2/v3 byte-identical (sha256 before/after).
- G2: `git status` shows exactly one new file
  (`plans/kernel-userland-architecture-plan-v4.md`); no code,
  migration, config, or other-doc diffs.
- G3: structure checklist — all ten prompt59 §4 sections present.
- G4: banned-content grep (§3 above) clean outside §7/§10.
- G5: all ten demands appear in §8 with a class + handling; no
  demand marked resolved unless its kernel half is specified.
- G6: "deferred" items carry proof obligations, never imply
  resolution (re-read §7 against prompt59 §5 line by line).

## 6. Risks and watch-outs

- Smuggling connector design into §7 detail (mitigation: G4 + the
  rule "name the proof, never the mechanism").
- Over-correcting into a kernel so thin it guarantees nothing
  (mitigation: §5 must contain falsifiable guarantees — deny
  semantics, freshness bounds, audit completeness — each testable).
- Legacy-path invention pressure (mitigation: P1 evidence rule).
- Another review cycle (mitigation: v4 is terminal for this track;
  further work belongs to Miniapp implementation design).

## 7. Deliverable and report

`plans/kernel-userland-architecture-plan-v4.md` + prompt59 §6
completion report (line count, boundary, per-demand handling,
unresolved invariants, v1–v3 unchanged confirmation, no-state-
modified confirmation). Then stop; no implementation, no follow-up
reviews from this track.
