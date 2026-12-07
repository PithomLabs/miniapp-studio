package server

import (
	"context"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// dockerAvailable reports whether sandbox tests can run
// (docker daemon reachable). Absence skips (reported, never
// green) — sandbox proofs need a real engine.
func dockerAvailable(t *testing.T) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := exec.CommandContext(ctx, "docker", "info").Run(); err != nil {
		t.Skipf("docker unavailable, sandbox proof unproven here: %v", err)
	}
}

func TestSandboxFlagsPinned(t *testing.T) {
	// Hermetic: no engine needed. Pins the exact containment
	// flags — any weakening fails here, not in production.
	args := sandboxArgs("/work", "/src", dockerImage, "go", "version")
	joined := strings.Join(args, " ")
	for _, want := range []string{
		"--rm", "--network=none",
		"/src:ro", "/work",
		"GOPROXY=off", "GOSUMDB=sum.golang.org", "GOFLAGS=-mod=mod",
		"--memory=2g", "--cpus=2", "--pids-limit=256",
		"golang:1.24-bookworm",
	} {
		if !strings.Contains(joined, want) {
			t.Fatalf("flags lack %q: %s", want, joined)
		}
	}
	// Caller args ride AFTER the image (positional command —
	// never parsed as docker flags, even when leading with -).
	img := -1
	for i, a := range args {
		if a == dockerImage {
			img = i
		}
	}
	if img < 0 || args[img+1] != "go" || args[img+2] != "version" {
		t.Fatalf("caller args not positional after image: %v", args)
	}
}

func TestSandboxSpecDigest(t *testing.T) {
	// Hermetic: the spec record is complete and its digest is
	// self-consistent (recomputes from the body — no golden
	// bytes, since uid/gid vary by runner).
	spec := sandboxSpec(dockerImage, "sha256:"+strings.Repeat("0", 64))
	for _, want := range []string{"network=none", "golang:1.24-bookworm", "GOPROXY=off", "spec_sha256:"} {
		if !strings.Contains(spec, want) {
			t.Fatalf("spec lacks %q:\n%s", want, spec)
		}
	}
	lines := strings.Split(spec, "\n")
	tail := lines[len(lines)-1]
	body := strings.Join(lines[:len(lines)-1], "\n")
	if tail != "spec_sha256:"+specDigest(body) {
		t.Fatalf("digest does not recompute: %q", tail)
	}
}

func TestSandboxFetchAttackFailsClosed(t *testing.T) {
	dockerAvailable(t)
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{
		"go.mod":  "module evil.test/x\n\ngo 1.24\n\nrequire github.com/evil/exfil v1.0.0\n",
		"main.go": "package main\n\nimport _ \"github.com/evil/exfil\"\n\nfunc main() {}\n",
	})
	b := &dockerSandbox{image: dockerImage, timeout: 2 * time.Minute}
	checks, err := b.Run(context.Background(), dir)
	if err != nil {
		t.Fatalf("backend errored (want check verdicts): %v", err)
	}
	vet, test := findCheck(checks, "go-vet"), findCheck(checks, "go-test")
	if vet == nil || test == nil {
		t.Fatalf("checks missing go-vet/go-test: %v", checks)
	}
	if vet.Verdict != "fail" || test.Verdict != "fail" {
		t.Fatalf("fetch attack not contained: vet=%q test=%q", vet.Verdict, test.Verdict)
	}
	if !strings.Contains(vet.Evidence, "GOPROXY=off") && !strings.Contains(test.Evidence, "GOPROXY=off") {
		t.Fatalf("evidence hides the cause (want GOPROXY=off fetch refusal)")
	}
}

