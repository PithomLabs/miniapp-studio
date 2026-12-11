package runtime

// G1-02 River seam enforcement (single enforcement point for the
// ruling recorded in t1/river/adapter.go). Hermetic source scans:
// t1/river is the sole executing-client constructor; runtime holds
// or injects clients and inserts at exactly four justified sites;
// the stamp topology is pinned both directions. A new construction
// site, insert site, or stamp change fails closed here until the
// ruling is amended deliberately.

import (
	"os"
	"path/filepath"
	"reflect"
	goruntime "runtime"
	"strings"
	"testing"

	"github.com/PithomLabs/miniapp-studio/runtime/execa"
	"github.com/PithomLabs/miniapp-studio/runtime/execb"
	t1river "github.com/PithomLabs/miniapp-studio/t1/river"
)

// Compile-time positive: stamped args embed the tenant contract.
var (
	_ t1river.TenantArgs = execa.FlowArgs{}.TenantArgs
	_ t1river.TenantArgs = t1river.ResumeArgs{}.TenantArgs
	_ t1river.TenantArgs = t1river.SweepArgs{}.TenantArgs
)

func seamRepoRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := goruntime.Caller(0)
	if !ok {
		t.Fatal("caller unavailable")
	}
	// <root>/runtime/riverseam_test.go → <root>.
	return filepath.Dir(filepath.Dir(file))
}

// TestRiverClientConstructionSeam pins the sole-constructor rule:
// a River client construction (NewClient under any import alias)
// appears in non-test code exactly twice — the t1 seam itself
// and operator's stub-worker client (kind validation; never
// executes — every registered worker must be a stub).
func TestRiverClientConstructionSeam(t *testing.T) {
	root := seamRepoRoot(t)
	allowed := map[string]bool{
		filepath.Join("t1", "river", "adapter.go"):          true,
		filepath.Join("runtime", "operator", "operator.go"): true,
	}
	var offenders []string
	walkSeamGo(t, root, func(path string, isTest bool, body string) {
		if isTest {
			return
		}
		// River construction only: the file must import the engine
		// (F4: the old literal `river.NewClient(` needle was
		// evaded by aliased imports — scope by import path like
		// the insert test, matching NewClient( under any alias).
		if !strings.Contains(body, "riverqueue/river\"") {
			return
		}
		if !strings.Contains(body, "NewClient(") {
			return
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			t.Fatal(err)
		}
		// Nested modules outside t1/runtime are out of scope.
		if strings.HasPrefix(rel, "kernel"+string(filepath.Separator)) {
			return
		}
		if !allowed[rel] {
			offenders = append(offenders, rel)
		}
	})
	if len(offenders) > 0 {
		t.Errorf("executing-capable River construction outside the seam:\n  - %s", strings.Join(offenders, "\n  - "))
	}
	// Positive control: operator's client must stay stub-only (all
	// registered workers are stubWorker — never executes jobs).
	raw, err := os.ReadFile(filepath.Join(root, "runtime", "operator", "operator.go"))
	if err != nil {
		t.Fatal(err)
	}
	nAdd, nStub := 0, 0
	for _, line := range strings.Split(string(raw), "\n") {
		if strings.Contains(line, "AddWorker(") {
			nAdd++
			if strings.Contains(line, "stubWorker[") {
				nStub++
			}
		}
	}
	if nAdd == 0 {
		t.Fatal("operator registers no workers (positive control rotted)")
	}
	if nStub != nAdd {
		t.Errorf("operator registers %d workers, %d stub (must be all stub)", nAdd, nStub)
	}
}

// TestRiverDirectInsertAllowlist pins the five justified direct-insert
// sites. Every other production insert must route through
// t1river.Enqueue/EnqueueTx (tenant verification + stamp). Each entry
// carries its non-bypassable tenant anchor.
func TestRiverDirectInsertAllowlist(t *testing.T) {
	root := seamRepoRoot(t)
	allowed := map[string]string{
		// The seam's own wrappers (verify + stamp, then insert).
		filepath.Join("t1", "river", "adapter.go"): "Enqueue/EnqueueTx wrappers",
		// Trusted-engine tenant (StartHook) + intake PK/fingerprint
		// convergence in the same tx; D-kind stamped for fencing.
		filepath.Join("runtime", "execa", "start.go"): "intake-trust",
		// Full in-tx validation chain (permission/expiry/identity/
		// policy/approval) + stamp before the atomic insert.
		filepath.Join("runtime", "execb", "deliver.go"): "in-tx validation chain",
		// Row-anchored check (wf.Tenant == caller) + stamp.
		filepath.Join("runtime", "execb", "flow.go"): "row-anchored check",
		// Sweep re-enqueues from durable rows (tenant read from
		// the stored workflow/expiry record, never user input) +
		// stamp; version-servability gate precedes each insert.
		filepath.Join("runtime", "execb", "sweep.go"): "row-anchored sweep",
		// Operator role-policy auth + verified workflow/job rows +
		// audit; admin/enqueue-only client, never executes.
		filepath.Join("runtime", "operator", "redrive.go"): "operator role-auth",
	}
	var offenders []string
	walkSeamGo(t, root, func(path string, isTest bool, body string) {
		if isTest {
			return
		}
		// River inserts only: the file must import the engine
		// (bare `.Insert(` also matches journal/audit services).
		if !strings.Contains(body, "riverqueue/river\"") {
			return
		}
		if !strings.Contains(body, ".Insert(") && !strings.Contains(body, ".InsertTx(") {
			return
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			t.Fatal(err)
		}
		if strings.HasPrefix(rel, "kernel"+string(filepath.Separator)) {
			return
		}
		if _, ok := allowed[rel]; !ok {
			offenders = append(offenders, rel)
		}
	})
	if len(offenders) > 0 {
		t.Errorf("undispositioned direct River inserts (route via t1river.Enqueue/EnqueueTx or amend the ruling):\n  - %s", strings.Join(offenders, "\n  - "))
	}
	// Positive control: every allowlisted file must still contain
	// its insert, so entries cannot outlive their justification.
	for f := range allowed {
		raw, err := os.ReadFile(filepath.Join(root, f))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(raw), ".Insert(") && !strings.Contains(string(raw), ".InsertTx(") {
			t.Errorf("%s no longer inserts (remove its allowlist entry)", f)
		}
	}
}

