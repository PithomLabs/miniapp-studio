package fx

// R5-F01/F02 regression battery: the payload identity is serialized across
// principals and the legacy exception is confined to pre-migration rows.
// DB legs need TEST_MINIAPP_DATABASE_URL (Docker PG18 lane).

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"

	"github.com/PithomLabs/miniapp-studio/kernel/authz"
)

func grantFxTwoPrincipals(t *testing.T, ctx context.Context, g *GrantStore) {
	t.Helper()
	for _, subj := range []string{"u1", "u2"} {
		if err := g.Grant(ctx, "t", subj, "op:fx", "effect.execute"); err != nil {
			t.Fatal(err)
		}
	}
}

// TestAuthorizeAttemptConcurrentTwoPrincipals is the R5-F01 proof: two
// principals holding DIFFERENT grant rows race on one identity with
// different payloads. Exactly one may authorize.
func TestAuthorizeAttemptConcurrentTwoPrincipals(t *testing.T) {
	pool, g := fxWorld(t)
	ctx := context.Background()
	grantFxTwoPrincipals(t, ctx, g)
	const identities = 25
	for i := 0; i < identities; i++ {
		key := fmt.Sprintf("race-%d", i)
		start := make(chan struct{})
		errs := make([]error, 2)
		var wg sync.WaitGroup
		for j, subj := range []string{"u1", "u2"} {
			wg.Add(1)
			go func(j int, subj string) {
				defer wg.Done()
				<-start
				perm := authz.Permission{Subject: subj, Object: "op:fx", Operation: "effect.execute"}
				digest := "sha256:A"
				if j == 1 {
					digest = "sha256:B"
				}
				_, errs[j] = AuthorizeAttempt(ctx, pool, g, perm, "t", "ns", key, 1, digest)
			}(j, subj)
		}
		close(start)
		wg.Wait()
		winners := 0
		for _, err := range errs {
			switch {
			case err == nil:
				winners++
			case !errors.Is(err, ErrAttemptDenied):
				t.Fatalf("%s: unexpected error %v", key, err)
			}
		}
		if winners != 1 {
			t.Fatalf("%s: %d authorized winners, want exactly 1 (%v)", key, winners, errs)
		}
		var distinct int
		if err := pool.QueryRow(ctx, `SELECT count(DISTINCT request_digest)
FROM miniapp_effect_attempt_authz WHERE tenant = 't' AND namespace = 'ns' AND op_key = $1`, key).Scan(&distinct); err != nil {
			t.Fatal(err)
		}
		if distinct != 1 {
			t.Fatalf("%s: %d distinct digests authorized", key, distinct)
		}
	}
}

// TestAuthorizeAttemptCrossPrincipalSamePayload: identical payloads still
// converge for different principals.
func TestAuthorizeAttemptCrossPrincipalSamePayload(t *testing.T) {
	pool, g := fxWorld(t)
	ctx := context.Background()
	grantFxTwoPrincipals(t, ctx, g)
	for _, subj := range []string{"u1", "u2"} {
		perm := authz.Permission{Subject: subj, Object: "op:fx", Operation: "effect.execute"}
		if _, err := AuthorizeAttempt(ctx, pool, g, perm, "t", "ns", "same", 1, "sha256:A"); err != nil {
			t.Fatalf("%s: same payload denied: %v", subj, err)
		}
	}
	var rows, distinct int
	if err := pool.QueryRow(ctx, `SELECT count(*), count(DISTINCT request_digest)
FROM miniapp_effect_attempt_authz WHERE tenant = 't' AND namespace = 'ns' AND op_key = 'same'`).Scan(&rows, &distinct); err != nil {
		t.Fatal(err)
	}
	if rows != 2 || distinct != 1 {
		t.Fatalf("rows=%d distinct=%d, want 2/1", rows, distinct)
	}
}

// TestAuthorizeAttemptEmptyDigestRejected is the R5-F02 proof: an empty
// digest can never create an identity, while a genuine legacy row stays
// compatible and the DB constraint forbids new unbound rows.
func TestAuthorizeAttemptEmptyDigestRejected(t *testing.T) {
	pool, g := fxWorld(t)
	ctx := context.Background()
	grantFxTwoPrincipals(t, ctx, g)
	if _, err := AuthorizeAttempt(ctx, pool, g, fxPerm, "t", "ns", "k-empty", 1, ""); !errors.Is(err, ErrAttemptDenied) {
		t.Fatalf("empty digest err = %v, want ErrAttemptDenied", err)
	}
	var n int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM miniapp_effect_attempt_authz WHERE op_key = 'k-empty'`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("empty digest wrote %d rows", n)
	}
	// A pre-migration row is explicitly legacy and remains readable.
	if _, err := pool.Exec(ctx, `INSERT INTO miniapp_effect_attempt_authz
(tenant, namespace, op_key, attempt, principal, version, request_digest, legacy)
VALUES ('t','ns','k-legacy',1,'u1',1,'',true)`); err != nil {
		t.Fatal(err)
	}
	if _, err := AuthorizeAttempt(ctx, pool, g, fxPerm, "t", "ns", "k-legacy", 2, "sha256:A"); err != nil {
		t.Fatalf("legacy row conflicted: %v", err)
	}
	// The database itself refuses a new unbound (non-legacy empty) row.
	if _, err := pool.Exec(ctx, `INSERT INTO miniapp_effect_attempt_authz
(tenant, namespace, op_key, attempt, principal, version, request_digest, legacy)
VALUES ('t','ns','k-bad',1,'u1',1,'',false)`); err == nil {
		t.Fatal("database accepted a non-legacy empty digest")
	}
}
