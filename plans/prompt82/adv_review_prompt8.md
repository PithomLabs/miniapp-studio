Adversarial review per prompt8 — reading capability and v3_plan, tracing claims against code.

Loaded prompt8 scope: G2-01 Factor III (14 items), F1–F10 remediations, and G2-02 handoff. Verifying commit lineage and code claims read-only.

G2-01 code and F1–F10 diffs inspected in the worktree. Now probing bypass paths adversarially — legacy loaders, secret leaks in errors, checkValue on secrets, and callers.

Found likely bypasses in legacy `Load` (skips `Spec.Validate`), secret-value leakage via `checkValue` errors, and a `Dispatching` self-loop issue in `ReconcileDispatch`. Verifying each against tests, journal semantics, and original F-findings.

`ReconcileDispatch` has no production caller — its “hold” path calls `CasDispatch(Dispatching→Dispatching)`, which the new F2 allowlist rejects as illegal. Checking whether tests cover that leg and whether this is a live defect or a documented hold.

Pinned tasks confirmed clean at HEAD (`t1` 211, `sdk` 29, `kernel` 202, `runtime` 55/242) and `kernel:check` is wired in CI. Now checking the remaining evidence claims — PG18 legs, legacy-loader reachability, and G2-02 broker custody.

# Scoped Adversarial Code Review — G2-01 Factor III & G1 Remediations F1–F10

### A. Review identity

- **Repository/worktree:** `/home/chaschel/Documents/go/worktrees/studio-v02-impl`
- **Remote:** `origin https://github.com/PithomLabs/miniapp-studio`
- **Branch:** `vision/v02-impl`
- **HEAD:** `2e93eb1715ff3d54548a32a1f3a0225b2c681207`
- **Working-tree status:** Dirty only in evidence artifacts — modified `plans/evidence/test-overhaul/localgate-latest.txt`, untracked `localgate-*/` run dirs, untracked `plans/prompt82/prompt8.md` (the review prompt). No source modifications; reviewed code is exactly HEAD.
- **Canonical tracker:** No `plans/miniapp-studio-v0.2.0/` tree in this worktree. Tracking is by `v3_plan.md` §19 cards + `plans/evidence/v0-2-0-impl/*.log` + `plans/prompt82/adv_review.md`.
- **Reviewed commits (ancestry verified linear, file counts match report):** `8666cea` G2-01 (16 files ✓), `0b72fed` F1/F2, `b521485` F5/F10, `abe25b5` F6/F7/F4/F9, `2e93eb1` F3/F8 (HEAD), `690044f` G1-10 context.
- **Method:** Read-only. Diff inspection of all five commits, caller/importer greps at HEAD, adversarial path tracing, pinned Taskfile runs (`t1:test`, `sdk:test`, `kernel:test`, `kernel:check`, `runtime:test`), targeted hermetic tests (`fx`, kernel freeze/pin), `catalogue-lock.sh` run. No mutations, no PG18 containers, no hosted operations.

### B. Executive verdict

**PASS WITH REMEDIATIONS — G2-02 may proceed.**

G2-01's canonical strict path (`LoadSpec`/`LoadEnvSpec`) is substantively implemented and tested; F2–F10 are genuinely closed as specified. No structural blocker was demonstrated. Bounded remediations R-01–R-06 remain: two (R-01 secret-echo in validation errors, R-05 F1 hold-leg defect) must land before G2-02 *implementation* wires typed secrets or reconciler callers — neither blocks G2-02 *design* starting now. Item-12's role-sensitive admission binding is honestly deferred to G4 (D-01), and reconciler production wiring to G4 (D-02); neither is current proof.

### C. G2-01 Factor III assessment

