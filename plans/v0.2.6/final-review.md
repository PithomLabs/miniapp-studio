# v0.2.6 final combined independent adversarial review (record)

- **Reviewer:** independent general subagent, fresh context, read-only, no part in the implementation
- **Candidate reviewed:** `R` = `16bd59281b67f979dbacb2008ab0f5e8fc59db62`
- **Scope:** GG-25-1 and GG-25-2 together (module-graph admission, identity propagation, tenant isolation, authorization boundaries, release identity)
- **Verdict:** APPROVED WITH NON-BLOCKING FINDINGS (F1…F11)
- **Dispositions:** `plans/v0.2.6/release-report.md` §4

The review is recorded verbatim below.

---

# Final combined adversarial review — Miniapp Studio v0.2.6 @ `16bd592`

**Verdict: APPROVED WITH NON-BLOCKING FINDINGS**

Reviewed at `16bd59281b67f979dbacb2008ab0f5e8fc59db62` (branch `release/v0.2.6`) in `/home/chaschel/Documents/go/worktrees/studio-v0.2.6-impl`, with GG-25-1 and GG-25-2 considered together rather than as isolated diffs. I made no change to the repository. Scratch Go modules for go-command probes were created under `/tmp/opencode` (outside the repo); a disposable database was created in the already-running local PG18 container for the DB lane and dropped afterwards.

I found **no way to get an unauthenticated, replaced, local, ambiguous or checksum-less Studio root accepted**, and **no way for Miniapp code to override the runtime-supplied invocation identity or turn it into an authorization decision**. The findings are about consumer workflow accuracy, test discrimination, one principal-reconciliation asymmetry, and release-record completeness.

---

## 1. What I independently executed at this commit

| Command | Result | Label |
|---|---|---|
| `go test ./admit/ -count=1` | PASS (`ok ... 18.720s`) | unit |
| `go test ./admit/ -race -run 'TestReleaseRootFromModuleGraph\|TestReleaseRootAuthenticatedBeforeShippedLock\|TestReleaseMismatchedNestedModuleDenied\|TestMergeLocksTrustChain\|TestVerifySelfBinding\|TestProvenanceModesAreExclusive'` | 6/6 PASS | unit |
| `go -C sdk test ./... -count=1` + countcheck | `pass=33 skip=0 pkskip=0` clean | unit |
| `go -C runtime test -json ./... -count=1` + countcheck | `pass=119 skip=313 pkskip=5` clean | unit |
| `go test ./policy/... -count=1` | PASS | unit |
| `gofmt -l` on changed dirs; `go vet ./admit/` | clean | static |
| `go run ./cmd/frameworkgen -root . -check` | `framework:manifest OK (release-contract v0.2.6 matches canonical sources)` | static |
| `go run ./scripts/release/moduleslock -verify --release v0.2.6` | `moduleslock: lock is current` | static |
| Runtime DB lane on a disposable DB in the local PG18 container (`go test -json -p 1 ./... -race`) | 439 pass, 5 pkg-skip, **1 failure** `TestFreshDBDurableLifecycle` — environment-only: it tries to drop a pre-existing cluster-wide `studio_app` role that has dependent objects in the shared container. All GG-25-2 identity/RLS tests PASS. | integration (shared local PG18, not the canonical digest lane) |
| `go test ./execa/ -race -run '…identity tests…' -v` | 6/6 PASS (`TestQueryHandlerSeesTrustedIdentity`, `TestQueryIdentityMismatchDenied`, `TestQueryAuthorizationRevocationDenied`, `TestQueryRLSAppRoleTenantIsolation`, `TestQueryPrincipalMismatchDenied`, `TestCommandHandlerSeesTrustedIdentity`) | integration |
| `go test ./execb/ -race -run 'TestTxAtomicAndReplay\|TestBatch'` | 16/16 PASS | integration |

Observed but **not run by me** (concurrent release session in the same worktree, logs untracked):
- `plans/evidence/v0-2-6/framework-check-v6.log` at `16bd592`: complete, `# exit: 0`, root PG18 `325/0/3`, runtime PG18 `440/0/5`, kernel `212/54/7`, sdk `33`, runtime `119/313/5`, t1 `217/22/0`.
- `plans/evidence/v0-2-6/release-gates-hermetic-v2.log` at `16bd592`: 15/15 gates PASS, `# exit: 0`; DB lane explicitly NOT RUN there.

