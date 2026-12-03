package main

import crand "crypto/rand"

func f() {
	b := make([]byte, 4)
	_, _ = crand.Read(b) // admit:allow persisted seed, or so the comment claims
}
