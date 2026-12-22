package receipts

// OD-24-02: tamper evidence at the receipts layer. The frozen kernel K4
// audit ledger (app.audit_events) is append-only but has no hash chain;
// this file keeps a parallel, tenant-scoped hash chain in the Studio-owned
// schema and appends one link in the SAME tenant transaction as every
// receipt (Emitter.EmitTx). Nothing here touches kernel/.
//
// Canonical v1 encoding:
//
//	hash    = sha256("studio.receipts.chain.v1" || prev_hash || canonical(row))
//	canonical(row) = for each field, in this fixed order:
//	                   u64be(len(field)) || field
//	                 fields: tenant_id, seq (decimal), action, outcome,
//	                         object, details_digest, authority_kind,
//	                         authority_id, recorded_at (RFC3339Nano, UTC)
//
// prev_hash is the predecessor's 64-lowercase-hex hash; seq 1 links to
// GenesisHash. The length prefixes make concatenation unambiguous:
// ("ab","c") and ("a","bc") encode differently. The domain string
// separates this hash from any other use of the same fields.
//
// What the chain proves: a row updated, deleted, inserted, or reordered
// after the fact no longer recomputes (or no longer links), and the
// per-tenant head row serializes concurrent appends so no fork is
// possible. What it does NOT prove: a writer who rewrites rows AND
// recomputes the whole suffix AND updates the head is undetectable by
// the chain alone; the external signed checkpoint (checkpoint.go) is the
// out-of-band anchor for exactly that case. Kernel audit rows are not
// chained.

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	// ChainDomain domain-separates the chain hash.
	ChainDomain = "studio.receipts.chain.v1"
	// GenesisHash is the prev_hash of seq 1 (64 hex zeros).
	GenesisHash = "0000000000000000000000000000000000000000000000000000000000000000"
	// maxReportedBreaks bounds the human-readable break list; BreakCount
	// always carries the full number.
	maxReportedBreaks = 20
)

// ChainRow is one link: the durable columns of studio.receipts_chain.
type ChainRow struct {
	TenantID      string
	Seq           int64
	PrevHash      string
	Hash          string
	Action        string
	Outcome       string
	Object        string
	DetailsDigest string
	AuthorityKind string
	AuthorityID   string
	RecordedAt    time.Time
}

// ChainHead is the per-tenant append serialization point.
type ChainHead struct {
	TenantID string
	Seq      int64
	Hash     string
}

// ChainBreak is one integrity defect at a chain position.
type ChainBreak struct {
	Seq    int64  `json:"seq"`
	Reason string `json:"reason"`
}

// ChainReport is the read-only verification verdict. BreakCount 0 means
// every link from GenesisHash to the tip recomputes, links, and matches
// the head (and the checkpoint anchor when one was requested).
type ChainReport struct {
	Tenant         string       `json:"tenant"`
	Links          int64        `json:"links"`
	TipSeq         int64        `json:"tip_seq"`
	TipHash        string       `json:"tip_hash"`
	HeadSeq        int64        `json:"head_seq"`
	HeadHash       string       `json:"head_hash"`
	FirstBrokenSeq int64        `json:"first_broken_seq,omitempty"`
	BreakCount     int          `json:"break_count"`
	Breaks         []ChainBreak `json:"breaks,omitempty"`
	CheckpointSeq  int64        `json:"checkpoint_seq,omitempty"`
	CheckpointOK   bool         `json:"checkpoint_ok,omitempty"`
}

// OK reports whether no break was found.
func (r ChainReport) OK() bool { return r.BreakCount == 0 }

func (r *ChainReport) addBreak(seq int64, reason string) {
	r.BreakCount++
	if r.FirstBrokenSeq == 0 {
		r.FirstBrokenSeq = seq
	}
	if len(r.Breaks) < maxReportedBreaks {
		r.Breaks = append(r.Breaks, ChainBreak{Seq: seq, Reason: reason})
	}
}

