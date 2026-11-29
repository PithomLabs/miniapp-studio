package sandbox

import (
	"testing"

	"github.com/PithomLabs/miniapp-studio/agentenv"
)

// TestRunEnvPolicyClean pins the container allowlist to the unified
// agent policy: every key the runner passes with -e must be acceptable
// to agentenv, so no future edit can smuggle a credential name into
// artifact execution.
func TestRunEnvPolicyClean(t *testing.T) {
	var extras []string
	for k, v := range runEnv {
		extras = append(extras, k+"="+v)
	}
	if _, err := agentenv.Build(agentenv.Vars{}, extras); err != nil {
		t.Fatalf("runEnv violates agent policy: %v", err)
	}
	if len(runEnv) == 0 {
		t.Fatal("runEnv is empty")
	}
}
