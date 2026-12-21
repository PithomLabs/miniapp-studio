package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/PithomLabs/miniapp-studio/admit"
)

func TestValidateLocalAdvisoryPass(t *testing.T) {
	chdirRoot(t)
	installed, err := installToolkit(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	out, err := validateLocalRun(installed, "sha256:"+strings.Repeat("0", 64), "A", "admit/testdata/pass-v3")
	if err != nil {
		t.Fatalf("advisory run errored: %v", err)
	}
	for _, want := range []string{"ADVISORY", "admit " + admit.AdmitVersion, "mcp-framework/1", "advisory-pass"} {
		if !strings.Contains(out, want) {
			t.Fatalf("output lacks %q:\n%s", want, out)
		}
	}
}

func TestValidateLocalSkewRefused(t *testing.T) {
	chdirRoot(t)
	installed, err := installToolkit(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	// Simulate a stale bundle: rewrite the manifest versions.
	rewriteManifest(t, installed, "mcp-framework/1", "0.0.0-stale")
	_, err = validateLocalRun(installed, "sha256:"+strings.Repeat("0", 64), "A", "admit/testdata/pass-v3")
	if err == nil {
		t.Fatal("stale bundle accepted (skew must refuse)")
	}
	if !strings.Contains(err.Error(), "skew") || !strings.Contains(err.Error(), "0.0.0-stale") {
		t.Fatalf("refusal = %v (must name skew + versions)", err)
	}
}

func TestValidateLocalBadInputs(t *testing.T) {
	chdirRoot(t)
	installed, err := installToolkit(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	digest := "sha256:" + strings.Repeat("0", 64)
	for name, tc := range map[string]struct {
		toolkit, snapshot, class, target string
	}{
		"missing toolkit": {"nope", digest, "A", "admit/testdata/pass-v3"},
		"bad digest":      {installed, "nope", "A", "admit/testdata/pass-v3"},
		"bad class":       {installed, digest, "Z", "admit/testdata/pass-v3"},
		"missing dir":     {installed, digest, "A", "admit/testdata/nope"},
	} {
		if _, err := validateLocalRun(tc.toolkit, tc.snapshot, tc.class, tc.target); err == nil {
			t.Fatalf("%s: accepted", name)
		}
	}
}

func TestValidateLocalNeverGates(t *testing.T) {
	// Advisory means advisory: findings never become a
	// non-zero exit. Only tooling failures (bad inputs,
	// unreadable files, skew) return errors.
	chdirRoot(t)
	installed, err := installToolkit(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	out, err := validateLocalRun(installed, "sha256:"+strings.Repeat("0", 64), "A", "admit/testdata/fail-v3-registration")
	if err != nil {
		t.Fatalf("advisory run errored on findings (must exit 0): %v", err)
	}
	if !strings.Contains(out, "advisory-fail") {
		t.Fatalf("output lacks advisory-fail:\n%s", out)
	}
}

func TestValidateLocalMissingManifest(t *testing.T) {
	chdirRoot(t)
	installed, err := installToolkit(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	// pass-v3 fixture minus miniapp.json: tooling error (the
	// runner cannot evaluate), not an advisory verdict.
	if _, err := validateLocalRun(installed, "sha256:"+strings.Repeat("0", 64), "A", "admit/testdata"); err == nil {
		t.Fatal("manifest-less dir accepted")
	}
}

func rewriteManifest(t *testing.T, root, contract, admit string) {
	t.Helper()
	mp := filepath.Join(root, "manifest.json")
	raw, err := os.ReadFile(mp)
	if err != nil {
		t.Fatal(err)
	}
	var man map[string]any
	if err := json.Unmarshal(raw, &man); err != nil {
		t.Fatal(err)
	}
	man["contract"] = contract
	man["admit"] = admit
	raw, err = json.Marshal(man)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(mp, raw, 0o644); err != nil {
		t.Fatal(err)
	}
}