**Not run:** full `task framework:check` / `task release:gates:hermetic` by me; hosted Fly/Neon; broker KEK custody; real Sprite isolation/fork.

---

## 2. GG-25-1 trust chain (module-graph admission)

| Question | Enforcement | Result |
|---|---|---|
| Unauthenticated root accepted? | Operator anchor is read and validated first (`admit/admit.go:1596-1608`); graph `Version`+`Sum` must equal it (`admit/admit.go:1660-1662`); `Sum` must be non-empty (`:1657-1659`) | **No** |
| Replaced root? | `rootMod.Replace != nil` rejects in both closure and graph paths (`admit/admit.go:1654-1656`) | **No** |
| Local/workspace root? | Local `replace` → `Replace != nil`; workspace `use`/main module → `Main` entry with no version/sum → rejected by sum/version checks | **No** |
| Ambiguous root? | Duplicate graph entries rejected outright (`admit/admit.go:1640-1647`); multiple closure identities with differing dir/version/sum rejected (`:1612-1623`) | **No** |
| Checksum-less root? | Explicit `Sum == ""` rejection plus operator anchor itself must carry the root sum (`admit/admit.go:1604-1608`) | **No** |
| `modules.lock` read before root authentication? | Only `loadReleaseIdentity(rootMod.Dir, …)` at `admit/admit.go:1666-1668`, after the full switch; pinned by `TestReleaseRootAuthenticatedBeforeShippedLock` | **No** |
| Closure modules still fully checked? | `admit/admit.go:1672-1680` iterates every framework module in the package closure against the merged identity; `checkModules` scope unchanged | **Yes** |
| Does the fallback trust the app graph over the anchor? | `rootWant` comes only from `indexOperatorLock`; the graph must match it; `mergeLocks` (`admit/moduleslock.go:106-143`) refuses operator entries that contradict the shipped lock | **No** |

I also verified the earlier Oz concern is now correctly scoped: `miniapp/` in the Oz checkout is a **separate Go module**, its `go list -m all` contains the Studio root v0.2.5, and its `go list -deps ./...` does not. Its `tool github.com/PithomLabs/miniapp-studio/cmd/studio` directive is what keeps the root required and its zip checksum recorded. The proposal's motivating evidence therefore holds for the admitted module.

**Empirical consumer probe (integration, go1.27.3):** in a scratch module requiring the root but importing only sdk/kernel:
- plain `go mod download` records only the root `/go.mod` checksum; `go list -m` then reports the root **without `Sum` and without `Dir`** (even when the zip is already in the module cache), so admission rejects at `admit/admit.go:1657`;
- `go mod download all` (or `go mod download github.com/PithomLabs/miniapp-studio@vX`) records the zip checksum and then `Sum`/`Dir` appear;
- `go mod tidy` **removes** the unimported root requirement entirely.

---

## 3. GG-25-2 identity propagation

| Property | Where | Result |
|---|---|---|
| All four contexts carry identity | Reader `runtime/execa/execa.go:240`; Writer `:378` and `runtime/execb/taskverbs.go:391`; Task `runtime/execb/execb.go:476`; Item `runtime/execb/batch.go:469` | **Yes** |
| Runtime is sole supplier | Only runtime constructs the four contexts with non-empty identity; SDK constructors are preserved for tests | **Yes** |
| No application override | No setter; sealed interfaces (`privateReader/Writer/Task/Item`); `Identity()` returns a copy (`sdk/db.go:95,148`, `sdk/task.go:42,101`); `BindExecution`/`BindDelivery` don't touch identity | **Yes** |
| Absence distinguishable | Zero identity + `Present()`; `NewReader`/`NewWriter` produce absence (`sdk/db.go:71-73,114-117,165-168`); Task/Item constructors already refuse empty parts (`sdk/task.go:62,121`) | **Yes** (Task/Item absence not tested — see F5) |
| Principal/tenant contradiction denies | `runtime/internal/tenantctx/tenantctx.go:54-67`; Class A entry at `runtime/execa/execa.go:219,278`; matrix + principal-mismatch tests | **Yes for Class A**; asymmetric elsewhere (F4) |
| No identity used for authorization | No consumer of `Identity()`/`TenantOf`/`PrincipalOf` in runtime, t1, kernel, grants or broker (grep); `pgutil.TenantOf` is an unrelated tx-GUC helper | **Yes** |