| Item | Requirement | Code inspected | Test/evidence | Verdict |
|---|---|---|---|---|
| 1 Schema/version/owner | Strict semver `Spec.Version` | `t1/config/spec.go:135-149` `parseSemver`, semverRe | `TestSpec_ValidateOK/JoinsAll/BadSpecRefuses` ✓ | **PASS** |
| 2 Naming | UPPER_SNAKE `PREFIX_NAME`, `__` nesting | `spec.go:17-37` `prefixRe`/`validName` | `TestSpec_NestingOK` ✓ | **PASS** |
| 3 Precedence | Process-env only; launcher projects files | `config.go:76-82,100-111`; secrets registry | secrets pkg green in root suite ✓ | **PASS** |
| 4 Defaults | Secret fields carry no defaults | `spec.go:82-84`; `admit/config.go:104-168` | `TestConfigNoSecretDefault`, `TestSpec_ValidateJoinsAll` ✓ — but legacy path bypasses (R-02) | **REMEDIATION** |
| 5 .env | No app-side dotenv loading | `admit/config.go:42-97`, wired `admit.go:256` `checkConfig` | `TestConfigNoDotenv`, `TestFrameworkDotenvClean`; admit suite green at HEAD ✓. Computed-path residual documented | **PASS** |
| 6 Validation | 7 types, enum/bounds/format, getters, unknown-key, cross-field | `typed.go` (all 7 kinds), `config.go:204-221,179-192` | `TestTyped_*`, `TestLoadSpec_*` ✓ — secret values echoed in errors (R-01) | **REMEDIATION** |
| 7 Fail-closed | Joined errors gate readiness | `config.go:151-170`; `t1/lifecycle/lifecycle.go:72-78` `Ready` | Mechanism ✓; config→lifecycle app wiring is per-Miniapp by design (evidence log states this) | **PASS** |
| 8 Config vs credentials | Secrets as opaque refs; `Get` refuses | `config.go:135-139,242-256`; `typed.go:171-191` | `TestLoadSpec_OK`, `TestTyped_SecretGettersRefuse` ✓ — `Ref` returns raw value (O-01), errors leak (R-01) | **REMEDIATION** |
| 9 Provenance | Schema+env+source+non-secret digest | `provenance.go:34-47` | `TestProvenance_DigestBindsNonSecretsOnly` ✓. Delimiter-collision residual (O-04) | **PASS** |
| 10 Reload | Default NONE, explicit allowlist | `reload.go` (frozen/version refusal, checks re-run, immutable receiver) | `TestReload_*` incl. concurrent, `-race` via `t1:test` ✓. Unknown-key skip documented | **PASS** |
| 11 Rotation | Broker re-resolve, pool drain+refresh, fencing keys unrotated | `doc.go:25-28` contract; no env reads verified in `kernel/minirun`, `runtime/internal/ids`, `broker/store.go` | Contract documented+bounded (log honestly labels it). Mechanics belong to G2-02/G2-06 (D-03) | **PASS (contract)** |
| 12 One Spec / roles | 2a must not declare DB/authority | `spec.go:108-127` `CheckRole`; `admit.Manifest` (`admit.go:51-59`) verified to have **no role field**; zero `CheckRole` callers outside tests | Mechanism tested; admit binding absent (D-01). ui-edge hole (R-03) | **DEPENDENCY** |
| 13 Compat | Same-major, config-minor ≤ schema-minor, downgrade refusal | `spec.go:159-175` `Compatible`; `config.go:227-236` | `TestCompatible` matrix, `TestLoadSpec_Downgrade` ✓. Absent `SCHEMA_VERSION`=legacy allowed (documented; launcher must always project it — O-05) | **PASS** |
| 14 Negatives | 8-case family + .env + rotation race | `negative_test.go`, `admit/config_test.go`, `reload_test.go` | All green at HEAD ✓ | **PASS** |

