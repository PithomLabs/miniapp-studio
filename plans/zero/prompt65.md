Revise `plans/prompt64-remediation-plan-v2.md` into:

`plans/prompt64-remediation-plan-v3.md`

This is a PLAN-ONLY assignment. Do not implement code, modify framework files, alter migrations, or change existing work.

Preserve v1 and v2 byte-identical.

### Required corrections

**1. H1 complete build and test closure**

Expand RU-A1's digest specification to include every relevant Go compiler input for the selected target, including Go, CGo, C/C++, headers, assembly, SWIG, object files, embed assets, and other applicable Go list file categories.

Bind the effective build configuration:
- GOOS and GOARCH
- CGO_ENABLED
- GOAMD64/GOARM and applicable architecture feature settings
- build tags and GOFLAGS
- Go toolchain identity
- CGo compiler/toolchain identity and effective flags when CGo is enabled

Define how deployment reproduces or verifies the same configuration.

Define a separate test-source closure digest covering TestGoFiles and XTestGoFiles, including the exact test invocation and configuration. A change to test sources must invalidate the corresponding crash-test evidence.

Do not claim a complete build closure while omitting any input capable of changing the resulting executable.

**2. H5/H6 safe recovery for keyless providers**

Preserve fenced leases, generation checks, renewal, and cooperative stand-down.

Resolve the race between a successful Fence.Check and the subsequent external provider call.

For providers that reliably support idempotency keys, require stable operation keys across retries and adoption, with an explicit provider capability contract.

For irreversible operations whose providers lack reliable idempotency or fencing support, an expired lease must not automatically authorize re-execution while the prior request may have succeeded. The operation must enter or remain UNKNOWN and require reconciliation or explicit owner intervention before another effect attempt.

Define lease time using one authoritative clock, preferably database time. Worker-local clock skew must not cause premature adoption.

Acceptance tests must cover:
- Pause before Fence.Check, adopt, then resume the old worker.
- Pause after Fence.Check but before the provider request, adopt, then resume.
- Provider with reliable idempotency-key support.
- Provider without idempotency support, proving no automatic duplicate execution.
- Lease-renewal failure and database unavailability.
- Clock-skew simulations.

**3. B3 opaque Miniapp-facing API**

Specify the exact public API returned by `minirun.OpenStores`.

The returned object must not expose raw JournalStore, ReceiptStore, AuditSink, unrestricted pool/transaction access, or direct mutation capabilities that bypass authorized compositions.

Keep implementation stores and mutation primitives private to Kernel composition code.

Expose only the public capabilities Miniapps actually need, using authorized `DoEffect`, retry, resume, resolution, and relevant read interfaces.

Add compile-time and admission regression fixtures proving Miniapp code cannot:
- Directly invoke raw journal Retry or Resolve.
- Mutate receipts without the authorized lifecycle.
- Obtain unrestricted PostgreSQL access.
- Bypass authorization through an alternate exported package path.

**4. B4 temporary Class-D randomness rule**

Remove the `persisted:` comment escape from the temporary rule.

Until the Phase 4 generation-outside-replay boundary is implemented and independently verified, `crypto/rand` calls in Class-D workflow bodies must fail admission.

A future exception must require an enforceable framework boundary and evidence that the generated value is persisted and reused during replay. A comment or self-declared justification is not proof.

**5. RU-A5 crash-test provenance**

Define how `testrun.Report` is generated, verified, and bound to:
- Exact build-source closure digest.
- Exact test-source closure digest.
- Toolchain and effective build/test configuration.
- Exact test command and workflow/class.
- Passing result and execution time.

Only trusted Studio-runner-produced or independently verified reports may satisfy the crash-test gate. A workspace-provided JSON status file must not be sufficient.

Stale, missing, forged, incomplete, or mismatched reports must fail admission.

### Final consistency audit

Verify:
- All H1–H10, M1–M14, L1–L6, and relevant observations remain accounted for.
- Work-unit dependencies are acyclic and consistent.
- No same-file concurrent editing is implied.
- The one canonical pgstore adapter and migration lineage remain intact.
- The eight Kernel primitives remain frozen.
- No new primitive, workflow engine, DBOS, or business application implementation is introduced.
- WU-RTD remains unauthorized until all independent-review clearance criteria are met.

Deliver v3 and a concise amendment report. Stop. No implementation authority is granted.