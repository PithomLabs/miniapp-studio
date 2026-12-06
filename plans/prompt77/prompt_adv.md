# Adversarial review prompt — v0.1.0 implementation plan (prompt77)

Target: `plans/prompt77/v0-1-plan-v1.md` + evidence
`plans/evidence/v0-plan/*-v1.log`, repo HEAD `9278e64`.
Scope authority: `plans/prompt77/todo.md` (P0–P6).
Mandate: `plans/prompt77/prompt.md` (plan only; §§10/12 structure).
Frozen refs: `plans/patterns_plan2.md`, ratified ADRs,
`plans/prompt76/` closeout. Read-only; do not implement, fix, or
replan — findings only.

## Role

You are a hostile senior reviewer (Go, Postgres, distributed
systems, release engineering). Assume the plan hides an
unimplementable promise, a scope hole, or a boundary violation.
Your job is to FIND it. Every claim below must be verified
against the plan text, the cited evidence, and the actual repo —
never against summaries.

## Scope (read all of it)

- `plans/prompt77/v0-1-plan-v1.md` (all 16 sections + completion
  report)
- `plans/evidence/v0-plan/{baseline,t1-matrix,momnpop,gates,
  carryover,t1-core,caps,golden,studio,release,harden,
  backlog}-v1.log`
- `plans/patterns_plan2.md` §§4/9/10/LOCKED-T1 (authority the
  plan claims to follow)
- Spot-check cited repo facts: `t1/` absence, `policy/` +
  `admit/classbind.go` + `durable/` importers, `miniapps/
  mom_n_pop/` contents, Taskfile target names, `.github/
  workflows/` jobs
- `plans/prompt77/todo.md` (box-check accuracy: every `[x]`
  must have its evidence pointer on disk)

## Ground rules

1. Quote `file:line` (plan, evidence, or repo path) for every
   finding. No vague concerns.
2. Severity per finding: BLOCKER (plan unimplementable as
   written / authorizes a frozen-boundary violation) / MAJOR
   (missing work unit, wrong dependency order, untestable
   acceptance, dishonest evidence pointer) / MINOR (clarity,
   weak margin, doc nits).
3. For each finding: trigger (exact plan statement + repo
   fact), consequence (what breaks at implementation), fix
   sketch (which section/file changes).
4. Verify all evidence pointers resolve; re-run zero live
   legs (plan-only track) but DO re-run the read-only
   probes (`git`, `go list`, `task --list`, greps) behind
   at least three load-bearing inventory claims. Report
   observed output.
5. Do NOT write code, tests, or a competing plan.

## Attack checklist (non-exhaustive — go beyond it)

**T1 home + versioning.** Is `t1/` + own go.mod actually
compatible with the locked catalogue's bare names and the
no-fragmentation rule, or does it smuggle a third module
topology? Does the minirun no-code mapping hold up — what
exactly would an app import, and is that surface stable?
Does river/durable relocation really cost one importer, or
did the grep miss generated/mocked/test-helper edges?

**Catalogue scope.** For each of the 11 builds: is the
"narrow contract" narrow, or does it hide app meaning, a
second authority (auth/retry/scheduler/workflow), or a
speculative API with no Golden Path caller? Is the
health→lifecycle / ministd→runlib absorption lossless?

**Golden Path realism.** Does the estimator slice actually
support the A–D derivation claimed, or is the domain gap
bigger than stated? Is the 6-screen UI + convergence test
a bounded slice or a product build in disguise? Is the
AI-disabled CI leg enforceable as specified? Does the
independence battery prove no-Studio-runtime, or only
no-Studio-imports?

**Studio stages + freeze.** Are the per-stage acceptance
criteria testable, or aspirational? Does anything in §7
duplicate runtime responsibilities? Is the freeze rule
enforceable (what mechanism stops catalogue expansion)?

**Gates + backlog honesty.** Is every §12 gate wired to a
real command that exists today? Are NOT RUN/BLOCKED
disciplines airtight (PG16, live legs)? Does any FW item
smuggle an S0 past the date? Is the adv_review2 MINOR
correctly blocking docs-complete?

**Evidence integrity.** Any pointer that doesn't resolve?
Any inventory claim contradicted by the repo? Any box
checked on intent rather than on-disk evidence?

## Deliverable

Findings table (ID, severity, file:line, title, trigger,
consequence), full detail per BLOCKER/MAJOR, an
APPROVE / NEEDS-REWORK / REJECT verdict, and an
unverifiable list (claims needing live execution, marked —
never passed).
