package machines

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"maps"
	"strings"
	"sync"
	"time"
)

// FakeMachines is the hermetic MachinesAPI: per-app machine
// namespaces, a versioned secrets vault (digests only leave
// it — SecretRef has no Value field, so even the fake cannot
// leak values structurally), TEST-NET IP allocation, and
// fault-injection hooks for the reconcile battery. All
// methods are mutex-guarded (the serializer test hammers
// them concurrently).
type FakeMachines struct {
	mu        sync.Mutex
	apps      map[string]bool
	machines  map[string]map[string]Machine // app -> id -> machine
	seq       int
	secrets   map[string]map[string]fakeSecret // app -> name -> secret
	versions  map[string]int                   // app -> secrets version
	ips       map[string][]IPAssignment        // app -> allocations
	destroyed map[string]bool                  // app\x00id tombstones (wait-for-destroyed)

	creates  int
	lists    int
	starts   int
	stops    int
	restarts int

	// DropCreateResponseOnce emulates the ambiguous timeout:
	// server-side success, client-visible transport loss.
	DropCreateResponseOnce bool
	// DropCreateResponse is the sticky variant (every create).
	DropCreateResponse bool
	// RollbackDroppedCreate additionally removes the
	// server-side machine: the create TRULY failed.
	RollbackDroppedCreate bool
	// FailCreateWith injects a definitive failure.
	FailCreateWith error
	// AutoStart transitions created->started inside WaitMachine
	// when the wanted state is "started" (opt-in: existing fake
	// semantics unchanged by default).
	AutoStart bool
}

type fakeSecret struct {
	value  string
	digest string
}

// NewFakeMachines returns an empty fake (no apps).
func NewFakeMachines() *FakeMachines {
	return &FakeMachines{
		apps:      map[string]bool{},
		machines:  map[string]map[string]Machine{},
		secrets:   map[string]map[string]fakeSecret{},
		versions:  map[string]int{},
		ips:       map[string][]IPAssignment{},
		destroyed: map[string]bool{},
	}
}

// SeedMachine injects a machine RAW (controlled digests for
// mismatch tests — it bypasses create derivation) and
// auto-registers the app.
func (f *FakeMachines) SeedMachine(app string, m Machine) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.apps[app] = true
	if f.machines[app] == nil {
		f.machines[app] = map[string]Machine{}
	}
	f.machines[app][m.ID] = m
}

// Machines returns every machine across apps (counts).
func (f *FakeMachines) Machines() []Machine {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []Machine
	for _, ns := range f.machines {
		for _, m := range ns {
			out = append(out, m)
		}
	}
	return out
}

// Apps lists registered apps (cleanup assertions).
func (f *FakeMachines) Apps() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []string
	for a := range f.apps {
		out = append(out, a)
	}
	return out
}

// CreateCalls counts CreateMachine invocations.
func (f *FakeMachines) CreateCalls() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.creates
}

// ListCalls counts ListMachines invocations.
func (f *FakeMachines) ListCalls() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.lists
}

func (f *FakeMachines) knownApp(app string) bool { return f.apps[app] }

// fakeDigestOf derives the observed digest: digest-form URIs
// echo their digest; anything else synthesizes a stable one
// (the fake never consults a registry).
func fakeDigestOf(uri string) string {
	if i := strings.LastIndex(uri, "@"); i >= 0 {
		if d := uri[i+1:]; strings.HasPrefix(d, "sha256:") {
			return d
		}
	}
	sum := sha256.Sum256([]byte("fake-image:" + uri))
	return "sha256:" + hex.EncodeToString(sum[:])
}

func (f *FakeMachines) CreateApp(ctx context.Context, name, orgSlug string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if name == "" || orgSlug == "" {
		return &DeniedError{Op: "create-app", Detail: "name and org required"}
	}
	f.apps[name] = true
	return nil
}

func (f *FakeMachines) DeleteApp(ctx context.Context, name string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.apps[name] {
		return &NotFoundError{Resource: "app " + name}
	}
	delete(f.apps, name)
	delete(f.machines, name)
	delete(f.secrets, name)
	delete(f.versions, name)
	delete(f.ips, name)
	return nil
}

