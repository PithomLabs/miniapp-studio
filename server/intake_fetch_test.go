package server

// W2-attributed tests for the bundle-fetch endpoint.

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/PithomLabs/miniapp-studio/intake"
	"github.com/PithomLabs/miniapp-studio/orch"
	"github.com/PithomLabs/miniapp-studio/store"
	"github.com/PithomLabs/miniapp-studio/testdb"
)

var fetchTestKey = []byte("0123456789abcdef0123456789abcdef")

func bootFetchServer(t *testing.T) *Server {
	t.Helper()
	srv, _ := bootServerOn(t, testdb.RunDSN(t), nil, nil, false, func(cfg *Config) {
		cfg.IntakeFetchSecret = hex.EncodeToString(fetchTestKey)
	})
	if srv.fetchKey == nil {
		t.Fatal("fetch key not wired from config")
	}
	return srv
}

func seedFetchBundle(t *testing.T, srv *Server, tn string) string {
	t.Helper()
	ctx := context.Background()
	// Seeds run on the owner pool: the server pool is the least-
	// privilege test role (mirrored grants), which rightly cannot
	// plant rows the runtime could never write. Same run DB.
	owner := ownerPool(t)
	blob := []byte("bundle-bytes")
	bsum := sha256.Sum256(blob)
	sum := hex.EncodeToString(bsum[:])
	var digest string
	// Sequential transactions: FreezeBundle opens its own tx, so the
	// blob row must commit first (a nested call cannot see the open
	// outer row and trips the junction FK).
	var ownerName string
	var epoch int64
	err := store.InTenantTx(ctx, owner, tn, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `
INSERT INTO studio.artifact_blobs (tenant_id, digest, bytes, size_bytes)
VALUES ($1, $2, $3, $4) ON CONFLICT DO NOTHING`,
			tn, sum, blob, len(blob)); err != nil {
			return err
		}
		l, err := orch.Acquire(ctx, tx, tn, "cursor", "c/f", "seed", 600)
		if err != nil {
			return err
		}
		ownerName, epoch = l.Owner, l.Epoch
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	files := []intake.ManifestFile{{BoxID: "f1", Version: "v1", Name: "a.md", Digest: sum, Size: int64(len(blob)), MediaType: "text/markdown"}}
	raw, d, err := intake.AssembleManifest(tn, "c", "f", files, intake.Grouping{Rule: "single-scan"}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	digest = d
	if _, _, err := intake.FreezeBundle(ctx, owner, tn, ownerName, epoch, "c", "f", raw, d, []string{sum}); err != nil {
		t.Fatal(err)
	}
	return digest
}

func postFetch(t *testing.T, srv *Server, ref string) *httptest.ResponseRecorder {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"ref": ref})
	req := httptest.NewRequest(http.MethodPost, "/v1/intake/fetch", strings.NewReader(string(body)))
	rec := httptest.NewRecorder()
	srv.mux.ServeHTTP(rec, req)
	return rec
}

func TestIntakeFetchRoundTrip(t *testing.T) {
	srv := bootFetchServer(t)
	const tn = "srv-fetch-1"
	digest := seedFetchBundle(t, srv, tn)
	now := time.Now().UTC()
	ref, err := intake.IssueFetchRef(fetchTestKey, tn, digest, digest, 5*time.Minute, now)
	if err != nil {
		t.Fatal(err)
	}
	rec := postFetch(t, srv, ref)
	if rec.Code != http.StatusOK {
		t.Fatalf("fetch status = %d (%s)", rec.Code, rec.Body.String())
	}
	var bundle intake.ServedBundle
	if err := json.Unmarshal(rec.Body.Bytes(), &bundle); err != nil {
		t.Fatal(err)
	}
	if bundle.Digest != digest || len(bundle.Files) != 1 || string(bundle.Files[0].Data) != "bundle-bytes" {
		t.Fatalf("bundle = %+v", bundle)
	}
	if err := intake.VerifyManifest(bundle.Manifest, bundle.Digest); err != nil {
		t.Fatalf("served manifest fails verify: %v", err)
	}
	// Spent ref fails identically to garbage (401, no oracle).
	if rec := postFetch(t, srv, ref); rec.Code != http.StatusUnauthorized {
		t.Fatalf("replay status = %d, want 401", rec.Code)
	}
	if rec := postFetch(t, srv, "v1.bad.bad"); rec.Code != http.StatusUnauthorized {
		t.Fatalf("garbage status = %d, want 401", rec.Code)
	}
}

func TestIntakeFetchUnconfigured(t *testing.T) {
	srv, _ := bootServerOn(t, testdb.RunDSN(t), nil, nil, false, nil)
	rec := postFetch(t, srv, "v1.a.b")
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("unconfigured status = %d, want 503", rec.Code)
	}
}