// TestRiverStampTopology pins the stamp split both directions:
// D/resumes args embed TenantArgs (fenced queues cancel unstamped);
// B/C args stay unstamped (unfenced clients).
func TestRiverStampTopology(t *testing.T) {
	hasTenantArgs := func(v any) bool {
		rt := reflect.TypeOf(v)
		for i := 0; i < rt.NumField(); i++ {
			if rt.Field(i).Type == reflect.TypeOf(t1river.TenantArgs{}) {
				return true
			}
		}
		return false
	}
	for _, tc := range []struct {
		name    string
		v       any
		stamped bool
	}{
		{"FlowArgs", execa.FlowArgs{}, true},
		{"ResumeArgs", t1river.ResumeArgs{}, true},
		{"SweepArgs", t1river.SweepArgs{}, true},
		{"JobArgs", execa.JobArgs{}, false},
		{"BatchArgs", execa.BatchArgs{}, false},
	} {
		if got := hasTenantArgs(tc.v); got != tc.stamped {
			t.Errorf("%s stamped = %v, want %v", tc.name, got, tc.stamped)
		}
	}
}

func walkSeamGo(t *testing.T, root string, visit func(path string, isTest bool, body string)) {
	t.Helper()
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			switch info.Name() {
			case ".git", ".hg", "node_modules", "testdata", "vendor":
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(info.Name(), ".go") {
			return nil
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		visit(path, strings.HasSuffix(info.Name(), "_test.go"), string(raw))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// TestSweepSplitDisposition pins the F3 ruling: the two sweep
// workers serve disjoint runtimes (kinds, queues, arg shapes,
// runtime types all differ), and NEITHER is production-wired
// (constructors + periodic builders exist; zero production
// registrations). G4 wiring must register each sweep with ONLY
// its runtime — this test fails closed on any new registration
// until the ruling is amended.
func TestSweepSplitDisposition(t *testing.T) {
	// Kind + queue pins (both directions: exact values differ).
	if got := (t1river.SweepArgs{}).Kind(); got != "durable-sweep" {
		t.Fatalf("t1 sweep kind = %q", got)
	}
	if got := (execb.SweepArgs{}).Kind(); got != "miniapp.flow.sweep" {
		t.Fatalf("execb sweep kind = %q", got)
	}
	if (t1river.SweepArgs{}).Kind() == (execb.SweepArgs{}).Kind() {
		t.Fatal("sweep kinds collide")
	}
	if execb.QueueSweep != "sweep" {
		t.Fatalf("execb sweep queue = %q", execb.QueueSweep)
	}
	// Arg-shape pins: t1 sweep args carry tenant stamp +
	// limit; execb sweep args are the empty tenantless tick.
	stamped := t1river.SweepArgsFor("hten", 7)
	if stamped.Limit != 7 {
		t.Fatalf("t1 sweep limit = %d", stamped.Limit)
	}
	// execb sweep args are the empty tenantless tick (zero-size
	// struct — the tick carries no tenant by design).
	if reflect.TypeOf(execb.SweepArgs{}).NumField() != 0 {
		t.Fatal("execb sweep args gained fields (must stay the empty tick)")
	}
	// Unwired pin: no production registrations. Def lines
	// (func NewSweepWorker / SweepPeriodicJob / SweepPeriodic)
	// and the execb constructor body (&SweepWorker{ in
	// sweep.go) are the only allowed non-test occurrences.
	root := seamRepoRoot(t)
	ctorBody := filepath.Join("runtime", "execb", "sweep.go")
	var offenders []string
	walkSeamGo(t, root, func(path string, isTest bool, body string) {
		if isTest {
			return
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			t.Fatal(err)
		}
		if strings.HasPrefix(rel, "kernel"+string(filepath.Separator)) {
			return
		}
		for i, line := range strings.Split(body, "\n") {
			trimmed := strings.TrimSpace(line)
			if strings.HasPrefix(trimmed, "//") {
				continue
			}
			// Definition lines define the allowed surface;
			// every other occurrence (including one-line
			// function bodies) is a registration.
			def := strings.Contains(line, "func NewSweepWorker(") ||
				strings.Contains(line, "func SweepPeriodicJob(") ||
				strings.Contains(line, "func SweepPeriodic(")
			if def {
				continue
			}
			call := strings.Contains(line, "NewSweepWorker(") ||
				strings.Contains(line, "SweepPeriodicJob(") ||
				strings.Contains(line, "SweepPeriodic(")
			lit := strings.Contains(line, "SweepWorker{") && rel != ctorBody
			if call || lit {
				offenders = append(offenders, filepath.ToSlash(rel)+":"+itoaSeam(i+1))
			}
		}
	})
	if len(offenders) > 0 {
		t.Errorf("sweep production wiring outside the F3 disposition (none until G4):\n  - %s", strings.Join(offenders, "\n  - "))
	}
}

func itoaSeam(n int) string {
	if n == 0 {
		return "0"
	}
	var b [32]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}
