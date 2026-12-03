package main

import "net"

func handle() {
	c, err := net.Dial("tcp", "provider.local:443")
	_, _ = c, err
}
