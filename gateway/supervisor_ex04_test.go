package gateway

// EX-04 battery (G1-06): bounded task/process lifetime +
// supervision. Kill-tree, timeout, graceful-drain escalation,
// supervisor resilience, role profiles, and the documented
// orphan boundary. Real child processes (same-uid test identity,
// unprivileged-safe); group-membership assertions are
// Linux-only (/proc) and skip elsewhere.

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// groupSurvivors returns pids (other than leader) in leader's
// process group (Linux /proc scan; empty elsewhere).
func groupSurvivors(t *testing.T, leader int) []int {
	t.Helper()
	if runtime.GOOS != "linux" {
		t.Skip("process-group scan needs /proc")
	}
	var out []int
	entries, err := os.ReadDir("/proc")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		pid, err := strconv.Atoi(e.Name())
		if err != nil || pid == leader {
			continue
		}
		raw, err := os.ReadFile(filepath.Join("/proc", e.Name(), "stat"))
		if err != nil {
			continue // exited mid-scan
		}
		// comm may contain spaces/parens: pgrp is the field
		// after the last ')' + 3 (state, ppid, pgrp... layout:
		// pid (comm) state ppid pgrp).
		s := string(raw)
		rest := s[strings.LastIndex(s, ")")+1:]
		f := strings.Fields(rest)
		if len(f) < 3 {
			continue
		}
		if pgrp, err := strconv.Atoi(f[2]); err == nil && pgrp == leader {
			// Exclude zombies (reaped-but-unwaited).
			if f[0] != "Z" {
				out = append(out, pid)
			}
		}
	}
	return out
}

// awaitOutputLine blocks until the child's stdout emits a line
// containing want (bounded — a silent child fails instead of
// hanging). It gates signals on child readiness: signaling
// before the child arms its trap tests nothing.
func awaitOutputLine(t *testing.T, p Proc, want string) {
	t.Helper()
	out := p.Stdout()
	defer out.Close()
	// The replay reader unblocks on stream close, so a silent
	// child fails here (EOF) instead of hanging the suite.
	buf := make([]byte, 0, 64)
	one := make([]byte, 1)
	for {
		if strings.Contains(string(buf), want) {
			return
		}
		n, err := out.Read(one)
		if n > 0 {
			buf = append(buf, one[:n]...)
		}
		if err != nil {
			t.Fatalf("stdout ended before %q: %v", want, err)
		}
	}
}

