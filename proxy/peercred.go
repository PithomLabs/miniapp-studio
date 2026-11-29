package proxy

import (
	"context"
	"net"
)

// connKey carries the accepted net.Conn into request context so the
// Unix face can attest peer credentials per request.
type connKey struct{}

// withConn returns a ConnContextfunc stashing each connection.
func withConn() func(ctx context.Context, c net.Conn) context.Context {
	return func(ctx context.Context, c net.Conn) context.Context {
		return context.WithValue(ctx, connKey{}, c)
	}
}

// peerUID attests the peer user ID of the request's Unix connection.
// Linux implements it via SO_PEERCRED; other platforms fail closed.
func peerUID(ctx context.Context) (uint32, error) {
	c, ok := ctx.Value(connKey{}).(net.Conn)
	if !ok || c == nil {
		return 0, errNoConn
	}
	return ucredUID(c)
}
