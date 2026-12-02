package server

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/PithomLabs/miniapp-studio/dbenv"
	"github.com/PithomLabs/miniapp-studio/fly"
	"github.com/PithomLabs/miniapp-studio/store"
	"github.com/PithomLabs/miniapp-studio/testdb"
)

func ownerPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	pool, err := store.NewPool(context.Background(), testdb.RunDSN(t), 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return pool
}

const (
	testTenant   = "t-web"
	testTenantB  = "t-web-b"
	testBinding  = "web-op"
	testBindingB = "web-op-b"
	testToken    = "web-operator-token-for-tests-only"
	testTokenB   = "web-operator-token-b-for-tests-only"
	testSvcCred  = "test-svc-cred"
	testSvcCredB = "test-svc-cred-b"
)

// testServer builds a full server against the test database with one
// provisioned operator. It fails the test when TEST_DATABASE_URL is unset.
func testServer(t *testing.T) (*Server, Config) {
	return testServerWith(t, nil, nil)
}

// testServerWith additionally injects Fly managers (fakes in tests).
func testServerWith(t *testing.T, sprites fly.SpriteManager, conns fly.ConnectorManager) (*Server, Config) {
	t.Helper()
	return testServerOn(t, testdb.RunDSN(t), sprites, conns)
}

// testServerOn builds the same server against an explicit database. The F12
// gate tests use it with a scratch database.
func testServerOn(t *testing.T, dsn string, sprites fly.SpriteManager, conns fly.ConnectorManager) (*Server, Config) {
	t.Helper()
	return bootServerOn(t, dsn, sprites, conns, true, nil)
}

// bootServerOn boots a server, truncating first unless told not to. The
// Phase A restart test boots a second server without truncating to prove a
// fresh process serves pre-existing rows. mutate adjusts the config before
// New for tests covering config-driven wiring.
func bootServerOn(t *testing.T, dsn string, sprites fly.SpriteManager, conns fly.ConnectorManager, truncate bool, mutate func(*Config)) (*Server, Config) {
	t.Helper()
	ctx := context.Background()
	testdb.FrameworkBaseline(t, dsn)
	owner, err := store.NewPool(ctx, dsn, 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(owner.Close)
	if err := store.MigrateOnce(ctx, dsn, testdb.Policy(t)); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	// Idempotent: the run database already carries the mirror, and
	// scratch F12 databases gain it right after their own migrate.
	if err := dbenv.GrantTestPrivileges(ctx, owner); err != nil {
		t.Fatalf("GrantTestPrivileges: %v", err)
	}
	if truncate {
		if _, err := owner.Exec(ctx, `TRUNCATE studio.sessions, studio.operators, studio.apps,
		studio.app_specs, studio.deployments, studio.runs`); err != nil {
			t.Fatalf("truncate: %v", err)
		}
		if _, err := owner.Exec(ctx, `TRUNCATE studio.conversations, studio.messages, studio.builds,
		studio.turns, studio.questions, studio.commands, studio.events,
		studio.conversation_stream, studio.artifacts, studio.approvals,
		studio.artifact_blobs, studio.artifact_verifications, studio.artifact_test_runs,
		studio.checkpoints`); err != nil {
			t.Fatalf("truncate conversations: %v", err)
		}
		// Framework invocation records carry idempotency outcomes (including
		// recorded failures) across tests; each test starts hermetic.
		if _, err := owner.Exec(ctx, `TRUNCATE app.invocations, app.audit_events`); err != nil {
			t.Fatalf("truncate invocations: %v", err)
		}
	}
	if err := store.UpsertOperator(ctx, owner, testTenant, testBinding, true); err != nil {
		t.Fatalf("UpsertOperator: %v", err)
	}
	if err := store.UpsertOperator(ctx, owner, testTenantB, testBindingB, true); err != nil {
		t.Fatalf("UpsertOperator B: %v", err)
	}
	sum := sha256.Sum256([]byte(testToken))
	sumB := sha256.Sum256([]byte(testTokenB))
	ops := map[string]any{"operators": []any{
		map[string]any{
			"tenant": testTenant, "binding": testBinding,
			"login_token_sha256":   hex.EncodeToString(sum[:]),
			"framework_credential": testSvcCred,
		},
		map[string]any{
			"tenant": testTenantB, "binding": testBindingB,
			"login_token_sha256":   hex.EncodeToString(sumB[:]),
			"framework_credential": testSvcCredB,
		},
	}}
	opsRaw, _ := json.Marshal(ops)
	dir := t.TempDir()
	opsFile := filepath.Join(dir, "ops.json")
	keysFile := filepath.Join(dir, "keys.json")
	grantsFile := filepath.Join(dir, "grants.json")
	if err := os.WriteFile(opsFile, opsRaw, 0o600); err != nil {
		t.Fatal(err)
	}
	keys := map[string]any{
		testSvcCred:  map[string]any{"agent": "svc-agent", "kind": "service", "id": "svc", "tenant": testTenant},
		testSvcCredB: map[string]any{"agent": "svc-agent-b", "kind": "service", "id": "svc-b", "tenant": testTenantB},
	}
	keysRaw, _ := json.Marshal(keys)
	if err := os.WriteFile(keysFile, keysRaw, 0o600); err != nil {
		t.Fatal(err)
	}
	grants := map[string]any{
		testTenant:  map[string]any{"studio-runner": "autonomous", "studio": "autonomous"},
		testTenantB: map[string]any{"studio-runner": "autonomous", "studio": "autonomous"},
	}
	grantsRaw, _ := json.Marshal(grants)
	if err := os.WriteFile(grantsFile, grantsRaw, 0o600); err != nil {
		t.Fatal(err)
	}
	appDSN := testdb.AppDSN(t, dsn)
	cfg := Config{
		ListenAddr: "127.0.0.1:0", DatabaseURL: appDSN, OwnerDatabaseURL: dsn,
		FrameworkKeys: keysFile, FrameworkGrants: grantsFile,
		Operators: []Operator{
			{Tenant: testTenant, Binding: testBinding,
				LoginTokenSHA256: hex.EncodeToString(sum[:]), FrameworkCredential: testSvcCred},
			{Tenant: testTenantB, Binding: testBindingB,
				LoginTokenSHA256: hex.EncodeToString(sumB[:]), FrameworkCredential: testSvcCredB},
		},
	}
	if mutate != nil {
		mutate(&cfg)
	}
	srv, err := New(ctx, cfg, Options{Sprites: sprites, Connectors: conns})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	t.Cleanup(func() {
		if err := srv.Close(); err != nil {
			t.Errorf("server close: %v", err)
		}
	})
	return srv, cfg
}

func doRequest(t *testing.T, srv *Server, method, target, body string, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	t.Helper()
	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, target, reader)
	if body != "" {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	if method == http.MethodPost {
		req.Header.Set("Origin", "http://example.com")
	}
	for _, c := range cookies {
		req.AddCookie(c)
	}
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	return rec
}
func TestHealthzReadyz(t *testing.T) {
	srv, _ := testServer(t)
	if rec := doRequest(t, srv, http.MethodGet, "/healthz", ""); rec.Code != 200 {
		t.Errorf("healthz = %d", rec.Code)
	}
	if rec := doRequest(t, srv, http.MethodGet, "/readyz", ""); rec.Code != 200 {
		t.Errorf("readyz = %d", rec.Code)
	}
}
