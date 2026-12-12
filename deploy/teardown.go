package deploy

// G4-06 drain/teardown/decommission (V3 §14 LC-8/LC-9, §16): exact
// shutdown sequence — service stop, workload teardown hook,
// machine zombie sweep (optional), current-link removal, release
// tree deletion, DESTRUCTION PROOF (re-list proves absence), and a
// retained teardown receipt (records only, never secrets).
// Partial failures return the completed event trace and are
// resumable: every step is idempotent, so a re-run after fixing
// the failure completes the remaining steps. Proven on
// SpriteDouble and LocalBackend; hosted teardown proof is G6.

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"time"

	flypkg "github.com/PithomLabs/miniapp-studio/fly"
	"github.com/PithomLabs/miniapp-studio/fly/machines"
)

// TeardownOptions externalizes the steps the deploy backend does
// not own: workload destruction (runtime layer) and orphan machine
// sweeping (machines adapter). Workspace is required: the retained
// teardown receipt is the audit record and is never optional.
type TeardownOptions struct {
	Workspace string
	// WorkloadTeardown destroys the running workload itself
	// (MachineRuntime/SpriteRuntime composition at the call site).
	// Must be idempotent: teardown may be resumed after failure.
	WorkloadTeardown func(ctx context.Context) error
	// MachinesAPI + FlyApp enable the orphan sweep (all deployment
	// machines in the Fly app are deleted; the app is going away).
	MachinesAPI machines.MachinesAPI
	FlyApp      string
}

// Teardown executes the decommission sequence and returns the
// ordered event trace. On failure the trace shows completed steps
// and the error names the failed step; re-running resumes.
func Teardown(ctx context.Context, b Releaser, appID string, opts TeardownOptions) ([]string, error) {
	var events []string
	ev := func(s string) { events = append(events, s) }
	if opts.Workspace == "" {
		return events, &BindError{Component: "receipt", Detail: "workspace is required (teardown receipt retention is not optional)"}
	}
	prev, _ := readCurrentRecord(ctx, b, appID)
	relID := ""
	if prev != nil {
		relID = prev.RelID
	}
	// 1. Stop the service (intake/workload entry point closed).
	if err := b.RemoveService(ctx, ServiceName(appID)); err != nil {
		return events, fmt.Errorf("teardown step service-remove: %w", err)
	}
	ev("service-removed")
	// 2. Workload teardown hook (runtime layer owns destruction).
	if opts.WorkloadTeardown != nil {
		if err := opts.WorkloadTeardown(ctx); err != nil {
			return events, fmt.Errorf("teardown step workload: %w", err)
		}
		ev("workload-torn-down")
	}
	// 3. Zombie sweep: no deployment machines survive in the app.
	if opts.MachinesAPI != nil {
		deleted, err := flypkg.SweepOrphanMachines(ctx, opts.MachinesAPI, opts.FlyApp, map[string]bool{})
		if err != nil {
			return events, fmt.Errorf("teardown step machine-sweep: %w", err)
		}
		_ = deleted
		ev("machines-swept")
	}
	// 4. Remove the current link.
	if err := b.Remove(ctx, currentLinkPath(b, appID)); err != nil {
		return events, fmt.Errorf("teardown step current-remove: %w", err)
	}
	ev("current-removed")
	// 5. Delete every release tree under releases/.
	releasesRoot := path.Join(b.Base(), "releases")
	rels, err := b.ListDir(ctx, releasesRoot)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		// Only a positively-established missing releases dir may be
		// treated as empty (P1-c): any other listing failure must
		// propagate — never report destruction over uninspected state.
		return events, fmt.Errorf("teardown step release-list: %w", err)
	}
	sort.Strings(rels)
	for _, rel := range rels {
		if err := deleteTree(ctx, b, path.Join(releasesRoot, rel)); err != nil {
			return events, fmt.Errorf("teardown step release-delete %s: %w", rel, err)
		}
		ev("release-deleted:" + rel)
	}
	// 6. Destruction proof: re-list proves absence (files + link).
	remaining, err := collectFiles(ctx, b, releasesRoot)
	if err != nil {
		return events, fmt.Errorf("teardown step destruction-proof list: %w", err)
	}
	if len(remaining) > 0 {
		return events, &BindError{Component: "destruction-proof",
			Detail: fmt.Sprintf("surviving files after teardown: %v", remaining)}
	}
	if _, err := b.ReadLink(ctx, currentLinkPath(b, appID)); err == nil {
		return events, &BindError{Component: "destruction-proof", Detail: "current link still resolves after teardown"}
	}
	ev("destruction-proven")
	// 7. Retained audit receipt (records only — no secret values exist
	// in this shape by construction).
	rec := Receipt{
		AppID: appID, Operation: "teardown", RelID: relID,
		At:        time.Now().UTC().Format(time.RFC3339),
		PreState:  "deployed:" + relID,
		PostState: "destroyed",
	}
	if prev != nil {
		rec.Target = prev.Target
		rec.SpecDigest = prev.SpecDigest
		rec.BundleDigest = prev.BundleDigest
	}
	if _, err := WriteReceipt(opts.Workspace, rec); err != nil {
		return events, fmt.Errorf("teardown step receipt: %w", err)
	}
	ev("receipt-retained")
	return events, nil
}

// collectFiles lists every file under root (recursive). Backend
// ListDir semantics differ (file vs empty dir), so leaf detection
// uses DigestFile success (file) vs error (directory).
func collectFiles(ctx context.Context, b Releaser, root string) ([]string, error) {
	var out []string
	var walk func(dir string) error
	walk = func(dir string) error {
		entries, err := b.ListDir(ctx, dir)
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				return nil // positively absent dir: nothing under it
			}
			return fmt.Errorf("deploy: list %s: %w", dir, err)
		}
		sort.Strings(entries)
		for _, name := range entries {
			p := path.Join(dir, name)
			if _, err := b.DigestFile(ctx, p); err == nil {
				out = append(out, p)
				continue
			}
			if err := walk(p); err != nil {
				return err
			}
		}
		return nil
	}
	if err := walk(root); err != nil {
		return nil, err
	}
	sort.Strings(out)
	return out, nil
}

func deleteTree(ctx context.Context, b Releaser, dir string) error {
	files, err := collectFiles(ctx, b, dir)
	if err != nil {
		return err
	}
	for _, f := range files {
		if err := b.Remove(ctx, f); err != nil {
			return err
		}
	}
	// Empty-dir removal: not-found is fine (file-only backends have
	// no dir entries); any other failure propagates — teardown must
	// not claim a clean tree over a removal it knows failed (P1-c).
	if err := b.Remove(ctx, dir); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("deploy: remove dir %s: %w", dir, err)
	}
	return nil
}
