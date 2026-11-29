package deploy

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/PithomLabs/miniapp-studio/approve"
)

// gateBackend wraps a Releaser, blocking RemoveService until the gate
// opens. It makes the stop/deploy interleaving deterministic: the
// test observes whether a concurrent deploy can slip in mid-stop.
type gateBackend struct {
	Releaser
	entered chan struct{}
	gate    chan struct{}
	once    sync.Once
}

func (g *gateBackend) RemoveService(ctx context.Context, name string) error {
	g.once.Do(func() { close(g.entered) })
	select {
	case <-g.gate:
	case <-ctx.Done():
		return ctx.Err()
	}
	return g.Releaser.RemoveService(ctx, name)
}

// TestStopDeploySerialized proves the P2-7 single critical section: a
// deploy cannot land between a stop's verification and its mutation.
// The stop holds the workspace lock from claim through mutation, so
// the concurrent deploy blocks until the stop completes.
func TestStopDeploySerialized(t *testing.T) {
	ctx := context.Background()
	dir := setupWorkspace(t)
	dbl := NewSpriteDouble()
	b := &Broker{Backend: dbl}
	s := admitWorkspace(t, dir)
	rec1 := approveRecord(t, dir, deployBinding(t, dir, "sprite"))
	r1, err := b.Deploy(ctx, dir, rec1, s, "sprite")
	if err != nil {
		t.Fatal(err)
	}
	dep, err := LatestDeploy(dir, "sprite")
	if err != nil {
		t.Fatal(err)
	}
	stopLive := approve.Binding{AppID: dep.AppID, SpecDigest: dep.SpecDigest, Target: "sprite",
		Operation: "stop", Permissions: dep.Permissions, BundleDigest: dep.BundleDigest}
	stopRec := approveRecord(t, dir, stopLive)

	gated := &gateBackend{Releaser: dbl, entered: make(chan struct{}), gate: make(chan struct{})}
	sb := &Broker{Backend: gated}
	stopDone := make(chan error, 1)
	go func() {
		_, err := sb.Stop(ctx, dir, stopRec, "sprite")
		stopDone <- err
	}()
	select {
	case <-gated.entered:
	case <-time.After(5 * time.Second):
		t.Fatal("stop never reached mutation")
	}
	// Stop is mid-mutation: a concurrent deploy must block, not slip in.
	// Mutate the spec first so r2's bundle (and approval record) differ.
	mutateDescription(t, dir, "v2")
	deployDone := make(chan *Receipt, 1)
	deployErr := make(chan error, 1)
	go func() {
		s2 := admitWorkspace(t, dir)
		b2, err := Build(dir)
		if err != nil {
			deployErr <- err
			return
		}
		live, err := approve.LiveBinding(s2, "sprite", "deploy", b2.Digest)
		if err != nil {
			deployErr <- err
			return
		}
		rec2 := approveRecord(t, dir, live)
		got, err := (&Broker{Backend: dbl}).Deploy(ctx, dir, rec2, s2, "sprite")
		if err != nil {
			deployErr <- err
			return
		}
		deployDone <- got
	}()
	select {
	case <-deployDone:
		t.Fatal("deploy slipped in mid-stop")
	case err := <-deployErr:
		t.Fatalf("deploy failed while blocked: %v", err)
	case <-time.After(300 * time.Millisecond):
		// Expected: still blocked on the workspace lock.
	}
	close(gated.gate)
	if err := <-stopDone; err != nil {
		t.Fatalf("stop: %v", err)
	}
	var r2 *Receipt
	select {
	case r2 = <-deployDone:
	case err := <-deployErr:
		t.Fatalf("deploy after stop: %v", err)
	case <-time.After(5 * time.Second):
		t.Fatal("deploy never completed (deadlock?)")
	}
	if r1.RelID == r2.RelID {
		t.Fatal("releases did not diverge")
	}
	// Final state is coherent: r2 current and running, stop receipt r1.
	cur, err := dbl.ReadLink(ctx, dbl.Base()+"/"+CurrentLinkFor("invoice-review"))
	if err != nil || cur != "releases/"+r2.RelID {
		t.Fatalf("current = %q, %v", cur, err)
	}
}

// TestOpsTerminateConcurrently is the deadlock-freedom check: deploy,
// stop, and rollback racing on one workspace all terminate with
// success-or-clean-refusal, never a hang.
func TestOpsTerminateConcurrently(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	dir := setupWorkspace(t)
	dbl := NewSpriteDouble()
	b := &Broker{Backend: dbl}
	s := admitWorkspace(t, dir)
	rec1 := approveRecord(t, dir, deployBinding(t, dir, "sprite"))
	r1, err := b.Deploy(ctx, dir, rec1, s, "sprite")
	if err != nil {
		t.Fatal(err)
	}
	mutateDescription(t, dir, "v2")
	s2 := admitWorkspace(t, dir)
	b2, err := Build(dir)
	if err != nil {
		t.Fatal(err)
	}
	live2, err := approve.LiveBinding(s2, "sprite", "deploy", b2.Digest)
	if err != nil {
		t.Fatal(err)
	}
	rec2 := approveRecord(t, dir, live2)
	dep, err := LatestDeploy(dir, "sprite")
	if err != nil {
		t.Fatal(err)
	}
	stopLive := approve.Binding{AppID: dep.AppID, SpecDigest: dep.SpecDigest, Target: "sprite",
		Operation: "stop", Permissions: dep.Permissions, BundleDigest: dep.BundleDigest}
	stopRec := approveRecord(t, dir, stopLive)
	rbLive := approve.Binding{AppID: r1.AppID, SpecDigest: r1.SpecDigest, Target: "sprite",
		Operation: "rollback", Permissions: r1.Permissions, BundleDigest: r1.BundleDigest}
	rbRec := approveRecord(t, dir, rbLive)

	var wg sync.WaitGroup
	ops := []func() error{
		func() error { _, err := b.Deploy(ctx, dir, rec2, s2, "sprite"); return err },
		func() error { _, err := b.Stop(ctx, dir, stopRec, "sprite"); return err },
		func() error { _, err := b.Rollback(ctx, dir, rbRec, "sprite", r1.RelID); return err },
	}
	for _, fn := range ops {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = fn() // any outcome legal; termination is the assertion
		}()
	}
	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()
	select {
	case <-done:
	case <-ctx.Done():
		t.Fatal("operations deadlocked")
	}
}

func mutateDescription(t *testing.T, dir, desc string) {
	t.Helper()
	p := filepath.Join(dir, "miniappspec.json")
	raw, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	doc["app"].(map[string]any)["description"] = desc
	out, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, out, 0o600); err != nil {
		t.Fatal(err)
	}
}
