package receipts

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

// validRows builds a synthetic, internally consistent chain. The hermetic
// tests never touch a database: verifyLinks is the same pure verifier the DB
// path uses.
func validRows(n int) []ChainRow {
	rows := make([]ChainRow, 0, n)
	prev := GenesisHash
	for i := 1; i <= n; i++ {
		row := ChainRow{
			TenantID:      "ten1",
			Seq:           int64(i),
			PrevHash:      prev,
			Action:        "grant.requested",
			Outcome:       "ok",
			Object:        "grants/studio-grants",
			DetailsDigest: DetailsDigest(json.RawMessage(`{"grant":"g-1"}`)),
			AuthorityKind: AuthoritySystem,
			AuthorityID:   "studio-grants",
			RecordedAt:    time.Date(2026, 12, 22, 12, 0, i, 0, time.UTC),
		}
		row.Hash = HashRow(row)
		rows = append(rows, row)
		prev = row.Hash
	}
	return rows
}

func headFor(rows []ChainRow) *ChainHead {
	if len(rows) == 0 {
		return nil
	}
	tip := rows[len(rows)-1]
	return &ChainHead{TenantID: tip.TenantID, Seq: tip.Seq, Hash: tip.Hash}
}

func anchorFor(rows []ChainRow, at int) Checkpoint {
	row := rows[at-1]
	return Checkpoint{
		Version: CheckpointVersion, Tenant: row.TenantID, Seq: row.Seq, Hash: row.Hash,
		IssuedAt: time.Date(2026, 12, 22, 13, 0, 0, 0, time.UTC).Format(time.RFC3339Nano),
		KeyID:    "test-key",
	}
}

func TestChainCanonicalHashDeterministic(t *testing.T) {
	row := validRows(1)[0]
	if a, b := HashRow(row), HashRow(row); a != b {
		t.Fatalf("hash not deterministic: %s != %s", a, b)
	}
	if !validHash(row.Hash) {
		t.Fatalf("hash %q is not 64 lowercase hex", row.Hash)
	}
	// The same instant in another zone must hash identically.
	zoned := row
	loc := time.FixedZone("X", 2*60*60)
	zoned.RecordedAt = row.RecordedAt.In(loc)
	if HashRow(zoned) != HashRow(row) {
		t.Fatal("recorded_at timezone changed the hash")
	}
	// Every hashed field participates.
	mutations := map[string]func(*ChainRow){
		"tenant":         func(r *ChainRow) { r.TenantID = "ten2" },
		"seq":            func(r *ChainRow) { r.Seq++ },
		"action":         func(r *ChainRow) { r.Action = "grant.revoked" },
		"outcome":        func(r *ChainRow) { r.Outcome = "deny" },
		"object":         func(r *ChainRow) { r.Object = "other" },
		"details_digest": func(r *ChainRow) { r.DetailsDigest = DetailsDigest(json.RawMessage(`{"grant":"g-2"}`)) },
		"authority_kind": func(r *ChainRow) { r.AuthorityKind = AuthorityOwner },
		"authority_id":   func(r *ChainRow) { r.AuthorityID = "someone" },
		"recorded_at":    func(r *ChainRow) { r.RecordedAt = r.RecordedAt.Add(time.Second) },
	}
	for name, mutate := range mutations {
		m := row
		mutate(&m)
		if HashRow(m) == row.Hash {
			t.Errorf("%s mutation did not change the hash", name)
		}
	}
	// prev_hash is part of the hash too.
	prev := row
	prev.PrevHash = strings.Repeat("1", 64)
	if HashRow(prev) == row.Hash {
		t.Fatal("prev_hash mutation did not change the hash")
	}
}

func TestChainCanonicalEncodingUnambiguous(t *testing.T) {
	// Without length prefixes ("ab","c") and ("a","bc") would concatenate
	// identically. The encoding must distinguish them.
	a := validRows(1)[0]
	a.Action, a.Outcome = "ab", "c"
	b := validRows(1)[0]
	b.Action, b.Outcome = "a", "bc"
	if string(canonicalRow(a)) == string(canonicalRow(b)) {
		t.Fatal("canonical encoding is ambiguous across field boundaries")
	}
	if HashRow(a) == HashRow(b) {
		t.Fatal("ambiguous encoding produced equal hashes")
	}
}

func TestDetailsDigestNeverStoresRawDetails(t *testing.T) {
	raw := json.RawMessage(`{"lease":"SECRET-CANARY"}`)
	d := DetailsDigest(raw)
	if !validHash(d) || strings.Contains(d, "SECRET") {
		t.Fatalf("digest %q is not an opaque hash", d)
	}
	if d != DetailsDigest(raw) {
		t.Fatal("digest not deterministic")
	}
	if d == DetailsDigest(json.RawMessage(`{"lease":"other"}`)) {
		t.Fatal("different details share a digest")
	}
	if DetailsDigest(nil) != DetailsDigest(json.RawMessage(`{}`)) {
		t.Fatal("empty details do not match the audit default {}")
	}
}

