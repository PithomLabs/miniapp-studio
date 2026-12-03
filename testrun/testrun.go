// Package testrun wires the fixture-backed dry-run engine into the CLI
// lifecycle with explicit evidence labels (S6). Every check carries
// its evidence level — fixture, read-only, dry-run, live-effect —
// and renderers always print it: fixture output can never be mistaken
// for live execution because the label travels with the result from
// construction to display.
//
// v1 scope: the CLI executes fixture and dry-run checks through
// runner.DryRun (no network reachable by construction). Read-only
// live checks belong to the server's Execute path and report
// unavailable here, honestly. Live-effect checks are blocked by G-01
// and report blocked, never simulated.
package testrun

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"time"

	"github.com/PithomLabs/miniapp-studio/runner"
	"github.com/PithomLabs/miniapp-studio/spec"
)

// Evidence levels. Closed set; renderers print Describe() verbatim.
type Level string

const (
	LevelFixture    Level = "fixture"
	LevelReadOnly   Level = "read-only"
	LevelDryRun     Level = "dry-run"
	LevelLiveEffect Level = "live-effect"
	LevelCrash      Level = "crash-test"
)

// Describe explains what a level proves in plain language.
func (l Level) Describe() string {
	switch l {
	case LevelFixture:
		return "sample data — proves the logic, not live behavior"
	case LevelReadOnly:
		return "live read-only data"
	case LevelDryRun:
		return "proposed actions, nothing sent"
	case LevelLiveEffect:
		return "real external effects"
	case LevelCrash:
		return "local crash/kill test run (dev iteration unless security-grade)"
	default:
		return "unknown evidence"
	}
}

// CheckStatus is the three-state check outcome (P2-5): pass means
// asserted and green; fail means asserted and red; inconclusive
// means nothing was asserted (no scoped expectations) or the run
// could not complete — never a clean bill of health.
type CheckStatus string

const (
	StatusPass         CheckStatus = "pass"
	StatusFail         CheckStatus = "fail"
	StatusInconclusive CheckStatus = "inconclusive"
)

// Check is one labeled test outcome.
type Check struct {
	Name     string      `json:"name"`
	Level    Level       `json:"level"`
	Status   CheckStatus `json:"status"`
	Detail   string      `json:"detail"`
	Workflow string      `json:"workflow,omitempty"`
	Fixture  string      `json:"fixture,omitempty"`
	Class    string      `json:"class,omitempty"`
}

// CoverageGap names an evidence level the report does not contain,
// with the honest reason.
type CoverageGap struct {
	Level  Level  `json:"level"`
	Reason string `json:"reason"`
}

// Report is the full suite outcome. Verdict derives from checks:
// any failure fails; otherwise any inconclusive (or zero checks)
// reports inconclusive; all-green with gaps reports
// passed_with_gaps. Gaps records unexercised evidence levels.
//
// Crash-test reports (M14) additionally carry the closure digests,
// toolchain + effective config, exact test command, covered files,
// and evidence grade (all additive — fixture reports omit them).
type Report struct {
	AppID      string        `json:"appId"`
	SpecDigest string        `json:"specDigest"`
	At         string        `json:"at"`
	Checks     []Check       `json:"checks"`
	Gaps       []CoverageGap `json:"gaps"`
	// M14 crash provenance (crash reports only).
	BuildDigest string   `json:"buildDigest,omitempty"`
	TestDigest  string   `json:"testDigest,omitempty"`
	Toolchain   string   `json:"toolchain,omitempty"`
	Goflags     string   `json:"goflags,omitempty"`
	Tags        string   `json:"tags,omitempty"`
	TestCommand []string `json:"testCommand,omitempty"`
	Grade       string   `json:"grade,omitempty"`
	CrashFiles  []string `json:"crashFiles,omitempty"`
}

// Verdict renders the machine test state: failed, inconclusive,
// passed_with_gaps, or passed. Incomplete suites never report clean.
func (r Report) Verdict() string {
	if len(r.Checks) == 0 {
		return "inconclusive"
	}
	sawInconclusive := false
	for _, c := range r.Checks {
		switch c.Status {
		case StatusFail:
			return "failed"
		case StatusInconclusive:
			sawInconclusive = true
		}
	}
	if sawInconclusive {
		return "inconclusive"
	}
	if len(r.Gaps) > 0 {
		return "passed_with_gaps"
	}
	return "passed"
}