**Separate assessments:**
- **Secret-reference custody:** `Get` and all typed getters refuse secrets (verified code + tests). Custody is by convention, not type: `refs` stores the raw env value and `Ref()` returns it verbatim (`spec_test.go:143-146` expects `"postgres://secret"`). See O-01.
- **Provenance/digest safety:** Digest binds `Redacted()` only (secrets → constant mask); secret changes cannot affect it (tested). No low-entropy secret oracle. Residual delimiter ambiguity is O-04.
- **Reload/rotation:** Reload semantics are sound (see item 10). Rotation *execution* (broker re-resolve, pool drain/refresh) does not exist in `t1/config` and is not claimed to — contract only (D-03).
- **Role 2a authority rejection:** `CheckRole(RoleAgent)` rejects Authority fields and unknown roles fail closed. `ui-edge` incorrectly passes Authority fields (R-03); empty role skips by documented legacy design.
- **Admission effectiveness:** Both rules are wired into `CheckEx` and unit-tested both directions; framework self-guard (`TestFrameworkDotenvClean`) runs in the admit suite (green at HEAD). Static limits (computed paths, func-value aliasing) are documented residuals, consistent with V3's typed/detected/bounded honesty.
- **Item-12/G4 dependency:** Correctly declared, not fabricated. No authoritative role signal exists at admission today (verified `admit.Manifest` fields); no fake role was invented; `CheckRole` has zero production callers and is documented as awaiting the G4 binding (`spec.go:102-107`, g2-01 log residuals). This is *partially complete with a named dependency*, not completed proof.

### D. F1–F10 remediation assessment

| Finding | Fix commit | Corrected code inspected | Regression protection | Verdict |
|---|---|---|---|---|
| F1 ReconcileDispatch | `0b72fed` | `runtime/fx/dispatch.go:390-456` journal verdict + exits; battery extended | `TestReconcileVerdict`, `TestReconcileDispatchDB` (in commit log). **Gap:** Dispatching+ATTEMPTING leg errors (R-05); zero production callers (D-02) | **REMEDIATION** |
| F2 CasDispatch allowlist | `0b72fed` | `dispatch.go:249-300` `legalDispatchCAS` enforced pre-SQL; `Unknown→NotDispatched` etc. illegal pairs now error | `TestDispatchIllegalCAS` (8 illegal + 8 legal, nil-pool proves pre-SQL refusal) — observed PASS ✓ | **PASS** |
| F3 Sweep split | `2e93eb1` | `t1/river/adapter.go:26-38` ruling; disjoint kinds/queues/shapes verified in `t1/river/resume.go`, `runtime/execb/sweep.go`; zero production registrations verified by grep | `TestSweepSplitDisposition` in `runtime:test` (clean ✓) | **PASS** |
| F4 Aliased constructor | `abe25b5` | `runtime/riverseam_test.go:46-70` import-path-scoped `NewClient(` needle | Mutation claimed in log; code verified, suite green. Backtick/func-value residuals O-03 | **PASS** |
| F5 Identity site-string | `b521485` | `admit/admit.go` `verbSiteArg` (13 verbs) — all indices re-verified against actual `sdk` signatures (`Start@1, Deliver@2, DeliverEvent@2, Effect/Load/Tx/Wait/Sleep@1`, etc.) | `TestIdentityVerbSites` 19 fixtures; admit suite green ✓. Func-value alias residual O-03 | **PASS** |
| F6 Kernel root freeze | `abe25b5` | `kernel/export_freeze_test.go` `"."` in frozen set; golden contains `const Version` | `TestExportFreeze` observed PASS ✓ | **PASS** |
| F7 SDK enumeration | `abe25b5` | `sdk/export_freeze_test.go` go-list completeness leg | Leg green at HEAD (`sdk:test` clean); mutation claimed, not re-run | **PASS** |
| F8 Kernel pin + CI | `2e93eb1` | `kernel/import_pin_test.go` (stdlib+self+pgx positive pin); `.github/workflows/ci.yml:70` `task kernel:check` after `kernel:test` | `TestKernelImportPin` PASS ✓; `kernel:check` run: `MODULE-BOUNDARY-OK` ✓. Pin test lives in `kernel:test`; both run in CI | **PASS** |
| F9 catalogue-lock | `abe25b5` | `scripts/release/catalogue-lock.sh` skips non-Go dirs | Run at HEAD: `15/15 intact`, exit 0 ✓. Note: script is in `Taskfile.release.yml` only, not CI workflows — Go freeze tests cover package sets | **PASS** |
| F10 Host-bind checks | `b521485` | All 5 binds verified: execa `BindJob/BindBatch/bindFlowFp` (`start.go`), execb `BindJob` (`execb.go`), `BindBatch` (`batch.go`) — registry Version-match + `Version>=1` floor; no ceiling invented | Refusal tests in commit diffs; faithful skew-test rewrite inspected. Full execa/execb PG18 suites in log only (H) | **PASS** |

