package deploy

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/PithomLabs/miniapp-studio/approve"
)

// setupSecondApp clones the golden spec under a different app id in a
// fresh workspace on the same shared backend.
func setupSecondApp(t *testing.T, appID string) string {
	t.Helper()
	raw, err := os.ReadFile("../spec/testdata/valid_invoice_review.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	doc["app"].(map[string]any)["id"] = appID
	doc["app"].(map[string]any)["slug"] = appID
	out, _ := json.Marshal(doc)
	dir := filepath.Join(t.TempDir(), appID)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "miniappspec.json"), out, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "intent.md"), []byte("test\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

func deployApp(t *testing.T, ctx context.Context, dbl *SpriteDouble, dir, appID, target string) *Receipt {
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
	rec := approveRecord(t, dir, live)
	got, err := (&Broker{Backend: dbl}).Deploy(ctx, dir, rec, s, target)
	if err != nil {
		t.Fatalf("deploy %s: %v", appID, err)
	}
	return got
}

func TestRunReleaseIsolation(t *testing.T) {
	ctx := context.Background()
	dbl := NewSpriteDouble()
	dirA := setupWorkspace(t) // invoice-review / acme-workspace
	depA := deployApp(t, ctx, dbl, dirA, "invoice-review", "sprite")

	t.Run("wrong app refused", func(t *testing.T) {
		_, err := RunRelease(ctx, dbl, "other-app", "acme-workspace", depA.RelID, "one-pending-invoice", "prepare_review")
		if err == nil || !strings.Contains(err.Error(), "does not belong to") {
			t.Fatalf("err = %v", err)
		}
	})
	t.Run("wrong tenant refused", func(t *testing.T) {
		_, err := RunRelease(ctx, dbl, "invoice-review", "evil-tenant", depA.RelID, "one-pending-invoice", "prepare_review")
		if err == nil {
			t.Fatal("cross-tenant run accepted")
		}
	})
	t.Run("stopped app refuses", func(t *testing.T) {
		s := admitWorkspace(t, dirA)
		_ = s
		dep, err := LatestDeploy(dirA, "sprite")
		if err != nil {
			t.Fatal(err)
		}
		stopLive := approve.Binding{AppID: dep.AppID, SpecDigest: dep.SpecDigest, Target: "sprite",
			Operation: "stop", Permissions: dep.Permissions, BundleDigest: dep.BundleDigest}
		stopRec := approveRecord(t, dirA, stopLive)
		if _, err := (&Broker{Backend: dbl}).Stop(ctx, dirA, stopRec, "sprite"); err != nil {
			t.Fatal(err)
		}
		if _, err := RunRelease(ctx, dbl, "invoice-review", "acme-workspace", depA.RelID, "one-pending-invoice", "prepare_review"); err == nil ||
			!strings.Contains(err.Error(), "not running") {
			t.Fatalf("stopped run err = %v", err)
		}
	})
	t.Run("runs namespaced per app", func(t *testing.T) {
		dirB := setupSecondApp(t, "billing-desk")
		depB := deployApp(t, ctx, dbl, dirB, "billing-desk", "sprite")
		if _, err := RunRelease(ctx, dbl, "billing-desk", "acme-workspace", depB.RelID, "one-pending-invoice", "prepare_review"); err != nil {
			t.Fatal(err)
		}
		aRuns, _ := ListRuns(ctx, dbl, "invoice-review")
		bRuns, _ := ListRuns(ctx, dbl, "billing-desk")
		if len(bRuns) != 1 {
			t.Fatalf("billing runs = %d", len(bRuns))
		}
		for _, r := range aRuns {
			if r.RelID == depB.RelID {
				t.Fatalf("cross-app run visible: %+v", r)
			}
		}
		if _, err := ReadRun(ctx, dbl, "invoice-review", bRuns[0].RunID); err == nil {
			t.Fatal("cross-app run readable")
		}
	})
	t.Run("stop marker per app, cleared by redeploy", func(t *testing.T) {
		dirB := setupSecondApp(t, "support-desk")
		depB := deployApp(t, ctx, dbl, dirB, "support-desk", "sprite")
		_ = depB
		dep, err := LatestDeploy(dirB, "sprite")
		if err != nil {
			t.Fatal(err)
		}
		stopLive := approve.Binding{AppID: dep.AppID, SpecDigest: dep.SpecDigest, Target: "sprite",
			Operation: "stop", Permissions: dep.Permissions, BundleDigest: dep.BundleDigest}
		stopRec := approveRecord(t, dirB, stopLive)
		if _, err := (&Broker{Backend: dbl}).Stop(ctx, dirB, stopRec, "sprite"); err != nil {
			t.Fatal(err)
		}
		if _, err := dbl.ReadFile(ctx, dbl.Base()+"/stopped-support-desk.json"); err != nil {
			t.Fatalf("per-app marker missing: %v", err)
		}
		if _, err := dbl.ReadFile(ctx, dbl.Base()+"/stopped.json"); err == nil {
			t.Fatal("global marker written")
		}
		// Redeploy clears the marker and runs again. New bytes so the
		// bundle (and hence the approval record) differs from r1.
		specPath := filepath.Join(dirB, "miniappspec.json")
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
		s := admitWorkspace(t, dirB)
		bundle, err := Build(dirB)
		if err != nil {
			t.Fatal(err)
		}
		live, err := approve.LiveBinding(s, "sprite", "deploy", bundle.Digest)
		if err != nil {
			t.Fatal(err)
		}
		rec := approveRecord(t, dirB, live)
		if _, err := (&Broker{Backend: dbl}).Deploy(ctx, dirB, rec, s, "sprite"); err != nil {
			t.Fatal(err)
		}
		if _, err := dbl.ReadFile(ctx, dbl.Base()+"/stopped-support-desk.json"); err == nil {
			t.Fatal("stale marker survives redeploy")
		}
	})
}
