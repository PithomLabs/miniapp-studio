package fly

// G4-02 2a Sprite contract (V3 §10, §12 principal rows 3/7):
// one-per-(app,tenant) trust boundary by construction (dedicated
// sprite per app+tenant; cross-tenant sharing has no API),
// per-turn statelessness enforced by pre/post file-set diff with
// cache-dir allowance (residue outside the cache dir fails the
// turn and forces controlled replacement), warm/cold lifecycle
// over the existing fly.Lifecycle state machine, and generation
// fencing against stale turn tokens after replacement. Role 2a
// holds no database authority and no provider credentials: the
// spec carries no credential fields, secret-shaped labels are
// refused, and turns run only through Lifecycle-authorized
// connect/disconnect. Hosted Sprite proof is G6 (fakes here).

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"path"
	"sort"
	"strings"
	"sync"
	"time"
)

// DefaultSpriteCacheDir is the only path allowed to retain files
// across turns.
const DefaultSpriteCacheDir = "/tmp/studio-cache"

// SpriteSpec is the validated 2a Sprite intent for one
// (app, tenant) trust boundary.
type SpriteSpec struct {
	App         string
	Tenant      string
	Region      string
	Labels      map[string]string
	CacheDir    string        // default DefaultSpriteCacheDir when empty
	IdleTimeout time.Duration // 0 = never sleep (warm forever)
	// EgressRestricted requires an enforceable egress policy on
	// the sprite at provision time (G4-07). On a provider without
	// a NetworkPolicyApplier, provisioning fails closed.
	EgressRestricted bool
	// EgressPolicy overrides the synthesized default-deny when
	// EgressRestricted is set (validated/normalized on apply).
	EgressPolicy *NetworkPolicy
}

// Validate fail-closes on incomplete specs and secret-shaped
// labels (credential boundary).
func (s SpriteSpec) Validate() error {
	if s.App == "" || s.Tenant == "" {
		return fmt.Errorf("sprite contract: app and tenant are required (per-(app,tenant) trust boundary)")
	}
	if s.CacheDir != "" && !path.IsAbs(s.CacheDir) {
		return fmt.Errorf("sprite contract: cache dir %q must be absolute", s.CacheDir)
	}
	if s.IdleTimeout < 0 {
		return fmt.Errorf("sprite contract: idle timeout must be >= 0")
	}
	for k := range s.Labels {
		if isSecretShapedKey(k) {
			return fmt.Errorf("sprite contract: label %q is secret-shaped; labels never carry credentials (credential boundary)", k)
		}
	}
	return nil
}

func (s SpriteSpec) cacheDir() string {
	if s.CacheDir == "" {
		return DefaultSpriteCacheDir
	}
	return s.CacheDir
}

// SpriteName derives the deterministic dedicated sprite name for
// the (app, tenant) boundary. Distinct tenants never collide by
// construction (hashed key); sharing across tenants has no API.
func (s SpriteSpec) SpriteName() string {
	sum := sha256.Sum256([]byte(s.App + "\x00" + s.Tenant))
	return "spr2a-" + hex.EncodeToString(sum[:])[:16]
}

// TurnAuth carries the attributable approval identity for turn
// lifecycle transitions (scope/expiry completed per transition).
type TurnAuth struct {
	Approver  string
	Reference string
	ExpiresAt time.Time
}

func (a TurnAuth) decision(tr Transition, tenant, sprite string) *AuthDecision {
	return &AuthDecision{
		Approver:   a.Approver,
		Reference:  a.Reference,
		Transition: tr,
		Tenant:     tenant,
		Sprite:     sprite,
		ExpiresAt:  a.ExpiresAt,
	}
}

// FileLister lists a sprite's files (paths, any order). The
// statelessness check diffs pre/post sets; nil lister disables
// residue detection (documented: connect/disconnect discipline
// still applies).
type FileLister func(ctx context.Context, sprite string) ([]string, error)

