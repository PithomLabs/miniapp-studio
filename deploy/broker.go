package deploy

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"time"

	"github.com/PithomLabs/miniapp-studio/admit"
	"github.com/PithomLabs/miniapp-studio/approve"
	"github.com/PithomLabs/miniapp-studio/spec"
	"github.com/PithomLabs/miniapp-studio/testrun"
)

// Broker executes authorized mutations through a Releaser. It holds no
// credentials itself; authority arrives as consumed approval records,
// and every mutation writes a receipt. Deployments serialize per
// workspace; approvals consume exactly once.
type Broker struct {
	Backend Releaser
}

// liveDeployBinding assembles the deploy binding from live inputs.
// Go workspaces (miniapp.json present) re-verify admission against
// the recorded snapshot and bind the closure digests (H1): the
// broker never deploys drifted source, even with a valid spec
// approval. Spec-only workspaces bind exactly as before.
func liveDeployBinding(workspace string, s *spec.MiniappSpec, target, bundleDigest string) (approve.Binding, error) {
	raw, present, err := admit.ReadManifestFile(workspace)
	if err != nil {
		return approve.Binding{}, fmt.Errorf("deploy: %w", err)
	}
	if !present {
		return approve.LiveBinding(s, target, "deploy", bundleDigest)
	}
	rec, err := admit.ReadValidation(workspace)
	if err != nil {
		return approve.Binding{}, fmt.Errorf("deploy: %w", err)
	}
	appID := filepath.Base(workspace)
	// N03: the deploy path is a production admission path. Resolve the same
	// effective runtime profile as validation (workspace wins, explicit
	// deployment default otherwise) and refuse a Class A workspace without one.
	profile, _, err := admit.ResolveRuntimeProfile(workspace, nil)
	if err != nil {
		return approve.Binding{}, fmt.Errorf("deploy: %w", err)
	}
	m, err := admit.DecodeManifest(raw)
	if err != nil {
		return approve.Binding{}, fmt.Errorf("deploy: %w", err)
	}
	classA := false
	for _, w := range m.Workflows {
		if w.Class == "A" {
			classA = true
		}
	}
	if classA && len(profile) == 0 {
		return approve.Binding{}, fmt.Errorf("deploy: Class A workspace requires a finite runtime policy profile (no Miniapp profile and no deployment default)")
	}
	opts := admit.CheckOptions{
		AppID: appID, Tags: rec.Config.Tags,
		Crash:        loadCrashEvidence(workspace, appID),
		RequireCrash: true,
		EnforceGrade: true,
		// A presented profile is always validated by CheckEx; Class A presence
		// is enforced above because CheckEx treats nil as skipped.
		RuntimeProfile: profile,
	}
	findings, err := admit.CheckEx(raw, workspace, opts)
	if err != nil {
		return approve.Binding{}, fmt.Errorf("deploy: admission: %w", err)
	}
	if len(findings) > 0 {
		return approve.Binding{}, fmt.Errorf("deploy: admission rejected (%d findings, first: %s)", len(findings), findings[0])
	}
	live, err := admit.Digest(workspace, rec.Config.Tags)
	if err != nil {
		return approve.Binding{}, fmt.Errorf("deploy: %w", err)
	}
	if err := rec.Matches(live); err != nil {
		return approve.Binding{}, fmt.Errorf("deploy: %w", err)
	}
	return approve.LiveBindingGo(s, target, "deploy", bundleDigest, live.BuildDigest, live.TestDigest)
}

// loadCrashEvidence adapts the evidence-dir crash report for the
// deploy-time gate. The evidence dir sits beside the workspace
// (<root>/.studio-evidence/<appID>/); absent evidence maps to nil
// (the gate reports missing for Class D).
func loadCrashEvidence(workspace, appID string) *admit.CrashEvidence {
	rep, err := testrun.ReadCrashReport(filepath.Dir(workspace), appID)
	if err != nil {
		return nil
	}
	ev := &admit.CrashEvidence{
		BuildDigest: rep.BuildDigest, TestDigest: rep.TestDigest,
		Toolchain: rep.Toolchain, Goflags: rep.Goflags, Tags: rep.Tags,
		Command: rep.TestCommand, Grade: rep.Grade, Verdict: rep.Verdict(),
		Files: rep.CrashFiles, FromWorkspace: false,
	}
	for _, c := range rep.Checks {
		ev.Checks = append(ev.Checks, admit.CrashCheck{
			Workflow: c.Workflow, Class: c.Class, Status: string(c.Status),
		})
	}
	return ev
}

