package deploy

import (
	"context"
	"fmt"
	"io/fs"
	"regexp"
	"strings"

	"github.com/PithomLabs/miniapp-studio/fly"
)

// SpriteBackend executes the release protocol on a Sprite through the
// owned SpriteManager surface: WriteFile for transfer, fixed-arg Exec
// for hashing/linking/reads, and the service APIs. No shell is ever
// invoked, and every remote path is charset-validated before use.
type SpriteBackend struct {
	sprites fly.SpriteManager
	sprite  string
	base    string
}

var rxRemotePath = regexp.MustCompile(`^[A-Za-z0-9_./-]+$`)

// NewSpriteBackend resolves the release base ($HOME/studio) on a live
// sprite. The HOME value is validated, never trusted blindly.
func NewSpriteBackend(ctx context.Context, sm fly.SpriteManager, sprite string) (*SpriteBackend, error) {
	res, err := sm.Exec(ctx, sprite, []string{"printenv", "HOME"})
	if err != nil {
		return nil, fmt.Errorf("deploy: resolve HOME: %w", err)
	}
	if res.ExitCode != 0 {
		return nil, fmt.Errorf("deploy: resolve HOME: exit %d: %s", res.ExitCode, res.Stderr)
	}
	home := strings.TrimSpace(res.Stdout)
	if !strings.HasPrefix(home, "/") || !rxRemotePath.MatchString(home) {
		return nil, fmt.Errorf("deploy: invalid HOME %q", home)
	}
	return &SpriteBackend{sprites: sm, sprite: sprite, base: home + "/studio"}, nil
}

func (b *SpriteBackend) Base() string { return b.base }

func checkRemote(path string) error {
	if !strings.HasPrefix(path, "/") || !rxRemotePath.MatchString(path) {
		return fmt.Errorf("deploy: invalid remote path %q", path)
	}
	for _, seg := range strings.Split(path, "/") {
		if seg == ".." {
			return fmt.Errorf("deploy: invalid remote path %q", path)
		}
	}
	return nil
}

func (b *SpriteBackend) exec(ctx context.Context, argv ...string) (string, error) {
	for _, a := range argv[1:] {
		if strings.HasPrefix(a, "/") {
			if err := checkRemote(a); err != nil {
				return "", err
			}
		}
	}
	res, err := b.sprites.Exec(ctx, b.sprite, argv)
	if err != nil {
		return "", err
	}
	if res.ExitCode != 0 {
		return "", fmt.Errorf("remote %v exited %d: %s", argv, res.ExitCode, res.Stderr)
	}
	return res.Stdout, nil
}

// remoteNotFound is the NARROW Sprite-backend not-found classifier
// (Prompt33 constraint 3): only exec failures whose stderr carries
// coreutils' "No such file or directory" for the invoked command
// classify as absence. Permission, transient, and unrelated
// failures never match and propagate untouched.
func remoteNotFound(err error) bool {
	return err != nil && strings.Contains(err.Error(), "No such file or directory")
}

func wrapRemoteNotFound(path string, err error) error {
	if remoteNotFound(err) {
		return fmt.Errorf("%w: %s", fs.ErrNotExist, path)
	}
	return err
}

func (b *SpriteBackend) MkdirAll(ctx context.Context, path string) error {
	if err := checkRemote(path); err != nil {
		return err
	}
	_, err := b.exec(ctx, "mkdir", "-p", path)
	return err
}

func (b *SpriteBackend) WriteFile(ctx context.Context, path string, data []byte) error {
	if err := checkRemote(path); err != nil {
		return err
	}
	return b.sprites.WriteFile(ctx, b.sprite, path, data)
}

func (b *SpriteBackend) ReadFile(ctx context.Context, path string) ([]byte, error) {
	if err := checkRemote(path); err != nil {
		return nil, err
	}
	out, err := b.exec(ctx, "cat", path)
	if err != nil {
		return nil, wrapRemoteNotFound(path, err)
	}
	return []byte(out), nil
}

func (b *SpriteBackend) DigestFile(ctx context.Context, path string) (string, error) {
	if err := checkRemote(path); err != nil {
		return "", err
	}
	out, err := b.exec(ctx, "sha256sum", path)
	if err != nil {
		return "", wrapRemoteNotFound(path, err)
	}
	fields := strings.Fields(out)
	if len(fields) < 1 || len(fields[0]) != 64 {
		return "", fmt.Errorf("deploy: bad sha256sum output %q", out)
	}
	for _, r := range fields[0] {
		if (r < '0' || r > '9') && (r < 'a' || r > 'f') {
			return "", fmt.Errorf("deploy: bad sha256sum output %q", out)
		}
	}
	return fields[0], nil
}

func (b *SpriteBackend) SymlinkSwap(ctx context.Context, link, target string) error {
	if err := checkRemote(link); err != nil {
		return err
	}
	if !rxRemotePath.MatchString(target) || strings.Contains(target, "..") {
		return fmt.Errorf("deploy: invalid link target %q", target)
	}
	_, err := b.exec(ctx, "ln", "-sfn", target, link)
	return err
}

func (b *SpriteBackend) ReadLink(ctx context.Context, link string) (string, error) {
	if err := checkRemote(link); err != nil {
		return "", err
	}
	out, err := b.exec(ctx, "readlink", link)
	if err != nil {
		return "", wrapRemoteNotFound(link, err)
	}
	return strings.TrimSpace(out), nil
}

func (b *SpriteBackend) Remove(ctx context.Context, path string) error {
	if err := checkRemote(path); err != nil {
		return err
	}
	_, err := b.exec(ctx, "rm", "-f", path)
	return err
}

func (b *SpriteBackend) ListDir(ctx context.Context, path string) ([]string, error) {
	if err := checkRemote(path); err != nil {
		return nil, err
	}
	out, err := b.exec(ctx, "ls", "-1", path)
	if err != nil {
		return nil, wrapRemoteNotFound(path, err)
	}
	var names []string
	for _, line := range strings.Split(out, "\n") {
		name := strings.TrimSpace(line)
		if name == "" {
			continue
		}
		if !rxRemotePath.MatchString(name) || strings.Contains(name, "..") || strings.Contains(name, "/") {
			return nil, fmt.Errorf("deploy: invalid remote name %q", name)
		}
		names = append(names, name)
	}
	return names, nil
}

func (b *SpriteBackend) EnsureService(ctx context.Context, name string, entry []string, port int) error {
	if len(entry) == 0 {
		return fmt.Errorf("deploy: empty service entry")
	}
	return b.sprites.CreateService(ctx, b.sprite, name, fly.ServiceRequest{
		Cmd: entry[0], Args: entry[1:], HTTPPort: &port,
	})
}

func (b *SpriteBackend) ServiceStatus(ctx context.Context, name string) (string, error) {
	st, err := b.sprites.GetService(ctx, b.sprite, name)
	if err != nil {
		return "", err
	}
	return st.Status, nil
}

func (b *SpriteBackend) RemoveService(ctx context.Context, name string) error {
	return b.sprites.DeleteService(ctx, b.sprite, name)
}
