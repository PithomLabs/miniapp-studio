package scripts

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Cred Taskfile target tests. Same conventions as w0_test.go: static
// gates plus stub out the studio binary (STUDIO_BIN) for offline E2E.

func credDir(t *testing.T) string {
	t.Helper()
	return filepath.Join(repoRoot(t), "scripts", "cred")
}

func credRun(t *testing.T, script string, env []string, args ...string) (string, int) {
	t.Helper()
	cmd := exec.Command("/bin/bash", append([]string{script}, args...)...)
	cmd.Env = append(os.Environ(), env...)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	err := cmd.Run()
	code := 0
	if err != nil {
		if exit, ok := err.(*exec.ExitError); ok {
			code = exit.ExitCode()
		} else {
			t.Fatalf("run %s: %v", script, err)
		}
	}
	return out.String(), code
}

func TestCredBashSyntax(t *testing.T) {
	for _, s := range []string{"doctor.sh", "issue.sh", "workload-bind.sh"} {
		p := filepath.Join(credDir(t), s)
		if out, err := exec.Command("bash", "-n", p).CombinedOutput(); err != nil {
			t.Errorf("bash -n %s: %v\n%s", s, err, out)
		}
	}
}

func TestCredNoSetX(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(credDir(t), "issue.sh"))
	if err != nil {
		t.Fatal(err)
	}
	raw2, err := os.ReadFile(filepath.Join(credDir(t), "doctor.sh"))
	if err != nil {
		t.Fatal(err)
	}
	raw3, err := os.ReadFile(filepath.Join(credDir(t), "workload-bind.sh"))
	if err != nil {
		t.Fatal(err)
	}
	for name, body := range map[string]string{"issue.sh": string(raw), "doctor.sh": string(raw2), "workload-bind.sh": string(raw3)} {
		for i, line := range strings.Split(body, "\n") {
			trimmed := strings.TrimSpace(line)
			if trimmed == "" || strings.HasPrefix(trimmed, "#") {
				continue
			}
			if strings.Contains(line, "set -x") || strings.Contains(line, "set -o xtrace") {
				t.Errorf("%s line %d enables tracing: %q", name, i+1, line)
			}
		}
	}
}

func TestCredExecutable(t *testing.T) {
	// rotate.sh is a symlink to issue.sh; Stat follows it.
	for _, name := range []string{"doctor.sh", "issue.sh", "rotate.sh", "workload-bind.sh"} {
		fi, err := os.Stat(filepath.Join(credDir(t), name))
		if err != nil {
			t.Fatal(err)
		}
		if fi.Mode().Perm()&0o111 == 0 {
			t.Errorf("%s is not executable", name)
		}
	}
}

