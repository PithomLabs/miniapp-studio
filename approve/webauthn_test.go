package approve

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"testing"
	"time"
)

func testRP() RPConfig {
	return RPConfig{ID: "localhost", Origins: []string{"http://localhost:8471"}}
}

func enrollKey(t *testing.T) (Credential, *ecdsa.PrivateKey) {
	t.Helper()
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return Credential{
		ID: "cred-1", Owner: "op-1",
		X: fmt.Sprintf("%064x", priv.PublicKey.X),
		Y: fmt.Sprintf("%064x", priv.PublicKey.Y),
	}, priv
}

// ceremony mints a challenge and returns a signer closure: call it
// with the final authData + clientData map to get a correctly
// signed assertion (so each refusal test fails on the intended
// gate, not on a stale signature).
func ceremony(t *testing.T, c *Challenges, now time.Time, priv *ecdsa.PrivateKey) (key string, raw []byte, sign func(auth []byte, cd map[string]any) Assertion) {
	t.Helper()
	var err error
	raw, key, err = c.Mint("req-1", now)
	if err != nil {
		t.Fatal(err)
	}
	return key, raw, func(auth []byte, cd map[string]any) Assertion {
		t.Helper()
		cdBytes, err := json.Marshal(cd)
		if err != nil {
			t.Fatal(err)
		}
		cdHash := sha256.Sum256(cdBytes)
		msg := append(append([]byte{}, auth...), cdHash[:]...)
		sig, err := ecdsa.SignASN1(rand.Reader, priv, msg)
		if err != nil {
			t.Fatal(err)
		}
		return Assertion{CredentialID: "cred-1", AuthData: auth, ClientData: cdBytes, Signature: sig}
	}
}

func goodAuth(t *testing.T, flags byte, count uint32) []byte {
	t.Helper()
	rpHash := sha256.Sum256([]byte("localhost"))
	return []byte{rpHash[0], rpHash[1], rpHash[2], rpHash[3], rpHash[4], rpHash[5], rpHash[6], rpHash[7],
		rpHash[8], rpHash[9], rpHash[10], rpHash[11], rpHash[12], rpHash[13], rpHash[14], rpHash[15],
		rpHash[16], rpHash[17], rpHash[18], rpHash[19], rpHash[20], rpHash[21], rpHash[22], rpHash[23],
		rpHash[24], rpHash[25], rpHash[26], rpHash[27], rpHash[28], rpHash[29], rpHash[30], rpHash[31],
		flags, byte(count >> 24), byte(count >> 16), byte(count >> 8), byte(count)}
}

func goodCD(raw []byte) map[string]any {
	return map[string]any{
		"type":      "webauthn.get",
		"challenge": base64.RawURLEncoding.EncodeToString(raw),
		"origin":    "http://localhost:8471",
	}
}

func TestWebAuthnRoundTrip(t *testing.T) {
	now := time.Now()
	c := NewChallenges(testRP())
	cred, priv := enrollKey(t)
	key, raw, sign := ceremony(t, c, now, priv)
	got, err := c.Verify(now, key, cred, sign(goodAuth(t, 0x01, 1), goodCD(raw)))
	if err != nil {
		t.Fatalf("valid assertion refused: %v", err)
	}
	if got != 1 {
		t.Fatalf("signCount = %d, want 1", got)
	}
}

