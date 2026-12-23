package receipts

// OD-24-02 external signed checkpoints. A checkpoint names one verified
// chain position (tenant, seq, hash) and is signed with an ed25519 key whose
// custody is the operator's. The chain alone cannot detect a writer who
// rewrites rows and recomputes the whole suffix; a checkpoint published
// out of band binds the tip those rewrites would have to pass.
//
// Key format (files are read through secrets.OpenSecure/ReadSecureFile,
// 0600, never through flags or chat):
//
//	seed file      64 hex chars (32-byte ed25519 seed) + optional newline
//	public key     64 hex chars (32-byte ed25519 public key) + optional newline
//
// Signature domain separation and canonical JSON:
//
//	message = "studio.receipts.checkpoint.v1" || 0x00 || canonical JSON
//	canonical JSON = {"version":N,"tenant":S,"seq":N,"hash":S,
//	                  "issued_at":S,"key_id":S}
//
// with fields in exactly that order, strings JSON-escaped, no whitespace,
// and issued_at normalized to RFC3339Nano UTC. key_id is a rotation label:
// it is signed but not cryptographically bound to the key, so the operator
// chooses which public key to verify with.

import (
	"bytes"
	"crypto/ed25519"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"
)

const (
	// CheckpointVersion is the supported checkpoint schema version.
	CheckpointVersion = 1
	// CheckpointDomain domain-separates checkpoint signatures from the
	// chain hash and any other ed25519 use.
	CheckpointDomain = "studio.receipts.checkpoint.v1"
)

// Checkpoint names one chain position. Seq > 0: an empty chain has
// nothing to anchor.
type Checkpoint struct {
	Version  int    `json:"version"`
	Tenant   string `json:"tenant"`
	Seq      int64  `json:"seq"`
	Hash     string `json:"hash"`
	IssuedAt string `json:"issued_at"`
	KeyID    string `json:"key_id"`
}

// SignedCheckpoint is the artifact an operator archives or hands to an
// external verifier. The signature is hex-encoded ed25519.
type SignedCheckpoint struct {
	Checkpoint Checkpoint `json:"checkpoint"`
	Signature  string     `json:"signature"`
}

// NewCheckpoint builds a checkpoint for a verified tip. KeyID is set by
// SignCheckpoint.
func NewCheckpoint(tenant string, seq int64, hash string, at time.Time) Checkpoint {
	return Checkpoint{
		Version:  CheckpointVersion,
		Tenant:   tenant,
		Seq:      seq,
		Hash:     hash,
		IssuedAt: at.UTC().Format(time.RFC3339Nano),
	}
}

// validateCheckpoint refuses empty, malformed, or unsupported fields.
func validateCheckpoint(cp Checkpoint) error {
	if cp.Version != CheckpointVersion {
		return fmt.Errorf("receipts: checkpoint version %d unsupported (want %d)", cp.Version, CheckpointVersion)
	}
	if strings.TrimSpace(cp.Tenant) == "" {
		return fmt.Errorf("receipts: checkpoint tenant is required")
	}
	if cp.Seq <= 0 {
		return fmt.Errorf("receipts: checkpoint seq must be positive")
	}
	if !validHash(cp.Hash) {
		return fmt.Errorf("receipts: checkpoint hash must be 64 lowercase hex chars")
	}
	if cp.KeyID == "" {
		return fmt.Errorf("receipts: checkpoint key id is required")
	}
	if _, err := time.Parse(time.RFC3339Nano, cp.IssuedAt); err != nil {
		return fmt.Errorf("receipts: checkpoint issued_at is not RFC3339: %w", err)
	}
	return nil
}

// canonicalCheckpointJSON is the deterministic signed form: fixed field
// order, escaped strings, no insignificant whitespace, UTC timestamp.
func canonicalCheckpointJSON(cp Checkpoint) ([]byte, error) {
	at, err := time.Parse(time.RFC3339Nano, cp.IssuedAt)
	if err != nil {
		return nil, fmt.Errorf("receipts: checkpoint issued_at is not RFC3339: %w", err)
	}
	var b bytes.Buffer
	b.WriteString(`{"version":`)
	b.WriteString(strconv.Itoa(cp.Version))
	b.WriteString(`,"tenant":`)
	writeJSONString(&b, cp.Tenant)
	b.WriteString(`,"seq":`)
	b.WriteString(strconv.FormatInt(cp.Seq, 10))
	b.WriteString(`,"hash":`)
	writeJSONString(&b, cp.Hash)
	b.WriteString(`,"issued_at":`)
	writeJSONString(&b, at.UTC().Format(time.RFC3339Nano))
	b.WriteString(`,"key_id":`)
	writeJSONString(&b, cp.KeyID)
	b.WriteString(`}`)
	return b.Bytes(), nil
}

