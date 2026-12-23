# GG-25-3 independent adversarial review (record)

- **Reviewer:** independent general subagent, fresh context, read-only, no part in the implementation
- **Commits reviewed:** `37e7926` (assurance context), `6101e0e` (declared-strength enforcement)
- **Verdict:** APPROVED WITH NON-BLOCKING FINDINGS
- **Follow-up fixes:** F1 (async strength rejected), F3/F4 (absent assurance, strength-without-grant, handler-not-run), F5 (principal reconciliation in `execb.Invoke`), F7 (terminology), F8 (agent-channel assurance documented). F2 record paths corrected. F6 (frozen v3 Spec amendment) is escalated as a broader contract change.

The review is recorded verbatim below.

---

# Independent adversarial review — GG-25-3 (Class A assurance context)

**Repository:** `/home/chaschel/Documents/go/worktrees/studio-v0.2.6-impl` (branch `release/v0.2.6`)
**Commits:** `37e7926` (assurance context), `6101e0e` (declared-strength enforcement)
**Proposal:** `plans/v0.2.6/gg-class-a-assurance-context.md`
**Evidence:** `plans/evidence/v0-2-6/gg-25-3-assurance-v1.log`
**Release position:** `v0.2.6` tag = `925c753`; `6101e0e` is **not** an ancestor of `v0.2.6` (`git merge-base --is-ancestor` → false). The "post-v0.2.6, targets v0.2.7" statement is factually correct.
**Review mode:** read-only; no files, tags, or branches changed.

## Verdict

**APPROVED WITH NON-BLOCKING FINDINGS.**

The Class A guarantees the owner asked for are implemented and hold: identity/assurance are read-only and runtime-supplied on the executor path; legacy ingress yields unknown assurance; `RequiredStrength` is exact-token, carried unchanged into the registry, and enforced before the handler on **both** Query and Command, with the registry as the authority over a hand-built Spec. No Class A bypass was found.

F1 is the one finding I would not let ship in v0.2.7 as-is, but it does not invalidate GG-25-3's Class A scope.

---

## Findings

