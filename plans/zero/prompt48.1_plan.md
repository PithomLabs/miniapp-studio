I see a potentially important explanation. **The second failure may actually be caused by the new&#x20;**`os.Chmod`**&#x20;call silently clearing the setgid bit.** That would explain why the directory became more permissive but the agent can no longer read `job.json`.

This is a Linux permission behavior worth investigating before blaming systemd confinement.

## **1. The suspected defect**

Linux `chmod(2)` has a subtle rule: when the calling process lacks `CAP_FSETID` and the file's group is neither its effective group nor one of its supplementary groups, the kernel silently clears the setgid bit. The call can still return success.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://man7.org\&sz=32)

Linux manual page+1



Consider this sequence:

1. `miniapp-studio` creates the job directory under the setgid spool root.
2. The new directory inherits group `studio-agent`.
3. `miniapp-studio` calls `os.Chmod(dir, os.ModeSetgid | 0o770)`.
4. But `miniapp-studio` is not a member of `studio-agent`.
5. Linux silently clears setgid.
6. `job.json` is subsequently created with the service's effective group instead of `studio-agent`.
7. The agent cannot read it.

**What the two attempts may have produced**

Attempt 1 — setgid retained, insufficient group-write

Directory: `2750 miniapp-studio:studio-agent`

Agent can read job.json but cannot create result.json.

Attempt 2 — group-write restored, setgid lost

Directory: `0770 miniapp-studio:studio-agent`

Directory is writable, but job.json may inherit the wrong group. Agent cannot read it.

This is a hypothesis, not yet a confirmed diagnosis. But it fits the observed change remarkably well.

## **2. First collect these read-only facts**

Please run:

```
id miniapp-studio
id studio-agent

stat -c '%U %G %a %A %n' \
  /var/lib/miniapp-studio/spool

sudo find /var/lib/miniapp-studio/spool \
  -mindepth 1 -maxdepth 2 \
  -printf '%M %u:%g %p\n'
```

For the failed job, if it remains:

```
sudo stat -c '%U %G %a %A %n' \
  /var/lib/miniapp-studio/spool/job-*/ \
  /var/lib/miniapp-studio/spool/job-*/job.json
```

The critical things to establish are:

- Does `miniapp-studio` belong to `studio-agent`?
- Does the actual job directory retain setgid (`drwxrws---`)?
- What group owns `job.json`?

Do not retry the dispatch.

## **3. One correction to the proposed synthetic probe**

Your proposed probe explicitly uses root to `chown` the directory and file to `studio-agent`. That bypasses the suspected behavior. Root has the privilege to preserve setgid, so a successful result would not prove that the real service process can do the same.

The better reproduction is to execute the `mkdir → chmod → create job.json` sequence as `miniapp-studio`, with its actual supplementary groups. Inspect the directory immediately after chmod and the file immediately after creation.

Also, use a unique probe directory and remove only that exact directory after verification. Do not blindly delete a potentially pre-existing `probe-test`.

## **4. If the hypothesis is confirmed**

The likely minimal correction is to ensure the trusted control-plane service has `studio-agent` as a supplementary group, using systemd's `SupplementaryGroups=` directive.

That would allow it to retain the setgid bit on directories owned by its own UID but belonging to the agent group.

We should verify the actual service process's `Groups:` field in `/proc/<pid>/status` before choosing that fix. Do not change the unit yet.

Systemd's `ReadWritePaths=` and `ProtectSystem=` affect filesystem access through the service's mount namespace, but they do not override ordinary ownership and permission checks.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://www.freedesktop.org\&sz=32)

freedesktop.org+1



**My recommendation: investigate group inheritance first, confinement second.** We may have found the second-order defect introduced by the previous fix. No more code changes or live dispatch until the metadata establishes which layer is failing.