// LinkResolver resolves a path's canonical location (symlinks
// followed) inside the sprite. Lexical path comparison alone is
// NOT confinement (Prompt26): a symlink inside the cache dir
// pointing outside must be detected by resolution. A resolver
// error on a NEW path fails closed (treated as residue).
//
// Contract (Prompt27 hardening): a successful result MUST be a
// non-empty, absolute, already-clean path. Relative, empty, or
// unclean output is invalid resolver output and fails closed as
// residue — the runtime never normalizes resolver output into
// apparent validity. The shipped ExecLinkResolver (`readlink -f`)
// always satisfies this contract.
//
// A nil LinkResolver explicitly selects WEAKER lexical-only
// checking: it does NOT establish symlink confinement. Production
// configurations requiring the Sprite isolation guarantee must
// provide a resolver (there are currently no production
// NewSpriteRuntime callsites in this repo; tests pass nil).
type LinkResolver func(ctx context.Context, sprite, p string) (string, error)

// ExecLinkResolver builds a LinkResolver over SpriteManager.Exec
// (`readlink -f <path>` fixed argv).
func ExecLinkResolver(mgr SpriteManager) LinkResolver {
	return func(ctx context.Context, sprite, p string) (string, error) {
		res, err := mgr.Exec(ctx, sprite, []string{"readlink", "-f", p})
		if err != nil {
			return "", err
		}
		if res.ExitCode != 0 {
			return "", fmt.Errorf("sprite contract: readlink -f %s exited %d", p, res.ExitCode)
		}
		out := strings.TrimSpace(res.Stdout)
		if out == "" {
			return "", fmt.Errorf("sprite contract: readlink -f %s returned empty", p)
		}
		return out, nil
	}
}

// ExecFileLister builds a FileLister over SpriteManager.Exec
// (`ls -1R <root>` fixed argv per root; output capped by the
// owned layer). Directory headers are parsed into full paths so
// entries are absolute and comparable across listings. With no
// roots given it lists /home and the default cache dir — listing
// only /home would make cache-dir symlinks and their targets
// outside /home invisible to residue inspection.
func ExecFileLister(mgr SpriteManager, roots ...string) FileLister {
	if len(roots) == 0 {
		roots = []string{"/home", DefaultSpriteCacheDir}
	}
	return func(ctx context.Context, sprite string) ([]string, error) {
		var out []string
		for _, root := range roots {
			res, err := mgr.Exec(ctx, sprite, []string{"ls", "-1R", root})
			if err != nil {
				return nil, err
			}
			cur := ""
			for _, line := range strings.Split(string(res.Stdout), "\n") {
				line = strings.TrimSpace(line)
				if line == "" {
					continue
				}
				if strings.HasSuffix(line, ":") {
					cur = strings.TrimSuffix(line, ":")
					continue
				}
				if cur != "" {
					out = append(out, path.Join(cur, line))
				} else {
					out = append(out, line)
				}
			}
		}
		sort.Strings(out)
		return out, nil
	}
}

// SpriteRuntime wraps a fly.Lifecycle with the 2a turn contract.
type SpriteRuntime struct {
	lc       *Lifecycle
	provider LifecycleProvider
	lister   FileLister
	resolver LinkResolver
	clock    Clock

	mu       sync.Mutex
	gens     map[string]uint64
	lastUsed map[string]time.Time
	seqs     map[string]uint64
}

// NewSpriteRuntime binds a Lifecycle (provider+authorizer+recorder
// already configured), its provider (for egress policy application),
// and an optional file lister.
//
// Resolver honesty (Prompt27): a nil resolver selects weaker
// lexical-only confinement checking — cache-symlink escapes are
// then NOT detected, and statelessness claims must not be read as
// symlink confinement. Production configurations requiring the
// Sprite isolation guarantee must pass a LinkResolver (see
// ExecLinkResolver); no production callsites exist in this repo
// today (tests only), recorded in the G4 remediation evidence.
func NewSpriteRuntime(lc *Lifecycle, provider LifecycleProvider, lister FileLister, resolver LinkResolver) *SpriteRuntime {
	if lc == nil {
		return nil
	}
	return &SpriteRuntime{
		lc:       lc,
		provider: provider,
		lister:   lister,
		resolver: resolver,
		clock:    SystemClock{},
		gens:     map[string]uint64{},
		lastUsed: map[string]time.Time{},
		seqs:     map[string]uint64{},
	}
}