F2 note: the allowlist enforces `(from,to)` legality exactly as specified; event-preconditions (e.g. journal proof before `Dispatching→NotDispatched`) remain caller discipline in `ReconcileDispatch`/`dispatchGate`. Future CAS callers must enter through machine events — this is the G4 wiring obligation, not an F2 reopening.

### E. Test-count and evidence assessment

Independently observed at HEAD `2e93eb1` (pinned tasks, not bare `go test`):

- `task t1:test` → **clean, 211/22/0** (`-race`); `t1/config` separately: 30 top-level tests PASS under `-race` ✓ matches report.
- `task sdk:test` → **clean, 29/0/0** ✓. `task kernel:test` → **clean, 202/53/7** ✓. `task kernel:check` → **MODULE-BOUNDARY-OK** ✓.
- `task runtime:test` → **clean, 55/242/6** (hermetic; PG18 legs skip) ✓.
- Root `go test ./...` → all packages ok, incl. `admit`, `secrets`, `broker`, `grants` ✓.
- Isolated hermetic: `TestDispatchTransitionBattery`, `TestDispatchIllegalCAS`, `TestReconcileVerdict`, kernel `TestExportFreeze`+`TestKernelImportPin` — PASS ✓. `catalogue-lock.sh` → 15/15 ✓.

Reported-vs-verified: all hermetic counts match exactly at HEAD; no pin arrears remain. **Not independently verified** (see H): the 7-leg PG18 `TestReconcileDispatchDB` battery and full execa/execb PG18 suites (commit-attached logs; `runtime/fx/dispatch.go` unchanged since `0b72fed`, only test whitespace/golden touched after), P7 `dev:test` 242/0/3 and hermetic-gate 49/0 claims, all temp-probe mutation proofs (code inspected instead; review was read-only), and actual CI execution (wiring verified statically in `ci.yml`). Evidence logs are commit-attached rather than HEAD-stamped, but the code each log describes is unchanged at HEAD apart from noted golden/test-whitespace commits.

### F. Findings

**R-01 — REMEDIATION (security). Secret-field validation errors echo plaintext secret values.**
`t1/config/typed.go` `checkValue` (`fail("not an int: %q", value)` etc. for bool/int/port/duration/url/enum/format) is called in `config.go:131` and `reload.go:35` *before* the Secret split. A typed/format-constrained secret field with an invalid value returns the secret in the joined load error — contradicting the log's "errors do not reveal secrets" claim. Plain string secrets (canonical DSN refs) are unaffected, which bounds this. Impact: logs/evidence capture risk if load errors are recorded; G2-02 typed-secret use would inherit it. Smallest correction: for `Secret` fields, emit field-name-only errors (no `%q` value) in both loaders; add a negative test (invalid typed secret → error must not contain the value). **Blocks G2-02 implementation use of typed secrets; does not block G2-02 design.**

**R-02 — REMEDIATION (alternate path). Legacy `Load`/`LoadEnv` bypass the Factor III contract at runtime.**
`config.go:72-82` routes through `loadCore(strict=false)`, skipping `Spec.Validate` entirely: secret defaults, naming, duplicates, reserved `SCHEMA_VERSION`, prefix shape, enum/bounds/format spec rules, unknown-key rejection, downgrade check, and cross-field checks are all bypassed (`validateType` spec-shape rules in particular). Admit's static rule mitigates Miniapp literals only. Verified: zero production importers of `t1/config` at HEAD, so no live exposure — but the retained public API contradicts any unqualified "14 items DONE" reading. Smallest correction: record an explicit disposition during G2-02 scoping — either (a) deprecate/document legacy loaders as a non-Factor-III compatibility shim (admit-forbid in Miniapps, removal tracked for freeze), or (b) route them through validation with a compat decision. **Does not block G2-02 design; must not be relied on by G2-02.**

