package main

// Versioned local toolkit distribution (W2/NSP-02): `studio
// setup --install DIR` copies pinned, verifiable artifacts
// (SDK module, skills catalog, templates, frozen v3 contract
// doc, validator catalogue) plus a digest manifest into
// DIR/studio-toolkit-<contract>/; `studio doctor --toolkit
// DIR` re-verifies digests + version compatibility. Read-only
// sources (repo checkout root); the bundle never writes back.
// No network, no credentials, no registry.

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/PithomLabs/miniapp-studio/admit"
	"github.com/PithomLabs/miniapp-studio/mcp"
)

// validatorCatalogue names the static validators whose
// versions the bundle pins. Parity with admit.Verify's
// emitted names is enforced by TestToolkitValidatorCatalogueParity.
var validatorCatalogue = []string{"v3-admission", "derived-match"}

// toolkitSources maps bundle-relative target dirs to checkout
// source dirs (read from the Studio checkout root).
var toolkitSources = []struct{ target, source string }{
	{"sdk", "sdk"},
	{"skills/catalog", "skills/catalog"},
	{"templates", "templates"},
}

// toolkitFiles are single-file pins: bundle path <- checkout path.
var toolkitFiles = []struct{ target, source string }{
	{"contracts/interface_consolidated_v3.md", "plans/api/interface_consolidated_v3.md"},
}

// skillMeta is one cataloged skill's pinned identity.
type skillMeta struct {
	Version string `json:"version"`
	Digest  string `json:"digest"`
}

// toolkitManifest is the bundle's integrity + version record.
type toolkitManifest struct {
	Contract   string               `json:"contract"`
	Admit      string               `json:"admit"`
	Validators []string             `json:"validators"`
	Files      map[string]string    `json:"files"`
	Skills     map[string]skillMeta `json:"skills"`
	CreatedAt  string               `json:"created_at"`
}

// bundleDirName derives the versioned install dir name from
// the frozen contract version (filesystem-safe).
func bundleDirName() string {
	return "studio-toolkit-" + strings.ReplaceAll(mcp.FrameworkContractVersion, "/", "-")
}

// installToolkit installs a fresh versioned bundle under dir.
// Sources resolve relative to the working directory: run from
// the Studio checkout root (same precondition as status and
// doctor). It refuses when the version dir already exists
// (reinstalls never silently overwrite) and self-verifies
// after writing.
func installToolkit(dir string) (string, error) {
	root := filepath.Join(dir, bundleDirName())
	if _, err := os.Stat(root); err == nil {
		return "", fmt.Errorf("toolkit: %s exists (versioned dir; remove it to reinstall)", root)
	}
	for _, s := range toolkitSources {
		if err := copyTree(filepath.Join(root, s.target), s.source); err != nil {
			return "", fmt.Errorf("toolkit: %s: %w", s.source, err)
		}
	}
	for _, f := range toolkitFiles {
		dst := filepath.Join(root, f.target)
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return "", err
		}
		raw, err := os.ReadFile(f.source)
		if err != nil {
			return "", fmt.Errorf("toolkit: %s: %w", f.source, err)
		}
		if err := os.WriteFile(dst, raw, 0o644); err != nil {
			return "", err
		}
	}
	// Agent-ready capability contract (descriptive). Generated from the
	// framework authorities already installed in the bundle; its digest
	// is covered by the manifest file map, so verifyToolkit detects
	// tampering without a second verification mechanism.
	c, err := buildAgentContract("", filepath.Join(root, "skills", "catalog"))
	if err != nil {
		return "", fmt.Errorf("toolkit: agent contract: %w", err)
	}
	craw, err := c.MarshalCanonical()
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(root, "capabilities.json"), craw, 0o644); err != nil {
		return "", err
	}
	man, err := buildManifest(root)
	if err != nil {
		return "", err
	}
	raw, err := json.MarshalIndent(man, "", "  ")
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(root, "manifest.json"), raw, 0o644); err != nil {
		return "", err
	}
	if err := verifyToolkit(root); err != nil {
		return "", fmt.Errorf("toolkit: fresh install fails self-verify: %w", err)
	}
	return root, nil
}

