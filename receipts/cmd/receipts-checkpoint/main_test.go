package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/PithomLabs/miniapp-studio/receipts"
)

func TestWriteExclusiveRefusesOverwrite(t *testing.T) {
	p := filepath.Join(t.TempDir(), "artifact")
	if err := writeExclusive(p, []byte("first"), 0o600); err != nil {
		t.Fatalf("create: %v", err)
	}
	fi, err := os.Stat(p)
	if err != nil {
		t.Fatal(err)
	}
	if fi.Mode().Perm() != 0o600 {
		t.Fatalf("mode = %04o, want 0600", fi.Mode().Perm())
	}
	err = writeExclusive(p, []byte("second"), 0o600)
	if err == nil || !strings.Contains(err.Error(), "refusing to overwrite") {
		t.Fatalf("overwrite = %v, want refusal", err)
	}
	raw, err := os.ReadFile(p)
	if err != nil || string(raw) != "first" {
		t.Fatalf("existing artifact changed: %q %v", raw, err)
	}
}

func TestLoadDSNSources(t *testing.T) {
	t.Setenv("STUDIO_OP_DSN", "postgres://env")
	if got, err := loadDSNOptional(""); err != nil || got != "postgres://env" {
		t.Fatalf("env source = %q, %v", got, err)
	}
	dir := t.TempDir()
	file := filepath.Join(dir, "dsn")
	if err := os.WriteFile(file, []byte("postgres://file\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got, err := loadDSNOptional(file); err != nil || got != "postgres://file" {
		t.Fatalf("file source = %q, %v", got, err)
	}
	loose := filepath.Join(dir, "loose")
	if err := os.WriteFile(loose, []byte("postgres://loose"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := loadDSNOptional(loose); err == nil {
		t.Fatal("world-readable DSN file accepted")
	}
	t.Setenv("STUDIO_OP_DSN", "")
	if _, err := loadDSN(""); err == nil {
		t.Fatal("missing DSN accepted")
	}
}

func TestRunUsage(t *testing.T) {
	if got := run(nil); got != 2 {
		t.Fatalf("no subcommand exit = %d, want 2", got)
	}
	if got := run([]string{"bogus"}); got != 2 {
		t.Fatalf("unknown subcommand exit = %d, want 2", got)
	}
}

func TestKeygenAndSignatureOnlyVerify(t *testing.T) {
	dir := t.TempDir()
	seed := filepath.Join(dir, "seed")
	pub := filepath.Join(dir, "seed.pub")
	if got := keygen([]string{"--seed-file", seed, "--pub-file", pub}); got != 0 {
		t.Fatalf("keygen exit = %d", got)
	}
	if got := keygen([]string{"--seed-file", seed, "--pub-file", pub}); got != 1 {
		t.Fatalf("keygen overwrite exit = %d, want 1", got)
	}
	seedRaw, err := os.ReadFile(seed)
	if err != nil {
		t.Fatal(err)
	}
	priv, err := receipts.ParseSeed(seedRaw)
	if err != nil {
		t.Fatal(err)
	}
	cp := receipts.NewCheckpoint("ten1", 2, strings.Repeat("ab", 32), time.Now())
	sc, err := receipts.SignCheckpoint(cp, priv, "k1")
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(sc)
	if err != nil {
		t.Fatal(err)
	}
	artifact := filepath.Join(dir, "checkpoint.json")
	if err := os.WriteFile(artifact, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	if got := verify([]string{"--artifact", artifact, "--pubkey-file", pub}); got != 0 {
		t.Fatalf("signature-only verify exit = %d", got)
	}
	// Tampered field: the signature check must fail.
	sc.Checkpoint.Seq++
	raw, err = json.Marshal(sc)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(artifact, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	if got := verify([]string{"--artifact", artifact, "--pubkey-file", pub}); got != 1 {
		t.Fatalf("tampered verify exit = %d, want 1", got)
	}
}
