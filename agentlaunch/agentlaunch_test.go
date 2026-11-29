package agentlaunch

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func goodJob(home string) Job {
	return Job{
		JobID: "job-1", AppID: "demo-app", Intent: "do things", Model: "studio/ci",
		AgentHome: home, ProxyURL: "http://127.0.0.1:9", ProxyToken: "PROXY-sentinel",
		TimeoutSecs: 600,
	}
}

func TestValidate(t *testing.T) {
	home := t.TempDir()
	if err := Validate(goodJob(home)); err != nil {
		t.Fatalf("good job refused: %v", err)
	}
	bad := goodJob(home)
	bad.AppID = "Bad!"
	if err := Validate(bad); err == nil {
		t.Error("bad app id accepted")
	}
	bad = goodJob(home)
	bad.Model = "nope"
	if err := Validate(bad); err == nil {
		t.Error("bad model accepted")
	}
	bad = goodJob(home)
	bad.JobID = "../escape"
	if err := Validate(bad); err == nil {
		t.Error("traversal job id accepted")
	}
	bad = goodJob(home)
	bad.TimeoutSecs = 0
	if err := Validate(bad); err == nil {
		t.Error("zero timeout accepted")
	}
	bad = goodJob(home)
	bad.ProxyURL = "https://evil.example.com"
	if err := Validate(bad); err == nil {
		t.Error("non-loopback proxy accepted")
	}
	bad = goodJob(home)
	bad.ProxyToken = ""
	if err := Validate(bad); err == nil {
		t.Error("empty proxy token accepted")
	}
	if got := WorkDirFor(home, "job-1"); got != filepath.Join(home, "work", "job-1") {
		t.Fatalf("workdir = %q", got)
	}
}

func TestEnvAllowlistExact(t *testing.T) {
	env, err := Env("/home/agent", "/tmp")
	if err != nil {
		t.Fatalf("Env: %v", err)
	}
	got := map[string]string{}
	for _, e := range env {
		k, v, _ := strings.Cut(e, "=")
		got[k] = v
	}
	want := map[string]string{
		"PATH": "/usr/bin:/bin", "HOME": "/home/agent", "TMPDIR": "/tmp",
		"LANG": "C.UTF-8", "USER": "studio-agent", "LOGNAME": "studio-agent",
	}
	if len(got) != len(want) {
		t.Fatalf("env keys = %v, want exactly %v", got, want)
	}
	for k, v := range want {
		if got[k] != v {
			t.Fatalf("env[%s] = %q, want %q", k, got[k], v)
		}
	}
}

func TestWriteAgentConfig(t *testing.T) {
	home := t.TempDir()
	if err := WriteAgentConfig(home, "studio", "ci", "http://127.0.0.1:9", "PROXY-x"); err != nil {
		t.Fatalf("WriteAgentConfig: %v", err)
	}
	raw, err := os.ReadFile(filepath.Join(home, ".config", "opencode", "opencode.json"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"baseURL": "http://127.0.0.1:9/v1"`, `"apiKey": "PROXY-x"`, `"ci"`} {
		if !strings.Contains(string(raw), want) {
			t.Fatalf("config missing %s:\n%s", want, raw)
		}
	}
	fi, _ := os.Stat(filepath.Join(home, ".config", "opencode", "opencode.json"))
	if fi.Mode().Perm() != 0o600 {
		t.Fatalf("config mode = %o, want 600", fi.Mode().Perm())
	}
}

func TestCollectArtifactBounds(t *testing.T) {
	dir := t.TempDir()
	if _, err := CollectArtifact(dir); err == nil {
		t.Error("missing artifact accepted")
	}
	if err := os.WriteFile(filepath.Join(dir, SpecArtifactName), []byte(`{}`), 0o600); err != nil {
		t.Fatal(err)
	}
	raw, err := CollectArtifact(dir)
	if err != nil || string(raw) != `{}` {
		t.Fatalf("collect = %q, %v", raw, err)
	}
}
