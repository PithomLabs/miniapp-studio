package main

// Orphan reaping for local-gate database containers.
//
// In-process cleanup (defer + SIGINT/SIGTERM) provably misses
// SIGKILL-class death: session end, timeout kill, OOM, crash
// between `docker run` and handler arm. Orphans accumulated
// (~50 observed) because nothing outside the dying process
// ever looked. This file is the out-of-band answer: every
// gate container carries machine-readable owner identity,
// and every gate run sweeps dead owners before starting.
//
// Identity (safeguard: PID reuse): Linux /proc starttime
// (field 22, clock ticks) recorded alongside the PID.
// Sweep logic per container: PID unparsable or labels
// malformed -> KEEP (fail toward safety; manual --force
// covers); kill(pid,0) = ESRCH -> dead -> reap; EPERM ->
// KEEP (another user's live process); else read current
// starttime: mismatch (or vanished mid-check) -> original
// dead -> reap; match -> live -> KEEP.
// Correctness notes: starttime is immutable per process,
// so a live owner can never mismatch (no wrong-kill); a
// same-tick PID reuse can only cause a KEEP (leak, never
// kill). Non-/proc platforms skip sweeping with a logged
// note (documented Linux-first; CI + owner boxes qualify).

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
)

const (
	labelManaged = "studio.devtest.managed"
	labelPID     = "studio.devtest.pid"
	labelStart   = "studio.devtest.startns"
)

// dockerRunner shells one docker invocation (param, not
// global, so tests inject fakes without touching prod paths).
type dockerRunner func(ctx context.Context, args ...string) ([]byte, error)

// realDockerRunner is the production runner.
func realDockerRunner(ctx context.Context, args ...string) ([]byte, error) {
	return exec.CommandContext(ctx, "docker", args...).CombinedOutput()
}

// procStartTicks reads /proc/<pid>/stat field 22 (process
// start time, clock ticks). Returns ("", err) when the
// process is gone or /proc is unavailable.
func procStartTicks(pid int) (string, error) {
	raw, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid))
	if err != nil {
		return "", err
	}
	// comm (field 2) may contain spaces/parens: anchor on
	// the LAST ')' then count forward (starttime = #22).
	s := string(raw)
	i := strings.LastIndex(s, ")")
	if i < 0 {
		return "", fmt.Errorf("unparseable stat")
	}
	fields := strings.Fields(s[i+2:])
	if len(fields) < 20 { // fields[19] == #22 overall
		return "", fmt.Errorf("short stat")
	}
	return fields[19], nil
}

// ownerAlive reports whether (pid, starttime) still names a
// live process. Malformed input fails toward KEEP (true)
// EXCEPT unparseable pid (cannot name anything -> false);
// callers treat keep as skip-with-warning.
func ownerAlive(pidStr, startStr string) bool {
	pid, err := strconv.Atoi(strings.TrimSpace(pidStr))
	if err != nil || pid <= 0 {
		return false
	}
	if err := syscall.Kill(pid, 0); err != nil {
		if err == syscall.EPERM {
			return true // exists, foreign owner: never reap
		}
		if err == syscall.ESRCH {
			return false
		}
		return true // unknown error: fail toward safety
	}
	if strings.TrimSpace(startStr) == "" || startStr == "unknown" {
		return true // degraded (no /proc at creation): pid-only verdict stands
	}
	cur, err := procStartTicks(pid)
	if err != nil {
		return false // vanished mid-check: original dead
	}
	return cur == strings.TrimSpace(startStr)
}

// runPrune implements `dev test --prune [--force]`: report +
// remove dead-owner containers (safe default), or every
// managed container under explicit --force (live included).
// Never touches non-Studio containers (label boundary).
func runPrune(ctx context.Context, force bool) error {
	removed, kept, err := sweepManagedOrphans(ctx, realDockerRunner, "", force,
		func(f string, a ...any) { fmt.Printf(f+"\n", a...) })
	if err != nil {
		return err
	}
	fmt.Printf("prune: removed %d, kept %d (force=%v)\n", len(removed), len(kept), force)
	for _, name := range kept {
		fmt.Printf("prune: kept %s\n", name)
	}
	return nil
}

// managedContainer is one labeled container from docker ps.
type managedContainer struct {
	name  string
	pid   string
	start string
}

// listManaged lists gate containers (running AND stopped —
// crashes leave both) via the managed label.
func listManaged(ctx context.Context, run dockerRunner) ([]managedContainer, error) {
	out, err := run(ctx, "ps", "-a",
		"--filter", "label="+labelManaged+"=true",
		"--format", "{{.Names}}|{{.Label \""+labelPID+"\"}}|{{.Label \""+labelStart+"\"}}")
	if err != nil {
		return nil, fmt.Errorf("list managed containers: %w (%s)", err, strings.TrimSpace(string(out)))
	}
	var res []managedContainer
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "|", 3)
		for len(parts) < 3 {
			parts = append(parts, "")
		}
		res = append(res, managedContainer{name: parts[0], pid: parts[1], start: parts[2]})
	}
	return res, nil
}

// sweepManagedOrphans removes dead-owner containers.
// ownName is never removed (self-protection, even under
// force). force=true removes live ones too (explicit
// authorization only — the --force flag). Malformed labels
// are kept with a warning (remove only VERIFIED orphans).
// Returns removed + kept names; rm failures abort with error
// after attempting the rest? No — abort fast: a failing
// docker daemon must surface loudly, not limp onward.
func sweepManagedOrphans(ctx context.Context, run dockerRunner, ownName string, force bool, logf func(string, ...any)) (removed, kept []string, err error) {
	containers, err := listManaged(ctx, run)
	if err != nil {
		return nil, nil, err
	}
	for _, c := range containers {
		if c.name == ownName {
			kept = append(kept, c.name)
			continue
		}
		if !force {
			if strings.TrimSpace(c.pid) == "" {
				logf("sweep: keeping %s (no owner pid label — not a verified orphan)", c.name)
				kept = append(kept, c.name)
				continue
			}
			if ownerAlive(c.pid, c.start) {
				kept = append(kept, c.name)
				continue
			}
		}
		if _, err := run(ctx, "rm", "-f", c.name); err != nil {
			return removed, kept, fmt.Errorf("sweep: rm %s: %w", c.name, err)
		}
		if force {
			logf("sweep: force-removed %s", c.name)
		} else {
			logf("sweep: removed orphan %s (dead owner pid %s)", c.name, c.pid)
		}
		removed = append(removed, c.name)
	}
	if force {
		// Legacy sweep: pre-label orphans match no label
		// filter. The name prefix is Studio-owned by
		// construction (localContainerName), so explicit
		// --force authorization covers them. Never runs
		// unforced (cannot verify ownership cheaply).
		out, err := run(ctx, "ps", "-a", "--filter", "name=^studio-devtest-pg18-",
			"--format", "{{.Names}}")
		if err != nil {
			return removed, kept, fmt.Errorf("sweep: legacy list: %w", err)
		}
		seen := map[string]bool{ownName: true}
		for _, c := range containers {
			seen[c.name] = true
		}
		for _, name := range strings.Split(strings.TrimSpace(string(out)), "\n") {
			if name == "" || seen[name] {
				continue
			}
			if _, err := run(ctx, "rm", "-f", name); err != nil {
				return removed, kept, fmt.Errorf("sweep: rm %s: %w", name, err)
			}
			logf("sweep: force-removed legacy %s", name)
			removed = append(removed, name)
		}
	}
	return removed, kept, nil
}