// validHash reports whether s is a 64-char lowercase hex SHA-256.
func validHash(s string) bool {
	if len(s) != 64 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}

// canonicalRow encodes every hashed field except prev_hash (supplied as the
// hash prefix) and hash itself, in fixed order, length-prefixed.
func canonicalRow(row ChainRow) []byte {
	var b bytes.Buffer
	for _, f := range []string{
		row.TenantID,
		strconv.FormatInt(row.Seq, 10),
		row.Action,
		row.Outcome,
		row.Object,
		row.DetailsDigest,
		row.AuthorityKind,
		row.AuthorityID,
		row.RecordedAt.UTC().Format(time.RFC3339Nano),
	} {
		var n [8]byte
		binary.BigEndian.PutUint64(n[:], uint64(len(f)))
		b.Write(n[:])
		b.WriteString(f)
	}
	return b.Bytes()
}

// HashRow recomputes one link's hash from its stored fields.
func HashRow(row ChainRow) string {
	h := sha256.New()
	h.Write([]byte(ChainDomain))
	h.Write([]byte(row.PrevHash))
	h.Write(canonicalRow(row))
	return hex.EncodeToString(h.Sum(nil))
}

// DetailsDigest is the secret-hygienic commitment to a receipt's details:
// SHA-256 over the exact JSON bytes handed to the audit service (empty
// details are the audit service's own "{}" default). Raw details are
// never stored in the chain.
func DetailsDigest(details json.RawMessage) string {
	d := []byte(details)
	if len(d) == 0 {
		d = []byte("{}")
	}
	sum := sha256.Sum256(d)
	return hex.EncodeToString(sum[:])
}

// appendChainTx appends one link inside the caller's tenant transaction.
// The tenant head row is locked FOR UPDATE, so concurrent appends for one
// tenant serialize; the caller's transaction is the only transaction.
func appendChainTx(ctx context.Context, tx pgx.Tx, r Receipt, details json.RawMessage) error {
	if r.Tenant == "" {
		return fmt.Errorf("receipts: chain append requires a tenant")
	}
	// Genesis head on first append. ON CONFLICT DO NOTHING converges
	// concurrent first appenders; the FOR UPDATE below then serializes.
	if _, err := tx.Exec(ctx,
		`INSERT INTO studio.receipts_chain_heads (tenant_id, seq, hash)
		 VALUES ($1, 0, $2) ON CONFLICT (tenant_id) DO NOTHING`,
		r.Tenant, GenesisHash); err != nil {
		return fmt.Errorf("receipts: chain head init: %w", err)
	}
	var prevSeq int64
	var prevHash string
	if err := tx.QueryRow(ctx,
		`SELECT seq, hash FROM studio.receipts_chain_heads
		 WHERE tenant_id = $1 FOR UPDATE`, r.Tenant).Scan(&prevSeq, &prevHash); err != nil {
		return fmt.Errorf("receipts: chain head lock: %w", err)
	}
	// A corrupt head fails closed: never guess a predecessor.
	if !validHash(prevHash) {
		return fmt.Errorf("receipts: chain head for tenant %q is malformed; refusing to append", r.Tenant)
	}
	var recordedAt time.Time
	if err := tx.QueryRow(ctx, `SELECT now()`).Scan(&recordedAt); err != nil {
		return fmt.Errorf("receipts: chain time: %w", err)
	}
	object := r.Object
	if object == "" {
		object = r.Tool + "/" + r.Agent
	}
	row := ChainRow{
		TenantID:      r.Tenant,
		Seq:           prevSeq + 1,
		PrevHash:      prevHash,
		Action:        r.Action,
		Outcome:       r.Outcome,
		Object:        object,
		DetailsDigest: DetailsDigest(details),
		AuthorityKind: r.AuthorityKind,
		AuthorityID:   r.AuthorityID,
		RecordedAt:    recordedAt,
	}
	row.Hash = HashRow(row)
	if _, err := tx.Exec(ctx,
		`INSERT INTO studio.receipts_chain
		 (tenant_id, seq, prev_hash, hash, action, outcome, object,
		  details_digest, authority_kind, authority_id, recorded_at)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)`,
		row.TenantID, row.Seq, row.PrevHash, row.Hash, row.Action, row.Outcome,
		row.Object, row.DetailsDigest, row.AuthorityKind, row.AuthorityID,
		row.RecordedAt); err != nil {
		return fmt.Errorf("receipts: chain insert: %w", err)
	}
	if _, err := tx.Exec(ctx,
		`UPDATE studio.receipts_chain_heads SET seq = $2, hash = $3
		 WHERE tenant_id = $1`, r.Tenant, row.Seq, row.Hash); err != nil {
		return fmt.Errorf("receipts: chain head advance: %w", err)
	}
	return nil
}

