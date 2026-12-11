package fly

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
)

// newTestConnectorClient builds a client for srv, failing the
// test on custody validation errors (G2-04 constructor).
func newTestConnectorClient(t *testing.T, srv *httptest.Server) *ConnectorClient {
	t.Helper()
	c, err := NewConnectorClient("test-token", srv.URL)
	if err != nil {
		t.Fatalf("NewConnectorClient: %v", err)
	}
	return c
}

// contractServer runs one scripted exchange: it asserts the request contract
// and serves the canned response. Every assertion failure fails the test.
func contractServer(t *testing.T, wantMethod, wantPath string, wantBody map[string]any, status int, response string) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != wantMethod {
			t.Errorf("method = %s, want %s", r.Method, wantMethod)
		}
		if r.URL.Path != wantPath {
			t.Errorf("path = %s, want %s", r.URL.Path, wantPath)
		}
		if auth := r.Header.Get("Authorization"); auth != "Bearer test-token" {
			t.Errorf("authorization header = %q, want bearer token", auth)
		}
		if wantBody != nil {
			if ct := r.Header.Get("Content-Type"); ct != "application/json" {
				t.Errorf("content-type = %q", ct)
			}
			var got map[string]any
			if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
				t.Errorf("decode request body: %v", err)
			}
			for k, v := range wantBody {
				wantJSON, _ := json.Marshal(v)
				gotJSON, _ := json.Marshal(got[k])
				if string(wantJSON) != string(gotJSON) {
					t.Errorf("body[%s] = %s, want %s", k, gotJSON, wantJSON)
				}
			}
		}
		w.WriteHeader(status)
		_, _ = w.Write([]byte(response))
	}))
}

func TestListConnectionsContract(t *testing.T) {
	srv := contractServer(t, http.MethodGet, "/v1/oauth/connections", nil, 200,
		`{"connections":[{"id":"conn_1","provider":"box","connection_type":"oauth",`+
			`"access_policy":{"allow_all":false,"allowed_endpoints":["/files/*"],"name_prefix":"studio-"},`+
			`"provider_account_id":"A1","transport":"http","usage_snippet":"curl X"}]}`)
	defer srv.Close()
	client := newTestConnectorClient(t, srv)
	conns, err := client.ListConnections(context.Background(), "")
	if err != nil {
		t.Fatalf("ListConnections: %v", err)
	}
	if len(conns) != 1 || conns[0].ID != "conn_1" || conns[0].Provider != "box" {
		t.Fatalf("connections = %+v", conns)
	}
	if conns[0].AccessPolicy.NamePrefix != "studio-" {
		t.Errorf("policy = %+v", conns[0].AccessPolicy)
	}
	if conns[0].GatewaySnippet != "curl X" {
		t.Errorf("snippet = %q", conns[0].GatewaySnippet)
	}
}

func TestListConnectionsProviderFilter(t *testing.T) {
	var gotQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		w.Write([]byte(`{"connections":[]}`))
	}))
	defer srv.Close()
	client := newTestConnectorClient(t, srv)
	if _, err := client.ListConnections(context.Background(), "slack"); err != nil {
		t.Fatal(err)
	}
	if gotQuery != "provider=slack" {
		t.Errorf("query = %q", gotQuery)
	}
}

func TestCreateCustomAPIContract(t *testing.T) {
	srv := contractServer(t, http.MethodPost, "/v1/oauth/connections/custom_api",
		map[string]any{
			"name": "acme", "base_api_url": "https://api.acme.example",
			"auth_method": "header", "access_token": "sk-test",
			"access_policy": map[string]any{"allow_all": false, "name_prefix": "studio-"},
		}, 201, `{"connection":{"id":"conn_acme","provider":"custom_api","connection_type":"api_key"}}`)
	defer srv.Close()
	client := newTestConnectorClient(t, srv)
	conn, err := client.CreateCustomAPI(context.Background(), CustomAPIRequest{
		Name: "acme", BaseAPIURL: "https://api.acme.example",
		AuthMethod: AuthHeader, AccessToken: "sk-test",
		AccessPolicy: &AccessPolicy{NamePrefix: "studio-"},
	})
	if err != nil {
		t.Fatalf("CreateCustomAPI: %v", err)
	}
	if conn.ID != "conn_acme" || conn.Provider != "custom_api" {
		t.Errorf("connection = %+v", conn)
	}
}

func TestCustomAPIErrorStatuses(t *testing.T) {
	for _, status := range []int{400, 401, 403, 422} {
		srv := contractServer(t, http.MethodPost, "/v1/oauth/connections/custom_api", nil, status, `{"error":"nope"}`)
		client := newTestConnectorClient(t, srv)
		_, err := client.CreateCustomAPI(context.Background(), CustomAPIRequest{})
		srv.Close()
		apiErr, ok := err.(*APIError)
		if !ok {
			t.Fatalf("status %d: error type %T, want *APIError", status, err)
		}
		if apiErr.Status != status {
			t.Errorf("status = %d, want %d", apiErr.Status, status)
		}
	}
}

