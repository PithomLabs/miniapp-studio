package machines

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// ipTestServer serves GET/POST /v1/apps/app1/ip_assignments with
// the given raw bodies (documented live shapes, Bug6).
func ipTestServer(t *testing.T, getBody, postBody string) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/apps/app1/ip_assignments", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			w.Write([]byte(getBody))
		case http.MethodPost:
			w.Write([]byte(postBody))
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

func ipClient(t *testing.T, srv *httptest.Server) *LiveClient {
	t.Helper()
	c, err := NewLiveClient("test-token", testProof(), WithBaseURL(srv.URL))
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestEnsurePublicNetworkingCanonicalEnvelope(t *testing.T) {
	// Documented live shape: {"ips":[{ip,shared,egress,...}]} —
	// GET finds the shared IPv4, no allocation happens.
	srv := ipTestServer(t,
		`{"ips":[{"ip":"203.0.113.7","shared":true,"egress":false,"region":"iad","service_name":"svc"}]}`,
		`{"ip":"203.0.113.99"}`)
	got, err := ipClient(t, srv).EnsurePublicNetworking(context.Background(), "app1", "shared_v4")
	if err != nil {
		t.Fatalf("ensure: %v", err)
	}
	if got.IP != "203.0.113.7" || got.Type != "shared_v4" || !got.Shared {
		t.Fatalf("got = %+v", got)
	}
}

func TestEnsurePublicNetworkingLegacyArrayAndAllocate(t *testing.T) {
	// Legacy top-level array (fake-era shape) + POST allocate.
	srv := ipTestServer(t, `[{"ip":"203.0.113.8","type":"egress_v4"}]`, `{"ip":"203.0.113.9"}`)
	got, err := ipClient(t, srv).EnsurePublicNetworking(context.Background(), "app1", "shared_v4")
	if err != nil {
		t.Fatalf("ensure: %v", err)
	}
	if got.IP != "203.0.113.9" || got.Type != "shared_v4" {
		t.Fatalf("got = %+v", got)
	}
}

func TestEnsurePublicNetworkingRejectsUnknownShapes(t *testing.T) {
	for name, body := range map[string]string{
		"object without ips": `{"addrs":[]}`,
		"ips not array":      `{"ips":"nope"}`,
		"top-level string":   `"hello"`,
		"empty body":         ``,
	} {
		srv := ipTestServer(t, body, `{"ip":"203.0.113.9"}`)
		_, err := ipClient(t, srv).EnsurePublicNetworking(context.Background(), "app1", "shared_v4")
		if err == nil {
			t.Fatalf("%s: accepted malformed shape", name)
		}
	}
}

func TestEnsurePublicNetworkingEgressPair(t *testing.T) {
	srv := ipTestServer(t, `{"ips":[]}`,
		`{"ip":null,"ip_pair":{"v4":"203.0.113.20","v6":"2001:db8::20"}}`)
	got, err := ipClient(t, srv).EnsurePublicNetworking(context.Background(), "app1", "egress_pair")
	if err != nil {
		t.Fatalf("ensure pair: %v", err)
	}
	if got.Type != "egress_pair" || got.PairV4 != "203.0.113.20" || got.PairV6 != "2001:db8::20" {
		t.Fatalf("got = %+v", got)
	}
	// Pair must never masquerade as a single IP.
	if got.IP != "" {
		t.Fatalf("pair IP = %q, want empty", got.IP)
	}
}

func TestDecodeIPListShapes(t *testing.T) {
	// Direct decoder contract (same code path as client).
	cases := []struct {
		body string
		want int
		err  bool
	}{
		{`{"ips":[]}`, 0, false},
		{`[{"ip":"1.2.3.4"}]`, 1, false},
		{`{}`, 0, true},
		{`{"ips":42}`, 0, true},
		{`42`, 0, true},
	}
	for _, c := range cases {
		out, err := decodeIPList(json.RawMessage(c.body))
		if c.err && err == nil {
			t.Fatalf("%s: accepted, want error", c.body)
		}
		if !c.err && (err != nil || len(out) != c.want) {
			t.Fatalf("%s: out=%v err=%v, want len %d", c.body, out, err, c.want)
		}
	}
	if !strings.Contains("shared_v4", "shared_v4") {
		t.Fatal("unreachable")
	}
}

// F-1: allocation shape must match the request — a pair answer to
// a plain request (and vice versa) is a shape mismatch, never a
// mis-typed assignment.
func TestEnsurePublicNetworkingShapeMismatch(t *testing.T) {
	pairSrv := ipTestServer(t, `{"ips":[]}`,
		`{"ip":null,"ip_pair":{"v4":"203.0.113.20","v6":"2001:db8::20"}}`)
	if _, err := ipClient(t, pairSrv).EnsurePublicNetworking(context.Background(), "app1", "shared_v4"); err == nil || !strings.Contains(err.Error(), "shape mismatch") {
		t.Fatalf("pair-for-shared err = %v, want shape mismatch", err)
	}
	plainSrv := ipTestServer(t, `{"ips":[]}`, `{"ip":"203.0.113.30"}`)
	if _, err := ipClient(t, plainSrv).EnsurePublicNetworking(context.Background(), "app1", "egress_pair"); err == nil || !strings.Contains(err.Error(), "shape mismatch") {
		t.Fatalf("plain-for-pair err = %v, want shape mismatch", err)
	}
}

// F-3: null/empty elements are skipped by the decoder (junk never
// classifies to a phantom v6 assignment).
func TestDecodeIPListSkipsNullElements(t *testing.T) {
	out, err := decodeIPList(json.RawMessage(`{"ips":[null,{"ip":"203.0.113.5","shared":true},{},{"ip":""}]}`))
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(out) != 1 || out[0].IP != "203.0.113.5" {
		t.Fatalf("out = %+v, want only the real assignment", out)
	}
}

// F-5 alignment: live 412 (delete without force on a
// non-deletable state) surfaces as ConflictError with the status
// preserved in Detail — same type as the fake's precondition.
func TestDeleteMachine412MapsToConflict(t *testing.T) {
	var gotQuery string
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/apps/app1/machines/m1", func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		w.WriteHeader(http.StatusPreconditionFailed)
		w.Write([]byte(`{"error":"precondition failed"}`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	c := ipClient(t, srv)
	err := c.DeleteMachine(context.Background(), "app1", "m1")
	if err == nil || !strings.Contains(err.Error(), "412") {
		t.Fatalf("delete err = %v, want 412 conflict", err)
	}
	var ce *ConflictError
	if !errors.As(err, &ce) {
		t.Fatalf("err type = %T, want *ConflictError (%v)", err, err)
	}
	if gotQuery != "" {
		t.Fatalf("force query sent without force: %q", gotQuery)
	}
	// With force: query carries force=true (server still 412s in
	// this stub; the assertion is on the request shape).
	_ = c.DeleteMachine(context.Background(), "app1", "m1", true)
	if gotQuery != "force=true" {
		t.Fatalf("force query = %q, want force=true", gotQuery)
	}
}
