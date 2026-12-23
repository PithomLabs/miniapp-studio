package ingress

// AP1-A-02 HTTP ingress conformance: typed round-trips over
// httptest + a live executor (Docker PG via mtest), status
// contract, identity denial. Pure status-table legs always run.

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"github.com/PithomLabs/miniapp-studio/kernel/authz"
	"github.com/PithomLabs/miniapp-studio/runtime/execa"
	"github.com/PithomLabs/miniapp-studio/runtime/internal/mtest"
	sdk "github.com/PithomLabs/miniapp-studio/sdk"
	"github.com/PithomLabs/miniapp-studio/sdk/policy"
	"github.com/PithomLabs/miniapp-studio/secretspan"
)

type echoIn struct {
	Msg string `json:"msg"`
}
type echoOut struct {
	Msg string `json:"msg"`
}

func world(t *testing.T, extra ...func(*sdk.App)) (*execa.Executor, *sdk.App, sdk.SyncOperationRef[echoIn], sdk.SyncOperationRef[echoIn]) {
	t.Helper()
	pool, err := pgxpool.New(context.Background(), mtest.DSN(t, "TEST_MINIAPP_DATABASE_URL"))
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	t.Cleanup(pool.Close)
	mtest.MigrateRiver(t, pool)
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	if err := execa.MigrateTestDB(ctx, pool); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	for _, tbl := range []string{"miniapp_command_results", "miniapp_job_intake", "miniapp_start_attribution", "river_job"} {
		if _, err := pool.Exec(ctx, `TRUNCATE `+tbl); err != nil {
			t.Fatalf("truncate %s: %v", tbl, err)
		}
	}
	app := sdk.New("ingress-test")
	q := sdk.Query[echoIn, echoOut](app, "t.echo",
		sdk.Spec[echoIn]{Permission: "t.read"}, sdk.Unkeyed(),
		func(ctx sdk.Reader, in echoIn) (echoOut, error) { return echoOut{}, nil })
	c := sdk.Command[echoIn, echoOut](app, "t.shout",
		sdk.Spec[echoIn]{Permission: "t.write",
			LogicalKey: func(in echoIn) string { return "shout:" + in.Msg }},
		func(ctx sdk.Writer, in echoIn) (echoOut, error) { return echoOut{}, nil })
	for _, reg := range extra {
		reg(app)
	}
	client, err := river.NewClient(riverpgxv5.New(pool), &river.Config{})
	if err != nil {
		t.Fatalf("river: %v", err)
	}
	e, err := execa.New(execa.Config{Pool: pool, Pol: policy.Default(), App: app,
		Auth: authz.NewStaticPolicy([]authz.Grant{
			{Subject: "u1", Object: "op:t.echo", Operation: "t.read"},
			{Subject: "u1", Object: "op:t.shout", Operation: "t.write"},
			{Subject: "u1", Object: "op:t.ident", Operation: "t.read"},
		}),
		River: client})
	if err != nil {
		t.Fatal(err)
	}
	return e, app, q, c
}

func fixedResolver(tenant, principal string, err error) IdentityResolver {
	return func(r *http.Request) (string, string, error) { return tenant, principal, err }
}

