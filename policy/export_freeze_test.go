package policy

// Export freeze (G1-05/B2 slot 1+7): the root module's Miniapp-
// facing surface (spec/ intent record + connector/ availability
// and descriptor contracts) is FROZEN. This test diffs `go doc
// -all` per frozen package against the checked-in golden and fails
// closed on drift. Framework-internal root packages (grants,
// broker, admit, dbenv, …) are Miniapp-denied by M13 and evolve
// without a freeze — only the contract surface freezes here. To
// amend: make the change, regenerate with the command in the
// failure message, REVIEW the diff, then commit golden + code
// together. Never regenerate blindly to silence red.

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// frozenExportPackages lists the frozen Miniapp-facing root
// surface, in golden order.
var frozenExportPackages = []string{"./spec", "./connector"}

func TestExportFreeze(t *testing.T) {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("caller unavailable")
	}
	// This test lives in policy/; the module root is its parent.
	dir := filepath.Dir(filepath.Dir(file))
	goBin, err := exec.LookPath("go")
	if err != nil {
		t.Skip("go toolchain required for the export-freeze gate")
	}
	var sb strings.Builder
	for _, pkg := range frozenExportPackages {
		cmd := exec.Command(goBin, "doc", "-all", pkg)
		cmd.Dir = dir
		// Hermetic: doc rendering must never touch the network.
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
	raw, err := os.ReadFile(filepath.Join(dir, "policy", "testdata", "exports.txt"))
	if err != nil {
		t.Fatalf("read golden: %v (generate it: %s)", err, rootRegenHint())
	}
	if got != string(raw) {
		t.Fatalf("export surface drifted (review every hunk; regen only deliberately):\n%s", rootDiffHint(got, string(raw)))
	}
}

func rootRegenHint() string {
	return "export GOPROXY=off; cd <root> && for p in ./spec ./connector; do echo \"===== PACKAGE $p =====\"; go doc -all $p; done > policy/testdata/exports.txt"
}

// rootDiffHint renders a compact first-divergence report.
func rootDiffHint(got, want string) string {
	gl, wl := strings.Split(got, "\n"), strings.Split(want, "\n")
	n := len(gl)
	if len(wl) < n {
		n = len(wl)
	}
	for i := 0; i < n; i++ {
		if gl[i] != wl[i] {
			return "first divergence at golden line " + rootItoa(i+1) +
				":\n got:  " + gl[i] + "\n want: " + wl[i] +
				"\n(regenerate deliberately: " + rootRegenHint() + ")"
		}
	}
	return "length differs (got " + rootItoa(len(gl)) + " lines, want " + rootItoa(len(wl)) + ")"
}

func rootItoa(n int) string {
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
