package execb

// M-15 battery: flow-registry concurrency. Worker-path reads
// (resolvePinned / versionServable / latestFlow /
// subscribedUnion) run on concurrent goroutines while binds
// land; the registry must be data-race free (flowsMu) AND
// post-define binds stay refused (sealed lifecycle).

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/PithomLabs/miniapp-studio/flowtranslate"
	sdk "github.com/PithomLabs/miniapp-studio/sdk"
)

var errRaceUnservable = errors.New("registry read went unservable under concurrency")

func TestFlowRegistryConcurrentBindAndServe(t *testing.T) {
	w := newFlowWorld(t)
	bindDemoFlow(t, w) // t.demoflow bound + defined (sealed) — the serve target
	m := extractDemoManifest(t, "t.demoflow")
	putFlowIntake(t, w.pool, "ten1", "t.demoflow", "flow:race", m.Fingerprint, "u1", 1)

	// Fresh op for the concurrent-bind leg (rogue-style second
	// op; binds land BEFORE any DefinitionFor — legal window).
	buildRace := func(appName string, ver int) (*sdk.App, FlowBinding[flowIn, flowOut]) {
		app := sdk.New(appName)
		spec := sdk.Spec[flowIn]{Permission: "t.race",
			LogicalKey: func(in flowIn) string { return "race:" + in.ID },
			Uses:       []sdk.CapabilityRef{flowMailer}, Version: ver}
		ref := sdk.Flow[flowIn, flowOut](app, "t.race", spec,
			sdk.WithSignals("approve"), demoFlowHandler)
		rm := extractDemoManifest(t, "t.demoflow")
		rm.Flow = "t.race"
		rm.Fingerprint = flowtranslate.FingerprintOf(rm.Flow, rm.Handler, rm.Sites)
		return app, FlowBinding[flowIn, flowOut]{Ref: ref,
			Spec: spec, Manifest: rm, Handler: demoFlowHandler}
	}
	app1, bind1 := buildRace("race-v1", 1)
	app2, bind2 := buildRace("race-v2", 2)

	var wg sync.WaitGroup
	errs := make(chan error, 64)
	// Writers: v1 + v2 binds of the same op land concurrently
	// (map write-write — fatal without flowsMu).
	for _, bb := range []struct {
		app *sdk.App
		b   FlowBinding[flowIn, flowOut]
	}{{app1, bind1}, {app2, bind2}} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := BindFlow(w.host, bb.app, bb.b); err != nil {
				errs <- err
			}
		}()
	}
	// Readers: worker-path registry reads hammer the sealed op
	// (map read-write vs the landing binds — fatal without
	// flowsMu; every read must also stay CORRECT).
	ctx := context.Background()
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 50; i++ {
				if _, err := w.host.resolvePinned(ctx, "t.demoflow", "ten1", "flow:race"); err != nil {
					errs <- err
					return
				}
				if !w.host.versionServable(ctx, "t.demoflow", "ten1", "flow:race") {
					errs <- errRaceUnservable
					return
				}
				if _, ok := w.host.latestFlow("t.demoflow"); !ok {
					errs <- errRaceUnservable
					return
				}
				if !w.host.subscribedUnion("t.demoflow")["approve"] {
					errs <- errRaceUnservable
					return
				}
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatalf("concurrent bind/serve: %v", err)
	}
	// Both versions landed (mutex-linearized, none lost).
	for _, ver := range []int{1, 2} {
		if _, ok := w.host.flowVersions["t.race"][ver]; !ok {
			t.Fatalf("t.race v%d missing after concurrent binds", ver)
		}
	}
	// Sealed lifecycle intact: define, then a late bind refuses.
	if _, err := w.host.DefinitionFor("t.race"); err != nil {
		t.Fatalf("define t.race: %v", err)
	}
	app3, bind3 := buildRace("race-v3", 3)
	if err := BindFlow(w.host, app3, bind3); err == nil {
		t.Fatal("post-define bind succeeded (sealed lifecycle broken)")
	}
}