func TestVerifyLinksDetectsTampering(t *testing.T) {
	t.Run("clean", func(t *testing.T) {
		rows := validRows(3)
		rep := verifyLinks("ten1", rows, headFor(rows), nil)
		if !rep.OK() || rep.Links != 3 || rep.TipSeq != 3 || rep.Breaks != nil {
			t.Fatalf("clean chain rejected: %+v", rep)
		}
	})
	t.Run("content updated", func(t *testing.T) {
		rows := validRows(3)
		rows[1].Action = "forged"
		rep := verifyLinks("ten1", rows, headFor(validRows(3)), nil)
		if rep.OK() || rep.FirstBrokenSeq != 2 {
			t.Fatalf("update not detected at seq 2: %+v", rep)
		}
	})
	t.Run("middle deleted", func(t *testing.T) {
		full := validRows(3)
		rows := append(full[:1], full[2:]...)
		rep := verifyLinks("ten1", rows, headFor(full), nil)
		if rep.OK() || rep.FirstBrokenSeq != 2 {
			t.Fatalf("delete not detected at the missing seq 2: %+v", rep)
		}
	})
	t.Run("tip deleted", func(t *testing.T) {
		full := validRows(3)
		rep := verifyLinks("ten1", full[:2], headFor(full), nil)
		if rep.OK() {
			t.Fatalf("tip delete not detected against the head: %+v", rep)
		}
	})
	t.Run("rows reordered", func(t *testing.T) {
		rows := validRows(3)
		rows[1], rows[2] = rows[2], rows[1]
		rep := verifyLinks("ten1", rows, headFor(validRows(3)), nil)
		if rep.OK() {
			t.Fatalf("reorder not detected: %+v", rep)
		}
	})
	t.Run("row inserted", func(t *testing.T) {
		rows := validRows(3)
		extra := rows[2]
		extra.Seq = 2
		extra.PrevHash = rows[0].Hash
		extra.Hash = HashRow(extra)
		rows = append(rows[:1], append([]ChainRow{extra}, rows[1:]...)...)
		rep := verifyLinks("ten1", rows, nil, nil)
		if rep.OK() {
			t.Fatalf("insert not detected: %+v", rep)
		}
	})
	t.Run("head rewritten", func(t *testing.T) {
		rows := validRows(3)
		head := headFor(rows)
		head.Hash = strings.Repeat("f", 64)
		rep := verifyLinks("ten1", rows, head, nil)
		if rep.OK() || rep.FirstBrokenSeq != 3 {
			t.Fatalf("head rewrite not detected: %+v", rep)
		}
	})
	t.Run("head missing", func(t *testing.T) {
		rep := verifyLinks("ten1", validRows(2), nil, nil)
		if rep.OK() {
			t.Fatalf("missing head not detected: %+v", rep)
		}
	})
	t.Run("rows deleted but head kept", func(t *testing.T) {
		rep := verifyLinks("ten1", nil, headFor(validRows(2)), nil)
		if rep.OK() || rep.FirstBrokenSeq != 2 {
			t.Fatalf("mass delete not detected: %+v", rep)
		}
	})
	t.Run("foreign tenant row", func(t *testing.T) {
		rows := validRows(2)
		rows[1].TenantID = "ten2"
		rep := verifyLinks("ten1", rows, nil, nil)
		if rep.OK() {
			t.Fatalf("foreign tenant row not detected: %+v", rep)
		}
	})
}

func TestVerifyLinksCheckpointAnchor(t *testing.T) {
	rows := validRows(3)
	head := headFor(rows)
	cp := anchorFor(rows, 2)
	rep := verifyLinks("ten1", rows, head, &cp)
	if !rep.OK() || !rep.CheckpointOK || rep.CheckpointSeq != 2 {
		t.Fatalf("valid anchor rejected: %+v", rep)
	}
	// An anchor at the tip is valid too.
	tip := anchorFor(rows, 3)
	if rep := verifyLinks("ten1", rows, head, &tip); !rep.OK() || !rep.CheckpointOK {
		t.Fatalf("tip anchor rejected: %+v", rep)
	}
	// Wrong hash at an existing seq.
	bad := cp
	bad.Hash = strings.Repeat("f", 64)
	if rep := verifyLinks("ten1", rows, head, &bad); rep.OK() || rep.CheckpointOK {
		t.Fatalf("wrong anchor hash accepted: %+v", rep)
	}
	// Wrong tenant.
	foreign := cp
	foreign.Tenant = "ten2"
	if rep := verifyLinks("ten1", rows, head, &foreign); rep.OK() || rep.CheckpointOK {
		t.Fatalf("foreign anchor accepted: %+v", rep)
	}
	// Anchor beyond the chain (truncated history).
	beyond := cp
	beyond.Seq = 9
	if rep := verifyLinks("ten1", rows, head, &beyond); rep.OK() || rep.CheckpointOK {
		t.Fatalf("anchor beyond tip accepted: %+v", rep)
	}
	// Anchor after a rewritten history row: the row's hash changed.
	crewritten := anchorFor(rows, 2)
	rewritten := append([]ChainRow(nil), rows...)
	rewritten[0].Outcome = "forged"
	for i := range rewritten {
		if i > 0 {
			rewritten[i].PrevHash = rewritten[i-1].Hash
		}
		rewritten[i].Hash = HashRow(rewritten[i])
	}
	if rep := verifyLinks("ten1", rewritten, nil, &crewritten); rep.CheckpointOK {
		t.Fatalf("anchor matched a rewritten history: %+v", rep)
	}
}
