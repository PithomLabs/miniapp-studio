package execb

// NF-03 battery: forced-mark admission is binding-order
// independent. F-03's requireApplyingTx ran only from
// BindApproval over already-bound flows, so approval-first
// wirings admitted unmarked flows (apply-time check
// bypass). Both bind APIs now validate the pair they
// complete (single flowsMu discipline); every
// (flow-version, approval) pair is checked by whichever
// bind lands second, in every order and interleave.

import (
	"errors"
	"strings"
	"sync"
	"testing"

	"github.com/PithomLabs/miniapp-studio/flowtranslate"
	sdk "github.com/PithomLabs/miniapp-studio/sdk"
)

var errUnmarkedAdmitted = errors.New("unmarked version admitted under a bound approval (NF-03 bypass)")

// nf03Bind binds one flow version on a fresh app registration
// (multi-version shape: one registry entry per version).
// marked=false builds a Wait-only (unmarked) version.
func nf03Bind(t *testing.T, h *Host, op, signal string, ver int, marked bool) error {
	t.Helper()
	app := sdk.New("nf03-" + op)
	spec := sdk.Spec[flowIn]{Permission: op,
		LogicalKey: func(in flowIn) string { return "nf03:" + in.ID }, Version: ver}
	ref := sdk.Flow[flowIn, flowOut](app, op, spec, sdk.WithSignals(signal),
		func(ctx sdk.Run, in flowIn) (flowOut, error) { return flowOut{}, nil })
	sites := []flowtranslate.Site{{Name: "gate", Verb: "Wait", Signal: signal}}
	if marked {
		sites = append(sites, flowtranslate.Site{Name: "apply", Verb: "Tx", Approval: signal})
	}
	m := flowtranslate.Manifest{Flow: op, Handler: "nf03Handler",
		Sites: sites, Subset: flowtranslate.SubsetVersion}
	m.Fingerprint = flowtranslate.FingerprintOf(m.Flow, m.Handler, m.Sites)
	return BindFlow(h, app, FlowBinding[flowIn, flowOut]{Ref: ref,
		Spec: spec, Manifest: m,
		Handler: func(ctx sdk.Run, in flowIn) (flowOut, error) { return flowOut{}, nil }})
}

// nf03Approve binds the approval (mirror of the F-03 legs:
// same decl, binder, and options proven admissible there).
func nf03Approve(t *testing.T, h *Host, op, signal string) error {
	t.Helper()
	return BindApproval(h, op, ApprovalBinding[flowIn, string, string]{
		Name: signal, NoExpiry: true, Binder: sigSubjectBinderNoLock})
}

func TestNF03FlowFirstRejectsUnmarked(t *testing.T) {
	// Sequence A3 (existing direction — guards the refactor).
	w := newFlowWorld(t)
	if err := nf03Bind(t, w.host, "t.nf03a", "sig.apprnl", 1, false); err != nil {
		t.Fatalf("bind v1 unmarked: %v", err)
	}
	err := nf03Approve(t, w.host, "t.nf03a", "sig.apprnl")
	if err == nil {
		t.Fatal("BindApproval ACCEPTED an unmarked flow-first combination (must refuse)")
	}
	if !strings.Contains(err.Error(), "applying") {
		t.Fatalf("refusal = %v (must name the applying-Tx rule)", err)
	}
}

func TestNF03FlowFirstAcceptsMarked(t *testing.T) {
	// Sequence A6 (valid config — must keep working).
	w := newFlowWorld(t)
	if err := nf03Bind(t, w.host, "t.nf03b", "sig.apprnl", 1, true); err != nil {
		t.Fatalf("bind v1 marked: %v", err)
	}
	if err := nf03Approve(t, w.host, "t.nf03b", "sig.apprnl"); err != nil {
		t.Fatalf("BindApproval refused a marked combination: %v", err)
	}
}

func TestNF03ApprovalFirstRejectsUnmarked(t *testing.T) {
	// Sequence B3 (THE NF-03 proof): marked v1 + approval are
	// admitted; the unmarked v2 completing the pair must be
	// refused. Pre-fix this FAILS (v2 admitted — bypass).
	w := newFlowWorld(t)
	if err := nf03Bind(t, w.host, "t.nf03c", "sig.apprnl", 1, true); err != nil {
		t.Fatalf("bind v1 marked: %v", err)
	}
	if err := nf03Approve(t, w.host, "t.nf03c", "sig.apprnl"); err != nil {
		t.Fatalf("bind approval: %v", err)
	}
	err := nf03Bind(t, w.host, "t.nf03c", "sig.apprnl", 2, false)
	if err == nil {
		t.Fatal("BindFlow ADMITTED an unmarked v2 under a bound approval (NF-03 bypass)")
	}
	if !strings.Contains(err.Error(), "applying") {
		t.Fatalf("refusal = %v (must name the applying-Tx rule)", err)
	}
}

