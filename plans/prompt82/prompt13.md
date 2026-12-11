# Scoped Adversarial Review — G2-02 Implementation (+ G2-03/G2-04/G2-05 slices)

## 1. Review role

You are an independent senior Go security, runtime, and framework-architecture reviewer.

Conduct a skeptical, evidence-driven, **read-only** adversarial review of the **implementation** delivered after the prompt12 design checkpoint. Prompt12 (`adv_review_prompt12.md`) approved the *design amendment*; it did **not** review the resulting code. This review exists because that code introduces security-critical behavior (credential Mint/Consume authority, per-send injection into provider calls, grant evaluation, spend recording, refresh rotation) for which passing tests do not replace independent review.

You are not the implementation agent. Assume `milestone1.md` and the evidence logs may contain inaccurate, incomplete, or overstated claims. Verify every material claim from source code, call paths, tests, commit history, and reproducible evidence.

Do not modify source code, tests, plans, ADRs, Taskfiles, trackers, or existing evidence. Do not fix findings. Do not create commits or push changes. You may run tests and static checks and create a separate review report artifact per repository conventions (expected: `plans/prompt82/adv_review_prompt13.md`). Preserve the worktree exactly as found; external probes belong in `/tmp` and must be removed after use.

The objective is to identify genuine security/correctness defects in the implementation — not to generate hypothetical concerns, and not to re-open settled design questions.

---

## 2. Review baseline (establish independently first)

Reported (verify; do not trust):

- Repo: `PithomLabs/miniapp-studio`, worktree `/home/chaschel/Documents/go/worktrees/studio-v02-impl`
- Branch: `vision/v02-impl`; reported HEAD `7274660`
- Review range: `669fdb6..7274660` — eight linear commits:

| Commit | Reported scope |
|---|---|
| `093cfe7` | N-06 — strict `LoadSpec` nil-keys guard (`t1/config`) |
| `aff0632` | P12-M2 — CapID entry consistency check (`runtime/fx`) |
| `2fc1d83` | G2-02 seam — `CredentialMinter`, broker/grants adapter, binding registry |
| `cd2cb78` | G2-02 integration — per-send Mint/Consume in `oneProviderTry`, Conn injection, `RecordSpend`, execb wiring |
| `d6f48c9` | Closeout evidence |
| `947e70f` | G2-03 slice 1 — descriptor runtime gate + grant mapping |
| `349312b` | G2-04 slice 1 — `ConnectorClient` custody hardening |
| `7274660` | G2-05 slice 1 — refresh-token rotation persistence |

Independently establish: repo root/origin, branch/HEAD, ancestry (`669fdb6` and `e9b013b` ancestors of HEAD), exact diff scope of the range (reported: 29 files, +2328/−49), worktree/index cleanliness, untracked inputs (expected pre-existing dirt: `localgate-*` evidence, untracked `plans/prompt82/*` inputs), and whether any other agent has changed the tree since. If HEAD differs from `7274660`, identify the exact divergence and scope the review to the verified range.

Read all applicable `AGENTS*.md` (note: `AGENTS.md` §6 standing mandate was adopted in `deb5528`, inside the prompt12-reviewed range — read it as governing context, not as review target). Read governing texts as needed: `plans/prompt82/adv_review_prompt10.md` (N-01/N-02/N-06), `plans/prompt82/adv_review_prompt12.md` (verdict + P12-M1/M2/O1/O2), amended `plans/prompt82/g2-02-design.md`, `plans/prompt82/milestone1.md` (implementation-history reference — an index, not proof), and evidence logs:

- `plans/evidence/v0-2-0-impl/n06-strict-keys-v1.log`
- `plans/evidence/v0-2-0-impl/p12m2-capid-entry-v1.log`
- `plans/evidence/v0-2-0-impl/g202-seam-adapter-v1.log`
- `plans/evidence/v0-2-0-impl/g202-integration-v1.log`
- `plans/evidence/v0-2-0-impl/prompt11-closeout-v1.log`
- `plans/evidence/v0-2-0-impl/g203-descriptor-gate-v1.log`
- `plans/evidence/v0-2-0-impl/g204-connector-custody-v1.log`
- `plans/evidence/v0-2-0-impl/g205-rotation-v1.log`

