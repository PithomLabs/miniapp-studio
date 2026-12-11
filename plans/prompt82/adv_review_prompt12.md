# Scoped Adversarial Review — G2-02 Design Amendment (N-01/N-02) & Standing Mandate Adoption (prompt12)

**Role:** independent reviewer, read-only. **Date:** 2026-12-11.

## Review identity

- Repo: `/home/chaschel/Documents/go/worktrees/studio-v02-impl`, origin `https://github.com/PithomLabs/miniapp-studio`
- Branch: `vision/v02-impl`; HEAD `669fdb6` (`docs(prompt11): focused G2-02 amendment review prompt`)
- Commits reviewed: `deb5528` (mandate, parent `e9b013b`) → `538b6ce` (design amendment, parent `deb5528`). Range `e9b013b..538b6ce` is exactly 5 files: `AGENTS.md`, `AGENTS_ZERO_CLI.md`, `plans/prompt82/g2-02-design.md`, `plans/evidence/v0-2-0-impl/prompt11-mandate-v1.log`, `plans/evidence/v0-2-0-impl/g2-02-amendment-v1.log` — zero Go/Taskfile/code changes (verified by name-only diff). `669fdb6` adds only `prompt12.md` itself.
- Worktree condition at review start: `localgate-latest.txt` modified + untracked `localgate-*/` dirs and untracked `plans/prompt82/*` inputs (prompt8/9/9_imp/10/11, adv_review_prompt8/10, duplicate V3 copy, conversation dump) — all pre-existing, none reviewed, none touched. Trackers untouched (main-worktree todo inspected read-only in prompt10 review; not needed here).

## Verdict

**APPROVE — implementation may proceed automatically under the standing mandate.**

N-01 and N-02 amendments are correct against source at HEAD and close the prompt10 remediations; crash-window table and Consume invariant are sound; N-06 is bindingly recorded; the mandate diff is a faithful adoption of prompt11 §§5+I with no invariant weakened. Two MINOR refinements (P12-M1 seq allocation under concurrent redelivery, P12-M2 CapID entry-check placement) should be folded into the implementation card's first commits; neither compromises credential custody, binding integrity, or mandate authority boundaries, and neither requires design re-review.

## Findings

| ID | Severity | Area | Finding |
|---|---|---|---|
| P12-M1 | MINOR | N-01 seq | `nextAttemptSeq` = journal-depth+1 is not unique under concurrent redelivery; amendment's "one seq, one send, one lease" needs the impl card to state allocation atomicity (dup seq → second Mint collides with first seq's authz row/intent) |
| P12-M2 | MINOR | N-02 CapID | Entry CapID check must sit before replay/envelope paths; empty CapID currently envelopes `Cap:""` and replay then falls back to caller's Resp type — check must not break legacy unframed replay |
| P12-O1 | OBSERVATION | N-02 provider binding | "Approved engine-side binding" is real today only as host-configured `fx.NewConn` origin + `h.conns[id]` map in execb; no provider-identity field exists — fail-closed-to-G2-08 is honestly stated, impl card must not invent a provider registry |
| P12-O2 | OBSERVATION | Mandate | `AGENTS_GUIDELINES.md:33` still says "Do not commit … unless explicitly authorized" — reconciled by AGENTS.md §7's "explicit authorization" sentence; acceptable, no edit owed |

### P12-M1 — Seq uniqueness under concurrent redelivery (design §C.3, §B rules)