// EvaluateFixtures runs every workflow against every declared fixture.
// Compared outputs pass or fail on match; unscoped pairs and
// branch-ended runs report inconclusive (executed, nothing asserted).
func EvaluateFixtures(vspec runner.ValidatedSpec) (Report, error) {
	parsed, err := vspec.Spec()
	if err != nil {
		return Report{}, err
	}
	rep := Report{AppID: parsed.App.ID, SpecDigest: vspec.Hash(),
		At: time.Now().UTC().Format(time.RFC3339)}
	for _, w := range parsed.Workflows {
		for _, f := range parsed.Fixtures {
			rep.Checks = append(rep.Checks, evalOne(vspec, w.ID, f))
			act, err := ProposeActions(vspec, f.Name, w.ID)
			if err != nil {
				rep.Checks = append(rep.Checks, Check{Name: "dry-run " + w.ID,
					Level: LevelDryRun, Status: StatusFail, Detail: "run failed: " + err.Error(),
					Workflow: w.ID, Fixture: f.Name})
				continue
			}
			rep.Checks = append(rep.Checks, act)
		}
	}
	if len(rep.Checks) == 0 {
		rep.Checks = append(rep.Checks, Check{
			Name: "suite", Level: LevelFixture, Status: StatusInconclusive,
			Detail: "no workflows or no fixtures declared; nothing to prove",
		})
	}
	return withGaps(rep), nil
}

// EvaluateSingle runs one workflow against one fixture: the fixture
// check plus its dry-run action listing.
func EvaluateSingle(vspec runner.ValidatedSpec, fixture, workflow string) (Report, error) {
	parsed, err := vspec.Spec()
	if err != nil {
		return Report{}, err
	}
	var expect map[string]any
	foundW, foundF := false, false
	for _, w := range parsed.Workflows {
		if w.ID == workflow {
			foundW = true
		}
	}
	for _, f := range parsed.Fixtures {
		if f.Name == fixture {
			foundF = true
			expect = f.Expect
		}
	}
	if !foundW {
		return Report{}, fmt.Errorf("testrun: unknown workflow %q", workflow)
	}
	if !foundF {
		return Report{}, fmt.Errorf("testrun: unknown fixture %q", fixture)
	}
	rep := Report{AppID: parsed.App.ID, SpecDigest: vspec.Hash(),
		At: time.Now().UTC().Format(time.RFC3339)}
	rep.Checks = append(rep.Checks, evalOne(vspec, workflow, spec.Fixture{Name: fixture, Expect: expect}))
	act, err := ProposeActions(vspec, fixture, workflow)
	if err != nil {
		return Report{}, err
	}
	rep.Checks = append(rep.Checks, act)
	return withGaps(rep), nil
}

// ProposeActions runs one workflow against one fixture and lists the
// messages and notifications it would emit, labeled dry-run. Nothing
// is sent: the dry-run engine has no network path by construction.
func ProposeActions(vspec runner.ValidatedSpec, fixture, workflow string) (Check, error) {
	res, err := runner.DryRun(vspec, fixture, workflow)
	if err != nil {
		return Check{}, err
	}
	acts := append(append([]string{}, res.Messages...), res.Notifications...)
	detail := "no proposed actions"
	if len(acts) > 0 {
		detail = "would emit: " + joinQuoted(acts)
	}
	if !res.Completed {
		return Check{Name: "dry-run " + workflow, Level: LevelDryRun, Status: StatusInconclusive,
			Detail:   detail + " (ended early at a branch guard; actions incomplete)",
			Workflow: workflow, Fixture: fixture}, nil
	}
	return Check{Name: "dry-run " + workflow, Level: LevelDryRun, Status: StatusPass,
		Detail: detail, Workflow: workflow, Fixture: fixture}, nil
}

