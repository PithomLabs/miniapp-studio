package main

import "net/url" // admit:allow pure URL parsing, no network I/O

func handle(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	return u.Host
}
