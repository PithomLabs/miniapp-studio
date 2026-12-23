package receipts

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func testCheckpointKey(t *testing.T) (ed25519.PublicKey, ed25519.PrivateKey) {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return pub, priv
}

func testCheckpoint() Checkpoint {
	return NewCheckpoint("ten1", 7, strings.Repeat("ab", 32),
		time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC))
}

func TestCheckpointSignVerify(t *testing.T) {
	pub, priv := testCheckpointKey(t)
	sc, err := SignCheckpoint(testCheckpoint(), priv, "k1")
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	if sc.Checkpoint.KeyID != "k1" {
		t.Fatalf("key id = %q, want k1", sc.Checkpoint.KeyID)
	}
	if err := VerifyCheckpoint(sc, pub); err != nil {
		t.Fatalf("verify: %v", err)
	}
	// The artifact survives JSON round-trip byte-for-byte in meaning.
	raw, err := json.Marshal(sc)
	if err != nil {
		t.Fatal(err)
	}
	var back SignedCheckpoint
	if err := json.Unmarshal(raw, &back); err != nil {
		t.Fatal(err)
	}
	if err := VerifyCheckpoint(back, pub); err != nil {
		t.Fatalf("verify after round-trip: %v", err)
	}
}

func TestCheckpointRefusesWrongKeyAndTampering(t *testing.T) {
	pub, priv := testCheckpointKey(t)
	otherPub, _ := testCheckpointKey(t)
	sc, err := SignCheckpoint(testCheckpoint(), priv, "k1")
	if err != nil {
		t.Fatal(err)
	}
	if err := VerifyCheckpoint(sc, otherPub); err == nil {
		t.Fatal("wrong public key accepted")
	}
	tampered := sc
	tampered.Checkpoint.Seq++
	if err := VerifyCheckpoint(tampered, pub); err == nil {
		t.Fatal("tampered seq accepted")
	}
	tampered = sc
	tampered.Checkpoint.Tenant = "ten2"
	if err := VerifyCheckpoint(tampered, pub); err == nil {
		t.Fatal("tampered tenant accepted")
	}
	tampered = sc
	tampered.Checkpoint.Hash = strings.Repeat("cd", 32)
	if err := VerifyCheckpoint(tampered, pub); err == nil {
		t.Fatal("tampered hash accepted")
	}
	tampered = sc
	tampered.Signature = strings.Repeat("0", len(sc.Signature))
	if err := VerifyCheckpoint(tampered, pub); err == nil {
		t.Fatal("tampered signature accepted")
	}
	if err := VerifyCheckpoint(sc, pub[:16]); err == nil {
		t.Fatal("short public key accepted")
	}
}

func TestCheckpointRefusesEmptyOrMismatchedFields(t *testing.T) {
	_, priv := testCheckpointKey(t)
	mutations := map[string]func(*Checkpoint){
		"zero version":    func(c *Checkpoint) { c.Version = 0 },
		"future version":  func(c *Checkpoint) { c.Version = 2 },
		"empty tenant":    func(c *Checkpoint) { c.Tenant = "" },
		"blank tenant":    func(c *Checkpoint) { c.Tenant = "  " },
		"zero seq":        func(c *Checkpoint) { c.Seq = 0 },
		"negative seq":    func(c *Checkpoint) { c.Seq = -1 },
		"empty hash":      func(c *Checkpoint) { c.Hash = "" },
		"short hash":      func(c *Checkpoint) { c.Hash = "abcd" },
		"uppercase hash":  func(c *Checkpoint) { c.Hash = strings.Repeat("AB", 32) },
		"empty issued_at": func(c *Checkpoint) { c.IssuedAt = "" },
		"bad issued_at":   func(c *Checkpoint) { c.IssuedAt = "yesterday" },
	}
	for name, mutate := range mutations {
		cp := testCheckpoint()
		mutate(&cp)
		if _, err := SignCheckpoint(cp, priv, "k1"); err == nil {
			t.Errorf("%s: signed, want refusal", name)
		}
	}
	if _, err := SignCheckpoint(testCheckpoint(), priv, ""); err == nil {
		t.Error("empty key id signed")
	}
	cp := testCheckpoint()
	cp.KeyID = "other"
	if _, err := SignCheckpoint(cp, priv, "k1"); err == nil {
		t.Error("mismatched key id signed")
	}
	if _, err := SignCheckpoint(testCheckpoint(), priv[:32], "k1"); err == nil {
		t.Error("short private key signed")
	}
}

func TestCheckpointCanonicalJSONPinned(t *testing.T) {
	cp := testCheckpoint()
	cp.KeyID = "k1"
	got, err := canonicalCheckpointJSON(cp)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"version":1,"tenant":"ten1","seq":7,"hash":"` + strings.Repeat("ab", 32) +
		`","issued_at":"2026-12-22T12:00:00Z","key_id":"k1"}`
	if string(got) != want {
		t.Fatalf("canonical JSON drifted:\n got %s\nwant %s", got, want)
	}
	// A non-UTC timestamp is normalized to the same canonical form.
	cp.IssuedAt = "2026-12-22T14:00:00+02:00"
	if again, err := canonicalCheckpointJSON(cp); err != nil || string(again) != want {
		t.Fatalf("non-UTC issued_at not normalized: %s (%v)", again, err)
	}
}

func TestCheckpointKeyFileFormats(t *testing.T) {
	seed := make([]byte, ed25519.SeedSize)
	if _, err := rand.Read(seed); err != nil {
		t.Fatal(err)
	}
	priv, err := ParseSeed([]byte(hex.EncodeToString(seed) + "\n"))
	if err != nil {
		t.Fatalf("parse seed: %v", err)
	}
	pub := priv.Public().(ed25519.PublicKey)
	back, err := ParsePublicKey([]byte(PublicKeyHex(pub) + "\n"))
	if err != nil || !back.Equal(pub) {
		t.Fatalf("public key round-trip: %v", err)
	}
	for _, bad := range []string{"", "zz", "abcd", strings.Repeat("ab", 31)} {
		if _, err := ParseSeed([]byte(bad)); err == nil {
			t.Errorf("seed %q accepted", bad)
		}
		if _, err := ParsePublicKey([]byte(bad)); err == nil {
			t.Errorf("public key %q accepted", bad)
		}
	}
}

// TestVerifySignedChainCheckpointRefusesBadSignature pins AR-07: the anchor
// proof verifies the signature itself, so a well-formed but unsigned (or
// wrongly signed) checkpoint is refused before any database read.
func TestVerifySignedChainCheckpointRefusesBadSignature(t *testing.T) {
	pub, priv := testCheckpointKey(t)
	sc, err := SignCheckpoint(testCheckpoint(), priv, "k1")
	if err != nil {
		t.Fatal(err)
	}
	otherPub, _ := testCheckpointKey(t)
	if _, err := VerifySignedChainCheckpoint(context.Background(), nil, sc, otherPub); err == nil {
		t.Fatal("anchor proof accepted a checkpoint signed by another key")
	}
	sc.Signature = strings.Repeat("00", ed25519.SignatureSize)
	if _, err := VerifySignedChainCheckpoint(context.Background(), nil, sc, pub); err == nil {
		t.Fatal("anchor proof accepted a tampered signature")
	}
}