- **Claim:** `intentHash` includes `seq` from `nextAttemptSeq`; "one seq, one send, one lease."
- **Verified source:** `runtime/fx/fx.go:661-675` `nextAttemptSeq` = `len(Journal.Attempts)+1` (or 1 on `ErrNoEffect`); `AuthorizeAttempt` (`authorize.go:69-72`) inserts `ON CONFLICT DO NOTHING` keyed `(tenant,namespace,op_key,attempt,principal)` and re-reads — concurrent redeliveries of the same Effect can both compute the same seq before either journal attempt is decided (journal attempt row is written by `DoEffect` around the loop, `fx.go:220-226`).
- **Failure scenario:** two concurrent `Execute` redeliveries (different processes) compute seq=N, both Mint (different leases, *same* intentHash if dimensions equal), first Consume+send wins; second's Consume also succeeds (its own lease) and sends → duplicate provider call under one seq. Existing mitigations: `dispatchGate` CAS admits only one `NotDispatched→Dispatching` claim (`fx.go:215`); the loser is `HeldError` before the loop — so same-Effect concurrency is largely serialized by the dispatch row and K6 lease. The residual window is post-reconcile redelivery races, where F-02 (`PriorAttemptAuth`, `authorize.go:88-108`) + journal depth growth move seq forward.
- **Minimal correction:** impl card must state seq allocation is read-from-journal and relies on dispatchGate/K6 serialization for uniqueness (no new allocator), and add the §G concurrent-duplicate test to assert single-send. No design re-review needed.

### P12-M2 — CapID consistency check placement (design §C.2)

- **Claim:** `call.CapID` must equal `Ref().ID` when present, else fail closed at Execute entry; empty derives from `Ref().ID`.
- **Verified source:** `CapID` consumed only at `envelopeResponse` (`fx.go:319,648`); replay looks up `capResp[capID]` from the *recorded* envelope (`fx.go:389`), falling back to caller's Resp type when unregistered. Bare-driver tests use empty `CapID` → envelopes carry `Cap:""`.
- **Failure scenario (if misplaced):** entry check placed after `restoreResume`/replay paths, or applied to recorded-envelope capID, breaks legacy unframed replay (`envelope.go:47-50` grandfather path) or bare-driver tests.
- **Minimal correction:** impl card: check `call.CapID=="" || call.CapID==call.Cap.Ref().ID` once at Execute entry (with `checkUses`/`checkDecl`, `fx.go:179-184`), before any journal/dispatch mutation; envelope continues to use `call.CapID` as today (or switch to derived ID — either is safe once entry-pinned; pick one and test both empty and mismatch cases per §G). No second authority remains: `checkUses` already derives `want` from `Ref().ID` (`fx.go:720-721`).

### P12-O1 — Provider/target binding is thin today (honestly deferred)

`sdk.CapabilityDeclaration` (`sdk/refs.go:141-148`) truly has no provider/target; `fx.NewConn(client, origin, maxBody)` (`conn.go:37`) is host-configured per capability and stored in `h.conns[id]` (`execb.go:207,426`). So "approved engine-side binding" = the host's `BindCapability(..., conn)` call pairing capability ID → pinned-origin Conn. That is a real mechanism, but it binds *origin*, not a provider identity string. The amendment's fail-closed-or-G2-08 posture is therefore the honest one; the impl card must derive `Provider` from that binding (e.g. host-supplied provider label recorded at bind time) or fail closed — it must not substring-match origins or invent a registry (that would pre-empt G2-08/G2-03). §E rows 6/8 now match this reading.

### P12-O2 — Companion-doc commit wording

`AGENTS_GUIDELINES.md:33` ("Do not commit … unless explicitly authorized") and `:477` sign-off item remain; `AGENTS.md` §7 explicitly frames the mandate as "the explicit authorization the companion standards refer to." No contradiction remains in substance. `AGENTS_TODO.md` owner/agent tagging already accommodates autonomous `[agent]` commits.

## Area assessments

### Mandate adoption (deb5528)

