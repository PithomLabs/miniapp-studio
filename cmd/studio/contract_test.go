package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestContractCheckMatch(t *testing.T) {
	var out bytes.Buffer
	if err := runContractTo([]string{"check", "../../admit/testdata/pass-v3"}, &out); err != nil {
		t.Fatalf("match err = %v", err)
	}
	if !strings.Contains(out.String(), "MATCH sha256:") {
		t.Fatalf("output = %q", out.String())
	}
}

func TestContractCheckMismatchJSON(t *testing.T) {
	var out bytes.Buffer
	err := runContractTo([]string{"check", "../../admit/testdata/fail-derived-mismatch", "--format", "json"}, &out)
	if err == nil {
		t.Fatal("mismatch accepted")
	}
	var doc map[string]any
	if err := json.Unmarshal(out.Bytes(), &doc); err != nil {
		t.Fatalf("output not JSON: %q", out.String())
	}
	if doc["verdict"] != "mismatch" {
		t.Fatalf("verdict = %v", doc)
	}
	found := false
	if list, ok := doc["findings"].([]any); ok {
		for _, f := range list {
			if s, ok := f.(string); ok && strings.Contains(s, "tampered.permission") {
				found = true
			}
		}
	}
	if !found {
		t.Fatalf("tampered finding missing: %v", doc)
	}
}

func TestContractCheckUsage(t *testing.T) {
	var out bytes.Buffer
	if err := runContractTo([]string{}, &out); err == nil {
		t.Fatal("empty accepted")
	}
	if err := runContractTo([]string{"check"}, &out); err == nil {
		t.Fatal("missing dir accepted")
	}
	if err := runContractTo([]string{"check", "x", "--format", "yaml"}, &out); err == nil {
		t.Fatal("bad format accepted")
	}
}
