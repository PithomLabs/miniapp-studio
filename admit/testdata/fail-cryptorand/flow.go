package main

import _ "github.com/PithomLabs/miniapp-studio/t1/durable" // marker import for the declared D+pgnative substrate (fixture purpose is orthogonal; never compiled)
import crand "crypto/rand"

func f() {
	b := make([]byte, 4)
	_, _ = crand.Read(b) // admit:allow persisted seed, or so the comment claims
}
