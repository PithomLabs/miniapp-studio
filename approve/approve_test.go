package approve

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/PithomLabs/miniapp-studio/spec"
)

func loadValidSpec(t *testing.T) *spec.MiniappSpec {
	t.Helper()
	raw, err := os.ReadFile("../spec/testdata/valid_invoice_review.json")
	if err != nil {
		t.Fatal(err)
	}
	s, errs := spec.Validate(raw)
	if len(errs) != 0 {
		t.Fatalf("fixture rejected: %v", errs)
	}
	return s
}

func testBinding(t *testing.T, s *spec.MiniappSpec) Binding {
	t.Helper()
	digest, err := spec.ContentHash(s)
	if err != nil {
		t.Fatal(err)
	}
	return Binding{AppID: s.App.ID, SpecDigest: digest, Target: "sprite", Operation: "deploy", Permissions: PermissionsOf(s)}
}

func TestFingerprintStableAndSensitive(t *testing.T) {
	b := Binding{AppID: "a", SpecDigest: "d", Target: "sprite", Operation: "deploy", Permissions: "p"}
	if b.Fingerprint() != b.Fingerprint() {
		t.Fatal("fingerprint not deterministic")
	}
	if len(b.Short()) != 12 {
		t.Fatalf("short = %q", b.Short())
	}
	mut := b
	mut.Target = "machine"
	if mut.Fingerprint() == b.Fingerprint() {
		t.Fatal("target change did not alter fingerprint")
	}
}

func TestPermissionsCanonical(t *testing.T) {
	mk := func(order []string) *spec.MiniappSpec {
		ops := map[string]spec.CapabilityOp{
			"a": {ID: "a", Connection: "c1", Paths: []string{"/z", "/a"}},
			"b": {ID: "b", Connection: "c2", Paths: []string{"/m"}, TrustMode: spec.TrustConfirm},
		}
		s := &spec.MiniappSpec{}
		for _, id := range order {
			s.Capabilities.Operations = append(s.Capabilities.Operations, ops[id])
		}
		return s
	}
	if PermissionsOf(mk([]string{"a", "b"})) != PermissionsOf(mk([]string{"b", "a"})) {
		t.Fatal("permission summary depends on order")
	}
}

func TestCeremony(t *testing.T) {
	s := loadValidSpec(t)
	b := testBinding(t, s)
	want := "approve " + b.Short() + "\n"

	t.Run("accepts exact confirmation on terminal", func(t *testing.T) {
		var out strings.Builder
		rec, err := Ceremony(&out, strings.NewReader(want), true, b)
		if err != nil {
			t.Fatalf("Ceremony: %v", err)
		}
		if rec.Fingerprint != b.Fingerprint() || rec.Tool != ToolVersion || rec.ApprovedAt == "" {
			t.Fatalf("record = %+v", rec)
		}
		if !strings.Contains(out.String(), b.Short()) {
			t.Fatalf("display missing fingerprint:\n%s", out.String())
		}
	})
	t.Run("refuses without terminal even with correct text", func(t *testing.T) {
		var out strings.Builder
		if _, err := Ceremony(&out, strings.NewReader(want), false, b); err == nil ||
			!strings.Contains(err.Error(), "interactive terminal") {
			t.Fatalf("err = %v", err)
		}
	})
	for _, tc := range []struct{ name, in string }{
		{"wrong text", "yes\n"},
		{"wrong hex", "approve 000000000000\n"},
		{"prefix only", "approve\n"},
		{"empty", ""},
	} {
		t.Run("refuses "+tc.name, func(t *testing.T) {
			var out strings.Builder
			if _, err := Ceremony(&out, strings.NewReader(tc.in), true, b); err == nil {
				t.Fatalf("input %q accepted", tc.in)
			}
		})
	}
}

// TestCeremonyAdmissionDisplay pins the H1 ceremony signal: Go
// bindings show PASS plus both digest prefixes; spec-only bindings
// show no admission line.
func TestCeremonyAdmissionDisplay(t *testing.T) {
	s := loadValidSpec(t)
	goBind, err := LiveBindingGo(s, "sprite", "deploy", "bundle1",
		"aaaabbbbccccddddeeeeffff00112233", "11112222333344445555666677778888")
	if err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	if _, err := Ceremony(&out, strings.NewReader("approve "+goBind.Short()+"\n"), true, goBind); err != nil {
		t.Fatalf("Ceremony: %v", err)
	}
	for _, want := range []string{"admission:  PASS aaaabbbbcccc", "testclosure: 111122223333"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("display missing %q:\n%s", want, out.String())
		}
	}
	plain, err := LiveBinding(s, "sprite", "deploy", "bundle1")
	if err != nil {
		t.Fatal(err)
	}
	var out2 strings.Builder
	if _, err := Ceremony(&out2, strings.NewReader("approve "+plain.Short()+"\n"), true, plain); err != nil {
		t.Fatalf("Ceremony: %v", err)
	}
	if strings.Contains(out2.String(), "admission:") {
		t.Fatalf("spec-only display shows admission:\n%s", out2.String())
	}
}

