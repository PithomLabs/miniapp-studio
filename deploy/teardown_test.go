package deploy

// G4-06 teardown tests: happy path with destruction proof and
// retained receipt (SpriteDouble + machines sweep), partial
// failure resume, and destruction-proof refusal on residue.

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/PithomLabs/miniapp-studio/fly/machines"
)

func deployedDouble(t *testing.T) (*SpriteDouble, *Bundle, DeployRecord) {
	t.Helper()
	d := NewSpriteDouble()
	bundle, rec, serve := rolloutFixture(t, d, "v1", `{"app":{}}`, 1)
	if err := Deploy(context.Background(), d, bundle, rec, serve, &CallbackGate{}); err != nil {
		t.Fatal(err)
	}
	return d, bundle, rec
}

func TestTeardownHappyPathWithProofAndReceipt(t *testing.T) {
	ctx := context.Background()
	d, bundle, rec := deployedDouble(t)
	ws := t.TempDir()
	// Seed orphan machines for the sweep step.
	fakeMachines := machines.NewFakeMachines()
	if err := fakeMachines.CreateApp(ctx, "flyapp-1", "org"); err != nil {
		t.Fatal(err)
	}
	fakeMachines.SeedMachine("flyapp-1", machines.Machine{
		ID: "m-live", State: "started",
		Metadata: map[string]string{"deployment-id": rec.RelID, "studio-role": "2b"},
	})
	fakeMachines.SeedMachine("flyapp-1", machines.Machine{
		ID: "m-zombie", State: "started",
		Metadata: map[string]string{"deployment-id": "dep-0", "studio-role": "2b"},
	})
	// OBS-A: unmarked machine is UNKNOWN ownership — teardown sweep
	// must preserve it (absence of identity is not orphanhood).
	fakeMachines.SeedMachine("flyapp-1", machines.Machine{
		ID: "m-foreign", State: "started",
		Metadata: map[string]string{"deployment-id": "other-tool"},
	})
	workloadDown := false
	events, err := Teardown(ctx, d, "app-1", TeardownOptions{
		Workspace:        ws,
		MachinesAPI:      fakeMachines,
		FlyApp:           "flyapp-1",
		WorkloadTeardown: func(_ context.Context) error { workloadDown = true; return nil },
	})
	if err != nil {
		t.Fatalf("teardown: %v (events=%v)", err, events)
	}
	joined := strings.Join(events, ",")
	for _, want := range []string{"service-removed", "workload-torn-down", "machines-swept", "current-removed", "release-deleted:" + bundle.RelID, "destruction-proven", "receipt-retained"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("events %q missing %q", joined, want)
		}
	}
	if !workloadDown {
		t.Fatal("workload teardown hook never ran")
	}
	if err := VerifyRelease(ctx, d, "app-1", rec); err == nil {
		t.Fatal("release still verifies after teardown")
	}
	if left, _ := fakeMachines.ListMachines(ctx, "flyapp-1", machines.MetadataSelector{}); len(left) != 1 || left[0].ID != "m-foreign" {
		t.Fatalf("machines remain after sweep: %v, want only unmarked m-foreign preserved (OBS-A)", left)
	}
	receipts, err := ListReceipts(ws)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, r := range receipts {
		if r.Operation == "teardown" && r.RelID == rec.RelID && r.PostState == "destroyed" {
			found = true
		}
	}
	if !found {
		t.Fatalf("teardown receipt not retained: %+v", receipts)
	}
}