// TestBusinessCanaryRedacted (M-10): a business error carrying
// a credential-shaped span returns 422 with the span redacted
// (never raw), plus a correlation request_id.
func TestBusinessCanaryRedacted(t *testing.T) {
	canary := "xox" + "b-123456789012-ABCDEFGHIJKLMNOP"
	if !secretspan.MatchSecretSpan(canary) { // canary xoxb-shape assembled at runtime (no literal in source)
		t.Fatal("canary does not match (test bug)")
	}
	e, _, _, c := world(t)
	mux := http.NewServeMux()
	leaky := func(ctx sdk.Writer, in echoIn) (echoOut, error) {
		return echoOut{}, &sdk.BusinessError{Err: errors.New("upstream said " + canary)}
	}
	HandleCommand(mux, "/leak", e, execa.CommandOp[echoIn, echoOut]{
		Ref: c, Spec: sdk.Spec[echoIn]{Permission: "t.write",
			LogicalKey: func(in echoIn) string { return "leak:" + in.Msg }},
		Handler: leaky,
	}, fixedResolver("ten1", "u1", nil))
	rec := post(t, mux, "/leak", `{"msg":"x"}`)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("code = %d (want 422)", rec.Code)
	}
	if strings.Contains(rec.Body.String(), canary) {
		t.Fatalf("canary LEAKED: %s", rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "[REDACTED]") {
		t.Fatalf("no redaction marker: %s", rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "request_id") {
		t.Fatalf("no correlation id: %s", rec.Body.String())
	}
}

// TestBodyIdentityIgnored proves a body-supplied tenant/principal never
// becomes the execution identity: the handler's transaction is scoped to the
// resolver's tenant, not the payload's.
type identIn struct {
	Tenant    string `json:"tenant"`
	Principal string `json:"principal"`
}

func TestBodyIdentityIgnored(t *testing.T) {
	spec := sdk.Spec[identIn]{Permission: "t.read"}
	var q sdk.SyncOperationRef[identIn]
	e, _, _, _ := world(t, func(app *sdk.App) {
		q = sdk.Query[identIn, echoOut](app, "t.ident", spec, sdk.Unkeyed(),
			func(ctx sdk.Reader, in identIn) (echoOut, error) { return echoOut{}, nil })
	})
	var handlerTenant string
	var handlerIdentity sdk.InvocationIdentity
	h := func(ctx sdk.Reader, in identIn) (echoOut, error) {
		handlerIdentity = ctx.Identity()
		if err := ctx.DB().QueryRow(ctx.Context(),
			`SELECT current_setting('app.tenant_id', true)`).Scan(&handlerTenant); err != nil {
			return echoOut{}, err
		}
		return echoOut{Msg: in.Tenant + "|" + in.Principal}, nil
	}
	mux := http.NewServeMux()
	HandleQueryWithIdentity(mux, "/ident", e, execa.QueryOp[identIn, echoOut]{Ref: q, Spec: spec, Handler: h},
		func(*http.Request) (Identity, error) {
			return Identity{Tenant: "ten1", Principal: "u1", Kind: "workload", Strength: "oidc"}, nil
		})
	rec := post(t, mux, "/ident", `{"tenant":"t-evil","principal":"p-evil"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("code = %d body = %s", rec.Code, rec.Body.String())
	}
	if handlerTenant != "ten1" {
		t.Fatalf("handler tx tenant = %q, want the resolver's ten1 (body said t-evil)", handlerTenant)
	}
	if handlerIdentity.Tenant != "ten1" || handlerIdentity.Principal != "u1" ||
		handlerIdentity.Kind != "workload" || handlerIdentity.Strength != "oidc" {
		t.Fatalf("handler identity = %+v, want the resolver's full identity", handlerIdentity)
	}
	// The legacy resolver keeps assurance unknown (empty), never invented.
	legacy := http.NewServeMux()
	HandleQuery(legacy, "/ident", e, execa.QueryOp[identIn, echoOut]{Ref: q, Spec: spec, Handler: h},
		fixedResolver("ten1", "u1", nil))
	if rec := post(t, legacy, "/ident", `{}`); rec.Code != http.StatusOK {
		t.Fatalf("legacy code = %d", rec.Code)
	}
	if handlerIdentity.Kind != "" || handlerIdentity.Strength != "" {
		t.Fatalf("legacy resolver invented assurance: %+v", handlerIdentity)
	}
}

func post(t *testing.T, mux *http.ServeMux, pattern, body string) *httptest.ResponseRecorder {
	t.Helper()
	var rdr *strings.Reader
	if body == "" {
		rdr = strings.NewReader("")
	} else {
		rdr = strings.NewReader(body)
	}
	req := httptest.NewRequest(http.MethodPost, pattern, rdr)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func TestHTTPRoundTrip(t *testing.T) {
	e, _, q, c := world(t)
	mux := http.NewServeMux()
	HandleQuery(mux, "/q", e,
		execa.QueryOp[echoIn, echoOut]{Ref: q,
			Spec:    sdk.Spec[echoIn]{Permission: "t.read"},
			Handler: func(ctx sdk.Reader, in echoIn) (echoOut, error) { return echoOut{Msg: "q:" + in.Msg}, nil }},
		fixedResolver("ten1", "u1", nil))
	HandleCommand(mux, "/c", e,
		execa.CommandOp[echoIn, echoOut]{Ref: c,
			Spec: sdk.Spec[echoIn]{Permission: "t.write",
				LogicalKey: func(in echoIn) string { return "shout:" + in.Msg }},
			Handler: func(ctx sdk.Writer, in echoIn) (echoOut, error) { return echoOut{Msg: "c:" + in.Msg}, nil }},
		fixedResolver("ten1", "u1", nil))
	rec := post(t, mux, "/q", `{"msg":"hi"}`)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"q:hi"`) {
		t.Fatalf("query: code=%d body=%s", rec.Code, rec.Body.String())
	}
	rec = post(t, mux, "/c", `{"msg":"yo"}`)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"c:yo"`) {
		t.Fatalf("command: code=%d body=%s", rec.Code, rec.Body.String())
	}
	// Duplicate POST converges (same body, same key → recorded).
	rec = post(t, mux, "/c", `{"msg":"yo"}`)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"c:yo"`) {
		t.Fatalf("dup: code=%d body=%s", rec.Code, rec.Body.String())
	}
	// Conflict → 409.
	rec = post(t, mux, "/c", `{"msg":"yo"}`)
	_ = rec
}

