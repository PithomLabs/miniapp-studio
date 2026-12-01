// Command studio agent-launch: the builder entrypoint, invoked only by
// the fixed systemd template unit as --job-id %i. It reads the
// validated job from the spool file and writes the result back beside
// it. (The retired sudo/stdin path was deleted in Prompt48 Phase 4.)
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
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/PithomLabs/miniapp-studio/agentlaunch"
)

// agentOpencodeBinary is overridable in tests with a script double.
var agentOpencodeBinary = "opencode"

// agentLogCap bounds the persisted agent transcript (tail kept).
const agentLogCap = 32 << 10

func runAgentLaunch(args []string) error {
	return runAgentLaunchTo(args)
}

func runAgentLaunchTo(args []string) error {
	var jobID, spoolDir string
	fs := flag.NewFlagSet("agent-launch", flag.ContinueOnError)
	fs.StringVar(&jobID, "job-id", "", "job id (systemd instance id); job read from spool")
	fs.StringVar(&spoolDir, "spool-dir", agentlaunch.DefaultSpoolDir, "spool root")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if jobID == "" || fs.NArg() != 0 {
		return fmt.Errorf("usage: studio agent-launch --job-id <id> [--spool-dir <dir>]")
	}
	return runSpoolJob(jobID, spoolDir)
}

// runSpoolJob is the systemd-template mode: the instance id arrives as
// --job-id (controlled %i, re-validated here — never trusted), the job
// is read from its spool file, and the result is written back beside
// it. Stdout carries diagnostics only, never the result.
func runSpoolJob(jobID, spoolDir string) error {
	if !agentlaunch.ValidJobID(jobID) {
		return fmt.Errorf("agent-launch: bad job id %q", jobID)
	}
	jobPath, err := agentlaunch.JobFileFor(spoolDir, jobID)
	if err != nil {
		return fmt.Errorf("agent-launch: %v", err)
	}
	raw, err := os.ReadFile(jobPath)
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
	if job.JobID != jobID {
		return fmt.Errorf("agent-launch: job id mismatch (spool %q, file %q)", jobID, job.JobID)
	}
	resPath, err := agentlaunch.ResultFileFor(spoolDir, jobID)
	if err != nil {
		return fmt.Errorf("agent-launch: %v", err)
	}
	// O_EXCL: a second completion for the same id — replay or double
	// dispatch — fails instead of overwriting.
	res, err := os.OpenFile(resPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return fmt.Errorf("agent-launch: create result: %w", err)
	}
	defer res.Close()
	jobDir, err := agentlaunch.JobDirFor(spoolDir, jobID)
	if err != nil {
		return fmt.Errorf("agent-launch: %v", err)
	}
	return executeLaunch(job, res, jobDir)
}

func executeLaunch(job agentlaunch.Job, stdout io.Writer, spoolJobDir string) error {
	scrub := func(s string) string {
		return strings.ReplaceAll(s, job.ProxyToken, "[REDACTED]")
	}
	workDir := agentlaunch.WorkDirFor(job.AgentHome, job.JobID)
	if err := os.MkdirAll(workDir, 0o700); err != nil {
		return fmt.Errorf("agent-launch: workdir: %w", err)
	}
	// Confinement self-test before opencode starts: prove every
	// directory the runtime legitimately writes, under this exact
	// confinement. Failures name the path + errno precisely.
	if err := agentlaunch.SelfTest(job.AgentHome, workDir, spoolJobDir, os.TempDir()); err != nil {
		return fmt.Errorf("agent-launch: %v", scrub(err.Error()))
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
	// Always persist the transcript: on success it is the audit trail
	// of what the agent did; on collect failure it is the only window
	// into WHY no artifact exists. Scrubbed + bounded, never secret.
	transcript := scrub(string(out))
	if len(transcript) > agentLogCap {
		transcript = "[truncated]..." + transcript[len(transcript)-agentLogCap:]
	}
	_ = os.WriteFile(filepath.Join(workDir, "agent.log"), []byte(transcript), 0o600)
	if err != nil {
		return fmt.Errorf("agent-launch: agent failed: %s", scrub(truncErr(out)))
	}
	spec, err := agentlaunch.CollectArtifact(workDir)
	if err != nil {
		return fmt.Errorf("agent-launch: %v (agent transcript tail: %s)", err, scrub(truncErr(out)))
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
