Yes. I recommend investigating a **persistent local Studio configuration and secret store** before proceeding with Prompt46.2.

The desired convention is:

`~/.config/miniapp-studio/.env`

However, one important security distinction: storing secrets outside the repository prevents accidental commits, but a `0600` file is still readable by another process running under the same Unix user. Since the coding agent shares your user account, the investigation must address that threat rather than assume file permissions solve it.

Here is the prompt.

# Prompt46.3 — Local Studio Secret Store and Fly Secrets Parity

## Objective

Investigate and design a permanent, unified configuration and secret-provisioning mechanism for Miniapp Studio.

The desired local convention is:

`~/.config/miniapp-studio/.env`

The goal is to provision Studio prerequisites once, outside the repository, and make them available to the trusted Studio control plane without ever exposing secret values to coding agents, generated miniapps or ChatGPT conversations.

The same canonical configuration inventory must map cleanly to Fly deployment:

- Local: securely stored configuration and secrets under the user's configuration directory.
- Fly: secret entries provisioned through Fly Secrets and ordinary configuration through the appropriate Fly environment configuration.
- Runtime: Studio resolves credentials through one canonical registry and loader.

## 1. Audit the existing implementation

Inspect:

- `secrets/` registry, parser, loader and file-audit functions.
- `docs/secrets.md`.
- `docs/broker.md`.
- `docs/provisioning-runbook.md`, if present.
- `server/config.go` and server startup.
- `models.Resolve`.
- `MaterializeForChildren`.
- Operator login/session management.
- `hostexec/` privileged execution boundary.
- Prompt46.2 delegation implementation and plans.
- Fly configuration and deployment assumptions.

Produce a complete inventory of required settings, classifying each as:

- Secret.
- Non-secret configuration.
- Provider-managed credential.
- Short-lived delegation credential.

Do not invent duplicate configuration sources.

## 2. Investigate the local storage model

Evaluate the proposed:

`~/.config/miniapp-studio/.env`

Determine:

- Whether the existing strict dotenv parser can be reused directly.
- Directory and file ownership requirements.
- Secure permissions (0700 directory, 0600 secret file).
- Symlink and path traversal protections.
- Atomic file creation and updates.
- Concurrent access and configuration rotation.
- Backup and recovery considerations.
- How bootstrap and subsequent CLI invocations discover the configuration automatically.
- How to avoid requiring users to supply `_FILE` paths repeatedly.

Determine whether one `.env` is preferable or whether separating `secrets.env` and `config.env` provides meaningful advantages.

## 3. Critical security investigation: coding-agent isolation

The coding agent must never have access to raw Studio credentials.

Investigate whether `~/.config/miniapp-studio/.env` can genuinely be protected from an agent running under the same Unix UID.

Do not equate 0600 permissions with same-user process isolation.

Evaluate the existing hostexec broker pattern and other already available mechanisms for establishing a trusted control-plane boundary.

Determine whether the trusted Studio service should:

- Run under a separate operating-system identity.
- Own the secret directory and load credentials at startup.
- Expose only narrowly scoped authenticated operations through a protected local interface.
- Keep secrets out of child-process environments.
- Return only operation results, readiness states and sanitized diagnostics.

Identify practical requirements and limitations without creating an unnecessary authentication framework.

The one-time operator token must also be considered: a credential stored in a file accessible to the same-UID agent is not automatically protected merely because its permissions are 0600.

## 4. Fly Secrets parity

Establish a deterministic mapping:

`StudioRegistry → Local configuration → Fly runtime configuration`

Every registry entry must have exactly one authoritative storage location for its intended deployment environment.

Rules:

- Secret entries map to Fly Secrets.
- Non-secret configuration maps to ordinary Fly environment configuration.
- GitHub provider credentials remain exclusively in the Fly Connectors credential store.
- Do not duplicate credentials between Studio and Connectors without a proven need.
- Never upload the local `.env` file itself into a Sprite or agent workspace.
- Fly deployment must inject individual registered values into the trusted Studio runtime through the appropriate mechanism.

Verify the actual Fly behavior against official documentation.

## 5. Desired owner experience

Investigate a one-time setup workflow:

`studio config init`\
`studio config doctor`\
`studio config status`

These are proposed interfaces, not predetermined implementation requirements.

The desired experience:

1. Owner performs initial configuration once.
2. Secret values are entered locally through a secure mechanism, never through agent chat.
3. Studio validates the configuration.
4. Subsequent commands discover configuration automatically.
5. Coding agents can invoke permitted Studio operations without receiving credentials or secret paths.
6. Missing or expired credentials produce clear remediation instructions.
7. Rotation does not require editing miniapp specifications or prompts.

Avoid asking the owner to repeat environment-variable exports or credential paths at every operation.

## 6. Provider credentials

Verify that GitHub connector credentials remain managed by Fly Connectors.

Studio should discover connection existence, provider identity, tenant association, authorized operations and readiness through its trusted control plane.

The agent must receive only a redacted readiness result.

Never copy GitHub credentials into `.env`, local miniapp workspaces, agent environments or generated specifications merely to simplify integration.

## 7. Deliverables

Produce:

`plans/prompt46.3_secret_storage_review.md`

Include:

1. Current configuration architecture.
2. Complete registry inventory.
3. Proposed local storage layout.
4. Same-UID threat analysis.
5. Trusted local control-plane design.
6. Fly Secrets mapping.
7. Provider credential ownership.
8. Bootstrap and rotation workflow.
9. CLI interface recommendations.
10. Migration strategy from existing configuration.
11. Security limitations and residual risks.
12. Recommended implementation sequence.

## 8. Execution restrictions

This is an investigation and design task only.

- No source-code modifications.
- No real secret values requested, displayed, copied or stored.
- No Fly secret changes or provisioning.
- No live API calls.
- No credentials in reports.
- No commits or pushes.
- Preserve the existing Prompt43 and Prompt45 security boundaries.
- P1-4 remains fail-closed.

Do not approve the proposed `.env` model merely because it is convenient. Establish whether it satisfies the actual threat model.

## Final acceptance criterion

The result must describe a configuration system where the owner configures Studio once, local development and Fly deployment follow the same registry contract, provider credentials have one authoritative owner, and the coding agent cannot access privileged secrets.

**The desired user experience is: configure once, describe business problems indefinitely, and let Studio handle its own credentials securely.**

My recommendation is to make this a prerequisite design decision for Prompt46.2. In particular, settle the same-UID isolation question before accepting the one-time operator token file as a secure delegation mechanism.