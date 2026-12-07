package sdk

import (
	"context"
	"testing"
	"time"
)

// fakeDB is a Queryer/TransactionDB double proving the context
// bridge works without pgx (Miniapp unit-test pattern).
type fakeDB struct {
	queries int
	execs   int
}

func (f *fakeDB) Query(ctx context.Context, sql string, args ...any) (Rows, error) {
	f.queries++
	return &fakeRows{}, nil
}
func (f *fakeDB) QueryRow(ctx context.Context, sql string, args ...any) Row {
	f.queries++
	return fakeRow{}
}
func (f *fakeDB) Exec(ctx context.Context, sql string, args ...any) (int64, error) {
	f.execs++
	return 1, nil
}

type fakeRows struct{ n int }

func (r *fakeRows) Close()              {}
func (r *fakeRows) Err() error          { return nil }
func (r *fakeRows) Next() bool          { r.n++; return r.n == 1 }
func (r *fakeRows) Scan(d ...any) error { return nil }

type fakeRow struct{}

func (fakeRow) Scan(d ...any) error { return nil }

func TestReaderWriterBridge(t *testing.T) {
	db := &fakeDB{}
	now := time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	r := NewReader(ctx, db, now)
	if r.Context() != ctx {
		t.Fatal("Reader.Context not threaded")
	}
	if r.Now() != now {
		t.Fatalf("Reader.Now = %v", r.Now())
	}
	if _, err := r.DB().Query(context.Background(), "SELECT 1"); err != nil {
		t.Fatal(err)
	}
	// ReadOnlyDB has no Exec: compile-time (this would not build:
	// r.DB().Exec(...)). Runtime shape asserted via interface check:
	var _ ReadOnlyDB = db
	if _, ok := any(r.DB()).(TransactionDB); !ok {
		t.Fatal("fake should satisfy both (test double check)")
	}
	w := NewWriter(ctx, db, now.Add(time.Second))
	if w.Context() != ctx {
		t.Fatal("Writer.Context not threaded")
	}
	// Nil ctx degrades to Background (never nil deref).
	if NewWriter(nil, db, now).Context() == nil {
		t.Fatal("nil ctx not defaulted")
	}
	if w.Now() != now.Add(time.Second) {
		t.Fatalf("Writer.Now = %v", w.Now())
	}
	n, err := w.DB().Exec(context.Background(), "UPDATE t SET a=1")
	if err != nil || n != 1 {
		t.Fatalf("Exec = %d, %v", n, err)
	}
	if db.queries != 1 || db.execs != 1 {
		t.Fatalf("counts q=%d x=%d", db.queries, db.execs)
	}
}

func TestReaderWriterNilDBPanics(t *testing.T) {
	for _, fn := range []func(){
		func() { NewReader(context.Background(), nil, time.Now()) },
		func() { NewWriter(context.Background(), nil, time.Now()) },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Fatal("nil db accepted")
				}
			}()
			fn()
		}()
	}
}