// Deploy ships the workspace bundle as an immutable Hearth-model
// release: build, consume approval (bound to rebuilt bundle digest),
// transfer, per-file digest verification, atomic switch, service
// registration, identity + service health gate, receipt.
func (b *Broker) Deploy(ctx context.Context, workspace, recordPath string, s *spec.MiniappSpec, target string) (*Receipt, error) {
	bundle, err := Build(workspace)
	if err != nil {
		return nil, err
	}
	live, err := liveDeployBinding(workspace, s, target, bundle.Digest)
	if err != nil {
		return nil, err
	}
	rec, err := approve.ReadFile(recordPath)
	if err != nil {
		return nil, err
	}
	// Single critical section (P2-7): claim, select, and mutate under
	// one lock so no concurrent deploy can slip a newer release
	// between verification and mutation.
	unlock, err := Lock(workspace)
	if err != nil {
		return nil, err
	}
	defer unlock()
	if err := ConsumeLocked(recordPath, func() error { return approve.Verify(rec, live) }); err != nil {
		return nil, err
	}
	receipt := &Receipt{AppID: s.App.ID, Operation: "deploy", Target: target,
		RelID: bundle.RelID, SpecDigest: live.SpecDigest, BundleDigest: bundle.Digest,
		Permissions: live.Permissions,
		ApprovalFP:  rec.Fingerprint, At: time.Now().UTC().Format(time.RFC3339)}
	fail := func(stage string, err error) (*Receipt, error) {
		receipt.PostState = "failed:" + stage
		_, _ = WriteReceipt(workspace, *receipt)
		return nil, fmt.Errorf("deploy: %s: %w", stage, err)
	}
	base := b.Backend.Base()
	rel := base + "/releases/" + bundle.RelID
	if err := b.Backend.MkdirAll(ctx, rel); err != nil {
		return fail("mkdir", err)
	}
	files := map[string][]byte{}
	for name, data := range bundle.Files {
		files[name] = data
	}
	files[manifestFile] = bundle.ManifestBytes()
	files[releaseFile] = releaseDoc(bundle.RelID, bundle.Digest, live.SpecDigest, s.App.ID, s.App.Owner, receipt.At)
	files[serveFile] = serveDoc(s.App.ID, s.App.Owner, bundle.RelID, base)
	for _, name := range sortedKeys(files) {
		if err := b.Backend.WriteFile(ctx, rel+"/"+name, files[name]); err != nil {
			return fail("transfer", err)
		}
	}
	for name, want := range bundle.Manifest.Files {
		got, err := b.Backend.DigestFile(ctx, rel+"/"+name)
		if err != nil {
			return fail("verify", err)
		}
		if got != want {
			return fail("verify", fmt.Errorf("digest mismatch on %s", name))
		}
	}
	if cur, err := b.Backend.ReadLink(ctx, base+"/"+CurrentLinkFor(s.App.ID)); err == nil {
		receipt.PreState = cur
	} else {
		receipt.PreState = "none"
	}
	if err := b.Backend.SymlinkSwap(ctx, base+"/"+CurrentLinkFor(s.App.ID), "releases/"+bundle.RelID); err != nil {
		return fail("activate", err)
	}
	svc := ServiceName(s.App.ID)
	if err := b.Backend.EnsureService(ctx, svc,
		runEntry(base, s.App.ID, s.App.Owner, bundle.RelID), MiniappPort); err != nil {
		return fail("service", err)
	}
	wantID := ReleaseID{RelID: bundle.RelID, Bundle: bundle.Digest, Spec: live.SpecDigest,
		AppID: s.App.ID, Owner: s.App.Owner, At: receipt.At}
	if err := b.health(ctx, base, svc, wantID); err != nil {
		return fail("health", err)
	}
	// A fresh deploy reactivates: clear any stale stopped marker.
	// Best-effort — status derives from service state, not the marker.
	_ = b.Backend.Remove(ctx, base+"/"+stoppedMarker(s.App.ID))
	receipt.PostState = bundle.RelID + " running"
	path, err := WriteReceipt(workspace, *receipt)
	if err != nil {
		return nil, err
	}
	_ = path
	return receipt, nil
}

