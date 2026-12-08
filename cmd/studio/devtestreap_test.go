package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/PithomLabs/miniapp-studio/internal/testlifecycle"
	"github.com/PithomLabs/miniapp-studio/testdb"
)

// fakeDocker serves canned `docker ps` outputs (one per call,
// in order — an unexpected extra call fails loudly) and
// records rm targets + every argv (pins filter/rm shapes).
// rmErrs overrides rmErr per name; rmCtxs records each rm
// context (pins the per-removal deadline).
type fakeDocker struct {
	psOuts     []string
	psErr      error
	rmCalls    []string
	rmCtxs     []context.Context
	rmErr      error
	rmErrs     map[string]error
	inspectOut string
	inspectErr error
	argvLog    [][]string
}

func (f *fakeDocker) run(ctx context.Context, args ...string) ([]byte, error) {
	f.argvLog = append(f.argvLog, args)
	if len(args) > 0 && args[0] == "ps" {
		if len(f.psOuts) == 0 {
			return nil, errors.New("unexpected docker ps call")
		}
		out := f.psOuts[0]
		f.psOuts = f.psOuts[1:]
		return []byte(out), f.psErr
	}
	if len(args) > 0 && args[0] == "inspect" {
		return []byte(f.inspectOut), f.inspectErr
	}
	if len(args) == 3 && args[0] == "rm" && args[1] == "-f" {
		f.rmCalls = append(f.rmCalls, args[2])
		f.rmCtxs = append(f.rmCtxs, ctx)
		if err, ok := f.rmErrs[args[2]]; ok {
			return nil, err
		}
		return nil, f.rmErr
	}
	return nil, fmt.Errorf("unexpected docker argv: %v", args)
}

func (f *fakeDocker) sawSubstr(ss ...string) bool {
outer:
	for _, argv := range f.argvLog {
		joined := strings.Join(argv, " ")
		for _, want := range ss {
			if !strings.Contains(joined, want) {
				continue outer
			}
		}
		return true
	}
	return false
}

func discardLog(string, ...any) {}

// TestCanonicalImagePinned pins the digest form (mutable tags
// forbidden — refresh by resolving a new digest deliberately).
func TestCanonicalImagePinned(t *testing.T) {
	parts := strings.SplitN(localPGImage, "@sha256:", 2)
	if len(parts) != 2 || len(parts[1]) != 64 {
		t.Fatalf("localPGImage = %q (want repo@sha256:<64hex>)", localPGImage)
	}
}

// selfIdentity reads the test process's full identity triple
// for crafting live-owner fixture lines (skips where the
// platform cannot verify — fail-safe mode, nothing to prove).
func selfIdentity(t *testing.T) (pid, start, boot string) {
	t.Helper()
	var probe testlifecycle.SystemProber
	if !probe.CanVerify() {
		t.Skip("platform cannot verify identity (fail-safe mode)")
	}
	self := os.Getpid()
	start, err := probe.StartTicks(self)
	if err != nil {
		t.Fatalf("own starttime: %v", err)
	}
	bootID, err2 := probe.BootID()
	if err2 != nil {
		t.Fatalf("boot id: %v", err2)
	}
	return strconv.Itoa(self), start, bootID
}

func TestSweepDeadRemovedLiveKept(t *testing.T) {
	pid, start, boot := selfIdentity(t)
	selfName := fmt.Sprintf("studio-devtest-pg18-%s", pid)
	fake := &fakeDocker{psOuts: []string{strings.Join([]string{
		"studio-devtest-pg18-2147483647|2147483647|99999|boot-x|", // dead owner -> remove
		fmt.Sprintf("%s|%s|%s|%s|", selfName, pid, start, boot),   // live self -> keep
		fmt.Sprintf("%s-dup|%s|0|%s|", selfName, pid, boot),       // recycled pid (bad start) -> remove
		fmt.Sprintf("%s-noboot|%s|%s||", selfName, pid, start),    // live pid, no boot -> keep (D2)
		"studio-devtest-pg18-9||||",                               // malformed labels -> keep + warn
		"studio-devtest-pg18-k|2147483647|1|b|true",               // keep-labeled dead -> keep (D3)
	}, "\n")}}
	res, err := sweepManagedOrphans(context.Background(), fake.run,
		&testlifecycle.SystemProber{}, "studio-devtest-pg18-1", false, discardLog)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Removed) != 2 || res.Removed[0] != "studio-devtest-pg18-2147483647" || res.Removed[1] != selfName+"-dup" {
		t.Fatalf("removed = %v (want the dead + recycled pair)", res.Removed)
	}
	if len(res.Kept) != 4 {
		t.Fatalf("kept = %v (want live self + noboot + malformed + keep-labeled)", res.Kept)
	}
	// The label filter is the non-Studio safety boundary: pin it.
	if !fake.sawSubstr("ps", "label="+testlifecycle.LabelManaged+"=true") {
		t.Fatalf("sweep listed without the managed-label filter: %v", fake.argvLog)
	}
}

func TestSweepSkipsOwnContainer(t *testing.T) {
	fake := &fakeDocker{psOuts: []string{"mine|1|2|3|\n", ""}}
	res, err := sweepManagedOrphans(context.Background(), fake.run,
		&testlifecycle.SystemProber{}, "mine", true, discardLog)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Removed) != 0 || len(res.Kept) != 1 {
		t.Fatalf("own container not protected under force: removed=%v kept=%v", res.Removed, res.Kept)
	}
}

