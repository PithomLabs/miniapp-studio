package control

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/PithomLabs/miniapp-studio/agentlaunch"
)

// useServiceUmask mirrors the production unit UMask=0007: staging
// refuses under any other mask (fail closed, tested separately).
func useServiceUmask(t *testing.T) {
	t.Helper()
	old := syscall.Umask(0o007)
	t.Cleanup(func() { syscall.Umask(old) })
}

// mkspool mirrors the production spool root (2730 + setgid) so job
// dirs inherit group + bit exactly as under the service.
func mkspool(t *testing.T) string {
	t.Helper()
	spool := t.TempDir()
	if err := os.Chmod(spool, os.ModeSetgid|0o730); err != nil {
		t.Fatal(err)
	}
	return spool
}

// fakeSystemctl installs a script double recording exact argv (one line
// per call) and, on "start", optionally completing the job after a
// beat by writing result.json into the matching spool dir. Behavior is
// driven by files the test stages: argv.log always; complete=1 enables
// the delayed completion.
func fakeSystemctl(t *testing.T, spool string) (bin, argvLog string) {
	t.Helper()
	dir := t.TempDir()
	argvLog = filepath.Join(dir, "argv.log")
	bin = filepath.Join(dir, "systemctl")
	script := "#!/bin/sh\n" +
		"echo \"$@\" >> " + argvLog + "\n" +
		"if [ \"$1\" = \"start\" ] && [ -f " + filepath.Join(dir, "complete") + " ]; then\n" +
		"  id=\"$(echo \"$2\" | sed 's/^studio-agent-job@//; s/\\.service$//')\"\n" +
		"  ( sleep 0.2; cat " + filepath.Join(dir, "result.json") + " > " + spool + "/$id/result.json ) &\n" +
		"fi\n" +
		"exit 0\n"
	if err := os.WriteFile(bin, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	return bin, argvLog
}

func systemdTestLauncher(spool, ctl string) SystemdLauncher {
	return SystemdLauncher{
		Systemctl: ctl, SpoolDir: spool, AgentHome: "/var/lib/studio-agent",
		ProxyURL: "http://127.0.0.1:8471", ProxyToken: "PROXY-sentinel",
		ModelMap:     map[string]string{"openrouter-free": "studio/openrouter-free"},
		Timeout:      10 * time.Second,
		PollInterval: 20 * time.Millisecond,
	}
}

func stageResult(t *testing.T, ctlBin string, spec []byte, digest string) {
	t.Helper()
	res, _ := json.Marshal(agentlaunch.Result{Spec: spec, Digest: digest})
	if err := os.WriteFile(filepath.Join(filepath.Dir(ctlBin), "result.json"), res, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(filepath.Dir(ctlBin), "complete"), []byte("1"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestSystemdLaunchSuccess(t *testing.T) {
	useServiceUmask(t)
	spool := mkspool(t)
	ctl, argvLog := fakeSystemctl(t, spool)
	spec := []byte(`{"app":{"id":"x"}}`)
	sum := sha256.Sum256(spec)
	stageResult(t, ctl, spec, "sha256:"+hex.EncodeToString(sum[:]))
	res, err := systemdTestLauncher(spool, ctl).Run(context.Background(),
		LaunchJob{AppID: "demo", Intent: "do it", Model: "openrouter-free"})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if string(res.Spec) != string(spec) || res.Digest != "sha256:"+hex.EncodeToString(sum[:]) {
		t.Fatalf("result = %+v", res)
	}
	// Exact argv: one start of the template instance, nothing else.
	raw, _ := os.ReadFile(argvLog)
	lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
	if len(lines) != 1 || !strings.HasPrefix(lines[0], "start studio-agent-job@job-") ||
		!strings.HasSuffix(lines[0], ".service") {
		t.Fatalf("systemctl calls = %q, want one template start", raw)
	}
	// Spool cleaned after terminal state.
	left, _ := os.ReadDir(spool)
	if len(left) != 0 {
		t.Fatalf("spool leftovers: %v", left)
	}
}

func TestSystemdLaunchTimeoutStops(t *testing.T) {
	useServiceUmask(t)
	spool := mkspool(t)
	ctl, argvLog := fakeSystemctl(t, spool) // no completion staged
	l := systemdTestLauncher(spool, ctl)
	l.Timeout = 300 * time.Millisecond
	_, err := l.Run(context.Background(), LaunchJob{AppID: "demo", Intent: "do it", Model: "openrouter-free"})
	if err == nil || !strings.Contains(err.Error(), "timed out") {
		t.Fatalf("err = %v, want timeout", err)
	}
	raw, _ := os.ReadFile(argvLog)
	if !strings.Contains(string(raw), "start studio-agent-job@") ||
		!strings.Contains(string(raw), "stop studio-agent-job@") {
		t.Fatalf("calls = %q, want start then stop", raw)
	}
	left, _ := os.ReadDir(spool)
	if len(left) != 0 {
		t.Fatalf("spool leftovers after timeout: %v", left)
	}
}

func TestSystemdLaunchCancelStops(t *testing.T) {
	useServiceUmask(t)
	spool := mkspool(t)
	ctl, argvLog := fakeSystemctl(t, spool) // never completes
	ctx, cancel := context.WithCancel(context.Background())
	go func() { time.Sleep(150 * time.Millisecond); cancel() }()
	_, err := systemdTestLauncher(spool, ctl).Run(ctx,
		LaunchJob{AppID: "demo", Intent: "do it", Model: "openrouter-free"})
	if err == nil || !strings.Contains(err.Error(), "cancelled") {
		t.Fatalf("err = %v, want cancellation", err)
	}
	raw, _ := os.ReadFile(argvLog)
	if !strings.Contains(string(raw), "stop studio-agent-job@") {
		t.Fatalf("calls = %q, want stop on cancel", raw)
	}
}

func TestSystemdLaunchDigestMismatch(t *testing.T) {
	useServiceUmask(t)
	spool := mkspool(t)
	ctl, _ := fakeSystemctl(t, spool)
	stageResult(t, ctl, []byte(`{"a":1}`), "sha256:"+strings.Repeat("0", 64))
	_, err := systemdTestLauncher(spool, ctl).Run(context.Background(),
		LaunchJob{AppID: "demo", Intent: "do it", Model: "openrouter-free"})
	if err == nil || !strings.Contains(err.Error(), "digest mismatch") {
		t.Fatalf("err = %v, want digest refusal", err)
	}
}

func TestSystemdLaunchGuards(t *testing.T) {
	useServiceUmask(t)
	spool := mkspool(t)
	ctl, _ := fakeSystemctl(t, spool)
	l := systemdTestLauncher(spool, ctl)
	if _, err := l.Run(context.Background(), LaunchJob{Intent: "x", Model: "openrouter-free"}); err == nil {
		t.Fatal("empty app id accepted")
	}
	if _, err := l.Run(context.Background(), LaunchJob{AppID: "d", Model: "openrouter-free"}); err == nil {
		t.Fatal("empty intent accepted")
	}
	if _, err := l.Run(context.Background(), LaunchJob{AppID: "d", Intent: "x", Model: "nope"}); err == nil {
		t.Fatal("unmapped model accepted")
	}
	l2 := l
	l2.AgentHome = ""
	if _, err := l2.Run(context.Background(), LaunchJob{AppID: "d", Intent: "x", Model: "openrouter-free"}); err == nil {
		t.Fatal("unconfigured launcher accepted")
	}
	// Start failure surfaces (token-scrubbed) without hanging.
	fail := filepath.Join(t.TempDir(), "ctl")
	if err := os.WriteFile(fail, []byte("#!/bin/sh\necho PROXY-sentinel boom >&2\nexit 1\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	l3 := l
	l3.Systemctl = fail
	_, err := l3.Run(context.Background(), LaunchJob{AppID: "d", Intent: "x", Model: "openrouter-free"})
	if err == nil || strings.Contains(err.Error(), "PROXY-sentinel") {
		t.Fatalf("err = %v, want scrubbed start failure", err)
	}
}

// TestSystemdLaunchStages pins the failure attribution: each failure
// mode carries exactly one subsystem stage, so a failed stage never
// marks the others.
func TestSystemdLaunchStages(t *testing.T) {
	useServiceUmask(t)
	spool := mkspool(t)
	ctl, _ := fakeSystemctl(t, spool)
	l := systemdTestLauncher(spool, ctl)
	cases := []struct {
		name string
		run  func() error
		want string
	}{
		{"bad-job", func() error {
			_, err := l.Run(context.Background(), LaunchJob{Intent: "x", Model: "openrouter-free"})
			return err
		}, StageRuntime},
		{"bad-model", func() error {
			_, err := l.Run(context.Background(), LaunchJob{AppID: "d", Intent: "x", Model: "nope"})
			return err
		}, StageRuntime},
	}
	for _, tc := range cases {
		if err := tc.run(); stageOf(err) != tc.want {
			t.Fatalf("%s: stage = %q, want %q (err: %v)", tc.name, stageOf(err), tc.want, err)
		}
	}
	// Timeout → execution.
	tl := l
	tl.Timeout = 300 * time.Millisecond
	if _, err := tl.Run(context.Background(),
		LaunchJob{AppID: "d", Intent: "x", Model: "openrouter-free"}); stageOf(err) != StageExecute {
		t.Fatalf("timeout: stage = %q, want %q", stageOf(err), StageExecute)
	}
	// Digest mismatch → collect.
	spec := []byte(`{"a":1}`)
	stageResult(t, ctl, spec, "sha256:"+strings.Repeat("0", 64))
	if _, err := l.Run(context.Background(),
		LaunchJob{AppID: "d", Intent: "x", Model: "openrouter-free"}); stageOf(err) != StageCollect {
		t.Fatalf("digest: stage = %q, want %q", stageOf(err), StageCollect)
	}
	// Start failure without result → launch.
	fail := filepath.Join(t.TempDir(), "ctl")
	if err := os.WriteFile(fail, []byte("#!/bin/sh\nexit 1\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	lf := l
	lf.Systemctl = fail
	if _, err := lf.Run(context.Background(),
		LaunchJob{AppID: "d", Intent: "x", Model: "openrouter-free"}); stageOf(err) != StageLaunch {
		t.Fatalf("start: stage = %q, want %q", stageOf(err), StageLaunch)
	}
}

func TestSystemctlFixedShape(t *testing.T) {
	l := SystemdLauncher{}
	if _, err := l.systemctl(context.Background(), "restart", "studio-agent-job@job-abc.service"); err == nil {
		t.Fatal("restart verb accepted")
	}
	for _, unit := range []string{
		"miniapp-studio.service", "studio-agent-job@../x.service",
		"studio-agent-job@job-1.service extra", "other@job-abc.service",
	} {
		if _, err := l.systemctl(context.Background(), "start", unit); err == nil {
			t.Fatalf("unit %q accepted", unit)
		}
	}
}
