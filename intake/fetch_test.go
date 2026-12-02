package intake

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/PithomLabs/miniapp-studio/store"
)

func testFetchKey() []byte { return []byte("0123456789abcdef0123456789abcdef") }

func TestFetchRoundTrip(t *testing.T) {
	now := time.Now().UTC()
	ref, err := IssueFetchRef(testFetchKey(), "tn", "m1", "d1", 5*time.Minute, now)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(ref, "v1.") {
		t.Fatalf("ref shape %q", ref)
	}
	claims, err := VerifyStateless(testFetchKey(), ref, now.Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if claims.Tenant != "tn" || claims.Manifest != "m1" || claims.Digest != "d1" {
		t.Fatalf("claims = %+v", claims)
	}
	if _, err := VerifyStateless(testFetchKey(), ref, now.Add(6*time.Minute)); err == nil {
		t.Fatal("expired ref verified")
	}
	if _, err := VerifyStateless([]byte("short"), ref, now); err == nil {
		t.Fatal("short key accepted")
	}
	if _, err := IssueFetchRef(testFetchKey(), "tn", "m", "d", 0, now); err == nil {
		t.Fatal("zero TTL accepted")
	}
}

func TestFetchTamperRefused(t *testing.T) {
	now := time.Now().UTC()
	ref, err := IssueFetchRef(testFetchKey(), "tn", "m1", "d1", 5*time.Minute, now)
	if err != nil {
		t.Fatal(err)
	}
	// Flip a payload byte: signature must fail.
	bad := ref[:10] + "X" + ref[11:]
	if _, err := VerifyStateless(testFetchKey(), bad, now); err == nil {
		t.Fatal("tampered ref verified")
	}
	// Wrong key: signature must fail.
	if _, err := VerifyStateless([]byte("ffffffffffffffffffffffffffffffff"), ref, now); err == nil {
		t.Fatal("wrong-key ref verified")
	}
	for _, malformed := range []string{"", "v1.", "v1.a", "v2.a.b", "v1.!!!.???"} {
		if _, err := VerifyStateless(testFetchKey(), malformed, now); err == nil {
			t.Fatalf("malformed ref %q verified", malformed)
		}
	}
}

func TestVerifyAndBurnSingleUseDB(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	const tn = "i-fetch-1"
	now := time.Now().UTC()
	ref, err := IssueFetchRef(testFetchKey(), tn, "m1", "d1", 5*time.Minute, now)
	if err != nil {
		t.Fatal(err)
	}
	burn := func() error {
		return store.InTenantTx(ctx, pool, tn, func(tx pgx.Tx) error {
			_, err := VerifyAndBurn(ctx, tx, testFetchKey(), ref, now)
			return err
		})
	}
	if err := burn(); err != nil {
		t.Fatalf("first burn: %v", err)
	}
	if err := burn(); err == nil {
		t.Fatal("replayed ref verified (nonce not single-use)")
	}
}
