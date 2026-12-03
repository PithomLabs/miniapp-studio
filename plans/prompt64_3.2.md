**Not approved yet. Four structural blockers remain.** V3.1 is considerably better, and the remediation scope is now well defined, but I cannot certify that its proposed fixes will close the relevant security and recovery failures.

NOT APPROVED — FINAL DESIGN CORRECTIONS

### **1. K6 lease fencing is not atomically bound to K5 fencing**

RU-R1 proposes checking the K6 generation immediately before K5 `Decide`, then relying on K5 attempt-number fencing for the remaining race.

Those are separate checks. A worker can verify its K6 generation, lose ownership through adoption, and still execute its K5 decision before a new K5 attempt advances the attempt number.

RU-R4's transaction bundle currently covers journal, receipts, and audit, but does not explicitly include the K6 generation check.&#x20;

prompt64-remediation-plan-v3.1.md

prompt64-remediation-plan-v3.1.md



**Required:** Bind the K6 generation to the K5 attempt/decision token, or atomically verify the generation and perform the K5 decision in the same database transaction. Add a race test that pauses the old worker exactly between generation verification and decision.

### **2. Provider execution can still bypass the instrumented client**

The plan prohibits selected `net/http` constructors and selectors, but explicitly defers the provider-SDK constructor denylist. SDKs and alternative network libraries can still perform external effects without using the instrumented attempt-context client.&#x20;

prompt64-remediation-plan-v3.1.md

prompt64-remediation-plan-v3.1.md



**Required:** Make the provider transport boundary enforceable. Approved SDKs must demonstrably use the instrumented transport; unsupported SDKs and direct outbound network paths must fail admission. Include negative fixtures for SDK construction without transport injection and alternative HTTP clients.

A checklist or documented requirement is not an enforcement boundary.

### **3. Keyless-provider quiescence does not yet establish definitive absence**

RU-R1 requires fence advancement, grant expiry, and provider absence evidence after expiry. That is the right direction, but a provider query returning "not found" does not necessarily prove that an earlier request is not still in flight or will not be accepted later.

The plan acknowledges the fundamental TOCTOU race, but does not specify the provider-side finality guarantee that makes reconciliation safe.&#x20;

prompt64-remediation-plan-v3.1.md



**Required:** Define provider absence evidence as authoritative evidence that no effect was accepted or remains pending, including previously submitted in-flight requests. Where the provider cannot supply that guarantee, the operation must remain UNKNOWN and must not be retried automatically. Owner approval alone must not manufacture evidence of quiescence.

### **4. Local crash-test report storage is not an enforced trust boundary**

The new report location is outside the workspace, which solves the previous workspace-file problem. However, the report explicitly acknowledges that local storage is path-conventional and that a hostile process sharing the same UID can access the filesystem.&#x20;

prompt64-remediation-plan-v3.1.md



The local Studio/OpenCode workflow means this limitation matters: generated code or tests running under the same account could potentially plant or replace qualifying reports.

**Required:** Either provide an OS-enforced writer boundary for the local runner or explicitly distinguish locally trusted test evidence from security-grade trusted evidence. Do not describe same-UID path separation as runner-only authorization.

### **What remains approved**

I would retain the rest of v3.1's direction:

- Complete build and test closure digests.
- Unconditional Class-D `crypto/rand` rejection.
- Sealed handler contexts and opaque Bundle API.
- Fenced leases, database-time decisions, and provider capability declarations.
- Default-deny admission.
- K7 contract completion.
- Single canonical PostgreSQL adapter and frozen eight-primitive Kernel.
- Independent re-review before WU-RTD.

### **Decision**

I recommend **one final, bounded v3.2 amendment** covering only these four issues, with explicit regression tests and updated dependencies.

I am not asking for another architecture redesign or another audit of all 30 findings. The next review should be short and focused on these four closures.

**Authorization remains unchanged:** no remediation implementation yet; WU-RTD remains unauthorized.

The important distinction is that we are not trying to eliminate every theoretical distributed-systems race. We are requiring the implementation to contain the consequences of those races without silently permitting duplicate irreversible effects or stale-worker decisions.