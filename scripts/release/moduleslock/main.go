// Command moduleslock generates the framework release lock: the exact nested
// Go module identities and checksums of one Miniapp Studio release.
//
// The lock is shipped inside the ROOT module. It never contains the root
// module's own checksum: a module archive cannot authenticate itself. The
// independent operator lock supplies the root identity externally.
//
// Sums follow Go's canonical rules: the module ZIP is produced with
// golang.org/x/mod/zip and hashed with dirhash (h1:), exactly what the go
// command verifies against a published tag. Generation is deterministic and
// independently verifiable (see -verify and the package test).
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"golang.org/x/mod/modfile"
	"golang.org/x/mod/module"
	"golang.org/x/mod/sumdb/dirhash"
	"golang.org/x/mod/zip"
)

// RootModule is the Miniapp Studio root module path.
const RootModule = "github.com/PithomLabs/miniapp-studio"

// Lock is the shipped release manifest.
type Lock struct {
	Format  int     `json:"format"`
	Release string  `json:"release"`
	Modules []Entry `json:"modules"`
}

// Entry is one pinned module identity.
type Entry struct {
	Path    string `json:"path"`
	Version string `json:"version"`
	Sum     string `json:"sum,omitempty"`
	Tag     string `json:"tag"`
}

// CatalogEntry is one module discovered from the repository.
type CatalogEntry struct {
	Path string
	Dir  string
}

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "moduleslock:", err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("moduleslock", flag.ContinueOnError)
	root := fs.String("root", ".", "repository root")
	release := fs.String("release", "v0.2.1", "release family version (module version for every module)")
	path := fs.String("out", "", "write the lock here (default <root>/modules.lock)")
	verify := fs.Bool("verify", false, "regenerate and compare with the checked-in lock")
	stageProxy := fs.String("stage-proxy", "", "stage the release module family as a file GOPROXY directory (staged pre-publication proof; not official proxy evidence)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	abs, err := filepath.Abs(*root)
	if err != nil {
		return err
	}
	if *stageProxy != "" {
		if *verify {
			return fmt.Errorf("-stage-proxy and -verify are mutually exclusive")
		}
		lock, err := StageProxy(abs, *release, *stageProxy)
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "moduleslock: staged %d modules at %s; nested archive sums match the generated lock\n",
			len(lock.Modules), *stageProxy)
		return nil
	}
	lock, err := Generate(abs, *release)
	if err != nil {
		return err
	}
	raw, err := Marshal(lock)
	if err != nil {
		return err
	}
	target := *path
	if target == "" {
		target = filepath.Join(abs, "modules.lock")
	}
	if *verify {
		existing, err := os.ReadFile(target)
		if err != nil {
			return fmt.Errorf("verify: %w", err)
		}
		if !bytes.Equal(existing, raw) {
			return fmt.Errorf("verify: %s is stale; regenerate with the release:modules-lock target", target)
		}
		fmt.Fprintln(out, "moduleslock: lock is current")
		return nil
	}
	if err := os.WriteFile(target, raw, 0o644); err != nil {
		return err
	}
	fmt.Fprintf(out, "moduleslock: wrote %s (%d modules)\n", target, len(lock.Modules))
	return nil
}

