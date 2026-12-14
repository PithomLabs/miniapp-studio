package admit

// Framework release identity: the exact module identities of the Miniapp
// Studio root and nested modules at one release.
//
// Trust chain (no self-referential checksum):
//  1. The operator supplies the expected ROOT module version+sum (independent
//     anchor). The Go toolchain verifies the root module content against it.
//  2. The authenticated root module ships modules.lock pinning the NESTED
//     modules (a root archive cannot contain its own checksum, so the root
//     entry there carries no sum).
//  3. Every framework module in the application graph must match the merged
//     lock with no local replacement.
//  4. The admission binary checks its own build metadata against the same
//     merged lock, so checker and checked identity cannot diverge.

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"
)

// ModulesLockFile is the shipped lock name inside the framework root module.
const ModulesLockFile = "modules.lock"

// FrameworkModule is one pinned module identity.
type FrameworkModule struct {
	Path    string `json:"path"`
	Version string `json:"version"`
	Sum     string `json:"sum,omitempty"`
	Tag     string `json:"tag,omitempty"`
}

// ModulesLock is a framework release manifest.
type ModulesLock struct {
	Format  int               `json:"format"`
	Release string            `json:"release"`
	Modules []FrameworkModule `json:"modules"`
}

// releaseIdentity is the merged, indexed contract enforced by admission.
type releaseIdentity struct {
	release string
	modules map[string]FrameworkModule
}

func (r releaseIdentity) empty() bool { return len(r.modules) == 0 }

// parseModulesLock decodes and validates one lock.
func parseModulesLock(raw []byte) (ModulesLock, error) {
	var l ModulesLock
	if err := json.Unmarshal(raw, &l); err != nil {
		return l, fmt.Errorf("admit: modules.lock: %w", err)
	}
	if err := validateLockShape(l, true); err != nil {
		return l, err
	}
	return l, nil
}

// validateLockShape checks format, known module paths and uniqueness. Nested
// checksums are required for a shipped lock; an operator anchor may pin only
// the root (the shipped lock supplies nested sums).
func validateLockShape(l ModulesLock, requireNestedSums bool) error {
	if l.Format != 1 {
		return fmt.Errorf("admit: modules.lock: unsupported format %d", l.Format)
	}
	if len(l.Modules) == 0 {
		return fmt.Errorf("admit: modules.lock: no modules")
	}
	seen := map[string]bool{}
	for _, m := range l.Modules {
		if _, ok := frameworkModuleDirs[m.Path]; !ok {
			return fmt.Errorf("admit: modules.lock: unknown framework module %q", m.Path)
		}
		if m.Version == "" {
			return fmt.Errorf("admit: modules.lock: %s needs a version", m.Path)
		}
		// The root entry may omit its sum (a module archive cannot contain
		// its own checksum); the operator anchor supplies it separately.
		if m.Sum == "" && m.Path != frameworkModule && requireNestedSums {
			return fmt.Errorf("admit: modules.lock: %s needs a checksum", m.Path)
		}
		if seen[m.Path] {
			return fmt.Errorf("admit: modules.lock: duplicate module %q", m.Path)
		}
		seen[m.Path] = true
	}
	return nil
}

// indexOperatorLock validates the operator anchor and indexes it.
func indexOperatorLock(l ModulesLock) (map[string]FrameworkModule, error) {
	if err := validateLockShape(l, false); err != nil {
		return nil, err
	}
	out := map[string]FrameworkModule{}
	for _, m := range l.Modules {
		out[m.Path] = m
	}
	return out, nil
}