func TestTeardownPartialFailureResumes(t *testing.T) {
	ctx := context.Background()
	d, bundle, rec := deployedDouble(t)
	_ = rec
	attempts := 0
	opts := TeardownOptions{
		Workspace: t.TempDir(),
		WorkloadTeardown: func(_ context.Context) error {
			attempts++
			if attempts == 1 {
				return errors.New("workload refuses to stop")
			}
			return nil
		},
	}
	events, err := Teardown(ctx, d, "app-1", opts)
	if err == nil {
		t.Fatal("first teardown accepted despite workload failure")
	}
	if !strings.Contains(strings.Join(events, ","), "service-removed") {
		t.Fatalf("partial trace missing completed step: %v", events)
	}
	if strings.Contains(strings.Join(events, ","), "destruction-proven") {
		t.Fatal("destruction proven after partial failure")
	}
	// Resume: same options, workload now cooperates.
	events, err = Teardown(ctx, d, "app-1", opts)
	if err != nil {
		t.Fatalf("resume teardown: %v (events=%v)", err, events)
	}
	if !strings.Contains(strings.Join(events, ","), "destruction-proven") {
		t.Fatalf("resume did not complete: %v", events)
	}
	_ = bundle
}

// dropRemoveDouble silently drops the first Remove of a stray
// file (simulating a backend that reports success but leaves the
// file): destruction proof must catch the survivor.
type dropRemoveDouble struct {
	*SpriteDouble
	dropped bool
}

func (d *dropRemoveDouble) Remove(ctx context.Context, p string) error {
	if !d.dropped && strings.Contains(p, "stray") {
		d.dropped = true
		return nil
	}
	return d.SpriteDouble.Remove(ctx, p)
}

func TestTeardownDestructionProofRefusesResidue(t *testing.T) {
	ctx := context.Background()
	inner := NewSpriteDouble()
	d := &dropRemoveDouble{SpriteDouble: inner}
	bundle, rec, serve := rolloutFixture(t, d, "v1", `{"app":{}}`, 1)
	_ = serve
	_ = rec
	stray := releaseDir(d, bundle.RelID) + "/stray.txt"
	inner.Files[stray] = []byte("residue")
	_, err := Teardown(ctx, d, "app-1", TeardownOptions{Workspace: t.TempDir()})
	var be *BindError
	if !errors.As(err, &be) || be.Component != "destruction-proof" {
		t.Fatalf("err = %v, want destruction-proof BindError", err)
	}
	// Second run: dropper now delegates, residue removed, proof passes.
	events, err := Teardown(ctx, d, "app-1", TeardownOptions{Workspace: t.TempDir()})
	if err != nil {
		t.Fatalf("resume teardown: %v (events=%v)", err, events)
	}
	if !strings.Contains(strings.Join(events, ","), "destruction-proven") {
		t.Fatalf("resume events = %v", events)
	}
}

// --- P1-c: listing/removal failures must propagate — destruction
// is never "proven" over uninspected state.

type errListDouble struct {
	*SpriteDouble
	failContains string
	err          error
}

func (d *errListDouble) ListDir(ctx context.Context, p string) ([]string, error) {
	if d.failContains != "" && strings.Contains(p, d.failContains) {
		return nil, d.err
	}
	return d.SpriteDouble.ListDir(ctx, p)
}

func TestTeardownListingFailuresPropagate(t *testing.T) {
	ctx := context.Background()
	// Root listing failure: teardown must fail at release-list,
	// never report destruction proven.
	{
		inner := NewSpriteDouble()
		bundle, rec, serve := rolloutFixture(t, inner, "v1", `{"app":{}}`, 1)
		if err := Deploy(ctx, inner, bundle, rec, serve, &CallbackGate{}); err != nil {
			t.Fatal(err)
		}
		_ = bundle
		wrapped := &errListDouble{SpriteDouble: inner, failContains: "/releases", err: errors.New("permission denied (injected)")}
		events, err := Teardown(ctx, wrapped, "app-1", TeardownOptions{Workspace: t.TempDir()})
		if err == nil || !strings.Contains(err.Error(), "release-list") {
			t.Fatalf("root listing failure err = %v, want release-list propagation", err)
		}
		if strings.Contains(strings.Join(events, ","), "destruction-proven") {
			t.Fatalf("destruction claimed despite listing failure: %v", events)
		}
	}
	// Nested listing failure inside a release tree.
	{
		inner := NewSpriteDouble()
		bundle, rec, serve := rolloutFixture(t, inner, "v1", `{"app":{}}`, 1)
		if err := Deploy(ctx, inner, bundle, rec, serve, &CallbackGate{}); err != nil {
			t.Fatal(err)
		}
		wrapped := &errListDouble{SpriteDouble: inner, failContains: bundle.RelID, err: errors.New("transient provider error (injected)")}
		events, err := Teardown(ctx, wrapped, "app-1", TeardownOptions{Workspace: t.TempDir()})
		if err == nil {
			t.Fatalf("nested listing failure accepted (events=%v)", events)
		}
		if strings.Contains(strings.Join(events, ","), "destruction-proven") {
			t.Fatalf("destruction claimed despite nested listing failure: %v", events)
		}
	}
}

