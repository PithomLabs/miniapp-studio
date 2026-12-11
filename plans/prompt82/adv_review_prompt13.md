# Scoped Adversarial Review — G2-02 Implementation (+ G2-03/G2-04/G2-05 slices) (prompt13)

**Role:** independent reviewer, read-only. **Date:** 2026-12-11. **Method:** full diffs read for all 8 commits in range; seam/adapter/integration/Conn/budget/execb paths traced at HEAD; grants oracle + broker Mint/Consume/revoke + pgstore `BeginAttempt` inspected; all required gates freshly executed this review (below); no external probe files were needed (in-repo tests + code tracing sufficed); worktree sources untouched (only evidence/test-overhaul run dirs from gate execution, auto-created by the repo's own gates).

## Review identity

- Repo: `/home/chaschel/Documents/go/worktrees/studio-v02-impl`, origin `https://github.com/PithomLabs/miniapp-studio`
- Branch: `vision/v02-impl`; verified HEAD `38df079` (`docs(prompt13): …review prompt`), i.e. reported `7274660` + the prompt13 checkpoint commit (docs-only, 1 file). Review range: `669fdb6..7274660` — 8 linear commits, all ancestors verified, exact diff **29 files, +2328/−49** (matches report). `669fdb6` and `e9b013b` are ancestors of HEAD.
- Worktree condition: pre-existing dirt only (`localgate-latest.txt` modified; untracked `localgate-*/` dirs; untracked `plans/prompt82/*` inputs incl. earlier review files). No other-agent divergence in range. Reviewer-added artifacts: gate run dirs under `plans/evidence/test-overhaul/` (repo convention, auto-created) and this report (`?? plans/prompt82/adv_review_prompt13.md`).

## Verdict

**PASS WITH REMEDIATIONS.** The G2-02 implementation faithfully realizes the prompt12-approved amendment: per-send Mint/Consume placement, fail-closed binding rule, N-06 guard, P12-M2 entry check, Conn injection, metered spend, and crash-window semantics all verified in code and on PG18. One **MAJOR** (P13-01: `reconcileOnce` adapter calls bypass the credentialed path) must be fixed before any credentialed capability relies on adapter reconcile in production wiring — it does not block G2-06 (Neon enforcement) starting, provided the fix lands before credentialed reconcile is exercised and is tracked as a gating item for the integrated-G2 checkpoint. Remaining findings are MINOR/OBSERVATION and may ride along. G2-03/G2-04/G2-05 first slices are sound as slices (cards correctly still open in tracker).

## Findings

| ID | Severity | Area | Finding | Blocks G2-06 start? |
|---|---|---|---|---|
| P13-01 | MAJOR | Integration | `reconcileOnce` calls `Cap.Reconcile` with the original ctx — no Mint/Consume/injection, no binding check; credentialed adapters' reconcile traffic goes unauthenticated (or fails closed only if adapter itself refuses) | No — fix before credentialed reconcile relied upon; gate at integrated-G2 |
| P13-02 | MINOR | Classifier | `classifyMintError` maps `ErrCredentialRevoked`→`tryRetryable`, but revoke is definitive-per-credential — retry loop re-Mints until K7 exhaustion (bounded, ends FAILED; no lease finalized each time, so safe but wasteful + noisy evidence) | No |
| P13-03 | MINOR | Binding convention | `Decl.Name == Ref().ID == ref.ID` equality is wiring convention only: `erasureCap.Ref()` returns `decl.Name` (`execb.go:459`) while `CapID`, `Uses`, `h.caps` key by real `ref.ID` (`execb.go:438,446-448`); no bind-time enforcement that `Decl.Name == cap.Ref().ID` | No — enforce at `BindCapability` in G2-06/G2-08 window |
| P13-04 | MINOR | Evidence (§6.2) | Mint/Consume *failures* persist only as fx try-evidence (journal attempt evidence) + grant receipts when emitter attached; broker Mint failures emit no broker receipt (attribution `local-operator`, `store.go:69`) — collective-evidence claim holds, per-outcome broker-side record does not | No — G2-05 remainder already tracks attribution |
| P13-05 | MINOR | Conn injection | `HeaderName`/`Scheme` from binding are unvalidated: CRLF/colon in HeaderName → `Header.Set` behavior (Go sanitizes? `net/http` rejects invalid header names at write time — send fails closed, but as `tryUnknown` not terminal); no smuggling of a *second* header observed | No — validate at bind |
| P13-06 | OBSERVATION | Rotation race | Two concurrent Mints exchanging the same refresh: second finalize's UPDATE overwrites first rotation; stored token may be the provider-superseded one (provider-dependent) — inherent to concurrent exchange, documented here; single-Effect serialization (dispatchGate) makes same-Effect races unreachable, cross-Effect same-credential races remain provider-defined | No |
| P13-07 | OBSERVATION | Spend crash window | Crash between applied-response and `RecordSpend` under-records (documented residual, verified in code: `_ = rec.RecordSpend(...)`); over-admission until operator reconciliation — honest, bounded | No |

### P13-01 — MAJOR: reconcile adapter path bypasses credentialed dispatch

- **Reported/expected:** fail-closed rule "minter configured + no binding → denied; every send path covered" (design §B steps 6–9 per send; evidence `g202-integration-v1.log`).
- **Verified source:** `runtime/fx/fx.go:317-319` `reconcileOnce` invokes `call.Cap.Reconcile(ctx, conn, call.Req, eid)` with the *entry* ctx — `mintAndConsume` runs only inside `oneProviderTry` (`fx.go:626-650` region). Execb erasure forwards ctx unchanged (`execb.go:471-480`). The original send's carrier ctx (`withCredentialHeader`, `credential.go:344`) is a per-try local in `oneProviderTry` and never reaches `reconcileOnce` (which runs after `DoEffect` returns Unknown, `fx.go:253`).
- **Failure scenario:** a credentialed capability whose adapter `Reconcile` performs a provider *status query* (typical) executes that query unauthenticated in credentialed mode — provider returns 401 → outcome Unknown → hold (safe direction: no blind redispatch, no secret leak). But an adapter whose Reconcile *re-issues* or relies on ambient auth would silently bypass grant/Mint/Consume/budget. The fail-closed guarantee as documented does not hold on this path.
- **Why not BLOCKER:** no credential material is exposed; failure direction is hold/401 for conforming adapters; requires an adapter that treats Reconcile as a fresh authenticated send to matter; no production credentialed wiring exists yet (zero `BindCredentials` production callers outside tests/host wiring).
- **Minimal correction:** route `reconcileOnce` through the same per-send sequence (binding lookup → `mintAndConsume` with a reconcile-scoped intent, or explicitly refuse credentialed reconcile fail-closed until G2-09 defines it), + one PG18 leg asserting provider sees the injected header (or refusal) on reconcile. **Must land before credentialed reconcile is relied upon; gate at integrated-G2 checkpoint. Does not block G2-06 start.**

### P13-02 — MINOR: revoked credential classified retryable

`credential.go:365-366`: `ErrCredentialRevoked` → `tryRetryable` ("definitive, no lease"). Revoke is terminal for that credential until re-enroll; the K7 loop will re-Mint/revoke-check until retry exhaustion, ending FAILED with repeated evidence. Safe (no lease finalized on revoked credential — `refreshFor`/finalize refuse) but misclassified vs. the design's deny/terminal vocabulary. Correction: map `ErrCredentialRevoked` (and arguably `ErrCredentialNotFound` when enrollment is the fix) to terminal-deny with distinct evidence. Ride-along.

### P13-03 — MINOR: Decl.Name == Ref().ID convention unenforced

Execb is internally consistent *if* hosts keep `Decl.Name == cap.Ref().ID`: `h.caps` keyed by real ID (`execb.go:196,206`), `CapID: ref.ID` (`:448`), `Uses` from spec (real capability IDs, `sdk.go:297`), while `erasureCap.Ref()` returns `decl.Name` (`:459`) — so `checkUses` (`fx.go:720-728`, wants `Ref().ID ∈ Uses`), `checkCapID`, budget scope, binding lookup, and descriptor gate all silently key on `Decl.Name` through the erasure cap. `ValidateDeclaration` (`execb.go:231-270`) checks name non-empty but never `Decl.Name == cap.Ref().ID`. A host wiring `Decl.Name="charge"` with `cap.Ref().ID="test.charge"` breaks fail-closed (entry denials, zero sends) — safe direction, latent DX trap, not a live defect (all exercised wirings agree; full execb suite green). Correction: one equality check in `BindCapability` (fail-fast at wiring). Same convention governs §5.1 descriptor keying — judged consistently here.

### P13-04 — MINOR: failure evidence is fx-side only

§6.2 enumeration: Mint success → lease row + receipt (`store.go:196`); Consume success → lease `used_at` + receipt (`store.go:242`); grant allow/deny → `grant.evaluated` receipt *when emitter attached* (host wiring; `grant.go` emitter is optional), else fx try-evidence; Mint exchange failure → fx try-evidence only (`noSendMarker` class or hold evidence); Consume failure → fx evidence with lease ID (`credential.go:334`); descriptor/binding denials → fx evidence. Nothing evaporates entirely (journal attempt evidence persists the outcome class in all paths), but broker-side attribution for failures does not exist and success receipts hardcode `local-operator` (`store.go:69`). Collective-evidence condition from G2-02 approval is met; per-outcome broker receipts remain G2-05 remainder (already tracked). No correction beyond existing tracking.

### P13-05 — MINOR: unvalidated injection header name/scheme

`CredentialBinding.HeaderName/Scheme` (`credential.go:80-81`) flow unvalidated into `withCredentialHeader` → `hreq.Header.Set` (`conn.go`). Go's `http` will reject invalid header field names/CRLF at send time (fail-closed as a send error → classified by adapter, likely Unknown-hold), and `Header.Set` canonicalizes — no second-header smuggling observed, and caller-supplied `Authorization` remains refused by the blocklist *before* carrier injection (verified order in `Do`: blocklist loop → header copy → carrier `Set`). Correction: validate header name (token chars) + scheme (no CRLF/colon) at `validate()` bind time. Ride-along.

### P13-06 — OBSERVATION: concurrent rotation overwrite

Finalize tx (row `FOR UPDATE`, superseded check first, seal+UPDATE+lease INSERT atomic — verified `store.go:182-210` region) is correct per-Mint. Two concurrent Mints for *different* Effects sharing one credential can exchange the same presented refresh concurrently; provider may invalidate the first rotation when the second is used first. Whichever finalize commits last wins the stored ciphertext — if the provider's current token is the loser's rotation, next Mint presents a dead refresh → `invalid_grant` → auto-revoke (pre-existing strand path, now reachable only under true concurrency). Same-Effect concurrency is impossible (dispatchGate single claim). Documented here for G2-05 remainder; no code correction owed in this slice.

### P13-07 — OBSERVATION: spend under-record window

`RecordSpend` runs after applied, before `tryApplied` return (`fx.go` integration diff); error swallowed (`_ =`). Crash between provider-apply and record → under-count, budget over-admits until reconciled. Exactly-once-per-applied holds in-loop (applied terminates loop; replay never re-enters `oneProviderTry`) — verified by `TestCredentialedHappyPath` replay assertion (spent stays 7). Metered-without-recorder fails pre-send terminal (`credential.go:293-297`). Residual honest and bounded.

## Assumption verdicts (§6)

1. **subjectType — CLOSED.** Sole derivation: `Perm.Subject` else `Actor` (`credential.go:298-301`), both host-installed trusted values (execb `Perm` from intake, `tenantctx` verified at `fx.go:175-178`); `resolveGrant` tries workload→operator *only* on `DeniedSubject` (`:253-266`), any other denial terminal; oracle denies unsupported types by construction (`grant.go` migrations `ELSE false`). Same-ID-in-both-registries: workload wins by documented order; either registry's grant must exist for that subject — no wrong-type admission path found (operator fallback requires workload-oracle *subject* denial, and operator-oracle must still find the subject active + grant row).
2. **Evidence completeness — CLOSED WITH OBSERVATION (P13-04).** Every outcome class persists somewhere durable (lease rows, grant receipts when emitter attached, fx attempt/dispatch evidence always). No second K8 receipt needed; nothing evaporates. Broker-side failure receipts + attribution remain G2-05 remainder.
3. **Metered spend — CLOSED.** Bind-time: Metered⇒`SpendMinor>0`, unmetered⇒`SpendMinor==0` enforced (`credential.go:111-116`); zero is explicit-unmetered only. Exactly-once-after-applied verified; replay-safe; crash under-record is the documented residual (P13-07). Rowless-scope no-track semantics are pre-existing broker behavior, disclosed in code/test.

## Area notes (verified, no finding)

- **N-06 (§4.1):** `keys==nil` refused in `LoadSpec` after `Validate` (`config.go:104-13` in diff numbering); `LoadEnvSpec` initializes non-nil; legacy `Load` (`strict=false`) unaffected; empty-non-nil legitimately passes. Only strict caller is `LoadSpec`/`LoadEnvSpec` — no other `loadCore(strict)` path exists.
- **P12-M2 (§4.2/§7):** `checkCapID` at Execute entry after `checkUses`/`checkDecl`, before limits/restore/dispatchGate/journal (`fx.go:182-185`) — pre-mutation verified; empty passes; envelope consumption untouched; full execb/execa suites green this review prove legacy compat. Convention caveat = P13-03.
- **Custody (§4.3):** `MintedLease.token` unexported, set only in `MintForEffect` (`credential.go:226`), read only by carrier construction (`:344`); error paths format ids/classes only — broker errors wrapped with `%w` carry broker texts (no token material in broker error strings; exchange errors bucket provider codes). `MintRequest` carries no tenant/principal/token fields.
- **intentHash (§4.3):** length-prefixed framed SHA-256 (`credential.go:382-389`) — sound domain separation, no delimiter ambiguity. `grantVersion=0` constant: `Evaluate` exposes no version; binding impact nil — revocation is re-checked at Evaluate (pre-Mint) and credential version is enforced server-side at Consume; intent binds *who/what/which try*, grant freshness is temporal, not intent-carried. Acceptable.
- **Grant timing (§4.3):** Evaluate inside `MintForEffect` immediately pre-Mint (`credential.go:212-219`); no un-evaluated Mint path in the adapter (descriptor gate precedes in `mintAndConsume`). Residual window matches design §E.10.
- **§4.4 ordering:** authz (`AuthorizeAttempt`) → budget (`CheckBudget`) → credentialed mint → `Cap.Call` verified in code at HEAD; retries re-enter `oneProviderTry` and mint fresh per send; seq constant across in-loop tries because `BeginAttempt` (once per journal attempt, `effect.go:158`) precedes the loop and `nextAttemptSeq` reads journal depth (attempt row exists → depth constant during loop) — same-intent re-Mint claim verified. Consume-failure → `tryUnknown` hold, redelivery held at `dispatchGate` (verified + `TestCredentialedCrashWindows`).
- **§4.5 crash windows:** (a) authz row precedes Mint (`authorize.go:69-81` commits before `oneProviderTry` proceeds) → crash-after-Mint redelivery hits F-02/prior-auth + dispatch hold; lease expires unused — matches design. (b) Consume-committed → `tryUnknown` hold, no re-Mint. (c) send-before-decide → journal `ATTEMPTING`/`Unknown` via `DoEffect`/`finishDispatch`. Between applied-response and `RecordSpend`: P13-07. No other misclassification found.
- **P12-M1 (§7):** pgstore `BeginAttempt` serializes via `SELECT … FOR UPDATE` + version CAS (`effects.go:67-96`); `nextAttemptSeq` after `BeginAttempt` is depth of the single live attempt. `TestCredentialedConcurrentRedelivery` uses barrier start + exactly-1-hit + distinct-intent assertions — adequate to catch duplicate-send/duplicate-intent under the dispatchGate serialization (the only reachable interleaving). Closed as implemented.
- **G2-03 (§5.1):** `BindDescriptors` key==ID + `Validate()` fail-fast, copy-on-bind replace (`credential.go:430-446`); gate inside `mintAndConsume` pre-grant, terminal+marker denials verified in code (`:464-492`). Replace-during-Execute: map swap is a single field assignment; in-flight reads may see old or new registry — fail-closed direction for absent entries, benign for present ones. Override fields are host-wiring data only.
- **G2-04 (§5.2):** constructor + `do()` guards both present (`connectors.go:37-40,85-87`); zero-value refused at call time. Loopback check uses `u.Hostname()` (userinfo stripped by parser — `http://user@127.0.0.1` correctly loopback; trailing-dot `localhost.` and `0x7f.1` are *refused* — safe direction, fail-closed). Redirect poison returns error before second hop (test asserts exactly 1 hit). Redaction covers `APIError` payload text; transport `*url.Error` wraps URL (no token — header auth) and round-tripper errors don't echo headers. URL-escaped token echoes (e.g. `%74oken`) would evade `ReplaceAll` — residual only (server must echo the token at all); OBSERVATION-grade, folded into P13-05 ride-along. Signature change: all callers updated/compilegreen (fly + root hermetic suites PASS this review).
- **G2-05 (§5.3):** finalize atomicity verified (superseded check inside tx before rotation UPDATE; seal failure aborts tx → no lease); no generation bump, lease binds `cred.version`, Consume verified by `TestBrokerMintRefreshRotationPersists` (Mint1 lease still consumes after rotation). `clear()` on presented refresh (`store.go:151`) and rotated plaintext (seal arg copy cleared); all `Exchanger` impls updated (only `HTTPExchanger` + test fakes exist — grep-verified); empty `newRefresh` never masquerades (explicit `rotated` predicate `newRefresh != "" && != presented`).

## Gate results (this review, HEAD 38df079 / code at 7274660)

| Command | Result | Label |
|---|---|---|
| `task dev:test` (P7) | pass=244 fail=0 skip=3 pkgs=5, exit 0 — transcript `localgate-20261211T053614Z-p1808624` | **PASS** (freshly executed; converts carried→observed) |
| `task runtime:test:db` | all packages ok (fx 14.7s, execb 177.8s, incl. credential/concurrent/crash/descriptor legs) | **PASS** |
| `task runtime:test` | clean 59/249/6 | **PASS** |
| `task t1:test` | clean 215/22/0 | **PASS** |
| `go test ./fly/` | ok | **PASS** |
| `task dev:test:focused -- --pkgs ./broker/...` | pass=29/0, exit 0 — transcript `localgate-20261211T054026Z-p1823919` | **PASS** |
| `kernel:test` / `sdk:test` | not run (modules untouched in range — verified by diff file list) | **CARRIED** (202/53/7, 29/0/0 from prompt10 observation at e9b013b lineage) |
| Hosted Neon/Fly | owner-terminal only | **NOT RUN** |

Evidence-log honesty: commit scopes exact; gate labels in logs match freshly observed counts (pins 215 t1 / 59-249 runtime); `dev:test` correctly labeled NOT RUN/CARRIED in logs of the turn (this review now observes it PASS at 244/0/3 — delta vs carried 242/0/3 is +2 broker rotation tests, consistent). Crash-window legs use fakes for consume/mint failure injection but real PG18 for the gate/journal machinery — labels in logs say exactly that. Tracker correctly shows G2-02 implementation landed and G2-03/04/05 open (first slices), with this checkpoint recorded as opened.

## Unverifiable list

- Live provider behavior (rotation semantics, 401-on-reconcile in production, Connector Machine surface GAP-1): hosted, owner-terminal — NOT RUN, no inference made.
- `policy:check`: no new dependencies in range (diff-verified); not run.
- Multi-process concurrent redelivery beyond the in-process barrier test (P12-M1 residual is analysis-level; impl relies on dispatchGate/K6 serialization).
- Whether hosts attach the grants receipt emitter in production wiring (no production `BindCredentials` caller exists yet to inspect).

**Disposition: PASS WITH REMEDIATIONS — implementation stands. P13-01 fix gates credentialed reconcile reliance (integrated-G2 checkpoint); P13-02/P13-03/P13-05 ride along in G2-06/G2-08 windows. G2-06 may start now under the mandate.**
