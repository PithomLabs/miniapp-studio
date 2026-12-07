package admit

import (
	"strings"
	"testing"
)

func TestCredentialsClause(t *testing.T) {
	// Absent clause: no findings (no secrets needed).
	if f := checkCredentials(Manifest{}); len(f) != 0 {
		t.Fatalf("absent clause findings = %v", f)
	}
	// Well-formed clause decodes + validates clean.
	raw := `{"id":"a","owner":"o","workflows":[],"allow_modules":[],"deny_imports":[],
		"credentials":{"required":["DATABASE_URL","API_KEY"]}}`
	m, err := DecodeManifest([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	if f := checkCredentials(m); len(f) != 0 {
		t.Fatalf("valid clause findings = %v", f)
	}
	// Malformed name refused.
	bad := Manifest{Credentials: &CredentialsDecl{Required: []string{"db-url"}}}
	if f := checkCredentials(bad); len(f) != 1 || f[0].Rule != "manifest/credentials" {
		t.Fatalf("malformed name findings = %v (want 1 manifest/credentials)", f)
	}
	// Duplicate refused.
	dup := Manifest{Credentials: &CredentialsDecl{Required: []string{"A", "A"}}}
	if f := checkCredentials(dup); len(f) != 1 {
		t.Fatalf("dup findings = %v (want 1)", f)
	}
	// Empty clause refused (present-but-empty is a typo signal).
	empty := Manifest{Credentials: &CredentialsDecl{Required: nil}}
	if f := checkCredentials(empty); len(f) != 1 {
		t.Fatalf("empty findings = %v (want 1)", f)
	}
	// Value-shaped keys rejected by the STRICT decoder (values
	// can never ride the manifest, not even accidentally).
	sneaky := `{"id":"a","owner":"o","workflows":[],"allow_modules":[],"deny_imports":[],
		"credentials":{"required":["A"],"values":{"A":"s3cret"}}}`
	if _, err := DecodeManifest([]byte(sneaky)); err == nil {
		t.Fatal("value-shaped credentials key decoded (want strict rejection)")
	} else if !strings.Contains(err.Error(), "credentials") && !strings.Contains(err.Error(), "values") {
		t.Fatalf("rejection hides the cause: %v", err)
	}
}
