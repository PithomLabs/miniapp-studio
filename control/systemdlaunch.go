package control

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/PithomLabs/miniapp-studio/agentlaunch"
)

// AgentTemplate is the fixed systemd template unit owning agent
// execution. Instances carry only the validated job id; no command,
// properties, or environment ever cross into the manager.
const AgentTemplate = "studio-agent-job@.service"

// DefaultLaunchTimeout bounds agent generation when unset.
const DefaultLaunchTimeout = 10 * time.Minute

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

// SystemdLauncher implements Launcher through the system service
// manager: the job file is staged in the spool dir, then a fixed-argv
// `systemctl start <template><id>` begins the agent instance. The
// manager performs the UID transition — the control plane keeps
// NoNewPrivileges and acquires nothing itself. Polkit authorizes only
// start/stop of this exact template for the service identity.
type SystemdLauncher struct {
	// Systemctl is the manager client (default "systemctl" on PATH;
	// tests inject a script double).
	Systemctl string
	// SpoolDir is the job spool root (default agentlaunch.DefaultSpoolDir).
	SpoolDir string
	// AgentHome is the unprivileged agent identity's home.
	AgentHome string
	// ProxyURL/ProxyToken address the inference proxy for generated
	// agent configs. The token travels solely in the job file, never
	// argv or env.
	ProxyURL   string
	ProxyToken string
	// ModelMap translates Studio model ids to agent-facing proxy ids.
	ModelMap map[string]string
	// Timeout bounds one launch (default 10 minutes).
	Timeout time.Duration
	// PollInterval bounds result polling (default 500ms; tests shrink it).
	PollInterval time.Duration
}

// Run dispatches one generation job and returns the verified artifact.
// Uniqueness comes from the minted id + O_EXCL spool creation — never
// from systemd's start semantics (start is idempotent by design).
func (l SystemdLauncher) Run(ctx context.Context, job LaunchJob) (DispatchResult, error) {
	scrub := func(s string) string {
		if l.ProxyToken == "" {
			return s
		}
		return strings.ReplaceAll(s, l.ProxyToken, "[REDACTED]")
	}
	spool := l.SpoolDir
	if spool == "" {
		spool = agentlaunch.DefaultSpoolDir
	}
	stage := func(s string, err error) (DispatchResult, error) {
		return DispatchResult{}, &StageError{Stage: s, Err: err}
	}
	if l.AgentHome == "" {
		return stage(StageRuntime, fmt.Errorf("control: launcher not configured"))
	}
	if job.AppID == "" || job.Intent == "" {
		return stage(StageRuntime, fmt.Errorf("control: launch job needs app id and intent"))
	}
	facing, ok := l.ModelMap[job.Model]
	if !ok || facing == "" {
		return stage(StageRuntime, fmt.Errorf("control: no agent-facing model for %q", job.Model))
	}
	timeout := l.Timeout
	if timeout <= 0 {
		timeout = DefaultLaunchTimeout
	}
	timeoutSecs := int(timeout / time.Second)
	if timeoutSecs < 1 {
		timeoutSecs = 1 // sub-second control timeouts still need a valid job bound
	}
	jobID := job.JobID
	if jobID == "" {
		jobID = newJobID()
	}
	ajob := agentlaunch.Job{
		JobID:       jobID,
		AppID:       job.AppID,
		Intent:      job.Intent,
		Model:       facing,
		AgentHome:   l.AgentHome,
		ProxyURL:    l.ProxyURL,
		ProxyToken:  l.ProxyToken,
		TimeoutSecs: timeoutSecs,
	}
	if err := agentlaunch.Validate(ajob); err != nil {
		return stage(StageRuntime, fmt.Errorf("control: %v", scrub(err.Error())))
	}
	encoded, err := json.Marshal(ajob)
	if err != nil {
		return stage(StageRuntime, fmt.Errorf("control: encode job: %w", err))
	}
	// O_EXCL creation is the replay/collision gate: a duplicate id
	// fails here, before any unit is started.
	if err := agentlaunch.WriteJobFile(spool, ajob.JobID, encoded); err != nil {
		return stage(StageRuntime, fmt.Errorf("control: stage job: %w", err))
	}
	jobDir, _ := agentlaunch.JobDirFor(spool, ajob.JobID)
	defer os.RemoveAll(jobDir) // terminal state never lingers in the spool
	unit := "studio-agent-job@" + ajob.JobID + ".service"
	collect := func(raw []byte) (DispatchResult, error) {
		var res agentlaunch.Result
		if err := json.Unmarshal(raw, &res); err != nil {
			return stage(StageCollect, fmt.Errorf("control: decode launcher result: %w", err))
		}
		sum := sha256.Sum256(res.Spec)
		if res.Digest != "sha256:"+hex.EncodeToString(sum[:]) {
			return stage(StageCollect, fmt.Errorf("control: artifact digest mismatch"))
		}
		return DispatchResult{Spec: res.Spec, Digest: res.Digest}, nil
	}
	if out, err := l.systemctl(ctx, "start", unit); err != nil {
		// A failed start with a completed result means the agent ran:
		// route to collect (decode/digest decide) instead of blaming
		// launch. No result means dispatch never established.
		if raw, found, rerr := agentlaunch.ReadResultFile(spool, ajob.JobID); rerr != nil {
			return stage(StageCollect, fmt.Errorf("control: %v", scrub(rerr.Error())))
		} else if found {
			return collect(raw)
		}
		return stage(StageLaunch, fmt.Errorf("control: start %s: %s",
			unit, scrub(truncBounded(string(out), 512))))
	}
	poll := l.PollInterval
	if poll <= 0 {
		poll = 500 * time.Millisecond
	}
	deadline := time.Now().Add(timeout)
	for {
		raw, found, err := agentlaunch.ReadResultFile(spool, ajob.JobID)
		if err != nil {
			_, _ = l.systemctl(context.Background(), "stop", unit)
			return stage(StageCollect, fmt.Errorf("control: %v", scrub(err.Error())))
		}
		if found {
			return collect(raw)
		}
		if time.Now().After(deadline) {
			_, _ = l.systemctl(context.Background(), "stop", unit)
			return stage(StageExecute, fmt.Errorf("control: launch %s timed out", ajob.JobID))
		}
		select {
		case <-ctx.Done():
			_, _ = l.systemctl(context.Background(), "stop", unit)
			return stage(StageExecute, fmt.Errorf("control: launch %s cancelled", ajob.JobID))
		case <-time.After(poll):
		}
	}
}

// systemctl runs one fixed-shape manager call: exactly a verb plus an
// instance of the pinned template. Anything else is a programming
// error and fails before exec.
func (l SystemdLauncher) systemctl(ctx context.Context, verb, unit string) ([]byte, error) {
	if verb != "start" && verb != "stop" {
		return nil, fmt.Errorf("control: forbidden systemctl verb %q", verb)
	}
	id, ok := strings.CutPrefix(unit, "studio-agent-job@")
	var id2 string
	if ok {
		id2, ok = strings.CutSuffix(id, ".service")
	}
	if !ok || !agentlaunch.ValidJobID(id2) {
		return nil, fmt.Errorf("control: forbidden systemctl unit %q", unit)
	}
	bin := l.Systemctl
	if bin == "" {
		bin = "systemctl"
	}
	cmd := exec.CommandContext(ctx, bin, verb, unit)
	cmd.Env = []string{"PATH=/usr/bin:/bin"}
	out, err := cmd.CombinedOutput()
	if err != nil {
		return out, fmt.Errorf("control: systemctl %s %s: %w", verb, unit, err)
	}
	return out, nil
}