`InvocationIdentity` is a read-only projection of `t1/identity`; it is not a second identity store and grants no authority.

---

## 4. Tenant isolation and authorization boundaries

- The app-role RLS test passed on real PG18: restricted role (`NOSUPERUSER NOBYPASSRLS`) sees only its tenant's rows (1 visible vs 2 for the other tenant), and a cross-tenant INSERT fails with SQLSTATE `42501` (`runtime/execa/identity_test.go:109-189`).
- `grants/`, `broker/`, `kernel/` and `t1/` are untouched by this release; `authz.Check` still uses the explicit principal and `setupTx` the explicit tenant. The new identity surface is not consulted anywhere in that chain.
- Neither GG introduces a second identity or authorization mechanism.

## 5. Cross-GG interactions

No weakening found. The graph fallback changes only how the root is resolved; the closure is still bound to the merged lock, which now contains the v0.2.6 SDK sum (`modules.lock:23-27`). Mixing a v0.2.6 root with a v0.2.5 SDK (or the reverse) fails the merged-identity comparison, so the new SDK surface cannot be used against an older authenticated root. The identity change does not feed admission (SDK is not a manifest digest input; `modules.lock` was regenerated and verifies at this commit).

## 6. Release identity

- `modules.lock` is v0.2.6 for all five modules and **verifies current** against the tree at this commit; the root entry carries no self-checksum, as designed.
- `framework-contract/v0.2.6.json` validates and matches canonical sources. It is structurally identical to v0.2.5 except `release`, `source_commit` and `digest`.
- `source_commit` is `fc4c326`, not this release commit. That is generation provenance (check mode ignores it deliberately), and OV-26-05 (`plans/v0.2.6/todo.md:17-19`) requires the release record to carry a regenerated manifest with `source_commit: R`; the digest will change when that happens (F8).
- README/AGENTS pointers are consistent (contract v0.2.6, release notes v0.2.6, tracker `plans/v0.2.6/todo.md`, evidence `plans/evidence/v0-2-6/`).
- **No v0.2.5 tag mutation:** `v0.2.5`, `kernel/v0.2.5`, `runtime/v0.2.5`, `sdk/v0.2.5`, `t1/v0.2.5` all still resolve to `517bd26`; the v0.2.5 contract and release notes are untouched.

---

## 7. Findings

### F1 — The documented download step does not make the compliant root admissible
- **Severity:** non-blocking (documentation/operational; fix before the release record)
- **File:line:** `docs/release-v0.2.6.md:24-25`; `plans/v0.2.6/gg-release-admission-module-graph.md:31-33`; rejection point `admit/admit.go:1657-1659`
- **Scenario:** A compliant Miniapp requires the Studio root but imports only sdk/kernel. Following the release note, the consumer runs `go mod download` (no arguments). go1.27.3 records only the root `/go.mod` checksum; `go list -m -json all` then reports the root with `Version` but no `Sum` and no `Dir`, so admission fails with “the Studio root module has no verified checksum”. I reproduced this in a scratch module; `go mod download all` or an explicit `go mod download github.com/PithomLabs/miniapp-studio@vX` makes `Sum`/`Dir` appear.
- **Evidence:** integration (real go command, scratch module).
- **Impact:** The GG works for Oz (its `tool` directive already records the root zip sum), but a generic consumer following the release notes is still refused. Fail-closed, so no security regression.
- **Correction:** Document the actual requirement (the root zip `h1:` checksum must be in `go.sum`) and the working commands, or recommend the `tool`/tools-file pattern. Correct the causal claim “no Sum/Dir until its zip is cached” — the zip being cached is not sufficient.

### F2 — `go mod tidy` deletes the unimported root requirement
- **Severity:** non-blocking
- **File:line:** `plans/v0.2.6/gg-release-admission-module-graph.md:26-33`; `docs/release-v0.2.6.md:15-25`
- **Scenario:** The compliant shape (“root required, never imported”) is unstable: `go mod tidy` removes the root require unless something keeps it (Oz keeps it through its `tool` directive). After a tidy, release admission fails “the Studio root module is absent from the module graph”.
- **Evidence:** integration (scratch module tidy removed the requirement; Oz’s `miniapp/go.mod` keeps it via `tool`).
- **Impact:** Consumer workflow fragility; fail-closed.
- **Correction:** Document the deliberate retention mechanism in the proposal/release notes.

