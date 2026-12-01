// Package agentlaunch runs one builder agent under the unprivileged
// agent identity with a fully explicit environment and a fixed
// argument template. It is the only path by which the trusted service
// starts agent execution: the service invokes it via the fixed
// systemd template unit (job id as instance id, job on a spool
// file), and it execs opencode with agentenv-built surroundings plus
// a generated proxy configuration. No secret, token, or secret path
// reaches the child except the scoped proxy token inside its own
// generated config. (The retired sudo/stdin path survives only until
// Prompt48 Phase 4 removes it.)
package agentlaunch

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/PithomLabs/miniapp-studio/agentenv"
	"github.com/PithomLabs/miniapp-studio/models"
	"github.com/PithomLabs/miniapp-studio/spec"
	"github.com/PithomLabs/miniapp-studio/wizard"
)

var rxJobID = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

// MaxJobBytes caps the stdin job description.
const MaxJobBytes = 64 << 10

// MaxArtifactBytes caps the collected spec artifact (spec bound).
const MaxArtifactBytes = 1 << 20

// Job is the inert launcher input: identity, intent, model, and the
// proxy endpoint the generated agent config points at. The workdir is
// derived launcher-side (agent-home/work/<job-id>) because the service
// cannot create agent-writable directories across UIDs; the job crosses
// the sudo boundary on stdin, never argv.
type Job struct {
	JobID       string `json:"job_id"`
	AppID       string `json:"app_id"`
	Intent      string `json:"intent"`
	Model       string `json:"model"`
	AgentHome   string `json:"agent_home"`
	ProxyURL    string `json:"proxy_url"`
	ProxyToken  string `json:"proxy_token"`
	TimeoutSecs int    `json:"timeout_secs"`
}

// Result is the launcher outcome: the verified artifact or an error.
// Stdout of this process carries exactly one JSON Result on success.
type Result struct {
	Spec   []byte `json:"spec"`
	Digest string `json:"digest"`
}

// Validate checks job shape before anything runs: safe job id, app
// identity, bounded intent, model shape, absolute agent home,
// loopback proxy URL, and a sane timeout.
func Validate(job Job) error {
	if !rxJobID.MatchString(job.JobID) {
		return fmt.Errorf("agentlaunch: job id must be 1-64 [A-Za-z0-9_-] chars")
	}
	if err := wizard.CheckAppID(job.AppID); err != nil {
		return fmt.Errorf("agentlaunch: %w", err)
	}
	if len(job.Intent) == 0 || len(job.Intent) > MaxJobBytes/2 {
		return fmt.Errorf("agentlaunch: intent must be 1-%d bytes", MaxJobBytes/2)
	}
	if !models.Valid(job.Model) {
		return fmt.Errorf("agentlaunch: model %q must look like provider/name", job.Model)
	}
	if job.AgentHome == "" || !filepath.IsAbs(job.AgentHome) {
		return fmt.Errorf("agentlaunch: agent home must be absolute")
	}
	if job.ProxyURL == "" || (!strings.HasPrefix(job.ProxyURL, "http://127.0.0.1:") &&
		!strings.HasPrefix(job.ProxyURL, "http://localhost:")) {
		return fmt.Errorf("agentlaunch: proxy URL must be loopback http")
	}
	if job.ProxyToken == "" {
		return fmt.Errorf("agentlaunch: proxy token is required")
	}
	if job.TimeoutSecs < 1 || job.TimeoutSecs > 3600 {
		return fmt.Errorf("agentlaunch: timeout must be 1-3600 seconds")
	}
	return nil
}

// WorkDirFor derives the job workdir launcher-side: agent-home/work/<id>.
// The id charset (validated) makes traversal impossible by construction.
func WorkDirFor(home, jobID string) string {
	return filepath.Join(home, "work", jobID)
}

// Env builds the child's exact environment: the published allowlist,
// nothing inherited. The proxy token travels in the generated agent
// config file, never here — env carries no credentials at all.
func Env(home, tmpdir string) ([]string, error) {
	return agentenv.Build(agentenv.Base("/usr/bin:/bin", home, tmpdir), []string{
		"USER=studio-agent",
		"LOGNAME=studio-agent",
	})
}

// ArgvFor returns the fixed opencode invocation. Intent travels as one
// argv element to exec (no shell), so metacharacters are inert data.
func ArgvFor(job Job) []string {
	return []string{"run", job.Intent, "--model", job.Model, "--format", "json"}
}

// WriteAgentConfig writes the agent's opencode.json pointing model
// traffic at the inference proxy. Singular "provider" with per-provider
// options is the shape opencode 1.19 honors (verified empirically; the
// plural block is dropped by its config compatibility layer).
func WriteAgentConfig(home, provider, model, proxyURL, proxyToken string) error {
	dir := filepath.Join(home, ".config", "opencode")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("agentlaunch: config dir: %w", err)
	}
	doc := map[string]any{
		"$schema": "https://opencode.ai/config.json",
		"provider": map[string]any{
			provider: map[string]any{
				"npm": "@ai-sdk/openai-compatible",
				"options": map[string]string{
					"baseURL": proxyURL + "/v1",
					"apiKey":  proxyToken,
				},
				"models": map[string]any{model: map[string]string{"name": model}},
			},
		},
	}
	raw, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return fmt.Errorf("agentlaunch: encode config: %w", err)
	}
	path := filepath.Join(dir, "opencode.json")
	tmp, err := os.CreateTemp(dir, ".opencode-*.json")
	if err != nil {
		return fmt.Errorf("agentlaunch: temp config: %w", err)
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if _, err := tmp.Write(raw); err != nil {
		tmp.Close()
		return fmt.Errorf("agentlaunch: write config: %w", err)
	}
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return fmt.Errorf("agentlaunch: chmod config: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("agentlaunch: close config: %w", err)
	}
	if err := os.Rename(tmpName, path); err != nil {
		return fmt.Errorf("agentlaunch: install config: %w", err)
	}
	return nil
}

// ResolveBinary locates the agent binary on the launcher's PATH. A
// missing binary fails fast before any job side effects.
func ResolveBinary(name string) (string, error) {
	p, err := exec.LookPath(name)
	if err != nil {
		return "", fmt.Errorf("agentlaunch: resolve %s: %w", name, err)
	}
	return p, nil
}

// SpecArtifactName is the only collected output (mirrors generate).
const SpecArtifactName = "miniappspec.json"

// CollectArtifact reads and bounds the produced spec. Digest
// computation mirrors generate.CheckArtifact semantics.
func CollectArtifact(workDir string) ([]byte, error) {
	raw, err := os.ReadFile(filepath.Join(workDir, SpecArtifactName))
	if err != nil {
		return nil, fmt.Errorf("agentlaunch: collect: %w", err)
	}
	if int64(len(raw)) > spec.MaxSpecBytes {
		return nil, fmt.Errorf("agentlaunch: spec artifact exceeds size bound")
	}
	return raw, nil
}
