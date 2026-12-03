package scripts

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func mcpDir(t *testing.T) string {
	t.Helper()
	return filepath.Join(repoRoot(t), "scripts", "mcp")
}

func mcpScripts(t *testing.T) []string {
	t.Helper()
	entries, err := os.ReadDir(mcpDir(t))
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".sh") {
			out = append(out, filepath.Join(mcpDir(t), e.Name()))
		}
	}
	return out
}

func TestMcpBashSyntax(t *testing.T) {
	for _, s := range mcpScripts(t) {
		if out, err := exec.Command("bash", "-n", s).CombinedOutput(); err != nil {
			t.Errorf("bash -n %s: %v\n%s", s, err, out)
		}
	}
}

func TestMcpNoSetX(t *testing.T) {
	for _, s := range mcpScripts(t) {
		raw, err := os.ReadFile(s)
		if err != nil {
			t.Fatal(err)
		}
		for i, line := range strings.Split(string(raw), "\n") {
			trimmed := strings.TrimSpace(line)
			if trimmed == "" || strings.HasPrefix(trimmed, "#") {
				continue
			}
			if strings.Contains(line, "set -x") || strings.Contains(line, "set -o xtrace") {
				t.Errorf("%s line %d enables tracing: %q", s, i+1, line)
			}
		}
	}
}

func TestMcpExecutable(t *testing.T) {
	// T3 scripts run as ./scripts/mcp/t3-*.sh from Taskfile targets:
	// they must carry the executable bit (write_file does not set it).
	for _, name := range []string{"t2-run.sh", "t3-setup.sh", "t3-check.sh", "t3-run.sh", "t3-clean.sh", "t3-doctor.sh", "t3-agent-setup.sh", "t3-agent-check.sh", "t3-agent-run.sh"} {
		fi, err := os.Stat(filepath.Join(mcpDir(t), name))
		if err != nil {
			t.Fatal(err)
		}
		if fi.Mode().Perm()&0o111 == 0 {
			t.Errorf("%s is not executable (run: chmod +x scripts/mcp/%s)", name, name)
		}
	}
}

func TestMcpLibSourceClean(t *testing.T) {
	// lib.sh is sourced, not executed: source it and assert silence.
	cmd := exec.Command("/bin/bash", "-c", "source \"$1\" && echo SOURCED", "sh", filepath.Join(mcpDir(t), "lib.sh"))
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	if err := cmd.Run(); err != nil {
		t.Fatalf("source lib.sh: %v\n%s", err, buf.String())
	}
	if strings.TrimSpace(buf.String()) != "SOURCED" {
		t.Fatalf("lib.sh has side effects on source: %q", buf.String())
	}
}
