# F6 amendment independent verification (record)

- **Reviewer:** independent general subagent, fresh context, read-only
- **Commit:** `d42eae1`
- **Verdict:** APPROVED WITH NON-BLOCKING FINDINGS
- **Follow-up fixes:** findings 1-4 and 6 remediated after this review; finding 5 (async bind no-op) recorded as a follow-up.

The review is recorded verbatim below.

---

# F6 amendment verification (GG-25-3) — commit `d42eae1`

**Repository:** `/home/chaschel/Documents/go/worktrees/studio-v0.2.6-impl` (branch `release/v0.2.6`, HEAD `d42eae1`, no tag contains HEAD; v0.2.7 unpublished)
**Scope reviewed:** admission contract → SDK registration → executor enforcement, the frozen v3 §3.1 amendment, and the proposal/evidence claims.
**Mode:** read-only. No files created or modified.

## Verdict

**APPROVED WITH NON-BLOCKING FINDINGS.**

The owner-approved F6 goal is met on the primary path: a literal `RequiredStrength` is parsed by admission, recorded in the canonical derived contract as `required_strength` with `omitempty`, refused on async kinds, carried unchanged into `sdk.Registration`, and enforced by the executor with the registry as authority on both Query and Command. No Class A access-control bypass was found. The findings are contract-attestation gaps, a validation asymmetry, test-discrimination gaps, and stale/incorrect documentation claims; none changes runtime authority.

## Chain summary

| Link | Status | Evidence |
|---|---|---|
| Source `Spec.RequiredStrength` → `V3Registration` (literal) | Works | `admit/v3register.go:499-504`, `admit/requiredstrength_test.go:43-71` (PASS) |
| Source (non-literal: const/var/concat) → `V3Registration` | **Silently ignored** | `admit/v3register.go:499-504` (only `*ast.BasicLit` STRING) |
| `V3Registration` → `DerivedOp` (`omitempty`) | Works, both entry points | `admit/derived.go:52,242,477` |
| Async refusal at admission | Works for literals | `admit/derived.go:228-239,463-474` |
| SDK registration carries + validates | Works (incl. NUL, async panic) | `sdk/sdk.go:219-226,277,311-313,335`; sdk suite PASS |
| Executor: registry authority + enforcement | Works on Query/Command | `runtime/execa/execa.go:216,237,270,299,465-489,495-507` (code-verified; DB tests skip here) |
| Frozen v3 §3.1 amendment | Consistent with semantics | `plans/api/interface_consolidated_v3.md:287,296,307` |

## Findings

### 1. Admission silently ignores a non-literal `RequiredStrength`
- **Severity:** Medium (contract attestation; not a runtime bypass)
- **Location:** `admit/v3register.go:499-504` (parseV3Spec)
- **Scenario:** `miniapp.Spec[In]{Permission: "p", RequiredStrength: strengthConst}` (or a concatenation, or a variable). The value is not an `*ast.BasicLit`, so `reg.RequiredStrength` stays `""`. Because empty is legal, no rule fires: the derived contract omits the field, the manifest can omit it, and admission passes. The runtime SDK registration still carries and enforces the value. The same blind spot lets an async declaration (`Job` + `RequiredStrength: const`) evade the Class-A-only admission finding (the SDK still panics at boot).
- **Evidence label:** code-verified (no test exercises it).
- **Impact:** the canonical contract cannot attest a declaration made through a const; a later change to the const is invisible to contract comparison. §3.3's "Invalid declarations MUST NOT be converted into runtime warnings or permissive defaults" is arguably violated by the silent empty default. Contrast: non-literal `Permission`/`Version` fail closed via `v3/permission` and `v3/version` rules.
- **Correction:** set a "present but unresolved" flag (like `UsesRaw`) and emit a `v3/required-strength` finding when the key is present but not a resolvable string literal, or resolve same-file consts. Add a test.

