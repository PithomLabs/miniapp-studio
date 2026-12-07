package creds

import (
	"context"
	"strings"
	"testing"

	"github.com/PithomLabs/miniapp-studio/fly/machines"
	msecrets "github.com/PithomLabs/miniapp-studio/fly/machines/secrets"
	"github.com/PithomLabs/miniapp-studio/secrets"
)

func testSpec() Spec {
	return Spec{MiniappID: "mini-a", Required: []string{"DATABASE_URL", "API_KEY"}}
}

func testBindings() Bindings {
	return Bindings{
		MiniappID: "mini-a",
		App:       "app-a",
		Values:    map[string]string{"DATABASE_URL": "postgres://x", "API_KEY": "k1"},
	}
}

// testAPI returns a secrets-only API over a fake with app-a
// and app-b registered (two-app cross-leakage tests).
func testAPI(t *testing.T) (msecrets.API, *machines.FakeMachines) {
	t.Helper()
	fake := machines.NewFakeMachines()
	ctx := context.Background()
	for _, app := range []string{"app-a", "app-b"} {
		if err := fake.CreateApp(ctx, app, "org"); err != nil {
			t.Fatal(err)
		}
	}
	return msecrets.Bind(fake), fake
}

func TestResolveExactCoverage(t *testing.T) {
	res, err := Resolve(testSpec(), "app-a", testBindings())
	if err != nil {
		t.Fatal(err)
	}
	if res.MiniappID != "mini-a" || res.App != "app-a" || len(res.Values) != 2 {
		t.Fatalf("resolved = %+v", res)
	}
}

func TestResolveRefusals(t *testing.T) {
	spec := testSpec()
	missing := testBindings()
	delete(missing.Values, "API_KEY")
	if _, err := Resolve(spec, "app-a", missing); err == nil {
		t.Fatal("missing value resolved (want refusal)")
	} else if !strings.Contains(err.Error(), "API_KEY") || strings.Contains(err.Error(), "postgres://") {
		t.Fatalf("refusal = %v (must name the key, never a value)", err)
	}
	extra := testBindings()
	extra.Values["SMUGGLED"] = "x"
	if _, err := Resolve(spec, "app-a", extra); err == nil {
		t.Fatal("undeclared value resolved (want refusal)")
	}
	otherApp := testBindings()
	otherApp.App = "app-b"
	if _, err := Resolve(spec, "app-a", otherApp); err == nil {
		t.Fatal("cross-app bindings resolved (want refusal)")
	}
	otherMini := testBindings()
	otherMini.MiniappID = "mini-b"
	if _, err := Resolve(spec, "app-a", otherMini); err == nil {
		t.Fatal("cross-miniapp bindings resolved (want refusal)")
	}
	badName := testBindings()
	badName.Values["bad-name"] = "x"
	if _, err := Resolve(spec, "app-a", badName); err == nil {
		t.Fatal("malformed name resolved (want refusal)")
	}
	emptyVal := testBindings()
	emptyVal.Values["API_KEY"] = ""
	if _, err := Resolve(spec, "app-a", emptyVal); err == nil {
		t.Fatal("empty value resolved (want refusal)")
	}
}

func TestInjectAllOrNothing(t *testing.T) {
	api, _ := testAPI(t)
	ctx := context.Background()
	res, err := Resolve(testSpec(), "app-a", testBindings())
	if err != nil {
		t.Fatal(err)
	}
	exp, err := Inject(ctx, api, "app-a", res)
	if err != nil {
		t.Fatal(err)
	}
	if exp.Mode != ExposureProcess || exp.SecretsVersion != 1 || len(exp.Names) != 2 {
		t.Fatalf("exposure = %+v", exp)
	}
	refs, err := api.SecretsList(ctx, "app-a")
	if err != nil || len(refs) != 2 {
		t.Fatalf("injected refs = %+v %v", refs, err)
	}
	// Incomplete bindings never reach the API: the set is
	// all-or-nothing (app-b stays empty).
	bad := testBindings()
	delete(bad.Values, "API_KEY")
	if _, err := Resolve(testSpec(), "app-b", bad); err == nil {
		t.Fatal("incomplete resolved (want refusal)")
	}
	if refs, _ := api.SecretsList(ctx, "app-b"); len(refs) != 0 {
		t.Fatalf("partial injection leaked: %+v", refs)
	}
}

func TestInjectCrossAppRefused(t *testing.T) {
	api, _ := testAPI(t)
	ctx := context.Background()
	res, err := Resolve(testSpec(), "app-a", testBindings())
	if err != nil {
		t.Fatal(err)
	}
	// Resolved-for-A injected into B: refused (defense in
	// depth — Resolve already binds the app).
	if _, err := Inject(ctx, api, "app-b", res); err == nil {
		t.Fatal("cross-app inject succeeded (want refusal)")
	}
	if refs, _ := api.SecretsList(ctx, "app-b"); len(refs) != 0 {
		t.Fatalf("cross-app leak: %+v", refs)
	}
}

