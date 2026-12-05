package evidence

import (
	"context"
	"testing"
	"time"
)

func TestEvidence_AppendQueryRoundTrip(t *testing.T) {
	st := NewMemory()
	rec := Record{Tenant: "acme", Key: "run-1", Layer: LayerAudit, Decision: "allow", Reason: "admin", At: time.Now().UTC()}
	if err := st.Append(context.Background(), rec); err != nil {
		t.Fatal(err)
	}
	got, err := st.Query(context.Background(), Filter{Tenant: "acme", Layer: LayerAudit})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Key != "run-1" || got[0].Decision != "allow" {
		t.Fatalf("query = %+v", got)
	}
	if got[0].Digest == "" {
		t.Fatal("digest must be assigned on append")
	}
	if !Verify(got[0]) {
		t.Fatal("fresh record must verify")
	}
}

func TestEvidence_LayerFence(t *testing.T) {
	st := NewMemory()
	ctx := context.Background()
	if err := st.Append(ctx, Record{Tenant: "t", Key: "d1", Layer: LayerDiagnostic, Decision: "info"}); err != nil {
		t.Fatal(err)
	}
	// Telemetry must never satisfy an audit query.
	got, err := st.Query(ctx, Filter{Tenant: "t", Layer: LayerAudit})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("audit query returned telemetry: %+v", got)
	}
	got, err = st.Query(ctx, Filter{Tenant: "t", Layer: LayerReceipt})
	if err != nil || len(got) != 0 {
		t.Fatalf("receipt query = %+v, %v", got, err)
	}
	got, err = st.Query(ctx, Filter{Tenant: "t", Layer: LayerDiagnostic})
	if err != nil || len(got) != 1 {
		t.Fatalf("diagnostic query = %+v, %v", got, err)
	}
}

func TestEvidence_TamperDetected(t *testing.T) {
	st := NewMemory()
	ctx := context.Background()
	if err := st.Append(ctx, Record{Tenant: "t", Key: "r1", Layer: LayerReceipt, Decision: "confirmed"}); err != nil {
		t.Fatal(err)
	}
	got, _ := st.Query(ctx, Filter{Tenant: "t", Layer: LayerReceipt})
	got[0].Decision = "forged"
	if Verify(got[0]) {
		t.Fatal("tampered record verified")
	}
}

func TestEvidence_ValidationFailsClosed(t *testing.T) {
	st := NewMemory()
	ctx := context.Background()
	for _, bad := range []Record{
		{Key: "k", Layer: LayerAudit},                  // no tenant
		{Tenant: "t", Layer: LayerAudit},               // no key
		{Tenant: "t", Key: "k"},                        // no layer
		{Tenant: "t", Key: "k", Layer: Layer("bogus")}, // bad layer
	} {
		if err := st.Append(ctx, bad); err == nil {
			t.Fatalf("append %+v accepted", bad)
		}
	}
	if _, err := st.Query(ctx, Filter{}); err == nil {
		t.Fatal("empty filter accepted (tenant required)")
	}
}

func TestEvidence_ConformanceOnMemory(t *testing.T) {
	// The conformance suite apps run against their own Store
	// adapters must pass on the reference Memory implementation.
	Conformance(t, "mem", func() Store { return NewMemory() })
}