### F3 — The real module-graph command path is never exercised by tests
- **Severity:** non-blocking
- **File:line:** `admit/admit.go:1541-1570`; `admit/moduleslock_test.go:289-297,326`
- **Scenario:** Every test replaces `listModuleGraph`; `loadModuleGraph` itself (flag order, `cmd.Dir`, JSON stream decoding, stderr handling) has no test. A defect there would pass the suite and only show up in a real consumer.
- **Evidence:** code-verified / unit (test inspection).
- **Impact:** The GG’s acceptance is pinned only by an injected graph; the prior review already asked for a hermetic integration test.
- **Correction:** Add a network-free test that runs the real command against a temporary module with a pre-populated cache/file proxy.

### F4 — Principal reconciliation is asymmetric across runtime entry points
- **Severity:** non-blocking
- **File:line:** `runtime/execa/execa.go:219,278` (reconciles and denies) vs `runtime/execb/execb.go:464-467`, `runtime/execa/start.go:347-351,549-552`, `runtime/execb/flow.go:640-643,1213` (tenant-only verify then principal overwrite); release note claim `docs/release-v0.2.6.md:34-36`
- **Scenario:** An ambient principal that contradicts the trusted pair is denied on Class A Query/Command, but silently overwritten on the Task/worker and Start paths. In-tree this is benign today because the worker installs the same `(tenant, initiatedBy)` pair first (`runtime/execb/execb.go:637`), but the release-note statement is unqualified and a future caller passing a different principal would not be denied.
- **Evidence:** code-verified.
- **Impact:** Attribution consistency/defense-in-depth only; identity is not authorization.
- **Correction:** Use `VerifyInstallIdentity` wherever a principal is known, or scope the release-note claim to Class A.

### F5 — Absence/partial-identity tests cover only Reader and Writer
- **Severity:** non-blocking
- **File:line:** `sdk/identity_ctx_test.go:35-56`
- **Scenario:** Task/Item absence is not asserted (their constructors panic on empty parts, so absence cannot occur in practice, but the property is unpinned), and the partial-identity test table covers only Reader/Writer.
- **Evidence:** unit.
- **Impact:** A regression in the Task/Item accessors’ empty handling would not be caught.
- **Correction:** Extend the tables to all four contexts.

### F6 — Two graph branches are not independently discriminated
- **Severity:** non-blocking
- **File:line:** `admit/admit.go:1657-1664`; `admit/moduleslock_test.go:309-334`
- **Scenario:** Removing the `Sum == ""` branch is still caught downstream by the anchor comparison; removing the `Dir == ""` branch is still caught by `loadReleaseIdentity("")`. The explicit messages/properties are not pinned by the tests.
- **Evidence:** unit (mutation reasoning).
- **Impact:** Tests would not notice removal of those explicit guards.
- **Correction:** Assert the specific finding messages, or restructure the negatives.

### F7 — Vendored/offline consumers are refused and undocumented
- **Severity:** non-blocking
- **File:line:** `admit/admit.go:1550-1559`
- **Scenario:** In vendor mode `go list -m all` cannot produce a complete graph (or entries lack sums), so a vendored Miniapp that imports only sdk/kernel is rejected. Not reproduced with a vendor fixture; fail-closed.
- **Evidence:** code-verified.
- **Impact:** False rejection for a supported snapshot model.
- **Correction:** Document the limitation or add a vendor-aware authentication path.

### F8 — Manifest `source_commit` is stale at R (expected to be refreshed in E)
- **Severity:** non-blocking (release-record item)
- **File:line:** `framework-contract/v0.2.6.json:5`
- **Scenario:** The field names `fc4c326`, not this release commit. Per OV-26-05 the release record E must carry a regenerated manifest with `source_commit: R`; its digest (`:164`) changes and must be recorded.
- **Evidence:** code-verified.
- **Impact:** At R the release contract does not name the release commit; `-check` deliberately tolerates this. If E does not regenerate, OV-26-05 is violated.
- **Correction:** Regenerate deliberately in E and record the final digest.

