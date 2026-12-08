package store

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/PithomLabs/miniapp-studio/dbenv"
	"github.com/PithomLabs/miniapp-studio/testdb"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Link-ordered verification corpus (W4-followup F4): the old
// id-ordered verifier FALSE-POSITIVES on every inversion
// test here (run red pre-000064); the link-ordered verifier
// passes them all. Tamper tests pin the EXACT new reason
// strings (F2.10 taxonomy) — any wording change fails here
// until deliberately updated with the spec.

type breakRow struct {
	id     int64
	reason string
}

// collectBreaks reads the raw function output (reason SET —
// the Go wrapper reports first+total only).
func collectBreaks(t *testing.T, ctx context.Context, pool *pgxpool.Pool, tenant string) []breakRow {
	t.Helper()
	rows, err := pool.Query(ctx, `SELECT bad_id, reason FROM app.verify_audit_chain($1) ORDER BY bad_id`, tenant)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []breakRow
	for rows.Next() {
		var b breakRow
		if err := rows.Scan(&b.id, &b.reason); err != nil {
			t.Fatal(err)
		}
		out = append(out, b)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

func reasonsOf(rows []breakRow) []string {
	var out []string
	for _, r := range rows {
		out = append(out, r.reason)
	}
	return out
}

func hasReason(rows []breakRow, want string) bool {
	for _, r := range rows {
		if r.reason == want {
			return true
		}
	}
	return false
}

// chainInsertID inserts with an EXPLICIT id (deterministic
// id/chain-order sculpting; the trigger still fires and
// links normally — explicit ids only control PRESENTATION
// order, never linkage).
func chainInsertID(t *testing.T, ctx context.Context, pool *pgxpool.Pool, tenant, tool string, id int64) {
	t.Helper()
	_, err := pool.Exec(ctx, `INSERT INTO app.audit_events
		(id, tenant_id, agent_id, authority_kind, authority_id, miniapp_id, miniapp_version,
		 tool, invocation_id, run_id, action, outcome, details)
		VALUES ($1, $2, 'agent-w1', 'agent-worker', 'w-1', 'studio', 'v2.2',
			$3, gen_random_uuid(), '', 'invoke', 'ok', '{"k":"v"}')`, id, tenant, tool)
	if err != nil {
		t.Fatalf("explicit-id insert %d: %v", id, err)
	}
}

// fixAuditSeq advances the id sequence past explicit ids
// (shared run DB: later sequence inserts must not collide).
func fixAuditSeq(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
	t.Helper()
	if _, err := pool.Exec(ctx, `SELECT setval('app.audit_events_id_seq', (SELECT max(id) FROM app.audit_events))`); err != nil {
		t.Fatal(err)
	}
}

// assertLinearShape proves 1-root/1-tip/all-reachable via
// independent SQL (not by trusting the verifier under test).
func assertLinearShape(t *testing.T, ctx context.Context, pool *pgxpool.Pool, tenant string, wantRows int) {
	t.Helper()
	var roots, tips, reached, hashed int
	q := `SELECT count(*) FROM app.audit_events WHERE tenant_id = $1 AND this_hash IS NOT NULL`
	if err := pool.QueryRow(ctx, q, tenant).Scan(&hashed); err != nil {
		t.Fatal(err)
	}
	if hashed != wantRows {
		t.Fatalf("hashed = %d (want %d)", hashed, wantRows)
	}
	if err := pool.QueryRow(ctx, q+` AND prev_hash = ''`, tenant).Scan(&roots); err != nil {
		t.Fatal(err)
	}
	if roots != 1 {
		t.Fatalf("roots = %d (want exactly 1)", roots)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM app.audit_events t
		WHERE t.tenant_id = $1 AND t.this_hash IS NOT NULL
		AND NOT EXISTS (SELECT 1 FROM app.audit_events c
			WHERE c.tenant_id = $1 AND c.this_hash IS NOT NULL AND c.prev_hash = t.this_hash)`,
		tenant).Scan(&tips); err != nil {
		t.Fatal(err)
	}
	if tips != 1 {
		t.Fatalf("tips = %d (want exactly 1)", tips)
	}
	if err := pool.QueryRow(ctx, `WITH RECURSIVE walk(h) AS (
			SELECT t.this_hash FROM app.audit_events t
			WHERE t.tenant_id = $1 AND t.this_hash IS NOT NULL AND t.prev_hash = ''
			UNION
			SELECT c.this_hash FROM app.audit_events c JOIN walk w ON c.prev_hash = w.h
			WHERE c.tenant_id = $1 AND c.this_hash IS NOT NULL
		) SELECT count(*) FROM walk`, tenant).Scan(&reached); err != nil {
		t.Fatal(err)
	}
	if reached != wantRows {
		t.Fatalf("reached = %d (want %d — disconnected component?)", reached, wantRows)
	}
}

// sculptChain deterministically reassigns PRESENTATION ids
// while preserving chain order: newIDs maps each current id
// to its new id (a permutation — no id leaves the set).
// Links + hashes are rechained in chain order so every
// recompute stays valid. Mechanism note (constrains F4's
// "explicit-id multi-pair" ask): the trigger links each
// insert to the max-id row, so a THIRD explicit-id insert
// always forks (it links to max, not to the last insert).
// Single-pair inversions are explicit-id-constructible;
// multi-pair and non-adjacent LINEAR inversions are only
// reachable by sculpting (or by the natural race). The
// shape asserts below prove each sculpt stayed linear —
// the verifier under test is never trusted for that.
func sculptChain(t *testing.T, ctx context.Context, pool *pgxpool.Pool, tenant string, chainOrder []int64, newIDs map[int64]int64) {
	t.Helper()
	if len(chainOrder) != len(newIDs) {
		t.Fatal("sculpt needs one new id per row")
	}
	// Bump out of the way (single statement, no transient
	// PK collision: offset exceeds the id span).
	if _, err := pool.Exec(ctx, `UPDATE app.audit_events SET id = id + 1000000 WHERE tenant_id = $1`, tenant); err != nil {
		t.Fatal(err)
	}
	// Assign final ids.
	for _, old := range chainOrder {
		if _, err := pool.Exec(ctx, `UPDATE app.audit_events SET id = $1 WHERE tenant_id = $2 AND id = $3`,
			newIDs[old], tenant, old+1000000); err != nil {
			t.Fatal(err)
		}
	}
	// Rechain in chain order (root first): each row's prev
	// points at its predecessor's NEW hash; this_hash is
	// recomputed with the row's NEW id (to_jsonb sees the
	// assigned id; canon excludes the hashes by design).
	prev := ""
	for _, old := range chainOrder {
		nid := newIDs[old]
		if _, err := pool.Exec(ctx, `UPDATE app.audit_events AS t SET
			prev_hash = $2,
			this_hash = encode(digest($2 || '|' || (((to_jsonb(t) - 'prev_hash') - 'this_hash') - 'at')::text || '|' || EXTRACT(EPOCH FROM t.at)::text, 'sha256'), 'hex')
			WHERE t.tenant_id = $3 AND t.id = $1`, nid, prev, tenant); err != nil {
			t.Fatal(err)
		}
		if err := pool.QueryRow(ctx, `SELECT this_hash FROM app.audit_events WHERE id = $1`, nid).Scan(&prev); err != nil {
			t.Fatal(err)
		}
	}
	// A sculpted history is an alternate VALID history: its
	// head must track the new tip (prev holds the last
	// rechained hash), or the head cross-check correctly
	// refuses it as divergent.
	if _, err := pool.Exec(ctx, `UPDATE app.audit_chain_head SET head_hash = $2 WHERE tenant_id = $1`, tenant, prev); err != nil {
		t.Fatal(err)
	}
	fixAuditSeq(t, ctx, pool)
}

func TestAuditChainLinkInversionPair(t *testing.T) {
	pool := chainWorld(t)
	ctx := context.Background()
	const tenant = "t-chain-inv"
	// Adjacent inversion, 150/200 shaped: insert id 900002
	// FIRST (root), then 900001 (child). Chain order
	// 900002→900001 inverts id order. Linear (2 rows is all
	// explicit ids can do — see sculptChain note).
	chainInsertID(t, ctx, pool, tenant, "a.submit", 900002)
	chainInsertID(t, ctx, pool, tenant, "b.submit", 900001)
	fixAuditSeq(t, ctx, pool)
	// Independent shape proof BEFORE trusting the verifier.
	assertLinearShape(t, ctx, pool, tenant, 2)
	// The link-ordered verifier sees a clean linear chain
	// (the old id-ordered verifier false-positives here —
	// this test is RED pre-000064 by design).
	if err := VerifyAuditChain(ctx, pool, tenant); err != nil {
		t.Fatalf("linear-but-inverted chain rejected: %v", err)
	}
	if rows := collectBreaks(t, ctx, pool, tenant); len(rows) != 0 {
		t.Fatalf("breaks on a linear chain: %+v", rows)
	}
}

func TestAuditChainLinkInversionTwoPairs(t *testing.T) {
	pool := chainWorld(t)
	ctx := context.Background()
	const tenant = "t-chain-inv2"
	// Two disjoint adjacent inversions in ONE linear chain:
	// build A→B→C→D sequentially, then sculpt id order to
	// B,A,D,C (links unchanged). Deterministic multi-pair.
	a := chainInsert(t, ctx, pool, tenant, "a.submit")
	b := chainInsert(t, ctx, pool, tenant, "b.submit")
	c := chainInsert(t, ctx, pool, tenant, "c.submit")
	d := chainInsert(t, ctx, pool, tenant, "d.submit")
	sculptChain(t, ctx, pool, tenant, []int64{a, b, c, d},
		map[int64]int64{a: b, b: a, c: d, d: c})
	assertLinearShape(t, ctx, pool, tenant, 4)
	if err := VerifyAuditChain(ctx, pool, tenant); err != nil {
		t.Fatalf("linear two-pair-inverted chain rejected: %v", err)
	}
}

func TestAuditChainLinkInversionReversed(t *testing.T) {
	pool := chainWorld(t)
	ctx := context.Background()
	const tenant = "t-chain-inv3"
	// Maximal non-adjacent inversion: 4-chain with id order
	// fully reversed vs chain order (D,C,B,A by id, A→B→C→D
	// by links). Every pair inverted; still one linear chain.
	a := chainInsert(t, ctx, pool, tenant, "a.submit")
	b := chainInsert(t, ctx, pool, tenant, "b.submit")
	c := chainInsert(t, ctx, pool, tenant, "c.submit")
	d := chainInsert(t, ctx, pool, tenant, "d.submit")
	sculptChain(t, ctx, pool, tenant, []int64{a, b, c, d},
		map[int64]int64{a: d, b: c, c: b, d: a})
	assertLinearShape(t, ctx, pool, tenant, 4)
	if err := VerifyAuditChain(ctx, pool, tenant); err != nil {
		t.Fatalf("linear reversed chain rejected: %v", err)
	}
}

func TestAuditChainLinkContentMismatch(t *testing.T) {
	pool := chainWorld(t)
	ctx := context.Background()
	const tenant = "t-chain-cm"
	chainInsert(t, ctx, pool, tenant, "a.submit")
	id := chainInsert(t, ctx, pool, tenant, "b.submit")
	chainInsert(t, ctx, pool, tenant, "c.submit")
	if _, err := pool.Exec(ctx, `UPDATE app.audit_events SET outcome = 'forged' WHERE id = $1`, id); err != nil {
		t.Fatal(err)
	}
	rows := collectBreaks(t, ctx, pool, tenant)
	if len(rows) != 1 || rows[0].id != id || rows[0].reason != "content mismatch (updated?)" {
		t.Fatalf("breaks = %+v (want exactly [content mismatch on %d])", reasonsOf(rows), id)
	}
	// Wrapper shape preserved: first + total.
	if err := VerifyAuditChain(ctx, pool, tenant); err == nil {
		t.Fatal("wrapper clean on broken chain")
	} else if br, ok := err.(ChainBreakError); !ok || br.RowID != id || br.Total != 1 {
		t.Fatalf("wrapper = %v (want first=%d total=1)", err, id)
	}
}

func TestAuditChainLinkInteriorDelete(t *testing.T) {
	pool := chainWorld(t)
	ctx := context.Background()
	const tenant = "t-chain-del"
	chainInsert(t, ctx, pool, tenant, "a.submit")
	mid := chainInsert(t, ctx, pool, tenant, "b.submit")
	tip := chainInsert(t, ctx, pool, tenant, "c.submit")
	if _, err := pool.Exec(ctx, `DELETE FROM app.audit_events WHERE id = $1`, mid); err != nil {
		t.Fatal(err)
	}
	rows := collectBreaks(t, ctx, pool, tenant)
	if len(rows) == 0 {
		t.Fatal("interior delete verified clean (want refusal)")
	}
	var prev string
	if err := pool.QueryRow(ctx, `SELECT prev_hash FROM app.audit_events WHERE id = $1`, tip).Scan(&prev); err != nil {
		t.Fatal(err)
	}
	want := fmt.Sprintf("dangling link: row %d prev %s... matches nothing", tip, prev[:8])
	if !hasReason(rows, want) {
		t.Fatalf("reasons = %v (want exact %q present)", reasonsOf(rows), want)
	}
}

func TestAuditChainLinkCarefulFork(t *testing.T) {
	pool := chainWorld(t)
	ctx := context.Background()
	const tenant = "t-chain-fork"
	a := chainInsert(t, ctx, pool, tenant, "a.submit")
	b := chainInsert(t, ctx, pool, tenant, "b.submit")
	c := chainInsert(t, ctx, pool, tenant, "c.submit")
	// Careful tamperer: re-root C with a VALID recompute
	// (same canonical expression the trigger uses — this is
	// the attacker's capability, not shared code).
	if _, err := pool.Exec(ctx, `UPDATE app.audit_events AS t SET
		prev_hash = '',
		this_hash = encode(digest('' || '|' || (((to_jsonb(t) - 'prev_hash') - 'this_hash') - 'at')::text || '|' || EXTRACT(EPOCH FROM t.at)::text, 'sha256'), 'hex')
		WHERE t.id = $1`, c); err != nil {
		t.Fatal(err)
	}
	rows := collectBreaks(t, ctx, pool, tenant)
	want := fmt.Sprintf("fork: 2 roots [%d, %d]", a, c)
	if !hasReason(rows, want) {
		t.Fatalf("reasons = %v (want exact %q present)", reasonsOf(rows), want)
	}
	_ = b
}

func TestAuditChainLinkCrudeSecondRoot(t *testing.T) {
	pool := chainWorld(t)
	ctx := context.Background()
	const tenant = "t-chain-fork2"
	a := chainInsert(t, ctx, pool, tenant, "a.submit")
	c := chainInsert(t, ctx, pool, tenant, "b.submit")
	// Crude: blank the prev WITHOUT fixing the hash (both a
	// content break on C and a fork).
	if _, err := pool.Exec(ctx, `UPDATE app.audit_events SET prev_hash = '' WHERE id = $1`, c); err != nil {
		t.Fatal(err)
	}
	rows := collectBreaks(t, ctx, pool, tenant)
	want := fmt.Sprintf("fork: 2 roots [%d, %d]", a, c)
	if !hasReason(rows, want) {
		t.Fatalf("reasons = %v (want exact %q present)", reasonsOf(rows), want)
	}
	if !hasReason(rows, "content mismatch (updated?)") {
		t.Fatalf("reasons = %v (want content mismatch on the crude root too)", reasonsOf(rows))
	}
}

func TestAuditChainLinkDuplicateHash(t *testing.T) {
	pool := chainWorld(t)
	ctx := context.Background()
	const tenant = "t-chain-dup"
	b := chainInsert(t, ctx, pool, tenant, "a.submit")
	c := chainInsert(t, ctx, pool, tenant, "b.submit")
	var hb string
	if err := pool.QueryRow(ctx, `SELECT this_hash FROM app.audit_events WHERE id = $1`, b).Scan(&hb); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE app.audit_events SET this_hash = $2 WHERE id = $1`, c, hb); err != nil {
		t.Fatal(err)
	}
	rows := collectBreaks(t, ctx, pool, tenant)
	want := fmt.Sprintf("duplicate hash %s... on rows [%d, %d]", hb[:8], b, c)
	if !hasReason(rows, want) {
		t.Fatalf("reasons = %v (want exact %q present)", reasonsOf(rows), want)
	}
}

func TestAuditChainLinkNullHole(t *testing.T) {
	pool := chainWorld(t)
	ctx := context.Background()
	const tenant = "t-chain-hole"
	chainInsert(t, ctx, pool, tenant, "a.submit")
	mid := chainInsert(t, ctx, pool, tenant, "b.submit")
	tip := chainInsert(t, ctx, pool, tenant, "c.submit")
	if _, err := pool.Exec(ctx, `UPDATE app.audit_events SET prev_hash = NULL, this_hash = NULL WHERE id = $1`, mid); err != nil {
		t.Fatal(err)
	}
	rows := collectBreaks(t, ctx, pool, tenant)
	if len(rows) == 0 {
		t.Fatal("NULL hole verified clean (want refusal — holes are not prologues)")
	}
	var prev string
	if err := pool.QueryRow(ctx, `SELECT prev_hash FROM app.audit_events WHERE id = $1`, tip).Scan(&prev); err != nil {
		t.Fatal(err)
	}
	want := fmt.Sprintf("dangling link: row %d prev %s... matches nothing", tip, prev[:8])
	if !hasReason(rows, want) {
		t.Fatalf("reasons = %v (want exact %q present)", reasonsOf(rows), want)
	}
}

func TestAuditChainLinkTrueReorder(t *testing.T) {
	pool := chainWorld(t)
	ctx := context.Background()
	const tenant = "t-chain-reorder"
	chainInsert(t, ctx, pool, tenant, "a.submit")
	b := chainInsert(t, ctx, pool, tenant, "b.submit")
	chainInsert(t, ctx, pool, tenant, "c.submit")
	d := chainInsert(t, ctx, pool, tenant, "d.submit")
	// Swap two NON-ADJACENT rows' prev pointers.
	// F4 CHECK resolution (verified against 000062 text):
	// this_hash = sha256(prev_hash || '|' || canon) — the
	// prev IS hashed (outside canon but inside the hash
	// input). So ANY relinking invalidates the relinked
	// rows' recomputes: reorder ⟺ content break, provably.
	// There is no linkage-only reorder shape; this test pins
	// that theorem (refusal via content binding).
	var pb, pd string
	if err := pool.QueryRow(ctx, `SELECT prev_hash FROM app.audit_events WHERE id = $1`, b).Scan(&pb); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT prev_hash FROM app.audit_events WHERE id = $1`, d).Scan(&pd); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE app.audit_events SET prev_hash = $2 WHERE id = $1`, b, pd); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE app.audit_events SET prev_hash = $2 WHERE id = $1`, d, pb); err != nil {
		t.Fatal(err)
	}
	rows := collectBreaks(t, ctx, pool, tenant)
	if len(rows) == 0 {
		t.Fatal("prev-pointer swap verified clean (want refusal)")
	}
	var contentIDs []int64
	for _, r := range rows {
		if r.reason == "content mismatch (updated?)" {
			contentIDs = append(contentIDs, r.id)
		}
	}
	if len(contentIDs) != 2 || !containsID(contentIDs, b) || !containsID(contentIDs, d) {
		t.Fatalf("content breaks = %v (want exactly rows %d, %d per the binding theorem)", contentIDs, b, d)
	}
}

func containsID(ids []int64, want int64) bool {
	for _, id := range ids {
		if id == want {
			return true
		}
	}
	return false
}

func TestAuditChainLinkTipDeletion(t *testing.T) {
	pool := chainWorld(t)
	ctx := context.Background()
	const tenant = "t-chain-tipdel"
	chainInsert(t, ctx, pool, tenant, "a.submit")
	chainInsert(t, ctx, pool, tenant, "b.submit")
	tip := chainInsert(t, ctx, pool, tenant, "c.submit")
	if _, err := pool.Exec(ctx, `DELETE FROM app.audit_events WHERE id = $1`, tip); err != nil {
		t.Fatal(err)
	}
	// NARROWED RESIDUAL (000065 consequence — this verdict
	// CHANGED from the F4 plan, toward strictness): the
	// owner-mandated head cross-check catches single-tamper
	// tip deletion (head still points at the deleted tip).
	// What REMAINS undetectable: tip deletion PLUS head-row
	// doctoring to match (superuser-only — DELETE revoked
	// from app role). That case still needs out-of-band tip
	// anchoring (future design, not claimed).
	rows := collectBreaks(t, ctx, pool, tenant)
	if len(rows) != 1 {
		t.Fatalf("breaks = %+v (want exactly the head-mismatch row)", reasonsOf(rows))
	}
	found := false
	for _, r := range rows {
		if strings.HasPrefix(r.reason, "head mismatch: ") {
			found = true
		}
	}
	if !found {
		t.Fatalf("reasons = %v (want head-mismatch refusal)", reasonsOf(rows))
	}
	// And the fully-doctored case still passes (pinned so no
	// future reader overclaims the cross-check): re-point
	// the head at the surviving tip → clean.
	var survivor string
	if err := pool.QueryRow(ctx, `SELECT this_hash FROM app.audit_events
		WHERE tenant_id = $1 ORDER BY id DESC LIMIT 1`, tenant).Scan(&survivor); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE app.audit_chain_head SET head_hash = $2 WHERE tenant_id = $1`, tenant, survivor); err != nil {
		t.Fatal(err)
	}
	if err := VerifyAuditChain(ctx, pool, tenant); err != nil {
		t.Fatalf("doctored tip+head refused (%v) — residual CHANGED; update this record, not just the test", err)
	}
}