// awaitGroupSize blocks until leader's process group holds n live
// members (bounded poll on real /proc state — no sleeps). Group
// signals hit CURRENT members only, so tests gate signals on the
// expected membership: signaling before a forked child exists
// lets it escape the signal (inherent Unix semantics, not a
// product bug — production drains target steady-state workers).
func awaitGroupSize(t *testing.T, leader, n int) {
	t.Helper()
	if runtime.GOOS != "linux" {
		t.Skip("process-group scan needs /proc")
	}
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		members := 1 // leader itself (recheck liveness below)
		for _, pid := range groupSurvivors(t, leader) {
			_ = pid
			members++
		}
		// Confirm the leader is alive (not a zombie): zombies
		// linger in no group scan but must not count.
		if _, err := os.Stat("/proc/" + strconv.Itoa(leader)); err != nil {
			t.Fatalf("leader %d exited before group formed", leader)
		}
		if members >= n {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("group %d never reached %d members", leader, n)
}

func waitTimeoutHelper(t *testing.T, s *Supervisor, id string) Proc {
	t.Helper()
	p, err := s.Start(context.Background(), id, t.TempDir(), "sh", []string{"-c", "sleep 60 & wait"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// TestSupervisorWaitTimeoutKillsTree pins bounded lifetime: expiry
// kills the whole tree (grandchildren included) and reports
// ErrTimeout distinctly from natural exit/failure.
func TestSupervisorWaitTimeoutKillsTree(t *testing.T) {
	s := testSupervisor(t)
	p := waitTimeoutHelper(t, s, "timeout-tree")
	code, err := p.(*Process).WaitTimeout(500 * time.Millisecond)
	if !errors.Is(err, ErrTimeout) {
		t.Fatalf("err = %v, want ErrTimeout", err)
	}
	if code == 0 {
		t.Fatalf("code = 0 after timeout kill")
	}
	if pid := p.Pid(); pid > 0 {
		if surv := groupSurvivors(t, pid); len(surv) > 0 {
			t.Fatalf("group survivors after timeout kill: %v", surv)
		}
	}
}

// TestSupervisorDrainGraceful pins the drain rule's happy path: a
// child honoring SIGTERM exits naturally (no escalation).
func TestSupervisorDrainGraceful(t *testing.T) {
	s := testSupervisor(t)
	// Single process (no grandchildren — tree behavior belongs to
	// the kill-tree test): trap exits 3, proving TERM was honored
	// rather than naturally exiting.
	p, err := s.Start(context.Background(), "drain-ok", t.TempDir(), "sh",
		[]string{"-c", "trap 'exit 3' TERM; echo READY; sleep 30"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	awaitOutputLine(t, p, "READY")
	awaitGroupSize(t, p.Pid(), 2) // trap armed AND sleep born+grouped
	code, err := p.(*Process).Drain(10 * time.Second)
	if code != 3 || errors.Is(err, ErrTimeout) {
		t.Fatalf("drain = %d, %v (want trap exit 3, no escalation)", code, err)
	}
}

// TestSupervisorDrainEscalates pins the drain rule's sad path: a
// child ignoring SIGTERM gets SIGKILL after the bound (ErrTimeout)
// with no group survivors.
func TestSupervisorDrainEscalates(t *testing.T) {
	s := testSupervisor(t)
	// A worker ignoring SIGTERM (endless respawn loop): the bound
	// expires and SIGKILL takes the whole tree. Grandchildren churn
	// by design, so the survivors check pins the escalation kill.
	p, err := s.Start(context.Background(), "drain-stuck", t.TempDir(), "sh",
		[]string{"-c", "trap '' TERM; echo READY; while true; do sleep 1; done"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	awaitOutputLine(t, p, "READY")
	awaitGroupSize(t, p.Pid(), 2) // loop body born before the bound starts
	code, err := p.(*Process).Drain(500 * time.Millisecond)
	if !errors.Is(err, ErrTimeout) {
		t.Fatalf("err = %v, want ErrTimeout", err)
	}
	if code == 0 {
		t.Fatalf("code = 0 after escalation")
	}
	if pid := p.Pid(); pid > 0 {
		if surv := groupSurvivors(t, pid); len(surv) > 0 {
			t.Fatalf("group survivors after drain escalation: %v", surv)
		}
	}
}

// TestSupervisorSurvivesChildCrash pins supervisor resilience: an
// abruptly killed child reports promptly, the registry is not
// wedged, duplicate ids still refuse, and the next Start works.
func TestSupervisorSurvivesChildCrash(t *testing.T) {
	s := testSupervisor(t)
	p, err := s.Start(context.Background(), "crash", t.TempDir(), "sh", []string{"-c", "sleep 30"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Kill(); err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	var code int
	go func() { code, _ = p.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("Wait stuck after SIGKILL")
	}
	if code != -1 {
		t.Fatalf("killed code = %d, want -1", code)
	}
	if _, err := s.Start(context.Background(), "crash", t.TempDir(), "sh", []string{"-c", "true"}, nil); err == nil {
		t.Fatal("duplicate id accepted after crash")
	}
	p2, err := s.Start(context.Background(), "after-crash", t.TempDir(), "sh", []string{"-c", "true"}, nil)
	if err != nil {
		t.Fatalf("post-crash Start refused: %v", err)
	}
	if code, err := p2.Wait(); err != nil || code != 0 {
		t.Fatalf("post-crash run = %d, %v", code, err)
	}
}

// TestSupervisorRoleProfiles pins the G1-06 role-aware extension:
// StartAs launches under a configured role profile (zero IOGID
// skips the inbox check — non-agent roles must not fabricate
// membership); absent roles refuse without fallback; default
// Start stays RoleAgent.
func TestSupervisorRoleProfiles(t *testing.T) {
	s := testSupervisor(t)
	prof := s.Agent
	prof.IOGID = 0 // Role 2b workers use no inbox
	s.Roles = map[Role]AgentCredential{Role2b: prof}
	p, err := s.StartAs(context.Background(), Role2b, "role-2b", t.TempDir(), "sh", []string{"-c", "true"}, nil)
	if err != nil {
		t.Fatalf("StartAs refused: %v", err)
	}
	if p.(*Process).Role != Role2b {
		t.Fatalf("role = %q", p.(*Process).Role)
	}
	if code, err := p.Wait(); err != nil || code != 0 {
		t.Fatalf("run = %d, %v", code, err)
	}
	if _, err := s.StartAs(context.Background(), Role2a, "role-2a", t.TempDir(), "sh", []string{"-c", "true"}, nil); err == nil {
		t.Fatal("unconfigured role accepted")
	}
	p2, err := s.Start(context.Background(), "role-default", t.TempDir(), "sh", []string{"-c", "true"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if p2.(*Process).Role != RoleAgent {
		t.Fatalf("default role = %q", p2.(*Process).Role)
	}
	if code, err := p2.Wait(); err != nil || code != 0 {
		t.Fatalf("run = %d, %v", code, err)
	}
}

// TestSupervisorSetsidEscapeIsOutOfScope pins the documented
// orphan boundary honestly: a child that escapes to a new session
// (setsid) leaves the supervisor's process group, so group-kill
// cannot reach it. The test proves the escapee survives Kill (the
// limit), then cleans it up directly (no leaked sleeps). EX-04
// covers group-contained trees; setsid escape stays out of scope
// (recorded residual — mitigation belongs to code-selection
// policy, not the kill path).
func TestSupervisorSetsidEscapeIsOutOfScope(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("setsid escape probe needs Linux")
	}
	s := testSupervisor(t)
	dir := t.TempDir()
	marker := filepath.Join(dir, "escapee.pid")
	p, err := s.Start(context.Background(), "escape", dir, "sh", []string{"-c",
		"setsid sh -c 'echo $$ > " + marker + "; sleep 60' >/dev/null 2>&1 & wait"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	// Wait for the escapee to record its pid (bounded poll).
	var escapee int
	for i := 0; i < 100; i++ {
		raw, err := os.ReadFile(marker)
		if err == nil {
			if n, cerr := strconv.Atoi(strings.TrimSpace(string(raw))); cerr == nil {
				escapee = n
				break
			}
		}
		time.Sleep(50 * time.Millisecond)
	}
	if escapee <= 0 {
		t.Fatal("escapee never started")
	}
	cleanup := func() {
		if proc, err := os.FindProcess(escapee); err == nil {
			_ = proc.Kill()
		}
	}
	defer cleanup()
	if err := p.Kill(); err != nil {
		t.Fatal(err)
	}
	if _, err := p.Wait(); err == nil {
		t.Fatal("killed run returned nil error")
	}
	// The escapee left our group: still alive (the boundary).
	if err := syscall.Kill(escapee, 0); err != nil {
		t.Fatalf("escapee %d unexpectedly dead: %v", escapee, err)
	}
	t.Logf("escapee %d survives group kill (documented out-of-scope)", escapee)
}
