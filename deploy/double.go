package deploy

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strings"
	"sync"

	"github.com/PithomLabs/miniapp-studio/spec"
)

// SpriteDouble is an exported in-memory Releaser for rehearsal: it
// behaves like a cooperative sprite (files, symlinks, services) and
// supports scripted faults for negative tests. S8 E2E reuses it;
// live runs use SpriteBackend instead.
type SpriteDouble struct {
	mu       sync.Mutex
	Files    map[string][]byte
	Links    map[string]string
	Services map[string]string
	Calls    []string
	// Faults scripts failures: "digest" corrupts digests,
	// "health" breaks identity read-back, "service" keeps services down.
	Faults map[string]bool
}

// NewSpriteDouble returns an empty double rooted at /home/fake/studio.
func NewSpriteDouble() *SpriteDouble {
	return &SpriteDouble{
		Files: map[string][]byte{}, Links: map[string]string{},
		Services: map[string]string{}, Faults: map[string]bool{},
	}
}

func (d *SpriteDouble) Base() string { return "/home/fake/studio" }

func (d *SpriteDouble) record(op, p string) {
	d.Calls = append(d.Calls, op+" "+p)
}

func (d *SpriteDouble) resolve(link string) string {
	// Resolve one link level for current/ reads.
	for prefix, target := range d.Links {
		if link == prefix {
			return target
		}
		if rest, ok := strings.CutPrefix(link, prefix+"/"); ok {
			base := d.Base()
			t := target
			if !strings.HasPrefix(t, "/") {
				t = base + "/" + t
			}
			return path.Clean(t + "/" + rest)
		}
	}
	return link
}

func (d *SpriteDouble) MkdirAll(_ context.Context, path string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.record("mkdir", path)
	return nil
}

func (d *SpriteDouble) WriteFile(_ context.Context, path string, data []byte) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.record("write", path)
	cp := append([]byte(nil), data...)
	d.Files[path] = cp
	return nil
}

func (d *SpriteDouble) ReadFile(_ context.Context, path string) ([]byte, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.record("read", path)
	if d.Faults["health"] && strings.Contains(path, "/current-") && strings.HasSuffix(path, "/"+releaseFile) {
		return nil, fmt.Errorf("double: identity unreadable")
	}
	raw, ok := d.Files[d.resolve(path)]
	if !ok {
		return nil, fmt.Errorf("double: no such file %s: %w", path, fs.ErrNotExist)
	}
	// Test-double fidelity: production backends bound reads (local
	// streams with a cap; sprite bounds at Exec capture).
	if len(raw) > spec.MaxSpecBytes {
		return nil, &spec.TooLargeError{Path: path, Limit: spec.MaxSpecBytes}
	}
	return append([]byte(nil), raw...), nil
}

func (d *SpriteDouble) DigestFile(_ context.Context, path string) (string, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.record("digest", path)
	raw, ok := d.Files[d.resolve(path)]
	if !ok {
		return "", fmt.Errorf("double: no such file %s: %w", path, fs.ErrNotExist)
	}
	if d.Faults["digest"] {
		return strings.Repeat("0", 64), nil
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:]), nil
}

func (d *SpriteDouble) SymlinkSwap(_ context.Context, link, target string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.record("swap", link+"->"+target)
	d.Links[link] = target
	return nil
}

func (d *SpriteDouble) ReadLink(_ context.Context, link string) (string, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.record("readlink", link)
	t, ok := d.Links[link]
	if !ok {
		return "", fmt.Errorf("double: no such link %s: %w", link, fs.ErrNotExist)
	}
	return t, nil
}

func (d *SpriteDouble) Remove(_ context.Context, path string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.record("rm", path)
	delete(d.Files, path)
	delete(d.Links, path)
	return nil
}

func (d *SpriteDouble) ListDir(_ context.Context, path string) ([]string, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.record("ls", path)
	prefix := strings.TrimSuffix(path, "/") + "/"
	seen := map[string]bool{}
	var names []string
	for f := range d.Files {
		rest, ok := strings.CutPrefix(f, prefix)
		if !ok {
			continue
		}
		// Immediate children only — but names include subdirectory
		// prefixes (like real ls/ReadDir), not just files: walkers
		// distinguish via DigestFile success.
		name := rest
		if i := strings.Index(rest, "/"); i >= 0 {
			name = rest[:i]
		}
		if !seen[name] {
			seen[name] = true
			names = append(names, name)
		}
	}
	sort.Strings(names)
	return names, nil
}

func (d *SpriteDouble) EnsureService(_ context.Context, name string, _ []string, _ int) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.record("service-up", name)
	if d.Faults["service"] {
		d.Services[name] = "error"
		return nil
	}
	d.Services[name] = "running"
	return nil
}

func (d *SpriteDouble) ServiceStatus(_ context.Context, name string) (string, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.record("service-status", name)
	if st, ok := d.Services[name]; ok {
		return st, nil
	}
	return "absent", nil
}

func (d *SpriteDouble) RemoveService(_ context.Context, name string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.record("service-rm", name)
	delete(d.Services, name)
	return nil
}