func TestTestCustomAPIContract(t *testing.T) {
	srv := contractServer(t, http.MethodPost, "/v1/oauth/connections/custom_api/test",
		map[string]any{"connection_id": "conn_acme"}, 200,
		`{"status":"ok","message":"connected"}`)
	defer srv.Close()
	client := newTestConnectorClient(t, srv)
	res, err := client.TestCustomAPI(context.Background(), CustomAPITestRequest{ConnectionID: "conn_acme"})
	if err != nil {
		t.Fatalf("TestCustomAPI: %v", err)
	}
	if res.Status != "ok" || res.Message != "connected" {
		t.Errorf("result = %+v", res)
	}
}

func TestTestCustomAPIErrorStatus(t *testing.T) {
	srv := contractServer(t, http.MethodPost, "/v1/oauth/connections/custom_api/test", nil, 200,
		`{"status":"error","error":"bad credentials"}`)
	defer srv.Close()
	client := newTestConnectorClient(t, srv)
	res, err := client.TestCustomAPI(context.Background(), CustomAPITestRequest{ConnectionID: "c"})
	if err != nil {
		t.Fatalf("TestCustomAPI: %v", err)
	}
	if res.Status != "error" || !strings.Contains(res.Message, "bad credentials") {
		t.Errorf("result = %+v", res)
	}
}

func TestUpdateCustomAPIContract(t *testing.T) {
	srv := contractServer(t, http.MethodPut, "/v1/oauth/connections/custom_api/conn_acme",
		map[string]any{"description": "new"}, 200, `{}`)
	defer srv.Close()
	client := newTestConnectorClient(t, srv)
	if err := client.UpdateCustomAPI(context.Background(), "conn_acme",
		CustomAPIUpdateRequest{Description: "new"}); err != nil {
		t.Fatalf("UpdateCustomAPI: %v", err)
	}
	if err := client.UpdateCustomAPI(context.Background(), "", CustomAPIUpdateRequest{}); err == nil {
		t.Error("empty ID accepted, want error")
	}
}

// TestConnectorClientCustody pins G2-04 token custody: empty
// token refused, plaintext non-loopback refused, redirects
// refused without leaking, and server-echoed tokens redacted
// from APIError text.
func TestConnectorClientCustody(t *testing.T) {
	if _, err := NewConnectorClient("", "https://api.sprites.dev"); err == nil {
		t.Fatal("empty token accepted")
	}
	if _, err := NewConnectorClient("tok", "http://api.sprites.dev"); err == nil {
		t.Fatal("plaintext non-loopback base accepted")
	}
	if _, err := NewConnectorClient("tok", "ftp://api.sprites.dev"); err == nil {
		t.Fatal("non-http(s) scheme accepted")
	}
	if _, err := NewConnectorClient("tok", "https://api.sprites.dev"); err != nil {
		t.Fatalf("https base refused: %v", err)
	}

	// Redirect: refused, second hop never reached.
	var hits int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if r.URL.Path == "/v1/oauth/connections" {
			http.Redirect(w, r, "/elsewhere", http.StatusFound)
			return
		}
		_, _ = w.Write([]byte(`{"connections":[]}`))
	}))
	defer srv.Close()
	client := newTestConnectorClient(t, srv)
	if _, err := client.ListConnections(context.Background(), ""); err == nil ||
		!strings.Contains(err.Error(), "redirects rejected") {
		t.Fatalf("redirect not refused cleanly: %v", err)
	}
	if hits != 1 {
		t.Fatalf("redirect followed: hits = %d, want 1 (no second hop)", hits)
	}

	// Server error echoing the token: redacted from APIError.
	srv2 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error":"bad token test-token echoed"}`))
	}))
	defer srv2.Close()
	client2 := newTestConnectorClient(t, srv2)
	_, err := client2.ListConnections(context.Background(), "")
	if err == nil {
		t.Fatal("500-class response accepted")
	}
	if strings.Contains(err.Error(), "test-token") {
		t.Fatalf("token leaked into APIError: %v", err)
	}
	if !strings.Contains(err.Error(), "<redacted>") {
		t.Fatalf("expected redaction marker in APIError: %v", err)
	}

	// URL-escaped echo of a token containing a space must not
	// evade redaction (P13-05 ride-along).
	srv3 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error":"echo tok en and tok%20en verbatim"}`))
	}))
	defer srv3.Close()
	client3, err := NewConnectorClient("tok en", srv3.URL)
	if err != nil {
		t.Fatal(err)
	}
	_, err = client3.ListConnections(context.Background(), "")
	if err == nil {
		t.Fatal("escaped-echo response accepted")
	}
	if strings.Contains(err.Error(), "tok en") || strings.Contains(err.Error(), "tok%20en") {
		t.Fatalf("escaped token leaked into APIError: %v", err)
	}
}

