package kernel

// Kernel self-containment pin (F8): production imports in this
// module are stdlib + the module itself + pgx ONLY. pgx's own
// transitive deps (x/sync, x/text, ...) are pgx's business (pinned
// in go.mod as indirect); kernel code must not import them
// directly, and must never import any other Studio module or any
// third-party SDK. kernel:check's module-boundary grep is an
// absence check; this test is the positive pin.

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestKernelImportPin(t *testing.T) {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("caller unavailable")
	}
	dir := filepath.Dir(file)
	goBin, err := exec.LookPath("go")
	if err != nil {
		t.Skip("go toolchain required for the import-pin gate")
	}
	// Direct production imports per package ({{.Imports}} excludes
	// test-only imports — the pin covers the shipped surface).
	cmd := exec.Command(goBin, "list", "-f", `{{.ImportPath}} {{join .Imports " "}}`, "./...")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOPROXY=off")
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("go list: %v", err)
	}
	const self = "github.com/PithomLabs/miniapp-studio/kernel"
	var offenders []string
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		pkg, imports := fields[0], fields[1:]
		for _, imp := range imports {
			if imp == "C" {
				offenders = append(offenders, pkg+": cgo import "+imp)
				continue
			}
			first, _, _ := strings.Cut(imp, "/")
			if !strings.Contains(first, ".") {
				continue // stdlib
			}
			if imp == self || strings.HasPrefix(imp, self+"/") {
				continue // the module itself
			}
			if strings.HasPrefix(imp, "github.com/jackc/pgx/v5") {
				continue // the canonical Postgres driver
			}
			offenders = append(offenders, pkg+": "+imp)
		}
	}
	if len(offenders) > 0 {
		t.Errorf("kernel imports outside stdlib+self+pgx:\n  - %s", strings.Join(offenders, "\n  - "))
	}
}
