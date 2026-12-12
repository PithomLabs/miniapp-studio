package deploy

// G4-04 deploy binding audit + first-boot verify (V3 §10/§12):
// Deploy places a bundle on a Releaser backend (immutable
// releases/<relid>/ tree + atomic current swap + service ensure).
// VerifyRelease binds the expected identity to actual deployed
// state per component — digest, target, app, role, version,
// grants, spec — refusing on ANY mismatch (named BindError
// component). FirstBootVerify additionally reads the release
// identity through the current link and requires the service to
// report running. Until now the package had primitives only (no
// deploy orchestration, no verifier); this is that missing layer,
// proven on LocalBackend and SpriteDouble. Live backends remain
// behind the existing ErrLiveDisabled consumption gate — Deploy
// itself performs no live provider calls beyond the backend.

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"path"
	"sort"
	"strings"
	"time"
)

// DeployRecord is the release.json identity record written per
// release: the binding surface first-boot verification checks.
type DeployRecord struct {
	RelID        string   `json:"rel_id"`
	AppID        string   `json:"app_id"`
	Owner        string   `json:"owner"`
	Target       string   `json:"target"`
	Role         string   `json:"role"`
	Version      string   `json:"version"`
	BundleDigest string   `json:"bundle_digest"`
	SpecDigest   string   `json:"spec_digest"`
	GrantIDs     []string `json:"grant_ids"`
	// MigState is the ordered migration-state position in the
	// paired rollback set (G4-05 compat window: rollout may
	// advance by at most one step; rollback restores the pair).
	MigState int       `json:"migration_state"`
	At       time.Time `json:"at"`
}

// BindError names the exact identity component that diverged.
type BindError struct {
	Component string
	Detail    string
}

func (e *BindError) Error() string {
	return fmt.Sprintf("deploy: binding refused on %s: %s", e.Component, e.Detail)
}

func releaseDir(b Releaser, relID string) string {
	return path.Join(b.Base(), "releases", relID)
}

func currentLinkPath(b Releaser, appID string) string {
	return path.Join(b.Base(), CurrentLinkFor(appID))
}

// Deploy writes the bundle + manifest + release record + serve
// spec under releases/<relid>/, then ACTIVATES the release
// through the same serialized gate+swap transition as Rollout
// (Prompt33 constraint 2: first deploy also swaps the live
// symlink, so it is gated too — a nil gate fails closed BEFORE
// any write). Files are written sorted (deterministic call
// order for rehearsal doubles).
func Deploy(ctx context.Context, b Releaser, bundle *Bundle, rec DeployRecord, serve ServeSpec, gate *CallbackGate) error {
	if gate == nil {
		return &BindError{Component: "gate", Detail: "callback gate is required for deploy activation (first deploy swaps the live symlink; nil gate fails closed before any write)"}
	}
	expectedEpoch := gate.Epoch()
	if err := writeReleaseTree(ctx, b, bundle, rec, serve); err != nil {
		return err
	}
	if err := switchWithGate(ctx, b, rec.AppID, &rec, nil, gate, expectedEpoch); err != nil {
		return err
	}
	return b.EnsureService(ctx, ServiceName(rec.AppID), serve.Entry, serve.Port)
}