func TestWebAuthnRefusals(t *testing.T) {
	now := time.Now()
	setup := func() (*Challenges, Credential, *ecdsa.PrivateKey) {
		c := NewChallenges(testRP())
		cred, priv := enrollKey(t)
		return c, cred, priv
	}
	// Wrong challenge (correctly signed over the wrong value).
	c, cred, priv := setup()
	key, raw, sign := ceremony(t, c, now, priv)
	cd := goodCD(raw)
	cd["challenge"] = base64.RawURLEncoding.EncodeToString([]byte("wrong-challenge-00000000000000"))
	if _, err := c.Verify(now, key, cred, sign(goodAuth(t, 0x01, 1), cd)); err == nil {
		t.Fatal("wrong challenge accepted")
	}
	// Wrong origin.
	c, cred, priv = setup()
	key, raw, sign = ceremony(t, c, now, priv)
	cd = goodCD(raw)
	cd["origin"] = "https://evil.example"
	if _, err := c.Verify(now, key, cred, sign(goodAuth(t, 0x01, 1), cd)); err == nil {
		t.Fatal("wrong origin accepted")
	}
	// Wrong type.
	c, cred, priv = setup()
	key, raw, sign = ceremony(t, c, now, priv)
	cd = goodCD(raw)
	cd["type"] = "webauthn.create"
	if _, err := c.Verify(now, key, cred, sign(goodAuth(t, 0x01, 1), cd)); err == nil {
		t.Fatal("wrong type accepted")
	}
	// Unknown clientData field.
	c, cred, priv = setup()
	key, raw, sign = ceremony(t, c, now, priv)
	cd = goodCD(raw)
	cd["extra"] = "smuggled"
	if _, err := c.Verify(now, key, cred, sign(goodAuth(t, 0x01, 1), cd)); err == nil {
		t.Fatal("unknown clientData field accepted")
	}
	// User-present flag clear.
	c, cred, priv = setup()
	key, raw, sign = ceremony(t, c, now, priv)
	if _, err := c.Verify(now, key, cred, sign(goodAuth(t, 0x00, 1), goodCD(raw))); err == nil {
		t.Fatal("UP-clear accepted")
	}
	// rpIdHash mismatch.
	c, cred, priv = setup()
	key, raw, sign = ceremony(t, c, now, priv)
	auth := goodAuth(t, 0x01, 1)
	auth[0] ^= 0xff
	if _, err := c.Verify(now, key, cred, sign(auth, goodCD(raw))); err == nil {
		t.Fatal("rpId mismatch accepted")
	}
	// Corrupt signature.
	c, cred, priv = setup()
	key, raw, sign = ceremony(t, c, now, priv)
	a := sign(goodAuth(t, 0x01, 1), goodCD(raw))
	a.Signature[0] ^= 0xff
	if _, err := c.Verify(now, key, cred, a); err == nil {
		t.Fatal("corrupt signature accepted")
	}
	// Wrong key enrolled.
	c, _, priv = setup()
	other, _ := enrollKey(t)
	key, raw, sign = ceremony(t, c, now, priv)
	if _, err := c.Verify(now, key, other, sign(goodAuth(t, 0x01, 1), goodCD(raw))); err == nil {
		t.Fatal("wrong-key signature accepted")
	}
	// Unknown challenge.
	c, cred, priv = setup()
	_, raw, sign = ceremony(t, c, now, priv)
	if _, err := c.Verify(now, "deadbeef", cred, sign(goodAuth(t, 0x01, 1), goodCD(raw))); err == nil {
		t.Fatal("unknown challenge accepted")
	}
	// Consumed challenge (replay).
	c, cred, priv = setup()
	key, raw, sign = ceremony(t, c, now, priv)
	a = sign(goodAuth(t, 0x01, 1), goodCD(raw))
	if _, err := c.Verify(now, key, cred, a); err != nil {
		t.Fatalf("first use refused: %v", err)
	}
	c2, _, _ := setup()
	_ = c2
	if _, err := c.Verify(now, key, cred, a); err == nil {
		t.Fatal("consumed challenge replayed")
	}
	// Expired challenge.
	c, cred, priv = setup()
	key, raw, sign = ceremony(t, c, now, priv)
	a = sign(goodAuth(t, 0x01, 1), goodCD(raw))
	if _, err := c.Verify(now.Add(ChallengeTTL+time.Second), key, cred, a); err == nil {
		t.Fatal("expired challenge accepted")
	}
	// Mint-again voids the previous challenge.
	c, cred, priv = setup()
	key, raw, sign = ceremony(t, c, now, priv)
	a = sign(goodAuth(t, 0x01, 1), goodCD(raw))
	if _, _, err := c.Mint("req-1", now); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Verify(now, key, cred, a); err == nil {
		t.Fatal("superseded challenge accepted")
	}
	// signCount replay (stored 5, presented 5).
	c, cred, priv = setup()
	cred.SignCount = 5
	key, raw, sign = ceremony(t, c, now, priv)
	if _, err := c.Verify(now, key, cred, sign(goodAuth(t, 0x01, 5), goodCD(raw))); err == nil {
		t.Fatal("signCount replay accepted")
	}
}
