package server

// Browser-driven intent intake (Roadmap A composer): POST
// /v1/intake/submit {"project_id","idempotency_key","title",
// "narrative_markdown"} with Authorization: Bearer <operator
// session token> → 200 receipt | 400 invalid | 401 bad token |
// 403 no budget envelope | 404 unknown project | 503 unavailable.
//
// Machine surface, headless-rule safe: JSON in/out, bearer auth
// resolved through the session table (no cookies, no HTML, no
// operator pages). Tenant and audit attribution come from the
// validated session, never client input — the same rule as the MCP
// intent.submit tool, with which this endpoint shares SubmitIntent
// and IntentSubmitRequest.Validate.

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/PithomLabs/miniapp-studio/mcp"
	"github.com/PithomLabs/miniapp-studio/store"
)

// maxSubmitBytes caps the submit body: 32KiB narrative plus the
// JSON envelope (mirrors the ceremony's 64KiB cap).
const maxSubmitBytes = 64 * 1024

// operatorAuthority is the audit authority kind for
// operator-session-driven submits (cf. the MCP principal classes).
const operatorAuthority = "operator"

func (s *Server) handleIntakeSubmit(w http.ResponseWriter, r *http.Request) {
	token, ok := bearerToken(r)
	if !ok {
		http.Error(w, `{"error":"bearer token required"}`, http.StatusUnauthorized)
		return
	}
	sess, err := store.New(s.pool).Lookup(r.Context(), store.HashToken(token))
	if err != nil {
		if errors.Is(err, store.ErrNoSession) {
			http.Error(w, `{"error":"intake refused"}`, http.StatusUnauthorized)
			return
		}
		http.Error(w, `{"error":"unavailable"}`, http.StatusServiceUnavailable)
		return
	}
	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxSubmitBytes))
	if err != nil {
		http.Error(w, `{"error":"body too large"}`, http.StatusBadRequest)
		return
	}
	var in mcp.IntentSubmitRequest
	dec := json.NewDecoder(strings.NewReader(string(raw)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&in); err != nil {
		http.Error(w, `{"error":"invalid arguments"}`, http.StatusBadRequest)
		return
	}
	if err := in.Validate(); err != nil {
		http.Error(w, `{"error":"invalid arguments"}`, http.StatusBadRequest)
		return
	}
	rec, err := s.SubmitIntent(r.Context(), sess.TenantID, mcp.IntentSubmission{
		ProjectID: in.ProjectID, Agent: sess.BindingID,
		AuthorityKind: operatorAuthority, AuthorityID: sess.BindingID,
		IdemKey: in.IdempotencyKey, Title: in.Title,
		Narrative: in.NarrativeMarkdown, BusinessCtx: in.BusinessContext,
	})
	if err != nil {
		// SubmitIntent's own error strings, matched in-package:
		// unknown project, missing budget envelope, else outage.
		// The project check is tenant-scoped, so 404 reveals
		// nothing across tenants.
		switch {
		case strings.Contains(err.Error(), "unknown project"):
			http.Error(w, `{"error":"unknown project"}`, http.StatusNotFound)
		case strings.Contains(err.Error(), "no budget envelope"):
			http.Error(w, `{"error":"no budget envelope","code":"budget"}`, http.StatusForbidden)
		default:
			http.Error(w, `{"error":"unavailable"}`, http.StatusServiceUnavailable)
		}
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"intent_id": rec.ID, "version": rec.Version,
		"digest": rec.Digest, "state": rec.State, "duplicate": rec.Duplicate,
	})
}

// bearerToken extracts the Authorization bearer token. Empty or
// malformed headers refuse (no ambient auth: possession only).
func bearerToken(r *http.Request) (string, bool) {
	token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok {
		return "", false
	}
	token = strings.TrimSpace(token)
	if token == "" {
		return "", false
	}
	return token, true
}