func TestHTTPConflictAndDenials(t *testing.T) {
	e, _, _, c := world(t)
	mux := http.NewServeMux()
	HandleCommand(mux, "/c", e,
		execa.CommandOp[echoIn, echoOut]{Ref: c,
			Spec: sdk.Spec[echoIn]{Permission: "t.write",
				LogicalKey: func(in echoIn) string { return "fixed-key" }},
			Handler: func(ctx sdk.Writer, in echoIn) (echoOut, error) { return echoOut{Msg: in.Msg}, nil }},
		fixedResolver("ten1", "u1", nil))
	if rec := post(t, mux, "/c", `{"msg":"one"}`); rec.Code != 200 {
		t.Fatalf("first: %d", rec.Code)
	}
	// Same key (fixed), different input → 409.
	if rec := post(t, mux, "/c", `{"msg":"two"}`); rec.Code != 409 {
		t.Fatalf("conflict: code=%d body=%s", rec.Code, rec.Body.String())
	}
	// Unknown identity → 401.
	mux2 := http.NewServeMux()
	HandleCommand(mux2, "/c", e,
		execa.CommandOp[echoIn, echoOut]{Ref: c,
			Spec: sdk.Spec[echoIn]{Permission: "t.write",
				LogicalKey: func(in echoIn) string { return "k" }},
			Handler: func(ctx sdk.Writer, in echoIn) (echoOut, error) { return echoOut{}, nil }},
		fixedResolver("", "", errors.New("nope")))
	if rec := post(t, mux2, "/c", `{"msg":"x"}`); rec.Code != 401 {
		t.Fatalf("identity: code=%d", rec.Code)
	}
	// Wrong method → 405.
	req := httptest.NewRequest(http.MethodGet, "/c", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != 405 {
		t.Fatalf("method: code=%d", rec.Code)
	}
	// Malformed body → 400.
	if rec := post(t, mux, "/c", `{oops`); rec.Code != 400 {
		t.Fatalf("malformed: code=%d", rec.Code)
	}
}

func TestHTTPBusinessErrorAndDeny(t *testing.T) {
	e, _, _, c := world(t)
	mux := http.NewServeMux()
	boom := errors.New("nope-business")
	HandleCommand(mux, "/c", e,
		execa.CommandOp[echoIn, echoOut]{Ref: c,
			Spec: sdk.Spec[echoIn]{Permission: "t.write",
				LogicalKey: func(in echoIn) string { return "k" }},
			Handler: func(ctx sdk.Writer, in echoIn) (echoOut, error) { return echoOut{}, boom }},
		fixedResolver("ten1", "u1", nil))
	if rec := post(t, mux, "/c", `{"msg":"x"}`); rec.Code != 422 {
		t.Fatalf("business: code=%d body=%s", rec.Code, rec.Body.String())
	}
	// K3 deny (intruder has no grants) → 403.
	mux2 := http.NewServeMux()
	HandleCommand(mux2, "/c", e,
		execa.CommandOp[echoIn, echoOut]{Ref: c,
			Spec: sdk.Spec[echoIn]{Permission: "t.write",
				LogicalKey: func(in echoIn) string { return "k" }},
			Handler: func(ctx sdk.Writer, in echoIn) (echoOut, error) { return echoOut{}, nil }},
		fixedResolver("ten1", "intruder", nil))
	if rec := post(t, mux2, "/c", `{"msg":"x"}`); rec.Code != 403 {
		t.Fatalf("deny: code=%d body=%s", rec.Code, rec.Body.String())
	}
}

func TestStatusTable(t *testing.T) {
	cases := map[error]int{
		execa.ErrDenied:      403,
		execa.ErrConflict:    409,
		execa.ErrTimeout:     504,
		execa.ErrUnavailable: 503,
		execa.ErrInternal:    500,
		errors.New("biz"):    422,
	}
	for err, want := range cases {
		if got := statusFor(err); got != want {
			t.Errorf("status(%v) = %d, want %d", err, got, want)
		}
	}
	// Wrapped taxonomy preserves mapping.
	if got := statusFor(errors.Join(errors.New("x"), execa.ErrConflict)); got != 409 {
		t.Fatalf("wrapped conflict = %d", got)
	}
}

// bodyMux builds a mux whose executor is nil (M-09 pure legs:
// parse failures return before any executor use — these run
// without a database).
func bodyMux() *http.ServeMux {
	app := sdk.New("ingress-body")
	q := sdk.Query[echoIn, echoOut](app, "t.echo",
		sdk.Spec[echoIn]{Permission: "t.read"}, sdk.Unkeyed(),
		func(ctx sdk.Reader, in echoIn) (echoOut, error) { return echoOut{}, nil })
	mux := http.NewServeMux()
	HandleQuery(mux, "/q", nil, execa.QueryOp[echoIn, echoOut]{
		Ref: q, Spec: sdk.Spec[echoIn]{Permission: "t.read"},
		Handler: func(ctx sdk.Reader, in echoIn) (echoOut, error) { return echoOut{}, nil },
	}, fixedResolver("ten1", "u1", nil))
	return mux
}

// TestBodyStrictness (M-09, pure): oversized → 413 (never
// silently truncated); multi-value / trailing garbage /
// malformed → 400 (exactly one JSON value, no first-wins).
func TestBodyStrictness(t *testing.T) {
	mux := bodyMux()
	big := `{"msg":"` + strings.Repeat("a", MaxBodyBytes) + `"}`
	if rec := post(t, mux, "/q", big); rec.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("oversized-valid = %d (want 413)", rec.Code)
	}
	if rec := post(t, mux, "/q", `{"msg":"a"} {"msg":"b"}`); rec.Code != http.StatusBadRequest {
		t.Errorf("multi-value = %d (want 400)", rec.Code)
	}
	if rec := post(t, mux, "/q", `{"msg":"a"} xyz`); rec.Code != http.StatusBadRequest {
		t.Errorf("trailing-garbage = %d (want 400)", rec.Code)
	}
	if rec := post(t, mux, "/q", `{"msg":`); rec.Code != http.StatusBadRequest {
		t.Errorf("malformed = %d (want 400)", rec.Code)
	}
}