// TestConnectorClientMinimization pins G2-04: default-deny
// policy synthesis + allow_all refusal, TestCustomAPI message
// redaction (incl. supplied access token), ClearAccessToken
// wiring, and per-call token-provider rotation.
func TestConnectorClientMinimization(t *testing.T) {
	var mu sync.Mutex
	var auths []string
	var bodies []map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		auths = append(auths, r.Header.Get("Authorization"))
		mu.Unlock()
		switch r.URL.Path {
		case "/v1/oauth/connections/custom_api":
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			mu.Lock()
			bodies = append(bodies, body)
			mu.Unlock()
			_, _ = w.Write([]byte(`{"connection":{"id":"c1","provider":"box","connection_type":"custom_api","access_policy":{"allow_all":false}}}`))
		case "/v1/oauth/connections/custom_api/test":
			_, _ = w.Write([]byte(`{"status":"error","message":"bad credential SENTINELACCESSTOK rejected"}`))
		case "/v1/oauth/connections":
			_, _ = w.Write([]byte(`{"connections":[]}`))
		default: // update PUT /v1/oauth/connections/custom_api/{id}
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			mu.Lock()
			bodies = append(bodies, body)
			mu.Unlock()
			w.WriteHeader(http.StatusNoContent)
		}
	}))
	defer srv.Close()
	ctx := context.Background()

	client, err := NewConnectorClient("mgmt-tok", srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	// Nil policy -> synthesized default-deny on the wire.
	if _, err := client.CreateCustomAPI(ctx, CustomAPIRequest{Name: "x", BaseAPIURL: "https://api.example.com"}); err != nil {
		t.Fatalf("create nil-policy: %v", err)
	}
	mu.Lock()
	lastBody := bodies[len(bodies)-1]
	mu.Unlock()
	pol, _ := lastBody["access_policy"].(map[string]any)
	if pol == nil || pol["allow_all"] != false {
		t.Fatalf("nil policy did not synthesize default-deny: %v", lastBody["access_policy"])
	}
	// Explicit allow_all refused, no request made.
	hitsBefore := len(auths)
	if _, err := client.CreateCustomAPI(ctx, CustomAPIRequest{Name: "x", BaseAPIURL: "https://api.example.com",
		AccessPolicy: &AccessPolicy{AllowAll: true}}); err == nil {
		t.Fatal("allow_all=true accepted")
	}
	mu.Lock()
	if len(auths) != hitsBefore {
		t.Fatalf("allow_all refusal still called provider (%d new hits)", len(auths)-hitsBefore)
	}
	mu.Unlock()

	// TestCustomAPI message redacts supplied access token.
	res, err := client.TestCustomAPI(ctx, CustomAPITestRequest{AccessToken: "SENTINELACCESSTOK", BaseAPIURL: "https://api.example.com"})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(res.Message, "SENTINELACCESSTOK") {
		t.Fatalf("access token leaked in test message: %q", res.Message)
	}

	// ClearAccessToken wiring + contradiction refusal.
	if err := client.UpdateCustomAPI(ctx, "c1", CustomAPIUpdateRequest{ClearAccessToken: true}); err != nil {
		t.Fatalf("update clear: %v", err)
	}
	mu.Lock()
	clearBody := bodies[len(bodies)-1]
	mu.Unlock()
	if clearBody["clear_access_token"] != true {
		t.Fatalf("clear_access_token not sent: %v", clearBody)
	}
	if err := client.UpdateCustomAPI(ctx, "c1", CustomAPIUpdateRequest{ClearAccessToken: true, AccessToken: "x"}); err == nil {
		t.Fatal("clear+set token accepted (contradictory)")
	}

	// Token provider rotation: per-call resolution.
	var n atomic.Int32
	rot, err := NewConnectorClientWithTokenProvider(func() string {
		if n.Add(1) == 1 {
			return "tok-one"
		}
		return "tok-two"
	}, srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := rot.ListConnections(ctx, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := rot.ListConnections(ctx, ""); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	gotAuths := append([]string(nil), auths...)
	mu.Unlock()
	found := map[string]bool{}
	for _, a := range gotAuths {
		found[a] = true
	}
	if !found["Bearer tok-one"] || !found["Bearer tok-two"] {
		t.Fatalf("rotation headers missing: %v", gotAuths)
	}
	// Empty provider resolution fails closed without a hit.
	empty, err := NewConnectorClientWithTokenProvider(func() string { return "" }, srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	hitsBefore = len(auths)
	if _, err := empty.ListConnections(ctx, ""); err == nil {
		t.Fatal("empty token provider accepted")
	}
	mu.Lock()
	if len(auths) != hitsBefore {
		t.Fatal("empty-token call reached provider")
	}
	mu.Unlock()
}