// appPool connects as the test (app) role with grants for
// audit INSERT/SELECT (G6 legs prove RLS-visible chaining,
// which superuser pools cannot observe).
func appPool(t *testing.T, dsn string) *pgxpool.Pool {
	t.Helper()
	ctx := context.Background()
	owner, err := NewPool(ctx, dsn, 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(owner.Close)
	if err := dbenv.GrantTestPrivileges(ctx, owner); err != nil {
		t.Fatal(err)
	}
	app, err := NewPool(ctx, testdb.AppDSN(t, dsn), 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Close)
	return app
}

func TestAuditChainWriterLockOrder(t *testing.T) {
	// THE deterministic counter-schedule (owner-mandated
	// regression test): allocate ids ascending (100, 101,
	// 102 — as the race does), force lock/commit order C,
	// B, A (descending — sequential explicit-id inserts
	// acquire the xact lock in call order). Required edges:
	// 102→tip, 101→102, 100→101. Pre-000065 this forks
	// (101 and 100 both link 102: max-id rule); post-000065
	// the head rule chains by lock order. Linear, one tip.
	pool := chainWorld(t)
	ctx := context.Background()
	const tenant = "t-chain-sched"
	genesis := chainInsert(t, ctx, pool, tenant, "gen.submit")
	var genesisHash string
	if err := pool.QueryRow(ctx, `SELECT this_hash FROM app.audit_events WHERE id = $1`, genesis).Scan(&genesisHash); err != nil {
		t.Fatal(err)
	}
	var a, b, c int64
	for _, p := range []*int64{&a, &b, &c} {
		if err := pool.QueryRow(ctx, `SELECT nextval('app.audit_events_id_seq')`).Scan(p); err != nil {
			t.Fatal(err)
		}
	}
	if !(a < b && b < c) {
		t.Fatalf("allocated ids not ascending: %d %d %d", a, b, c)
	}
	// Lock order C, B, A (sequential = call order).
	chainInsertID(t, ctx, pool, tenant, "c.submit", c)
	chainInsertID(t, ctx, pool, tenant, "b.submit", b)
	chainInsertID(t, ctx, pool, tenant, "a.submit", a)
	fixAuditSeq(t, ctx, pool)
	// Edge proof by HASH (never by id — ids are not authority).
	prevOf := func(id int64) string {
		var p string
		if err := pool.QueryRow(ctx, `SELECT prev_hash FROM app.audit_events WHERE id = $1`, id).Scan(&p); err != nil {
			t.Fatal(err)
		}
		return p
	}
	hashOf := func(id int64) string {
		var h string
		if err := pool.QueryRow(ctx, `SELECT this_hash FROM app.audit_events WHERE id = $1`, id).Scan(&h); err != nil {
			t.Fatal(err)
		}
		return h
	}
	if prevOf(c) != genesisHash {
		t.Fatalf("edge C: prev=%s (want genesis %s)", prevOf(c), genesisHash)
	}
	if prevOf(b) != hashOf(c) {
		t.Fatalf("edge B: prev=%s (want H(C))", prevOf(b))
	}
	if prevOf(a) != hashOf(b) {
		t.Fatalf("edge A: prev=%s (want H(B))", prevOf(a))
	}
	assertLinearShape(t, ctx, pool, tenant, 4)
	if err := VerifyAuditChain(ctx, pool, tenant); err != nil {
		t.Fatalf("lock-ordered chain rejected: %v", err)
	}
	var head string
	if err := pool.QueryRow(ctx, `SELECT head_hash FROM app.audit_chain_head WHERE tenant_id = $1`, tenant).Scan(&head); err != nil {
		t.Fatal(err)
	}
	if head != hashOf(a) {
		t.Fatal("head != last committer's hash (lock order not recorded)")
	}
}

func TestAuditChainSameTxnMultiInsert(t *testing.T) {
	// One transaction, three inserts: the head advances per
	// row via txn visibility (no lock handoff needed inside
	// the txn) and the chain is linear on commit.
	pool := chainWorld(t)
	ctx := context.Background()
	const tenant = "t-chain-txn"
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, tool := range []string{"a.submit", "b.submit", "c.submit"} {
		if _, err := tx.Exec(ctx, `INSERT INTO app.audit_events
			(tenant_id, agent_id, authority_kind, authority_id, miniapp_id, miniapp_version,
			 tool, invocation_id, run_id, action, outcome, details)
			VALUES ($1, 'a', 'agent-worker', 'w', 'studio', 'v2.2',
				$2, gen_random_uuid(), '', 'invoke', 'ok', '{}')`, tenant, tool); err != nil {
			tx.Rollback(ctx)
			t.Fatal(err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	assertLinearShape(t, ctx, pool, tenant, 3)
	if err := VerifyAuditChain(ctx, pool, tenant); err != nil {
		t.Fatalf("same-txn chain rejected: %v", err)
	}
}

func TestAuditChainHeadRollbackAtomic(t *testing.T) {
	// Rollback retracts the head advancement WITH the event
	// (same txn — neither survives without the other).
	pool := chainWorld(t)
	ctx := context.Background()
	const tenant = "t-chain-rb"
	chainInsert(t, ctx, pool, tenant, "a.submit")
	chainInsert(t, ctx, pool, tenant, "b.submit")
	var before string
	if err := pool.QueryRow(ctx, `SELECT head_hash FROM app.audit_chain_head WHERE tenant_id = $1`, tenant).Scan(&before); err != nil {
		t.Fatal(err)
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO app.audit_events
		(tenant_id, agent_id, authority_kind, authority_id, miniapp_id, miniapp_version,
		 tool, invocation_id, run_id, action, outcome, details)
		VALUES ($1, 'a', 'agent-worker', 'w', 'studio', 'v2.2',
			'c.submit', gen_random_uuid(), '', 'invoke', 'ok', '{}')`, tenant); err != nil {
		tx.Rollback(ctx)
		t.Fatal(err)
	}
	var during string
	if err := tx.QueryRow(ctx, `SELECT head_hash FROM app.audit_chain_head WHERE tenant_id = $1`, tenant).Scan(&during); err != nil {
		tx.Rollback(ctx)
		t.Fatal(err)
	}
	if during == before {
		tx.Rollback(ctx)
		t.Fatal("head did not advance in-txn (in-txn chaining broken?)")
	}
	tx.Rollback(ctx)
	var headAfter string
	if err := pool.QueryRow(ctx, `SELECT head_hash FROM app.audit_chain_head WHERE tenant_id = $1`, tenant).Scan(&headAfter); err != nil {
		t.Fatal(err)
	}
	if headAfter != before {
		t.Fatal("rolled-back insert left its head advancement behind (atomicity break)")
	}
	var n int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM app.audit_events WHERE tenant_id = $1`, tenant).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Fatalf("rows = %d (want 2 — rolled-back row survived?)", n)
	}
	if err := VerifyAuditChain(ctx, pool, tenant); err != nil {
		t.Fatalf("chain rejected after rollback: %v", err)
	}
}

func TestAuditChainConcurrentTenants(t *testing.T) {
	// Contended appends on SEPARATE tenants: per-tenant
	// locks serialize independently (no cross-tenant
	// blocking), both chains linear, heads independent.
	pool := chainWorld(t)
	ctx := context.Background()
	const perTenant = 4
	const writers = 4
	errs := make(chan error, 2*writers*perTenant)
	var wg sync.WaitGroup
	for _, tenant := range []string{"t-chain-mt1", "t-chain-mt2"} {
		for w := 0; w < writers; w++ {
			wg.Add(1)
			go func(tenant string) {
				defer wg.Done()
				for i := 0; i < perTenant; i++ {
					_, err := pool.Exec(ctx, `INSERT INTO app.audit_events
						(tenant_id, agent_id, authority_kind, authority_id, miniapp_id, miniapp_version,
						 tool, invocation_id, run_id, action, outcome, details)
						VALUES ($1, 'a', 'agent-worker', 'w', 'studio', 'v2.2',
							'x.submit', gen_random_uuid(), '', 'invoke', 'ok', '{}')`, tenant)
					if err != nil {
						errs <- err
					}
				}
			}(tenant)
		}
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatalf("concurrent insert: %v", err)
	}
	for _, tenant := range []string{"t-chain-mt1", "t-chain-mt2"} {
		assertLinearShape(t, ctx, pool, tenant, writers*perTenant)
		if err := VerifyAuditChain(ctx, pool, tenant); err != nil {
			t.Fatalf("tenant %s rejected: %v", tenant, err)
		}
	}
	var h1, h2 string
	if err := pool.QueryRow(ctx, `SELECT head_hash FROM app.audit_chain_head WHERE tenant_id = 't-chain-mt1'`).Scan(&h1); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT head_hash FROM app.audit_chain_head WHERE tenant_id = 't-chain-mt2'`).Scan(&h2); err != nil {
		t.Fatal(err)
	}
	if h1 == h2 {
		t.Fatal("tenant heads identical (cross-tenant head confusion?)")
	}
}

func TestAuditChainHeadMismatch(t *testing.T) {
	// The verifier cross-checks head-vs-tip: a tampered head
	// row refuses with the exact 7th-reason string (graph
	// itself intact — this finding is head-only).
	pool := chainWorld(t)
	ctx := context.Background()
	const tenant = "t-chain-head"
	chainInsert(t, ctx, pool, tenant, "a.submit")
	chainInsert(t, ctx, pool, tenant, "b.submit")
	tip := chainInsert(t, ctx, pool, tenant, "c.submit")
	var tipHash string
	if err := pool.QueryRow(ctx, `SELECT this_hash FROM app.audit_events WHERE id = $1`, tip).Scan(&tipHash); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE app.audit_chain_head SET head_hash = 'deadbeef' WHERE tenant_id = $1`, tenant); err != nil {
		t.Fatal(err)
	}
	rows := collectBreaks(t, ctx, pool, tenant)
	want := fmt.Sprintf("head mismatch: head deadbeef... != tip %d %s...", tip, tipHash[:8])
	if !hasReason(rows, want) {
		t.Fatalf("reasons = %v (want exact %q present)", reasonsOf(rows), want)
	}
}

func TestAuditChainHeadMissing(t *testing.T) {
	// Deleted head row (superuser-only — DELETE revoked from
	// app role): refuses with the exact no-record string.
	pool := chainWorld(t)
	ctx := context.Background()
	const tenant = "t-chain-headless"
	chainInsert(t, ctx, pool, tenant, "a.submit")
	chainInsert(t, ctx, pool, tenant, "b.submit")
	if _, err := pool.Exec(ctx, `DELETE FROM app.audit_chain_head WHERE tenant_id = $1`, tenant); err != nil {
		t.Fatal(err)
	}
	rows := collectBreaks(t, ctx, pool, tenant)
	want := "head mismatch: no head record for 2 hashed rows"
	if !hasReason(rows, want) {
		t.Fatalf("reasons = %v (want exact %q present)", reasonsOf(rows), want)
	}
}

func TestAuditChainHeadWritesConfined(t *testing.T) {
	// Mechanical "only the trigger writes the head" proof:
	// no shipped Go file may contain a head-row write
	// statement (reads happen inside the SQL verifier, never
	// Go). Tests excluded (they tamper by design — same
	// precedent as the K0 grant guard).
	root, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}
	banned := []string{"INSERT INTO app.audit_chain_head", "UPDATE app.audit_chain_head", "DELETE FROM app.audit_chain_head"}
	var violations []string
	walkErr := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, path)
		if d.IsDir() {
			top := strings.Split(filepath.ToSlash(rel), "/")[0]
			if rel != "." && strings.HasPrefix(top, ".") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for _, b := range banned {
			if strings.Contains(string(src), b) {
				violations = append(violations, filepath.ToSlash(rel)+": "+b)
			}
		}
		return nil
	})
	if walkErr != nil {
		t.Fatal(walkErr)
	}
	if len(violations) != 0 {
		t.Fatalf("head-row writes outside the trigger: %v", violations)
	}
}

