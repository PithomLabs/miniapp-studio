// Package deploy is the trusted deployment broker (S7): it packages
// the approved local workspace, verifies and consumes the approval
// exactly once, and performs Hearth-model releases (immutable,
// verified, atomic, serialized, health-gated) through a SpriteManager.
//
// Only the broker calls SpriteManager mutating methods. Agents reach
// deployment solely through `app deploy-request`, which the broker
// executes after owner and approval checks. Live sprites additionally
// require an interactive owner terminal; rehearsals run against the
// exported SpriteDouble.
package deploy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"github.com/PithomLabs/miniapp-studio/admit"
	"github.com/PithomLabs/miniapp-studio/secretspan"
	"github.com/PithomLabs/miniapp-studio/spec"
)

// BuilderVersion pins the bundle format. Records carry it; a format
// change must bump it so old bundles never validate as new.
const BuilderVersion = "studio-bundle/v1"

// Shipped files, relative to the workspace root. miniappspec.json is
// required; the rest ship when present. Approval records, owner
// identity, and session state never ship: they are local authority
// artifacts the execution plane must not see.
var shippedFiles = []string{"miniappspec.json", "intent.md"}

// Manifest describes one bundle deterministically: sorted files with
// sha256 digests, the spec digest, and builder identity.
type Manifest struct {
	Builder string            `json:"builder"`
	Files   map[string]string `json:"files"`
	Spec    string            `json:"specDigest"`
}

// Bundle is a built, shippable release.
type Bundle struct {
	Manifest Manifest
	Digest   string // sha256 hex of the canonical manifest
	RelID    string // <gitshort|nogit>-<digest12>
	Files    map[string][]byte
}

// Build packages the workspace. It reads the live filesystem —
// including uncommitted and untracked files — and assumes nothing
// about GitHub. Git contributes an opportunistic short SHA only;
// nogit workspaces release identically.
func Build(workspace string) (*Bundle, error) {
	files := map[string][]byte{}
	digests := map[string]string{}
	for _, name := range shippedFiles {
		raw, err := spec.ReadSpecFile(filepath.Join(workspace, name))
		if err != nil {
			var tl *spec.TooLargeError
			if errors.As(err, &tl) {
				return nil, fmt.Errorf("deploy: %s: %w", name, err)
			}
			if os.IsNotExist(err) && name != "miniappspec.json" {
				continue
			}
			return nil, fmt.Errorf("deploy: read %s: %w", name, err)
		}
		// P2-6: nothing credential-shaped ships, ever. Spec field
		// names are validated elsewhere; this scans raw values of
		// every shipped file (intent text has no other scanner).
		if secretspan.MatchSecretSpan(string(raw)) {
			return nil, fmt.Errorf("deploy: %s contains credential-shaped content; remove it before shipping (values never print)", name)
		}
		files[name] = raw
		sum := sha256.Sum256(raw)
		digests[name] = hex.EncodeToString(sum[:])
	}
	// H1 Go workspaces: ship the manifest, the recorded admission
	// snapshot, and every main-module closure file's bytes, so the
	// execution plane rebuilds from the SHIPPED bundle plus the
	// recorded config and recomputes the digest (mismatch refuses).
	// External dependency bytes are NOT shipped: the plane
	// re-resolves them from the shipped go.mod/go.sum pins.
	if err := shipGoSnapshot(workspace, files, digests); err != nil {
		return nil, err
	}
	specRaw := files["miniappspec.json"]
	specSum := sha256.Sum256(specRaw)
	manifest := Manifest{
		Builder: BuilderVersion,
		Files:   digests,
		Spec:    hex.EncodeToString(specSum[:]),
	}
	canonical, err := json.Marshal(manifest)
	if err != nil {
		return nil, fmt.Errorf("deploy: manifest: %w", err)
	}
	sum := sha256.Sum256(canonical)
	digest := hex.EncodeToString(sum[:])
	return &Bundle{
		Manifest: manifest,
		Digest:   digest,
		RelID:    gitShort(workspace) + "-" + digest[:12],
		Files:    files,
	}, nil
}

