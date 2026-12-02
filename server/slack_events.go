package server

// W2 Slack Events receiver (control plane): POST /v1/slack/events.
// Verify (HMAC + freshness) BEFORE accept; resolve actor (deny on
// unknown); dedup by provider event ID; enqueue; 200 fast (Slack
// retries on slow/5xx — retries collapse in dedup). url_verification
// answers its challenge. No session, no Origin check: HMAC is the
// credential.

import (
	"encoding/json"
	"io"
	"net/http"
	"time"

	"github.com/PithomLabs/miniapp-studio/intake"
)

func (s *Server) handleSlackEvents(w http.ResponseWriter, r *http.Request) {
	if len(s.slackSecret) == 0 {
		http.Error(w, `{"error":"slack unconfigured"}`, http.StatusServiceUnavailable)
		return
	}
	defer r.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(r.Body, intake.MaxSlackBody+1))
	if err != nil || int64(len(raw)) > intake.MaxSlackBody {
		http.Error(w, `{"error":"body too large"}`, http.StatusBadRequest)
		return
	}
	if err := intake.VerifySlackSignature(s.slackSecret, r.Header.Get("X-Slack-Request-Timestamp"), r.Header.Get("X-Slack-Signature"), raw, time.Now().UTC()); err != nil {
		http.Error(w, `{"error":"bad signature"}`, http.StatusUnauthorized)
		return
	}
	event, err := intake.ParseSlackEvent(raw)
	if err != nil {
		http.Error(w, `{"error":"bad event"}`, http.StatusBadRequest)
		return
	}
	if event.Type == "url_verification" {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"challenge": event.Challenge})
		return
	}
	bindings, err := intake.ResolveActor(r.Context(), s.pool, event.TeamID, event.Event.User)
	if err != nil || len(bindings) == 0 {
		http.Error(w, `{"error":"unknown actor"}`, http.StatusUnauthorized)
		return
	}
	// P3-2: multi-SCOPE rows for one tenant are fine (task scoping);
	// multi-TENANT rows for one actor are ambiguous and therefore
	// denied — picking a tenant for the actor would let one Slack
	// identity act as another tenant. W3 must keep this rule (or a
	// stricter one) when it starts acting on answers.
	tenant := bindings[0].Tenant
	for _, b := range bindings[1:] {
		if b.Tenant != tenant {
			http.Error(w, `{"error":"ambiguous actor"}`, http.StatusUnauthorized)
			return
		}
	}
	inserted, err := intake.IngestEvent(r.Context(), s.pool, tenant, event.EventID)
	if err != nil {
		http.Error(w, `{"error":"ingest failed"}`, http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if !inserted {
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "duplicate": true})
		return
	}
	// Message answers advance clarification waiters inline (durable
	// journal under the thread lease; W3 consumes via ListSince).
	// A failed answer 500s so Slack retries (idempotent via ts dedup).
	if event.Event.Type == "message" && event.Event.Thread != "" {
		if err := intake.AnswerClarification(r.Context(), s.pool, tenant, event.Event.Channel, event.Event.Thread, event.Event.User, event.Event.TS, event.Event.Text); err != nil {
			http.Error(w, `{"error":"answer failed"}`, http.StatusInternalServerError)
			return
		}
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"ok": true})
}
