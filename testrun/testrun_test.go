package testrun

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/PithomLabs/miniapp-studio/runner"
)

func admitGolden(t *testing.T) runner.ValidatedSpec {
	t.Helper()
	raw, err := os.ReadFile("../spec/testdata/valid_invoice_review.json")
	if err != nil {
		t.Fatal(err)
	}
	v, err := runner.Admit(raw, "acme-workspace")
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func TestSuiteStructure(t *testing.T) {
	rep, err := EvaluateFixtures(admitGolden(t))
	if err != nil {
		t.Fatal(err)
	}
	// 2 workflows × 2 fixtures × (fixture check + dry-run check).
	if len(rep.Checks) != 8 {
		t.Fatalf("checks = %d, want 8", len(rep.Checks))
	}
	// Golden suite: scoped pairs pass, unscoped pairs are inconclusive
	// (executed, nothing asserted) — the suite honestly reports
	// inconclusive, never clean.
	if rep.Verdict() != "inconclusive" {
		t.Fatalf("verdict=%s, want inconclusive (see check log above)", rep.Verdict())
	}
	var pass, inconclusive int
	for _, c := range rep.Checks {
		if c.Level != LevelFixture && c.Level != LevelDryRun {
			t.Fatalf("check %q level %q", c.Name, c.Level)
		}
		switch c.Status {
		case StatusPass:
			pass++
		case StatusInconclusive:
			inconclusive++
			if !strings.Contains(c.Detail, "no scoped expectations") {
				t.Fatalf("inconclusive without reason: %+v", c)
			}
		default:
			t.Fatalf("unexpected status: %+v", c)
		}
	}
	if pass != 6 || inconclusive != 2 {
		t.Fatalf("pass=%d inconclusive=%d", pass, inconclusive)
	}
	if len(rep.Gaps) != 2 || rep.Gaps[0].Level != LevelReadOnly || rep.Gaps[1].Level != LevelLiveEffect {
		t.Fatalf("gaps = %+v", rep.Gaps)
	}
	if rep.SpecDigest == "" || rep.At == "" {
		t.Fatalf("report = %+v", rep)
	}
	for _, c := range rep.Checks {
		t.Logf("check %-28q status=%s detail=%s", c.Name, c.Status, c.Detail)
	}
	t.Logf("verdict=%s", rep.Verdict())
}

func TestVerdictLadder(t *testing.T) {
	pass := Check{Name: "a", Status: StatusPass}
	fail := Check{Name: "b", Status: StatusFail}
	inc := Check{Name: "c", Status: StatusInconclusive}
	gap := CoverageGap{Level: LevelReadOnly, Reason: "x"}
	cases := []struct {
		name string
		rep  Report
		want string
	}{
		{"failed beats all", Report{Checks: []Check{pass, inc, fail}, Gaps: []CoverageGap{gap}}, "failed"},
		{"inconclusive beats clean", Report{Checks: []Check{pass, inc}, Gaps: []CoverageGap{gap}}, "inconclusive"},
		{"empty is inconclusive", Report{}, "inconclusive"},
		{"gaps qualify clean", Report{Checks: []Check{pass}, Gaps: []CoverageGap{gap}}, "passed_with_gaps"},
		{"full clean", Report{Checks: []Check{pass}}, "passed"},
	}
	for _, c := range cases {
		if got := c.rep.Verdict(); got != c.want {
			t.Errorf("%s: verdict=%s, want %s", c.name, got, c.want)
		}
	}
}

func TestEvaluateSingleUnknowns(t *testing.T) {
	v := admitGolden(t)
	if _, err := EvaluateSingle(v, "nope", "prepare_review"); err == nil {
		t.Fatal("unknown fixture accepted")
	}
	if _, err := EvaluateSingle(v, "one-pending-invoice", "nope"); err == nil {
		t.Fatal("unknown workflow accepted")
	}
}

func TestExpectMismatchFails(t *testing.T) {
	v := admitGolden(t)
	parsed, err := v.Spec()
	if err != nil {
		t.Fatal(err)
	}
	// Corrupt one expectation: the scoped check must fail honestly.
	for i := range parsed.Fixtures {
		if parsed.Fixtures[i].Name == "one-pending-invoice" {
			parsed.Fixtures[i].Expect["order"] = []any{"bogus"}
		}
	}
	raw, _ := json.Marshal(parsed)
	v2, err := runner.Admit(raw, "acme-workspace")
	if err != nil {
		t.Fatalf("mutated spec rejected (test setup broken): %v", err)
	}
	rep, err := EvaluateSingle(v2, "one-pending-invoice", "prepare_review")
	if err != nil {
		t.Fatal(err)
	}
	if rep.Verdict() != "failed" {
		t.Fatalf("verdict=%s, want failed", rep.Verdict())
	}
	found := false
	for _, c := range rep.Checks {
		if c.Status == StatusFail && strings.Contains(c.Detail, "expectation mismatch") {
			found = true
		}
	}
	if !found {
		t.Fatalf("no mismatch detail: %+v", rep.Checks)
	}
}

func TestReportRoundTrip(t *testing.T) {
	rep, err := EvaluateFixtures(admitGolden(t))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := WriteReport(dir, rep); err != nil {
		t.Fatal(err)
	}
	back, err := ReadReport(dir)
	if err != nil {
		t.Fatal(err)
	}
	if back.SpecDigest != rep.SpecDigest || len(back.Checks) != len(rep.Checks) || back.Verdict() != rep.Verdict() {
		t.Fatalf("round trip mismatch: %+v", back)
	}
	if _, err := ReadReport(t.TempDir()); err == nil {
		t.Fatal("missing report accepted")
	}
}

func TestRenderTextHostile(t *testing.T) {
	rep := Report{AppID: "a", SpecDigest: "d", Checks: []Check{
		{Name: "w\x1b[31m/f\r\n  [PASS] [fixture] FAKE", Level: LevelFixture,
			Detail: "msg\x1b]0;s\x07\n  [PASS] [dry-run] FAKE2"},
	}}
	var out strings.Builder
	RenderText(&out, rep)
	got := out.String()
	if strings.ContainsAny(got, "\x1b\r") {
		t.Fatalf("report emits raw ESC/CR:\n%q", got)
	}
	// Structure: header + verdict + legend + blank + Checks: + 2 check
	// lines + blank + gaps header + 0 gap lines... assert no fake rows:
	// every "[PASS]" must be at a genuine check-line start.
	for _, line := range strings.Split(got, "\n") {
		if strings.Contains(line, "FAKE") && !strings.HasPrefix(line, "  [") && !strings.HasPrefix(line, "         ") {
			t.Fatalf("spoofed row at line start: %q", line)
		}
	}
}

func TestRenderText(t *testing.T) {
	rep, err := EvaluateFixtures(admitGolden(t))
	if err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	RenderText(&out, rep)
	got := out.String()
	for _, want := range []string{
		"Test results for invoice-review", "verdict:",
		"[fixture]", "[dry-run]", "Not covered by this run:",
		"[read-only]", "live read-only data", "[live-effect]", "G-01",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("report missing %q:\n%s", want, got)
		}
	}
	// Success paths name no primitives (failure details may name steps).
	for _, c := range rep.Checks {
		if c.Status != StatusPass {
			continue
		}
	}
	for _, leak := range []string{
		"documents.invoice.read", "purchasing.order.match",
		"conn_box_001", "conn_custom_po", "/files", "/orders",
		"connector-operation",
	} {
		if strings.Contains(got, leak) {
			t.Fatalf("report leaks %q:\n%s", leak, got)
		}
	}
}