func TestSweepForceRemovesLiveAndLegacy(t *testing.T) {
	pid, start, boot := selfIdentity(t)
	// Force ignores the keep exemption (explicit release path).
	live := fmt.Sprintf("live|%s|%s|%s|\nkept|%s|%s|%s|true\n", pid, start, boot, pid, start, boot)
	fake := &fakeDocker{psOuts: []string{live, "studio-devtest-pg18-old\n"}}
	res, err := sweepManagedOrphans(context.Background(), fake.run,
		&testlifecycle.SystemProber{}, "mine", true, discardLog)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Removed) != 3 || res.Removed[0] != "live" || res.Removed[1] != "kept" || res.Removed[2] != "studio-devtest-pg18-old" {
		t.Fatalf("removed = %v (want live + keep-labeled + legacy)", res.Removed)
	}
	if len(res.Kept) != 0 {
		t.Fatalf("kept = %v (want none under force)", res.Kept)
	}
	if !fake.sawSubstr("name=^studio-devtest-pg18-") {
		t.Fatalf("legacy prefix pass missing: %v", fake.argvLog)
	}
}

func TestSweepRmFailureSurfaces(t *testing.T) {
	fake := &fakeDocker{
		psOuts: []string{"dead|2147483647|1|b|\n"},
		rmErr:  errors.New("daemon exploded"),
	}
	res, err := sweepManagedOrphans(context.Background(), fake.run,
		&testlifecycle.SystemProber{}, "mine", false, discardLog)
	if err == nil || !strings.Contains(err.Error(), "daemon exploded") {
		t.Fatalf("rm failure swallowed: %v", err)
	}
	if len(res.Failed) != 1 || res.Failed[0].Name != "dead" {
		t.Fatalf("failed account = %+v (want the dead container)", res.Failed)
	}
	if !strings.Contains(err.Error(), "removed 0, kept 0, failed 1") {
		t.Fatalf("error lacks the full account: %v", err)
	}
}

// TestSweepReapsEveryLane pins lane-agnostic reconciliation:
// one dead-owner container per active lane label — the sweep
// matches the managed label, never lane names, so every lane
// that emits the schema is covered with no per-lane code.
func TestSweepReapsEveryLane(t *testing.T) {
	lanes := []string{"devtest", "validate", "sandbox-runner", "migratedb", "pgprobe", "runtime-sh", "sos"}
	var lines []string
	for _, lane := range lanes {
		lines = append(lines, fmt.Sprintf("corpse-%s|2147483647|1|b|", lane))
	}
	fake := &fakeDocker{psOuts: []string{strings.Join(lines, "\n") + "\n"}}
	res, err := sweepManagedOrphans(context.Background(), fake.run,
		&testlifecycle.SystemProber{}, "mine", false, discardLog)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Removed) != len(lanes) {
		t.Fatalf("removed = %v (want one corpse per lane: %v)", res.Removed, lanes)
	}
}

// TestSweepRmFailureContinues pins continue-on-error: N
// orphans with rm#1 failing still attempt #2..N, and the
// result reports all three lists.
func TestSweepRmFailureContinues(t *testing.T) {
	fake := &fakeDocker{
		psOuts: []string{"d1|2147483647|1|b|\nd2|2147483647|1|b|\nd3|2147483647|1|b|\n"},
		rmErrs: map[string]error{"d1": errors.New("stuck")},
	}
	res, err := sweepManagedOrphans(context.Background(), fake.run,
		&testlifecycle.SystemProber{}, "mine", false, discardLog)
	if err == nil {
		t.Fatal("sweep with a failed removal returned nil (want nonzero)")
	}
	if len(fake.rmCalls) != 3 {
		t.Fatalf("rm attempted %d (want all 3 after first failure)", len(fake.rmCalls))
	}
	if len(res.Removed) != 2 || len(res.Failed) != 1 {
		t.Fatalf("removed=%v failed=%+v (want 2 removed + d1 failed)", res.Removed, res.Failed)
	}
}

// TestSweepRmCarriesDeadline pins bounded removal: every rm
// runs under a per-removal deadline (a hung daemon cannot
// stall the sweep past rmTimeout per resource).
func TestSweepRmCarriesDeadline(t *testing.T) {
	fake := &fakeDocker{psOuts: []string{"d1|2147483647|1|b|\nd2|2147483647|1|b|\n"}}
	if _, err := sweepManagedOrphans(context.Background(), fake.run,
		&testlifecycle.SystemProber{}, "mine", false, discardLog); err != nil {
		t.Fatal(err)
	}
	if len(fake.rmCtxs) != 2 {
		t.Fatalf("rm ctxs recorded = %d (want 2)", len(fake.rmCtxs))
	}
	for i, ctx := range fake.rmCtxs {
		dl, ok := ctx.Deadline()
		if !ok {
			t.Fatalf("rm #%d has no deadline (unbounded removal)", i)
		}
		if left := time.Until(dl); left <= 0 || left > rmTimeout {
			t.Fatalf("rm #%d deadline %v outside (0, rmTimeout]", i, left)
		}
	}
}

