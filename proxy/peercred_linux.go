//go:build linux

package proxy

import (
	"errors"
	"net"

	"golang.org/x/sys/unix"
)

var errNoConn = errors.New("proxy: no connection in context")

// ucredUID attests the peer UID via SO_PEERCRED. The kernel reports
// it; callers cannot spoof it.
func ucredUID(conn net.Conn) (uint32, error) {
	uc, ok := conn.(*net.UnixConn)
	if !ok {
		return 0, errors.New("proxy: not a unix connection")
	}
	raw, err := uc.SyscallConn()
	if err != nil {
		return 0, err
	}
	var uid uint32
	var uerr error
	if err := raw.Control(func(fd uintptr) {
		cred, err := unix.GetsockoptUcred(int(fd), unix.SOL_SOCKET, unix.SO_PEERCRED)
		if err != nil {
			uerr = err
			return
		}
		uid = cred.Uid
	}); err != nil {
		return 0, err
	}
	return uid, uerr
}