The canonical tracker is in the main worktree (`plans/miniapp-studio-v0.2.0/todo.md`, untracked there). Inspect read-only if needed; do not modify it. Note for your verdict: G2-03/G2-04/G2-05 cards are **open** (first slices only) — do not treat slice-landing as card completion, and do not penalize declared remainders unless the code claims otherwise.

---

## 3. Review scope and boundaries

Review ONLY:

1. **G2-02 implementation** — N-06 guard; P12-M2 CapID entry check; `CredentialMinter` seam + broker/grants adapter; per-send `oneProviderTry` integration; `fx.Conn` injection; metered `RecordSpend`; crash-recovery semantics in code.
2. **Direct dependencies landed in range** — G2-03 descriptor gate + grant object/operation mapping; G2-04 `ConnectorClient` custody; G2-05 refresh-rotation persistence.
3. **The three flagged assumption resolutions** — trusted `subjectType` derivation; Mint/Consume evidence completeness without a second K8 receipt; metered-vs-unmetered explicitness + spend idempotency.
4. **P12-M1/M2 in actual implementation** — concurrent-redelivery serialization claim and CapID legacy compatibility, verified against code paths (incl. execb `erasureCap`), not test names.

Explicitly out of scope: re-reviewing the G2-02 *design* (prompt10/prompt12 settled it — reopen only if implementation contradicts the amended design in a way that changes its safety argument); re-reviewing R-01…R-06 (accepted); G2-06…G2-09 and G3+ (not implemented); hosted Neon/Fly behavior (owner-terminal; label NOT RUN, never infer); the mandate text itself (adopted in the prompt12-reviewed range).

G2-02 implementation now exists and is the target. Do not ask for more design; judge the code.

---

## 4. G2-02 implementation — adversarial questions

### 4.1 N-06 guard (`093cfe7`, `t1/config/config.go`)

- Is `keys == nil` refused on **every** strict path (`LoadSpec`, `LoadEnvSpec`)? Any other strict caller of `loadCore` that can still pass nil?
- Empty-non-nil semantics sound (genuinely key-less env vs caller forgetting to collect keys)? Error message/placement (after Validate) acceptable?
- Legacy `Load` path truly unaffected (strict=false)?

### 4.2 P12-M2 CapID entry check (`aff0632`, `runtime/fx/fx.go` `checkCapID`)

- Placement verified pre-mutation (before limits/restore/`dispatchGate`/journal writes)? Any Execute path reaching provider contact without the check (replay paths, `reconcileOnce`, restore-resume)?
- Empty-`CapID` legacy preserved in fact: envelope (`envelopeResponse`) and replay fallback (`capResp` lookup, unframed grandfather path) exercised by existing suites — confirm no regression by running them.
- execb path: `erasureCap.Ref()` returns `decl.Name` while `CapID = ref.ID` — does the check hold only by wiring convention (Decl.Name == Ref().ID == ref.ID)? Is there an enforced equality anywhere, or a latent break for wirings where they differ? Judge severity accordingly (latent convention vs live defect) with evidence.

### 4.3 Seam + adapter (`2fc1d83`, `runtime/fx/credential.go`)

- Custody: `MintedLease.token` unexported — every path a token can escape (errors, evidence strings, receipts, logs, return values)? Search all error construction in the mint path for token-adjacent formatting.
- Subject resolution: subjectID source (`Perm.Subject` else Actor) — trusted in all host paths (execb/execa/bare-driver)? Type resolution (workload→operator on `DeniedSubject` only): any path where a wrong-type grant admits (e.g., same ID string registered in both registries with different grants — order semantics documented?), or where non-subject denials incorrectly fall through?
- Grant evaluation timing vs Mint (immediately pre-Mint in-adapter): residual revocation window as documented matches code? Any path Minting without evaluation?
- `mintIntentHash` construction: domain separation/length-prefix sound? Collisions across dimensions (delimiter ambiguity class)? `grantVersion=0` constant — does omitting real grant version weaken binding in any exploitable way?

