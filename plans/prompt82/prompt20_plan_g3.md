# Prompt20 execution plan — G3 Enforcement + Conformance (AGREED)

**Status:** Agreed via owner Q&A (2026-12-11). Execution starts only on a
separate owner "go" in build mode. This file is the plan record; Prompt20
(`plans/prompt82/prompt20.md`) remains the governing assignment.

## Decisions recorded (owner Q&A)

1. **Branch baseline:** Verify, then proceed. Fetch `origin`, verify reviewed
   G2 commit `6406f4d` ancestry in merge commit `0fef066` on `origin/main`,
   then execute G3 on the existing local `vision/v02-impl` at `6406f4d`.
   Stop-and-report only on genuine mismatch. No branch creation, switching,
   renaming, or rebase without separate explicit owner authorization.
2. **Plan recording:** This written plan file first; execution only after a
   subsequent owner go. No G3 code in the turn that writes this file.
3. **Registry home (G3-01):** Agent decides `policy/` vs `admit/` from
   dependency-direction/package-ownership analysis, documented in a G3-01
   design note in evidence. No owner pre-selection.
4. **Catalog scope (G3-08 / O-05):** Surviving mechanisms only. Absent
   capabilities are classified unsupported/deferred with named follow-up
   cards; no representative Miniapp implementation in G3 (G6 owns it).

## Verified starting point (2026-12-11, read-only checks)

- Local HEAD `6406f4d` (docs(prompt19): preserve narrow F-01 re-review
  report) on local `vision/v02-impl` — the reviewed G2 source commit.
