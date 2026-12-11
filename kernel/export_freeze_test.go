package kernel

// Export freeze (G1-05/B2 slot 3): the Kernel public surface is
// FROZEN. This test diffs `go doc -all` per frozen package against
// the checked-in golden (API shape AND public docs) and fails
// closed on any unlisted package. To amend: make the change,
// regenerate with the command in the failure message, REVIEW the
// diff (every hunk intended + compat-analyzed), then commit golden
// + code together. Never regenerate blindly to silence red.
//
// Frozen set: every API-bearing package INCLUDING the module
// root, which exports the Version const (F6: the old "doc-only"
// skip comment was false). internal/ trees do not exist in this
// module. Toolchain note: `go doc` rendering can
// shift across Go releases (floor go 1.27); a toolchain bump that
// re-renders needs one reviewed regeneration, same as any amend.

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
var frozenExportPackages = []string{
	".",
	"./audit",
	"./authz",
	"./dryrun",
	"./idempotency",
	"./identity",
	"./journal",
	"./kerneltest",
	"./minirun",
	"./pgstore",
	"./receipts",
	"./retry",
	"./tenant",
}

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
	// Completeness: the module's package set must equal the frozen
	// set exactly (new/renamed/removed packages fail closed).
	// NOTE: keep this test at module root (Dir below anchors it).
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
			listed = append(listed, ".") // module root exports Version (F6)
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
		t.Fatalf("read golden: %v (generate it: %s)", err, kernelRegenHint())
	}
	if got != string(raw) {
		t.Fatalf("export surface drifted (review every hunk; regen only deliberately):\n%s", kernelDiffHint(got, string(raw)))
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

func kernelRegenHint() string {
	return "export GOPROXY=off; cd kernel && (go list ./... check vs frozenExportPackages) && for p in " + strings.Join(frozenExportPackages, " ") + "; do echo \"===== PACKAGE $p =====\"; go doc -all $p; done > testdata/exports.txt"
}

// kernelDiffHint renders a compact first-divergence report.
func kernelDiffHint(got, want string) string {
	gl, wl := strings.Split(got, "\n"), strings.Split(want, "\n")
	n := len(gl)
	if len(wl) < n {
		n = len(wl)
	}
	for i := 0; i < n; i++ {
		if gl[i] != wl[i] {
			return "first divergence at golden line " + kernelItoa(i+1) +
				":\n got:  " + gl[i] + "\n want: " + wl[i] +
				"\n(regenerate deliberately: " + kernelRegenHint() + ")"
		}
	}
	return "length differs (got " + kernelItoa(len(gl)) + " lines, want " + kernelItoa(len(wl)) + ")"
}

func kernelItoa(n int) string {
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