func evalOne(vspec runner.ValidatedSpec, workflow string, f spec.Fixture) Check {
	name := workflow + " / " + f.Name
	res, err := runner.DryRun(vspec, f.Name, workflow)
	if err != nil {
		return Check{Name: name, Level: LevelFixture, Status: StatusFail,
			Detail: "run failed: " + err.Error(), Workflow: workflow, Fixture: f.Name}
	}
	if !res.Completed {
		return Check{Name: name, Level: LevelFixture, Status: StatusInconclusive,
			Detail:   "ended early at a branch guard; expectations unchecked",
			Workflow: workflow, Fixture: f.Name}
	}
	if !scoped(f, workflow) {
		return Check{Name: name, Level: LevelFixture, Status: StatusInconclusive,
			Detail:   fmt.Sprintf("completed, %d outputs, but no scoped expectations assert them", len(res.Outputs)),
			Workflow: workflow, Fixture: f.Name}
	}
	if diff := diffExpect(res.Outputs, f.Expect); diff != "" {
		return Check{Name: name, Level: LevelFixture, Status: StatusFail,
			Detail: "expectation mismatch: " + diff, Workflow: workflow, Fixture: f.Name}
	}
	return Check{Name: name, Level: LevelFixture, Status: StatusPass,
		Detail:   fmt.Sprintf("%d outputs match %d expectations", len(res.Outputs), len(f.Expect)),
		Workflow: workflow, Fixture: f.Name}
}

// scoped reports whether the fixture's expectations apply to the
// workflow: an empty scope list with expectations is legacy
// apply-everywhere; a listed scope restricts comparison.
func scoped(f spec.Fixture, workflow string) bool {
	if len(f.Expect) == 0 {
		return false
	}
	if len(f.Workflows) == 0 {
		return true
	}
	for _, w := range f.Workflows {
		if w == workflow {
			return true
		}
	}
	return false
}

// diffExpect compares produced outputs to declared expectations after
// JSON normalization (both sides decode identically, so int/float
// representation cannot cause false mismatches). Empty diff means match.
func diffExpect(got map[string]any, want map[string]any) string {
	norm := func(v any) any {
		raw, err := json.Marshal(v)
		if err != nil {
			return v
		}
		var out any
		if err := json.Unmarshal(raw, &out); err != nil {
			return v
		}
		return out
	}
	var keys []string
	for k := range want {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		gv, ok := got[k]
		if !ok {
			return fmt.Sprintf("missing output %q", k)
		}
		if !reflect.DeepEqual(norm(gv), norm(want[k])) {
			return fmt.Sprintf("output %q differs", k)
		}
	}
	return ""
}

func withGaps(rep Report) Report {
	rep.Gaps = []CoverageGap{
		{Level: LevelReadOnly, Reason: "no live connector in CLI scope (server executes live reads)"},
		{Level: LevelLiveEffect, Reason: "blocked: external writes disabled (G-01)"},
	}
	return rep
}

func joinQuoted(ss []string) string {
	q := make([]string, len(ss))
	for i, s := range ss {
		q[i] = fmt.Sprintf("%q", s)
	}
	return joinComma(q)
}

func joinComma(ss []string) string {
	out := ""
	for i, s := range ss {
		if i > 0 {
			out += "; "
		}
		out += s
	}
	return out
}

// WriteReport persists the report under <workspace>/.studio/,
// mode 0600. Review reads it back and checks digest freshness.
func WriteReport(workspace string, rep Report) error {
	dir := filepath.Join(workspace, ".studio")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("testrun: state dir: %w", err)
	}
	raw, err := json.MarshalIndent(rep, "", "  ")
	if err != nil {
		return fmt.Errorf("testrun: encode: %w", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "test-report.json"), append(raw, '\n'), 0o600); err != nil {
		return fmt.Errorf("testrun: write: %w", err)
	}
	return nil
}

// ReadReport loads a persisted report. Callers must compare SpecDigest
// against the live spec: a digest mismatch means stale evidence.
func ReadReport(workspace string) (*Report, error) {
	raw, err := os.ReadFile(filepath.Join(workspace, ".studio", "test-report.json"))
	if err != nil {
		return nil, err
	}
	var rep Report
	if err := json.Unmarshal(raw, &rep); err != nil {
		return nil, fmt.Errorf("testrun: decode: %w", err)
	}
	return &rep, nil
}
