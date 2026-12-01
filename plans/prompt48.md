## **Architect's decision: Option C — keep&#x20;**`NoNewPrivileges`**&#x20;and move the UID transition to systemd**

**Do not choose option (a).** Dropping `NoNewPrivileges=yes` to accommodate sudo would weaken the service's security boundary to preserve an implementation detail in the launcher. The narrow sudoers entry is not an equivalent control.

The systemd documentation confirms that `NoNewPrivileges=yes` prevents a service and its descendants from gaining privileges through setuid/setgid executables or file capabilities. It also explicitly distinguishes processes launched through systemd or other IPC services: those operations are outside the caller's process tree and are not blocked by this setting.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://www.freedesktop.org\&sz=32)

freedesktop.org+1



That gives us a better route without weakening the control plane.

### **Recommended design**

Keep the existing trusted service running as `miniapp-studio`, with `NoNewPrivileges=yes`.

Instead of calling `sudo -u studio-agent`, have it request execution through the system service manager:

1. Install a **root-owned, fixed systemd template unit** for agent jobs.
2. That unit specifies `User=studio-agent`, a fixed executable and arguments, a controlled working directory, and its own `NoNewPrivileges=yes`.
3. The control plane submits a generated, validated job ID—not an arbitrary command, executable path, or environment—to the manager.
4. Use a narrowly scoped Polkit authorization to permit only the required start operation for that exact agent unit. Do not grant general systemd management permissions.
5. The agent process runs under `studio-agent`; its outputs and completion status return through the existing trusted job/result boundary.

Systemd supports running services under a specified UID, and its manager handles the identity transition. Starting and stopping units requires the `org.freedesktop.systemd1.manage-units` authorization, which must be restricted rather than granted broadly.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://www.freedesktop.org\&sz=32)

freedesktop.org+2



**Intended security boundary**

**Trusted Studio control plane**

miniapp-studio UID · NoNewPrivileges=yes · secrets remain service-side

Authenticated, fixed job request

**systemd manager / narrowly scoped authorization**

Starts only the preinstalled agent unit

Fixed unit configuration

**Unprivileged agent process**

studio-agent UID · NoNewPrivileges=yes · no service secrets

Do not use unrestricted `systemd-run` arguments or grant permission to create arbitrary transient units. The fixed unit is important: the control plane must not be able to ask PID 1 to run an arbitrary executable as root or another privileged user.

### **Mandatory constraints and tests**

Before implementation is authorized, require a design amendment covering:

- Polkit must authorize only the fixed agent unit and necessary operations. Verify that the installed version supports exact unit-and-verb restrictions. If it cannot, **do not broaden authorization**.
- No arbitrary commands, unit properties, environment injection, or caller-selected executable paths.
- Validate job IDs and prevent path traversal, symlink substitution, replay, and job collisions.
- Keep the service-owned proxy credential completely outside the agent's readable files and environment.
- Preserve bounded output, timeout, cancellation, and process-tree cleanup.
- Confirm the launched process's UID, GID, `NoNewPrivs`, capabilities, and environment independently.
- Test that the agent cannot read service secrets and cannot start arbitrary systemd units.
- Remove the old sudo launcher permission only after the replacement passes end-to-end tests.

If the installed Polkit implementation cannot enforce the required narrow authorization, the fallback is a dedicated, minimal root-owned launcher broker with a Unix socket, `SO_PEERCRED`, a fixed typed protocol, and immediate privilege dropping. That is preferable to weakening the control plane.

### **The GitHub connector is a separate blocker**

The 401 is an authentication failure from the Connectors API. It does not establish whether the token is expired, invalid, incorrectly scoped, or of the wrong type. The owner must verify and rotate the service-held Fly credential using the actual approved rotation procedure. Do not expose it to the agent, reset the other credentials, or guess a bootstrap command.

### **Current authorization state**

| Item                                    | Decision                                       |
| --------------------------------------- | ---------------------------------------------- |
| `NoNewPrivileges=yes`                   | Retain                                         |
| Existing sudo-based dispatch            | Blocked; replace                               |
| Fixed systemd agent launcher            | Preferred architecture                         |
| Root-owned broker                       | Fallback only                                  |
| Live model generation                   | Blocked pending dispatch repair                |
| GitHub connector                        | Unverified pending credential repair           |
| Fixture-backed Investigator development | May proceed, with explicit unverified labeling |

**Bounded objective:** prove the trusted service can dispatch an unprivileged agent without acquiring new privileges, then complete the read-only connector check. No weakening of the existing secret boundary or P1-4.

The next coding-agent task should be a design-and-implementation plan for this specific dispatch replacement, with no privileged changes or live calls until separately authorized.