// VerifyChain recomputes one tenant's chain READ-ONLY and reports the tip,
// the first broken seq, and counts. Rows of other tenants are invisible
// through RLS (the read also carries an explicit tenant predicate).
// Breaks are reported in the report, not as an error; error is reserved
// for operational failures.
func VerifyChain(ctx context.Context, pool *pgxpool.Pool, tenant string) (ChainReport, error) {
	return verifyChain(ctx, pool, tenant, nil)
}

// VerifyChainCheckpoint is VerifyChain plus an anchor proof: the checkpoint
// (whose signature the caller verifies with VerifyCheckpoint) must be
// present in the chain at its seq with its hash (an intact ancestor of the
// tip, or the tip itself). This is what makes a checkpoint useful after
// legitimate appends: the tip may have moved on, but the anchored history
// cannot be rewritten without detection.
// Deprecated: VerifyChainCheckpoint anchors a checkpoint WITHOUT verifying
// its signature; a caller-supplied checkpoint therefore carries no trust.
// Use VerifySignedChainCheckpoint.
func VerifyChainCheckpoint(ctx context.Context, pool *pgxpool.Pool, cp Checkpoint) (ChainReport, error) {
	if err := validateCheckpoint(cp); err != nil {
		return ChainReport{}, err
	}
	return verifyChain(ctx, pool, cp.Tenant, &cp)
}

// VerifySignedChainCheckpoint is the trustworthy anchor proof: it verifies the
// ed25519 signature over the checkpoint, then proves the anchored (seq, hash)
// is an intact ancestor of the tenant's chain. A checkpoint whose signature
// does not verify is refused before any database read.
func VerifySignedChainCheckpoint(ctx context.Context, pool *pgxpool.Pool, sc SignedCheckpoint, pub ed25519.PublicKey) (ChainReport, error) {
	if err := VerifyCheckpoint(sc, pub); err != nil {
		return ChainReport{}, err
	}
	return verifyChain(ctx, pool, sc.Checkpoint.Tenant, &sc.Checkpoint)
}

