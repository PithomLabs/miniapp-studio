package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/PithomLabs/miniapp-studio/testdb"
)

// fakeDocker serves canned `docker ps` outputs (one per call,
// in order — an unexpected extra call fails loudly) and
// records rm targets + every argv (pins filter/rm shapes).
type fakeDocker struct {
	psOuts  []string
	psErr   error
	rmCalls []string
	rmErr   error
	argvLog [][]string
}

func (f *fakeDocker) run(_ context.Context, args ...string) ([]byte, error) {
	f.argvLog = append(f.argvLog, args)
	if len(args) > 0 && args[0] == "ps" {
		if len(f.psOuts) == 0 {
			return nil, errors.New("unexpected docker ps call")
		}
		out := f.psOuts[0]
		f.psOuts = f.psOuts[1:]
		return []byte(out), f.psErr
	}
	if len(args) == 3 && args[0] == "rm" && args[1] == "-f" {
		f.rmCalls = append(f.rmCalls, args[2])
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

func TestOwnerAlive(t *testing.T) {
	self := os.Getpid()
	start, err := procStartTicks(self)
	if err != nil {
		t.Skipf("no /proc (non-Linux?): %v", err)
	}
	if !ownerAlive(strconv.Itoa(self), start) {
		t.Fatal("own pid+starttime reported dead")
	}
	// Recycled-PID simulation: live pid, WRONG starttime must
	// read dead (this is the safeguard against reuse).
	if ownerAlive(strconv.Itoa(self), "0") {
		t.Fatal("live pid with mismatched starttime reported alive (PID-reuse hole)")
	}
	// Impossible pid is always dead (2^31-1 exceeds pid_max
	// on every Linux).
	if ownerAlive("2147483647", start) {
		t.Fatal("impossible pid reported alive")
	}
	if ownerAlive("not-a-pid", start) {
		t.Fatal("malformed pid reported alive")
	}
}

func TestSweepDeadRemovedLiveKept(t *testing.T) {
	self := os.Getpid()
	start, err := procStartTicks(self)
	if err != nil {
		t.Skipf("no /proc (non-Linux?): %v", err)
	}
	selfName := fmt.Sprintf("studio-devtest-pg18-%d", self)
	fake := &fakeDocker{psOuts: []string{strings.Join([]string{
		"studio-devtest-pg18-2147483647|2147483647|99999", // dead owner -> remove
		fmt.Sprintf("%s|%d|%s", selfName, self, start),    // live self -> keep
		fmt.Sprintf("%s-dup|%d|0", selfName, self),        // recycled pid (bad start) -> remove
		"studio-devtest-pg18-9||",                         // malformed labels -> keep + warn
	}, "\n")}}
	removed, kept, err := sweepManagedOrphans(context.Background(), fake.run, "studio-devtest-pg18-1", false, discardLog)
	if err != nil {
		t.Fatal(err)
	}
	if len(removed) != 2 || removed[0] != "studio-devtest-pg18-2147483647" || removed[1] != selfName+"-dup" {
		t.Fatalf("removed = %v (want the dead + recycled pair)", removed)
	}
	if len(kept) != 2 {
		t.Fatalf("kept = %v (want live self + malformed)", kept)
	}
	// The label filter is the non-Studio safety boundary: pin it.
	if !fake.sawSubstr("ps", "label="+labelManaged+"=true") {
		t.Fatalf("sweep listed without the managed-label filter: %v", fake.argvLog)
	}
}

func TestSweepSkipsOwnContainer(t *testing.T) {
	fake := &fakeDocker{psOuts: []string{"mine|1|2\n", ""}}
	removed, kept, err := sweepManagedOrphans(context.Background(), fake.run, "mine", true, discardLog)
	if err != nil {
		t.Fatal(err)
	}
	if len(removed) != 0 || len(kept) != 1 {
		t.Fatalf("own container not protected under force: removed=%v kept=%v", removed, kept)
	}
}

func TestSweepForceRemovesLiveAndLegacy(t *testing.T) {
	self := os.Getpid()
	start, err := procStartTicks(self)
	if err != nil {
		t.Skipf("no /proc (non-Linux?): %v", err)
	}
	live := fmt.Sprintf("live|%d|%s\n", self, start)
	fake := &fakeDocker{psOuts: []string{live, "studio-devtest-pg18-old\n"}}
	removed, kept, err := sweepManagedOrphans(context.Background(), fake.run, "mine", true, discardLog)
	if err != nil {
		t.Fatal(err)
	}
	if len(removed) != 2 || removed[0] != "live" || removed[1] != "studio-devtest-pg18-old" {
		t.Fatalf("removed = %v (want live + legacy)", removed)
	}
	if len(kept) != 0 {
		t.Fatalf("kept = %v (want none under force)", kept)
	}
	if !fake.sawSubstr("name=^studio-devtest-pg18-") {
		t.Fatalf("legacy prefix pass missing: %v", fake.argvLog)
	}
}

func TestSweepRmFailureSurfaces(t *testing.T) {
	fake := &fakeDocker{
		psOuts: []string{"dead|2147483647|1\n"},
		rmErr:  errors.New("daemon exploded"),
	}
	_, _, err := sweepManagedOrphans(context.Background(), fake.run, "mine", false, discardLog)
	if err == nil || !strings.Contains(err.Error(), "daemon exploded") {
		t.Fatalf("rm failure swallowed: %v", err)
	}
}

func TestSweepListFailureSurfaces(t *testing.T) {
	fake := &fakeDocker{psErr: errors.New("daemon down")}
	_, _, err := sweepManagedOrphans(context.Background(), fake.run, "mine", false, discardLog)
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
	victimName := fmt.Sprintf("studio-devtest-pg18-%d", victim.Process.Pid)
	t.Cleanup(func() {
		_ = syscall.Kill(-victim.Process.Pid, syscall.SIGKILL)
		_ = victim.Wait()
		exec.Command("docker", "rm", "-f", victimName).Run()
	})
	// Wait for the victim's container (proves the kill lands
	// mid-run, after creation, before any reaping).
	deadline := time.Now().Add(2 * time.Minute)
	for {
		out, err := exec.CommandContext(ctx, "docker", "ps", "--format", "{{.Names}}").CombinedOutput()
		if err != nil {
			t.Fatalf("docker ps: %v", err)
		}
		found := false
		for _, line := range strings.Split(string(out), "\n") {
			if strings.TrimSpace(line) == victimName {
				found = true
			}
		}
		if found {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("victim never created its container (flaky setup?)")
		}
		select {
		case <-ctx.Done():
			t.Fatal("context done while waiting for victim container")
		case <-time.After(time.Second):
		}
	}
	// SIGKILL the whole victim group: deferred reapers and
	// signal handlers CANNOT run. This is the leak vector.
	if err := syscall.Kill(-victim.Process.Pid, syscall.SIGKILL); err != nil {
		t.Fatalf("kill victim group: %v", err)
	}
	_ = victim.Wait()
	if out, _ := exec.CommandContext(ctx, "docker", "ps", "--format", "{{.Names}}").CombinedOutput(); !strings.Contains(string(out), victimName) {
		t.Fatal("victim container missing right after kill (reaped by someone else? test vacuous)")
	}
	// Live marker labeled with OUR OWN pid+start: the sweep
	// must keep it while removing the victim.
	self := os.Getpid()
	selfStart, err := procStartTicks(self)
	if err != nil {
		t.Fatal(err)
	}
	marker := fmt.Sprintf("test-live-marker-%d", self)
	exec.Command("docker", "rm", "-f", marker).Run()
	mk := exec.CommandContext(ctx, "docker", "run", "-d", "--rm",
		"--name", marker,
		"--label", labelManaged+"=true",
		"--label", fmt.Sprintf("%s=%d", labelPID, self),
		"--label", labelStart+"="+selfStart,
		localPGImage, "sleep", "300")
	if out, err := mk.CombinedOutput(); err != nil {
		t.Fatalf("marker container: %v (%s)", err, strings.TrimSpace(string(out)))
	}
	t.Cleanup(func() { exec.Command("docker", "rm", "-f", marker).Run() })
	// The actual sweep under test (safe mode, real runner).
	removed, kept, err := sweepManagedOrphans(ctx, realDockerRunner, "test-self-never-exists", false, t.Logf)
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
	if !has(removed, victimName) {
		t.Fatalf("victim orphan NOT reaped: removed=%v kept=%v", removed, kept)
	}
	if !has(kept, marker) {
		t.Fatalf("live marker NOT kept: removed=%v kept=%v", removed, kept)
	}
}
