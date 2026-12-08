package admit

// Engine-marker code-leg tests (TB6 Slice 2). RED-first: engine detection,
// dual-substrate, and D handling must fail until checkRunnerUsage extends.
// Call checkRunnerUsage directly (unit level, temp sources, no spec needed).

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeSrc(t *testing.T, body string) (string, []string) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir, []string{"main.go"}
}

const dbosSrc = "package main\n\nimport _ \"github.com/dbos-inc/dbos-transact-golang/dbos\"\n\nfunc F() {}\n"
const riverSrc = "package main\n\nimport _ \"github.com/riverqueue/river\"\n\nfunc F() {}\n"
const dualSrc = "package main\n\nimport (\n\t_ \"github.com/dbos-inc/dbos-transact-golang/dbos\"\n\t_ \"github.com/riverqueue/river\"\n)\n\nfunc F() {}\n"
const durableSrc = "package main\n\nimport _ \"github.com/PithomLabs/miniapp-studio/t1/durable\"\n\nfunc F() {}\n"
const plainSrc = "package main\n\nfunc F() {}\n"
const dbosDurableSrc = "package main\n\nimport (\n\t_ \"github.com/dbos-inc/dbos-transact-golang/dbos\"\n\t_ \"github.com/PithomLabs/miniapp-studio/t1/durable\"\n)\n\nfunc F() {}\n"

func declForTest(id, class, substrate string) Manifest {
	return Manifest{ID: "t", Owner: "t", Workflows: []WorkflowDecl{
		{ID: id, Class: class, Substrate: substrate, Database: "neon", Files: []string{"*.go"}},
	}}
}

func hasRule(fs []Finding, rule string) bool {
	for _, f := range fs {
		if f.Rule == rule {
			return true
		}
	}
	return false
}

func TestRunnerUsage_EngineInA_Fails(t *testing.T) {
	dir, files := writeSrc(t, dbosSrc)
	fs := checkRunnerUsage(declForTest("w", "A", "go"), dir, files)
	if !hasRule(fs, "class/runtime-mismatch") {
		t.Errorf("A+dbos-imports must fail mismatch; got %v", fs)
	}
}

func TestRunnerUsage_DBOSVsManifestRiver_Fails(t *testing.T) {
	// Code satisfies the batch rule (RunBatch present) so ONLY the engine
	// contradiction can fail this test — guards against vacuous passes.
	src := "package main\n\nimport (\n\t_ \"github.com/dbos-inc/dbos-transact-golang/dbos\"\n\t\"github.com/PithomLabs/miniapp-studio/kernel/minirun\"\n)\n\nfunc F(b *minirun.Bundle) { _ = b.RunBatch }\n"
	dir, files := writeSrc(t, src)
	fs := checkRunnerUsage(declForTest("w", "C", "river"), dir, files)
	if !hasRule(fs, "class/runtime-mismatch") {
		t.Errorf("dbos-code vs river-manifest must fail mismatch; got %v", fs)
	}
}

func TestRunnerUsage_DBOSVsManifestDBOS_Clean(t *testing.T) {
	dir, files := writeSrc(t, dbosSrc)
	// Code leg stays silent (manifest leg owns ADR verification); C still
	// requires its batch runner, so expect exactly the batch finding... but
	// dbosSrc has no RunBatch: assert mismatch is ONLY about the runner,
	// never about engines. Simpler: D+dbos has no runner requirement.
	d := Manifest{ID: "t", Owner: "t", Workflows: []WorkflowDecl{
		{ID: "w", Class: "D", Substrate: "dbos", Database: "neon", ADRRef: "adr.md", Files: []string{"*.go"}},
	}}
	if fs := checkRunnerUsage(d, dir, files); len(fs) != 0 {
		t.Errorf("D+dbos+dbos-code must be code-clean; got %v", fs)
	}
}

func TestRunnerUsage_DualSubstrate_FailsOnce(t *testing.T) {
	batchDual := "package main\n\nimport (\n\t_ \"github.com/dbos-inc/dbos-transact-golang/dbos\"\n\t_ \"github.com/riverqueue/river\"\n\t\"github.com/PithomLabs/miniapp-studio/kernel/minirun\"\n)\n\nfunc F(b *minirun.Bundle) { _ = b.RunBatch }\n"
	dir, files := writeSrc(t, batchDual)
	fs := checkRunnerUsage(declForTest("w", "C", "dbos"), dir, files)
	if !hasRule(fs, "substrate/dual") {
		t.Fatalf("dual markers must fail substrate/dual; got %v", fs)
	}
	if len(fs) != 1 {
		t.Errorf("dual must subsume per-marker mismatch (one finding); got %v", fs)
	}
}

