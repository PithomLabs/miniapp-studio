**The plan is directionally good, but I would not approve it for implementation yet.** WU-FS1 can provide a useful Fly Apps/Machines secrets-sync capability. However, two important parts of your intended seamless experience are still missing: file-backed secrets and a viable Sprites delivery model.

I checked the plan against the repository at `b06bf98` and current Fly documentation.

## **What is already correct**



Verified

&#x20;Fly supports the proposed stdin-based import:



```
fly secrets import --app APP
```

It accepts `NAME=VALUE` pairs from stdin, so the no-secrets-in-argv requirement is achievable. It also supports `--stage`.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://flyio-landing.fly.dev\&sz=32)

Fly Docs+1



Fly App secrets are injected into every Machine belonging to the app as environment variables at boot. That gives us the automatic environment-variable delivery you want for Fly Machines.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://flyio-landing.fly.dev\&sz=32)

Fly Docs+1



The plan is also right to prohibit tenant credentials from being synced into ambient application environments.&#x20;

fly-secrets-sync-plan.md



## **Four corrections are necessary**

### **1. File-backed secrets are not covered**

This is the biggest gap I found.

The existing Studio registry includes file-path variables such as:

- `STUDIO_OPERATORS_FILE`
- `MINIAPP_KEYS_FILE`
- `MINIAPP_GRANTS_FILE`
- `STUDIO_SPRITES_TOKEN_FILE`

These are classified as configuration, not direct secrets. Their values identify files containing the actual sensitive material.

`Registry.FlySecrets()` deliberately selects only `SensitivitySecret` entries. Consequently, WU-FS1 would not deliver these files. Setting the corresponding environment variables to paths does not create the files on the Machines.

There is a documented solution: Fly supports mounting an encrypted app secret into a Machine file using a base64-encoded secret and `files.secret_name`. Existing Machines can be updated using `fly machine update --file-secret`. The update restarts the Machine, so activation needs explicit authorization.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://flyio-landing.fly.dev\&sz=32)

Fly Docs+2



**Required:** Include file-backed secret delivery in the Machines work. Use owner-only file permissions, secure base64 handling, and verify that the existing application loader can read the resulting paths.

Do not put file contents in Machine configuration or command arguments.

### **2. Sprites do not consume Fly App secrets automatically**

WU-FS2 proposes a per-Exec environment helper. That is useful, but it is not automatic injection from Fly's encrypted App Secrets vault.

Fly's documented Sprites approach is different: **Connectors** keep provider credentials outside the Sprite and proxy authorized API access through a gateway.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://fly.io\&sz=32)

Fly+1



There is already relevant code in this repository: `fly/connectors.go` and the `ConnectorManager` interface in `fly/interfaces.go`.

My recommendation:

| Workload                                 | Secret delivery                                                                              |
| ---------------------------------------- | -------------------------------------------------------------------------------------------- |
| Local development/testing                | Existing secure dotenv and file-driven loader                                                |
| Fly Machines                             | Fly App Secrets injected at boot                                                             |
| Fly Machine file consumers               | Base64 app secrets mounted through `secret_name`                                             |
| Fly Sprites, supported API providers     | Existing Fly Connectors                                                                      |
| Fly Sprites, arbitrary runtime variables | Explicit, allowlisted per-Exec injection from a trusted secret source; no persistent storage |

Do not claim Fly App Secrets are automatically available inside Sprites. The available documentation does not establish such a mechanism.

Also, do not pass production credentials into a coding-agent Sprite simply because the generated Miniapp passed admission. Keep the agent environment separate from the Miniapp execution environment.

### **3. Deployment scope must be enforced**

The plan says synchronization is restricted to `ScopeDeployment + SensitivitySecret`. But the current `FlySecrets()` implementation filters by sensitivity only; it does not filter scope or environment.

WU-FS1 must explicitly enforce:

```
Scope == deployment
Sensitivity == secret
target environment is declared in Variable.Environments
```

It must also consider consumers. Fly App secrets are available to every Machine in that Fly App. A registry's `Consumers` list does not automatically enforce that restriction at the Fly boundary.

Do not sync a privileged migration credential into an application whose other Machines should not receive it. Use separate Apps or a verified process-level secret configuration where necessary.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://flyio-landing.fly.dev\&sz=32)

Fly Docs+1



### **4. Activation and drift behavior need precise semantics**

Fly's default secret update can restart Machines. `--stage` changes the vault without immediately updating existing Machines; `fly secrets deploy` subsequently activates the staged values.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://flyio-landing.fly.dev\&sz=32)

Fly Docs+1



I recommend:

- Default synchronization is staged.
- Machine activation/restart requires a separate explicit Owner action.
- No automatic deletion of existing secrets absent from the local file.
- Unmanaged remote secrets are reported, not silently removed.
- Verification compares managed secret names and deployment status; it never claims to verify plaintext values.
- `Rotation: static|rotating|session` describes a rotation policy class, not whether a credential is currently due for rotation.

Also, after inspecting `deploy/broker.go`, I would not force this into the existing deployment broker. It is designed around release deployment and stopping. The plan's explicit Owner-terminal confirmation and receipted mutation is the smaller fit, provided the approval and audit requirements are preserved.

## **Recommended revised work-unit structure**

Keep the implementation small but make its boundaries explicit:

| Work unit | Deliverable                                                                                               |
| --------- | --------------------------------------------------------------------------------------------------------- |
| WU-FS1A   | Registry-driven, stdin-only Fly App secret sync, staged by default                                        |
| WU-FS1B   | Fly Machine file-secret synchronization and secure file mapping                                           |
| WU-FS2    | Sprites: reuse Connectors where supported; narrowly scoped per-Exec environment injection where justified |
| Deferred  | Machines provisioning, automatic rotation, persistent Sprite secrets, unbounded credential forwarding     |

The existing local file-loading implementation should remain the single application-side configuration contract. Do not create a second secrets loader.

## **Decision**

Revision required before implementation approval

The current plan is a good starting point, and the Fly CLI stdin mechanism is confirmed. But it does not yet deliver the complete runtime contract because it omits existing Machine file consumers and overstates what WU-FS2 provides for Sprites.

I recommend revising `plans/fly-secrets-sync-plan.md` to incorporate these four corrections before authorizing WU-FS1. Keep `task mcp:t3` paused and resumable; this work does not need to block WU-MCP2 or WU-BC.

The key architectural outcome should be: **one registry and one secure local source of truth, with deployment-specific secret delivery—not one assumption that every Fly execution environment handles secrets identically.**