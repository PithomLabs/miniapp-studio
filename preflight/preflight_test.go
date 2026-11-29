package preflight

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/PithomLabs/miniapp-studio/fly"
	"github.com/PithomLabs/miniapp-studio/secrets"
)

// fakeSecrets scripts Load/Provenance. Values carry a sentinel prefix so
// the secret-safety test can prove none ever reaches a Check.
type fakeSecrets struct {
	values  map[string]string
	loadErr map[string]error
	prov    map[string]string
}

func (f *fakeSecrets) Load(name string, _ secrets.LoadOpts) (string, error) {
	if err, ok := f.loadErr[name]; ok {
		return "", err
	}
	return f.values[name], nil
}

func (f *fakeSecrets) Provenance(name string, _ secrets.LoadOpts) (string, error) {
	if p, ok := f.prov[name]; ok {
		return p, nil
	}
	return "test", nil
}

func testDeps(conns *fly.FakeConnectorManager) (Deps, *fakeSecrets) {
	fs := &fakeSecrets{
		values: map[string]string{"OPENROUTER_API_KEY": "SECRET-openrouter-key"},
		prov: map[string]string{
			"OPENROUTER_API_KEY":   "env",
			"STUDIO_DEFAULT_MODEL": "env",
		},
	}
	return Deps{
		Secrets: fs,
		ResolveModel: func(given string, _ map[string]string) (string, error) {
			if given != "" {
				if !strings.Contains(given, "/") {
					return "", fmt.Errorf("model must look like provider/model, got %q", given)
				}
				return given, nil
			}
			return "openrouter/free", nil
		},
		Connectors: conns,
	}, fs
}

func statusOf(t *testing.T, checks []Check, dep string) Check {
	t.Helper()
	for _, c := range checks {
		if c.Dependency == dep {
			return c
		}
	}
	t.Fatalf("no check for %q in %+v", dep, checks)
	return Check{}
}

func TestAllReady(t *testing.T) {
	fake := fly.NewFakeConnectorManager()
	fake.Connections = []fly.Connection{{
		ID: "conn_gh", Provider: "github", ConnectionType: "oauth",
		ProviderAccountID: "acct-1",
		AccessPolicy:      fly.AccessPolicy{AllowedEndpoints: []string{"/repos"}},
	}}
	d, _ := testDeps(fake)
	dir := t.TempDir()
	checks := Run(context.Background(), Request{
		AppID: "demo-app", Dir: dir, Owner: "acme",
		Provider:  "github",
		Endpoints: []string{"/repos/acme/api/actions/runs"},
		Target:    "local",
	}, nil, d)
	// github/oauth has no auth probe: everything ready except auth unverified.
	for _, c := range checks {
		if c.Dependency == "connector:github.auth" {
			if c.Status != StatusUnverified {
				t.Fatalf("auth = %q, want unverified", c.Status)
			}
			continue
		}
		if c.Status != StatusReady {
			t.Errorf("%s = %q (%s)", c.Dependency, c.Status, c.Detail)
		}
	}
	if AllReady(checks) {
		t.Error("AllReady with an unverified auth row, want false")
	}
}

func TestAllSixStatuses(t *testing.T) {
	fake := fly.NewFakeConnectorManager()
	fake.Connections = []fly.Connection{{
		ID: "conn_box", Provider: "box", ConnectionType: "oauth",
		ProviderAccountID: "acct-2",
		AccessPolicy: fly.AccessPolicy{
			AllowedEndpoints: []string{"/files"},
			BlockedEndpoints: []string{"/files/secret"},
		},
	}}
	d, _ := testDeps(fake)
	dir := t.TempDir()
	checks := Run(context.Background(), Request{
		AppID: "demo-app", Dir: dir, Owner: "acme",
		Provider:  "box",
		Endpoints: []string{"/files/secret/x", "/other/y"},
		Scopes:    []string{"read"},
		Target:    "sprite",
	}, nil, d)
	blocked := statusOf(t, checks, "connector:box.operations")
	if blocked.Status != StatusInsufficientPermissions {
		t.Fatalf("operations = %q, want insufficient_permissions", blocked.Status)
	}
	if !strings.Contains(blocked.Detail, "/files/secret/x") {
		t.Errorf("detail names no culprit: %q", blocked.Detail)
	}
	if got := statusOf(t, checks, "connector:box.scopes").Status; got != StatusUnverified {
		t.Errorf("scopes = %q, want unverified", got)
	}
	if got := statusOf(t, checks, "runtime.target").Status; got != StatusBlocked {
		t.Errorf("runtime = %q, want blocked", got)
	}
	if got := statusOf(t, checks, "workspace.dir").Status; got != StatusReady {
		t.Errorf("workspace.dir = %q, want ready", got)
	}
	missing := Run(context.Background(), Request{
		AppID: "x", Dir: filepath.Join(dir, "nope"), Provider: "box", Target: "local",
	}, nil, d)
	if got := statusOf(t, missing, "workspace.dir").Status; got != StatusMissing {
		t.Errorf("absent parent = %q, want missing", got)
	}
	badID := Run(context.Background(), Request{
		AppID: "Bad ID!", Dir: dir, Target: "local",
	}, nil, d)
	if got := statusOf(t, badID, "workspace.id").Status; got != StatusMisconfigured {
		t.Errorf("bad id = %q, want misconfigured", got)
	}
	for _, want := range []string{StatusReady, StatusMissing, StatusMisconfigured,
		StatusInsufficientPermissions, StatusUnverified, StatusBlocked} {
		found := false
		for _, c := range append(append(checks, missing...), badID...) {
			if c.Status == want {
				found = true
			}
		}
		if !found {
			t.Errorf("status %q never produced", want)
		}
	}
}

