// Package creds is the Tier-2 credential injector (W7): it
// binds owner-provided credential VALUES to a miniapp's
// declared credential NAMES (miniapp.json credentials
// clause, validated at admission) and injects them into the
// miniapp's Fly app via the secrets-only adapter surface.
// It imports ONLY fly/machines/secrets (policy-fenced) plus
// secrets (registry rules) — it cannot provision machines,
// read other apps, or mint credentials.
//
// Trust shape (Tier-2, OD-2): values transit the owner-side
// deploy process (loaded via the secrets workflow: env or
// _FILE, never flags, single-source enforced), rest in the
// Fly app vault, and enter process env at Machine boot.
// Residual risks the owner accepts at OD-2: anyone with
// deploy access can ship code that prints env; the Fly
// platform (vault + host agent) sees values at boot; there
// is no per-secret ACL or audit read beyond names+digests.
// The Exposure attestation records exactly this posture
// (exposure: process) on every deploy; W10 refuses machine
// creation without it.
package creds

import (
	"context"
	"fmt"
	"maps"
	"sort"
	"sync"
	"time"

	msecrets "github.com/PithomLabs/miniapp-studio/fly/machines/secrets"
	"github.com/PithomLabs/miniapp-studio/secrets"
)

// ExposureProcess is the only exposure mode: secrets are
// visible to the miniapp process environment (Tier-2
// honesty — no stronger claim is available on Fly
// primitives).
const ExposureProcess = "process"

// Spec is what a miniapp needs: its id plus the required
// secret names from its admitted credentials clause.
type Spec struct {
	MiniappID string
	Required  []string
}

// Bindings carries owner-provided values, resolved OUTSIDE
// agent context (owner deploy process via RegistryFor +
// secrets.Load). Values never originate from agent-writable
// stores — Resolve cannot verify provenance, so the CALLER
// (W10 operator, owner terminal) owns that invariant and
// documents it at the call site.
type Bindings struct {
	MiniappID string
	App       string
	Values    map[string]string
}

// Resolved is bindings validated against a spec: exact
// coverage, frozen copy. Inject and Rotate accept only this.
type Resolved struct {
	MiniappID string
	App       string
	Values    map[string]string
}

// Refusal is a typed credential refusal. It names KEYS,
// never values.
type Refusal struct {
	Reason string
}

func (e *Refusal) Error() string {
	return "creds: refused: " + e.Reason
}

// Exposure attests one injection: which secrets generation
// a deploy carries and under what exposure mode. The deploy
// operator records it on the deploy record; W10 refuses
// machine creation without a matching attestation
// (RequireExposure).
type Exposure struct {
	MiniappID      string
	App            string
	SecretsVersion int
	Names          []string
	At             time.Time
	Mode           string
}

// Resolve validates bindings against the spec with EXACT
// coverage: every required name present with a non-empty
// value, no undeclared names, well-formed names only, and
// the bindings' miniapp+app must match the target. Any gap
// refuses BEFORE anything reaches the API (no partial env,
// no cross-app/cross-miniapp confusion).
func Resolve(spec Spec, app string, b Bindings) (Resolved, error) {
	var zero Resolved
	if spec.MiniappID == "" || app == "" {
		return zero, &Refusal{Reason: "miniapp id and app required"}
	}
	if b.MiniappID != spec.MiniappID {
		return zero, &Refusal{Reason: fmt.Sprintf("bindings for miniapp %q do not match spec %q", b.MiniappID, spec.MiniappID)}
	}
	if b.App != app {
		return zero, &Refusal{Reason: fmt.Sprintf("bindings bound to app %q, target is %q", b.App, app)}
	}
	required := map[string]bool{}
	for _, name := range spec.Required {
		if !secrets.ValidName(name) {
			return zero, &Refusal{Reason: fmt.Sprintf("spec requires malformed name %q", name)}
		}
		required[name] = true
	}
	for name, value := range b.Values {
		if !secrets.ValidName(name) {
			return zero, &Refusal{Reason: fmt.Sprintf("bindings carry malformed name %q", name)}
		}
		if !required[name] {
			return zero, &Refusal{Reason: fmt.Sprintf("bindings carry undeclared secret %q (spec-exact coverage)", name)}
		}
		if value == "" {
			return zero, &Refusal{Reason: fmt.Sprintf("secret %q has an empty value", name)}
		}
	}
	for name := range required {
		if _, ok := b.Values[name]; !ok {
			return zero, &Refusal{Reason: fmt.Sprintf("required secret %q has no owner-provided value", name)}
		}
	}
	return Resolved{MiniappID: spec.MiniappID, App: app, Values: maps.Clone(b.Values)}, nil
}

