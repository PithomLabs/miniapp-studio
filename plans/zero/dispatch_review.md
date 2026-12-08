## **Architectural decision: choose option (a) — whole agent home writable**

GO — bounded implementation

I agree with the diagnosis. We are repeatedly discovering application-runtime write requirements because we are trying to enumerate a directory that the agent already owns.

The correct boundary is the **dedicated agent state directory**, not individual Bun/OpenCode paths.

### **1. Unit change**

Replace the individual agent-home exceptions with:

```
ReadWritePaths=/var/lib/miniapp-studio/spool
ReadWritePaths=/var/lib/studio-agent
```

Keep all existing security controls:

- `ProtectSystem=strict`
- `NoNewPrivileges=yes`
- Existing capability restrictions
- Existing UID/GID separation
- Secret isolation
- Owner and system directories protected

Systemd's `ReadWritePaths` changes filesystem access within the service's mount namespace; it does not override ordinary filesystem ownership and permissions or make a read-only filesystem writable.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://www.freedesktop.org\&sz=32)

freedesktop.org+1



The agent home must remain dedicated, agent-owned, mode `0700`, and free of service-held secrets. Do not broaden access to `/home`, `/var/lib`, or the owner's workspace.&#x20;

dispatch_circles_prompt.md



### **2. Add the confinement self-test**

Recommended

Yes. Run it inside `agent-launch`, before OpenCode starts, under the exact same systemd confinement.

Verify actual create/write/read/delete operations in:

- `$HOME`
- XDG config, data and cache directories
- Working directory
- Temporary directory
- Job spool/result directory

On failure, report the exact path and errno, then stop. Never print credentials.

This is a test of the declared filesystem contract, not a claim that every future plugin's behavior has been predicted.

### **3. Authorization and stop condition**

I authorize:

- Unit asset changes.
- Removal of individual home-path exceptions.
- Confinement self-test implementation.
- Regression tests and structural pins.
- Full Go quality gates.

I do **not** authorize bootstrap installation or another live dispatch yet.

Once the implementation passes review, we authorize one bootstrap refresh and one Step 1 retry.

**No more per-path whack-a-mole.** The agent owns its dedicated runtime home; Studio owns everything outside it. That is the boundary we should have established from the beginning.