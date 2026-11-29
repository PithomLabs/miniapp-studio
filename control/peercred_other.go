//go:build !linux

package control

import (
	"fmt"
	"net"
)

// peerUID is Linux-only: without SO_PEERCRED there is no peer identity
// to enforce, so non-Linux builds refuse every connection. The control
// plane deploys on Linux; this stub keeps other platforms compiling
// while failing closed.
func peerUID(_ net.Conn) (uint32, error) {
	return 0, fmt.Errorf("control: peer credentials require linux")
}
