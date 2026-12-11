# Scoped Adversarial Review — G2-02 Design Amendment (N-01/N-02) and Standing Mandate Adoption

## 1. Review role

You are an independent senior Go security, runtime, and framework-architecture reviewer.

Conduct a skeptical, evidence-driven, **read-only** adversarial review of two bounded artifacts:

1. the standing-mandate adoption in `AGENTS.md` / `AGENTS_ZERO_CLI.md`, and
2. the amendment to the G2-02 design (`plans/prompt82/g2-02-design.md`) resolving findings N-01 and N-02 from `plans/prompt82/adv_review_prompt10.md`, plus the recorded N-06 prerequisite.

You are not the implementation agent. Assume the amendment's claims may be inaccurate or incomplete. Verify every material claim from source code, commit history, and reproducible evidence — never from the design text's own assertions.

Do not modify source code, tests, plans, ADRs, Taskfiles, trackers, or existing evidence. Do not fix findings. Do not create commits or push changes. You may run tests/static checks and create a separate review report artifact if permitted by repository conventions. Preserve the worktree exactly as you found it.

The objective is to identify genuine defects in the amendment — not to generate hypothetical concerns, and not to re-litigate accepted work.

---

## 2. Review baseline

Establish independently (do not trust this prompt's values):

- Repository root, origin, current branch, HEAD.
- Whether commits `deb5528` (mandate) and `538b6ce` (design amendment) exist, their ordering, and that the diff `e9b013b..538b6ce` is exactly: `AGENTS.md`, `AGENTS_ZERO_CLI.md`, `plans/prompt82/g2-02-design.md`, and two evidence logs (`prompt11-mandate-v1.log`, `g2-02-amendment-v1.log`) — no code files.
- Worktree/index cleanliness; untracked files (expected pre-existing dirt: `localgate-*` evidence dirs, several untracked `plans/prompt82/*` inputs including `prompt9_imp.md`, a duplicate V3 copy). Identify any other divergence.

Read: all applicable `AGENTS*.md`; `plans/prompt82/adv_review_prompt10.md` (findings N-01…N-06 — your starting hypotheses); `plans/prompt82/prompt11.md` (mandate source text, §§4–5, I); the amended design (whole document, with attention to amended §§B, C.1–C.3, C.5, D, E rows 5–8, F, G, H, I); evidence logs `prompt11-mandate-v1.log` and `g2-02-amendment-v1.log`; V3 §12/`prompt4.md` C4 texts only if needed to check an amended claim.

The canonical tracker lives in the main worktree (`plans/miniapp-studio-v0.2.0/todo.md`, untracked there). Inspect read-only only if needed; do not modify it.

---

## 3. Scope and boundaries

Review ONLY:

1. **Mandate adoption diff** — `AGENTS.md` §6 (new standing mandate) + §7 commits bullet; `AGENTS_ZERO_CLI.md` §5 exception line. Questions: does any edit weaken an invariant/prohibition? Do stop conditions, checkpoint list, commit authorization, and G6 scope match the owner-approved prompt11 text? Any internal contradiction with §§1–5, `AGENTS_GUIDELINES.md`, or `AGENTS_TODO.md`?
2. **N-01 amendment correctness** — per-send Mint/Consume placement inside `oneProviderTry` vs actual `runtime/fx/fx.go` (`Execute` order, `dispatchGate`, `runAttemptLoop`, F-02 re-call gate, retention gate, `oneProviderTry` gates, `tryRetryable` semantics).
3. **Crash windows** — the three-row table and the "`Consume` is never journal proof" invariant, checked against journal/authz evidence model (`kernel/journal`, `minirun`, fx attempt evidence markers).
4. **N-02 amendment correctness** — derivation pinning (`call.Cap.Ref().ID`, `call.CapID` consistency, `call.Decl.Name`, provider/target engine-side binding or fail-closed, `tenantctx`) vs actual `Call` struct, `checkUses`/`checkDecl`, `sdk.CapabilityDeclaration` fields, `fx.NewConn` construction.
5. **N-06 prerequisite** — is it recorded bindingly enough that the implementation card cannot silently skip it?
6. **Regression check** — confirm the diff is docs-only and no accepted prompt10/R-item verdict is contradicted.

Explicitly out of scope: re-reviewing R-01…R-06 (accepted in adv_review_prompt10); re-reviewing unamended design sections (§0, §A, §C.4 mapping substance, §H card ownership) except where an amendment touches them; reviewing any G2-02 *implementation* (none exists); hosted Neon/Fly (owner-terminal only); Capability System / Kernel / API v3 at large.

Implementation authorization posture: this review is the prompt11 §6.3 focused checkpoint for G2-02. Your verdict determines whether implementation may proceed automatically under the standing mandate.

---

## 4. N-01 — Ordering: Mint/Consume inside `oneProviderTry`

**Amendment claim:** `dispatchGate` claims once at `Execute` entry (`fx.go:215`); Mint+Consume happen inside `oneProviderTry` (`fx.go:583`) after `nextAttemptSeq` (589), `AuthorizeAttempt` (596), and budget (611), immediately before `Cap.Call` (616), once per send. Redelivery: reconciled-NotApplied → fresh lease; held → no re-Mint; `tryRetryable` second try → fresh Mint (prior try ended in definitive NotApplied, `fx.go:619-622`).

Adversarial questions:

- Is the claimed `fx.go` order exact? Any gate between budget and `Cap.Call` the amendment ignores (limits, restore, panic recovery, result-size/shape checks — note which run post-send)?
- Does per-send Mint break the F-02 re-call gate or retention gate in any mode (`NoProviderIdempotency`, finite retention)? Specifically: crash-after-Mint-before-send — does F-02 really govern as the design states, or can a fresh-seq Mint on redelivery bypass a possible-prior-send prohibition?
- `tryRetryable` only after definitive NotApplied — verify no other path reaches a second try (loop structure, `retry.Runner` classes). Lease-reuse or double-Mint path remaining?
- Seq uniqueness: `nextAttemptSeq` derives from journal depth — collision/race semantics under concurrent redelivery of the same Effect stated accurately?
- `intentHash` including seq: does any other consumer of `intentHash` (broker Consume re-check) break under per-send values?

## 5. Crash windows and the Consume invariant

**Amendment claim:** (a) Mint-not-consumed → lease expires unused, no provider send via that lease, F-02/journal govern; (b) consumed-unconfirmed → hold Unknown, no auto-Mint/redispatch; (c) may-have-reached → Unknown, reconcile first. `Consume` proves authorization-to-send only — never journal evidence of contact or non-contact.

Adversarial questions:

- Row (a): is "no provider send occurred via this lease" airtight given Mint returns the token to fx memory before Consume — could any path send without Consume succeeding (injection ordering)?
- Does the journal/authz model actually support the stated evidence roles (authz attempt row vs lease row vs journal ATTEMPTING)? Find a crash point the table misclassifies, if any (e.g., between `AuthorizeAttempt` row write and Mint; between Consume commit and `Cap.Call`; after provider send before journal decide).
- Lease expiry semantics: verify `broker_leases` TTL/single-use mechanics in `broker/store.go` support "expires unused, no cleanup job" as stated.

## 6. N-02 — Authoritative derivation pinning

**Amendment claim:** `CapabilityID := call.Cap.Ref().ID` canonical (existing budget scope `fx.go:611`, `checkUses` authority `fx.go:718-729`); `call.CapID` must match when present, else fail closed; `Operation := call.Decl.Name`; provider/target only from approved engine-side binding (`fx.NewConn`, `sdk/refs.go:150-159`) else fail closed with descriptor semantics deferred to G2-08; tenant/principal from `tenantctx` (`fx.go:175-178`); no request-supplied security identifiers.

Adversarial questions:

- Does `Capability.Ref()` exist with `ID` as claimed (`sdk` interface)? Any path where `Ref().ID` is attacker-influenced (registration, `BindCapability` at `runtime/execb/execb.go:172`)?
- `CapID` consistency: where is `CapID` consumed (`envelopeResponse`, `fx.go:648`)? Is an entry-point check feasible without breaking bare-driver tests (empty CapID)? Any second authority left standing?
- `CapabilityDeclaration` truly lacks provider/target (`sdk/refs.go:141-148`)? Is "approved engine-side binding" a real, locatable mechanism today (Conn construction/config), or vapor the amendment hides behind? If the latter, is fail-closed-to-G2-08 honestly stated?
- Remaining substitution surface: any dimension (tenant, principal, provider, capability, operation, target, connection, grant) still settable from `Call.Req` payload or host free strings under the amended text?
- §E rows 5–8 mechanisms now match the pinning? Any row still unenforceable as written?

## 7. Mandate adoption diff

Adversarial questions:

- Diff `AGENTS.md` §6/§7 and `AGENTS_ZERO_CLI.md` §5 against prompt11 §§5+I: anything material dropped, added, or weakened? (Commit authorization scope; push/merge/release/live prohibitions; checkpoint list; stop conditions; G6 non-owner scope; "entire V3" scope clause.)
- Any contradiction with untouched `AGENTS.md` §§1–5 (e.g., precedence line, kernel freeze, PG18 gates, evidence rules) or with `AGENTS_GUIDELINES.md`/`AGENTS_TODO.md` that the amendment notes fail to reconcile?
- Does the mandate text accidentally authorize anything prompt11 forbids (live ops, frozen-doc edits, architecture changes, per-card owner prompts as default)?

## 8. N-06 prerequisite recording

- Is N-06/O-02 recorded as a *binding* implementation prerequisite (§H/§I/§G leg) such that the impl card cannot claim completion without it? Or is it still sentence-level tracking?
- Verify the hole still exists in code as described (`LoadSpec` nil keys → `rejectUnknown` no-op) — cite lines. (Fix itself is impl-card scope; do not judge its absence now.)

## 9. Evidence honesty

- Verify `g2-02-amendment-v1.log` claims: citations exact at HEAD? "docs-only diff" true? Any claim of tested behavior for what is only designed?
- Verify `prompt11-mandate-v1.log` invariant spot-checks.

---

## 10. Deliverable shape

A single review report (file it where repository conventions put such reviews, e.g. `plans/prompt82/adv_review_prompt12.md`, or return in chat if filing is not permitted):

- **Review identity:** repo, branch, HEAD, commits reviewed, worktree condition, date.
- **Verdict:** `APPROVE` (implementation may proceed automatically under the mandate) / `PASS WITH REMEDIATIONS` (bounded, enumerated — implementation proceeds after fixes, or amend-first if you judge so, with reasons) / `NEEDS REWORK` / `BLOCKER` (structural — implementation must not proceed; state the precise conflict). Judge severity by whether a defect could compromise credential custody, binding integrity, or the mandate's authority boundaries — not by document perfection.
- **Findings table:** ID, severity (BLOCKER/MAJOR/MINOR/OBSERVATION), area, one-line finding.
- **Detail per finding:** claim vs verified source (`file:line`), failure scenario, minimal correction.
- **Gate results:** exact commands run with PASS/FAIL/SKIP/NOT RUN labels (docs-only diff — carried greens must be labeled carried, never re-claimed as run).
- **Unverifiable list:** anything you could not check and why.

Do not repeat prompt10's full review. If N-01/N-02 are genuinely resolved and the mandate diff is sound, say so plainly and approve.
