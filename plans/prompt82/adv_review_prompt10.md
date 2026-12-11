Executing prompt10 — verifying Prompt9 remediations and the G2-02 design read-only against baseline `2e93eb1`.

External probe confirms R-01/R-06 behaviour including pointer, nil, enclosing-struct JSON, and Reload paths — no sentinel leakage. Now examining the R-05 diff and its PG18 test legs.

Design document read (594 lines). Now verifying every load-bearing citation against source at HEAD and checking the design's ordering, binding, and custody claims for gaps.

All pinned gates pass at HEAD, including the full PG18 `runtime:test:db` (real CAS path executed). Compiling the final report — no worktree files were touched.

# Scoped Adversarial Review — Prompt9 Remediations & G2-02 Design (prompt10)

### A. Review identity

- **Repository:** `/home/chaschel/Documents/go/worktrees/studio-v02-impl`, origin `https://github.com/PithomLabs/miniapp-studio`
- **Branch / HEAD:** `vision/v02-impl` @ `e9b013b69b882b1d4e71295b09246aee6f3be5ab`
- **Baseline:** `2e93eb1`; range `2e93eb1..e9b013b` — five linear commits verified (`1596a3e`→`f5baa7c`→`8cd3729`→`bd47c04`→`e9b013b`, each single-parent, no changes by other agents in range). Total diff 18 files, +1531/−52, exactly the reported scope (incl. pin `211→214`).
- **Worktree condition:** sources/evidence/tasks untouched by this review (verified clean). Pre-existing dirt only: `localgate-latest.txt` modified, untracked `localgate-*/` dirs and `plans/prompt82/{prompt8,prompt9,prompt9_imp,prompt10,adv_review_prompt8}.md` + a V3 copy. Tracker inspected read-only at the main worktree (`plans/miniapp-studio-v0.2.0/todo.md`, untracked there) — consistent with closeout log; not modified.
- **Date:** 2026-12-11. Read-only; external probe lived in `/tmp/kilo/probe10` (removed after use).

### B. Executive verdict

**PASS WITH REMEDIATIONS.** All five filed remediations are genuinely landed, tested on production paths, and regression-free at HEAD. **G2-02 design: DESIGN ACCEPTED WITH BOUNDED REMEDIATIONS** — two ordering/binding defects in the design's sequence (§B steps 4–8 vs. existing `fx.Execute` internals) must be fixed in the design text before/with the implementation card; no structural blocker, no owner decision beyond the existing authorization gate.

### C. Scope and verification coverage

Inspected: full diffs of all five commits; `t1/config/{typed,config,reload,spec,provenance}.go` + `secret_safety_test.go`; `admit/config.go` + tests; `runtime/fx/{dispatch,fx,conn,grantstore}.go`; `broker/store.go`, `grants/grant.go`, `connector/{registry,descriptor}.go`; citations spot-verified (`Mint:133`, `Evaluate:474`, `tenantctx.Install:29`, `EffectID:119`, `FakeRegistry:39`, `deniedTop:584` — all exact); `g2-02-design.md` (594 lines, read whole); V3 §12 + `prompt4.md:330-352` C4 texts; all five new evidence logs.

Ran (this review): `task t1:test` **PASS** 214/22/0; `task runtime:test` **PASS** 55/242/6; targeted admit config-rule tests **PASS** (all fixtures incl. `_test.go` carve-out); `hermetic-gate.sh` **PASS** (49 classified, 0 failures); `task runtime:test:db` **PASS** on disposable Docker PG18 (digest-pinned, `-race`, `fx ok 12.451s` — real SQL/CAS path executed, container reaped); external sentinel probe **PASS** (load/Reload errors, pointer/nil/zero formatting, enclosing-struct JSON). **SKIP:** 242 hermetic DB legs (by design, no DSN). **NOT RUN:** `task dev:test` P7, `kernel:test`, `sdk:test`, `policy:check` (modules untouched; closeout log carries them honestly) — **CARRIED** from `e9b013b` evidence only. No hosted Neon/Fly touched.

### D. Finding summary