**R-03 — REMEDIATION (bounded; fix with D-01 before G4 binding). `CheckRole` permits Authority fields for `ui-edge`.**
`spec.go:110` returns nil for `RoleUIEdge` (and empty role, documented legacy). UI/Edge is non-authoritative under V3; an Authority-marked (DB) field in a ui-edge Spec should fail as it does for 2a. `TestSpec_CheckRole` currently pins the permissive behavior. Smallest correction: ui-edge fails on Authority fields like 2a; amend test. **Does not block G2-02.**

**R-04 — OBSERVATION (low). Provenance digest delimiter ambiguity.**
`provenance.go:41-44` renders `k=v\n` without escaping/length-prefixing; a non-secret value containing `\nOTHER=x` can collide distinct snapshots. Deterministic and secret-safe (no secret oracle — secrets render as a constant), so evidence-binding weakness only. Fix when convenient: length-prefix per field. **Does not block G2-02.**

**R-05 — REMEDIATION (F1 interaction; fix before reconciler wiring/new dispatch callers). Dispatching hold-leg is machine-illegal.**
For a `Dispatching` record whose journal is `ATTEMPTING`/`UNKNOWN`, `reconcileVerdict` returns `EvReconcileFailed`; `dispatchTransition` maps it to `(Dispatching, ActHold)` (`dispatch.go:139-143`), but `legalDispatchCAS` (`dispatch.go:249-261`) omits the `Dispatching→Dispatching` self-loop (the `Unknown→Unknown` loop *is* present). `ReconcileDispatch` therefore returns an illegal-CAS *error* and persists no evidence, instead of a clean hold. `TestReconcileDispatchDB` has no Dispatching+ATTEMPTING leg (its hold legs are Unknown+UNKNOWN, which works, and the by-design unreadable-journal early return). Safe direction — state remains `Dispatching`, never blind-redispatches — hence REMEDIATION, not BLOCKER. Smallest correction: add `Dispatching→Dispatching` to the allowlist + legal pin in `TestDispatchIllegalCAS` + one DB leg (Dispatching+ATTEMPTING → clean hold, evidence recorded). **Blocks wiring `ReconcileDispatch` callers (G4/G2-02-adjacent dispatch work); does not block G2-02 design.**

**R-06 — REMEDIATION (low; batch with R-01). `Snapshot` has no redacting formatter.**
No `String()`/`GoString()`/`MarshalJSON` exists; naive `%v`/`%+v` logging of a Snapshot prints the unexported `refs` map (plaintext secrets). `Redacted()` is the safe path but nothing steers callers to it. Smallest correction: add `String()` rendering `Redacted()` only. **Does not block G2-02 design.**

**D-01 — DEPENDENCY. Item-12 role-sensitive admission binding → G4 manifest role.**
Verified genuinely assigned and not faked: `admit.Manifest` has no role field, `CheckRole` has no production callers, and both `spec.go:102-107` and the g2-01 log residuals name the G4 dependency. Must remain in G3/G4/G6 release criteria; R-03 should land with it. **Not a blocker.**

**D-02 — DEPENDENCY. `ReconcileDispatch` production wiring → G4.**
Verified zero production callers (only `dispatchGate` in `runtime/fx/fx.go` Execute path). Until the G4 sweeper/operator wiring lands, `Dispatching`/`Unknown` records hold indefinitely — the safe direction, documented at `dispatch.go:31-33`. G2-02 must not assume automatic reconciliation. **Not a blocker.**

**D-03 — DEPENDENCY. Rotation execution mechanics → G2-02/G2-06.**
Config-layer contract (broker-owned re-resolve, fencing keys never config) is documented and the non-config claim verified by grep. Pool drain+refresh and broker rotation execution are future-gate work. **Not a blocker.**

**O-01 — OBSERVATION. `Ref()` returns the raw env value, not a broker reference.**
`config.go:136` stores `v` directly. "Opaque ref" custody is therefore convention: any Snapshot holder can retrieve every secret via `Ref`. For G2-02: broker `Mint` (`broker/store.go:133`) takes tenant/provider/capability/intentHash and resolves refresh tokens from its own DB — config refs play no role there, and Ref output must never be treated as safe-to-log or broker-resolvable.

