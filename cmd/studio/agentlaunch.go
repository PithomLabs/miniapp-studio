// Command studio agent-launch: the sudoers-pinned builder entrypoint.
// Reads one agentlaunch.Job on stdin (never argv — the sudoers rule
// allows no arguments), validates it, writes the agent's proxy-bound
// opencode config, runs opencode with the exact allowlisted environment,
// collects miniappspec.json, and prints one result JSON on stdout.
//
// This process runs as the unprivileged agent identity. It holds the
// scoped proxy token (required to configure opencode) but never the
// real provider key, and its errors never echo the intent or token.
package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/PithomLabs/miniapp-studio/agentlaunch"
)

// agentOpencodeBinary is overridable in tests with a script double.
var agentOpencodeBinary = "opencode"

func runAgentLaunch(args []string) error {
	return runAgentLaunchTo(args, os.Stdin, os.Stdout)
}

func runAgentLaunchTo(args []string, stdin io.Reader, stdout io.Writer) error {
	if len(args) != 0 {
		return fmt.Errorf("usage: studio agent-launch < job.json (no flags; job on stdin)")
	}
	raw, err := io.ReadAll(io.LimitReader(stdin, agentlaunch.MaxJobBytes+1))
	if err != nil {
		return fmt.Errorf("agent-launch: read job: %w", err)
	}
	if len(raw) > agentlaunch.MaxJobBytes {
		return fmt.Errorf("agent-launch: job exceeds size bound")
	}
	var job agentlaunch.Job
	if err := json.Unmarshal(raw, &job); err != nil {
		return fmt.Errorf("agent-launch: malformed job")
	}
	if err := agentlaunch.Validate(job); err != nil {
		return fmt.Errorf("agent-launch: %v", err)
	}
	return executeLaunch(job, stdout)
}

func executeLaunch(job agentlaunch.Job, stdout io.Writer) error {
	scrub := func(s string) string {
		return strings.ReplaceAll(s, job.ProxyToken, "[REDACTED]")
	}
	workDir := agentlaunch.WorkDirFor(job.AgentHome, job.JobID)
	if err := os.MkdirAll(workDir, 0o700); err != nil {
		return fmt.Errorf("agent-launch: workdir: %w", err)
	}
	provider, model, _ := strings.Cut(job.Model, "/")
	if err := agentlaunch.WriteAgentConfig(job.AgentHome, provider, model, job.ProxyURL, job.ProxyToken); err != nil {
		return fmt.Errorf("agent-launch: %v", scrub(err.Error()))
	}
	bin, err := agentlaunch.ResolveBinary(agentOpencodeBinary)
	if err != nil {
		return fmt.Errorf("agent-launch: %v", err)
	}
	env, err := agentlaunch.Env(job.AgentHome, os.TempDir())
	if err != nil {
		return fmt.Errorf("agent-launch: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(job.TimeoutSecs)*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, agentlaunch.ArgvFor(job)...)
	cmd.Dir = workDir
	cmd.Env = env
	// No stdin: non-interactive by construction (question/plan tools
	// stay denied, matching the audited run.ts behavior).
	cmd.Stdin = nil
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("agent-launch: agent failed: %s", scrub(truncErr(out)))
	}
	spec, err := agentlaunch.CollectArtifact(workDir)
	if err != nil {
		return fmt.Errorf("agent-launch: %v", err)
	}
	sum := sha256.Sum256(spec)
	res := agentlaunch.Result{Spec: spec, Digest: "sha256:" + hex.EncodeToString(sum[:])}
	encoded, err := json.Marshal(res)
	if err != nil {
		return fmt.Errorf("agent-launch: encode result: %w", err)
	}
	fmt.Fprintln(stdout, string(encoded))
	return nil
}

// truncErr bounds failure diagnostics; callers scrub tokens first.
func truncErr(out []byte) string {
	s := strings.TrimSpace(string(out))
	if len(s) > 2048 {
		s = s[:2048] + "…"
	}
	if s == "" {
		return "no output"
	}
	return s
}
