package receipts

// Database legs (Docker PG18 via task dev:test:focused). They skip without
// TEST_DATABASE_URL, exactly like the grants/broker DB suites: the receipts
// chain is a migration prerequisite of those chains, so the same harness
// provisions this package's database.

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/PithomLabs/miniapp-studio/dbenv"
	"github.com/PithomLabs/miniapp-studio/pgutil"
	"github.com/PithomLabs/miniapp-studio/testdb"
)

type chainPools struct {
	owner *pgxpool.Pool
	app   *pgxpool.Pool
}

func chainSetup(t *testing.T) chainPools {
	t.Helper()
	ctx := context.Background()
	dsn := testdb.RunDSN(t)
	owner, err := pgutil.NewPool(ctx, dsn, 0)
	if err != nil {
		t.Fatalf("owner pool: %v", err)
	}
	t.Cleanup(owner.Close)
	if err := MigrateOnce(ctx, dsn, testdb.Policy(t)); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	if err := dbenv.GrantTestPrivileges(ctx, owner); err != nil {
		t.Fatalf("GrantTestPrivileges: %v", err)
	}
	app, err := pgutil.NewPool(ctx, testdb.AppDSN(t, dsn), 0)
	if err != nil {
		t.Fatalf("app pool: %v", err)
	}
	t.Cleanup(app.Close)
	return chainPools{owner: owner, app: app}
}

func chainReceipt(tenant string) Receipt {
	return Receipt{
		Tenant: tenant, Tool: ToolBroker, Action: "lease.minted", Outcome: "ok",
		Agent: "studio-broker", AuthorityKind: AuthorityOwner, AuthorityID: "op-1",
		Details: map[string]string{"provider": "prov"},
	}
}

// emit appends one receipt through the real Emitter in a tenant transaction.
func (p chainPools) emit(t *testing.T, tenant string) {
	t.Helper()
	if err := p.emitErr(context.Background(), tenant); err != nil {
		t.Fatalf("emit: %v", err)
	}
}

func (p chainPools) emitErr(ctx context.Context, tenant string) error {
	e := New(p.app)
	return pgutil.InTenantTx(ctx, p.app, tenant, func(tx pgx.Tx) error {
		return e.EmitTx(ctx, tx, chainReceipt(tenant))
	})
}

// ownerExec runs a tamper statement as the table owner (the honest threat
// model: a privileged attacker bypassing the app-role revoke).
func (p chainPools) ownerExec(t *testing.T, tenant, sql string, args ...any) {
	t.Helper()
	err := pgutil.InTenantTx(context.Background(), p.owner, tenant, func(tx pgx.Tx) error {
		_, err := tx.Exec(context.Background(), sql, args...)
		return err
	})
	if err != nil {
		t.Fatalf("owner exec: %v", err)
	}
}

func TestChainAppendAndVerifyDB(t *testing.T) {
	p := chainSetup(t)
	ctx := context.Background()
	tenant := "chain-append"
	p.emit(t, tenant)
	p.emit(t, tenant)

	rep, err := VerifyChain(ctx, p.app, tenant)
	if err != nil {
		t.Fatalf("VerifyChain: %v", err)
	}
	if !rep.OK() || rep.Links != 2 || rep.TipSeq != 2 || rep.HeadSeq != 2 || rep.TipHash != rep.HeadHash {
		t.Fatalf("two-receipt chain = %+v", rep)
	}

	// Anchor the tip, then append: the checkpoint stays valid as an
	// ancestor of the moved tip.
	cp := NewCheckpoint(tenant, rep.TipSeq, rep.TipHash, time.Now())
	cp.KeyID = "test-key"
	if got, err := VerifyChainCheckpoint(ctx, p.app, cp); err != nil || !got.OK() || !got.CheckpointOK {
		t.Fatalf("tip anchor = %+v, %v", got, err)
	}
	// Emit (its own tenant transaction) appends to the same chain.
	if err := New(p.app).Emit(ctx, chainReceipt(tenant)); err != nil {
		t.Fatalf("Emit: %v", err)
	}
	got, err := VerifyChainCheckpoint(ctx, p.app, cp)
	if err != nil {
		t.Fatalf("VerifyChainCheckpoint after append: %v", err)
	}
	if !got.OK() || !got.CheckpointOK || got.TipSeq != 3 {
		t.Fatalf("checkpoint after append = %+v", got)
	}
}

