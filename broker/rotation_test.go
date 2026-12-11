package broker

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/PithomLabs/miniapp-studio/receipts"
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

// casRaceExchanger deterministically interleaves two Mints
// presenting the same refresh: the first blocks mid-exchange
// while the second completes a rotation; the first's
// finalize must then lose the CAS (superseded), never
// overwrite the winner's rotation.
type casRaceExchanger struct {
	mu      sync.Mutex
	calls   int
	current string
	entered chan struct{}
	release chan struct{}
	once    sync.Once
}

func (e *casRaceExchanger) Exchange(_ context.Context, _, refresh string) (string, time.Duration, string, error) {
	e.mu.Lock()
	e.calls++
	n := e.calls
	e.mu.Unlock()
	switch {
	case n == 1 && refresh == "refresh-1":
		e.once.Do(func() { close(e.entered) })
		<-e.release
		return "access-A", time.Hour, "refresh-A2", nil
	case refresh == "refresh-1":
		e.mu.Lock()
		e.current = "refresh-B2"
		e.mu.Unlock()
		return "access-B", time.Hour, "refresh-B2", nil
	case refresh == "refresh-B2":
		return "access-C", time.Hour, "", nil
	default:
		return "", 0, "", ErrInvalidGrant
	}
}

// TestBrokerRotationCASPins pins G2-05a: concurrent rotation
// finalize is CAS-guarded on the presented ciphertext.
func TestBrokerRotationCASPins(t *testing.T) {
	ex := &casRaceExchanger{current: "refresh-1", entered: make(chan struct{}), release: make(chan struct{})}
	b, _ := testBroker(t, ex)
	ctx := context.Background()
	if err := b.Enroll(ctx, "tenant-rot", "prov", []byte("refresh-1")); err != nil {
		t.Fatal(err)
	}
	errCh := make(chan error, 1)
	go func() {
		_, _, _, err := b.Mint(ctx, "tenant-rot", "prov", "cap", intentFor("raceA"), time.Minute, true)
		errCh <- err
	}()
	<-ex.entered
	// B completes first and rotates the stored refresh.
	leaseB, accessB, _, err := b.Mint(ctx, "tenant-rot", "prov", "cap", intentFor("raceB"), time.Minute, true)
	if err != nil || accessB != "access-B" {
		t.Fatalf("mint B: access=%q err=%v", accessB, err)
	}
	close(ex.release)
	if err := <-errCh; !errors.Is(err, ErrCredentialSuperseded) {
		t.Fatalf("racing mint A err = %v, want ErrCredentialSuperseded (CAS loss)", err)
	}
	// Winner's lease still consumes; next Mint presents the
	// winner's rotation (refresh-B2), never the loser's.
	if err := b.Consume(ctx, "tenant-rot", leaseB, "cap", intentFor("raceB")); err != nil {
		t.Fatalf("consume winner lease: %v", err)
	}
	if _, _, _, err := b.Mint(ctx, "tenant-rot", "prov", "cap", intentFor("raceC"), time.Minute, true); err != nil {
		t.Fatalf("mint C with winner rotation: %v", err)
	}
}

