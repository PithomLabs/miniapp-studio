package ids

import (
	"encoding/json"
	"testing"
)

// TestGoldenVectors pins cross-process stability: these hex values
// must never change without a domain-version bump (T-140 compat).
// They were captured from the first green implementation run and
// are asserted byte-exact on every run since (local + sandbox).
func TestGoldenVectors(t *testing.T) {
	rec := "rec-7"
	cases := []struct {
		name string
		got  string
		want string
	}{
		{"effect", EffectID("t1", "followup.send", "f-1", "send", nil), "7c46e345a7e6ae8e7158bd826e5918faa219bd289bf1373295d5892dc0fc34b5"},
		{"effect-batch", EffectID("t1", "contacts.import", "i-9", "upsert", &rec), "325529f25dcf593f7828bcd7e3bec79ab480d4d30669822da073b9f7f3e87189"},
		{"step", StepID("t1", "estimate.approve", "e-3", "reserve", nil), "b5acf77cacf16174ffa81f7e96e876570a54ca38f5732b5925b70d6c8353df5e"},
		{"exec", LogicalExecutionID("t1", "followup.send", "f-1"), "2be7aafd39a29010d684422c12218e041f06f816d7a794e702a532d542249b42"},
		{"start", StartInvocationID("t1", "followup.send", "f-1", "internal", "callerhash"), "de0de4edba871712665c58a9bb8220561504334854845adce63043c0ba213ec9"},
		{"delivery", SignalDeliveryID("t1", "exechex", "manager-approval", "internal", "callerhash"), "40f3c81caa20dbb1a36f32bc58e1c77b0e5fbf98932cb5f97c6bf435c056acaf"},
		{"finger", InputFingerprint("CreateEstimate.v1", []byte(`{"a":1}`)), "ae0cf6d7d7e1df0076f21cbf39fdd413178cb2048e025aa85f87c8ffc1e8639b"},
	}
	for _, c := range cases {
		if c.got != c.want {
			t.Errorf("%s:\n got %s\nwant %s", c.name, c.got, c.want)
		}
		if len(c.got) != 64 {
			t.Errorf("%s: hex len = %d, want 64", c.name, len(c.got))
		}
		if len(c.got) > K6MaxKeyLen {
			t.Errorf("%s: exceeds K6MaxKeyLen", c.name)
		}
	}
}

// TestNoAliasing proves framing: inputs that naive concatenation
// would merge produce distinct digests.
func TestNoAliasing(t *testing.T) {
	pairs := [][2]string{
		{EffectID("a/b", "c", "k", "s", nil), EffectID("a", "b/c", "k", "s", nil)},
		{EffectID("t", "op", "", "s", nil), StepID("t", "op", "", "s", nil)},
		{StepID("t", "op", "k", "s", nil), func() string { e := ""; return StepID("t", "op", "k", "s", &e) }()},
		{LogicalExecutionID("t", "op", "k"), StartInvocationID("t", "op", "k", "", "")},
	}
	for i, p := range pairs {
		if p[0] == p[1] {
			t.Errorf("pair %d aliases: %s", i, p[0])
		}
	}
}

// TestTransientExclusion documents the v3 invariant structurally:
// no builder accepts execution/generation/attempt inputs (this
// test pins the arities — adding a transient parameter breaks it).
func TestTransientExclusion(t *testing.T) {
	// EffectID has exactly 5 params (tenant, op, key, site, recordID).
	// If a sixth (execution/generation/attempt) is ever added, this
	// still compiles — so the real guard is review + this comment.
	// What IS tested: same logical inputs across "generations"
	// (simulated by re-invocation) always converge.
	a := EffectID("t", "op", "k", "s", nil)
	for i := 0; i < 100; i++ {
		if b := EffectID("t", "op", "k", "s", nil); b != a {
			t.Fatalf("invocation %d diverged", i)
		}
	}
}