func writeCredStub(t *testing.T, dir, body string) string {
	t.Helper()
	p := filepath.Join(dir, "studio-stub")
	if err := os.WriteFile(p, []byte("#!/usr/bin/env bash\n"+body), 0o755); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestCredDoctorStubE2E(t *testing.T) {
	for _, dep := range []string{"jq", "python3"} {
		if _, err := exec.LookPath(dep); err != nil {
			t.Skipf("missing %s", dep)
		}
	}
	dir := t.TempDir()
	ev := filepath.Join(dir, "evidence")
	okJSON := `{"rows":[{"name":"A","state":"ok","detail":"via env"}]}`
	stub := writeCredStub(t, dir, "printf '%s' \"$STUB_DOCTOR_JSON\"\n")
	base := []string{"PATH=" + os.Getenv("PATH"), "W0_EVIDENCE_DIR=" + ev, "STUDIO_BIN=" + stub}
	out, code := credRun(t, filepath.Join(credDir(t), "doctor.sh"),
		append(base, "STUB_DOCTOR_JSON="+okJSON))
	if code != 0 {
		t.Fatalf("all-ok run exited %d: %.300s", code, out)
	}
	raw, err := os.ReadFile(filepath.Join(ev, "latest-cred-doctor.json"))
	if err != nil {
		t.Fatal(err)
	}
	var v map[string]any
	if err := json.Unmarshal(raw, &v); err != nil {
		t.Fatalf("evidence is not JSON: %v", err)
	}
	if v["probe"] != "cred-doctor" {
		t.Errorf("envelope probe = %v", v["probe"])
	}
	badJSON := `{"rows":[{"name":"A","state":"missing","detail":"unset"}]}`
	out, code = credRun(t, filepath.Join(credDir(t), "doctor.sh"),
		append(base, "STUB_DOCTOR_JSON="+badJSON))
	if code != 1 || !strings.Contains(out, "credential problems: A") {
		t.Errorf("missing-row run exited %d: %.200s", code, out)
	}
}

func TestCredIssueStubE2E(t *testing.T) {
	for _, dep := range []string{"jq", "python3"} {
		if _, err := exec.LookPath(dep); err != nil {
			t.Skipf("missing %s", dep)
		}
	}
	dir := t.TempDir()
	ev := filepath.Join(dir, "evidence")
	stub := writeCredStub(t, dir, "printf 'operator token written to %s (0600)\\nfingerprint: abc123\\n' \"$4\"\n")
	out, code := credRun(t, filepath.Join(credDir(t), "issue.sh"),
		[]string{"PATH=" + os.Getenv("PATH"), "W0_EVIDENCE_DIR=" + ev,
			"STUDIO_BIN=" + stub, "CRED_OUT=" + filepath.Join(dir, "t")})
	if code != 0 {
		t.Fatalf("issue stub run exited %d: %.300s", code, out)
	}
	raw, err := os.ReadFile(filepath.Join(ev, "latest-cred-token-issue.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "abc123") {
		t.Errorf("evidence lacks fingerprint: %.200s", raw)
	}
	out, code = credRun(t, filepath.Join(credDir(t), "issue.sh"),
		[]string{"PATH=" + os.Getenv("PATH"), "W0_EVIDENCE_DIR=" + ev, "STUDIO_BIN=" + stub})
	if code != 2 {
		t.Errorf("missing CRED_OUT exited %d, want 2: %.200s", code, out)
	}
}

func TestCredWorkloadBindStubE2E(t *testing.T) {
	for _, dep := range []string{"jq", "python3"} {
		if _, err := exec.LookPath(dep); err != nil {
			t.Skipf("missing %s", dep)
		}
	}
	dir := t.TempDir()
	ev := filepath.Join(dir, "evidence")
	stub := writeCredStub(t, dir, "printf 'workload binding %s/%s active=%s\\n' t b true\n")
	base := []string{"PATH=" + os.Getenv("PATH"), "W0_EVIDENCE_DIR=" + ev,
		"STUDIO_BIN=" + stub, "WL_TENANT=t", "WL_BINDING=b"}
	out, code := credRun(t, filepath.Join(credDir(t), "workload-bind.sh"), base)
	if code != 0 {
		t.Fatalf("bind stub run exited %d: %.300s", code, out)
	}
	raw, err := os.ReadFile(filepath.Join(ev, "latest-workload-bind.json"))
	if err != nil {
		t.Fatal(err)
	}
	var v map[string]any
	if err := json.Unmarshal(raw, &v); err != nil {
		t.Fatalf("evidence is not JSON: %v", err)
	}
	if v["probe"] != "workload-bind" {
		t.Errorf("envelope probe = %v", v["probe"])
	}
	out, code = credRun(t, filepath.Join(credDir(t), "workload-bind.sh"),
		[]string{"PATH=" + os.Getenv("PATH"), "W0_EVIDENCE_DIR=" + ev, "STUDIO_BIN=" + stub})
	if code != 2 {
		t.Errorf("missing WL_TENANT exited %d, want 2: %.200s", code, out)
	}
}