func TestChainDetectsUpdateDB(t *testing.T) {
	p := chainSetup(t)
	ctx := context.Background()
	tenant := "chain-update"
	for i := 0; i < 3; i++ {
		p.emit(t, tenant)
	}
	p.ownerExec(t, tenant, `UPDATE studio.receipts_chain SET action = 'forged' WHERE tenant_id = $1 AND seq = 2`, tenant)
	rep, err := VerifyChain(ctx, p.app, tenant)
	if err != nil {
		t.Fatalf("VerifyChain: %v", err)
	}
	if rep.OK() || rep.FirstBrokenSeq != 2 {
		t.Fatalf("update not detected at seq 2: %+v", rep)
	}
}

func TestChainDetectsDeleteDB(t *testing.T) {
	p := chainSetup(t)
	ctx := context.Background()
	tenant := "chain-delete"
	for i := 0; i < 3; i++ {
		p.emit(t, tenant)
	}
	p.ownerExec(t, tenant, `DELETE FROM studio.receipts_chain WHERE tenant_id = $1 AND seq = 2`, tenant)
	rep, err := VerifyChain(ctx, p.app, tenant)
	if err != nil {
		t.Fatalf("VerifyChain: %v", err)
	}
	if rep.OK() || rep.FirstBrokenSeq != 2 {
		t.Fatalf("delete not detected at the missing seq 2: %+v", rep)
	}
}

// rewriteHistory mutates the first link, then recomputes every hash and the
// head so the rewritten chain is internally consistent. Only an external
// checkpoint can tell it apart from the original.
func rewriteHistory(t *testing.T, p chainPools, tenant string) {
	t.Helper()
	ctx := context.Background()
	err := pgutil.InTenantTx(ctx, p.owner, tenant, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx,
			`SELECT tenant_id, seq, prev_hash, hash, action, outcome, object,
			        details_digest, authority_kind, authority_id, recorded_at
			 FROM studio.receipts_chain WHERE tenant_id = $1 ORDER BY seq`, tenant)
		if err != nil {
			return err
		}
		var links []ChainRow
		for rows.Next() {
			var row ChainRow
			if err := rows.Scan(&row.TenantID, &row.Seq, &row.PrevHash, &row.Hash, &row.Action,
				&row.Outcome, &row.Object, &row.DetailsDigest, &row.AuthorityKind,
				&row.AuthorityID, &row.RecordedAt); err != nil {
				rows.Close()
				return err
			}
			links = append(links, row)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}
		if len(links) < 2 {
			return pgx.ErrNoRows
		}
		links[0].Outcome = "forged"
		prev := GenesisHash
		for i := range links {
			links[i].PrevHash = prev
			links[i].Hash = HashRow(links[i])
			prev = links[i].Hash
		}
		for i := range links {
			if _, err := tx.Exec(ctx,
				`UPDATE studio.receipts_chain SET prev_hash = $3, hash = $4, outcome = $5
				 WHERE tenant_id = $1 AND seq = $2`,
				tenant, links[i].Seq, links[i].PrevHash, links[i].Hash, links[i].Outcome); err != nil {
				return err
			}
		}
		tip := links[len(links)-1]
		_, err = tx.Exec(ctx,
			`UPDATE studio.receipts_chain_heads SET seq = $2, hash = $3 WHERE tenant_id = $1`,
			tenant, tip.Seq, tip.Hash)
		return err
	})
	if err != nil {
		t.Fatalf("rewrite history: %v", err)
	}
}

func TestChainCheckpointDetectsCoordinatedRewriteDB(t *testing.T) {
	p := chainSetup(t)
	ctx := context.Background()
	tenant := "chain-rewrite"
	p.emit(t, tenant)
	p.emit(t, tenant)
	rep, err := VerifyChain(ctx, p.app, tenant)
	if err != nil {
		t.Fatal(err)
	}
	cp := NewCheckpoint(tenant, rep.TipSeq, rep.TipHash, time.Now())
	cp.KeyID = "test-key"

	rewriteHistory(t, p, tenant)
	// The rewritten chain is internally consistent...
	rewritten, err := VerifyChain(ctx, p.app, tenant)
	if err != nil || !rewritten.OK() {
		t.Fatalf("rewritten chain should verify internally: %+v %v", rewritten, err)
	}
	// ...but it no longer carries the checkpointed tip.
	anchored, err := VerifyChainCheckpoint(ctx, p.app, cp)
	if err != nil {
		t.Fatal(err)
	}
	if anchored.CheckpointOK || anchored.OK() {
		t.Fatalf("checkpoint did not detect the rewrite: %+v", anchored)
	}
}