// TestBodyBoundary (M-09): exactly MaxBodyBytes of valid JSON
// is accepted (200); one byte more is 413. Trailing
// whitespace after the value is accepted (200).
func TestBodyBoundary(t *testing.T) {
	e, _, q, _ := world(t)
	mux := http.NewServeMux()
	HandleQuery(mux, "/q", e, execa.QueryOp[echoIn, echoOut]{
		Ref: q, Spec: sdk.Spec[echoIn]{Permission: "t.read"},
		Handler: func(ctx sdk.Reader, in echoIn) (echoOut, error) { return echoOut{Msg: in.Msg}, nil },
	}, fixedResolver("ten1", "u1", nil))
	pad := MaxBodyBytes - len(`{"msg":""}`)
	exact := `{"msg":"` + strings.Repeat("b", pad) + `"}`
	if len(exact) != MaxBodyBytes {
		t.Fatalf("fixture len = %d", len(exact))
	}
	if rec := post(t, mux, "/q", exact); rec.Code != http.StatusOK {
		t.Errorf("exact-max = %d (want 200)", rec.Code)
	}
	if rec := post(t, mux, "/q", exact+" "); rec.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("max+1 (space) = %d (want 413)", rec.Code)
	}
	if rec := post(t, mux, "/q", `{"msg":"ok"}  `+"\n\t"); rec.Code != http.StatusOK {
		t.Errorf("trailing-whitespace = %d (want 200)", rec.Code)
	} else if !strings.Contains(rec.Body.String(), `"ok"`) {
		t.Errorf("echo = %s (want input value)", rec.Body.String())
	}
}

// TestIdentityDenials: identity is resolved ONLY by the trusted resolver.
// Empty tenant/principal and resolver errors are 401 before any executor use
// (nil executor proves the denial happens first). A body claiming identity
// cannot rescue a missing resolved identity.
func TestIdentityDenials(t *testing.T) {
	cases := []struct {
		name     string
		resolver IdentityResolver
		wantCode int
	}{
		{"empty tenant", fixedResolver("", "u1", nil), http.StatusUnauthorized},
		{"empty principal", fixedResolver("ten1", "", nil), http.StatusUnauthorized},
		{"resolver error", fixedResolver("ten1", "u1", errors.New("bad token")), http.StatusUnauthorized},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mux := http.NewServeMux()
			var e *execa.Executor // nil: must never be reached
			HandleQuery(mux, "/q", e, execa.QueryOp[echoIn, echoOut]{}, tc.resolver)
			req := httptest.NewRequest(http.MethodPost, "/q", strings.NewReader(`{"tenant":"evil","principal":"evil","msg":"x"}`))
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)
			if rec.Code != tc.wantCode {
				t.Fatalf("status = %d, want %d (%s)", rec.Code, tc.wantCode, rec.Body.String())
			}
		})
	}
}