### 2. `CompareContract` never compares `RequiredStrength`; a manifest-only declaration can pass silently
- **Severity:** Medium (contract integrity)
- **Location:** `admit/derived.go:306-347` (per-field comparison), `:409-412` (fingerprint backstop)
- **Scenario:** `miniapp.json` declares `"required_strength": "oidc"` while the source declares none. If the manifest's `fingerprint` is left at the pre-edit value (which equals the derived empty-strength fingerprint), admission reports nothing: the field is not compared and the fingerprint matches. If the fingerprint is consistent, the only finding is the generic "fingerprint mismatch with no located difference (internal error; refusing)", which misdirects the author to report an admission bug. The same unlocated backstop applies to `contract diff` (`runtime/operator/contract.go:169`, classified `breaking *`).
- **Evidence label:** code-verified.
- **Impact:** a release manifest can claim an assurance requirement the runtime does not enforce; a real strength change is not diagnosed as such. The declared fingerprint is never recomputed from the declared operations, so a hand-edited manifest is not self-checking.
- **Correction:** add an explicit `want.RequiredStrength != d.RequiredStrength` comparison with a located message (empty is meaningful on both sides), and consider validating the declared fingerprint against the declared content. Add a test.

### 3. Admission token validation differs from the SDK: NUL is accepted; the evidence claims otherwise
- **Severity:** Low
- **Location:** `admit/derived.go:234` and `:469` (`len > 256 || ContainsAny(" \t\n\r")`) vs `sdk/sdk.go:223` (also `ContainsRune(s, 0)`); evidence `plans/evidence/v0-2-7/gg-25-3-assurance-v1.log:75`
- **Scenario:** `RequiredStrength: "oidc\x00"` produces no admission finding, while `sdk.register` panics at startup.
- **Evidence label:** code-verified (the evidence's "whitespace/NUL-free" claim for admission is false).
- **Impact:** an admitted contract can describe an operation that cannot boot; the gates disagree and the evidence overstates what admission checks. No bypass.
- **Correction:** share one validation helper (or add the NUL check and a test) across `admit` and `sdk`; correct the evidence sentence.

### 4. Validation is duplicated; only the `DeriveContract` copy is tested
- **Severity:** Low
- **Location:** `admit/derived.go:228-239` (CLI derivation) vs `:463-474` (`compareDerivedParsed`, the admission/verify path); `admit/requiredstrength_test.go`
- **Scenario:** removing the async/malformed checks from `compareDerivedParsed` only would leave every test green; the SDK panic remains the only runtime backstop.
- **Evidence label:** code-verified.
- **Impact:** the admission-path enforcement can regress unnoticed; the two copies can drift.
- **Correction:** extract one `validateStrength(r *V3Registration) []Finding` helper and add a test through the admission entry (`checkV3Suite`/`Verify`) or directly on `compareDerivedParsed`.

### 5. Async bind paths ignore `RequiredStrength` instead of rejecting a mismatch
- **Severity:** Low
- **Location:** `runtime/execa/start.go:132-177` (BindJob), `:183-228` (BindBatch), `:236-279` (BindFlow); similarly `runtime/execb/execb.go:369-401`, `runtime/execb/flow.go:125`, `runtime/execb/batch.go:122`
- **Scenario:** a hand-built async bind `Spec` carrying `RequiredStrength` is accepted and silently ignored (no assurance exists on `Task`/`Item`). Registration cannot carry it (SDK panics), so nothing can be weakened, but the declared requirement is a silent no-op rather than an internal wiring error as on Class A (`checkOp`).
- **Evidence label:** code-verified.
- **Impact:** inconsistent fail-closed posture; a host wiring mistake goes undiagnosed.
- **Correction:** reject a non-empty `spec.RequiredStrength` in the async bind/bind-check functions (or document explicitly that it is ignored).

### 6. Stale records and paths around the F6 amendment
- **Severity:** Low (documentation/process)
- **Location:**
  - `plans/evidence/v0-2-7/gg-25-3-assurance-v1.log:5` — proposal path still `plans/v0.2.6/...` (the file lives in `plans/v0.2.7/` after `2f13428`).
  - `plans/v0.2.7/gg-class-a-assurance-context.md:114` — evidence path still `plans/evidence/v0-2-6/...`.
  - `plans/v0.2.7/todo.md:29` and `plans/v0.2.7/release-report.md:55-57` — still record "F6 escalated", though `d42eae1` implemented it under owner approval; the live tracker was not updated at the F6 boundary.
- **Evidence label:** code-verified (file inspection).
- **Impact:** the release record contradicts the tree; F2's path correction is only partial.
- **Correction:** update the paths and the F6 status in the tracker/release report, or explicitly mark them as historic pre-amendment records.

### 7. Informational observations
- **Duplicate frozen doc:** `plans/zero/interface_consolidated_v3.md` is byte-identical to the pre-amendment `plans/api/interface_consolidated_v3.md` and was not amended. If `plans/zero` is an archive this is harmless; otherwise the two frozen copies now disagree.
- **Mutated Spec var residual:** `sameFileSpecVar` reads the AST literal, but package-level vars can be mutated in `init()` before registration. Admission could attest `"oidc"` while the runtime registers `""` (fail-open relative to the contract). The same static-analysis residual already exists for `Permission`/`LogicalKey` and is documented for Batch source; worth documenting for strength.
- **Agent-facing contract:** `miniappOperationCapability` (`cmd/studio/contract.go:309-362`) does not surface `required_strength`; the agent contract is unchanged by a strength declaration. Not required by F6, but a consumer of that artifact cannot see the requirement.
- **Forward compatibility:** manifests are decoded with `DisallowUnknownFields` (`admit/admit.go:411-412`), so a pre-F6 binary refuses a post-F6 manifest carrying a non-empty `required_strength`. Backward compatibility (new binary, old manifest) is unaffected; the empty case is byte-identical.

## Answers to the adversarial questions

1. **Source-declared but ignored / manifest-only:** Admission ignores a source declaration when the value is not a string literal (Finding 1). A manifest-only declaration passes silently when the fingerprint is stale, and otherwise only trips the generic internal-error backstop (Finding 2). Cross-file or computed `Spec` arguments are rejected up front ("no Spec literal"), so those fail closed.
2. **Empty-case backward compatibility:** Yes. `omitempty` means the field is absent from the operation JSON when empty, so the contract JSON and `DerivedContract.Fingerprint()` are byte-identical; existing manifests decode to `""`; `OpFingerprint` is likewise unchanged (tested). Caveats: adding a struct field breaks *unkeyed* `sdk.Spec` literals (source compatibility only; repo templates use keyed literals), and old binaries cannot read new manifests with a non-empty field (forward compatibility).
3. **Async slip-through:** No through the SDK (panic) or admission for literals (finding in both derivation entry points). Yes at admission for a non-literal value (Finding 1, but the SDK still panics), and a hand-built async bind Spec is silently ignored (Finding 5).
4. **Hand-built Spec weakening at execution:** No on Query/Command. `checkOp` requires exact equality in both directions and `requireStrength` uses `reg.RequiredStrength` (`runtime/execa/execa.go:484-487,503`). The weakened-Spec test (`runtime/execa/identity_test.go:81-86`) covers only weakening, and it is DB-gated.
5. **Frozen-doc consistency:** Consistent for empty, exact token, no ordering, deny-only, and grant authority. Gaps: the doc does not state the token validation rules or the Class-A-only admission rejection in §3.3, and admission's validation is weaker than the SDK's on NUL (Finding 3).
6. **Test discrimination:** Discriminating for `DerivedOp` recording and `omitempty` (dropping the assignment or tag fails `TestRequiredStrengthInDerivedContract`; dropping the field is a compile failure), for async/whitespace rejection in `DeriveContract`, and for SDK carry/async/whitespace. Not discriminating for `compareDerivedParsed` validation, NUL, `CompareContract` divergence, or a strengthened hand-built Spec (Findings 1, 3, 4; executor code is the only proof for the last).
7. **False claims:** The evidence's "Admission validates the token (... whitespace/NUL-free)" is false for NUL (Finding 3). The proposal/evidence paths and the "F6 escalated" tracker/release-report entries are stale (Finding 6). The hermetic-gate claim was not re-run by me (unverified here); the rest of the gate claims I could run are true.

## Verification performed (read-only)

| Check | Command | Result |
|---|---|---|
| Admit suite | `go test ./admit/` | PASS (`ok`, 19.6s) |
| F6 tests | `go test ./admit/ -run 'TestRequiredStrength' -v` | 2/2 PASS |
| SDK suite | `go test ./...` in `sdk` | PASS |
| Static gate | `task dev:check` | PASS (gofmt/vet/build root+runtime) |
| Policy gate | `task policy:check` | PASS (`deps+boundary+endpoint gates passed`) |
| Framework manifest | `go run ./cmd/frameworkgen -root . -check` | PASS |

**Not run:** the hermetic release umbrella (claimed "69 classified skips") and the PG18/DB executor tests (`requireStrength`/`checkOp` enforcement tests are DB-gated and skip without `TEST_MINIAPP_DATABASE_URL`); executor behavior above is code-verified, not re-executed. No containers were started.