func TestSecondDomainBox(t *testing.T) {
	// Same engine, unrelated provider and endpoints: nothing github-shaped.
	fake := fly.NewFakeConnectorManager()
	fake.Connections = []fly.Connection{{
		ID: "conn_box", Provider: "box", ConnectionType: "oauth",
		ProviderAccountID: "acct-9",
		AccessPolicy:      fly.AccessPolicy{AllowedEndpoints: []string{"/files/*"}},
	}}
	d, _ := testDeps(fake)
	checks := Run(context.Background(), Request{
		AppID: "box-app", Dir: t.TempDir(), Owner: "acme",
		Provider: "box", Endpoints: []string{"/files/weekly"}, Target: "local",
	}, nil, d)
	if got := statusOf(t, checks, "connector:box.operations").Status; got != StatusReady {
		t.Fatalf("box operations = %q, want ready", got)
	}
}

func TestCustomAPIAuthVerified(t *testing.T) {
	fake := fly.NewFakeConnectorManager()
	fake.Connections = []fly.Connection{{
		ID: "conn_api", Provider: "custom_api", ConnectionType: "api_key",
		ProviderAccountID: "acct-3",
		AccessPolicy:      fly.AccessPolicy{AllowAll: true},
	}}
	fake.TestOutcome = fly.CustomAPITestResult{Status: "ok"}
	d, _ := testDeps(fake)
	checks := Run(context.Background(), Request{
		AppID: "api-app", Dir: t.TempDir(), Provider: "custom_api", Target: "local",
	}, nil, d)
	if got := statusOf(t, checks, "connector:custom_api.auth").Status; got != StatusReady {
		t.Fatalf("custom auth = %q, want ready", got)
	}
	fake.TestOutcome = fly.CustomAPITestResult{Status: "error", Message: "bad credentials"}
	checks = Run(context.Background(), Request{
		AppID: "api-app", Dir: t.TempDir(), Provider: "custom_api", Target: "local",
	}, nil, d)
	auth := statusOf(t, checks, "connector:custom_api.auth")
	if auth.Status != StatusMisconfigured || !strings.Contains(auth.Detail, "bad credentials") {
		t.Fatalf("rejected credential: %+v", auth)
	}
}

func TestAmbiguousConnections(t *testing.T) {
	fake := fly.NewFakeConnectorManager()
	fake.Connections = []fly.Connection{
		{ID: "c1", Provider: "github", ConnectionType: "oauth"},
		{ID: "c2", Provider: "github", ConnectionType: "oauth"},
	}
	d, _ := testDeps(fake)
	req := Request{AppID: "a", Dir: t.TempDir(), Provider: "github", Target: "local"}
	got := statusOf(t, Run(context.Background(), req, nil, d), "connector:github.exists")
	if got.Status != StatusMisconfigured {
		t.Fatalf("ambiguous = %q, want misconfigured", got.Status)
	}
	req.ConnectionID = "c2"
	got = statusOf(t, Run(context.Background(), req, nil, d), "connector:github.exists")
	if got.Status != StatusReady || !strings.Contains(got.Detail, "c2") {
		t.Fatalf("selected = %+v, want ready c2", got)
	}
	req.ConnectionID = "ghost"
	got = statusOf(t, Run(context.Background(), req, nil, d), "connector:github.exists")
	if got.Status != StatusMissing {
		t.Fatalf("unknown id = %q, want missing", got.Status)
	}
}

