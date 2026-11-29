package clicontract

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestExitCodesDistinct(t *testing.T) {
	if ExitOK != 0 || ExitFailure != 1 || ExitUsage != 2 {
		t.Fatalf("exit codes = %d/%d/%d", ExitOK, ExitFailure, ExitUsage)
	}
}

func TestEnvelopeShapes(t *testing.T) {
	var buf bytes.Buffer
	if err := WriteJSON(&buf, map[string]string{"id": "a1"}); err != nil {
		t.Fatal(err)
	}
	var ok Envelope
	if err := json.Unmarshal(buf.Bytes(), &ok); err != nil {
		t.Fatalf("success envelope not JSON: %v", err)
	}
	if !ok.OK || ok.Error != nil || ok.Data == nil {
		t.Fatalf("bad success envelope: %+v", ok)
	}
	buf.Reset()
	if err := WriteError(&buf, "E_USAGE", "bad flag"); err != nil {
		t.Fatal(err)
	}
	var fail Envelope
	if err := json.Unmarshal(buf.Bytes(), &fail); err != nil {
		t.Fatalf("error envelope not JSON: %v", err)
	}
	if fail.OK || fail.Error == nil || fail.Error.Code != "E_USAGE" || fail.Data != nil {
		t.Fatalf("bad error envelope: %+v", fail)
	}
	if err := WriteError(&buf, "", "x"); err == nil {
		t.Error("empty code accepted")
	}
	if err := WriteError(&buf, "E", ""); err == nil {
		t.Error("empty message accepted")
	}
}

func TestConfirmationMatrix(t *testing.T) {
	for _, tc := range []struct {
		yes, dry bool
		want     Decision
	}{
		{false, false, DecisionRefused},
		{true, false, DecisionProceed},
		{false, true, DecisionPreview},
		{true, true, DecisionPreview}, // preview always wins
	} {
		if got := (Confirmation{Yes: tc.yes, DryRun: tc.dry}).Decide(); got != tc.want {
			t.Errorf("yes=%v dry=%v = %v, want %v", tc.yes, tc.dry, got, tc.want)
		}
	}
}

func writeMode(t *testing.T, mode os.FileMode, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "tok")
	if err := os.WriteFile(p, []byte(content), mode); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestRemoteResolve(t *testing.T) {
	good := writeMode(t, 0o600, "tok-abc\n")
	ep, tok, err := (RemoteConfig{Endpoint: "https://studio.example.com:8443/api/", TokenFile: good}).Resolve()
	if err != nil {
		t.Fatalf("good config refused: %v", err)
	}
	if tok != "tok-abc" {
		t.Errorf("token = %q", tok)
	}
	if ep != "https://studio.example.com:8443/api" {
		t.Errorf("endpoint = %q", ep)
	}
	loop, _, err := (RemoteConfig{Endpoint: "http://127.0.0.1:8080", TokenFile: good}).Resolve()
	if err != nil || loop != "http://127.0.0.1:8080" {
		t.Errorf("loopback http = %q %v", loop, err)
	}
	for name, cfg := range map[string]RemoteConfig{
		"plain-http-remote": {Endpoint: "http://studio.example.com", TokenFile: good},
		"no-scheme":         {Endpoint: "studio.example.com", TokenFile: good},
		"bad-scheme":        {Endpoint: "ftp://studio.example.com", TokenFile: good},
		"userinfo":          {Endpoint: "https://bob:pw@studio.example.com", TokenFile: good},
		"no-token":          {Endpoint: "https://studio.example.com", TokenFile: ""},
		"missing-token":     {Endpoint: "https://studio.example.com", TokenFile: "/nonexistent/tok"},
		"loose-token":       {Endpoint: "https://studio.example.com", TokenFile: writeMode(t, 0o644, "x")},
		"empty-token":       {Endpoint: "https://studio.example.com", TokenFile: writeMode(t, 0o600, "  \n")},
	} {
		if _, _, err := cfg.Resolve(); err == nil {
			t.Errorf("%s accepted", name)
		}
	}
}
