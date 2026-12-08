## **Architectural decision: choose (b), with a bounded scope**

Do not stop at normalizing the auditor comparison. The evidence points to a shared defect at the bootstrap path-construction boundary: malformed paths are being accepted and then persisted into system state. Fixing only the comparison would make the current check pass without preventing the next malformed path from breaking another consumer.

The objective is not a wholesale rewrite of bootstrap. It is one normalization boundary, a finite audit of persistent path sinks, and a one-time repair of the state already written. That addresses the common cause without reopening the whole provisioning design.&#x20;

agent_home_prompt.md



There is one important correction to the brief's diagnosis: **the four incidents share a broader provisioning-boundary pattern, but the evidence does not show that all four were caused by&#x20;**`//`**&#x20;path concatenation.**

- The owner-private config dependency was an access-boundary defect.
- The socket group mismatch was an ownership and group-contract defect.
- The running-binary overwrite was an installation atomicity defect.
- The agent-home mismatch is plausibly a path-normalization defect, pending confirmation of the `PREFIX=/` path through the actual bootstrap code.

I would describe them as recurring failures to validate the state bootstrap creates against the contracts its consumers expect—not as four manifestations of one literal path bug. That distinction matters because we should fix the actual shared weakness without rewriting unrelated, already-correct fixes.&#x20;

agent_home_prompt.md



### **1. Fix-forward versus hardening**

Choose B, bounded

Implement the path-construction hardening, but keep it focused:

1. Normalize `PREFIX` once, at the bootstrap boundary.
2. Route every PREFIX-derived filesystem path through one path-joining helper. Do not construct paths using raw `"$PREFIX/suffix"` concatenation.
3. Reject invalid or noncanonical prefix values rather than silently persisting them.
4. Add tests for `PREFIX=/`, a normal staging prefix such as `/opt/studio`, and a prefix with a trailing slash.
5. Audit the persistent paths bootstrap actually owns and writes.

**Do not solve this by changing the auditor to&#x20;**`filepath.Clean`**&#x20;both values and comparing the results.** That makes the current `//` mismatch disappear while permitting noncanonical values to be persisted again. The auditor should enforce the canonical representation, not conceal violations of it.

The audit should cover the agent's passwd home, systemd unit paths, sudoers command paths, installed binary and staging paths, secrets-file path references, operators-file path references, and socket paths. Inspect path metadata and path-bearing configuration only as needed; do not read, print, or expose secret values.

This is a targeted integrity pass, not permission to redesign the bootstrap system.

### **2. Repair authority**

Accept owner-executed repair

I accept:

```
sudo usermod -d /var/lib/studio-agent studio-agent
```

provided the owner first verifies that `/var/lib/studio-agent` is the intended existing home directory and has the correct ownership.

Do **not** add `-m`. The `usermod` documentation specifies that moving the existing home contents requires `-m`; without it, this operation changes the account's recorded home directory without requesting a data move.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://www.man7.org\&sz=32)

Linux manual page+1



Afterward, verify the exact recorded value:

```
getent passwd studio-agent
```

The home field must be exactly `/var/lib/studio-agent`, not merely a path that happens to resolve to the same directory.

I would not tolerate the malformed passwd value permanently. It is persistent provisioning state and should be repaired.

### **3. Bounded stop condition**

The work is accepted when all of these conditions hold:

| Area                       | Acceptance condition                                                     |
| -------------------------- | ------------------------------------------------------------------------ |
| Path construction          | All PREFIX-derived paths use the canonical helper.                       |
| Regression tests           | Root prefix, ordinary prefix, and trailing-slash prefix pass.            |
| Persistent-state audit     | All Studio-owned path-bearing state is canonical.                        |
| Agent identity             | `getent` reports exactly `/var/lib/studio-agent`.                        |
| Service                    | Service starts, control socket appears, and permissions are correct.     |
| Installation               | Reinstallation uses staged replacement and atomic rename.                |
| Secrets                    | Existing credentials remain intact; no reset, recollection, or rotation. |
| Existing security boundary | P1-4 remains fail-closed.                                                |

One additional requirement is important given the already-provisioned credentials: **any bootstrap recovery or rerun must validate and preserve existing secrets rather than entering collection or reset mode.** No `--reset-secrets`.

Once this bounded acceptance gate passes, provisioning is accepted. Proceed to the planned 46.1 factory work. Do not invent another general hardening phase or reopen the architecture unless a concrete failed invariant is discovered.

### **Directive for the coding agent**

The implementation should confirm the suspected `PREFIX=/` data flow first, then implement the bounded fix and tests. The agent must report the exact persistent-state locations inspected, the before-and-after agent-home value, and the test evidence. It must not perform privileged owner repairs, read or modify secret values, reset credentials, or commit changes.

**My final architectural position:** fix the producer, repair the already-persisted bad value, verify every relevant consumer's contract, and stop when the acceptance table is green. No more isolated point patches—and no indefinite hardening loop.