// shipGoSnapshot extends the bundle for Go Miniapp workspaces (H1):
// the manifest, the recorded admission snapshot, go.mod/go.sum, and
// every main-module closure file's bytes. Spec-only workspaces (no
// miniapp.json) ship exactly as before. Every shipped byte is
// size-bounded and credential-scanned like the existing set; each
// source file's hash is re-verified against the recorded closure
// (live workspace drift between approval and build refuses).
func shipGoSnapshot(workspace string, files map[string][]byte, digests map[string]string) error {
	manifestRaw, err := spec.ReadSpecFile(filepath.Join(workspace, "miniapp.json"))
	if err != nil {
		if os.IsNotExist(err) {
			return nil // spec-only workspace: unchanged behavior
		}
		var tl *spec.TooLargeError
		if errors.As(err, &tl) {
			return fmt.Errorf("deploy: miniapp.json: %w", err)
		}
		return fmt.Errorf("deploy: read miniapp.json: %w", err)
	}
	rec, err := admit.ReadValidation(workspace)
	if err != nil {
		return fmt.Errorf("deploy: Go workspace without validation: %w", err)
	}
	ship := func(name string, raw []byte) error {
		if secretspan.MatchSecretSpan(string(raw)) {
			return fmt.Errorf("deploy: %s contains credential-shaped content; remove it before shipping (values never print)", name)
		}
		files[name] = raw
		sum := sha256.Sum256(raw)
		digests[name] = hex.EncodeToString(sum[:])
		return nil
	}
	if err := ship("miniapp.json", manifestRaw); err != nil {
		return err
	}
	admissionRaw, err := spec.ReadSpecFile(filepath.Join(workspace, ".studio", "validation.json"))
	if err != nil {
		return fmt.Errorf("deploy: read validation record: %w", err)
	}
	if err := ship("admission.json", admissionRaw); err != nil {
		return err
	}
	gomodRaw, err := spec.ReadSpecFile(filepath.Join(workspace, "go.mod"))
	if err != nil {
		return fmt.Errorf("deploy: read go.mod: %w", err)
	}
	if err := ship("go.mod", gomodRaw); err != nil {
		return err
	}
	if gosumRaw, err := spec.ReadSpecFile(filepath.Join(workspace, "go.sum")); err == nil {
		if err := ship("go.sum", gosumRaw); err != nil {
			return err
		}
	} else if !os.IsNotExist(err) {
		var tl *spec.TooLargeError
		if errors.As(err, &tl) {
			return fmt.Errorf("deploy: go.sum: %w", err)
		}
		return fmt.Errorf("deploy: read go.sum: %w", err)
	}
	want := map[string]string{}
	for _, f := range rec.Files {
		want[f.Path] = f.SHA256
	}
	for _, f := range rec.TestFiles {
		want[f.Path] = f.SHA256
	}
	names := make([]string, 0, len(want))
	for name := range want {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		if strings.HasPrefix(name, "external:") {
			continue // plane re-resolves pinned deps from go.mod/go.sum
		}
		if name != filepath.Clean(name) || strings.HasPrefix(name, "..") || filepath.IsAbs(name) {
			return fmt.Errorf("deploy: closure path %q escapes the workspace", name)
		}
		switch name {
		case "miniappspec.json", "intent.md", "miniapp.json", "admission.json", "go.mod", "go.sum":
			return fmt.Errorf("deploy: closure file %q collides with a reserved bundle name", name)
		}
		raw, err := spec.ReadSpecFile(filepath.Join(workspace, name))
		if err != nil {
			return fmt.Errorf("deploy: read %s: %w", name, err)
		}
		sum := sha256.Sum256(raw)
		if hex.EncodeToString(sum[:]) != want[name] {
			return fmt.Errorf("deploy: %s drifted since validate (re-validate before shipping)", name)
		}
		if err := ship(name, raw); err != nil {
			return err
		}
	}
	return nil
}

// ManifestBytes returns the canonical manifest encoding.
func (b *Bundle) ManifestBytes() []byte {
	raw, _ := json.Marshal(b.Manifest)
	return raw
}

// SortedNames lists bundle files deterministically.
func (b *Bundle) SortedNames() []string {
	names := make([]string, 0, len(b.Files))
	for name := range b.Files {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// gitShort returns the workspace git HEAD short SHA, or "nogit" when
// git is absent, fails, or the workspace is not a checkout. Local git
// only; no network, no GitHub assumption.
func gitShort(workspace string) string {
	cmd := exec.Command("git", "rev-parse", "--short=12", "HEAD")
	cmd.Dir = workspace
	out, err := cmd.Output()
	if err != nil {
		return "nogit"
	}
	short := strings.TrimSpace(string(out))
	if short == "" {
		return "nogit"
	}
	for _, r := range short {
		if (r < '0' || r > '9') && (r < 'a' || r > 'f') {
			return "nogit"
		}
	}
	return short
}
