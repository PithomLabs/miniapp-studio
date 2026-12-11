package broker

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

// rotatingExchanger simulates a provider that rotation-pins
// refresh tokens: only the most recently issued refresh is
// accepted; each exchange that succeeds returns the next
// refresh in sequence (until the script runs out).
type rotatingExchanger struct {
	mu       sync.Mutex
	accepted []string // refresh values presented, in order
	current  string
	next     []string
	access   string
}

func (r *rotatingExchanger) Exchange(_ context.Context, _, refresh string) (string, time.Duration, string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.accepted = append(r.accepted, refresh)
	if refresh != r.current {
		return "", 0, "", ErrInvalidGrant
	}
	rotated := ""
	if len(r.next) > 0 {
		rotated = r.next[0]
		r.next = r.next[1:]
		r.current = rotated
	}
	return r.access, time.Hour, rotated, nil
}

// TestBrokerMintRefreshRotationPersists pins G2-05 rotation
// handling: a provider-rotated refresh token returned by
// Exchange is sealed and persisted in the Mint finalize
// transaction (without bumping the credential generation),
// so the next Mint presents the rotated token instead of
// the dead one — and the first lease still Consumes.
func TestBrokerMintRefreshRotationPersists(t *testing.T) {
	ex := &rotatingExchanger{current: "refresh-1", next: []string{"refresh-2"}, access: "access-rot"}
	b, _ := testBroker(t, ex)
	ctx := context.Background()
	if err := b.Enroll(ctx, "ten1", "prov", []byte("refresh-1")); err != nil {
		t.Fatal(err)
	}
	lease1, access1, _, err := b.Mint(ctx, "ten1", "prov", "cap", intentFor("rot-1"), time.Minute, true)
	if err != nil {
		t.Fatalf("mint1: %v", err)
	}
	if access1 != "access-rot" {
		t.Fatalf("access1 = %q", access1)
	}
	// Lease minted in the same finalize as the rotation still
	// consumes (generation unchanged by rotation persistence).
	if err := b.Consume(ctx, "ten1", lease1, "cap", intentFor("rot-1")); err != nil {
		t.Fatalf("consume lease1 after rotation: %v", err)
	}
	// Second Mint must present the ROTATED refresh (the fake
	// rejects anything else with ErrInvalidGrant, which would
	// also auto-revoke — the pre-fix bug).
	lease2, _, _, err := b.Mint(ctx, "ten1", "prov", "cap", intentFor("rot-2"), time.Minute, true)
	if err != nil {
		t.Fatalf("mint2 (rotated refresh not persisted?): %v", err)
	}
	if err := b.Consume(ctx, "ten1", lease2, "cap", intentFor("rot-2")); err != nil {
		t.Fatalf("consume lease2: %v", err)
	}
	ex.mu.Lock()
	defer ex.mu.Unlock()
	if len(ex.accepted) != 2 || ex.accepted[0] != "refresh-1" || ex.accepted[1] != "refresh-2" {
		t.Fatalf("provider saw refreshes %v, want [refresh-1 refresh-2]", ex.accepted)
	}
}

// TestHTTPExchangerRotationParse pins wire handling: a
// refresh_token in the token response surfaces as newRefresh;
// its absence yields "" (presented refresh remains valid).
func TestHTTPExchangerRotationParse(t *testing.T) {
	mk := func(body string) *HTTPExchanger {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte(body))
		}))
		t.Cleanup(srv.Close)
		return &HTTPExchanger{Endpoint: srv.URL, ClientID: "id", ClientSecret: "sec"}
	}
	ex := mk(`{"access_token":"a1","expires_in":3600,"refresh_token":"r2"}`)
	access, ttl, rotated, err := ex.Exchange(context.Background(), "prov", "r1")
	if err != nil || access != "a1" || ttl != time.Hour || rotated != "r2" {
		t.Fatalf("rotated exchange = (%q,%v,%q,%v)", access, ttl, rotated, err)
	}
	ex2 := mk(`{"access_token":"a2","expires_in":60}`)
	_, _, rotated2, err := ex2.Exchange(context.Background(), "prov", "r1")
	if err != nil || rotated2 != "" {
		t.Fatalf("unrotated exchange rotated=%q err=%v, want empty", rotated2, err)
	}
	// Error paths keep the typed contract.
	ex3 := mk(`{"error":"invalid_grant"}`)
	if _, _, _, err := ex3.Exchange(context.Background(), "prov", "dead"); !errors.Is(err, ErrInvalidGrant) {
		t.Fatalf("invalid_grant err = %v", err)
	}
}