func TestChainSecondTenantIndependentDB(t *testing.T) {
	p := chainSetup(t)
	ctx := context.Background()
	a, b := "chain-tenant-a", "chain-tenant-b"
	p.emit(t, a)
	p.emit(t, a)
	p.emit(t, b)

	repA, err := VerifyChain(ctx, p.app, a)
	if err != nil || !repA.OK() || repA.Links != 2 || repA.TipSeq != 2 {
		t.Fatalf("tenant A = %+v, %v", repA, err)
	}
	repB, err := VerifyChain(ctx, p.app, b)
	if err != nil || !repB.OK() || repB.Links != 1 || repB.TipSeq != 1 {
		t.Fatalf("tenant B = %+v, %v", repB, err)
	}
	if repA.TipHash == repB.TipHash {
		t.Fatal("different tenants share a hash (tenant not bound into the chain)")
	}
	// RLS hides B's rows from A's context and vice versa.
	if repA.Links != 2 || repB.Links != 1 {
		t.Fatal("cross-tenant rows leaked into a verification")
	}
}

func TestChainConcurrentAppendsSerializedDB(t *testing.T) {
	p := chainSetup(t)
	ctx := context.Background()
	tenant := "chain-concurrent"
	const n = 8
	var wg sync.WaitGroup
	errs := make(chan error, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs <- p.emitErr(ctx, tenant)
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatalf("concurrent emit: %v", err)
		}
	}
	rep, err := VerifyChain(ctx, p.app, tenant)
	if err != nil {
		t.Fatal(err)
	}
	if !rep.OK() || rep.Links != n || rep.TipSeq != n || rep.HeadSeq != n {
		t.Fatalf("concurrent chain = %+v (fork or duplicate seq)", rep)
	}
}

func TestChainAppRoleCannotRewriteDB(t *testing.T) {
	p := chainSetup(t)
	ctx := context.Background()
	tenant := "chain-privileges"
	p.emit(t, tenant)
	for _, sql := range []string{
		`UPDATE studio.receipts_chain SET outcome = 'forged'`,
		`DELETE FROM studio.receipts_chain`,
		`DELETE FROM studio.receipts_chain_heads`,
	} {
		err := pgutil.InTenantTx(ctx, p.app, tenant, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, sql)
			return err
		})
		if err == nil {
			t.Errorf("app role allowed: %s", sql)
		}
	}
}

func TestChainAppendRequiresTenantContextDB(t *testing.T) {
	p := chainSetup(t)
	ctx := context.Background()
	tx, err := p.app.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	if err := New(p.app).EmitTx(ctx, tx, chainReceipt("no-context")); err == nil {
		t.Fatal("append without tenant context succeeded (RLS should fail closed)")
	}
}

// TestChainAppendAtomicWithAuditDB proves the audit row and the chain link are
// one transaction: when the chain insert is refused, the already-inserted
// audit row must roll back too (P11: no silent loss, no half receipt).
func TestChainAppendAtomicWithAuditDB(t *testing.T) {
	p := chainSetup(t)
	ctx := context.Background()
	tenant := "chain-atomic"
	if _, err := p.owner.Exec(ctx, `REVOKE INSERT ON studio.receipts_chain FROM studio_app_test`); err != nil {
		t.Fatalf("revoke: %v", err)
	}
	t.Cleanup(func() {
		if _, err := p.owner.Exec(context.Background(),
			`GRANT INSERT ON studio.receipts_chain TO studio_app_test`); err != nil {
			t.Errorf("restore grant: %v", err)
		}
	})
	if err := p.emitErr(ctx, tenant); err == nil {
		t.Fatal("append succeeded without chain INSERT privilege")
	}
	var n int
	err := pgutil.InTenantTx(ctx, p.owner, tenant, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx,
			`SELECT count(*) FROM app.audit_events WHERE tenant_id = $1`, tenant).Scan(&n)
	})
	if err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("audit row survived the failed chain append: %d", n)
	}
}
