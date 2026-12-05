package webauth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestWebauth_CreateValidateRoundTrip(t *testing.T) {
	st := NewMemory()
	sess, token, err := st.Create(context.Background(), SessionIn{Principal: "op-1", Tenant: "acme", TTL: time.Hour})
	if err != nil {
		t.Fatal(err)
	}
	if token == "" || sess.ID == "" {
		t.Fatal("empty id/token")
	}
	got, err := st.Validate(context.Background(), token)
	if err != nil {
		t.Fatalf("validate = %v", err)
	}
	if got.Principal != "op-1" || got.Tenant != "acme" || got.ID != sess.ID {
		t.Fatalf("got = %+v", got)
	}
}

func TestWebauth_UnknownAndExpiredRefused(t *testing.T) {
	st := NewMemory()
	if _, err := st.Validate(context.Background(), "nope"); err == nil {
		t.Fatal("unknown token accepted")
	}
	_, token, err := st.Create(context.Background(), SessionIn{Principal: "p", Tenant: "t", TTL: 20 * time.Millisecond})
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(50 * time.Millisecond)
	if _, err := st.Validate(context.Background(), token); err == nil {
		t.Fatal("expired session accepted")
	}
}

func TestWebauth_Revoke(t *testing.T) {
	st := NewMemory()
	_, token, err := st.Create(context.Background(), SessionIn{Principal: "p", Tenant: "t", TTL: time.Hour})
	if err != nil {
		t.Fatal(err)
	}
	if err := st.Revoke(context.Background(), token); err != nil {
		t.Fatal(err)
	}
	if _, err := st.Validate(context.Background(), token); err == nil {
		t.Fatal("revoked session accepted")
	}
	if err := st.Revoke(context.Background(), "nope"); err == nil {
		t.Fatal("revoking unknown token must fail")
	}
}

func TestWebauth_Rotate(t *testing.T) {
	st := NewMemory()
	_, old, err := st.Create(context.Background(), SessionIn{Principal: "p", Tenant: "t", TTL: time.Hour})
	if err != nil {
		t.Fatal(err)
	}
	_, fresh, err := st.Rotate(context.Background(), old)
	if err != nil {
		t.Fatalf("rotate = %v", err)
	}
	if fresh == old {
		t.Fatal("rotated token identical")
	}
	if _, err := st.Validate(context.Background(), old); err == nil {
		t.Fatal("pre-rotation token still valid (fixation)")
	}
	if _, err := st.Validate(context.Background(), fresh); err != nil {
		t.Fatalf("rotated token invalid: %v", err)
	}
}

func TestWebauth_CookieRoundTrip(t *testing.T) {
	w := httptest.NewRecorder()
	SetCookie(w, "tok-123")
	resp := w.Result()
	defer resp.Body.Close()
	var c *http.Cookie
	for _, cc := range resp.Cookies() {
		if cc.Name == CookieName {
			c = cc
		}
	}
	if c == nil {
		t.Fatal("no session cookie set")
	}
	if !c.HttpOnly || !c.Secure || c.SameSite != http.SameSiteStrictMode || c.Path != "/" {
		t.Fatalf("weak cookie flags: %+v", c)
	}
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.AddCookie(c)
	tok, err := FromRequest(r)
	if err != nil || tok != "tok-123" {
		t.Fatalf("round trip = %q, %v", tok, err)
	}
	if _, err := FromRequest(httptest.NewRequest(http.MethodGet, "/", nil)); err == nil {
		t.Fatal("missing cookie accepted")
	}
}