// Stop halts the deployed release: pre-state, service removal, stopped
// marker, post verification, receipt. It binds the deployed release
// from receipts (not the workspace), so workspace drift — including
// hostile drift — can neither misdirect nor block the kill switch.
func (b *Broker) Stop(ctx context.Context, workspace, recordPath, target string) (*Receipt, error) {
	rec, err := approve.ReadFile(recordPath)
	if err != nil {
		return nil, err
	}
	unlock, err := Lock(workspace)
	if err != nil {
		return nil, err
	}
	defer unlock()
	if err := ConsumeLocked(recordPath, func() error {
		return b.verifyDeployed(workspace, rec, target, "stop")
	}); err != nil {
		return nil, err
	}
	dep, err := LatestDeploy(workspace, target)
	if err != nil {
		return nil, err
	}
	base := b.Backend.Base()
	svc := ServiceName(dep.AppID)
	receipt := &Receipt{AppID: dep.AppID, Operation: "stop", Target: target,
		RelID: dep.RelID, SpecDigest: dep.SpecDigest, BundleDigest: dep.BundleDigest,
		ApprovalFP: rec.Fingerprint, At: time.Now().UTC().Format(time.RFC3339)}
	pre, err := b.Backend.ServiceStatus(ctx, svc)
	if err != nil {
		return nil, fmt.Errorf("deploy: stop pre-state: %w", err)
	}
	receipt.PreState = pre
	if err := b.Backend.RemoveService(ctx, svc); err != nil {
		return nil, fmt.Errorf("deploy: stop service: %w", err)
	}
	marker, _ := json.Marshal(map[string]string{"relId": dep.RelID, "at": receipt.At, "state": "stopped"})
	if err := b.Backend.WriteFile(ctx, base+"/"+stoppedMarker(dep.AppID), append(marker, '\n')); err != nil {
		return nil, fmt.Errorf("deploy: stop marker: %w", err)
	}
	post, err := b.Backend.ServiceStatus(ctx, svc)
	if err != nil {
		return nil, fmt.Errorf("deploy: stop verify: %w", err)
	}
	if post == "running" {
		return nil, fmt.Errorf("deploy: stop refused: service still running")
	}
	receipt.PostState = post
	if _, err := WriteReceipt(workspace, *receipt); err != nil {
		return nil, err
	}
	return receipt, nil
}

