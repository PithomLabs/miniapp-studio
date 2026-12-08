There are **two separate stages: the agent creates the miniapp, then Studio deploys its approved artifact to a runtime Sprite.** The agent does not directly push its own code into production.

Here is how the intended architecture works.

## **1. The agent creates the miniapp**

The user describes a business task. Studio invokes its existing gateway/OpenCode builder lane.

There are two possible outputs:

- **Declarative miniapp:** The agent produces `miniappspec.json`, describing capabilities, permissions, inputs, outputs and behavior. This is what S3 currently implements. It is not a Go executable.&#x20;

  prompt41-s3-evidence.md

- **Custom Go implementation:** When declarations alone are insufficient, generated Go code goes through the existing isolated Phase-D artifact pipeline.&#x20;

  prompt41_plan.md



## **2. Code is prepared in an isolated builder environment**

[Fly.io (@flydotio) on X](https://images.openai.com/static-rsc-4/b08dfpqs0uKmXYPaF_DXQpujE8wz8Mm7cU2gexWIbMV1W__yJu_JuIjgRoT-l0VnylVeloNzgF01BFkTmn3Inh4mSPeTh2L_ynpEOfhd1qAyjeL39T1kaZOZ-O3gbZSlTM2Z7a92ItnhSN0zIJtbc9GP7KTLUChgIFFz4NsHxJk?purpose=inline)

[x.com](https://x.com/flydotio?utm_source=chatgpt.com)

The intended security architecture separates two environments:

- **Builder Sprite:** Where untrusted agent code, repository checkouts and temporary artifacts can live.
- **Runtime Sprite:** Where the approved miniapp application actually runs.

A compromised Builder Sprite must not have permission to deploy directly into a Runtime Sprite.&#x20;

hearth.md



## **3. Studio packages and transfers the approved artifact**

This is the important part.

```
                    MINIAPP STUDIO
                  Trusted control plane
                           |
                  Generate MiniappSpec
                           |
                  Optional custom Go code
                           |
                  Isolated build / test
                           |
                  Validate + hash artifact
                           |
                   Owner approval
                           |
                Trusted deployment broker
                           |
                  Sprites API / SDK
                           |
                  Transfer artifact bundle
                           |
                     RUNTIME SPRITE
                           |
                 Verify digest + install
                           |
                 Activate application
                           |
                  Health-check deployment
```

The trusted broker holds the Sprites API credential. It transfers the approved artifact using the Sprites execution or file-transfer interface.

Fly supports remote execution and file operations through its API and SDKs. The Hearth implementation specifically demonstrates streaming a compressed, pinned Git archive through `sprite exec --stdin` to an installer running on the Sprite.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://fly.io\&sz=32)

Linux computers for agents+2

hearth.md



## **4. The Runtime Sprite installs and runs it**

The target Sprite receives something conceptually like:

```
~/studio/
  current -> releases/<release-id>/
  releases/
    <release-id>/
      miniapp
      manifest.json
      checksums
```

The installer verifies the package, activates the release atomically, restarts the service and checks that the running version matches the approved release. Failed health checks trigger rollback. This follows the Hearth deployment pattern, adapted for Studio.&#x20;

prompt41_plan.md



## **Does this require GitHub?**

No.

GitHub can hold the source repository, provide commit identity and support CI. But the actual transfer can be:

- A Git archive pinned to a commit.
- A compiled Go binary with its manifest.
- A content-addressed artifact bundle from Studio's artifact pipeline.

Fly Sprites do not require a GitHub repository to receive and execute files.

## **One architectural detail I would make mandatory in S7**

The deployment approval must bind not only to the MiniappSpec digest, but also to the **executable artifact digest** whenever custom code is involved.

Otherwise, an approved specification could theoretically be associated with different executable code.

I would require the deployment record to bind:

`spec_digest + artifact_digest + target_sprite + permissions + operation`

That gives Studio a verifiable chain from business intent to generated specification, executable artifact, owner authorization and deployed release.

**The central rule:** agents generate; Studio validates and authorizes; the trusted broker transfers; Sprites execute. Never let the untrusted agent become its own deployment authority.


## Details

The locally generated code does **not** magically appear in a Fly Sprite, and it does not have to pass through GitHub.

The flow should be:

**Local coding agent → Studio's local workspace → trusted deployment broker → Fly Sprite.**

The agent writes files locally. Studio takes custody of the resulting files, validates and packages the approved version. The broker transfers that package to the remote Sprite.

### **The concrete transfer mechanism**

The deployment broker runs on the same trusted machine as Studio and the local workspace. It uses the Fly Sprites CLI/API to transfer the files.

The Hearth deployment implementation already demonstrates the exact mechanism:

1. Create an archive locally from the approved application files.
2. Compress it.
3. Stream it through `sprite exec --stdin` to an installer running inside the target Sprite.
4. The installer verifies the bundle, extracts it into an immutable release directory, and atomically switches the `current` symlink.
5. Restart the service and verify its health and deployed version.&#x20;

   hearth.md



Fly also exposes file-write and command-execution operations through its Sprites API, so streaming an archive is not the only possible transfer method.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://mcp.fly.io\&sz=32)

mcp.fly.io+1



### **The important detail: locally generated, uncommitted code**

There is one issue S7 must explicitly handle.

The Hearth approach uses `git archive <commit>`. That captures committed files, **not arbitrary uncommitted changes or untracked files** generated by a local coding agent.

I recommend this deployment contract:

- Studio freezes the approved local workspace.
- It packages only explicitly allowlisted application files.
- It excludes `.git`, `.env`, credentials and unrelated workspace data.
- It calculates the exact bundle SHA-256.
- The approval binds to the specification digest **and** executable artifact digest.
- The broker transfers precisely that bundle, not whatever happens to be in the workspace later.

This also means S7 needs to extend the current S5 approval binding for executable artifacts. The existing approval record covers the specification and deployment parameters, but not yet the executable bundle digest.&#x20;

prompt41-s5-evidence.md



### **What is implemented versus planned?**

S3 currently generates a declarative `miniappspec.json`; it does not yet deliver arbitrary executable Go code. Custom Go goes through the planned isolated artifact pipeline.&#x20;

prompt41-s3-evidence.md

prompt41_plan.md



S7 is where the trusted deployment broker and actual transfer mechanism are to be implemented.&#x20;

prompt41_plan.md



**So the answer is: the local agent writes code; Studio freezes and packages it; the trusted local broker streams the package directly to Fly Sprites; the remote installer verifies and activates it. No GitHub push, GitHub Actions pipeline, or Builder Sprite is required for this workflow.**