| ID | Area | Severity | Finding | Blocks G2-02 impl? |
|---|---|---|---|---|
| N-01 | G2-02 design §B/§C.3 | REMEDIATION | Mint→Consume→dispatch ordering contradicts existing `fx` internals: `dispatchGate` would be re-entered per attempt, `oneProviderTry` mints per retry-try | Yes — design amendment (small) |
| N-02 | G2-02 design §C.2/§E6 | REMEDIATION | `MintRequest` lets host supply `Provider/CapabilityID/Target` freely; bound capability is `call.Cap`/`Decl`, descriptor lookup at fx layer unspecified | Yes — design amendment (small) |
| N-03 | R-05 residual | OBSERVATION | `CasDispatch` is still a *generic* edge API: `Dispatching→Dispatching` is reachable by any future caller, not only `ReconcileDispatch`; event discipline is convention+ sole-caller-today | No — track to G4 wiring/TODO |
| N-04 | R-02 rule edges | OBSERVATION | Suffix match `/t1/config`, raw `"`/`` ` `` trimming, unquoted-path assumptions; func-value-alias residual documented (O-03) | No |
| N-05 | R-04 | TRACKED ACCEPTABLY | Digest delimiter ambiguity unchanged, correctly scoped (see F) | No |
| N-06 | O-02 | REMEDIATION (low) | `LoadSpec(keys=nil)` still silently disables unknown-key rejection; tracked but no guard/test; design uses strict path | No — add guard in impl card |

### E. Detailed findings

**N-01 — REMEDIATION. Design ordering places Mint/Consume *after* the dispatch claim, but the existing engine mints *inside* per-try execution after `dispatchGate` claims `Dispatching`.**
`g2-02-design.md:204-221` (steps 5–9) vs. `runtime/fx/fx.go` `Execute` (`fx.go:215` gate → `runAttemptLoop` → `oneProviderTry:583` → `call.Cap.Call` per retry try, with F-02 re-call gate, retention gate, `AuthorizeAttempt`, budget check). Consequences the design doesn't state: (a) a retryable `tryRetryable` second try would re-Mint under the design as written (or reuse a consumed lease — design forbids, mechanism unspecified); (b) crash between Mint-finalize and `finishDispatch` leaves `Dispatching` + a live unused lease — design §D/failure matrix covers "between Mint and dispatch" but not lease-expiry cleanup/re-Mint-on-redelivery semantics; (c) `Consume` immediately-before-send must happen *inside* `oneProviderTry` (last gate before `Cap.Call`), not at sequence step 8. Why it matters: implementing §B literally double-Mints or breaks the F-02/retention gates. Minimal correction: amend §B/§C.3 to place `MintForEffect`+`Consume` inside `oneProviderTry` after authz/budget, once per *send*, with explicit redelivery rules (reconciled-NotApplied → new lease; held → no re-Mint). Blocks implementation until amended; no owner decision needed (design-internal).

**N-02 — REMEDIATION. Substitution claim overstates the proposed binding.**
§C.2 (`MintRequest{Provider, CapabilityID, Operation, Target, ConnectionID}` "from host") + §E row 6 ("descriptor/provider binding check") — but nothing in the design says *which* host values are authoritative or how fx resolves them. Ground truth: authoritative binding at the fx layer is `call.Cap.Ref()` + `call.Decl` (`fx.go:108-121`, `BindCapability` in `execb.go:172`); `connector.Descriptor` is data-only with no fx-side registry (design §A.3 admits `FakeRegistry` only). As written, an implementer could plumb attacker-influenced strings into `MintRequest` and still satisfy the design text. Minimal correction: pin in §C.2 that `Provider/CapabilityID/Operation` derive exclusively from `call.Cap.Ref().ID`/`call.Decl` (never request payloads), tenant/principal from `tenantctx`, and define the descriptor check as a call-time `CapabilityID ∈ {bound caps}` + `Target ∈ Decl`-derived set (or defer descriptor consultation to G2-08 explicitly). Blocks implementation until amended; no owner decision (G2-03 may refine grant mapping, not this pin).

**N-03 — OBSERVATION. R-05 self-edge restriction is convention, not enforcement.**
`CasDispatch` (exported) gates on `(from,to)` only (`dispatch.go:249-300`); today the *only* production taker of `Dispatching→Dispatching` is `ReconcileDispatch` (verified caller grep — `dispatchGate`/`finishDispatch` never take it), and `dispatchTransition` pins `Dispatching+EvDispatch→Illegal`. The commit message/log honestly state the F2 split (allowlist=edges, events=caller entry). Residual: a future caller could misuse the edge to re-mark evidence. Track to G4 wiring review; do not reopen R-05.

**N-04 — OBSERVATION. `checkLegacyLoad` (`admit/config.go:195-252`) details.**
(a) Qualifier resolution uses `strings.HasSuffix(p, "/t1/config")` after trimming `"`/backtick — a path like `example.com/x/t1/config` suffix-matches (false positive in the safe direction; fixture `other-package-load` uses `/config` so doesn't probe this). (b) Function-value aliasing documented as O-03 residual — acceptable under V3 typed/detected honesty. No false-negative path found within stated scope (aliased, unaliased, dot-import, `LoadEnv` all fire; production callers zero).

