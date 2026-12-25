package runtime

// Export freeze (G1-05/B2 slot 3): the runtime public surface is
// FROZEN. This test diffs `go doc -all` per frozen package against
// the checked-in golden (API shape AND public docs) and fails
// closed on any unlisted package. To amend: make the change,
// regenerate with the command in the failure message, REVIEW the
// diff (every hunk intended + compat-analyzed), then commit golden
// + code together. Never regenerate blindly to silence red.
//
// Frozen set: the 9 API packages plus the module root, which
// exports the G1-10 contract-generation const (APIVersion).
// Deliberately excluded: internal/* (non-public by
// construction — G1-05 internal map) and cmd/* (operator CLIs,
// not importable APIs). Toolchain note: `go doc`
// rendering can shift across Go releases (floor go 1.27); a
// toolchain bump that re-renders needs one reviewed regeneration,
// same as any amend.

import (
	"os"
	"os/exec"
	"path/filepath"
	goruntime "runtime"
	"sort"
	"strings"
	"testing"
)

// frozenExportPackages lists the frozen public surface of this
// module, in golden order. A package missing here fails the
// completeness leg (add it deliberately with its golden).
var frozenExportPackages = []string{
	".",
	"./acc",
	"./agent",
	"./agentchannel",
	"./execa",
	"./execb",
	"./fx",
	"./ingress",
	"./migrate",
	"./operator",
	"./voice",
}

func TestExportFreeze(t *testing.T) {
	_, file, _, ok := goruntime.Caller(0)
	if !ok {
		t.Fatal("caller unavailable")
	}
	dir := filepath.Dir(file)
	goBin, err := exec.LookPath("go")
	if err != nil {
		t.Skip("go toolchain required for the export-freeze gate")
	}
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
			listed = append(listed, ".") // module root exports APIVersion (G1-10)
			continue
		}
		if strings.HasPrefix(rel, "internal/") || strings.HasPrefix(rel, "cmd/") {
			continue // deliberately unfrozen (see header)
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
		t.Fatalf("read golden: %v (generate it: %s)", err, rtRegenHint())
	}
	if got != string(raw) {
		t.Fatalf("export surface drifted (review every hunk; regen only deliberately):\n%s", rtDiffHint(got, string(raw)))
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

func rtRegenHint() string {
	return "export GOPROXY=off; cd runtime && (go list ./... check vs frozenExportPackages) && for p in " + strings.Join(frozenExportPackages, " ") + "; do echo \"===== PACKAGE $p =====\"; go doc -all $p; done > testdata/exports.txt"
}

// rtDiffHint renders a compact first-divergence report.
func rtDiffHint(got, want string) string {
	gl, wl := strings.Split(got, "\n"), strings.Split(want, "\n")
	n := len(gl)
	if len(wl) < n {
		n = len(wl)
	}
	for i := 0; i < n; i++ {
		if gl[i] != wl[i] {
			return "first divergence at golden line " + rtItoa(i+1) +
				":\n got:  " + gl[i] + "\n want: " + wl[i] +
				"\n(regenerate deliberately: " + rtRegenHint() + ")"
		}
	}
	return "length differs (got " + rtItoa(len(gl)) + " lines, want " + rtItoa(len(wl)) + ")"
}

func rtItoa(n int) string {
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
