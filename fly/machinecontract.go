package fly

// G4-01 2b Machine contract (V3 §10): the deterministic authority
// runtime surface — web/worker process roles, SIGINT graceful
// shutdown with a sized kill timeout, stop-claim -> drain ->
// pool-close ordering, autostop discipline via Start/Stop verbs,
// crash/restart adoption through the machines reconciler, and
// orphan sweeping by deployment-id. Live Fly shapes are
// docs-derived behind the existing LiveProof-gated client; G4
// proves semantics on FakeMachines only (hosted proof is G6).

import (
	"context"
	"fmt"
	"os/signal"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/PithomLabs/miniapp-studio/fly/machines"
)

// Machine process roles (V3 §10 [processes] web+worker).
const (
	ProcessWeb    = "web"
	ProcessWorker = "worker"
)

// MachineSpec is the validated 2b Machine intent.
type MachineSpec struct {
	App         string
	DeployID    string
	ImageURI    string
	Region      string
	Processes   []string
	Env         map[string]string
	KillTimeout time.Duration
	DrainBound  time.Duration
}

// MaxKillTimeout bounds the sized kill timeout (A5 discipline: a
// timeout must exist and be finite, never unbounded).
const MaxKillTimeout = 10 * time.Minute

// Validate fail-closes on incomplete or unsafe specs. Env is
// configuration only: secret-shaped keys are refused (secrets go
// through SecretsSet, never env — credential-boundary rule).
func (s MachineSpec) Validate() error {
	if s.App == "" || s.DeployID == "" || s.ImageURI == "" {
		return fmt.Errorf("machine contract: app, deploy ID and image URI are required")
	}
	if len(s.Processes) == 0 {
		return fmt.Errorf("machine contract: at least one process role (web|worker) is required")
	}
	seen := map[string]bool{}
	for _, p := range s.Processes {
		if p != ProcessWeb && p != ProcessWorker {
			return fmt.Errorf("machine contract: unknown process role %q", p)
		}
		if seen[p] {
			return fmt.Errorf("machine contract: duplicate process role %q", p)
		}
		seen[p] = true
	}
	if s.KillTimeout <= 0 || s.KillTimeout > MaxKillTimeout {
		return fmt.Errorf("machine contract: kill timeout %v outside (0, %v]", s.KillTimeout, MaxKillTimeout)
	}
	if s.DrainBound <= 0 || s.DrainBound > s.KillTimeout {
		return fmt.Errorf("machine contract: drain bound %v must be in (0, kill timeout %v]", s.DrainBound, s.KillTimeout)
	}
	for k, v := range s.Env {
		if k == "" {
			return fmt.Errorf("machine contract: empty env key")
		}
		if isSecretShapedKey(k) {
			return fmt.Errorf("machine contract: env key %q is secret-shaped; use SecretsSet, never env (credential boundary)", k)
		}
		_ = v
	}
	return nil
}

func isSecretShapedKey(k string) bool {
	ku := strings.ToUpper(k)
	for _, frag := range []string{"SECRET", "TOKEN", "PASSWORD", "PASSWD", "API_KEY", "APIKEY", "PRIVATE_KEY", "CREDENTIAL"} {
		if strings.Contains(ku, frag) {
			return true
		}
	}
	return false
}

// SignalContext returns a context cancelled on SIGINT/SIGTERM
// (the graceful-shutdown signal pair). The returned stop func
// must be called for cleanup.
func SignalContext(parent context.Context) (context.Context, context.CancelFunc) {
	return signal.NotifyContext(parent, syscall.SIGINT, syscall.SIGTERM)
}

// MachineRuntime composes the machines reconciler with the
// t1/lifecycle Manager: starters create-or-adopt and start the
// machine; drain hooks stop claiming, stop the machine boundedly,
// then close pools — in that order, recorded in Events.
type MachineRuntime struct {
	api       machines.MachinesAPI
	rec       *machines.Reconciler
	spec      MachineSpec
	poolClose func() error

	mu        sync.Mutex
	started   bool
	draining  bool
	drained   bool
	machineID string
	events    []string
}

// NewMachineRuntime validates spec and wires the lifecycle hooks.
// poolClose may be nil (no pool to close); it runs last in drain.
func NewMachineRuntime(api machines.MachinesAPI, spec MachineSpec, poolClose func() error) (*MachineRuntime, error) {
	if api == nil {
		return nil, fmt.Errorf("machine runtime: MachinesAPI is required")
	}
	if err := spec.Validate(); err != nil {
		return nil, err
	}
	// Drain ordering is implemented inline rather than via
	// t1/lifecycle.Manager: the root module deliberately has no
	// t1 dependency edge (pinned inventory), and this runtime is
	// a single-purpose composition. Semantics mirror Manager:
	// starters run once, Ready/Claim gate on started&&!draining,
	// drain hooks run sequentially under a bounded context, and
	// Drain is idempotent.
	return &MachineRuntime{api: api, rec: machines.NewReconcilerWithResolver(api, machines.ResolveDigestSet), spec: spec, poolClose: poolClose}, nil
}

func (r *MachineRuntime) record(ev string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.events = append(r.events, ev)
}

// Events returns a copy of the recorded lifecycle events.
func (r *MachineRuntime) Events() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string{}, r.events...)
}

// MachineID returns the adopted/created machine ID ("" pre-start).
func (r *MachineRuntime) MachineID() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.machineID
}

