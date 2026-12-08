Use this as the independent review prompt. It is deliberately designed to challenge the implementation's claims rather than simply rerun the green test suite. It also makes the **owner repair and bootstrap rerun authorization** the final review decision.

# Adversarial Code Review: Prompt46 Bootstrap Path-Normalization Remediation

## Role

Act as an independent principal-level software architect, Linux systems engineer, and application-security reviewer.

Conduct an adversarial code review of the completed bootstrap path-normalization remediation. Assume the implementation report is accurate but potentially incomplete. Your responsibility is to establish whether the actual code, tests, and persistent-state handling justify the claimed result.

Do not implement changes. Do not rewrite the design. Do not approve based solely on green tests or the implementation report.

Your primary decision is whether the owner can safely perform the two account-home repairs and rerun `task ops:bootstrap` without losing or changing previously provisioned credentials.

## 1. Implementation claims to verify

The implementation report claims:

1. A new `scripts/lib/paths.sh` defines:
   - `canon_prefix`: absolute-only; collapses repeated separators; skips `.` components; rejects `..`; preserves `/`.
   - `pjoin`: requires a canonical prefix and clean absolute suffix, joins with exactly one separator, and fails closed without partial output.
2. Bootstrap normalizes `PREFIX` once after argument parsing.
3. All 12 PREFIX-derived path constructions now use `pjoin`. Two redundant unit/sudoers path recomputations were deleted.
4. The helper uses shell builtins only because it executes before the toolchain availability check.
5. Tests include:
   - `TestPathLib`: 10 accepted and 11 rejected cases.
   - `TestNoRawPrefixConcat`: textual guard against raw PREFIX concatenation.
   - `TestTrailingSlashPrefix`: PTY integration test asserting the installed unit contains no `//` paths.
   - Existing PTY tests and the complete Go suite.
6. Credential-preservation testing includes:
   - A fresh-run sanity test that observes secret-entry prompts.
   - A rerun test whose PTY driver records only ordinary installation confirmations and no secret-entry prompts.
   - No `--reset-secrets` path during recovery.
7. The persistent-state audit identified two malformed passwd home values:
   - `studio-agent`: `//var/lib/studio-agent`
   - `miniapp-studio`: `//var/lib/miniapp-studio`
8. The intended canonical homes are:
   - `/var/lib/studio-agent`
   - `/var/lib/miniapp-studio`
9. The auditor retains strict exact-string comparison. No normalization is applied to malformed persisted account values.
10. The proposed owner repairs are `usermod -d` without `-m`, followed by verification with `getent`.

Treat these as claims to prove, not as established facts.

## 2. Review rules and operating restrictions

This is a **read-only adversarial review**.

- Inspect the actual source, current diff, tests, and relevant configuration. Do not rely on the implementation report alone.
- Do not modify, format, regenerate, stage, or commit files.
- Do not run `task ops:bootstrap` against the real system.
- Do not run `useradd`, `usermod`, `userdel`, `systemctl`, `sudo`, or other privileged provisioning or repair commands.
- Do not inspect, print, copy, hash for display, or otherwise expose real credential values.
- Do not read secret-bearing files merely to establish their presence or permissions. Use metadata-only inspection and inspect the code paths that handle them.
- Do not reset, recollect, rotate, or rewrite existing credentials.
- Do not call Fly APIs, external providers, inference APIs, or deploy anything.
- Do not commit or push.
- Do not weaken the auditor or alter P1-4. Live mutations remain fail-closed.

You may run safe, non-mutating tests after inspecting their implementation and confirming that they operate only on fixtures, temporary directories, and isolated test environments. Do not assume that a PTY test is harmless without inspecting its setup and cleanup behavior.

If a verification requires owner privileges or access to the owner's machine, identify it as an owner-side verification. Do not simulate a successful result.

## 3. Adversarial review areas

### A. Root cause and normalization boundary

Trace the original defect from argument parsing through every affected consumer.

Establish that:

- `PREFIX=/` was the actual cause of the double-slash paths.
- `canon_prefix` is invoked before any PREFIX-derived paths are constructed or persisted.
- No earlier initialization, side effect, user creation, unit generation, or installation step uses an unnormalized PREFIX.
- Every relevant PREFIX-derived path is routed through the normalization boundary.
- No alternate path-construction route bypasses `pjoin`.
- The claimed 12 replacements are complete.
- Deleted redundant computations were actually redundant and did not remove a necessary configuration or installation value.

Inspect all relevant references to `PREFIX` across the bootstrap workflow and its supporting scripts, not just the literal pattern tested by `TestNoRawPrefixConcat`.

Distinguish the four historical incidents accurately. Do not claim that the config-access, socket-group, binary-replacement, and agent-home failures were all caused by literal double-slash concatenation. Determine whether the current remediation fixes the actual path defect without regressing the earlier independent fixes.

### B. `canon_prefix` correctness

Adversarially inspect its actual shell implementation.

Verify behavior for:

- `/`
- `//` and multiple leading separators
- Repeated internal separators
- Trailing separators
- `.` components
- `..` components, including leading, trailing, and embedded parent components
- Empty input
- Relative paths
- Whitespace, tabs, and newlines
- Shell metacharacters and characters that could affect generated configuration files
- Inputs that could produce partial output before rejection

Determine whether its accepted-character policy is appropriate for every downstream consumer, particularly systemd unit files, sudoers entries, command arguments, and filesystem operations.

A path that is lexically normalized is not necessarily safe for every file format into which it is interpolated. Identify any required escaping or validation that is missing.

Check that:

- Normalization does not depend on external executables.
- Sourcing the file does not introduce unintended side effects.
- Errors return nonzero reliably under the script's actual shell and `set -e` behavior.
- Invalid input cannot leave a partially normalized global variable or partially emitted stdout value.
- Repeated invocation is deterministic.

### C. `pjoin` correctness

Verify that `pjoin`:

- Rejects a noncanonical prefix.
- Rejects an empty or relative suffix.
- Rejects suffixes with repeated separators, `.` or `..` components, or other noncanonical forms.
- Produces exactly one separator at the prefix/suffix boundary.
- Produces `/var/lib/...`, never `//var/lib/...`, when the prefix is `/`.
- Does not silently accept malformed input.
- Does not emit partial output on failure.
- Handles shell quoting and argument boundaries correctly.

Check every actual call site. Confirm that no caller can accidentally ignore a failed `pjoin` result and continue with an empty, stale, or malformed path.

Consider symlink behavior separately from lexical normalization. Do not demand arbitrary realpath resolution without justification, but determine whether a privileged bootstrap operation can be redirected through an attacker-controlled prefix or symlink. Report any genuine security exposure and its practical preconditions.

### D. Regression-test quality

Inspect the tests themselves, not just their names and final status.

For `TestPathLib`, determine whether the accepted and rejected cases meaningfully cover the contract, including the root-prefix case and malformed suffixes.

For `TestNoRawPrefixConcat`, determine whether the textual guard can be bypassed by alternate shell forms such as `${PREFIX}`, intermediate variables, or concatenation split across statements. Explain whether the guard provides meaningful coverage or only catches one spelling.

For `TestTrailingSlashPrefix`, verify that it tests actual generated and installed state in an isolated temporary prefix. Determine whether it also checks all relevant path-bearing outputs, including sudoers, unit files, account-creation arguments, socket paths, and installation destinations—not just the unit file.

Check whether the PATH-stub test genuinely proves the normalization and sourcing path work without external commands before the toolchain check.

Run the safe test suite independently where possible. Report exact commands and results. A passing test that does not exercise the claimed invariant is not evidence.

### E. Credential-preservation proof — critical gate

This is the most important part of the review.

The previous approval required more than the absence of secret-entry prompts. It required evidence that rerunning bootstrap preserves already-provisioned credentials.

Inspect the actual recovery branch and prove:

1. Existing service-owned secret files are discovered through the intended registry/inventory.
2. Required existing credentials are validated sufficiently to distinguish a complete valid installation from missing, malformed, or inaccessible state.
3. A complete existing installation bypasses credential collection.
4. The rerun path cannot invoke `--reset-secrets`, overwrite existing credential files, regenerate operator credentials, or rotate credentials implicitly.
5. The rerun does not rewrite existing credentials as a side effect of validation or installation.
6. Credential handling remains restricted to the trusted service context.
7. No secret values reach the agent, prompts, logs, test output, error messages, or reports.

**Challenge the PTY test.** Logging only the prompts the driver answers proves that those prompts were not observed. It does not, by itself, prove that existing credential files were not overwritten or altered silently.

Determine whether the tests establish preservation of existing file contents and metadata using dummy fixture credentials or another non-secret test mechanism. Check the actual code branch for writes, truncation, replacement, ownership changes, permission changes, and reset behavior.

Exercise or inspect incomplete-state scenarios. If a required existing credential is missing or invalid, the recovery path must fail closed without silently discarding or replacing the remaining credentials. Require an explicit, separately authorized owner recovery procedure for that condition.

Do not expose actual credential values or credential-derived fingerprints in the review.

**Do not recommend owner bootstrap rerun unless this section passes.**

### F. Persistent-state and account-home audit

Independently verify the implementation's expected canonical paths and the scope of the reported audit.

Review these locations:

- `studio-agent` passwd home.
- `miniapp-studio` passwd home.
- Agent home directory.
- Service home directory.
- systemd `ExecStart` and other path-bearing directives.
- sudoers command path.
- Installed binary and staging destinations.
- OpenCode link/path, where relevant.
- Secrets-file and operators-file path references.
- Socket path and socket-directory configuration.
- Any other PREFIX-derived value persisted into system state.

For each location, classify the evidence as:

- Verified directly from source or tests.
- Verified by existing owner-side metadata evidence.
- Not yet verified.

Do not turn an owner-reported observation into a claim that you independently inspected the live machine.

Check whether the service account's root-owned `/var/lib/miniapp-studio` home with mode `755` is intentional and operationally safe. Verify whether the service process requires a writable HOME there. Do not assume that changing a passwd home value is behavior-neutral.