// Inject sets the resolved values on the app in ONE bulk
// call (all-or-nothing at the API) and returns the exposure
// attestation the deploy operator must record. The target
// app must equal the resolved app (defense in depth past
// Resolve). Set failures return the API error with miniapp
// context and NO exposure (nothing recorded as injected).
func Inject(ctx context.Context, api msecrets.API, app string, res Resolved) (Exposure, error) {
	var zero Exposure
	if res.App != app {
		return zero, &Refusal{Reason: fmt.Sprintf("resolved for app %q, inject target is %q", res.App, app)}
	}
	if len(res.Values) == 0 {
		return zero, &Refusal{Reason: "nothing to inject (no required secrets)"}
	}
	set, err := api.SecretsSet(ctx, app, maps.Clone(res.Values))
	if err != nil {
		return zero, fmt.Errorf("creds: inject %s/%s: %w", res.MiniappID, app, err)
	}
	names := make([]string, 0, len(res.Values))
	for name := range res.Values {
		names = append(names, name)
	}
	sort.Strings(names)
	return Exposure{
		MiniappID: res.MiniappID, App: app,
		SecretsVersion: set.Version, Names: names,
		At: time.Now().UTC(), Mode: ExposureProcess,
	}, nil
}

// Rotate replaces ONE declared secret's value and returns
// the new exposure. The old value is revoked vault-side:
// new and updated machines serve the new generation;
// RUNNING machines keep the old env until the operator
// updates them (documented Tier-2 semantic — the restart is
// W10's step, outside the secrets surface).
func Rotate(ctx context.Context, api msecrets.API, res Resolved, name, newValue string) (Exposure, error) {
	var zero Exposure
	if _, ok := res.Values[name]; !ok {
		return zero, &Refusal{Reason: fmt.Sprintf("cannot rotate undeclared secret %q", name)}
	}
	if newValue == "" {
		return zero, &Refusal{Reason: fmt.Sprintf("cannot rotate %q to an empty value", name)}
	}
	set, err := api.SecretsSet(ctx, res.App, map[string]string{name: newValue})
	if err != nil {
		return zero, fmt.Errorf("creds: rotate %s/%s/%s: %w", res.MiniappID, res.App, name, err)
	}
	names := make([]string, 0, len(res.Values))
	for n := range res.Values {
		names = append(names, n)
	}
	sort.Strings(names)
	return Exposure{
		MiniappID: res.MiniappID, App: res.App,
		SecretsVersion: set.Version, Names: names,
		At: time.Now().UTC(), Mode: ExposureProcess,
	}, nil
}

// RequireExposure is the deploy gate: W10 calls it before
// machine creation and refuses to proceed on any mismatch.
// nil, wrong mode, wrong miniapp/app, zero version, or
// empty names all refuse (missing exposure blocks deploy).
func RequireExposure(e *Exposure, miniapp, app string) error {
	if e == nil {
		return &Refusal{Reason: "no exposure attestation (injection never ran or never recorded)"}
	}
	if e.Mode != ExposureProcess {
		return &Refusal{Reason: fmt.Sprintf("exposure mode %q is not %q (Tier-2 honesty)", e.Mode, ExposureProcess)}
	}
	if e.MiniappID != miniapp || e.App != app {
		return &Refusal{Reason: fmt.Sprintf("exposure covers %s/%s, deploy is %s/%s", e.MiniappID, e.App, miniapp, app)}
	}
	if e.SecretsVersion < 1 {
		return &Refusal{Reason: "exposure carries no secrets version"}
	}
	if len(e.Names) == 0 {
		return &Refusal{Reason: "exposure names no secrets"}
	}
	return nil
}

// AppBindings enforces app-per-miniapp: each miniapp binds
// to exactly one Fly app; re-binding to a DIFFERENT app is
// refused (cross-app confusion fails closed), re-binding to
// the same app is idempotent. Process-scoped: W10 persists
// pairs on deploy records and rehydrates (a second process
// with a divergent binding refuses at deploy-record check).
type AppBindings struct {
	mu sync.Mutex
	m  map[string]string
}

// Bind records the miniapp→app pair (idempotent same,
// refusal on divergent).
func (b *AppBindings) Bind(miniapp, app string) error {
	if miniapp == "" || app == "" {
		return &Refusal{Reason: "miniapp id and app required"}
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.m == nil {
		b.m = map[string]string{}
	}
	if prev, ok := b.m[miniapp]; ok && prev != app {
		return &Refusal{Reason: fmt.Sprintf("miniapp %q already bound to app %q (not %q)", miniapp, prev, app)}
	}
	b.m[miniapp] = app
	return nil
}

// AppFor returns the bound app, if any.
func (b *AppBindings) AppFor(miniapp string) (string, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	app, ok := b.m[miniapp]
	return app, ok
}

// RegistryFor builds the per-miniapp loader registry: one
// secret, rotating, deploy-consumed variable per required
// name in the deploy environment. The W10 operator loads
// owner values through it (env/_FILE, never flags,
// single-source — all inherited from secrets.Load, none
// reimplemented) and passes the resulting map to Resolve.
func RegistryFor(spec Spec, env string) (*secrets.Registry, error) {
	vars := make([]secrets.Variable, 0, len(spec.Required))
	for _, name := range spec.Required {
		vars = append(vars, secrets.Variable{
			Name: name, Scope: secrets.ScopeDeployment,
			Sensitivity: secrets.SensitivitySecret, Rotation: "rotating",
			Consumers: []string{"deploy"}, Environments: []string{env},
			Note: "miniapp " + spec.MiniappID + " deploy credential",
		})
	}
	return secrets.NewRegistry(vars)
}
