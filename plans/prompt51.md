The key distinction: the coding agent must execute the Taskfile workflows itself. The human operator should never be handed shell commands, environment exports, or manual setup instructions. Human involvement should be limited to genuine authorization, authentication, or dashboard-only decisions.

# Implementation Prompt: Zero-CLI Owner Experience for W0

You are the senior engineer responsible for Miniapp Studio's W0 implementation.

## Objective

Eliminate every manual CLI operation currently required from the owner to complete W0.

The owner has explicitly authorized autonomous coding-agent execution. You must implement, validate, and operate the solution autonomously within the existing W0 authorization.

**The owner must not be asked to:**

- Run shell commands, including `task` commands.
- Execute `export` statements or configure environment variables manually.
- Create directories or files using terminal commands.
- Open an editor to configure secrets.
- Copy and paste CLI commands from runbooks.
- Manually collect, redact, or assemble probe evidence.
- Repeat connector installation or configuration already completed in the Fly dashboard.

The coding agent runs the required CLI operations through repository-owned scripts and Taskfile targets. Ask the owner only when genuine human intervention is unavoidable.

## 1. Inspect before changing anything

Read and understand:

- `miniapp-studio/taskfile-first.md`
- Root `Taskfile.yml`
- `Taskfile.w0.yml`
- `scripts/w0/`
- `plans/w0/00-index.md`
- `plans/w0/probe-runbooks.md`
- All W0 design records and current evidence.
- Existing secret-management, OpenBao, configuration, and Taskfile conventions.

Inspect the current Git status first. Preserve all unrelated tracked modifications, including the owner's existing work.

Do not assume that the previous implementation summary proves correctness. Inspect the actual scripts, Taskfile wiring, and test results.

## 2. Establish the zero-CLI principle as a binding project rule

The standing principle is:

**Zero manual CLI commands for the owner. Automate the operation, not merely document it.**

The coding agent is responsible for invoking all necessary CLI tools through repository-owned scripts and Taskfile targets.

Human interaction may be necessary for:

- OAuth/device authorization or browser login.
- Entering a missing credential through a secure, masked input.
- Allow-listing an existing Sprite in the Fly dashboard.
- Dashboard settings that have no supported API or CLI.
- Resolving a genuinely ambiguous choice that cannot be discovered safely.

Never ask for credentials in ChatGPT conversation text.

Do not ask the owner to install or configure a connector again when it is already configured.

Extend `miniapp-studio/taskfile-first.md` if needed. Avoid creating a competing or redundant policy document.

## 3. Build an automated W0 setup and readiness workflow

Implement the smallest coherent workflow, reusing existing scripts wherever possible.

Recommended interface:

- `w0:doctor` — inspect available CLIs, authentication, local configuration, and prerequisites.
- `w0:setup` — discover and resolve missing inputs using secure, guided interaction.
- `w0:env` — report configuration readiness using names, presence flags, and redacted handles only.
- `w0:probe` — execute all four read-only probes.
- `w0:check` — validate implementation and W0 exit conditions.

The coding agent, not the owner, runs these targets.

### Automatic discovery

Discover the existing inputs before asking the owner for anything:

- Existing authenticated Sprite CLI session.
- Existing Sprite instances and the Box-enabled Sprite.
- Existing GitHub CLI authentication and accessible repositories.
- Repository identity from the existing Git remote.
- Existing Slack credential sources and secret-management integrations.
- Existing Fly authentication and application configuration.
- Optional Box folder, test-file, GitHub PR, GitHub branch, and Fly app settings.

Use existing configuration and secure secret stores where possible.

Do not ask the owner to supply information that can be reliably discovered.

If a required selection has exactly one valid candidate, select it automatically. If several candidates remain and selection has material consequences, ask one concise question.

### Authentication

If Sprite or GitHub authentication is absent, invoke the appropriate authentication workflow through Taskfile-controlled scripts.

Prefer supported browser/device authorization. Let the owner complete only the actual authentication step when necessary.

Do not ask the owner to type `sprite login`, `gh auth login`, or equivalent commands.

### Slack credential

Reuse an existing securely stored Slack bot token if available.

If missing, implement a secure credential-entry workflow:

- Mask input.
- Never echo or log the credential.
- Never put it in command arguments.
- Never write it to the repository.
- Persist it using the existing OpenBao or approved secret-management pattern.
- If a protected local file is necessary, enforce mode `0600`.
- Verify that evidence and logs contain no credential values.

Do not create a new secret-management architecture merely for this task.

### Sprite and Box connector

Discover existing Sprites rather than provisioning a new one.

Use the existing Box-enabled Sprite. Preserve the least-privilege allow-listing rule; never enable allow-all.

If the owner must allow-list the Sprite through the dashboard, request that action only when actual evidence establishes it is missing.

## 4. Execute the probes autonomously

Run the existing W0 probes through Taskfile-controlled scripts.

All four probes must remain read-only:

**Box**

