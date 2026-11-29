package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/PithomLabs/miniapp-studio/fly"
	"github.com/PithomLabs/miniapp-studio/preflight"
)

func TestPreflightUsage(t *testing.T) {
	var buf bytes.Buffer
	err := runAppTo([]string{"preflight", "--format", "json"}, &buf)
	if exitCodeOf(err) != AppExitUsage {
		t.Fatalf("exit = %v, want %d", err, AppExitUsage)
	}
	if !strings.Contains(buf.String(), "--app-id is required") {
		t.Fatalf("output %q missing usage reason", buf.String())
	}
}

func TestPreflightJSONReady(t *testing.T) {
	t.Setenv("STUDIO_DEFAULT_MODEL", "openrouter/free")
	t.Setenv("OPENROUTER_API_KEY", "test-only-fake-key")
	fake := fly.NewFakeConnectorManager()
	fake.Connections = []fly.Connection{{
		ID: "conn_box", Provider: "box", ConnectionType: "oauth",
		ProviderAccountID: "acct-1",
		AccessPolicy:      fly.AccessPolicy{AllowedEndpoints: []string{"/files"}},
	}}
	old := newConnectorLister
	newConnectorLister = func() preflight.ConnectorLister { return fake }
	t.Cleanup(func() { newConnectorLister = old })
	dir := t.TempDir()

	var buf bytes.Buffer
	err := runAppTo([]string{"preflight", "--app-id", "box-app",
		"--dir", dir, "--owner", "acme", "--provider", "box",
		"--endpoints", "/files/weekly", "--target", "local",
		"--format", "json"}, &buf)
	// box/oauth auth has no probe: not ready overall, exit error.
	if exitCodeOf(err) != AppExitError {
		t.Fatalf("exit = %v, want %d", err, AppExitError)
	}
	var doc PreflightDoc
	if err := json.Unmarshal(buf.Bytes(), &doc); err != nil {
		t.Fatalf("decode: %v\n%s", err, buf.String())
	}
	if doc.App != "box-app" || doc.Ready {
		t.Fatalf("doc = %+v, want app set and ready=false", doc)
	}
	if len(doc.Checks) < 8 {
		t.Fatalf("checks = %d, want >= 8", len(doc.Checks))
	}
	if strings.Contains(buf.String(), "test-only-fake-key") {
		t.Fatal("credential value leaked into JSON output")
	}
}

func TestPreflightAllReadyCustomAPI(t *testing.T) {
	t.Setenv("STUDIO_DEFAULT_MODEL", "openrouter/free")
	t.Setenv("OPENROUTER_API_KEY", "test-only-fake-key")
	fake := fly.NewFakeConnectorManager()
	fake.Connections = []fly.Connection{{
		ID: "conn_api", Provider: "custom_api", ConnectionType: "api_key",
		ProviderAccountID: "acct-2",
		AccessPolicy:      fly.AccessPolicy{AllowAll: true},
	}}
	fake.TestOutcome = fly.CustomAPITestResult{Status: "ok"}
	old := newConnectorLister
	newConnectorLister = func() preflight.ConnectorLister { return fake }
	t.Cleanup(func() { newConnectorLister = old })

	var buf bytes.Buffer
	err := runAppTo([]string{"preflight", "--app-id", "api-app",
		"--dir", t.TempDir(), "--provider", "custom_api",
		"--target", "local"}, &buf)
	if exitCodeOf(err) != AppExitOK {
		t.Fatalf("exit = %v, want 0\n%s", err, buf.String())
	}
	if !strings.Contains(buf.String(), "preflight: ready") {
		t.Fatalf("text output missing ready line:\n%s", buf.String())
	}
}

func TestPreflightBlockedSprite(t *testing.T) {
	var buf bytes.Buffer
	err := runAppTo([]string{"preflight", "--app-id", "x",
		"--dir", t.TempDir(), "--target", "sprite", "--format", "json"}, &buf)
	if exitCodeOf(err) != AppExitError {
		t.Fatalf("exit = %v, want %d", err, AppExitError)
	}
	var doc PreflightDoc
	if err := json.Unmarshal(buf.Bytes(), &doc); err != nil {
		t.Fatalf("decode: %v", err)
	}
	for _, c := range doc.Checks {
		if c.Dependency == "runtime.target" {
			if c.Status != preflight.StatusBlocked || !strings.Contains(c.Detail, "P1-4") {
				t.Fatalf("runtime row = %+v, want P1-4 blocked", c)
			}
			return
		}
	}
	t.Fatal("no runtime.target row")
}
