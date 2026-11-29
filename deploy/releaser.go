package deploy

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/PithomLabs/miniapp-studio/spec"
)

// Release layout (Hearth-adapted) under the backend base:
//
//	<base>/
//	  current -> releases/<relid>/   # atomic switch
//	  releases/<relid>/              # immutable: bundle files + manifest.json + release.json + serve.json
//	  stopped.json                   # present only when the service is stopped
const (
	releasesDir  = "releases"
	manifestFile = "manifest.json"
	releaseFile  = "release.json"
	serveFile    = "serve.json"
)

// CurrentLinkFor names the per-app activation link. Co-resident apps
// must never share activation state: deploying A cannot move B.
func CurrentLinkFor(appID string) string { return "current-" + appID }

// stoppedMarker names the per-app stopped marker. Stops must never
// clobber a co-resident app's state.
func stoppedMarker(appID string) string { return "stopped-" + appID + ".json" }

// runEntry builds the service entrypoint: release verification with
// full app/tenant scoping. Entry and serve.json share it so the
// registered command and the declared contract cannot diverge.
func runEntry(base, appID, owner, relID string) []string {
	return []string{"studio", "app", "run-release",
		"--backend-dir", base, "--app-id", appID, "--owner", owner,
		"--release", relID}
}

// MiniappPort is the fixed internal port the sprite-side runner binds.
// Declared in serve.json; the S8 runner implements it.
const MiniappPort = 8081

// ReleaseID pins one immutable release on the backend, including the
// owning app and tenant: execution verifies all three (P2-3).
type ReleaseID struct {
	RelID  string `json:"relId"`
	Bundle string `json:"bundleDigest"`
	Spec   string `json:"specDigest"`
	AppID  string `json:"appId"`
	Owner  string `json:"owner"`
	At     string `json:"at"`
}

// ServeSpec declares the runner entrypoint contract for the release.
// The broker registers it as a backend service; health requires the
// service to report running with this identity.
type ServeSpec struct {
	Service string   `json:"service"`
	Entry   []string `json:"entry"`
	Port    int      `json:"port"`
}

// Releaser abstracts the release protocol over backends (local
// directory, Sprite exec/file/service APIs). All paths are backend
// absolute; implementations never invoke a shell.
type Releaser interface {
	MkdirAll(ctx context.Context, path string) error
	WriteFile(ctx context.Context, path string, data []byte) error
	ReadFile(ctx context.Context, path string) ([]byte, error)
	DigestFile(ctx context.Context, path string) (string, error)
	SymlinkSwap(ctx context.Context, link, target string) error
	ReadLink(ctx context.Context, link string) (string, error)
	Remove(ctx context.Context, path string) error
	ListDir(ctx context.Context, path string) ([]string, error)
	EnsureService(ctx context.Context, name string, entry []string, port int) error
	ServiceStatus(ctx context.Context, name string) (string, error)
	RemoveService(ctx context.Context, name string) error
	Base() string
}

// ServiceName is the backend service per app.
func ServiceName(appID string) string { return "miniapp-" + appID }

// LocalBackend executes the release protocol against a local directory:
// true end-to-end rehearsal with real files and symlinks, no cloud.
// Service state persists under services/ so status survives processes.
type LocalBackend struct {
	root string
}

// NewLocalBackend roots releases at dir (created on demand).
func NewLocalBackend(dir string) *LocalBackend {
	return &LocalBackend{root: dir}
}

type localService struct {
	Entry  []string `json:"entry"`
	Port   int      `json:"port"`
	Status string   `json:"status"`
}

func (b *LocalBackend) Base() string { return b.root }

func (b *LocalBackend) resolve(path string) (string, error) {
	if !filepath.IsAbs(path) {
		return "", fmt.Errorf("deploy: backend path must be absolute: %q", path)
	}
	clean := filepath.Clean(path)
	root := filepath.Clean(b.root)
	if clean != root && !strings.HasPrefix(clean, root+string(filepath.Separator)) {
		return "", fmt.Errorf("deploy: path escapes backend root: %q", path)
	}
	return clean, nil
}

func (b *LocalBackend) MkdirAll(_ context.Context, path string) error {
	p, err := b.resolve(path)
	if err != nil {
		return err
	}
	return os.MkdirAll(p, 0o755)
}