// applyEgressPolicy enforces an egress-restricted spec at
// provision time (G4-07): fails closed when the provider cannot
// apply a network policy or the policy is invalid.
func (r *SpriteRuntime) applyEgressPolicy(ctx context.Context, spec SpriteSpec, sprite string) error {
	if !spec.EgressRestricted {
		return nil
	}
	applier, ok := r.provider.(NetworkPolicyApplier)
	if !ok {
		return fmt.Errorf("sprite contract: egress-restricted spec but provider %T cannot apply a network policy (fail-closed, EX-05)", r.provider)
	}
	pol := DefaultDenyNetworkPolicy()
	if spec.EgressPolicy != nil {
		pol = *spec.EgressPolicy
	}
	normalized, err := NormalizeNetworkPolicy(pol)
	if err != nil {
		return fmt.Errorf("sprite contract: %w", err)
	}
	return applier.SetNetworkPolicy(ctx, sprite, normalized)
}

func (r *SpriteRuntime) generation(key string) uint64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.gens[key]
}

// nextKey mints a fresh idempotency key per transition intention
// (Lifecycle replay semantics refuse reused keys whose recorded
// state no longer matches — every turn is a new intention).
func (r *SpriteRuntime) nextKey(base, transition string) string {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.seqs[base+"/"+transition]++
	return fmt.Sprintf("%s/%s#%d", base, transition, r.seqs[base+"/"+transition])
}

func (r *SpriteRuntime) bumpGeneration(key string) uint64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.gens[key]++
	return r.gens[key]
}

// ensureAwake provisions (cold) or wakes (warm) the sprite.
// Returns the current generation for fencing.
func (r *SpriteRuntime) ensureAwake(ctx context.Context, spec SpriteSpec, auth TurnAuth) (string, uint64, error) {
	sprite := spec.SpriteName()
	key := spec.App + "/" + spec.Tenant
	switch r.lc.State(sprite) {
	case StateAbsent:
		opts := SpriteOptions{Region: spec.Region}
		for k, v := range spec.Labels {
			opts.Labels = append(opts.Labels, k+"="+v)
		}
		sort.Strings(opts.Labels)
		if _, err := r.lc.Provision(ctx, sprite, r.nextKey(key, "provision"), auth.decision(TransitionProvision, spec.Tenant, sprite), opts); err != nil {
			return "", 0, err
		}
		if err := r.applyEgressPolicy(ctx, spec, sprite); err != nil {
			return "", 0, err
		}
		r.bumpGeneration(key)
	case StateAsleep:
		if _, err := r.lc.Wake(ctx, sprite, r.nextKey(key, "wake"), auth.decision(TransitionWake, spec.Tenant, sprite)); err != nil {
			return "", 0, err
		}
	case StateAwake, StateConnected:
		// warm reuse
	default:
		return "", 0, fmt.Errorf("sprite contract: unknown lifecycle state for %s", sprite)
	}
	r.mu.Lock()
	r.lastUsed[key] = r.clock.Now()
	r.mu.Unlock()
	return sprite, r.generation(key), nil
}

