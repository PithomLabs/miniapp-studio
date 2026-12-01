package server

import (
	"crypto/sha256"
	"encoding/hex"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// Query-string credentials are banned: Tracker's ?credential= pattern
// must never appear here. DB-harness tests prove it end to end where
// a test database exists; DB-free unit tests below prove the same
// property unconditionally (credential reads use r.PostForm only).

func TestLoginIgnoresQueryToken(t *testing.T) {
	srv, _ := testServer(t)
	rec := doRequest(t, srv, http.MethodPost, "/login?token="+testToken,
		(&url.Values{"next": {"/"}}).Encode())
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("query-token login status = %d, want 401", rec.Code)
	}
	for _, c := range rec.Result().Cookies() {
		if c.Name == SessionCookie && c.Value != "" {
			t.Error("session cookie set from query-string credential")
		}
	}
}

func TestConnectorIgnoresQueryCredential(t *testing.T) {
	srv, _ := testServer(t)
	cookie := login(t, srv, testToken)
	form := url.Values{
		"opkey":       {strings.Repeat("ab", 16)},
		"name":        {"probe"},
		"base_url":    {"https://api.example.test/"},
		"auth_method": {"header"},
	}
	rec := doRequest(t, srv, http.MethodPost,
		"/connectors/custom/test?credential=sekrit&refresh_credential=s3krit",
		form.Encode(), cookie)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("query-credential status = %d, want 400", rec.Code)
	}
	if body := rec.Body.String(); !strings.Contains(body, "credential are required") {
		t.Errorf("400 body lacks the credential-required message: %.200s", body)
	}
	// Positive control: the same credential in the POST body passes
	// parsing (test server has no connector manager, so it renders
	// Unconfigured).
	form.Set("credential", "sekrit")
	rec = doRequest(t, srv, http.MethodPost, "/connectors/custom/test",
		form.Encode(), cookie)
	if rec.Code != http.StatusOK {
		t.Errorf("body-credential status = %d, want 200", rec.Code)
	}
}

// TestLoginPostFormOnly needs no database: a query-supplied token
// must 401 without touching the session store (nil here — any use
// would panic instead of passing quietly).
func TestLoginPostFormOnly(t *testing.T) {
	sum := sha256.Sum256([]byte("sekrit"))
	srv := &Server{
		cfg: Config{Operators: []Operator{{
			Tenant: "t", Binding: "b",
			LoginTokenSHA256: hex.EncodeToString(sum[:]),
		}}},
		logger: slog.Default(),
	}
	req := httptest.NewRequest(http.MethodPost, "/login?token=sekrit&next=/",
		strings.NewReader((&url.Values{"next": {"/"}}).Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	srv.login(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("query-token login status = %d, want 401", rec.Code)
	}
	for _, c := range rec.Result().Cookies() {
		if c.Name == SessionCookie && c.Value != "" {
			t.Error("session cookie set from query-string credential")
		}
	}
}

func TestParseCustomFormPostFormOnly(t *testing.T) {
	base := url.Values{
		"opkey":       {strings.Repeat("ab", 16)},
		"name":        {"probe"},
		"base_url":    {"https://api.example.test/"},
		"auth_method": {"header"},
	}
	req := httptest.NewRequest(http.MethodPost,
		"/connectors/custom/test?credential=sekrit&refresh_credential=s3krit",
		strings.NewReader(base.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if _, err := parseCustomForm(httptest.NewRecorder(), req); err == nil ||
		!strings.Contains(err.Error(), "credential are required") {
		t.Errorf("query credential parsed: err = %v", err)
	}
	withBody := base
	withBody.Set("credential", "sekrit")
	req2 := httptest.NewRequest(http.MethodPost, "/connectors/custom/test",
		strings.NewReader(withBody.Encode()))
	req2.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	f, err := parseCustomForm(httptest.NewRecorder(), req2)
	if err != nil || f.AccessToken != "sekrit" {
		t.Errorf("body credential rejected: %+v, %v", f, err)
	}
}

func TestLoginRejectsOversizedBody(t *testing.T) {
	sum := sha256.Sum256([]byte("sekrit"))
	srv := &Server{
		cfg: Config{Operators: []Operator{{
			Tenant: "t", Binding: "b",
			LoginTokenSHA256: hex.EncodeToString(sum[:]),
		}}},
		logger: slog.Default(),
	}
	pad := strings.Repeat("p", 2<<20)
	req := httptest.NewRequest(http.MethodPost, "/login",
		strings.NewReader((&url.Values{"token": {"sekrit"}, "pad": {pad}}).Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	srv.login(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("oversized login status = %d, want 400", rec.Code)
	}
}

func TestParseCustomFormRejectsOversizedBody(t *testing.T) {
	form := url.Values{
		"opkey":       {strings.Repeat("ab", 16)},
		"name":        {"probe"},
		"base_url":    {"https://api.example.test/"},
		"auth_method": {"header"},
		"credential":  {"sekrit"},
		"pad":         {strings.Repeat("p", 2<<20)},
	}
	req := httptest.NewRequest(http.MethodPost, "/connectors/custom/test",
		strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if _, err := parseCustomForm(httptest.NewRecorder(), req); err == nil {
		t.Error("oversized wizard body parsed, want refusal")
	}
}
