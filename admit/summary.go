package admit

import (
	"bytes"
	"fmt"
	"io"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/PithomLabs/miniapp-studio/spec"
)

// Summary is the human review model for one Go Miniapp workspace:
// what it is, what each workflow does (class + crash evidence),
// what it depends on, and which approvals its declarations imply.
// It merges the Go manifest (miniapp.json) with the validated spec
// when one is available. Unlike Check (fail closed), Summarize
// degrades loudly: an unverifiable part becomes an explicit marker,
// never a silent omission — except a malformed manifest, which is
// itself an error.
type Summary struct {
	ID        string
	Owner     string
	Workflows []WorkflowSummary
	Modules   []string
	Approvals []string
}

// WorkflowSummary is one workflow's review row.
type WorkflowSummary struct {
	ID         string
	Class      string
	Files      int
	CrashTests int
}

// Summarize builds the review model. specDoc may be nil (Go-only
// workspace); srcDir locates workflow files, crash tests, and the
// Go module for dependency listing.
func Summarize(manifestBytes []byte, specDoc *spec.MiniappSpec, srcDir string) (Summary, error) {
	m, err := DecodeManifest(manifestBytes)
	if err != nil {
		return Summary{}, err
	}
	var out Summary
	out.ID, out.Owner = m.ID, m.Owner
	for _, w := range m.Workflows {
		ws := WorkflowSummary{ID: w.ID, Class: w.Class}
		for _, g := range w.Files {
			hits, _ := filepath.Glob(filepath.Join(srcDir, g))
			ws.Files += len(hits)
		}
		for _, g := range w.CrashTests {
			hits, _ := filepath.Glob(filepath.Join(srcDir, g))
			ws.CrashTests += len(hits)
		}
		out.Workflows = append(out.Workflows, ws)
		switch w.Class {
		case "D":
			out.Approvals = append(out.Approvals,
				fmt.Sprintf("durable workflow %s: owner approval before activation (%d crash-test files)", w.ID, ws.CrashTests))
		case "C":
			out.Approvals = append(out.Approvals,
				fmt.Sprintf("bounded batch %s: owner approval before first scheduled run", w.ID))
		}
	}
	if specDoc != nil {
		for i := range specDoc.Capabilities.Operations {
			op := &specDoc.Capabilities.Operations[i]
			ax := op.EffectiveAxes()
			switch {
			case ax.EffectRisk == spec.RiskIrreversible:
				out.Approvals = append(out.Approvals,
					fmt.Sprintf("irreversible effect %s: owner approval (%s)", op.ID, ax.TrustMode))
			case ax.TrustMode == spec.TrustConfirm:
				out.Approvals = append(out.Approvals,
					fmt.Sprintf("confirm: %s (risk %s)", op.ID, ax.EffectRisk))
			}
		}
	}
	out.Modules = listModules(srcDir)
	if len(out.Approvals) == 0 {
		out.Approvals = []string{"none derivable from declarations (manual review still required for provider effects)"}
	}
	return out, nil
}

// listModules returns non-std module requirements, or a single
// explicit unverified marker when the toolchain cannot answer.
func listModules(srcDir string) []string {
	cmd := exec.Command("go", "list", "-m", "all")
	cmd.Dir = srcDir
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return []string{fmt.Sprintf("unverified (go list failed: %v %s)",
			err, strings.TrimSpace(stderr.String()))}
	}
	var mods []string
	first := true
	for _, line := range strings.Split(stdout.String(), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		if first {
			first = false
			continue // main module
		}
		mods = append(mods, fields[0])
	}
	if len(mods) == 0 {
		return []string{"stdlib only"}
	}
	return mods
}

// RenderSummary writes the human review section: one line per
// workflow, the dependency list, and the approval checklist. All
// identifiers come from validated declarations; free-text fields
// are sanitized to one printable line.
func RenderSummary(w io.Writer, s Summary) {
	fmt.Fprintf(w, "Go Miniapp: %s\n", oneLine(s.ID))
	fmt.Fprintln(w, "Workflows:")
	if len(s.Workflows) == 0 {
		fmt.Fprintln(w, "  (none declared)")
	}
	for _, wf := range s.Workflows {
		fmt.Fprintf(w, "  %s — Class %s, %d files, %d crash-test files\n",
			oneLine(wf.ID), oneLine(wf.Class), wf.Files, wf.CrashTests)
	}
	fmt.Fprintf(w, "Dependencies: %s\n", strings.Join(oneLines(s.Modules), ", "))
	fmt.Fprintln(w, "Approvals implied:")
	for _, a := range s.Approvals {
		fmt.Fprintf(w, "  - %s\n", oneLine(a))
	}
}

func oneLine(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r == '\n' || r == '\r' || r == '\t' {
			b.WriteByte(' ')
		} else if r < 0x20 || r == 0x7f {
			fmt.Fprintf(&b, "\\x%02x", r)
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func oneLines(in []string) []string {
	out := make([]string, len(in))
	for i, s := range in {
		out[i] = oneLine(s)
	}
	return out
}
