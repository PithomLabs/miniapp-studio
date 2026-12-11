package httpbound

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"io"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func testServer() *Server {
	return NewServer(Config{
		ReadTimeout:  5000000000,
		WriteTimeout: 5000000000,
		MaxBodyBytes: 64,
	})
}

func TestHTTPBound_ServesRoutesWithHeaders(t *testing.T) {
	s := testServer()
	s.Mux().HandleFunc("GET /ping", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("pong"))
	})
	srv := httptest.NewServer(s.Handler())
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/ping")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if string(body) != "pong" {
		t.Fatalf("body = %q", body)
	}
	if resp.Header.Get("X-Content-Type-Options") != "nosniff" {
		t.Fatal("security headers missing")
	}
}

func TestHTTPBound_OversizeBodyRefused(t *testing.T) {
	s := testServer()
	s.Mux().HandleFunc("POST /ingest", func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.ReadAll(r.Body)
		w.WriteHeader(http.StatusOK)
	})
	srv := httptest.NewServer(s.Handler())
	defer srv.Close()
	resp, err := http.Post(srv.URL+"/ingest", "text/plain", strings.NewReader(strings.Repeat("x", 65)))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, want 413", resp.StatusCode)
	}
}

func TestHTTPBound_PanicBecomes500(t *testing.T) {
	s := testServer()
	s.Mux().HandleFunc("GET /boom", func(w http.ResponseWriter, r *http.Request) {
		panic("test boom")
	})
	srv := httptest.NewServer(s.Handler())
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/boom")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", resp.StatusCode)
	}
	if strings.Contains(string(body), "test boom") {
		t.Fatalf("panic detail leaked: %q", body)
	}
}

func TestHTTPBound_InvalidConfigPanics(t *testing.T) {
	for _, cfg := range []Config{
		{WriteTimeout: 1, MaxBodyBytes: 1},
		{ReadTimeout: 1, MaxBodyBytes: 1},
		{ReadTimeout: 1, WriteTimeout: 1},
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Fatalf("config %+v must panic", cfg)
				}
			}()
			_ = NewServer(cfg)
		}()
	}
}

func TestHTTPBound_TLSRequiresFiles(t *testing.T) {
	s := testServer()
	if err := s.ListenAndServeTLS("127.0.0.1:0", "", ""); err == nil {
		t.Fatal("expected error for missing cert/key")
	}
	if err := s.ListenAndServeTLS("127.0.0.1:0", "/nonexistent/cert", "/nonexistent/key"); err == nil {
		t.Fatal("expected error for unreadable cert/key")
	}
}

func TestHTTPBound_TLSServes(t *testing.T) {
	s := testServer()
	s.Mux().HandleFunc("GET /ping", func(w http.ResponseWriter, r *http.Request) {
		if r.TLS == nil {
			t.Error("non-TLS request reached a TLS server")
		}
		_, _ = w.Write([]byte("pong"))
	})
	certFile, keyFile := testCert(t)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	_ = ln.Close()
	done := make(chan error, 1)
	go func() { done <- s.ListenAndServeTLS(addr, certFile, keyFile) }()
	defer func() { _ = s.Close() }()
	var resp *http.Response
	client := &http.Client{Transport: &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
	}}
	for i := 0; i < 50; i++ {
		resp, err = client.Get("https://" + addr + "/ping")
		if err == nil {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if string(body) != "pong" {
		t.Fatalf("body = %q", body)
	}
	if resp.Header.Get("X-Content-Type-Options") != "nosniff" {
		t.Fatal("TLS path skips security headers")
	}
}

// testCert writes a throwaway self-signed cert for 127.0.0.1.
func testCert(t *testing.T) (certFile, keyFile string) {
	t.Helper()
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "test"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		IPAddresses:  []net.IP{net.ParseIP("127.0.0.1")},
	}
	der, err := x509.CreateCertificate(rand.Reader, &tmpl, &tmpl, &priv.PublicKey, priv)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	certFile = dir + "/cert.pem"
	keyFile = dir + "/key.pem"
	certOut, err := os.Create(certFile)
	if err != nil {
		t.Fatal(err)
	}
	if err := pem.Encode(certOut, &pem.Block{Type: "CERTIFICATE", Bytes: der}); err != nil {
		t.Fatal(err)
	}
	_ = certOut.Close()
	keyOut, err := os.OpenFile(keyFile, os.O_CREATE|os.O_WRONLY, 0600)
	if err != nil {
		t.Fatal(err)
	}
	privDER, err := x509.MarshalPKCS8PrivateKey(priv)
	if err != nil {
		t.Fatal(err)
	}
	if err := pem.Encode(keyOut, &pem.Block{Type: "PRIVATE KEY", Bytes: privDER}); err != nil {
		t.Fatal(err)
	}
	_ = keyOut.Close()
	return certFile, keyFile
}

func TestHTTPBound_ServeOnBoundListener(t *testing.T) {
	s := testServer()
	s.Mux().HandleFunc("GET /ping", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("pong"))
	})
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- s.Serve(l) }()
	var resp *http.Response
	for i := 0; i < 50; i++ {
		resp, err = http.Get("http://" + l.Addr().String() + "/ping")
		if err == nil {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if err != nil {
		t.Fatalf("serve never answered: %v", err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if string(body) != "pong" {
		t.Fatalf("body = %q, want pong", body)
	}
	// Graceful shutdown: Serve returns ErrServerClosed.
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := s.Shutdown(ctx); err != nil {
		t.Fatalf("shutdown: %v", err)
	}
	select {
	case err := <-done:
		if !errors.Is(err, http.ErrServerClosed) {
			t.Fatalf("serve err = %v, want ErrServerClosed", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Serve did not return after Shutdown")
	}
	if _, err := http.Get("http://" + l.Addr().String() + "/ping"); err == nil {
		t.Fatal("listener still accepts after Shutdown")
	}
}

func TestHTTPBound_ServeTLSRequiresValidPair(t *testing.T) {
	s := testServer()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	if err := s.ServeTLS(l, "", ""); err == nil {
		t.Fatal("expected error for missing cert/key")
	}
	if err := s.ServeTLS(l, "/nonexistent/cert", "/nonexistent/key"); err == nil {
		t.Fatal("expected error for unreadable cert/key")
	}
}

// TestReadyHandler pins G2-09d readiness semantics: 503
// before ready, 200 when ready (Manager.Ready wiring shape).
func TestReadyHandler(t *testing.T) {
	s := NewServer(Config{ReadTimeout: time.Second, WriteTimeout: time.Second, IdleTimeout: time.Second, MaxBodyBytes: 1024})
	ready := false
	s.HandleReady(func() bool { return ready })
	srv := httptest.NewServer(s.Handler())
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/readyz") //nolint:gosec // httptest loopback
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("unready status = %d, want 503", resp.StatusCode)
	}
	ready = true
	resp, err = http.Get(srv.URL + "/readyz") //nolint:gosec // httptest loopback
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("ready status = %d, want 200", resp.StatusCode)
	}
}