// TestVerifyAdmissionDigests pins H1 invalidation: any drift in the
// bound closure digests refuses, with the cause named.
func TestVerifyAdmissionDigests(t *testing.T) {
	s := loadValidSpec(t)
	rec := &Record{Binding: testBindingGo(t, s, "aa", "bb")}
	rec.Fingerprint = rec.Binding.Fingerprint()
	rec.Tool = ToolVersion
	if err := Verify(rec, testBindingGo(t, s, "aa", "bb")); err != nil {
		t.Fatalf("identical binding refused: %v", err)
	}
	if err := Verify(rec, testBindingGo(t, s, "cc", "bb")); err == nil ||
		!strings.Contains(err.Error(), "admitted source changed") {
		t.Fatalf("build drift err = %v", err)
	}
	if err := Verify(rec, testBindingGo(t, s, "aa", "cc")); err == nil ||
		!strings.Contains(err.Error(), "admitted test sources changed") {
		t.Fatalf("test drift err = %v", err)
	}
	// Old/spec-only records (empty digests) still verify against
	// empty live digests.
	plain := testBinding(t, s)
	plainRec := &Record{Binding: plain, Fingerprint: plain.Fingerprint(), Tool: ToolVersion}
	if err := Verify(plainRec, testBinding(t, s)); err != nil {
		t.Fatalf("spec-only verify: %v", err)
	}
}

