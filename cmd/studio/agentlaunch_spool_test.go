package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/PithomLabs/miniapp-studio/agentlaunch"
)

// spoolDouble stages an opencode script double plus a valid spooled
// job; it returns the spool dir and home.
func spoolDouble(t *testing.T, jobID string) (spool, home string) {
	t.Helper()
	old := syscall.Umask(0o007) // production unit value (staging refuses otherwise)
	t.Cleanup(func() { syscall.Umask(old) })
	spool = t.TempDir()
	// Mirror the production spool root (2730 + setgid) so the job dir
	// inherits group + bit exactly as under the service.
	if err := os.Chmod(spool, os.ModeSetgid|0o730); err != nil {
		t.Fatal(err)
	}
	home = t.TempDir()
	binDir := t.TempDir()
	script := "#!/bin/sh\necho '{\"app\":{\"id\":\"x\"}}' > miniappspec.json\n"
	scriptPath := filepath.Join(binDir, "opencode")
	if err := os.WriteFile(scriptPath, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	oldBin := agentOpencodeBinary
	agentOpencodeBinary = scriptPath
	t.Cleanup(func() { agentOpencodeBinary = oldBin })
	oldPath := os.Getenv("PATH")
	if err := os.Setenv("PATH", "/usr/bin:/bin"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Setenv("PATH", oldPath) })
	job, _ := json.Marshal(agentlaunch.Job{
		JobID: jobID, AppID: "demo", Intent: "do it", Model: "studio/ci",
		AgentHome: home, ProxyURL: "http://127.0.0.1:9", ProxyToken: "PROXY-sentinel",
		TimeoutSecs: 60,
	})
	if err := agentlaunch.WriteJobFile(spool, jobID, job); err != nil {
		t.Fatal(err)
	}
	return spool, home
}

func TestAgentLaunchSpoolMode(t *testing.T) {
	spool, _ := spoolDouble(t, "job-spool1")
	if err := runAgentLaunchTo([]string{"--job-id", "job-spool1", "--spool-dir", spool}); err != nil {
		t.Fatalf("spool mode: %v", err)
	}
	// Result lands in the spool file, never on stdout.
	raw, found, err := agentlaunch.ReadResultFile(spool, "job-spool1")
	if err != nil || !found {
		t.Fatalf("result file: found=%v err=%v", found, err)
	}
	var res agentlaunch.Result
	if err := json.Unmarshal(raw, &res); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !strings.Contains(string(res.Spec), `"id":"x"`) {
		t.Fatalf("spec = %q", res.Spec)
	}
}

// TestAgentLaunchCollectFailureShowsTranscript pins the observability
// contract: when the agent exits 0 without writing the artifact, the
// error carries the transcript tail (scrubbed) and agent.log persists
// it in the workdir — the only window into WHY nothing was produced.
func TestAgentLaunchCollectFailureShowsTranscript(t *testing.T) {
	spool := t.TempDir()
	home := t.TempDir()
	binDir := t.TempDir()
	script := "#!/bin/sh\necho 'I decided to answer in chat instead'\n"
	scriptPath := filepath.Join(binDir, "opencode")
	if err := os.WriteFile(scriptPath, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	oldBin := agentOpencodeBinary
	agentOpencodeBinary = scriptPath
	defer func() { agentOpencodeBinary = oldBin }()
	oldPath := os.Getenv("PATH")
	if err := os.Setenv("PATH", "/usr/bin:/bin"); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Setenv("PATH", oldPath) }()
	oldUmask := syscall.Umask(0o007)
	defer syscall.Umask(oldUmask)
	if err := os.Chmod(spool, os.ModeSetgid|0o730); err != nil {
		t.Fatal(err)
	}
	job, _ := json.Marshal(agentlaunch.Job{
		JobID: "job-notrans", AppID: "demo", Intent: "do it", Model: "studio/ci",
		AgentHome: home, ProxyURL: "http://127.0.0.1:9", ProxyToken: "PROXY-sentinel",
		TimeoutSecs: 60,
	})
	if err := agentlaunch.WriteJobFile(spool, "job-notrans", job); err != nil {
		t.Fatal(err)
	}
	err := runAgentLaunchTo([]string{"--job-id", "job-notrans", "--spool-dir", spool})
	if err == nil || !strings.Contains(err.Error(), "no such file") {
		t.Fatalf("err = %v, want collect failure", err)
	}
	if !strings.Contains(err.Error(), "answer in chat instead") {
		t.Fatalf("error hides the transcript:\n%v", err)
	}
	transcript, rerr := os.ReadFile(filepath.Join(home, "work", "job-notrans", "agent.log"))
	if rerr != nil {
		t.Fatalf("agent.log missing: %v", rerr)
	}
	if !strings.Contains(string(transcript), "answer in chat instead") {
		t.Fatalf("agent.log = %q", transcript)
	}
	if strings.Contains(string(transcript), "PROXY-sentinel") {
		t.Fatal("proxy token in persisted transcript")
	}
}

func TestAgentLaunchSpoolRefusals(t *testing.T) {
	spool, _ := spoolDouble(t, "job-good")
	// Traversal id.
	if err := runAgentLaunchTo([]string{"--job-id", "../x", "--spool-dir", spool}); err == nil {
		t.Fatal("traversal job id accepted")
	}
	// Missing job file.
	if err := runAgentLaunchTo([]string{"--job-id", "job-absent", "--spool-dir", spool}); err == nil {
		t.Fatal("missing job file accepted")
	}
	// Id mismatch between argv and file content.
	mismatch, _ := json.Marshal(agentlaunch.Job{
		JobID: "job-other", AppID: "demo", Intent: "do it", Model: "studio/ci",
		AgentHome: t.TempDir(), ProxyURL: "http://127.0.0.1:9",
		ProxyToken: "PROXY-sentinel", TimeoutSecs: 60,
	})
	if err := agentlaunch.WriteJobFile(spool, "job-mm", mismatch); err != nil {
		t.Fatal(err)
	}
	if err := runAgentLaunchTo([]string{"--job-id", "job-mm", "--spool-dir", spool}); err == nil ||
		!strings.Contains(err.Error(), "mismatch") {
		t.Fatalf("err = %v, want id-mismatch refusal", err)
	}
	// Replay: a completed job cannot complete again.
	if err := runAgentLaunchTo([]string{"--job-id", "job-good", "--spool-dir", spool}); err != nil {
		t.Fatalf("first completion: %v", err)
	}
	if err := runAgentLaunchTo([]string{"--job-id", "job-good", "--spool-dir", spool}); err == nil {
		t.Fatal("replay completion accepted, want O_EXCL refusal")
	}
}
