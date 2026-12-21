package deploy

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/PithomLabs/miniapp-studio/admit"
)

// goWorkspaceH1 extends the golden workspace with a validated Go
// snapshot: manifest, module, sources, and a recorded validation.
func goWorkspaceH1(t *testing.T, files map[string]string) string {
	return goWorkspaceH1With(t, files, true)
}

// goWorkspaceH1With controls whether the Class A runtime policy profile is
// part of the validated workspace (the negative case needs it absent).
func goWorkspaceH1With(t *testing.T, files map[string]string, withProfile bool) string {
	t.Helper()
	t.Setenv("GOPROXY", "off")
	t.Setenv("GOTOOLCHAIN", "local")
	t.Setenv("CGO_ENABLED", "1")
	dir := setupWorkspace(t)
	if _, ok := files["miniapp.json"]; !ok {
		files["miniapp.json"] = `{"id":"invoice-review","owner":"acme-workspace","workflows":[{"id":"run","class":"A","substrate":"go","database":"neon","files":["*.go"]}]}`
	}
	if _, ok := files["go.mod"]; !ok {
		files["go.mod"] = "module fixture.local/h1bundle\n\ngo 1.24\n"
	}
	if withProfile {
		if _, ok := files["sdk/policy/profile.json"]; !ok {
			profile, err := os.ReadFile("../sdk/policy/profile.json")
			if err != nil {
				t.Fatal(err)
			}
			files["sdk/policy/profile.json"] = string(profile)
		}
	}
	for name, body := range files {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	closure, err := admit.Digest(dir, "")
	if err != nil {
		t.Fatalf("digest: %v", err)
	}
	if err := admit.WriteValidation(dir, "invoice-review", closure, "2026-01-01T00:00:00Z"); err != nil {
		t.Fatal(err)
	}
	return dir
}

// TestBuildShipsGoSnapshot pins the H1 bundle: manifest, admission
// record, module files, and every closure source ship with matching
// digests; the bundle digest pins them all.
func TestBuildShipsGoSnapshot(t *testing.T) {
	dir := goWorkspaceH1(t, map[string]string{
		"main.go": "package main\n\nfunc main() {}\n",
	})
	b, err := Build(dir)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	for _, want := range []string{"miniappspec.json", "miniapp.json", "admission.json", "go.mod", "main.go"} {
		if _, ok := b.Files[want]; !ok {
			t.Fatalf("bundle missing %s: %v", want, b.SortedNames())
		}
		if _, ok := b.Manifest.Files[want]; !ok {
			t.Fatalf("manifest missing %s", want)
		}
	}
	// The shipped admission record verifies against the extracted
	// tree (plane-side re-verification closes the loop).
	extracted := t.TempDir()
	for name, data := range b.Files {
		p := filepath.Join(extracted, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	rec, err := admit.ReadValidation(extracted)
	if err == nil {
		t.Fatalf("extracted tree exposes the local record path: %v", rec)
	}
	// The plane reads the SHIPPED record (admission.json), not the
	// workspace-local path: decode it from the bundle bytes.
	var shipped admit.Validation
	if err := json.Unmarshal(b.Files["admission.json"], &shipped); err != nil {
		t.Fatalf("shipped record: %v", err)
	}
	if err := admit.VerifyExtracted(extracted, &shipped); err != nil {
		t.Fatalf("plane re-verify: %v", err)
	}
}

// TestBuildGoDriftRefuses pins build-time staleness: source mutated
// after validate refuses at build, with the file named.
func TestBuildGoDriftRefuses(t *testing.T) {
	dir := goWorkspaceH1(t, map[string]string{
		"main.go": "package main\n\nfunc main() {}\n",
	})
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\n\nfunc main() { println(1) }\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := Build(dir)
	if err == nil || !strings.Contains(err.Error(), "main.go") || !strings.Contains(err.Error(), "drifted") {
		t.Fatalf("err = %v", err)
	}
}

// TestBuildGoRequiresValidation pins validate-first: a Go workspace
// without a recorded snapshot never builds.
func TestBuildGoRequiresValidation(t *testing.T) {
	dir := setupWorkspace(t)
	for name, body := range map[string]string{
		"miniapp.json": `{"id":"invoice-review","owner":"acme-workspace","workflows":[]}`,
		"go.mod":       "module fixture.local/noval\n\ngo 1.24\n",
		"main.go":      "package main\n\nfunc main() {}\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	_, err := Build(dir)
	if err == nil || !strings.Contains(err.Error(), "without validation") {
		t.Fatalf("err = %v", err)
	}
}

// TestBuildGoReservedCollision pins the bundle-name guard: a closure
// file squatting on a reserved bundle name refuses instead of
// overwriting the shipped record.
func TestBuildGoReservedCollision(t *testing.T) {
	dir := goWorkspaceH1(t, map[string]string{
		"main.go":        "package main\n\nimport _ \"embed\"\n\n//go:embed admission.json\nvar x string\n\nfunc main() {}\n",
		"admission.json": "{}\n",
	})
	_, err := Build(dir)
	if err == nil || !strings.Contains(err.Error(), "reserved bundle name") {
		t.Fatalf("err = %v", err)
	}
}

// TestLiveDeployBindingGo pins deploy-side H1: fresh snapshots bind
// the live digests; drifted snapshots refuse before any transfer.
func TestLiveDeployBindingGo(t *testing.T) {
	dir := goWorkspaceH1(t, map[string]string{
		"main.go": "package main\n\nfunc main() {}\n",
	})
	s := admitWorkspace(t, dir)
	live, err := liveDeployBinding(dir, s, "sprite", "bundle1")
	if err != nil {
		t.Fatalf("fresh binding: %v", err)
	}
	if live.AdmissionDigest == "" || live.TestDigest == "" {
		t.Fatalf("binding lacks digests: %+v", live)
	}
	rec, err := admit.ReadValidation(dir)
	if err != nil {
		t.Fatal(err)
	}
	if live.AdmissionDigest != rec.BuildDigest || live.TestDigest != rec.TestDigest {
		t.Fatal("bound digests differ from the recorded snapshot")
	}
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\n\nfunc main() { println(1) }\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := liveDeployBinding(dir, s, "sprite", "bundle1"); err == nil ||
		!strings.Contains(err.Error(), "changed since validate") {
		t.Fatalf("drift err = %v", err)
	}
}

// TestLiveDeployBindingRequiresClassAProfile is the N03 negative: deploy
// admission must refuse a Class A workspace with no effective profile.
func TestLiveDeployBindingRequiresClassAProfile(t *testing.T) {
	dir := goWorkspaceH1With(t, map[string]string{
		"main.go": "package main\n\nfunc main() {}\n",
	}, false)
	s := admitWorkspace(t, dir)
	_, err := liveDeployBinding(dir, s, "sprite", "bundle1")
	if err == nil || !strings.Contains(err.Error(), "runtime policy profile") {
		t.Fatalf("Class A deploy without a profile: err = %v", err)
	}
}

// TestLiveDeployBindingValidatesProfile is the F06 pass-through proof: a
// resolved but INVALID profile must be consumed by CheckEx (not merely a
// missing-profile refusal).
func TestLiveDeployBindingValidatesProfile(t *testing.T) {
	dir := goWorkspaceH1With(t, map[string]string{
		"main.go":                 "package main\n\nfunc main() {}\n",
		"sdk/policy/profile.json": "{}",
	}, false)
	s := admitWorkspace(t, dir)
	_, err := liveDeployBinding(dir, s, "sprite", "bundle1")
	if err == nil || !strings.Contains(err.Error(), "runtime policy") {
		t.Fatalf("invalid profile not enforced on deploy: %v", err)
	}
}