func (b *LocalBackend) WriteFile(_ context.Context, path string, data []byte) error {
	p, err := b.resolve(path)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	return os.WriteFile(p, data, 0o644)
}

func (b *LocalBackend) ReadFile(_ context.Context, path string) ([]byte, error) {
	p, err := b.resolve(path)
	if err != nil {
		return nil, err
	}
	f, err := os.Open(p)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	// Streaming bound (P2-2): at most MaxSpecBytes+1 buffered even if
	// the file grows mid-read; release artifacts are small by design.
	raw, err := io.ReadAll(io.LimitReader(f, spec.MaxSpecBytes+1))
	if err != nil {
		return nil, err
	}
	if len(raw) > spec.MaxSpecBytes {
		return nil, &spec.TooLargeError{Path: path, Limit: spec.MaxSpecBytes}
	}
	return raw, nil
}

func (b *LocalBackend) DigestFile(_ context.Context, path string) (string, error) {
	p, err := b.resolve(path)
	if err != nil {
		return "", err
	}
	raw, err := os.ReadFile(p)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:]), nil
}

// SymlinkSwap atomically re-points link at target (rename dance:
// link to temp name, then rename over — atomic on POSIX).
func (b *LocalBackend) SymlinkSwap(_ context.Context, link, target string) error {
	l, err := b.resolve(link)
	if err != nil {
		return err
	}
	tmp := l + ".swap"
	_ = os.Remove(tmp)
	if err := os.Symlink(target, tmp); err != nil {
		return fmt.Errorf("deploy: swap link: %w", err)
	}
	if err := os.Rename(tmp, l); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("deploy: swap activate: %w", err)
	}
	return nil
}

func (b *LocalBackend) ReadLink(_ context.Context, link string) (string, error) {
	l, err := b.resolve(link)
	if err != nil {
		return "", err
	}
	return os.Readlink(l)
}

func (b *LocalBackend) Remove(_ context.Context, path string) error {
	p, err := b.resolve(path)
	if err != nil {
		return err
	}
	if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

func (b *LocalBackend) ListDir(_ context.Context, path string) ([]string, error) {
	p, err := b.resolve(path)
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(p)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	return names, nil
}

func (b *LocalBackend) servicePath(name string) (string, error) {
	for _, r := range name {
		if (r < 'a' || r > 'z') && (r < '0' || r > '9') && r != '-' {
			return "", fmt.Errorf("deploy: invalid service name %q", name)
		}
	}
	return b.resolve(filepath.Join(b.root, "services", name+".json"))
}

func (b *LocalBackend) EnsureService(_ context.Context, name string, entry []string, port int) error {
	p, err := b.servicePath(name)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	raw, _ := json.Marshal(localService{Entry: entry, Port: port, Status: "running"})
	return os.WriteFile(p, append(raw, '\n'), 0o644)
}

func (b *LocalBackend) ServiceStatus(_ context.Context, name string) (string, error) {
	p, err := b.servicePath(name)
	if err != nil {
		return "", err
	}
	raw, err := os.ReadFile(p)
	if err != nil {
		if os.IsNotExist(err) {
			return "absent", nil
		}
		return "", err
	}
	var s localService
	if err := json.Unmarshal(raw, &s); err != nil {
		return "", fmt.Errorf("deploy: corrupt service state: %w", err)
	}
	return s.Status, nil
}

func (b *LocalBackend) RemoveService(_ context.Context, name string) error {
	p, err := b.servicePath(name)
	if err != nil {
		return err
	}
	if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

// releaseDoc encodes release.json.
func releaseDoc(relID, bundle, spec, appID, owner, at string) []byte {
	raw, _ := json.Marshal(ReleaseID{RelID: relID, Bundle: bundle, Spec: spec, AppID: appID, Owner: owner, At: at})
	return append(raw, '\n')
}

// serveDoc encodes serve.json. The entry runs release verification
// (identity + admission, no workflow): the service boot-loads its
// release; explicit run-release calls execute workflows.
func serveDoc(appID, owner, relID, base string) []byte {
	raw, _ := json.Marshal(ServeSpec{
		Service: ServiceName(appID),
		Entry:   runEntry(base, appID, owner, relID),
		Port:    MiniappPort,
	})
	return append(raw, '\n')
}