Diffed `AGENTS.md` §6/§7 and `AGENTS_ZERO_CLI.md` §5 against `prompt11.md` §§5 (lines 115-245) + I (286-353) line by line. **Faithful.** Present and unweakened: continuous execution + per-card loop (§6.1 ↔ §A); autonomous remediation with red-then-green (§6.2 ↔ §B); four checkpoints — G2-02 focused, integrated G2, post-G3, pre-G6 (§6.3 ↔ §C, incl. "additional reviews only for new trust boundary…"); four stop conditions (§6.4 ↔ §D, with bounded-findings-fix-and-continue and "investigate before escalating"); entire-V3 scope incl. all non-owner G6 work (§6.5 ↔ §I incl. scope-completion criteria, preserve-completed-work, no-scope-reduction, Growth Gate); milestone-only reporting (§6.6 ↔ §H); commit authorization scoped to focused per-card commits with push/tag/merge/release/deploy/branch/history still owner-only (§7 ↔ §G). §E architectural limits are carried by reference ("Everything in §§1–5 and §7 remains binding") rather than restated — §§1–5 verified untouched by the diff (only §6 replaced; §7 commits bullet amended). Nothing authorizes live ops, frozen-doc edits, architecture changes, or per-card prompts. `AGENTS_ZERO_CLI.md` change is exactly the claimed single-line exception. Minor: §6.3 names "pre-G6 release readiness" where prompt11 §2 table said "After G4/G5, before G6" — same boundary, no scope change.

### N-01 ordering

Amendment's `fx.go` citations verified exact at HEAD: `dispatchGate` at `:215` (once, after tenantctx install `:175-178`, `checkUses:179`, `checkDecl:182`, limits `:189`, restore `:198`); `runAttemptLoop:415` with F-02 gate `:436-451` and retention gate `:457-460` before tries; `oneProviderTry:583` = panic-recover defer → `nextAttemptSeq:589` → `AuthorizeAttempt:596` → budget `:611` (`Ref().ID` scope) → `Cap.Call:616`. No gate between budget and `Cap.Call` except `eid` derivation (`:615`) — amendment's "last gate before send" is accurate. Post-send checks (marshal/size/shape/envelope `:634-652`) correctly excluded from pre-send placement. Limits/restore/panic-recovery all sit where the amendment implies. `tryRetryable` requires `OutcomeNotApplied` + `*RetryableError` (`:619-622`) and is the *only* loop-continuing outcome (`:470-472`; applied→Terminal, terminal→Terminal, unknown→Ambiguous) — so per-send fresh Mint on try #2 follows a definitive NotApplied verdict by construction, and no other path reaches a second try. Crash-after-Mint-before-send: authz row for that seq exists (written at `:596` before Mint would run), `PriorAttemptAuth` + F-02 on redelivery refuse keyless re-entry (`:447-450`); finite-retention treats it as possibly-sent (`rebid`, `:446,457`). A fresh-seq Mint cannot bypass F-02 because seq only advances via journal growth (decided attempts), and held records never re-enter the loop without a reconcile exit. `intentHash`+seq breaks nothing: broker `Consume` re-checks `(tenant,leaseID,capability,intent_hash,expiry,version)` (`store.go:220-228`) — per-send values are exactly what single-use consumes.

### Crash windows & Consume invariant

Table sound against the evidence model. (a) Mint-not-consumed: token exists only in fx memory inside the try; the only send path is `Cap.Call` via the same helper that must Consume first (design §C.1/C.5) — no injection ordering permits send-without-Consume in the amended text; lease row shows `used_at IS NULL` and Consume refuses after `expires_at` (`store.go:224`); expiry needs no cleanup job (rows are inert; `broker_leases_expiry` index exists). Authz row (written pre-Mint) is the possibly-sent evidence — amendment states this correctly ("unused lease is not proof of no-send"). (b) Consumed-unconfirmed: journal `ATTEMPTING` + dispatch `Dispatching` → R-05 hold persists; hold, no re-Mint — correct. (c) May-have-reached: `Unknown` via finish-mark error / `tryUnknown` — reconcile-first — correct. Crash point check: between `AuthorizeAttempt` commit and Mint → authz row present, no lease, F-02 refuse — table row (a) covers via "authz attempt row governs"; between Consume commit and `Cap.Call` → row (b); after send before journal decide → `DoEffect` journaling + `finishDispatch` → `Unknown` on mark error — row (c). No misclassified point found. Invariant ("Consume proves authorization-to-send only, never contact/non-contact") matches `authorize.go:25-28` ("confers no execution rights … the row is evidence") and the journal's ownership of certainty.