// RunTurn executes one stateless 2a turn: provision/wake (cold/
// warm), connect, run fn, verify no file residue outside the
// cache dir, disconnect. Residue outside cache fails the turn
// AND forces controlled replacement (destroy+provision, next
// turn starts clean). A generation change mid-turn (Replace)
// fences the turn: its result is rejected as stale.
//
// OBS-B (Prompt26): post-turn inspection runs on EVERY exit path
// — success, fn error, and context cancellation alike (cleanup
// uses context.WithoutCancel so a cancelled turn cannot skip
// it). A failed turn that wrote residue is fenced and replaced
// exactly like a successful one; residue can never become the
// next turn's baseline. Execution, residue, disconnect, and
// replacement failures are preserved independently via
// errors.Join.
func (r *SpriteRuntime) RunTurn(ctx context.Context, spec SpriteSpec, auth TurnAuth, fn func(ctx context.Context, sprite string, generation uint64) error) error {
	if err := spec.Validate(); err != nil {
		return err
	}
	if fn == nil {
		return fmt.Errorf("sprite contract: turn function is required")
	}
	sprite, gen, err := r.ensureAwake(ctx, spec, auth)
	if err != nil {
		return err
	}
	key := spec.App + "/" + spec.Tenant
	if _, err := r.lc.Connect(ctx, sprite, r.nextKey(key, "connect"), auth.decision(TransitionConnect, spec.Tenant, sprite)); err != nil {
		return err
	}
	var before map[string]bool
	if r.lister != nil {
		files, err := r.lister(ctx, sprite)
		if err != nil {
			r.disconnectQuiet(ctx, spec.Tenant, sprite, key, auth)
			return fmt.Errorf("sprite contract: pre-turn listing: %w", err)
		}
		before = stringSet(files)
	}
	fnErr := fn(ctx, sprite, gen)
	// Inspection/cleanup context: a cancelled turn context must
	// never skip residue inspection (OBS-B).
	ictx := context.WithoutCancel(ctx)
	var errs []error
	if fnErr != nil {
		errs = append(errs, fnErr)
	}
	// Fencing: replacement during the turn invalidates its result.
	if r.generation(key) != gen {
		errs = append(errs, fmt.Errorf("sprite contract: turn fenced by replacement (stale generation %d)", gen))
		r.disconnectQuiet(ictx, spec.Tenant, sprite, key, auth)
		return errors.Join(errs...)
	}
	if r.lister != nil {
		after, lerr := r.lister(ictx, sprite)
		if lerr != nil {
			errs = append(errs, fmt.Errorf("sprite contract: post-turn listing: %w", lerr))
		} else {
			var residue []string
			for f := range stringSet(after) {
				if before[f] {
					continue
				}
				// Confinement is checked on the RESOLVED path when a
				// resolver is configured: a lexical cache path whose
				// symlink target escapes the cache is residue, and an
				// unresolvable new path fails closed as residue.
				violating := !isCachePath(f, spec.cacheDir())
				if !violating && r.resolver != nil {
					resolved, rerr := r.resolver(ictx, sprite, f)
					// Resolver contract: output must be non-empty,
					// absolute, and already clean. Relative/empty/
					// unclean output is invalid — never normalized
					// into apparent validity (Prompt27).
					if rerr != nil || !validResolvedPath(resolved) || !isCachePath(resolved, spec.cacheDir()) {
						violating = true
					}
				}
				if violating {
					residue = append(residue, f)
				}
			}
			if len(residue) > 0 {
				sort.Strings(residue)
				r.disconnectQuiet(ictx, spec.Tenant, sprite, key, auth)
				errs = append(errs, fmt.Errorf("sprite contract: turn left residue outside cache dir: %v (turn FAILED, sprite replaced)", residue))
				if rerr := r.replaceLocked(ictx, spec, auth); rerr != nil {
					errs = append(errs, fmt.Errorf("sprite contract: replacement after residue failed: %w", rerr))
				}
				r.mu.Lock()
				r.lastUsed[key] = r.clock.Now()
				r.mu.Unlock()
				return errors.Join(errs...)
			}
		}
	}
	if derr := r.disconnect(ictx, spec.Tenant, sprite, key, auth); derr != nil {
		errs = append(errs, derr)
	}
	r.mu.Lock()
	r.lastUsed[key] = r.clock.Now()
	r.mu.Unlock()
	return errors.Join(errs...)
}

