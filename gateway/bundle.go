package gateway

// W2 generator-side bundle delivery: the sprite fetches the bundle
// from Studio over HTTPS, verifies the digest BEFORE use (I-D4), and
// reports. Mismatch refuses with typed evidence; the task pauses for
// reconciliation upstream — the sprite never generates from
// unverified bytes.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/PithomLabs/miniapp-studio/intake"
)

// FetchBundle POSTs one fetch ref to the Studio endpoint and decodes
// the bundle. Auth failures are scope/fatal (never retried blindly);
// transport + 5xx are transient.
// DefaultFetchClient bounds bundle fetches (P3-5): 60s covers
// multi-MB downloads; callers SHOULD pass their own client, but nil
// must never mean unbounded.
var DefaultFetchClient = &http.Client{Timeout: 60 * time.Second}

func FetchBundle(ctx context.Context, client *http.Client, fetchURL, ref string) (intake.ServedBundle, error) {
	var zero intake.ServedBundle
	if fetchURL == "" || ref == "" {
		return zero, &intake.FatalError{Msg: "fetch requires endpoint + ref"}
	}
	if client == nil {
		client = DefaultFetchClient
	}
	raw, _ := json.Marshal(map[string]string{"ref": ref})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, fetchURL, bytes.NewReader(raw))
	if err != nil {
		return zero, &intake.FatalError{Msg: err.Error()}
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return zero, &intake.TransientError{Msg: err.Error()}
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, intake.MaxBundleBytes+1<<20))
	if err != nil {
		return zero, &intake.TransientError{Msg: err.Error()}
	}
	switch {
	case resp.StatusCode >= 200 && resp.StatusCode < 300:
		var out intake.ServedBundle
		if err := json.Unmarshal(body, &out); err != nil {
			return zero, &intake.FatalError{Msg: "bad bundle body"}
		}
		return out, nil
	case resp.StatusCode == http.StatusUnauthorized:
		return zero, &intake.ScopeError{Msg: "fetch refused"}
	case resp.StatusCode == http.StatusForbidden:
		return zero, &intake.FatalError{Msg: "fetch forbidden (oversize or scope)"}
	case resp.StatusCode >= 500:
		return zero, &intake.TransientError{Msg: fmt.Sprintf("fetch status %d", resp.StatusCode)}
	default:
		return zero, &intake.FatalError{Msg: fmt.Sprintf("fetch status %d", resp.StatusCode)}
	}
}

func (s *Server) bundleDeliver(ctx context.Context, payload map[string]any) (int, []byte) {
	if s.IntakeFetchURL == "" {
		return http.StatusInternalServerError, commandError("no_fetch_endpoint", "generator has no fetch endpoint")
	}
	manifestID := strField(payload, "manifest_id")
	digest := strField(payload, "digest")
	ref := strField(payload, "ref")
	if manifestID == "" || digest == "" || ref == "" {
		return http.StatusBadRequest, commandBody(map[string]any{"error": "manifest_id, digest, and ref required"})
	}
	bundle, err := FetchBundle(ctx, nil, s.IntakeFetchURL, ref)
	if err != nil {
		var te *intake.TransientError
		if errors.As(err, &te) {
			return http.StatusServiceUnavailable, commandError("fetch_transient", te.Msg)
		}
		return http.StatusBadRequest, commandError("fetch_refused", err.Error())
	}
	if bundle.ManifestID != manifestID || bundle.Digest != digest {
		return http.StatusBadRequest, commandError("bundle_substituted", "delivered bundle is not the commanded one")
	}
	if err := intake.VerifyManifest(bundle.Manifest, bundle.Digest); err != nil {
		return http.StatusBadRequest, commandError("digest_mismatch", "bundle digest mismatch: refusing to generate")
	}
	return http.StatusOK, commandBody(map[string]any{
		"verified": true, "manifest_id": bundle.ManifestID, "files": len(bundle.Files),
	})
}