func (f *FakeMachines) CreateMachine(ctx context.Context, app string, req CreateRequest) (Machine, error) {
	var zero Machine
	f.mu.Lock()
	defer f.mu.Unlock()
	f.creates++
	if err := req.Validate(); err != nil {
		return zero, err
	}
	if !f.knownApp(app) {
		return zero, &NotFoundError{Resource: "app " + app}
	}
	if f.FailCreateWith != nil {
		return zero, f.FailCreateWith
	}
	f.seq++
	state := "created"
	if req.SkipLaunch {
		state = "stopped"
	}
	m := Machine{
		ID:       fmt.Sprintf("m-%d", f.seq),
		Name:     req.Name,
		State:    state,
		Image:    ImageRef{Digest: fakeDigestOf(req.ImageURI)},
		Metadata: maps.Clone(req.Metadata),
	}
	if f.machines[app] == nil {
		f.machines[app] = map[string]Machine{}
	}
	f.machines[app][m.ID] = m
	drop := f.DropCreateResponseOnce || f.DropCreateResponse
	f.DropCreateResponseOnce = false
	if drop {
		if f.RollbackDroppedCreate {
			delete(f.machines[app], m.ID)
		}
		return zero, &AmbiguousError{Op: "create-machine", Err: fmt.Errorf("injected response loss")}
	}
	return m, nil
}

func (f *FakeMachines) GetMachine(ctx context.Context, app, id string) (Machine, error) {
	var zero Machine
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.knownApp(app) {
		return zero, &NotFoundError{Resource: "app " + app}
	}
	m, ok := f.machines[app][id]
	if !ok {
		return zero, &NotFoundError{Resource: "machine " + id}
	}
	return m, nil
}

// DeleteMachine mirrors the live precondition: ordinary delete
// only from stopped/suspended/failed/pending/archived; other
// states return a 412-shaped ConflictError unless force.
func (f *FakeMachines) DeleteMachine(ctx context.Context, app, id string, force ...bool) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.knownApp(app) {
		return &NotFoundError{Resource: "app " + app}
	}
	m, ok := f.machines[app][id]
	if !ok {
		return &NotFoundError{Resource: "machine " + id}
	}
	if !(len(force) > 0 && force[0]) {
		switch m.State {
		case "stopped", "suspended", "failed", "pending", "archived":
		default:
			return &ConflictError{Op: "delete-machine", Detail: fmt.Sprintf("status 412: machine state %q is not deletable without force", m.State)}
		}
	}
	delete(f.machines[app], id)
	if f.destroyed == nil {
		f.destroyed = map[string]bool{}
	}
	f.destroyed[app+"\x00"+id] = true
	return nil
}

// WaitMachine returns immediately: states never transition
// in the fake unless AutoStart is set (created->started on
// wait-for-started), so a non-matching want is already a
// timeout (surfaced ambiguous, like the live client).
func (f *FakeMachines) WaitMachine(ctx context.Context, app, id, state string, timeout time.Duration) (WaitMachineResponse, error) {
	var zero WaitMachineResponse
	f.mu.Lock()
	defer f.mu.Unlock()
	m, ok := f.machines[app][id]
	if !ok {
		if f.destroyed[app+"\x00"+id] && (state == "destroyed" || state == "settled") {
			return WaitMachineResponse{OK: true, State: "destroyed", Version: id}, nil
		}
		return zero, &NotFoundError{Resource: "machine " + id}
	}
	if f.AutoStart && state == "started" && m.State == "created" {
		m.State = "started"
		f.machines[app][id] = m
	}
	if m.State != state {
		return zero, &AmbiguousError{Op: "wait-machine", Err: fmt.Errorf("state %q unreachable in fake", state)}
	}
	return WaitMachineResponse{OK: true, State: m.State, Version: m.ID}, nil
}

// StartMachine transitions any existing machine to started and
// returns the documented StartMachineResponse shape.
func (f *FakeMachines) StartMachine(ctx context.Context, app, id string, timeout time.Duration) (StartMachineResponse, error) {
	var zero StartMachineResponse
	f.mu.Lock()
	defer f.mu.Unlock()
	f.starts++
	m, ok := f.machines[app][id]
	if !ok {
		return zero, &NotFoundError{Resource: "machine " + id}
	}
	prev := m.State
	m.State = "started"
	f.machines[app][id] = m
	return StartMachineResponse{PreviousState: prev}, nil
}