### 4.4 Per-send integration (`cd2cb78`, `runtime/fx/fx.go` `oneProviderTry`, `conn.go`)

- Fail-closed rule: minter configured + no binding → terminal deny — **every** send path covered (retries, reconcile paths, replay)? Any route to `Cap.Call` bypassing `mintAndConsume` when bound credentialed (e.g., `reconcileOnce` adapter calls)?
- Classification (`classifyMintError`): definitive vs ambiguous boundary correct against actual broker error semantics (which broker errors guarantee no lease finalized)? `tryRetryable` re-Mint same-intent claim — seq constant across in-loop tries verified in code (`nextAttemptSeq` after `BeginAttempt`)? Consume-failure → hold with no re-Mint on redelivery — verified by test, and by gate logic?
- Injection carrier: forgeability from Miniapp/handler code (unexported key/type — any exported setter or ctx leak)? Header name/scheme from binding — can binding values smuggle a second header value (CRLF in HeaderName/Scheme)? `Conn.Do` blocked-header interaction (carrier set after copy — caller `Authorization` still refused even with carrier present)?
- `RecordSpend`: exactly-once-per-applied claim under retry/redelivery (applied ends loop; replay doesn't re-enter)? Metered-without-recorder fails closed pre-send? Crash window documentation honest?
- Budget gate ordering unchanged (authz → budget → credentialed mint → send)?

### 4.5 Crash windows in code

Verify the three amended-design windows against actual code paths: (a) Mint-not-consumed (lease expiry/supersede, F-02 governance — trace `PriorAttemptAuth` + authz row timing: authz row written at `AuthorizeAttempt` *before* Mint, so crash-after-Mint redelivery behavior matches the design claim?); (b) consumed-unconfirmed → hold, no re-Mint; (c) may-have-reached → Unknown. Find any crash point the implementation misclassifies (between Consume commit and `Cap.Call`; between send and journal decide; between applied-response and `RecordSpend`).

## 5. Direct dependencies

### 5.1 G2-03 descriptor gate (`947e70f`)

- `BindDescriptors` validation (key==ID, `Validate()` fail-fast) complete? Replace-semantics race (concurrent Execute during rebind) safe?
- Gate placement (inside `mintAndConsume`, before grant eval): absent-descriptor / wrong-role / wrong-target denials terminal with `noSendMarker` and zero provider contact — verify in code, not just tests.
- Grant object/operation override: defaults correct; override path cannot be fed by request data.
- execb `erasureCap` interaction: descriptor gate keyed by `Ref().ID` (decl.Name via erasure) vs descriptor ID registered by real Ref ID — same convention question as §4.2; judge consistently.

### 5.2 G2-04 `ConnectorClient` custody (`349312b`, `fly/connectors.go`)

- Empty-token loans: constructor + `do()` guards both effective? Zero-value client?
- Plaintext: http allowed only loopback literals — hostname parsing edge cases (userinfo `@`, trailing dots, `0x7f.1` forms, IPv6 brackets)?
- Redirect refusal: `CheckRedirect` poison actually prevents second hop in all cases (307/308 body forwarding)?
- Redaction: token scrubbed from `APIError` — what about transport errors (`http.Do` wrapped `*url.Error` — URL contains no token since header auth; verify), and tokens appearing URL-encoded/escaped in echoed payloads?
- Signature change fallout: any other caller broken (compile is proof; check `deploy/sprite_test.go`, `cmd/studio` still build/pass).

### 5.3 G2-05 rotation persistence (`7274660`, `broker/store.go`, `broker/exchange.go`)

- Finalize-tx atomicity: rotation UPDATE + lease INSERT same tx; seal failure → no lease; superseded check still first?
- No generation bump: lease binds `cred.version`; Consume of same-tx lease verified? Concurrent Mint rotation race (two Mints exchange same refresh concurrently — provider-side semantics are implementation-defined; broker-side: second finalize's UPDATE overwrites first rotation with its own exchange's rotation — is the *stored* token necessarily the provider-current one? Judge and document.)
- `clear()` hygiene: rotated plaintext cleared after seal; presented refresh cleared on all paths incl. rotation?
- Interface break completeness: all `Exchanger` implementations updated (grep); no silent empty-newRefresh masquerading.

## 6. The three flagged assumptions (verify resolutions)

1. **subjectType:** derivation from trusted identity/permission info only; unsupported types fail closed. Trace every `Evaluate` call in the mint path.
2. **Evidence completeness:** enumerate every Mint/Consume/grant outcome (success, each failure class) and name the persisted record for each (lease row, grant receipt, attempt/dispatch evidence). Find any outcome that evaporates (success-only logging, swallowed errors).
3. **Metered spend:** zero = explicit unmetered only (bind-time validation); records idempotent + recoverable without repeating the applied operation. Probe replay/redelivery/crash paths for double-count or lost-count beyond the documented residual.

## 7. P12-M1 / P12-M2 in implementation

- **P12-M1:** seq allocation relies on dispatchGate/K6 serialization — verify the claim in code (`dispatchGate` CAS per Effect; `BeginAttempt` row-lock numbering in `kernel/pgstore`; `nextAttemptSeq` read-after-`BeginAttempt`). Is the concurrent-redelivery test (`TestCredentialedConcurrentRedelivery`) actually capable of catching duplicate-send/duplicate-intent (barrier-synchronized? assertions meaningful under all interleavings?)?
- **P12-M2:** entry check placement + legacy compat — verify against replay/envelope code paths and the full execb/execa suites (see §9 gates).

## 8. Evidence honesty

- Verify `milestone1.md` + the five evidence logs against diffs/tests: commit scopes exact? Gate labels accurate (PASS/SKIP/NOT RUN/CARRIED)? Any tested-behavior claim for untested paths (e.g., crash windows exercised only via fakes — judge labels)?
- Confirm tracker state (main worktree, read-only): G2-03/G2-04/G2-05 correctly still open; G2-02 implementation correctly not blocked on this review's outcome in the tracker.

## 9. Required gates (run them; label exactly)

This review **requires** freshly executed results for:

- `task dev:test` (P7 local Docker PG18 gate) — **must run**; report pass/fail/skip counts + transcript/proof path. (Converts the carried label to observed.)
- `task runtime:test` and `task runtime:test:db` (PG18 credential legs + concurrent/crash/descriptor tests).
- `task t1:test` (N-06 + config suite).
- `go test ./fly/` and broker focused leg (`task dev:test:focused PKGS='./broker/...'` or equivalent broker PG18 lane) for G2-04/G2-05.

`kernel:test`/`sdk:test` may be labeled CARRIED if not run (modules untouched in range — verify that claim by diff). Hosted Neon/Fly: NOT RUN (owner-terminal only) — say so explicitly. A partial or skipped run never supports a green claim; flaky-once-green is not green.

## 10. Deliverable

File `plans/prompt82/adv_review_prompt13.md` (or return in chat if filing is not permitted) containing:

- **Review identity:** repo, branch, verified HEAD, range reviewed, worktree condition, date, method (diffs read, gates run, probes used/removed).
- **Verdict:** `APPROVE` (implementation may stand; auto-continue to G2-06 under the mandate) / `PASS WITH REMEDIATIONS` (bounded findings enumerated; say explicitly whether fixes must land before G2-06 starts or may ride along) / `NEEDS REWORK` / `BLOCKER` (structural — implementation must not stand; state the precise conflict). Judge severity by compromise of credential custody, binding integrity, evidence completeness, or mandate boundaries — not document perfection.
- **Findings table:** ID, severity (BLOCKER/MAJOR/MINOR/OBSERVATION), area, one-line finding.
- **Detail per finding:** reported claim vs verified source (`file:line`), concrete failure scenario, minimal correction.
- **Assumption verdicts:** §6 items 1–3 each closed/reopened with evidence.
- **Gate results:** exact commands with PASS/FAIL/SKIP/NOT RUN/CARRIED labels and counts.
- **Unverifiable list:** anything not checkable and why.

Do not re-litigate the design. If the implementation faithfully realizes the approved amendment and no material defect is found, say so plainly and approve.
