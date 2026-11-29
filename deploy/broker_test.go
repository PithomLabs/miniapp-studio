package deploy

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/PithomLabs/miniapp-studio/approve"
	"github.com/PithomLabs/miniapp-studio/runner"
	"github.com/PithomLabs/miniapp-studio/spec"
)

// setupWorkspace copies the golden spec into a workspace.
func setupWorkspace(t *testing.T) string {
	t.Helper()
	raw, err := os.ReadFile("../spec/testdata/valid_invoice_review.json")
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(t.TempDir(), "invoice-review")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "miniappspec.json"), raw, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "intent.md"), []byte("test\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

func admitWorkspace(t *testing.T, dir string) *spec.MiniappSpec {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(dir, "miniappspec.json"))
	if err != nil {
		t.Fatal(err)
	}
	v, err := runner.Admit(raw, "acme-workspace")
	if err != nil {
		t.Fatal(err)
	}
	s, err := v.Spec()
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// approveRecord writes a ceremony-equivalent record (ceremony itself is
// tested in the approve package) and returns its path.
func approveRecord(t *testing.T, dir string, b approve.Binding) string {
	t.Helper()
	rec := &approve.Record{Binding: b, Fingerprint: b.Fingerprint(),
		ApprovedAt: "2026-01-01T00:00:00Z", Tool: approve.ToolVersion}
	path, err := approve.WriteFile(dir, rec)
	if err != nil {
		t.Fatal(err)
	}
	return path
}

func deployBinding(t *testing.T, dir, target string) approve.Binding {
	t.Helper()
	s := admitWorkspace(t, dir)
	bundle, err := Build(dir)
	if err != nil {
		t.Fatal(err)
	}
	live, err := approve.LiveBinding(s, target, "deploy", bundle.Digest)
	if err != nil {
		t.Fatal(err)
	}
	return live
}

func TestBrokerDeployDouble(t *testing.T) {
	ctx := context.Background()
	dir := setupWorkspace(t)
	dbl := NewSpriteDouble()
	rec := approveRecord(t, dir, deployBinding(t, dir, "sprite"))
	s := admitWorkspace(t, dir)
	got, err := (&Broker{Backend: dbl}).Deploy(ctx, dir, rec, s, "sprite")
	if err != nil {
		t.Fatalf("Deploy: %v", err)
	}
	if got.Operation != "deploy" || got.PreState != "none" || !strings.HasSuffix(got.PostState, " running") {
		t.Fatalf("receipt = %+v", got)
	}
	base := dbl.Base()
	for _, name := range []string{"miniappspec.json", "intent.md", "manifest.json", "release.json", "serve.json"} {
		if _, err := dbl.ReadFile(ctx, base+"/releases/"+got.RelID+"/"+name); err != nil {
			t.Fatalf("release missing %s: %v", name, err)
		}
	}
	cur, err := dbl.ReadLink(ctx, base+"/"+CurrentLinkFor("invoice-review"))
	if err != nil || cur != "releases/"+got.RelID {
		t.Fatalf("current = %q, %v", cur, err)
	}
	st, _ := dbl.ServiceStatus(ctx, ServiceName("invoice-review"))
	if st != "running" {
		t.Fatalf("service = %q", st)
	}
	// Approval consumed: replay refuses.
	if _, err := (&Broker{Backend: dbl}).Deploy(ctx, dir, rec, s, "sprite"); err == nil ||
		!strings.Contains(err.Error(), "already consumed") {
		t.Fatalf("replay err = %v", err)
	}
	// Receipt persisted and listed.
	all, err := ListReceipts(dir)
	if err != nil || len(all) != 1 || all[0].RelID != got.RelID {
		t.Fatalf("receipts = %+v %v", all, err)
	}
}

func TestBrokerDeployLocal(t *testing.T) {
	ctx := context.Background()
	dir := setupWorkspace(t)
	backend := NewLocalBackend(t.TempDir())
	rec := approveRecord(t, dir, deployBinding(t, dir, "local"))
	s := admitWorkspace(t, dir)
	got, err := (&Broker{Backend: backend}).Deploy(ctx, dir, rec, s, "local")
	if err != nil {
		t.Fatalf("Deploy local: %v", err)
	}
	// Real files, real symlink on disk.
	link, err := os.Readlink(filepath.Join(backend.Base(), "current-invoice-review"))
	if err != nil || link != "releases/"+got.RelID {
		t.Fatalf("current = %q, %v", link, err)
	}
	raw, err := os.ReadFile(filepath.Join(backend.Base(), "current-invoice-review", "release.json"))
	if err != nil || !strings.Contains(string(raw), got.RelID) {
		t.Fatalf("release.json: %v %s", err, raw)
	}
}

func TestBrokerDeployRefusesDrift(t *testing.T) {
	ctx := context.Background()
	dir := setupWorkspace(t)
	dbl := NewSpriteDouble()
	rec := approveRecord(t, dir, deployBinding(t, dir, "sprite"))
	s := admitWorkspace(t, dir)
	// Tamper after approval: the bundle digest moves.
	specPath := filepath.Join(dir, "miniappspec.json")
	raw, _ := os.ReadFile(specPath)
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	doc["app"].(map[string]any)["description"] = "tampered"
	out, _ := json.Marshal(doc)
	if err := os.WriteFile(specPath, out, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := (&Broker{Backend: dbl}).Deploy(ctx, dir, rec, s, "sprite"); err == nil {
		t.Fatal("drifted deploy accepted")
	}
	// The burned approval cannot be replayed even after restore.
	if err := os.WriteFile(specPath, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := (&Broker{Backend: dbl}).Deploy(ctx, dir, rec, s, "sprite"); err == nil ||
		!strings.Contains(err.Error(), "already consumed") {
		t.Fatalf("replay err = %v", err)
	}
}

func TestBrokerDeployFaults(t *testing.T) {
	ctx := context.Background()
	t.Run("digest mismatch fails verify with receipt", func(t *testing.T) {
		dir := setupWorkspace(t)
		dbl := NewSpriteDouble()
		dbl.Faults["digest"] = true
		rec := approveRecord(t, dir, deployBinding(t, dir, "sprite"))
		s := admitWorkspace(t, dir)
		_, err := (&Broker{Backend: dbl}).Deploy(ctx, dir, rec, s, "sprite")
		if err == nil || !strings.Contains(err.Error(), "verify") {
			t.Fatalf("err = %v", err)
		}
		all, _ := ListReceipts(dir)
		if len(all) != 1 || all[0].PostState != "failed:verify" {
			t.Fatalf("failure receipt = %+v", all)
		}
	})
	t.Run("health fault fails health", func(t *testing.T) {
		dir := setupWorkspace(t)
		dbl := NewSpriteDouble()
		dbl.Faults["health"] = true
		rec := approveRecord(t, dir, deployBinding(t, dir, "sprite"))
		s := admitWorkspace(t, dir)
		_, err := (&Broker{Backend: dbl}).Deploy(ctx, dir, rec, s, "sprite")
		if err == nil || !strings.Contains(err.Error(), "health") {
			t.Fatalf("err = %v", err)
		}
	})
	t.Run("service fault fails health", func(t *testing.T) {
		dir := setupWorkspace(t)
		dbl := NewSpriteDouble()
		dbl.Faults["service"] = true
		rec := approveRecord(t, dir, deployBinding(t, dir, "sprite"))
		s := admitWorkspace(t, dir)
		_, err := (&Broker{Backend: dbl}).Deploy(ctx, dir, rec, s, "sprite")
		if err == nil || !strings.Contains(err.Error(), "running") {
			t.Fatalf("err = %v", err)
		}
	})
}

func stopBinding(t *testing.T, dir, target string) approve.Binding {
	t.Helper()
	dep, err := LatestDeploy(dir, target)
	if err != nil {
		t.Fatal(err)
	}
	return approve.Binding{AppID: dep.AppID, SpecDigest: dep.SpecDigest, Target: target,
		Operation: "stop", Permissions: dep.Permissions, BundleDigest: dep.BundleDigest}
}

func TestBrokerStop(t *testing.T) {
	ctx := context.Background()
	dir := setupWorkspace(t)
	dbl := NewSpriteDouble()
	b := &Broker{Backend: dbl}
	s := admitWorkspace(t, dir)
	depRec := approveRecord(t, dir, deployBinding(t, dir, "sprite"))
	dep, err := b.Deploy(ctx, dir, depRec, s, "sprite")
	if err != nil {
		t.Fatal(err)
	}
	stopRec := approveRecord(t, dir, stopBinding(t, dir, "sprite"))
	got, err := b.Stop(ctx, dir, stopRec, "sprite")
	if err != nil {
		t.Fatalf("Stop: %v", err)
	}
	if got.PreState != "running" || got.PostState != "absent" || got.RelID != dep.RelID {
		t.Fatalf("receipt = %+v", got)
	}
	if _, err := dbl.ReadFile(ctx, dbl.Base()+"/stopped-invoice-review.json"); err != nil {
		t.Fatalf("stopped marker missing: %v", err)
	}
	// Stop approval is single-use too.
	if _, err := b.Stop(ctx, dir, stopRec, "sprite"); err == nil {
		t.Fatal("stop replay accepted")
	}
}

// TestBrokerCrossOperationRefusal is the P1-2 invariant in both
// directions: a genuine stop approval never authorizes rollback and
// a genuine rollback approval never authorizes stop — even when app,
// target, release, digests, and tool version all match.
func TestBrokerCrossOperationRefusal(t *testing.T) {
	ctx := context.Background()
	dir := setupWorkspace(t)
	dbl := NewSpriteDouble()
	b := &Broker{Backend: dbl}
	s := admitWorkspace(t, dir)
	rec1 := approveRecord(t, dir, deployBinding(t, dir, "sprite"))
	dep, err := b.Deploy(ctx, dir, rec1, s, "sprite")
	if err != nil {
		t.Fatal(err)
	}
	stopLive := approve.Binding{AppID: dep.AppID, SpecDigest: dep.SpecDigest, Target: "sprite",
		Operation: "stop", Permissions: dep.Permissions, BundleDigest: dep.BundleDigest}
	stopRec := approveRecord(t, dir, stopLive)
	if _, err := b.Rollback(ctx, dir, stopRec, "sprite", dep.RelID); err == nil {
		t.Fatal("stop approval authorized rollback")
	}
	rbLive := approve.Binding{AppID: dep.AppID, SpecDigest: dep.SpecDigest, Target: "sprite",
		Operation: "rollback", Permissions: dep.Permissions, BundleDigest: dep.BundleDigest}
	rbRec := approveRecord(t, dir, rbLive)
	if _, err := b.Stop(ctx, dir, rbRec, "sprite"); err == nil {
		t.Fatal("rollback approval authorized stop")
	}
	// Valid same-operation flows are proven by TestBrokerStop and
	// TestBrokerRollback; identical re-approval would collide on the
	// consumed marker by design (safe direction).
}

func TestBrokerStopRefusesWithoutDeploy(t *testing.T) {
	ctx := context.Background()
	dir := setupWorkspace(t)
	dbl := NewSpriteDouble()
	rec := approveRecord(t, dir, approve.Binding{AppID: "invoice-review", Operation: "stop", Target: "sprite"})
	if _, err := (&Broker{Backend: dbl}).Stop(ctx, dir, rec, "sprite"); err == nil {
		t.Fatal("stop without deploy accepted")
	}
}

func TestBrokerStopRefusesAfterNewerDeploy(t *testing.T) {
	ctx := context.Background()
	dir := setupWorkspace(t)
	dbl := NewSpriteDouble()
	b := &Broker{Backend: dbl}
	s := admitWorkspace(t, dir)
	// Deploy r1.
	rec1 := approveRecord(t, dir, deployBinding(t, dir, "sprite"))
	if _, err := b.Deploy(ctx, dir, rec1, s, "sprite"); err != nil {
		t.Fatal(err)
	}
	// Approve stop against r1...
	stopRec := approveRecord(t, dir, stopBinding(t, dir, "sprite"))
	// ...then land r2 first (mutate spec so the bundle moves).
	specPath := filepath.Join(dir, "miniappspec.json")
	raw, _ := os.ReadFile(specPath)
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	doc["app"].(map[string]any)["description"] = "v2"
	out, _ := json.Marshal(doc)
	if err := os.WriteFile(specPath, out, 0o600); err != nil {
		t.Fatal(err)
	}
	s2 := admitWorkspace(t, dir)
	rec2 := approveRecord(t, dir, deployBinding(t, dir, "sprite"))
	if _, err := b.Deploy(ctx, dir, rec2, s2, "sprite"); err != nil {
		t.Fatal(err)
	}
	// The r1-bound stop must refuse: the running release moved on.
	if _, err := b.Stop(ctx, dir, stopRec, "sprite"); err == nil {
		t.Fatal("stale stop accepted")
	}
}

func TestBrokerRollback(t *testing.T) {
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
	raw, _ := os.ReadFile(filepath.Join(dir, "miniappspec.json"))
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	doc["app"].(map[string]any)["description"] = "v2"
	out, _ := json.Marshal(doc)
	if err := os.WriteFile(filepath.Join(dir, "miniappspec.json"), out, 0o600); err != nil {
		t.Fatal(err)
	}
	s2 := admitWorkspace(t, dir)
	rec2 := approveRecord(t, dir, deployBinding(t, dir, "sprite"))
	r2, err := b.Deploy(ctx, dir, rec2, s2, "sprite")
	if err != nil {
		t.Fatal(err)
	}
	if r1.RelID == r2.RelID {
		t.Fatal("releases did not diverge")
	}
	// Approve rollback to r1 (binding from its receipt).
	want, err := FindRelease(dir, r1.RelID)
	if err != nil {
		t.Fatal(err)
	}
	rbRec := approveRecord(t, dir, approve.Binding{AppID: want.AppID, SpecDigest: want.SpecDigest,
		Target: "sprite", Operation: "rollback", Permissions: want.Permissions, BundleDigest: want.BundleDigest})
	got, err := b.Rollback(ctx, dir, rbRec, "sprite", r1.RelID)
	if err != nil {
		t.Fatalf("Rollback: %v", err)
	}
	if got.RelID != r1.RelID || !strings.HasSuffix(got.PostState, " running") {
		t.Fatalf("receipt = %+v", got)
	}
	cur, _ := dbl.ReadLink(ctx, dbl.Base()+"/"+CurrentLinkFor("invoice-review"))
	if cur != "releases/"+r1.RelID {
		t.Fatalf("current = %q", cur)
	}
	// Rollback to an undeployed release refuses.
	rbBad := approveRecord(t, dir, approve.Binding{AppID: "invoice-review", SpecDigest: "x",
		Target: "sprite", Operation: "rollback", Permissions: "y", BundleDigest: "z"})
	if _, err := b.Rollback(ctx, dir, rbBad, "sprite", "nogit-deadbeefcafe"); err == nil {
		t.Fatal("rollback to unknown release accepted")
	}
}
