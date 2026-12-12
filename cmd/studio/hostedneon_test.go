package main

// Picker fixture tests: fake neon runners + scripted stdin.
// Covers project auto-selection, branch eligibility (protected /
// denylisted / markerless), refresh-on-ineligible, EOF and
// confirm aborts, host-mismatch abort, and happy-path env
// selection output. No live Neon contact; DSNs are fakes.

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const fakePickDSN = "postgres://u:p@ep-fake-host.example:5432/neondb?sslmode=verify-full\n"

func withFakeNeon(t *testing.T, projectsJSON string, branchesSeq [][]byte, connDSN string) {
	t.Helper()
	origP, origB, origC := neonProjectsList, neonBranchesList, neonConnectionString
	t.Cleanup(func() { neonProjectsList, neonBranchesList, neonConnectionString = origP, origB, origC })
	neonProjectsList = func(context.Context) ([]byte, error) { return []byte(projectsJSON), nil }
	call := 0
	neonBranchesList = func(context.Context, string) ([]byte, error) {
		b := branchesSeq[len(branchesSeq)-1]
		if call < len(branchesSeq) {
			b = branchesSeq[call]
		}
		call++
		return b, nil
	}
	neonConnectionString = func(_ context.Context, _, _, _ string, out io.Writer) error {
		_, err := out.Write([]byte(connDSN))
		return err
	}
}

func pickArgs(t *testing.T) (selPath, dsnPath string, args []string) {
	t.Helper()
	dir := t.TempDir()
	selPath = filepath.Join(dir, "sel.json")
	dsnPath = filepath.Join(dir, "dsn.tmp")
	args = []string{"--selection-out", selPath, "--dsn-out", dsnPath,
		"--metadata-file", filepath.Join(dir, "absent-meta.json")}
	return selPath, dsnPath, args
}

func TestHostedNeonPickerHappyPath(t *testing.T) {
	branches := `[{"id":"br-prod","name":"production","protected":true},
		{"id":"br-scratch","name":"kernel-pg18-test","protected":false,"endpoint_host":"ep-fake-host.example","version":"17"}]`
	withFakeNeon(t, `[{"id":"proj-1","name":"miniapp-studio"}]`, [][]byte{[]byte(branches)}, fakePickDSN)
	sel, dsn, args := pickArgs(t)
	var out strings.Builder
	// Pick ineligible #1 first (refresh), then eligible #2, confirm y.
	in := strings.NewReader("1\n2\ny\n")
	if err := runDevHostedNeon(args, in, &out); err != nil {
		t.Fatalf("picker: %v (out=%s)", err, out.String())
	}
	if !strings.Contains(out.String(), "INELIGIBLE") || !strings.Contains(out.String(), "kernel-pg18-test") {
		t.Fatalf("picker display missing marks:\n%s", out.String())
	}
	raw, err := os.ReadFile(sel)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"branch_id": "br-scratch"`, `"project_id": "proj-1"`, `"endpoint_hosts"`, `"ep-fake-host.example"`} {
		if !strings.Contains(string(raw), want) {
			t.Fatalf("selection missing %s: %s", want, raw)
		}
	}
	if st, _ := os.Stat(sel); st == nil || st.Mode().Perm() != 0o600 {
		t.Fatalf("selection mode = %v, want 0600", st)
	}
	if _, err := os.Stat(dsn); err != nil {
		t.Fatalf("dsn temp missing after success: %v", err)
	}
	if strings.Contains(out.String(), "FAKEPASS") || strings.Contains(out.String(), ":p@") {
		t.Fatalf("picker output leaked DSN material: %s", out.String())
	}
}

func TestHostedNeonPickerAborts(t *testing.T) {
	oneProj := `[{"id":"proj-1","name":"miniapp-studio"}]`
	branches := `[{"id":"br-scratch","name":"kernel-pg18-test","protected":false}]`
	cases := []struct {
		name  string
		input string
		dsn   string
	}{
		{"EOF at branch prompt", "", fakePickDSN},
		{"confirm declined", "1\nn\n", fakePickDSN},
		{"confirm EOF", "1\n", fakePickDSN},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			withFakeNeon(t, oneProj, [][]byte{[]byte(branches)}, tc.dsn)
			sel, dsn, args := pickArgs(t)
			var out strings.Builder
			if err := runDevHostedNeon(args, strings.NewReader(tc.input), &out); err == nil {
				t.Fatalf("accepted, want abort (out=%s)", out.String())
			}
			if _, err := os.Stat(sel); !os.IsNotExist(err) {
				t.Fatalf("selection file exists after abort (err=%v)", err)
			}
			if _, err := os.Stat(dsn); !os.IsNotExist(err) {
				t.Fatalf("dsn temp not cleaned after abort (err=%v)", err)
			}
		})
	}
	// Host mismatch: branch endpoint hint disagrees with DSN host.
	t.Run("host mismatch", func(t *testing.T) {
		mismatch := `[{"id":"br-scratch","name":"kernel-pg18-test","protected":false,"endpoint_host":"ep-other.example"}]`
		withFakeNeon(t, oneProj, [][]byte{[]byte(mismatch)}, fakePickDSN)
		sel, dsn, args := pickArgs(t)
		var out strings.Builder
		if err := runDevHostedNeon(args, strings.NewReader("1\ny\n"), &out); err == nil {
			t.Fatal("host mismatch accepted")
		}
		if _, err := os.Stat(sel); !os.IsNotExist(err) {
			t.Fatal("selection written on host mismatch")
		}
		if _, err := os.Stat(dsn); !os.IsNotExist(err) {
			t.Fatal("dsn temp not cleaned on mismatch abort")
		}
	})
	// No eligible branches: fail closed without looping.
	t.Run("no eligible", func(t *testing.T) {
		allBad := `[{"id":"br-prod","name":"production","protected":true},{"id":"br-main","name":"main","protected":true}]`
		withFakeNeon(t, oneProj, [][]byte{[]byte(allBad)}, fakePickDSN)
		_, _, args := pickArgs(t)
		var out strings.Builder
		err := runDevHostedNeon(args, strings.NewReader(""), &out)
		if err == nil || !strings.Contains(err.Error(), "no eligible") {
			t.Fatalf("err = %v, want no-eligible refusal", err)
		}
	})
}

func TestHostedNeonPickerMultiProjectSelect(t *testing.T) {
	projects := `[{"id":"proj-1","name":"alpha"},{"id":"proj-2","name":"miniapp-studio"}]`
	branches := `[{"id":"br-scratch","name":"kernel-pg18-test","protected":false}]`
	withFakeNeon(t, projects, [][]byte{[]byte(branches)}, fakePickDSN)
	sel, _, args := pickArgs(t)
	var out strings.Builder
	if err := runDevHostedNeon(args, strings.NewReader("2\n1\ny\n"), &out); err != nil {
		t.Fatalf("picker: %v", err)
	}
	raw, _ := os.ReadFile(sel)
	if !strings.Contains(string(raw), `"project_id": "proj-2"`) {
		t.Fatalf("wrong project selected: %s", raw)
	}
}