func writeJSONString(b *bytes.Buffer, s string) {
	enc, _ := json.Marshal(s) // marshaling a string cannot fail
	b.Write(enc)
}

func checkpointMessage(cp Checkpoint) ([]byte, error) {
	canon, err := canonicalCheckpointJSON(cp)
	if err != nil {
		return nil, err
	}
	msg := make([]byte, 0, len(CheckpointDomain)+1+len(canon))
	msg = append(msg, CheckpointDomain...)
	msg = append(msg, 0)
	msg = append(msg, canon...)
	return msg, nil
}

// SignCheckpoint signs cp with priv and labels it keyID. It refuses an
// empty key id, a pre-set different key id, and any invalid field.
func SignCheckpoint(cp Checkpoint, priv ed25519.PrivateKey, keyID string) (SignedCheckpoint, error) {
	if len(priv) != ed25519.PrivateKeySize {
		return SignedCheckpoint{}, fmt.Errorf("receipts: checkpoint signing key must be %d bytes", ed25519.PrivateKeySize)
	}
	if keyID == "" {
		return SignedCheckpoint{}, fmt.Errorf("receipts: checkpoint key id is required")
	}
	if cp.KeyID != "" && cp.KeyID != keyID {
		return SignedCheckpoint{}, fmt.Errorf("receipts: checkpoint key id %q does not match signing key id %q", cp.KeyID, keyID)
	}
	cp.KeyID = keyID
	if err := validateCheckpoint(cp); err != nil {
		return SignedCheckpoint{}, err
	}
	msg, err := checkpointMessage(cp)
	if err != nil {
		return SignedCheckpoint{}, err
	}
	return SignedCheckpoint{
		Checkpoint: cp,
		Signature:  hex.EncodeToString(ed25519.Sign(priv, msg)),
	}, nil
}

// VerifyCheckpoint checks the signature and every field of sc. A wrong
// key, a tampered field, or a malformed artifact is an error; it never
// returns a partial success.
func VerifyCheckpoint(sc SignedCheckpoint, pub ed25519.PublicKey) error {
	if len(pub) != ed25519.PublicKeySize {
		return fmt.Errorf("receipts: checkpoint public key must be %d bytes", ed25519.PublicKeySize)
	}
	if err := validateCheckpoint(sc.Checkpoint); err != nil {
		return err
	}
	sig, err := hex.DecodeString(sc.Signature)
	if err != nil || len(sig) != ed25519.SignatureSize {
		return fmt.Errorf("receipts: checkpoint signature must be %d hex-encoded bytes", ed25519.SignatureSize)
	}
	msg, err := checkpointMessage(sc.Checkpoint)
	if err != nil {
		return err
	}
	if !ed25519.Verify(pub, msg, sig) {
		return fmt.Errorf("receipts: checkpoint signature does not verify")
	}
	return nil
}

// ParseSeed decodes a 64-hex-char ed25519 seed (from a 0600 file) into a
// private key.
func ParseSeed(raw []byte) (ed25519.PrivateKey, error) {
	seed, err := decodeHexKey(raw, ed25519.SeedSize)
	if err != nil {
		return nil, fmt.Errorf("receipts: checkpoint seed: %w", err)
	}
	return ed25519.NewKeyFromSeed(seed), nil
}

// ParsePublicKey decodes a 64-hex-char ed25519 public key.
func ParsePublicKey(raw []byte) (ed25519.PublicKey, error) {
	pub, err := decodeHexKey(raw, ed25519.PublicKeySize)
	if err != nil {
		return nil, fmt.Errorf("receipts: checkpoint public key: %w", err)
	}
	return ed25519.PublicKey(pub), nil
}

// PublicKeyHex renders a public key in the documented file format.
func PublicKeyHex(pub ed25519.PublicKey) string {
	return hex.EncodeToString(pub)
}

func decodeHexKey(raw []byte, size int) ([]byte, error) {
	s := strings.TrimSpace(string(raw))
	if s == "" {
		return nil, fmt.Errorf("empty")
	}
	b, err := hex.DecodeString(s)
	if err != nil {
		return nil, fmt.Errorf("not hex")
	}
	if len(b) != size {
		return nil, fmt.Errorf("want %d bytes, got %d", size, len(b))
	}
	return b, nil
}
