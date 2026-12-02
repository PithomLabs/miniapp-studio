package intake

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/PithomLabs/miniapp-studio/store"
)

// ServedFile is one bundle member with bytes. Data is base64 in JSON.
type ServedFile struct {
	BoxID  string `json:"box_id"`
	Digest string `json:"digest"`
	Size   int    `json:"size"`
	Data   []byte `json:"data"`
}

// ServedBundle is the fetch response: manifest + members. Consumers
// MUST VerifyManifest before use; the digest here is the claim, not
// the proof.
type ServedBundle struct {
	ManifestID string       `json:"manifest_id"`
	Digest     string       `json:"digest"`
	Manifest   []byte       `json:"manifest"`
	Files      []ServedFile `json:"files"`
}

// FetchTooLarge reports a bundle over MaxBundleBytes: explicit
// refusal, never silent truncation.
type FetchTooLarge struct{ Size int64 }

func (e *FetchTooLarge) Error() string {
	return fmt.Sprintf("intake: bundle too large (%d bytes)", e.Size)
}

// ServeFetch authenticates one ref and serves its bundle: stateless
// verify (tenant for RLS scoping) → burn nonce → load manifest row →
// bind exact digest → load pinned blobs → enforce the byte cap. All
// DB legs run inside the claims tenant scope.
func ServeFetch(ctx context.Context, pool *pgxpool.Pool, key []byte, ref string, now time.Time) (ServedBundle, error) {
	var zero ServedBundle
	claims, err := VerifyStateless(key, ref, now)
	if err != nil {
		return zero, err
	}
	var out ServedBundle
	err = store.InTenantTx(ctx, pool, claims.Tenant, func(tx pgx.Tx) error {
		if _, err := VerifyAndBurn(ctx, tx, key, ref, now); err != nil {
			return err
		}
		var manifest []byte
		var digest string
		if err := tx.QueryRow(ctx, `
SELECT manifest, digest FROM studio.prompt_bundles WHERE tenant_id = $1 AND manifest_id = $2`,
			claims.Tenant, claims.Manifest).Scan(&manifest, &digest); err != nil {
			return fmt.Errorf("intake: bundle not found")
		}
		if digest != claims.Digest {
			return fmt.Errorf("intake: bundle digest substituted")
		}
		rows, err := tx.Query(ctx, `
SELECT b.digest, b.bytes, b.size_bytes
FROM studio.prompt_bundle_blobs j
JOIN studio.artifact_blobs b ON b.tenant_id = j.tenant_id AND b.digest = j.digest
WHERE j.tenant_id = $1 AND j.manifest_id = $2
ORDER BY b.digest ASC`,
			claims.Tenant, claims.Manifest)
		if err != nil {
			return err
		}
		defer rows.Close()
		var total int64
		out = ServedBundle{ManifestID: claims.Manifest, Digest: digest, Manifest: manifest}
		for rows.Next() {
			var f ServedFile
			var raw []byte
			var size int64
			if err := rows.Scan(&f.Digest, &raw, &size); err != nil {
				return err
			}
			total += size
			if total > MaxBundleBytes {
				return &FetchTooLarge{Size: total}
			}
			f.Data = raw
			f.Size = len(raw)
			out.Files = append(out.Files, f)
		}
		if err := rows.Err(); err != nil {
			return err
		}
		// Box IDs ride in the manifest (display + grouping), not the
		// junction: join them for the consumer's convenience.
		var m Manifest
		if err := json.Unmarshal(manifest, &m); err != nil {
			return fmt.Errorf("intake: stored manifest malformed")
		}
		byDigest := map[string]string{}
		for _, f := range m.Files {
			byDigest[f.Digest] = f.BoxID
		}
		for i := range out.Files {
			out.Files[i].BoxID = byDigest[out.Files[i].Digest]
		}
		return nil
	})
	if err != nil {
		return zero, err
	}
	return out, nil
}