func TestRunnerUsage_DBOSManifestWithRiverCode_Fails(t *testing.T) {
	// I3: the dbos carve-out was a hole. River markers against a dbos
	// manifest contradict the declaration (dual rule covers both-markers).
	for _, class := range []string{"C", "D"} {
		dir, files := writeSrc(t, riverSrc)
		fs := checkRunnerUsage(declForTest("w", class, "dbos"), dir, files)
		if !hasRule(fs, "class/runtime-mismatch") {
			t.Errorf("%s+dbos with river code must fail mismatch; got %v", class, fs)
		}
	}
}

func TestRunnerUsage_DPgnativeWithDBOSCode_Fails(t *testing.T) {
	dir, files := writeSrc(t, dbosSrc)
	fs := checkRunnerUsage(declForTest("w", "D", "pgnative"), dir, files)
	if !hasRule(fs, "class/runtime-mismatch") {
		t.Errorf("D+pgnative with dbos code must fail mismatch; got %v", fs)
	}
}

func TestRunnerUsage_RiverMarkersRequired(t *testing.T) {
	// RT4: B/C+river workflows must show river-delivery markers (riverqueue
	// or studio-river imports) in code, not just Tick/RunBatch.
	tickOnly := "package main\n\nimport \"github.com/PithomLabs/miniapp-studio/kernel/minirun\"\n\nfunc F(b *minirun.Bundle) { _, _, _ = b.Tick() }\n"
	dir, files := writeSrc(t, tickOnly)
	fs := checkRunnerUsage(declForTest("w", "B", "river"), dir, files)
	found := false
	for _, f := range fs {
		if f.Rule == "class/runtime-mismatch" {
			found = true
		}
	}
	if !found {
		t.Errorf("B+river without river markers must fail mismatch; got %v", fs)
	}
	withRiver := "package main\n\nimport (\n\t\"github.com/PithomLabs/miniapp-studio/kernel/minirun\"\n\triverqueue \"github.com/riverqueue/river\"\n)\n\nfunc F(b *minirun.Bundle) { _, _, _ = b.Tick(); _ = riverqueue.QueueConfig{} }\n"
	dir, files = writeSrc(t, withRiver)
	if fs := checkRunnerUsage(declForTest("w", "B", "river"), dir, files); len(fs) != 0 {
		t.Errorf("B+river with Tick+river markers must be clean; got %v", fs)
	}
	withAdapter := "package main\n\nimport (\n\t\"github.com/PithomLabs/miniapp-studio/kernel/minirun\"\n\tstudioriver \"github.com/PithomLabs/miniapp-studio/t1/river\"\n)\n\nfunc F(b *minirun.Bundle) { _, _, _ = b.Tick(); _ = studioriver.Runner(nil) }\n"
	dir, files = writeSrc(t, withAdapter)
	if fs := checkRunnerUsage(declForTest("w", "B", "river"), dir, files); len(fs) != 0 {
		t.Errorf("B+river with Tick+adapter import must be clean; got %v", fs)
	}
}

func TestRunnerUsage_RiverMarkersConsistent_Clean(t *testing.T) {
	dir, files := writeSrc(t, riverSrc)
	// Manifest leg owns the pending diagnostic; code leg stays silent when
	// markers match the declaration. Use D+river? No — D+river is a matrix
	// violation. Use C+river: code leg must not flag river markers, but the
	// batch-runner requirement still applies (no RunBatch here).
	fs := checkRunnerUsage(declForTest("w", "C", "river"), dir, files)
	// Characterization (passes pre/post per R8): consistent markers must never
	// be flagged. Detection power is proven by the failing-first tests above.
	for _, f := range fs {
		if strings.Contains(f.Message, "River") && strings.Contains(f.Message, "markers") {
			t.Errorf("consistent river markers flagged: %v", f)
		}
	}
}

func TestRunnerUsage_DurableMarkersRequired(t *testing.T) {
	// RTD4: D+pgnative workflows must show durable markers
	// (studio-durable import) in code.
	dir, files := writeSrc(t, plainSrc)
	fs := checkRunnerUsage(declForTest("w", "D", "pgnative"), dir, files)
	if len(fs) != 1 || fs[0].Rule != "class/runtime-mismatch" {
		t.Fatalf("D+pgnative without durable markers must fail once: %v", fs)
	}
	if !strings.Contains(fs[0].Message, "durable") {
		t.Errorf("finding must name durable markers: %v", fs[0])
	}
	dir, files = writeSrc(t, durableSrc)
	if fs := checkRunnerUsage(declForTest("w", "D", "pgnative"), dir, files); len(fs) != 0 {
		t.Errorf("D+pgnative with durable markers must be clean; got %v", fs)
	}
}

func TestRunnerUsage_DurableWrongSubstrate_Fails(t *testing.T) {
	// D+dbos code showing durable (pgnative-runtime) markers mixes
	// runtimes: the declaration lies about what runs.
	dir, files := writeSrc(t, durableSrc)
	fs := checkRunnerUsage(declForTest("w", "D", "dbos"), dir, files)
	// Two arms fire, both truthful: durable markers are misdeclared AND
	// the required DBOS markers are absent. (F-minor-7 added the second.)
	if len(fs) != 2 {
		t.Fatalf("D+dbos with durable-only code must fail twice: %v", fs)
	}
	joined := fs[0].Message + "|" + fs[1].Message
	if !strings.Contains(joined, "durable") || !strings.Contains(joined, "DBOS") {
		t.Errorf("findings must name durable + DBOS: %v", fs)
	}
}