func (r *MachineRuntime) startMachine(ctx context.Context) error {
	req := machines.CreateRequest{
		DeployID: r.spec.DeployID,
		Name:     machines.NameForDeploy(r.spec.DeployID),
		ImageURI: r.spec.ImageURI,
		Metadata: map[string]string{
			"deployment-id": r.spec.DeployID,
			"image-digest":  imageDigestOf(r.spec.ImageURI),
			"studio-role":   "2b",
			"processes":     strings.Join(r.spec.Processes, ","),
		},
		Region: r.spec.Region,
		Env:    r.spec.Env,
	}
	m, _, err := r.rec.Create(ctx, r.spec.App, req)
	if err != nil {
		return err
	}
	r.mu.Lock()
	r.machineID = m.ID
	r.mu.Unlock()
	if m.State != "started" {
		if _, err := r.api.StartMachine(ctx, r.spec.App, m.ID, r.spec.KillTimeout); err != nil {
			return err
		}
	}
	if _, err := r.api.HealthCheck(ctx, r.spec.App, m.ID, r.spec.KillTimeout); err != nil {
		return err
	}
	r.record("machine-started")
	return nil
}

func (r *MachineRuntime) stopMachine(ctx context.Context) error {
	id := r.MachineID()
	if id == "" {
		return nil
	}
	if _, err := r.api.StopMachine(ctx, r.spec.App, id, r.spec.KillTimeout); err != nil {
		return err
	}
	r.record("machine-stopped")
	return nil
}

// Start creates-or-adopts and starts the machine (wait healthy).
// Ready/Claim become true only after Start succeeds.
func (r *MachineRuntime) Start(ctx context.Context) error {
	r.mu.Lock()
	if r.started || r.draining || r.drained {
		r.mu.Unlock()
		return fmt.Errorf("machine runtime: Start called in state started=%v draining=%v drained=%v", r.started, r.draining, r.drained)
	}
	r.mu.Unlock()
	if err := r.startMachine(ctx); err != nil {
		return err
	}
	r.mu.Lock()
	r.started = true
	r.mu.Unlock()
	return nil
}

// Ready reports lifecycle readiness (false before start and from
// drain begin).
func (r *MachineRuntime) Ready() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.started && !r.draining && !r.drained
}

// Claim reports whether new work may be claimed (same gate as Ready).
func (r *MachineRuntime) Claim() bool { return r.Ready() }

// Drain executes stop-claim -> machine stop (bounded by the spec
// kill timeout) -> pool close, within the spec drain bound.
// Idempotent: a second Drain is a no-op success.
func (r *MachineRuntime) Drain(ctx context.Context) error {
	r.mu.Lock()
	if r.drained {
		r.mu.Unlock()
		return nil
	}
	r.draining = true
	r.mu.Unlock()
	dctx, cancel := context.WithTimeout(ctx, r.spec.DrainBound)
	defer cancel()
	r.record("stop-claim")
	var errs []error
	if err := r.stopMachine(dctx); err != nil {
		errs = append(errs, err)
	}
	if r.poolClose != nil {
		if err := r.poolClose(); err != nil {
			errs = append(errs, err)
		}
	}
	r.record("pool-closed")
	r.mu.Lock()
	r.drained = true
	r.mu.Unlock()
	if len(errs) > 0 {
		return errs[0]
	}
	return nil
}

// Restart restarts the adopted machine and waits healthy
// (crash/restart path; adoption already happened at Start).
func (r *MachineRuntime) Restart(ctx context.Context) error {
	id := r.MachineID()
	if id == "" {
		return fmt.Errorf("machine runtime: restart before start")
	}
	if _, err := r.api.RestartMachine(ctx, r.spec.App, id, r.spec.KillTimeout); err != nil {
		return err
	}
	if _, err := r.api.HealthCheck(ctx, r.spec.App, id, r.spec.KillTimeout); err != nil {
		return err
	}
	r.record("machine-restarted")
	return nil
}

func imageDigestOf(uri string) string {
	if i := strings.LastIndex(uri, "@"); i >= 0 {
		return uri[i+1:]
	}
	return ""
}

// SweepOrphanMachines deletes machines in app that are POSITIVELY
// identified as stale Studio deployments: a non-empty
// deployment-id AND the studio-role=2b marker written by
// MachineRuntime at provision, with the deployment-id not in
// keep. Missing, malformed, or unmarked ownership metadata is
// UNKNOWN — never proof of orphanhood — and is preserved
// (OBS-A: absence of identity must not authorize deletion).
// Returns deleted IDs sorted.
func SweepOrphanMachines(ctx context.Context, api machines.MachinesAPI, app string, keep map[string]bool) ([]string, error) {
	all, err := api.ListMachines(ctx, app, machines.MetadataSelector{})
	if err != nil {
		return nil, err
	}
	var deleted []string
	for _, m := range all {
		dep := strings.TrimSpace(m.Metadata["deployment-id"])
		marker := strings.TrimSpace(m.Metadata["studio-role"])
		if dep == "" || marker != "2b" {
			continue // unknown ownership: do not auto-delete
		}
		if keep[dep] {
			continue
		}
		// Lifecycle-aware deletion (Bug6): the live API refuses
		// ordinary delete outside stopped/suspended/failed/
		// pending/archived (412). Stop first (bounded), then
		// delete — never force-kill an owned-identity machine.
		switch m.State {
		case "stopped", "suspended", "failed", "pending", "archived":
		default:
			if _, err := api.StopMachine(ctx, app, m.ID, 30*time.Second); err != nil {
				return deleted, fmt.Errorf("machine sweep: stop %s: %w", m.ID, err)
			}
		}
		if err := api.DeleteMachine(ctx, app, m.ID); err != nil {
			return deleted, fmt.Errorf("machine sweep: delete %s: %w", m.ID, err)
		}
		deleted = append(deleted, m.ID)
	}
	sort.Strings(deleted)
	return deleted, nil
}