// StopMachine transitions any existing machine to stopped.
func (f *FakeMachines) StopMachine(ctx context.Context, app, id string, timeout time.Duration) (OkResponse, error) {
	var zero OkResponse
	f.mu.Lock()
	defer f.mu.Unlock()
	f.stops++
	m, ok := f.machines[app][id]
	if !ok {
		return zero, &NotFoundError{Resource: "machine " + id}
	}
	m.State = "stopped"
	f.machines[app][id] = m
	return OkResponse{OK: true}, nil
}

// RestartMachine transitions any existing machine to started
// (stop+start collapsed; G4-01 contract proof uses counters).
func (f *FakeMachines) RestartMachine(ctx context.Context, app, id string, timeout time.Duration) (OkResponse, error) {
	var zero OkResponse
	f.mu.Lock()
	defer f.mu.Unlock()
	f.restarts++
	m, ok := f.machines[app][id]
	if !ok {
		return zero, &NotFoundError{Resource: "machine " + id}
	}
	m.State = "started"
	f.machines[app][id] = m
	return OkResponse{OK: true}, nil
}

// StartCalls counts StartMachine invocations.
func (f *FakeMachines) StartCalls() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.starts
}

// StopCalls counts StopMachine invocations.
func (f *FakeMachines) StopCalls() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.stops
}

// RestartCalls counts RestartMachine invocations.
func (f *FakeMachines) RestartCalls() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.restarts
}

func (f *FakeMachines) HealthCheck(ctx context.Context, app, id string, timeout time.Duration) (Machine, error) {
	if _, err := f.WaitMachine(ctx, app, id, "started", timeout); err != nil {
		return Machine{}, err
	}
	return f.GetMachine(ctx, app, id)
}

func (f *FakeMachines) ListMachines(ctx context.Context, app string, sel MetadataSelector) ([]Machine, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.lists++
	if !f.knownApp(app) {
		return nil, &NotFoundError{Resource: "app " + app}
	}
	var out []Machine
	for _, m := range f.machines[app] {
		match := true
		for k, v := range sel {
			if m.Metadata[k] != v {
				match = false
				break
			}
		}
		if match {
			out = append(out, m)
		}
	}
	return out, nil
}

func (f *FakeMachines) SecretsSet(ctx context.Context, app string, values map[string]string) (SetSecretsResult, error) {
	var zero SetSecretsResult
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.knownApp(app) {
		return zero, &NotFoundError{Resource: "app " + app}
	}
	if len(values) == 0 {
		return zero, &DeniedError{Op: "secrets-set", Detail: "empty set refused (no-op hides bugs)"}
	}
	if f.secrets[app] == nil {
		f.secrets[app] = map[string]fakeSecret{}
		f.versions[app] = 0
	}
	f.versions[app]++
	out := SetSecretsResult{Version: f.versions[app]}
	for name, value := range values {
		sum := sha256.Sum256([]byte("fake-secret:" + name + "\x00" + value))
		d := hex.EncodeToString(sum[:])[:32]
		f.secrets[app][name] = fakeSecret{value: value, digest: d}
		out.Secrets = append(out.Secrets, SecretRef{Name: name, Digest: d})
	}
	return out, nil
}

func (f *FakeMachines) SecretsList(ctx context.Context, app string) ([]SecretRef, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.knownApp(app) {
		return nil, &NotFoundError{Resource: "app " + app}
	}
	var out []SecretRef
	for name, s := range f.secrets[app] {
		out = append(out, SecretRef{Name: name, Digest: s.digest})
	}
	return out, nil
}

func (f *FakeMachines) SecretsDelete(ctx context.Context, app, name string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.knownApp(app) {
		return &NotFoundError{Resource: "app " + app}
	}
	if _, ok := f.secrets[app][name]; !ok {
		return &NotFoundError{Resource: "secret " + name}
	}
	delete(f.secrets[app], name)
	return nil
}

func (f *FakeMachines) EnsurePublicNetworking(ctx context.Context, app, ipType string) (IPAssignment, error) {
	var zero IPAssignment
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.knownApp(app) {
		return zero, &NotFoundError{Resource: "app " + app}
	}
	if ipType == "" {
		return zero, &DeniedError{Op: "ensure-networking", Detail: "ip type required"}
	}
	for _, a := range f.ips[app] {
		if a.Type == ipType {
			return a, nil
		}
	}
	// TEST-NET-3 (RFC 5737): documentation range, never real.
	got := IPAssignment{IP: fmt.Sprintf("203.0.113.%d", len(f.ips[app])+1), Type: ipType}
	f.ips[app] = append(f.ips[app], got)
	return got, nil
}
