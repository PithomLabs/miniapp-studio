package admit

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/PithomLabs/miniapp-studio/spec"
)

// TestSummarizePinsRows proves the review model: per-workflow rows,
// crash-test counts, module listing, and derived approvals.
func TestSummarizePinsRows(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("testdata", "fail-determinism", "miniapp.json"))
	if err != nil {
		t.Fatal(err)
	}
	s, err := Summarize(raw, nil, filepath.Join("testdata", "fail-determinism"))
	if err != nil {
		t.Fatalf("summarize: %v", err)
	}
	if s.ID != "fail-determinism" || len(s.Workflows) != 1 {
		t.Fatalf("summary = %+v", s)
	}
	w := s.Workflows[0]
	if w.Class != "D" || w.Files != 2 || w.CrashTests != 1 {
		t.Fatalf("workflow = %+v", w)
	}
	if len(s.Approvals) != 1 || !strings.Contains(s.Approvals[0], "durable workflow flow") {
		t.Fatalf("approvals = %v", s.Approvals)
	}
	// The D+pgnative marker imports are real (stub-resolved) module
	// edges (WU-RIVER-MOVE: durable marker now resolves via t1).
	if len(s.Modules) != 2 || s.Modules[0] != "github.com/PithomLabs/miniapp-studio" || s.Modules[1] != "github.com/PithomLabs/miniapp-studio/t1" {
		t.Fatalf("modules = %v", s.Modules)
	}
	var buf bytes.Buffer
	RenderSummary(&buf, s)
	for _, want := range []string{"Go Miniapp: fail-determinism", "Class D", "2 files", "1 crash-test files",
		"Dependencies: github.com/PithomLabs/miniapp-studio", "owner approval before activation"} {
		if !strings.Contains(buf.String(), want) {
			t.Fatalf("rendered card missing %q:\n%s", want, buf.String())
		}
	}
}

// TestSummarizeSpecApprovals proves spec ops merge into the approval
// checklist by their effective axes.
func TestSummarizeSpecApprovals(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("testdata", "pass-basic", "miniapp.json"))
	if err != nil {
		t.Fatal(err)
	}
	doc := &spec.MiniappSpec{}
	doc.Capabilities.Operations = []spec.CapabilityOp{
		{ID: "pay.charge", EffectRisk: spec.RiskIrreversible, TrustMode: spec.TrustConfirm},
		{ID: "crm.read", EffectRisk: spec.RiskRead, TrustMode: spec.TrustConfirm},
		{ID: "metrics.ping", EffectRisk: spec.RiskRead, TrustMode: spec.TrustAutonomous},
	}
	s, err := Summarize(raw, doc, filepath.Join("testdata", "pass-basic"))
	if err != nil {
		t.Fatal(err)
	}
	joined := strings.Join(s.Approvals, "\n")
	if !strings.Contains(joined, "irreversible effect pay.charge") {
		t.Fatalf("approvals = %v", s.Approvals)
	}
	if !strings.Contains(joined, "confirm: crm.read") {
		t.Fatalf("approvals = %v", s.Approvals)
	}
	if strings.Contains(joined, "metrics.ping") {
		t.Fatalf("autonomous read listed: %v", s.Approvals)
	}
}

// TestSummarizeDegradesLoudly proves a missing toolchain yields an
// explicit marker, never a silent empty list.
func TestSummarizeDegradesLoudly(t *testing.T) {
	dir := t.TempDir() // no go.mod: go list fails here
	raw := []byte(`{"id":"x","owner":"t","workflows":[]}`)
	s, err := Summarize(raw, nil, dir)
	if err != nil {
		t.Fatalf("summarize: %v", err)
	}
	if len(s.Modules) != 1 || !strings.HasPrefix(s.Modules[0], "unverified") {
		t.Fatalf("modules = %v", s.Modules)
	}
	if len(s.Approvals) != 1 || !strings.Contains(s.Approvals[0], "none derivable") {
		t.Fatalf("approvals = %v", s.Approvals)
	}
}
