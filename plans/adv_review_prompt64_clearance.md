# Independent Adversarial Re-Review — Prompt64 Remediation Clearance

Brief: `plans/prompt66.md`. Governing: `plans/adv_review_prompt64.md`
(original findings), `plans/prompt64-remediation-plan-v3.2.md` (binding
architecture). Verification-only; no code modified, no commits, no live
operations. Report version: v1.

Baseline: branch `main`, HEAD `3123282` (unchanged since the original
review; all remediation uncommitted). No remediation implementation
report exists on disk — every disposition below rests on code I read
and tests/probes I executed, never on implementation summaries.

## 1. Executive verdict — BLOCKED

The remediation closes the large majority of the original BLOCKED
findings with genuine, well-tested machinery — but two requirements
fail independent verification:

1. **N1 [HIGH, new]:** the H2 coverage unit admits compiled,
   violation-carrying code when workflows declare empty `Files`
   globs (or the manifest declares zero workflows): coverage and all
   glob-scoped checks silently pass. Reproduced: a `net/http` +
   `http.Post` handler admitted with 0 findings. This directly
   contradicts prompt66 §C items 4, 6, and 8.
2. **M4 [MEDIUM, partial OPEN]:** `DoRetry` and `DoReconcile` denial
   paths discard the audit error (`_ = denyEffect`), violating RU-C4's
   explicit both-errors rule; the `TestNoSilentEvidence` sweep omits
   `lifecycle.go`, so the violation is unpinned. Reproduced: denial +
   dead sink returns bare `kernel: denied` on both paths.

The original BLOCKED verdict is therefore NOT cleared. Both blockers
have smallest-bounded corrections in §5 (a 3-line and a 2-line fix
plus regression tests — no new planning cycle).

## 2. Finding-by-finding disposition

Result: CLOSED = independently verified closed; OPEN = violated or
unverified; NOT VERIFIED = could not be established (none below —
every item was established).

