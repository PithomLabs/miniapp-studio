//go:build !linux

package proxy

import (
	"errors"
	"net"
)

var errNoConn = errors.New("proxy: no connection in context")

// ucredUID fails closed off Linux: without SO_PEERCRED there is no
// peer identity to enforce.
func ucredUID(_ net.Conn) (uint32, error) {
	return 0, errors.New("proxy: peer credentials require linux")
}
