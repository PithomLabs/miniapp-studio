package sdk

// Export freeze (G1-05/B2 slot 1): the Miniapp-facing v3 surface is
// FROZEN. This test diffs `go doc -all` per frozen package against
// the checked-in golden (API shape AND public docs — both change
// only deliberately). To amend: make the change, regenerate with
// the command in the failure message, REVIEW the diff (every hunk
// must be intended + compat-analyzed), then commit golden + code
// together. Never regenerate blindly to silence red.
//
// Toolchain note: `go doc` rendering can shift across Go releases.
// The floor is go 1.27 (go.mod); a toolchain bump that re-renders
// output needs one reviewed regeneration, same as any amend.

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"testing"
)

// frozenExportPackages lists the frozen public surface of this
// module, in golden order. A package missing here fails the
// completeness leg (add it deliberately with its golden).
var frozenExportPackages = []string{".", "./policy"}

func TestExportFreeze(t *testing.T) {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("caller unavailable")
	}
	dir := filepath.Dir(file)
	goBin, err := exec.LookPath("go")
	if err != nil {
		t.Skip("go toolchain required for the export-freeze gate")
	}
	// Completeness (F7): the module's package set must equal the
	// frozen set exactly — a new sdk subpackage used to escape
	// silently (sdk is invisible to root M13).
	modPath := strings.TrimSpace(string(mustOutputMod(t, goBin, dir)))
	var listed []string
	for _, line := range strings.Split(strings.TrimSpace(string(mustOutput(t, goBin, dir, "list"))), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		rel := strings.TrimPrefix(line, modPath)
		rel = strings.TrimPrefix(rel, "/")
		if rel == "" {
			listed = append(listed, ".")
			continue
		}
		listed = append(listed, "./"+rel)
	}
	sort.Strings(listed)
	want := append([]string(nil), frozenExportPackages...)
	sort.Strings(want)
	if strings.Join(listed, ",") != strings.Join(want, ",") {
		t.Fatalf("package set drifted:\n got:  %s\n want: %s\n(add/remove deliberately with golden regen)", strings.Join(listed, ","), strings.Join(want, ","))
	}
	var sb strings.Builder
	for _, pkg := range frozenExportPackages {
		cmd := exec.Command(goBin, "doc", "-all", pkg)
		cmd.Dir = dir
		// Hermetic: doc rendering must never touch the network
		// (stale module-graph edges stall or fail offline).
		cmd.Env = append(os.Environ(), "GOPROXY=off")
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("go doc -all %s: %v", pkg, err)
		}
		sb.WriteString("===== PACKAGE " + pkg + " =====\n")
		sb.Write(out)
		if !strings.HasSuffix(sb.String(), "\n") {
			sb.WriteString("\n")
		}
	}
	got := sb.String()
	raw, err := os.ReadFile(filepath.Join(dir, "testdata", "exports.txt"))
	if err != nil {
		t.Fatalf("read golden: %v (generate it: %s)", err, regenHint())
	}
	if got != string(raw) {
		t.Fatalf("export surface drifted (review every hunk; regen only deliberately):\n%s", diffHint(got, string(raw)))
	}
}

func mustOutputMod(t *testing.T, goBin, dir string) []byte {
	t.Helper()
	cmd := exec.Command(goBin, "list", "-m")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOPROXY=off")
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("go list -m: %v", err)
	}
	return out
}

func mustOutput(t *testing.T, goBin, dir, sub string) []byte {
	t.Helper()
	cmd := exec.Command(goBin, sub, "./...")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOPROXY=off")
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("go %s: %v", sub, err)
	}
	return out
}

func regenHint() string {
	return "export GOPROXY=off; cd sdk && (go list ./... check vs frozenExportPackages) && for p in . ./policy; do echo \"===== PACKAGE $p =====\"; go doc -all $p; done > testdata/exports.txt"
}

// diffHint renders a compact first-divergence report (stdlib-only;
// full diffs belong in review tooling, not test output).
func diffHint(got, want string) string {
	gl, wl := strings.Split(got, "\n"), strings.Split(want, "\n")
	n := len(gl)
	if len(wl) < n {
		n = len(wl)
	}
	for i := 0; i < n; i++ {
		if gl[i] != wl[i] {
			return "first divergence at golden line " + itoa(i+1) +
				":\n got:  " + gl[i] + "\n want: " + wl[i] +
				"\n(regenerate deliberately: " + regenHint() + ")"
		}
	}
	return "length differs (got " + itoa(len(gl)) + " lines, want " + itoa(len(wl)) + ")"
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [32]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}
