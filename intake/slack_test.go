package intake

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func signSlack(secret []byte, ts string, body []byte) string {
	mac := hmac.New(sha256.New, secret)
	fmt.Fprintf(mac, "v0:%s:", ts)
	mac.Write(body)
	return "v0=" + hex.EncodeToString(mac.Sum(nil))
}

func TestVerifySlackSignature(t *testing.T) {
	secret := []byte("test-signing-secret")
	body := []byte(`{"type":"event_callback"}`)
	now := time.Now().UTC()
	ts := fmt.Sprint(now.Unix())
	sig := signSlack(secret, ts, body)
	if err := VerifySlackSignature(secret, ts, sig, body, now); err != nil {
		t.Fatalf("valid sig: %v", err)
	}
	if err := VerifySlackSignature(secret, ts, sig, []byte(`{"type":"x"}`), now); err == nil {
		t.Fatal("tampered body verified")
	}
	if err := VerifySlackSignature([]byte("wrong"), ts, sig, body, now); err == nil {
		t.Fatal("wrong key verified")
	}
	old := fmt.Sprint(now.Add(-6 * time.Minute).Unix())
	if err := VerifySlackSignature(secret, old, signSlack(secret, old, body), body, now); err == nil {
		t.Fatal("stale event verified")
	}
	if err := VerifySlackSignature(nil, ts, sig, body, now); err == nil {
		t.Fatal("unconfigured verifier accepted")
	}
	if err := VerifySlackSignature(secret, "notanumber", sig, body, now); err == nil {
		t.Fatal("bad timestamp accepted")
	}
}

func TestParseSlackEvent(t *testing.T) {
	e, err := ParseSlackEvent([]byte(`{"type":"url_verification","challenge":"abc","event_id":"","team_id":""}`))
	if err != nil || e.Challenge != "abc" {
		t.Fatalf("challenge = %+v %v", e, err)
	}
	raw := []byte(`{"type":"event_callback","event_id":"Ev1","team_id":"T1","event":{"type":"message","user":"U1","text":"hi","channel":"C1","thread_ts":"1.0","ts":"1.1"}}`)
	e, err = ParseSlackEvent(raw)
	if err != nil || e.Event.User != "U1" || e.Event.Thread != "1.0" {
		t.Fatalf("event = %+v %v", e, err)
	}
	if _, err := ParseSlackEvent([]byte(`{"type":"event_callback","event_id":"x","team_id":"t","unknown_field":1}`)); err == nil {
		t.Fatal("unknown field accepted")
	}
	if _, err := ParseSlackEvent([]byte(`{"type":"nope"}`)); err == nil {
		t.Fatal("unknown type accepted")
	}
}

func TestPostMessageHappy(t *testing.T) {
	ctx := context.Background()
	var sawToken, sawPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sawToken = r.Header.Get("Authorization")
		sawPath = r.URL.Path
		w.Write([]byte(`{"ok":true,"ts":"1.0"}`))
	}))
	defer srv.Close()
	ts, err := PostMessage(ctx, srv.Client(), srv.URL, "test-token-1", "C", "1.0", "hi")
	if err != nil || ts != "1.0" {
		t.Fatalf("post = %q %v", ts, err)
	}
	if sawToken != "Bearer test-token-1" || sawPath != "/chat.postMessage" {
		t.Fatalf("token/path = %q %q", sawToken, sawPath)
	}
}

func TestPostClientBounded(t *testing.T) {
	if DefaultPostClient.Timeout != 30*time.Second {
		t.Fatalf("default post timeout = %v, want 30s", DefaultPostClient.Timeout)
	}
	// Nil client takes the bounded default (fast server proves the
	// path; the var pins the bound).
	ctx := context.Background()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"ok":true,"ts":"1.0"}`))
	}))
	defer srv.Close()
	if _, err := PostMessage(ctx, nil, srv.URL, "t", "C", "", "hi"); err != nil {
		t.Fatalf("nil-client post: %v", err)
	}
}

func TestPostMessageErrors(t *testing.T) {
	ctx := context.Background()
	limited := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Retry-After", "3")
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer limited.Close()
	if _, err := PostMessage(ctx, limited.Client(), limited.URL, "t", "C", "", "hi"); err == nil {
		t.Fatal("429 accepted")
	} else if rl, ok := err.(*RateLimitedError); !ok || rl.RetryAfter != 3*time.Second {
		t.Fatalf("429 gave %v", err)
	}
	badauth := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"ok":false,"error":"token_revoked"}`))
	}))
	defer badauth.Close()
	if _, err := PostMessage(ctx, badauth.Client(), badauth.URL, "t", "C", "", "hi"); err == nil {
		t.Fatal("revoked token accepted")
	} else if _, ok := err.(*ScopeError); !ok {
		t.Fatalf("revoked gave %v", err)
	}
	if _, err := PostMessage(ctx, nil, "", "", "C", "", "hi"); err == nil {
		t.Fatal("empty token accepted")
	}
}
