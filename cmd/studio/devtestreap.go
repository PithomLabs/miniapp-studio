package main

// Orphan reaping for local-gate database containers.
//
// In-process cleanup (defer + SIGINT/SIGTERM) provably misses
// SIGKILL-class death: session end, timeout kill, OOM, crash
// between `docker run` and handler arm. This file is the
// out-of-band answer: every gate container carries
// machine-readable owner identity, and every gate run sweeps
// dead owners before starting.
//
// Identity and verdicts live in internal/testlifecycle (the
// one ownership contract shared by every lane — see
// plans/evidence/vision/local-test-lifecycle-contract-v1.md).
// The rule: only a POSITIVELY VERIFIED dead owner is reaped
// in safe mode; unverifiable identity (malformed, EPERM,
// unknown platform, missing boot identity) is kept.
// Debug-retained (keep-labeled) resources are exempt from
// safe mode; explicit --force remains the escape for both.
// Removal is bounded (per-rm timeout) and continue-on-error
// with a full removed/kept/failed account; shutdown is
// two-stage (first signal cancels + backstops, second
// escapes a stuck shutdown). Platforms that cannot verify
// identity degrade to keep-everything (fail safe).

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/PithomLabs/miniapp-studio/internal/testlifecycle"
)

// dockerRunner shells one docker invocation (param, not
// global, so tests inject fakes without touching prod paths).
type dockerRunner func(ctx context.Context, args ...string) ([]byte, error)

// realDockerRunner is the production runner.
func realDockerRunner(ctx context.Context, args ...string) ([]byte, error) {
	return exec.CommandContext(ctx, "docker", args...).CombinedOutput()
}

// Bounded-cleanup budgets (contract §3): no removal hangs
// indefinitely; the sweep as a whole is bounded too.
const (
	// rmTimeout bounds one `docker rm` (child of the sweep ctx).
	rmTimeout = 30 * time.Second
	// sweepTimeout bounds a whole preflight/prune sweep.
	sweepTimeout = 60 * time.Second
)

// runPrune implements `dev test --prune [--force]`: report +
// remove dead-owner containers (safe default), or every
// managed container under explicit --force (live included).
// Never touches non-Studio containers (label boundary).
// Always prints the removed/kept/failed account, including
// on failure (failures are never silently swallowed).
func runPrune(ctx context.Context, force bool) error {
	ctx, cancel := context.WithTimeout(ctx, sweepTimeout)
	defer cancel()
	res, err := sweepManagedOrphans(ctx, realDockerRunner,
		&testlifecycle.SystemProber{}, "", force,
		func(f string, a ...any) { fmt.Printf(f + "\n", a...) })
	fmt.Printf("prune: removed %d, kept %d, failed %d (force=%v)\n",
		len(res.Removed), len(res.Kept), len(res.Failed), force)
	for _, name := range res.Kept {
		fmt.Printf("prune: kept %s\n", name)
	}
	for _, f := range res.Failed {
		fmt.Printf("prune: FAILED %s: %v\n", f.Name, f.Err)
	}
	return err
}

// rmTolerated reports whether an rm failure is benign: the
// target was already gone, which is success for cleanup.
func rmTolerated(out string) bool {
	return strings.Contains(strings.ToLower(out), "no such container")
}

// sweepRm removes one container with a per-removal timeout
// (child of the sweep ctx — a hung daemon cannot stall the
// sweep past rmTimeout per resource). Already-gone targets
// succeed; every other failure is a loud error.
func sweepRm(ctx context.Context, run dockerRunner, name string) error {
	rctx, cancel := context.WithTimeout(ctx, rmTimeout)
	defer cancel()
	out, err := run(rctx, "rm", "-f", name)
	if err != nil {
		if rmTolerated(string(out)) {
			return nil
		}
		return fmt.Errorf("rm %s: %w (%s)", name, err, strings.TrimSpace(string(out)))
	}
	return nil
}

// managedContainer is one labeled container from docker ps.
type managedContainer struct {
	name  string
	pid   string
	start string
	boot  string
	keep  string
}

// listManaged lists gate containers (running AND stopped —
// crashes leave both) via the managed label.
func listManaged(ctx context.Context, run dockerRunner) ([]managedContainer, error) {
	out, err := run(ctx, "ps", "-a",
		"--filter", "label="+testlifecycle.LabelManaged+"=true",
		"--format", "{{.Names}}|{{.Label \""+testlifecycle.LabelPID+"\"}}|{{.Label \""+testlifecycle.LabelStart+"\"}}|{{.Label \""+testlifecycle.LabelBoot+"\"}}|{{.Label \""+testlifecycle.LabelKeep+"\"}}")
	if err != nil {
		return nil, fmt.Errorf("list managed containers: %w (%s)", err, strings.TrimSpace(string(out)))
	}
	var res []managedContainer
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "|", 5)
		for len(parts) < 5 {
			parts = append(parts, "")
		}
		res = append(res, managedContainer{name: parts[0], pid: parts[1], start: parts[2], boot: parts[3], keep: parts[4]})
	}
	return res, nil
}