| Finding/Unit | Required invariant | Implementation | Regression evidence | Independent verification | Result |
|---|---|---|---|---|---|
| H1 / RU-A1 | Approval binds exact source snapshot; manifest omission + post-validate mutation refused | `admit/closure.go` (Digest, Validation, Matches), `appreview.go` (validate/review/approve), `approve/` (Binding+Verify), `deploy/` (shipGoSnapshot, liveDeployBinding) | `TestDigestBuildMutationMatrix` (gomod/embed/asm/go/manifest/tag/GOFLAGS/cgo/header), `TestH1ApproveMutationMatrix`, `TestH1NoManifestRefuses`, `TestH1OutsideReplaceRefuses`, `TestBuildShipsGoSnapshot`, `TestLiveDeployBindingGo` | Read all wiring; ran admit + cmd/studio + deploy suites green; confirmed approve/deploy both re-verify + bind, ceremony shows signal | CLOSED |
| H2 / RU-A2 | `**` recursive, unmatched globs fail, nested covered | `matchGlob/matchSegs`, `checkGlobs` | `TestMatchGlob`, `TestAdmitGlobUnmatched`, `TestAdmitGlobstarNested` | Read matcher; ran suite green; own probe-3 repro now yields `coverage/uncovered` (§3) | CLOSED |
| H3 / RU-A3 | No method/dot-import evasion; cryptorand fails closed | Import ban + tracked values + dot idents + unconditional cryptorand (`admit.go:445-644`) | `fail-rand-method`, `fail-dotimport`, `fail-cryptorand`, `pass-classa-rand` fixtures, transport matrix, SDK shape | Read all three layers; ran suite green | CLOSED |
| H4 / RU-C1 | K7 trio: jitter, Retry-After, typed classes | `kernel/retry/retry.go` (Class, JitterFraction+Rand, cap-stop, Ambiguous, OutcomeForClass) | Seeded-jitter, cap-refusal, ambiguous-never-retries, class-mapping, jitter-vs-server-minimum pins | Read Runner line-by-line; ran kernel T1 `-race` green | CLOSED |
| H5 / RU-R1 | Fenced leases, crash/audit recovery, no wedge | `idempotency` (Adopt/Renew/Fence/Join/caps/evidence), `tick.go` (adopt await, renewal, final Renew), migration 000004 | `CheckFencedLeases`, `CheckTickRedrive`, `CheckDoEffectFences` both legs; clock-skew, outage, pre-claim pins | Read all paths; ran T1 + T2 pg16/18 green | CLOSED |
| H6 / RU-R2 | Single executor across drivers | `acquireItem`/`runItem` (Claim/Adopt/Conflict, renewal, final Renew) | `concurrent-drivers` (8 racers, exactly-once) both legs | Read + ran both legs green | CLOSED |
| H7 / RU-R2 | Resume identity + coherence | `itemsDigest` (uvarint), pre-fast-path verify, terminal assertions | shape-refusals, digest-tamper, coherence subtests both legs | Read + ran both legs; own reorder repro now refused (shape rule) | CLOSED |
| H8 / RU-R3 | Collision-free keys | `idempotency.Join` at batch composition | `CheckBatchKeyIsolation` (4 alias groups + hostile shapes) both legs | Read escaping proof; ran both legs green | CLOSED |
| H9 / RU-R4 | Fresh authz on retry/resume/resolve/reconcile; atomic decide chain | `lifecycle.go` (DoRetry/DoResolve/DoResume/ResumeEffect/DoReconcile), `pgstore/atomic.go` + `minirun/atomic.go` (K6→K5 tx binding) | Revocation tests, reconcile matrix (bare-notfound/approval-alone/finality/attestation/drift/window/revoked), pause order-A, stale-gen order-B, rollback, success read-backs | Read all compositions + tx; ran T1 + T2 green incl. hook tests | CLOSED |
| H10 / RU-R5 | Resolve evidence persisted | `ResolvedEvidence` field + column, both stores | Round-trip pins both legs | Read both write/read paths; ran green | CLOSED |
| M1+M7 / RU-R2 | Versioned cursors + contract | Version/conditional Save/terminal rule/Validate/`CheckCursor` | Cursor suite both legs; interleaved-drivers test | Read both impls; ran green | CLOSED |
| M2 / RU-V1 | Concurrent first boot | Advisory-locked `Migrate` + boot contract | `TestMigrateConcurrentFirstBoot` (8-way, bare DB) both PG | Read lock handling; ran T2 green | CLOSED |
| M3 / RU-C3 | One behavior per divergence | TrimSpace-everywhere pg; deep-copy all Memory reads + cursor Save; non-nil-empty pg | Whitespace/alias/empty pins across 5 suites, both legs | Read all sites; ran green; own red-demo vs aliasing impl FAILS as required (§4) | CLOSED |
| M4 / RU-C4 | Evidence failure fails loudly everywhere | Joined errors tick/batch/effect + `TestNoSilentEvidence` sweep | `CheckEvidenceFailure` (9 drills incl. quarantine-dup) both legs | Read; ran green; **own probe: DoRetry + DoReconcile denials swallow dead-sink error; sweep omits `lifecycle.go`** | OPEN |
| M5 / RU-C2 | K4/K8 typed fields | Object/Correlation/Provenance/Digest, Actor/Digest, `EffectDigest` canonical recipe + 000006 | Round-trip + digest-shape pins both legs; DoEffect receipt completeness | Read fields + recipe; ran green | CLOSED |
| M6 / RU-V2 | Golden payload completeness | Full Plan (evidence/history/cursors/order/qkeys) | 6 per-axis drift tests | Read Snapshot; ran dryrun green | CLOSED |
| M8+M9 / RU-A4 | Segment matching, transitive scan, symlink resolve | `moduleAllowed`, `checkTransitive` (`-deps`), resolving `goFiles` + loop/depth/escape | Boundary, transitive-helper, symlink-hidden/loop/depth/escape fixtures | Read; ran green; own symlink + prefix repros now flagged | CLOSED |
| M10 / RU-A7 | Quarantine on caller bugs | `quarantineAbandoned` (UNKNOWN + Join) | Invalid-outcome tests both legs | Read; ran green; own BOGUS repro now quarantines | CLOSED |
| M11 / RU-A5 | Strict manifest + read classes + identity | `DecodeManifest` (trailing reject), `ReadManifestFile`, manifest/identity findings | Trailing/identity/read-error tests admit + CLI | Read; ran green; own trailing-garbage repro now rejected | CLOSED |
| M12 / RU-A5 | Review reflects admission; envelope parity | `reviewAdmission` (runs CheckEx, flags in-card), Admission fields on all envelopes | `TestM12ReviewFlagsAdmission`, `TestM12EnvelopeParity` | Read; ran green | CLOSED |
| M13 / RU-A6 | Default-deny + completeness | Pinned contract allow (spec/genbuild), `TestM13Completeness` enumerating `go list ./...` | Completeness + per-authority-package fixtures | Read rule + test; ran green | CLOSED |
| M14 / RU-A5 | Crash proof + grades | `crash.go` verifier, `testrun/crash.go` runner + evidence dir (0600/locked/fsync), CanonicalCrashCommand | Per-mode rejection matrix, dev-green/grade-refused/security-green CLI tests | Read verifier + runner + store; ran green | CLOSED |
| L1 / RU-V3 | Gate runs dryrun + race; `command` fix | T1 = `go test ./... -race`; both Taskfiles fixed | Executed the gate verbatim (§4); gate-output composition test absent (residual note) | CLOSED |
| L2 / RU-V3 | No typed-nil panic | `isNilPolicy` reflect guard wired in `Check` | Typed-nil pins (Check + DoEffect paths) | Read guard; ran green | CLOSED |
| L3 / RU-V3 | Honest rxIdent comment | Reworded (charset parity, stricter length) | Doc-only; read verified | CLOSED |
| L4 / RU-V3 | Downs clear versions | All six downs DELETE version rows | `TestDownThenMigrateConverges` in T2 | Read all six; ran T2 green | CLOSED |
| L5 / RU-V3 | Decide evidence + row assert | Non-empty evidence both Decides + bundle; `RowsAffected` asserts (attempt + effect rows) | Covered by decide-path suites | Read; ran green | CLOSED |
| L6+O8 / RU-V3 | Hygiene + mode.md sync | Brace dir removed; miniapp1 Taskfile parked w/ pointer; mode.md §§4–5 API spellings synced | Inspected tree + doc diff | CLOSED |
| RU-A8 (B3) | Opaque Bundle + sealed contexts + kernel package rule | `Bundle` (unexported stores), `HandlerCtx`/`AttemptCtx` + instrumented `AttemptHTTP` (narrower than plan's `*http.Client` — stricter, accepted), `Pool()` removed, `checkKernel`, const re-exports | Reflect surface test (exact method sets), round-trip, alias identity, no-reexport sweep, instrumented-client test, 4 seal fixtures | Read all; ran green | CLOSED |
| H2 coverage unit | §C items 1–8 | `checkCoverage`/`coverageBuildFiles`/`coverageFindings`, 4 fixtures | 8 coverage tests (probes, wide-flip, multiclass, pure, unverifiable, no-mod) | Ran green; own fresh probes confirm §C EXCEPT N1/N2 (§3) | OPEN (N1, N2) |

New findings in remediated code: N1 [HIGH] empty-globs coverage
bypass (§3); N2 [LOW] coverage/digest GOFLAGS provenance divergence
(§3); N3 [LOW] `HasGoFiles` false-on-error masks the no-manifest
tripwire (non-blocking residual — no executable consequence today,
spec-only path ships spec bytes only; must fix before any Go plane).

Non-blocking residual notes: (a) keyless auto-governance rests on
adapter discipline, not kernel machinery — the plan's "governed by
DoEffect under the capability contract" sentence overstates the
mechanism (no caps input on the adopt path; the acceptance test's
no-refire comes from its cooperative handler). The kernel provably
delivers single-decider + same-key injection + UNKNOWN mechanics;
first-redrive no-fire at keyless providers is the honest-adapter
rule (pre-existing boundary). Not a blocker: the plan's acceptance
test is implemented literally and green, and no bounded kernel
correction exists that preserves crash recovery. Real sealed
handlers CAN approximate the test's pattern via `EffectOutcome`
attempt counts. (b) RU-V3(a)'s gate-output composition test was not
written; the gate itself is correct and was executed verbatim.
(c) Memory/pg crash-divergence (non-transactional vs tx rollback)
is documented in-suite and tested per-leg — accepted design.

## 3. H2 coverage deep review

### Exact nested-file probe result

Fresh /tmp fixture (not the repo's): Class D, `files: ["*.go"]`,
nested `sub/flow.go` with `time.Now()` → exactly one finding,
`coverage/uncovered` on `sub/flow.go`. The original H2 probe 3 is
closed. Widening to `**/*.go` flips to the domain findings
(`determinism/import` + `determinism` on the nested file) with
coverage silent. Both directions independently reproduced.

### Determinism, transport, and kernel coverage results

Repo fixtures + tests executed green: narrow globs yield exactly
the coverage finding per domain (`fail-coverage-determinism`,
`-transport`, `-kernel`); `TestCoverageWideFlip` proves each
violation is live (widened globs surface the domain rule, coverage
silent); multiclass union passes clean. My independent wide-flip
repro agrees.

### N1 [HIGH]: empty globs bypass coverage and every glob-scoped check

`checkCoverage` (`admit/admit.go:1245-1247`) returns nil when the
workflow union has no globs — so a manifest with `files: []` (or
zero workflows) passes with applicable compiled files matched by
nothing. The same early return exists in `checkDeterminism`,
`checkTransport`, and `checkKernel`. Reproduced with fresh /tmp
fixtures: `files: []` + a compiled handler importing `net/http`
and calling `http.Post` → **0 findings, admitted**; `workflows:
[]` + same file → **0 findings, admitted**. This contradicts the
required behaviors prompt66 §C #4 ("every applicable file must be
matched"), #6 ("any applicable file matched by no workflow
produces `coverage/uncovered`"), and #8 ("a passing verdict
cannot bypass coverage"). Note the pure `coverageFindings` is
already correct — only the wrapper's early return is wrong.
Smallest fix: drop the `len(globs) == 0` early return (empty
globs then correctly yield uncovered findings for every
applicable file) + fixtures for `files: []` and `workflows: []`.
`checkGlobs` flagging empty `Files` lists is optional hardening
(coverage becomes the backstop either way).

### Canonical H1 closure comparison

Coverage enumerates via `listPackagesForCoverage` =
`listClosure`, the identical function `Digest` uses (same
`go list -deps -test -e -json ./...` query, same tags
threading, same `GOWORK=off`). One divergence:

### N2 [LOW]: GOFLAGS provenance differs (env-only vs effective)

`Digest` lists with probed-effective GOFLAGS (`go env` output,
env + go-env-file merged); `coverageBuildFiles`
(`admit/admit.go:1183`) passes raw `os.Getenv("GOFLAGS")`. If a
go-env file sets GOFLAGS (e.g. `-tags`), the two closures
disagree: files compiled under the bound config escape the
coverage set (bound-but-unscanned). Narrow trigger
(operator-controlled config), one-line alignment (thread the
probed config into coverage). Non-blocking alone; fix with N1.

### File-set/exclusion assessment

Coverage set = main-module compiled `.go` (GoFiles+CgoFiles),
minus tests, synthetic testmains, deps, nested modules, vendor,
GOROOT, outside-workspace files. Each exclusion is sound:
test-only inputs belong to the separate test closure;
dependencies are owned by the module/transitive gates;
dead/unimported and tag-excluded files cannot execute under the
bound config (a tag flip invalidates the digest, which binds
Tags); symlinked-inside sources are textually scanned by
`goFiles` under their link paths (toolchain never compiles
them via `./...`, consistently excluded); escaping symlinks
fail the whole admission loudly (verified: my replace-via-
symlink-outside probe errors closed). Uncompiled-but-present
files matched by no glob stay silent — correct, since only
compiled code can execute a glob-scoped violation, and the
non-glob-scoped rules (imports/modules/transitive) still scan
workspace-wide. No over- or under-inclusion found beyond N1/N2.

### Enumeration-failure behavior

`listPackagesForCoverage` failure → `coverage/unverifiable`
finding (never silent, never passing); unreadable module path
ditto. True no-`go.mod` workspace verified independently:
non-passing via fail-closed findings (coverage correctly
preempted by blocking module errors). `TestCoverageUnverifiable`
(seam-swapped) and `TestCoverageBuildFilesNoMod` executed green.

### Multiclass behavior

Union-across-workflows verified in code (`coverageFindings`
iterates the full glob union) and by executed test
(`pass-coverage-multiclass` clean, per-check class scoping
intact within matched files). Correct.

### Early-return and preemption analysis

Every `CheckEx` return audited: manifest/dir/scan/digest
failures return `(nil, err)` (all CLI verbs + deploy treat as
refusal — verified at each call site); rule findings accumulate
and any `len(out) > 0` verdict is non-passing (no warning or
non-blocking finding category exists anywhere in the codebase);
coverage runs iff rules are clean; crash proof runs iff
RequireCrash and still clean. The ONLY clean return is the
final one, reached only after `checkCoverage` executed. Review
renders rejected admission with exit OK by design (display,
not refusal — approval re-verifies; envelope carries the
rejected state). No alternate validation path, error branch,
or Check-vs-CheckEx choice bypasses coverage: bare `Check`
runs it identically (only crash proof is option-gated).

### Preemption judgment

Preemption (coverage only on otherwise-clean verdicts) is
ACCEPTED under the four invariants, each demonstrated: (1) all
findings block — no non-blocking category exists, all verbs
refuse; (2) enumeration failure yields a blocking finding;
(3) the sole passing return follows coverage execution —
EXCEPT N1's vacuous-pass shape, which is a completeness bug in
the coverage rule, not a preemption flaw (always-run coverage
with the same early return would pass identically); (4) passing
verdicts cover the canonical closure — EXCEPT N2's GOFLAGS
provenance gap. Always-run coverage is not required. N1 and N2
are the bounded corrections; with them, all four invariants
hold without redesign and without a §5 amendment.

## 4. Gate evidence

Freshly executed by this review (repo unmodified; disposable
`clr-pg16/18` containers on ports 5576/5577, removed after;
pre-existing `kernel-pg16/18` left untouched; /tmp probes
removed after):

- Kernel: `gofmt -l` clean; `go vet ./...` clean;
  `go test ./... -race -count=1` (the T1 gate verbatim) —
  ok (kerneltest, dryrun; pgstore SKIPped honestly, 24 skips).
- T2: full `./pgstore/` suite green on PG 16.16 AND PG 18.7,
  25 top-level PASS, zero skips/fails (includes pause-both-
  orders hook tests, 8-way concurrent migrate, down-then-
  migrate convergence, all conformance legs).
- Root: `gofmt`/`go vet` clean on admit/cmd/deploy/testrun/
  approve; `go test ./admit/` ok (no skips — incl. cgo/header
  cases, gcc present); `go test ./cmd/studio/ ./deploy/
  ./testrun/ ./approve/ ./spec/ ./geninput/ ./genbuild/` ok
  (only pre-existing unrelated skips: gateway/provision/serve).
- `MODULE-BOUNDARY-OK` gate: passes (re-verified via import
  grep — zero `miniapp-studio` imports in `kernel/`; `Pool()`
  export removed).
- Independent /tmp probes (all removed): M4 denial+dead-sink
  (DoRetry/DoReconcile swallow audit error — OPEN; three
  controls join it); RU-C3 red-demo (deliberately-aliasing
  sink FAILS `CheckAuditSink` — pin has teeth); H2 probe-3 +
  wide-flip (closed); empty-Files + zero-workflow bypass
  (N1 OPEN); true no-module (fail-closed); replace-via-
  symlink-outside (fail-closed via escape rejection);
  `HasGoFiles` loop-masking (N3 noted).

NOT RUN: full-root `./...` (unrelated suites); Neon/prod
(prohibited); interactive ceremony (approve-path assertions
rest on executed `h1ApproveExpect` refusal tests + the
`TestM14ApproveSecurityGreen` swapped-terminal ceremony test,
both green). No recorded transcript is cited as evidence
anywhere above — every PASS/FAIL claim is mine.

## 5. Remaining blockers

Two. Smallest bounded corrections (no new planning cycle):

1. **N1 [HIGH] — empty-globs coverage bypass.** Fix: delete the
   `len(globs) == 0 → nil` early return in `checkCoverage`
   (`admit/admit.go:1245-1247`); add fixtures for `files: []`
   and `workflows: []` asserting `coverage/uncovered` (non-
   passing). Optionally also flag empty `Files` in `checkGlobs`.
   Close-out: the two new fixtures + full admit suite green.
2. **M4 [MEDIUM] — DoRetry/DoReconcile denial evidence swallowed.**
   Fix: `return denyEffect(...)` in place of `_ = denyEffect(...)`
   (`kernel/minirun/lifecycle.go:61,195`); extend
   `TestNoSilentEvidence` to `lifecycle.go`; add two
   `CheckEvidenceFailure` subtests (denial + dead sink on both
   paths, both legs). Close-out: new subtests green memory +
   pg16 + pg18.
3. N2 [LOW] GOFLAGS alignment and N3 [LOW] `HasGoFiles` error
   propagation should ride with the above (one line each +
   tests) but are recorded non-blocking.

## 6. Clearance decision

Not cleared. The remediation is substantially sound — H1–H10
(except the M4 partial), M1–M3, M5–M14, L1–L6, RU-C3, RU-A8,
and the H2 glob/coverage mechanics all verify independently —
but N1 (empty-globs coverage bypass, violating prompt66 §C
#4/#6/#8) and the M4 partial (two denial paths swallowing
evidence errors, violating RU-C4's explicit rule) are proven,
in-scope violations that prevent clearance. Both are minimal
fixes; re-verification needs only the §5 close-outs, not
another full review. WU-RTD remains unauthorized.