// TestBrokerReceiptAttributionAndFailures pins G2-05b:
// principal-threaded AuthorityID on success receipts and
// class-only failure receipts for mint/consume refusals.
func TestBrokerReceiptAttributionAndFailures(t *testing.T) {
	ex := &fakeExchanger{wantRefresh: "refresh-attr", access: "access-attr", ttl: time.Hour}
	b, owner := testBroker(t, ex)
	ctx := context.Background()
	b.WithEmitter(receipts.New(b.db))
	if err := b.Enroll(ctx, "tenant-em-3", "prov", []byte("refresh-attr")); err != nil {
		t.Fatal(err)
	}
	actx := WithPrincipal(ctx, "alice")
	leaseID, _, _, err := b.Mint(actx, "tenant-em-3", "prov", "cap", intentFor("attr1"), time.Minute, true)
	if err != nil {
		t.Fatal(err)
	}
	if err := b.Consume(actx, "tenant-em-3", leaseID, "cap", intentFor("attr1")); err != nil {
		t.Fatal(err)
	}
	// Failure receipts: unenrolled provider (load) + wrong-intent consume.
	bctx := WithPrincipal(ctx, "bob")
	if _, _, _, err := b.Mint(bctx, "tenant-em-3", "prov2", "cap", intentFor("attr2"), time.Minute, true); err == nil {
		t.Fatal("unenrolled mint accepted")
	}
	lease2, _, _, err := b.Mint(actx, "tenant-em-3", "prov", "cap", intentFor("attr3"), time.Minute, true)
	if err != nil {
		t.Fatal(err)
	}
	if err := b.Consume(actx, "tenant-em-3", lease2, "cap", intentFor("wrong")); err == nil {
		t.Fatal("wrong-intent consume accepted")
	}

	rows, err := owner.Query(ctx, `SELECT action, outcome, authority_id, details::text FROM app.audit_events WHERE tenant_id = 'tenant-em-3' ORDER BY id`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var dump strings.Builder
	type rec struct{ action, outcome, authority, details string }
	var recs []rec
	for rows.Next() {
		var r rec
		if err := rows.Scan(&r.action, &r.outcome, &r.authority, &r.details); err != nil {
			t.Fatal(err)
		}
		recs = append(recs, r)
		dump.WriteString(r.details)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	find := func(action, outcome, authority, substr string) bool {
		for _, r := range recs {
			if r.action == action && r.outcome == outcome && r.authority == authority && strings.Contains(r.details, substr) {
				return true
			}
		}
		return false
	}
	if !find("lease.minted", "ok", "alice", "attr-not-checked") && !find("lease.minted", "ok", "alice", "prov") {
		t.Fatalf("minted receipt with alice attribution missing: %+v", recs)
	}
	if !find("lease.consumed", "ok", "alice", "prov") {
		t.Fatalf("consumed receipt with alice attribution missing: %+v", recs)
	}
	if !find("lease.mint", "error", "bob", "not_found") {
		t.Fatalf("mint failure receipt (bob/not_found) missing: %+v", recs)
	}
	if !find("lease.consume", "error", "alice", "mismatch") {
		t.Fatalf("consume refusal receipt (alice/mismatch) missing: %+v", recs)
	}
	for _, leak := range []string{"refresh-attr", "access-attr"} {
		if strings.Contains(dump.String(), leak) {
			t.Fatalf("receipt details leaked %q", leak)
		}
	}
}

// kekRotExchanger returns a rotated refresh on its first
// exchange and accepts only that rotation afterwards.
type kekRotExchanger struct {
	mu      sync.Mutex
	current string
	calls   int
}

func (e *kekRotExchanger) Exchange(_ context.Context, _, refresh string) (string, time.Duration, string, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.calls++
	if refresh != e.current {
		return "", 0, "", ErrInvalidGrant
	}
	if e.calls == 1 {
		e.current = "refresh-k2"
		return "access-k1", time.Hour, "refresh-k2", nil
	}
	return "access-k2", time.Hour, "", nil
}

// TestBrokerKEKRotationDualRead pins G2-05c: dual-read across
// generations, rotation-persist writes the CURRENT kek_id,
// RotateKEK re-seals per credential, unknown kek_id fails
// closed.
func TestBrokerKEKRotationDualRead(t *testing.T) {
	k1 := make([]byte, 32)
	k2 := make([]byte, 32)
	for i := range k1 {
		k1[i] = byte(i + 1)
		k2[i] = byte(200 - i)
	}
	id1, id2 := KeyID(k1), KeyID(k2)
	ctx := context.Background()
	_, owner := testBroker(t, &kekRotExchanger{current: "refresh-k"})
	// testBroker already built a broker; rebuild explicit ones
	// over the same owner pool.
	ex := &kekRotExchanger{current: "refresh-k"}
	b1, err := New(k1, owner, ex)
	if err != nil {
		t.Fatal(err)
	}
	if err := b1.Enroll(ctx, "tenant-kek", "prov", []byte("refresh-k")); err != nil {
		t.Fatal(err)
	}
	// Ring broker (current=K2): dual-reads K1 ciphertext; the
	// mint's rotation persist seals under K2 + writes kek_id.
	b2, err := NewWithKeyRing(map[string][]byte{id1: k1, id2: k2}, id2, owner, ex)
	if err != nil {
		t.Fatal(err)
	}
	lease, access, _, err := b2.Mint(ctx, "tenant-kek", "prov", "cap", intentFor("kek1"), time.Minute, true)
	if err != nil {
		t.Fatalf("dual-read mint: %v", err)
	}
	if access != "access-k1" {
		t.Fatalf("access = %q", access)
	}
	var rowKek string
	if err := owner.QueryRow(ctx, `SELECT kek_id FROM studio.broker_credentials WHERE tenant_id='tenant-kek' AND provider='prov'`).Scan(&rowKek); err != nil {
		t.Fatal(err)
	}
	if rowKek != id2 {
		t.Fatalf("rotation persist kek_id = %q, want current %q", rowKek, id2)
	}
	if err := b2.Consume(ctx, "tenant-kek", lease, "cap", intentFor("kek1")); err != nil {
		t.Fatalf("consume after rotation: %v", err)
	}
	// RotateKEK on an already-K2 row is idempotent; a K2-only
	// ring then mints (presented refresh is the rotated one).
	if err := b2.RotateKEK(ctx, "tenant-kek", "prov", id2, k2); err != nil {
		t.Fatalf("RotateKEK (already current): %v", err)
	}
	b3, err := NewWithKeyRing(map[string][]byte{id2: k2}, id2, owner, ex)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, _, err := b3.Mint(ctx, "tenant-kek", "prov", "cap", intentFor("kek2"), time.Minute, true); err != nil {
		t.Fatalf("K2-only ring mint: %v", err)
	}
	// Tampered kek_id fails closed.
	if _, err := owner.Exec(ctx, `UPDATE studio.broker_credentials SET kek_id='deadbeef' WHERE tenant_id='tenant-kek' AND provider='prov'`); err != nil {
		t.Fatal(err)
	}
	// RotateKEK against the tampered row fails without
	// switching the caller's current key.
	if err := b1.RotateKEK(ctx, "tenant-kek", "prov", id2, k2); err == nil {
		t.Fatal("RotateKEK on unknown kek_id accepted")
	}
	if b1.curID != id1 {
		t.Fatalf("failed RotateKEK switched current: %q, want %q", b1.curID, id1)
	}
	if _, _, _, err := b3.Mint(ctx, "tenant-kek", "prov", "cap", intentFor("kek3"), time.Minute, true); err == nil {
		t.Fatal("unknown kek_id mint accepted")
	}
}