func (r *SpriteRuntime) disconnect(ctx context.Context, tenant, sprite, key string, auth TurnAuth) error {
	_, err := r.lc.Disconnect(ctx, sprite, r.nextKey(key, "disconnect"), auth.decision(TransitionDisconnect, tenant, sprite))
	return err
}

func (r *SpriteRuntime) disconnectQuiet(ctx context.Context, tenant, sprite, key string, auth TurnAuth) {
	_ = r.disconnect(ctx, tenant, sprite, key, auth)
}

// Replace destroys and re-provisions the sprite (controlled
// replacement), bumping the fencing generation.
func (r *SpriteRuntime) Replace(ctx context.Context, spec SpriteSpec, auth TurnAuth) error {
	if err := spec.Validate(); err != nil {
		return err
	}
	return r.replaceLocked(ctx, spec, auth)
}

func (r *SpriteRuntime) replaceLocked(ctx context.Context, spec SpriteSpec, auth TurnAuth) error {
	sprite := spec.SpriteName()
	key := spec.App + "/" + spec.Tenant
	if r.lc.State(sprite) != StateAbsent {
		if _, err := r.lc.Destroy(ctx, sprite, r.nextKey(key, "destroy"), auth.decision(TransitionDestroy, spec.Tenant, sprite)); err != nil {
			return err
		}
	}
	opts := SpriteOptions{Region: spec.Region}
	for k, v := range spec.Labels {
		opts.Labels = append(opts.Labels, k+"="+v)
	}
	sort.Strings(opts.Labels)
	if _, err := r.lc.Provision(ctx, sprite, r.nextKey(key, "provision"), auth.decision(TransitionProvision, spec.Tenant, sprite), opts); err != nil {
		return err
	}
	if err := r.applyEgressPolicy(ctx, spec, sprite); err != nil {
		return err
	}
	r.bumpGeneration(key)
	r.mu.Lock()
	r.lastUsed[key] = r.clock.Now()
	r.mu.Unlock()
	return nil
}

// SweepIdle sleeps sprites idle longer than their IdleTimeout
// (warm->cold). Specs are the caller-known set (runtime holds no
// registry of its own beyond usage stamps). UnsupportedError from
// the provider propagates honestly (real adapter has no power API).
func (r *SpriteRuntime) SweepIdle(ctx context.Context, specs []SpriteSpec, auth TurnAuth) error {
	now := r.clock.Now()
	for _, spec := range specs {
		if spec.IdleTimeout <= 0 {
			continue
		}
		key := spec.App + "/" + spec.Tenant
		r.mu.Lock()
		last, ok := r.lastUsed[key]
		r.mu.Unlock()
		if !ok {
			continue
		}
		if now.Sub(last) < spec.IdleTimeout {
			continue
		}
		sprite := spec.SpriteName()
		if r.lc.State(sprite) != StateAwake {
			continue
		}
		if _, err := r.lc.Sleep(ctx, sprite, r.nextKey(key, "sleep"), auth.decision(TransitionSleep, spec.Tenant, sprite)); err != nil {
			return fmt.Errorf("sprite contract: idle sweep %s: %w", sprite, err)
		}
	}
	return nil
}

func stringSet(xs []string) map[string]bool {
	m := make(map[string]bool, len(xs))
	for _, x := range xs {
		m[x] = true
	}
	return m
}

// validResolvedPath enforces the LinkResolver output contract:
// non-empty, absolute, and clean (path.Clean is identity).
func validResolvedPath(p string) bool {
	return p != "" && path.IsAbs(p) && p == path.Clean(p)
}

func isCachePath(f, cacheDir string) bool {
	f = path.Clean("/" + f)
	c := path.Clean("/" + cacheDir)
	return f == c || strings.HasPrefix(f, c+"/")
}
