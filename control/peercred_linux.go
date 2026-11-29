//go:build linux

package control

import (
	"fmt"
	"net"

	"golang.org/x/sys/unix"
)

// peerUID returns the peer user ID of a Unix socket connection via
// SO_PEERCRED. The kernel attests it; callers cannot spoof it.
func peerUID(conn net.Conn) (uint32, error) {
	uc, ok := conn.(*net.UnixConn)
	if !ok {
		return 0, fmt.Errorf("control: not a unix connection")
	}
	raw, err := uc.SyscallConn()
	if err != nil {
		return 0, fmt.Errorf("control: syscall conn: %w", err)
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
		return 0, fmt.Errorf("control: peercred: %w", err)
	}
	if uerr != nil {
		return 0, fmt.Errorf("control: peercred: %w", uerr)
	}
	return uid, nil
}
