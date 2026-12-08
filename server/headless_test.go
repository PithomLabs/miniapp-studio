package server

import (
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestRetiredRoutesGone proves the headless surface: every retired UI
// route answers JSON 404. DB-free: unknown paths never reach storage.
func TestRetiredRoutesGone(t *testing.T) {
	srv := &Server{logger: slog.Default()}
	srv.routes()
	gone := []struct{ method, target string }{
		{http.MethodGet, "/"},
		{http.MethodGet, "/login"},
		{http.MethodPost, "/login"},
		{http.MethodPost, "/logout"},
		{http.MethodGet, "/api/whoami"},
		{http.MethodGet, "/apps"},
		{http.MethodGet, "/apps/new"},
		{http.MethodPost, "/apps"},
		{http.MethodGet, "/connectors"},
		{http.MethodGet, "/console"},
		{http.MethodPost, "/console/decide"},
		{http.MethodGet, "/conversations"},
		{http.MethodGet, "/conversations/abc/events"},
		{http.MethodGet, "/activity"},
		{http.MethodGet, "/previews"},
		{http.MethodGet, "/incidents"},
		{http.MethodGet, "/release"},
		{http.MethodGet, "/static/focus/console.js"},
	}
	for _, tc := range gone {
		rec := doRequest(t, srv, tc.method, tc.target, "")
		if rec.Code != http.StatusNotFound {
			t.Errorf("%s %s = %d, want 404", tc.method, tc.target, rec.Code)
			continue
		}
		if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
			t.Errorf("%s %s content-type = %q, want application/json", tc.method, tc.target, ct)
		}
	}
}

// TestKeptRoutesLive proves the machine surface survived UI retirement:
// health/readiness answer, and the machine endpoints exist (they refuse
// unauthenticated input with non-404 statuses, never 404).
func TestKeptRoutesLive(t *testing.T) {
	srv, _ := testServer(t)
	if rec := doRequest(t, srv, http.MethodGet, "/healthz", ""); rec.Code != 200 {
		t.Errorf("healthz = %d", rec.Code)
	}
	if rec := doRequest(t, srv, http.MethodGet, "/readyz", ""); rec.Code != 200 {
		t.Errorf("readyz = %d", rec.Code)
	}
	machine := []string{"/gw/v1/callback", "/v1/intake/fetch", "/v1/intake/submit", "/v1/slack/events"}
	for _, target := range machine {
		rec := doRequest(t, srv, http.MethodPost, target, "")
		if rec.Code == http.StatusNotFound {
			t.Errorf("POST %s = 404, want a live route", target)
		}
	}
}

// TestNoFrontendAssetsInSource guards the retirement structurally: the
// server package must not embed, serve, or render any UI surface.
// DB-free; runs on every `go test ./...`.
//
// Narrow exception (plan2 §9, ADR-0016): ceremony.go renders the
// single-purpose, localhost-only human approval page. It may emit
// one static HTML document (the "text/html" marker) and nothing
// else on the forbidden list: no templates, no static assets, no
// sessions, no cookies, no console. Any other file touching any
// marker — or ceremony.go touching any other marker — fails.
func TestNoFrontendAssetsInSource(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	forbidden := []string{
		"go:embed templates", "go:embed static",
		"templates/", "static/focus",
		"text/html", "ExecuteTemplate", "template.New(",
		"renderFocus", "SessionCookie", "requireSession",
		"console.js",
	}
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".go") {
			continue
		}
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(".", name))
		if err != nil {
			t.Fatal(err)
		}
		for _, marker := range forbidden {
			if name == "ceremony.go" && marker == "text/html" {
				continue
			}
			if strings.Contains(string(raw), marker) {
				t.Errorf("%s still references UI surface %q", name, marker)
			}
		}
	}
	for _, dir := range []string{"templates", "static"} {
		if _, err := os.Stat(dir); !os.IsNotExist(err) {
			t.Errorf("server/%s still exists", dir)
		}
	}
}
