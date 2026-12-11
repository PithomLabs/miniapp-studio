package deploy

// G4-05 rolling update + rollback tests: happy-path switch with
// ordered events, compat-window refusals, readiness refusal
// before traffic, bounded drain-or-fence, paired rollback, and
// callback fencing across the switch.

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func rolloutFixture(t *testing.T, b Releaser, version, specBody string, mig int) (*Bundle, DeployRecord, ServeSpec) {
	t.Helper()
	ws := writeWorkspace(t, map[string]string{"miniappspec.json": specBody})
	bundle, err := Build(ws)
	if err != nil {
		t.Fatal(err)
	}
	rec := DeployRecord{
		RelID: bundle.RelID, AppID: "app-1", Owner: "owner-1",
		Target: "machine", Role: "2b", Version: version,
		BundleDigest: bundle.Digest, SpecDigest: bundle.Manifest.Spec,
		GrantIDs: []string{"grant-1"}, MigState: mig,
	}
	serve := ServeSpec{Service: ServiceName("app-1"), Entry: []string{"studio", "app", "run-release"}, Port: MiniappPort}
	return bundle, rec, serve
}

func TestRolloutHappyPathAndRollback(t *testing.T) {
	ctx := context.Background()
	d := NewSpriteDouble()
	b1, r1, serve := rolloutFixture(t, d, "v1", `{"app":{}}`, 1)
	if err := Deploy(ctx, d, b1, r1, serve); err != nil {
		t.Fatal(err)
	}
	gate := &CallbackGate{}
	gate.Switch(r1.RelID)
	b2, r2, _ := rolloutFixture(t, d, "v2", `{"app":{"v":2}}`, 2)
	events, err := Rollout(ctx, d, b2, r2, serve, RolloutOptions{
		DrainBound: time.Second, Gate: gate,
		Inflight: func() int { return 0 },
	})
	if err != nil {
		t.Fatalf("rollout: %v (events=%v)", err, events)
	}
	want := "compat-ok,release-written,verified,ready,stop-intake,inflight-drained,traffic-switched,verified-live"
	if got := strings.Join(events, ","); got != want {
		t.Fatalf("events = %q, want %q", got, want)
	}
	if err := VerifyRelease(ctx, d, "app-1", r2); err != nil {
		t.Fatalf("post-rollout verify: %v", err)
	}
	if gate.Accept(r1.RelID) {
		t.Fatal("old-release callback accepted after switch (fencing broken)")
	}
	if !gate.Accept(r2.RelID) {
		t.Fatal("new-release callback refused after switch")
	}
	// Paired rollback restores v1 wholesale.
	if err := Rollback(ctx, d, r1, serve, gate); err != nil {
		t.Fatal(err)
	}
	if err := VerifyRelease(ctx, d, "app-1", r1); err != nil {
		t.Fatalf("post-rollback verify: %v", err)
	}
	if !gate.Accept(r1.RelID) || gate.Accept(r2.RelID) {
		t.Fatal("callback gate did not flip back on rollback")
	}
}

func TestRolloutCompatRefusals(t *testing.T) {
	ctx := context.Background()
	d := NewSpriteDouble()
	b1, r1, serve := rolloutFixture(t, d, "v1", `{"app":{}}`, 1)
	if err := Deploy(ctx, d, b1, r1, serve); err != nil {
		t.Fatal(err)
	}
	// Same version, changed bundle.
	b2, r2, _ := rolloutFixture(t, d, "v1", `{"app":{"v":2}}`, 1)
	if _, err := Rollout(ctx, d, b2, r2, serve, RolloutOptions{DrainBound: time.Second}); err == nil {
		t.Fatal("same-version digest change accepted")
	} else {
		var be *BindError
		if !errors.As(err, &be) || be.Component != "version" {
			t.Fatalf("err = %v, want version BindError", err)
		}
	}
	// Migration-state jump of 2 (window is one step).
	b3, r3, _ := rolloutFixture(t, d, "v2", `{"app":{"v":3}}`, 3)
	if _, err := Rollout(ctx, d, b3, r3, serve, RolloutOptions{DrainBound: time.Second}); err == nil {
		t.Fatal("migration jump of 2 accepted")
	} else {
		var be *BindError
		if !errors.As(err, &be) || be.Component != "migration-state" {
			t.Fatalf("err = %v, want migration-state BindError", err)
		}
	}
	// Current untouched by refusals.
	if err := VerifyRelease(ctx, d, "app-1", r1); err != nil {
		t.Fatalf("live release disturbed by refused rollouts: %v", err)
	}
}

func TestRolloutReadinessRefusalBeforeTraffic(t *testing.T) {
	ctx := context.Background()
	d := NewSpriteDouble()
	b1, r1, serve := rolloutFixture(t, d, "v1", `{"app":{}}`, 1)
	if err := Deploy(ctx, d, b1, r1, serve); err != nil {
		t.Fatal(err)
	}
	d.Faults["service"] = true
	b2, r2, _ := rolloutFixture(t, d, "v2", `{"app":{"v":2}}`, 2)
	_, err := Rollout(ctx, d, b2, r2, serve, RolloutOptions{DrainBound: time.Second})
	var be *BindError
	if !errors.As(err, &be) || be.Component != "readiness" {
		t.Fatalf("err = %v, want readiness BindError", err)
	}
	// Traffic never switched: v1 still live.
	if err := VerifyRelease(ctx, d, "app-1", r1); err != nil {
		t.Fatalf("live release disturbed by readiness refusal: %v", err)
	}
}

func TestRolloutInflightFence(t *testing.T) {
	ctx := context.Background()
	d := NewSpriteDouble()
	b1, r1, serve := rolloutFixture(t, d, "v1", `{"app":{}}`, 1)
	if err := Deploy(ctx, d, b1, r1, serve); err != nil {
		t.Fatal(err)
	}
	b2, r2, _ := rolloutFixture(t, d, "v2", `{"app":{"v":2}}`, 2)
	events, err := Rollout(ctx, d, b2, r2, serve, RolloutOptions{
		DrainBound:   20 * time.Millisecond,
		PollInterval: time.Millisecond,
		Inflight:     func() int { return 3 }, // never drains
	})
	if err != nil {
		t.Fatal(err)
	}
	joined := strings.Join(events, ",")
	if !strings.Contains(joined, "inflight-fenced") {
		t.Fatalf("events = %q, want inflight-fenced after bound", joined)
	}
	if err := VerifyRelease(ctx, d, "app-1", r2); err != nil {
		t.Fatal(err)
	}
}
