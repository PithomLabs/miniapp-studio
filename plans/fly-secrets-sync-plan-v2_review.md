**The v2 revision is substantially better, but I would not approve it for implementation yet.** The four previous corrections are incorporated. I found three remaining implementation blockers and one scope gap against your original requirement.

## **What is now sound**

- WU-FS1A correctly uses stdin-based `fly secrets import`, stages by default, and separates activation.
- The registry selection explicitly checks scope, sensitivity, and environment.
- Shared-App credential fan-out is recognized.
- Connectors-first is the right Sprites strategy. Fly's current documentation confirms that Connectors let workloads call supported APIs without exposing the credentials inside Sprites.&#x20;

  [image](https://www.google.com/s2/favicons?domain=https://fly.io\&sz=32)

  Linux computers for agents+1



## **Remaining blockers**

### **1. WU-FS1B still mixes staging and activation**

Section 3.3 says to upload the file secret and then run `fly machine update --file-secret`. Section 3.3.4 says activation must be a separate Owner action. Those instructions can cause an implementation agent to restart a Machine during the supposedly staged operation.

The CLI does support `--file-secret` for Machine updates, and also provides `--skip-start`.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://flyio-landing.fly.dev\&sz=32)

Fly Docs



**Required correction:**

Separate WU-FS1B into three operations:

1. Stage the base64 file material in the Fly App Secrets vault.
2. Produce a names-only activation manifest mapping Machine IDs, guest paths, and secret names.
3. A separate Owner-authorized activation command applies the file mapping and explicitly starts the Machine.

Test the exact behavior against a disposable Machine. Staging must not stop, restart, update, or otherwise interrupt a running Machine.

### **2. The 0600 file-permission guarantee is not sufficiently specified**

The existing Studio secure-file loader enforces owner-only file permissions. WU-FS1B promises equivalent protection for mounted files.

However, the current official Machines API reference describes `guest_path`, `raw_value`, and `secret_name` without specifying file mode. A separate API model exposes a `mode` property, so the available documentation is not fully consistent.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://flyio-landing.fly.dev\&sz=32)

Fly Docs+1



**Required correction:** Make `0600` an acceptance invariant, not merely something to verify where supported.

At implementation start:

- Verify whether the actual Machine API and installed `flyctl` support setting file mode.
- Use the supported mode field and verify the resulting permissions.
- Otherwise, require a trusted startup step that establishes `0600` before the application reads the file, with appropriate privilege dropping.
- If neither method can be proven, refuse file-secret deployment.

Do not weaken `OpenSecure` to accommodate Fly's defaults.

### **3. WU-FS2 does not provide persistent Sprite environment injection**

Connectors provide credential-safe access to supported APIs. But the proposed fallback is per-`Exec` environment injection. It does not configure the environment of a persistent Sprite service.

The existing `ServiceRequest` has no environment field, and the Sprite manager's `Exec` environment is an invocation-scoped capability.

Therefore, WU-FS2 must not claim that arbitrary environment variables are automatically injected into long-running Sprite applications.

My recommendation: retain Connectors for API credentials; retain per-Exec injection only for explicitly authorized, bounded commands. Do not add a persistent-secret workaround or send production credentials to coding-agent Sprites. A long-running Miniapp service requiring arbitrary secret variables on Sprites remains unsupported until there is a separately verified provider capability.

## **Scope gap: all registered environment variables**

There is one more important distinction relative to your original request.

WU-FS1A selects only:

```
Scope == deployment
Sensitivity == secret
Environment contains target environment
```

That correctly identifies secret values. But it does not cover the entire environment-variable contract.

Fly provides `[env]` for non-sensitive runtime configuration and App Secrets for sensitive values.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://flyio-landing.fly.dev\&sz=32)

Fly Docs+1



I recommend making the complete delivery contract explicit:

| Registry entry               | Fly delivery                                 |
| ---------------------------- | -------------------------------------------- |
| Deployment + secret + scalar | Fly App Secret → environment                 |
| Deployment + config + scalar | Fly `[env]` / Machine environment            |
| File-backed secret           | App Secret → Machine file mount              |
| Tenant-scoped secret         | Credential broker; never ambient environment |

This preserves one registry and one local dotenv source while ensuring no registered runtime variable is silently omitted. It also means `*_FILE` path variables must point to their actual mounted destinations.

## **Decision**

Revision required

I recommend one narrow v3 revision to `fly-secrets-sync-plan-v2.md` addressing these items. No architecture overhaul is needed.

The target remains exactly what you described: **configure values once locally, let the registry govern them, and deliver them through the correct secure runtime mechanism without repeatedly copying credentials or manually configuring every environment.**

Keep `task mcp:t3` paused and resumable. No implementation authorization is implied by this review.