func TestNF03ApprovalFirstAcceptsMarked(t *testing.T) {
	// Sequence B6 (valid approval-first config).
	w := newFlowWorld(t)
	if err := nf03Bind(t, w.host, "t.nf03d", "sig.apprnl", 1, true); err != nil {
		t.Fatalf("bind v1 marked: %v", err)
	}
	if err := nf03Approve(t, w.host, "t.nf03d", "sig.apprnl"); err != nil {
		t.Fatalf("bind approval: %v", err)
	}
	if err := nf03Bind(t, w.host, "t.nf03d", "sig.apprnl", 2, true); err != nil {
		t.Fatalf("bind v2 marked: %v", err)
	}
}

func TestNF03FailedBindLeavesNoTrace(t *testing.T) {
	// Rejected binds register nothing (both orders) and later
	// valid binds (including DefinitionFor) proceed normally.
	w := newFlowWorld(t)
	if err := nf03Bind(t, w.host, "t.nf03e", "sig.apprnl", 1, true); err != nil {
		t.Fatalf("bind v1 marked: %v", err)
	}
	if err := nf03Approve(t, w.host, "t.nf03e", "sig.apprnl"); err != nil {
		t.Fatalf("bind approval: %v", err)
	}
	if err := nf03Bind(t, w.host, "t.nf03e", "sig.apprnl", 2, false); err == nil {
		t.Fatal("unmarked v2 admitted (expected refusal)")
	}
	// Single-threaded post-call reads (no race: no goroutines).
	if _, ok := w.host.flowVersions["t.nf03e"][2]; ok {
		t.Fatal("rejected v2 left a flowVersions entry (partial state)")
	}
	if _, ok := w.host.flowVersions["t.nf03e"][1]; !ok {
		t.Fatal("v1 missing after v2 refusal (refusal poisoned valid state)")
	}
	// The op still defines + serves v1 (no poison).
	if _, err := w.host.DefinitionFor("t.nf03e"); err != nil {
		t.Fatalf("define after refusal: %v", err)
	}
}

func TestNF03ValidAfterInvalid(t *testing.T) {
	// A corrected bind succeeds after a refusal (new version —
	// same-version changed-manifest rebinds stay immutable).
	w := newFlowWorld(t)
	if err := nf03Bind(t, w.host, "t.nf03f", "sig.apprnl", 1, true); err != nil {
		t.Fatalf("bind v1 marked: %v", err)
	}
	if err := nf03Approve(t, w.host, "t.nf03f", "sig.apprnl"); err != nil {
		t.Fatalf("bind approval: %v", err)
	}
	if err := nf03Bind(t, w.host, "t.nf03f", "sig.apprnl", 2, false); err == nil {
		t.Fatal("unmarked v2 admitted (expected refusal)")
	}
	if err := nf03Bind(t, w.host, "t.nf03f", "sig.apprnl", 3, true); err != nil {
		t.Fatalf("corrected v3 marked refused after v2 refusal: %v", err)
	}
	if _, ok := w.host.flowVersion("t.nf03f", 3); !ok {
		t.Fatal("v3 missing after accepted bind")
	}
}

func TestNF03ConcurrentBindRace(t *testing.T) {
	// Deterministic barrier race: v1 marked + approval bound
	// sequentially; N goroutines then race unmarked versions
	// v2..vN through BindFlow. Every invalid bind must refuse;
	// none may register; the registry stays exactly {v1}.
	w := newFlowWorld(t)
	const op, signal = "t.nf03g", "sig.apprnl"
	if err := nf03Bind(t, w.host, op, signal, 1, true); err != nil {
		t.Fatalf("bind v1 marked: %v", err)
	}
	if err := nf03Approve(t, w.host, op, signal); err != nil {
		t.Fatalf("bind approval: %v", err)
	}
	const n = 8
	start := make(chan struct{})
	var wg sync.WaitGroup
	errs := make(chan error, n)
	for v := 2; v < 2+n; v++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			if err := nf03Bind(t, w.host, op, signal, v, false); err == nil {
				errs <- errUnmarkedAdmitted
			} else if !strings.Contains(err.Error(), "applying") {
				errs <- err
			}
		}()
	}
	close(start)
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatalf("concurrent unmarked bind: %v", err)
	}
	got := w.host.flowSnapshot(op)
	if len(got) != 1 {
		t.Fatalf("versions after race = %d, want exactly {v1}", len(got))
	}
	if _, ok := got[1]; !ok {
		t.Fatal("v1 lost in the race")
	}
}
