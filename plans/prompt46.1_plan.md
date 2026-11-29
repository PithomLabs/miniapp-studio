# Prompt46.1 Plan — Consolidated: Agent-Driven Factory + Owner-Auth Prerequisite

Consolidates [prompt46_plan.md](prompt46_plan.md) (factory preflight +
agent-driven Investigator build) with [prompt46_addendum.md](prompt46_addendum.md)
(P1-4 owner-authorization investigation). The addendum is sequenced as a
**prerequisite investigation** before any live-deployment enablement, per its
final recommendation. Nothing here authorizes Studio source changes or live
operations; execution awaits explicit owner GO.

## 0. What changed vs prompt46_plan.md

- New **Phase A**: Tracker owner-auth investigation → verdict (port / adapt /
  fallback). It gates only live-deployment enablement, never the factory
  demonstration: preflight, generation, validation, rehearsal, and the
  independent Investigator proceed regardless of the verdict.
- All prompt46_plan.md phases (P0–P5) are retained verbatim as **Phases B–F**;
  Q1–Q3 carry forward unanswered (§5).
- New evidence doc `docs/prompt46-ownerauth-evidence.md` (§8 of the addendum).
- Firm rule: if the investigation does not prove a genuine PTY-independent
  human-authorization mechanism, **no Studio approval code is modified**
  (no port of an ineffective pattern) and P1-4 stays fail-closed.

## 1. Pre-findings (hypotheses to verify, not conclusions)

Read-only recon of `/home/chaschel/Documents/go/tracker` found the
implementation quickly, which makes the investigation low-risk:

- `internal/ownerauth/ownerauth.go` (129 lines) + tests (51 lines) is the
  entire mechanism: stdin char-device check, typed `confirm <fp12>`,
  in-process `Grant` bound to a sha256 fingerprint
  (`root/op/project/target/params`), constant-time `Verify`. Callers:
  `cmd/tracker/main.go:ownerCheckpoint`, `maintenance.go`, `migrate.go`.
- No persistence, expiry, replay store, or owner-identity proof is visible
  at this level; execution must confirm none exists elsewhere.
- Tracker's own header comment explicitly disclaims PTY resistance
  ("practice control, not a cryptographic boundary… a malicious same-UID
  process can drive a pty… nothing here stops that") and points to
  `plans/prompt5.1_plan.md` D1 (deferred production owner authority).

Likely outcome: the §6 fallback (document precisely, keep fail-closed).
The investigation must still run rigorously — checking the D1 spec,
confirming no OS-level or identity mechanism was missed, and reproducing
the adversarial matrix — because a fallback verdict is only credible from
complete evidence, and because any *sound* reusable pieces (fingerprint
binding shape, exact-op verification discipline) should be identified even
if the ceremony itself cannot be trusted against an agent-driven PTY.

## 2. Phase A — Owner-auth investigation (read-only Tracker, then verdict)

### A1. Trace the complete original implementation

1. Read `internal/ownerauth/ownerauth.go`, its tests, and every caller
   (`ownerCheckpoint`, maintenance, migrate paths) end to end: request →
   fingerprint → prompt → typed confirmation → grant → service-side verify.
2. Read the D1 production-authority spec (`plans/prompt5.1_plan.md` D1 and
   neighbors) and any related decisions/assessments; record what was
   specified vs deferred.
3. Answer each addendum §1 item explicitly, including the negative ones
   (owner identification, persistence, expiry, replay/concurrent-use
   protection, agent-request/wait flow) — "absent" is a finding, with file
   pointers proving the search was complete.

### A2. PTY threat analysis (addendum §2)

1. Model the agent exactly as specified (arbitrary permitted shell, own
   PTYs, output reading, programmatic input, same-UID file access, CLI
   reinvocation, replay/substitution).
2. Determine the precise security property Tracker's ceremony provides
   (expected: blocks non-interactive invocation through the normal CLI with
   shared credentials) and prove what it does not provide (expected: no
   resistance to an agent-driven PTY typing the confirmation).
3. Reproduce the Prompt42 P6 attack shape against Tracker's ceremony in a
   throwaway harness (read-only Tracker: copy the mechanism's logic into a
   test double or drive the real binary from a PTY — never modify Tracker):
   agent-controlled PTY completes `confirm <fp12>` → grant mints. A
   successful automated completion is recorded as a vulnerability.
4. State the verdict on the core question: does any mechanism make the
   owner's terminal interaction independent of agent control? Name it or
   report its absence.

### A3. Studio diff

1. Map Tracker's pieces onto Studio's `approve/` package (fingerprints,
   binding fields, Verify semantics, atomic consumption, TTY + workspace
   owner identity, same-UID residual) and list exactly what was omitted,
   simplified, or incorrectly reproduced.
2. Identify any sound, reusable pieces worth adopting **independent of the
   ceremony trust question** (e.g. fingerprint construction discipline),
   vs pieces that must not be ported.

### A4. Verdict and conditional adaptation

- **If a genuine PTY-independent mechanism is proven:** adapt it minimally
  into Studio's existing approval/broker architecture (§3 of the addendum,
  no second framework), with the full §5 adversarial matrix as permanent
  regression tests (ordinary confirmation, automated/agent PTY, piped stdin,
  replay, post-approval modification, wrong target/operation, permission
  drift, concurrency, expiry, compromised identity). Re-verify P1-4 against
  the new mechanism before any live path is considered.