func testBindingGo(t *testing.T, s *spec.MiniappSpec, admission, test string) Binding {
	t.Helper()
	b, err := LiveBindingGo(s, "sprite", "deploy", "bundle1", admission, test)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestRecordRoundTrip(t *testing.T) {
	s := loadValidSpec(t)
	b := testBinding(t, s)
	rec := &Record{Binding: b, Fingerprint: b.Fingerprint(), ApprovedAt: "2026-01-01T00:00:00Z", Tool: ToolVersion}
	path, err := WriteFile(t.TempDir(), rec)
	if err != nil {
		t.Fatal(err)
	}
	fi, _ := os.Stat(path)
	if fi.Mode().Perm() != 0o600 {
		t.Fatalf("perm = %o", fi.Mode().Perm())
	}
	back, err := ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if back.Fingerprint != rec.Fingerprint || back.Binding.Target != "sprite" {
		t.Fatalf("record = %+v", back)
	}
}

func TestVerify(t *testing.T) {
	s := loadValidSpec(t)
	b := testBinding(t, s)
	rec := &Record{Binding: b, Fingerprint: b.Fingerprint(), ApprovedAt: "t", Tool: ToolVersion}
	live, err := LiveBinding(s, "sprite", "deploy", "")
	if err != nil {
		t.Fatal(err)
	}
	if err := Verify(rec, live); err != nil {
		t.Fatalf("Verify valid: %v", err)
	}
	cases := []struct {
		name   string
		mut    func(*spec.MiniappSpec)
		target string
		op     string
		bundle string
		tool   string
		frag   string
	}{
		{"spec bytes", func(s *spec.MiniappSpec) { s.App.Name += "!" }, "sprite", "deploy", "", ToolVersion, "spec changed"},
		{"bundle", func(*spec.MiniappSpec) {}, "sprite", "deploy", "deadbeef", ToolVersion, "bundle changed"},
		{"target", func(*spec.MiniappSpec) {}, "machine", "deploy", "", ToolVersion, "target changed"},
		{"operation", func(*spec.MiniappSpec) {}, "sprite", "stop", "", ToolVersion, "operation changed"},
		{"permissions", func(s *spec.MiniappSpec) {
			s.Capabilities.Operations[0].Paths = append(s.Capabilities.Operations[0].Paths, "/extra")
		}, "sprite", "deploy", "", ToolVersion, "changed"},
		{"tool", func(*spec.MiniappSpec) {}, "sprite", "deploy", "", "other/v9", "tool"},
	}
	for _, c := range cases {
		t.Run("refuses "+c.name, func(t *testing.T) {
			mut := loadValidSpec(t)
			c.mut(mut)
			rc := *rec
			rc.Tool = c.tool
			live, err := LiveBinding(mut, c.target, c.op, c.bundle)
			if err != nil {
				t.Fatal(err)
			}
			if err := Verify(&rc, live); err == nil ||
				!strings.Contains(err.Error(), c.frag) {
				t.Fatalf("err = %v, want %q", err, c.frag)
			}
		})
	}
	// App-id drift without digest drift is impossible via ContentHash, but
	// the field check must exist: forge a record with a swapped app id.
	t.Run("refuses app swap", func(t *testing.T) {
		forged := *rec
		forged.Binding.AppID = "other-app"
		if err := Verify(&forged, live); err == nil {
			t.Fatal("forged app accepted")
		}
	})
}

func TestOwner(t *testing.T) {
	t.Run("record then check passes", func(t *testing.T) {
		dir := t.TempDir()
		if err := RecordOwner(dir); err != nil {
			t.Fatal(err)
		}
		if err := CheckOwner(dir); err != nil {
			t.Fatalf("CheckOwner: %v", err)
		}
		if DescribeOwner(dir) == "unknown" {
			t.Fatal("DescribeOwner unknown after record")
		}
	})
	t.Run("refuses overwrite", func(t *testing.T) {
		dir := t.TempDir()
		if err := RecordOwner(dir); err != nil {
			t.Fatal(err)
		}
		if err := RecordOwner(dir); err == nil {
			t.Fatal("overwrite accepted")
		}
	})
	t.Run("refuses missing record", func(t *testing.T) {
		if err := CheckOwner(t.TempDir()); err == nil {
			t.Fatal("missing record accepted")
		}
	})
	t.Run("refuses tampered uid", func(t *testing.T) {
		dir := t.TempDir()
		if err := RecordOwner(dir); err != nil {
			t.Fatal(err)
		}
		cur := CurrentOwner()
		tampered := Owner{UID: cur.UID + 999999, Username: cur.Username}
		raw, _ := json.Marshal(tampered)
		if err := os.WriteFile(filepath.Join(dir, ".studio", "owner.json"), raw, 0o600); err != nil {
			t.Fatal(err)
		}
		if err := CheckOwner(dir); err == nil || !strings.Contains(err.Error(), "uid") {
			t.Fatalf("err = %v", err)
		}
	})
	t.Run("refuses corrupt record", func(t *testing.T) {
		dir := t.TempDir()
		studio := filepath.Join(dir, ".studio")
		if err := os.MkdirAll(studio, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(studio, "owner.json"), []byte("{nope"), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := CheckOwner(dir); err == nil {
			t.Fatal("corrupt record accepted")
		}
	})
}

// TestPermissionsBindsClassPlacement pins §8.1/Row 26: the approval
// permission string binds each operation's effective execution class
// and placement. Changing either invalidates prior approvals
// (Verify refuses); an omitted field and its explicit default bind
// identically (no phantom invalidation).
func TestPermissionsBindsClassPlacement(t *testing.T) {
	mk := func(class, placement string) *spec.MiniappSpec {
		return &spec.MiniappSpec{Capabilities: spec.CapabilitiesSection{Operations: []spec.CapabilityOp{
			{ID: "a", Connection: "c1", Paths: []string{"/x"}, ExecutionClass: class, Placement: placement},
		}}}
	}
	base := PermissionsOf(mk(spec.ClassA, spec.PlaceLocal))
	if PermissionsOf(mk(spec.ClassB, spec.PlaceLocal)) == base {
		t.Fatal("class change did not alter the permission string")
	}
	if PermissionsOf(mk(spec.ClassA, spec.PlaceSprite)) == base {
		t.Fatal("placement change did not alter the permission string")
	}
	// Omitted fields default to A/local: identical binding.
	if PermissionsOf(mk("", "")) != base {
		t.Fatal("explicit defaults bind differently from omitted fields")
	}
}

// TestVerifyRefusesClassChange pins invalidation end to end: a record
// bound to class A refuses a live binding whose operation moved to
// class B (same spec bytes otherwise — the permission string
// carries the difference).
func TestVerifyRefusesClassChange(t *testing.T) {
	s := loadValidSpec(t)
	rec := &Record{Binding: testBinding(t, s), Tool: ToolVersion}
	rec.Fingerprint = rec.Binding.Fingerprint()
	for i := range s.Capabilities.Operations {
		if s.Capabilities.Operations[i].ID == "documents.invoice.read" {
			s.Capabilities.Operations[i].ExecutionClass = spec.ClassB
		}
	}
	live, err := LiveBindingGo(s, "sprite", "deploy", "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	// Hold the spec digest fixed so the refusal names permissions,
	// not spec drift (both would refuse; this pins the cause).
	live.SpecDigest = rec.Binding.SpecDigest
	if err := Verify(rec, live); err == nil || !strings.Contains(err.Error(), "permissions changed") {
		t.Fatalf("Verify err=%v, want permissions-changed refusal", err)
	}
}