### G. Owner repair safety

Review the proposed owner commands:

```
stat -c '%U %a %n' /var/lib/studio-agent /var/lib/miniapp-studio

sudo usermod -d /var/lib/studio-agent studio-agent
sudo usermod -d /var/lib/miniapp-studio miniapp-studio

getent passwd studio-agent miniapp-studio
```

Determine whether this is safe based on the implementation and available evidence.

In particular:

- Confirm the intended home for each account from the actual user-creation logic.
- Confirm the target directories already exist.
- Confirm their ownership and permissions are compatible with each account's actual responsibilities.
- Confirm the service does not rely on content stored under the old recorded home path.
- Confirm `usermod -d` without `-m` is the intended operation and will not move data.
- Identify any required precondition checks missing from the proposed commands.
- Do not execute these commands.

The owner must retain control of all privileged repairs. Do not substitute a `chown`, directory move, permission relaxation, or account recreation unless the source proves the proposed repair unsafe and you explain why.

### H. Earlier security and operational invariants

Confirm that the remediation did not regress:

- The control plane's separation from the owner's private configuration directory.
- The correct `miniapp-users` socket group and socket permissions.
- Staged binary installation followed by atomic replacement, avoiding ETXTBSY.
- Secret isolation between the trusted service UID and untrusted agent UID.
- The single fresh-environment policy for agent processes.
- Fail-closed behavior for consequential live mutations.
- P1-4: a terminal or PTY ceremony is not treated as independent human authorization.

Do not reopen unrelated architectural decisions unless you find concrete regression evidence.

## 4. Required review output

Produce a concise but evidence-rich report with these sections.

### 1. Executive verdict

Choose exactly one:

- **GO** — implementation is correct and the owner may perform the two account-home repairs and rerun bootstrap.
- **NO-GO** — a material correctness, security, or credential-preservation defect remains.
- **CONDITIONAL GO** — implementation is acceptable except for explicitly listed owner-side checks that must pass before rerun.

Do not use a vague approval.

### 2. Findings

Use severity levels:

- P0: critical security or data-loss exposure.
- P1: blocks owner repair or bootstrap rerun.
- P2: material defect or missing evidence that may be bounded without redesign.
- P3: nonblocking issue or improvement.

For every finding include:

- Exact file and line references.
- The violated invariant.
- A concrete failure scenario.
- Why existing tests did not catch it.
- The minimum corrective action and regression test.

Do not invent findings to make the review appear adversarial. A clean result is acceptable when supported by evidence.

### 3. Independent verification matrix

| Area                        | Claim | Evidence inspected or test run | Result | Blocker? |
| --------------------------- | ----- | ------------------------------ | ------ | -------- |
| Normalization               | <br>  | <br>                           | <br>   | <br>     |
| Path construction           | <br>  | <br>                           | <br>   | <br>     |
| Test coverage               | <br>  | <br>                           | <br>   | <br>     |
| Credential preservation     | <br>  | <br>                           | <br>   | <br>     |
| Persistent-state audit      | <br>  | <br>                           | <br>   | <br>     |
| Agent home repair           | <br>  | <br>                           | <br>   | <br>     |
| Service home repair         | <br>  | <br>                           | <br>   | <br>     |
| Earlier security invariants | <br>  | <br>                           | <br>   | <br>     |

### 4. Owner repair decision

State whether the owner may execute the two `usermod -d` commands.

If approved, provide any necessary additional preconditions and the exact post-repair `getent` assertions. Do not execute the commands.

### 5. Bootstrap rerun decision

State separately whether the owner may run:

```
task ops:bootstrap
```

This decision must be based on actual credential-preservation evidence, not merely zero secret prompts or green Go tests.

If not approved, identify the minimum missing proof or fix. Do not ask the owner to reset or recollect credentials.

### 6. Final bounded stop condition

If everything passes, explicitly close this remediation:

- Both account homes are canonical.
- All relevant persisted paths are canonical.
- Auditor remains strict.
- Service starts and the socket is reachable with correct permissions.
- Installation is atomic and clean.
- Existing credentials are preserved.
- Full tests pass.
- P1-4 remains fail-closed.

After that, authorize resumption of the planned Prompt46.1 factory work. No further general hardening phase, architecture rewrite, or scope expansion.

If something fails, prescribe only the minimum root-cause fix within this scope.

## 5. Final instruction

Be skeptical, specific, and evidence-driven.

The implementation report says the work is complete. Your job is to determine whether that claim survives independent scrutiny.

**Do not confuse implementation completion with owner-operation authorization.** A green implementation may still require an explicit owner-side gate. Conversely, do not invent another hardening phase after the defined acceptance criteria have passed.

The goal is to close the bootstrap path-contamination defect decisively, preserve existing credentials, and resume the factory workflow without another cycle of isolated patches.

**One especially important review point:** the existing PTY proof establishes that the rerun does not ask for secrets; the reviewer must independently establish that it also does not silently rewrite existing credentials. That is the distinction that should decide whether the owner gets the rerun GO.