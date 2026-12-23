# GG-25-1 independent adversarial review (record)

- **Reviewer:** independent general subagent, fresh context, read-only, no part in the implementation
- **Reviewed commit:** `a17146e` (plus the review-fix commit in this worktree)
- **Verdict:** APPROVED WITH NON-BLOCKING FINDINGS
- **Follow-up fixes:** `c67112b` (duplicate-root rejection, missing test branches,
  proposal evidence scoping, download prerequisite)

The review is recorded verbatim below.

---

# GG-25-1 independent adversarial review

**Target:** `a17146e` (branch `release/v0.2.6`, based on published `v0.2.5`) in `/home/chaschel/Documents/go/worktrees/studio-v0.2.6-impl`
**Reviewed:** `admit/admit.go` (`provenanceFor`, `loadModuleGraph`, `listModuleGraph`), `admit/moduleslock.go` (`mergeLocks`, `loadReleaseIdentity`, `verifySelfBinding`), `admit/moduleslock_test.go::TestReleaseRootFromModuleGraph`, `plans/v0.2.6/gg-release-admission-module-graph.md`.
**Constraint respected:** read-only. No repository file was created or modified (the pre-existing `plans/evidence/test-overhaul/...` changes in `git status` are not mine). I ran `go test ./admit/` (allowed), focused `-race` tests, `gofmt -l admit/`, `go vet ./admit/`, and read-only `go list` queries.

---

## Verdict

**APPROVED WITH NON-BLOCKING FINDINGS**

I found **no way to get an unauthenticated or replaced Studio root accepted**, no trust of the application graph over the operator anchor, and no weakening of the existing lock checks. The findings below are about real-world effectiveness, evidence accuracy and test coverage, not about a security bypass.

---

## Trust-chain assessment (owner binding requirements)

| # | Requirement | Enforcement | Result |
|---|---|---|---|
| 1 | Root identity from the exact authenticated, downloaded module version | `admit/admit.go:1648-1663` requires `Replace == nil`, non-empty `Sum`, version+sum equal to the operator anchor, non-empty `Dir`; `modules.lock` is read only afterwards (`admit.go:1664-1669`) | **Met**, with the caveat in finding F1 (the entry is only populated when the module is actually downloaded and summed) |
| 2 | Non-empty verified checksum | `admit.go:1655-1657`; the operator anchor itself must carry a root sum (`admit.go:1604-1608`) | **Met** |
| 3 | No replacement or local override | `admit.go:1652-1654`; workspace `use` redirects surface as `Main` entries with empty version/sum and are rejected by the version/sum checks | **Met** |
| 4 | `modules.lock` read only from the validated module directory | `loadReleaseIdentity(rootMod.Dir, …)` after the validation switch (`admit.go:1666`); `moduleslock.go:147-160` | **Met** |
| 5 | Existing release-lock checks never weakened | `admit/moduleslock.go` is untouched by `a17146e`; existing tests only received the new `srcDir` argument (no assertion changed) | **Met** |

Positive adversarial checks:

- **Operator anchor wins, not the graph.** `rootWant` comes from `indexOperatorLock` and is compared before any lock file is read. `validateLockShape` (`moduleslock.go:66-92`) requires a version on every operator entry, so an operator root with an empty version cannot silently match.
- **Closure modules are still all checked.** `admit.go:1670-1679` iterates every framework-owned package in the package closure and requires `frameworkOwnedRelease` (exact version+sum, no replacement). The graph lookup only supplies the root anchor; it never exempts a closure module.
- **`checkModules` scope is not widened.** `loadDepClosure` is unchanged; `listModuleGraph` output stays local to `provenanceFor`. `checkModules` still sees only `go list -deps` packages.
- **Composition exemptions are not widened.** `frameworkComposition` still requires `frameworkOwned(p, prov)` with the merged release identity; a graph-only root grant cannot authorize an attacker module.

---

## Findings

### F1 — The graph fallback still refuses a clean compliant Miniapp: root `Sum`/`Dir` are only populated after the root zip is downloaded and recorded

