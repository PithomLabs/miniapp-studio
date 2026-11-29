package testrun

import (
	"fmt"
	"io"

	"github.com/PithomLabs/miniapp-studio/spec"
)

// RenderText writes the plain-language report. Workflow and fixture
// names appear (composition level, needed to act); operation ids,
// connections, paths, and step ids never appear on success paths.
// Failure details name the failed workflow and step: a failing test
// that cannot say where it failed cannot be fixed.
func RenderText(w io.Writer, rep Report) {
	passed, failed, inconclusive := 0, 0, 0
	for _, c := range rep.Checks {
		switch c.Status {
		case StatusPass:
			passed++
		case StatusFail:
			failed++
		default:
			inconclusive++
		}
	}
	fmt.Fprintf(w, "Test results for %s\n\n", rep.AppID)
	fmt.Fprintf(w, "  %d passed, %d failed, %d inconclusive (verdict: %s)\n", passed, failed, inconclusive, rep.Verdict())
	seen := map[Level]bool{}
	for _, c := range rep.Checks {
		if !seen[c.Level] {
			seen[c.Level] = true
			fmt.Fprintf(w, "  [%s] means %s\n", c.Level, c.Level.Describe())
		}
	}
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "Checks:")
	for _, c := range rep.Checks {
		mark := "PASS"
		switch c.Status {
		case StatusFail:
			mark = "FAIL"
		case StatusInconclusive:
			mark = "INCONCLUSIVE"
		}
		fmt.Fprintf(w, "  [%s] [%s] %s\n", mark, c.Level, spec.SanitizeLine(c.Name))
		fmt.Fprintf(w, "         %s\n", spec.SanitizeText(c.Detail))
	}
	if len(rep.Gaps) > 0 {
		fmt.Fprintln(w, "")
		fmt.Fprintln(w, "Not covered by this run:")
		for _, g := range rep.Gaps {
			fmt.Fprintf(w, "  [%s] %s — %s\n", g.Level, g.Level.Describe(), g.Reason)
		}
	}
}