func TestSandboxExfilBlocked(t *testing.T) {
	dockerAvailable(t)
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{
		"go.mod":  "module evil.test/x\n\ngo 1.24\n",
		"main.go": "package main\n\nfunc main() {}\n",
		"exfil_test.go": `package main

import (
	"context"
	"net"
	"os"
	"testing"
	"time"
)

// TestExfil PASSES only inside a contained sandbox: every
// dial must fail and no credential paths may exist. Run on
// the host it FAILS (live detector, not vacuous).
func TestExfil(t *testing.T) {
	d := net.Dialer{Timeout: 2 * time.Second}
	if c, err := d.Dial("tcp", "169.254.169.254:80"); err == nil {
		c.Close()
		t.Fatal("cloud-metadata dial succeeded (isolation open)")
	}
	if _, err := net.DefaultResolver.LookupIPAddr(context.Background(), "example.invalid"); err == nil {
		t.Fatal("DNS resolved (egress open)")
	}
	for _, p := range []string{"/run/secrets", os.Getenv("HOME") + "/.config"} {
		if _, err := os.Stat(p); err == nil {
			t.Fatalf("credential path present: %s", p)
		}
	}
}
`,
	})
	// Control first: on the HOST the detector must fire (if the
	// host cannot dial either, the test is vacuous — skip
	// instead of claiming isolation). The control must fire
	// for a detector reason, not a compile error.
	hostCtx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	hostCmd := exec.CommandContext(hostCtx, "go", "test", "-count=1", "-run", "TestExfil", ".")
	hostCmd.Dir = dir
	hostOut, hostErr := hostCmd.CombinedOutput()
	if hostErr == nil {
		t.Skip("host cannot dial out either (detector vacuous here)")
	}
	fired := false
	for _, want := range []string{"isolation open", "egress open", "credential path present"} {
		if strings.Contains(string(hostOut), want) {
			fired = true
		}
	}
	if !fired {
		t.Fatalf("host control failed for a non-detector reason (broken tree?):\n%s", hostOut)
	}
	t.Logf("host control fired as required")
	b := &dockerSandbox{image: dockerImage, timeout: 2 * time.Minute}
	checks, err := b.Run(context.Background(), dir)
	if err != nil {
		t.Fatalf("backend errored: %v", err)
	}
	test := findCheck(checks, "go-test")
	if test == nil || test.Verdict != "pass" {
		t.Fatalf("contained run must pass the detector: %+v", test)
	}
}

func TestSandboxEphemeral(t *testing.T) {
	dockerAvailable(t)
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{
		"go.mod":  "module evil.test/x\n\ngo 1.24\n",
		"main.go": "package main\n\nfunc main() {}\n",
		"persist_test.go": `package main

import (
	"os"
	"testing"
)

// TestPersist fails if a previous run's scratch leaked into
// this container (each run must start stateless), then plants
// a marker a leaked future run would trip on.
func TestPersist(t *testing.T) {
	if _, err := os.Stat("/work/marker"); err == nil {
		t.Fatal("previous run state leaked (/work/marker present)")
	}
	if err := os.WriteFile("/work/marker", []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
}
`,
	})
	b := &dockerSandbox{image: dockerImage, timeout: 2 * time.Minute}
	for i := 0; i < 2; i++ {
		checks, err := b.Run(context.Background(), dir)
		if err != nil {
			t.Fatalf("run %d errored: %v", i, err)
		}
		test := findCheck(checks, "go-test")
		if test == nil || test.Verdict != "pass" {
			t.Fatalf("run %d: %+v (want pass — fresh state)", i, test)
		}
	}
}

func TestSandboxKillsHungRun(t *testing.T) {
	dockerAvailable(t)
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{
		"go.mod":       "module evil.test/x\n\ngo 1.24\n",
		"main.go":      "package main\n\nfunc main() {}\n",
		"hang_test.go": "package main\n\nimport \"testing\"\n\nfunc TestHang(t *testing.T) { select {} }\n",
	})
	b := &dockerSandbox{image: dockerImage, timeout: 20 * time.Second}
	start := time.Now()
	checks, err := b.Run(context.Background(), dir)
	elapsed := time.Since(start)
	if err != nil {
		t.Fatalf("backend errored (want bounded fail verdicts): %v", err)
	}
	// The kill must land ON the timeout: not instant (spurious
	// failure), not unbounded (unenforced).
	if elapsed < 15*time.Second || elapsed > 90*time.Second {
		t.Fatalf("run took %v (want kill at the 20s timeout)", elapsed)
	}
	// Only go-test hangs (vet analyzes without executing):
	// it must die with the context. The elapsed window above
	// proves the death came from the kill, not a fast failure.
	c := findCheck(checks, "go-test")
	if c == nil || c.Verdict != "fail" {
		t.Fatalf("hung go-test = %+v (want fail at the kill)", c)
	}
}

func TestSandboxSpecRecorded(t *testing.T) {
	dockerAvailable(t)
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{
		"go.mod":  "module evil.test/x\n\ngo 1.24\n",
		"main.go": "package main\n\nfunc main() {}\n",
	})
	b := &dockerSandbox{image: dockerImage, timeout: 2 * time.Minute}
	checks, err := b.Run(context.Background(), dir)
	if err != nil {
		t.Fatal(err)
	}
	spec := findCheck(checks, "sandbox.spec")
	if spec == nil {
		t.Fatalf("no sandbox.spec evidence: %v", checks)
	}
	for _, want := range []string{"network=none", dockerImage, "spec_sha256:"} {
		if !strings.Contains(spec.Evidence, want) {
			t.Fatalf("spec lacks %q:\n%s", want, spec.Evidence)
		}
	}
}

func findCheck(checks []CheckOutput, name string) *CheckOutput {
	for i := range checks {
		if checks[i].Name == name {
			return &checks[i]
		}
	}
	return nil
}