// TestVerifyPreRemove pins fail-closed creation (D5): only a
// verified-dead same-named incumbent is removed; live,
// unverifiable, foreign, or uninspectable incumbents refuse
// creation WITHOUT removing anything.
func TestVerifyPreRemove(t *testing.T) {
	pid, start, boot := selfIdentity(t)
	cases := []struct {
		name       string
		inspectOut string
		inspectErr error
		wantErr    string // "" = proceed
		wantRm     bool
	}{
		{"absent proceeds", "Error: No such object: x\n", errors.New("exit status 1"), "", false},
		{"dead managed removed", "/x|true|2147483647|1|b", nil, "", true},
		{"live managed refused", fmt.Sprintf("/x|true|%s|%s|%s", pid, start, boot), nil, "LIVE", false},
		{"unverifiable refused", fmt.Sprintf("/x|true|%s|%s|", pid, start), nil, "UNVERIFIABLE", false},
		{"foreign refused", "/x||123|1|b", nil, "foreign", false},
		{"inspect failure refused", "", errors.New("daemon exploded"), "inspect incumbent", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fake := &fakeDocker{inspectOut: tc.inspectOut, inspectErr: tc.inspectErr}
			err := verifyPreRemove(context.Background(), fake.run,
				&testlifecycle.SystemProber{}, "x")
			if tc.wantErr == "" && err != nil {
				t.Fatalf("proceed case failed: %v", err)
			}
			if tc.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tc.wantErr)) {
				t.Fatalf("err = %v (want containing %q)", err, tc.wantErr)
			}
			if len(fake.rmCalls) != 0 && !tc.wantRm {
				t.Fatalf("rm called on a refusing path: %v", fake.rmCalls)
			}
			if tc.wantRm && len(fake.rmCalls) != 1 {
				t.Fatalf("rm calls = %v (want exactly the dead incumbent)", fake.rmCalls)
			}
		})
	}
}

// TestRmToleratesGone pins the already-gone success rule:
// cleanup of a missing container is success, not failure.
func TestRmToleratesGone(t *testing.T) {
	run := func(_ context.Context, args ...string) ([]byte, error) {
		return []byte("Error response from daemon: No such container: x\n"), errors.New("exit status 1")
	}
	if err := sweepRm(context.Background(), run, "x"); err != nil {
		t.Fatalf("already-gone rm failed cleanup: %v", err)
	}
}

// TestWatchShutdown pins the two-stage signal contract
// without timing luck: first signal cancels + backstops,
// second signal exits with 128+signo, clean done stays quiet.
func TestWatchShutdown(t *testing.T) {
	t.Run("quiet done", func(t *testing.T) {
		sigs := make(chan os.Signal, 2)
		done := make(chan struct{})
		close(done)
		exited := -1
		watchShutdown(sigs, func() { t.Error("cancel on quiet done") },
			func() { t.Error("backstop on quiet done") }, done,
			func(c int) { exited = c })
		if exited != -1 {
			t.Fatalf("exit(%d) on quiet done", exited)
		}
	})
	t.Run("first cancels and backstops", func(t *testing.T) {
		sigs := make(chan os.Signal, 2)
		done := make(chan struct{})
		cancelled, reaped := false, false
		finished := make(chan int, 1)
		go watchShutdown(sigs, func() { cancelled = true },
			func() { reaped = true }, done,
			func(c int) { finished <- c })
		sigs <- syscall.SIGINT
		deadline := time.Now().Add(5 * time.Second)
		for !cancelled || !reaped {
			if time.Now().After(deadline) {
				t.Fatal("first signal did not cancel+backstop")
			}
			time.Sleep(time.Millisecond)
		}
		close(done) // clean finish after the first signal: no exit
		select {
		case c := <-finished:
			t.Fatalf("exit(%d) after clean done", c)
		case <-time.After(100 * time.Millisecond):
		}
	})
	t.Run("second escapes", func(t *testing.T) {
		for sig, want := range map[os.Signal]int{syscall.SIGINT: 130, syscall.SIGTERM: 143} {
			sigs := make(chan os.Signal, 2)
			done := make(chan struct{})
			defer close(done)
			finished := make(chan int, 1)
			go watchShutdown(sigs, func() {}, func() {}, done,
				func(c int) { finished <- c })
			sigs <- sig
			sigs <- sig
			select {
			case c := <-finished:
				if c != want {
					t.Fatalf("second %v exited %d (want %d)", sig, c, want)
				}
			case <-time.After(5 * time.Second):
				t.Fatalf("second %v never escaped", sig)
			}
		}
	})
}

func TestSweepListFailureSurfaces(t *testing.T) {
	fake := &fakeDocker{psErr: errors.New("daemon down")}
	_, err := sweepManagedOrphans(context.Background(), fake.run,
		&testlifecycle.SystemProber{}, "mine", false, discardLog)
	if err == nil {
		t.Fatal("list failure swallowed (want loud abort)")
	}
}