- **Severity:** Medium (functional effectiveness; fail-closed, no security regression)
- **File:line:** `admit/admit.go:1630-1647` (fallback), `admit/admit.go:1655-1657` (`Sum == ""`), `admit/admit.go:1661-1662` (`Dir == ""`)
- **Scenario:** A Miniapp imports only `sdk`/`kernel`. The root module is a requirement but no root package is ever compiled. `go mod tidy` keeps only the root's `/go.mod` checksum, not the module zip checksum, and the zip is never extracted into the module cache. `go list -m -json all` then emits the root with `Version` but **no `Sum` and no `Dir`**, so admission fails with "no verified checksum" (or "directory unresolved" if only the sum exists). The exact shape the card targets is still refused in a clean environment.
- **Evidence:** code-verified.
  - Go 1.27.3 `cmd/go/internal/modload/build.go`, `moduleInfo`/`completeFromModCache`: `Dir` and `Sum` are set only when `checksumOk("")` holds and `modfetch.DownloadDir` succeeds; `checksumOk` requires a recorded zip sum when `mustHaveSums` is true (`cmd/go/internal/modload/import.go:830` — true in readonly mode outside workspaces).
  - Observed in this repository: `go list -m -json github.com/aws/aws-sdk-go-v2` (a graph requirement providing no imported package) returns only `Path`, `Version`, `Time`, `Indirect` — no `Sum`, no `Dir`.
  - The reference Oz checkout only has root `Sum`/`Dir` because it actually compiles root packages (see F2).
- **Impact:** GG-25-1 may not unblock release admission for a strictly compliant consumer unless its workflow pre-downloads the pinned root (e.g., `go mod download github.com/PithomLabs/miniapp-studio@vX` or `go mod download all`). The unit test cannot catch this because it injects `Sum`/`Dir`. It fails closed (no false acceptance), so the security posture is unchanged.
- **Correction:** Make the download explicit in the consumer/release workflow and document it in `AGENTS_FRAMEWORK` §11.5 (or provide a Taskfile target that downloads the pinned family before admission). Add a network-free integration test that builds a real temporary Miniapp module (file proxy or pre-populated cache) and runs the real `go list -m` path.

### F2 — The proposal's motivating evidence about Oz is not reproducible in the referenced checkout

- **Severity:** Medium (evidence/documentation integrity)
- **File:line:** `plans/v0.2.6/gg-release-admission-module-graph.md:26-28`
- **Scenario:** The proposal states Oz "imports `sdk` and `kernel` only" and that `go list -deps ./...` does not contain the Studio root. In `/home/chaschel/Documents/go/worktrees/oz-v025-day0` (HEAD `f3f4582`) the package closure contains root-owned packages: `dbenv`, `grants`, `migratedb`, `pgutil`, `receipts`, `secrets`, `secretspan`, all attributed to `github.com/PithomLabs/miniapp-studio@v0.2.5`. `cmd/ozd` imports `dbenv`, `internal/db` imports `pgutil`, `internal/access` imports `grants`. Those imports date back to the initial `3699647` ("Oz v0.1.0") commit, so they predate the proposal. In fact Oz also has no `admit:allow` justifications for those non-contract Studio imports.
- **Evidence:** integration (read-only `go list -deps` against the real checkout).
- **Impact:** The fallback is not exercised by the cited consumer; the claim that the fix unblocks Oz R1 is unproven, and the "compliant Miniapp" shape is only synthetic. Reviewers may over-trust an evidence claim that does not hold.
- **Correction:** Re-measure and correct the proposal (or cite a genuinely compliant consumer), record Oz's actual admission findings, and add a test built from a real compliant module layout rather than only an injected graph.

### F3 — The new test does not pin the ambiguity branch, the empty-`Dir` branch, or the graph-error branch

- **Severity:** Low
- **File:line:** `admit/moduleslock_test.go:271-325`; untested branches at `admit/admit.go:1640` (ambiguity), `admit/admit.go:1661-1662` (empty `Dir`), `admit/admit.go:1631-1635` (graph error)
- **Scenario:** Mutation reasoning against the test:
  - removing the fallback → positive case fails → **caught**;
  - removing the `Replace` check → "replaced" accepted → **caught**;
  - removing the version/sum anchor comparison → "wrong version"/"wrong sum" accepted → **caught**;
  - removing the ambiguity comparison → **not caught** (no two-entry case);
  - removing the `Dir == ""` check → **not caught** (the `loadReleaseIdentity("")` error still rejects downstream);
  - ignoring the `listModuleGraph` error → **not caught** ("graph error" still rejects via nil root).
