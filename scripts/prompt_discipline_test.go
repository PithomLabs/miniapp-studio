package scripts

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestSecretPromptCentralized pins the echo-discipline fix: no inline
// secret reads in bootstrap.sh (all secret entry goes through
// secret_prompt), and prompt.sh disables echo BEFORE printing any
// prompt bytes (no scheduler interleaving can echo a secret).
// Deterministic RED on the pre-fix shape (inline `read -rs`).
func TestSecretPromptCentralized(t *testing.T) {
	root := repoRoot(t)
	raw, err := os.ReadFile(filepath.Join(root, "scripts", "bootstrap.sh"))
	if err != nil {
		t.Fatal(err)
	}
	body := string(raw)
	if strings.Contains(body, "read -rs") {
		t.Fatal("bootstrap.sh has inline secret reads (must use secret_prompt)")
	}
	lib, err := os.ReadFile(filepath.Join(root, "scripts", "lib", "prompt.sh"))
	if err != nil {
		t.Fatal(err)
	}
	lbody := string(lib)
	off := strings.Index(lbody, "stty -echo")
	pr := strings.Index(lbody, "printf '%s'")
	if off < 0 || pr < 0 || off > pr {
		t.Fatal("prompt.sh must disable echo before printing prompt bytes")
	}
	if !strings.Contains(lbody, "stty echo") {
		t.Fatal("prompt.sh must restore echo")
	}
}

// TestSecretPromptNoLeak runs the PTY probe: reactive typing after
// the prompt bytes must not echo, the value must land exactly,
// and echo must be restored for subsequent plain reads.
func TestSecretPromptNoLeak(t *testing.T) {
	root := repoRoot(t)
	cmd := exec.Command("python3", filepath.Join(root, "scripts", "testdata", "prompt_probe.py"),
		filepath.Join(root, "scripts", "lib"))
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("probe failed: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), "probe green") {
		t.Fatalf("probe output:\n%s", out)
	}
}
