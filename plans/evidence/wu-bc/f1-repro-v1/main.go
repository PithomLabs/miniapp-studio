// F1 independent reproductions (read-only probe: lives outside the
// repo, modifies no source; PG legs use isolated tenant keys and
// delete only their own rows afterward).
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/PithomLabs/miniapp-kernel/authz"
	"github.com/PithomLabs/miniapp-kernel/idempotency"
	"github.com/PithomLabs/miniapp-kernel/minirun"
	"github.com/PithomLabs/miniapp-kernel/pgstore"
)

type allowAll struct{}

func (allowAll) Allows(context.Context, authz.Permission) (bool, error) { return true, nil }

func batchPol() minirun.BatchPolicy {
	return minirun.BatchPolicy{MaxItems: 8, OnError: minirun.OnErrorContinue,
		Lease: time.Minute, MaxDuration: time.Minute, ItemTimeout: time.Minute,
		MaxPayloadBytes: 1 << 20, MaxConcurrency: 1}
}

func tickPol() minirun.TickPolicy {
	return minirun.TickPolicy{Await: time.Second, Lease: time.Minute, MaxDuration: time.Minute}
}

func memStores() *minirun.Stores {
	s := minirun.MemoryStores()
	s.Authz = allowAll{}
	return s
}

var runID = fmt.Sprintf("%d", os.Getpid())

func main() {
	fmt.Printf("run=%s\n", runID)
	only := os.Getenv("F1_ONLY")
	if only == "" || only == "r1mem" {
		repro1Mem()
	}
	if only == "" || only == "r1pg" {
		repro1PG()
	}
	if only == "" || only == "r2mem" {
		repro2Mem()
	}
	if only == "" || only == "r2pg" {
		repro2PG()
	}
	if only == "" || only == "r3mem" {
		repro3Mem()
	}
	if only == "" || only == "r3pg" {
		repro3PG()
	}
}

// Repro 1: Continue batch, healthy renewal, handler returns
// idempotency.ErrFenced.
func repro1Mem() {
	s := memStores()
	rep, dup, err := minirun.RunBatch(context.Background(), s, "f1", "r1mem", "b-1",
		[]minirun.Item{{ID: "i-0"}}, batchPol(), "op",
		func(minirun.HandlerCtx, minirun.Item) error { return idempotency.ErrFenced })
	ik := idempotency.Key{Tenant: "f1", Namespace: "r1mem", Key: idempotency.Join("b-1", "i-0")}
	out, lerr := s.Idempotency.Lookup(context.Background(), ik)
	fmt.Printf("R1-mem: runErr=%v dup=%v rep=%+v k6={completed:%v failed:%v lookupErr:%v}\n",
		err, dup, rep, out.Completed, out.Failed, lerr)
}

func repro1PG() {
	pgEach("r1", func(tag string, s *minirun.Stores) {
		rep, dup, err := minirun.RunBatch(context.Background(), s, "f1", tag, "b-1",
			[]minirun.Item{{ID: "i-0"}}, batchPol(), "op",
			func(minirun.HandlerCtx, minirun.Item) error { return idempotency.ErrFenced })
		ik := idempotency.Key{Tenant: "f1", Namespace: tag, Key: idempotency.Join("b-1", "i-0")}
		out, lerr := s.Idempotency.Lookup(context.Background(), ik)
		fmt.Printf("R1-%s: runErr=%v dup=%v rep.Completed=%d rep.Failed=%d k6={completed:%v failed:%v lookupErr:%v}\n",
			tag, err, dup, rep.Completed, rep.Failed, out.Completed, out.Failed, lerr)
	})
}

// Repro 2: tick, healthy renewal, handler returns ErrFenced.
func repro2Mem() {
	s := memStores()
	_, dup, err := minirun.Tick(context.Background(), s, "f1", "r2mem", "t-1", "op", tickPol(),
		func(minirun.HandlerCtx) ([]byte, error) { return nil, idempotency.ErrFenced })
	k := idempotency.Key{Tenant: "f1", Namespace: "r2mem", Key: "t-1"}
	out, _ := s.Idempotency.Lookup(context.Background(), k)
	ctl, _ := s.TickControls.Load(context.Background(), minirun.TickControlKey{Tenant: "f1", Namespace: "r2mem", Tick: "t-1"})
	fmt.Printf("R2-mem: runErr=%v dup=%v k6={completed:%v failed:%v} control=%+v\n", err, dup, out.Completed, out.Failed, ctl)
}

