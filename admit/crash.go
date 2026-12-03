// M14 crash-test proof (RU-A5): Class D crash globs must match
// _test.go files AND a trusted runner report must prove them green.
// Verification recomputes both closure digests plus command/config
// equality and requires verdict passed. Evidence grades (closure 4):
// local-dev reports satisfy dev iteration ONLY; the H1 approval gate
// consumes security-grade reports only. Workspace-presented reports
// never qualify, regardless of content.
package admit

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"
)

// Evidence grades. local-dev: same-account local run (dev iteration
// only). security-grade: a runner the threat model trusts (isolated
// UID/service or signature scheme once one exists — v0 has none, so
// local runs are always local-dev; the grade gate is implemented and
// fixture-tested for the trusted runner to come).
const (
	GradeLocalDev = "local-dev"
	GradeSecurity = "security-grade"
	verdictPassed = "passed"
	// checkPass is the per-check status vocabulary ("pass" — distinct
	// from the report verdict "passed").
	checkPass      = "pass"
	classD         = "D"
	testSuffix     = "_test.go"
	crashRunnerBin = "go"
)

// CrashCheck is one workflow's crash-test outcome inside the report.
type CrashCheck struct {
	Workflow string
	Class    string
	Status   string // "pass" required
}

// CrashEvidence is the report projection the gate verifies, adapted
// from testrun.Report by the CLI (admit stays dependency-free).
// FromWorkspace MUST reflect where the bytes came from: the only
// production reader (the Studio evidence dir) sets false.
type CrashEvidence struct {
	BuildDigest   string
	TestDigest    string
	Toolchain     string
	Goflags       string
	Tags          string
	Command       []string
	Grade         string
	Verdict       string
	Checks        []CrashCheck
	Files         []string
	FromWorkspace bool
}

// CanonicalCrashCommand derives the exact crash-test command for the
// manifest's Class D crash files: go test -count=1 over the sorted
// unique package dirs. The runner (testrun) and the verifier share
// it — a report whose command differs refuses (command-mismatch).
// It also returns the sorted crash files the run must cover.
func CanonicalCrashCommand(srcDir string, m Manifest) (argv []string, crashFiles []string, err error) {
	files, err := goFiles(srcDir)
	if err != nil {
		return nil, nil, err
	}
	seen := map[string]bool{}
	var matched []string
	for _, w := range m.Workflows {
		if w.Class != classD {
			continue
		}
		for _, g := range w.CrashTests {
			for _, rel := range files {
				if matchGlob(g, rel) && !seen[rel] {
					seen[rel] = true
					matched = append(matched, rel)
				}
			}
		}
	}
	if len(matched) == 0 {
		return nil, nil, fmt.Errorf("admit: no crash-test files matched")
	}
	sort.Strings(matched)
	dirs := map[string]bool{}
	for _, rel := range matched {
		dirs[filepath.Dir(rel)] = true
	}
	var sorted []string
	for d := range dirs {
		sorted = append(sorted, d)
	}
	sort.Strings(sorted)
	argv = append([]string{crashRunnerBin, "test", "-count=1"}, sorted...)
	return argv, matched, nil
}

