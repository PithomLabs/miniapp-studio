package control

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/PithomLabs/miniapp-studio/agentlaunch"
)

func digestOf(spec []byte) string {
	sum := sha256.Sum256(spec)
	return "sha256:" + hex.EncodeToString(sum[:])
}

// fakeSudo installs a script standing in for sudo: it records argv,
// stdin, and env, then prints a canned launcher result. It never
// switches identity — the argv shape is what's under test.
func fakeSudo(t *testing.T, resultOut string, exitCode int) (path, dir string) {
	t.Helper()
	dir = t.TempDir()
	script := "#!/bin/sh\n" +
		"printf '%s\\n' \"$@\" > " + dir + "/argv.txt\n" +
		"cat > " + dir + "/stdin.json\n" +
		"env > " + dir + "/env.txt\n" +
		"printf '%s' '" + resultOut + "'\n" +
		"exit " + string(rune('0'+exitCode)) + "\n"
	path = filepath.Join(dir, "sudo")
	if err := os.WriteFile(path, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	return path, dir
}

func testSudoLauncher(sudoPath string) SudoLauncher {
	return SudoLauncher{
		SudoPath:     sudoPath,
		LauncherPath: "/usr/local/bin/studio",
		AgentUser:    "studio-agent",
		AgentHome:    "/var/lib/studio-agent",
		ProxyURL:     "http://127.0.0.1:9",
		ProxyToken:   "PROXY-sentinel",
		ModelMap:     map[string]string{"openrouter/free": "studio/ci"},
	}
}

func TestSudoLauncherFixedArgv(t *testing.T) {
	t.Setenv("OPENROUTER_API_KEY", "SECRET-sentinel-key")
	spec := []byte(`{"app":{}}`)
	good, _ := json.Marshal(agentlaunch.Result{Spec: spec, Digest: digestOf(spec)})
	sudo, dir := fakeSudo(t, string(good), 0)
	l := testSudoLauncher(sudo)
	res, err := l.Run(context.Background(), LaunchJob{AppID: "demo", Intent: "do it", Model: "openrouter/free"})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if string(res.Spec) != string(spec) {
		t.Fatalf("spec = %q", res.Spec)
	}
	argv, _ := os.ReadFile(filepath.Join(dir, "argv.txt"))
	if strings.TrimSpace(string(argv)) != "-u\nstudio-agent\n/usr/local/bin/studio\nagent-launch" {
		t.Fatalf("sudo argv = %q, want fixed shape", argv)
	}
	raw, _ := os.ReadFile(filepath.Join(dir, "stdin.json"))
	var job agentlaunch.Job
	if err := json.Unmarshal(raw, &job); err != nil {
		t.Fatalf("stdin job: %v", err)
	}
	if job.AppID != "demo" || job.Model != "studio/ci" || job.ProxyToken != "PROXY-sentinel" {
		t.Fatalf("job = %+v", job)
	}
	env, _ := os.ReadFile(filepath.Join(dir, "env.txt"))
	if strings.Contains(string(env), "SECRET-sentinel") {
		t.Fatalf("parent secret reached sudo child env:\n%s", env)
	}
	// Studio passes exactly PATH; the script double's own shell adds
	// PWD itself (not inherited). Nothing else may appear.
	keys := map[string]bool{}
	for _, line := range strings.Split(strings.TrimSpace(string(env)), "\n") {
		k, _, _ := strings.Cut(line, "=")
		keys[k] = true
	}
	if len(keys) > 2 || !keys["PATH"] {
		t.Fatalf("sudo child env keys = %v, want PATH (+ shell PWD)", keys)
	}
	for k := range keys {
		if k != "PATH" && k != "PWD" {
			t.Fatalf("unexpected var %q in sudo child env", k)
		}
	}
}

func TestSudoLauncherDigestMismatch(t *testing.T) {
	bad, _ := json.Marshal(agentlaunch.Result{Spec: []byte(`{}`), Digest: "sha256:dead"})
	sudo, _ := fakeSudo(t, string(bad), 0)
	if _, err := testSudoLauncher(sudo).Run(context.Background(),
		LaunchJob{AppID: "demo", Intent: "x", Model: "openrouter/free"}); err == nil ||
		!strings.Contains(err.Error(), "digest mismatch") {
		t.Fatalf("err = %v, want digest mismatch", err)
	}
}

func TestSudoLauncherUnknownModel(t *testing.T) {
	sudo, _ := fakeSudo(t, `{}`, 0)
	if _, err := testSudoLauncher(sudo).Run(context.Background(),
		LaunchJob{AppID: "demo", Intent: "x", Model: "other/m"}); err == nil ||
		!strings.Contains(err.Error(), "no agent-facing model") {
		t.Fatalf("err = %v, want model-map refusal", err)
	}
}

func TestSudoLauncherScrubsToken(t *testing.T) {
	dir := t.TempDir()
	script := "#!/bin/sh\necho 'failed with PROXY-sentinel inline' >&2\nexit 1\n"
	sudo := filepath.Join(dir, "sudo")
	if err := os.WriteFile(sudo, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	_, err := testSudoLauncher(sudo).Run(context.Background(),
		LaunchJob{AppID: "demo", Intent: "x", Model: "openrouter/free"})
	if err == nil {
		t.Fatal("failing launcher accepted")
	}
	if strings.Contains(err.Error(), "PROXY-sentinel") {
		t.Fatalf("token leaked into error: %v", err)
	}
	if !strings.Contains(err.Error(), "[REDACTED]") {
		t.Fatalf("error not scrubbed: %v", err)
	}
}
