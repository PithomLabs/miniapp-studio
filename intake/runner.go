package intake

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// BrokerMinter is the structural broker.Mint subset the poster needs:
// intake never imports the broker package (server wiring passes a
// *broker.Broker). Capability "chat.post", intent = the credential
// name (single-use mint per post call).
type BrokerMinter interface {
	Mint(ctx context.Context, tenant, provider, capability, intentHash string, ttl time.Duration, singleUse bool) (leaseID, access string, expires time.Time, err error)
}

// BrokerTokens is a TokenSource over broker leases: one short-lived,
// single-use token per post. No stored secrets anywhere in intake.
type BrokerTokens struct {
	Broker BrokerMinter
	TTL    time.Duration
}

// Token mints a single-use post token for the installation credential
// named on the job row.
func (b *BrokerTokens) Token(ctx context.Context, tenant, credential string) (string, error) {
	if b == nil || b.Broker == nil {
		return "", fmt.Errorf("intake: no broker")
	}
	if credential == "" {
		return "", fmt.Errorf("intake: post job lacks credential")
	}
	ttl := b.TTL
	if ttl <= 0 {
		ttl = 5 * time.Minute
	}
	_, access, _, err := b.Broker.Mint(ctx, tenant, credential, "chat.post", credential, ttl, true)
	return access, err
}

// Runner is the S8 live engine and S7 e2e driver: one pass runs the
// tick plus every worker queue to quiescence (bounded drains). All
// transports are injected — production wires gateway/HTTP, tests wire
// fakes. Daemon looping (intervals, shutdown) is the embedder's job;
// Runner stays a deterministic single pass for testability.
type Runner struct {
	Pool        *pgxpool.Pool
	Tenant      string
	Owner       string
	Batch       int
	LeaseTTL    int64
	FetchKey    []byte
	FetchTTL    time.Duration
	Conventions []Convention
	Bridge      Bridge
	Commander   Commander
	Tokens      TokenSource
	Poster      func(ctx context.Context, token, channel, thread, text string) (string, error)
	MaxDrain    int // per-queue cap per pass; ≤0 means 25
}

func (r *Runner) drain() int {
	if r.MaxDrain > 0 {
		return r.MaxDrain
	}
	return 25
}

// Once runs tick → poll → clarify → post → deliver to quiescence.
func (r *Runner) Once(ctx context.Context) error {
	if r.Pool == nil {
		return fmt.Errorf("intake: runner requires a pool")
	}
	tick := &Ticker{Pool: r.Pool, Tenant: r.Tenant, Owner: r.Owner, Batch: r.Batch, LeaseTTLSeconds: r.LeaseTTL}
	if _, err := tick.Once(ctx); err != nil {
		return fmt.Errorf("tick: %w", err)
	}
	for i := 0; i < r.drain(); i++ {
		more, err := PollOnce(ctx, r.Pool, r.Tenant, r.Owner, r.LeaseTTL, r.Bridge, r.Conventions)
		if err != nil {
			return fmt.Errorf("poll: %w", err)
		}
		if !more {
			break
		}
	}
	for i := 0; i < r.drain(); i++ {
		more, err := ClarifyOnce(ctx, r.Pool, r.Tenant, r.Owner, r.LeaseTTL)
		if err != nil {
			return fmt.Errorf("clarify: %w", err)
		}
		if !more {
			break
		}
	}
	for i := 0; i < r.drain(); i++ {
		more, err := PostOnce(ctx, r.Pool, r.Tenant, r.Owner, r.LeaseTTL, r.Tokens, r.Poster)
		if err != nil {
			return fmt.Errorf("post: %w", err)
		}
		if !more {
			break
		}
	}
	for i := 0; i < r.drain(); i++ {
		more, err := DeliverOnce(ctx, r.Pool, r.Tenant, r.Owner, r.LeaseTTL, r.FetchKey, r.FetchTTL, r.Commander)
		if err != nil {
			return fmt.Errorf("deliver: %w", err)
		}
		if !more {
			break
		}
	}
	return nil
}