// writeReleaseTree validates bundle/record binding and writes the
// immutable release tree WITHOUT swapping current or ensuring the
// service (rollout phases in deploy/rollout.go sequence these).
func writeReleaseTree(ctx context.Context, b Releaser, bundle *Bundle, rec DeployRecord, serve ServeSpec) error {
	if bundle == nil {
		return &BindError{Component: "bundle", Detail: "nil bundle"}
	}
	if rec.RelID != bundle.RelID {
		return &BindError{Component: "target", Detail: fmt.Sprintf("record rel_id %q != bundle rel_id %q", rec.RelID, bundle.RelID)}
	}
	if rec.BundleDigest != bundle.Digest {
		return &BindError{Component: "digest", Detail: fmt.Sprintf("record bundle digest %q != built digest %q", rec.BundleDigest, bundle.Digest)}
	}
	if !validDeployTarget(rec.Target) {
		return &BindError{Component: "target", Detail: fmt.Sprintf("record target %q is empty/whitespace/unknown (supported: sprite|machine|local); refusing to deploy an unidentified target", rec.Target)}
	}
	dir := releaseDir(b, bundle.RelID)
	if err := b.MkdirAll(ctx, dir); err != nil {
		return err
	}
	names := make([]string, 0, len(bundle.Files))
	for name := range bundle.Files {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		p := path.Join(dir, name)
		if parent := path.Dir(p); parent != dir {
			if err := b.MkdirAll(ctx, parent); err != nil {
				return err
			}
		}
		if err := b.WriteFile(ctx, p, bundle.Files[name]); err != nil {
			return err
		}
	}
	if err := b.WriteFile(ctx, path.Join(dir, manifestFile), bundle.ManifestBytes()); err != nil {
		return err
	}
	recBytes, err := json.Marshal(rec)
	if err != nil {
		return err
	}
	if err := b.WriteFile(ctx, path.Join(dir, releaseFile), recBytes); err != nil {
		return err
	}
	serveBytes, err := json.Marshal(serve)
	if err != nil {
		return err
	}
	if err := b.WriteFile(ctx, path.Join(dir, serveFile), serveBytes); err != nil {
		return err
	}
	return nil
}

// validDeployTarget is the canonical deployment-target vocabulary
// (admit TargetSprite/TargetMachine/TargetLocal spellings).
// Whitespace, casing, and unknown values are NOT normalized into
// validity — they are refused (Prompt33/P1-a).
func validDeployTarget(s string) bool {
	switch s {
	case "sprite", "machine", "local":
		return true
	}
	return false
}

func normDigest(s string) string {
	return strings.TrimPrefix(strings.TrimSpace(s), "sha256:")
}

func sameStringSet(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	ma := map[string]int{}
	for _, x := range a {
		ma[x]++
	}
	for _, x := range b {
		ma[x]--
		if ma[x] < 0 {
			return false
		}
	}
	return true
}

// VerifyRelease audits the deployed state under current-<app>
// against want, component by component. Any divergence returns a
// *BindError naming the component (target, app, role, version,
// grants, spec, digest); read failures surface as-is.
func VerifyRelease(ctx context.Context, b Releaser, appID string, want DeployRecord) error {
	link := currentLinkPath(b, appID)
	target, err := b.ReadLink(ctx, link)
	if err != nil {
		return err
	}
	if !strings.HasSuffix(target, "/releases/"+want.RelID) && target != path.Join("releases", want.RelID) {
		return &BindError{Component: "target", Detail: fmt.Sprintf("current link -> %q, want releases/%s", target, want.RelID)}
	}
	return verifyRecordAt(ctx, b, appID, want, releaseDir(b, want.RelID))
}