func TestRotateRevokesOld(t *testing.T) {
	api, _ := testAPI(t)
	ctx := context.Background()
	res, err := Resolve(testSpec(), "app-a", testBindings())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Inject(ctx, api, "app-a", res); err != nil {
		t.Fatal(err)
	}
	before, _ := api.SecretsList(ctx, "app-a")
	var oldDigest string
	for _, r := range before {
		if r.Name == "API_KEY" {
			oldDigest = r.Digest
		}
	}
	exp, err := Rotate(ctx, api, res, "API_KEY", "k2-new")
	if err != nil {
		t.Fatal(err)
	}
	if exp.SecretsVersion != 2 {
		t.Fatalf("rotated exposure = %+v (want version 2)", exp)
	}
	after, _ := api.SecretsList(ctx, "app-a")
	for _, r := range after {
		if r.Name == "API_KEY" && r.Digest == oldDigest {
			t.Fatal("old digest still served (rotation did not revoke)")
		}
	}
	// Undeclared rotation refused; version untouched.
	if _, err := Rotate(ctx, api, res, "NOPE", "x"); err == nil {
		t.Fatal("undeclared rotation succeeded (want refusal)")
	}
	refs, _ := api.SecretsList(ctx, "app-a")
	if len(refs) != 2 {
		t.Fatalf("refs after refused rotation = %d (want 2)", len(refs))
	}
}

func TestRequireExposure(t *testing.T) {
	if err := RequireExposure(nil, "mini-a", "app-a"); err == nil {
		t.Fatal("nil exposure required (want refusal)")
	}
	exp := &Exposure{MiniappID: "mini-a", App: "app-a", SecretsVersion: 1, Names: []string{"A"}, Mode: ExposureProcess}
	if err := RequireExposure(exp, "mini-a", "app-a"); err != nil {
		t.Fatalf("valid exposure refused: %v", err)
	}
	wrongApp := *exp
	wrongApp.App = "app-b"
	if err := RequireExposure(&wrongApp, "mini-a", "app-a"); err == nil {
		t.Fatal("wrong-app exposure required (want refusal)")
	}
	badMode := *exp
	badMode.Mode = "vault"
	if err := RequireExposure(&badMode, "mini-a", "app-a"); err == nil {
		t.Fatal("non-process exposure required (want refusal — Tier-2 honesty)")
	}
	zeroVer := *exp
	zeroVer.SecretsVersion = 0
	if err := RequireExposure(&zeroVer, "mini-a", "app-a"); err == nil {
		t.Fatal("version-0 exposure required (want refusal)")
	}
}

func TestAppBindings(t *testing.T) {
	var b AppBindings
	if err := b.Bind("mini-a", "app-a"); err != nil {
		t.Fatal(err)
	}
	if err := b.Bind("mini-a", "app-a"); err != nil {
		t.Fatalf("idempotent rebind refused: %v", err)
	}
	if err := b.Bind("mini-a", "app-evil"); err == nil {
		t.Fatal("re-bind to a different app succeeded (want refusal)")
	}
	app, ok := b.AppFor("mini-a")
	if !ok || app != "app-a" {
		t.Fatalf("AppFor = %q %v", app, ok)
	}
	if _, ok := b.AppFor("mini-unknown"); ok {
		t.Fatal("unknown miniapp bound (want miss)")
	}
}

func TestRegistryFor(t *testing.T) {
	reg, err := RegistryFor(testSpec(), "production")
	if err != nil {
		t.Fatal(err)
	}
	// Loader reuse end-to-end: owner env provides values under
	// the registry's rules (single-source, no flags for
	// secrets — inherited, not reimplemented).
	t.Setenv("DATABASE_URL", "postgres://owner")
	t.Setenv("API_KEY", "owner-key")
	for _, name := range []string{"DATABASE_URL", "API_KEY"} {
		v, ok := reg.Lookup(name)
		if !ok || v.Sensitivity != secrets.SensitivitySecret || v.Default != "" {
			t.Fatalf("var %s = %+v (want secret, no default)", name, v)
		}
		if _, err := reg.Load(name, secrets.LoadOpts{}); err != nil {
			t.Fatalf("Load(%s): %v (owner-env resolution broken)", name, err)
		}
	}
	// Secrets must never arrive via CLI flag (inherited rule).
	if _, err := reg.Load("API_KEY", secrets.LoadOpts{FlagValue: "x", FlagSet: true}); err == nil {
		t.Fatal("flag-loaded secret accepted (want refusal)")
	}
}