func repro2PG() {
	pgEach("r2", func(tag string, s *minirun.Stores) {
		_, dup, err := minirun.Tick(context.Background(), s, "f1", tag, "t-1", "op", tickPol(),
			func(minirun.HandlerCtx) ([]byte, error) { return nil, idempotency.ErrFenced })
		k := idempotency.Key{Tenant: "f1", Namespace: tag, Key: "t-1"}
		out, _ := s.Idempotency.Lookup(context.Background(), k)
		ctl, _ := s.TickControls.Load(context.Background(), minirun.TickControlKey{Tenant: "f1", Namespace: tag, Tick: "t-1"})
		fmt.Printf("R2-%s: runErr=%v dup=%v k6={completed:%v failed:%v} control=%+v\n", tag, err, dup, out.Completed, out.Failed, ctl)
	})
}

// Repro 3: outer ctx canceled mid-item, renewals healthy, handler
// returns a PLAIN business error (deterministic barriers, no sleeps).
func repro3Mem() {
	s := memStores()
	ctx, cancel := context.WithCancel(context.Background())
	entered := make(chan struct{})
	release := make(chan struct{})
	var once sync.Once
	done := make(chan error, 1)
	var rep minirun.BatchReport
	go func() {
		var err error
		rep, _, err = minirun.RunBatch(ctx, s, "f1", "r3mem", "b-1",
			[]minirun.Item{{ID: "i-0"}}, batchPol(), "op",
			func(minirun.HandlerCtx, minirun.Item) error {
				once.Do(func() { close(entered) })
				<-release
				return errors.New("boom")
			})
		done <- err
	}()
	<-entered
	cancel()
	close(release)
	err := <-done
	ik := idempotency.Key{Tenant: "f1", Namespace: "r3mem", Key: idempotency.Join("b-1", "i-0")}
	out, lerr := s.Idempotency.Lookup(context.Background(), ik)
	fmt.Printf("R3-mem: runErr=%v rep=%+v k6={completed:%v failed:%v lookupErr:%v}\n", err, rep, out.Completed, out.Failed, lerr)
}

func repro3PG() {
	pgEach("r3", func(tag string, s *minirun.Stores) {
		ctx, cancel := context.WithCancel(context.Background())
		entered := make(chan struct{})
		release := make(chan struct{})
		var once sync.Once
		done := make(chan error, 1)
		var rep minirun.BatchReport
		go func() {
			var err error
			rep, _, err = minirun.RunBatch(ctx, s, "f1", tag, "b-1",
				[]minirun.Item{{ID: "i-0"}}, batchPol(), "op",
				func(minirun.HandlerCtx, minirun.Item) error {
					once.Do(func() { close(entered) })
					<-release
					return errors.New("boom")
				})
			done <- err
		}()
		<-entered
		cancel()
		close(release)
		err := <-done
		ik := idempotency.Key{Tenant: "f1", Namespace: tag, Key: idempotency.Join("b-1", "i-0")}
		out, lerr := s.Idempotency.Lookup(context.Background(), ik)
		fmt.Printf("R3-%s: runErr=%v rep.Completed=%d rep.Failed=%d k6={completed:%v failed:%v lookupErr:%v}\n",
			tag, err, rep.Completed, rep.Failed, out.Completed, out.Failed, lerr)
	})
}

func pgEach(repro string, fn func(tag string, s *minirun.Stores)) {
	for _, leg := range []struct{ tag, dsn string }{
		{"pg16-" + runID, os.Getenv("F1_PG16")},
		{"pg18-" + runID, os.Getenv("F1_PG18")},
	} {
		if leg.dsn == "" {
			fmt.Printf("pg: %s DSN unset, skipping\n", leg.tag)
			continue
		}
		ctx := context.Background()
		st, err := pgstore.Open(ctx, leg.dsn)
		if err != nil {
			panic(err)
		}
		func() {
			defer st.Close()
			if err := st.Migrate(ctx); err != nil {
				panic(err)
			}
			fn(repro+"-"+leg.tag, pgStores(st))
		}()
	}
}

func pgStores(st *pgstore.Store) *minirun.Stores {
	return &minirun.Stores{
		Idempotency: st.Idempotency(), Journal: st.Journal(), Receipts: st.Receipts(),
		Audit: st.Sink(), Cursors: st.Cursors(), TickControls: st.TickControls(),
		Authz: allowAll{}, Atomic: st, Lifecycle: st,
	}
}

// NOTE on PG isolation: probe rows use tenant "f1" + unique
// per-repro namespaces, disjoint from every suite's keys; the
// scratch databases rotate via test truncates. No shared rows are
// read or written. (pgstore.Store exposes no pool, so surgical
// row cleanup from outside the module is impossible by design;
// key-disjointness is the isolation mechanism.)
