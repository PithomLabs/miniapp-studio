package sdk

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// TestClassATemplateCompiles proves the Class A template is a
// working Miniapp skeleton: copied to a scratch dir with the
// replace pointed at this checkout, it must build + vet clean.
// This is the template's core contract — a template that does
// not compile is not a template.
func TestClassATemplateCompiles(t *testing.T) {
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	repoRoot := filepath.Dir(filepath.Dir(thisFile))
	templateDir := filepath.Join(repoRoot, "templates", "class-a")
	scratch := t.TempDir()
	for _, name := range []string{"go.mod", "main.go", "miniapp.json", "README.md"} {
		raw, err := os.ReadFile(filepath.Join(templateDir, name))
		if err != nil {
			t.Fatalf("template %s: %v", name, err)
		}
		body := strings.ReplaceAll(string(raw),
			"REPLACE_WITH_STUDIO_CHECKOUT/sdk", filepath.Join(repoRoot, "sdk"))
		if err := os.WriteFile(filepath.Join(scratch, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, args := range [][]string{{"build", "./..."}, {"vet", "./..."}} {
		cmd := exec.Command("go", args...)
		cmd.Dir = scratch
		// The template is built in a scratch directory, outside the source
		// checkout. VCS stamping is irrelevant to this compile proof and must
		// not depend on the parent workspace having .git metadata.
		cmd.Env = append(os.Environ(), "GOFLAGS=-mod=mod -buildvcs=false", "GOWORK=off")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("go %v: %v\n%s", args, err, out)
		}
	}
}