- Execute from inside the existing Box-enabled Sprite.
- Verify gateway discovery, folder access, pagination, file metadata, download behavior when a test file is configured, and response timings.
- Record webhook capability separately when it cannot be established through the available API.
- Never expose unrelated Box folder names or file contents.

**Slack**

- Verify authentication, workspace identity through a redacted handle, and read-only conversation access.
- Do not post, modify, invite, or send messages.
- Do not perform write operations merely to prove connectivity.

**GitHub**

- Verify authentication method and scopes, repository visibility, branch protection, hooks, and merge-payload field availability when a merged PR is configured.
- Distinguish a genuine absent resource from permission denial, authentication failure, rate limiting, and transport failure.
- Never turn failed API calls into empty successful-looking results.

**Fly**

- Inspect existing applications, Machines, secret names, release history, and health configuration.
- Never display secret values.
- Do not create, update, restart, provision, deploy, or destroy resources.

If dashboard-only information cannot be obtained through a supported read-only interface, identify precisely what is missing and request only that human observation.

## 5. Correct implementation defects before trusting evidence

Audit and fix, at minimum, these known issues:

1. Box probe exit-code handling: capture the real failure status before conditional negation or use an equivalent safe pattern.
2. GitHub probe error handling: preserve and classify failed API responses instead of converting all failures into `{}`.
3. CLI portability: handle supported Linux/macOS differences in `stat`, `date`, timeout handling, and required utilities. Explicitly validate runtime dependencies.

Also inspect:

- Secret leakage through process arguments, environment dumps, shell tracing, stderr, and temporary files.
- Temporary-file cleanup on success, failure, and interruption.
- Atomic evidence creation.
- Exit-code propagation through nested scripts and Taskfile tasks.
- HTTP status, rate-limit, and retry handling.
- Whether negative observations are represented honestly rather than reported as successful verification.
- Whether a missing optional input is distinguished from a failed required probe.

Do not silently downgrade failed verification to success.

## 6. Evidence and reporting

Automatically write redacted evidence into:

`plans/w0/evidence/`

Requirements:

- Timestamped evidence files.
- Stable `latest-*.json` references.
- Explicit `live`, `scripted-double`, or `mock` execution labels.
- Provider status codes, timings, field shapes, counts, and safe identifiers.
- No secrets, raw tokens, connection IDs, full gateway URLs, or unrelated file contents.
- Explicit `UNKNOWN`, `SKIPPED`, and `FAILED` states where appropriate.

Never label fixture-based or offline tests as live provider evidence.

Update `plans/w0/cost-latency.md` only with measured values. Mark unavailable measurements UNKNOWN and identify their resolving probe.

Update `plans/w0/00-index.md` and the evidence checklist as evidence is collected. Do not mark W0 green prematurely.

## 7. Verification requirements

Run all implementation and test operations yourself.

At minimum:

- Taskfile syntax and dependency checks.
- Shell syntax checks.
- Formatting, vetting, and existing relevant Go tests.
- Offline stub-CLI end-to-end tests for all four probes.
- Secret-leak assertions, including deliberate secret-present fixtures.
- Negative authentication, missing-input, timeout, and permission tests.
- Atomic evidence and cleanup tests.
- Verification that no remote write occurs.
- A final Git status and diff review proving unrelated owner changes remain untouched.

Live probes must be run only when the appropriate authenticated access exists. Clearly separate offline proof from live proof.

Do not commit, push, deploy, migrate, provision, or begin W1.

## 8. Human-intervention protocol

Do not ask routine questions or interrupt for information that can be discovered automatically.

When genuine human intervention is required:

1. Complete every independent task that does not need the owner.
2. Identify the exact missing capability or decision.
3. Explain why automation cannot safely perform it.
4. Give the owner one clear non-CLI action, preferably a dashboard action or secure authentication interaction.
5. Resume automatically once the intervention is complete.

Never ask the owner to execute a command or paste secrets into chat.

If no human intervention is required, continue through completion without waiting for another approval.

## 9. Completion criteria

The objective is achieved when:

- The zero-manual-CLI principle is enforced in the project rule.
- All setup and probe workflows are Taskfile-first.
- The coding agent can discover and configure available inputs automatically.
- All four probes have honest, redacted results.
- W0 design records and class-review table have been reviewed.
- Cost/latency evidence is populated where measurable.
- Remaining dashboard-only checks are clearly identified.
- `task w0:check` passes.
- W0 exit checklist accurately reflects actual evidence.
- No unrelated tracked work has been modified.
- No W1 work or unauthorized remote mutation has occurred.

**Final response:** Report what was completed, actual live probe results, what remains blocked by human intervention, and whether W0 has passed its exit gate.

The owner authorizes autonomous execution within these boundaries. Do not request approval for routine implementation decisions. Ask only when genuinely necessary.

**Governing product principle: Smooth developer and operator experience, zero friction wherever safely achievable.**

Make the zero-CLI boundary explicitDefine secure fallback behavior clearly