func verifyChain(ctx context.Context, pool *pgxpool.Pool, tenant string, anchor *Checkpoint) (ChainReport, error) {
	if tenant == "" {
		return ChainReport{}, fmt.Errorf("receipts: verify chain requires a tenant")
	}
	// One REPEATABLE READ read-only snapshot: rows and head cannot skew
	// against a concurrent append, and nothing can be written.
	tx, err := pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return ChainReport{}, fmt.Errorf("receipts: verify begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `SELECT set_config('app.tenant_id', $1, true)`, tenant); err != nil {
		return ChainReport{}, fmt.Errorf("receipts: verify tenant context: %w", err)
	}
	rows, err := tx.Query(ctx,
		`SELECT tenant_id, seq, prev_hash, hash, action, outcome, object,
		        details_digest, authority_kind, authority_id, recorded_at
		 FROM studio.receipts_chain WHERE tenant_id = $1 ORDER BY seq`, tenant)
	if err != nil {
		return ChainReport{}, fmt.Errorf("receipts: verify read chain: %w", err)
	}
	var links []ChainRow
	for rows.Next() {
		var row ChainRow
		if err := rows.Scan(&row.TenantID, &row.Seq, &row.PrevHash, &row.Hash, &row.Action,
			&row.Outcome, &row.Object, &row.DetailsDigest, &row.AuthorityKind,
			&row.AuthorityID, &row.RecordedAt); err != nil {
			rows.Close()
			return ChainReport{}, fmt.Errorf("receipts: verify scan chain: %w", err)
		}
		links = append(links, row)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return ChainReport{}, fmt.Errorf("receipts: verify read chain: %w", err)
	}
	var head *ChainHead
	var h ChainHead
	err = tx.QueryRow(ctx,
		`SELECT tenant_id, seq, hash FROM studio.receipts_chain_heads WHERE tenant_id = $1`,
		tenant).Scan(&h.TenantID, &h.Seq, &h.Hash)
	switch {
	case err == nil:
		head = &h
	case !errors.Is(err, pgx.ErrNoRows):
		return ChainReport{}, fmt.Errorf("receipts: verify read head: %w", err)
	}
	rep := verifyLinks(tenant, links, head, anchor)
	return rep, nil
}

// verifyLinks is the pure verifier over loaded rows (the DB path and the
// hermetic tamper tests share it). It never mutates its inputs.
func verifyLinks(tenant string, rows []ChainRow, head *ChainHead, anchor *Checkpoint) ChainReport {
	rep := ChainReport{Tenant: tenant}
	prev := GenesisHash
	want := int64(1)
	for _, row := range rows {
		rep.Links++
		rep.TipSeq, rep.TipHash = row.Seq, row.Hash
		if row.TenantID != tenant {
			rep.addBreak(row.Seq, "row tenant does not match the verified tenant")
		}
		if row.Seq != want {
			rep.addBreak(want, fmt.Sprintf("sequence gap: row %d follows", row.Seq))
		}
		if row.PrevHash != prev {
			rep.addBreak(row.Seq, "previous hash does not link")
		}
		if got := HashRow(row); got != row.Hash {
			rep.addBreak(row.Seq, "content hash mismatch")
		}
		prev = row.Hash
		want = row.Seq + 1
	}
	if head != nil {
		rep.HeadSeq, rep.HeadHash = head.Seq, head.Hash
	}
	switch {
	case len(rows) == 0 && head != nil && head.Seq != 0:
		rep.addBreak(head.Seq, "head exists without chain rows (deleted?)")
	case len(rows) > 0 && head == nil:
		rep.addBreak(rep.TipSeq, "head row missing")
	case len(rows) > 0 && head != nil && (head.Seq != rep.TipSeq || head.Hash != rep.TipHash):
		rep.addBreak(rep.TipSeq, fmt.Sprintf("head %d/%s does not match tip %d/%s",
			head.Seq, shortHash(head.Hash), rep.TipSeq, shortHash(rep.TipHash)))
	}
	if anchor != nil {
		rep.CheckpointSeq = anchor.Seq
		ok := true
		if anchor.Tenant != tenant {
			rep.addBreak(anchor.Seq, "checkpoint tenant does not match the verified tenant")
			ok = false
		}
		found := false
		for _, row := range rows {
			if row.Seq == anchor.Seq {
				found = true
				if row.Hash != anchor.Hash {
					rep.addBreak(anchor.Seq, "checkpoint hash does not match the chain row")
					ok = false
				}
				break
			}
		}
		if !found {
			rep.addBreak(anchor.Seq, fmt.Sprintf("checkpoint seq %d is not in the chain (truncated?)", anchor.Seq))
			ok = false
		}
		rep.CheckpointOK = ok
	}
	return rep
}

// shortHash renders a hash prefix for diagnostics (never the whole value
// in an error path that could reach a terminal log unredacted).
func shortHash(h string) string {
	if len(h) > 8 {
		return h[:8] + "..."
	}
	return h
}