**N-06 — REMEDIATION (low). O-02 remains open in code.**
`LoadSpec(spec, lookup, nil, src)` → `rejectUnknown(spec, nil)` is a no-op (`config.go:104,218-235`); repo tests always pass complete keys, and step-2 callers don't exist yet. Tracked in tracker/design §I, but "tracked" currently means a sentence. Minimal correction: in the G2-02 impl card, either require non-nil keys (error if nil in strict load) or add a pinned test + doc line at `LoadSpec`. Does not block design acceptance.

No BLOCKERs. No secret leak reproduced via any path (typed getters refuse secrets before re-parse; `checkBounds`/`checkFormat` secret branches verified branch-by-branch; sentinel absent from load error, Reload error, `%v/%+v/%#v/%s`, pointer and nil formatting, enclosing-struct JSON — probe output confirmed).

### F. R-01 through R-06 disposition

- **R-01 — CLOSED.** Every value-bearing branch (bool/int/port/duration/url/enum/format/bounds/range) branches on `f.Secret`; parsed echoes withheld; both load paths share `checkValue`. Tests use distinctive sentinel across *all* branches + numeric echoes + non-secret diagnostics preserved, and exercise production `LoadSpec`/`Reload` (red-proven per log; behavior independently probed).
- **R-06 — CLOSED.** `String`/`GoString`/`MarshalJSON` render `Redacted()` only; `%#v` hits `GoString` (probe-verified); nil `*Snapshot` prints `<nil>` (no panic, no leak); "OPAQUE REFS" wording corrected everywhere (`config.go`, `doc.go`, `typed.go` greps clean); `Ref()` docs now state raw-value custody honestly. No pre-existing JSON callers broke (none exist).
- **R-05 — CLOSED.** Self-edge added narrowly; generic state-guarded UPDATE retained; PG18 legs prove `Dispatching+ATTEMPTING` and `Dispatching+UNKNOWN` clean persisted holds (owner+evidence) and stale-hold `won=false` with winner untouched — all re-executed green this review. **F1 may now be considered closed** as a defect: mechanism complete end-to-end (hold-safe → reconcile → replay/safe-redispatch); the remaining item is production *wiring* (D-02→G4), which is an accepted deferred dependency, not an F1 defect. Residual N-03 noted.
- **R-02 — CLOSED (as disposition).** `Deprecated:` markers honest (compat shim, removal at freeze); `config/no-legacy-load` wired into `checkConfig`→`CheckEx`, qualifier-by-import-path, `_test.go` skipped, same-name/other-path and receiver-method negatives pass, framework self-scan clean, zero production callers verified independently. Deprecate+forbid (not removal) is a safe compatibility policy given zero callers.
- **R-03 — CLOSED.** `ui-edge` now joins `2a` in the Authority scan; unknown roles fail closed; empty-role legacy skip documented; no fabricated G4 signal (D-01 intact).
- **R-04 — TRACKED ACCEPTABLY (N-05).** `provenance.go:34-47` unchanged (`k=v\n` rendering); ambiguity is real but impact stays evidence-binding only — no security guarantee in the design depends on digest uniqueness (provenance is not used for authorization anywhere). Tracked in tracker + design §I; low-cost length-prefix fix welcome at freeze, not required now.
- **O-02 — REMEDIATION OPEN (low, N-06).** Tracked accurately, not fixed; strict callers must pass complete key sets. Acceptable to carry into the impl card with the guard above.

### G. G2-02 design verdict (per area)

