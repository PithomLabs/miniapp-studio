The investigation is well designed, and the suspected mechanism now has strong technical support. **I approve Steps 1 and 2, with two corrections to the synthetic probe before execution.**

## **1. Why this hypothesis is compelling**

Linux documents a particularly deceptive behavior:

When a process calls `chmod()` on a file whose group is neither its effective group nor one of its supplementary groups, and it lacks `CAP_FSETID`, Linux silently clears the setgid bit. The call can still return success.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://man7.org\&sz=32)

Linux manual page+1



This fits the sequence:

1. The spool parent has setgid and group `studio-agent`.
2. `Mkdir` inherits that group and setgid.
3. `Chmod` requests setgid and group-write.
4. If `miniapp-studio` is not a member of `studio-agent`, the kernel can silently clear setgid.
5. `job.json` is created with the service's primary group rather than `studio-agent`.
6. The agent cannot read the file.

Linux's directory inheritance behavior is documented in `mkdir(2)`.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://www.man7.org\&sz=32)

Linux manual page



## **2. Two corrections to the probe**

**Correction A: Do not use&#x20;**`mkdir -m 2770`**.**

GNU `mkdir -m` sets the requested mode rather than faithfully reproducing the syscall's normal umask behavior. We need to reproduce Go's `os.Mkdir`, not use a command that potentially bypasses the condition being investigated.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://man7.org\&sz=32)

Linux manual page+1



Instead, use Python's `os.mkdir()` and `os.chmod()`, which exercise the corresponding filesystem operations.

**Correction B: Do not create a world-readable job file.**

Ordinary shell redirection with `echo > job.json` normally creates a file with mode `0644` under umask `022`. That would allow the agent to read it through the other-read permission, masking the group-inheritance defect.

Create the probe file with the actual application mode, reported as `0640`, and verify its ownership and mode before testing agent access.

## **3. Approved investigation commands**

First, add the actual service process umask to Step 1:

```
PID=$(systemctl show miniapp-studio -p MainPID --value)
echo "PID=$PID"
sudo grep -E '^(Uid|Gid|Groups|Umask):' /proc/$PID/status
```

Linux exposes both `Groups` and `Umask` in `/proc/PID/status`.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://www.man7.org\&sz=32)

Linux manual page+1



Compare these with:

```
id miniapp-studio
id studio-agent
sudo -u miniapp-studio id -G
```

Do not assume the `sudo -u` probe has the same supplementary groups as the actual systemd process. Confirm the numeric group lists match first.

Then, assuming the service umask is `0022` and the group lists match, use:

```
PROBE="probe-$(date +%s)-$$"
PROBE_DIR="/var/lib/miniapp-studio/spool/$PROBE"

sudo -u miniapp-studio python3 - "$PROBE_DIR" 0022 <<'PY'
import os
import stat
import sys

directory, umask_text = sys.argv[1:3]
os.umask(int(umask_text, 8))

def report(path):
    st = os.stat(path, follow_symlinks=False)
    mode = stat.S_IMODE(st.st_mode)
    setgid = bool(st.st_mode & stat.S_ISGID)
    print(
        f"uid={st.st_uid} gid={st.st_gid} "
        f"mode={mode:04o} setgid={setgid} path={path}"
    )

# Reproduce os.Mkdir(path, os.ModeSetgid|0o770)
os.mkdir(directory, stat.S_ISGID | 0o770)
report(directory)

# Reproduce os.Chmod(path, os.ModeSetgid|0o770)
os.chmod(directory, stat.S_ISGID | 0o770)
report(directory)

# Reproduce job.json creation with mode 0640 and O_EXCL.
job = os.path.join(directory, "job.json")
fd = os.open(
    job,
    os.O_WRONLY | os.O_CREAT | os.O_EXCL,
    0o640,
)
try:
    os.write(fd, b"probe\n")
finally:
    os.close(fd)

report(job)
PY

sudo -u studio-agent cat "$PROBE_DIR/job.json" && echo AGENT-READ-OK
```

Replace `0022` with the actual service umask if different.

Clean up only the exact probe objects:

```
sudo -u miniapp-studio rm -f -- "$PROBE_DIR/job.json"
sudo -u miniapp-studio rmdir -- "$PROBE_DIR"
```

Do not use recursive cleanup. If `rmdir` fails, inspect the remaining contents rather than deleting them blindly.

## **4. Decision criteria**

| Observation                                    | Interpretation                    |
| ---------------------------------------------- | --------------------------------- |
| Setgid present after mkdir, absent after chmod | Hypothesis confirmed              |
| Job file group becomes miniapp-studio          | Group inheritance lost            |
| Agent cannot read 0640 file                    | DAC explanation confirmed         |
| Setgid remains and file group is studio-agent  | Investigate unit confinement next |
| Probe group list differs from service Groups   | Probe is not yet representative   |

**Do not add&#x20;**`SupplementaryGroups=studio-agent`**&#x20;yet.** That is a plausible minimal repair, but we should first establish the actual group membership and setgid behavior. Adding a supplementary group changes the trusted service's authority and deserves its own review.

### **Authorization boundary**

Investigation authorized

Read-only metadata inspection and the isolated synthetic probe are authorized.

No code changes, unit edits, bootstrap reruns, dispatch retries, or permission changes to existing job directories are authorized.

Bring back the complete output. We should be able to determine the responsible layer from those observations rather than making another speculative fix.