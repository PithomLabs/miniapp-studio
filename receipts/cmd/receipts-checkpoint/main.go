// Command receipts-checkpoint is the Go helper behind
// scripts/receipts/checkpoint.sh (zero-CLI operator surface):
//
//	receipts-checkpoint keygen     --seed-file F [--pub-file F]
//	receipts-checkpoint checkpoint --tenant T --key-file F --key-id ID --out F [--dsn-file F]
//	receipts-checkpoint verify     --artifact F --pubkey-file F [--dsn-file F]
//
// Key material is read from 0600 files through secrets.ReadSecureFile and
// is never accepted as a flag value, printed, or logged. The DSN comes from
// STUDIO_OP_DSN or a 0600 --dsn-file; connection errors are reported
// generically so no DSN material can reach a terminal or transcript.
package main

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"strings"
	"time"

	"github.com/PithomLabs/miniapp-studio/pgutil"
	"github.com/PithomLabs/miniapp-studio/receipts"
	"github.com/PithomLabs/miniapp-studio/secrets"
)

// maxKeyFileBytes bounds key files: hex keys are tiny; anything larger is
// not a key (fail closed, never read unbounded input).
const maxKeyFileBytes = 256

func main() { os.Exit(run(os.Args[1:])) }

func run(args []string) int {
	if len(args) == 0 {
		usage()
		return 2
	}
	switch args[0] {
	case "keygen":
		return keygen(args[1:])
	case "checkpoint":
		return checkpoint(args[1:])
	case "verify":
		return verify(args[1:])
	default:
		fmt.Fprintf(os.Stderr, "receipts-checkpoint: unknown subcommand %q\n", args[0])
		usage()
		return 2
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: receipts-checkpoint keygen|checkpoint|verify [flags]")
	fmt.Fprintln(os.Stderr, "  keygen     --seed-file F [--pub-file F]")
	fmt.Fprintln(os.Stderr, "  checkpoint --tenant T --key-file F --key-id ID --out F [--dsn-file F]")
	fmt.Fprintln(os.Stderr, "  verify     --artifact F --pubkey-file F [--dsn-file F]")
}

func fail(format string, args ...any) int {
	fmt.Fprintf(os.Stderr, "receipts-checkpoint: "+format+"\n", args...)
	return 1
}

// keygen creates a new ed25519 seed file (0600, never overwritten) and
// prints the public key. Owner-terminal action: the seed never leaves the
// operator's filesystem.
func keygen(args []string) int {
	fs := flag.NewFlagSet("keygen", flag.ContinueOnError)
	seedFile := fs.String("seed-file", "", "path for the new ed25519 seed (0600, refuses overwrite)")
	pubFile := fs.String("pub-file", "", "optional path for the public key file")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *seedFile == "" {
		return fail("keygen needs --seed-file")
	}
	seed := make([]byte, ed25519.SeedSize)
	if _, err := rand.Read(seed); err != nil {
		return fail("keygen: random: %v", err)
	}
	priv := ed25519.NewKeyFromSeed(seed)
	pub := priv.Public().(ed25519.PublicKey)
	if err := writeExclusive(*seedFile, []byte(hex.EncodeToString(seed)+"\n"), 0o600); err != nil {
		return fail("keygen: %v", err)
	}
	if *pubFile != "" {
		if err := writeExclusive(*pubFile, []byte(receipts.PublicKeyHex(pub)+"\n"), 0o600); err != nil {
			return fail("keygen: %v", err)
		}
	}
	fmt.Printf("wrote seed file %s (0600)\n", *seedFile)
	if *pubFile != "" {
		fmt.Printf("wrote public key file %s\n", *pubFile)
	}
	fmt.Printf("public key: %s\n", receipts.PublicKeyHex(pub))
	return 0
}

// checkpoint verifies the tenant's chain read-only and signs its current tip.
func checkpoint(args []string) int {
	fs := flag.NewFlagSet("checkpoint", flag.ContinueOnError)
	tenant := fs.String("tenant", "", "tenant id (required)")
	keyFile := fs.String("key-file", "", "0600 ed25519 seed file from keygen (required)")
	keyID := fs.String("key-id", "", "key rotation label recorded in the checkpoint (required)")
	out := fs.String("out", "", "signed checkpoint JSON output path (required; refuses overwrite)")
	dsnFile := fs.String("dsn-file", "", "0600 file holding the DSN (or set STUDIO_OP_DSN)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *tenant == "" || *keyFile == "" || *keyID == "" || *out == "" {
		return fail("checkpoint needs --tenant --key-file --key-id --out")
	}
	seedRaw, _, err := secrets.ReadSecureFile(*keyFile, maxKeyFileBytes)
	if err != nil {
		return fail("checkpoint: key file: %v", err)
	}
	priv, err := receipts.ParseSeed(seedRaw)
	if err != nil {
		return fail("checkpoint: %v", err)
	}
	dsn, err := loadDSN(*dsnFile)
	if err != nil {
		return fail("checkpoint: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	pool, err := pgutil.NewPool(ctx, dsn, 0)
	if err != nil {
		return fail("checkpoint: cannot open the database pool (check DSN)")
	}
	defer pool.Close()
	rep, err := receipts.VerifyChain(ctx, pool, *tenant)
	if err != nil {
		return fail("checkpoint: verify chain: %v", err)
	}
	if !rep.OK() {
		printBreaks(rep)
		return fail("checkpoint: chain for tenant %q does not verify; refusing to anchor a broken chain", *tenant)
	}
	if rep.TipSeq == 0 {
		return fail("checkpoint: tenant %q has no receipts yet; nothing to anchor", *tenant)
	}
	cp := receipts.NewCheckpoint(*tenant, rep.TipSeq, rep.TipHash, time.Now())
	sc, err := receipts.SignCheckpoint(cp, priv, *keyID)
	if err != nil {
		return fail("checkpoint: sign: %v", err)
	}
	raw, err := json.MarshalIndent(sc, "", "  ")
	if err != nil {
		return fail("checkpoint: encode artifact: %v", err)
	}
	if err := writeExclusive(*out, append(raw, '\n'), 0o644); err != nil {
		return fail("checkpoint: %v", err)
	}
	fmt.Printf("checkpoint: tenant=%s seq=%d hash=%s key_id=%s issued_at=%s\n",
		cp.Tenant, cp.Seq, cp.Hash, cp.KeyID, cp.IssuedAt)
	fmt.Printf("artifact: %s\n", *out)
	return 0
}

// verify checks the artifact signature first; with a DSN it also proves the
// checkpoint is an intact ancestor of the live chain tip.
func verify(args []string) int {
	fs := flag.NewFlagSet("verify", flag.ContinueOnError)
	artifact := fs.String("artifact", "", "signed checkpoint JSON (required)")
	pubkeyFile := fs.String("pubkey-file", "", "0600 ed25519 public key file (required)")
	dsnFile := fs.String("dsn-file", "", "optional 0600 DSN file (or STUDIO_OP_DSN) to check the chain")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *artifact == "" || *pubkeyFile == "" {
		return fail("verify needs --artifact --pubkey-file")
	}
	raw, err := os.ReadFile(*artifact)
	if err != nil {
		return fail("verify: artifact: %v", err)
	}
	var sc receipts.SignedCheckpoint
	if err := json.Unmarshal(raw, &sc); err != nil {
		return fail("verify: artifact is not a signed checkpoint: %v", err)
	}
	pubRaw, _, err := secrets.ReadSecureFile(*pubkeyFile, maxKeyFileBytes)
	if err != nil {
		return fail("verify: public key file: %v", err)
	}
	pub, err := receipts.ParsePublicKey(pubRaw)
	if err != nil {
		return fail("verify: %v", err)
	}
	if err := receipts.VerifyCheckpoint(sc, pub); err != nil {
		return fail("verify: %v", err)
	}
	cp := sc.Checkpoint
	fmt.Printf("signature: OK (tenant=%s seq=%d hash=%s key_id=%s issued_at=%s)\n",
		cp.Tenant, cp.Seq, cp.Hash, cp.KeyID, cp.IssuedAt)
	dsn, err := loadDSNOptional(*dsnFile)
	if err != nil {
		return fail("verify: %v", err)
	}
	if dsn == "" {
		fmt.Println("chain: NOT CHECKED (no DSN supplied)")
		return 0
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	pool, err := pgutil.NewPool(ctx, dsn, 0)
	if err != nil {
		return fail("verify: cannot open the database pool (check DSN)")
	}
	defer pool.Close()
	rep, err := receipts.VerifySignedChainCheckpoint(ctx, pool, sc, pub)
	if err != nil {
		return fail("verify: chain: %v", err)
	}
	if !rep.OK() {
		printBreaks(rep)
		return fail("verify: chain does not verify against the checkpoint")
	}
	fmt.Printf("chain: OK (checkpoint seq %d is intact; tip seq %d hash %s; %d link(s) verified)\n",
		cp.Seq, rep.TipSeq, rep.TipHash, rep.Links)
	return 0
}

func printBreaks(rep receipts.ChainReport) {
	for _, b := range rep.Breaks {
		fmt.Fprintf(os.Stderr, "break seq %d: %s\n", b.Seq, b.Reason)
	}
	if rep.BreakCount > len(rep.Breaks) {
		fmt.Fprintf(os.Stderr, "... %d break(s) total, first %d shown\n", rep.BreakCount, len(rep.Breaks))
	}
}

// loadDSN resolves the DSN from a 0600 file or STUDIO_OP_DSN. The value is
// never printed.
func loadDSN(dsnFile string) (string, error) {
	dsn, err := loadDSNOptional(dsnFile)
	if err != nil {
		return "", err
	}
	if dsn == "" {
		return "", fmt.Errorf("no DSN: set STUDIO_OP_DSN or pass --dsn-file")
	}
	return dsn, nil
}

func loadDSNOptional(dsnFile string) (string, error) {
	if dsnFile != "" {
		raw, _, err := secrets.ReadSecureFile(dsnFile, secrets.MaxValueBytes)
		if err != nil {
			return "", fmt.Errorf("dsn file: %w", err)
		}
		return strings.TrimSpace(string(raw)), nil
	}
	return os.Getenv("STUDIO_OP_DSN"), nil
}

// writeExclusive creates path with O_EXCL: an existing artifact is never
// overwritten (evidence and keys are immutable once written).
func writeExclusive(path string, data []byte, mode os.FileMode) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
	if err != nil {
		if errors.Is(err, fs.ErrExist) {
			return fmt.Errorf("refusing to overwrite %q (delete it explicitly to rotate)", path)
		}
		return fmt.Errorf("create %q: %w", path, err)
	}
	defer f.Close()
	if _, err := f.Write(data); err != nil {
		return fmt.Errorf("write %q: %w", path, err)
	}
	return nil
}
