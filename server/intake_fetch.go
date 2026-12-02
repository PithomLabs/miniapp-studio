package server

// W2 bundle-fetch endpoint (control plane): POST /v1/intake/fetch
// {"ref": "..."} → 200 bundle | 401 bad/expired/spent ref | 403
// oversize | 503 unconfigured. The ref is the sole credential: no
// session, no ambient auth — possession + single-use + expiry. Spent
// and expired refs answer identically (no spend oracle).

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/PithomLabs/miniapp-studio/intake"
)

func (s *Server) handleIntakeFetch(w http.ResponseWriter, r *http.Request) {
	if s.fetchKey == nil {
		http.Error(w, `{"error":"fetch unconfigured"}`, http.StatusServiceUnavailable)
		return
	}
	defer r.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(r.Body, 4096))
	if err != nil {
		http.Error(w, `{"error":"read"}`, http.StatusBadRequest)
		return
	}
	var body struct {
		Ref string `json:"ref"`
	}
	if err := json.Unmarshal(raw, &body); err != nil || body.Ref == "" {
		http.Error(w, `{"error":"ref required"}`, http.StatusBadRequest)
		return
	}
	bundle, err := intake.ServeFetch(r.Context(), s.pool, s.fetchKey, body.Ref, time.Now().UTC())
	if err != nil {
		var tooLarge *intake.FetchTooLarge
		if errors.As(err, &tooLarge) {
			http.Error(w, `{"error":"bundle too large","code":"oversize"}`, http.StatusForbidden)
			return
		}
		http.Error(w, `{"error":"fetch refused"}`, http.StatusUnauthorized)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(bundle)
}
