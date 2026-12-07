package policy

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// TestProfileJSONMatchesDefault proves the deployment document and
// the compiled-in profile are the same values (single source, two
// carriers — drift between them is a defect).
func TestProfileJSONMatchesDefault(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("profile.json"))
	if err != nil {
		t.Fatal(err)
	}
	f, err := os.CreateTemp("", "profile-*.json")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(f.Name())
	if _, err := f.Write(raw); err != nil {
		t.Fatal(err)
	}
	f.Close()
	got, err := Load(f.Name())
	if err != nil {
		t.Fatal(err)
	}
	want := Default()
	if got != want {
		t.Fatalf("profile.json != Default():\n got %+v\nwant %+v", got, want)
	}
}

func TestValidateMatrix(t *testing.T) {
	good := Default()
	if err := good.Validate(); err != nil {
		t.Fatalf("Default invalid: %v", err)
	}
	bad := map[string]func(*Profile){
		"version":      func(p *Profile) { p.Version = 99 },
		"zero-default": func(p *Profile) { p.ClassATxDefault = 0 },
		"neg-max":      func(p *Profile) { p.ClassATxMax = -time.Second },
		"default>max":  func(p *Profile) { p.ClassATxDefault = 10 * time.Minute },
		"stmt>default": func(p *Profile) { p.ClassAStatementMax = time.Hour },
		"zero-lock":    func(p *Profile) { p.ClassALockMax = 0 },
		"zero-bytes":   func(p *Profile) { p.MaxResultBytes = 0 },
		"zero-retain":  func(p *Profile) { p.TombstoneRetainDays = 0 },
	}
	for name, mut := range bad {
		p := Default()
		mut(&p)
		if err := p.Validate(); err == nil {
			t.Fatalf("%s: accepted", name)
		}
	}
}

func TestLoadFallbackAndErrors(t *testing.T) {
	p, err := Load("")
	if err != nil {
		t.Fatalf("empty path: %v", err)
	}
	if p != Default() {
		t.Fatal("empty path != Default()")
	}
	if _, err := Load(filepath.Join(t.TempDir(), "missing.json")); err == nil {
		t.Fatal("missing file accepted")
	}
	bad := filepath.Join(t.TempDir(), "bad.json")
	if err := os.WriteFile(bad, []byte(`{"version":1,"class_a_tx_default":0}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(bad); err == nil {
		t.Fatal("unbounded profile accepted")
	}
	malformed := filepath.Join(t.TempDir(), "mal.json")
	if err := os.WriteFile(malformed, []byte(`{oops`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(malformed); err == nil {
		t.Fatal("malformed JSON accepted")
	}
}
