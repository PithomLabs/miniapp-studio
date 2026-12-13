package machines

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// platformFake wraps FakeMachines and rewrites the created
// machine's stored+returned digest to a platform digest (the
// live Fly behavior OD-5 verified), simulating server-side
// index->platform resolution on create.
type platformFake struct {
	*FakeMachines
	platform string
}

func (f *platformFake) CreateMachine(ctx context.Context, app string, req CreateRequest) (Machine, error) {
	m, err := f.FakeMachines.CreateMachine(ctx, app, req)
	if err != nil {
		return m, err
	}
	m.Image.Digest = f.platform
	f.mu.Lock()
	if appMap, ok := f.machines[app]; ok {
		if stored, ok := appMap[m.ID]; ok {
			stored.Image.Digest = f.platform
			appMap[m.ID] = stored
		}
	}
	f.mu.Unlock()
	return m, nil
}

const (
	idxDigest  = "sha256:" + "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	platDigest = "sha256:" + "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
)

func TestReconcileAcceptsPlatformDigestWithResolver(t *testing.T) {
	fake := &platformFake{FakeMachines: fakeWithApp(t), platform: platDigest}
	resolver := func(_ context.Context, _ string, intent string) []string {
		if intent == idxDigest {
			return []string{idxDigest, platDigest}
		}
		return []string{intent}
	}
	r := NewReconcilerWithResolver(fake, resolver)
	m, adopted, err := r.Create(context.Background(), "app1", testReq())
	if err != nil {
		t.Fatalf("create with platform echo: %v", err)
	}
	if adopted {
		t.Fatal("want adopted=false on fresh create")
	}
	if m.Image.Digest != platDigest {
		t.Fatalf("digest = %q, want platform", m.Image.Digest)
	}
}

func TestReconcileStrictWithoutResolver(t *testing.T) {
	fake := &platformFake{FakeMachines: fakeWithApp(t), platform: platDigest}
	r := NewReconciler(fake)
	if _, _, err := r.Create(context.Background(), "app1", testReq()); err == nil || !strings.Contains(err.Error(), "adopt") {
		t.Fatalf("want strict adopt conflict without resolver, got %v", err)
	}
}

func TestReconcileStillConflictsOnForeignDigest(t *testing.T) {
	fake := &platformFake{FakeMachines: fakeWithApp(t), platform: platDigest}
	resolver := func(_ context.Context, _ string, intent string) []string {
		return []string{intent, "sha256:" + strings.Repeat("c", 64)}
	}
	r := NewReconcilerWithResolver(fake, resolver)
	if _, _, err := r.Create(context.Background(), "app1", testReq()); err == nil {
		t.Fatal("foreign digest accepted, want conflict")
	}
}

func TestResolvePlatformDigestEndpoints(t *testing.T) {
	auth := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"token":"tok123"}`))
	}))
	defer auth.Close()
	reg := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer tok123" {
			t.Errorf("auth header = %q", r.Header.Get("Authorization"))
		}
		json.NewEncoder(w).Encode(map[string]any{
			"manifests": []map[string]any{
				{"digest": "sha256:arm", "platform": map[string]string{"os": "linux", "architecture": "arm64"}},
				{"digest": platDigest, "platform": map[string]string{"os": "linux", "architecture": "amd64"}},
			},
		})
	}))
	defer reg.Close()
	got, err := resolvePlatformDigestEndpoints(context.Background(), auth.URL, reg.URL, "registry.docker.io", "library/hello-world", idxDigest)
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	if got != platDigest {
		t.Fatalf("platform = %q, want %q", got, platDigest)
	}
	// 404 registry -> error (wrapper falls back to {intent}).
	reg404 := httptest.NewServer(http.NotFoundHandler())
	defer reg404.Close()
	if _, err := resolvePlatformDigestEndpoints(context.Background(), auth.URL, reg404.URL, "registry.docker.io", "library/hello-world", idxDigest); err == nil {
		t.Fatal("404 registry resolved without error")
	}
}

func TestSplitImageRef(t *testing.T) {
	cases := map[string][2]string{
		"hello-world@" + idxDigest:                              {"registry-1.docker.io", "library/hello-world"},
		"library/hello-world@" + idxDigest:                      {"registry-1.docker.io", "library/hello-world"},
		"registry-1.docker.io/library/hello-world@" + idxDigest: {"registry-1.docker.io", "library/hello-world"},
		"ghcr.io/owner/app@" + idxDigest:                        {"ghcr.io", "owner/app"},
		"registry.fly.io/app@sha256:" + strings.Repeat("a", 64): {"registry.fly.io", "app"},
	}
	for uri, want := range cases {
		host, repo, err := splitImageRef(uri)
		if err != nil {
			t.Fatalf("%s: %v", uri, err)
		}
		if host != want[0] || repo != want[1] {
			t.Fatalf("%s -> (%q,%q), want %v", uri, host, repo, want)
		}
	}
}
