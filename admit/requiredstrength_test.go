package admit

// GG-25-3 F6: RequiredStrength is part of the generated admission contract.
// Empty stays omitted (existing fingerprints and manifests unchanged); a
// declared value is recorded and validated; async kinds are refused.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeStrengthSource(t *testing.T, src string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

const strengthHeader = `package main

import miniapp "github.com/PithomLabs/miniapp-studio/sdk"

type In struct{}

var app = miniapp.New("demo")

`

func queryStrength(spec string) string {
	return strengthHeader + `var _ = miniapp.Query[In, string](app, "op.read",
	miniapp.Spec[In]{Permission: "op.read"` + spec + `},
	miniapp.Unkeyed(),
	func(ctx miniapp.Reader, in In) (string, error) { return "", nil },
)
`
}

func TestRequiredStrengthInDerivedContract(t *testing.T) {
	// Declared: recorded in the contract and the fingerprint changes.
	dir := writeStrengthSource(t, queryStrength(`, RequiredStrength: "oidc"`))
	with, findings, err := DeriveContract(dir, []string{"main.go"})
	if err != nil || len(findings) != 0 {
		t.Fatalf("derive: %v %v", err, findings)
	}
	if len(with.Operations) != 1 || with.Operations[0].RequiredStrength != "oidc" {
		t.Fatalf("operations = %+v", with.Operations)
	}
	raw, _ := json.Marshal(with.Operations[0])
	if !strings.Contains(string(raw), `"required_strength":"oidc"`) {
		t.Fatalf("contract JSON lacks strength: %s", raw)
	}

	// Undeclared: omitted, so the fingerprint is unchanged.
	dir = writeStrengthSource(t, queryStrength(""))
	without, findings, err := DeriveContract(dir, []string{"main.go"})
	if err != nil || len(findings) != 0 {
		t.Fatalf("derive empty: %v %v", err, findings)
	}
	raw, _ = json.Marshal(without.Operations[0])
	if strings.Contains(string(raw), "required_strength") {
		t.Fatalf("empty strength leaked into the contract: %s", raw)
	}
	if OpFingerprint(with.Operations[0]) == OpFingerprint(without.Operations[0]) {
		t.Fatal("declaring a strength did not change the operation fingerprint")
	}
}

func TestRequiredStrengthRejectedOnAsyncAndMalformed(t *testing.T) {
	job := strengthHeader + `var _ = miniapp.Job[In](app, "job.run",
	miniapp.Spec[In]{Permission: "job.run", LogicalKey: func(in In) string { return "k" },
		Version: 1, RequiredStrength: "oidc"},
	func(ctx miniapp.Task, in In) error { return nil },
)
`
	dir := writeStrengthSource(t, job)
	if _, findings, err := DeriveContract(dir, []string{"main.go"}); err != nil || len(findings) == 0 {
		t.Fatalf("async strength accepted: %v %v", err, findings)
	}

	dir = writeStrengthSource(t, queryStrength(`, RequiredStrength: "oidc session"`))
	_, findings, err := DeriveContract(dir, []string{"main.go"})
	if err != nil || len(findings) == 0 {
		t.Fatalf("malformed strength accepted: %v %v", err, findings)
	}
}