### N-02 derivation pinning

All pins verified: `Capability.Ref() CapabilityRef` (`sdk/refs.go:186`), `CapabilityRef{ID}` (`sdk/sdk.go:51-54`); `checkUses` authority is `Ref().ID` membership (`fx.go:720-728`); budget scope is `Ref().ID` (`:611`); `BindCapability` keys caps by `Ref().ID` and refuses empty ID (`execb.go:179-182`) — registration is host-code (2b binary), not agent-influenced; `CapabilityDeclaration` has no provider/target (`sdk/refs.go:141-148`); tenant/principal from `tenantctx.VerifyInstall`+`Install` (`fx.go:175-178`); ` limits.Scope` is engine-derived (`sdk/refs.go:132-133`). Remaining `Call` fields an attacker could influence (`Req`) carry no security dimension under the pinning: Tenant/Actor are verified against installed ctx, Key/Op/Site are host-registered site identity, Perm/Uses/Decl are bound at host wiring and entry-checked. §E rows 5–8 now name enforceable mechanisms (tenantctx tenant, engine-binding-or-fail-closed, `Ref().ID` vs grant object, Decl/host target-or-fail-closed). One nuance for the impl card: `Operation := Decl.Name` vs grant `operation` vocabulary remains G2-03's to ratify (design §C.4 already says so) — not a residue of N-02.

### N-06 prerequisite

Bindingly recorded: design §H "MUST close … before relying on strict config," §G N-06 guard leg, §I tracked-only explicitly revoked ("no longer acceptable"), amendment log + commit message. The hole still exists exactly as described: `LoadSpec` (`t1/config/config.go:104-109`) passes `keys` unchecked; `rejectUnknown` (`:218-235`) iterates the slice — nil/empty keys = no rejections. Impl card cannot claim strict-config reliance without the guard or pinned-test+doc alternative. Adequate for checkpoint purposes.

### Regression check

Docs-only range (5 files, 0 Go). No prompt10 verdict contradicted: R-01…R-06 untouched (no code), F1–F10 untouched, design §0/§A/§C.4/§H substance preserved (amendment is additive re-placement + pinning; §H gating sentence updated to mandate posture per prompt11 §4 step 3). Evidence logs make no tested-behavior claims for designed behavior (amendment log: "Docs-only amendment: no code tests apply/run").

## Gate results (this review)

- `git diff --name-only e9b013b..538b6ce` docs-only confirmation: **PASS** (5 files, no `.go`/Taskfile).
- `go vet ./config/` (t1): **PASS** — sanity only; code unchanged since prompt10.
- Pinned suites (`t1:test`, `runtime:test`, `runtime:test:db`, admit suite): **NOT RUN** (docs-only diff; code identical to prompt10-reviewed HEAD `e9b013b` where they were **PASS** — carried, labeled carried, not re-claimed).
- Hosted Neon/Fly: **NOT RUN** (owner-terminal only).

## Unverifiable list

- Whether CI at `538b6ce` is green (docs-only; no CI run inspected — nothing in the diff can affect it).
- Live broker/provider behavior (exchanger registry absence etc.) — pre-existing, out of scope; design rails against it correctly.
- Seq-uniqueness under true multi-process redelivery (P12-M1) — analysis-level only; the PG18 concurrent test belongs to the impl card per §G.

**Disposition: APPROVE. G2-02 implementation may proceed automatically under AGENTS.md §6. Fold P12-M1/P12-M2 pins into the implementation card's opening commits; no further design review round required.**
