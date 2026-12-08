package server

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/PithomLabs/miniapp-studio/internal/testlifecycle"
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
	// Both module modes pinned (vendor trees must not
	// inherit -mod=mod, which would ignore vendor/).
	fixture := []testlifecycle.Label{
		{Key: testlifecycle.LabelManaged, Value: "true"},
		{Key: testlifecycle.LabelPID, Value: "4242"},
		{Key: testlifecycle.LabelStart, Value: "987654"},
		{Key: testlifecycle.LabelBoot, Value: "boot-aaa"},
		{Key: testlifecycle.LabelLane, Value: "validate"},
	}
	for _, mod := range []string{"mod", "vendor"} {
		args := sandboxArgs("/work", "/src", "test-name-1", dockerImage, mod, fixture, "go", "version")
		joined := strings.Join(args, " ")
		if !strings.Contains(joined, "GOFLAGS=-mod="+mod) {
			t.Fatalf("mod %s: flags lack GOFLAGS pin: %s", mod, joined)
		}
	}
	args := sandboxArgs("/work", "/src", "test-name-1", dockerImage, "mod", fixture, "go", "version")
	joined := strings.Join(args, " ")
	for _, want := range []string{
		"--rm", "--network=none",
		"/src:ro", "/work",
		"GOPROXY=off", "GOSUMDB=sum.golang.org", "GOFLAGS=-mod=mod",
		"--memory=2g", "--cpus=2", "--pids-limit=256",
		"golang@sha256:",
		"--name", "test-name-1",
		"studio.devtest.managed=true",
		"studio.devtest.pid=4242",
		"studio.devtest.lane=validate",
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
	spec := sandboxSpec(dockerImage, "sha256:"+strings.Repeat("0", 64), "mod")
	for _, want := range []string{"network=none", "golang@sha256:", "GOPROXY=off", "spec_sha256:"} {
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

func TestSandboxVendoredBuildsOffline(t *testing.T) {
	// The offline-vendor model, proven: a tree with a REAL
	// external dependency (x/mod/semver, vendored) builds +
	// vets + tests GREEN inside the network-less sandbox
	// with GOPROXY=off. Together with the fetch-attack test
	// (unvendored external fails closed), this is the
	// complete dependency story: vendor it or fail.
	dockerAvailable(t)
	abs, err := filepath.Abs("testdata/vendored-semver")
	if err != nil {
		t.Fatal(err)
	}
	b := &dockerSandbox{image: dockerImage, timeout: 3 * time.Minute}
	checks, err := b.Run(context.Background(), abs)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"go-vet", "go-test"} {
		c := findCheck(checks, want)
		if c == nil || c.Verdict != "pass" {
			t.Fatalf("vendored %s = %+v (want pass — evidence:\n%s)", want, c, c.Evidence)
		}
	}
	spec := findCheck(checks, "sandbox.spec")
	if spec == nil || !strings.Contains(spec.Evidence, "GOFLAGS=-mod=vendor") {
		t.Fatalf("spec must record vendor mode: %+v", spec)
	}
}

func TestSandboxVendorModulesInconsistent(t *testing.T) {
	// Go enforces the modules.txt binding: a vendor tree
	// whose modules.txt no longer matches go.mod fails the
	// checks (with a vendor-named cause), never builds
	// something unintended.
	dockerAvailable(t)
	dir := t.TempDir()
	copyTree(t, "testdata/vendored-semver", dir)
	mt := filepath.Join(dir, "vendor", "modules.txt")
	raw, err := os.ReadFile(mt)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(string(raw), "\n")
	var kept []string
	for _, l := range lines {
		if !strings.Contains(l, "golang.org/x/mod/semver") {
			kept = append(kept, l)
		}
	}
	if len(kept) == len(lines) {
		t.Fatal("tamper missed (package line not found)")
	}
	if err := os.WriteFile(mt, []byte(strings.Join(kept, "\n")), 0o644); err != nil {
		t.Fatal(err)
	}
	b := &dockerSandbox{image: dockerImage, timeout: 3 * time.Minute}
	checks, err := b.Run(context.Background(), dir)
	if err != nil {
		t.Fatal(err)
	}
	vet := findCheck(checks, "go-vet")
	if vet == nil || vet.Verdict != "fail" {
		t.Fatalf("inconsistent vendor vetted %+v (want fail)", vet)
	}
	if !strings.Contains(vet.Evidence, "vendor") {
		t.Fatalf("failure hides the vendor cause:\n%s", vet.Evidence)
	}
}

func TestSandboxVendorContentTamperUndetectedByGo(t *testing.T) {
	// HONEST NEGATIVE, paired with
	// TestDigestTreeCoversVendor: Go does NOT hash vendor
	// file contents — a 1-byte content change (still
	// compiling) builds GREEN here. Tamper-evidence for
	// vendor bytes comes from Studio's snapshot digest
	// (which covers vendor/), never from the toolchain.
	// Claiming otherwise would be manufactured assurance.
	dockerAvailable(t)
	dir := t.TempDir()
	copyTree(t, "testdata/vendored-semver", dir)
	vf := filepath.Join(dir, "vendor", "golang.org", "x", "mod", "semver", "semver.go")
	raw, err := os.ReadFile(vf)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(vf, append(raw, []byte("\n// tamper: still compiles\n")...), 0o644); err != nil {
		t.Fatal(err)
	}
	b := &dockerSandbox{image: dockerImage, timeout: 3 * time.Minute}
	checks, err := b.Run(context.Background(), dir)
	if err != nil {
		t.Fatal(err)
	}
	test := findCheck(checks, "go-test")
	if test == nil || test.Verdict != "pass" {
		t.Fatalf("content-tampered vendor test = %+v (want pass — Go trusts vendor bytes)", test)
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