func TestRunnerUsage_DualDBOSDurable_Fails(t *testing.T) {
	// DBOS + durable markers together are competing authoritative
	// substrates (dual), not a mismatch pair.
	dir, files := writeSrc(t, dbosDurableSrc)
	fs := checkRunnerUsage(declForTest("w", "D", "dbos"), dir, files)
	if len(fs) != 1 || fs[0].Rule != "substrate/dual" {
		t.Fatalf("dbos+durable code must fail exactly dual: %v", fs)
	}
}

func TestRunnerUsage_DurableInB_Fails(t *testing.T) {
	// A B+river workflow importing the durable runtime is a
	// misclassified D: durable markers have no meaning under B.
	// (Tick + river markers present, so ONLY the durable arm fires —
	// guards against vacuous passes.)
	src := "package main\n\nimport (\n\t\"github.com/PithomLabs/miniapp-studio/kernel/minirun\"\n\triverqueue \"github.com/riverqueue/river\"\n\t_ \"github.com/PithomLabs/miniapp-studio/t1/durable\"\n)\n\nfunc F(b *minirun.Bundle) { _, _, _ = b.Tick(); _ = riverqueue.QueueConfig{} }\n"
	dir, files := writeSrc(t, src)
	fs := checkRunnerUsage(declForTest("w", "B", "river"), dir, files)
	if len(fs) != 1 || fs[0].Rule != "class/runtime-mismatch" {
		t.Fatalf("B+river with durable code must fail once: %v", fs)
	}
	if !strings.Contains(fs[0].Message, "durable") {
		t.Errorf("finding must name durable markers: %v", fs[0])
	}
}

const dotTickSrc = "package main\n\nimport . \"github.com/PithomLabs/miniapp-studio/kernel/minirun\"\n\nfunc F() { Tick() }\n"
const dotBatchSrc = "package main\n\nimport . \"github.com/PithomLabs/miniapp-studio/kernel/minirun\"\n\nfunc F() { RunBatch() }\n"

func TestRunnerUsage_DotImportTickCounts(t *testing.T) {
	// F-minor-6: `import . minirun` + bare Tick() is runner use. A
	// workflow hiding its runner behind a dot import must not pass.
	dir, files := writeSrc(t, dotTickSrc)
	fs := checkRunnerUsage(declForTest("w", "A", "go"), dir, files)
	if !hasRule(fs, "class/runtime-mismatch") {
		t.Errorf("bare Tick under dot import must flag class A, got %v", fs)
	}
	dir, files = writeSrc(t, dotTickSrc)
	fs = checkRunnerUsage(declForTest("w", "B", "river"), dir, files)
	for _, f := range fs {
		if strings.Contains(f.Message, "minirun Tick") {
			t.Errorf("bare Tick must satisfy the B runner requirement, got %v", fs)
		}
	}
	dir, files = writeSrc(t, dotBatchSrc)
	fs = checkRunnerUsage(declForTest("w", "C", "river"), dir, files)
	for _, f := range fs {
		if strings.Contains(f.Message, "minirun RunBatch") {
			t.Errorf("bare RunBatch must satisfy the C runner requirement, got %v", fs)
		}
	}
}

func TestRunnerUsage_DBOSMarkersRequired(t *testing.T) {
	// F-minor-7: C/D+dbos must show DBOS markers (symmetric with the
	// river/pgnative positive requirements); the ADR record alone is
	// not code evidence.
	dir, files := writeSrc(t, plainSrc)
	for _, tc := range [][2]string{{"C", "dbos"}, {"D", "dbos"}} {
		fs := checkRunnerUsage(declForTest("w", tc[0], tc[1]), dir, files)
		namesDBOS := false
		for _, f := range fs {
			if f.Rule == "class/runtime-mismatch" && strings.Contains(f.Message, "DBOS") {
				namesDBOS = true
			}
		}
		if !namesDBOS {
			t.Errorf("%s+%s without markers must fail naming DBOS, got %v", tc[0], tc[1], fs)
		}
	}
	// Markers present: requirement satisfied (no mismatch from this arm).
	dir, files = writeSrc(t, dbosSrc)
	for _, tc := range [][2]string{{"C", "dbos"}, {"D", "dbos"}} {
		fs := checkRunnerUsage(declForTest("w", tc[0], tc[1]), dir, files)
		for _, f := range fs {
			if f.Rule == "class/runtime-mismatch" && strings.Contains(f.Message, "DBOS") {
				t.Errorf("consistent dbos markers flagged: %v", f)
			}
		}
	}
}
