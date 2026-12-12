package fly

// G4-01 Machine contract tests on FakeMachines: spec validation,
// start/readiness, drain order (stop-claim -> machine stop ->
// pool close), restart adoption without duplicate create, orphan
// sweep, and SIGINT context cancellation.

import (
	"context"
	"os"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/PithomLabs/miniapp-studio/fly/machines"
)

func testMachineSpec() MachineSpec {
	return MachineSpec{
		App: "app-1", DeployID: "dep-1",
		ImageURI:    "registry.example/app@sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		Processes:   []string{ProcessWeb, ProcessWorker},
		KillTimeout: 30 * time.Second,
		DrainBound:  20 * time.Second,
	}
}

func TestMachineSpecValidation(t *testing.T) {
	good := testMachineSpec()
	if err := good.Validate(); err != nil {
		t.Fatalf("valid spec rejected: %v", err)
	}
	bad := []func(*MachineSpec){
		func(s *MachineSpec) { s.App = "" },
		func(s *MachineSpec) { s.DeployID = "" },
		func(s *MachineSpec) { s.ImageURI = "" },
		func(s *MachineSpec) { s.Processes = nil },
		func(s *MachineSpec) { s.Processes = []string{"bogus"} },
		func(s *MachineSpec) { s.Processes = []string{"web", "web"} },
		func(s *MachineSpec) { s.KillTimeout = 0 },
		func(s *MachineSpec) { s.KillTimeout = MaxKillTimeout + time.Second },
		func(s *MachineSpec) { s.DrainBound = 0 },
		func(s *MachineSpec) { s.DrainBound = s.KillTimeout + time.Second },
		func(s *MachineSpec) { s.Env = map[string]string{"API_TOKEN": "x"} },
		func(s *MachineSpec) { s.Env = map[string]string{"db_password": "x"} },
	}
	for i, mut := range bad {
		s := testMachineSpec()
		mut(&s)
		if err := s.Validate(); err == nil {
			t.Fatalf("case %d accepted, want rejection", i)
		}
	}
	// Benign env is fine.
	s := testMachineSpec()
	s.Env = map[string]string{"LOG_LEVEL": "info"}
	if err := s.Validate(); err != nil {
		t.Fatalf("benign env rejected: %v", err)
	}
}

func TestMachineRuntimeStartDrainOrder(t *testing.T) {
	fake := machines.NewFakeMachines()
	if err := fake.CreateApp(context.Background(), "app-1", "org"); err != nil {
		t.Fatal(err)
	}
	var poolClosed bool
	var stateAtPoolClose string
	var rt *MachineRuntime
	rt, err := NewMachineRuntime(fake, testMachineSpec(), func() error {
		poolClosed = true
		if id := rt.MachineID(); id != "" {
			if m, err := fake.GetMachine(context.Background(), "app-1", id); err == nil {
				stateAtPoolClose = m.State
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if rt.Ready() || rt.Claim() {
		t.Fatal("ready/claim before start")
	}
	if err := rt.Start(ctx); err != nil {
		t.Fatalf("start: %v", err)
	}
	if !rt.Ready() || !rt.Claim() {
		t.Fatal("not ready/claiming after start")
	}
	if rt.MachineID() == "" {
		t.Fatal("no machine ID after start")
	}
	if err := rt.Drain(ctx); err != nil {
		t.Fatalf("drain: %v", err)
	}
	if rt.Ready() {
		t.Fatal("ready after drain")
	}
	if !poolClosed {
		t.Fatal("pool closer never ran")
	}
	if stateAtPoolClose != "stopped" {
		t.Fatalf("pool closed while machine state=%q, want stopped (drain order violated)", stateAtPoolClose)
	}
	events := strings.Join(rt.Events(), ",")
	want := "machine-started,stop-claim,machine-stopped,pool-closed"
	if events != want {
		t.Fatalf("events = %q, want %q", events, want)
	}
}

func TestMachineRuntimeRestartAdoptsWithoutDuplicate(t *testing.T) {
	fake := machines.NewFakeMachines()
	fake.AutoStart = true
	if err := fake.CreateApp(context.Background(), "app-1", "org"); err != nil {
		t.Fatal(err)
	}
	spec := testMachineSpec()
	rt1, err := NewMachineRuntime(fake, spec, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := rt1.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	firstID := rt1.MachineID()
	// Simulated crash/restart: brand-new runtime, same fake world.
	rt2, err := NewMachineRuntime(fake, spec, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := rt2.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	if rt2.MachineID() != firstID {
		t.Fatalf("restart adopted %s, want original %s", rt2.MachineID(), firstID)
	}
	if got := fake.CreateCalls(); got != 1 {
		t.Fatalf("CreateCalls = %d, want 1 (adoption, no duplicate)", got)
	}
	// Explicit restart verb path.
	if err := rt2.Restart(context.Background()); err != nil {
		t.Fatal(err)
	}
	if fake.RestartCalls() != 1 {
		t.Fatalf("RestartCalls = %d, want 1", fake.RestartCalls())
	}
}

func TestSweepOrphanMachines(t *testing.T) {
	fake := machines.NewFakeMachines()
	ctx := context.Background()
	if err := fake.CreateApp(ctx, "app-1", "org"); err != nil {
		t.Fatal(err)
	}
	mkMarked := func(id, dep string) {
		fake.SeedMachine("app-1", machines.Machine{
			ID: id, State: "started",
			Metadata: map[string]string{"deployment-id": dep, "studio-role": "2b"},
		})
	}
	mkMarked("m-keep", "dep-1")
	mkMarked("m-old", "dep-0")
	// OBS-A: unmarked machines are UNKNOWN ownership, never orphans:
	// foreign deployment-id without the studio marker, and bare.
	fake.SeedMachine("app-1", machines.Machine{
		ID: "m-foreign", State: "started",
		Metadata: map[string]string{"deployment-id": "other-tool"},
	})
	fake.SeedMachine("app-1", machines.Machine{ID: "m-bare", State: "started"})
	deleted, err := SweepOrphanMachines(ctx, fake, "app-1", map[string]bool{"dep-1": true})
	if err != nil {
		t.Fatal(err)
	}
	if len(deleted) != 1 || deleted[0] != "m-old" {
		t.Fatalf("deleted = %v, want [m-old] only (marker-gated)", deleted)
	}
	left, err := fake.ListMachines(ctx, "app-1", machines.MetadataSelector{})
	if err != nil {
		t.Fatal(err)
	}
	if len(left) != 3 {
		t.Fatalf("remaining = %v, want m-keep + m-foreign + m-bare (unknowns preserved)", left)
	}
}

func TestSignalContextCancelsOnSIGINT(t *testing.T) {
	ctx, stop := SignalContext(context.Background())
	defer stop()
	p, err := os.FindProcess(os.Getpid())
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Signal(syscall.SIGINT); err != nil {
		t.Fatal(err)
	}
	select {
	case <-ctx.Done():
	case <-time.After(5 * time.Second):
		t.Fatal("SIGINT did not cancel signal context")
	}
}
