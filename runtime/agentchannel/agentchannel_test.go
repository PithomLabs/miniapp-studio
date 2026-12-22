package agentchannel

// Hermetic contract tests for the Role 2a turn transport: token integrity,
// time/audience bounds, key rotation, one-time replay, and the ingress
// resolver's refusal to take identity from the body.

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

var testNow = time.Date(2026, time.December, 22, 12, 0, 0, 0, time.UTC)

func testKeyring() Keyring {
	return Keyring{Current: Key{ID: "k1", Secret: bytes.Repeat([]byte{1}, 32)}}
}

func testMinter(now time.Time) Minter {
	return Minter{Keyring: testKeyring(), Audience: "core.example", TTL: time.Minute,
		Now: func() time.Time { return now }}
}

func testVerifier(now time.Time, replay ReplayStore) Verifier {
	return Verifier{Keyring: testKeyring(), Audience: "core.example",
		Now: func() time.Time { return now }, Replay: replay}
}

func mint(t *testing.T, m Minter) (string, Claims) {
	t.Helper()
	tok, c, err := m.Mint("ten1", "user-1", "spr-1", "invoice.read", "workload")
	if err != nil {
		t.Fatal(err)
	}
	return tok, c
}

func TestMintVerifyRoundTrip(t *testing.T) {
	tok, want := mint(t, testMinter(testNow))
	got, err := testVerifier(testNow, NewMemoryReplay()).Verify(context.Background(), tok)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("claims = %+v, want %+v", got, want)
	}
	if got.Tenant != "ten1" || got.Principal != "user-1" || got.Sprite != "spr-1" || got.Operation != "invoice.read" {
		t.Fatalf("claims = %+v", got)
	}
}

func TestVerifyRefusesTamper(t *testing.T) {
	tok, _ := mint(t, testMinter(testNow))
	parts := strings.Split(tok, ".")
	// Flip one payload character (base64url-safe).
	p := []byte(parts[2])
	if p[0] == 'A' {
		p[0] = 'B'
	} else {
		p[0] = 'A'
	}
	tampered := strings.Join([]string{parts[0], parts[1], string(p), parts[3]}, ".")
	if _, err := testVerifier(testNow, NewMemoryReplay()).Verify(context.Background(), tampered); !errors.Is(err, ErrSignature) {
		t.Fatalf("tampered payload err = %v, want ErrSignature", err)
	}
	// Flip one signature character.
	s := []byte(parts[3])
	if s[0] == 'A' {
		s[0] = 'B'
	} else {
		s[0] = 'A'
	}
	bad := strings.Join([]string{parts[0], parts[1], parts[2], string(s)}, ".")
	if _, err := testVerifier(testNow, NewMemoryReplay()).Verify(context.Background(), bad); !errors.Is(err, ErrSignature) {
		t.Fatalf("tampered signature err = %v, want ErrSignature", err)
	}
}

func TestVerifyTimeAndAudienceBounds(t *testing.T) {
	tok, _ := mint(t, testMinter(testNow))
	// Expiry is strict: a token is invalid at exactly its exp second.
	if _, err := testVerifier(testNow.Add(time.Minute), NewMemoryReplay()).Verify(context.Background(), tok); !errors.Is(err, ErrExpired) {
		t.Fatalf("exact-expiry err = %v, want ErrExpired", err)
	}
	if _, err := testVerifier(testNow.Add(2*time.Minute), NewMemoryReplay()).Verify(context.Background(), tok); !errors.Is(err, ErrExpired) {
		t.Fatalf("expired err = %v, want ErrExpired", err)
	}
	if _, err := testVerifier(testNow.Add(-2*time.Minute), NewMemoryReplay()).Verify(context.Background(), tok); !errors.Is(err, ErrClaims) {
		t.Fatalf("future-issued err = %v, want ErrClaims", err)
	}
	v := testVerifier(testNow, NewMemoryReplay())
	v.Audience = "other.example"
	if _, err := v.Verify(context.Background(), tok); !errors.Is(err, ErrAudience) {
		t.Fatalf("audience err = %v, want ErrAudience", err)
	}
}

func TestClaimsRequireTokenID(t *testing.T) {
	c := Claims{Version: Version, Tenant: "t", Principal: "p", Audience: "a", Sprite: "s",
		IssuedAt: 1, ExpiresAt: 61}
	if err := c.Validate(time.Unix(10, 0), "a"); !errors.Is(err, ErrClaims) {
		t.Fatalf("missing jti err = %v, want ErrClaims", err)
	}
}

func TestMintRefusesMissingIdentity(t *testing.T) {
	for _, tc := range []struct{ tenant, principal, sprite string }{
		{"", "p", "s"}, {"t", "", "s"}, {"t", "p", ""},
	} {
		if _, _, err := testMinter(testNow).Mint(tc.tenant, tc.principal, tc.sprite, "", ""); !errors.Is(err, ErrClaims) {
			t.Fatalf("Mint(%q,%q,%q) err = %v, want ErrClaims", tc.tenant, tc.principal, tc.sprite, err)
		}
	}
}

