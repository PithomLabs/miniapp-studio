package machines

import (
	"context"
	"encoding/json"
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