// sweepManagedOrphans removes dead-owner containers.
// ownName is never removed (self-protection, even under
// force). force=true removes live ones too (explicit
// authorization only — the --force flag). Unverifiable
// identity is kept with a warning (remove only VERIFIED
// orphans). Removal failures never abort the sweep: every
// eligible resource is attempted, each failure is recorded,
// and a nonzero error carrying the full removed/kept/failed
// account is returned. (Only LIST failure aborts — without
// the candidate list there is nothing to attempt.)
func sweepManagedOrphans(ctx context.Context, run dockerRunner, probe testlifecycle.Prober, ownName string, force bool, logf func(string, ...any)) (testlifecycle.SweepResult, error) {
	var res testlifecycle.SweepResult
	containers, err := listManaged(ctx, run)
	if err != nil {
		return res, err
	}
	attempt := func(name, action string) {
		if err := sweepRm(ctx, run, name); err != nil {
			logf("sweep: FAILED %s %s: %v", action, name, err)
			res.Failed = append(res.Failed, testlifecycle.SweepFailure{Name: name, Err: err})
			return
		}
		logf("sweep: %s %s", action, name)
		res.Removed = append(res.Removed, name)
	}
	for _, c := range containers {
		if c.name == ownName {
			res.Kept = append(res.Kept, c.name)
			continue
		}
		// D3: debug-retained resources survive EVERY safe-mode
		// reconciliation (preflight and prune alike), even
		// with a dead owner — that is the point of --keep.
		// Release is explicit: direct rm or --force.
		if !force && c.keep == "true" {
			logf("sweep: keeping %s (debug-retained via keep label)", c.name)
			res.Kept = append(res.Kept, c.name)
			continue
		}
		action := "force-removed"
		if !force {
			switch testlifecycle.ClassifyOwner(probe, c.pid, c.start, c.boot) {
			case testlifecycle.OwnerDead:
				action = fmt.Sprintf("removed orphan (dead owner pid %s)", c.pid)
			case testlifecycle.OwnerLive:
				res.Kept = append(res.Kept, c.name)
				continue
			default:
				logf("sweep: keeping %s (unverifiable owner identity — not a confirmed orphan)", c.name)
				res.Kept = append(res.Kept, c.name)
				continue
			}
		}
		attempt(c.name, action)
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
			return res, sweepErr(res, fmt.Errorf("legacy list: %w", err))
		}
		seen := map[string]bool{ownName: true}
		for _, c := range containers {
			seen[c.name] = true
		}
		for _, name := range strings.Split(strings.TrimSpace(string(out)), "\n") {
			if name == "" || seen[name] {
				continue
			}
			attempt(name, "force-removed legacy")
		}
	}
	if len(res.Failed) > 0 {
		return res, sweepErr(res, nil)
	}
	return res, nil
}

// sweepErr builds the nonzero result for a sweep with
// failures: full removed/kept/failed account, never silent.
func sweepErr(res testlifecycle.SweepResult, extra error) error {
	msg := fmt.Sprintf("sweep: removed %d, kept %d, failed %d",
		len(res.Removed), len(res.Kept), len(res.Failed))
	if len(res.Failed) > 0 {
		msg += fmt.Sprintf(" (first: %s: %v)", res.Failed[0].Name, res.Failed[0].Err)
	}
	if extra != nil {
		return fmt.Errorf("%s; %w", msg, extra)
	}
	return fmt.Errorf("%s", msg)
}

// watchShutdown implements the two-stage signal contract for
// lifecycle-owning commands. First SIGINT/SIGTERM: cancel the
// test context and run the backstop cleanup (so a run stuck
// outside the child wait still reaps promptly). Second signal
// during shutdown: abandon cleanup via exit (the documented,
// effective escape from a stuck shutdown — production passes
// os.Exit; the orphan reconciles at the next preflight).
// done closes when the main flow completes cleanup.
func watchShutdown(sigs <-chan os.Signal, cancel context.CancelFunc, backstop func(), done <-chan struct{}, exit func(int)) {
	select {
	case <-sigs:
		cancel()
		backstop()
	case <-done:
		return
	}
	select {
	case s := <-sigs:
		code := 130
		if n, ok := s.(syscall.Signal); ok {
			code = 128 + int(n)
		}
		exit(code)
	case <-done:
		return
	}
}

// armShutdown subscribes SIGINT/SIGTERM (buffered for the
// two-stage contract) and starts the watcher. It returns the
// cancellable test context and a shutdown function the main
// flow defers AFTER its cleanup (so a second signal still
// escapes a stuck reap): ordering is the caller's contract.
func armShutdown(backstop func()) (ctx context.Context, shutdown func()) {
	sigCh := make(chan os.Signal, 2)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go watchShutdown(sigCh, cancel, backstop, done, os.Exit)
	return ctx, func() {
		close(done)
		signal.Stop(sigCh)
		cancel()
	}
}
