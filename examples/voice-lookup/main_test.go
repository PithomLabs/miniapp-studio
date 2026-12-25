package main

import (
	"io"
	"os"
	"strings"
	"testing"
)

// The example is user-facing documentation that runs: keep it green
// hermetically (scripted hooks, no network, no keys).
func TestVoiceLookupRuns(t *testing.T) {
	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = w
	main()
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	os.Stdout = old
	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`heard: "look up acme corporation"`,
		"tool: demo.lookup",
		"answer:",
		"spoken:",
	} {
		if !strings.Contains(string(out), want) {
			t.Fatalf("example output lacks %q:\n%s", want, out)
		}
	}
}