- **Evidence:** unit (test inspection + focused run).
- **Impact:** A regression in ambiguity handling (an owner-relevant "exactly one identity" property) or in the explicit error branch would pass the suite.
- **Correction:** Add cases with two root entries that differ in version/sum/dir (expect rejection), one matching entry with `Dir: ""`, and assert the "module graph unreadable" finding for an injected error.

### F4 — Duplicate-root ambiguity comparison ignores `Replace`/`Main`, and the last entry wins

- **Severity:** Low (speculative reachability)
- **File:line:** `admit/admit.go:1640`
- **Scenario:** Two graph entries with the same `Path`, `Dir`, `Version` and `Sum` but differing `Replace` (or `Main`) are treated as one identity; the loop overwrites `rootMod` with the last entry. If the last entry is unreplaced, a replaced entry is silently discarded. `go list -m all` emits one entry per module path in practice, so I could not construct a reachable path; the `Main` case is separately rejected because main modules carry no version/sum.
- **Evidence:** code-verified (reasoning; not reproduced).
- **Impact:** Defense-in-depth only; no demonstrated bypass.
- **Correction:** Reject any duplicate `frameworkModule` path outright (the go command guarantees uniqueness, so a duplicate is an abnormal graph), or compare the full struct.

### F5 — Vendored/offline consumers will likely fail the graph query

- **Severity:** Low (compatibility; fail-closed)
- **File:line:** `admit/admit.go:1550-1559`
- **Scenario:** In vendor mode the module graph is incomplete and modules are not in the download cache, so `go list -m -json all` either errors or yields entries without `Sum`/`Dir`; a legitimate vendored Miniapp (`vendor/` is an explicitly supported snapshot model in this repo's `walkFiltered` docs) is rejected. Similarly, an offline cache missing graph `go.mod` files makes the command fail where the package closure succeeded.
- **Evidence:** code-verified (Go 1.27.3 `modload/list.go` vendor handling + `modload/build.go`; not reproduced with a vendor fixture).
- **Impact:** False rejection for a supported deployment shape; never false acceptance.
- **Correction:** Document the limitation in the proposal/consumer docs, and consider a vendor-aware path that authenticates from `go.sum` + the module cache rather than an incomplete graph.

---

## Non-blocking notes / residuals

- **`Sum` is a recorded checksum, not a re-hash at read time.** `go list -m` reports go.sum/cache ziphash; the extracted module directory content is trusted after extraction. A writer to `GOMODCACHE` could tamper with the directory that supplies `modules.lock` while the recorded sum still matches. This is the standard Go module-cache integrity assumption (same class as tampering with the operator lock file), not introduced by this change.
- **Environment inheritance.** `loadModuleGraph` uses `os.Environ()` and no `-mod=readonly` (same pattern as `loadDepClosure`), so `GOFLAGS`/`GOWORK` apply and `-mod=mod` could rewrite the consumer's `go.mod`/`go.sum` during admission. Pre-existing behavior; worth a `-mod=readonly` cleanup.
- **Test-only modules in the graph are harmless here.** `go list -m all` includes test-only members, but the result is only searched for the root anchor; `checkModules` still uses the package closure.
- **Fail-closed ordering is correct.** Replacement, empty sum, version/sum mismatch and empty dir are all rejected before `loadReleaseIdentity` reads any shipped lock.

---

## Verification evidence (this review)

| Command | Result |
|---|---|
| `go test ./admit/` | PASS (`ok ... 17.797s`) |
| `go test ./admit/ -run 'TestReleaseRootFromModuleGraph\|TestReleaseRootAuthenticatedBeforeShippedLock\|TestReleaseMismatchedNestedModuleDenied\|TestMergeLocksTrustChain\|TestVerifySelfBinding' -count=1 -race -v` | PASS (5/5) |
| `gofmt -l admit/`, `go vet ./admit/` | clean |
| `GOPROXY=off go list -deps ./...` in the Oz checkout | root-owned packages present in the closure |
| `go list -m -json github.com/aws/aws-sdk-go-v2` in this repo | no `Sum`, no `Dir` for a required-but-unimported module |

**Bottom line:** the authentication logic does what the owner requirements demand, and I could not break it. The card's acceptance claim is the weak part: the cited consumer doesn't exercise the new path, and a clean compliant consumer may still be rejected because the root zip is neither downloaded nor summed (F1). Resolve F1 operationally and add the missing negative tests before declaring release admission unblocked.
