package connector

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"
)

func TestAvailabilityJSONRoundTrip(t *testing.T) {
	in := Snapshot{
		ToolsVersion: "v3", Build: "abc",
		Entries: []Entry{{Kind: "connection", Provider: "p", Operation: "o",
			Version: "", Ref: "c1", State: StateImplemented, Attested: true}},
		ConnectorsConfigured: true,
		RefreshedAt:          time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC),
	}
	raw, err := json.Marshal(in)
	if err != nil {
		t.Fatal(err)
	}
	var out Snapshot
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatal(err)
	}
	// RefreshedAt/Stale are transport-excluded by design (read-time state);
	// everything else must survive the round trip byte-identical.
	out.RefreshedAt = in.RefreshedAt
	out.Stale = in.Stale
	if !reflect.DeepEqual(in, out) {
		t.Fatalf("round trip drift:\nin=%+v\nout=%+v", in, out)
	}
	var prov SourceProvenance
	if raw, err := json.Marshal(SourceProvenance{Source: "s", Count: 3}); err != nil {
		t.Fatal(err)
	} else if err := json.Unmarshal(raw, &prov); err != nil || prov.Source != "s" || prov.Count != 3 {
		t.Fatalf("provenance round trip: %+v %v", prov, err)
	}
}

func TestAvailabilityStates(t *testing.T) {
	for state, want := range map[string]string{
		StateImplemented: "implemented", StateUnavailable: "unavailable",
		StateFailed: "failed", StateStale: "stale",
	} {
		if state != want {
			t.Errorf("state = %q, want %q", state, want)
		}
	}
}

func TestSnapshotIsStale(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	fresh := Snapshot{RefreshedAt: now.Add(-time.Minute)}
	if fresh.IsStale(time.Hour, now) {
		t.Error("fresh snapshot reported stale")
	}
	old := Snapshot{RefreshedAt: now.Add(-2 * time.Hour)}
	if !old.IsStale(time.Hour, now) {
		t.Error("old snapshot not reported stale")
	}
	if old.IsStale(0, now) {
		t.Error("non-positive bound reported stale")
	}
}

func TestJoinAttested(t *testing.T) {
	at := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	in := []Entry{
		{Kind: "tool", Provider: "studio", Operation: "x", State: StateImplemented},
		{Kind: "connection", Provider: "p", Operation: "o", Ref: "c1", State: StateImplemented},
	}
	live := []Attestation{
		{Subject: SubjectConnection, Provider: "p", Ref: "c1", By: "op", AttestedAt: at},
		{Subject: SubjectConnection, Provider: "p", Ref: "ghost", By: "op", AttestedAt: at},
		{Subject: "operator", Provider: "p", Ref: "c1", By: "op", AttestedAt: at},
	}
	out := JoinAttested(in, live)
	if len(out) != 3 {
		t.Fatalf("len = %d, want 3 (tool + matched + drift)", len(out))
	}
	if out[0].Attested || out[0].State != StateImplemented {
		t.Errorf("tool entry touched: %+v", out[0])
	}
	if !out[1].Attested || out[1].State != StateImplemented {
		t.Errorf("matched entry not attested: %+v", out[1])
	}
	if want := "attested by op at 2026-12-10T12:00:00Z"; out[1].Detail != want {
		t.Errorf("detail = %q, want %q", out[1].Detail, want)
	}
	if out[2].State != StateFailed || out[2].Ref != "ghost" {
		t.Errorf("drift entry wrong: %+v", out[2])
	}
}
