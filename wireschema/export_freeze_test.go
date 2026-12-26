package wireschema

// Export freeze (G1-05/B2 slot 1): the v0.2.11 wireschema public API is
// FROZEN. This test diffs `go doc -all` against the checked-in golden
// (API shape AND public docs -- both change only deliberately).
//
// The frozen surface is the v1 persisted schema contract plus the
// in-memory agent tool-description API. The following are deliberately
// NOT part of the v0.2.11 public API and are asserted absent:
//   wireschema.ParseV2
//   wireschema.CompatibleV2
//   wireschema.SchemaV2.Marshal
//   wireschema.SchemaV2.Fingerprint
// These were removed when agent tool schemas were reduced to in-memory
// only; persisted schemas remain v1 wireschema.Schema and must keep
// Schema.Marshal / Schema.Fingerprint for v0.2.10 wire compatibility.
//
// To amend: make the change, regenerate with the command in the failure
// message, REVIEW the diff (every hunk must be intended +
// compat-analyzed), then commit golden + code together. Never regenerate
// blindly to silence red.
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

// frozenExportPackages lists the frozen packages of the wireschema
// module surface, in golden order. wireschema is a single package;
// any subpackage added under wireschema/ escapes the freeze and fails
// this completeness leg.
var frozenExportPackages = []string{"."}

// removedExports are symbols that must NOT appear in the exported API.
// Their absence is part of the v0.2.11 freeze.
var removedExports = []string{
	"func ParseV2",
	"func CompatibleV2",
	"func (SchemaV2) Marshal",
	"func (SchemaV2) Fingerprint",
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
	// Completeness: the wireschema directory must contain exactly the
	// frozen package set -- no subpackage may escape. `go list ./...`
	// from the wireschema directory yields one line: the wireschema
	// package path (relative or fully qualified depending on whether
	// wireschema is itself a module root).
	listed := packagesListed(t, goBin, dir)
	sort.Strings(listed)
	want := append([]string(nil), frozenExportPackages...)
	sort.Strings(want)
	if strings.Join(listed, ",") != strings.Join(want, ",") {
		t.Fatalf("package set drifted:\n got:  %s\n want: %s\n(add/remove deliberately with golden regen)", strings.Join(listed, ","), strings.Join(want, ","))
	}

	// Export surface: `go doc -all wireschema` must match the golden.
	cmd := exec.Command(goBin, "doc", "-all", "wireschema")
	cmd.Dir = dir
	// Hermetic: doc rendering must never touch the network
	// (stale module-graph edges stall or fail offline).
	cmd.Env = append(os.Environ(), "GOPROXY=off")
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("go doc -all wireschema: %v", err)
	}
	got := string(out)
	if !strings.HasSuffix(got, "\n") {
		got += "\n"
	}
	raw, err := os.ReadFile(filepath.Join(dir, "testdata", "exports.txt"))
	if err != nil {
		t.Fatalf("read golden: %v (generate it: %s)", err, regenHint())
	}
	if got != string(raw) {
		t.Fatalf("export surface drifted (review every hunk; regen only deliberately):\n%s", diffHint(got, string(raw)))
	}

	// Removed-export leg: the four symbols below must be absent from
	// the exported API. Their presence means the freeze was broken.
	if sym := removedExportFinding(got); sym != "" {
		t.Fatalf("removed export still present: %q (wireschema v0.2.11 removes %s)", sym, sym)
	}
}

// removedExportFinding returns the first forbidden exported symbol found in
// doc, or "" when the document is clean. Keeping this pure helper separate
// lets TestRemovedExportRegression exercise the real detector.
func removedExportFinding(doc string) string {
	for _, sym := range removedExports {
		if strings.Contains(doc, sym) {
			return sym
		}
	}
	return ""
}

// TestRemovedExportRegression is regression coverage: it proves the
// removed-export detector fails closed for every forbidden symbol. This test
// does not touch the golden; it only exercises the detection logic.
func TestRemovedExportRegression(t *testing.T) {
	for _, sym := range removedExports {
		synthetic := "package wireschema\n\n" + sym + "\n"
		if got := removedExportFinding(synthetic); got != sym {
			t.Fatalf("removed export %q was not detected (got %q)", sym, got)
		}
	}
	if got := removedExportFinding("package wireschema\n"); got != "" {
		t.Fatalf("clean doc produced a false removed-export finding %q", got)
	}
}

// packagesListed returns the package paths emitted by `go list ./...`
// from dir, normalized so the current package directory appears as ".".
func packagesListed(t *testing.T, goBin, dir string) []string {
	t.Helper()
	modPath := strings.TrimSpace(string(mustOutputMod(t, goBin, dir)))
	raw := mustOutput(t, goBin, dir, "list")
	var listed []string
	for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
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
		// go list from a non-module-root subdir may return a relative
		// path like ./wireschema; normalize to "." for the package
		// that is the wireschema directory itself.
		if strings.HasSuffix(rel, "wireschema") || strings.HasSuffix(line, "/wireschema") || strings.HasSuffix(line, "wireschema") {
			listed = append(listed, ".")
			continue
		}
		listed = append(listed, "./"+rel)
	}
	return listed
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
	return "export GOPROXY=off; cd <root>/wireschema && go doc -all wireschema > testdata/exports.txt"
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