// verifyRecordAt audits one release directory (record + manifest +
// per-file digests) without the current-link target check.
func verifyRecordAt(ctx context.Context, b Releaser, appID string, want DeployRecord, dir string) error {
	raw, err := b.ReadFile(ctx, path.Join(dir, releaseFile))
	if err != nil {
		return err
	}
	var got DeployRecord
	if err := json.Unmarshal(raw, &got); err != nil {
		return &BindError{Component: "release-record", Detail: fmt.Sprintf("release.json unparsable: %v", err)}
	}
	if got.AppID != appID || got.AppID != want.AppID {
		return &BindError{Component: "app", Detail: fmt.Sprintf("release app_id %q, want %q", got.AppID, want.AppID)}
	}
	if !validDeployTarget(got.Target) {
		return &BindError{Component: "target", Detail: fmt.Sprintf("stored release target %q is empty/whitespace/unknown (supported: sprite|machine|local); absent target is not a verified identity", got.Target)}
	}
	if !validDeployTarget(want.Target) {
		return &BindError{Component: "target", Detail: fmt.Sprintf("expected target %q is empty/whitespace/unknown (supported: sprite|machine|local)", want.Target)}
	}
	if got.Target != want.Target {
		return &BindError{Component: "target", Detail: fmt.Sprintf("release target %q, want %q (deployment target is part of release identity)", got.Target, want.Target)}
	}
	if got.Role != want.Role {
		return &BindError{Component: "role", Detail: fmt.Sprintf("release role %q, want %q", got.Role, want.Role)}
	}
	if got.Version != want.Version {
		return &BindError{Component: "version", Detail: fmt.Sprintf("release version %q, want %q", got.Version, want.Version)}
	}
	if !sameStringSet(got.GrantIDs, want.GrantIDs) {
		return &BindError{Component: "grants", Detail: fmt.Sprintf("release grant_ids %v, want %v", got.GrantIDs, want.GrantIDs)}
	}
	if normDigest(got.SpecDigest) != normDigest(want.SpecDigest) {
		return &BindError{Component: "spec", Detail: fmt.Sprintf("release spec digest %q, want %q", got.SpecDigest, want.SpecDigest)}
	}
	if normDigest(got.BundleDigest) != normDigest(want.BundleDigest) {
		return &BindError{Component: "digest", Detail: fmt.Sprintf("release bundle digest %q, want %q", got.BundleDigest, want.BundleDigest)}
	}
	// Bundle manifest + per-file digests vs actual backend bytes.
	mraw, err := b.ReadFile(ctx, path.Join(dir, manifestFile))
	if err != nil {
		return err
	}
	var man Manifest
	if err := json.Unmarshal(mraw, &man); err != nil {
		return &BindError{Component: "digest", Detail: fmt.Sprintf("manifest.json unparsable: %v", err)}
	}
	msum := sha256.Sum256(mraw)
	if hex.EncodeToString(msum[:]) != normDigest(want.BundleDigest) {
		return &BindError{Component: "digest", Detail: "manifest bytes hash mismatch vs expected bundle digest"}
	}
	names := make([]string, 0, len(man.Files))
	for name := range man.Files {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		d, err := b.DigestFile(ctx, path.Join(dir, name))
		if err != nil {
			return err
		}
		if normDigest(d) != normDigest(man.Files[name]) {
			return &BindError{Component: "digest", Detail: fmt.Sprintf("file %s digest %q != manifest %q", name, d, man.Files[name])}
		}
	}
	return nil
}

// FirstBootVerify runs the full binding audit and then proves the
// boot identity through the current link: release.json must be
// readable via current-<app> and name the same release, and the
// service must report running. Any divergence refuses boot
// acceptance with a named component.
func FirstBootVerify(ctx context.Context, b Releaser, appID string, want DeployRecord) error {
	if err := VerifyRelease(ctx, b, appID, want); err != nil {
		return err
	}
	raw, err := b.ReadFile(ctx, path.Join(currentLinkPath(b, appID), releaseFile))
	if err != nil {
		return &BindError{Component: "boot-identity", Detail: fmt.Sprintf("release.json unreadable through current link: %v", err)}
	}
	var got DeployRecord
	if err := json.Unmarshal(raw, &got); err != nil {
		return &BindError{Component: "boot-identity", Detail: fmt.Sprintf("boot release.json unparsable: %v", err)}
	}
	if got.RelID != want.RelID || got.AppID != want.AppID {
		return &BindError{Component: "boot-identity", Detail: fmt.Sprintf("boot identity %s/%s, want %s/%s", got.AppID, got.RelID, want.AppID, want.RelID)}
	}
	st, err := b.ServiceStatus(ctx, ServiceName(appID))
	if err != nil {
		return err
	}
	if st != "running" {
		return &BindError{Component: "service", Detail: fmt.Sprintf("service status %q, want running", st)}
	}
	return nil
}