// TestDevTestReapsSigkilledOrphan is the mandated SIGKILL
// regression test: a real `dev test` run is SIGKILLed
// mid-flight (in-process reaping cannot run), then the
// out-of-band sweep must remove its orphaned container
// while keeping a live-marked one. Local-gate-only (needs
// docker + binding); allowlisted skip elsewhere.
func TestDevTestReapsSigkilledOrphan(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("needs Linux process groups + /proc")
	}
	if strings.TrimSpace(os.Getenv(testdb.LocalBindingEnv)) == "" {
		t.Skip("needs local gate binding (SIGKILL regression needs real orchestration)")
	}
	if _, err := exec.LookPath("docker"); err != nil {
		t.Skip("needs docker daemon")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	root, err := repoRoot()
	if err != nil {
		t.Fatal(err)
	}
	evDir := t.TempDir() // victim evidence stays out of the repo
	// Build once, exec the binary directly: `go run` wraps the
	// real process (wrapper pid != container-name pid), which
	// would make the victim unfindable by name.
	victimBin := filepath.Join(t.TempDir(), "studio-victim")
	build := exec.CommandContext(ctx, "go", "build", "-o", victimBin, "./cmd/studio")
	build.Dir = root // tests run with CWD=package dir, not repo root
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build victim: %v (%s)", err, strings.TrimSpace(string(out)))
	}
	victim := exec.CommandContext(ctx, victimBin, "dev", "test",
		"--pkgs", "./testdb/...", "--evidence-dir", evDir)
	victim.Dir = root
	victim.Env = os.Environ()
	victim.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	victim.Stdout, victim.Stderr = io.Discard, io.Discard
	if err := victim.Start(); err != nil {
		t.Fatal(err)
	}
	victimPID := victim.Process.Pid
	// Discovery by owner-pid label (gate names carry a random
	// suffix since D5 — the pid label is the stable handle).
	ownedBy := func(pid int) string {
		out, _ := exec.CommandContext(ctx, "docker", "ps", "-a",
			"--filter", "label="+testlifecycle.LabelManaged+"=true",
			"--filter", fmt.Sprintf("label=%s=%d", testlifecycle.LabelPID, pid),
			"--format", "{{.Names}}").CombinedOutput()
		return strings.TrimSpace(string(out))
	}
	t.Cleanup(func() {
		_ = syscall.Kill(-victimPID, syscall.SIGKILL)
		_ = victim.Wait()
		for _, name := range strings.Fields(ownedBy(victimPID)) {
			exec.Command("docker", "rm", "-f", name).Run()
		}
	})
	// Wait for the victim's container (proves the kill lands
	// mid-run, after creation, before any reaping).
	victimName := ""
	deadline := time.Now().Add(2 * time.Minute)
	for victimName == "" {
		if time.Now().After(deadline) {
			t.Fatal("victim never created its container (flaky setup?)")
		}
		select {
		case <-ctx.Done():
			t.Fatal("context done while waiting for victim container")
		case <-time.After(time.Second):
			victimName = ownedBy(victimPID)
		}
	}
	// SIGKILL the whole victim group: deferred reapers and
	// signal handlers CANNOT run. This is the leak vector.
	if err := syscall.Kill(-victimPID, syscall.SIGKILL); err != nil {
		t.Fatalf("kill victim group: %v", err)
	}
	_ = victim.Wait()
	if got := ownedBy(victimPID); !strings.Contains(got, victimName) {
		t.Fatal("victim container missing right after kill (reaped by someone else? test vacuous)")
	}
	// Live marker labeled with OUR OWN full identity: the
	// sweep must keep it (verdict live) while removing the
	// victim (verdict dead).
	self := os.Getpid()
	var selfProbe testlifecycle.SystemProber
	selfStart, err := selfProbe.StartTicks(self)
	if err != nil {
		t.Fatal(err)
	}
	selfBoot, err := selfProbe.BootID()
	if err != nil {
		t.Fatal(err)
	}
	marker := fmt.Sprintf("test-live-marker-%d", self)
	exec.Command("docker", "rm", "-f", marker).Run()
	mk := exec.CommandContext(ctx, "docker", "run", "-d", "--rm",
		"--name", marker,
		"--label", testlifecycle.LabelManaged+"=true",
		"--label", fmt.Sprintf("%s=%d", testlifecycle.LabelPID, self),
		"--label", testlifecycle.LabelStart+"="+selfStart,
		"--label", testlifecycle.LabelBoot+"="+selfBoot,
		localPGImage, "sleep", "300")
	if out, err := mk.CombinedOutput(); err != nil {
		t.Fatalf("marker container: %v (%s)", err, strings.TrimSpace(string(out)))
	}
	t.Cleanup(func() { exec.Command("docker", "rm", "-f", marker).Run() })
	// The actual sweep under test (safe mode, real runner).
	res, err := sweepManagedOrphans(ctx, realDockerRunner,
		&testlifecycle.SystemProber{}, "test-self-never-exists", false, t.Logf)
	if err != nil {
		t.Fatal(err)
	}
	has := func(list []string, want string) bool {
		for _, s := range list {
			if s == want {
				return true
			}
		}
		return false
	}
	if !has(res.Removed, victimName) {
		t.Fatalf("victim orphan NOT reaped: removed=%v kept=%v", res.Removed, res.Kept)
	}
	if !has(res.Kept, marker) {
		t.Fatalf("live marker NOT kept: removed=%v kept=%v", res.Removed, res.Kept)
	}
}

// TestDevTestRedGateReapsContainer is the F1 regression test:
// a failing gate must exit RED (nonzero) with its owned
// container reaped. The old os.Exit path skipped the deferred
// reap and leaked on every red gate. Local-gate-only
// (needs docker + binding); allowlisted skip elsewhere.
func TestDevTestRedGateReapsContainer(t *testing.T) {
	if strings.TrimSpace(os.Getenv(testdb.LocalBindingEnv)) == "" {
		t.Skip("needs local gate binding (red-gate drill needs real orchestration)")
	}
	if _, err := exec.LookPath("docker"); err != nil {
		t.Skip("needs docker daemon")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	root, err := repoRoot()
	if err != nil {
		t.Fatal(err)
	}
	redBin := filepath.Join(t.TempDir(), "studio-red")
	build := exec.CommandContext(ctx, "go", "build", "-o", redBin, "./cmd/studio")
	build.Dir = root // tests run with CWD=package dir, not repo root
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build red-run binary: %v (%s)", err, strings.TrimSpace(string(out)))
	}
	evDir := t.TempDir() // red-run evidence stays out of the repo
	// Nonexistent package: deterministic gate failure with no
	// repo pollution (no deliberately-failing package on disk).
	red := exec.CommandContext(ctx, redBin, "dev", "test",
		"--pkgs", "./does-not-exist-redgate-fixture/", "--evidence-dir", evDir)
	red.Dir = root
	red.Env = os.Environ()
	var redOut strings.Builder
	red.Stdout, red.Stderr = &redOut, &redOut
	if err := red.Start(); err != nil {
		t.Fatal(err)
	}
	redPID := red.Process.Pid
	// The leak under test needs a container to leak: require it
	// to exist mid-run (discovery by owner-pid label, so this
	// holds under any naming scheme).
	listOwned := func() string {
		out, _ := exec.CommandContext(ctx, "docker", "ps", "-a",
			"--filter", "label="+testlifecycle.LabelManaged+"=true",
			"--filter", fmt.Sprintf("label=%s=%d", testlifecycle.LabelPID, redPID),
			"--format", "{{.Names}}").CombinedOutput()
		return strings.TrimSpace(string(out))
	}
	deadline := time.Now().Add(90 * time.Second)
	for listOwned() == "" {
		if time.Now().After(deadline) {
			t.Fatalf("red run never provisioned its container (vacuous):\n%s", redOut.String())
		}
		select {
		case <-ctx.Done():
			t.Fatal("context done while waiting for red-run container")
		case <-time.After(time.Second):
		}
	}
	runErr := red.Wait()
	if runErr == nil {
		t.Fatalf("red run exited 0 (vacuous — failure not induced):\n%s", redOut.String())
	}
	if exit, ok := runErr.(*exec.ExitError); !ok || exit.ExitCode() == 0 {
		t.Fatalf("red run exit not nonzero: %v", runErr)
	}
	// The invariant: red gate, zero owned containers after.
	if owned := listOwned(); owned != "" {
		t.Fatalf("red gate leaked owned container(s): %s", owned)
	}
}