### F1 — `RequiredStrength` is silently unenforced on Job/Batch/Flow registrations
- **Severity:** security-correctness (should gate the v0.2.7 release, not GG-25-3's Class A acceptance)
- **Location:** `sdk/sdk.go:275` (`checkStrength` runs for every kind), `runtime/execb/execb.go:378-391` (BindJob compares only Permission/Version), `runtime/execb/flow.go:135-142`, `runtime/execb/batch.go:134-141`, `runtime/execb/taskverbs.go:391-392`
- **Scenario:** `sdk.Job(app, "j", sdk.Spec[In]{Permission: "p", LogicalKey: k, Version: 1, RequiredStrength: "oidc"}, h)` is accepted; the Registration records `"oidc"`; `BindJob` accepts it; the worker runs `h` with no assurance and no strength check. Same for Batch and Flow. `Spec` is shared by all five kinds and its doc does not scope `RequiredStrength` to Class A.
- **Evidence label:** code-verified (no test exercises it).
- **Impact:** a Miniapp author can declare a security control that the framework silently does not apply on async paths (fail-open relative to the declaration). It is not a Class A bypass.
- **Correction:** reject a non-empty `RequiredStrength` at registration for `OpJob`/`OpBatch`/`OpFlow` (panic like other misplaced options), or enforce it in execb and document that it always denies there because Task/Item carry no assurance. Add a test.

### F2 — v0.2.6/v0.2.7 artifact placement and a contradictory release-doc claim
- **Severity:** non-blocking
- **Location:** `plans/v0.2.6/gg-class-a-assurance-context.md:112` ("Docs | this proposal; v0.2.6 release notes"), proposal/evidence filed under `plans/v0.2.6/` and `plans/evidence/v0-2-6/`, `plans/v0.2.7/todo.md:6` (declares evidence under `plans/evidence/v0-2-7/`, which does not exist), `docs/release-v0.2.7.md:12` vs `:80`
- **Scenario:** the change targets v0.2.7, yet its proposal and evidence live in the immutable v0.2.6 record and the v0.2.6 tracker is untouched; `docs/release-v0.2.7.md` says "`Reader`, `Writer`, `Task` and `Item` … now carries … `Kind`, `Strength`" while its own Known Limitations (line 80) and the code (`sdk/task.go:43,102`) say Task/Item carry no assurance.
- **Evidence label:** code-verified (document inspection).
- **Impact:** release record can attribute a v0.2.7 change to v0.2.6, and the release notes overstate what shipped.
- **Correction:** move/cross-reference the proposal and evidence under v0.2.7, fix line 112, correct the release-doc sentence, and update the v0.2.7 tracker evidence path.

### F3 — Evidence claims "unknown assurance denied" and "grant check still runs independently" without tests
- **Severity:** non-blocking
- **Location:** `plans/evidence/v0-2-6/gg-25-3-assurance-v1.log:60-63`
- **Scenario:** no test invokes a `RequiredStrength` operation with assurance entirely absent, and no test combines satisfied strength with a denying policy. The only denial cases use `session` (present but unequal), and every `RequiredStrength` test uses `allowAll`.
- **Evidence label:** code-verified (both are true by inspection: `requireStrength` maps `!ok` to `""`; `authz.Check` precedes it and both must pass) but **not** unit-proven.
- **Impact:** the word "Proven" overstates coverage; a regression that treats absent assurance as allowed, or that skipped grants when strength matches, would not be caught.
- **Correction:** add the two cases (absent assurance → `ErrDenied`; valid `oidc` + deny policy → `ErrDenied`, handler not run), or relabel the evidence as code-verified inference.

### F4 — Denial tests do not prove the handler did not run
- **Severity:** non-blocking
- **Location:** `runtime/execa/identity_test.go:59-69` (Query), `:256-260` (Command)
- **Scenario:** the tests assert `errors.Is(err, ErrDenied)` only. If `requireStrength` were moved after `op.Handler` and the error returned afterwards, the tests would still pass, though the handler (and any external side effect before the rollback) would have executed.
- **Evidence label:** code-verified that current placement is before the handler (`runtime/execa/execa.go:237,299`); tests are not discriminating on placement.
- **Impact:** the "before the handler" requirement rests on code reading, not a regression test.
- **Correction:** add a `ran` flag asserted unchanged on both denied calls.

### F5 — Assurance is not bound to the t1 identity; it survives principal replacement
- **Severity:** security-correctness (hardening; requires application misuse, grants stay authoritative)
- **Location:** `runtime/internal/tenantctx/tenantctx.go:33-35,92-96`, `runtime/execb/execb.go:459-467`
- **Scenario:** app code passes an assurance-bearing request context (`oidc`, principal `u1`) into `Host.Invoke` with principal `u2`. `VerifyInstall` checks the tenant only, then `Install` replaces the principal while the assurance value remains in the parent context. A nested Class A call as `u2` then satisfies `RequiredStrength: "oidc"` with `u1`'s assurance. `VerifyInstallIdentity` would have denied, but `execb.Invoke` does not use it.
- **Evidence label:** code-verified.
- **Impact:** assurance/identity divergence (misattribution). It does not bypass grants; it can only mis-satisfy the new strength gate if an app reuses a context across principals.
- **Correction:** clear or reconcile assurance whenever identity is (re)installed, or store assurance in the same value as the identity; use `VerifyInstallIdentity` in `execb.Invoke`; add a regression test.

### F6 — Frozen v3 §3.1 `Spec` contract not amended; admission ignores `RequiredStrength`
- **Severity:** non-blocking
- **Location:** `plans/api/interface_consolidated_v3.md:288-302` (five fields), `sdk/sdk.go:62-80` ("frozen §3.1"), `admit/v3register.go:447-499` (unknown Spec keys ignored), `admit/derived.go`
- **Scenario:** a Miniapp declares `RequiredStrength`; admission neither validates the token nor records it in the derived operation contract, and the frozen interface document still defines `Spec` without it.
- **Evidence label:** code-verified.
- **Impact:** contract/manifest drift; a release manifest cannot show which operations require strength. (GG-25-2's identity additions have the same pre-existing documentation gap.)
- **Correction:** record a versioned amendment to the frozen contract and extend admit's parse/derived record, or explicitly declare the field opaque to admission.

### F7 — "Never an authorization decision" is no longer literally true
- **Severity:** non-blocking
- **Location:** `plans/v0.2.6/gg-class-a-assurance-context.md:64` ("no authorization decision"), `sdk/db.go:60-65`, `runtime/execa/execa.go:495-507`
- **Scenario:** `requireStrength` denies access based on assurance. It can only deny, never grant, and grants remain the authority, but it is an access decision.
- **Evidence label:** code-verified.
- **Impact:** terminology only; a reader could conclude assurance cannot refuse an operation.
- **Correction:** state "never grants; may only deny when an operation declares `RequiredStrength`; grants remain the authorization authority".

### F8 — The repo's own agent ingress stays legacy and drops `AuthStrength`
- **Severity:** non-blocking
- **Location:** `runtime/agentchannel/resolver.go:32-43`, `runtime/agentchannel/agentchannel.go:68,204`
- **Scenario:** a verified agent-channel token already carries `AuthStrength`, but `Resolver()` returns only tenant/principal, so any `RequiredStrength` operation exposed through that channel always denies (unknown assurance). `Claims` has no actor `Kind`.
- **Evidence label:** code-verified.
- **Impact:** the new assurance surface is unusable for the only non-test ingress adapter in the repo; arguably intentional legacy behavior, but undocumented.
- **Correction:** add a V2 resolver forwarding verified claims (and a kind claim if desired), or document that agent-channel traffic is always unknown assurance.

---

## What I verified positively

- **No application override on the executor path.** `Reader`/`Writer`/`Task`/`Item` are sealed (`privateReader`/`privateWriter`/`privateTask`/`privateItem`), expose `Identity()` by value, and have no setter. `tenantctx.assuranceKey` is unexported and in an internal package; `InstallAssurance` is called only at ingress (`runtime/ingress/ingress.go:127`). The exported `NewReaderWithIdentity`/`NewWriterWithIdentity` are app-callable for unit tests, but no framework consumer trusts a caller-built Reader; `requireStrength` reads the executor context, not `Reader.Identity()`.
- **Hand-built Spec cannot bypass on Query/Command.** `checkOp` rejects both weaker and stronger `RequiredStrength` (`runtime/execa/execa.go:484-487`), and `requireStrength` uses the registry value (`:237,:299,:503`). The weakened-Spec test (`runtime/execa/identity_test.go:64-69`) would fail if either the comparison or `requireStrength` were removed.
- **Enforcement on both kinds and before the handler.** `execa.go:237` (Query) and `:299` (Command), before `BeginTx`, KeyedBy, approval, dedup and `op.Handler`.
- **Ordering vs grants.** `authz.Check` runs first, then `requireStrength`; both must pass before any transaction or handler. Neither can be bypassed in execa. There is no test of grant-denied-with-valid-strength (F3).
- **Legacy assurance is empty.** `LegacyResolver` supplies no Kind/Strength; `InstallAssurance` is always called (so an outer assurance is shadowed by empty), and `TestBodyIdentityIgnored` asserts the legacy handler sees empty assurance.
- **Export goldens are additive.** Diffing `v0.2.6..HEAD` on `sdk/testdata/exports.txt` and `runtime/testdata/exports.txt` shows only added symbols/fields and replaced doc lines; no exported symbol was removed. (Adding fields is source-compatible for keyed literals only; unkeyed external literals would break. Non-blocking compatibility note.)
- **No kernel/t1 change and no duplicated authority.** The two commits touch only `sdk`, `runtime`, and plans; kernel K1-K8 and `t1/identity` are untouched. The assurance carrier lives in the single `tenantctx` package, and grants/RLS remain the authority.
- **Gates reproduced:** sdk `33/0/0`; runtime hermetic `119/313/5`; runtime PG18 `440/0/5` (I created a fresh database `gg253_review` in the provided disposable instance and ran `go test -json -p 1 ./... -race`); ingress and tenantctx suites pass; sdk+runtime export-freeze tests pass; `task dev:check` exit 0; `task policy:check` "deps+boundary+endpoint gates passed".
- **Environment note:** running the runtime PG18 suite against the already-used `testdb` produced 6 failures from leftover rows/roles (e.g., `TestT1RLSAppRoleIsolation` saw 3 audit rows). That is test isolation, not a GG-25-3 regression; the documented gate uses a fresh database, where it is clean.
