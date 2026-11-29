package control

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"time"

	"github.com/PithomLabs/miniapp-studio/agentlaunch"
)

// SudoLauncher implements Launcher by invoking the pinned launcher
// binary as the agent identity: fixed argv (`sudo -u <agent> <launcher
// path>`, never any passthrough), job JSON on stdin, result JSON on
// stdout. The sudoers rule mirrors this shape exactly, so anything
// else refuses at the sudo layer before Studio code runs.
type SudoLauncher struct {
	// SudoPath is the sudo binary (default "sudo", resolved on PATH).
	SudoPath string
	// LauncherPath is the installed studio binary plus its fixed
	// agent-launch subcommand (/usr/local/bin/studio in production;
	// sudoers pins the exact argv including the subcommand).
	LauncherPath string
	// AgentUser is the unprivileged agent identity (studio-agent).
	AgentUser string
	// AgentHome is the agent identity's home (scratch + config roots).
	AgentHome string
	// ProxyURL/ProxyToken address the inference proxy for generated
	// agent configs. The token is scoped (inference only) and travels
	// solely on the launcher's stdin, never argv or env.
	ProxyURL   string
	ProxyToken string
	// ModelMap translates Studio model ids to agent-facing proxy ids
	// (keys of the proxy's model table).
	ModelMap map[string]string
	// Timeout bounds one launch (default 10 minutes).
	Timeout time.Duration
}

// DefaultLaunchTimeout bounds agent generation when unset.
const DefaultLaunchTimeout = 10 * time.Minute

// Run executes one generation job and returns the verified artifact.
// The artifact digest is recomputed over the received bytes: the sudo
// boundary is trusted for execution, not for data integrity.
func (l SudoLauncher) Run(ctx context.Context, job LaunchJob) (DispatchResult, error) {
	scrub := func(s string) string {
		if l.ProxyToken == "" {
			return s
		}
		return strings.ReplaceAll(s, l.ProxyToken, "[REDACTED]")
	}
	if l.LauncherPath == "" || l.AgentUser == "" || l.AgentHome == "" {
		return DispatchResult{}, fmt.Errorf("control: launcher not configured")
	}
	if job.AppID == "" || job.Intent == "" {
		return DispatchResult{}, fmt.Errorf("control: launch job needs app id and intent")
	}
	facing, ok := l.ModelMap[job.Model]
	if !ok || facing == "" {
		return DispatchResult{}, fmt.Errorf("control: no agent-facing model for %q", job.Model)
	}
	timeout := l.Timeout
	if timeout <= 0 {
		timeout = DefaultLaunchTimeout
	}
	ajob := agentlaunch.Job{
		JobID:       newJobID(),
		AppID:       job.AppID,
		Intent:      job.Intent,
		Model:       facing,
		AgentHome:   l.AgentHome,
		ProxyURL:    l.ProxyURL,
		ProxyToken:  l.ProxyToken,
		TimeoutSecs: int(timeout / time.Second),
	}
	if err := agentlaunch.Validate(ajob); err != nil {
		return DispatchResult{}, fmt.Errorf("control: %v", scrub(err.Error()))
	}
	encoded, err := json.Marshal(ajob)
	if err != nil {
		return DispatchResult{}, fmt.Errorf("control: encode job: %w", err)
	}
	sudo := l.SudoPath
	if sudo == "" {
		sudo = "sudo"
	}
	// Fixed argv: no job content here, ever (sudoers pins this exact
	// shape, subcommand included).
	cmd := exec.CommandContext(ctx, sudo, "-u", l.AgentUser, l.LauncherPath, "agent-launch")
	cmd.Stdin = bytes.NewReader(encoded)
	// Minimal explicit environment; sudo's env_reset scrubs the rest.
	cmd.Env = []string{"PATH=/usr/bin:/bin"}
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &limitedWriter{W: &stdout, N: MaxResponseBytes + 1}
	cmd.Stderr = &limitedWriter{W: &stderr, N: 8193}
	if err := cmd.Run(); err != nil {
		var tooBig tooBigError
		if errors.As(err, &tooBig) {
			return DispatchResult{}, fmt.Errorf("control: launcher output exceeds bound")
		}
		return DispatchResult{}, fmt.Errorf("control: launcher failed: %s",
			scrub(truncBounded(stderr.String(), 2048)))
	}
	var res agentlaunch.Result
	if err := json.Unmarshal(stdout.Bytes(), &res); err != nil {
		return DispatchResult{}, fmt.Errorf("control: decode launcher result: %w", err)
	}
	sum := sha256.Sum256(res.Spec)
	if res.Digest != "sha256:"+hex.EncodeToString(sum[:]) {
		return DispatchResult{}, fmt.Errorf("control: artifact digest mismatch")
	}
	return DispatchResult{Spec: res.Spec, Digest: res.Digest}, nil
}

// newJobID mints a launcher-safe job id (charset-constrained).
func newJobID() string {
	var b [8]byte
	_, _ = rand.Read(b[:])
	return "job-" + hex.EncodeToString(b[:])
}

func truncBounded(s string, n int) string {
	s = strings.TrimSpace(s)
	if len(s) > n {
		s = s[:n] + "…"
	}
	if s == "" {
		return "no output"
	}
	return s
}

// tooBigError aborts a child whose output exceeds its bound.
type tooBigError struct{}

func (tooBigError) Error() string { return "output exceeds bound" }

// limitedWriter caps writes with an error (honoring the Writer
// contract), so a runaway child cannot exhaust memory.
type limitedWriter struct {
	W io.Writer
	N int64
}

func (l *limitedWriter) Write(p []byte) (int, error) {
	if l.N <= 0 {
		return 0, tooBigError{}
	}
	if int64(len(p)) > l.N {
		p = p[:l.N]
		n, err := l.W.Write(p)
		l.N -= int64(n)
		if err != nil {
			return n, err
		}
		return n, tooBigError{}
	}
	n, err := l.W.Write(p)
	l.N -= int64(n)
	return n, err
}
