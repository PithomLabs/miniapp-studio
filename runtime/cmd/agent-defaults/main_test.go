package main

import "testing"

// The live task evals this output: quoting must survive the shell.
func TestQuote(t *testing.T) {
	cases := map[string]string{
		"":                          "''",
		"meta":                      "'meta'",
		"https://api.meta.ai/v1":    "'https://api.meta.ai/v1'",
		"openrouter/auto":           "'openrouter/auto'",
		"o'clock":                   "'o'\\''clock'",
		"a b":                       "'a b'",
		"$(touch /tmp/pwned)":       "'$(touch /tmp/pwned)'",
		"muse-spark-1.3":            "'muse-spark-1.3'",
		"claude-3-5-haiku-20241022": "'claude-3-5-haiku-20241022'",
	}
	for in, want := range cases {
		if got := quote(in); got != want {
			t.Errorf("quote(%q) = %q, want %q", in, got, want)
		}
	}
}