func TestKeyRotationAndUnknownKid(t *testing.T) {
	old := Key{ID: "k0", Secret: bytes.Repeat([]byte{9}, 32)}
	m := testMinter(testNow)
	m.Keyring = Keyring{Current: Key{ID: "k1", Secret: bytes.Repeat([]byte{1}, 32)}, Previous: []Key{old}}
	tok, _ := mint(t, m)
	// Current key verifies.
	if _, err := testVerifier(testNow, NewMemoryReplay()).Verify(context.Background(), tok); err != nil {
		t.Fatal(err)
	}
	// A token signed by the previous key still verifies during rotation.
	m.Keyring = Keyring{Current: old}
	oldTok, _ := mint(t, m)
	v := testVerifier(testNow, NewMemoryReplay())
	v.Keyring = Keyring{Current: Key{ID: "k1", Secret: bytes.Repeat([]byte{1}, 32)}, Previous: []Key{old}}
	if _, err := v.Verify(context.Background(), oldTok); err != nil {
		t.Fatalf("previous-key token: %v", err)
	}
	// An unknown kid fails.
	v.Keyring = Keyring{Current: Key{ID: "k1", Secret: bytes.Repeat([]byte{1}, 32)}}
	if _, err := v.Verify(context.Background(), oldTok); !errors.Is(err, ErrSignature) {
		t.Fatalf("unknown kid err = %v, want ErrSignature", err)
	}
}

func TestKeyringValidation(t *testing.T) {
	m := testMinter(testNow)
	m.Keyring = Keyring{Current: Key{ID: "short", Secret: []byte("tiny")}}
	if _, _, err := m.Mint("t", "p", "s", "", ""); !errors.Is(err, ErrKeyring) {
		t.Fatalf("short key err = %v, want ErrKeyring", err)
	}
	m.Keyring = Keyring{Current: Key{ID: "k1", Secret: bytes.Repeat([]byte{1}, 32)},
		Previous: []Key{{ID: "k1", Secret: bytes.Repeat([]byte{2}, 32)}}}
	if _, _, err := m.Mint("t", "p", "s", "", ""); !errors.Is(err, ErrKeyring) {
		t.Fatalf("duplicate kid err = %v, want ErrKeyring", err)
	}
}

func TestReplayRefusedOnce(t *testing.T) {
	replay := NewMemoryReplay()
	tok, _ := mint(t, testMinter(testNow))
	if _, err := testVerifier(testNow, replay).Verify(context.Background(), tok); err != nil {
		t.Fatal(err)
	}
	if _, err := testVerifier(testNow, replay).Verify(context.Background(), tok); !errors.Is(err, ErrReplay) {
		t.Fatalf("second presentation err = %v, want ErrReplay", err)
	}
}

func TestVerifierRequiresReplayStore(t *testing.T) {
	tok, _ := mint(t, testMinter(testNow))
	if _, err := testVerifier(testNow, nil).Verify(context.Background(), tok); err == nil {
		t.Fatal("verifier without a replay store accepted a token")
	}
}

// TestResolverIgnoresBodyAndLoop drives the reference Role 2a loop: the Core
// mints per turn, the fake Sprite presents the token with a hostile body, and
// the resolver returns only token identity.
func TestResolverIgnoresBodyAndLoop(t *testing.T) {
	replay := NewMemoryReplay()
	v := testVerifier(testNow, replay)
	resolver := v.Resolver()
	var turns int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tenant, principal, err := resolver(r)
		if err != nil {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		if tenant != "ten1" || principal != "user-1" {
			http.Error(w, "wrong identity", http.StatusForbidden)
			return
		}
		turns++
		fmt.Fprintf(w, "%s/%s", tenant, principal)
	}))
	defer srv.Close()

	m := testMinter(testNow)
	var last string
	for i := 0; i < 3; i++ {
		tok, _ := mint(t, m)
		last = tok
		req, err := http.NewRequest(http.MethodPost, srv.URL, io.NopCloser(strings.NewReader(`{"tenant":"evil","principal":"evil"}`)))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Authorization", "Bearer "+tok)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK || string(body) != "ten1/user-1" {
			t.Fatalf("turn %d: %d %q", i, resp.StatusCode, body)
		}
	}
	if turns != 3 {
		t.Fatalf("turns = %d, want 3", turns)
	}
	// Replaying the last turn's token is refused.
	req, _ := http.NewRequest(http.MethodPost, srv.URL, nil)
	req.Header.Set("Authorization", "Bearer "+last)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("replayed turn status = %d, want 401", resp.StatusCode)
	}
	if turns != 3 {
		t.Fatalf("replay advanced the loop (turns = %d)", turns)
	}
}

func TestBearerTokenStrict(t *testing.T) {
	for _, h := range []string{"", "Basic abc", "Bearer", "Bearer ", "Bearer a b"} {
		r := httptest.NewRequest(http.MethodPost, "/", nil)
		if h != "" {
			r.Header.Set("Authorization", h)
		}
		if _, err := BearerToken(r); err == nil {
			t.Fatalf("header %q accepted", h)
		}
	}
	r := httptest.NewRequest(http.MethodPost, "/", nil)
	r.Header.Set("Authorization", "Bearer ok-token")
	if tok, err := BearerToken(r); err != nil || tok != "ok-token" {
		t.Fatalf("valid bearer = %q, %v", tok, err)
	}
}