### F9 — Release notes point at a file that does not exist yet
- **Severity:** non-blocking
- **File:line:** `docs/release-v0.2.6.md:105`
- **Scenario:** `plans/v0.2.6/release-report.md` is absent at R.
- **Evidence:** code-verified.
- **Impact:** Dangling consumer-facing pointer until E.
- **Correction:** Add the release report in E (or drop the pointer).

### F10 — Gate evidence at R is not committed
- **Severity:** non-blocking
- **File:line:** untracked `plans/evidence/v0-2-6/framework-check-v6.log`, `plans/evidence/v0-2-6/release-gates-hermetic-v2.log`, `plans/evidence/v0-2-6/hermetic-v026/`
- **Scenario:** Both full-gate logs at R now exist and end `# exit: 0` (I read them after completion), but they are untracked and therefore not evidence of the release commit. The tracked hermetic record (`release-gates-hermetic-v1.log`) is from `9f1cea`, not R.
- **Evidence:** code-verified (git status + log tails).
- **Impact:** A tag-time reader of R cannot verify the gates from the repository.
- **Correction:** Commit them to E.

### F11 — Worktree carries unrelated modifications
- **Severity:** non-blocking (note)
- **File:line:** `plans/evidence/test-overhaul/localgate-latest.txt` (modified), untracked `plans/v0.2.6/publication-handoff.md` and test-overhaul run dirs
- **Scenario:** The worktree is not pristine; the gate headers’ `tree: clean (no tracked modifications: 1)` is self-contradictory.
- **Evidence:** code-verified.
- **Impact:** None on the reviewed commit (the modified file is evidence data, not source), but “clean tree” claims in logs should not be read literally.
- **Correction:** Reconcile or exclude before recording final evidence.

---

## 8. Test discrimination summary

**Would fail if the property were broken (good):** removing the graph fallback; removing the `Replace` rejection; removing the anchor version/sum comparison; removing duplicate-root rejection (the second entry would be accepted); ignoring the graph error (message assertion); missing Reader/Writer/Task/Item identity (SDK and DB tests); principal mismatch on Query; authorization revocation; cross-tenant RLS read/write.

**Not independently caught:** the `Dir == ""` and `Sum == ""` branches (downstream checks still reject); the real `loadModuleGraph` command; Task/Item absence; Command principal mismatch (only Query is pinned).

**Still missing (required cases):** a real `go list -m` integration test for a compliant module; a vendor-mode fixture; principal-contradiction coverage on the Task/Start paths.

## 9. Evidence honesty

- Everything I list in §1 as executed is a run I performed at this commit; everything else is labelled observed or NOT RUN.
- **NOT RUN / unavailable:** hosted Fly/Neon acceptance, broker KEK custody, real Sprite isolation/fork. The release notes state this honestly (`docs/release-v0.2.6.md:81-99`), and the manifest’s deferred list says hosted Neon/Fly acceptance is NOT RUN unless separately evidenced.
- The DB lane I ran is a local shared PG18 container, not the canonical digest-pinned lane; the one failure is a test-environment assumption about a pre-existing cluster role, not a code defect. The canonical `440/0/5` is evidenced in `framework-check-v6.log` and was independently corroborated by 439 passing tests plus the six identity/RLS tests in my run.
- `release:gates:db` as an umbrella was not run; its component DB lanes did run inside `framework-check-v6.log`.

## 10. Residuals (not findings)

- **Module-cache integrity:** `Sum` is the recorded checksum; extracted directory content is trusted after extraction. Same assumption as the package closure and the operator lock file.
- **Environment inheritance:** `loadModuleGraph` uses `os.Environ()` without `-mod=readonly`; `GOFLAGS`/`GOWORK` apply (pre-existing pattern, worth a cleanup).
- **Defense-in-depth:** the closure duplicate check compares dir/version/sum but not `Replace`/`Main`; the final closure loop still rejects replaced framework packages, so no bypass was constructed.
- **`sdk.Run`** does not expose identity; the owner’s binding scope was Reader/Writer/Task/Item.

**Bottom line:** both Growth Gates are sound at this commit: the release root cannot be spoofed through the module graph, `modules.lock` is only read from an authenticated directory, identity is a read-only runtime projection on all four contexts, and tenant/authorization boundaries remain independently enforced. Approve the code; correct the consumer download guidance and close the release-record items (manifest regeneration with `source_commit: R`, release report, committed gate logs) in E before tagging.
