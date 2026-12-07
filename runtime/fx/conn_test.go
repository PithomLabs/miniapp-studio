package fx

// Connection transport conformance (v3 §11.2, B1 scope): pinning,
// path/header/method/body rules, redirect refusal, TLS posture.
// Pure httptest (loopback) + constructor validation; no DB.

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	sdk "github.com/PithomLabs/miniapp-studio/sdk"
)

func testConn(t *testing.T, srv *httptest.Server) *Conn {
	t.Helper()
	client := srv.Client()
	client.Timeout = 5 * time.Second
	c, err := NewConn(client, srv.URL, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestConnRoundTrip(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/echo" || r.URL.Query().Get("a") != "1" {
			t.Errorf("path=%s query=%s", r.URL.Path, r.URL.RawQuery)
		}
		w.Header().Set("X-Out", "v")
		w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()
	c := testConn(t, srv)
	resp, err := c.Do(context.Background(), sdk.ProviderRequest{
		Method: "POST", Path: "echo", Query: map[string]string{"a": "1"},
		Header: map[string]string{"X-In": "v"}, Body: []byte(`{}`),
	})
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 200 || string(resp.Body) != `{"ok":true}` || resp.Header["X-Out"] != "v" {
		t.Fatalf("resp = %+v", resp)
	}
}

func TestConnTLS(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`secure`))
	}))
	defer srv.Close()
	// Production posture: explicit trust root, no insecure flags.
	pool := x509.NewCertPool()
	pool.AddCert(srv.Certificate())
	client := srv.Client()
	client.Timeout = 5 * time.Second
	client.Transport.(*http.Transport).TLSClientConfig = &tls.Config{RootCAs: pool}
	c, err := NewConn(client, srv.URL, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := c.Do(context.Background(), sdk.ProviderRequest{Method: "GET", Path: "x"})
	if err != nil {
		t.Fatal(err)
	}
	if string(resp.Body) != "secure" {
		t.Fatalf("body = %q", resp.Body)
	}
}

func TestConnRejections(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`unreached`))
	}))
	defer srv.Close()
	c := testConn(t, srv)
	ctx := context.Background()
	bad := map[string]sdk.ProviderRequest{
		"absolute":     {Method: "GET", Path: "https://evil.test/x"},
		"schemeless":   {Method: "GET", Path: "//evil.test/x"},
		"empty":        {Method: "GET", Path: ""},
		"nul":          {Method: "GET", Path: "a\x00b"},
		"auth-header":  {Method: "GET", Path: "x", Header: map[string]string{"Authorization": "Bearer s3cr3t"}},
		"proxy-header": {Method: "GET", Path: "x", Header: map[string]string{"Proxy-Authorization": "x"}},
		"cookie":       {Method: "GET", Path: "x", Header: map[string]string{"Cookie": "s=x"}},
		"api-key":      {Method: "GET", Path: "x", Header: map[string]string{"X-Api-Key": "k"}},
		"trace":        {Method: "TRACE", Path: "x"},
		"connect":      {Method: "CONNECT", Path: "x"},
		"oversize-req": {Method: "POST", Path: "x", Body: make([]byte, (1<<20)+1)},
	}
	for name, req := range bad {
		if _, err := c.Do(ctx, req); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	if _, err := c.Do("not-a-context", sdk.ProviderRequest{Method: "GET", Path: "x"}); err == nil {
		t.Error("non-context accepted")
	}
	// Base-path escape: origin carries /api (tenant scope); ../..
	// leaving it must be rejected, in-base traversal allowed.
	client := srv.Client()
	client.Timeout = 5 * time.Second
	bc, err := NewConn(client, srv.URL+"/api", 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := bc.Do(ctx, sdk.ProviderRequest{Method: "GET", Path: "a/../../evil"}); err == nil {
		t.Error("base-path escape accepted")
	}
	if _, err := bc.Do(ctx, sdk.ProviderRequest{Method: "GET", Path: "sub/../ok"}); err != nil {
		t.Errorf("in-base traversal refused: %v", err)
	}
}

func TestConnRedirectAndOversizeResp(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/redir":
			http.Redirect(w, r, "http://evil.test/", http.StatusFound)
		case "/big":
			w.Write(make([]byte, (1<<20)+1))
		}
	}))
	defer srv.Close()
	c := testConn(t, srv)
	ctx := context.Background()
	if _, err := c.Do(ctx, sdk.ProviderRequest{Method: "GET", Path: "redir"}); err == nil {
		t.Error("redirect followed")
	}
	if _, err := c.Do(ctx, sdk.ProviderRequest{Method: "GET", Path: "big"}); err == nil {
		t.Error("oversize response accepted")
	}
}

func TestConnConstructorRefusals(t *testing.T) {
	client := &http.Client{Timeout: 5 * time.Second}
	if _, err := NewConn(nil, "https://x.test", 1); err == nil {
		t.Error("nil client accepted")
	}
	if _, err := NewConn(&http.Client{}, "https://x.test", 1); err == nil {
		t.Error("zero timeout accepted")
	}
	if _, err := NewConn(client, "https://x.test", 0); err == nil {
		t.Error("zero bound accepted")
	}
	if _, err := NewConn(client, "http://prod.test", 1); err == nil {
		t.Error("non-loopback http accepted")
	}
	if _, err := NewConn(client, "ftp://x.test", 1); err == nil {
		t.Error("ftp accepted")
	}
	if _, err := NewConn(client, "not-a-url", 1); err == nil {
		t.Error("relative origin accepted")
	}
	if _, err := NewConn(client, "https://prod.test", 1); err != nil {
		t.Errorf("https origin refused: %v", err)
	}
	if _, err := NewConn(client, "http://127.0.0.1:9", 1); err != nil {
		t.Errorf("loopback http refused: %v", err)
	}
}
