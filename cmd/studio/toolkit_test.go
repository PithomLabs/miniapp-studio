package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/PithomLabs/miniapp-studio/admit"
	"github.com/PithomLabs/miniapp-studio/mcp"
)

// chdirRoot mirrors the install precondition (run from the Studio
// checkout root, like status/doctor): sources resolve relative.
func chdirRoot(t *testing.T) {
	t.Helper()
	t.Chdir("../..")
}

func TestToolkitInstall(t *testing.T) {
	chdirRoot(t)
	dir := t.TempDir()
	installed, err := installToolkit(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"manifest.json",
		"sdk/sdk.go",
		"sdk/go.mod",
		"skills/catalog/plan.draft/skill.json",
		"skills/catalog/plan.draft/SKILL.md",
		"templates/class-a/README.md",
		"contracts/interface_consolidated_v3.md",
	} {
		if _, err := os.Stat(filepath.Join(installed, want)); err != nil {
			t.Fatalf("missing %s: %v", want, err)
		}
	}
	raw, err := os.ReadFile(filepath.Join(installed, "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	var man toolkitManifest
	if err := json.Unmarshal(raw, &man); err != nil {
		t.Fatal(err)
	}
	if man.Contract != mcp.FrameworkContractVersion {
		t.Fatalf("manifest contract = %q", man.Contract)
	}
	if man.Admit != admit.AdmitVersion {
		t.Fatalf("manifest admit = %q", man.Admit)
	}
	if len(man.Files) == 0 || len(man.Skills) == 0 {
		t.Fatal("manifest files/skills empty (vacuous manifest)")
	}
	if err := verifyToolkit(installed); err != nil {
		t.Fatalf("fresh install fails verify: %v", err)
	}
}

func TestToolkitTamperDetected(t *testing.T) {
	chdirRoot(t)
	installed, err := installToolkit(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(installed, "sdk", "sdk.go")
	raw, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	raw[0] ^= 0xff
	if err := os.WriteFile(target, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	err = verifyToolkit(installed)
	if err == nil || !strings.Contains(err.Error(), "sdk.go") {
		t.Fatalf("tamper verdict = %v (must name sdk.go)", err)
	}
}

func TestToolkitMissingFileDetected(t *testing.T) {
	chdirRoot(t)
	installed, err := installToolkit(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(installed, "templates", "class-a", "README.md")); err != nil {
		t.Fatal(err)
	}
	err = verifyToolkit(installed)
	if err == nil || !strings.Contains(err.Error(), "README.md") {
		t.Fatalf("missing-file verdict = %v (must name README.md)", err)
	}
}

func TestToolkitVersionMismatchDetected(t *testing.T) {
	chdirRoot(t)
	installed, err := installToolkit(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	mp := filepath.Join(installed, "manifest.json")
	raw, err := os.ReadFile(mp)
	if err != nil {
		t.Fatal(err)
	}
	var man map[string]any
	if err := json.Unmarshal(raw, &man); err != nil {
		t.Fatal(err)
	}
	man["contract"] = "mcp-framework/999"
	// Re-sign files map untouched: version check must fire
	// before (and independent of) digest verification.
	raw, err = json.Marshal(man)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(mp, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	err = verifyToolkit(installed)
	if err == nil || !strings.Contains(err.Error(), "mcp-framework/999") {
		t.Fatalf("version verdict = %v (must name the bad version)", err)
	}
}

func TestToolkitReinstallRefused(t *testing.T) {
	chdirRoot(t)
	dir := t.TempDir()
	if _, err := installToolkit(dir); err != nil {
		t.Fatal(err)
	}
	if _, err := installToolkit(dir); err == nil {
		t.Fatal("second install into same dir accepted (must refuse: versioned dir exists)")
	}
}

func TestToolkitValidatorCatalogueParity(t *testing.T) {
	// The catalogue baked into the bundle must equal the
	// validators admit.Verify actually emits (drift = bug).
	raw, err := os.ReadFile("../../admit/testdata/pass-v3/miniapp.json")
	if err != nil {
		t.Fatal(err)
	}
	profile, err := os.ReadFile("../../sdk/policy/profile.json")
	if err != nil {
		t.Fatal(err)
	}
	out, err := admit.Verify(admit.VerifyRequest{
		SnapshotDigest:       "sha256:" + strings.Repeat("0", 64),
		Class:                "A",
		ContractVersion:      "v3",
		Manifest:             raw,
		SrcDir:               "../../admit/testdata/pass-v3",
		RuntimeProfile:       profile,
		RuntimeProfileSource: "test",
	})
	if err != nil {
		t.Fatalf("fixture verify errored (not a verdict): %v", err)
	}
	got := map[string]bool{}
	for _, v := range out.Validators {
		got[v.Name] = true
	}
	for _, want := range validatorCatalogue {
		if !got[want] {
			t.Fatalf("catalogue %q not emitted (emitted: %v)", want, got)
		}
	}
	if len(got) != len(validatorCatalogue) {
		t.Fatalf("emitted %v != catalogue %v", got, validatorCatalogue)
	}
}

func TestSetupDefaultWritesNothing(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	err := runVisionSetup([]string{})
	if err == nil {
		t.Fatal("expected dev-binding error in empty HOME (proves the print path ran)")
	}
	if !strings.Contains(err.Error(), "dev-binding") {
		t.Fatalf("err = %v (want dev-binding complaint)", err)
	}
	entries, err := os.ReadDir(home)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("setup wrote %d entries to HOME (must print only)", len(entries))
	}
}

func TestDoctorToolkitCheck(t *testing.T) {
	chdirRoot(t)
	installed, err := installToolkit(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := doctorToolkitCheck(installed); err != nil {
		t.Fatalf("fresh bundle fails doctor: %v", err)
	}
	bad := filepath.Join(installed, "skills", "catalog", "plan.draft", "SKILL.md")
	raw, err := os.ReadFile(bad)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(bad, append(raw, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := doctorToolkitCheck(installed); err == nil {
		t.Fatal("tampered bundle passes doctor")
	}
	if err := doctorToolkitCheck(filepath.Join(t.TempDir(), "nope")); err == nil {
		t.Fatal("missing bundle passes doctor")
	}
}