- **Else (expected): §6 fallback.** Document precisely what Tracker does,
  what it does not protect against, and what would be needed to close the
  gap. Make zero Studio approval changes. Keep all live mutations
  fail-closed. Do not introduce a new auth product or framework.

Phase A evidence goes to `docs/prompt46-ownerauth-evidence.md` (all nine
§8 sections, ending in independent implementation-integrity and
live-mutation-readiness verdicts). Phase A ends with a written verdict; it
never enables a live path by itself.

## 3. Phases B–F — Factory + Investigator (prompt46_plan.md, unchanged)

- **B (= P0):** Q1–Q3 resolutions, secret-safe recon, dependency-declaration
  format freeze.
- **C (= P1):** additive `studio app preflight` + result contract + tests
  across unrelated providers/domains.
- **D (= P2–P3):** intent → preflight → init → generate → develop/fix loop
  in the independent workspace.
- **E (= P4):** dry-run, review, approval, local + SpriteDouble rehearsal,
  P1-4 refusal asserted, deployment-readiness report.
- **F (= P5):** owner notification, `docs/prompt46-mvp-evidence.md` with four
  verdicts, remaining-work list, stop.

The Investigator remains outside the Studio tree; §7 Studio-change
discipline and all standing boundaries (no commits, no secrets exposure,
owner-terminal-only credential steps) apply unchanged.

## 4. Sequencing and gating

```
Phase A (owner-auth investigation → verdict)
   ├─ verdict: genuine mechanism → adapt (A4) → live path still needs separate GO
   └─ verdict: fallback (expected) → no approval changes, P1-4 stays closed
Phases B–F proceed in all cases; E's live paths refuse via P1-4 unless a
genuine mechanism was proven AND separately authorized (not this milestone).
```

Phase A does not block B–F from starting (different code surfaces), but no
live-deployment enablement may occur before the Phase A verdict exists in
writing. In the expected fallback case this changes nothing observable:
rehearsal proceeds, live refuses, evidence says exactly why.

## 5. Open questions (Q1–Q3 carried forward; no new blockers)

1. **Q1 — Independent workspace location** (sandbox cannot write outside the
   repo and `/tmp`): owner-confirmed stable path + creation method, vs
   `/tmp` + owner move on completion.
2. **Q2 — Live model authorization**: owner runs exact `generate` commands
   in the owner terminal at the handoff (recommended), vs labeled scripted
   double for mechanics only.
3. **Q3 — Live connector check**: owner runs one read-only check and returns
   the redacted verdict (recommended), vs preflight reports `unverified`
   with the explicitly labeled fixture-backed alternative.

One non-blocking note: given Tracker's self-documented PTY limitation
(§1), the owner should expect the Phase A verdict to be the §6 fallback
with zero Studio approval changes. If the owner prefers to skip straight
to that outcome, say so — but the investigation is small (one package, three
call sites, one spec) and its written verdict is what makes "P1-4 remains
closed" a proven statement rather than an assumption.

## 6. Boundaries (addendum §7 + standing rules)

- Tracker: read-only inspection only. No modifications, commits, or pushes;
  verify cleanliness after (no Tracker file touched). No cross-repository
  runtime dependency introduced.
- No live Fly/Connector operations, no secret changes, no production
  authorization or deployment during the investigation or adaptation.
- No weakening of P1-4 at any point; the adaptation (if any) must pass the
  full adversarial matrix before it counts for anything.
- Prompt46 standing boundaries unchanged: no commits/pushes, no destructive
  DB work, secrets never requested/printed/persisted, frozen docs untouched.

## 7. Acceptance

- [ ] Phase A: complete Tracker trace, PTY verdict with reproduced evidence,
      Studio diff, written port/adapt/fallback verdict, ownerauth evidence
      doc complete (9 sections + dual verdicts).
- [ ] If adapted: full §5 adversarial matrix green as permanent regression
      tests; P1-4 re-verified, not assumed.
- [ ] If fallback: zero Studio approval changes; live mutations still refuse.
- [ ] Phases B–F acceptance per prompt46_plan.md §7, unchanged.
- [ ] Tracker untouched; no live/secret/commit violations anywhere.