// verifyCrashProof enforces M14 over the live closure. Grade is
// checked only when enforceGrade (approve-time H1 gate); every other
// axis applies at every verification (validate-time dev iteration
// included).
func verifyCrashProof(m Manifest, srcDir string, files []string, live *Closure, ev *CrashEvidence, enforceGrade bool) []Finding {
	var dWorkflows []WorkflowDecl
	for _, w := range m.Workflows {
		if w.Class == classD {
			dWorkflows = append(dWorkflows, w)
		}
	}
	if len(dWorkflows) == 0 {
		return nil
	}
	var out []Finding
	// Shape: crash globs must match _test.go files (a glob sweeping
	// non-test sources is a manifest bug). Unmatched globs are
	// checkCrashTests' finding, not repeated here.
	for _, w := range dWorkflows {
		for _, g := range w.CrashTests {
			for _, rel := range files {
				if matchGlob(g, rel) && !strings.HasSuffix(rel, testSuffix) {
					out = append(out, Finding{File: "miniapp.json", Rule: "crash-tests/non-test",
						Message: fmt.Sprintf("Class D workflow %q crash_tests match non-test file %s", w.ID, rel),
						Fix:     "restrict crash_tests globs to _test.go files"})
				}
			}
		}
	}
	if ev == nil {
		for _, w := range dWorkflows {
			out = append(out, Finding{File: "miniapp.json", Rule: "crash-evidence/missing",
				Message: fmt.Sprintf("Class D workflow %q has no crash-test evidence (run studio app test)", w.ID),
				Fix:     "run the crash tests with the Studio runner before validating"})
		}
		return out
	}
	if ev.FromWorkspace {
		return append(out, Finding{File: "miniapp.json", Rule: "crash-evidence/untrusted",
			Message: "workspace-presented crash report rejected: only Studio-runner evidence qualifies, regardless of content",
			Fix:     "run the crash tests with the Studio runner"})
	}
	if ev.Grade != GradeLocalDev && ev.Grade != GradeSecurity {
		out = append(out, Finding{File: "miniapp.json", Rule: "crash-evidence/forged",
			Message: fmt.Sprintf("crash report grade %q is not a known evidence grade", ev.Grade),
			Fix:     "re-run the crash tests with the Studio runner"})
	} else if enforceGrade && ev.Grade != GradeSecurity {
		out = append(out, Finding{File: "miniapp.json", Rule: "crash-evidence/grade",
			Message: "local-dev crash evidence satisfies dev iteration only; the H1 gate requires security-grade evidence",
			Fix:     "run the crash tests on a trusted runner (v0 has none — Class D approval awaits one)"})
	}
	stale := false
	if ev.BuildDigest != live.BuildDigest {
		stale = true
	}
	if ev.TestDigest != live.TestDigest {
		stale = true
	}
	if stale {
		out = append(out, Finding{File: "miniapp.json", Rule: "crash-evidence/stale",
			Message: "crash report digests do not match the live source snapshot (code moved since the run)",
			Fix:     "re-run the crash tests against the current snapshot"})
	}
	// Forgery: digests match but the claimed config contradicts the
	// digest-bound config (digests bind config, so honest reports
	// cannot diverge here).
	if !stale && (ev.Toolchain != live.Config.Toolchain || ev.Goflags != live.Config.GOFLAGS || ev.Tags != live.Config.Tags) {
		out = append(out, Finding{File: "miniapp.json", Rule: "crash-evidence/forged",
			Message: "crash report config contradicts the digest-bound build configuration",
			Fix:     "re-run the crash tests with the Studio runner"})
	}
	if ev.Verdict != verdictPassed {
		out = append(out, Finding{File: "miniapp.json", Rule: "crash-evidence/failed",
			Message: fmt.Sprintf("crash report verdict is %q, need %q", ev.Verdict, verdictPassed),
			Fix:     "fix the failing crash tests and re-run them"})
	}
	for _, w := range dWorkflows {
		covered := false
		for _, c := range ev.Checks {
			if c.Workflow == w.ID && c.Class == classD && c.Status == checkPass {
				covered = true
				break
			}
		}
		if !covered {
			out = append(out, Finding{File: "miniapp.json", Rule: "crash-evidence/incomplete",
				Message: fmt.Sprintf("Class D workflow %q has no passing crash check in the report", w.ID),
				Fix:     "run the crash tests for every Class D workflow"})
		}
	}
	wantArgv, wantFiles, err := CanonicalCrashCommand(srcDir, m)
	if err != nil {
		return out // unmatched globs already reported; nothing to compare
	}
	if !equalStrings(ev.Command, wantArgv) {
		out = append(out, Finding{File: "miniapp.json", Rule: "crash-evidence/command-mismatch",
			Message: fmt.Sprintf("crash report command %q does not match the canonical %q", ev.Command, wantArgv),
			Fix:     "run the crash tests exactly as the Studio runner derives them"})
	}
	if !stale && !equalStrings(sortedCopy(ev.Files), wantFiles) {
		out = append(out, Finding{File: "miniapp.json", Rule: "crash-evidence/forged",
			Message: "crash report file set contradicts the recomputed crash files",
			Fix:     "re-run the crash tests with the Studio runner"})
	}
	return out
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func sortedCopy(in []string) []string {
	out := append([]string(nil), in...)
	sort.Strings(out)
	return out
}