func TestNoTokenMeansUnverified(t *testing.T) {
	d, _ := testDeps(nil)
	d.Connectors = nil
	checks := Run(context.Background(), Request{
		AppID: "a", Dir: t.TempDir(), Provider: "github", Target: "local",
	}, nil, d)
	got := statusOf(t, checks, "connector:github.exists")
	if got.Status != StatusUnverified {
		t.Fatalf("no-token = %q, want unverified", got.Status)
	}
}

func TestEndpointMatching(t *testing.T) {
	pol := fly.AccessPolicy{
		AllowedEndpoints: []string{"/repos", "/files/*", "/exact/path"},
		BlockedEndpoints: []string{"/repos/internal"},
	}
	cases := []struct {
		need string
		want string
	}{
		{"/repos/acme/api", StatusReady},
		{"/repos", StatusReady},
		{"/files/a/b", StatusReady},
		{"/exact/path", StatusReady},
		{"/repositories", StatusInsufficientPermissions},
		{"/repos/internal/x", StatusInsufficientPermissions},
		{"/other", StatusInsufficientPermissions},
	}
	for _, tc := range cases {
		got := checkEndpoints("connector:t", []string{tc.need}, pol)
		if got.Status != tc.want {
			t.Errorf("%s = %q, want %q (%s)", tc.need, got.Status, tc.want, got.Detail)
		}
		if got.Status != StatusReady && got.Remediation == "" {
			t.Errorf("%s: non-ready row without remediation", tc.need)
		}
	}
}

func TestSecretsNeverReachChecks(t *testing.T) {
	fake := fly.NewFakeConnectorManager()
	// Account IDs are non-secret identifiers by connector contract
	// (sanitized API type); the sentinel sits only on the real secret.
	fake.Connections = []fly.Connection{{
		ID: "c", Provider: "github", ConnectionType: "oauth",
		ProviderAccountID: "acct-1", AccessPolicy: fly.AccessPolicy{AllowAll: true},
	}}
	d, fs := testDeps(fake)
	_ = fs
	checks := Run(context.Background(), Request{
		AppID: "a", Dir: t.TempDir(), Owner: "acme",
		Provider: "github", Endpoints: []string{"/x"}, Target: "local",
	}, nil, d)
	raw, _ := json.Marshal(checks)
	if strings.Contains(string(raw), "SECRET-") {
		t.Fatalf("credential material leaked into checks: %s", raw)
	}
}

func TestModelRows(t *testing.T) {
	d, fs := testDeps(fly.NewFakeConnectorManager())
	req := Request{AppID: "a", Dir: t.TempDir(), Target: "local"}
	if got := statusOf(t, Run(context.Background(), req, nil, d), "model.credentials").Status; got != StatusReady {
		t.Fatalf("key present = %q, want ready", got)
	}
	fs.values = map[string]string{}
	if got := statusOf(t, Run(context.Background(), req, nil, d), "model.credentials").Status; got != StatusMissing {
		t.Fatalf("key absent = %q, want missing", got)
	}
	fs.loadErr = map[string]error{"OPENROUTER_API_KEY": fmt.Errorf("secrets: set from multiple sources (env, file); keep exactly one")}
	if got := statusOf(t, Run(context.Background(), req, nil, d), "model.credentials").Status; got != StatusMisconfigured {
		t.Fatalf("key conflict = %q, want misconfigured", got)
	}
	req.Model = "not-a-model"
	if got := statusOf(t, Run(context.Background(), req, nil, d), "model.id").Status; got != StatusMisconfigured {
		t.Fatalf("bad model = %q, want misconfigured", got)
	}
	req.Model = "otherlabs/x1"
	checks := Run(context.Background(), req, nil, d)
	if got := statusOf(t, checks, "model.id").Status; got != StatusReady {
		t.Fatalf("foreign model id = %q, want ready", got)
	}
	if got := statusOf(t, checks, "model.credentials").Status; got != StatusUnverified {
		t.Fatalf("foreign credentials = %q, want unverified", got)
	}
}

func TestWorkspaceOccupancy(t *testing.T) {
	d, _ := testDeps(fly.NewFakeConnectorManager())
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "taken"), 0o755); err != nil {
		t.Fatal(err)
	}
	got := statusOf(t, Run(context.Background(), Request{
		AppID: "taken", Dir: dir, Target: "local",
	}, nil, d), "workspace.identity")
	if got.Status != StatusMisconfigured {
		t.Fatalf("occupied = %q, want misconfigured", got.Status)
	}
}
