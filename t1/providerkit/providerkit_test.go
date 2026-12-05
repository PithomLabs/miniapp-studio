package providerkit

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestProviderkit_GetJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Api-Key") != "k" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"a":1}`))
	}))
	t.Cleanup(srv.Close)
	c := NewClient(ClientConfig{Timeout: 5 * time.Second, MaxBodyBytes: 1 << 20})
	var out struct {
		A int `json:"a"`
	}
	if err := c.GetJSON(context.Background(), srv.URL, map[string]string{"X-Api-Key": "k"}, &out); err != nil {
		t.Fatal(err)
	}
	if out.A != 1 {
		t.Fatalf("decoded = %+v", out)
	}
}

func TestProviderkit_NormalizesErrors(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte(`{"error":{"code":"busy","message":"x"}}`))
	}))
	t.Cleanup(srv.Close)
	c := NewClient(ClientConfig{Timeout: 5 * time.Second, MaxBodyBytes: 1 << 20})
	var out struct{}
	err := c.GetJSON(context.Background(), srv.URL, nil, &out)
	var perr *Error
	if !errors.As(err, &perr) {
		t.Fatalf("err = %T %v, want *Error", err, err)
	}
	if perr.Status != 503 || !perr.Retryable {
		t.Fatalf("err = %+v, want 503 retryable", perr)
	}
}

func TestProviderkit_TimeoutAndBounds(t *testing.T) {
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(300 * time.Millisecond)
	}))
	t.Cleanup(slow.Close)
	c := NewClient(ClientConfig{Timeout: 50 * time.Millisecond, MaxBodyBytes: 1 << 20})
	var out struct{}
	if err := c.GetJSON(context.Background(), slow.URL, nil, &out); err == nil {
		t.Fatal("slow provider must time out")
	}
	big := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(strings.Repeat("x", 100)))
	}))
	t.Cleanup(big.Close)
	c2 := NewClient(ClientConfig{Timeout: 5 * time.Second, MaxBodyBytes: 8})
	if err := c2.GetJSON(context.Background(), big.URL, nil, &out); err == nil {
		t.Fatal("oversize body must be refused")
	}
}

func TestProviderkit_WebhookVerify(t *testing.T) {
	body := []byte(`{"event":"x"}`)
	mac := hmac.New(sha256.New, []byte("whsec"))
	mac.Write(body)
	sig := "sha256=" + hex.EncodeToString(mac.Sum(nil))
	if err := VerifyWebhook([]byte("whsec"), body, sig); err != nil {
		t.Fatalf("valid = %v", err)
	}
	if err := VerifyWebhook([]byte("whsec"), body, "sha256=deadbeef"); err == nil {
		t.Fatal("forged signature accepted")
	}
	if err := VerifyWebhook([]byte("other"), body, sig); err == nil {
		t.Fatal("wrong secret accepted")
	}
}

func TestProviderkit_NoBodyLeakOnError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`internal sql syntax error near 'foo'`))
	}))
	t.Cleanup(srv.Close)
	c := NewClient(ClientConfig{Timeout: 5 * time.Second, MaxBodyBytes: 1 << 20})
	var out struct{}
	err := c.GetJSON(context.Background(), srv.URL, nil, &out)
	if err == nil || strings.Contains(err.Error(), "sql syntax") {
		t.Fatalf("provider internals leaked: %v", err)
	}
}

func TestProviderkit_AmbiguityClassification(t *testing.T) {
	newClient := func(d time.Duration) *Client {
		return NewClient(ClientConfig{Timeout: d, MaxBodyBytes: 1 << 20})
	}
	// Definite failures: provider positively rejected or never reached.
	отказаCases := map[string]func() error{
		"4xx": func() error {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusBadRequest)
			}))
			defer srv.Close()
			var out map[string]any
			return newClient(time.Second).PostJSON(context.Background(), srv.URL, nil, map[string]int{"a": 1}, &out)
		},
		"5xx-response": func() error {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusInternalServerError)
			}))
			defer srv.Close()
			var out map[string]any
			return newClient(time.Second).PostJSON(context.Background(), srv.URL, nil, map[string]int{"a": 1}, &out)
		},
		"refused": func() error {
			var out map[string]any
			return newClient(200*time.Millisecond).PostJSON(context.Background(), "http://127.0.0.1:1/x", nil, map[string]int{"a": 1}, &out)
		},
		"dns": func() error {
			var out map[string]any
			return newClient(2*time.Second).PostJSON(context.Background(), "http://nonexistent.invalid/x", nil, map[string]int{"a": 1}, &out)
		},
		"bad-url": func() error {
			var out map[string]any
			return newClient(time.Second).PostJSON(context.Background(), "http://[::1]:x/", nil, map[string]int{"a": 1}, &out)
		},
	}
	for name, fn := range отказаCases {
		if err := fn(); err == nil {
			t.Fatalf("%s: expected error", name)
		} else if Ambiguous(err) {
			t.Fatalf("%s: definite failure classified ambiguous: %v", name, err)
		}
	}
	// Ambiguous: the provider may have accepted the request.
	ambiguousCases := map[string]func() error{
		"timeout": func() error {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				time.Sleep(2 * time.Second)
			}))
			defer srv.Close()
			var out map[string]any
			return newClient(100*time.Millisecond).PostJSON(context.Background(), srv.URL, nil, map[string]int{"a": 1}, &out)
		},
		"reset-mid-response": func() error {
			ln, err := net.Listen("tcp", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			defer ln.Close()
			go func() {
				if c, err := ln.Accept(); err == nil {
					buf := make([]byte, 4096)
					_, _ = c.Read(buf) // consume request, then die
					c.Close()
				}
			}()
			var out map[string]any
			return newClient(2*time.Second).PostJSON(context.Background(), "http://"+ln.Addr().String()+"/x", nil, map[string]int{"a": 1}, &out)
		},
	}
	for name, fn := range ambiguousCases {
		if err := fn(); err == nil {
			t.Fatalf("%s: expected error", name)
		} else if !Ambiguous(err) {
			t.Fatalf("%s: ambiguous outcome not flagged: %v", name, err)
		}
	}
	if Ambiguous(nil) {
		t.Fatal("nil must not be ambiguous")
	}
	// Fail-safe: unrecognized error shapes default ambiguous
	// (never record maybe-sent as definitely-failed).
	if !Ambiguous(errors.New("weird opaque failure")) {
		t.Fatal("opaque error must default ambiguous")
	}
}
