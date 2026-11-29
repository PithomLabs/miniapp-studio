Use this as a mandatory addendum to Prompt46.1. It addresses the architecture, not just the two commands currently awaiting your input.

# Addendum — One-Time Secret Provisioning and Zero-Secret Agent Workflow

## Objective

Eliminate recurring owner-terminal credential handoffs and make Miniapp Studio's prerequisite configuration a one-time setup.

**The coding agent must NEVER request, receive, display, copy, store or transmit secret values through ChatGPT/agent conversations at any stage.**

The owner must not need to provide secret values or secret-file paths for every generation, preflight, connector check or deployment operation.

## Requirements

1. **Centralized secret inventory:** Audit every prerequisite for Studio operation, including OpenRouter, Fly/Sprites and provider integrations. Classify each as a secret, ordinary configuration or provider-managed credential.
2. **One-time provisioning:** Provision required Studio runtime secrets through Fly secrets, using a secure owner-controlled setup procedure. Store non-secret configuration in Fly application environment configuration. Provider OAuth/API credentials remain in their appropriate secure Connector credential store.
3. **Trusted control-plane consumption:** Studio's trusted service must resolve secrets from its provisioned runtime environment or secure mounted-secret mechanism. Local coding agents and generated miniapps must never receive these credentials.
4. **No recurring token-file handoffs:** Eliminate workflows requiring the owner to supply `STUDIO_SPRITES_TOKEN_FILE`, `OPENROUTER_API_KEY`, token values or secret paths to agent-invoked commands. Resolve credentials internally at the trusted service boundary.
5. **Remote operation delegation:** Where the local CLI needs an operation requiring a privileged credential, delegate it to the trusted Studio control plane rather than passing the credential into the local agent process or its child processes.
6. **One-time readiness verification:** Provide a secret-safe configuration/bootstrap audit that verifies required credentials are provisioned and usable without displaying their values. Subsequent preflight checks report readiness, not requests for credentials.
7. **Honest failure handling:** Missing, invalid, expired or insufficiently scoped credentials produce actionable diagnostics without revealing values. Never silently fall back to fixtures and report live readiness.
8. **Rotation:** Document how owners rotate secrets without changing miniapp specifications, regenerating applications or editing coding-agent prompts.

## Important architectural constraint

Do not assume Fly secrets provisioned to a Fly Machine are automatically accessible to a locally executed CLI or coding agent.

Verify the actual runtime and authentication boundaries. Implement the smallest secure delegation mechanism where necessary.

Do not duplicate provider credentials between Fly Secrets and the Connectors gateway without a demonstrated requirement.

## Verification

Prove that:

- Initial owner provisioning is sufficient for subsequent operations.
- Agent-invoked preflight requires no secret values or secret-file paths.
- Live generation uses the trusted credential boundary.
- GitHub connection discovery uses an authorized trusted service.
- Agent and generated-miniapp environments contain no privileged credentials.
- Missing credentials fail honestly.
- Rotation works without changing application code.
- No values appear in arguments, process output, logs, reports or transcripts.

No live operations or secret modifications during implementation. Produce a one-time owner provisioning runbook and regression tests.

**Acceptance criterion: The owner provisions secrets once through a secure Fly-controlled setup. From then on, the coding agent uses Miniapp Studio CLI normally, and Studio handles all required credentials without ever exposing them to the agent or requesting them in conversation.**

**One important distinction:** OpenRouter and Fly control-plane credentials belong in the appropriate Fly secret configuration; GitHub provider credentials should remain in the Fly Connectors credential store where supported. We should not duplicate credentials unnecessarily.

The end-user experience should ultimately be: **configure once, then simply describe business problems.**