package server

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

// renderError answers with a safe message: 4xx carries specifics, 5xx carries
// a generic line while details stay server-side. All responses are JSON;
// this server has no HTML pages. Nothing secret-adjacent is ever rendered:
// callers pass only pre-approved public strings.
func renderError(w http.ResponseWriter, r *http.Request, code int, public string, log *slog.Logger, detail string) {
	if code >= 500 {
		log.Error("request failed", "method", r.Method, "path", r.URL.Path, "code", code, "detail", detail)
		public = "Something went wrong. The operator has been notified."
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": public})
}

// notFound answers 404 without leaking route existence details.
func notFound(w http.ResponseWriter, r *http.Request) {
	renderError(w, r, http.StatusNotFound, "Not found.", slog.Default(), "")
}