// buildStudioBin builds the real CLI once for subprocess
// lifecycle drills (direct binary: the process pid owns the
// container name, unlike a `go run` wrapper).
func buildStudioBin(t *testing.T, ctx context.Context, root, name string) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), name)
	build := exec.CommandContext(ctx, "go", "build", "-o", bin, "./cmd/studio")
	build.Dir = root // tests run with CWD=package dir, not repo root
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build %s: %v (%s)", name, err, strings.TrimSpace(string(out)))
	}
	return bin
}

// ownedByPID lists managed containers owned by one pid (the
// naming-scheme-agnostic handle for lifecycle drills).
func ownedByPID(ctx context.Context, pid int) string {
	out, _ := exec.CommandContext(ctx, "docker", "ps", "-a",
		"--filter", "label="+testlifecycle.LabelManaged+"=true",
		"--filter", fmt.Sprintf("label=%s=%d", testlifecycle.LabelPID, pid),
		"--format", "{{.Names}}").CombinedOutput()
	return strings.TrimSpace(string(out))
}

// TestDevTestKeepSurvivesSafeReconciliation is the D3 live
// proof: a --keep run retains its container; safe-mode
// reconciliation (the same sweep preflight runs) preserves
// it; explicit removal releases it. (Force-overrides-keep is
// pinned at fake level — a live --force inside this gate
// would remove the gate's own database.) Local-gate-only.
func TestDevTestKeepSurvivesSafeReconciliation(t *testing.T) {
	if strings.TrimSpace(os.Getenv(testdb.LocalBindingEnv)) == "" {
		t.Skip("needs local gate binding (keep drill needs real orchestration)")
	}
	if _, err := exec.LookPath("docker"); err != nil {
		t.Skip("needs docker daemon")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	root, err := repoRoot()
	if err != nil {
		t.Fatal(err)
	}
	bin := buildStudioBin(t, ctx, root, "studio-keep")
	keep := exec.CommandContext(ctx, bin, "dev", "test",
		"--keep", "--pkgs", "./testdb/...", "--evidence-dir", t.TempDir())
	keep.Dir = root
	keep.Env = os.Environ()
	var keepOut strings.Builder
	keep.Stdout, keep.Stderr = &keepOut, &keepOut
	if err := keep.Start(); err != nil {
		t.Fatal(err)
	}
	keepPID := keep.Process.Pid
	t.Cleanup(func() {
		for _, name := range strings.Fields(ownedByPID(ctx, keepPID)) {
			exec.Command("docker", "rm", "-f", name).Run()
		}
	})
	if err := keep.Wait(); err != nil {
		t.Fatalf("keep run failed (want green + retained): %v\n%s", err, keepOut.String())
	}
	kept := ownedByPID(ctx, keepPID)
	if kept == "" {
		t.Fatalf("keep run left no owned container (retention broken):\n%s", keepOut.String())
	}
	// Safe-mode reconciliation must preserve it (this is the
	// exact sweep preflight runs — same function, same mode).
	prune := exec.CommandContext(ctx, bin, "dev", "test", "--prune")
	prune.Dir = root
	prune.Env = os.Environ()
	if out, err := prune.CombinedOutput(); err != nil {
		t.Fatalf("safe prune failed: %v (%s)", err, strings.TrimSpace(string(out)))
	}
	if again := ownedByPID(ctx, keepPID); again == "" {
		t.Fatal("safe reconciliation removed a debug-retained container (F5)")
	}
	// A subsequent green gate's preflight (the literal F5
	// scenario) must preserve it too.
	green := exec.CommandContext(ctx, bin, "dev", "test",
		"--pkgs", "./testdb/...", "--evidence-dir", t.TempDir())
	green.Dir = root
	green.Env = os.Environ()
	if out, err := green.CombinedOutput(); err != nil {
		t.Fatalf("follow-up green run failed: %v\n%s", err, string(out))
	}
	if again := ownedByPID(ctx, keepPID); again == "" {
		t.Fatal("follow-up preflight removed a debug-retained container (F5)")
	}
	// Explicit release works.
	exec.Command("docker", "rm", "-f", strings.Fields(kept)[0]).Run()
	if left := ownedByPID(ctx, keepPID); left != "" {
		t.Fatalf("explicit rm left residue: %s", left)
	}
}

// TestDevTestCollisionRefusesLive is the live fail-closed
// proof: a gate aimed (via the test-only fixed-name override)
// at a live, differently-owned container must refuse creation
// and preserve the incumbent. Local-gate-only.
func TestDevTestCollisionRefusesLive(t *testing.T) {
	if strings.TrimSpace(os.Getenv(testdb.LocalBindingEnv)) == "" {
		t.Skip("needs local gate binding (collision drill needs real orchestration)")
	}
	if _, err := exec.LookPath("docker"); err != nil {
		t.Skip("needs docker daemon")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	root, err := repoRoot()
	if err != nil {
		t.Fatal(err)
	}
	// Plant: managed container, verdict LIVE, owned by THIS
	// test process — a different owner than the gate below.
	self := os.Getpid()
	var probe testlifecycle.SystemProber
	selfStart, err := probe.StartTicks(self)
	if err != nil {
		t.Fatal(err)
	}
	selfBoot, err := probe.BootID()
	if err != nil {
		t.Fatal(err)
	}
	incumbent := fmt.Sprintf("studio-devtest-collision-%d", self)
	exec.Command("docker", "rm", "-f", incumbent).Run()
	t.Cleanup(func() { exec.Command("docker", "rm", "-f", incumbent).Run() })
	mk := exec.CommandContext(ctx, "docker", "run", "-d", "--rm",
		"--name", incumbent,
		"--label", testlifecycle.LabelManaged+"=true",
		"--label", fmt.Sprintf("%s=%d", testlifecycle.LabelPID, self),
		"--label", testlifecycle.LabelStart+"="+selfStart,
		"--label", testlifecycle.LabelBoot+"="+selfBoot,
		localPGImage, "sleep", "300")
	if out, err := mk.CombinedOutput(); err != nil {
		t.Fatalf("plant incumbent: %v (%s)", err, strings.TrimSpace(string(out)))
	}
	bin := buildStudioBin(t, ctx, root, "studio-collide")
	gate := exec.CommandContext(ctx, bin, "dev", "test",
		"--pkgs", "./testdb/...", "--evidence-dir", t.TempDir())
	gate.Dir = root
	gate.Env = append(os.Environ(), "STUDIO_DEVTEST_FIXED_NAME="+incumbent)
	var gateOut strings.Builder
	gate.Stdout, gate.Stderr = &gateOut, &gateOut
	if err := gate.Start(); err != nil {
		t.Fatal(err)
	}
	gatePID := gate.Process.Pid
	runErr := gate.Wait()
	if runErr == nil {
		t.Fatalf("colliding gate exited 0 (want fail-closed refusal):\n%s", gateOut.String())
	}
	if out := gateOut.String(); !strings.Contains(out, "refusing creation") || !strings.Contains(out, "LIVE") {
		t.Fatalf("refusal lacks the fail-closed account:\n%s", gateOut.String())
	}
	// Incumbent preserved, gate created nothing.
	if out, _ := exec.CommandContext(ctx, "docker", "ps", "--format", "{{.Names}}").CombinedOutput(); !strings.Contains(string(out), incumbent) {
		t.Fatal("live incumbent removed by the colliding gate (wrong-kill)")
	}
	if owned := ownedByPID(ctx, gatePID); owned != "" {
		t.Fatalf("refused gate created container(s): %s", owned)
	}
}

// waitOwned polls until pid owns a managed container (proves
// the drill had a container to reason about — never vacuous)
// or fails after the deadline.
func waitOwned(t *testing.T, ctx context.Context, pid int, what string) string {
	t.Helper()
	deadline := time.Now().Add(2 * time.Minute)
	for {
		if owned := ownedByPID(ctx, pid); owned != "" {
			return owned
		}
		if time.Now().After(deadline) {
			t.Fatalf("%s: no owned container appeared for pid %d (vacuous)", what, pid)
		}
		select {
		case <-ctx.Done():
			t.Fatalf("%s: context done waiting for pid %d container", what, pid)
		case <-time.After(time.Second):
		}
	}
}

// TestDevTestGreenRunLeavesNothing closes the loop: a green
// gate exits 0 with zero owned containers after (mid-run
// presence required — the reap had something to reap).
// Local-gate-only.
func TestDevTestGreenRunLeavesNothing(t *testing.T) {
	if strings.TrimSpace(os.Getenv(testdb.LocalBindingEnv)) == "" {
		t.Skip("needs local gate binding (green drill needs real orchestration)")
	}
	if _, err := exec.LookPath("docker"); err != nil {
		t.Skip("needs docker daemon")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	root, err := repoRoot()
	if err != nil {
		t.Fatal(err)
	}
	bin := buildStudioBin(t, ctx, root, "studio-green")
	green := exec.CommandContext(ctx, bin, "dev", "test",
		"--pkgs", "./testdb/...", "--evidence-dir", t.TempDir())
	green.Dir = root
	green.Env = os.Environ()
	var out strings.Builder
	green.Stdout, green.Stderr = &out, &out
	if err := green.Start(); err != nil {
		t.Fatal(err)
	}
	pid := green.Process.Pid
	waitOwned(t, ctx, pid, "green run")
	if err := green.Wait(); err != nil {
		t.Fatalf("green run failed:\n%s", out.String())
	}
	if owned := ownedByPID(ctx, pid); owned != "" {
		t.Fatalf("green run leaked: %s", owned)
	}
}

// TestDevTestSetupFailureClean proves pre-creation setup
// failure (docker absent from PATH) is a clear nonzero
// failure that creates nothing. Hermetic by design (it needs
// git, never docker or binding) — runs everywhere, no skip.
func TestDevTestSetupFailureClean(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	root, err := repoRoot()
	if err != nil {
		t.Fatal(err)
	}
	bin := buildStudioBin(t, ctx, root, "studio-nodocker")
	git, err := exec.LookPath("git")
	if err != nil {
		t.Skip("needs git (repo discovery)")
	}
	// Restricted PATH: git present (repoRoot works), docker
	// absent (preflight must refuse loudly).
	binDir := t.TempDir()
	if err := os.Symlink(git, filepath.Join(binDir, "git")); err != nil {
		t.Fatal(err)
	}
	drill := exec.CommandContext(ctx, bin, "dev", "test",
		"--pkgs", "./testdb/...", "--evidence-dir", t.TempDir())
	drill.Dir = root
	drill.Env = []string{"PATH=" + binDir}
	var out strings.Builder
	drill.Stdout, drill.Stderr = &out, &out
	if err := drill.Start(); err != nil {
		t.Fatal(err)
	}
	pid := drill.Process.Pid
	runErr := drill.Wait()
	if runErr == nil {
		t.Fatal("dockerless run exited 0 (want clear failure)")
	}
	text := out.String()
	if !strings.Contains(text, "docker not found in PATH") {
		t.Fatalf("failure lacks the clear cause:\n%s", text)
	}
	if strings.Contains(text, "local gate:") {
		t.Fatalf("dockerless run reached the test phase:\n%s", text)
	}
	// Nothing could exist (victim died pre-provision), proven
	// via the TEST's docker (real PATH here), not the victim's.
	if owned := ownedByPID(ctx, pid); owned != "" {
		t.Fatalf("setup failure created container(s): %s", owned)
	}
}

// TestDevTestSigintReapsAndReports proves first-signal graceful
// shutdown live: SIGINT mid-run cancels, cleanup runs and
// reports, the exit is nonzero (interrupted, never green),
// and zero owned containers remain. Linux-only (signal +
// orchestration verification scope). Local-gate-only.
func TestDevTestSigintReapsAndReports(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("needs Linux signal semantics")
	}
	if strings.TrimSpace(os.Getenv(testdb.LocalBindingEnv)) == "" {
		t.Skip("needs local gate binding (signal drill needs real orchestration)")
	}
	if _, err := exec.LookPath("docker"); err != nil {
		t.Skip("needs docker daemon")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Minute)
	defer cancel()
	root, err := repoRoot()
	if err != nil {
		t.Fatal(err)
	}
	bin := buildStudioBin(t, ctx, root, "studio-sigint")
	// Long victim (server suite): the signal window is wide,
	// so delivery lands mid-run deterministically.
	victim := exec.CommandContext(ctx, bin, "dev", "test",
		"--pkgs", "./server/", "--evidence-dir", t.TempDir())
	victim.Dir = root
	victim.Env = os.Environ()
	var out strings.Builder
	victim.Stdout, victim.Stderr = &out, &out
	if err := victim.Start(); err != nil {
		t.Fatal(err)
	}
	pid := victim.Process.Pid
	waitOwned(t, ctx, pid, "signal victim")
	if err := syscall.Kill(pid, syscall.SIGINT); err != nil {
		t.Fatalf("signal victim: %v", err)
	}
	runErr := victim.Wait()
	if runErr == nil {
		t.Fatalf("interrupted run exited 0 (want nonzero):\n%s", out.String())
	}
	if text := out.String(); !strings.Contains(text, "cleanup:") {
		t.Fatalf("interrupted run never reported cleanup:\n%s", text)
	}
	if owned := ownedByPID(ctx, pid); owned != "" {
		t.Fatalf("interrupted run leaked: %s", owned)
	}
}

// TestDevTestConcurrentRunsIsolated proves two simultaneous
// gates neither share nor reap each other's containers: both
// exit 0 and zero owned containers remain for either pid.
// Local-gate-only.
func TestDevTestConcurrentRunsIsolated(t *testing.T) {
	if strings.TrimSpace(os.Getenv(testdb.LocalBindingEnv)) == "" {
		t.Skip("needs local gate binding (concurrency drill needs real orchestration)")
	}
	if _, err := exec.LookPath("docker"); err != nil {
		t.Skip("needs docker daemon")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Minute)
	defer cancel()
	root, err := repoRoot()
	if err != nil {
		t.Fatal(err)
	}
	bin := buildStudioBin(t, ctx, root, "studio-duo")
	start := func() (*exec.Cmd, *strings.Builder) {
		c := exec.CommandContext(ctx, bin, "dev", "test",
			"--pkgs", "./testdb/...", "--evidence-dir", t.TempDir())
		c.Dir = root
		c.Env = os.Environ()
		var b strings.Builder
		c.Stdout, c.Stderr = &b, &b
		if err := c.Start(); err != nil {
			t.Fatal(err)
		}
		return c, &b
	}
	c1, o1 := start()
	c2, o2 := start()
	p1, p2 := c1.Process.Pid, c2.Process.Pid
	waitOwned(t, ctx, p1, "run 1")
	waitOwned(t, ctx, p2, "run 2")
	if owned1, owned2 := ownedByPID(ctx, p1), ownedByPID(ctx, p2); owned1 == "" || owned2 == "" || owned1 == owned2 {
		t.Fatalf("runs share a container identity: %q vs %q", owned1, owned2)
	}
	if err := c1.Wait(); err != nil {
		t.Fatalf("run 1 failed:\n%s", o1.String())
	}
	if err := c2.Wait(); err != nil {
		t.Fatalf("run 2 failed:\n%s", o2.String())
	}
	if owned := ownedByPID(ctx, p1); owned != "" {
		t.Fatalf("run 1 leaked: %s", owned)
	}
	if owned := ownedByPID(ctx, p2); owned != "" {
		t.Fatalf("run 2 leaked: %s", owned)
	}
}

// TestDevTestRepeatedKillsDoNotAccumulate proves the
// next-reconciliation contract under repetition: three
// SIGKILL-interrupted runs (in-process cleanup impossible)
// leave orphans that ONE subsequent green run's preflight
// reaps — zero owned containers for every pid afterward.
// Linux-only (process-group kill). Local-gate-only.
func TestDevTestRepeatedKillsDoNotAccumulate(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("needs Linux process groups")
	}
	if strings.TrimSpace(os.Getenv(testdb.LocalBindingEnv)) == "" {
		t.Skip("needs local gate binding (repetition drill needs real orchestration)")
	}
	if _, err := exec.LookPath("docker"); err != nil {
		t.Skip("needs docker daemon")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Minute)
	defer cancel()
	root, err := repoRoot()
	if err != nil {
		t.Fatal(err)
	}
	bin := buildStudioBin(t, ctx, root, "studio-repkill")
	var pids []int
	t.Cleanup(func() {
		for _, pid := range pids {
			_ = syscall.Kill(-pid, syscall.SIGKILL)
			for _, name := range strings.Fields(ownedByPID(ctx, pid)) {
				exec.Command("docker", "rm", "-f", name).Run()
			}
		}
	})
	for i := 0; i < 3; i++ {
		victim := exec.CommandContext(ctx, bin, "dev", "test",
			"--pkgs", "./testdb/...", "--evidence-dir", t.TempDir())
		victim.Dir = root
		victim.Env = os.Environ()
		victim.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
		victim.Stdout, victim.Stderr = io.Discard, io.Discard
		if err := victim.Start(); err != nil {
			t.Fatal(err)
		}
		pid := victim.Process.Pid
		pids = append(pids, pid)
		waitOwned(t, ctx, pid, fmt.Sprintf("kill victim %d", i))
		if err := syscall.Kill(-pid, syscall.SIGKILL); err != nil {
			t.Fatalf("kill victim %d: %v", i, err)
		}
		_ = victim.Wait()
	}
	// The next reconciliation: one green run reaps all three.
	green := exec.CommandContext(ctx, bin, "dev", "test",
		"--pkgs", "./testdb/...", "--evidence-dir", t.TempDir())
	green.Dir = root
	green.Env = os.Environ()
	var out strings.Builder
	green.Stdout, green.Stderr = &out, &out
	if err := green.Start(); err != nil {
		t.Fatal(err)
	}
	greenPID := green.Process.Pid
	pids = append(pids, greenPID)
	if err := green.Wait(); err != nil {
		t.Fatalf("reconciling run failed:\n%s", out.String())
	}
	for _, pid := range pids {
		if owned := ownedByPID(ctx, pid); owned != "" {
			t.Fatalf("pid %d left residue after reconciliation: %s", pid, owned)
		}
	}
}

// TestCanonicalImageConsistent pins cross-copy image identity:
// the canonical PG18 digest is byte-identical in the Go
// constant, both shell provisioners, and the CI service line.
// Hermetic (repo reads only) — runs everywhere, no skip.
func TestCanonicalImageConsistent(t *testing.T) {
	root, err := repoRoot()
	if err != nil {
		t.Fatal(err)
	}
	digestRe := regexp.MustCompile(`postgres@sha256:[0-9a-f]{64}`)
	pg18files := []string{
		"internal/testlifecycle/testlifecycle.go",
		"scripts/runtime/test-db.sh",
		"scripts/vision/sos-bootstrap.sh",
		".github/workflows/ci.yml",
	}
	seen := map[string]string{}
	for _, rel := range pg18files {
		raw, err := os.ReadFile(filepath.Join(root, rel))
		if err != nil {
			t.Fatal(err)
		}
		found := digestRe.FindAllString(string(raw), -1)
		if len(found) == 0 {
			t.Fatalf("%s: no PG18 digest (unpinned copy)", rel)
		}
		for _, d := range found {
			seen[d] = rel
		}
	}
	if len(seen) != 1 {
		t.Fatalf("PG18 digest copies diverge: %v", seen)
	}
	for d := range seen {
		if d != testlifecycle.PostgresImage {
			t.Fatalf("on-disk digest %s != const %s", d, testlifecycle.PostgresImage)
		}
	}
	// PG16 probe: pinned, valid form, and NOT the PG18 digest.
	probeRaw, err := os.ReadFile(filepath.Join(root, "testdb/local_live_test.go"))
	if err != nil {
		t.Fatal(err)
	}
	probeFound := digestRe.FindAllString(string(probeRaw), -1)
	if len(probeFound) != 1 {
		t.Fatalf("pgprobe digests = %v (want exactly one)", probeFound)
	}
	if probeFound[0] == testlifecycle.PostgresImage {
		t.Fatal("pgprobe digest equals PG18 (negative control broken)")
	}
	// Go sandbox: pinned digest form.
	goRaw, err := os.ReadFile(filepath.Join(root, "server/validate.go"))
	if err != nil {
		t.Fatal(err)
	}
	if found := regexp.MustCompile(`golang@sha256:[0-9a-f]{64}`).FindAllString(string(goRaw), -1); len(found) != 1 {
		t.Fatalf("sandbox digests = %v (want exactly one)", found)
	}
}