// mergeLocks applies the operator lock to the shipped lock. The operator lock
// is the independent anchor: it MUST supply the root module sum, may tighten any
// entry, and may never weaken or contradict a shipped entry (conflict = fail
// closed).
func mergeLocks(shipped, operator ModulesLock) (releaseIdentity, error) {
	out := releaseIdentity{release: shipped.Release, modules: map[string]FrameworkModule{}}
	for _, m := range shipped.Modules {
		out.modules[m.Path] = m
	}
	if len(operator.Modules) == 0 {
		return out, fmt.Errorf("admit: framework release: operator lock required (independent root checksum anchor)")
	}
	for _, om := range operator.Modules {
		sm, ok := out.modules[om.Path]
		if !ok {
			return out, fmt.Errorf("admit: framework release: operator pins %q which the shipped lock does not contain", om.Path)
		}
		if om.Version != "" && om.Version != sm.Version {
			return out, fmt.Errorf("admit: framework release: operator version %q for %s contradicts shipped %q", om.Version, om.Path, sm.Version)
		}
		if om.Sum != "" {
			if sm.Sum != "" && om.Sum != sm.Sum {
				return out, fmt.Errorf("admit: framework release: operator checksum for %s contradicts shipped lock", om.Path)
			}
			sm.Sum = om.Sum
		}
		out.modules[om.Path] = sm
	}
	if root := out.modules[frameworkModule]; root.Sum == "" {
		return out, fmt.Errorf("admit: framework release: the operator lock must pin the root module checksum (independent anchor)")
	}
	for path, m := range out.modules {
		if m.Sum == "" {
			return out, fmt.Errorf("admit: framework release: no checksum for %s", path)
		}
	}
	return out, nil
}

// loadReleaseIdentity reads the shipped lock from the resolved root module
// directory and merges the operator lock. Both are required in release mode.
func loadReleaseIdentity(rootDir string, operator ModulesLock) (releaseIdentity, error) {
	if rootDir == "" {
		return releaseIdentity{}, fmt.Errorf("admit: framework release: root module directory unresolved")
	}
	raw, err := os.ReadFile(filepath.Join(rootDir, ModulesLockFile))
	if err != nil {
		return releaseIdentity{}, fmt.Errorf("admit: framework release: shipped %s unreadable: %w", ModulesLockFile, err)
	}
	shipped, err := parseModulesLock(raw)
	if err != nil {
		return releaseIdentity{}, err
	}
	return mergeLocks(shipped, operator)
}

// verifySelfBinding compares the admission binary's own build metadata with the
// merged release identity: every framework module in the binary must be the
// locked version+sum with no local replacement, and the root must be present.
// Debug binaries carrying "(devel)" or a replace fail closed.
func verifySelfBinding(deps []selfModule, rel releaseIdentity) error {
	seenRoot := false
	for _, d := range deps {
		if _, ok := frameworkModuleDirs[d.Path]; !ok {
			continue
		}
		want, ok := rel.modules[d.Path]
		if !ok {
			return fmt.Errorf("admit: self-binding: binary carries unpinned framework module %s", d.Path)
		}
		if d.Replace != "" {
			return fmt.Errorf("admit: self-binding: %s is locally replaced (%s)", d.Path, d.Replace)
		}
		if d.Version != want.Version || d.Sum != want.Sum {
			return fmt.Errorf("admit: self-binding: %s is %s %s, lock pins %s %s", d.Path, d.Version, d.Sum, want.Version, want.Sum)
		}
		if d.Path == frameworkModule {
			seenRoot = true
		}
	}
	if !seenRoot {
		return fmt.Errorf("admit: self-binding: binary does not carry the pinned framework root")
	}
	return nil
}

// selfModule is the build-metadata subset (injected for tests).
type selfModule struct {
	Path    string
	Version string
	Sum     string
	Replace string
}

// frameworkOwnedRelease accepts only the exact locked module identity with no
// local replacement.
func frameworkOwnedRelease(p depPackage, rel releaseIdentity) bool {
	if p.Module == nil || rel.empty() {
		return false
	}
	want, ok := rel.modules[p.Module.Path]
	if !ok {
		return false
	}
	if p.Module.Replace != nil {
		return false
	}
	return p.Module.Version == want.Version && p.Module.Sum == want.Sum
}

// readBuildInfo is the admission binary's own module metadata (injected in
// tests). Any framework module it carries must match the merged release lock.
var readBuildInfo = func() []selfModule {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return nil
	}
	var out []selfModule
	for _, d := range info.Deps {
		sm := selfModule{Path: d.Path, Version: d.Version, Sum: d.Sum}
		if d.Replace != nil {
			sm.Replace = d.Replace.Path
			if d.Replace.Version != "" {
				sm.Version = d.Replace.Version
			}
		}
		out = append(out, sm)
	}
	if info.Main.Path != "" {
		out = append(out, selfModule{Path: info.Main.Path, Version: info.Main.Version, Sum: info.Main.Sum})
	}
	return out
}
