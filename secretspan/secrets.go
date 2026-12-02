package secretspan

import "regexp"

// Secret-span patterns live at contract level: admission (refuse),
// redaction (replace), and detection (report) share one table.
// Originally bounded closure item 1 for agent-supplied content.
//
// Each pattern matches an optional one-character left boundary plus the
// credential span; the boundary keeps mid-word collisions (task-ids,
// "flask-session") from matching while letting genuine embedded secrets
// match anywhere in a string. Suffix minima keep short fragments
// ("sk-abc", "AKIA7") intact.
//
// This collection is deliberately NOT exhaustive: it covers the credential
// shapes Studio is likely to meet in agent output. Unknown shapes pass
// through — a documented limitation, not a claim of total detection.
//
// Deliberately uncovered: libpq keyword DSNs (password=...), whose prose
// collision risk outweighs the gain — connection strings in this codebase
// travel as URLs, which are covered below.
type secretPattern struct {
	re   *regexp.Regexp
	repl string
}

var secretSpanPatterns = []secretPattern{
	// Stripe-style publishable/secret keys with live/test qualifier.
	{regexp.MustCompile(`(^|[^A-Za-z0-9_-])(sk-(?:live|test)-[A-Za-z0-9_-]{20,})`), "${1}[REDACTED]"},
	// Underscore variants of the same families.
	{regexp.MustCompile(`(^|[^A-Za-z0-9_])(sk_(?:live|test)_[A-Za-z0-9_]{20,})`), "${1}[REDACTED]"},
	// OpenAI project keys.
	{regexp.MustCompile(`(^|[^A-Za-z0-9_-])(sk-proj-[A-Za-z0-9_-]{20,})`), "${1}[REDACTED]"},
	// AWS access key IDs: AKIA + 16 uppercase alphanumerics. Overlong
	// runs redact from the head (fail-closed: the visible tail alone is
	// not a usable credential).
	{regexp.MustCompile(`(^|[^A-Za-z0-9])(AKIA[0-9A-Z]{16})`), "${1}[REDACTED]"},
	// Slack tokens: xox{bearer,app,bot,page,rsa?} + body.
	{regexp.MustCompile(`(^|[^A-Za-z0-9-])(xox[baprs]-[A-Za-z0-9-]{10,})`), "${1}[REDACTED]"},
	// GitHub personal / OAuth / fine-grained tokens.
	{regexp.MustCompile(`(^|[^A-Za-z0-9_])(ghp_[A-Za-z0-9]{20,})`), "${1}[REDACTED]"},
	{regexp.MustCompile(`(^|[^A-Za-z0-9_])(gho_[A-Za-z0-9]{20,})`), "${1}[REDACTED]"},
	{regexp.MustCompile(`(^|[^A-Za-z0-9_])(github_pat_[A-Za-z0-9_]{20,})`), "${1}[REDACTED]"},
	// Groq API keys.
	{regexp.MustCompile(`(^|[^A-Za-z0-9_])(gsk_[A-Za-z0-9]{20,})`), "${1}[REDACTED]"},
	// Bearer scheme tokens: the scheme label survives, the token does not.
	{regexp.MustCompile(`(?i)(^|[^A-Za-z])(bearer\s+)([A-Za-z0-9\-._~+/=]{20,})`), "${1}${2}[REDACTED]"},
	// JWTs: three base64url segments with a JOSE header.
	{regexp.MustCompile(`\beyJ[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}\b`), "[REDACTED]"},
	// URL-embedded passwords (postgres://user:PASS@host). Only the
	// password redacts; scheme, user, and the @host tail survive.
	// User-less, password-less, and port-only URLs never match.
	{regexp.MustCompile(`([A-Za-z][A-Za-z0-9+.-]*://[^/\s:@]+:)([^@/\s]+)(@)`), "${1}[REDACTED]${3}"},
	// PEM private keys (non-greedy; RE2 stays linear-time). PUBLIC
	// keys are not secrets and deliberately do not match.
	{regexp.MustCompile(`-----BEGIN [A-Z0-9 ]*PRIVATE KEY-----[\s\S]*?-----END [A-Z0-9 ]*PRIVATE KEY-----`), "[REDACTED PEM PRIVATE KEY]"},
}

// MatchSecretSpan reports whether s holds any credential-shaped span.
func MatchSecretSpan(s string) bool {
	for _, p := range secretSpanPatterns {
		if p.re.MatchString(s) {
			return true
		}
	}
	return false
}

// RedactSpans replaces every credential-shaped span in s with
// [REDACTED], preserving boundary characters and surrounding text.
func RedactSpans(s string) string {
	for _, p := range secretSpanPatterns {
		s = p.re.ReplaceAllString(s, p.repl)
	}
	return s
}
