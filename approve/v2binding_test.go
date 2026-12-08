package approve

import (
	"testing"
	"time"
)

func testV2Binding() V2Binding {
	return V2Binding{
		ProjectID: "p1", SubjectType: "plan", SubjectID: "pl1",
		SubjectDigest: "abc123", Scopes: []string{"deploy"},
		ExpiresAt: time.Now().UTC().Add(time.Hour).Format(time.RFC3339),
	}
}

func TestV2ProofRoundTrip(t *testing.T) {
	b := testV2Binding()
	exp, _ := time.Parse(time.RFC3339, b.ExpiresAt)
	proof := MintProof("req-1", b.Fingerprint(), exp)
	if err := VerifyProof(proof, "req-1", b, time.Now().UTC()); err != nil {
		t.Fatalf("valid proof rejected: %v", err)
	}
}

func TestV2ProofRefusals(t *testing.T) {
	b := testV2Binding()
	exp, _ := time.Parse(time.RFC3339, b.ExpiresAt)
	proof := MintProof("req-1", b.Fingerprint(), exp)
	now := time.Now().UTC()
	// Tampered proof bytes.
	bad := proof[:len(proof)-1] + "0"
	if bad == proof {
		bad = proof[:len(proof)-1] + "1"
	}
	if err := VerifyProof(bad, "req-1", b, now); err == nil {
		t.Fatal("tampered proof accepted")
	}
	// Wrong request id.
	if err := VerifyProof(proof, "req-2", b, now); err == nil {
		t.Fatal("cross-request proof accepted")
	}
	// Changed facts.
	b2 := b
	b2.SubjectDigest = "different"
	if err := VerifyProof(proof, "req-1", b2, now); err == nil {
		t.Fatal("stale-facts proof accepted")
	}
	// Expired binding.
	if err := VerifyProof(proof, "req-1", b, exp.Add(time.Second)); err == nil {
		t.Fatal("expired proof accepted")
	}
	// Malformed proof.
	if err := VerifyProof("zz-top", "req-1", b, now); err == nil {
		t.Fatal("malformed proof accepted")
	}
	// Fingerprint flips on every field.
	base := b.Fingerprint()
	for i, m := range []func(*V2Binding){
		func(x *V2Binding) { x.ProjectID += "!" },
		func(x *V2Binding) { x.SubjectType = "intent" },
		func(x *V2Binding) { x.SubjectID += "!" },
		func(x *V2Binding) { x.SubjectDigest += "!" },
		func(x *V2Binding) { x.Scopes = []string{"other"} },
		func(x *V2Binding) { x.ExpiresAt = exp.Add(time.Hour).Format(time.RFC3339) },
	} {
		c := b
		m(&c)
		if c.Fingerprint() == base {
			t.Fatalf("mut %d left the fingerprint unchanged", i)
		}
	}
}