- `origin/main` = `0fef0668d5c99e0e76b4493abcafdcd5f788ee78` (PR #14 merge);
  remote `vision/v02-impl` absent (ls-remote returns only main).
- Local `origin/main` ref is stale (pre-merge); the merge commit is not yet
  fetched locally. Preflight fetch + ancestry verification required.
- Preserved dirty items present and matching Prompt20 §2: `AGENTS_CONTAINER.md`
  modified, `CONTAINERS.md` untracked, `plans/prompt82/prompt19_post.md`
  untracked, gate-generated `plans/evidence/test-overhaul/localgate-*`
  artifacts. All excluded from G3 commits unless separately authorized.
  O-06 conversation transcript: excluded from unpublished history; never
  reintroduce.
- Both `plans/prompt82/miniapp-studio-v0.2.0-implementation-plan-v3.md` (the
  Prompt20-named governing plan) and `plans/prompt82/v3_plan.md` exist at
  81.4K. Preflight must diff-check identity before treating either as the
  card-text source; do not silently pick.

## Execution DAG (Prompt20 §5 baseline)

G3-01 → G3-03 → G3-07 → G3-08 → G3-02 → G3-05 → G3-04 → G3-06 → G3-09 →
G3-10. Adjust only when source inspection proves a dependency requires it;
record the actual graph and rationale in evidence/tracker. No V3 card scope
changes. A slice, design note, scaffold, or first green test is not card
completion; a card closes only on full acceptance evidence.

## Per-card loop (every card)

1. Record exact starting HEAD + relevant source state.
2. Inspect actual implementation/tests/package ownership before deciding
   anything is missing (Prompt20 §2.7).
3. Implement the complete card (see Prompt20 §3.x per card).
4. Tests narrow during implementation: focused tests for changed behavior,
   `-race` for concurrency-sensitive code, red-then-green regressions,
   mutation proofs for fail-closed/drift claims, affected-package PG18
   integration where DB/lifecycle contracts change. No `-count` inflation,
   no timeout concealment, no weakened assertions, no casual skip-pin edits.
   Reuse carried evidence only where code + contract unchanged; do not rerun
   G2 suites merely because G3 starts.
5. Inspect the complete diff.
6. Versioned evidence under `plans/evidence/v0-2-0-impl/` (stable per-card
   names + one integrated G3 evidence index at the end): exact commands,
   outputs, counts, exit codes, limitations, PASS/FAIL/SKIP/NOT RUN/CARRIED/
   BLOCKED labels. No skipped/unavailable gate presented as passed.
7. Update ONLY the canonical tracker
   `plans/miniapp-studio-v0.2.0/todo.md` (no prompt82/former-worktree copy
   sync; inspect `todo_plan.md` before any workflow change). Honest statuses:
   complete / complete-as-scoped / partial / deferred / blocked.
8. Focused local commit (explicit pathspecs; verify staged list excludes
   preserved dirt and unrelated work). Local commits authorized.
9. Auto-advance to the next unblocked card. No per-card owner approval.

## Card-specific commitments

- **G3-01:** One versioned machine-readable EX-01..EX-13 registry (home per
  Decision 3) carrying ID/version, invariant/purpose, LC stages, roles/
  targets, severity/guarantee, enforcement binding + authoritative layer,
  executable negative-test reference, Skill/doc reference, remediation,
  exception owner, rollout/tightening metadata. Bound to real enforcement,
  consumed by admission + generated Skills/docs; LC×EX and
  Twelve-Factor×EX matrices produced; schema/uniqueness/reference/version/
  digest/completeness validated; unknown/duplicate/malformed/unbound fail
  closed. One policy source of truth — no policy engine/service, no parallel
  registry, no duplicated semantics in the catalog. An entry without
  executable negative proof + real binding is never represented as enforced.
- **G3-02:** Skills generated deterministically from canonical API/policy/
  Capability/validator/version sources with digest-bound metadata + drift
  check in CI composition; examples compile against retained API v3 SDK.
  First inspect whether `mcp/skills.go` or a successor survives G0 removals;
  never reintroduce hosted MCP/coding-agent product. Skills are not a
  security boundary. No hand-maintained generated content.
- **G3-03:** Role/target extension preserving exactly Role 2a / Role 2b
  (UI/Edge = ingress/presentation only, no third role); EX-08 wired into
  registry + admission; incompatible/missing/unknown/forged/post-admission
  changes fail at the correct authoritative boundary; G1 identity/export
  contracts preserved; role×target matrix positive+negative tests.
- **G3-04:** Deterministic meta-tests + hermetic mutation fixtures proving
  gates fail on: lost enforcement binding, disappeared negative test, stale
  Skill/doc reference, digest change without regeneration, unknown policy
  reference, manifest divergence, missing generated artifact, removed
  composed check, malformed declaration, catalog/policy/Skill/template
  divergence. Clean-tree pass alone insufficient; mutations restored safely.
- **G3-05:** Provenance shape (build record → artifact identity → admission
  record bound to source snapshot + framework/policy/Capability identities →
  deployment provenance contract → audit evidence) via existing
  `admit/verify.go`, `derived.go`, `policy.go`, digest + T1 evidence
  mechanisms. Five tightening classes (`warn`, `block-new`,
  `rebuild-required`, `bounded-grandfather` with expiry, `revoke-stop`);
  no silent grandfathering; verification inseparable from immutable snapshot
  + contract digests. G3 establishes the contract only — G4/G6 own hosted
  deployment proof. No second verification authority/provenance service/
  mutable audit ledger.
- **G3-06:** Conformance families (restart/recovery, fencing/stale-owner,
  lease/concurrency, residue/cleanup, egress per target via fakes,
  credential-rotation races/failure windows, upgrade/compatibility,
  Capability positive/negative, API v3 admission/derived behavior, runtime
  obligations static checks cannot prove) on existing harnesses/fakes —
  no new container manager or DB lane; `AGENTS_CONTAINER.md` exact; each
  test states what it proves/cannot prove; hosted = NOT RUN.
- **G3-07:** Full API v3 authoring/admission: SDK discovery/scaffold from
  actual signatures (`sdk/sdk.go`, `sites.go`, `task.go` — no invented API),
  import-aware extraction hardening (`admit/v3register.go`; malformed/
  dynamic/ambiguous/aliased/unparseable denied), all `v3rules.go` families,
  derived-vs-`miniapp.json` fail-closed comparison, snapshot+identity-bound
  Verify, explicit runtime-policy obligations, located diagnostics, compiled
  positive + negative fixtures (private imports, 2a DB access, raw provider
  access, unknown Capability/version, declaration-without-grant, dynamic
  refs, LogicalKey mutation, manifest mismatch, malformed registration,
  Class A provider use, unsupported target, uncertain-op bypassing Effect,
  stale callback, altered policy/Skill/catalog binding) — each failing at
  its named authoritative layer. Static analysis claims bounded honestly;
  no rule/boundary/K1–K8 weakening as workaround.
- **G3-08:** Eight-area catalog (Foundation, Database, Background execution,
  Security, Infrastructure, Execution, Observability, DX) over Layers 1/2/3
  built from surviving code/APIs (Decision 4 honesty rules apply). Every
  item: stable name/purpose, layer, responsibility, surviving implementation,
  owner package/API, role/target compatibility, policy IDs/digests + LC
  stages, Effect semantics, lifecycle/deadline/cancel/cleanup/restart,
  conformance + negative proofs, status/evidence/card. Unknown/unsupported
  IDs/versions fail closed; declarations never become grants; no plugin
  discovery/marketplace; no item marked supported without real
  implementation + policy binding + executable negative proof.
- **G3-09:** `framework-contract/v0.2.0.json` generated (not hand-duplicated)
  from canonical sources with defined hashed bytes/digest representation
  (no self-referential hashing); module/export/API/package/role/dependency
  snapshots; discovery responses (if retained) are manifest projections.
  `task framework:check` composes existing checks (dev/policy/kernel/sdk/
  admission/catalog/drift/integrity/provenance/PG18-applicable) without
  becoming a second policy engine or duplicating test logic; fails on
  missing checks/bindings/proofs/schemas/digests/snapshots/artifacts;
  mutation proof included. Manifest/snapshots are release-contract
  *candidates* — final freeze is G6 owner-approved, never claimed in G3.
- **G3-10:** Versioned eight-criterion Growth Gate proposal template
  (generic responsibility; multi-Miniapp/cross-cutting evidence; existing-
  mechanism search; minimal surface + exclusions; authority/roles/
  credentials/targets/enforcement/proof; correct placement; versioning/
  compat/migration/rollback/tightening; complete implementation incl.
  Skills/enforcement/tests/evidence/framework-check). ADR/plan/owner path
  required for public-contract/Capability/dependency/provider/target/arch
  expansion. Deterministic negative drift tests. Governance contract only —
  no policy service, semantic approval engine, or runtime authz mechanism;
  agents never self-approve expansion.

## Integration chain (Prompt20 §4)

Canonical sources → EX registry → role/target + API v3 contracts →
source-derived admission → immutable-snapshot verification → Capability
catalog → generated Skills/docs → provenance → conformance →
`framework:check`. One registry, one catalog source, one manifest. No
parallel registry, duplicated semantics, plugin system, queue/scheduler,
policy engine, third role, DB adapter, or Kernel primitive. ADR-0017 A–E
applied to every abstraction; gaps routed via Growth Gate, never bypassed.

## Acceptance boundary (after G3-10)

Run `task framework:check` to completion + prescribed full gates it does not
compose + relevant local PG18 gates where G3 touched DB/runtime contracts +
complete conformance matrix + meta-test/negative-fixture verification +
clean managed-container inventory. Exact counts/commands/exit codes/
classifications reported. Live Neon/Fly/provider: NOT RUN / OWNER ACTION.

## Post-G3 checkpoint (mandatory stop)

Freeze stable local snapshot; record G2 base SHA, G3 head SHA, ancestry,
full range; assemble the §9 evidence packet (changed files, per-card
mapping, EX traceability, EX-08 matrix, admission coverage, snapshot proof,
catalog inventory, Skills/drift, provenance/tightening, conformance,
manifest/snapshots, framework:check, Growth Gate/mutations, test evidence,
residuals/owner actions); author narrow independent review prompt; request
review; bounded findings fixed autonomously + focused re-review only;
structural blocker → preserve worktree + report exact conflict. **Stop
there. No G4 until checkpoint approved.** No broad review per card.

## Carry-forwards (no G2 reopening without concrete regression evidence)

- O-01 broker hardening → tracked owner (broker hardening slice when
  scheduled; not a G3 blocker).
- O-02 receipt authority taxonomy → future governance decision.
- O-04 TB policy-v2 docs/approval → G5-03/G5-07 owner track.
- O-05 zero prod Capability impls → G3-08 honest classification (Decision 4)
  + G6 representative-Miniapp acceptance.
- O-06 transcript excluded from unpublished history → never reintroduce.
- O-07 runtime dependencies → G3-09 manifest snapshot.
- V3 header/status wording inconsistency → document exact provenance
  (`v3-adoption-v1.log`), route correction via versioned process preferably
  G5; do not silently rewrite V3; must not block G3.

## Hard boundaries (unchanged)

No push, PR (if it needs unapproved branch ops), merge, branch
create/switch/rename/rebase, tag/release, live Neon/Fly/credential ops,
production DB changes, or V3/ADR/role/Kernel/provider/product-direction
changes. Never reset/clean/stash/overwrite/discard the worktree. Stop only
at: post-G3 checkpoint, genuine structural blocker, or owner-controlled
action. Complete all ten cards; do not stop after G3-01 or request another
prompt to continue.