- **Source audit (§A):** PASS — every load-bearing citation verified exact at HEAD; gaps list (A.6) accurate (zero Mint callers, `Evaluate` unwired, `(tenant,provider)` selection, `local-operator` receipts, discarded refresh rotation).
- **C4 trust model (§0):** PASS — `c4-credentials-v1.log` confirmed absent (path + `git log --all`); semantics faithfully taken from V3 §12 + `prompt4.md:330-352,352-360`; principal/tenant/credential/provider/capability/target/grant/Effect correctly separated; no invented per-row fields.
- **Principal/credential/target binding (§B/§C.2):** CONDITIONAL — see N-01/N-02 (ordering + authoritative-source pinning).
- **Role 2b Mint caller (§C.1):** PASS — fx-internal seam, `Driver.Minter` optional fail-closed mirroring `Grants`/`Budgets`, no tenant/principal in request, admission package boundary cited correctly (`deniedTop` includes `broker`/`grants`).
- **Credential custody (§A.5/§C.5/§D):** PASS — config `Ref()` explicitly *not* a broker handle; token never a struct field; persistable-vs-never-persisted list complete; existing-vs-proposed cleanly separated; gaps (injection hook, exchanger) stated as gaps, not features.
- **Effect integration (§B/§F):** CONDITIONAL (N-01) — dispatch-first ordering, UNKNOWN≠retry invariant, R-05 hold reliance all correct in intent; per-try placement unspecified.
- **Persistence/transactions (§D):** PASS — app-owned tables, no hidden Studio DB, no false cross-DB atomicity, crash windows enumerated.
- **Authorization matrix (§E):** PASS — all 12 prompt10 cases present with decisions/enforcement/evidence; rows 5–8 mechanisms thin but to be pinned per N-02.
- **Failure/UNKNOWN (§F):** PASS — transient only pre-contact; post-send timeouts hold; rotation version-fenced; consistent with existing machine + R-05.
- **Rotation/revocation (§A.1/§F/§H):** PASS — ≤TTL in-flight residual and discard-rotated-refresh honestly recorded; ownership by G2-05/G2-06 correct.
- **Testing plan (§G):** PASS — hermetic substitution/negative/PG18-concurrency lanes concrete, red-before-green acceptance, hosted correctly NOT RUN; test states not misrepresented.
- **G2-03…G2-09 boundaries (§H):** PASS — Grant type split, ConnectorClient custody, residuals, Neon enforcement, adapters each owned elsewhere; nothing silently pulled into G2-02.
- **Interface ownership/`fx.Conn` (§C.7):** PASS — package table accurate; `fx.Conn` untouched in this round (verified: `conn.go` absent from range diff).

### H. Deferred dependencies

D-01 (G4 role manifest), D-02 (G4 reconciler wiring), D-03→G2-05/G2-06 (GAP-2/3 residuals, rotation execution), G2-03 (grant→Connector + type split), G2-05 (broker residuals), G2-06 (Neon enforcement) — all recorded accurately in design §H, tracker, and code docs; none falsely claimed complete anywhere inspected. The design assumes none complete (principal source = existing `tenantctx`; reconciler = function+tests only).

### I. Recommended next action

**Authorize G2-02 implementation after specified bounded remediations** — amend `g2-02-design.md` §B/§C.2/§C.3 to pin (N-01) per-try Mint/Consume placement inside `oneProviderTry` with redelivery lease rules, and (N-02) authoritative derivation of provider/capability/target from `call.Cap`/`Decl`, before the implementation card starts. Owner authorization for implementation remains a separate explicit decision; this review does not grant it.

### J. Evidence index

Commits: `1596a3e` (R-01/R-06, `t1/config/{typed,config,doc}.go`, `secret_safety_test.go`, pin 214), `f5baa7c` (R-05, `runtime/fx/dispatch{,_test}.go`), `8cd3729` (R-02/R-03, `admit/config{,_test}.go`, `t1/config/{config,spec,spec_test}.go`), `bd47c04` (design), `e9b013b` (closeout). Logs: `r01r06-secret-safety-v1.log`, `r05-dispatch-hold-v1.log`, `r02r03-legacy-uiedge-v1.log`, `g2-02-design-v1.log`, `prompt9-closeout-v1.log`. Design: `plans/prompt82/g2-02-design.md`. Gates this review: `t1:test` PASS 214/22/0, `runtime:test` PASS 55/242/6, `runtime:test:db` PASS (PG18, `-race`), admit config-rules PASS, hermetic-gate PASS 49/0, sentinel probe PASS (load/Reload/format/JSON contexts).