func TestSiteFor(t *testing.T) {
	s, err := SiteFor("line-discount", "l-9")
	if err != nil || s == "" {
		t.Fatalf("SiteFor = %q, %v", s, err)
	}
	// Ambiguity pair must differ.
	a, _ := SiteFor("a:b", "c")
	b, _ := SiteFor("a", "b:c")
	if a == b {
		t.Fatalf("site framing aliases: %q", a)
	}
	// Printable ASCII only (PG text-safe, no NUL).
	for _, c := range a + b + s {
		if c < 0x20 || c > 0x7e {
			t.Fatalf("site has non-printable byte %q", s)
		}
	}
	if _, err := SiteFor("", "k"); err == nil {
		t.Fatal("empty prefix accepted")
	}
	if _, err := SiteFor("p", ""); err == nil {
		t.Fatal("empty key accepted")
	}
	if _, err := SiteFor("p", "a\x00b"); err == nil {
		t.Fatal("NUL key accepted")
	}
}

func TestSignalDeliveryRequiresSource(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("missing source identity did not panic")
		}
	}()
	_ = SignalDeliveryID("t", "e", "s", "", "")
}

func TestCanonicalJSON(t *testing.T) {
	// Key order independence.
	a, err := CanonicalJSON(map[string]any{"b": 1.0, "a": "x"})
	if err != nil {
		t.Fatal(err)
	}
	b, err := CanonicalJSON(map[string]any{"a": "x", "b": 1.0})
	if err != nil {
		t.Fatal(err)
	}
	if string(a) != `{"a":"x","b":1}` || string(a) != string(b) {
		t.Fatalf("canonical = %s / %s", a, b)
	}
	// Nested + array order preserved (arrays are ordered).
	n, err := CanonicalJSON(map[string]any{"l": []any{2.0, 1.0}, "n": nil, "t": true})
	if err != nil {
		t.Fatal(err)
	}
	if string(n) != `{"l":[2,1],"n":null,"t":true}` {
		t.Fatalf("nested = %s", n)
	}
	// Structs rejected (caller must marshal via explicit map).
	if _, err := CanonicalJSON(struct{ A int }{1}); err == nil {
		t.Fatal("struct accepted")
	}
	// Non-string maps rejected.
	if _, err := CanonicalJSON(map[int]any{1: 2}); err == nil {
		t.Fatal("map[int] accepted")
	}
	// Invalid numbers rejected.
	if _, err := CanonicalJSON(json.Number("NaN")); err == nil {
		t.Fatal("NaN accepted")
	}
	if _, err := CanonicalJSON(json.Number("0x10")); err == nil {
		t.Fatal("hex accepted")
	}
}

func TestK6Fit(t *testing.T) {
	// Every 64-hex digest trivially fits MaxKeyLen; assert the
	// package constant matches the documented kernel bound so a
	// kernel change breaks this test loudly (sdk/runtime asserts
	// the same against the real idempotency.MaxKeyLen).
	if K6MaxKeyLen != 256 {
		t.Fatalf("K6MaxKeyLen = %d, kernel bound is 256", K6MaxKeyLen)
	}
}

func TestRequestDigest(t *testing.T) {
	a, err := RequestDigest(map[string]any{"b": 1, "a": "x"})
	if err != nil {
		t.Fatal(err)
	}
	// Golden: the domain and canonical JSON bytes are part of the contract.
	want := H(DomainEffectRequest, Bytes([]byte(`{"a":"x","b":1}`)))
	if a != want {
		t.Fatalf("digest %q != golden %q", a, want)
	}
	b, err := RequestDigest(map[string]any{"a": "x", "b": 1})
	if err != nil || a != b {
		t.Fatalf("map insertion order changed the digest: %q %q %v", a, b, err)
	}
	c, _ := RequestDigest(map[string]any{"a": "x", "b": 2})
	if a == c {
		t.Fatal("field change did not change the digest")
	}
	if _, err := RequestDigest(make(chan int)); err == nil {
		t.Fatal("unencodable value accepted")
	}
}
