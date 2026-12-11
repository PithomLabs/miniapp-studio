package admit

// Substrate-matrix tests (TB6 Slice 1). RED-first: matrix membership, presence,
// ADR-record verification, and pending diagnostics must fail until substrate.go
// implements them.

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/PithomLabs/miniapp/contract"
)

func TestSubstrate_MatrixPass(t *testing.T) {
	m := Manifest{ID: "t", Owner: "t", Workflows: []WorkflowDecl{
		{ID: "a", Class: "A", Substrate: "go", Database: "neon", Files: []string{"*.go"}},
	}}
	if findings := checkSubstrate(m, t.TempDir()); len(findings) != 0 {
		t.Errorf("A+go+neon must pass: %v", findings)
	}
}

func TestSubstrate_MissingFailsClosed(t *testing.T) {
	m := Manifest{ID: "t", Owner: "t", Workflows: []WorkflowDecl{
		{ID: "w", Class: "B", Files: []string{"*.go"}},
	}}
	joined := findingsString(checkSubstrate(m, t.TempDir()))
	for _, want := range []string{"substrate/missing", "substrate/database"} {
		found := false
		for _, f := range checkSubstrate(m, t.TempDir()) {
			if f.Rule == want {
				found = true
			}
		}
		if !found {
			t.Errorf("missing rule %q; got: %s", want, joined)
		}
	}
}

func TestSubstrate_WrongPairFails(t *testing.T) {
	m := Manifest{ID: "t", Owner: "t", Workflows: []WorkflowDecl{
		{ID: "w", Class: "A", Substrate: "dbos", Database: "neon", Files: []string{"*.go"}},
	}}
	found := false
	for _, f := range checkSubstrate(m, t.TempDir()) {
		if f.Rule == "substrate/mismatch" {
			found = true
		}
	}
	if !found {
		t.Error("A+dbos must fail substrate/mismatch and did not")
	}
}

func TestSubstrate_UnknownStringFails(t *testing.T) {
	m := Manifest{ID: "t", Owner: "t", Workflows: []WorkflowDecl{
		{ID: "w", Class: "C", Substrate: "kafka-streams", Database: "neon", Files: []string{"*.go"}},
	}}
	found := false
	for _, f := range checkSubstrate(m, t.TempDir()) {
		if f.Rule == "substrate/unknown" {
			found = true
		}
	}
	if !found {
		t.Error("unknown substrate must fail substrate/unknown and did not")
	}
}

func TestSubstrate_RiverManifestPasses(t *testing.T) {
	// RT4 flip: B/C+river no longer pending (adapter implemented).
	m := Manifest{ID: "t", Owner: "t", Workflows: []WorkflowDecl{
		{ID: "b", Class: "B", Substrate: "river", Database: "neon", Files: []string{"*.go"}},
		{ID: "c", Class: "C", Substrate: "river", Database: "neon", Files: []string{"*.go"}},
	}}
	if findings := checkSubstrate(m, t.TempDir()); len(findings) != 0 {
		t.Errorf("B/C+river must pass the manifest leg: %v", findings)
	}
}

func TestSubstrate_PgnativeManifestPasses(t *testing.T) {
	// RTD4 flip: D+pgnative no longer pending (runtime implemented).
	d := Manifest{ID: "t", Owner: "t", Workflows: []WorkflowDecl{
		{ID: "d", Class: "D", Substrate: "pgnative", Database: "neon", Files: []string{"*.go"}},
	}}
	if findings := checkSubstrate(d, t.TempDir()); len(findings) != 0 {
		t.Errorf("D+pgnative must pass the manifest leg: %v", findings)
	}
}

const realisticADRRecord = `A. Business requirement: waits up to 31 days for human signals.
B. Execution characteristics: single Recv plus one transaction step; deterministic.
C. Failure analysis: crash replays to Recv; duplicates attach via stable RunID.
D. Existing alternatives: plain PG tx cannot wait days; a job loop would reimplement Recv.
E. DBOS benefits used: Recv-with-timeout, workflow identity, transactional step.
F. Accidental complexity: dbos dependency plus system schema; pilot-scoped.
G. Decision: PILOT with measurable wait/resume/recovery criteria.
`

