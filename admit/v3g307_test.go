package admit

// G3-07 strengthening legs: dot-imported SDK denial, dynamic
// Effect-site reference denial, role-2a database-authority import
// denial, and the templates/class-a compile proof against the
// retained SDK.

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func mustRule(t *testing.T, fs []Finding, rule, substr string) {
	t.Helper()
	for _, f := range fs {
		if f.Rule == rule && strings.Contains(f.Message, substr) {
			return
		}
	}
	t.Fatalf("findings %v missing rule %s containing %q", fs, rule, substr)
}

func TestV3DotImportDenied(t *testing.T) {
	mustRule(t, checkFixture(t, "fail-v3-dotimport"), "v3/registration", "dot-imported")
}

func TestV3DynamicSiteRefDenied(t *testing.T) {
	mustRule(t, checkFixture(t, "fail-v3-dynamic-site"), "v3/site-uses", "not a provable identifier")
}

func TestRole2aDBImportDenied(t *testing.T) {
	mustRule(t, checkFixture(t, "fail-role2a-db"), "v3/role-db", "database/sql")
}

// TestTemplateClassACompilesAgainstSDK proves the retained class-a
// scaffold compiles against the actual retained API v3 SDK
// (placeholder replace substituted with this checkout's sdk/).
func TestTemplateClassACompilesAgainstSDK(t *testing.T) {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("caller")
	}
	root := filepath.Dir(filepath.Dir(file)) // admit/ -> repo root
	tplDir := filepath.Join(root, "templates", "class-a")
	mainGo, err := os.ReadFile(filepath.Join(tplDir, "main.go"))
	if err != nil {
		t.Fatal(err)
	}
	sdkMod, err := os.ReadFile(filepath.Join(root, "sdk", "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	goVer := "1.24"
	for _, line := range strings.Split(string(sdkMod), "\n") {
		if strings.HasPrefix(line, "go ") {
			goVer = strings.TrimSpace(strings.TrimPrefix(line, "go "))
		}
	}
	dir := t.TempDir()
	gomod := "module example.local/miniapp-demo\n\ngo " + goVer + "\n\n" +
		"require github.com/PithomLabs/miniapp-studio/sdk v0.0.0\n\n" +
		"replace github.com/PithomLabs/miniapp-studio/sdk => " + filepath.Join(root, "sdk") + "\n"
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(gomod), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "main.go"), mainGo, 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("go", "build", "./...")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOPROXY=off", "GOTOOLCHAIN=local", "GOFLAGS=-mod=mod")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("template class-a does not compile against retained SDK: %v\n%s", err, out)
	}
}