func TestAuditChainUpgrade64to65(t *testing.T) {
	// Upgraded-DB leg (exit criteria): a chain built under
	// the max-id trigger (v64) verifies clean after upgrading
	// to the head trigger (v65), the backfill derives the
	// head from the graph (never MAX(id)), and the new
	// taxonomy is live immediately.
	dsn := scratchDB(t, "studio_audit_upgrade")
	testdb.FrameworkBaseline(t, dsn)
	ctx := context.Background()
	v64 := uint(64)
	if err := migrateTo(ctx, dsn, testdb.Policy(t), &v64); err != nil {
		t.Fatalf("migrate to v64: %v", err)
	}
	pool, err := NewPool(ctx, dsn, 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	const tenant = "t-chain-upg"
	chainInsert(t, ctx, pool, tenant, "a.submit")
	chainInsert(t, ctx, pool, tenant, "b.submit")
	tip := chainInsert(t, ctx, pool, tenant, "c.submit")
	var tipHash string
	if err := pool.QueryRow(ctx, `SELECT this_hash FROM app.audit_events WHERE id = $1`, tip).Scan(&tipHash); err != nil {
		t.Fatal(err)
	}
	if err := Migrate(ctx, dsn, testdb.Policy(t)); err != nil {
		t.Fatalf("upgrade to v65: %v", err)
	}
	if rev, dirty, err := CurrentVersion(ctx, pool); err != nil || dirty || rev != 65 {
		t.Fatalf("rev = %d dirty=%v err=%v (want 65 clean)", rev, dirty, err)
	}
	var head string
	if err := pool.QueryRow(ctx, `SELECT head_hash FROM app.audit_chain_head WHERE tenant_id = $1`, tenant).Scan(&head); err != nil {
		t.Fatal(err)
	}
	if head != tipHash {
		t.Fatal("backfilled head != graph tip (backfill must derive from links, never MAX(id))")
	}
	if err := VerifyAuditChain(ctx, pool, tenant); err != nil {
		t.Fatalf("pre-upgrade chain rejected post-upgrade: %v", err)
	}
	// New taxonomy live: interior delete names dangling.
	if _, err := pool.Exec(ctx, `DELETE FROM app.audit_events
		WHERE tenant_id = $1 AND tool = 'b.submit'`, tenant); err != nil {
		t.Fatal(err)
	}
	rows := collectBreaks(t, ctx, pool, tenant)
	found := false
	for _, r := range rows {
		if r.id == tip && strings.HasPrefix(r.reason, "dangling link: ") {
			found = true
		}
		if strings.Contains(r.reason, "linkage break") {
			t.Fatalf("old id-ordered reason survived upgrade: %q", r.reason)
		}
	}
	if !found {
		t.Fatalf("reasons = %v (want dangling link on row %d)", reasonsOf(rows), tip)
	}
}

func TestAuditChainBackfillRefusesFork(t *testing.T) {
	// Owner-mandated fail-closed: a tenant whose v64-era
	// history is forked refuses the 000065 backfill (no
	// winner picked, no silent repair) — the migration
	// errors naming the tenant.
	dsn := scratchDB(t, "studio_audit_forkback")
	testdb.FrameworkBaseline(t, dsn)
	ctx := context.Background()
	v64 := uint(64)
	if err := migrateTo(ctx, dsn, testdb.Policy(t), &v64); err != nil {
		t.Fatalf("migrate to v64: %v", err)
	}
	pool, err := NewPool(ctx, dsn, 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	const tenant = "t-chain-forkup"
	chainInsert(t, ctx, pool, tenant, "a.submit")
	chainInsert(t, ctx, pool, tenant, "b.submit")
	c := chainInsert(t, ctx, pool, tenant, "c.submit")
	// Forge a careful second root (valid recompute, forked
	// shape) — the backfill must see through it.
	if _, err := pool.Exec(ctx, `UPDATE app.audit_events AS t SET
		prev_hash = '',
		this_hash = encode(digest('' || '|' || (((to_jsonb(t) - 'prev_hash') - 'this_hash') - 'at')::text || '|' || EXTRACT(EPOCH FROM t.at)::text, 'sha256'), 'hex')
		WHERE t.id = $1`, c); err != nil {
		t.Fatal(err)
	}
	err = Migrate(ctx, dsn, testdb.Policy(t))
	if err == nil {
		t.Fatal("backfill over a forked tenant succeeded (want fail-closed refusal)")
	}
	if !strings.Contains(err.Error(), tenant) || !strings.Contains(err.Error(), "malformed") {
		t.Fatalf("refusal = %v (must name the tenant + malformed)", err)
	}
}

func TestAuditChainAppRoleChaining(t *testing.T) {
	// G6: RLS-visible chaining — app role with GUC set chains
	// normally (trigger tip lookup filtered to its tenant).
	dsn := testdb.RunDSN(t)
	if err := Migrate(context.Background(), dsn, testdb.Policy(t)); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	app := appPool(t, dsn)
	owner := chainWorld(t)
	ctx := context.Background()
	const tenant = "t-chain-app"
	tx, err := app.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `SET LOCAL app.tenant_id = '`+tenant+`'`); err != nil {
		t.Fatal(err)
	}
	for _, tool := range []string{"a.submit", "b.submit", "c.submit"} {
		if _, err := tx.Exec(ctx, `INSERT INTO app.audit_events
			(tenant_id, agent_id, authority_kind, authority_id, miniapp_id, miniapp_version,
			 tool, invocation_id, run_id, action, outcome, details)
			VALUES ('`+tenant+`', 'a', 'agent-worker', 'w', 'studio', 'v2.2',
				$1, gen_random_uuid(), '', 'invoke', 'ok', '{}')`, tool); err != nil {
			tx.Rollback(ctx)
			t.Fatalf("app-role insert: %v", err)
		}
	}
	var n int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM app.audit_events WHERE tenant_id = '`+tenant+`'`).Scan(&n); err != nil {
		tx.Rollback(ctx)
		t.Fatal(err)
	}
	if n != 3 {
		tx.Rollback(ctx)
		t.Fatalf("app-role sees %d rows (want 3 — RLS-visible chaining broken?)", n)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if err := VerifyAuditChain(ctx, owner, tenant); err != nil {
		t.Fatalf("app-role chain rejected: %v", err)
	}
}

func TestAuditChainAppRoleGucLessRefused(t *testing.T) {
	// G6: fail-closed — app role WITHOUT the tenant GUC gets
	// its INSERT rejected by RLS (zero rows, zero breaks).
	// Pins review §A2/E3 so the behavior has regression
	// coverage (the suite is otherwise superuser-blind).
	dsn := testdb.RunDSN(t)
	if err := Migrate(context.Background(), dsn, testdb.Policy(t)); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	app := appPool(t, dsn)
	owner := chainWorld(t)
	ctx := context.Background()
	const tenant = "t-chain-gucless"
	// Deliberately NO GUC: the app role's INSERT must be
	// rejected by RLS (fail closed, zero rows).
	_, err := app.Exec(ctx, `INSERT INTO app.audit_events
		(tenant_id, agent_id, authority_kind, authority_id, miniapp_id, miniapp_version,
		 tool, invocation_id, run_id, action, outcome, details)
		VALUES ('`+tenant+`', 'a', 'agent-worker', 'w', 'studio', 'v2.2',
			'a.submit', gen_random_uuid(), '', 'invoke', 'ok', '{}')`)
	if err == nil {
		t.Fatal("GUC-less app-role insert accepted (want RLS refusal)")
	}
	if !strings.Contains(err.Error(), "row-level security") {
		t.Fatalf("refusal = %v (want row-level-security policy violation)", err)
	}
	var n int
	if err := owner.QueryRow(ctx, `SELECT count(*) FROM app.audit_events WHERE tenant_id = $1`, tenant).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("GUC-less insert left %d rows (want 0)", n)
	}
	if err := VerifyAuditChain(ctx, owner, tenant); err != nil {
		t.Fatalf("empty tenant rejected: %v", err)
	}
}
