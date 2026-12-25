package agent

import (
	"os/exec"
	"path/filepath"
	goruntime "runtime"
	"strings"
	"testing"
)

// Eino stays an engine-internal detail: only this package may import
// Eino modules anywhere in the runtime module. The cloudwego/eino
// substring covers eino proper and eino-ext/* (shared prefix);
// eino-contrib lives under its own org path and is matched
// separately (F-003).
func TestEinoImportsConfined(t *testing.T) {
	_, file, _, ok := goruntime.Caller(0)
	if !ok {
		t.Fatal("caller unavailable")
	}
	modDir := filepath.Dir(filepath.Dir(file))
	goBin, err := exec.LookPath("go")
	if err != nil {
		t.Skip("go toolchain required for the eino-boundary gate")
	}
	for _, field := range []string{"Imports", "TestImports"} {
		cmd := exec.Command(goBin, "list", "-f",
			"{{.ImportPath}} <- {{join ."+field+" \" \"}}", "./...")
		cmd.Dir = modDir
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("go list %s: %v", field, err)
		}
		for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
			parts := strings.SplitN(line, " <- ", 2)
			if len(parts) != 2 {
				continue
			}
			pkg, imports := parts[0], parts[1]
			if !strings.Contains(imports, "cloudwego/eino") &&
				!strings.Contains(imports, "eino-contrib") {
				continue
			}
			if !strings.HasSuffix(pkg, "/runtime/agent") {
				t.Errorf("eino import outside engine: %s (%s)", pkg, field)
			}
		}
	}
}