**O-02 — OBSERVATION. Strictness depends on caller-supplied keys.**
`LoadSpec(..., keys=nil, ...)` silently disables unknown-key rejection; `LoadEnvSpec` is the safe path (builds keys from `os.Environ`). No production callers exist yet. Consider documenting or requiring non-nil keys. Related minor: `Format` regexps are unanchored by construction (authors must anchor).

**O-03 — OBSERVATION. Static-scan residuals (consistent class, honestly bounded in V3).**
Func-value aliasing (`f := sdk.Effect; f(ctx, siteVar, …)`), backtick-quoted River import paths for the F4 needle, and `admit:allow` escapes can evade the direct-call scans. The G3-07 branded-site-type remains the proper F5 closure. These do not reopen F4/F5 verdicts.

**O-05 — OBSERVATION. Downgrade check is bypassable by omission.**
Absent `APP_SCHEMA_VERSION` = legacy allowed (`config.go:229-231`, pinned by tests). Deployed launchers must always project it; pairing enforcement is G4/G6 (already tracked there).

No structural blockers were identified.

### G. G2-02 readiness

1. **G2-01 status:** Partially complete with a deferred dependency — canonical strict path complete; item-12 admission binding deferred to G4 (D-01); bounded remediations R-01–R-06 open.
2. **F1–F10 actually closed?** F2–F10 yes (with O-03 residuals tracked to G3-07). F1 mechanism landed but not fully closed: R-05 hold-leg defect + D-02 wiring deferred to G4.
3. **Begin G2-02 immediately? Yes** — design may proceed now. Land R-01 and R-05 before the first G2-02 implementation commits that depend on typed secrets or new dispatch/reconcile callers; record the R-02 legacy disposition during G2-02 scoping.
4. **Guarantees G2-02 may safely depend on:** `LoadEnvSpec`/`LoadSpec` strict validation with launcher-supplied complete key set (unknown-key rejection, downgrade rule, cross-field checks); typed getters for non-secret fields; `Get`/getter refusal for secrets; `Redacted()` masking; provenance (schema/env/source + redacted-only digest, modulo O-04); Reload allowlist/version-refusal semantics; `CheckRole` for Role 2a. **May not depend on:** `Ref()` as an opaque broker reference (O-01), legacy `Load`/`LoadEnv` as Factor-III-compliant (R-02), validation error strings for typed secrets (R-01), `CheckRole` ui-edge behavior (R-03), or automatic dispatch reconciliation (D-02).
5. **Narrow prerequisites:** R-01, R-05 (small, local fixes); R-02 disposition decision recorded. No architectural rework of G2-01 is required — config provenance/profile semantics are sufficient context for a trusted effect-boundary operation, provided no config state is treated as identity/grant proof (none currently is; `CheckRole` takes a caller string and has no callers).
6. **G4 role-manifest dependency correctly tracked? Yes** (D-01) — named in code docs and evidence residuals, with no fabricated role signal. It must surface in G3/G4/G6 release criteria and must not be mistaken for completed proof.

**Recommendation: proceed to V0-G2-02 — Mint-caller design and Role 2b effect-boundary wiring.**

### H. Review limits and unverified claims

- **PG18 integration legs NOT re-run:** `TestReconcileDispatchDB` battery, full execa/execb PG18 suites, `runtime:test:db`. Relied on commit-attached logs (`8666cea`–`b521485`); underlying `dispatch.go` unchanged since its log. P7 `dev:test` (242/0/3) and hermetic-gate (49/0) claims likewise not re-run.
- **Mutation proofs NOT re-run** (F3/F4/F6/F7/F8/F9 temp probes): read-only review; verified the corrected check code and green unmutated legs instead.
- **CI execution not observed:** wiring verified statically (`ci.yml:69-71`); no CI run inspected.
- **Individual test isolation:** `secrets.TestLoadPrecedenceAndConflict` and execa/execb refusal tests verified at package/suite level and by diff inspection, not isolated `-run` observation.
- **No hosted evidence claimed or verified:** Neon/Fly live behavior remains NOT RUN (correctly unattributed in all logs).
- **Pre-existing dirty evidence files** (`localgate-*`) were out of scope and unexamined.