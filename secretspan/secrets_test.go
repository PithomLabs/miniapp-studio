package secretspan

import (
	"strings"
	"testing"
)

func TestNewPatternsRecognize(t *testing.T) {
	skProj := "sk-proj-abcdefghij1234567890"
	pem := "-----BEGIN RSA PRIVATE KEY-----\nMIIBIjANBgkqhkiG9w0BAQ\n-----END RSA PRIVATE KEY-----"
	jwt := "eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiIxMjM0NTY3ODkwIn0.SflKxwRJSMeKKF2QT4fwpMeJf36POk6yJV_adQssw5c"
	cases := map[string]struct{ in, leaked, kept string }{
		"sk-proj": {in: "key " + skProj + " end", leaked: skProj},
		"bearer":  {in: "Authorization: Bearer abcdefghij1234567890XY", leaked: "abcdefghij1234567890XY"},
		"jwt":     {in: "token " + jwt, leaked: jwt},
		"dsn":     {in: "db postgres://u:s3kret-pw@h/db here", leaked: "s3kret-pw"},
		"pem":     {in: "key:\n" + pem + "\nend", leaked: "MIIBIjANBgkqhkiG9w0BAQ"},
	}
	for name, c := range cases {
		if !MatchSecretSpan(c.in) {
			t.Errorf("%s: not detected", name)
		}
		got := RedactSpans(c.in)
		if strings.Contains(got, c.leaked) {
			t.Errorf("%s: leaks %q -> %q", name, c.leaked, got)
		}
	}
	// Structure preservation.
	if got := RedactSpans("db postgres://u:s3kret@h/db"); got != "db postgres://u:[REDACTED]@h/db" {
		t.Errorf("dsn shape: %q", got)
	}
	if got := RedactSpans("Authorization: Bearer abcdefghij1234567890XY"); !strings.HasPrefix(got, "Authorization: Bearer [REDACTED]") {
		t.Errorf("bearer shape: %q", got)
	}
}

func TestNewPatternsNoFalsePositives(t *testing.T) {
	clean := []string{
		"https://example.com/tasks/42",
		"postgres://u@h/db",
		"postgres://h:5432/db",
		"host:5432, no scheme",
		"bearer",
		"bearer short",
		"sk-proj-abc",
		"-----BEGIN PUBLIC KEY-----\nMIIBIjANBgkqhkiG9w0BAQ\n-----END PUBLIC KEY-----",
		"forebearer of good news here",
		"eyJ short.two",
		"ordinary prose with no credentials",
	}
	for _, in := range clean {
		if MatchSecretSpan(in) {
			t.Errorf("false positive: %q", in)
		}
		if got := RedactSpans(in); got != in {
			t.Errorf("mangled %q -> %q", in, got)
		}
	}
}
