package gateway

// W2-attributed tests for bundle delivery on generator sprites.

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/PithomLabs/miniapp-studio/intake"
)

func TestBundleDeliverVerified(t *testing.T) {
	ctx := context.Background()
	raw, digest, err := intake.AssembleManifest("tn", "c", "f",
		[]intake.ManifestFile{{BoxID: "b1", Version: "v1", Name: "a.md", Digest: "dd", Size: 1, MediaType: "text/markdown"}},
		intake.Grouping{Rule: "single-scan"}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	fetch := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]string
		_ = json.NewDecoder(r.Body).Decode(&body)
		if body["ref"] == "" {
			t.Error("fetch called without ref")
		}
		w.Write([]byte(`{"manifest_id":"` + digest + `","digest":"` + digest +
			`","manifest":"` + base64.StdEncoding.EncodeToString(raw) +
			`","files":[]}`))
	}))
	defer fetch.Close()
	s := &Server{IntakeFetchURL: fetch.URL}
	st, body := s.bundleDeliver(ctx, map[string]any{"manifest_id": digest, "digest": digest, "ref": "r"})
	if st != http.StatusOK {
		t.Fatalf("verified delivery status = %d (%s)", st, body)
	}
	var decoded map[string]any
	if err := json.Unmarshal(body, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded["verified"] != true {
		t.Fatalf("body = %v", decoded)
	}
	// Same bytes, wrong commanded digest: substitution refused.
	st, _ = s.bundleDeliver(ctx, map[string]any{"manifest_id": digest, "digest": "ffffffff", "ref": "r"})
	if st != http.StatusBadRequest {
		t.Fatalf("digest-substituted status = %d, want 400", st)
	}
}

func TestBundleDeliverMismatch(t *testing.T) {
	ctx := context.Background()
	fetch := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"manifest_id":"other","digest":"other","manifest":"e30=","files":[]}`))
	}))
	defer fetch.Close()
	s := &Server{IntakeFetchURL: fetch.URL}
	st, _ := s.bundleDeliver(ctx, map[string]any{"manifest_id": "wanted", "digest": "wanted", "ref": "r"})
	if st != http.StatusBadRequest {
		t.Fatalf("substituted bundle status = %d, want 400", st)
	}
	if st, _ := s.bundleDeliver(ctx, map[string]any{}); st != http.StatusBadRequest {
		t.Fatalf("empty payload status = %d, want 400", st)
	}
	s.IntakeFetchURL = ""
	if st, _ := s.bundleDeliver(ctx, map[string]any{"manifest_id": "m", "digest": "d", "ref": "r"}); st != http.StatusInternalServerError {
		t.Fatalf("unconfigured status = %d, want 500", st)
	}
}

func TestFetchClientBounded(t *testing.T) {
	if DefaultFetchClient.Timeout != 60*time.Second {
		t.Fatalf("default fetch timeout = %v, want 60s", DefaultFetchClient.Timeout)
	}
	// Nil client takes the bounded default.
	ctx := context.Background()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"manifest_id":"m","digest":"d","manifest":"e30=","files":[]}`))
	}))
	defer srv.Close()
	if _, err := FetchBundle(ctx, nil, srv.URL, "r"); err != nil {
		t.Fatalf("nil-client fetch: %v", err)
	}
}

func TestFetchBundleErrors(t *testing.T) {
	ctx := context.Background()
	if _, err := FetchBundle(ctx, nil, "", "r"); err == nil {
		t.Fatal("empty endpoint accepted")
	}
	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer bad.Close()
	if _, err := FetchBundle(ctx, bad.Client(), bad.URL, "r"); err == nil {
		t.Fatal("401 accepted")
	}
	down := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer down.Close()
	if _, err := FetchBundle(ctx, down.Client(), down.URL, "r"); err == nil {
		t.Fatal("500 accepted")
	}
}