// --- P1-c/Prompt33: removal failures must propagate — no
// destruction-proven event and no receipt may be produced.

type errRemoveDouble struct {
	*SpriteDouble
	failExact string // exact path whose Remove fails
	err       error
}

func (d *errRemoveDouble) Remove(ctx context.Context, p string) error {
	if p == d.failExact {
		return d.err
	}
	return d.SpriteDouble.Remove(ctx, p)
}

func TestTeardownFileRemovalFailurePropagates(t *testing.T) {
	ctx := context.Background()
	inner := NewSpriteDouble()
	bundle, rec, serve := rolloutFixture(t, inner, "v1", `{"app":{}}`, 1)
	if err := Deploy(ctx, inner, bundle, rec, serve, &CallbackGate{}); err != nil {
		t.Fatal(err)
	}
	_ = rec
	ws := t.TempDir()
	relDir := releaseDir(inner, bundle.RelID)
	wrapped := &errRemoveDouble{SpriteDouble: inner, failExact: relDir + "/miniappspec.json", err: errors.New("remove denied (injected)")}
	events, err := Teardown(ctx, wrapped, "app-1", TeardownOptions{Workspace: ws})
	if err == nil {
		t.Fatalf("file removal failure accepted (events=%v)", events)
	}
	joined := strings.Join(events, ",")
	if strings.Contains(joined, "destruction-proven") || strings.Contains(joined, "receipt-retained") {
		t.Fatalf("proof/receipt claimed despite removal failure: %v", events)
	}
	if receipts, _ := ListReceipts(ws); len(receipts) != 0 {
		t.Fatalf("receipt written despite failed teardown: %v", receipts)
	}
}

func TestTeardownEmptyDirRemovalFailurePropagates(t *testing.T) {
	ctx := context.Background()
	inner := NewSpriteDouble()
	bundle, rec, serve := rolloutFixture(t, inner, "v1", `{"app":{}}`, 1)
	if err := Deploy(ctx, inner, bundle, rec, serve, &CallbackGate{}); err != nil {
		t.Fatal(err)
	}
	_ = rec
	ws := t.TempDir()
	relDir := releaseDir(inner, bundle.RelID)
	// Fail ONLY the empty-directory removal (exact dir path);
	// file removals succeed, so this isolates the dir-remove leg.
	wrapped := &errRemoveDouble{SpriteDouble: inner, failExact: relDir, err: errors.New("rmdir denied (injected)")}
	events, err := Teardown(ctx, wrapped, "app-1", TeardownOptions{Workspace: ws})
	if err == nil {
		t.Fatalf("empty-dir removal failure accepted (events=%v)", events)
	}
	joined := strings.Join(events, ",")
	if strings.Contains(joined, "destruction-proven") || strings.Contains(joined, "receipt-retained") {
		t.Fatalf("proof/receipt claimed despite dir removal failure: %v", events)
	}
	if receipts, _ := ListReceipts(ws); len(receipts) != 0 {
		t.Fatalf("receipt written despite failed teardown: %v", receipts)
	}
}
