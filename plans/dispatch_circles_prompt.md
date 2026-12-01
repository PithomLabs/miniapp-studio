# Architect prompt: dispatch failures are whack-a-mole — need a principled writable set

## Latest failure (verbatim journal, job-b3398a564329c4b4)

```
agent-launch: agent failed: EROFS: read-only file system, mkdir '/var/lib/studio-agent/.local'
syscall: "mkdir", errno: -30, code: "EROFS"
Bun v1.4.4 (Linux x64)
```

opencode (Bun runtime) needs `~/.local` (XDG data/cache paths). Same
failure shape as the previous round, one path deeper.

## The chain so far (each fix revealed the next layer)

1. `NoNewPrivileges` vs sudo → systemd template dispatch (architecture).
2. Job dir 2750 under umask 022 → agent can't create result (fixed by
   unit `UMask=0007` + stat assert, chmod removed for CAP_FSETID).
3. `job.json` unreadable → setgid silently stripped by chmod
   (same fix; chmod deleted).
4. Workdir `EROFS` → `ReadWritePaths` gained
   `/var/lib/studio-agent/work` + `/var/lib/studio-agent/.config`.
5. opencode binary unresolvable → symlink into owner home dangled
   (fixed by root-owned copy at `/usr/local/bin/opencode`).
6. NOW: `~/.local` EROFS → Bun XDG paths not in the writable set.

Every fix was correct in isolation, yet each live dispatch finds the
next missing path. The owner accurately reports "going in circles."

## Candidate underlying problem

The agent template unit enumerates writable paths (`ReadWritePaths`)
by guessing what opencode/Bun needs, but the agent runtime's true
write set was never established: XDG data (`~/.local/share`),
cache (`~/.cache`), config (`~/.config`), workdir, plus whatever
else Bun/opencode/Node toolchains touch at runtime (telemetry,
temp, plugin caches). Enumerating them one live failure at a time
is the circle.

Notably, ALL of these live under `/var/lib/studio-agent`, which is
already agent-owned 0700. The per-path enumeration buys nothing
against the threat model (the agent legitimately owns its whole
home tree) while guaranteeing repeated failures.

## Options (for architectural decision)

- (a) Widen the unit to `ReadWritePaths=/var/lib/miniapp-studio/spool
  /var/lib/studio-agent` (whole agent home). Justification: the
  home tree is 0700 agent-owned; confinement still denies the
  service secrets, the owner tree, and the system. One change,
  ends the enumeration.
- (b) Keep enumerating (`~/.local`, `~/.cache`, ...) with a
  runtime-profiled complete list first (strace/profile opencode
  once, enumerate the full set, pin it + test it). More
  least-privilege, but brittle across opencode/Bun upgrades —
  each upgrade risks a new EROFS round.
- (c) Something else the architect prefers.

## Questions

1. Which option: whole-home writable (a), profiled enumeration (b),
   or another boundary?
2. Whatever is chosen: should the live Step 1 loop gain a
   pre-dispatch confinement self-test (e.g. a `--self-test` mode
   where `agent-launch` touches its whole designed write set and
   reports EROFS before opencode runs), so the NEXT missing path
   fails fast with a precise message instead of another
   bootstrap→dispatch→journal round trip?
3. Stop condition: after this fix, is Step 1 retry authorized, or
   should further dispatch attempts wait for a broader review?

## Constraints (unchanged)

- No code/unit changes until authorized; no dispatch retry.
- P1-4 fail-closed; no credential handling; no commits.
- Polkit narrow rule untouched; broker fallback not triggered
  (authorization has succeeded every time — all failures are
  post-start, inside the agent sandbox).