// Rollback re-points current at a previously deployed release, then
// health-gates it exactly like a fresh deploy.
func (b *Broker) Rollback(ctx context.Context, workspace, recordPath, target, relID string) (*Receipt, error) {
	rec, err := approve.ReadFile(recordPath)
	if err != nil {
		return nil, err
	}
	unlock, err := Lock(workspace)
	if err != nil {
		return nil, err
	}
	defer unlock()
	if err := ConsumeLocked(recordPath, func() error {
		return b.verifyRelease(workspace, rec, target, relID)
	}); err != nil {
		return nil, err
	}
	want, err := FindRelease(workspace, relID)
	if err != nil {
		return nil, err
	}
	base := b.Backend.Base()
	remote, err := b.Backend.ReadFile(ctx, base+"/releases/"+relID+"/"+releaseFile)
	if err != nil {
		return nil, fmt.Errorf("deploy: rollback target absent on backend: %w", err)
	}
	var id ReleaseID
	if err := json.Unmarshal(remote, &id); err != nil || id.RelID != relID ||
		id.Bundle != want.BundleDigest || id.Spec != want.SpecDigest ||
		id.AppID != want.AppID {
		return nil, fmt.Errorf("deploy: rollback target identity mismatch")
	}
	receipt := &Receipt{AppID: want.AppID, Operation: "rollback", Target: target,
		RelID: relID, SpecDigest: want.SpecDigest, BundleDigest: want.BundleDigest,
		ApprovalFP: rec.Fingerprint, At: time.Now().UTC().Format(time.RFC3339)}
	if cur, err := b.Backend.ReadLink(ctx, base+"/"+CurrentLinkFor(want.AppID)); err == nil {
		receipt.PreState = cur
	} else {
		receipt.PreState = "none"
	}
	if err := b.Backend.SymlinkSwap(ctx, base+"/"+CurrentLinkFor(want.AppID), "releases/"+relID); err != nil {
		return nil, fmt.Errorf("deploy: rollback switch: %w", err)
	}
	svc := ServiceName(want.AppID)
	if err := b.Backend.EnsureService(ctx, svc,
		runEntry(base, want.AppID, id.Owner, relID), MiniappPort); err != nil {
		return nil, fmt.Errorf("deploy: rollback service: %w", err)
	}
	if err := b.health(ctx, base, svc, id); err != nil {
		return nil, fmt.Errorf("deploy: rollback health: %w", err)
	}
	receipt.PostState = relID + " running"
	if _, err := WriteReceipt(workspace, *receipt); err != nil {
		return nil, err
	}
	return receipt, nil
}

// verifyDeployed binds stop approvals to the currently deployed
// release. A newer deployment landing between approval and execution
// correctly refuses (re-approve against current).
func (b *Broker) verifyDeployed(workspace string, rec *approve.Record, target, op string) error {
	dep, err := LatestDeploy(workspace, target)
	if err != nil {
		return err
	}
	return approve.Verify(rec, approve.Binding{
		AppID: dep.AppID, SpecDigest: dep.SpecDigest, Target: target,
		Operation: op, Permissions: dep.Permissions,
		BundleDigest: dep.BundleDigest,
	})
}

// verifyRelease binds rollback approvals to the named release.
func (b *Broker) verifyRelease(workspace string, rec *approve.Record, target, relID string) error {
	want, err := FindRelease(workspace, relID)
	if err != nil {
		return err
	}
	return approve.Verify(rec, approve.Binding{
		AppID: want.AppID, SpecDigest: want.SpecDigest, Target: target,
		// Literal: the live side must name the REQUESTED operation.
		// Comparing the record against itself (P1-2) made the
		// operation check vacuous across stop/rollback.
		Operation: "rollback", Permissions: want.Permissions,
		BundleDigest: want.BundleDigest,
	})
}

// health gates on full deployed identity (read-back) plus service
// state. Release, bundle, spec, app, and tenant must all agree.
func (b *Broker) health(ctx context.Context, base, svc string, want ReleaseID) error {
	raw, err := b.Backend.ReadFile(ctx, base+"/"+CurrentLinkFor(want.AppID)+"/"+releaseFile)
	if err != nil {
		return fmt.Errorf("identity unreadable: %w", err)
	}
	var id ReleaseID
	if err := json.Unmarshal(raw, &id); err != nil {
		return fmt.Errorf("identity corrupt: %w", err)
	}
	if id != want {
		return fmt.Errorf("identity mismatch: current is %+v", id)
	}
	st, err := b.Backend.ServiceStatus(ctx, svc)
	if err != nil {
		return fmt.Errorf("service status: %w", err)
	}
	if st != "running" {
		return fmt.Errorf("service %s is %q, want running", svc, st)
	}
	return nil
}

func sortedKeys(m map[string][]byte) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	for i := 1; i < len(keys); i++ {
		for j := i; j > 0 && keys[j] < keys[j-1]; j-- {
			keys[j], keys[j-1] = keys[j-1], keys[j]
		}
	}
	return keys
}