// Marshal renders the lock deterministically.
func Marshal(l Lock) ([]byte, error) {
	raw, err := json.MarshalIndent(l, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(raw, '\n'), nil
}

// StageProxy writes the canonical module archives for one release into
// dir using the file-based Go module proxy layout. It is a staged,
// pre-publication proof only: .info timestamps come from the checked-out
// commit, sumdb records are deliberately absent, and nested archive sums
// are checked against the same canonical lock Generate computes.
func StageProxy(root, release, dir string) (Lock, error) {
	lock, err := Generate(root, release)
	if err != nil {
		return Lock{}, err
	}
	catalog, err := Catalog(root)
	if err != nil {
		return Lock{}, err
	}
	dirs := make(map[string]string, len(catalog))
	for _, m := range catalog {
		dirs[m.Path] = m.Dir
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return Lock{}, err
	}
	existing, err := os.ReadDir(dir)
	if err != nil {
		return Lock{}, err
	}
	if len(existing) != 0 {
		return Lock{}, fmt.Errorf("stage-proxy directory %s is not empty", dir)
	}
	infoTime := proxyTime(root)
	for _, entry := range lock.Modules {
		modDir, ok := dirs[entry.Path]
		if !ok {
			return Lock{}, fmt.Errorf("%s: module directory not in catalog", entry.Path)
		}
		work, cleanup, err := archiveDir(root, entry.Path, modDir)
		if err != nil {
			return Lock{}, fmt.Errorf("%s: %w", entry.Path, err)
		}
		escaped, err := module.EscapePath(entry.Path)
		if err != nil {
			cleanup()
			return Lock{}, fmt.Errorf("%s: %w", entry.Path, err)
		}
		vdir := filepath.Join(dir, filepath.FromSlash(escaped), "@v")
		if err := os.MkdirAll(vdir, 0o755); err != nil {
			cleanup()
			return Lock{}, err
		}
		modRaw, err := os.ReadFile(filepath.Join(modDir, "go.mod"))
		if err != nil {
			cleanup()
			return Lock{}, fmt.Errorf("%s: read go.mod: %w", entry.Path, err)
		}
		if err := os.WriteFile(filepath.Join(vdir, release+".mod"), modRaw, 0o644); err != nil {
			cleanup()
			return Lock{}, err
		}
		infoRaw, err := json.Marshal(struct {
			Version string `json:"Version"`
			Time    string `json:"Time"`
		}{Version: release, Time: infoTime})
		if err != nil {
			cleanup()
			return Lock{}, err
		}
		if err := os.WriteFile(filepath.Join(vdir, release+".info"), append(infoRaw, '\n'), 0o644); err != nil {
			cleanup()
			return Lock{}, err
		}
		if err := os.WriteFile(filepath.Join(vdir, "list"), []byte(release+"\n"), 0o644); err != nil {
			cleanup()
			return Lock{}, err
		}
		zipPath := filepath.Join(vdir, release+".zip")
		zipFile, err := os.Create(zipPath)
		if err != nil {
			cleanup()
			return Lock{}, err
		}
		zipErr := zip.CreateFromDir(zipFile, module.Version{Path: entry.Path, Version: release}, work)
		closeErr := zipFile.Close()
		cleanup()
		if zipErr != nil {
			return Lock{}, fmt.Errorf("%s: create module zip: %w", entry.Path, zipErr)
		}
		if closeErr != nil {
			return Lock{}, fmt.Errorf("%s: close module zip: %w", entry.Path, closeErr)
		}
		sum, err := dirhash.HashZip(zipPath, dirhash.DefaultHash)
		if err != nil {
			return Lock{}, fmt.Errorf("%s: hash staged zip: %w", entry.Path, err)
		}
		if entry.Path == RootModule {
			// The root module is intentionally unchecksummed in the lock; its
			// archive is still staged and will be verified by the consumer's
			// fresh-cache download against .ziphash.
			continue
		}
		if sum != entry.Sum {
			return Lock{}, fmt.Errorf("%s: staged archive sum %s != lock sum %s", entry.Path, sum, entry.Sum)
		}
	}
	return lock, nil
}

func proxyTime(root string) string {
	out, err := exec.Command("git", "-C", root, "log", "-1", "--format=%cI").Output()
	if err == nil {
		if raw := strings.TrimSpace(string(out)); raw != "" {
			if t, parseErr := time.Parse(time.RFC3339, raw); parseErr == nil {
				return t.UTC().Format(time.RFC3339)
			}
		}
	}
	return time.Now().UTC().Format(time.RFC3339)
}

// Catalog discovers the framework module set: the root and its first-level Go
// module directories. Deeper modules are fixtures, templates or plans, not the
// released framework family.
func Catalog(root string) ([]CatalogEntry, error) {
	var out []CatalogEntry
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}
	add := func(dir string) error {
		raw, err := os.ReadFile(filepath.Join(dir, "go.mod"))
		if err != nil {
			return err
		}
		mf, err := modfile.Parse("go.mod", raw, nil)
		if err != nil {
			return fmt.Errorf("%s: %w", dir, err)
		}
		if mf.Module == nil {
			return fmt.Errorf("%s: missing module directive", dir)
		}
		p := mf.Module.Mod.Path
		if p != RootModule && !strings.HasPrefix(p, RootModule+"/") {
			return nil // unrelated module in the tree
		}
		out = append(out, CatalogEntry{Path: p, Dir: dir})
		return nil
	}
	if err := add(root); err != nil {
		return nil, err
	}
	for _, e := range entries {
		if !e.IsDir() || strings.HasPrefix(e.Name(), ".") || e.Name() == "testdata" || e.Name() == "vendor" {
			continue
		}
		dir := filepath.Join(root, e.Name())
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err != nil {
			continue
		}
		if err := add(dir); err != nil {
			return nil, err
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	if len(out) < 2 {
		return nil, fmt.Errorf("module catalog has %d entries; expected the root plus nested modules", len(out))
	}
	return out, nil
}

// Generate builds the lock for one release.
func Generate(root, release string) (Lock, error) {
	if !strings.HasPrefix(release, "v") {
		return Lock{}, fmt.Errorf("release %q must be a Go module version", release)
	}
	catalog, err := Catalog(root)
	if err != nil {
		return Lock{}, err
	}
	lock := Lock{Format: 1, Release: release}
	for _, m := range catalog {
		entry := Entry{Path: m.Path, Version: release}
		if m.Path == RootModule {
			// Never the root's own checksum: authenticated externally.
			entry.Tag = release
			lock.Modules = append(lock.Modules, entry)
			continue
		}
		if !strings.HasPrefix(m.Path, RootModule+"/") {
			return Lock{}, fmt.Errorf("%s is not a nested module of %s", m.Path, RootModule)
		}
		entry.Tag = strings.TrimPrefix(m.Path, RootModule+"/") + "/" + release
		sum, err := ModuleSum(root, m.Path, release, m.Dir)
		if err != nil {
			return Lock{}, fmt.Errorf("%s: %w", m.Path, err)
		}
		entry.Sum = sum
		lock.Modules = append(lock.Modules, entry)
	}
	return lock, nil
}

// ModuleSum computes the canonical h1: checksum of a module directory using
// Go's own module-ZIP construction and dirhash.
//
// For a nested module the go command copies the repository-root LICENSE into
// the archive when the module directory has none (go.dev/ref/mod, "zip files").
// Omitting that produced sums that did not match published archives, so the
// canonical archive layout is reproduced exactly.
func ModuleSum(root, path, version, dir string) (string, error) {
	work, cleanup, err := archiveDir(root, path, dir)
	if err != nil {
		return "", err
	}
	defer cleanup()
	tmp, err := os.CreateTemp("", "moduleslock-*.zip")
	if err != nil {
		return "", err
	}
	name := tmp.Name()
	defer os.Remove(name)
	if err := zip.CreateFromDir(tmp, module.Version{Path: path, Version: version}, work); err != nil {
		tmp.Close()
		return "", err
	}
	if err := tmp.Close(); err != nil {
		return "", err
	}
	return dirhash.HashZip(name, dirhash.DefaultHash)
}

// archiveDir returns the directory whose file set equals the canonical module
// archive: the module directory itself, or a temporary copy carrying the
// repository-root LICENSE when a nested module has none.
//
// License handling matches the go command and fails closed on ambiguity. For
// the nested module: an absent LICENSE is injected from the root, a regular one
// is kept, and an unreadable or non-regular one is an error. For the root:
// absent means no injection, while unreadable or non-regular is an error.
func archiveDir(root, path, dir string) (string, func(), error) {
	noop := func() {}
	if path == RootModule {
		return dir, noop, nil
	}
	info, err := os.Lstat(filepath.Join(dir, "LICENSE"))
	switch {
	case err == nil:
		if !info.Mode().IsRegular() {
			return "", noop, fmt.Errorf("%s/LICENSE exists but is not a regular file (%s); refusing to guess",
				path, info.Mode().Type())
		}
		return dir, noop, nil
	case !errors.Is(err, os.ErrNotExist):
		return "", noop, fmt.Errorf("%s/LICENSE: %w", path, err)
	}

	rootLicense := filepath.Join(root, "LICENSE")
	info, err = os.Lstat(rootLicense)
	switch {
	case errors.Is(err, os.ErrNotExist):
		return dir, noop, nil // nothing to inject
	case err != nil:
		return "", noop, fmt.Errorf("root LICENSE: %w", err)
	case !info.Mode().IsRegular():
		return "", noop, fmt.Errorf("root LICENSE is not a regular file (%s)", info.Mode().Type())
	}
	license, err := os.ReadFile(rootLicense)
	if err != nil {
		return "", noop, fmt.Errorf("root LICENSE: %w", err)
	}
	tmp, err := os.MkdirTemp("", "moduleslock-dir-*")
	if err != nil {
		return "", noop, err
	}
	cleanup := func() { _ = os.RemoveAll(tmp) }
	if err := copyTree(dir, tmp); err != nil {
		cleanup()
		return "", noop, err
	}
	if err := os.WriteFile(filepath.Join(tmp, "LICENSE"), license, 0o644); err != nil {
		cleanup()
		return "", noop, err
	}
	return tmp, cleanup, nil
}

// copyTree copies the regular file content of src into dst.
func copyTree(src, dst string) error {
	return filepath.WalkDir(src, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		if !d.Type().IsRegular() {
			return nil
		}
		raw, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(target, raw, 0o644)
	})
}
