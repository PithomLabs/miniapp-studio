package wizard

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/PithomLabs/miniapp-studio/gateway"
)

// TestLocalAgentProductionPath drives the real NewLocalAgent →
// Supervisor.Start → OpenCodeAdapter.Start pipeline against a script
// double standing in for the opencode binary (controlled
// process/session boundary — never a live model call). Before P1-3,
// Start failed closed on unset agent identity; now the explicit
// local-operator identity carries it through.
func TestLocalAgentProductionPath(t *testing.T) {
	binDir := t.TempDir()
	argsFile := filepath.Join(binDir, "argv.txt")
	envFile := filepath.Join(binDir, "env.txt")
	script := "#!/bin/sh\necho \"$@\" > " + argsFile + "\n" +
		"echo \"secret=${STUDIO_PROBE_SECRET-unset}\" > " + envFile + "\n" +
		"echo \"home=${HOME-unset}\" >> " + envFile + "\n" +
		"echo '{\"sessionID\":\"test-sess-1\"}'\n"
	scriptPath := filepath.Join(binDir, "opencode")
	if err := os.WriteFile(scriptPath, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", binDir+":"+os.Getenv("PATH"))
	t.Setenv("STUDIO_PROBE_SECRET", "SECRET-sentinel-value")

	ag, err := NewLocalAgent(t.TempDir())
	if err != nil {
		t.Fatalf("NewLocalAgent: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	ref, events, err := ag.Start(ctx, gateway.BuildAssignment{
		BuildID: "probe-build", Workspace: "probe-ws",
		WorkDir: t.TempDir(), Prompt: "probe prompt",
		Model: "openrouter/free", AgentName: "probe",
	})
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	if ref != "test-sess-1" {
		t.Fatalf("ref = %q", ref)
	}
	var kinds []string
	timeout := time.After(20 * time.Second)
loop:
	for {
		select {
		case ev, ok := <-events:
			if !ok {
				break loop
			}
			kinds = append(kinds, string(ev.Kind))
		case <-timeout:
			t.Fatal("event stream stalled")
		}
	}
	if len(kinds) == 0 || kinds[len(kinds)-1] != string(gateway.EventDone) {
		t.Fatalf("events = %v, want terminal done", kinds)
	}
	// Model selection reaches the child command line.
	argv, err := os.ReadFile(argsFile)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(argv), "--model openrouter/free") {
		t.Fatalf("child argv = %q", argv)
	}
	// Parent secrets never reach the child (agentenv policy); only the
	// explicit base (PATH/HOME/...) does. This pins the retirement of
	// the old credential-handoff inheritance.
	env, err := os.ReadFile(envFile)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(env), "SECRET-sentinel-value") {
		t.Fatalf("parent secret reached child env: %q", env)
	}
	if !strings.Contains(string(env), "secret=unset") {
		t.Fatalf("sentinel var present in child env: %q", env)
	}
	if !strings.Contains(string(env), "home=") || strings.Contains(string(env), "home=unset") || strings.Contains(string(env), "home=\n") {
		t.Fatalf("base HOME missing from child env: %q", env)
	}
	ag.Shutdown(context.Background())
}

// TestLocalAgentIdentityConfigured pins the P1-3 root fix: the
// constructor leaves no supervisor identity unset.
func TestLocalAgentIdentityConfigured(t *testing.T) {
	binDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(binDir, "opencode"), []byte("#!/bin/sh\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", binDir+":"+os.Getenv("PATH"))
	ag, err := NewLocalAgent(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	sup, ok := ag.Runner.(*gateway.Supervisor)
	if !ok {
		t.Fatalf("runner = %T", ag.Runner)
	}
	if !sup.Agent.Set || !sup.Agent.AllowSameUID {
		t.Fatalf("agent credential = %+v", sup.Agent)
	}
	if sup.Agent.UID != uint32(os.Geteuid()) {
		t.Fatalf("agent UID = %d, want invoking user %d", sup.Agent.UID, os.Geteuid())
	}
}
