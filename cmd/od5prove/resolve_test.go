package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestResolveDockerDigest emulates the Docker Hub token +
// registry flow over httptest (hermetic: proves the client
// logic; live compat is proven by the OD-5 run itself).
func TestResolveDockerDigest(t *testing.T) {
	const indexDigest = "sha256:" + "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	const amd64Digest = "sha256:" + "fedcba9876543210fedcba9876543210fedcba9876543210fedcba9876543210"
	auth := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.URL.RawQuery, "repository:library%2Fhello-world") &&
			!strings.Contains(r.URL.RawQuery, "repository:library/hello-world") {
			t.Errorf("auth scope = %q", r.URL.RawQuery)
		}
		w.Write([]byte(`{"token":"tok123"}`))
	}))
	defer auth.Close()
	reg := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer tok123" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Header().Set("Docker-Content-Digest", indexDigest)
		if r.Method == http.MethodHead {
			return
		}
		w.Write([]byte(`{"manifests":[
			{"digest":"` + amd64Digest + `","platform":{"os":"linux","architecture":"amd64"}},
			{"digest":"sha256:arm64","platform":{"os":"linux","architecture":"arm64"}}
		]}`))
	}))
	defer reg.Close()
	index, amd64, err := resolveDockerDigestEndpoints(context.Background(), auth.URL, reg.URL, "library/hello-world")
	if err != nil {
		t.Fatal(err)
	}
	if index != indexDigest || amd64 != amd64Digest {
		t.Fatalf("index=%s amd64=%s", index, amd64)
	}
}