// buildManifest digests every installed file and records
// skill identities + the validator catalogue.
func buildManifest(root string) (toolkitManifest, error) {
	man := toolkitManifest{
		Contract:   mcp.FrameworkContractVersion,
		Admit:      admit.AdmitVersion,
		Validators: append([]string{}, validatorCatalogue...),
		Files:      map[string]string{},
		Skills:     map[string]skillMeta{},
		CreatedAt:  time.Now().UTC().Format(time.RFC3339),
	}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		if rel == "manifest.json" {
			return nil
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		sum := sha256.Sum256(raw)
		man.Files[rel] = "sha256:" + hex.EncodeToString(sum[:])
		return nil
	})
	if err != nil {
		return man, err
	}
	catDir := filepath.Join(root, "skills", "catalog")
	entries, err := os.ReadDir(catDir)
	if err != nil {
		return man, err
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(catDir, e.Name(), "skill.json"))
		if err != nil {
			return man, fmt.Errorf("toolkit: skill %s: %w", e.Name(), err)
		}
		var meta struct {
			Version      string `json:"version"`
			FrameworkMin string `json:"framework_min"`
		}
		if err := json.Unmarshal(raw, &meta); err != nil {
			return man, fmt.Errorf("toolkit: skill %s: %w", e.Name(), err)
		}
		if meta.FrameworkMin != "" && meta.FrameworkMin != mcp.FrameworkContractVersion {
			return man, fmt.Errorf("toolkit: skill %s needs %s (bundle pins %s)",
				e.Name(), meta.FrameworkMin, mcp.FrameworkContractVersion)
		}
		sum := sha256.Sum256(raw)
		man.Skills[e.Name()] = skillMeta{Version: meta.Version, Digest: "sha256:" + hex.EncodeToString(sum[:])}
	}
	if len(man.Skills) == 0 {
		return man, fmt.Errorf("toolkit: no skills installed (vacuous bundle)")
	}
	return man, nil
}

// toolkitVersionError reports bundle/binary version skew. It is
// a distinct type (not a string match) so callers can refuse
// with skew-specific typing; Error() keeps the W2 message.
type toolkitVersionError struct {
	what string
	want string
	got  string
}

func (e *toolkitVersionError) Error() string {
	return fmt.Sprintf("toolkit: %s %s != binary %s", e.what, e.got, e.want)
}

// verifyToolkit re-checks a bundle: manifest present, versions
// match this binary, every file digest matches. Version
// mismatches return *toolkitVersionError; other failures are
// plain errors. All errors name the failing file or version.
func verifyToolkit(root string) error {
	raw, err := os.ReadFile(filepath.Join(root, "manifest.json"))
	if err != nil {
		return fmt.Errorf("toolkit: %s: %w", root, err)
	}
	var man toolkitManifest
	if err := json.Unmarshal(raw, &man); err != nil {
		return fmt.Errorf("toolkit: manifest corrupt: %w", err)
	}
	if man.Contract != mcp.FrameworkContractVersion {
		return &toolkitVersionError{what: "contract", want: mcp.FrameworkContractVersion, got: man.Contract}
	}
	if man.Admit != admit.AdmitVersion {
		return &toolkitVersionError{what: "admit", want: admit.AdmitVersion, got: man.Admit}
	}
	for rel, want := range man.Files {
		got, err := os.ReadFile(filepath.Join(root, rel))
		if err != nil {
			return fmt.Errorf("toolkit: %s: %v", rel, err)
		}
		sum := sha256.Sum256(got)
		if "sha256:"+hex.EncodeToString(sum[:]) != want {
			return fmt.Errorf("toolkit: %s digest mismatch (tampered or corrupt)", rel)
		}
	}
	return nil
}

// doctorToolkitCheck is the doctor --toolkit implementation:
// presence + integrity + version compatibility in one verdict.
func doctorToolkitCheck(dir string) error {
	if err := verifyToolkit(dir); err != nil {
		return err
	}
	return nil
}

// copyTree copies src dir to dst (fresh dirs, 0644 files).
func copyTree(dst, src string) error {
	return filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, raw, 0o644)
	})
}