func TestSubstrate_DBOSRequiresADRRecord(t *testing.T) {
	dir := t.TempDir()
	// Markers follow the §9A–G record template (I5), not gate labels: the
	// TB2 §7 backfill shape must pass verbatim in structure.
	if err := os.WriteFile(filepath.Join(dir, "adr-eval.md"), []byte(realisticADRRecord), 0o644); err != nil {
		t.Fatal(err)
	}
	withREC := Manifest{ID: "t", Owner: "t", Workflows: []WorkflowDecl{
		{ID: "d", Class: "D", Substrate: "dbos", Database: "neon", ADRRef: "adr-eval.md", Files: []string{"*.go"}},
	}}
	if findings := checkSubstrate(withREC, dir); len(findings) != 0 {
		t.Errorf("complete ADR record must pass: %v", findings)
	}
	noRef := Manifest{ID: "t", Owner: "t", Workflows: []WorkflowDecl{
		{ID: "d", Class: "D", Substrate: "dbos", Database: "neon", Files: []string{"*.go"}},
	}}
	found := false
	for _, f := range checkSubstrate(noRef, dir) {
		if f.Rule == "substrate/adr-missing" {
			found = true
		}
	}
	if !found {
		t.Error("DBOS without ADRRef must fail substrate/adr-missing and did not")
	}
	thin := Manifest{ID: "t", Owner: "t", Workflows: []WorkflowDecl{
		{ID: "d", Class: "D", Substrate: "dbos", Database: "neon", ADRRef: "thin.md", Files: []string{"*.go"}},
	}}
	if err := os.WriteFile(filepath.Join(dir, "thin.md"), []byte("looks fine\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	found = false
	for _, f := range checkSubstrate(thin, dir) {
		if f.Rule == "substrate/adr-incomplete" {
			found = true
		}
	}
	if !found {
		t.Error("thin ADR record must fail substrate/adr-incomplete and did not")
	}
	escape := Manifest{ID: "t", Owner: "t", Workflows: []WorkflowDecl{
		{ID: "d", Class: "D", Substrate: "dbos", Database: "neon", ADRRef: "../escape.md", Files: []string{"*.go"}},
	}}
	found = false
	for _, f := range checkSubstrate(escape, dir) {
		if f.Rule == "substrate/adr-unreadable" {
			found = true
		}
	}
	if !found {
		t.Error("escaping ADRRef must fail substrate/adr-unreadable and did not")
	}
	// Planted-file proof (I2): even when the anchored path resolves to a
	// marker-complete record, a ".." ref must be rejected, not neutralized.
	// (Content matches the current marker set so rejection can only come
	// from the path rule; I5 changes markers, not path handling.)
	planted := "Gate 1\nGate 2\nGate 3\nGate 4\nDecision\nApprover\n"
	if err := os.WriteFile(filepath.Join(dir, "escape.md"), []byte(planted), 0o644); err != nil {
		t.Fatal(err)
	}
	found = false
	for _, f := range checkSubstrate(escape, dir) {
		if f.Rule == "substrate/adr-unreadable" {
			found = true
		}
	}
	if !found {
		t.Error("planted escape target must still fail substrate/adr-unreadable")
	}
	abs := Manifest{ID: "t", Owner: "t", Workflows: []WorkflowDecl{
		{ID: "d", Class: "D", Substrate: "dbos", Database: "neon", ADRRef: "/etc/x.md", Files: []string{"*.go"}},
	}}
	found = false
	for _, f := range checkSubstrate(abs, dir) {
		if f.Rule == "substrate/adr-unreadable" {
			found = true
		}
	}
	if !found {
		t.Error("absolute ADRRef must fail substrate/adr-unreadable and did not")
	}
}

func TestSubstrate_ADRRefSymlinkAndSize(t *testing.T) {
	// F-minor-4: Lstat sees only the final component, but ReadFile
	// follows intermediate symlinks — an escaping middle must fail
	// even when the content is marker-complete. Oversized records
	// must fail before unbounded allocation.
	dir := t.TempDir()
	outside := t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "secret.md"), []byte(realisticADRRecord), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(dir, "link")); err != nil {
		t.Fatal(err)
	}
	mk := func(ref string) Manifest {
		return Manifest{ID: "t", Owner: "t", Workflows: []WorkflowDecl{
			{ID: "d", Class: "D", Substrate: "dbos", Database: "neon", ADRRef: ref, Files: []string{"*.go"}},
		}}
	}
	ruleOf := func(m Manifest) string {
		for _, f := range checkSubstrate(m, dir) {
			if strings.HasPrefix(f.Rule, "substrate/adr-") {
				return f.Rule
			}
		}
		return ""
	}
	if got := ruleOf(mk("link/secret.md")); got != "substrate/adr-unreadable" {
		t.Errorf("escaping intermediate symlink must fail unreadable, got %q", got)
	}
	// Final-component symlink stays rejected (existing behavior, pinned).
	if err := os.WriteFile(filepath.Join(dir, "real.md"), []byte(realisticADRRecord), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(dir, "real.md"), filepath.Join(dir, "final.md")); err != nil {
		t.Fatal(err)
	}
	if got := ruleOf(mk("final.md")); got != "substrate/adr-unreadable" {
		t.Errorf("final symlink must fail unreadable, got %q", got)
	}
	// Oversized but otherwise valid record must fail before allocation.
	big := strings.Repeat(realisticADRRecord, 3000) // ~1.4MB > 1MiB cap
	if err := os.WriteFile(filepath.Join(dir, "big.md"), []byte(big), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := ruleOf(mk("big.md")); got != "substrate/adr-unreadable" {
		t.Errorf("oversized record must fail unreadable, got %q", got)
	}
	// Control: plain valid record still passes.
	if got := ruleOf(mk("real.md")); got != "" {
		t.Errorf("valid record must pass, got %q", got)
	}
}

func TestSubstrate_FrameworkStudioAgreeOnRiver(t *testing.T) {
	// RT4 convergence proof (behavioral, both sides real): the framework
	// matrix ACCEPTS B+river and Studio admission agrees (adapter landed;
	// the TB11 divergence is resolved). Either side changing breaks loudly.
	sum := sha256.Sum256([]byte("tb11"))
	schema := json.RawMessage(`{"type":"object"}`)
	fm := contract.MiniappManifest{
		ID: "tb11.divergence", Version: "1.0.0", Description: "precedence probe",
		Tools: []contract.ToolManifest{{
			Name: "job.run", Description: "d", Class: contract.ClassB,
			Substrate:    contract.SubstrateRiver,
			InputSchema:  schema,
			OutputSchema: schema,
		}},
		Deployment: contract.DeploymentSection{Tools: map[string]contract.ToolDeployment{
			"job.run": {
				Placement: contract.PlacementMachine,
				Profile: contract.ProfileRef{
					Name:   "default",
					Digest: contract.Digest("sha256:" + hex.EncodeToString(sum[:])),
				},
			},
		}},
	}
	if err := fm.Validate(); err != nil {
		t.Fatalf("framework must accept B+river: %v", err)
	}
	sm := Manifest{ID: "t", Owner: "t", Workflows: []WorkflowDecl{
		{ID: "job.run", Class: "B", Substrate: "river", Database: "neon", Files: []string{"*.go"}},
	}}
	if findings := checkSubstrate(sm, t.TempDir()); len(findings) != 0 {
		t.Fatalf("Studio must accept B+river at the manifest leg: %v", findings)
	}
}

func TestSubstrate_StudioAcceptsPgnativeFrameworkDiverged(t *testing.T) {
	// RTD4 divergence pin (mirrors the RT4 agreement proof, inverted):
	// Studio policy (precedence-approved, D3) accepts D+pgnative, but the
	// framework matrix has no pgnative substrate (contract/manifest.go:
	// ClassD requires dbos). This test breaks loudly the moment upstream
	// adds pgnative — convert it to an agreement proof then, and wire
	// the owner follow-up to miniapp#1.
	sum := sha256.Sum256([]byte("rtd4"))
	schema := json.RawMessage(`{"type":"object"}`)
	fm := contract.MiniappManifest{
		ID: "rtd4.divergence", Version: "1.0.0", Description: "precedence probe",
		Tools: []contract.ToolManifest{{
			Name: "bill.remind", Description: "d", Class: contract.ClassD,
			Substrate:    contract.Substrate("pgnative"),
			InputSchema:  schema,
			OutputSchema: schema,
		}},
		Deployment: contract.DeploymentSection{Tools: map[string]contract.ToolDeployment{
			"bill.remind": {
				Placement: contract.PlacementMachine,
				Profile: contract.ProfileRef{
					Name:   "default",
					Digest: contract.Digest("sha256:" + hex.EncodeToString(sum[:])),
				},
			},
		}},
	}
	if err := fm.Validate(); err == nil {
		t.Fatal("framework accepts D+pgnative now: convert this pin to an agreement proof (and file the owner follow-up)")
	}
	sm := Manifest{ID: "t", Owner: "t", Workflows: []WorkflowDecl{
		{ID: "bill.remind", Class: "D", Substrate: "pgnative", Database: "neon", Files: []string{"*.go"}},
	}}
	if findings := checkSubstrate(sm, t.TempDir()); len(findings) != 0 {
		t.Fatalf("Studio must accept D+pgnative at the manifest leg: %v", findings)
	}
}

func TestSubstrate_SkipsInvalidClass(t *testing.T) {
	m := Manifest{ID: "t", Owner: "t", Workflows: []WorkflowDecl{
		{ID: "w", Class: "Z", Substrate: "go", Database: "neon", Files: []string{"*.go"}},
	}}
	// manifest/class owns invalid classes; substrate stays silent.
	if findings := checkSubstrate(m, t.TempDir()); len(findings) != 0 {
		t.Errorf("invalid class must be skipped by substrate check: %v", findings)
	}
}

func findingsString(findings []Finding) string {
	var b strings.Builder
	for _, f := range findings {
		b.WriteString(f.Rule)
		b.WriteString(" ")
	}
	return b.String()
}

// TestSubstrate_ManagedPostgresNamed pins the G2-06 named
// prohibition: managed-Postgres database declarations are
// refused by name (not just as generic non-neon values).
func TestSubstrate_ManagedPostgresNamed(t *testing.T) {
	for _, db := range []string{"mpg", "fly-managed-postgres", "managed-postgres", "fly-postgres"} {
		m := Manifest{ID: "t", Owner: "t", Workflows: []WorkflowDecl{
			{ID: "w", Class: "B", Substrate: "river", Database: db, Files: []string{"*.go"}},
		}}
		found := false
		for _, f := range checkSubstrate(m, t.TempDir()) {
			if f.Rule == "substrate/database" && strings.Contains(f.Message, "prohibited by name") {
				found = true
			}
		}
		if !found {
			t.Errorf("database %q must fail substrate/database naming the prohibition", db)
		}
	}
}
